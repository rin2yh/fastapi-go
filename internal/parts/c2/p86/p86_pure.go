//go:build !arm64 && !amd64

package p86

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p85"
	"unsafe"
)

func Fn390(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 12441
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R + 27185
	dQ = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto ah
	}
	bv = R + 6388
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bv
	if l2 < 2 {
		goto aj
	}
	bw = 4
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bw
	dR = m.G10
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = m.Env.PyErr_Format(m, dS, R+122245, b)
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
	Fn256(m, dE+12355, 186, dE+3800)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aA + 12441
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aA + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aA + 27185
	eI = m.G10
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = m.Env.PyErr_Format(m, eJ, aA+122245, b+32)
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
	d1 = m.G27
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
	Fn256(m, dh+12355, av, dh+3800)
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
	dJ = Fn354(m, l3, l1+l2<<2, b+80, b+64, l2, aG, dI+12441)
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
	bv = R + 6849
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
	Fn256(m, di+12355, O, di+3800)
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
	Fn256(m, bT+12355, 197, bT+3800)
	a = m.M
	Q = 0
	goto I
al:
	bz = m.Env.PyErr_Occurred(m)
	a = m.M
	if bz == 0 {
		goto aN
	}
	dX = m.G13
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = m.Env.PyErr_GivenExceptionMatches(m, bz, dY)
	a = m.M
	if dZ == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aN:
	bA = Fn259(m, aS)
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
	d3 = m.G22
	if c == d3 {
		goto Q
	}
	d4 = m.G21
	if c == d4 {
		goto Q
	}
	d5 = m.G5
	if c != d5 {
		goto aQ
	}
Q:
	d6 = m.G22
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
	ei = m.G27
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
	j = Fn246(m, X, cb, cc)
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
	d9 = m.G13
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = m.Env.PyErr_GivenExceptionMatches(m, b1, ea)
	a = m.M
	if eb == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aY:
	b2 = Fn259(m, aV)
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
	ee = m.G13
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = m.Env.PyErr_GivenExceptionMatches(m, b5, ef)
	a = m.M
	if eg == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aZ:
	b6 = Fn259(m, aW)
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
	ew = m.G27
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
func Fn838(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	er = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = er
	es = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = es
	et = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[17])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 40009
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 27185
	dH = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto ae
	}
	bF = x + 6388
af:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bF
	if l2 < 2 {
		goto ag
	}
	bG = 4
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bG
	dI = m.G10
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = m.Env.PyErr_Format(m, dJ, x+122245, b)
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
	Fn750(m, dh+39914, 763, dh+3987)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ar + 40009
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ar + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ar + 27185
	eo = m.G10
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = m.Env.PyErr_Format(m, ep, ar+122245, b+32)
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
	Fn750(m, cU+39914, al, cU+3987)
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
	dO = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[18])))
	aT = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[19])))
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
	dU = m.G27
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
	A = Fn742(m, z, bS, bR, bT)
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
	dL = m.G13
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = m.Env.PyErr_GivenExceptionMatches(m, bH, dM)
	a = m.M
	if dN == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ap:
	bI = Fn752(m, aS)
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
	dF = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[18])))
	aS = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[20])))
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
	do = Fn797(m, a7, b+96, aD, b+92, dn+40009)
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
	V = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[21])))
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
	X = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[21])))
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
	dr = Fn798(m, l3, b+96, b+64, l2, U, dq+40009, 1)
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
	ac = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[21])))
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
	ad = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[21])))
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
	bF = x + 6849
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
	dQ = m.G13
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = m.Env.PyErr_GivenExceptionMatches(m, bL, dR)
	a = m.M
	if dS == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aY:
	bM = Fn752(m, aT)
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
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[22])))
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
		Fn750(m, b5+39914, 773, b5+3987)
		a = m.M
		l = 0
		goto c
	}
	dX = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[23])))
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
	d1 = m.G22
	if d == d1 {
		goto R
	}
	d2 = m.G21
	if d == d2 {
		goto R
	}
	d3 = m.G5
	if d != d3 {
		goto a3
	}
R:
	d4 = m.G22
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
	d5 = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[18])))
	aW = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[24])))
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
	ch = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[25])))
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
	Fn750(m, cL+39914, k, cL+3987)
	a = m.M
	P = 0
	Q = e
	goto t
x:
	el = *(*int32)(unsafe.Add(a, uint32(h)+4))
	em = m.G27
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
	o = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[26])))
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
	eg = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[18])))
	aX = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[20])))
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
	d7 = m.G13
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = m.Env.PyErr_GivenExceptionMatches(m, cf, d8)
	a = m.M
	if d9 == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bg:
	cg = Fn752(m, aW)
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
	ef = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[27])))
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
	ei = m.G13
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = m.Env.PyErr_GivenExceptionMatches(m, ct, ej)
	a = m.M
	if ek != 0 {
		goto bh
	}
	k = 789
	goto a
aa:
	cu = Fn752(m, aX)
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
func Fn839(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	er = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = er
	es = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = es
	et = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[17])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 65147
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 27185
	dH = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto ae
	}
	bF = x + 6388
af:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bF
	if l2 < 2 {
		goto ag
	}
	bG = 4
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bG
	dI = m.G10
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = m.Env.PyErr_Format(m, dJ, x+122245, b)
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
	Fn750(m, dh+65054, 791, dh+3987)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ar + 65147
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ar + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ar + 27185
	eo = m.G10
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = m.Env.PyErr_Format(m, ep, ar+122245, b+32)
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
	Fn750(m, cU+65054, al, cU+3987)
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
	dO = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[18])))
	aT = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[19])))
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
	dU = m.G27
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
	A = Fn742(m, z, bS, bR, bT)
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
	dL = m.G13
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = m.Env.PyErr_GivenExceptionMatches(m, bH, dM)
	a = m.M
	if dN == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ap:
	bI = Fn752(m, aS)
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
	dF = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[18])))
	aS = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[28])))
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
	do = Fn797(m, a7, b+96, aD, b+92, dn+65147)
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
	V = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[21])))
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
	X = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[21])))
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
	dr = Fn798(m, l3, b+96, b+64, l2, U, dq+65147, 1)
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
	ac = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[21])))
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
	ad = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[21])))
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
	bF = x + 6849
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
	dQ = m.G13
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = m.Env.PyErr_GivenExceptionMatches(m, bL, dR)
	a = m.M
	if dS == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aY:
	bM = Fn752(m, aT)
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
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[22])))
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
		Fn750(m, b5+65054, 801, b5+3987)
		a = m.M
		l = 0
		goto c
	}
	dX = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[23])))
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
	d1 = m.G22
	if d == d1 {
		goto R
	}
	d2 = m.G21
	if d == d2 {
		goto R
	}
	d3 = m.G5
	if d != d3 {
		goto a3
	}
R:
	d4 = m.G22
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
	d5 = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[18])))
	aW = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[29])))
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
	ch = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[25])))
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
	Fn750(m, cL+65054, k, cL+3987)
	a = m.M
	P = 0
	Q = e
	goto t
x:
	el = *(*int32)(unsafe.Add(a, uint32(h)+4))
	em = m.G27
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
	o = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[26])))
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
	eg = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[18])))
	aX = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[28])))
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
	d7 = m.G13
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = m.Env.PyErr_GivenExceptionMatches(m, cf, d8)
	a = m.M
	if d9 == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bg:
	cg = Fn752(m, aW)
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
	ef = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[27])))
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
	ei = m.G13
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = m.Env.PyErr_GivenExceptionMatches(m, ct, ej)
	a = m.M
	if ek != 0 {
		goto bh
	}
	k = 816
	goto a
aa:
	cu = Fn752(m, aX)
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
func Fn840(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	er = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = er
	es = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = es
	et = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[17])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 39606
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 27185
	dH = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto ae
	}
	bF = x + 6388
af:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bF
	if l2 < 2 {
		goto ag
	}
	bG = 4
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bG
	dI = m.G10
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = m.Env.PyErr_Format(m, dJ, x+122245, b)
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
	Fn750(m, dh+39503, 818, dh+3987)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ar + 39606
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ar + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ar + 27185
	eo = m.G10
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = m.Env.PyErr_Format(m, ep, ar+122245, b+32)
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
	Fn750(m, cU+39503, al, cU+3987)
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
	dO = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[18])))
	aT = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[19])))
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
	dU = m.G27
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
	A = Fn742(m, z, bS, bR, bT)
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
	dL = m.G13
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = m.Env.PyErr_GivenExceptionMatches(m, bH, dM)
	a = m.M
	if dN == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ap:
	bI = Fn752(m, aS)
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
	dF = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[18])))
	aS = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[30])))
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
	do = Fn797(m, a7, b+96, aD, b+92, dn+39606)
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
	V = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[21])))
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
	X = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[21])))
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
	dr = Fn798(m, l3, b+96, b+64, l2, U, dq+39606, 1)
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
	ac = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[21])))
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
	ad = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[21])))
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
	bF = x + 6849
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
	dQ = m.G13
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = m.Env.PyErr_GivenExceptionMatches(m, bL, dR)
	a = m.M
	if dS == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aY:
	bM = Fn752(m, aT)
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
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[22])))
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
		Fn750(m, b5+39503, 828, b5+3987)
		a = m.M
		l = 0
		goto c
	}
	dX = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[23])))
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
	d1 = m.G22
	if d == d1 {
		goto R
	}
	d2 = m.G21
	if d == d2 {
		goto R
	}
	d3 = m.G5
	if d != d3 {
		goto a3
	}
R:
	d4 = m.G22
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
	d5 = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[18])))
	aW = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[31])))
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
	ch = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[25])))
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
	Fn750(m, cL+39503, k, cL+3987)
	a = m.M
	P = 0
	Q = e
	goto t
x:
	el = *(*int32)(unsafe.Add(a, uint32(h)+4))
	em = m.G27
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
	o = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[26])))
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
	eg = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[18])))
	aX = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[30])))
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
	d7 = m.G13
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = m.Env.PyErr_GivenExceptionMatches(m, cf, d8)
	a = m.M
	if d9 == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bg:
	cg = Fn752(m, aW)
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
	ef = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[27])))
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
	ei = m.G13
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = m.Env.PyErr_GivenExceptionMatches(m, ct, ej)
	a = m.M
	if ek != 0 {
		goto bh
	}
	k = 843
	goto a
aa:
	cu = Fn752(m, aX)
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
func Fn3161(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cD = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cD
	ez = *(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[33])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = P + 21161
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P + 27185
	cG = m.G10
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = m.Env.PyErr_Format(m, cH, P+122245, b)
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
	Fn3041(m, cB+21149, 264, cB+1693)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aa + 21161
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aa + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aa + 27185
	ew = m.G10
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = m.Env.PyErr_Format(m, ex, aa+122245, b+32)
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
	cQ = m.G25
	if A != cQ {
		goto ab
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cR = m.G25
	if aT != cR {
		goto ac
	}
	eA = *(*float64)(unsafe.Add(a, uint32(c)+8))
	eB = *(*float64)(unsafe.Add(a, uint32(d)+8))
	cS = m.G25
	if base.F64_ne(eB, eA) != 0 {
		e = cS
		goto a
	}
b:
	bh = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[34])))
	at = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[35])))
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
	dO = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dO
	bm = b + 68
	dP = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[37])))
	dQ = m.G51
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
	Fn3041(m, cs+21149, o, cs+1693)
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
	cK = Fn3122(m, l3, aJ, b+64, b+56, l2, O, cJ+21161)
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
	cF = Fn3122(m, l3, aJ, b+64, b+56, l2, O, cE+21161)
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
	Fn3041(m, cp+21149, aG, cp+1693)
	a = m.M
	if W != 0 {
		X = W
		goto B
	}
	g = 0
	goto f
z:
	bK = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[34])))
	az = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[38])))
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
	eg = m.G27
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
	r = Fn3071(m, F, bS, bT)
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
	Fn3041(m, cm+21149, t, cm+1693)
	a = m.M
	X = f
	goto B
a:
	dV = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[39])))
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
	dB = m.G22
	if j == dB {
		goto F
	}
	dC = m.G21
	if j == dC {
		goto F
	}
	dD = m.G5
	if j != dD {
		goto ax
	}
F:
	dE = m.G22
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
	c2 = m.G24
	if A != c2 {
		goto az
	}
	if d == c {
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c3 = m.G24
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
	cT = m.G24
	if aT != cT {
		goto h
	}
	L = *(*float64)(unsafe.Add(a, uint32(d)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(ak) {
		goto aF
	}
	cU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cV = m.G24
	if base.F64_ne(L, base.F64_convert_i32_s(cU*(1-ak&3))) != 0 {
		e = cV
		goto a
	}
	goto b
aF:
	cW = m.G24
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(L)<<1) {
		e = cW
		goto a
	}
	aU = ak & 3
	if base.F64_ge(L, float64(0)) == 0 {
		goto aG
	}
	aV = m.G24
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
	cX = m.G22
	if h == cX {
		goto G
	}
	cY = m.G21
	if h == cY {
		goto G
	}
	cZ = m.G5
	if h != cZ {
		goto aI
	}
G:
	c0 = m.G22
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
	aW = m.G24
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
	dh = m.G26
	if A != dh {
		goto aK
	}
	if d == c {
		goto b
	}
	di = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dj = m.G26
	if di != dj {
		goto h
	}
	dk = m.Env.PyUnicode_Equal(m, d, c)
	a = m.M
	p = base.B2i32(dk != 0)
	goto d
aA:
	c8 = m.G25
	if aZ != c8 {
		goto h
	}
	N = *(*float64)(unsafe.Add(a, uint32(c)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(ap) {
		goto aL
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	da = m.G25
	if base.F64_eq(N, base.F64_convert_i32_s(c9*(1-ap&3))) != 0 {
		goto b
	}
	e = da
	goto a
aB:
	c4 = m.G24
	a0 = 3
	a1 = R & a0
	if a1 != al&a0 {
		e = c4
		goto a
	}
	c5 = m.G24
	a2 = 3
	a3 = int32(uint32(R) >> (uint(a2) % 32))
	if base.B2i32(a3-int32(uint32(al)>>(uint(a2)%32)) != 0)&base.B2i32(a1 != 1) != 0 {
		e = c5
		goto a
	}
	B = a3
	goto aC
aL:
	db = m.G25
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(N)<<1) {
		e = db
		goto a
	}
	a7 = ap & 3
	if base.F64_ge(N, float64(0)) == 0 {
		goto aM
	}
	a8 = m.G25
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
	dc = m.G22
	if i == dc {
		goto H
	}
	dd = m.G21
	if i == dd {
		goto H
	}
	de = m.G5
	if i != de {
		goto aO
	}
H:
	df = m.G22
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
	a9 = m.G25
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
	dl = m.G30
	if A != dl {
		goto aQ
	}
	if d == c {
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dm = m.G30
	if bc != dm {
		goto aR
	}
	dn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	do = m.G30
	if aq != dn {
		e = do
		goto a
	}
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	dr = m.G30
	if dq != dp {
		e = dr
		goto a
	}
	if aq == 1 {
		goto b
	}
	ds = m.G30
	bd = 16
	dt = m.Env.Memcmp(m, d+bd, c+bd, aq)
	a = m.M
	if dt != 0 {
		e = ds
		goto a
	}
	goto b
aQ:
	dw = m.G31
	if A != dw {
		goto h
	}
	if d == c {
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dx = m.G31
	if be != dx {
		goto aS
	}
	dy = Fn3163(m, d, c)
	a = m.M
	p = dy
	goto d
aR:
	du = m.G31
	if bc != du {
		goto h
	}
	dv = Fn3162(m, d, c)
	a = m.M
	p = dv
	goto d
aS:
	dz = m.G30
	if be != dz {
		goto h
	}
	dA = Fn3164(m, d, c)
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
	dL = m.G13
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = m.Env.PyErr_GivenExceptionMatches(m, bj, dM)
	a = m.M
	if dN != 0 {
		goto aT
	}
	o = 274
	goto c
I:
	bk = Fn3053(m, at)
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
	dY = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[34])))
	aw = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[35])))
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
	d3 = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d3
	bF = b + 68
	d4 = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[37])))
	d5 = m.G51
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
	d0 = m.G13
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = m.Env.PyErr_GivenExceptionMatches(m, bz, d1)
	a = m.M
	if d2 != 0 {
		goto aZ
	}
	o = 276
	goto c
N:
	bA = Fn3053(m, aw)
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
	ec = m.G13
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = m.Env.PyErr_GivenExceptionMatches(m, bM, ed)
	a = m.M
	if ee != 0 {
		goto a0
	}
	t = 279
	goto g
O:
	bN = Fn3053(m, az)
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
	bY = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[41])))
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
	el = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[34])))
	aC = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[38])))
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
	er = m.G27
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
	s = Fn3071(m, H, cb, cc)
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
	en = m.G13
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = m.Env.PyErr_GivenExceptionMatches(m, b5, eo)
	a = m.M
	if ep != 0 {
		goto ba
	}
	t = 280
	goto g
T:
	b6 = Fn3053(m, aC)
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
	ch = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[42])))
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
	Fn3079(m, f, aF, aF, aF)
	a = m.M
	t = 281
	goto g
}
func Fn3891(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aP, c3, b, c4, av, aw, aQ, c5, c6, y, ah, c7, c8, c9, ai, aR int32
	var c, aj, aS, da, db, aT, P, aU, aV, ak, dc, dd, de, aW, aX, aY int32
	var aZ, df, a0, a1, dg, dh, a2, i, a3, a4, Q, di, dj, dk, a5, dl int32
	var ax, dm, R, a6, a7, dn, do, dp, a8, j, a9, dq, ay, dr, S, ba int32
	var bb, ds, dt, du, bc, q, dv, dw, dx, dy, dz, dA, bd, be, dB, bf int32
	var r, dC, dD, dE, dF, dG, dH, dI, dJ, dK, az, aA, bg, bh, bi, bj int32
	var C, bk, bl, T, al, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw int32
	var D, E, bx, by, bz, bA, bB, dL, dM, U, bC, bD, dN, bE, bF, dO int32
	var dP, dQ, dR, dS, k, dT, dU, dV, w, dW, dX, dY, dZ, bG, d0, d1 int32
	var d2, bH, bI, d3, bJ, d4, z, bK, d5, d6, d7, d8, d9, ea, eb, aB int32
	var aC, bL, bM, bN, bO, bP, bQ, V, aD, am, bR, bS, bT, bU, bV, bW int32
	var ec, bX, ed, bY, ee, bZ, aE, e, d, ef, b0, eg, b1, eh, ei, l int32
	var ej, b2, ek, b3, el, em, b4, en, eo, ep, eq, b5, b6, o, b7, b8 int32
	var er, es, et, eu, b9, ca, cb, cc, ev, cd, ew, ce, ex, ey, n, ez int32
	var cf, eA, cg, aF, eB, eC, ch, eD, eE, eF, eG, ci, p, cj, ck, eH int32
	var eI, eJ, eK, cl, cm, cn, co, aG, eL, eM, x, eN, eO, aH, aI, cp int32
	var cq, cr, cs, ct, an, F, cu, aJ, eP, eQ, A, cv, W, cw, cx, cy int32
	var cz, aK, cA, cB, cC, ao, ap, aq, ar, as, at, cD, cE, cF, cG, cH int32
	var cI, cJ, cK, G, H, I, J, K, cL, B, cM, cN, cO, cP, X, Y int32
	var Z, aa, ab, cQ, cR, ac, ad, ae, af, s, t, u, v, cS, cT, aL int32
	var aM, aN, aO, cU, f, g, h, cV, L, N, O, cW, cX, cY, cZ, au int32
	var c0, c1, c2, ag int32
	var eR int64
	_, _ = c9, de
	aP = 0
	c3 = m.G0
	b = c3 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aP
	c4 = m.G1
	eR = *(*int64)(unsafe.Add(a, uint32(c4)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eR
	if l3 == aP {
		goto t
	}
	av = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if av < 0 {
		goto c
	}
	if av == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto ah
	default:
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ak + 55968
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ak + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ak + 122704
	dc = m.G10
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = m.Env.PyErr_Format(m, dd, ak+122245, b)
	a = m.M
c:
	c2 = m.G1
	Fn3766(m, c2+55941, 314, c2+3044)
	a = m.M
	ag = 0
f:
	m.G0 = b + 80
	return ag
i:
	if L == 0 {
		goto j
	}
	cW = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cW {
		goto j
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cX
	if cX != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
j:
	if N == 0 {
		goto k
	}
	cY = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cY {
		goto k
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cZ
	if cZ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
k:
	au = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if au == 0 {
		ag = O
		goto f
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < c0 {
		ag = O
		goto f
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = c1
	if c1 != 0 {
		ag = O
		goto f
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	ag = O
	goto f
a:
	cV = m.G1
	Fn3766(m, cV+55941, h, cV+3044)
	a = m.M
	L = f
	N = g
	O = 0
	goto i
aj:
	aY = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aY {
		goto v
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = aZ
	if aZ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
v:
	df = m.G5
	if P == df {
		goto ak
	}
	e = 0
	d = c
g:
	ef = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[45])))
	eg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(eg)+72))
	if b1 == 0 {
		goto al
	}
	eh = m.T0[b1].(func(*base.Module, int32, int32) int32)(m, d, b0)
	a = m.M
	l = eh
am:
	if l != 0 {
		goto an
	}
	f = e
	g = d
	h = 326
	goto a
ao:
	if y == 0 {
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aW {
		goto c
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aX
	if aX != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto c
l:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aj + 1
	if aj == 1073741823 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aj + 2
w:
	aS = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = da
	db = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aT = 0
	P = m.Env.PyObject_VectorcallMethod(m, db, b+64, int32(-2147483646), aT)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aU {
		goto x
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	if aV != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	if P != 0 {
		goto aj
	}
	f = aT
	g = c
	h = 320
	goto a
t:
	if l2 != 1 {
		goto ai
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aR {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aR + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ai
	c = ai
	goto l
u:
	c5 = m.G1
	c6 = Fn3849(m, l3, l1+l2<<2, b+64, b+60, l2, av, c5+55968)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if c6 < 0 {
		goto ao
	}
	if l2 != 0 {
		c = y
		goto l
	}
	if y != 0 {
		c = y
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ah + 55968
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ah + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ah + 122704
	c7 = m.G10
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = m.Env.PyErr_Format(m, c8, ah+122245, b+32)
	a = m.M
	goto c
ah:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < aQ {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = aQ + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aw
	goto u
y:
	f = cU
	g = c
	h = 324
	goto a
m:
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	f = aL
	g = aM
	h = aO
	goto a
b:
	cS = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cS {
		f = s
		g = t
		h = v
		goto a
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cT
	if cT != 0 {
		f = s
		g = t
		h = v
		goto a
	}
	aL = s
	aM = t
	aN = u
	aO = v
	goto m
h:
	if ae == 0 {
		f = ac
		g = ad
		h = af
		goto a
	}
	s = ac
	t = ad
	u = ae
	v = af
	goto b
n:
	cQ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cQ {
		ac = X
		ad = Y
		ae = Z
		af = aa
		goto h
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cR
	if cR != 0 {
		ac = X
		ad = Y
		ae = Z
		af = aa
		goto h
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	ac = X
	ad = Y
	ae = Z
	af = aa
	goto h
z:
	X = cP
	Y = c
	Z = k
	aa = 324
	ab = w
	goto n
d:
	cM = *(*int32)(unsafe.Add(a, uint32(B)))
	if cM <= 1073741823 {
		goto ar
	}
	f = e
	g = d
	h = 326
	goto a
A:
	cL = *(*int32)(unsafe.Add(a, uint32(d)))
	if cL <= 1073741823 {
		goto as
	}
	L = e
	N = d
	O = d
	goto i
e:
	if K == 0 {
		ac = G
		ad = H
		ae = I
		af = J
		goto h
	}
	X = G
	Y = H
	Z = I
	aa = J
	ab = K
	goto n
B:
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
	G = cF
	H = cG
	I = cH
	J = cI
	K = cK
	goto e
C:
	cD = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cD {
		G = ao
		H = ap
		I = aq
		J = ar
		K = at
		goto e
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cE
	if cE != 0 {
		G = ao
		H = ap
		I = aq
		J = ar
		K = at
		goto e
	}
	cF = ao
	cG = ap
	cH = aq
	cI = ar
	cJ = as
	cK = at
	goto B
ak:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a0 + 1
at:
	a1 = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	a2 = 0
	i = m.Env.PyObject_VectorcallMethod(m, dh, b+64, int32(-2147483646), a2)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a3 {
		goto D
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a4
	if a4 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	if i == 0 {
		f = a2
		g = c
		h = 321
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	if Q < 1073741824 {
		goto au
	}
	di = m.G5
	if i != di {
		goto o
	}
E:
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bA {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bA + 1
av:
	bB = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	U = m.Env.PyObject_VectorcallMethod(m, dM, b+64, int32(-2147483646), int32(0))
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bC {
		goto F
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bD
	if bD != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
F:
	dN = m.G5
	if U != 0 {
		goto aw
	}
	f = dN
	g = c
	h = 323
	goto a
p:
	e = i
	d = aE
	goto g
G:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aE = bZ
	goto p
o:
	a5 = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[50])))
	ax = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[48])))
	dm = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, dl, ax, dm)
	a = m.M
	if R == 0 {
		goto ax
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < a6 {
		j = R
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = a6 + 1
	j = R
H:
	a9 = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[50])))
	ay = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[49])))
	dr = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, dq, ay, dr)
	a = m.M
	if S == 0 {
		goto ay
	}
	ba = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ba {
		q = S
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ba + 1
	q = S
I:
	dv = m.G5
	if c != dv {
		goto az
	}
	dw = m.G1
	dx = m.G10
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	m.Env.PyErr_SetString(m, dy, dw+61584)
	a = m.M
J:
	D = 0
	E = q
q:
	bx = *(*int32)(unsafe.Add(a, uint32(j)))
	if bx <= 1073741823 {
		goto aA
	}
	G = i
	H = c
	I = D
	J = 322
	K = E
	goto e
au:
	*(*int32)(unsafe.Add(a, uint32(i))) = Q + 1
	if Q == 1073741823 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	dj = m.G5
	if i == dj {
		goto E
	}
	goto o
K:
	dk = m.G5
	if i == dk {
		goto E
	}
	goto o
r:
	f = i
	g = c
	h = 322
	goto a
ax:
	a7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a7 == 0 {
		goto aB
	}
	dn = m.G13
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = m.Env.PyErr_GivenExceptionMatches(m, a7, do)
	a = m.M
	if dp == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aB:
	a8 = Fn3769(m, ax)
	a = m.M
	if a8 == 0 {
		goto r
	}
	j = a8
	goto H
L:
	bw = 0
	D = bw
	E = bw
	goto q
ay:
	bb = m.Env.PyErr_Occurred(m)
	a = m.M
	if bb == 0 {
		goto aC
	}
	ds = m.G13
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = m.Env.PyErr_GivenExceptionMatches(m, bb, dt)
	a = m.M
	if du == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aC:
	bc = Fn3769(m, ay)
	a = m.M
	if bc == 0 {
		goto L
	}
	q = bc
	goto I
az:
	dz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dA = m.G9
	if dz != dA {
		goto aD
	}
	bd = m.Env.PyDict_Copy(m, c)
	a = m.M
	if bd == 0 {
		goto J
	}
	r = bd
aE:
	dC = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[47])))
	dE = m.G22
	dF = m.Env.PyDict_SetItem(m, r, dD, dE)
	a = m.M
	if dF < 0 {
		D = r
		E = q
		goto q
	}
	dG = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[44])))
	dI = m.Env.PyDict_SetItem(m, r, dH, i)
	a = m.M
	if dI < 0 {
		D = r
		E = q
		goto q
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dK = m.G27
	if dJ == dK {
		goto aF
	}
	C = 0
	bk = b + 68
	bl = -2147483646
	T = j
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = C
	al = Fn3765(m, T, bk, bl)
	a = m.M
	if C == 0 {
		goto s
	}
	bm = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bm {
		goto s
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bn
	if bn != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
s:
	bo = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bo {
		goto M
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bp
	if bp != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, q)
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
	bs = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bs {
		goto O
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bt
	if bt != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
O:
	if al == 0 {
		goto r
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bu {
		aE = al
		goto p
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bv
	if bv == 0 {
		bZ = al
		goto G
	}
	aE = al
	goto p
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = be
	dB = m.G9
	bf = Fn3765(m, dB, b+68, -2147483647)
	a = m.M
	if bf == be {
		goto J
	}
	r = bf
	goto aE
aF:
	az = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bg {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bg + 1
aH:
	bh = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bh {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bh + 1
aI:
	bi = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bi {
		goto P
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bj
	if bj != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
P:
	C = aA
	bk = b + 64
	bl = 3
	T = az
	goto aG
aA:
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = by
	bz = 322
	if by != 0 {
		G = i
		H = c
		I = D
		J = bz
		K = E
		goto e
	}
	cF = i
	cG = c
	cH = D
	cI = bz
	cJ = j
	cK = E
	goto B
aw:
	bE = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bE {
		goto Q
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bF
	if bF != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
Q:
	dO = m.G21
	dP = m.G5
	if U != dO {
		e = dP
		d = c
		goto g
	}
	dQ = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[48])))
	dS = m.G5
	k = Fn3760(m, dR)
	a = m.M
	if k == 0 {
		cU = dS
		goto y
	}
	dT = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[49])))
	dV = m.G5
	w = Fn3760(m, dU)
	a = m.M
	if w == 0 {
		s = dV
		t = c
		u = k
		v = 324
		goto b
	}
	dW = m.G5
	if c == dW {
		dX = m.G1
		dY = m.G10
		dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
		m.Env.PyErr_SetString(m, dZ, dX+61584)
		a = m.M
		bG = m.G5
		X = bG
		Y = bG
		Z = k
		aa = 324
		ab = w
		goto n
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d1 = m.G9
	if d0 != d1 {
		goto aJ
	}
	d2 = m.G5
	bH = m.Env.PyDict_Copy(m, c)
	a = m.M
	if bH != 0 {
		z = bH
		goto R
	}
	cP = d2
	goto z
R:
	bK = 0
	d5 = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[44])))
	d7 = m.G22
	d8 = m.Env.PyDict_SetItem(m, z, d6, d7)
	a = m.M
	d9 = m.G5
	if bK <= d8 {
		goto aK
	}
	ao = d9
	ap = c
	aq = k
	ar = 324
	as = z
	at = w
	goto C
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bI
	d3 = m.G9
	bJ = Fn3765(m, d3, b+68, -2147483647)
	a = m.M
	d4 = m.G5
	if bJ == bI {
		cP = d4
		goto z
	}
	z = bJ
	goto R
aK:
	ea = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eb = m.G27
	if ea == eb {
		goto aL
	}
	bP = -2147483646
	bQ = b + 68
	V = k
	aD = bK
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	am = Fn3765(m, V, bQ, bP)
	a = m.M
	Fn3749(m, aD)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bR {
		goto S
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bS
	if bS != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
S:
	bT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bT {
		goto T
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bU
	if bU != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
T:
	bV = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bV {
		goto U
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bW
	if bW != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
U:
	ec = m.G5
	if am == 0 {
		cU = ec
		goto y
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)))
	ed = m.G5
	if 1073741823 < bX {
		e = ed
		d = am
		goto g
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bY
	ee = m.G5
	if bY != 0 {
		e = ee
		d = am
		goto g
	}
	bZ = am
	goto G
aL:
	aB = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bL {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bL + 1
aN:
	bM = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bM {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bM + 1
aO:
	bN = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bN {
		goto V
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bO
	if bO != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
V:
	bP = 3
	bQ = b + 64
	V = aB
	aD = aC
	goto aM
al:
	ei = m.Env.PyObject_GetAttr(m, d, b0)
	a = m.M
	l = ei
	goto am
an:
	ej = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[51])))
	ek = *(*int32)(unsafe.Add(a, uint32(l)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(ek)+64))
	if b3 == 0 {
		goto aP
	}
	el = m.G1
	em = m.Env.Py_EnterRecursiveCall(m, el+12537)
	a = m.M
	if em != 0 {
		B = l
		goto d
	}
	b4 = m.T0[b3].(func(*base.Module, int32, int32, int32) int32)(m, l, b2, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if b4 != 0 {
		o = b4
		goto W
	}
	en = m.Env.PyErr_Occurred(m)
	a = m.M
	if en != 0 {
		B = l
		goto d
	}
	eo = m.G1
	ep = m.G16
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	m.Env.PyErr_SetString(m, eq, eo+50997)
	a = m.M
	B = l
	goto d
W:
	b7 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b7 {
		goto X
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b8
	if b8 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
X:
	er = m.G22
	if o == er {
		goto Y
	}
	es = m.G21
	if o == es {
		goto Y
	}
	et = m.G5
	if o != et {
		goto aQ
	}
Y:
	eu = m.G22
	ca = base.B2i32(o == eu)
aR:
	cb = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cb {
		goto Z
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cc
	if cc != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Z:
	if ca != 0 {
		goto A
	}
	ev = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[45])))
	ew = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(ew)+72))
	if ce == 0 {
		goto aS
	}
	ex = m.T0[ce].(func(*base.Module, int32, int32) int32)(m, d, cd)
	a = m.M
	n = ex
aT:
	if n != 0 {
		goto aU
	}
	f = e
	g = d
	h = 326
	goto a
aP:
	b5 = 0
	b6 = m.Env.PyObject_Call(m, l, b2, b5)
	a = m.M
	if b6 == b5 {
		B = l
		goto d
	}
	o = b6
	goto W
aQ:
	b9 = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if 0 <= b9 {
		ca = b9
		goto aR
	}
	s = e
	t = d
	u = o
	v = 326
	goto b
aS:
	ey = m.Env.PyObject_GetAttr(m, d, cd)
	a = m.M
	n = ey
	goto aT
aU:
	ez = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[52])))
	eA = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(eA)+64))
	if cg == 0 {
		goto aV
	}
	aF = 326
	eB = m.G1
	eC = m.Env.Py_EnterRecursiveCall(m, eB+12537)
	a = m.M
	if eC != 0 {
		s = e
		t = d
		u = n
		v = aF
		goto b
	}
	ch = m.T0[cg].(func(*base.Module, int32, int32, int32) int32)(m, n, cf, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ch != 0 {
		p = ch
		goto aa
	}
	eD = m.Env.PyErr_Occurred(m)
	a = m.M
	if eD != 0 {
		s = e
		t = d
		u = n
		v = aF
		goto b
	}
	eE = m.G1
	eF = m.G16
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	m.Env.PyErr_SetString(m, eG, eE+50997)
	a = m.M
	s = e
	t = d
	u = n
	v = aF
	goto b
aa:
	cj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cj {
		goto ab
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ck
	if ck != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ab:
	eH = m.G22
	if p == eH {
		goto ac
	}
	eI = m.G21
	if p == eI {
		goto ac
	}
	eJ = m.G5
	if p != eJ {
		goto aW
	}
ac:
	eK = m.G22
	cm = base.B2i32(p == eK)
aX:
	cn = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cn {
		goto ad
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = co
	if co != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ad:
	if cm != 0 {
		goto A
	}
	aG = 327
	eL = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[53])))
	x = Fn3760(m, eM)
	a = m.M
	if x == 0 {
		f = e
		g = d
		h = aG
		goto a
	}
	eN = *(*int32)(unsafe.Add(a, uint32(x)+4))
	eO = m.G27
	if eN == eO {
		goto aY
	}
	ct = b + 68
	an = 0
	F = x
	cu = -2147483647
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = an
	aJ = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eQ
	A = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[56])))
	if A == 0 {
		goto a0
	}
	cv = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cv {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = cv + 1
a1:
	W = m.Env.PyObject_Vectorcall(m, F, ct, cu, A)
	a = m.M
	Fn3749(m, an)
	a = m.M
	cw = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cw {
		goto ae
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cx
	if cx != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ae:
	cy = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cy {
		goto af
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cz
	if cz != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
af:
	if W == 0 {
		f = e
		g = d
		h = aG
		goto a
	}
	aK = 0
	Fn3799(m, W, aK, aK, aK)
	a = m.M
	cA = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cA {
		f = e
		g = d
		h = aG
		goto a
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cB
	cC = 327
	if cB == 0 {
		aL = e
		aM = d
		aN = W
		aO = cC
		goto m
	}
	f = e
	g = d
	h = cC
	goto a
aV:
	ci = m.Env.PyObject_Call(m, n, cf, int32(0))
	a = m.M
	if ci != 0 {
		p = ci
		goto aa
	}
	s = e
	t = d
	u = n
	v = 326
	goto b
aW:
	cl = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if 0 <= cl {
		cm = cl
		goto aX
	}
	B = p
	goto d
aY:
	aH = *(*int32)(unsafe.Add(a, uint32(x)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < cp {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = cp + 1
a2:
	cq = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < cq {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = cq + 1
a3:
	cr = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cr {
		goto ag
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cs
	if cs != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ag:
	ct = b + 64
	an = aI
	F = aH
	cu = 2
	goto aZ
a0:
	ao = e
	ap = d
	aq = an
	ar = 327
	as = F
	at = 0
	goto C
as:
	*(*int32)(unsafe.Add(a, uint32(d))) = cL + 1
	L = e
	N = d
	O = d
	goto i
ar:
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cN
	cO = 326
	if cN == 0 {
		aL = e
		aM = d
		aN = B
		aO = cO
		goto m
	}
	f = e
	g = d
	h = cO
	goto a
}
func Fn4384(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aj, bH, b, bI, Q, R, ak, bJ, bK, k, G, bL, bM, bN, H, al int32
	var d, am, bO, S, bP, y, an, I, bQ, bR, bS, ao, ap, aq, bT, bU int32
	var bV, ar, as, f, bW, bX, T, U, at, au, av, aw, z, ax, t, ay int32
	var e, az, aA, aB, aC, bY, bZ, b0, b1, aD, aE, aF, aG, aH, l, b2 int32
	var V, n, b3, aI, W, aJ, X, aK, b4, J, o, p, b5, aL, b6, aM int32
	var b7, b8, u, b9, ca, cb, K, aN, aO, aP, aQ, cc, Y, cd, A, aR int32
	var aS, L, aT, aU, aV, aW, aX, aY, aZ, ce, cf, cg, a0, g, ch, ci int32
	var Z, aa, a1, a2, a3, a4, a5, B, v, a6, h, a7, a8, a9, ba, i int32
	var bb, bc, bd, cj, ab, ck, C, be, bf, cl, cm, cn, bg, j, co, cp int32
	var ac, ad, bh, bi, bj, bk, D, w, bl, bm, x, bn, bo, bp, bq, br int32
	var N, bs, bt, bu, bv, q, bw, ae, af, ag, bx, ah, O, E, by, bz int32
	var bA, bB, bC, ai, r, s, bD, bE, c, P, bF, bG, F int32
	var cq int64
	_, _ = bN, bS
	aj = 0
	bH = m.G0
	b = bH - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aj
	bI = m.G1
	cq = *(*int64)(unsafe.Add(a, uint32(bI)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cq
	if l3 == aj {
		goto p
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Q < 0 {
		goto c
	}
	if Q == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = I + 45613
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I + 122704
	bQ = m.G10
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, I+122245, b)
	a = m.M
c:
	as = m.G1
	Fn4266(m, as+45582, 308, as+1361)
	a = m.M
	F = 0
e:
	m.G0 = b + 64
	return F
a:
	P = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if P == 0 {
		F = c
		goto e
	}
	bF = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bF {
		F = c
		goto e
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bG
	if bG != 0 {
		F = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	F = c
	goto e
d:
	bD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bD {
		c = s
		goto a
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bE
	if bE != 0 {
		c = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	c = s
	goto a
r:
	by = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < by {
		goto s
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bz
	if bz != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
s:
	if E == 0 {
		goto f
	}
	bA = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bA {
		goto f
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bB
	if bB != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
f:
	bC = m.G1
	Fn4266(m, bC+45582, bx, bC+1361)
	a = m.M
	ai = 0
	if ah == ai {
		c = ai
		goto a
	}
	r = ah
	s = ai
	goto d
g:
	bx = ae
	ah = af
	O = ag
	E = 0
	goto r
t:
	ae = 323
	af = h
	ag = i
	goto g
b:
	bw = m.G1
	Fn4266(m, bw+45582, q, bw+1361)
	a = m.M
	c = 0
	goto a
h:
	bW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bX = m.G27
	if bW == bX {
		goto J
	}
	z = f
	ax = b + 60
	t = 0
	ay = -2147483647
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	e = Fn4260(m, z, ax, ay)
	a = m.M
	if t == 0 {
		goto i
	}
	az = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < az {
		goto i
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aA
	if aA != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	aB = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aB {
		goto u
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aC
	if aC != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
u:
	if e != 0 {
		goto L
	}
	q = 315
	goto b
M:
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq == 0 {
		goto v
	}
	bT = m.G13
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_GivenExceptionMatches(m, aq, bU)
	a = m.M
	if bV != 0 {
		goto N
	}
	q = 315
	goto b
O:
	if k == 0 {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ao {
		goto c
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ap
	if ap != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto c
j:
	am = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[58])))
	S = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[59])))
	bP = *(*int32)(unsafe.Add(a, uint32(S)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, bO, S, bP)
	a = m.M
	if y == 0 {
		goto M
	}
	an = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < an {
		f = y
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = an + 1
	f = y
	goto h
p:
	if l2 != 1 {
		goto I
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < al {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = al + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H
	d = H
	goto j
q:
	bJ = m.G1
	bK = Fn4368(m, l3, l1+l2<<2, b+56, b+52, l2, Q, bJ+45613)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bK < 0 {
		goto O
	}
	if l2 != 0 {
		d = k
		goto j
	}
	if k != 0 {
		d = k
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 45613
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 122704
	bL = m.G10
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, G+122245, b+32)
	a = m.M
	goto c
H:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ak {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ak + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = R
	goto q
v:
	ar = Fn4269(m, S)
	a = m.M
	if ar != 0 {
		f = ar
		goto h
	}
	q = 315
	goto b
N:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
J:
	T = *(*int32)(unsafe.Add(a, uint32(f)+8))
	U = *(*int32)(unsafe.Add(a, uint32(f)+12))
	at = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < at {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = at + 1
R:
	au = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < au {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = au + 1
S:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		goto w
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	if aw != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	z = T
	ax = b + 56
	t = U
	ay = 2
	goto K
L:
	bY = m.G22
	if e == bY {
		goto x
	}
	bZ = m.G21
	if e == bZ {
		goto x
	}
	b0 = m.G5
	if e != b0 {
		goto T
	}
x:
	b1 = m.G22
	aF = base.B2i32(e == b1)
U:
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aG {
		goto y
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aH
	if aH != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	if aF != 0 {
		goto V
	}
	l = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(l)+92))
	V = b2
W:
	n = *(*int32)(unsafe.Add(a, uint32(V)))
	if n == 0 {
		goto X
	}
	b3 = m.G5
	if n != b3 {
		goto Y
	}
X:
	aI = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if aI != 0 {
		V = aI
		goto W
	}
	W = 0
	J = W
	o = W
	p = W
Z:
	b5 = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[60])))
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(b6)+72))
	if aM == 0 {
		goto aa
	}
	b7 = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, d, aL)
	a = m.M
	u = b7
ab:
	if u != 0 {
		goto ac
	}
	b9 = m.G4
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = Fn4377(m, l, ca)
	a = m.M
	if cb == 0 {
		goto ad
	}
	K = *(*int32)(unsafe.Add(a, uint32(l)+88))
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(l)+88)) = aN
	if K == aN {
		goto k
	}
	aO = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aO {
		goto k
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = aP
	if aP != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
k:
	Fn4378(m, l, o, J, p)
	a = m.M
V:
	aQ = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[58])))
	Y = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[61])))
	cd = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, cc, Y, cd)
	a = m.M
	if A == 0 {
		goto ae
	}
	aR = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aR {
		g = A
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aR + 1
	g = A
z:
	ch = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ci = m.G27
	if ch == ci {
		goto af
	}
	a5 = b + 60
	B = g
	v = 0
	a6 = -2147483647
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	h = Fn4260(m, B, a5, a6)
	a = m.M
	if v == 0 {
		goto l
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a7 {
		goto l
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a8
	if a8 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
l:
	a9 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a9 {
		goto A
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ba
	if ba != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
A:
	if h != 0 {
		goto ah
	}
	q = 322
	goto b
T:
	aD = 0
	aE = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if aD <= aE {
		aF = aE
		goto U
	}
	ae = 315
	af = aD
	ag = e
	goto g
ad:
	Fn4378(m, l, o, J, p)
	a = m.M
	q = 317
	goto b
ae:
	aZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aZ == 0 {
		goto B
	}
	ce = m.G13
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.Env.PyErr_GivenExceptionMatches(m, aZ, cf)
	a = m.M
	if cg != 0 {
		goto ai
	}
	q = 322
	goto b
ac:
	aS = *(*int32)(unsafe.Add(a, uint32(l)+92))
	L = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = J
	if L == 0 {
		goto m
	}
	aT = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aT {
		goto m
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = aU
	if aU != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
m:
	if o == 0 {
		goto n
	}
	aV = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aV {
		goto n
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aW
	if aW != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	if p == 0 {
		c = u
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aX {
		c = u
		goto a
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aY
	if aY != 0 {
		c = u
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	c = u
	goto a
Y:
	aJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aJ {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aJ + 1
aj:
	X = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aK {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aK + 1
ak:
	b4 = m.Env.PyException_GetTraceback(m, n)
	a = m.M
	J = n
	o = X
	p = b4
	goto Z
aa:
	b8 = m.Env.PyObject_GetAttr(m, d, aL)
	a = m.M
	u = b8
	goto ab
B:
	a0 = Fn4269(m, Y)
	a = m.M
	if a0 != 0 {
		g = a0
		goto z
	}
	q = 322
	goto b
ai:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
af:
	Z = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < a1 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = a1 + 1
al:
	a2 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < a2 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = a2 + 1
am:
	a3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a3 {
		goto C
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a4
	if a4 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
C:
	a5 = b + 56
	B = Z
	v = aa
	a6 = 2
	goto ag
ah:
	i = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if i == 0 {
		bb = m.G1
		Fn4266(m, bb+45582, 323, bb+1361)
		a = m.M
		r = h
		s = 0
		goto d
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bc {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bc + 1
an:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = d
	bd = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[58])))
	ab = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[62])))
	ck = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, cj, ab, ck)
	a = m.M
	if C == 0 {
		goto ao
	}
	be = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < be {
		j = C
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = be + 1
	j = C
D:
	co = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cp = m.G27
	if co == cp {
		goto ap
	}
	D = j
	w = 0
	bl = b + 60
	bm = -2147483647
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	x = Fn4260(m, D, bl, bm)
	a = m.M
	if w == 0 {
		goto o
	}
	bn = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bn {
		goto o
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bo
	if bo != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
o:
	bp = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bp {
		goto E
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bq
	if bq != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
E:
	br = 323
	if x == 0 {
		ae = br
		af = h
		ag = i
		goto g
	}
	N = m.Env.PyNumber_Add(m, i, x)
	a = m.M
	if N == 0 {
		bx = br
		ah = h
		O = i
		E = x
		goto r
	}
	bs = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bs {
		goto F
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bt
	if bt != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
F:
	bu = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bu {
		r = h
		s = N
		goto d
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bv
	if bv != 0 {
		r = h
		s = N
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	r = h
	s = N
	goto d
ao:
	bf = m.Env.PyErr_Occurred(m)
	a = m.M
	if bf == 0 {
		goto ar
	}
	cl = m.G13
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.Env.PyErr_GivenExceptionMatches(m, bf, cm)
	a = m.M
	if cn == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ar:
	bg = Fn4269(m, ab)
	a = m.M
	if bg == 0 {
		goto t
	}
	j = bg
	goto D
ap:
	ac = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bh {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bh + 1
as:
	bi = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bi {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bi + 1
at:
	bj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bj {
		goto G
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bk
	if bk != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
G:
	D = ac
	w = ad
	bl = b + 56
	bm = 2
	goto aq
}
func Fn5740(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bp, dP, b, dQ, aU, aV, bq, dR, dS, n, aH, dT, dU, dV, aI, br int32
	var H, bs, aJ, bt, dW, bu, bv, Y, dX, aK, dY, dZ, d0, bw, bx, d1 int32
	var by, bz, bA, bB, bC, bD, e, bE, d2, aL, d3, bF, d4, bG, d5, d6 int32
	var f, d7, d8, bH, bI, bJ, aW, d9, aX, aM, bK, d, aY, ea, eb, ec int32
	var ed, bL, g, k, bM, bN, ee, ef, eg, bO, bP, eh, ei, ej, Z, ek int32
	var el, em, en, c, aa, bQ, eo, aZ, ep, ab, bR, bS, eq, er, es, bT int32
	var h, bU, bV, ac, et, eu, ev, ew, I, J, bW, bX, ex, ey, a0, a1 int32
	var bY, bZ, b0, b1, o, K, b2, b3, b4, ez, p, b5, q, b6, b7, b8 int32
	var b9, ca, cb, cc, cd, a2, ce, cf, cg, eA, ch, a3, eB, ci, eC, eD int32
	var cj, ck, cl, cm, eE, a4, eF, ad, cn, co, eG, eH, eI, cp, i, cq int32
	var a5, ae, eJ, eK, eL, eM, L, N, cr, cs, eN, eO, a6, a7, ct, cu int32
	var cv, cw, r, O, cx, cy, a8, eP, eQ, s, cz, t, cA, cB, cC, cD int32
	var cE, cF, cG, cH, a9, cI, cJ, cK, ba, bb, bc, bd, be, eR, cL, bf int32
	var eS, cM, eT, eU, cN, cO, cP, cQ, eV, bg, eW, af, cR, cS, eX, eY int32
	var eZ, cT, j, cU, ag, e0, e1, e2, e3, P, Q, cV, cW, e4, e5, bh int32
	var bi, cX, cY, cZ, c0, R, c1, u, c2, bj, e6, e7, v, c3, w, c4 int32
	var c5, c6, c7, c8, c9, da, db, bk, dc, dd, de, e8, df, bl, e9, dg int32
	var fa, fb, dh, di, dj, dk, dl, dm, dn, do, dp, ah, ai, aj, ak, al int32
	var am, dq, dr, S, T, U, V, W, an, ao, ap, aq, ar, ds, dt, as int32
	var at, au, av, aw, ax, ay, az, du, dv, aA, aB, aC, aN, aO, aP, dw int32
	var dx, aQ, aR, dy, dz, x, y, dA, aS, X, aD, aE, aF, dB, dC, dD int32
	var bm, z, A, B, C, dE, dF, D, E, F, dG, dH, dI, dJ, bn, bo int32
	var dK, G, l, dL, dM, aT, dN, dO, aG int32
	var fc int64
	_, _, _ = dV, dX, d0
	bp = 0
	dP = m.G0
	b = dP - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bp
	dQ = m.G1
	fc = *(*int64)(unsafe.Add(a, uint32(dQ)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fc
	if l3 == bp {
		goto t
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aU < 0 {
		goto a
	}
	if aU == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto ac
	default:
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	aK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aK + 20962
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aK + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aK + 122704
	dY = m.G10
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = m.Env.PyErr_Format(m, dZ, aK+122245, b)
	a = m.M
a:
	bD = m.G1
	Fn5641(m, bD+20929, 121, bD+2561)
	a = m.M
	aG = 0
d:
	m.G0 = b + 128
	return aG
c:
	dL = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dL {
		goto v
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dM
	if dM != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
v:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aT == 0 {
		aG = l
		goto d
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dN {
		aG = l
		goto d
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = dO
	if dO != 0 {
		aG = l
		goto d
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	aG = l
	goto d
h:
	dK = m.G1
	Fn5641(m, dK+20929, bo, dK+2561)
	a = m.M
	G = bn
	l = 0
	goto c
w:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = H
	bE = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bE {
		aL = H
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bE + 1
	d2 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aL = d2
ae:
	d3 = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[66])))
	d4 = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(d4)+72))
	if bG == 0 {
		goto af
	}
	d5 = m.T0[bG].(func(*base.Module, int32, int32) int32)(m, aL, bF)
	a = m.M
	f = d5
ag:
	if f != 0 {
		goto ah
	}
	bn = e
	bo = 127
	goto h
x:
	d1 = *(*int32)(unsafe.Add(a, uint32(aJ)+152))
	by = m.T0[d1].(func(*base.Module, int32, int32) int32)(m, aJ, 0)
	a = m.M
	if by != 0 {
		e = by
		goto w
	}
	bz = 121
	bA = m.G5
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < bB {
		bn = bA
		bo = bz
		goto h
	}
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(bC))) = bB + 1
	bn = bC
	bo = bz
	goto h
ai:
	if n == 0 {
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bw {
		goto a
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bx
	if bx != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto a
i:
	bs = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[64])))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[65])))
	if bt < 1 {
		goto x
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aJ)+16))
	if dW != 12 {
		goto x
	}
	bu = m.G1
	bv = bt + -1
	*(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[65]))) = bv
	Y = *(*int32)(unsafe.Add(a, uint32(bu+950052+bv<<2)+1052))
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(Y))) = 0
	dX = m.Env.PyObject_Init(m, Y, aJ)
	a = m.M
	m.Env.PyObject_GC_Track(m, Y)
	a = m.M
	e = Y
	goto w
t:
	if l2 != 1 {
		goto ad
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l1)))
	br = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < br {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = br + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aI
	H = aI
	goto i
u:
	dR = m.G1
	dS = Fn5725(m, l3, l1+l2<<2, b+96, b+60, l2, aU, dR+20962)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if dS < 0 {
		goto ai
	}
	if l2 != 0 {
		H = n
		goto i
	}
	if n != 0 {
		H = n
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aH = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aH + 20962
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aH + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aH + 122704
	dT = m.G10
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = m.Env.PyErr_Format(m, dU, aH+122245, b+32)
	a = m.M
	goto a
ac:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	bq = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bq {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bq + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aV
	goto u
af:
	d6 = m.Env.PyObject_GetAttr(m, aL, bF)
	a = m.M
	f = d6
	goto ag
ah:
	d7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d8 = m.G26
	if d7 != d8 {
		goto al
	}
	bH = *(*int32)(unsafe.Add(a, uint32(f)))
	if bH <= 1073741823 {
		goto am
	}
	d = f
j:
	aY = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ea
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d
	eb = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(d)+16))
	g = Fn5741(m, b+96, 5, ed<<1+124, bL<<25>>31+int32(uint32(bL)>>2)&7)
	a = m.M
	if g != 0 {
		goto an
	}
	dz = 129
ao:
	x = dz
	y = 0
b:
	dA = m.G1
	Fn5641(m, dA+20929, x, dA+2561)
	a = m.M
	z = d
	A = 0
	B = y
	C = g
e:
	dE = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dE {
		D = A
		E = B
		F = C
		goto k
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dF
	if dF != 0 {
		D = A
		E = B
		F = C
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	D = A
	E = B
	F = C
k:
	if F == 0 {
		goto l
	}
	dG = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dG {
		goto l
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dH
	if dH != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
l:
	if E == 0 {
		G = e
		l = D
		goto c
	}
	dI = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dI {
		G = e
		l = D
		goto c
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dJ
	if dJ != 0 {
		G = e
		l = D
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	G = e
	l = D
	goto c
f:
	dB = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dB {
		goto y
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dC
	if dC != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
y:
	dD = m.G1
	Fn5641(m, dD+20929, aS, dD+2561)
	a = m.M
	bm = 0
	if aD == bm {
		D = bm
		E = aE
		F = aF
		goto k
	}
	z = aD
	A = bm
	B = aE
	C = aF
	goto e
z:
	if 1073741823 < aX {
		d = aM
		goto j
	}
	bK = aX + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bK
	if bK != 0 {
		d = aM
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	d = aM
	goto j
al:
	bJ = m.Env.PyObject_Str(m, f)
	a = m.M
	if bJ != 0 {
		goto ap
	}
	aW = 0
	aS = 127
	X = f
	aD = aW
	aE = aW
	aF = aW
	goto f
am:
	bI = bH + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bI
	aX = bI
	aM = f
	goto z
ap:
	d9 = *(*int32)(unsafe.Add(a, uint32(f)))
	aX = d9
	aM = bJ
	goto z
an:
	k = m.Env.PyDict_New(m)
	a = m.M
	if k == 0 {
		dz = 133
		goto ao
	}
	bM = 0
	bN = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[70])))
	ef = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[71])))
	eg = m.Env.PyDict_SetItem(m, k, ee, ef)
	a = m.M
	if bM <= eg {
		goto aq
	}
	dn = 0
	do = bM
ar:
	dp = 0
	ah = k
	ai = 133
	aj = dp
	ak = dn
	al = do
	am = dp
A:
	dq = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dq {
		S = ai
		T = aj
		U = ak
		V = al
		W = am
		goto g
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dr
	if dr != 0 {
		S = ai
		T = aj
		U = ak
		V = al
		W = am
		goto g
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	S = ai
	T = aj
	U = ak
	V = al
	W = am
g:
	if T == 0 {
		as = S
		at = U
		au = V
		av = W
		goto m
	}
	an = S
	ao = T
	ap = U
	aq = V
	ar = W
B:
	ds = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ds {
		as = an
		at = ap
		au = aq
		av = ar
		goto m
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dt
	if dt != 0 {
		as = an
		at = ap
		au = aq
		av = ar
		goto m
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	as = an
	at = ap
	au = aq
	av = ar
m:
	if av == 0 {
		aA = as
		aB = at
		aC = au
		goto n
	}
	aw = as
	ax = at
	ay = au
	az = av
C:
	du = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < du {
		aA = aw
		aB = ax
		aC = ay
		goto n
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dv
	if dv != 0 {
		aA = aw
		aB = ax
		aC = ay
		goto n
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	aA = aw
	aB = ax
	aC = ay
n:
	if aB == 0 {
		aQ = aA
		aR = aC
		goto o
	}
	aN = aA
	aO = aB
	aP = aC
as:
	dw = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dw {
		aQ = aN
		aR = aP
		goto o
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dx
	if dx != 0 {
		aQ = aN
		aR = aP
		goto o
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	aQ = aN
	aR = aP
o:
	dy = m.G1
	Fn5641(m, dy+20929, aQ, dy+2561)
	a = m.M
	z = d
	A = 0
	B = aR
	C = g
	goto e
aq:
	bO = 0
	bP = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[72])))
	ei = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[73])))
	ej = m.Env.PyDict_SetItem(m, k, eh, ei)
	a = m.M
	if ej < bO {
		goto D
	}
	Z = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[74])))
	el = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[75])))
	em = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[76])))
	en = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[77])))
	c = Fn5639(m, Z+814504, ek, e, el, em, en)
	a = m.M
	if c == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = k
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aa {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aa + 1
	if aa == 1073741823 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aa
	if aa != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	bQ = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[76])))
	aZ = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[78])))
	ep = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, eo, aZ, ep)
	a = m.M
	if ab == 0 {
		goto at
	}
	bR = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bR {
		h = ab
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bR + 1
	h = ab
E:
	bU = 0
	bV = 144
	ac = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[79])))
	eu = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[75])))
	ev = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[76])))
	ew = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[80])))
	I = Fn5639(m, ac+814520, et, bU, eu, ev, ew)
	a = m.M
	if I != 0 {
		goto au
	}
	an = bV
	ao = h
	ap = 0
	aq = c
	ar = bU
	goto B
D:
	dn = bO
	do = 0
	goto ar
at:
	bS = m.Env.PyErr_Occurred(m)
	a = m.M
	if bS == 0 {
		goto F
	}
	eq = m.G13
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = m.Env.PyErr_GivenExceptionMatches(m, bS, er)
	a = m.M
	if es != 0 {
		goto av
	}
	x = 141
	y = c
	goto b
F:
	bT = Fn5644(m, aZ)
	a = m.M
	if bT != 0 {
		h = bT
		goto E
	}
	x = 141
	y = c
	goto b
av:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto F
au:
	J = Fn5742(m, c, I)
	a = m.M
	if J == 0 {
		an = bV
		ao = h
		ap = 0
		aq = c
		ar = I
		goto B
	}
	bW = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bW {
		goto G
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bX
	if bX != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
G:
	ex = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ey = m.G27
	if ex == ey {
		goto aw
	}
	o = 0
	K = h
	b2 = b + 64 | 4
	b3 = -2147483647
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	b4 = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ez
	p = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[82])))
	if p == 0 {
		ce = o
		cf = K
		cg = J
		goto ay
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b5 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = b5 + 1
az:
	q = m.Env.PyObject_Vectorcall(m, K, b2, b3, p)
	a = m.M
	if o == 0 {
		goto q
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b6 {
		goto q
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b7
	if b7 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
q:
	b8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b8 {
		goto H
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b9
	if b9 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
H:
	ca = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ca {
		goto I
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cb
	if cb != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
I:
	cc = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cc {
		goto J
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cd
	if cd != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
J:
	if q != 0 {
		goto aA
	}
	a2 = 0
	ce = a2
	cf = a2
	cg = a2
ay:
	ba = ce
	bb = 141
	bc = cf
	bd = cg
	be = 0
aB:
	if ba == 0 {
		S = bb
		T = bc
		U = bd
		V = c
		W = be
		goto g
	}
	ah = ba
	ai = bb
	aj = bc
	ak = bd
	al = c
	am = be
	goto A
aw:
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bY {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bY + 1
aC:
	bZ = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < bZ {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = bZ + 1
aD:
	b0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b0 {
		goto K
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b1
	if b1 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
K:
	o = a1
	K = a0
	b2 = b + 64
	b3 = 2
	goto ax
aE:
	eR = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[83])))
	bf = *(*int32)(unsafe.Add(a, uint32(e)+8))
	eS = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(eS)+76))
	if cM == 0 {
		goto aF
	}
	eT = m.T0[cM].(func(*base.Module, int32, int32, int32) int32)(m, bf, cL, t)
	a = m.M
	cN = eT
aG:
	if 0 <= cN {
		goto aH
	}
	aS = 146
	X = t
	aD = d
	aE = c
	aF = g
	goto f
aA:
	eA = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[84])))
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	eB = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(eB)+76))
	if ci == 0 {
		goto aI
	}
	eC = m.T0[ci].(func(*base.Module, int32, int32, int32) int32)(m, a3, ch, q)
	a = m.M
	cj = eC
aJ:
	if 0 <= cj {
		goto aK
	}
	aS = 141
	X = q
	aD = d
	aE = c
	aF = g
	goto f
aI:
	eD = m.Env.PyObject_SetAttr(m, a3, ch, q)
	a = m.M
	cj = eD
	goto aJ
aK:
	ck = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ck {
		goto L
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cl
	if cl != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
L:
	cm = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[76])))
	a4 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[85])))
	eF = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, eE, a4, eF)
	a = m.M
	if ad == 0 {
		goto aL
	}
	cn = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cn {
		i = ad
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = cn + 1
	i = ad
M:
	cq = 150
	a5 = 0
	ae = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[79])))
	eK = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[75])))
	eL = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[76])))
	eM = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[86])))
	L = Fn5639(m, ae+814536, eJ, a5, eK, eL, eM)
	a = m.M
	if L == a5 {
		aw = cq
		ax = a5
		ay = c
		az = i
		goto C
	}
	N = Fn5742(m, c, L)
	a = m.M
	if N != 0 {
		goto aM
	}
	aw = cq
	ax = L
	ay = c
	az = i
	goto C
aL:
	co = m.Env.PyErr_Occurred(m)
	a = m.M
	if co == 0 {
		goto N
	}
	eG = m.G13
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = m.Env.PyErr_GivenExceptionMatches(m, co, eH)
	a = m.M
	if eI != 0 {
		goto aN
	}
	x = 146
	y = c
	goto b
N:
	cp = Fn5644(m, a4)
	a = m.M
	if cp != 0 {
		i = cp
		goto M
	}
	x = 146
	y = c
	goto b
aN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto N
aM:
	cr = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cr {
		goto O
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cs
	if cs != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
O:
	eN = *(*int32)(unsafe.Add(a, uint32(i)+4))
	eO = m.G27
	if eN == eO {
		goto aO
	}
	r = 0
	O = i
	cx = b + 64 | 4
	cy = -2147483647
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = N
	a8 = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eQ
	s = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[87])))
	if s == 0 {
		cI = N
		cJ = r
		cK = O
		goto aQ
	}
	cz = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cz {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = cz + 1
aR:
	t = m.Env.PyObject_Vectorcall(m, O, cx, cy, s)
	a = m.M
	if r == 0 {
		goto r
	}
	cA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cA {
		goto r
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cB
	if cB != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
r:
	cC = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cC {
		goto P
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cD
	if cD != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
P:
	cE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cE {
		goto Q
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cF
	if cF != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Q:
	cG = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cG {
		goto R
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cH
	if cH != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
R:
	if t != 0 {
		goto aE
	}
	a9 = 0
	cI = a9
	cJ = a9
	cK = a9
aQ:
	ba = cI
	bb = 146
	bc = cJ
	bd = 0
	be = cK
	goto aB
aO:
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < ct {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = ct + 1
aS:
	cu = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < cu {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = cu + 1
aT:
	cv = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cv {
		goto S
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cw
	if cw != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
S:
	r = a7
	O = a6
	cx = b + 64
	cy = 2
	goto aP
aF:
	eU = m.Env.PyObject_SetAttr(m, bf, cL, t)
	a = m.M
	cN = eU
	goto aG
aH:
	cO = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cO {
		goto T
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cP
	if cP != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
T:
	cQ = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[76])))
	bg = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[85])))
	eW = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, eV, bg, eW)
	a = m.M
	if af == 0 {
		goto aU
	}
	cR = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cR {
		j = af
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = cR + 1
	j = af
U:
	cU = 0
	ag = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[79])))
	e1 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[75])))
	e2 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[76])))
	e3 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[88])))
	P = Fn5639(m, ag+814552, e0, cU, e1, e2, e3)
	a = m.M
	if P != 0 {
		goto aV
	}
	aN = 156
	aO = j
	aP = c
	goto as
aU:
	cS = m.Env.PyErr_Occurred(m)
	a = m.M
	if cS == 0 {
		goto V
	}
	eX = m.G13
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	eZ = m.Env.PyErr_GivenExceptionMatches(m, cS, eY)
	a = m.M
	if eZ != 0 {
		goto aW
	}
	x = 152
	y = c
	goto b
V:
	cT = Fn5644(m, bg)
	a = m.M
	if cT != 0 {
		j = cT
		goto U
	}
	x = 152
	y = c
	goto b
aW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto V
aV:
	Q = Fn5742(m, c, P)
	a = m.M
	if Q == 0 {
		ah = P
		ai = 156
		aj = 0
		ak = j
		al = c
		am = cU
		goto A
	}
	cV = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cV {
		goto W
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cW
	if cW != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
W:
	e4 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	e5 = m.G27
	if e4 == e5 {
		goto aX
	}
	R = j
	c1 = b + 64 | 4
	u = 0
	c2 = -2147483647
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Q
	bj = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e7
	v = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[87])))
	if v == 0 {
		dc = Q
		dd = R
		de = u
		goto aZ
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c3 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = c3 + 1
a0:
	w = m.Env.PyObject_Vectorcall(m, R, c1, c2, v)
	a = m.M
	if u == 0 {
		goto s
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c4 {
		goto s
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c5
	if c5 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
s:
	c6 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < c6 {
		goto X
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = c7
	if c7 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
X:
	c8 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c8 {
		goto Y
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c9
	if c9 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Y:
	da = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < da {
		goto Z
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = db
	if db != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
Z:
	if w != 0 {
		goto a1
	}
	bk = 0
	dc = bk
	dd = bk
	de = bk
aZ:
	S = 152
	T = dc
	U = dd
	V = c
	W = de
	goto g
aX:
	bh = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cX = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < cX {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = cX + 1
a2:
	cY = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < cY {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = cY + 1
a3:
	cZ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cZ {
		goto aa
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c0
	if c0 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aa:
	R = bh
	c1 = b + 64
	u = bi
	c2 = 2
	goto aY
a1:
	e8 = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[89])))
	bl = *(*int32)(unsafe.Add(a, uint32(e)+8))
	e9 = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(e9)+76))
	if dg == 0 {
		goto a4
	}
	fa = m.T0[dg].(func(*base.Module, int32, int32, int32) int32)(m, bl, df, w)
	a = m.M
	dh = fa
a5:
	if 0 <= dh {
		goto a6
	}
	aS = 152
	X = w
	aD = d
	aE = c
	aF = g
	goto f
a4:
	fb = m.Env.PyObject_SetAttr(m, bl, df, w)
	a = m.M
	dh = fb
	goto a5
a6:
	di = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < di {
		goto ab
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dj
	if dj != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ab:
	dk = m.G5
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < dl {
		z = d
		A = dk
		B = c
		C = g
		goto e
	}
	dm = m.G5
	*(*int32)(unsafe.Add(a, uint32(dm))) = dl + 1
	z = d
	A = dm
	B = c
	C = g
	goto e
}
func Fn6887(m *base.Module, l0 int32) int32 {
	a := m.M
	var eg, b, bK, aC, bL, eh, bM, bN, aa, ei, ej, bO, bP, bQ, bR, bS int32
	var bT, c, aD, bU, ek, bV, K, bW, el, em, en, eo, ep, eq, er, bX int32
	var bY, bZ, aE, b0, b1, es, b2, bb, b3, et, eu, ev, b4, ew, b5, b6 int32
	var ex, d, bc, b7, ey, ez, b8, b9, eA, bd, eB, ab, ca, cb, eC, eD int32
	var eE, cc, r, eF, cd, eG, ce, eH, eI, s, be, cf, cg, eJ, eK, bf int32
	var bg, ch, ci, cj, ck, L, cl, ac, cm, o, cn, co, cp, cq, aF, eL int32
	var eM, eN, eO, cr, cs, ct, cu, cv, cw, t, bh, cx, cy, eP, eQ, eR int32
	var ad, eS, eT, eU, eV, v, ae, cz, cA, cB, eW, bi, eX, af, cC, cD int32
	var eY, eZ, e0, cE, z, cF, cG, cH, cI, N, k, cJ, e1, e2, A, e3 int32
	var cK, e4, e5, e6, e7, e8, e9, f, bj, cL, cM, cN, B, fa, fb, fc int32
	var fd, fe, ff, fg, cO, bk, cP, cQ, fh, cR, fi, bl, fj, fk, bm, fl int32
	var fm, bn, cS, cT, fn, ag, C, bo, cU, cV, bp, u, cW, cX, fo, cY int32
	var fp, cZ, fq, fr, w, fs, bq, ft, br, c0, c1, aG, c2, aH, aI, aJ int32
	var aK, bs, bt, bu, bv, bw, c3, fu, bx, fv, ah, c4, c5, fw, fx, fy int32
	var c6, p, c7, c8, c9, da, fz, fA, fB, fC, O, by, db, dc, dd, de int32
	var df, fD, fE, l, dg, dh, di, ai, fF, fG, n, fH, x, dj, fI, fJ int32
	var fK, bz, fL, dk, fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX int32
	var fY, aj, dl, y, fZ, f0, f1, q, dm, bA, f2, f3, f4, f5, f6, dn int32
	var do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, f7, ak, dA, bB int32
	var dB, dC, dD, f8, f9, al, am, dE, dF, bC, bD, dG, dH, D, an, aL int32
	var aM, ao, dI, dJ, dK, dL, bE, dM, dN, bF, bG, bH, dO, aN, aO, aP int32
	var aQ, aR, dP, dQ, ap, aq, ar, as, at, dR, dS, dT, dU, aS, dV, dW int32
	var dX, aT, aU, aV, aW, aX, P, Q, R, S, T, dY, dZ, au, av, aw int32
	var ax, ay, az, aA, aY, aZ, a0, a1, a2, a3, a4, d0, d1, E, F, G int32
	var H, I, J, d2, d3, U, V, W, e, g, h, i, j, a5, d4, d5 int32
	var d6, a6, a7, a8, a9, ba, bI, bJ, aB, X, Y, Z, d7, d8, d9, ea int32
	var eb, ec, ed, ee int32
	var ef int64
	_, _, _, _, _ = ei, en, ev, e6, fK
	eg = m.G0
	b = eg - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	bK = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[90])))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[91])))
	if bL < 1 {
		goto w
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aC)+16))
	if eh != 16 {
		goto w
	}
	bM = m.G1
	bN = bL + -1
	*(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[91]))) = bN
	aa = *(*int32)(unsafe.Add(a, uint32(bM+959348+bN<<2)+1504))
	ef = 0
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = ef
	*(*int64)(unsafe.Add(a, uint32(aa))) = ef
	ei = m.Env.PyObject_Init(m, aa, aC)
	a = m.M
	m.Env.PyObject_GC_Track(m, aa)
	a = m.M
	c = aa
af:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aD
	bU = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bU {
		bV = aD
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bU + 1
	ek = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bV = ek
ag:
	K = *(*int32)(unsafe.Add(a, uint32(bV)+16))
	if K != 0 {
		goto ah
	}
	bW = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bW + 48853
	el = m.G11
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = m.Env.PyErr_Format(m, em, bW+61685, b)
	a = m.M
ai:
	U = c
	V = 466
	W = 0
b:
	e = b
	g = U
	h = 0
	i = V
	j = W
a:
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+60))
	if a5 == 0 {
		goto f
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < d4 {
		goto f
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = d5
	if d5 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
f:
	d6 = m.G1
	Fn6726(m, d6+9330, i, d6+1482)
	a = m.M
	a6 = 0
	a7 = e
	a8 = g
	a9 = h
	ba = j
g:
	bI = a6
	bJ = a7
	aB = a8
	X = 0
	Y = a9
	Z = ba
x:
	if Z == 0 {
		goto h
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < d7 {
		goto h
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = d8
	if d8 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
h:
	if X == 0 {
		goto i
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < d9 {
		goto i
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ea
	if ea != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
i:
	if Y == 0 {
		goto j
	}
	eb = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eb {
		goto j
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ec
	if ec != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
j:
	ed = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ed {
		goto y
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = ee
	if ee != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
y:
	m.G0 = bJ + 96
	return bI
w:
	ej = *(*int32)(unsafe.Add(a, uint32(aC)+152))
	bO = m.T0[ej].(func(*base.Module, int32, int32) int32)(m, aC, 0)
	a = m.M
	if bO != 0 {
		c = bO
		goto af
	}
	bP = 465
	bQ = 0
	bR = m.G5
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < bS {
		U = bR
		V = bP
		W = bQ
		goto b
	}
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(bT))) = bS + 1
	U = bT
	V = bP
	W = bQ
	goto b
ah:
	eo = m.G22
	if K == eo {
		goto z
	}
	ep = m.G21
	if K == ep {
		goto z
	}
	eq = m.G5
	if K != eq {
		goto aj
	}
z:
	er = m.G22
	bZ = base.B2i32(K == er)
ak:
	aE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bZ == 0 {
		goto al
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(aE)+16))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < b1 {
		b2 = aE
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = b1 + 1
	es = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b2 = es
am:
	b6 = b2 + 16
an:
	ex = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(b6)))
	bc = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[92])))
	b7 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < b7 {
		b8 = bc
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = b7 + 1
	ey = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[92])))
	b8 = ez
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b8
	b9 = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[93])))
	bd = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[94])))
	eB = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, eA, bd, eB)
	a = m.M
	if ab == 0 {
		goto ap
	}
	ca = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ca {
		r = ab
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = ca + 1
	r = ab
A:
	eF = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[95])))
	eG = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(eG)+72))
	if ce == 0 {
		goto aq
	}
	eH = m.T0[ce].(func(*base.Module, int32, int32) int32)(m, r, cd)
	a = m.M
	s = eH
ar:
	if s != 0 {
		goto as
	}
	be = 0
	P = r
	Q = be
	R = be
	S = 468
	T = be
k:
	dY = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dY {
		au = b
		av = c
		aw = Q
		ax = R
		ay = S
		az = d
		aA = T
		goto l
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dZ
	if dZ != 0 {
		au = b
		av = c
		aw = Q
		ax = R
		ay = S
		az = d
		aA = T
		goto l
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	au = b
	av = c
	aw = Q
	ax = R
	ay = S
	az = d
	aA = T
l:
	if aA == 0 {
		E = au
		F = av
		G = aw
		H = ax
		I = ay
		J = az
		goto m
	}
	aY = au
	aZ = av
	a0 = aw
	a1 = ax
	a2 = ay
	a3 = az
	a4 = aA
at:
	d0 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < d0 {
		E = aY
		F = aZ
		G = a0
		H = a1
		I = a2
		J = a3
		goto m
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = d1
	if d1 != 0 {
		E = aY
		F = aZ
		G = a0
		H = a1
		I = a2
		J = a3
		goto m
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	E = aY
	F = aZ
	G = a0
	H = a1
	I = a2
	J = a3
m:
	if G == 0 {
		e = E
		g = F
		h = H
		i = I
		j = J
		goto a
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < d2 {
		e = E
		g = F
		h = H
		i = I
		j = J
		goto a
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = d3
	if d3 != 0 {
		e = E
		g = F
		h = H
		i = I
		j = J
		goto a
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	e = E
	g = F
	h = H
	i = I
	j = J
	goto a
aj:
	bX = 0
	bY = m.Env.PyObject_IsTrue(m, K)
	a = m.M
	if bX <= bY {
		bZ = bY
		goto ak
	}
	U = c
	V = 466
	W = bX
	goto b
al:
	bb = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	if bb == 0 {
		b3 = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = b3 + 61007
		et = m.G11
		eu = *(*int32)(unsafe.Add(a, uint32(et)))
		ev = m.Env.PyErr_Format(m, eu, b3+61685, b+16)
		a = m.M
		goto ai
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < b4 {
		b5 = aE
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = b4 + 1
	ew = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b5 = ew
au:
	b6 = b5 + 12
	goto an
B:
	U = c
	V = 468
	W = d
	goto b
ap:
	cb = m.Env.PyErr_Occurred(m)
	a = m.M
	if cb == 0 {
		goto av
	}
	eC = m.G13
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = m.Env.PyErr_GivenExceptionMatches(m, cb, eD)
	a = m.M
	if eE == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
av:
	cc = Fn6733(m, bd)
	a = m.M
	if cc == 0 {
		goto B
	}
	r = cc
	goto A
aq:
	eI = m.Env.PyObject_GetAttr(m, r, cd)
	a = m.M
	s = eI
	goto ar
as:
	cf = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cf {
		goto C
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cg
	if cg != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
C:
	eJ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	eK = m.G27
	if eJ == eK {
		goto aw
	}
	L = 0
	cl = b + 68
	ac = s
	cm = -2147483647
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	o = Fn6723(m, ac, cl, cm)
	a = m.M
	if L == 0 {
		goto n
	}
	cn = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cn {
		goto n
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = co
	if co != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
n:
	cp = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cp {
		goto D
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cq
	if cq != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
D:
	aF = 0
	if o != 0 {
		goto ay
	}
	e = b
	g = c
	h = aF
	i = 468
	j = d
	goto a
aw:
	bf = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < ch {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = ch + 1
az:
	ci = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ci {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = ci + 1
aA:
	cj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cj {
		goto E
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ck
	if ck != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
E:
	L = bg
	cl = b + 64
	ac = bf
	cm = 2
	goto ax
ay:
	eL = m.G22
	if o == eL {
		goto F
	}
	eM = m.G21
	if o == eM {
		goto F
	}
	eN = m.G5
	if o != eN {
		goto aB
	}
F:
	eO = m.G22
	cu = base.B2i32(o == eO)
aC:
	cv = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cv {
		goto G
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cw
	if cw != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
G:
	if cu == 0 {
		goto aD
	}
	t = m.Env.PyDict_New(m)
	a = m.M
	if t != 0 {
		goto aE
	}
	e = b
	g = c
	h = aF
	i = 470
	j = d
	goto a
o:
	if aT == 0 {
		au = b
		av = c
		aw = aU
		ax = aV
		ay = aW
		az = d
		aA = aX
		goto l
	}
	P = aT
	Q = aU
	R = aV
	S = aW
	T = aX
	goto k
H:
	dW = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dW {
		goto I
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = dX
	if dX != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
I:
	aT = dR
	aU = dS
	aV = dV
	aW = dT
	aX = dU
	goto o
c:
	at = 0
	if as == at {
		aT = ap
		aU = at
		aV = at
		aW = aq
		aX = ar
		goto o
	}
	dR = ap
	dS = at
	dT = aq
	dU = ar
	aS = as
	dV = at
	goto H
J:
	dP = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dP {
		ap = aN
		aq = aP
		ar = aQ
		as = aR
		goto c
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dQ
	if dQ != 0 {
		ap = aN
		aq = aP
		ar = aQ
		as = aR
		goto c
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	ap = aN
	aq = aP
	ar = aQ
	as = aR
	goto c
p:
	dO = 0
	aN = dO
	aO = bF
	aP = bG
	aQ = bH
	aR = dO
	goto J
K:
	de = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < de {
		goto L
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = df
	if df != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
L:
	Fn6709(m, B)
	a = m.M
	fD = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[96])))
	l = m.Env.PyUnicode_Join(m, fE, k)
	a = m.M
	if l != 0 {
		goto aF
	}
	dg = 0
	aT = dd
	aU = dg
	aV = dg
	aW = 479
	aX = k
	goto o
M:
	dd = 0
	goto K
aG:
	c3 = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[93])))
	bx = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[97])))
	fv = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, fu, bx, fv)
	a = m.M
	if ah == 0 {
		goto aH
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < c4 {
		p = ah
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = c4 + 1
	p = ah
N:
	c7 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+52))
	c9 = *(*int32)(unsafe.Add(a, uint32(c7)+56))
	if c9 == 0 {
		goto O
	}
	da = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	if da == 0 {
		goto O
	}
	fz = m.T0[da].(func(*base.Module, int32, int32) int32)(m, p, d)
	a = m.M
	O = fz
P:
	if O != 0 {
		goto aI
	}
	bF = p
	bG = 485
	bH = 0
	goto p
Q:
	if bt == 0 {
		ap = bs
		aq = bu
		ar = bv
		as = bw
		goto c
	}
	aN = bs
	aO = bt
	aP = bu
	aQ = bv
	aR = bw
	goto J
aB:
	cr = 0
	cs = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if cr <= cs {
		cu = cs
		goto aC
	}
	ct = 0
	bs = cr
	bt = o
	bu = 468
	bv = ct
	bw = ct
	goto Q
aD:
	cB = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[93])))
	bi = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[97])))
	eX = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, eW, bi, eX)
	a = m.M
	if af == 0 {
		goto aJ
	}
	cC = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cC {
		z = af
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = cC + 1
	z = af
R:
	cF = 0
	cG = m.Env.PySequence_Contains(m, z, d)
	a = m.M
	if cF <= cG {
		goto aK
	}
	aY = b
	aZ = c
	a0 = cF
	a1 = 0
	a2 = 477
	a3 = d
	a4 = z
	goto at
aE:
	bh = 0
	cx = 470
	cy = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[98])))
	eQ = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[99])))
	eR = m.Env.PyDict_SetItem(m, t, eP, eQ)
	a = m.M
	if eR < bh {
		bF = t
		bG = cx
		bH = bh
		goto p
	}
	ad = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[100])))
	eT = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[101])))
	eU = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[93])))
	eV = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[102])))
	v = Fn6721(m, ad+830376, eS, c, eT, eU, eV)
	a = m.M
	if v == 0 {
		bF = t
		bG = cx
		bH = bh
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(v)+76)) = t
	ae = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ae {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ae + 1
	if ae == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ae
	if ae != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
q:
	cz = 0
	cA = *(*int32)(unsafe.Add(a, uint32(v)))
	if !(cA <= 1073741823) {
		bI = v
		bJ = b
		aB = c
		X = v
		Y = cz
		Z = d
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = cA + 1
	bI = v
	bJ = b
	aB = c
	X = v
	Y = cz
	Z = d
	goto x
aJ:
	cD = m.Env.PyErr_Occurred(m)
	a = m.M
	if cD == 0 {
		goto S
	}
	eY = m.G13
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = m.Env.PyErr_GivenExceptionMatches(m, cD, eZ)
	a = m.M
	if e0 != 0 {
		goto aL
	}
	e = b
	g = c
	h = aF
	i = 477
	j = d
	goto a
S:
	cE = Fn6733(m, bi)
	a = m.M
	if cE != 0 {
		z = cE
		goto R
	}
	e = b
	g = c
	h = aF
	i = 477
	j = d
	goto a
aL:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto S
aK:
	cH = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cH {
		goto T
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cI
	if cI != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
T:
	if cG != 0 {
		goto aG
	}
	N = 0
	k = m.Env.PyList_New(m, N)
	a = m.M
	if k == N {
		aH = N
		aI = N
		aJ = N
		aK = N
		goto r
	}
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cJ
	e1 = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[97])))
	A = Fn6722(m, e2)
	a = m.M
	if A != 0 {
		goto aM
	}
	bj = 0
U:
	cL = 0
	aH = cJ
	aI = cL
	aJ = cL
	aK = bj
r:
	Fn6709(m, aJ)
	a = m.M
	bs = aH
	bt = aI
	bu = 479
	bv = k
	bw = aK
	goto Q
aN:
	cM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cM {
		goto V
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cN
	if cN != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
V:
	B = 0
aO:
	fa = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if fa == 0 {
		goto aP
	}
	fb = *(*int32)(unsafe.Add(a, uint32(b)+88))
	fc = m.Env.PyDict_Size(m, f)
	a = m.M
	if fb == fc {
		goto aQ
	}
	fd = m.G1
	fe = m.G6
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	m.Env.PyErr_SetString(m, ff, fd+48271)
	a = m.M
	ag = -1
	C = 0
d:
	switch ag + 1 {
	case 0:
		aH = C
		aI = f
		aJ = B
		aK = 0
		goto r
	case 1:
		dd = C
		goto K
	default:
		u = C
	}
e:
	if B == 0 {
		goto s
	}
	cW = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cW {
		goto s
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cX
	if cX != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
s:
	fo = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[103])))
	fp = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(fp)+72))
	if cZ == 0 {
		goto aR
	}
	fq = m.T0[cZ].(func(*base.Module, int32, int32) int32)(m, u, cY)
	a = m.M
	w = fq
aS:
	if w != 0 {
		goto aT
	}
	c2 = 0
aU:
	aH = c2
	aI = f
	aJ = u
	aK = 0
	goto r
aM:
	e3 = m.G5
	if A == e3 {
		cK = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = cK + 13849
		e4 = m.G4
		e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
		e6 = m.Env.PyErr_Format(m, e5, cK+122409, b+32)
		a = m.M
		e7 = m.G5
		bj = e7
		goto U
	}
	e8 = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[104])))
	f = Fn6890(m, A, e9, b+88, b+84)
	a = m.M
	if f != 0 {
		goto aN
	}
	bj = A
	goto U
W:
	*(*int32)(unsafe.Add(a, uint32(bp))) = cV + 1
	u = bp
	goto e
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bl + 1
	bo = *(*int32)(unsafe.Add(a, uint32(f+16+bl<<2)))
	cU = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741824 <= cU {
		u = bo
		goto e
	}
	cV = cU
	bp = bo
	goto W
aP:
	cR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fi = m.G29
	if cR != fi {
		goto aW
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b)+92))
	fj = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bl < fj {
		goto aV
	}
	goto M
aQ:
	fg = m.Env.PyDict_Next(m, f, b+92, b+64, b+52)
	a = m.M
	if fg == 0 {
		cO = 0
		ag = cO
		C = cO
		goto d
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cP = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < cP {
		ag = 1
		C = bk
		goto d
	}
	cQ = 1
	*(*int32)(unsafe.Add(a, uint32(bk))) = cP + cQ
	fh = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ag = cQ
	C = fh
	goto d
aW:
	fk = m.G28
	if cR != fk {
		goto aX
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b)+92))
	fl = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if fl <= bm {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bm + 1
	fm = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(fm+bm<<2)))
	cS = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741824 <= cS {
		u = bn
		goto e
	}
	cV = cS
	bp = bn
	goto W
aX:
	cT = m.Env.PyIter_Next(m, f)
	a = m.M
	if cT != 0 {
		u = cT
		goto e
	}
	fn = Fn6834(m)
	a = m.M
	ag = fn
	C = 0
	goto d
aR:
	fr = m.Env.PyObject_GetAttr(m, u, cY)
	a = m.M
	w = fr
	goto aS
aT:
	fs = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if fs <= bq {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = bq + 1
	ft = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(ft+bq<<2))) = w
	aG = 0
t:
	if aG == 0 {
		B = u
		goto aO
	}
	c2 = w
	goto aU
aY:
	br = m.Env.PyList_Append(m, k, w)
	a = m.M
	c0 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < c0 {
		aG = br
		goto t
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = c1
	if c1 != 0 {
		aG = br
		goto t
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	aG = br
	goto t
X:
	U = c
	V = 485
	W = d
	goto b
aH:
	c5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c5 == 0 {
		goto aZ
	}
	fw = m.G13
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	fy = m.Env.PyErr_GivenExceptionMatches(m, c5, fx)
	a = m.M
	if fy == 0 {
		goto X
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aZ:
	c6 = Fn6733(m, bx)
	a = m.M
	if c6 == 0 {
		goto X
	}
	p = c6
	goto N
O:
	if c8 == 0 {
		goto a0
	}
	fA = *(*int32)(unsafe.Add(a, uint32(c8)+12))
	if fA != 0 {
		fB = Fn6888(m, p, d)
		a = m.M
		O = fB
		goto P
	}
a0:
	fC = Fn6889(m, p, d)
	a = m.M
	O = fC
	goto P
aI:
	by = 0
	db = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < db {
		a6 = O
		a7 = b
		a8 = c
		a9 = by
		ba = d
		goto g
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dc
	if dc != 0 {
		a6 = O
		a7 = b
		a8 = c
		a9 = by
		ba = d
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	a6 = O
	a7 = b
	a8 = c
	a9 = by
	ba = d
	goto g
aF:
	dh = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dh {
		goto Y
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = di
	if di != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Y:
	ai = 480
	fF = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[105])))
	n = Fn6722(m, fG)
	a = m.M
	if n == 0 {
		e = b
		g = c
		h = l
		i = ai
		j = d
		goto a
	}
	fH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = *(*int32)(unsafe.Add(a, uint32(fH)+12))
	if x != 0 {
		goto a1
	}
	dj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dj + 61007
	fI = m.G11
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	fK = m.Env.PyErr_Format(m, fJ, dj+61685, b+48)
	a = m.M
a2:
	dl = 0
	P = n
	Q = dl
	R = l
	S = 481
	T = dl
	goto k
Z:
	fZ = m.G5
	if l != fZ {
		q = l
		goto a3
	}
	f0 = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[106])))
	q = f1
a3:
	dm = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dm {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = dm + 1
a4:
	bA = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f2
	f3 = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f3
	f4 = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f4
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	f5 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	f6 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	dn = f5 + f6 + 124
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(q)+16))
	dp = 25
	dq = 31
	dr = 2
	ds = 7
	dt = *(*int32)(unsafe.Add(a, uint32(y)+16))
	du = do<<(uint(dp)%32)>>(uint(dq)%32) + int32(uint32(do)>>(uint(dr)%32))&ds | (dt<<(uint(dp)%32)>>(uint(dq)%32) + int32(uint32(dt)>>(uint(dr)%32))&ds)
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = du
	dv = Fn6833(m, b+64, 5, dn, du)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dv
	if dv != 0 {
		goto a5
	}
	dR = n
	dS = q
	dT = 481
	dU = 0
	aS = y
	dV = l
	goto H
a1:
	bz = *(*int32)(unsafe.Add(a, uint32(x)+4))
	fL = m.G26
	if bz != fL {
		goto a6
	}
	dk = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dk {
		y = x
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = dk + 1
	fM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fN = *(*int32)(unsafe.Add(a, uint32(fM)+12))
	aj = fN
u:
	if aj != 0 {
		y = aj
		goto Z
	}
	goto a2
a6:
	fO = m.G24
	if bz == fO {
		fP = m.G24
		fQ = *(*int32)(unsafe.Add(a, uint32(fP)+44))
		fR = m.T0[fQ].(func(*base.Module, int32) int32)(m, x)
		a = m.M
		aj = fR
		goto u
	}
	fS = m.G25
	if bz == fS {
		fT = m.G25
		fU = *(*int32)(unsafe.Add(a, uint32(fT)+44))
		fV = m.T0[fU].(func(*base.Module, int32) int32)(m, x)
		a = m.M
		aj = fV
		goto u
	}
	fW = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[110])))
	fY = m.Env.PyObject_Format(m, x, fX)
	a = m.M
	aj = fY
	goto u
a5:
	dw = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dw {
		goto aa
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dx
	if dx != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aa:
	dy = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dy {
		goto ab
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dz
	if dz != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ab:
	f7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ak = Fn6891(m, b+60, f7)
	a = m.M
	if ak == 0 {
		dA = 0
		P = n
		Q = dA
		R = l
		S = 483
		T = dA
		goto k
	}
	bB = *(*int32)(unsafe.Add(a, uint32(b)+60))
	dB = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < dB {
		goto ac
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = dC
	if dC != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
ac:
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dD
	f8 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	f9 = m.G27
	if f8 == f9 {
		goto a7
	}
	D = n
	an = dD
	aL = b + 56
	aM = -2147483647
v:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ak
	ao = Fn6723(m, D, aL, aM)
	a = m.M
	Fn6709(m, an)
	a = m.M
	dI = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dI {
		goto ad
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dJ
	if dJ != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ad:
	dK = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dK {
		goto ae
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dL
	if dL != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ae:
	if ao == 0 {
		e = b
		g = c
		h = l
		i = ai
		j = d
		goto a
	}
	bE = 0
	Fn6759(m, ao, bE, bE, bE)
	a = m.M
	dM = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dM {
		e = b
		g = c
		h = l
		i = ai
		j = d
		goto a
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dN
	if dN != 0 {
		e = b
		g = c
		h = l
		i = ai
		j = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	e = b
	g = c
	h = l
	i = ai
	j = d
	goto a
a7:
	al = *(*int32)(unsafe.Add(a, uint32(n)+8))
	am = *(*int32)(unsafe.Add(a, uint32(n)+12))
	dE = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dE {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = dE + 1
a8:
	dF = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dF {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = dF + 1
a9:
	bC = 2
	bD = b + 52
	dG = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dG {
		D = al
		an = am
		aL = bD
		aM = bC
		goto v
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dH
	if dH != 0 {
		D = al
		an = am
		aL = bD
		aM = bC
		goto v
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	D = al
	an = am
	aL = bD
	aM = bC
	goto v
}
func Fn7746(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aQ, cm, b, cn, c, g, n, aR, co, cp, o, aS, p, q, r, aT int32
	var aU, s, t, aV, cq, aW, aX, cr, cs, u, aY, v, aZ, ct, a0, cu int32
	var cv, cw, w, a1, cx, x, a2, cy, y, a3, cz, z, a4, cA, A, a5 int32
	var cB, B, a6, cC, C, a7, cD, D, a8, cE, E, a9, cF, F, ba, cG int32
	var G, bb, cH, H, bc, cI, I, bd, cJ, J, be, cK, cL, bf, cM, cN int32
	var cO, K, bg, cP, L, bh, cQ, N, bi, cR, O, bj, cS, P, bk, cT int32
	var Q, bl, cU, R, bm, cV, S, bn, cW, T, bo, cX, U, bp, cY, V int32
	var bq, cZ, W, br, c0, X, bs, c1, Y, bt, c2, Z, bu, c3, aa, bv int32
	var c4, ab, bw, c5, ac, bx, c6, ad, by, bz, bA, ae, af, c7, bB, bC int32
	var ag, d, e, c8, c9, da, db, bD, h, bE, dc, ah, bF, dd, ai, bG int32
	var de, aj, bH, df, ak, bI, dg, al, bJ, dh, am, bK, di, an, bL, dj int32
	var ao, bM, dk, ap, bN, dl, aq, bO, dm, ar, bP, dn, as, bQ, do, at int32
	var bR, dp, au, bS, dq, dr, bT, ds, dt, du, av, bU, dv, aw, bV, dw int32
	var ax, bW, dx, ay, bX, dy, az, bY, dz, aA, bZ, dA, aB, b0, dB, aC int32
	var b1, dC, aD, b2, dD, aE, b3, dE, aF, b4, dF, aG, b5, dG, aH, b6 int32
	var dH, aI, b7, dI, aJ, b8, dJ, aK, b9, dK, aL, ca, dL, aM, cb, dM int32
	var aN, cc, i, dN, dO, dP, dQ, cd, dR, aO, j, ce, cf, dS, cg, f int32
	var k, dT, dU, dV, aP, l, ch, ci, cj, ck, cl int32
	_, _ = dP, dV
	aQ = 0
	cm = m.G0
	b = cm - 352
	m.G0 = b
	base.MemoryFill(m, b+208, aQ, int32(140))
	cn = m.G1
	base.MemoryCopy(m, b+64, cn+843568, int32(144))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == aQ {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g < 0 {
		goto c
	}
	if g == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto j
	default:
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 69320
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 122704
	dN = m.G10
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = m.Env.PyErr_Format(m, dO, i+122245, b)
	a = m.M
c:
	aP = 0
l:
	l = *(*int32)(unsafe.Add(a, uint32(b+208+aP)))
	if l == 0 {
		goto d
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ch {
		goto d
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ci
	if ci != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
d:
	cj = aP + 4
	if cj != 140 {
		aP = cj
		goto l
	}
	ck = m.G1
	Fn7562(m, ck+69279, 1162, ck+2283)
	a = m.M
	cl = 0
m:
	m.G0 = b + 352
	return cl
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 69320
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 122704
	dT = m.G10
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = m.Env.PyErr_Format(m, dU, k+122245, b+32)
	a = m.M
	goto c
n:
	f = d + 2
	goto a
o:
	f = d + 3
	goto a
b:
	dQ = m.G5
	cd = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < cd {
		goto p
	}
	dR = m.G5
	*(*int32)(unsafe.Add(a, uint32(dR))) = cd + 1
p:
	aO = 0
q:
	j = *(*int32)(unsafe.Add(a, uint32(b+208+aO)))
	if j == 0 {
		goto e
	}
	ce = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ce {
		goto e
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cf
	if cf != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
e:
	dS = m.G5
	cg = aO + 4
	if cg != 140 {
		aO = cg
		goto q
	}
	cl = dS
	goto m
f:
	if l2 != 1 {
		goto k
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	bE = *(*int32)(unsafe.Add(a, uint32(h)))
	if bE < 1073741824 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = h
h:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bF {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bF + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ah
t:
	dd = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if dd != 0 {
		goto u
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bG {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bG + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ai
u:
	de = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if de != 0 {
		goto w
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bH = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bH {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bH + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = aj
w:
	df = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if df != 0 {
		goto y
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bI = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bI {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bI + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = ak
y:
	dg = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if dg != 0 {
		goto A
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bJ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bJ {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bJ + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = al
A:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if dh != 0 {
		goto C
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bK = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bK {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bK + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = am
C:
	di = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if di != 0 {
		goto E
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bL = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bL {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bL + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = an
E:
	dj = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if dj != 0 {
		goto G
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bM = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bM {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bM + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ao
G:
	dk = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if dk != 0 {
		goto I
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bN = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bN {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bN + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ap
I:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if dl != 0 {
		goto K
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bO = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bO {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bO + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aq
K:
	dm = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if dm != 0 {
		goto M
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bP = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bP {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bP + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = ar
M:
	dn = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if dn != 0 {
		goto O
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bQ = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bQ {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bQ + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = as
O:
	do = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if do != 0 {
		goto Q
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bR = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bR {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bR + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = at
Q:
	dp = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if dp != 0 {
		goto S
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bS = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bS {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bS + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = au
S:
	dq = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if dq != 0 {
		goto U
	}
	dr = m.G47
	bT = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < bT {
		goto V
	}
	ds = m.G47
	*(*int32)(unsafe.Add(a, uint32(ds))) = bT + 1
V:
	dt = m.G47
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = dt
U:
	du = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if du != 0 {
		goto W
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bU = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bU {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bU + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = av
W:
	dv = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if dv != 0 {
		goto Y
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+68))
	bV = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bV {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bV + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = aw
Y:
	dw = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if dw != 0 {
		goto aa
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+72))
	bW = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bW {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bW + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = ax
aa:
	dx = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if dx != 0 {
		goto ac
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+76))
	bX = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bX {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bX + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = ay
ac:
	dy = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if dy != 0 {
		goto ae
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+80))
	bY = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bY {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bY + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = az
ae:
	dz = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if dz != 0 {
		goto ag
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+84))
	bZ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bZ {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bZ + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = aA
ag:
	dA = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if dA != 0 {
		goto ai
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+88))
	b0 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < b0 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = b0 + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = aB
ai:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if dB != 0 {
		goto ak
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+92))
	b1 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < b1 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = b1 + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = aC
ak:
	dC = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if dC != 0 {
		goto am
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+96))
	b2 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < b2 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = b2 + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = aD
am:
	dD = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if dD != 0 {
		goto ao
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+100))
	b3 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < b3 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = b3 + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = aE
ao:
	dE = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if dE != 0 {
		goto aq
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)+104))
	b4 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < b4 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = b4 + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = aF
aq:
	dF = *(*int32)(unsafe.Add(a, uint32(b)+316))
	if dF != 0 {
		goto as
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+108))
	b5 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < b5 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = b5 + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = aG
as:
	dG = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if dG != 0 {
		goto au
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+112))
	b6 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < b6 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = b6 + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = aH
au:
	dH = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if dH != 0 {
		goto aw
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+116))
	b7 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < b7 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = b7 + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = aI
aw:
	dI = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if dI != 0 {
		goto ay
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+120))
	b8 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < b8 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = b8 + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = aJ
ay:
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if dJ != 0 {
		goto aA
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+124))
	b9 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < b9 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = b9 + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = aK
aA:
	dK = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if dK != 0 {
		goto aC
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+128))
	ca = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ca {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = ca + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = aL
aC:
	dL = *(*int32)(unsafe.Add(a, uint32(b)+340))
	if dL != 0 {
		goto aE
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+132))
	cb = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < cb {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = cb + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = aM
aE:
	dM = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if dM != 0 {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+136))
	cc = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < cc {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = cc + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = aN
	goto b
g:
	co = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(co)+87)))
	if cp&4 == 0 {
		goto aH
	}
	o = l2 << 2
	aS = l1 + o
	p = b + 64 + o
	q = 0
aI:
	r = q << 2
	aT = *(*int32)(unsafe.Add(a, uint32(l3+16+r)))
	aU = *(*int32)(unsafe.Add(a, uint32(p)))
	if aU == 0 {
		goto aJ
	}
	s = b + 208 + o
	t = p + 4
	aV = aU
aK:
	cq = *(*int32)(unsafe.Add(a, uint32(aV)))
	if cq == aT {
		goto aL
	}
	aW = 4
	aX = *(*int32)(unsafe.Add(a, uint32(t)))
	if aX != 0 {
		s = s + aW
		t = t + aW
		aV = aX
		goto aK
	}
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = 0
	cr = m.G1
	cs = Fn7689(m, aT, b+64, p, b+348, cr+69320)
	a = m.M
	switch cs + 1 {
	case 0:
		goto c
	default:
	case 2:
		goto aM
	}
i:
	a0 = q + 1
	if a0 != g {
		q = a0
		goto aI
	}
aN:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if cw != 0 {
		goto aO
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a1 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = a1 + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = w
aO:
	cx = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if cx != 0 {
		goto aQ
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a2 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = a2 + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = x
aQ:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if cy != 0 {
		goto aS
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a3 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = a3 + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = y
aS:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if cz != 0 {
		goto aU
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a4 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = a4 + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = z
aU:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if cA != 0 {
		goto aW
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a5 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a5 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = a5 + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = A
aW:
	cB = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if cB != 0 {
		goto aY
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+28))
	a6 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a6 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = a6 + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = B
aY:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if cC != 0 {
		goto a0
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+32))
	a7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a7 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = a7 + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = C
a0:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if cD != 0 {
		goto a2
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+36))
	a8 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a8 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = a8 + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = D
a2:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if cE != 0 {
		goto a4
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+40))
	a9 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a9 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = a9 + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = E
a4:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if cF != 0 {
		goto a6
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ba = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ba {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ba + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = F
a6:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if cG != 0 {
		goto a8
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bb = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bb {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bb + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = G
a8:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if cH != 0 {
		goto ba
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bc = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bc {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bc + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = H
ba:
	cI = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if cI != 0 {
		goto bc
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bd = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bd {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bd + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = I
bc:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if cJ != 0 {
		goto be
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+60))
	be = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < be {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = be + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = J
be:
	cK = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if cK != 0 {
		goto bg
	}
	cL = m.G47
	bf = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < bf {
		goto bh
	}
	cM = m.G47
	*(*int32)(unsafe.Add(a, uint32(cM))) = bf + 1
bh:
	cN = m.G47
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = cN
bg:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if cO != 0 {
		goto bi
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bg = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bg {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bg + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = K
bi:
	cP = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if cP != 0 {
		goto bk
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+68))
	bh = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bh {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bh + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = L
bk:
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if cQ != 0 {
		goto bm
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+72))
	bi = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bi {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bi + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = N
bm:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if cR != 0 {
		goto bo
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+76))
	bj = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bj {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bj + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = O
bo:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if cS != 0 {
		goto bq
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+80))
	bk = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bk {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bk + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = P
bq:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if cT != 0 {
		goto bs
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+84))
	bl = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bl {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bl + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = Q
bs:
	cU = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if cU != 0 {
		goto bu
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+88))
	bm = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bm {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bm + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = R
bu:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if cV != 0 {
		goto bw
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+92))
	bn = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bn {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bn + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = S
bw:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if cW != 0 {
		goto by
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+96))
	bo = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bo {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bo + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = T
by:
	cX = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if cX != 0 {
		goto bA
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+100))
	bp = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bp {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bp + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = U
bA:
	cY = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if cY != 0 {
		goto bC
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+104))
	bq = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bq {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bq + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = V
bC:
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+316))
	if cZ != 0 {
		goto bE
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+108))
	br = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < br {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = br + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = W
bE:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if c0 != 0 {
		goto bG
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+112))
	bs = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bs {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bs + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = X
bG:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if c1 != 0 {
		goto bI
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+116))
	bt = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bt {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bt + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = Y
bI:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if c2 != 0 {
		goto bK
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+120))
	bu = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bu {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bu + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = Z
bK:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if c3 != 0 {
		goto bM
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+124))
	bv = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bv {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bv + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = aa
bM:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if c4 != 0 {
		goto bO
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+128))
	bw = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bw {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bw + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = ab
bO:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+340))
	if c5 != 0 {
		goto bQ
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+132))
	bx = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bx {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bx + 1
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = ac
bQ:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if c6 != 0 {
		goto bS
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+136))
	by = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < by {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = by + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = ad
bS:
	if 0 < l2 {
		goto b
	}
	bz = (1 - l2) & 3
	if bz == 0 {
		ag = l2
		goto bU
	}
	bA = bz
	ae = l2
	af = b + 208 + l2<<2
bV:
	c7 = *(*int32)(unsafe.Add(a, uint32(af)))
	if c7 == 0 {
		f = ae
		goto a
	}
	bB = ae + 1
	bC = bA + -1
	if bC != 0 {
		bA = bC
		ae = bB
		af = af + 4
		goto bV
	}
	ag = bB
bU:
	if uint32(l2+2) < 3 {
		goto b
	}
	d = ag
	e = b + 208 + ag<<2
bW:
	c8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if c8 == 0 {
		f = d
		goto a
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if c9 != 0 {
		goto bX
	}
	f = d + 1
	goto a
j:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aR {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aR + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = n
	goto g
aH:
	cu = m.G1
	cv = Fn7691(m, l3, b+64, b+208, l2, g, cu+69320, 1)
	a = m.M
	if cv < 0 {
		goto c
	}
	goto aN
aM:
	v = *(*int32)(unsafe.Add(a, uint32(aS+r)))
	aZ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aZ {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aZ + 1
bZ:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+348))
	*(*int32)(unsafe.Add(a, uint32(b+208+ct<<2))) = v
	goto i
aL:
	u = *(*int32)(unsafe.Add(a, uint32(aS+r)))
	aY = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aY {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aY + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(s))) = u
	goto i
bX:
	da = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if da == 0 {
		goto n
	}
	db = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if db == 0 {
		goto o
	}
	bD = d + 4
	if bD != 1 {
		d = bD
		e = e + 16
		goto bW
	}
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(h))) = bE + 1
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = h
	dc = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if dc != 0 {
		goto t
	}
	goto h
	goto h
}
func Fn8509(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	eC = *(*int64)(unsafe.Add(a, uint32(aU)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(aU)+uint32(_consts[112])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = ai + 107534
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ai + 27185
	dh = m.G10
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_Format(m, di, ai+122245, b)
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
	Fn8389(m, dd+106647, 354, dd+1881)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = at + 107534
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = at + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = at + 27185
	ez = m.G10
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = m.Env.PyErr_Format(m, eA, at+122245, b+32)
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
	aj = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[113])))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+68))
	F = *(*int32)(unsafe.Add(a, uint32(b)+64))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[114])))
	if a6 < 1 {
		goto z
	}
	dr = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	if dr != 12 {
		goto z
	}
	a7 = m.G1
	a8 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[114]))) = a8
	J = *(*int32)(unsafe.Add(a, uint32(a7+979364+a8<<2)+2644))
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
	du = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[115])))
	dv = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[116])))
	dw = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[117])))
	dx = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[118])))
	L = Fn8381(m, K+856584, 0, du, w, dv, dw, dx)
	a = m.M
	if L != 0 {
		goto al
	}
	aI = 358
	aJ = w
A:
	bf = m.G1
	Fn8389(m, bf+106647, aI, bf+1881)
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
	dl = Fn8446(m, l3, aV, b+80, b+64, l2, ah, dk+107534)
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
	dg = Fn8446(m, l3, aV, b+80, b+64, l2, ah, df+107534)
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
	dy = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[117])))
	aK = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[119])))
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
	bk = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[120])))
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
	X = 368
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
	Fn8389(m, cW+106647, B, cW+1881)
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
	ba = 354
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
	dA = m.G13
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = m.Env.PyErr_GivenExceptionMatches(m, bi, dB)
	a = m.M
	if dC != 0 {
		goto aC
	}
	B = 368
	goto b
G:
	bj = Fn8392(m, aK)
	a = m.M
	if bj != 0 {
		k = bj
		goto D
	}
	B = 368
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
	cK = 370
	goto H
s:
	H = g
	V = 0
	W = c
	X = 370
	Y = f
	goto o
J:
	cI = e
	cJ = 0
	cK = 371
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
	dH = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[117])))
	aL = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[119])))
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
	bu = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[121])))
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
	X = 370
	Y = bm
	goto o
aD:
	bs = m.Env.PyErr_Occurred(m)
	a = m.M
	if bs == 0 {
		goto aH
	}
	dJ = m.G13
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = m.Env.PyErr_GivenExceptionMatches(m, bs, dK)
	a = m.M
	if dL == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aH:
	bt = Fn8392(m, aL)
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
	by = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[122])))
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
	bA = 370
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
	bL = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[123])))
	d8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(d8)+64))
	if bM == 0 {
		goto aL
	}
	d9 = m.G1
	ea = m.Env.Py_EnterRecursiveCall(m, d9+12537)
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
	ed = m.G16
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	m.Env.PyErr_SetString(m, ee, ec+50997)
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
	bB = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[124])))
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
		d0 = m.G10
		d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
		m.Env.PyErr_SetString(m, d1, dZ+61584)
		a = m.M
		d2 = m.G5
		an = d2
		ao = ak
		goto t
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d4 = m.G9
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
	d6 = m.G9
	am = Fn8382(m, d6, b+84, -2147483647)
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
	ef = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[117])))
	aM = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[119])))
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
	bX = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[125])))
	el = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(el)+72))
	if bY == 0 {
		goto aT
	}
	em = m.T0[bY].(func(*base.Module, int32, int32) int32)(m, o, bX)
	a = m.M
	h = em
aU:
	aN = 371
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
	X = 370
	Y = f
	goto o
aS:
	bV = m.Env.PyErr_Occurred(m)
	a = m.M
	if bV == 0 {
		goto aW
	}
	eh = m.G13
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = m.Env.PyErr_GivenExceptionMatches(m, bV, ei)
	a = m.M
	if ej == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aW:
	bW = Fn8392(m, aM)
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
	b2 = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[126])))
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
	u = 372
	v = b4
	goto a
aX:
	er = m.Env.PyObject_GetAttr(m, F, b2)
	a = m.M
	x = er
	goto aY
aZ:
	es = *(*int32)(unsafe.Add(a, uint32(h)+4))
	et = m.G27
	if es == et {
		goto a0
	}
	G = h
	b9 = b + 80 | 4
	y = 0
	ca = -2147483647
a1:
	eu = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eu
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	cb = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ev
	z = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[128])))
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
	ex = m.G27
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
	A = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[129])))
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
	B = 368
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
func Fn8531(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	eC = *(*int64)(unsafe.Add(a, uint32(aU)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(aU)+uint32(_consts[112])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = ai + 107534
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ai + 27185
	dh = m.G10
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_Format(m, di, ai+122245, b)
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
	Fn8389(m, dd+106582, 572, dd+1881)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = at + 107534
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = at + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = at + 27185
	ez = m.G10
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = m.Env.PyErr_Format(m, eA, at+122245, b+32)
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
	aj = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[130])))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+68))
	F = *(*int32)(unsafe.Add(a, uint32(b)+64))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[131])))
	if a6 < 1 {
		goto z
	}
	dr = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	if dr != 12 {
		goto z
	}
	a7 = m.G1
	a8 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[131]))) = a8
	J = *(*int32)(unsafe.Add(a, uint32(a7+979364+a8<<2)+2680))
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
	du = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[132])))
	dv = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[116])))
	dw = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[117])))
	dx = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[133])))
	L = Fn8381(m, K+856752, 0, du, w, dv, dw, dx)
	a = m.M
	if L != 0 {
		goto al
	}
	aI = 576
	aJ = w
A:
	bf = m.G1
	Fn8389(m, bf+106582, aI, bf+1881)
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
	dl = Fn8446(m, l3, aV, b+80, b+64, l2, ah, dk+107534)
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
	dg = Fn8446(m, l3, aV, b+80, b+64, l2, ah, df+107534)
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
	dy = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[117])))
	aK = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[119])))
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
	bk = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[120])))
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
	Fn8389(m, cW+106582, B, cW+1881)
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
	dA = m.G13
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = m.Env.PyErr_GivenExceptionMatches(m, bi, dB)
	a = m.M
	if dC != 0 {
		goto aC
	}
	B = 586
	goto b
G:
	bj = Fn8392(m, aK)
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
	dH = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[117])))
	aL = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[119])))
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
	bu = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[134])))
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
	dJ = m.G13
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = m.Env.PyErr_GivenExceptionMatches(m, bs, dK)
	a = m.M
	if dL == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aH:
	bt = Fn8392(m, aL)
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
	by = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[122])))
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
	bL = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[123])))
	d8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(d8)+64))
	if bM == 0 {
		goto aL
	}
	d9 = m.G1
	ea = m.Env.Py_EnterRecursiveCall(m, d9+12537)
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
	ed = m.G16
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	m.Env.PyErr_SetString(m, ee, ec+50997)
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
	bB = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[124])))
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
		d0 = m.G10
		d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
		m.Env.PyErr_SetString(m, d1, dZ+61584)
		a = m.M
		d2 = m.G5
		an = d2
		ao = ak
		goto t
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d4 = m.G9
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
	d6 = m.G9
	am = Fn8382(m, d6, b+84, -2147483647)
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
	ef = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[117])))
	aM = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[119])))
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
	bX = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[125])))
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
	eh = m.G13
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = m.Env.PyErr_GivenExceptionMatches(m, bV, ei)
	a = m.M
	if ej == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aW:
	bW = Fn8392(m, aM)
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
	b2 = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[126])))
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
	et = m.G27
	if es == et {
		goto a0
	}
	G = h
	b9 = b + 80 | 4
	y = 0
	ca = -2147483647
a1:
	eu = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eu
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	cb = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ev
	z = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[128])))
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
	ex = m.G27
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
	A = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[129])))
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
func Fn9012(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bd, dK, b, be, ap, bf, aM, bg, aN, bh, aO, bi, dL, dM, aP, bj int32
	var aQ, bk, aR, bl, aq, dN, dO, dP, dQ, dR, bm, bn, aS, aT, dS, aU int32
	var aV, y, z, dT, dU, dV, dW, bo, bp, h, bq, ar, dX, aW, dY, T int32
	var br, bs, dZ, d0, d1, bt, i, d2, bu, d3, bv, d4, d5, f, aX, bw int32
	var bx, d6, by, d7, bz, d8, d9, q, bA, ea, eb, aY, aZ, bB, bC, bD int32
	var bE, A, r, bF, bG, bH, ec, s, bI, c, bJ, bK, bL, bM, bN, bO int32
	var bP, bQ, a0, bR, bS, bT, bU, bV, ed, as, ee, g, bW, bX, ef, eg int32
	var eh, bY, j, ei, bZ, ej, b0, ek, el, e, b1, b2, b3, em, a1, en int32
	var U, b4, b5, eo, ep, eq, b6, k, er, b7, es, b8, et, eu, t, b9 int32
	var ca, ev, ew, a2, a3, cb, cc, cd, ce, u, B, cf, cg, ex, v, ch int32
	var ci, cj, ck, cl, cm, cn, co, cp, cq, a4, cr, cs, ct, cu, cv, ey int32
	var ez, eA, cw, cx, l, eB, cy, eC, cz, eD, eE, d, cA, cB, cC, eF int32
	var a5, eG, V, cD, cE, eH, eI, eJ, cF, n, eK, cG, eL, cH, eM, eN int32
	var o, cI, cJ, cK, cL, cM, eO, eP, a6, a7, cN, cO, cP, cQ, cR, C int32
	var W, cS, D, cT, cU, cV, cW, cX, eQ, eR, a8, a9, cY, cZ, c0, c1 int32
	var w, E, c2, c3, eS, x, c4, c5, c6, c7, c8, c9, da, db, dc, dd int32
	var de, df, at, dg, dh, di, dj, au, av, aw, ax, ay, az, ba, F, G int32
	var H, I, J, K, dk, dl, X, Y, Z, aa, ab, dm, L, N, O, P int32
	var Q, dn, do, ac, ad, ae, af, aA, aB, aC, aD, dp, dq, ag, ah, ai int32
	var aj, ak, al, dr, ds, am, aE, dt, bb, bc, du, R, S, dv, dw, p int32
	var aF, dx, dy, aG, dz, dA, aH, dB, dC, an, aI, eT, eU, eV, aJ, dD int32
	var dE, aK, dF, dG, aL, dH, dI, dJ, ao int32
	var eW, eX int64
	_, _ = dP, eV
	bd = 0
	dK = m.G0
	b = dK - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	be = m.G1
	eW = *(*int64)(unsafe.Add(a, uint32(be)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(be)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eX
	if l3 == bd {
		goto y
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ap < 0 {
		goto b
	}
	if ap == 0 {
		goto y
	}
	bf = l1 + l2<<2
	switch l2 {
	case 0:
		goto ag
	case 1:
		goto z
	case 2:
		goto A
	case 3:
		goto ah
	default:
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aq + 107534
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aq + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aq + 27185
	dN = m.G10
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = m.Env.PyErr_Format(m, dO, aq+122245, b)
	a = m.M
c:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aK == 0 {
		goto i
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dF {
		goto i
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dG
	if dG != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
i:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aL == 0 {
		goto j
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dH {
		goto j
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dI
	if dI != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
j:
	dJ = m.G1
	Fn8890(m, dJ+106821, 1010, dJ+2197)
	a = m.M
	ao = 0
d:
	m.G0 = b + 96
	return ao
b:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aJ == 0 {
		goto c
	}
	dD = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dD {
		goto c
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dE
	if dE != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	aI = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aI + 107534
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aI + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aI + 27185
	eT = m.G10
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = m.Env.PyErr_Format(m, eU, aI+122245, b+32)
	a = m.M
	goto b
aj:
	an = z + 2
	goto a
ak:
	an = z + 3
	goto a
al:
	an = l2 + aT
	goto a
e:
	bp = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+64))
	dX = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[137])))
	aW = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[138])))
	dY = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, dX, aW, dY)
	a = m.M
	if T == 0 {
		goto am
	}
	br = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < br {
		i = T
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = br + 1
	i = T
B:
	d2 = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[139])))
	d3 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(d3)+72))
	if bv == 0 {
		goto an
	}
	d4 = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, i, bu)
	a = m.M
	f = d4
ao:
	if f != 0 {
		goto ap
	}
	aX = 0
	L = aX
	N = aX
	O = i
	P = aX
	Q = 1014
k:
	dn = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dn {
		ac = L
		ad = N
		ae = P
		af = Q
		goto l
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = do
	if do != 0 {
		ac = L
		ad = N
		ae = P
		af = Q
		goto l
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	ac = L
	ad = N
	ae = P
	af = Q
l:
	if ad == 0 {
		ag = ac
		ah = ae
		ai = af
		goto m
	}
	aA = ac
	aB = ad
	aC = ae
	aD = af
aq:
	dp = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dp {
		ag = aA
		ah = aC
		ai = aD
		goto m
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dq
	if dq != 0 {
		ag = aA
		ah = aC
		ai = aD
		goto m
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	ag = aA
	ah = aC
	ai = aD
m:
	if ag == 0 {
		am = ah
		aE = ai
		goto n
	}
	aj = ag
	ak = ah
	al = ai
C:
	dr = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dr {
		am = ak
		aE = al
		goto n
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ds
	if ds != 0 {
		am = ak
		aE = al
		goto n
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	am = ak
	aE = al
n:
	dt = m.G1
	Fn8890(m, dt+106821, aE, dt+2197)
	a = m.M
	bb = 0
	if am == bb {
		p = bb
		goto f
	}
	R = am
	S = bb
o:
	dv = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dv {
		p = S
		goto f
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dw
	if dw != 0 {
		p = S
		goto f
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	p = S
f:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aF == 0 {
		goto p
	}
	dx = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dx {
		goto p
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dy
	if dy != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
p:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aG == 0 {
		goto q
	}
	dz = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dz {
		goto q
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dA
	if dA != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
q:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aH == 0 {
		ao = p
		goto d
	}
	dB = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dB {
		ao = p
		goto d
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dC
	if dC != 0 {
		ao = p
		goto d
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	ao = p
	goto d
D:
	bm = 3
	bn = l2 & bm
	if bn == bm {
		aV = l2
		goto ar
	}
	aS = b + 64 + l2<<2
	aT = 0
as:
	dS = *(*int32)(unsafe.Add(a, uint32(aS)))
	if dS == 0 {
		goto al
	}
	aU = aT + 1
	if bn^aU != 3 {
		aS = aS + 4
		aT = aU
		goto as
	}
	aV = l2 + aU
ar:
	if uint32(l2) < 3 {
		goto e
	}
	y = b + 64 + aV<<2
	z = aV
at:
	dT = *(*int32)(unsafe.Add(a, uint32(y)))
	if dT == 0 {
		an = z
		goto a
	}
	dU = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if dU != 0 {
		goto au
	}
	an = z + 1
	goto a
ag:
	dQ = m.G1
	dR = Fn8994(m, l3, bf, b+80, b+64, l2, ap, dQ+107534)
	a = m.M
	if dR < 0 {
		goto b
	}
	goto D
y:
	if l2 != 3 {
		goto ai
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	bj = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bj {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bj + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bk {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bk + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bl {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bl + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aR
	goto e
z:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)))
	bi = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bi {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bi + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aO
	dL = m.G1
	dM = Fn8994(m, l3, bf, b+80, b+64, l2, ap, dL+107534)
	a = m.M
	if dM < 0 {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto D
A:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bh {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bh + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aN
	goto z
ah:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bg {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bg + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aM
	goto A
au:
	dV = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if dV == 0 {
		goto aj
	}
	dW = *(*int32)(unsafe.Add(a, uint32(y+12)))
	if dW == 0 {
		goto ak
	}
	bo = z + 4
	if bo != 3 {
		y = y + 16
		z = bo
		goto at
	}
	goto e
r:
	du = m.G1
	Fn8890(m, du+106821, bc, du+2197)
	a = m.M
	R = c
	S = 0
	goto o
E:
	bc = 1017
	goto r
F:
	dm = 0
	L = dm
	N = dm
	O = e
	P = c
	Q = 1018
	goto k
g:
	if Z == 0 {
		ac = X
		ad = Y
		ae = aa
		af = ab
		goto l
	}
	L = X
	N = Y
	O = Z
	P = aa
	Q = ab
	goto k
h:
	dk = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dk {
		X = F
		Y = G
		Z = H
		aa = J
		ab = K
		goto g
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dl
	if dl != 0 {
		X = F
		Y = G
		Z = H
		aa = J
		ab = K
		goto g
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	X = F
	Y = G
	Z = H
	aa = J
	ab = K
	goto g
G:
	ba = 0
	F = ba
	G = ba
	H = ba
	I = d
	J = c
	K = 1022
	goto h
s:
	if ax == 0 {
		X = au
		Y = av
		Z = aw
		aa = ay
		ab = az
		goto g
	}
	F = au
	G = av
	H = aw
	I = ax
	J = ay
	K = az
	goto h
t:
	eB = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[140])))
	eC = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(eC)+72))
	if cz == 0 {
		goto aB
	}
	eD = m.T0[cz].(func(*base.Module, int32, int32) int32)(m, l, cy)
	a = m.M
	d = eD
aC:
	if d != 0 {
		goto aD
	}
	aj = l
	ak = c
	al = 1021
	goto C
H:
	cx = m.G1
	Fn8890(m, cx+106821, 1014, cx+2197)
	a = m.M
	p = 0
	goto f
am:
	bs = m.Env.PyErr_Occurred(m)
	a = m.M
	if bs == 0 {
		goto aE
	}
	dZ = m.G13
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = m.Env.PyErr_GivenExceptionMatches(m, bs, d0)
	a = m.M
	if d1 == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aE:
	bt = Fn8893(m, aW)
	a = m.M
	if bt == 0 {
		goto H
	}
	i = bt
	goto B
an:
	d5 = m.Env.PyObject_GetAttr(m, i, bu)
	a = m.M
	f = d5
	goto ao
ap:
	bw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bw {
		goto I
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bx
	if bx != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	d6 = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[141])))
	d7 = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(d7)+72))
	if bz == 0 {
		goto aF
	}
	d8 = m.T0[bz].(func(*base.Module, int32, int32) int32)(m, ar, by)
	a = m.M
	q = d8
aG:
	if q != 0 {
		goto aH
	}
	bA = 0
	aA = bA
	aB = f
	aC = bA
	aD = 1014
	goto aq
aF:
	d9 = m.Env.PyObject_GetAttr(m, ar, by)
	a = m.M
	q = d9
	goto aG
aH:
	ea = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eb = m.G27
	if ea == eb {
		goto aI
	}
	A = f
	r = 0
	bF = b + 84
	bG = -2147483647
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = r
	bH = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ec
	s = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[143])))
	if s == 0 {
		bR = A
		bS = q
		bT = r
		goto aK
	}
	bI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bI {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bI + 1
aL:
	c = m.Env.PyObject_Vectorcall(m, A, bF, bG, s)
	a = m.M
	if r == 0 {
		goto u
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bJ {
		goto u
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bK
	if bK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
u:
	bL = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bL {
		goto J
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bM
	if bM != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
J:
	bN = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bN {
		goto K
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bO
	if bO != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
K:
	bP = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bP {
		goto L
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bQ
	if bQ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
L:
	if c != 0 {
		goto aM
	}
	a0 = 0
	bR = a0
	bS = a0
	bT = a0
aK:
	bU = 0
	au = bU
	av = bR
	aw = bS
	ax = bT
	ay = bU
	az = 1014
	goto s
aI:
	aY = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bB {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bB + 1
aN:
	bC = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bC {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bC + 1
aO:
	bD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bD {
		goto M
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bE
	if bE != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
M:
	A = aY
	r = aZ
	bF = b + 80
	bG = 2
	goto aJ
aM:
	bV = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[137])))
	as = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[138])))
	ee = *(*int32)(unsafe.Add(a, uint32(as)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, ed, as, ee)
	a = m.M
	if ar != bq {
		goto aP
	}
	if g == 0 {
		goto aQ
	}
	bW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bW {
		j = g
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bW + 1
	j = g
N:
	ei = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[144])))
	ej = *(*int32)(unsafe.Add(a, uint32(j)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(ej)+72))
	if b0 == 0 {
		goto aR
	}
	ek = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, j, bZ)
	a = m.M
	e = ek
aS:
	if e != 0 {
		goto aT
	}
	aj = j
	ak = c
	al = 1017
	goto C
aP:
	if g == 0 {
		goto aU
	}
	cu = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cu {
		l = g
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cu + 1
	l = g
	goto t
aQ:
	bX = m.Env.PyErr_Occurred(m)
	a = m.M
	if bX == 0 {
		goto aV
	}
	ef = m.G13
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = m.Env.PyErr_GivenExceptionMatches(m, bX, eg)
	a = m.M
	if eh == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aV:
	bY = Fn8893(m, as)
	a = m.M
	if bY == 0 {
		goto E
	}
	j = bY
	goto N
aR:
	el = m.Env.PyObject_GetAttr(m, j, bZ)
	a = m.M
	e = el
	goto aS
aT:
	b1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b1 {
		goto O
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b2
	if b2 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
O:
	b3 = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[137])))
	a1 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[145])))
	en = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, em, a1, en)
	a = m.M
	if U == 0 {
		goto aW
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b4 {
		k = U
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = b4 + 1
	k = U
P:
	er = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[146])))
	es = *(*int32)(unsafe.Add(a, uint32(k)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(es)+72))
	if b8 == 0 {
		goto aX
	}
	et = m.T0[b8].(func(*base.Module, int32, int32) int32)(m, k, b7)
	a = m.M
	t = et
aY:
	if t != 0 {
		goto aZ
	}
	L = k
	N = 0
	O = e
	P = c
	Q = 1018
	goto k
aW:
	b5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b5 == 0 {
		goto a0
	}
	eo = m.G13
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = m.Env.PyErr_GivenExceptionMatches(m, b5, ep)
	a = m.M
	if eq == 0 {
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a0:
	b6 = Fn8893(m, a1)
	a = m.M
	if b6 == 0 {
		goto F
	}
	k = b6
	goto P
aX:
	eu = m.Env.PyObject_GetAttr(m, k, b7)
	a = m.M
	t = eu
	goto aY
aZ:
	b9 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b9 {
		goto Q
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ca
	if ca != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Q:
	ev = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ew = m.G27
	if ev == ew {
		goto a1
	}
	u = 0
	B = e
	cf = b + 84
	cg = -2147483648
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	ex = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[147])))
	if v == 0 {
		cr = u
		cs = B
		ct = t
		goto a3
	}
	ch = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ch {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ch + 1
a4:
	ci = m.Env.PyObject_Vectorcall(m, B, cf, cg, v)
	a = m.M
	if u == 0 {
		goto v
	}
	cj = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cj {
		goto v
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ck
	if ck != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
v:
	cl = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cl {
		goto R
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cm
	if cm != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
R:
	cn = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cn {
		goto S
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = co
	if co != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
S:
	cp = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cp {
		goto T
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cq
	if cq != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
T:
	if ci != 0 {
		R = c
		S = ci
		goto o
	}
	a4 = 0
	cr = a4
	cs = a4
	ct = a4
a3:
	au = 0
	av = cr
	aw = cs
	ax = ct
	ay = c
	az = 1017
	goto s
a1:
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < cb {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = cb + 1
a5:
	cc = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < cc {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = cc + 1
a6:
	cd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cd {
		goto U
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ce
	if ce != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
U:
	u = a3
	B = a2
	cf = b + 80
	cg = 1
	goto a2
aU:
	cv = m.Env.PyErr_Occurred(m)
	a = m.M
	if cv == 0 {
		goto V
	}
	ey = m.G13
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = m.Env.PyErr_GivenExceptionMatches(m, cv, ez)
	a = m.M
	if eA != 0 {
		goto a7
	}
	bc = 1021
	goto r
V:
	cw = Fn8893(m, as)
	a = m.M
	if cw != 0 {
		l = cw
		goto t
	}
	bc = 1021
	goto r
a7:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto V
aB:
	eE = m.Env.PyObject_GetAttr(m, l, cy)
	a = m.M
	d = eE
	goto aC
aD:
	cA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cA {
		goto W
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cB
	if cB != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
W:
	cC = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[137])))
	a5 = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[145])))
	eG = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, eF, a5, eG)
	a = m.M
	if V == 0 {
		goto a8
	}
	cD = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cD {
		n = V
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = cD + 1
	n = V
X:
	eK = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[146])))
	eL = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(eL)+72))
	if cH == 0 {
		goto a9
	}
	eM = m.T0[cH].(func(*base.Module, int32, int32) int32)(m, n, cG)
	a = m.M
	o = eM
ba:
	cI = 1022
	if o != 0 {
		goto bb
	}
	cJ = 0
	F = n
	G = cJ
	H = cJ
	I = d
	J = c
	K = cI
	goto h
a8:
	cE = m.Env.PyErr_Occurred(m)
	a = m.M
	if cE == 0 {
		goto bc
	}
	eH = m.G13
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = m.Env.PyErr_GivenExceptionMatches(m, cE, eI)
	a = m.M
	if eJ == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bc:
	cF = Fn8893(m, a5)
	a = m.M
	if cF == 0 {
		goto G
	}
	n = cF
	goto X
a9:
	eN = m.Env.PyObject_GetAttr(m, n, cG)
	a = m.M
	o = eN
	goto ba
bb:
	cK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cK {
		goto Y
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cL
	if cL != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Y:
	cM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cM {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = cM + 1
bd:
	eO = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eP = m.G27
	if eO == eP {
		goto be
	}
	cR = b + 84
	C = 0
	W = h
	cS = -2147483647
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	D = Fn8876(m, W, cR, cS)
	a = m.M
	if C == 0 {
		goto w
	}
	cT = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cT {
		goto w
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cU
	if cU != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
w:
	cV = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cV {
		goto Z
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cW
	if cW != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
Z:
	if D != 0 {
		goto bg
	}
	cX = 0
	F = cX
	G = o
	H = cX
	I = d
	J = c
	K = cI
	goto h
be:
	a6 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cN = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < cN {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = cN + 1
bh:
	cO = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < cO {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = cO + 1
bi:
	cP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cP {
		goto aa
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cQ
	if cQ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aa:
	cR = b + 80
	C = a7
	W = a6
	cS = 2
	goto bf
bg:
	eQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eR = m.G27
	if eQ == eR {
		goto bj
	}
	w = 0
	E = d
	c2 = b + 80 | 4
	c3 = -2147483648
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = w
	eS = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[148])))
	if x == 0 {
		dg = D
		dh = o
		di = w
		dj = E
		goto bl
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c4 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = c4 + 1
bm:
	c5 = m.Env.PyObject_Vectorcall(m, E, c2, c3, x)
	a = m.M
	if w == 0 {
		goto x
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < c6 {
		goto x
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = c7
	if c7 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
x:
	c8 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c8 {
		goto ab
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c9
	if c9 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ab:
	da = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < da {
		goto ac
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = db
	if db != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ac:
	dc = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dc {
		goto ad
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dd
	if dd != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ad:
	de = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < de {
		goto ae
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = df
	if df != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ae:
	if c5 != 0 {
		R = c
		S = c5
		goto o
	}
	at = 0
	dg = at
	dh = at
	di = at
	dj = at
bl:
	au = dg
	av = dh
	aw = di
	ax = dj
	ay = c
	az = 1021
	goto s
bj:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cY = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cY {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = cY + 1
bn:
	cZ = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < cZ {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = cZ + 1
bo:
	c0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c0 {
		goto af
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c1
	if c1 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
af:
	w = a9
	E = a8
	c2 = b + 80
	c3 = 1
	goto bk
}
func Fn9439(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aK, c0, b, c1, ar, as, aL, c2, c3, y, ad, c4, c5, c6, ae, aM int32
	var N, aN, af, aO, c7, aP, aQ, O, c8, ag, c9, da, db, aR, aS, dc int32
	var aT, aU, aV, aW, aX, aY, e, aZ, a0, dd, at, de, P, a1, a2, df int32
	var dg, dh, a3, n, di, a4, dj, a5, dk, dl, g, a6, a7, dm, a8, au int32
	var dn, a9, do, dp, h, ba, bb, bc, av, dq, dr, c, bd, aw, be, bf int32
	var bg, bh, ds, bi, ax, dt, bj, du, dv, d, D, bk, dw, ah, dx, dy int32
	var dz, bl, dA, bm, bn, dB, dC, dD, dE, bo, bp, dF, bq, br, dG, bs int32
	var dH, bt, dI, bu, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, ay, dT int32
	var bv, bw, dU, bx, by, dV, dW, dX, bz, dY, bA, bB, dZ, d0, bC, d1 int32
	var d2, d3, bD, bE, d4, bF, d5, bG, d6, bH, d7, d8, d9, ea, eb, ec int32
	var ed, ee, ef, eg, k, eh, u, o, v, bI, bJ, ai, aj, az, bK, f int32
	var bL, bM, bN, ak, bO, ei, bP, bQ, w, ej, ek, bR, bS, bT, bU, x int32
	var bV, bW, el, Q, em, en, eo, ep, eq, R, bX, bY, bZ, b0, er, es int32
	var S, al, b1, aA, b2, b3, p, q, r, b4, b5, b6, b7, E, F, b8 int32
	var aB, aC, b9, ca, cb, cc, G, cd, T, ce, z, cf, cg, ch, ci, cj int32
	var ck, s, am, cl, et, eu, ev, A, U, ew, ex, i, ey, ez, eA, j int32
	var cm, cn, eB, eC, eD, co, V, an, cp, eE, eF, aD, aE, cq, cr, cs int32
	var ct, W, cu, aF, cv, X, cw, cx, cy, cz, cA, cB, cC, H, cD, cE int32
	var cF, cG, cH, cI, cJ, aG, cK, I, Y, Z, ao, cL, cM, cN, aH, J int32
	var K, L, cO, cP, B, C, cQ, cR, cS, aa, ab, cT, t, l, cU, cV int32
	var ap, cW, cX, ac int32
	var eG, aq int64
	var eH, eI, cY, aI, eJ, cZ, aJ, eK float64
	_, _, _, _, _, _ = c6, c8, db, dR, ef, ej
	aK = 0
	c0 = m.G0
	b = c0 - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aK
	c1 = m.G1
	eG = *(*int64)(unsafe.Add(a, uint32(c1)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eG
	if l3 == aK {
		goto x
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ar < 0 {
		goto c
	}
	if ar == 0 {
		goto x
	}
	switch l2 {
	case 0:
		goto y
	case 1:
		goto Z
	default:
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ag + 69934
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ag + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ag + 122704
	c9 = m.G10
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = m.Env.PyErr_Format(m, da, ag+122245, b+32)
	a = m.M
c:
	aY = m.G1
	Fn9291(m, aY+69890, 176, aY+1402)
	a = m.M
	ac = 0
i:
	m.G0 = b + 112
	return ac
b:
	cU = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cU {
		goto z
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cV
	if cV != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
z:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ap == 0 {
		ac = l
		goto i
	}
	cW = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cW {
		ac = l
		goto i
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cX
	if cX != 0 {
		ac = l
		goto i
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	ac = l
	goto i
f:
	cT = m.G1
	Fn9291(m, cT+69890, ab, cT+1402)
	a = m.M
	t = aa
	l = 0
	goto b
A:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = N
	aZ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aZ {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aZ + 1
ab:
	a0 = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[152])))
	at = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[153])))
	de = *(*int32)(unsafe.Add(a, uint32(at)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, dd, at, de)
	a = m.M
	if P == 0 {
		goto ac
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < a1 {
		n = P
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = a1 + 1
	n = P
B:
	di = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[154])))
	dj = *(*int32)(unsafe.Add(a, uint32(n)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(dj)+72))
	if a5 == 0 {
		goto ad
	}
	dk = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, n, a4)
	a = m.M
	g = dk
ae:
	if g != 0 {
		goto af
	}
	u = 0
	o = n
	v = 178
d:
	bI = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bI {
		goto C
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bJ
	if bJ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
C:
	if g == 0 {
		E = u
		F = v
		goto j
	}
	p = u
	q = 0
	r = v
g:
	b4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b4 {
		goto D
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b5
	if b5 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
D:
	if q == 0 {
		E = p
		F = r
		goto j
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b6 {
		E = p
		F = r
		goto j
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b7
	if b7 != 0 {
		E = p
		F = r
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	E = p
	F = r
j:
	b8 = 0
	if E == b8 {
		goto ag
	}
	I = E
	Y = 0
	Z = b8
	ao = F
m:
	cL = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cL {
		goto E
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cM
	if cM != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
E:
	cN = m.G1
	Fn9291(m, cN+69890, ao, cN+1402)
	a = m.M
	aH = 0
	if Y == aH {
		B = aH
		C = Z
		goto n
	}
	J = aH
	K = Y
	L = Z
o:
	cO = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cO {
		B = J
		C = L
		goto n
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cP
	if cP != 0 {
		B = J
		C = L
		goto n
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	B = J
	C = L
n:
	if C == 0 {
		t = e
		l = B
		goto b
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cQ {
		t = e
		l = B
		goto b
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cR
	if cR != 0 {
		t = e
		l = B
		goto b
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	t = e
	l = B
	goto b
F:
	dc = *(*int32)(unsafe.Add(a, uint32(af)+152))
	aT = m.T0[dc].(func(*base.Module, int32, int32) int32)(m, af, 0)
	a = m.M
	if aT != 0 {
		e = aT
		goto A
	}
	aU = 176
	aV = m.G5
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < aW {
		aa = aV
		ab = aU
		goto f
	}
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(aX))) = aW + 1
	aa = aX
	ab = aU
	goto f
ah:
	if y == 0 {
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aR {
		goto c
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aS
	if aS != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto c
p:
	aN = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[150])))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[151])))
	if aO < 1 {
		goto F
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(af)+16))
	if c7 != 12 {
		goto F
	}
	aP = m.G1
	aQ = aO + -1
	*(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[151]))) = aQ
	O = *(*int32)(unsafe.Add(a, uint32(aP+989636+aQ<<2)+1456))
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(O))) = 0
	c8 = m.Env.PyObject_Init(m, O, af)
	a = m.M
	m.Env.PyObject_GC_Track(m, O)
	a = m.M
	e = O
	goto A
x:
	if l2 != 1 {
		goto aa
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	aM = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aM {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aM + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ae
	N = ae
	goto p
y:
	c2 = m.G1
	c3 = Fn9411(m, l3, l1+l2<<2, b+96, b+84, l2, ar, c2+69934)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if c3 < 0 {
		goto ah
	}
	if l2 != 0 {
		N = y
		goto p
	}
	if y != 0 {
		N = y
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad + 69934
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ad + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ad + 122704
	c4 = m.G10
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = m.Env.PyErr_Format(m, c5, ad+122245, b+64)
	a = m.M
	goto c
Z:
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	aL = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aL {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aL + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = as
	goto y
ac:
	a2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a2 == 0 {
		goto G
	}
	df = m.G13
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = m.Env.PyErr_GivenExceptionMatches(m, a2, dg)
	a = m.M
	if dh != 0 {
		goto ak
	}
	aa = e
	ab = 178
	goto f
G:
	a3 = Fn9294(m, at)
	a = m.M
	if a3 != 0 {
		n = a3
		goto B
	}
	aa = e
	ab = 178
	goto f
ak:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto G
ad:
	dl = m.Env.PyObject_GetAttr(m, n, a4)
	a = m.M
	g = dl
	goto ae
ag:
	cS = m.G1
	Fn9291(m, cS+69890, F, cS+1402)
	a = m.M
	t = e
	l = 0
	goto b
H:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = G
	z = Fn9290(m, T, cd, ce)
	a = m.M
	if G == 0 {
		goto q
	}
	cf = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cf {
		goto q
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cg
	if cg != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
q:
	ch = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ch {
		goto I
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ci
	if ci != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
I:
	cj = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cj {
		goto J
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ck
	if ck != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
J:
	if z != 0 {
		goto al
	}
	aa = e
	ab = 178
	goto f
am:
	aB = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(g)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < b9 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = b9 + 1
an:
	ca = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ca {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = ca + 1
ao:
	cb = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cb {
		goto K
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cc
	if cc != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
K:
	G = aC
	cd = b + 96
	T = aB
	ce = 2
	goto H
e:
	bL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bL {
		goto L
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bM
	if bM != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
L:
	bN = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[157])))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[158])))
	if bO < 1 {
		goto M
	}
	ei = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	if ei != 36 {
		goto M
	}
	bP = m.G1
	bQ = bO + -1
	*(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[158]))) = bQ
	w = *(*int32)(unsafe.Add(a, uint32(bP+989636+bQ<<2)+1492))
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = 0
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = aq
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = aq
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = aq
	*(*int64)(unsafe.Add(a, uint32(w))) = aq
	ej = m.Env.PyObject_Init(m, w, ak)
	a = m.M
	m.Env.PyObject_GC_Track(m, w)
	a = m.M
	x = w
ap:
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = e
	bV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bV {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bV + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = f
	bW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bW {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bW + 1
ar:
	el = m.G2
	Q = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[159])))
	en = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[160])))
	eo = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[161])))
	ep = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[162])))
	eq = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[163])))
	R = Fn9421(m, em, el+5138, en, x, eo, ep, eq)
	a = m.M
	if R == 0 {
		S = x
		goto r
	}
	bX = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bX {
		goto N
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bY
	if bY != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
N:
	bZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bZ {
		goto O
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b0
	if b0 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
O:
	er = *(*int32)(unsafe.Add(a, uint32(g)+4))
	es = m.G27
	if er == es {
		goto am
	}
	G = 0
	cd = b + 100
	T = g
	ce = -2147483647
	goto H
P:
	if 1073741823 < az {
		f = aj
		goto e
	}
	bK = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bK
	if bK != 0 {
		f = aj
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = aj
	goto e
s:
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	aj = c
	az = ai
	goto P
af:
	a6 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a6 {
		goto Q
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a7
	if a7 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Q:
	dm = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[155])))
	au = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dn = *(*int32)(unsafe.Add(a, uint32(au)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(dn)+72))
	if a9 == 0 {
		goto as
	}
	do = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, au, a8)
	a = m.M
	h = do
at:
	ba = 184
	if h != 0 {
		goto au
	}
	bb = 0
	p = bb
	q = bb
	r = ba
	goto g
as:
	dp = m.Env.PyObject_GetAttr(m, au, a8)
	a = m.M
	h = dp
	goto at
au:
	bc = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bc {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bc + 1
av:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = av
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = h
	c = m.Env.PyObject_VectorcallMethod(m, dr, b+96, int32(-2147483647), av)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bd {
		goto t
	}
	aw = bd + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aw
	if aw != 0 {
		bf = aw
		goto aw
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < be {
		goto t
	}
	bf = be
aw:
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bg
	if bg != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	bh = 0
	if c == bh {
		p = bh
		q = av
		r = ba
		goto g
	}
	ds = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[164])))
	ax = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dt = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(dt)+72))
	if bj == 0 {
		goto ax
	}
	du = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, ax, bi)
	a = m.M
	d = du
ay:
	D = 184
	if d != 0 {
		goto az
	}
	u = 0
	o = c
	v = D
	goto d
ax:
	dv = m.Env.PyObject_GetAttr(m, ax, bi)
	a = m.M
	d = dv
	goto ay
az:
	bk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dw = m.G25
	if bk != dw {
		goto aA
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dx = m.G25
	if ah != dx {
		goto aB
	}
	eH = *(*float64)(unsafe.Add(a, uint32(c)+8))
	eI = *(*float64)(unsafe.Add(a, uint32(d)+8))
	dy = m.Env.PyFloat_FromDouble(m, base.F64_sub(eH, eI))
	a = m.M
	k = dy
a:
	if k == 0 {
		u = d
		o = c
		v = D
		goto d
	}
	eh = *(*int32)(unsafe.Add(a, uint32(c)))
	aj = k
	az = eh
	goto P
aA:
	dS = m.G24
	if bk != dS {
		goto aC
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dT = m.G24
	if ay != dT {
		goto aD
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(bv) {
		goto aE
	}
	bw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(bw) {
		goto R
	}
	dU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bx = dU * (1 - bw&3)
	if bx != 0 {
		goto aF
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	if by <= 1073741823 {
		goto aG
	}
	f = c
	goto e
aB:
	dz = m.G24
	if ah != dz {
		goto aH
	}
	bl = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(bl) {
		goto aI
	}
	dA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bm = dA * (1 - bl&3)
	if bm != 0 {
		goto aJ
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	if bn <= 1073741823 {
		goto aK
	}
	f = c
	goto e
aH:
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+87)))
	if dD&1 == 0 {
		goto u
	}
	dE = m.G25
	bo = *(*int32)(unsafe.Add(a, uint32(dE)+48))
	if bo == 0 {
		goto u
	}
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	if bp == 0 {
		goto u
	}
	dF = m.T0[bp].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	k = dF
	goto a
v:
	eJ = *(*float64)(unsafe.Add(a, uint32(c)+8))
	dC = m.Env.PyFloat_FromDouble(m, base.F64_sub(eJ, aI))
	a = m.M
	k = dC
	goto a
aJ:
	aI = base.F64_convert_i32_s(bm)
	goto v
aI:
	cY = m.Env.PyLong_AsDouble(m, d)
	a = m.M
	if base.F64_ne(cY, float64(-1)) != 0 {
		aI = cY
		goto v
	}
	dB = m.Env.PyErr_Occurred(m)
	a = m.M
	if dB == 0 {
		aI = float64(-1)
		goto v
	}
	u = d
	o = c
	v = D
	goto d
aK:
	ai = bn + 1
	goto s
u:
	bq = *(*int32)(unsafe.Add(a, uint32(ah)+48))
	if bq == 0 {
		goto k
	}
	br = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	if br == 0 {
		goto k
	}
	dG = m.G32
	bs = m.T0[br].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	if dG != bs {
		k = bs
		goto a
	}
	dH = m.G32
	bt = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < bt {
		goto k
	}
	dI = m.G32
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = bu
	if bu != 0 {
		goto k
	}
	dJ = m.G32
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 45
	dK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+12))
	dM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dN
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dL
	dO = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 96
	dP = m.G10
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = m.Env.PyErr_Format(m, dQ, dO+122549, b)
	a = m.M
	u = d
	o = c
	v = D
	goto d
aC:
	eg = m.Env.PyNumber_Subtract(m, c, d)
	a = m.M
	k = eg
	goto a
w:
	bD = *(*int32)(unsafe.Add(a, uint32(ay)+48))
	if bD == 0 {
		goto l
	}
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	if bE == 0 {
		goto l
	}
	d4 = m.G32
	bF = m.T0[bE].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	if d4 != bF {
		k = bF
		goto a
	}
	d5 = m.G32
	bG = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < bG {
		goto l
	}
	d6 = m.G32
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = bH
	if bH != 0 {
		goto l
	}
	d7 = m.G32
	m.Env.X_Py_Dealloc(m, d7)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 45
	d8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)+12))
	ea = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(ea)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eb
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d9
	ec = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 96
	ed = m.G10
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = m.Env.PyErr_Format(m, ee, ec+122549, b+16)
	a = m.M
	u = d
	o = c
	v = D
	goto d
aD:
	d0 = m.G25
	if ay != d0 {
		goto w
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(bC) {
		goto aL
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aJ = base.F64_convert_i32_s(d1 * (1 - bC&3))
S:
	eK = *(*float64)(unsafe.Add(a, uint32(d)+8))
	d3 = m.Env.PyFloat_FromDouble(m, base.F64_sub(aJ, eK))
	a = m.M
	k = d3
	goto a
R:
	dY = m.G24
	bA = *(*int32)(unsafe.Add(a, uint32(dY)+48))
	if bA == 0 {
		goto w
	}
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	if bB == 0 {
		goto w
	}
	dZ = m.T0[bB].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	k = dZ
	goto a
aE:
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if dX&1 == 0 {
		goto R
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c)))
	if bz <= 1073741823 {
		goto aM
	}
	f = c
	goto e
aF:
	dV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dW = m.Env.PyLong_FromSsize_t(m, dV*(1-bv&3)-bx)
	a = m.M
	k = dW
	goto a
aG:
	ai = by + 1
	goto s
aM:
	ai = bz + 1
	goto s
aL:
	cZ = m.Env.PyLong_AsDouble(m, c)
	a = m.M
	if base.F64_ne(cZ, float64(-1)) != 0 {
		aJ = cZ
		goto S
	}
	d2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d2 != 0 {
		u = d
		o = c
		v = D
		goto d
	}
	aJ = float64(-1)
	goto S
r:
	al = 180
	b1 = m.G1
	Fn9291(m, b1+34163, al, b1+1402)
	a = m.M
	aA = 0
	b2 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b2 {
		p = aA
		q = f
		r = al
		goto g
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b3
	if b3 != 0 {
		p = aA
		q = f
		r = al
		goto g
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	p = aA
	q = f
	r = al
	goto g
M:
	ek = *(*int32)(unsafe.Add(a, uint32(ak)+152))
	bR = m.T0[ek].(func(*base.Module, int32, int32) int32)(m, ak, 0)
	a = m.M
	if bR != 0 {
		x = bR
		goto ap
	}
	bS = m.G5
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < bT {
		S = bS
		goto r
	}
	bU = m.G5
	*(*int32)(unsafe.Add(a, uint32(bU))) = bT + 1
	S = bU
	goto r
al:
	s = m.Env.PySet_New(m, z)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(z)))
	if s == 0 {
		goto aN
	}
	if 1073741823 < am {
		goto T
	}
	cl = am + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cl
	if cl != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
T:
	et = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if et == 0 {
		goto aO
	}
	eu = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[165])))
	A = m.Env.PyUnicode_Join(m, ev, s)
	a = m.M
	if A != 0 {
		goto aP
	}
	H = 188
h:
	cD = m.G1
	Fn9291(m, cD+69890, H, cD+1402)
	a = m.M
	J = 0
	K = s
	L = A
	goto o
aQ:
	aG = 190
	if 1073741823 < an {
		I = i
		Y = s
		Z = A
		ao = aG
		goto m
	}
	cK = an + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cK
	if cK != 0 {
		I = i
		Y = s
		Z = A
		ao = aG
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	I = i
	Y = s
	Z = A
	ao = aG
	goto m
aN:
	if 1073741823 < am {
		goto U
	}
	cI = am + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cI
	if cI != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
U:
	cJ = m.G1
	Fn9291(m, cJ+69890, 177, cJ+1402)
	a = m.M
	t = e
	l = 0
	goto b
aO:
	cE = 0
	cF = m.G5
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < cG {
		J = cF
		K = s
		L = cE
		goto o
	}
	cH = m.G5
	*(*int32)(unsafe.Add(a, uint32(cH))) = cG + 1
	J = cH
	K = s
	L = cE
	goto o
aP:
	U = 189
	ew = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[166])))
	i = Fn9284(m, ex)
	a = m.M
	if i == 0 {
		H = U
		goto h
	}
	ey = m.G5
	if A != ey {
		j = A
		goto aR
	}
	ez = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[167])))
	j = eA
aR:
	cm = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cm {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cm + 1
aS:
	cn = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eC
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = j
	eD = *(*int32)(unsafe.Add(a, uint32(j)+8))
	co = *(*int32)(unsafe.Add(a, uint32(j)+16))
	V = Fn9430(m, b+96, 3, eD+121, co<<25>>31+int32(uint32(co)>>2)&7)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(j)))
	if V == 0 {
		goto aQ
	}
	if 1073741823 < an {
		goto V
	}
	cp = an + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cp
	if cp != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
V:
	eE = *(*int32)(unsafe.Add(a, uint32(i)+4))
	eF = m.G27
	if eE == eF {
		goto aT
	}
	W = i
	cu = b + 92
	aF = 0
	cv = -2147483647
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = V
	X = Fn9290(m, W, cu, cv)
	a = m.M
	Fn9267(m, aF)
	a = m.M
	cw = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cw {
		goto W
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cx
	if cx != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
W:
	cy = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cy {
		goto X
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cz
	if cz != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
X:
	if X == 0 {
		H = U
		goto h
	}
	cA = 0
	Fn9326(m, X, cA, cA)
	a = m.M
	cB = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cB {
		H = U
		goto h
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cC
	if cC != 0 {
		H = U
		goto h
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	H = U
	goto h
aT:
	aD = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cq {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = cq + 1
aV:
	cr = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cr {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = cr + 1
aW:
	cs = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cs {
		goto Y
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ct
	if ct != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Y:
	W = aD
	cu = b + 88
	aF = aE
	cv = 2
	goto aU
}
