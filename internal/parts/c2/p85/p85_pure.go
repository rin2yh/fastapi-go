//go:build !arm64 && !amd64

package p85

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p84"
	"unsafe"
)

func Fn1577(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dE, b, U, dF, V, aD, ba, aE, bb, aF, bc, aG, bd, aH, be, dG int32
	var dH, aI, bf, aJ, aK, aL, bg, bh, aM, aN, bi, dI, bj, bk, dJ, dK int32
	var aO, bl, aP, bm, dL, bn, dM, dN, bo, dO, bp, dP, bq, W, br, dQ int32
	var X, bs, Y, bt, dR, Z, bu, aa, bv, dS, bw, dT, bx, ab, by, aQ int32
	var bz, aR, dU, bA, bB, aS, p, q, dV, dW, dX, dY, bC, r, ac, bD int32
	var bE, ad, bF, bG, bH, ae, bI, aT, aU, aV, aW, bJ, aX, bK, dZ, bL int32
	var d0, bM, bN, d1, af, bO, bP, d2, ag, bQ, bR, d3, bS, d4, bT, ah int32
	var s, ai, t, c, bU, aY, bV, d5, aZ, d6, x, bW, y, d7, bX, bY int32
	var d8, d9, ea, bZ, eb, ec, ed, b0, i, b1, ee, a0, ef, z, b2, b3 int32
	var eg, eh, ei, b4, f, ej, ek, a1, a2, b5, b6, b7, b8, A, b9, ca int32
	var u, cb, B, cc, cd, ce, cf, cg, el, em, e, ch, ci, cj, ck, cl int32
	var cm, cn, en, co, eo, cp, ep, eq, d, aj, er, es, et, eu, cq, cr int32
	var cs, ct, cu, cv, ev, a3, ew, C, cw, cx, ex, ey, ez, cy, g, eA int32
	var cz, eB, cA, eC, eD, v, cB, cC, eE, eF, ak, cD, cE, cF, cG, cH int32
	var cI, cJ, eG, a4, eH, D, cK, cL, eI, eJ, eK, cM, cN, cO, h, eL int32
	var eM, a5, a6, cP, cQ, cR, cS, j, cT, cU, n, eN, o, cV, cW, cX int32
	var cY, cZ, c0, c1, c2, k, c3, c4, c5, a7, E, w, F, G, H, c6 int32
	var c7, al, am, an, ao, c8, c9, I, J, K, L, N, O, da, db, P int32
	var ap, dc, a8, Q, R, dd, de, l, aq, df, dg, ar, dh, di, as, dj int32
	var dk, at, dl, dm, au, dn, do, av, dp, dq, S, aw, eO, eP, eQ, ax int32
	var dr, ds, ay, dt, du, az, dv, dw, aA, dx, dy, aB, dz, dA, aC, dB int32
	var dC, dD, T int32
	var a9, eR, eS, eT int64
	_, _, _ = d7, ea, eQ
	dE = m.G0
	b = dE - 128
	m.G0 = b
	a9 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a9
	U = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dF
	eR = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eT
	if l3 == 0 {
		goto B
	}
	V = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if V < 0 {
		goto d
	}
	if V == 0 {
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
		goto G
	case 5:
		goto ag
	default:
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 40644
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 27538
	d7 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto ai
	}
	bX = y + 6718
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bX
	if l2 < 2 {
		goto ak
	}
	bY = 5
al:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bY
	d8 = m.G15
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = m.Env.PyErr_Format(m, d9, y+124398, b)
	a = m.M
e:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ay == 0 {
		goto l
	}
	dt = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dt {
		goto l
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = du
	if du != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
l:
	az = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if az == 0 {
		goto m
	}
	dv = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dv {
		goto m
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dw
	if dw != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
m:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aA == 0 {
		goto n
	}
	dx = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dx {
		goto n
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dy
	if dy != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
n:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aB == 0 {
		goto o
	}
	dz = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dz {
		goto o
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dA
	if dA != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
o:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aC == 0 {
		goto p
	}
	dB = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dB {
		goto p
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dC
	if dC != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
p:
	dD = m.G1
	Fn1486(m, dD+40538, 845, dD+4243)
	a = m.M
	T = 0
f:
	m.G0 = b + 128
	return T
d:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ax == 0 {
		goto e
	}
	dr = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dr {
		goto e
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ds
	if ds != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aw = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aw + 40644
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aw + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aw + 27538
	eO = m.G15
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = m.Env.PyErr_Format(m, eP, aw+124398, b+32)
	a = m.M
	goto d
am:
	S = p + 2
	goto b
an:
	S = p + 3
	goto b
c:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aq == 0 {
		goto q
	}
	df = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < df {
		goto q
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dg
	if dg != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
q:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ar == 0 {
		goto r
	}
	dh = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dh {
		goto r
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = di
	if di != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
r:
	as = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if as == 0 {
		goto s
	}
	dj = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dj {
		goto s
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dk
	if dk != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
s:
	at = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if at == 0 {
		goto t
	}
	dl = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dl {
		goto t
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dm
	if dm != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
t:
	au = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if au == 0 {
		goto u
	}
	dn = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dn {
		goto u
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = do
	if do != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
u:
	av = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if av == 0 {
		T = l
		goto f
	}
	dp = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dp {
		T = l
		goto f
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dq
	if dq != 0 {
		T = l
		goto f
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	T = l
	goto f
v:
	dd = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dd {
		l = R
		goto c
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = de
	if de != 0 {
		l = R
		goto c
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	l = R
	goto c
g:
	dc = m.G1
	Fn1486(m, dc+40538, ap, dc+4243)
	a = m.M
	a8 = 0
	if P == a8 {
		l = a8
		goto c
	}
	Q = P
	R = a8
	goto v
w:
	da = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < da {
		P = L
		ap = N
		goto g
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = db
	if db != 0 {
		P = L
		ap = N
		goto g
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	P = L
	ap = N
	goto g
h:
	if K == 0 {
		P = I
		ap = J
		goto g
	}
	L = I
	N = J
	O = K
	goto w
H:
	c8 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < c8 {
		I = al
		J = an
		K = ao
		goto h
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = c9
	if c9 != 0 {
		I = al
		J = an
		K = ao
		goto h
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	I = al
	J = an
	K = ao
	goto h
i:
	c6 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < c6 {
		goto I
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = c7
	if c7 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
I:
	if F == 0 {
		I = E
		J = G
		K = H
		goto h
	}
	al = E
	am = F
	an = G
	ao = H
	goto H
J:
	a7 = 0
	E = a7
	w = c
	F = a7
	G = 858
	H = a7
	goto i
x:
	b1 = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[4])))
	a0 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[5])))
	ef = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, ee, a0, ef)
	a = m.M
	if z == 0 {
		goto ao
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b2 {
		f = z
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = b2 + 1
	f = z
K:
	ej = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ek = m.G12
	if ej == ek {
		goto ap
	}
	A = f
	b9 = b + 68
	ca = -2147483647
	u = 0
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	cb = 0
	B = Fn1478(m, A, b9, ca, cb)
	a = m.M
	if u == cb {
		goto y
	}
	cc = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cc {
		goto y
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cd
	if cd != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
y:
	ce = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ce {
		goto L
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cf
	if cf != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
L:
	if B != 0 {
		goto ar
	}
	cg = 0
	E = cg
	w = c
	F = i
	G = 861
	H = cg
	goto i
as:
	bZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bZ == 0 {
		goto at
	}
	eb = m.G22
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = m.Env.PyErr_GivenExceptionMatches(m, bZ, ec)
	a = m.M
	if ed == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
at:
	b0 = Fn1488(m, aZ)
	a = m.M
	if b0 == 0 {
		goto J
	}
	i = b0
	goto x
j:
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bU {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bU + 1
au:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bV = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[4])))
	aZ = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[6])))
	d6 = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, d5, aZ, d6)
	a = m.M
	if x == 0 {
		goto as
	}
	bW = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bW {
		i = x
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bW + 1
	i = x
	goto x
B:
	r = 0
	switch l2 + -2 {
	case 0:
		aT = r
		aU = r
		aV = r
		goto M
	case 1:
		bG = r
		bH = r
		goto N
	case 2:
		bE = r
		goto O
	case 3:
		goto av
	default:
		goto ah
	}
C:
	dG = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(dG)+87)))
	if dH&4 == 0 {
		goto aw
	}
	aI = l2 << 2
	bf = l1 + aI
	aJ = b + 64 + aI
	aK = 0
ax:
	aL = aK << 2
	bg = *(*int32)(unsafe.Add(a, uint32(l3+16+aL)))
	bh = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if bh == 0 {
		goto ay
	}
	aM = aJ + 4
	aN = b + 96 + aI
	bi = bh
az:
	dI = *(*int32)(unsafe.Add(a, uint32(bi)))
	if dI == bg {
		goto aA
	}
	bj = 4
	bk = *(*int32)(unsafe.Add(a, uint32(aM)))
	if bk != 0 {
		aM = aM + bj
		aN = aN + bj
		bi = bk
		goto az
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	dJ = m.G1
	dK = Fn1533(m, bg, b+64, aJ, b+124, dJ+40644)
	a = m.M
	switch dK + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto aB
	}
P:
	bn = aK + 1
	if bn != V {
		aK = bn
		goto ax
	}
aC:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bo != 0 {
		W = bo
		goto aD
	}
	dO = m.G5
	bp = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < bp {
		goto aE
	}
	dP = m.G5
	*(*int32)(unsafe.Add(a, uint32(dP))) = bp + 1
aE:
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bq
	W = bq
aD:
	br = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if br != 0 {
		Y = br
		goto aF
	}
	dQ = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[7])))
	bs = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bs {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bs + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = X
	Y = X
aF:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bt != 0 {
		aa = bt
		goto aH
	}
	dR = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[7])))
	bu = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bu {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bu + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Z
	aa = Z
aH:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bv != 0 {
		ab = bv
		goto aJ
	}
	dS = m.G5
	bw = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < bw {
		goto aK
	}
	dT = m.G5
	*(*int32)(unsafe.Add(a, uint32(dT))) = bw + 1
aK:
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bx
	ab = bx
aJ:
	if 1 < l2 {
		ah = W
		s = Y
		ai = ab
		t = aa
		goto j
	}
	by = (2 - l2) & 3
	if by == 0 {
		aS = l2
		goto aL
	}
	aQ = l2
	bz = by
	aR = b + 96 + l2<<2
aM:
	dU = *(*int32)(unsafe.Add(a, uint32(aR)))
	if dU == 0 {
		S = aQ
		goto b
	}
	bA = aQ + 1
	bB = bz + -1
	if bB != 0 {
		aQ = bA
		bz = bB
		aR = aR + 4
		goto aM
	}
	aS = bA
aL:
	if uint32(l2+1) < 3 {
		ah = W
		s = Y
		ai = ab
		t = aa
		goto j
	}
	p = aS
	q = b + 96 + aS<<2
aN:
	dV = *(*int32)(unsafe.Add(a, uint32(q)))
	if dV == 0 {
		S = p
		goto b
	}
	dW = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if dW != 0 {
		goto aO
	}
	S = p + 1
	goto b
D:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)))
	be = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < be {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = be + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aH
	goto C
E:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bd {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bd + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aG
	goto D
F:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bc {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bc + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aF
	goto E
G:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bb {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bb + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aE
	goto F
ag:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ba = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ba {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = ba + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aD
	goto G
aw:
	dM = m.G1
	dN = Fn1534(m, l3, b+64, b+96, l2, V, dM+40644, 1)
	a = m.M
	if dN < 0 {
		goto d
	}
	goto aC
aB:
	aP = *(*int32)(unsafe.Add(a, uint32(bf+aL)))
	bm = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bm {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bm + 1
aU:
	dL = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b+96+dL<<2))) = aP
	goto P
aA:
	aO = *(*int32)(unsafe.Add(a, uint32(bf+aL)))
	bl = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bl {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bl + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(aN))) = aO
	goto P
aO:
	dX = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if dX == 0 {
		goto am
	}
	dY = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if dY == 0 {
		goto an
	}
	bC = p + 4
	if bC != 2 {
		p = bC
		q = q + 16
		goto aN
	}
	ah = W
	s = Y
	ai = ab
	t = aa
	goto j
M:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bJ {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bJ + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	bK = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bK {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bK + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aX
	if aT != 0 {
		bN = aT
		goto aY
	}
	dZ = m.G5
	bL = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < bL {
		goto aZ
	}
	d0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d0))) = bL + 1
aZ:
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bM
	bN = bM
aY:
	if aU != 0 {
		bP = aU
		goto a0
	}
	d1 = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[7])))
	bO = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bO {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bO + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = af
	bP = af
a0:
	if aV != 0 {
		bR = aV
		goto a2
	}
	d2 = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[7])))
	bQ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bQ {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bQ + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ag
	bR = ag
a2:
	d3 = m.G5
	bS = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < bS {
		goto a4
	}
	d4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d4))) = bS + 1
a4:
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bT
	ah = bN
	s = bP
	ai = bT
	t = bR
	goto j
N:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bI {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bI + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ae
	aT = ae
	aU = bG
	aV = bH
	goto M
O:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bF {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bF + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ad
	bG = ad
	bH = bE
	goto N
av:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bD = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bD {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bD + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ac
	bE = ac
	goto O
ai:
	bX = y + 7192
	goto aj
ak:
	bY = 2
	goto al
Q:
	c5 = 0
	E = c5
	w = c
	F = i
	G = 861
	H = c5
	goto i
ao:
	b3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b3 == 0 {
		goto a8
	}
	eg = m.G22
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = m.Env.PyErr_GivenExceptionMatches(m, b3, eh)
	a = m.M
	if ei == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a8:
	b4 = Fn1488(m, a0)
	a = m.M
	if b4 == 0 {
		goto Q
	}
	f = b4
	goto K
ap:
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < b5 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = b5 + 1
a9:
	b6 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < b6 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = b6 + 1
ba:
	b7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b7 {
		goto R
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b8
	if b8 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
R:
	A = a1
	b9 = b + 64
	ca = 2
	u = a2
	goto aq
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aY
	el = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	e = m.Env.PyObject_VectorcallMethod(m, em, b+64, int32(-2147483642), int32(0))
	a = m.M
	ch = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ch {
		goto S
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ci
	if ci != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
S:
	cj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cj {
		goto T
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ck
	if ck != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
T:
	cl = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cl {
		goto U
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cm
	if cm != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
U:
	if e == 0 {
		cn = m.G1
		Fn1486(m, cn+40538, 856, cn+4243)
		a = m.M
		l = 0
		goto c
	}
	en = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[9])))
	eo = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(eo)+72))
	if cp == 0 {
		goto bb
	}
	ep = m.T0[cp].(func(*base.Module, int32, int32) int32)(m, e, co)
	a = m.M
	d = ep
bc:
	aj = 863
	if d == 0 {
		k = aj
		goto a
	}
	er = m.G18
	if d == er {
		goto V
	}
	es = m.G17
	if d == es {
		goto V
	}
	et = m.G5
	if d != et {
		goto bd
	}
V:
	eu = m.G18
	cr = base.B2i32(d == eu)
be:
	cs = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cs {
		goto W
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ct
	if ct != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
W:
	if cr == 0 {
		goto k
	}
	cu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cu {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cu + 1
bf:
	cv = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[4])))
	a3 = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[10])))
	ew = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, ev, a3, ew)
	a = m.M
	if C == 0 {
		goto bg
	}
	cw = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cw {
		g = C
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = cw + 1
	g = C
X:
	eA = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[11])))
	eB = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(eB)+72))
	if cA == 0 {
		goto bh
	}
	eC = m.T0[cA].(func(*base.Module, int32, int32) int32)(m, g, cz)
	a = m.M
	v = eC
bi:
	if v != 0 {
		goto bj
	}
	al = e
	am = g
	an = 866
	ao = c
	goto H
bb:
	eq = m.Env.PyObject_GetAttr(m, e, co)
	a = m.M
	d = eq
	goto bc
Y:
	L = e
	N = 866
	O = c
	goto w
bk:
	c4 = 871
	if j == 0 {
		L = e
		N = c4
		O = n
		goto w
	}
	E = e
	w = j
	F = 0
	G = c4
	H = n
	goto i
a:
	c3 = m.G1
	Fn1486(m, c3+40538, k, c3+4243)
	a = m.M
	Q = e
	R = 0
	goto v
z:
	eL = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eM = m.G12
	if eL == eM {
		goto bl
	}
	j = 0
	cT = b + 64 | 4
	cU = -2147483646
	n = h
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	eN = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[12])))
	if o == 0 {
		goto bk
	}
	cV = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cV {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = cV + 1
bn:
	cW = m.Env.PyObject_Vectorcall(m, n, cT, cU, o)
	a = m.M
	if j == 0 {
		goto A
	}
	cX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cX {
		goto A
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cY
	if cY != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	cZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cZ {
		goto Z
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c0
	if c0 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Z:
	c1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c1 {
		goto aa
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c2
	if c2 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aa:
	if cW != 0 {
		Q = e
		R = cW
		goto v
	}
	k = 871
	goto a
bo:
	cN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cN {
		k = aj
		goto a
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cO
	if cO != 0 {
		k = aj
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = aj
	goto a
bd:
	cq = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if cq < 0 {
		goto bo
	}
	cr = cq
	goto be
k:
	cJ = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[4])))
	a4 = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[6])))
	eH = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, eG, a4, eH)
	a = m.M
	if D == 0 {
		goto bp
	}
	cK = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cK {
		h = D
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = cK + 1
	h = D
	goto z
bg:
	cx = m.Env.PyErr_Occurred(m)
	a = m.M
	if cx == 0 {
		goto bq
	}
	ex = m.G22
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = m.Env.PyErr_GivenExceptionMatches(m, cx, ey)
	a = m.M
	if ez == 0 {
		goto Y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bq:
	cy = Fn1488(m, a3)
	a = m.M
	if cy == 0 {
		goto Y
	}
	g = cy
	goto X
bh:
	eD = m.Env.PyObject_GetAttr(m, g, cz)
	a = m.M
	v = eD
	goto bi
bj:
	cB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cB {
		goto ab
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cC
	if cC != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aY
	eE = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ak = m.Env.PyObject_VectorcallMethod(m, eF, b+64, int32(-2147483642), int32(0))
	a = m.M
	cD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cD {
		goto ac
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cE
	if cE != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ac:
	cF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cF {
		goto ad
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cG
	if cG != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ad:
	if ak == 0 {
		k = 864
		goto a
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cH {
		goto k
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cI
	if cI != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	goto k
bp:
	cL = m.Env.PyErr_Occurred(m)
	a = m.M
	if cL == 0 {
		goto ae
	}
	eI = m.G22
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = m.Env.PyErr_GivenExceptionMatches(m, cL, eJ)
	a = m.M
	if eK != 0 {
		goto br
	}
	k = 871
	goto a
ae:
	cM = Fn1488(m, a4)
	a = m.M
	if cM != 0 {
		h = cM
		goto z
	}
	k = 871
	goto a
br:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ae
bl:
	a5 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cP = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < cP {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = cP + 1
bs:
	cQ = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < cQ {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = cQ + 1
bt:
	cR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cR {
		goto af
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cS
	if cS != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
af:
	j = a6
	cT = b + 64
	cU = 3
	n = a5
	goto bm
}
func Fn1579(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dE, b, U, dF, V, aD, ba, aE, bb, aF, bc, aG, bd, aH, be, dG int32
	var dH, aI, bf, aJ, aK, aL, bg, bh, aM, aN, bi, dI, bj, bk, dJ, dK int32
	var aO, bl, aP, bm, dL, bn, dM, dN, bo, dO, bp, dP, bq, W, br, dQ int32
	var X, bs, Y, bt, dR, Z, bu, aa, bv, dS, bw, dT, bx, ab, by, aQ int32
	var bz, aR, dU, bA, bB, aS, p, q, dV, dW, dX, dY, bC, r, ac, bD int32
	var bE, ad, bF, bG, bH, ae, bI, aT, aU, aV, aW, bJ, aX, bK, dZ, bL int32
	var d0, bM, bN, d1, af, bO, bP, d2, ag, bQ, bR, d3, bS, d4, bT, ah int32
	var s, ai, t, c, bU, aY, bV, d5, aZ, d6, x, bW, y, d7, bX, bY int32
	var d8, d9, ea, bZ, eb, ec, ed, b0, i, b1, ee, a0, ef, z, b2, b3 int32
	var eg, eh, ei, b4, f, ej, ek, a1, a2, b5, b6, b7, b8, A, b9, ca int32
	var u, cb, B, cc, cd, ce, cf, cg, el, em, e, ch, ci, cj, ck, cl int32
	var cm, cn, en, co, eo, cp, ep, eq, d, aj, er, es, et, eu, cq, cr int32
	var cs, ct, cu, cv, ev, a3, ew, C, cw, cx, ex, ey, ez, cy, g, eA int32
	var cz, eB, cA, eC, eD, v, cB, cC, eE, eF, ak, cD, cE, cF, cG, cH int32
	var cI, cJ, eG, a4, eH, D, cK, cL, eI, eJ, eK, cM, cN, cO, h, eL int32
	var eM, a5, a6, cP, cQ, cR, cS, j, cT, cU, n, eN, o, cV, cW, cX int32
	var cY, cZ, c0, c1, c2, k, c3, c4, c5, a7, E, w, F, G, H, c6 int32
	var c7, al, am, an, ao, c8, c9, I, J, K, L, N, O, da, db, P int32
	var ap, dc, a8, Q, R, dd, de, l, aq, df, dg, ar, dh, di, as, dj int32
	var dk, at, dl, dm, au, dn, do, av, dp, dq, S, aw, eO, eP, eQ, ax int32
	var dr, ds, ay, dt, du, az, dv, dw, aA, dx, dy, aB, dz, dA, aC, dB int32
	var dC, dD, T int32
	var a9, eR, eS, eT int64
	_, _, _ = d7, ea, eQ
	dE = m.G0
	b = dE - 128
	m.G0 = b
	a9 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a9
	U = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dF
	eR = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eT
	if l3 == 0 {
		goto B
	}
	V = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if V < 0 {
		goto d
	}
	if V == 0 {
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
		goto G
	case 5:
		goto ag
	default:
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 66285
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 27538
	d7 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto ai
	}
	bX = y + 6718
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bX
	if l2 < 2 {
		goto ak
	}
	bY = 5
al:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bY
	d8 = m.G15
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = m.Env.PyErr_Format(m, d9, y+124398, b)
	a = m.M
e:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ay == 0 {
		goto l
	}
	dt = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dt {
		goto l
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = du
	if du != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
l:
	az = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if az == 0 {
		goto m
	}
	dv = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dv {
		goto m
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dw
	if dw != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
m:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aA == 0 {
		goto n
	}
	dx = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dx {
		goto n
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dy
	if dy != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
n:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aB == 0 {
		goto o
	}
	dz = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dz {
		goto o
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dA
	if dA != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
o:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aC == 0 {
		goto p
	}
	dB = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dB {
		goto p
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dC
	if dC != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
p:
	dD = m.G1
	Fn1486(m, dD+66181, 911, dD+4243)
	a = m.M
	T = 0
f:
	m.G0 = b + 128
	return T
d:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ax == 0 {
		goto e
	}
	dr = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dr {
		goto e
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ds
	if ds != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aw = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aw + 66285
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aw + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aw + 27538
	eO = m.G15
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = m.Env.PyErr_Format(m, eP, aw+124398, b+32)
	a = m.M
	goto d
am:
	S = p + 2
	goto b
an:
	S = p + 3
	goto b
c:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aq == 0 {
		goto q
	}
	df = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < df {
		goto q
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dg
	if dg != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
q:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ar == 0 {
		goto r
	}
	dh = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dh {
		goto r
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = di
	if di != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
r:
	as = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if as == 0 {
		goto s
	}
	dj = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dj {
		goto s
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dk
	if dk != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
s:
	at = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if at == 0 {
		goto t
	}
	dl = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dl {
		goto t
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dm
	if dm != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
t:
	au = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if au == 0 {
		goto u
	}
	dn = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dn {
		goto u
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = do
	if do != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
u:
	av = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if av == 0 {
		T = l
		goto f
	}
	dp = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dp {
		T = l
		goto f
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dq
	if dq != 0 {
		T = l
		goto f
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	T = l
	goto f
v:
	dd = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dd {
		l = R
		goto c
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = de
	if de != 0 {
		l = R
		goto c
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	l = R
	goto c
g:
	dc = m.G1
	Fn1486(m, dc+66181, ap, dc+4243)
	a = m.M
	a8 = 0
	if P == a8 {
		l = a8
		goto c
	}
	Q = P
	R = a8
	goto v
w:
	da = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < da {
		P = L
		ap = N
		goto g
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = db
	if db != 0 {
		P = L
		ap = N
		goto g
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	P = L
	ap = N
	goto g
h:
	if K == 0 {
		P = I
		ap = J
		goto g
	}
	L = I
	N = J
	O = K
	goto w
H:
	c8 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < c8 {
		I = al
		J = an
		K = ao
		goto h
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = c9
	if c9 != 0 {
		I = al
		J = an
		K = ao
		goto h
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	I = al
	J = an
	K = ao
	goto h
i:
	c6 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < c6 {
		goto I
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = c7
	if c7 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
I:
	if F == 0 {
		I = E
		J = G
		K = H
		goto h
	}
	al = E
	am = F
	an = G
	ao = H
	goto H
J:
	a7 = 0
	E = a7
	w = c
	F = a7
	G = 924
	H = a7
	goto i
x:
	b1 = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[4])))
	a0 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[5])))
	ef = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, ee, a0, ef)
	a = m.M
	if z == 0 {
		goto ao
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b2 {
		f = z
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = b2 + 1
	f = z
K:
	ej = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ek = m.G12
	if ej == ek {
		goto ap
	}
	A = f
	b9 = b + 68
	ca = -2147483647
	u = 0
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	cb = 0
	B = Fn1478(m, A, b9, ca, cb)
	a = m.M
	if u == cb {
		goto y
	}
	cc = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cc {
		goto y
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cd
	if cd != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
y:
	ce = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ce {
		goto L
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cf
	if cf != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
L:
	if B != 0 {
		goto ar
	}
	cg = 0
	E = cg
	w = c
	F = i
	G = 927
	H = cg
	goto i
as:
	bZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bZ == 0 {
		goto at
	}
	eb = m.G22
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = m.Env.PyErr_GivenExceptionMatches(m, bZ, ec)
	a = m.M
	if ed == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
at:
	b0 = Fn1488(m, aZ)
	a = m.M
	if b0 == 0 {
		goto J
	}
	i = b0
	goto x
j:
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bU {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bU + 1
au:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bV = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[4])))
	aZ = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[14])))
	d6 = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, d5, aZ, d6)
	a = m.M
	if x == 0 {
		goto as
	}
	bW = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bW {
		i = x
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bW + 1
	i = x
	goto x
B:
	r = 0
	switch l2 + -2 {
	case 0:
		aT = r
		aU = r
		aV = r
		goto M
	case 1:
		bG = r
		bH = r
		goto N
	case 2:
		bE = r
		goto O
	case 3:
		goto av
	default:
		goto ah
	}
C:
	dG = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(dG)+87)))
	if dH&4 == 0 {
		goto aw
	}
	aI = l2 << 2
	bf = l1 + aI
	aJ = b + 64 + aI
	aK = 0
ax:
	aL = aK << 2
	bg = *(*int32)(unsafe.Add(a, uint32(l3+16+aL)))
	bh = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if bh == 0 {
		goto ay
	}
	aM = aJ + 4
	aN = b + 96 + aI
	bi = bh
az:
	dI = *(*int32)(unsafe.Add(a, uint32(bi)))
	if dI == bg {
		goto aA
	}
	bj = 4
	bk = *(*int32)(unsafe.Add(a, uint32(aM)))
	if bk != 0 {
		aM = aM + bj
		aN = aN + bj
		bi = bk
		goto az
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	dJ = m.G1
	dK = Fn1533(m, bg, b+64, aJ, b+124, dJ+66285)
	a = m.M
	switch dK + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto aB
	}
P:
	bn = aK + 1
	if bn != V {
		aK = bn
		goto ax
	}
aC:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bo != 0 {
		W = bo
		goto aD
	}
	dO = m.G5
	bp = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < bp {
		goto aE
	}
	dP = m.G5
	*(*int32)(unsafe.Add(a, uint32(dP))) = bp + 1
aE:
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bq
	W = bq
aD:
	br = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if br != 0 {
		Y = br
		goto aF
	}
	dQ = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[7])))
	bs = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bs {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bs + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = X
	Y = X
aF:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bt != 0 {
		aa = bt
		goto aH
	}
	dR = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[7])))
	bu = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bu {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bu + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Z
	aa = Z
aH:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bv != 0 {
		ab = bv
		goto aJ
	}
	dS = m.G5
	bw = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < bw {
		goto aK
	}
	dT = m.G5
	*(*int32)(unsafe.Add(a, uint32(dT))) = bw + 1
aK:
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bx
	ab = bx
aJ:
	if 1 < l2 {
		ah = W
		s = Y
		ai = ab
		t = aa
		goto j
	}
	by = (2 - l2) & 3
	if by == 0 {
		aS = l2
		goto aL
	}
	aQ = l2
	bz = by
	aR = b + 96 + l2<<2
aM:
	dU = *(*int32)(unsafe.Add(a, uint32(aR)))
	if dU == 0 {
		S = aQ
		goto b
	}
	bA = aQ + 1
	bB = bz + -1
	if bB != 0 {
		aQ = bA
		bz = bB
		aR = aR + 4
		goto aM
	}
	aS = bA
aL:
	if uint32(l2+1) < 3 {
		ah = W
		s = Y
		ai = ab
		t = aa
		goto j
	}
	p = aS
	q = b + 96 + aS<<2
aN:
	dV = *(*int32)(unsafe.Add(a, uint32(q)))
	if dV == 0 {
		S = p
		goto b
	}
	dW = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if dW != 0 {
		goto aO
	}
	S = p + 1
	goto b
D:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)))
	be = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < be {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = be + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aH
	goto C
E:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bd {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bd + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aG
	goto D
F:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bc {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bc + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aF
	goto E
G:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bb {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bb + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aE
	goto F
ag:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ba = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ba {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = ba + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aD
	goto G
aw:
	dM = m.G1
	dN = Fn1534(m, l3, b+64, b+96, l2, V, dM+66285, 1)
	a = m.M
	if dN < 0 {
		goto d
	}
	goto aC
aB:
	aP = *(*int32)(unsafe.Add(a, uint32(bf+aL)))
	bm = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bm {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bm + 1
aU:
	dL = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b+96+dL<<2))) = aP
	goto P
aA:
	aO = *(*int32)(unsafe.Add(a, uint32(bf+aL)))
	bl = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bl {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bl + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(aN))) = aO
	goto P
aO:
	dX = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if dX == 0 {
		goto am
	}
	dY = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if dY == 0 {
		goto an
	}
	bC = p + 4
	if bC != 2 {
		p = bC
		q = q + 16
		goto aN
	}
	ah = W
	s = Y
	ai = ab
	t = aa
	goto j
M:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bJ {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bJ + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	bK = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bK {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bK + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aX
	if aT != 0 {
		bN = aT
		goto aY
	}
	dZ = m.G5
	bL = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < bL {
		goto aZ
	}
	d0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d0))) = bL + 1
aZ:
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bM
	bN = bM
aY:
	if aU != 0 {
		bP = aU
		goto a0
	}
	d1 = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[7])))
	bO = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bO {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bO + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = af
	bP = af
a0:
	if aV != 0 {
		bR = aV
		goto a2
	}
	d2 = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[7])))
	bQ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bQ {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bQ + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ag
	bR = ag
a2:
	d3 = m.G5
	bS = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < bS {
		goto a4
	}
	d4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d4))) = bS + 1
a4:
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bT
	ah = bN
	s = bP
	ai = bT
	t = bR
	goto j
N:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bI {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bI + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ae
	aT = ae
	aU = bG
	aV = bH
	goto M
O:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bF {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bF + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ad
	bG = ad
	bH = bE
	goto N
av:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bD = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bD {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bD + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ac
	bE = ac
	goto O
ai:
	bX = y + 7192
	goto aj
ak:
	bY = 2
	goto al
Q:
	c5 = 0
	E = c5
	w = c
	F = i
	G = 927
	H = c5
	goto i
ao:
	b3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b3 == 0 {
		goto a8
	}
	eg = m.G22
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = m.Env.PyErr_GivenExceptionMatches(m, b3, eh)
	a = m.M
	if ei == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a8:
	b4 = Fn1488(m, a0)
	a = m.M
	if b4 == 0 {
		goto Q
	}
	f = b4
	goto K
ap:
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < b5 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = b5 + 1
a9:
	b6 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < b6 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = b6 + 1
ba:
	b7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b7 {
		goto R
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b8
	if b8 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
R:
	A = a1
	b9 = b + 64
	ca = 2
	u = a2
	goto aq
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aY
	el = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	e = m.Env.PyObject_VectorcallMethod(m, em, b+64, int32(-2147483642), int32(0))
	a = m.M
	ch = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ch {
		goto S
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ci
	if ci != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
S:
	cj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cj {
		goto T
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ck
	if ck != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
T:
	cl = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cl {
		goto U
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cm
	if cm != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
U:
	if e == 0 {
		cn = m.G1
		Fn1486(m, cn+66181, 922, cn+4243)
		a = m.M
		l = 0
		goto c
	}
	en = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[9])))
	eo = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(eo)+72))
	if cp == 0 {
		goto bb
	}
	ep = m.T0[cp].(func(*base.Module, int32, int32) int32)(m, e, co)
	a = m.M
	d = ep
bc:
	aj = 929
	if d == 0 {
		k = aj
		goto a
	}
	er = m.G18
	if d == er {
		goto V
	}
	es = m.G17
	if d == es {
		goto V
	}
	et = m.G5
	if d != et {
		goto bd
	}
V:
	eu = m.G18
	cr = base.B2i32(d == eu)
be:
	cs = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cs {
		goto W
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ct
	if ct != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
W:
	if cr == 0 {
		goto k
	}
	cu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cu {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cu + 1
bf:
	cv = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[4])))
	a3 = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[15])))
	ew = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, ev, a3, ew)
	a = m.M
	if C == 0 {
		goto bg
	}
	cw = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cw {
		g = C
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = cw + 1
	g = C
X:
	eA = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[11])))
	eB = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(eB)+72))
	if cA == 0 {
		goto bh
	}
	eC = m.T0[cA].(func(*base.Module, int32, int32) int32)(m, g, cz)
	a = m.M
	v = eC
bi:
	if v != 0 {
		goto bj
	}
	al = e
	am = g
	an = 932
	ao = c
	goto H
bb:
	eq = m.Env.PyObject_GetAttr(m, e, co)
	a = m.M
	d = eq
	goto bc
Y:
	L = e
	N = 932
	O = c
	goto w
bk:
	c4 = 937
	if j == 0 {
		L = e
		N = c4
		O = n
		goto w
	}
	E = e
	w = j
	F = 0
	G = c4
	H = n
	goto i
a:
	c3 = m.G1
	Fn1486(m, c3+66181, k, c3+4243)
	a = m.M
	Q = e
	R = 0
	goto v
z:
	eL = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eM = m.G12
	if eL == eM {
		goto bl
	}
	j = 0
	cT = b + 64 | 4
	cU = -2147483646
	n = h
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	eN = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[12])))
	if o == 0 {
		goto bk
	}
	cV = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cV {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = cV + 1
bn:
	cW = m.Env.PyObject_Vectorcall(m, n, cT, cU, o)
	a = m.M
	if j == 0 {
		goto A
	}
	cX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cX {
		goto A
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cY
	if cY != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	cZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cZ {
		goto Z
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c0
	if c0 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Z:
	c1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c1 {
		goto aa
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c2
	if c2 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aa:
	if cW != 0 {
		Q = e
		R = cW
		goto v
	}
	k = 937
	goto a
bo:
	cN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cN {
		k = aj
		goto a
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cO
	if cO != 0 {
		k = aj
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = aj
	goto a
bd:
	cq = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if cq < 0 {
		goto bo
	}
	cr = cq
	goto be
k:
	cJ = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[4])))
	a4 = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[14])))
	eH = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, eG, a4, eH)
	a = m.M
	if D == 0 {
		goto bp
	}
	cK = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cK {
		h = D
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = cK + 1
	h = D
	goto z
bg:
	cx = m.Env.PyErr_Occurred(m)
	a = m.M
	if cx == 0 {
		goto bq
	}
	ex = m.G22
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = m.Env.PyErr_GivenExceptionMatches(m, cx, ey)
	a = m.M
	if ez == 0 {
		goto Y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bq:
	cy = Fn1488(m, a3)
	a = m.M
	if cy == 0 {
		goto Y
	}
	g = cy
	goto X
bh:
	eD = m.Env.PyObject_GetAttr(m, g, cz)
	a = m.M
	v = eD
	goto bi
bj:
	cB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cB {
		goto ab
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cC
	if cC != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aY
	eE = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ak = m.Env.PyObject_VectorcallMethod(m, eF, b+64, int32(-2147483642), int32(0))
	a = m.M
	cD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cD {
		goto ac
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cE
	if cE != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ac:
	cF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cF {
		goto ad
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cG
	if cG != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ad:
	if ak == 0 {
		k = 930
		goto a
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cH {
		goto k
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cI
	if cI != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	goto k
bp:
	cL = m.Env.PyErr_Occurred(m)
	a = m.M
	if cL == 0 {
		goto ae
	}
	eI = m.G22
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = m.Env.PyErr_GivenExceptionMatches(m, cL, eJ)
	a = m.M
	if eK != 0 {
		goto br
	}
	k = 937
	goto a
ae:
	cM = Fn1488(m, a4)
	a = m.M
	if cM != 0 {
		h = cM
		goto z
	}
	k = 937
	goto a
br:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ae
bl:
	a5 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cP = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < cP {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = cP + 1
bs:
	cQ = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < cQ {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = cQ + 1
bt:
	cR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cR {
		goto af
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cS
	if cS != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
af:
	j = a6
	cT = b + 64
	cU = 3
	n = a5
	goto bm
}
func Fn1593(m *base.Module) int32 {
	a := m.M
	var aU, b, X, c, R, aV, aW, aX, aY, aZ, Y, S, a0, a1, a2, a3 int32
	var a4, Z, E, a5, aa, a6, a7, a8, a9, ab, F, ba, ac, bb, bc, bd int32
	var be, ad, T, bf, bg, bh, bi, bj, ae, G, bk, bl, bm, bn, bo, bp int32
	var af, n, bq, br, bs, bt, bu, bv, bw, bx, ag, o, by, bz, bA, bB int32
	var bC, bD, bE, bF, ah, f, bG, bH, bI, bJ, bK, bL, bM, bN, bO, ai int32
	var H, bP, bQ, bR, bS, bT, bU, aj, I, bV, bW, bX, bY, bZ, b0, ak int32
	var d, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, al, g, cb, cc, cd int32
	var ce, cf, cg, ch, ci, cj, am, p, ck, cl, cm, cn, co, cp, cq, cr int32
	var an, q, cs, ct, cu, cv, cw, cx, cy, cz, ao, r, cA, cB, cC, cD int32
	var cE, cF, cG, cH, ap, s, cI, cJ, cK, cL, cM, cN, cO, cP, aq, J int32
	var cQ, cR, cS, cT, cU, cV, ar, t, cW, cX, cY, cZ, c0, c1, c2, c3 int32
	var as, u, c4, c5, c6, c7, c8, c9, da, db, at, v, dc, dd, de, df int32
	var dg, dh, di, dj, au, w, dk, dl, dm, dn, do, dp, dq, dr, av, K int32
	var ds, dt, du, dv, dw, dx, aw, h, dy, dz, dA, dB, dC, dD, dE, dF int32
	var dG, ax, L, dH, dI, dJ, dK, dL, dM, ay, i, dN, dO, dP, dQ, dR int32
	var dS, dT, dU, dV, az, N, dW, dX, dY, dZ, d0, d1, aA, j, d2, d3 int32
	var d4, d5, d6, d7, d8, d9, ea, aB, x, eb, ec, ed, ee, ef, eg, eh int32
	var ei, aC, k, ej, ek, el, em, en, eo, ep, eq, er, aD, y, es, et int32
	var eu, ev, ew, ex, ey, ez, aE, e, eA, eB, eC, eD, eE, eF, eG, eH int32
	var eI, eJ, aF, z, eK, eL, eM, eN, eO, eP, eQ, eR, aG, O, eS, eT int32
	var eU, eV, eW, eX, aH, l, eY, eZ, e0, e1, e2, e3, e4, e5, e6, aI int32
	var P, e7, e8, e9, fa, fb, fc, aJ, A, fd, fe, ff, fg, fh, fi, fj int32
	var fk, aK, B, fl, fm, fn, fo, fp, fq, fr, fs, aL, C, ft, fu, fv int32
	var fw, fx, fy, fz, fA, aM, D, fB, fC, fD, fE, fF, fG, fH, fI, aN int32
	var Q, fJ, fK, fL, fM, fN, fO, aO, aP, aQ, V, aR, W, aS, aT, U int32
	aU = m.G0
	b = aU - 208
	m.G0 = b
	X = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		U = X
		goto b
	}
	R = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[18])))
	aY = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[19])))
	aZ = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[20])))
	Y = Fn1611(m, b+172, b+176, aX, aY, aZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[21]))) = Y
	if Y == 0 {
		goto a
	}
	S = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[18])))
	a3 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[19])))
	a4 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[20])))
	Z = Fn1611(m, b+168, b+176, a2, a3, a4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[23]))) = Z
	if Z == 0 {
		goto a
	}
	E = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = a5
	aa = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aa
	a6 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[18])))
	a8 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[26])))
	a9 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[27])))
	ab = Fn1611(m, b+164, b+176, a7, a8, a9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[28]))) = ab
	if ab == 0 {
		goto a
	}
	F = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ba
	ac = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ac
	bb = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[18])))
	bd = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[31])))
	be = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[32])))
	ad = Fn1611(m, b+160, b+176, bc, bd, be, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[33]))) = ad
	if ad == 0 {
		goto a
	}
	T = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[18])))
	bi = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[35])))
	bj = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[36])))
	ae = Fn1611(m, b+156, b+176, bh, bi, bj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[37]))) = ae
	if ae == 0 {
		goto a
	}
	G = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[18])))
	bo = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[39])))
	bp = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[40])))
	af = Fn1611(m, b+152, b+176, bn, bo, bp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[41]))) = af
	if af == 0 {
		goto a
	}
	n = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[18])))
	bw = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[47])))
	bx = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[48])))
	ag = Fn1611(m, b+148, b+176, bv, bw, bx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[49]))) = ag
	if ag == 0 {
		goto a
	}
	o = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[18])))
	bE = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[52])))
	bF = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[53])))
	ah = Fn1611(m, b+144, b+176, bD, bE, bF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[54]))) = ah
	if ah == 0 {
		goto a
	}
	f = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[18])))
	bN = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[47])))
	bO = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[57])))
	ai = Fn1611(m, b+140, b+176, bM, bN, bO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[58]))) = ai
	if ai == 0 {
		goto a
	}
	H = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[18])))
	bT = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[61])))
	bU = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[62])))
	aj = Fn1611(m, b+136, b+176, bS, bT, bU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[63]))) = aj
	if aj == 0 {
		goto a
	}
	I = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[18])))
	bZ = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[65])))
	b0 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[66])))
	ak = Fn1611(m, b+132, b+176, bY, bZ, b0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[67]))) = ak
	if ak == 0 {
		goto a
	}
	d = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[18])))
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[47])))
	ca = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[70])))
	al = Fn1611(m, b+128, b+176, b8, b9, ca, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[71]))) = al
	if al == 0 {
		goto a
	}
	g = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[18])))
	ci = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[47])))
	cj = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[73])))
	am = Fn1611(m, b+124, b+176, ch, ci, cj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[74]))) = am
	if am == 0 {
		goto a
	}
	p = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[18])))
	cq = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[79])))
	cr = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[80])))
	an = Fn1611(m, b+120, b+176, cp, cq, cr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[81]))) = an
	if an == 0 {
		goto a
	}
	q = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[18])))
	cy = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[47])))
	cz = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[83])))
	ao = Fn1611(m, b+116, b+176, cx, cy, cz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[84]))) = ao
	if ao == 0 {
		goto a
	}
	r = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[18])))
	cG = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[79])))
	cH = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[86])))
	ap = Fn1611(m, b+112, b+176, cF, cG, cH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[87]))) = ap
	if ap == 0 {
		goto a
	}
	s = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[18])))
	cO = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[79])))
	cP = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[89])))
	aq = Fn1611(m, b+108, b+176, cN, cO, cP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[90]))) = aq
	if aq == 0 {
		goto a
	}
	J = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[18])))
	cU = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[65])))
	cV = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[92])))
	ar = Fn1611(m, b+104, b+176, cT, cU, cV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[93]))) = ar
	if ar == 0 {
		goto a
	}
	t = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[18])))
	c2 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[79])))
	c3 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[80])))
	as = Fn1611(m, b+100, b+176, c1, c2, c3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[95]))) = as
	if as == 0 {
		goto a
	}
	u = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[18])))
	da = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[47])))
	db = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[83])))
	at = Fn1611(m, b+96, b+176, c9, da, db, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[97]))) = at
	if at == 0 {
		goto a
	}
	v = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = de
	df = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[18])))
	di = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[79])))
	dj = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[86])))
	au = Fn1611(m, b+92, b+176, dh, di, dj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[99]))) = au
	if au == 0 {
		goto a
	}
	w = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[18])))
	dq = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[79])))
	dr = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[89])))
	av = Fn1611(m, b+88, b+176, dp, dq, dr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[101]))) = av
	if av == 0 {
		goto a
	}
	K = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[18])))
	dw = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[65])))
	dx = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[103])))
	aw = Fn1611(m, b+84, b+176, dv, dw, dx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[104]))) = aw
	if aw == 0 {
		goto a
	}
	h = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[18])))
	dF = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[47])))
	dG = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[106])))
	ax = Fn1611(m, b+80, b+176, dE, dF, dG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[107]))) = ax
	if ax == 0 {
		goto a
	}
	L = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[18])))
	dL = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[65])))
	dM = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[109])))
	ay = Fn1611(m, b+76, b+176, dK, dL, dM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[110]))) = ay
	if ay == 0 {
		goto a
	}
	i = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[18])))
	dU = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[47])))
	dV = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[106])))
	az = Fn1611(m, b+72, b+176, dT, dU, dV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[112]))) = az
	if az == 0 {
		goto a
	}
	N = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[18])))
	d0 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[65])))
	d1 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[114])))
	aA = Fn1611(m, b+68, b+176, dZ, d0, d1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[115]))) = aA
	if aA == 0 {
		goto a
	}
	j = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[18])))
	d9 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[47])))
	ea = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[117])))
	aB = Fn1611(m, b+64, b+176, d8, d9, ea, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[118]))) = aB
	if aB == 0 {
		goto a
	}
	x = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[18])))
	eh = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[120])))
	ei = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[80])))
	aC = Fn1611(m, b+60, b+176, eg, eh, ei, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[121]))) = aC
	if aC == 0 {
		goto a
	}
	k = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ek
	el = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = el
	em = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = em
	en = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[18])))
	eq = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[47])))
	er = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[123])))
	aD = Fn1611(m, b+56, b+176, ep, eq, er, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[124]))) = aD
	if aD == 0 {
		goto a
	}
	y = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = es
	et = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[18])))
	ey = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[120])))
	ez = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[126])))
	aE = Fn1611(m, b+52, b+176, ex, ey, ez, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[127]))) = aE
	if aE == 0 {
		goto a
	}
	e = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eF
	eG = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[18])))
	eI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[47])))
	eJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[129])))
	aF = Fn1611(m, b+48, b+176, eH, eI, eJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[130]))) = aF
	if aF == 0 {
		goto a
	}
	z = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[18])))
	eQ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[120])))
	eR = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[132])))
	aG = Fn1611(m, b+44, b+176, eP, eQ, eR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[133]))) = aG
	if aG == 0 {
		goto a
	}
	O = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[18])))
	eW = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[65])))
	eX = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[135])))
	aH = Fn1611(m, b+40, b+176, eV, eW, eX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[136]))) = aH
	if aH == 0 {
		goto a
	}
	l = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[18])))
	e5 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[47])))
	e6 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[106])))
	aI = Fn1611(m, b+36, b+176, e4, e5, e6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[138]))) = aI
	if aI == 0 {
		goto a
	}
	P = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[18])))
	fb = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[65])))
	fc = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[140])))
	aJ = Fn1611(m, b+32, b+176, fa, fb, fc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[141]))) = aJ
	if aJ == 0 {
		goto a
	}
	A = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[18])))
	fj = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[143])))
	fk = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[80])))
	aK = Fn1611(m, b+28, b+176, fi, fj, fk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[144]))) = aK
	if aK == 0 {
		goto a
	}
	B = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fn
	fo = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = fo
	fp = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[18])))
	fr = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[47])))
	fs = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[83])))
	aL = Fn1611(m, b+24, b+176, fq, fr, fs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[146]))) = aL
	if aL == 0 {
		goto a
	}
	C = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fu
	fv = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = fw
	fx = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[18])))
	fz = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[143])))
	fA = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[86])))
	aM = Fn1611(m, b+20, b+176, fy, fz, fA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[148]))) = aM
	if aM == 0 {
		goto a
	}
	D = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fB
	fC = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fC
	fD = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fD
	fE = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[18])))
	fH = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[143])))
	fI = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[89])))
	aN = Fn1611(m, b+16, b+176, fG, fH, fI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[150]))) = aN
	if aN == 0 {
		goto a
	}
	Q = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fJ
	fK = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fK
	fL = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[18])))
	fN = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[65])))
	fO = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[152])))
	aO = Fn1611(m, b+12, b+176, fM, fN, fO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[153]))) = aO
	if aO == 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		U = 0
		goto b
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	V = 0
	if aQ == V {
		aT = V
		goto c
	}
	U = V
b:
	m.G0 = b + 208
	return U
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	U = aT
	goto b
a:
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aR {
		U = X
		goto b
	}
	W = -1
	aS = aR + W
	*(*int32)(unsafe.Add(a, uint32(c))) = aS
	if aS != 0 {
		U = W
		goto b
	}
	aT = W
	goto c
}
func Fn2063(m *base.Module) int32 {
	a := m.M
	var ak, b, E, c, o, al, am, an, ao, ap, aq, ar, as, F, d, at int32
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var G, H, B, aK, aL, aM, aN, I, h, aO, aP, aQ, aR, aS, aT, aU int32
	var aV, aW, aX, J, s, aY, aZ, a0, a1, a2, a3, K, t, a4, a5, a6 int32
	var a7, a8, L, u, a9, ba, bb, bc, bd, N, q, be, bf, bg, bh, bi int32
	var bj, bk, O, v, bl, bm, bn, bo, bp, P, w, bq, br, bs, bt, bu int32
	var Q, i, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, R, j, bF, bG int32
	var bH, bI, bJ, bK, bL, bM, bN, bO, S, k, bP, bQ, bR, bS, bT, bU int32
	var bV, bW, bX, bY, T, g, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8 int32
	var b9, ca, cb, cc, cd, U, f, ce, cf, cg, ch, ci, cj, ck, cl, cm int32
	var cn, co, cp, cq, cr, cs, ct, V, l, cu, cv, cw, cx, cy, cz, cA int32
	var cB, cC, W, x, cD, cE, cF, cG, cH, X, r, cI, cJ, cK, cL, cM int32
	var cN, cO, Y, e, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0 int32
	var c1, c2, c3, c4, c5, Z, n, c6, c7, c8, c9, da, db, dc, dd, de int32
	var aa, p, df, dg, ab, dh, di, dj, dk, dl, ac, y, dm, dn, do, dp int32
	var dq, ad, z, dr, ds, dt, du, dv, ae, af, ag, C, ah, D, ai, aj int32
	var A int32
	ak = m.G0
	b = ak - 160
	m.G0 = b
	E = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		A = E
		goto b
	}
	o = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = al
	am = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = am
	an = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[159])))
	ar = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[160])))
	as = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[161])))
	F = Fn2088(m, b+92, b+96, aq, ar, as, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[162]))) = F
	if F == 0 {
		goto a
	}
	d = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = at
	au = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = au
	av = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[159])))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[160])))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[175])))
	G = Fn2088(m, b+88, b+96, aH, aI, aJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[176]))) = G
	if G == 0 {
		goto a
	}
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = H
	B = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[159])))
	aM = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[178])))
	aN = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[179])))
	I = Fn2088(m, b+84, b+96, aL, aM, aN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[180]))) = I
	if I == H {
		goto a
	}
	h = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[159])))
	aW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[184])))
	aX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[185])))
	J = Fn2088(m, b+80, b+96, aV, aW, aX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[186]))) = J
	if J == 0 {
		goto a
	}
	s = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[159])))
	a2 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[188])))
	a3 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[189])))
	K = Fn2088(m, b+76, b+96, a1, a2, a3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[190]))) = K
	if K == 0 {
		goto a
	}
	t = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[159])))
	a7 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[164])))
	a8 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[192])))
	L = Fn2088(m, b+72, b+96, a6, a7, a8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[193]))) = L
	if L == 0 {
		goto a
	}
	u = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[159])))
	bc = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[166])))
	bd = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[195])))
	N = Fn2088(m, b+68, b+96, bb, bc, bd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[196]))) = N
	if N == 0 {
		goto a
	}
	q = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[159])))
	bj = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[188])))
	bk = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[198])))
	O = Fn2088(m, b+64, b+96, bi, bj, bk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[199]))) = O
	if O == 0 {
		goto a
	}
	v = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[159])))
	bo = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[166])))
	bp = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[201])))
	P = Fn2088(m, b+60, b+96, bn, bo, bp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[202]))) = P
	if P == 0 {
		goto a
	}
	w = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[159])))
	bt = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[204])))
	bu = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[205])))
	Q = Fn2088(m, b+56, b+96, bs, bt, bu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[206]))) = Q
	if Q == 0 {
		goto a
	}
	i = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[159])))
	bD = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[211])))
	bE = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[212])))
	R = Fn2088(m, b+52, b+96, bC, bD, bE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[213]))) = R
	if R == 0 {
		goto a
	}
	j = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[159])))
	bN = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[211])))
	bO = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[215])))
	S = Fn2088(m, b+48, b+96, bM, bN, bO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[216]))) = S
	if S == 0 {
		goto a
	}
	k = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[159])))
	bX = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[211])))
	bY = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[218])))
	T = Fn2088(m, b+44, b+96, bW, bX, bY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[219]))) = T
	if T == 0 {
		goto a
	}
	g = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[159])))
	cc = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[221])))
	cd = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[222])))
	U = Fn2088(m, b+40, b+96, cb, cc, cd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[223]))) = U
	if U == 0 {
		goto a
	}
	f = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[159])))
	cs = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[160])))
	ct = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[225])))
	V = Fn2088(m, b+36, b+96, cr, cs, ct, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[226]))) = V
	if V == 0 {
		goto a
	}
	l = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[159])))
	cB = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[188])))
	cC = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[228])))
	W = Fn2088(m, b+32, b+96, cA, cB, cC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[229]))) = W
	if W == 0 {
		goto a
	}
	x = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[159])))
	cG = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[231])))
	cH = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[232])))
	X = Fn2088(m, b+28, b+96, cF, cG, cH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[233]))) = X
	if X == 0 {
		goto a
	}
	r = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[159])))
	cN = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[221])))
	cO = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[235])))
	Y = Fn2088(m, b+24, b+96, cM, cN, cO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[236]))) = Y
	if Y == 0 {
		goto a
	}
	e = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[159])))
	c4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[221])))
	c5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[240])))
	Z = Fn2088(m, b+20, b+96, c3, c4, c5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[241]))) = Z
	if Z == 0 {
		goto a
	}
	n = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = da
	db = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[159])))
	dd = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[211])))
	de = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[244])))
	aa = Fn2088(m, b+16, b+96, dc, dd, de, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[245]))) = aa
	if aa == 0 {
		goto a
	}
	p = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dg
	ab = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ab
	dh = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[159])))
	dk = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[249])))
	dl = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[250])))
	ac = Fn2088(m, b+12, b+96, dj, dk, dl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[251]))) = ac
	if ac == 0 {
		goto a
	}
	y = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[159])))
	dp = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[253])))
	dq = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[254])))
	ad = Fn2088(m, b+8, b+96, do, dp, dq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[255]))) = ad
	if ad == 0 {
		goto a
	}
	z = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[159])))
	du = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[257])))
	dv = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[258])))
	ae = Fn2088(m, b+4, b+96, dt, du, dv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[259]))) = ae
	if ae == 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		A = 0
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	C = 0
	if ag == C {
		aj = C
		goto c
	}
	A = C
b:
	m.G0 = b + 160
	return A
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	A = aj
	goto b
a:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		A = E
		goto b
	}
	D = -1
	ai = ah + D
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		A = D
		goto b
	}
	aj = D
	goto c
}
func Fn3380(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dW, b, bz, dX, aU, aV, bA, aW, bB, aX, dY, dZ, bC, d0, as, bD int32
	var aY, d1, at, d2, d3, d4, au, bE, bF, av, bG, aZ, a0, bH, d5, aw int32
	var bI, e, ax, d6, d7, bJ, d8, bK, d9, T, ea, bL, bM, bN, eb, ec int32
	var ed, ay, bO, bP, bQ, ee, h, ef, a1, eg, bR, eh, ei, ej, ek, t int32
	var az, bS, a2, bT, el, em, X, a3, bU, a4, u, en, a5, v, eo, bV int32
	var a6, bW, a7, bX, ep, w, x, aA, bY, Y, bZ, aB, b0, b1, b2, b3 int32
	var b4, b5, eq, er, es, aC, b6, b7, b8, U, et, a8, y, eu, b9, a9 int32
	var ca, ba, cb, ev, z, A, B, ew, cc, bb, ex, cd, ey, ez, c, eA int32
	var eB, eC, aD, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, C, eD, bc int32
	var D, eE, co, bd, cp, be, cq, eF, E, i, j, cr, eG, eH, Z, aa int32
	var cs, ct, bf, bg, cu, cv, aE, F, aF, r, cw, d, cx, cy, cz, cA int32
	var cB, cC, cD, cE, cF, cG, eI, eJ, cH, ab, eK, G, s, eL, cI, eM int32
	var eN, eO, eP, eQ, bh, cJ, bi, cK, eR, cL, bj, cM, eS, eT, bk, eU int32
	var aG, cN, aH, cO, cP, cQ, cR, aI, cS, cT, cU, cV, ac, cW, cX, cY int32
	var V, eV, eW, cZ, eX, c0, eY, eZ, k, e0, bl, e1, c1, e2, e3, e4 int32
	var e5, H, aJ, c2, bm, c3, e6, e7, ad, c4, c5, c6, c7, e8, l, e9 int32
	var fa, bn, fb, c8, n, fc, fd, fe, ff, fg, aK, c9, da, fh, ae, bo int32
	var db, bp, dc, dd, de, df, af, dg, bq, br, bs, fi, fj, bt, dh, fk int32
	var fl, ag, di, dj, ah, dk, dl, dm, dn, do, dp, dq, ai, aj, ak, dr int32
	var ds, aL, dt, du, dv, dw, dx, dy, I, J, K, L, dz, bu, bv, al int32
	var am, an, dA, dB, dC, fm, fn, ao, dD, aM, dE, dF, fo, bw, dG, fp int32
	var fq, aN, aO, fr, fs, ap, dH, dI, dJ, dK, aP, aQ, aR, bx, dL, dM int32
	var o, p, q, dN, by, N, O, P, dO, dP, Q, R, S, dQ, dR, f int32
	var g, aS, dS, dT, aT, dU, dV, aq, ar int32
	var ft int64
	var W float64
	_, _, _ = d4, ea, ed
	dW = m.G0
	b = dW - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	bz = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dX
	ft = *(*int64)(unsafe.Add(a, uint32(bz)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ft
	if l3 == 0 {
		goto L
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aU < 0 {
		goto q
	}
	if aU == 0 {
		goto L
	}
	switch l2 {
	case 0:
		goto M
	case 1:
		goto N
	case 2:
		goto ah
	default:
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = T + 7606
	ea = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aj
	}
	bL = T + 6718
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bL
	if l2 < 1 {
		goto al
	}
	bM = 2
am:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bM
	if l2 < 1 {
		goto an
	}
	bN = T + 27538
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bN
	eb = m.G15
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = m.Env.PyErr_Format(m, ec, T+124398, b)
	a = m.M
i:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ay == 0 {
		goto r
	}
	bO = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bO {
		goto r
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = bP
	if bP != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
r:
	bQ = m.G1
	Fn3188(m, bQ+7597, 193, bQ+2677)
	a = m.M
	aq = b
	ar = 0
j:
	m.G0 = aq + 80
	return ar
a:
	aS = *(*int32)(unsafe.Add(a, uint32(f)+72))
	if aS == 0 {
		goto s
	}
	dS = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dS {
		goto s
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = dT
	if dT != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
s:
	aT = *(*int32)(unsafe.Add(a, uint32(f)+76))
	if aT == 0 {
		aq = f
		ar = g
		goto j
	}
	dU = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dU {
		aq = f
		ar = g
		goto j
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = dV
	if dV != 0 {
		aq = f
		ar = g
		goto j
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	aq = f
	ar = g
	goto j
k:
	if Q == 0 {
		f = R
		g = S
		goto a
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dQ {
		f = R
		g = S
		goto a
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dR
	if dR != 0 {
		f = R
		g = S
		goto a
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	f = R
	g = S
	goto a
e:
	dO = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dO {
		Q = O
		R = b
		S = P
		goto k
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dP
	if dP != 0 {
		Q = O
		R = b
		S = P
		goto k
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	Q = O
	R = b
	S = P
	goto k
O:
	*(*int32)(unsafe.Add(a, uint32(by))) = dN + 1
	N = c
	O = d
	P = by
	goto e
b:
	if o == 0 {
		Q = p
		R = b
		S = q
		goto k
	}
	N = o
	O = p
	P = q
	goto e
P:
	bx = 0
	dL = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dL {
		o = aP
		p = aQ
		q = bx
		goto b
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = dM
	if dM != 0 {
		o = aP
		p = aQ
		q = bx
		goto b
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	o = aP
	p = aQ
	q = bx
	goto b
f:
	fo = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[262])))
	dG = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < dG {
		aN = bw
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = dG + 1
	fp = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[262])))
	aN = fq
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aN
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aO
	fr = m.G9
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ap = Fn3215(m, fs, b+60, -2147483647, aO)
	a = m.M
	if ap == aO {
		goto t
	}
	dH = 0
	Fn3223(m, ap, dH, dH)
	a = m.M
	dI = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dI {
		goto t
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dJ
	if dJ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
t:
	dK = m.G1
	Fn3188(m, dK+7597, 229, dK+2677)
	a = m.M
	if aN == 0 {
		N = c
		O = d
		P = aO
		goto e
	}
	aP = c
	aQ = d
	aR = aN
	goto P
c:
	dF = *(*int32)(unsafe.Add(a, uint32(d)))
	if dF < 1073741824 {
		dN = dF
		by = d
		goto O
	}
	N = c
	O = d
	P = d
	goto e
Q:
	if dE != 0 {
		goto f
	}
	goto c
l:
	dE = int32(uint32(aM) >> 31)
	goto Q
u:
	if ao == 0 {
		goto c
	}
	if ae&2 != 0 {
		goto aq
	}
	dD = ao
ar:
	aM = dD
	goto l
as:
	fm = *(*int32)(unsafe.Add(a, uint32(d)+12))
	fn = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ao = fm - fn
	goto u
R:
	o = dB
	p = dC
	q = 0
	goto b
g:
	dA = m.G1
	Fn3188(m, dA+7597, an, dA+2677)
	a = m.M
	dB = al
	dC = am
	goto R
v:
	al = 0
	am = bu
	an = bv
	goto g
at:
	Fn3187(m, u, x, aA, w)
	a = m.M
	bu = 0
	bv = 208
	goto v
d:
	dz = m.G1
	Fn3188(m, dz+7597, K, dz+2677)
	a = m.M
	aP = I
	aQ = J
	aR = L
	goto P
S:
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
	I = dy
	J = du
	K = dw
	L = dx
	goto d
au:
	ds = bU + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ds
	aL = 0
	dt = 205
	if ds != 0 {
		I = aL
		J = aL
		K = dt
		L = t
		goto d
	}
	du = aL
	dv = X
	dw = dt
	dx = t
	dy = aL
	goto S
h:
	dr = m.G1
	Fn3188(m, dr+7597, ak, dr+2677)
	a = m.M
	dB = ai
	dC = aj
	goto R
T:
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
	ai = dq
	aj = dn
	ak = dp
	goto h
av:
	if aJ <= 1073741823 {
		goto aw
	}
	ai = c
	aj = d
	ak = 224
	goto h
ax:
	if az <= 1073741823 {
		goto ay
	}
	di = 0
	ai = di
	aj = di
	ak = 203
	goto h
az:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	u = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	en = *(*int32)(unsafe.Add(a, uint32(u)+92))
	a5 = en
aA:
	v = *(*int32)(unsafe.Add(a, uint32(a5)))
	if v == 0 {
		goto aB
	}
	eo = m.G5
	if v != eo {
		goto aC
	}
aB:
	bV = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	if bV != 0 {
		a5 = bV
		goto aA
	}
	a6 = 0
	w = a6
	x = a6
	aA = a6
aD:
	bY = m.Env.PyObject_Size(m, a4)
	a = m.M
	if bY == -1 {
		goto U
	}
	Y = m.Env.PyLong_FromSsize_t(m, bY)
	a = m.M
	if Y == 0 {
		goto U
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(u)+92))
	aB = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = aA
	if aB == 0 {
		goto w
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < b0 {
		goto w
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = b1
	if b1 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
w:
	if x == 0 {
		goto x
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b2 {
		goto x
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b3
	if b3 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
x:
	if w != 0 {
		goto aE
	}
	f = b
	g = Y
	goto a
V:
	if h != 0 {
		goto aF
	}
	bu = 0
	bv = 204
	goto v
aG:
	ee = m.Env.PyObject_GetAttr(m, ax, bJ)
	a = m.M
	h = ee
	goto V
m:
	ax = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+87)))
	if d6&1 != 0 {
		goto az
	}
	d7 = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[263])))
	d8 = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(d8)+72))
	if bK == 0 {
		goto aG
	}
	d9 = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, ax, bJ)
	a = m.M
	h = d9
	goto V
L:
	switch l2 + -1 {
	case 0:
		aZ = 0
		goto W
	case 1:
		goto aH
	default:
		goto ai
	}
q:
	au = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if au == 0 {
		goto i
	}
	bE = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bE {
		goto i
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = bF
	if bF != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	goto i
M:
	aX = 0
	dY = m.G1
	dZ = Fn3302(m, l3, l1+l2<<2, b+56, aX, b+72, l2, aU, dY+7606, aX)
	a = m.M
	if dZ < aX {
		goto q
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bC != 0 {
		aY = bC
		goto aI
	}
	d0 = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[264])))
	bD = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bD {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bD + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = as
	aY = as
aI:
	if l2 != 0 {
		e = aY
		goto m
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if d1 != 0 {
		e = aY
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = at + 7606
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = at + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = at + 124857
	d2 = m.G15
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = m.Env.PyErr_Format(m, d3, at+124398, b+32)
	a = m.M
	goto q
N:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)))
	bB = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bB {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bB + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aW
	goto M
ah:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bA {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bA + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aV
	goto N
W:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bH = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < bH {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = bH + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a0
	if aZ != 0 {
		e = aZ
		goto m
	}
	d5 = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[264])))
	bI = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bI {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bI + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aw
	e = aw
	goto m
aH:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bG {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bG + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = av
	aZ = av
	goto W
aj:
	bL = T + 7192
	goto ak
al:
	bM = 1
	goto am
an:
	bN = T + 124857
	goto ao
aF:
	ef = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[265])))
	eg = m.G5
	if a1 == eg {
		goto aP
	}
	bR = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(bR)+84))
	ei = m.G27
	if bR == ei {
		goto X
	}
	if eh&268435456 == 0 {
		goto X
	}
aP:
	ej = m.Env.PyNumber_Remainder(m, a1, h)
	a = m.M
	t = ej
aQ:
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	if t == 0 {
		goto ax
	}
	if 1073741823 < az {
		goto Y
	}
	bS = az + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bS
	if bS != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a2
	bT = 205
	el = m.G15
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	X = Fn3215(m, em, b+60, -2147483647, a2)
	a = m.M
	if X != 0 {
		goto aR
	}
	I = 0
	J = a2
	K = bT
	L = t
	goto d
X:
	ek = m.Env.PyUnicode_Format(m, a1, h)
	a = m.M
	t = ek
	goto aQ
aR:
	a3 = 0
	Fn3223(m, X, a3, a3)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(X)))
	if bU <= 1073741823 {
		goto au
	}
	I = 0
	J = a3
	K = bT
	L = t
	goto d
aC:
	bW = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bW {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bW + 1
aS:
	a7 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < bX {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = bX + 1
aT:
	ep = m.Env.PyException_GetTraceback(m, v)
	a = m.M
	w = ep
	x = a7
	aA = v
	goto aD
U:
	eq = m.G15
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = Fn3186(m, u, er)
	a = m.M
	if es == 0 {
		goto at
	}
	aC = *(*int32)(unsafe.Add(a, uint32(u)+88))
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(u)+88)) = b6
	if aC == b6 {
		goto y
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < b7 {
		goto y
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = b8
	if b8 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
y:
	Fn3187(m, u, x, aA, w)
	a = m.M
	U = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	et = *(*int32)(unsafe.Add(a, uint32(U)+92))
	a8 = et
aU:
	y = *(*int32)(unsafe.Add(a, uint32(a8)))
	if y == 0 {
		goto aV
	}
	eu = m.G5
	if y != eu {
		goto aW
	}
aV:
	b9 = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	if b9 != 0 {
		a8 = b9
		goto aU
	}
	a9 = 0
	z = a9
	A = a9
	B = a9
aX:
	ew = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[266])))
	bb = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	ex = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(ex)+72))
	if cd == 0 {
		goto aY
	}
	ey = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, bb, cc)
	a = m.M
	c = ey
aZ:
	if c != 0 {
		goto a0
	}
	eA = m.G4
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = Fn3186(m, U, eB)
	a = m.M
	if eC == 0 {
		goto a1
	}
	aD = *(*int32)(unsafe.Add(a, uint32(U)+88))
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(U)+88)) = ce
	if aD == ce {
		goto z
	}
	cf = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cf {
		goto z
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = cg
	if cg != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
z:
	ch = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ch {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ch + 1
a2:
	Fn3187(m, U, z, A, B)
	a = m.M
	f = b
	g = e
	goto a
aE:
	b4 = *(*int32)(unsafe.Add(a, uint32(w)))
	if !(b4 <= 1073741823) {
		f = b
		g = Y
		goto a
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = b5
	if b5 != 0 {
		f = b
		g = Y
		goto a
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	f = b
	g = Y
	goto a
aW:
	ca = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ca {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ca + 1
a3:
	ba = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < cb {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = cb + 1
a4:
	ev = m.Env.PyException_GetTraceback(m, y)
	a = m.M
	z = ba
	A = y
	B = ev
	goto aX
aY:
	ez = m.Env.PyObject_GetAttr(m, bb, cc)
	a = m.M
	c = ez
	goto aZ
Z:
	cr = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cr {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cr + 1
a5:
	eG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eH = m.G12
	if eG == eH {
		goto a6
	}
	aE = -2147483647
	F = c
	aF = b + 60
	r = 0
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	cw = 0
	d = Fn3215(m, F, aF, aE, cw)
	a = m.M
	if r == cw {
		goto B
	}
	cx = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cx {
		goto B
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cy
	if cy != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
B:
	cz = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cz {
		goto aa
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cA
	if cA != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aa:
	if d == 0 {
		goto a7
	}
	if i == 0 {
		goto C
	}
	cB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cB {
		goto C
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cC
	if cC != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	if E == 0 {
		goto D
	}
	cD = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cD {
		goto D
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cE
	if cE != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
D:
	if j == 0 {
		goto E
	}
	cF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cF {
		goto E
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cG
	if cG != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
E:
	eI = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[267])))
	if d != eJ {
		goto a8
	}
	cH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= cH {
		N = c
		O = d
		P = e
		goto e
	}
	dN = cH
	by = e
	goto O
a9:
	cp = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cp {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = cp + 1
ba:
	be = *(*int32)(unsafe.Add(a, uint32(D)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < cq {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = cq + 1
bb:
	eF = m.Env.PyException_GetTraceback(m, D)
	a = m.M
	E = D
	i = be
	j = eF
	goto Z
a1:
	Fn3187(m, U, z, A, B)
	a = m.M
	bu = 0
	bv = 213
	goto v
a0:
	if z == 0 {
		goto F
	}
	ci = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ci {
		goto F
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cj
	if cj != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
F:
	if A == 0 {
		goto G
	}
	ck = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ck {
		goto G
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cl
	if cl != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
G:
	if B == 0 {
		goto H
	}
	cm = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cm {
		goto H
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cn
	if cn != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
H:
	C = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eD = *(*int32)(unsafe.Add(a, uint32(C)+92))
	bc = eD
bc:
	D = *(*int32)(unsafe.Add(a, uint32(bc)))
	if D == 0 {
		goto bd
	}
	eE = m.G5
	if D != eE {
		goto a9
	}
bd:
	co = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	if co != 0 {
		bc = co
		goto bc
	}
	bd = 0
	E = bd
	i = bd
	j = bd
	goto Z
a6:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cs {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = cs + 1
be:
	ct = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ct {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ct + 1
bf:
	bf = 2
	bg = b + 56
	cu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cu {
		aE = bf
		F = Z
		aF = bg
		r = aa
		goto A
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cv
	if cv != 0 {
		aE = bf
		F = Z
		aF = bg
		r = aa
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aE = bf
	F = Z
	aF = bg
	r = aa
	goto A
a8:
	V = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(V)+87)))
	if eV&1 != 0 {
		goto bg
	}
	eW = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[263])))
	eX = *(*int32)(unsafe.Add(a, uint32(V)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(eX)+72))
	if c0 == 0 {
		goto bh
	}
	eY = m.T0[c0].(func(*base.Module, int32, int32) int32)(m, V, cZ)
	a = m.M
	k = eY
bi:
	if k != 0 {
		goto bj
	}
	al = c
	am = d
	an = 225
	goto g
a7:
	ab = *(*int32)(unsafe.Add(a, uint32(C)+88))
	eK = m.G15
	if ab == 0 {
		goto n
	}
	G = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	s = *(*int32)(unsafe.Add(a, uint32(eK)))
	if G != s {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(C)+88)) = 0
	aH = ab
bl:
	cO = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < cO {
		goto I
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = cP
	if cP != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
I:
	cQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cQ {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cQ + 1
bm:
	cR = *(*int32)(unsafe.Add(a, uint32(C)+92))
	aI = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = E
	if aI == 0 {
		goto J
	}
	cS = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < cS {
		goto J
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = cT
	if cT != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
J:
	if i == 0 {
		goto K
	}
	cU = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cU {
		goto K
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cV
	if cV != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
K:
	ac = 0
	if j == ac {
		o = c
		p = ac
		q = e
		goto b
	}
	cW = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cW {
		o = c
		p = ac
		q = e
		goto b
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cX
	if cX != 0 {
		o = c
		p = ac
		q = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	o = c
	p = ac
	q = e
	goto b
n:
	if d != 0 {
		goto bn
	}
	cY = 218
bo:
	Fn3187(m, C, i, E, j)
	a = m.M
	al = c
	am = 0
	an = cY
	goto g
bk:
	eL = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(eL)+84))
	if cI&67108864 == 0 {
		goto bp
	}
	eM = Fn3196(m, G, s)
	a = m.M
	bk = eM
ab:
	if bk == 0 {
		goto n
	}
	eU = *(*int32)(unsafe.Add(a, uint32(C)+88))
	aG = eU
ac:
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(C)+88)) = cN
	if aG == cN {
		goto I
	}
	aH = aG
	goto bl
bp:
	eN = *(*int32)(unsafe.Add(a, uint32(G)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+84))
	if -1 < eO {
		goto o
	}
	if -1 < cI {
		goto o
	}
	eP = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if eP&1073741824 == 0 {
		goto o
	}
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(s)+87)))
	if eQ&64 == 0 {
		goto o
	}
	bh = *(*int32)(unsafe.Add(a, uint32(G)+172))
	if bh == 0 {
		goto bq
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	if cJ < 1 {
		goto n
	}
	bi = bh + 16
	cK = cJ
br:
	eR = *(*int32)(unsafe.Add(a, uint32(bi)))
	if eR == s {
		aG = ab
		goto ac
	}
	cL = cK + -1
	if cL == 0 {
		goto n
	}
	bi = bi + 4
	cK = cL
	goto br
o:
	eT = m.Env.PyErr_GivenExceptionMatches(m, G, s)
	a = m.M
	bk = eT
	goto ab
bq:
	bj = G
bs:
	if bj == 0 {
		goto bt
	}
	cM = *(*int32)(unsafe.Add(a, uint32(bj)+128))
	if cM != s {
		bj = cM
		goto bs
	}
	aG = ab
	goto ac
bt:
	eS = m.G24
	bk = base.B2i32(s == eS)
	goto ab
bn:
	cY = 208
	goto bo
bg:
	e8 = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[264])))
	e9 = m.G5
	if l == e9 {
		goto ad
	}
	if d == l {
		goto c
	}
	fa = m.G10
	if V != fa {
		goto bu
	}
	W = *(*float64)(unsafe.Add(a, uint32(d)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if 15 < uint32(bn) {
		goto bv
	}
	fb = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if base.F64_lt(W, base.F64_convert_i32_s(fb*(1-bn&3))) == 0 {
		goto c
	}
	goto f
bh:
	eZ = m.Env.PyObject_GetAttr(m, V, cZ)
	a = m.M
	k = eZ
	goto bi
bj:
	e0 = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[268])))
	e1 = m.G5
	if bl == e1 {
		goto bw
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	e2 = *(*int32)(unsafe.Add(a, uint32(c1)+84))
	e3 = m.G27
	if c1 == e3 {
		goto ae
	}
	if e2&268435456 == 0 {
		goto ae
	}
bw:
	e4 = m.Env.PyNumber_Remainder(m, bl, k)
	a = m.M
	H = e4
bx:
	aJ = *(*int32)(unsafe.Add(a, uint32(k)))
	if H == 0 {
		goto av
	}
	if 1073741823 < aJ {
		goto af
	}
	c2 = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c2
	if c2 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bm
	c3 = 226
	e6 = m.G15
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	ad = Fn3215(m, e7, b+60, -2147483647, bm)
	a = m.M
	if ad == bm {
		I = c
		J = d
		K = c3
		L = H
		goto d
	}
	c4 = 0
	Fn3223(m, ad, c4, c4)
	a = m.M
	c5 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < c5 {
		I = c
		J = d
		K = c3
		L = H
		goto d
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = c6
	c7 = 226
	if c6 == 0 {
		du = d
		dv = ad
		dw = c7
		dx = H
		dy = c
		goto S
	}
	I = c
	J = d
	K = c7
	L = H
	goto d
ae:
	e5 = m.Env.PyUnicode_Format(m, bl, k)
	a = m.M
	H = e5
	goto bx
p:
	if 0 <= ag {
		dE = ag
		goto Q
	}
	al = c
	am = d
	an = 227
	goto g
ad:
	fk = m.Env.PyObject_RichCompare(m, d, l, int32(0))
	a = m.M
	fl = Fn3370(m, fk)
	a = m.M
	ag = fl
	goto p
bu:
	fh = m.G26
	if V != fh {
		goto ad
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if ae != bo {
		goto by
	}
	af = int32(uint32(ae) >> 3)
bz:
	if af == 0 {
		goto c
	}
	if af == 1 {
		goto as
	}
	dg = af<<2 + 8
	bq = af
	br = d + dg
	bs = l + dg
bA:
	fi = *(*int32)(unsafe.Add(a, uint32(br)))
	fj = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = fi - fj
	if uint32(bq) < 2 {
		ao = bt
		goto u
	}
	dh = -4
	if bt == 0 {
		bq = bq + -1
		br = br + dh
		bs = bs + dh
		goto bA
	}
	ao = bt
	goto u
bv:
	if uint64(base.I64_reinterpret_f64(W)<<1) < 18437736874454810624 {
		goto bB
	}
	if base.F64_lt(W, float64(0)) != 0 {
		goto f
	}
	goto c
bB:
	c8 = bn & 3
	if base.F64_ge(W, float64(0)) == 0 {
		goto bC
	}
	if 1 < uint32(c8) {
		goto c
	}
	if base.F64_lt(W, float64(1.073741824e+09)) != 0 {
		goto f
	}
bD:
	n = m.Env.PyObject_RichCompare(m, d, l, int32(0))
	a = m.M
	if n != 0 {
		goto bE
	}
	al = c
	am = d
	an = 227
	goto g
bC:
	if c8 == 0 {
		goto f
	}
	if base.F64_gt(W, float64(-1.073741824e+09)) != 0 {
		goto c
	}
	goto bD
bE:
	fc = m.G18
	if n == fc {
		goto ag
	}
	fd = m.G17
	if n == fd {
		goto ag
	}
	fe = m.G5
	if n != fe {
		goto bF
	}
ag:
	ff = m.G18
	aK = base.B2i32(n == ff)
bG:
	c9 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c9 {
		ag = aK
		goto p
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = da
	if da != 0 {
		ag = aK
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	ag = aK
	goto p
bF:
	fg = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	aK = fg
	goto bG
by:
	db = 3
	bp = ae & db
	dc = bo & db
	if !(uint32(bp) <= uint32(dc)) {
		aM = -1
		goto l
	}
	if !(uint32(dc) <= uint32(bp)) {
		aM = 1
		goto l
	}
	dd = 3
	de = int32(uint32(ae) >> (uint(dd) % 32))
	df = (de - int32(uint32(bo)>>(uint(dd)%32))) * (1 - bp)
	if df != 0 {
		aM = df
		goto l
	}
	af = de
	goto bz
ay:
	dj = az + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dj
	ah = 0
	dk = 203
	if dj == ah {
		dn = ah
		do = h
		dp = dk
		dq = ah
		goto T
	}
	ai = ah
	aj = ah
	ak = dk
	goto h
aw:
	dl = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dl
	dm = 224
	if dl != 0 {
		ai = c
		aj = d
		ak = dm
		goto h
	}
	dn = d
	do = k
	dp = dm
	dq = c
	goto T
aq:
	dD = 0 - ao
	goto ar
}
func Fn4628(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a7, dU, b, dV, aD, aE, a8, dW, dX, x, an, dY, dZ, d0, ao, a9 int32
	var c, aF, ba, aG, d1, bb, d2, aH, d3, Q, bc, ap, d4, d5, d6, bd int32
	var be, bf, d7, d8, d9, ea, eb, bg, ec, ed, bh, ee, aI, ef, R, bi int32
	var bj, eg, eh, ei, bk, bl, ej, ek, aq, bm, bn, bo, bp, l, el, bq int32
	var em, br, en, eo, g, bs, bt, bu, ep, aJ, eq, S, bv, bw, er, es int32
	var et, bx, n, by, eu, aK, ev, T, bz, bA, ew, ex, ey, bB, y, ez int32
	var eA, aL, aM, bC, bD, bE, bF, bG, bH, z, K, bI, eB, A, bJ, ar int32
	var bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, v, as, h, bW int32
	var eC, eD, bX, bY, bZ, at, eE, b0, eF, au, aN, av, aw, b1, ax, e int32
	var U, i, f, eG, eH, b2, eI, aO, b3, aP, b4, b5, aQ, aR, b6, b7 int32
	var eJ, eK, eL, b8, b9, ca, cb, cc, cd, aS, V, d, ce, cf, cg, ch int32
	var eM, eN, j, ci, cj, ck, eO, eP, eQ, eR, cl, cm, cn, co, eS, eT int32
	var eU, cp, eV, eW, B, eX, cq, cr, C, D, cs, ct, o, p, cu, cv int32
	var cw, cx, cy, q, cz, eY, aT, eZ, W, cA, cB, e0, e1, e2, cC, k int32
	var cD, e3, aU, e4, X, cE, cF, e5, e6, e7, cG, L, e8, e9, aV, aW int32
	var cH, cI, cJ, cK, N, cL, cM, Y, r, cN, cO, cP, cQ, cR, cS, cT int32
	var fa, aX, fb, Z, cU, cV, fc, fd, fe, cW, s, ff, fg, aY, aZ, cX int32
	var cY, cZ, c0, O, aa, c1, c2, ay, c3, c4, c5, c6, c7, c8, c9, da int32
	var db, fh, a0, dc, dd, de, df, dg, dh, a1, a2, az, ab, ac, ad, di int32
	var dj, dk, a3, dl, dm, dn, do, dp, dq, dr, ds, dt, E, F, G, H int32
	var ae, af, ag, ah, ai, du, dv, aA, I, aB, J, dw, dx, dy, dz, dA int32
	var dB, t, fi, fj, a4, a5, dC, dD, dE, dF, P, aj, dG, dH, dI, dJ int32
	var dK, dL, dM, dN, dO, a6, ak, al, dP, u, w, dQ, dR, aC, dS, dT int32
	var am int32
	var fk int64
	_, _ = d0, d6
	a7 = 0
	dU = m.G0
	b = dU - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a7
	dV = m.G1
	fk = *(*int64)(unsafe.Add(a, uint32(dV)+uint32(_consts[269])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fk
	if l3 == a7 {
		goto z
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aD < 0 {
		goto a
	}
	if aD == 0 {
		goto z
	}
	switch l2 {
	case 0:
		goto A
	case 1:
		goto aq
	default:
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ap + 56485
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ap + 124857
	d4 = m.G15
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = m.Env.PyErr_Format(m, d5, ap+124398, b)
	a = m.M
a:
	dB = m.G1
	Fn4502(m, dB+56424, 335, dB+3222)
	a = m.M
	am = 0
g:
	m.G0 = b + 80
	return am
b:
	dQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dQ {
		goto B
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dR
	if dR != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
B:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aC == 0 {
		am = u
		goto g
	}
	dS = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dS {
		am = u
		goto g
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dT
	if dT != 0 {
		am = u
		goto g
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	am = u
	goto g
d:
	dP = m.G1
	Fn4502(m, dP+56424, ak, dP+3222)
	a = m.M
	u = 0
	w = al
	goto b
k:
	ak = 345
	al = a6
	goto d
l:
	fi = *(*int32)(unsafe.Add(a, uint32(t)+4))
	fj = m.G12
	if fi == fj {
		goto as
	}
	P = 0
	aj = t
	dG = b + 68
	dH = -2147483648
at:
	dI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dI
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	dJ = Fn4501(m, aj, dG, dH)
	a = m.M
	if P == dI {
		goto m
	}
	dK = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dK {
		goto m
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dL
	if dL != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
m:
	dM = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dM {
		goto C
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dN
	if dN != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
C:
	dO = m.G5
	if dJ != 0 {
		u = dJ
		w = dO
		goto b
	}
	a6 = dO
	goto k
au:
	ec = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(ec)+87)))
	if ed&32 != 0 {
		goto av
	}
	bh = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[270])))
	aI = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[271])))
	ef = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, ee, aI, ef)
	a = m.M
	if R == 0 {
		goto aw
	}
	bi = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bi {
		l = R
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bi + 1
	l = R
D:
	el = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[272])))
	em = *(*int32)(unsafe.Add(a, uint32(l)+4))
	br = *(*int32)(unsafe.Add(a, uint32(em)+72))
	if br == 0 {
		goto ax
	}
	en = m.T0[br].(func(*base.Module, int32, int32) int32)(m, l, bq)
	a = m.M
	g = en
ay:
	if g != 0 {
		goto az
	}
	a1 = l
	a2 = 0
E:
	az = a1
	ab = 0
	ac = a2
	ad = 0
aA:
	di = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < di {
		goto F
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dj
	if dj != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
F:
	dk = 348
	a3 = 0
	if ab == a3 {
		E = dk
		F = a3
		G = ac
		H = ad
		goto e
	}
	dl = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dl {
		E = dk
		F = a3
		G = ac
		H = ad
		goto e
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dm
	dn = 348
	do = 0
	if dm != 0 {
		E = dn
		F = do
		G = ac
		H = ad
		goto e
	}
	dp = dn
	dq = do
	dr = ab
	ds = ac
	dt = ad
aB:
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
	E = dp
	F = dq
	G = ds
	H = dt
e:
	if G == 0 {
		aA = E
		I = F
		aB = c
		J = H
		goto n
	}
	ae = E
	af = F
	ag = c
	ah = G
	ai = H
G:
	du = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < du {
		aA = ae
		I = af
		aB = ag
		J = ai
		goto n
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dv
	if dv != 0 {
		aA = ae
		I = af
		aB = ag
		J = ai
		goto n
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	aA = ae
	I = af
	aB = ag
	J = ai
n:
	if J == 0 {
		goto o
	}
	dw = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dw {
		goto o
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dx
	if dx != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
o:
	if I == 0 {
		goto p
	}
	dy = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dy {
		goto p
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dz
	if dz != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
p:
	dA = m.G1
	Fn4502(m, dA+56424, aA, dA+3222)
	a = m.M
	u = 0
	w = aB
	goto b
aC:
	bf = m.Env.PyErr_Occurred(m)
	a = m.M
	if bf == 0 {
		goto aD
	}
	d7 = m.G22
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = m.G5
	ea = m.Env.PyErr_GivenExceptionMatches(m, bf, d8)
	a = m.M
	if ea == 0 {
		a6 = d9
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aD:
	eb = m.G5
	bg = Fn4505(m, aH)
	a = m.M
	if bg != 0 {
		t = bg
		goto l
	}
	a6 = eb
	goto k
aE:
	if x == 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bd {
		goto a
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = be
	if be != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto a
q:
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		aG = aF
		goto aF
	}
	ba = aF + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ba
	aG = ba
aF:
	d1 = m.G5
	if c != d1 {
		goto au
	}
	bb = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[270])))
	aH = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[273])))
	d3 = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, d2, aH, d3)
	a = m.M
	if Q == 0 {
		goto aC
	}
	bc = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bc {
		t = Q
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bc + 1
	t = Q
	goto l
z:
	if l2 != 1 {
		goto ar
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	a9 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < a9 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = a9 + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ao
	c = ao
	goto q
A:
	dW = m.G1
	dX = Fn4585(m, l3, l1+l2<<2, b+64, b+60, l2, aD, dW+56485)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if dX < 0 {
		goto aE
	}
	if l2 != 0 {
		c = x
		goto q
	}
	if x != 0 {
		c = x
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = an + 56485
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = an + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = an + 124857
	dY = m.G15
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = m.Env.PyErr_Format(m, dZ, an+124398, b+32)
	a = m.M
	goto a
aq:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < a8 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = a8 + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aE
	goto A
H:
	dh = 0
	ae = 348
	af = dh
	ag = c
	ah = g
	ai = dh
	goto G
I:
	dg = m.G1
	Fn4502(m, dg+56424, df, dg+3222)
	a = m.M
	u = 0
	w = c
	goto b
f:
	cz = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[270])))
	aT = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[274])))
	eZ = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, eY, aT, eZ)
	a = m.M
	if W == 0 {
		goto aI
	}
	cA = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cA {
		k = W
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = cA + 1
	k = W
J:
	cD = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[270])))
	aU = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[273])))
	e4 = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, e3, aU, e4)
	a = m.M
	if X == 0 {
		goto aJ
	}
	cE = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cE {
		L = X
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cE + 1
	L = X
K:
	e8 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	e9 = m.G12
	if e8 == e9 {
		goto aK
	}
	N = 0
	cL = b + 68
	cM = -2147483646
	Y = k
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	r = Fn4501(m, Y, cL, cM)
	a = m.M
	if N == 0 {
		goto r
	}
	cN = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cN {
		goto r
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cO
	if cO != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
r:
	cP = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cP {
		goto L
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cQ
	if cQ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
L:
	cR = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cR {
		goto M
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cS
	if cS != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
M:
	if r == 0 {
		goto s
	}
	cT = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[270])))
	aX = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[275])))
	fb = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, fa, aX, fb)
	a = m.M
	if Z == 0 {
		goto aM
	}
	cU = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cU {
		s = Z
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = cU + 1
	s = Z
N:
	ff = *(*int32)(unsafe.Add(a, uint32(s)+4))
	fg = m.G12
	if ff == fg {
		goto aN
	}
	O = 0
	aa = s
	c1 = b + 68
	c2 = -2147483647
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = O
	ay = Fn4501(m, aa, c1, c2)
	a = m.M
	if O == 0 {
		goto t
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < c3 {
		goto t
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = c4
	if c4 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
t:
	c5 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < c5 {
		goto O
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = c6
	if c6 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
O:
	if ay == 0 {
		goto u
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < c7 {
		goto P
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = c8
	if c8 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
P:
	c9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if c9 <= 1073741823 {
		goto aP
	}
	u = r
	w = q
	goto b
Q:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = cy
	goto f
av:
	if 1073741823 < aG {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aG + 1
aQ:
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bl
	ej = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aq = m.Env.PyObject_VectorcallMethod(m, ek, b+64, int32(-2147483647), bl)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bm {
		goto R
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bn
	if bn != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
R:
	if aq != 0 {
		goto aR
	}
	ak = 353
	al = c
	goto d
aw:
	bj = m.Env.PyErr_Occurred(m)
	a = m.M
	if bj == 0 {
		goto S
	}
	eg = m.G22
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = m.Env.PyErr_GivenExceptionMatches(m, bj, eh)
	a = m.M
	if ei != 0 {
		goto aS
	}
	ak = 348
	al = c
	goto d
S:
	bk = Fn4505(m, aI)
	a = m.M
	if bk != 0 {
		l = bk
		goto D
	}
	ak = 348
	al = c
	goto d
aS:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto S
aR:
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bo {
		q = aq
		goto f
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bp
	if bp != 0 {
		q = aq
		goto f
	}
	cy = aq
	goto Q
ax:
	eo = m.Env.PyObject_GetAttr(m, l, bq)
	a = m.M
	g = eo
	goto ay
az:
	bs = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bs {
		goto T
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bt
	if bt != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
T:
	bu = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[270])))
	aJ = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[277])))
	eq = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, ep, aJ, eq)
	a = m.M
	if S == 0 {
		goto aT
	}
	bv = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bv {
		n = S
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bv + 1
	n = S
U:
	by = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[270])))
	aK = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[278])))
	ev = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, eu, aK, ev)
	a = m.M
	if T == 0 {
		goto aU
	}
	bz = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bz {
		y = T
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bz + 1
	y = T
V:
	ez = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eA = m.G12
	if ez == eA {
		goto aV
	}
	bG = b + 64 | 4
	bH = -2147483646
	z = 0
	K = g
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	bI = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eB
	A = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[280])))
	if A == 0 {
		az = n
		ab = z
		ac = K
		ad = y
		goto aA
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bJ {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bJ + 1
aX:
	ar = m.Env.PyObject_Vectorcall(m, K, bG, bH, A)
	a = m.M
	if z == 0 {
		goto v
	}
	bK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bK {
		goto v
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bL
	if bL != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
v:
	bM = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bM {
		goto W
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bN
	if bN != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
W:
	bO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bO {
		goto X
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bP
	if bP != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
X:
	bQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bQ {
		goto Y
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bR
	if bR != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
Y:
	bS = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bS {
		goto Z
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bT
	if bT != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
Z:
	if ar != 0 {
		goto aY
	}
	df = 348
	goto I
aT:
	bw = m.Env.PyErr_Occurred(m)
	a = m.M
	if bw == 0 {
		goto aZ
	}
	er = m.G22
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = m.Env.PyErr_GivenExceptionMatches(m, bw, es)
	a = m.M
	if et == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aZ:
	bx = Fn4505(m, aJ)
	a = m.M
	if bx == 0 {
		goto H
	}
	n = bx
	goto U
aU:
	bA = m.Env.PyErr_Occurred(m)
	a = m.M
	if bA == 0 {
		goto a0
	}
	ew = m.G22
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = m.Env.PyErr_GivenExceptionMatches(m, bA, ex)
	a = m.M
	if ey == 0 {
		a1 = n
		a2 = g
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a0:
	bB = Fn4505(m, aK)
	a = m.M
	if bB == 0 {
		a1 = n
		a2 = g
		goto E
	}
	y = bB
	goto V
aV:
	aL = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bC {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bC + 1
a1:
	bD = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bD {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bD + 1
a2:
	bE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bE {
		goto aa
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bF
	if bF != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aa:
	bG = b + 64
	bH = 3
	z = aM
	K = aL
	goto aW
aY:
	bU = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bU {
		goto ab
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = bV
	if bV != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ab:
	v = m.Env.PyDict_New(m)
	a = m.M
	if v == 0 {
		df = 349
		goto I
	}
	as = 0
	h = m.Env.PyObject_Dir(m, c)
	a = m.M
	if h == as {
		o = as
		p = as
		goto c
	}
	bW = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eC = m.G14
	if bW == eC {
		goto a3
	}
	eD = m.G13
	if bW != eD {
		goto a4
	}
a3:
	bX = *(*int32)(unsafe.Add(a, uint32(h)))
	if bX <= 1073741823 {
		goto a5
	}
	ax = 0
	e = h
	U = 0
w:
	i = ax
	f = 0
h:
	if U != 0 {
		goto a6
	}
	eG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eH = m.G14
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if eG != eH {
		goto a7
	}
	if b2 <= i {
		goto i
	}
	eI = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(eI+i<<2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if b3 < 1073741824 {
		b5 = b3
		aQ = aO
		goto ac
	}
	aR = aO
ad:
	V = i + 1
	d = aR
a8:
	if f == 0 {
		goto x
	}
	ce = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ce {
		goto x
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cf
	if cf != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	cg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cg {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cg + 1
a9:
	ch = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	j = m.Env.PyObject_VectorcallMethod(m, eN, b+64, int32(-2147483646), int32(0))
	a = m.M
	ci = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ci {
		goto ae
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cj
	if cj != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ae:
	ck = 0
	if j != 0 {
		goto ba
	}
	C = d
	D = ck
j:
	cs = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cs {
		o = e
		p = D
		goto c
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ct
	if ct != 0 {
		o = e
		p = D
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	o = e
	p = D
c:
	cu = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cu {
		E = 349
		F = o
		G = p
		H = as
		goto e
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cv
	cw = 349
	cx = 0
	if cv != 0 {
		E = cw
		F = o
		G = p
		H = cx
		goto e
	}
	dp = cw
	dq = o
	dr = v
	ds = p
	dt = cx
	goto aB
af:
	if 1073741823 < aN {
		ax = au
		e = av
		U = aw
		goto w
	}
	b1 = aN + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b1
	if b1 != 0 {
		ax = au
		e = av
		U = aw
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	ax = au
	e = av
	U = aw
	goto w
a4:
	at = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if at != 0 {
		goto bb
	}
	o = 0
	p = h
	goto c
a5:
	bY = bX + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = bY
	bZ = 0
	au = bZ
	aN = bY
	av = h
	aw = bZ
	goto af
bb:
	eE = *(*int32)(unsafe.Add(a, uint32(at)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(eE)+112))
	if b0 == 0 {
		o = at
		p = h
		goto c
	}
	eF = *(*int32)(unsafe.Add(a, uint32(h)))
	au = -1
	aN = eF
	av = at
	aw = b0
	goto af
bc:
	aS = 0
	if f == aS {
		o = e
		p = aS
		goto c
	}
	C = f
	D = aS
	goto j
i:
	b8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b8 {
		goto ag
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b9
	if b9 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ag:
	if f == 0 {
		goto y
	}
	ca = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ca {
		goto y
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cb
	if cb != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	cc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cc {
		q = v
		goto f
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cd
	if cd == 0 {
		cy = v
		goto Q
	}
	q = v
	goto f
a6:
	b6 = m.T0[U].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if b6 != 0 {
		V = i
		d = b6
		goto a8
	}
	b7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b7 == 0 {
		goto i
	}
	eJ = m.G25
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = Fn4524(m, b7, eK)
	a = m.M
	if eL == 0 {
		goto bc
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
ac:
	*(*int32)(unsafe.Add(a, uint32(aQ))) = b5 + 1
	aR = aQ
	goto ad
a7:
	if b2 <= i {
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(e+16+i<<2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < b4 {
		aR = aP
		goto ad
	}
	b5 = b4
	aQ = aP
	goto ac
ba:
	eO = m.G18
	if j == eO {
		goto ah
	}
	eP = m.G17
	if j == eP {
		goto ah
	}
	eQ = m.G5
	if j != eQ {
		goto bd
	}
ah:
	eR = m.G18
	cm = base.B2i32(j == eR)
be:
	cn = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cn {
		goto ai
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = co
	if co != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ai:
	if cm != 0 {
		i = V
		f = d
		goto h
	}
	eS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(eS)+87)))
	if eT&16 == 0 {
		goto aj
	}
	eU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(eU)+72))
	if cp == 0 {
		goto aj
	}
	eV = m.T0[cp].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	B = eV
bf:
	if B != 0 {
		goto bg
	}
	C = d
	D = ck
	goto j
bd:
	cl = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if 0 <= cl {
		cm = cl
		goto be
	}
	C = d
	D = j
	goto j
aj:
	eW = m.Env.PyObject_GetAttr(m, c, d)
	a = m.M
	B = eW
	goto bf
bg:
	eX = m.Env.PyDict_SetItem(m, v, d, B)
	a = m.M
	if eX != 0 {
		C = d
		D = B
		goto j
	}
	cq = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cq {
		i = V
		f = d
		goto h
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cr
	if cr != 0 {
		i = V
		f = d
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	i = V
	f = d
	goto h
s:
	ak = 355
	al = q
	goto d
aI:
	cB = m.Env.PyErr_Occurred(m)
	a = m.M
	if cB == 0 {
		goto bh
	}
	e0 = m.G22
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = m.Env.PyErr_GivenExceptionMatches(m, cB, e1)
	a = m.M
	if e2 == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bh:
	cC = Fn4505(m, aT)
	a = m.M
	if cC == 0 {
		goto s
	}
	k = cC
	goto J
ak:
	de = 0
	ae = 355
	af = de
	ag = q
	ah = k
	ai = de
	goto G
aJ:
	cF = m.Env.PyErr_Occurred(m)
	a = m.M
	if cF == 0 {
		goto bi
	}
	e5 = m.G22
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = m.Env.PyErr_GivenExceptionMatches(m, cF, e6)
	a = m.M
	if e7 == 0 {
		goto ak
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bi:
	cG = Fn4505(m, aU)
	a = m.M
	if cG == 0 {
		goto ak
	}
	L = cG
	goto K
aK:
	aV = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cH = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cH {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = cH + 1
bj:
	cI = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < cI {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = cI + 1
bk:
	cJ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cJ {
		goto al
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cK
	if cK != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
al:
	N = aW
	cL = b + 64
	cM = 3
	Y = aV
	goto aL
am:
	if 1073741823 < a0 {
		goto an
	}
	dd = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dd
	if dd != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
an:
	u = dc
	w = q
	goto b
u:
	db = m.G1
	Fn4502(m, db+56424, 356, db+3222)
	a = m.M
	fh = *(*int32)(unsafe.Add(a, uint32(r)))
	a0 = fh
	dc = 0
	goto am
aM:
	cV = m.Env.PyErr_Occurred(m)
	a = m.M
	if cV == 0 {
		goto bl
	}
	fc = m.G22
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = m.Env.PyErr_GivenExceptionMatches(m, cV, fd)
	a = m.M
	if fe == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bl:
	cW = Fn4505(m, aX)
	a = m.M
	if cW == 0 {
		goto u
	}
	s = cW
	goto N
aN:
	aY = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cX = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < cX {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cX + 1
bm:
	cY = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cY {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = cY + 1
bn:
	cZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cZ {
		goto ao
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = c0
	if c0 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ao:
	O = aZ
	aa = aY
	c1 = b + 64
	c2 = 2
	goto aO
aP:
	da = c9 + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = da
	a0 = da
	dc = r
	goto am
as:
	a4 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	dC = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < dC {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = dC + 1
bo:
	dD = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < dD {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = dD + 1
bp:
	dE = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dE {
		goto ap
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dF
	if dF != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ap:
	P = a5
	aj = a4
	dG = b + 64
	dH = 1
	goto at
}
func Fn7599(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c6, b, a4, c7, X, a5, av, a6, aw, a7, c8, c9, ax, a8, ay, a9 int32
	var Y, da, db, dc, dd, de, ba, az, aA, bb, df, bc, bd, aB, z, A int32
	var dg, dh, di, dj, be, d, c, aC, bf, I, dk, aD, u, dl, bg, aE int32
	var bh, aF, bi, dm, aG, j, k, J, dn, bj, do, dp, aH, dq, bk, l int32
	var dr, ds, dt, du, dv, Z, bl, bm, dw, bn, dx, K, aI, bo, aJ, bp int32
	var bq, br, bs, L, bt, aK, aL, aM, dy, dz, aN, bu, dA, aO, dB, bv int32
	var n, dC, dD, dE, dF, dG, aa, bw, bx, dH, dI, dJ, by, dK, dL, bz int32
	var dM, ab, aP, ac, dN, dO, aQ, bA, dP, ad, bB, dQ, dR, dS, bC, dT int32
	var dU, dV, dW, o, dX, dY, dZ, d0, d1, ae, bD, bE, aR, aS, r, d2 int32
	var d3, N, bF, af, B, bG, d4, aT, d5, O, bH, bI, d6, d7, d8, bJ int32
	var f, h, bK, d9, aU, ea, P, bL, bM, eb, ec, ed, bN, p, ee, ef int32
	var aV, aW, bO, bP, bQ, bR, Q, bS, C, bT, v, bU, bV, bW, bX, eg int32
	var eh, ei, ag, bY, ej, ek, ah, aX, bZ, b0, b1, b2, b3, D, R, b4 int32
	var el, em, E, b5, b6, b7, b8, b9, ca, ai, aY, cb, cc, g, cd, ce int32
	var cf, cg, ch, aj, ci, cj, q, w, ck, en, x, s, eo, cl, ep, eq int32
	var er, es, et, aZ, cm, cn, a0, eu, co, a1, cp, ev, ew, a2, cq, a3 int32
	var ex, cr, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, ak, y, S int32
	var eJ, eK, T, cs, ct, cu, eL, eM, U, cv, cw, F, cx, cy, i, e int32
	var cz, al, cA, cB, cC, cD, cE, cF, am, cG, cH, an, cI, cJ, ao, cK int32
	var cL, cM, cN, cO, cP, cQ, ap, cR, cS, cT, cU, cV, cW, t, aq, cX int32
	var cY, ar, cZ, c0, V, as, eN, eO, eP, at, c1, c2, au, c3, c4, c5 int32
	var W int32
	var eQ int64
	var eR, eS, G, H float64
	_, _ = dc, eP
	c6 = m.G0
	b = c6 - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	a4 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c7
	eQ = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[284])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eQ
	if l3 == 0 {
		goto H
	}
	X = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if X < 0 {
		goto j
	}
	if X == 0 {
		goto H
	}
	a5 = l1 + l2<<2
	switch l2 {
	case 0:
		goto ae
	case 1:
		goto I
	case 2:
		goto af
	default:
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Y + 37616
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Y + 27538
	da = m.G15
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = m.Env.PyErr_Format(m, db, Y+124398, b)
	a = m.M
k:
	au = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if au == 0 {
		goto r
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < c3 {
		goto r
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = c4
	if c4 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
r:
	c5 = m.G1
	Fn7462(m, c5+37585, 285, c5+1676)
	a = m.M
	W = 0
l:
	m.G0 = b + 96
	return W
j:
	at = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if at == 0 {
		goto k
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < c1 {
		goto k
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = c2
	if c2 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	goto k
i:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	as = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = as + 37616
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = as + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = as + 27538
	eN = m.G15
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	eP = m.Env.PyErr_Format(m, eO, as+124398, b+32)
	a = m.M
	goto j
ah:
	V = z + 2
	goto i
ai:
	V = z + 3
	goto i
m:
	d = *(*int32)(unsafe.Add(a, uint32(b)+68))
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aC
	bf = b + 76
	I = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dk = *(*int32)(unsafe.Add(a, uint32(I)+92))
	aD = dk
aj:
	u = *(*int32)(unsafe.Add(a, uint32(aD)))
	if u == 0 {
		goto ak
	}
	dl = m.G5
	if u != dl {
		goto al
	}
ak:
	bg = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	if bg != 0 {
		aD = bg
		goto aj
	}
	aE = 0
	aG = aE
	j = aE
	k = aE
am:
	J = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dn = m.G10
	if J != dn {
		goto an
	}
	bj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	do = m.G10
	if bj != do {
		goto ao
	}
	eR = *(*float64)(unsafe.Add(a, uint32(c)+8))
	eS = *(*float64)(unsafe.Add(a, uint32(d)+8))
	if base.F64_lt(eR, eS) != 0 {
		goto b
	}
a:
	bG = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[285])))
	aT = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[286])))
	d5 = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, d4, aT, d5)
	a = m.M
	if O == 0 {
		goto ap
	}
	bH = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bH {
		f = O
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bH + 1
	f = O
J:
	h = m.Env.PyDict_New(m)
	a = m.M
	if h == 0 {
		goto e
	}
	bK = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[285])))
	aU = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[287])))
	ea = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, d9, aU, ea)
	a = m.M
	if P == 0 {
		goto aq
	}
	bL = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bL {
		p = P
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bL + 1
	p = P
K:
	ee = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ef = m.G12
	if ee == ef {
		goto ar
	}
	Q = p
	bS = bf
	C = 0
	bT = -2147483647
as:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	v = Fn7459(m, Q, bS, bT)
	a = m.M
	if C == 0 {
		goto s
	}
	bU = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bU {
		goto s
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bV
	if bV != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
s:
	bW = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bW {
		goto L
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bX
	if bX != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
L:
	if v == 0 {
		goto e
	}
	eg = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[288])))
	ei = m.Env.PyDict_SetItem(m, h, eh, v)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(v)))
	if ei < 0 {
		goto at
	}
	if 1073741823 < ag {
		goto M
	}
	bY = ag + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bY
	if bY != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
M:
	ej = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ek = m.G12
	if ej == ek {
		goto au
	}
	b3 = -2147483646
	D = 0
	R = f
	b4 = bf
av:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	el = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = em
	E = Fn7459(m, R, b4, b3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = E
	if D == 0 {
		goto t
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b5 {
		goto t
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = b6
	if b6 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
t:
	b7 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b7 {
		goto N
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b8
	if b8 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	b9 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b9 {
		goto O
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ca
	if ca != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
O:
	ai = 288
	if E == 0 {
		g = ai
		goto c
	}
	aY = 0
	Fn7495(m, E, aY, aY, aY)
	a = m.M
	cb = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cb {
		g = ai
		goto c
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cc
	if cc != 0 {
		g = ai
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	g = ai
c:
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cd
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cd
	q = g
n:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	ck = *(*int32)(unsafe.Add(a, uint32(I)+88))
	en = m.G15
	if ck == w {
		i = q
		e = w
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	s = *(*int32)(unsafe.Add(a, uint32(en)))
	if x == s {
		goto u
	}
	eo = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(eo)+84))
	if cl&67108864 == 0 {
		goto aw
	}
	ep = Fn7559(m, x, s)
	a = m.M
	a2 = ep
P:
	if a2 == 0 {
		i = q
		e = w
		goto d
	}
u:
	cq = m.G1
	Fn7462(m, cq+37585, q, cq+1676)
	a = m.M
	Fn7560(m, I, b+92, b+88, b+84)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ex = m.G27
	if a3 != ex {
		goto ax
	}
	cr = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cr {
		y = c
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cr + 1
	y = c
Q:
	S = 291
	eJ = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[290])))
	T = m.Env.PyUnicode_Concat(m, eK, y)
	a = m.M
	if T != 0 {
		goto ay
	}
	i = S
	e = y
d:
	cz = *(*int32)(unsafe.Add(a, uint32(I)+92))
	al = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = aG
	if al == 0 {
		goto v
	}
	cA = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cA {
		goto v
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cB
	if cB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
v:
	if j == 0 {
		goto w
	}
	cC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cC {
		goto w
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cD
	if cD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	if k == 0 {
		goto x
	}
	cE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cE {
		goto x
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cF
	if cF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
x:
	am = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if am == 0 {
		goto y
	}
	cG = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cG {
		goto y
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cH
	if cH != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
y:
	an = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if an == 0 {
		goto z
	}
	cI = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cI {
		goto z
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cJ
	if cJ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
z:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ao == 0 {
		goto A
	}
	cK = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cK {
		goto A
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cL
	if cL != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
A:
	if e == 0 {
		goto B
	}
	cM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cM {
		goto B
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cN
	if cN != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	cO = m.G1
	Fn7462(m, cO+37585, i, cO+1676)
	a = m.M
	t = 0
o:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aq == 0 {
		goto C
	}
	cX = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cX {
		goto C
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cY
	if cY != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
C:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ar == 0 {
		W = t
		goto l
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cZ {
		W = t
		goto l
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = c0
	if c0 != 0 {
		W = t
		goto l
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	W = t
	goto l
R:
	ba = (2 - l2) & 3
	if ba == 0 {
		aB = l2
		goto az
	}
	az = l2
	aA = b + 64 + l2<<2
	bb = ba
aA:
	df = *(*int32)(unsafe.Add(a, uint32(aA)))
	if df == 0 {
		V = az
		goto i
	}
	bc = az + 1
	bd = bb + -1
	if bd != 0 {
		az = bc
		aA = aA + 4
		bb = bd
		goto aA
	}
	aB = bc
az:
	if uint32(l2+1) < 3 {
		goto m
	}
	z = aB
	A = b + 64 + aB<<2
aB:
	dg = *(*int32)(unsafe.Add(a, uint32(A)))
	if dg == 0 {
		V = z
		goto i
	}
	dh = *(*int32)(unsafe.Add(a, uint32(A+4)))
	if dh != 0 {
		goto aC
	}
	V = z + 1
	goto i
ae:
	dd = m.G1
	de = Fn7553(m, l3, a5, b+72, b+64, l2, X, dd+37616)
	a = m.M
	if de < 0 {
		goto j
	}
	goto R
H:
	if l2 != 2 {
		goto ag
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < a8 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = a8 + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < a9 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = a9 + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ay
	goto m
I:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	a7 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < a7 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = a7 + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aw
	c8 = m.G1
	c9 = Fn7553(m, l3, a5, b+72, b+64, l2, X, c8+37616)
	a = m.M
	if c9 < 0 {
		goto j
	}
	if 1 < uint32(l2) {
		goto m
	}
	goto R
af:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < a6 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = a6 + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = av
	goto I
aC:
	di = *(*int32)(unsafe.Add(a, uint32(A+8)))
	if di == 0 {
		goto ah
	}
	dj = *(*int32)(unsafe.Add(a, uint32(A+12)))
	if dj == 0 {
		goto ai
	}
	be = z + 4
	if be != 2 {
		z = be
		A = A + 16
		goto aB
	}
	goto m
al:
	bh = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bh {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bh + 1
aH:
	aF = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bi {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bi + 1
aI:
	dm = m.Env.PyException_GetTraceback(m, u)
	a = m.M
	aG = u
	j = aF
	k = dm
	goto am
b:
	cP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cP {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cP + 1
aJ:
	cQ = *(*int32)(unsafe.Add(a, uint32(I)+92))
	ap = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = aG
	if ap == 0 {
		goto D
	}
	cR = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cR {
		goto D
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cS
	if cS != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
D:
	if j == 0 {
		goto E
	}
	cT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cT {
		goto E
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cU
	if cU != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
E:
	if k == 0 {
		t = c
		goto o
	}
	cV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cV {
		t = c
		goto o
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cW
	if cW != 0 {
		t = c
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	t = c
	goto o
e:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	cf = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cf {
		goto S
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cg
	if cg != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
S:
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ch
	aj = 288
	if h == ch {
		q = aj
		goto n
	}
	ci = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ci {
		q = aj
		goto n
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cj
	if cj != 0 {
		q = aj
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	q = aj
	goto n
at:
	if 1073741823 < ag {
		goto e
	}
	ce = ag + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ce
	if ce != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto e
g:
	if B != 0 {
		goto b
	}
	goto a
p:
	B = int32(uint32(af) >> 31)
	goto g
F:
	if N == 0 {
		goto a
	}
	if K&2 != 0 {
		goto aK
	}
	bF = N
aL:
	af = bF
	goto p
aM:
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	N = d2 - d3
	goto F
T:
	B = int32(uint32(by) >> 31)
	goto g
f:
	if 0 <= r {
		B = r
		goto g
	}
	g = 287
	goto c
G:
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	r = aS
	goto f
h:
	o = m.Env.PyObject_RichCompare(m, c, d, int32(0))
	a = m.M
	if o != 0 {
		goto aN
	}
	g = 287
	goto c
an:
	dw = m.G26
	if J != dw {
		goto aO
	}
	if c == d {
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dx = m.G26
	if bn != dx {
		goto aP
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if K != aI {
		goto aQ
	}
	L = int32(uint32(K) >> 3)
aR:
	if L == 0 {
		goto a
	}
	if L == 1 {
		goto aM
	}
	bt = L<<2 + 8
	aK = L
	aL = c + bt
	aM = d + bt
aS:
	dy = *(*int32)(unsafe.Add(a, uint32(aL)))
	dz = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = dy - dz
	if uint32(aK) < 2 {
		N = aN
		goto F
	}
	bu = -4
	if aN == 0 {
		aK = aK + -1
		aL = aL + bu
		aM = aM + bu
		goto aS
	}
	N = aN
	goto F
ao:
	dp = m.G26
	if bj != dp {
		goto h
	}
	G = *(*float64)(unsafe.Add(a, uint32(c)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(aH) {
		goto aT
	}
	dq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if base.F64_lt(G, base.F64_convert_i32_s(dq*(1-aH&3))) != 0 {
		goto b
	}
	goto a
aT:
	if uint64(base.I64_reinterpret_f64(G)<<1) < 18437736874454810624 {
		goto aU
	}
	if base.F64_lt(G, float64(0)) != 0 {
		goto b
	}
	goto a
aU:
	bk = aH & 3
	if base.F64_ge(G, float64(0)) == 0 {
		goto aV
	}
	if 1 < uint32(bk) {
		goto a
	}
	if base.F64_lt(G, float64(1.073741824e+09)) != 0 {
		goto b
	}
aW:
	l = m.Env.PyObject_RichCompare(m, c, d, int32(0))
	a = m.M
	if l != 0 {
		goto aX
	}
	g = 287
	goto c
aV:
	if bk == 0 {
		goto b
	}
	if base.F64_gt(G, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto aW
aX:
	dr = m.G18
	if l == dr {
		goto U
	}
	ds = m.G17
	if l == ds {
		goto U
	}
	dt = m.G5
	if l != dt {
		goto aY
	}
U:
	du = m.G18
	Z = base.B2i32(l == du)
aZ:
	bl = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bl {
		r = Z
		goto f
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bm
	if bm == 0 {
		aR = l
		aS = Z
		goto G
	}
	r = Z
	goto f
aY:
	dv = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	Z = dv
	goto aZ
aO:
	dH = m.G27
	if J != dH {
		goto a0
	}
	if c == d {
		goto a
	}
	dI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dJ = m.G27
	if dI != dJ {
		goto h
	}
	by = m.Env.PyUnicode_Compare(m, c, d)
	a = m.M
	if by != -1 {
		goto T
	}
	dK = m.Env.PyErr_Occurred(m)
	a = m.M
	if dK == 0 {
		goto T
	}
	g = 287
	goto c
aP:
	dA = m.G10
	if bn != dA {
		goto h
	}
	H = *(*float64)(unsafe.Add(a, uint32(d)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(aO) {
		goto a1
	}
	dB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.F64_gt(H, base.F64_convert_i32_s(dB*(1-aO&3))) != 0 {
		goto b
	}
	goto a
aQ:
	bo = 3
	aJ = K & bo
	bp = aI & bo
	if !(uint32(aJ) <= uint32(bp)) {
		af = -1
		goto p
	}
	if !(uint32(bp) <= uint32(aJ)) {
		af = 1
		goto p
	}
	bq = 3
	br = int32(uint32(K) >> (uint(bq) % 32))
	bs = (br - int32(uint32(aI)>>(uint(bq)%32))) * (1 - aJ)
	if bs != 0 {
		af = bs
		goto p
	}
	L = br
	goto aR
a1:
	if uint64(base.I64_reinterpret_f64(H)<<1) < 18437736874454810624 {
		goto a2
	}
	if base.F64_gt(H, float64(0)) != 0 {
		goto b
	}
	goto a
a2:
	bv = aO & 3
	if base.F64_ge(H, float64(0)) == 0 {
		goto a3
	}
	if 1 < uint32(bv) {
		goto b
	}
	if base.F64_lt(H, float64(1.073741824e+09)) != 0 {
		goto a
	}
a4:
	n = m.Env.PyObject_RichCompare(m, c, d, int32(0))
	a = m.M
	if n != 0 {
		goto a5
	}
	g = 287
	goto c
a3:
	if bv == 0 {
		goto a
	}
	if base.F64_gt(H, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto a4
a5:
	dC = m.G18
	if n == dC {
		goto V
	}
	dD = m.G17
	if n == dD {
		goto V
	}
	dE = m.G5
	if n != dE {
		goto a6
	}
V:
	dF = m.G18
	aa = base.B2i32(n == dF)
a7:
	bw = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bw {
		r = aa
		goto f
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bx
	if bx == 0 {
		aR = n
		aS = aa
		goto G
	}
	r = aa
	goto f
a6:
	dG = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	aa = dG
	goto a7
a0:
	dL = m.G31
	if J != dL {
		goto a8
	}
	if c == d {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dM = m.G31
	if bz != dM {
		goto a9
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ab < aP {
		goto ba
	}
	ac = aP
bb:
	if ac != 0 {
		goto bc
	}
	if ab == 0 {
		goto b
	}
	goto a
a8:
	dS = m.G32
	if J != dS {
		goto h
	}
	if c == d {
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dT = m.G32
	if bC != dT {
		goto bd
	}
	dU = Fn7601(m, c, d)
	a = m.M
	B = dU
	goto g
a9:
	dQ = m.G32
	if bz != dQ {
		goto h
	}
	dR = Fn7600(m, c, d)
	a = m.M
	B = dR
	goto g
bc:
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	aQ = dN - dO
	if ac < 2 {
		ad = aQ
		goto W
	}
	if aQ != 0 {
		ad = aQ
		goto W
	}
	bA = 16
	dP = m.Env.Memcmp(m, c+bA, d+bA, ac)
	a = m.M
	ad = dP
W:
	if ad != 0 {
		goto be
	}
	bB = ab - aP
bf:
	if 0 <= bB {
		goto a
	}
	goto b
ba:
	ac = ab
	goto bb
be:
	bB = ad
	goto bf
bd:
	dV = m.G31
	if bC != dV {
		goto h
	}
	dW = Fn7602(m, c, d)
	a = m.M
	B = dW
	goto g
aN:
	dX = m.G18
	if o == dX {
		goto X
	}
	dY = m.G17
	if o == dY {
		goto X
	}
	dZ = m.G5
	if o != dZ {
		goto bg
	}
X:
	d0 = m.G18
	ae = base.B2i32(o == d0)
bh:
	bD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bD {
		r = ae
		goto f
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bE
	if bE != 0 {
		r = ae
		goto f
	}
	aR = o
	aS = ae
	goto G
bg:
	d1 = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	ae = d1
	goto bh
aK:
	bF = 0 - N
	goto aL
ap:
	bI = m.Env.PyErr_Occurred(m)
	a = m.M
	if bI == 0 {
		goto Y
	}
	d6 = m.G22
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = m.Env.PyErr_GivenExceptionMatches(m, bI, d7)
	a = m.M
	if d8 != 0 {
		goto bi
	}
	g = 288
	goto c
Y:
	bJ = Fn7469(m, aT)
	a = m.M
	if bJ != 0 {
		f = bJ
		goto J
	}
	g = 288
	goto c
bi:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Y
aq:
	bM = m.Env.PyErr_Occurred(m)
	a = m.M
	if bM == 0 {
		goto bj
	}
	eb = m.G22
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = m.Env.PyErr_GivenExceptionMatches(m, bM, ec)
	a = m.M
	if ed == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bj:
	bN = Fn7469(m, aU)
	a = m.M
	if bN == 0 {
		goto e
	}
	p = bN
	goto K
ar:
	aV = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bO {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bO + 1
bk:
	bP = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bP {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bP + 1
bl:
	bQ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bQ {
		goto Z
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bR
	if bR != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Z:
	Q = aV
	bS = b + 72
	C = aW
	bT = 2
	goto as
au:
	ah = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bZ {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bZ + 1
bm:
	b0 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < b0 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = b0 + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ah
	b1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b1 {
		goto aa
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b2
	if b2 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aa:
	b3 = 3
	D = aX
	R = ah
	b4 = b + 72
	goto av
aw:
	eq = *(*int32)(unsafe.Add(a, uint32(x)+4))
	er = *(*int32)(unsafe.Add(a, uint32(eq)+84))
	if -1 < er {
		goto q
	}
	if -1 < cl {
		goto q
	}
	es = *(*int32)(unsafe.Add(a, uint32(x)+84))
	if es&1073741824 == 0 {
		goto q
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(s)+87)))
	if et&64 == 0 {
		goto q
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(x)+172))
	if aZ == 0 {
		goto bo
	}
	cm = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	if cm < 1 {
		i = q
		e = w
		goto d
	}
	cn = cm
	a0 = aZ + 16
bp:
	eu = *(*int32)(unsafe.Add(a, uint32(a0)))
	if eu == s {
		goto u
	}
	co = cn + -1
	if co == 0 {
		i = q
		e = w
		goto d
	}
	cn = co
	a0 = a0 + 4
	goto bp
q:
	ew = m.Env.PyErr_GivenExceptionMatches(m, x, s)
	a = m.M
	a2 = ew
	goto P
bo:
	a1 = x
bq:
	if a1 == 0 {
		goto br
	}
	cp = *(*int32)(unsafe.Add(a, uint32(a1)+128))
	if cp != s {
		a1 = cp
		goto bq
	}
	goto u
br:
	ev = m.G24
	a2 = base.B2i32(s == ev)
	goto P
ax:
	ey = m.G26
	if a3 != ey {
		goto bs
	}
	ez = m.G26
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+44))
	eB = m.T0[eA].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	ak = eB
ab:
	if ak == 0 {
		i = 291
		e = w
		goto d
	}
	y = ak
	goto Q
bs:
	eC = m.G10
	if a3 == eC {
		eD = m.G10
		eE = *(*int32)(unsafe.Add(a, uint32(eD)+44))
		eF = m.T0[eE].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		ak = eF
		goto ab
	}
	eG = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[291])))
	eI = m.Env.PyObject_Format(m, c, eH)
	a = m.M
	ak = eI
	goto ab
ay:
	cs = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cs {
		goto ac
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ct
	if ct != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ac:
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cu
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = T
	eL = m.G15
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	U = Fn7459(m, eM, b+76, -2147483647)
	a = m.M
	cv = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cv {
		goto ad
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cw
	if cw != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ad:
	if U == 0 {
		i = S
		e = cu
		goto d
	}
	F = 0
	Fn7495(m, U, F, F, F)
	a = m.M
	cx = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cx {
		i = S
		e = F
		goto d
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cy
	if cy != 0 {
		i = S
		e = F
		goto d
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	i = S
	e = F
	goto d
}
func Fn9060(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dM, b, X, dN, Y, aG, aH, bd, aI, be, aJ, bf, aK, bg, aL, bh int32
	var aM, bi, dO, dP, bj, dQ, bk, dR, bl, aN, bm, Z, bn, aO, bo, dS int32
	var aa, bp, aP, bq, ab, br, aQ, bs, dT, ac, bt, aR, dU, ad, dV, dW int32
	var dX, ae, bu, bv, d, af, bw, bx, ag, by, bz, bA, ah, bB, bC, bD int32
	var bE, ai, bF, bG, bH, bI, bJ, aj, bK, aS, aT, aU, aV, aW, aX, bL int32
	var dY, bM, dZ, bN, aY, ak, bO, aZ, d0, al, bP, a0, am, bQ, a1, d1 int32
	var an, bR, ao, f, ap, aq, ar, a2, e, d2, d3, bS, d4, y, bT, z int32
	var d5, bU, bV, bW, d6, d7, d8, as, bX, bY, at, bZ, b0, au, b1, b2 int32
	var av, b3, b4, aw, b5, b6, b7, d9, ea, h, a3, P, b8, b9, ca, eb int32
	var ec, a4, a5, cb, cc, cd, ce, i, A, cf, cg, ed, q, ch, c, ci int32
	var cj, ck, cl, cm, cn, co, cp, ee, cq, ef, cr, eg, eh, j, cs, ei int32
	var a6, ej, Q, ct, cu, ek, el, em, cv, k, en, cw, eo, cx, ep, eq int32
	var r, cy, cz, cA, cB, cC, cD, cE, cF, cG, er, cH, es, cI, et, eu int32
	var g, cJ, cK, cL, ev, ew, ax, cM, a7, cN, cO, cP, cQ, cR, cS, ex int32
	var ey, ay, ez, eA, R, a8, cT, cU, eB, eC, eD, cV, eE, cW, eF, eG int32
	var l, eH, eI, n, eJ, cX, eK, cY, eL, eM, s, cZ, c0, c1, c2, c3 int32
	var c4, c5, eN, eO, eP, eQ, c6, o, c7, c8, eR, c9, eS, da, eT, eU int32
	var t, eV, u, db, eW, eX, dc, dd, de, df, dg, dh, di, dj, a9, ba int32
	var dk, dl, dm, dn, do, v, B, C, D, E, dp, dq, F, G, H, I int32
	var dr, ds, J, K, L, S, T, U, dt, du, V, az, dv, bb, N, O int32
	var dw, dx, w, x, dy, dz, p, aA, dA, dB, aB, dC, dD, aC, dE, dF int32
	var aD, dG, dH, aE, dI, dJ, aF, dK, dL, W int32
	var bc, eY, eZ, e0 int64
	_, _, _ = dX, d5, d8
	dM = m.G0
	b = dM - 128
	m.G0 = b
	bc = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bc
	X = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dN
	eY = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[293])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[294])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[295])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e0
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto B
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aG < 0 {
		goto h
	}
	if aG == 0 {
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
		goto G
	case 5:
		goto H
	case 6:
		goto ag
	default:
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 79479
	d5 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto ai
	}
	bU = z + 6718
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bU
	if l2 < 1 {
		goto ak
	}
	bV = 6
al:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bV
	if l2 < 1 {
		goto am
	}
	bW = z + 27538
an:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bW
	d6 = m.G15
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = m.Env.PyErr_Format(m, d7, z+124398, b)
	a = m.M
c:
	as = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if as == 0 {
		goto i
	}
	bX = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bX {
		goto i
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = bY
	if bY != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
i:
	at = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if at == 0 {
		goto j
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bZ {
		goto j
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = b0
	if b0 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
j:
	au = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if au == 0 {
		goto k
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < b1 {
		goto k
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = b2
	if b2 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
k:
	av = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if av == 0 {
		goto l
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < b3 {
		goto l
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = b4
	if b4 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
l:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aw == 0 {
		goto m
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < b5 {
		goto m
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = b6
	if b6 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
m:
	b7 = m.G1
	Fn8736(m, b7+79458, 2727, b7+3760)
	a = m.M
	W = 0
d:
	m.G0 = b + 128
	return W
b:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aA == 0 {
		goto n
	}
	dA = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dA {
		goto n
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dB
	if dB != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
n:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aB == 0 {
		goto o
	}
	dC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dC {
		goto o
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dD
	if dD != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
o:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aC == 0 {
		goto p
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dE {
		goto p
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dF
	if dF != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
p:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aD == 0 {
		goto q
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dG {
		goto q
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dH
	if dH != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
q:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aE == 0 {
		goto r
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dI {
		goto r
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dJ
	if dJ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
r:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aF == 0 {
		W = p
		goto d
	}
	dK = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dK {
		W = p
		goto d
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dL
	if dL != 0 {
		W = p
		goto d
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	W = p
	goto d
ao:
	d9 = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[298])))
	h = Fn8722(m, y, ea)
	a = m.M
	if h != 0 {
		goto ap
	}
	a3 = 0
	v = y
	B = a3
	C = a3
	D = a3
	E = 2760
e:
	dp = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dp {
		goto I
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dq
	if dq != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
I:
	if B == 0 {
		J = C
		K = D
		L = E
		goto f
	}
	F = C
	G = B
	H = D
	I = E
s:
	dr = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dr {
		J = F
		K = H
		L = I
		goto f
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ds
	if ds != 0 {
		J = F
		K = H
		L = I
		goto f
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	J = F
	K = H
	L = I
f:
	if K == 0 {
		V = J
		az = L
		goto t
	}
	S = J
	T = K
	U = L
J:
	dt = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dt {
		V = S
		az = U
		goto t
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = du
	if du != 0 {
		V = S
		az = U
		goto t
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	V = S
	az = U
t:
	dv = m.G1
	Fn8736(m, dv+79458, az, dv+3760)
	a = m.M
	bb = 0
	if h == bb {
		w = bb
		x = V
		goto u
	}
	N = bb
	O = V
v:
	dw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dw {
		w = N
		x = O
		goto u
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dx
	if dx != 0 {
		w = N
		x = O
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	w = N
	x = O
u:
	if x == 0 {
		p = w
		goto b
	}
	dy = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dy {
		p = w
		goto b
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dz
	if dz != 0 {
		p = w
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	p = w
	goto b
g:
	a2 = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(b)+96))
	d2 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[299])))
	bS = 1
	d4 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[300])))
	y = Fn8721(m, d3, b+64, bS, d4, bS)
	a = m.M
	if y != 0 {
		goto ao
	}
	bT = m.G1
	Fn8736(m, bT+79458, 2760, bT+3760)
	a = m.M
	p = 0
	goto b
B:
	d = 0
	switch l2 + -1 {
	case 0:
		aS = d
		aT = d
		aU = d
		aV = d
		aW = d
		goto K
	case 1:
		bG = d
		bH = d
		bI = d
		bJ = d
		goto L
	case 2:
		bC = d
		bD = d
		bE = d
		goto M
	case 3:
		bz = d
		bA = d
		goto N
	case 4:
		bx = d
		goto O
	case 5:
		goto aq
	default:
		goto ah
	}
h:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ae == 0 {
		goto c
	}
	bu = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bu {
		goto c
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bv
	if bv != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	goto c
C:
	dO = m.G1
	dP = Fn8873(m, l3, l1+l2<<2, b+64, b+96, l2, aG, dO+79479)
	a = m.M
	if dP < 0 {
		goto h
	}
	bj = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bj != 0 {
		aN = bj
		goto ar
	}
	dQ = m.G5
	bk = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < bk {
		goto as
	}
	dR = m.G5
	*(*int32)(unsafe.Add(a, uint32(dR))) = bk + 1
as:
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bl
	aN = bl
ar:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bm != 0 {
		aO = bm
		goto at
	}
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bn {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bn + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Z
	aO = Z
at:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bo != 0 {
		aP = bo
		goto av
	}
	dS = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[296])))
	bp = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bp {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bp + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aa
	aP = aa
av:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bq != 0 {
		aQ = bq
		goto ax
	}
	ab = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	br = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < br {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = br + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ab
	aQ = ab
ax:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bs != 0 {
		aR = bs
		goto az
	}
	dT = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[297])))
	bt = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bt {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bt + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ac
	aR = ac
az:
	if l2 != 0 {
		ao = aN
		f = aQ
		ap = aO
		aq = aP
		ar = aR
		goto g
	}
	dU = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if dU != 0 {
		ao = aN
		f = aQ
		ap = aO
		aq = aP
		ar = aR
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ad + 79479
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ad + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ad + 124857
	dV = m.G15
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = m.Env.PyErr_Format(m, dW, ad+124398, b+32)
	a = m.M
	goto h
D:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)))
	bi = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bi {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bi + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aM
	goto C
E:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bh {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bh + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aL
	goto D
F:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bg {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bg + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aK
	goto E
G:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bf {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bf + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aJ
	goto F
H:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	be = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < be {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = be + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aI
	goto G
ag:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bd = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bd {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bd + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aH
	goto H
K:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	bL = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bL {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bL + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aX
	if aS != 0 {
		aY = aS
		goto aI
	}
	dY = m.G5
	bM = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < bM {
		goto aJ
	}
	dZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(dZ))) = bM + 1
aJ:
	bN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bN
	aY = bN
aI:
	if aU != 0 {
		aZ = aU
		goto aK
	}
	ak = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bO {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bO + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ak
	aZ = ak
aK:
	if aV != 0 {
		a0 = aV
		goto aM
	}
	d0 = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[296])))
	bP = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bP {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bP + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = al
	a0 = al
aM:
	if aT != 0 {
		a1 = aT
		goto aO
	}
	am = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bQ {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bQ + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = am
	a1 = am
aO:
	if aW != 0 {
		ao = aY
		f = a1
		ap = aZ
		aq = a0
		ar = aW
		goto g
	}
	d1 = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[297])))
	bR = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bR {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bR + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = an
	ao = aY
	f = a1
	ap = aZ
	aq = a0
	ar = an
	goto g
L:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bK {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bK + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aj
	aS = aj
	aT = bI
	aU = bG
	aV = bJ
	aW = bH
	goto K
M:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bF {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bF + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ai
	bG = ai
	bH = bC
	bI = bD
	bJ = bE
	goto L
N:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bB {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bB + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ah
	bC = bz
	bD = bA
	bE = ah
	goto M
O:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	by = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < by {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = by + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ag
	bz = bx
	bA = ag
	goto N
aq:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bw = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bw {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bw + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = af
	bx = af
	goto O
ai:
	bU = z + 7192
	goto aj
ak:
	bV = 1
	goto al
am:
	bW = z + 124857
	goto an
ap:
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < P {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = P + 1
	if P == 1073741823 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = P
	if P != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	b8 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b8 {
		goto P
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b9
	if b9 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
P:
	ca = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ca {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ca + 1
aW:
	eb = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ec = m.G12
	if eb == ec {
		goto aX
	}
	i = 0
	A = f
	cf = b + 64 | 4
	cg = -2147483648
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	ed = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[301])))
	if q == 0 {
		goto aZ
	}
	ch = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ch {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ch + 1
a0:
	c = m.Env.PyObject_Vectorcall(m, A, cf, cg, q)
	a = m.M
	if i == 0 {
		goto x
	}
	ci = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ci {
		goto x
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cj
	if cj != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	ck = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ck {
		goto Q
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cl
	if cl != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Q:
	cm = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cm {
		goto R
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cn
	if cn != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
R:
	if c != 0 {
		goto a1
	}
	co = m.G1
	Fn8736(m, co+79458, 2762, co+3760)
	a = m.M
	cp = 0
	N = cp
	O = cp
	goto v
aX:
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < cb {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = cb + 1
a2:
	cc = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < cc {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = cc + 1
a3:
	cd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cd {
		goto S
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ce
	if ce != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
S:
	i = a5
	A = a4
	cf = b + 64
	cg = 1
	goto aY
T:
	do = 0
	v = j
	B = do
	C = c
	D = do
	E = 2766
	goto e
aZ:
	dl = 0
	if i == dl {
		goto y
	}
	dm = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dm {
		goto y
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dn
	if dn != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	F = dl
	G = A
	H = 0
	I = 2762
	goto s
a1:
	ee = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[302])))
	ef = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(ef)+72))
	if cr == 0 {
		goto a4
	}
	eg = m.T0[cr].(func(*base.Module, int32, int32) int32)(m, e, cq)
	a = m.M
	j = eg
a5:
	if j != 0 {
		goto a6
	}
	o = 2766
a:
	c7 = m.G1
	Fn8736(m, c7+79458, o, c7+3760)
	a = m.M
	N = 0
	O = c
	goto v
a4:
	eh = m.Env.PyObject_GetAttr(m, e, cq)
	a = m.M
	j = eh
	goto a5
U:
	c8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c8 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c8 + 1
a7:
	eR = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[302])))
	eS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	da = *(*int32)(unsafe.Add(a, uint32(eS)+72))
	if da == 0 {
		goto a8
	}
	eT = m.T0[da].(func(*base.Module, int32, int32) int32)(m, e, c9)
	a = m.M
	t = eT
a9:
	if t != 0 {
		goto ba
	}
	S = c
	T = c
	U = 2773
	goto J
a6:
	cs = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[303])))
	a6 = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[304])))
	ej = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, ei, a6, ej)
	a = m.M
	if Q == 0 {
		goto bb
	}
	ct = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ct {
		k = Q
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ct + 1
	k = Q
V:
	en = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[305])))
	eo = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(eo)+72))
	if cx == 0 {
		goto bc
	}
	ep = m.T0[cx].(func(*base.Module, int32, int32) int32)(m, k, cw)
	a = m.M
	r = ep
bd:
	cy = 2766
	if r != 0 {
		goto be
	}
	v = j
	B = k
	C = c
	D = 0
	E = cy
	goto e
bb:
	cu = m.Env.PyErr_Occurred(m)
	a = m.M
	if cu == 0 {
		goto bf
	}
	ek = m.G22
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = m.Env.PyErr_GivenExceptionMatches(m, cu, el)
	a = m.M
	if em == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bf:
	cv = Fn8739(m, a6)
	a = m.M
	if cv == 0 {
		goto T
	}
	k = cv
	goto V
bc:
	eq = m.Env.PyObject_GetAttr(m, k, cw)
	a = m.M
	r = eq
	goto bd
be:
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
	cB = 0
	cC = m.Env.PyObject_IsInstance(m, j, r)
	a = m.M
	if cC == -1 {
		v = j
		B = cB
		C = c
		D = r
		E = cy
		goto e
	}
	cD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cD {
		goto X
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cE
	if cE != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
X:
	cF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cF {
		goto Y
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cG
	if cG != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Y:
	if cC == 0 {
		goto z
	}
	er = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[302])))
	es = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(es)+72))
	if cI == 0 {
		goto bg
	}
	et = m.T0[cI].(func(*base.Module, int32, int32) int32)(m, e, cH)
	a = m.M
	g = et
bh:
	cJ = 2767
	if g == 0 {
		o = cJ
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cK {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cK + 1
bi:
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cL
	ev = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	ax = m.Env.PyObject_VectorcallMethod(m, ew, b+64, int32(-2147483647), cL)
	a = m.M
	cM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cM {
		goto A
	}
	a7 = cM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a7
	if a7 != 0 {
		cO = a7
		goto bj
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	cN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cN {
		goto A
	}
	cO = cN
bj:
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cP
	if cP != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
	if ax == 0 {
		o = cJ
		goto a
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cQ {
		goto z
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = cR
	if cR != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
z:
	if e != h {
		goto bk
	}
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cS
	ex = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ey
	ay = 2770
	ez = m.G4
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	R = Fn8729(m, eA, b+68, -2147483647)
	a = m.M
	if R == cS {
		o = ay
		goto a
	}
	a8 = 0
	Fn8771(m, R, a8, a8, a8)
	a = m.M
	cT = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cT {
		o = ay
		goto a
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cU
	if cU != 0 {
		o = ay
		goto a
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	o = ay
	goto a
bg:
	eu = m.Env.PyObject_GetAttr(m, e, cH)
	a = m.M
	g = eu
	goto bh
bk:
	eB = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[308])))
	if eC == 0 {
		goto U
	}
	eD = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[302])))
	eE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(eE)+72))
	if cW == 0 {
		goto bl
	}
	eF = m.T0[cW].(func(*base.Module, int32, int32) int32)(m, e, cV)
	a = m.M
	l = eF
bm:
	if l == 0 {
		goto Z
	}
	eH = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[304])))
	n = Fn8723(m, eI)
	a = m.M
	if n != 0 {
		goto bn
	}
	S = c
	T = l
	U = 2772
	goto J
bl:
	eG = m.Env.PyObject_GetAttr(m, e, cV)
	a = m.M
	l = eG
	goto bm
Z:
	o = 2772
	goto a
bn:
	eJ = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[305])))
	eK = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(eK)+72))
	if cY == 0 {
		goto bo
	}
	eL = m.T0[cY].(func(*base.Module, int32, int32) int32)(m, n, cX)
	a = m.M
	s = eL
bp:
	if s != 0 {
		goto bq
	}
	F = c
	G = n
	H = l
	I = 2772
	goto s
bo:
	eM = m.Env.PyObject_GetAttr(m, n, cX)
	a = m.M
	s = eM
	goto bp
bq:
	cZ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cZ {
		goto aa
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c0
	if c0 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aa:
	c1 = m.Env.PyObject_IsInstance(m, l, s)
	a = m.M
	if c1 == -1 {
		v = s
		B = cB
		C = c
		D = l
		E = 2772
		goto e
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c2 {
		goto ab
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = c3
	if c3 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ab:
	c4 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c4 {
		goto ac
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = c5
	if c5 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ac:
	if c1 == 0 {
		goto U
	}
	eN = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[309])))
	eP = m.G57
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	c6 = 0
	Fn8771(m, eQ, eO, c6, c6)
	a = m.M
	goto Z
a8:
	eU = m.Env.PyObject_GetAttr(m, e, c9)
	a = m.M
	t = eU
	goto a9
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	eV = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[310])))
	if u != 0 {
		goto br
	}
	a9 = t
	ba = c
bs:
	dk = 2773
	if a9 != 0 {
		F = c
		G = a9
		H = ba
		I = dk
		goto s
	}
	J = c
	K = ba
	L = dk
	goto f
br:
	db = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < db {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = db + 1
bt:
	eW = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[311])))
	dc = m.Env.PyObject_VectorcallMethod(m, eX, b+64, int32(-2147483646), u)
	a = m.M
	dd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dd {
		goto ad
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = de
	if de != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ad:
	df = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < df {
		goto ae
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dg
	if dg != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ae:
	dh = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dh {
		goto af
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = di
	if di != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
af:
	if dc != 0 {
		N = dc
		O = c
		goto v
	}
	dj = 0
	a9 = dj
	ba = dj
	goto bs
}
func Fn9587(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var do, c, aZ, dp, Y, a0, aB, a1, aC, a2, dq, dr, aD, a3, aE, a4 int32
	var Z, ds, dt, du, dv, dw, a5, aF, aG, a6, dx, a7, a8, aH, B, C int32
	var dy, dz, dA, dB, a9, ba, aa, f, aI, bb, dC, bc, bd, s, dD, dE int32
	var be, bf, bg, bh, bi, b, bj, dF, dG, dH, dI, bk, bl, aJ, bm, dJ int32
	var bn, ab, bo, dK, bp, bq, t, dL, dM, br, bs, bt, bu, u, bv, dN int32
	var H, dO, dP, dQ, dR, dS, h, bw, bx, dT, dU, by, I, ac, bz, bA int32
	var bB, bC, bD, dV, ad, aK, bE, ae, bF, af, bG, dW, bH, bI, v, dX int32
	var dY, bJ, bK, bL, bM, w, bN, dZ, J, d0, d1, d2, d3, d4, i, bO int32
	var bP, d5, d6, bQ, K, ag, bR, bS, bT, bU, bV, d7, ah, aL, bW, ai int32
	var bX, aj, bY, d8, bZ, b0, x, d9, ea, b1, b2, b3, b4, y, b5, eb int32
	var L, ec, ed, ee, ef, eg, j, b6, b7, eh, ei, b8, N, ak, b9, ca int32
	var cb, cc, cd, al, am, ce, cf, ej, an, aM, cg, ao, ch, ap, ci, ek int32
	var cj, ck, z, el, em, cl, cm, cn, co, A, cp, en, O, eo, ep, eq int32
	var er, es, k, cq, cr, et, eu, cs, P, aq, ct, cu, cv, cw, cx, ar int32
	var as, cy, cz, ev, at, aN, cA, au, cB, ew, aO, ex, Q, cC, cD, ey int32
	var ez, eA, cE, n, eB, cF, eC, cG, eD, eE, p, av, cH, eF, eG, aP int32
	var aQ, cI, cJ, cK, cL, D, cM, R, cN, eH, l, cO, cP, cQ, cR, E int32
	var g, cS, eI, eJ, eK, cT, eL, eM, eN, cU, eO, eP, eQ, S, eR, eS int32
	var eT, eU, F, T, eV, eW, aR, aS, cV, cW, cX, cY, cZ, U, G, c0 int32
	var q, c1, c2, c3, c4, c5, c6, V, c7, c8, c9, da, aT, db, d, e int32
	var dc, o, r, dd, de, aw, df, dg, ax, dh, di, W, ay, eX, eY, eZ int32
	var az, dj, dk, aA, dl, dm, dn, X int32
	var e0, aU, aV, aW, aX, aY int64
	_, _, _, _, _, _, _ = du, dD, dL, dX, d9, el, eZ
	do = m.G0
	c = do - 80
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 0
	aZ = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = dp
	e0 = *(*int64)(unsafe.Add(a, uint32(aZ)+uint32(_consts[313])))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = e0
	if l3 == 0 {
		goto v
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Y < 0 {
		goto e
	}
	if Y == 0 {
		goto v
	}
	a0 = l1 + l2<<2
	switch l2 {
	case 0:
		goto Y
	case 1:
		goto w
	case 2:
		goto Z
	default:
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 2
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z + 41460
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Z + 4654
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Z + 27538
	ds = m.G15
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = m.Env.PyErr_Format(m, dt, Z+124398, c)
	a = m.M
f:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if aA == 0 {
		goto i
	}
	dl = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dl {
		goto i
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dm
	if dm != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
i:
	dn = m.G1
	Fn9468(m, dn+41426, 108, dn+2696)
	a = m.M
	X = 0
g:
	m.G0 = c + 80
	return X
e:
	az = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if az == 0 {
		goto f
	}
	dj = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dj {
		goto f
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dk
	if dk != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(c+48))) = W
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 2
	ay = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ay + 41460
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ay + 4654
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ay + 27538
	eX = m.G15
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	eZ = m.Env.PyErr_Format(m, eY, ay+124398, c+32)
	a = m.M
	goto e
ab:
	W = B + 2
	goto c
ac:
	W = B + 3
	goto c
h:
	ba = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[314])))
	f = *(*int32)(unsafe.Add(a, uint32(c)+76))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+72))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[315])))
	if bb < 1 {
		goto x
	}
	dC = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	if dC != 28 {
		goto x
	}
	bc = m.G1
	bd = bb + -1
	*(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[315]))) = bd
	s = *(*int32)(unsafe.Add(a, uint32(bc+1038212+bd<<2)+832))
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = 0
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = aU
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = aU
	*(*int64)(unsafe.Add(a, uint32(s))) = aU
	dD = m.Env.PyObject_Init(m, s, aa)
	a = m.M
	m.Env.PyObject_GC_Track(m, s)
	a = m.M
	b = s
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aI
	bj = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bj {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bj + 1
ae:
	dF = m.G18
	if f == dF {
		goto y
	}
	dG = m.G17
	if f == dG {
		goto y
	}
	dH = m.G5
	if f != dH {
		goto af
	}
y:
	dI = m.G18
	bl = base.B2i32(f == dI)
ag:
	if bl != 0 {
		goto ah
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bm {
		o = aJ
		r = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bm + 1
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	o = dJ
	r = b
b:
	dd = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dd {
		goto z
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = de
	if de != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
z:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if aw == 0 {
		goto j
	}
	df = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < df {
		goto j
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dg
	if dg != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
j:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if ax == 0 {
		X = o
		goto g
	}
	dh = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dh {
		X = o
		goto g
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = di
	if di != 0 {
		X = o
		goto g
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	X = o
	goto g
A:
	a5 = (2 - l2) & 3
	if a5 == 0 {
		aH = l2
		goto ai
	}
	aF = l2
	aG = c + 72 + l2<<2
	a6 = a5
aj:
	dx = *(*int32)(unsafe.Add(a, uint32(aG)))
	if dx == 0 {
		W = aF
		goto c
	}
	a7 = aF + 1
	a8 = a6 + -1
	if a8 != 0 {
		aF = a7
		aG = aG + 4
		a6 = a8
		goto aj
	}
	aH = a7
ai:
	if uint32(l2+1) < 3 {
		goto h
	}
	B = aH
	C = c + 72 + aH<<2
ak:
	dy = *(*int32)(unsafe.Add(a, uint32(C)))
	if dy == 0 {
		W = B
		goto c
	}
	dz = *(*int32)(unsafe.Add(a, uint32(C+4)))
	if dz != 0 {
		goto al
	}
	W = B + 1
	goto c
Y:
	dv = m.G1
	dw = Fn9572(m, l3, a0, c+56, c+72, l2, Y, dv+41460)
	a = m.M
	if dw < 0 {
		goto e
	}
	goto A
v:
	if l2 != 2 {
		goto aa
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < a3 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = a3 + 1
am:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < a4 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = a4 + 1
an:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = aE
	goto h
w:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < a2 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = a2 + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aC
	dq = m.G1
	dr = Fn9572(m, l3, a0, c+56, c+72, l2, Y, dq+41460)
	a = m.M
	if dr < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto A
Z:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < a1 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = a1 + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = aB
	goto w
al:
	dA = *(*int32)(unsafe.Add(a, uint32(C+8)))
	if dA == 0 {
		goto ab
	}
	dB = *(*int32)(unsafe.Add(a, uint32(C+12)))
	if dB == 0 {
		goto ac
	}
	a9 = B + 4
	if a9 != 2 {
		B = a9
		C = C + 16
		goto ak
	}
	goto h
a:
	dc = m.G1
	Fn9468(m, dc+41426, e, dc+2696)
	a = m.M
	o = 0
	r = d
	goto b
x:
	dE = *(*int32)(unsafe.Add(a, uint32(aa)+152))
	be = m.T0[dE].(func(*base.Module, int32, int32) int32)(m, aa, 0)
	a = m.M
	if be != 0 {
		b = be
		goto ad
	}
	bf = 108
	bg = m.G5
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < bh {
		d = bg
		e = bf
		goto a
	}
	bi = m.G5
	*(*int32)(unsafe.Add(a, uint32(bi))) = bh + 1
	d = bi
	e = bf
	goto a
af:
	bk = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= bk {
		bl = bk
		goto ag
	}
	d = b
	e = 109
	goto a
ah:
	bn = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[316])))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[317])))
	if bo < 1 {
		goto B
	}
	dK = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	if dK != 28 {
		goto B
	}
	bp = m.G1
	bq = bo + -1
	*(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[317]))) = bq
	t = *(*int32)(unsafe.Add(a, uint32(bp+1038212+bq<<2)+868))
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = 0
	aV = 0
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = aV
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = aV
	*(*int64)(unsafe.Add(a, uint32(t))) = aV
	dL = m.Env.PyObject_Init(m, t, ab)
	a = m.M
	m.Env.PyObject_GC_Track(m, t)
	a = m.M
	u = t
aq:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = f
	bv = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bv {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bv + 1
ar:
	dN = m.G2
	H = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[318])))
	dP = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[319])))
	dQ = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[320])))
	dR = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[321])))
	dS = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[322])))
	h = Fn9589(m, dO, dN+5200, dP, u, dQ, dR, dS)
	a = m.M
	if h == 0 {
		I = u
		goto k
	}
	bw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bw {
		goto C
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bx
	if bx != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
C:
	dT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dU = m.G13
	if dT != dU {
		goto as
	}
	by = *(*int32)(unsafe.Add(a, uint32(h)))
	if by <= 1073741823 {
		goto at
	}
	ae = h
l:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ae
	bF = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[323])))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[324])))
	if bG < 1 {
		goto D
	}
	dW = *(*int32)(unsafe.Add(a, uint32(af)+16))
	if dW != 28 {
		goto D
	}
	bH = m.G1
	bI = bG + -1
	*(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[324]))) = bI
	v = *(*int32)(unsafe.Add(a, uint32(bH+1038212+bI<<2)+904))
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = 0
	aW = 0
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = aW
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = aW
	*(*int64)(unsafe.Add(a, uint32(v))) = aW
	dX = m.Env.PyObject_Init(m, v, af)
	a = m.M
	m.Env.PyObject_GC_Track(m, v)
	a = m.M
	w = v
au:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = f
	bN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bN {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bN + 1
av:
	dZ = m.G2
	J = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[318])))
	d1 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[325])))
	d2 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[320])))
	d3 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[321])))
	d4 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[322])))
	i = Fn9589(m, d0, dZ+5201, d1, w, d2, d3, d4)
	a = m.M
	if i == 0 {
		K = w
		goto m
	}
	bO = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bO {
		goto E
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bP
	if bP != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
E:
	d5 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d6 = m.G13
	if d5 != d6 {
		goto aw
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if bQ <= 1073741823 {
		goto ax
	}
	ai = i
n:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ai
	bX = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[326])))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[327])))
	if bY < 1 {
		goto F
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	if d8 != 28 {
		goto F
	}
	bZ = m.G1
	b0 = bY + -1
	*(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[327]))) = b0
	x = *(*int32)(unsafe.Add(a, uint32(bZ+1038212+b0<<2)+940))
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = 0
	aX = 0
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = aX
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = aX
	*(*int64)(unsafe.Add(a, uint32(x))) = aX
	d9 = m.Env.PyObject_Init(m, x, aj)
	a = m.M
	m.Env.PyObject_GC_Track(m, x)
	a = m.M
	y = x
ay:
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = f
	b5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b5 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = b5 + 1
az:
	eb = m.G2
	L = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[318])))
	ed = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[328])))
	ee = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[320])))
	ef = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[321])))
	eg = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[322])))
	j = Fn9589(m, ec, eb+5202, ed, y, ee, ef, eg)
	a = m.M
	if j == 0 {
		N = y
		goto o
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b6 {
		goto G
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b7
	if b7 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
G:
	eh = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ei = m.G13
	if eh != ei {
		goto aA
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if b8 <= 1073741823 {
		goto aB
	}
	ao = j
p:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ao
	ch = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[329])))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[330])))
	if ci < 1 {
		goto H
	}
	ek = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	if ek != 28 {
		goto H
	}
	cj = m.G1
	ck = ci + -1
	*(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[330]))) = ck
	z = *(*int32)(unsafe.Add(a, uint32(cj+1038212+ck<<2)+976))
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = 0
	aY = 0
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = aY
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = aY
	*(*int64)(unsafe.Add(a, uint32(z))) = aY
	el = m.Env.PyObject_Init(m, z, ap)
	a = m.M
	m.Env.PyObject_GC_Track(m, z)
	a = m.M
	A = z
aC:
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = f
	cp = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cp {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cp + 1
aD:
	en = m.G2
	O = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[318])))
	ep = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[331])))
	eq = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[320])))
	er = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[321])))
	es = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[322])))
	k = Fn9589(m, eo, en+5203, ep, A, eq, er, es)
	a = m.M
	if k == 0 {
		P = A
		goto q
	}
	cq = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cq {
		goto I
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cr
	if cr != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
I:
	et = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eu = m.G13
	if et != eu {
		goto aE
	}
	cs = *(*int32)(unsafe.Add(a, uint32(k)))
	if cs <= 1073741823 {
		goto aF
	}
	au = k
r:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = au
	cB = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[332])))
	aO = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[333])))
	ex = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, ew, aO, ex)
	a = m.M
	if Q == 0 {
		goto aG
	}
	cC = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cC {
		n = Q
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = cC + 1
	n = Q
J:
	eB = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[334])))
	eC = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(eC)+72))
	if cG == 0 {
		goto aH
	}
	eD = m.T0[cG].(func(*base.Module, int32, int32) int32)(m, n, cF)
	a = m.M
	p = eD
aI:
	av = *(*int32)(unsafe.Add(a, uint32(n)))
	if p == 0 {
		goto aJ
	}
	if 1073741823 < av {
		goto K
	}
	cH = av + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cH
	if cH != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
K:
	eF = *(*int32)(unsafe.Add(a, uint32(p)+4))
	eG = m.G12
	if eF == eG {
		goto aK
	}
	D = 0
	cM = c + 60
	R = p
	cN = -2147483647
aL:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = D
	eH = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = eH
	l = Fn9463(m, R, cM, cN)
	a = m.M
	if D == 0 {
		goto s
	}
	cO = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cO {
		goto s
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cP
	if cP != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
s:
	cQ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cQ {
		goto L
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cR
	if cR != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
L:
	E = 117
	if l == 0 {
		d = b
		e = E
		goto a
	}
	g = m.Env.PyDict_New(m)
	a = m.M
	if g == 0 {
		goto d
	}
	cS = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[335])))
	eJ = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[336])))
	eK = m.Env.PyDict_SetItem(m, g, eI, eJ)
	a = m.M
	if eK < 0 {
		goto d
	}
	cT = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[337])))
	eM = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[338])))
	eN = m.Env.PyDict_SetItem(m, g, eL, eM)
	a = m.M
	if eN < 0 {
		goto d
	}
	cU = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[339])))
	eP = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[340])))
	eQ = m.Env.PyDict_SetItem(m, g, eO, eP)
	a = m.M
	if eQ < 0 {
		goto d
	}
	S = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[341])))
	eS = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[322])))
	eT = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[332])))
	eU = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[342])))
	F = Fn9465(m, S+907464, eR, b, eS, eT, eU)
	a = m.M
	if F == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(F)+76)) = g
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < T {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = T + 1
	if T == 1073741823 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	if T != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	eV = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eW = m.G12
	if eV == eW {
		goto aM
	}
	cZ = c + 60
	U = l
	G = 0
	c0 = -2147483647
aN:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = G
	q = Fn9463(m, U, cZ, c0)
	a = m.M
	if G == 0 {
		goto u
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < c1 {
		goto u
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = c2
	if c2 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
u:
	c3 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < c3 {
		goto M
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = c4
	if c4 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
M:
	c5 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < c5 {
		goto N
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = c6
	if c6 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
N:
	if q == 0 {
		d = b
		e = E
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741824 <= V {
		o = q
		r = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = V + 1
	if V == 1073741823 {
		o = q
		r = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = V
	if V != 0 {
		o = q
		r = b
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	o = q
	r = b
	goto b
O:
	if 1073741823 < aN {
		au = at
		goto r
	}
	cA = aN + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cA
	if cA != 0 {
		au = at
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	au = at
	goto r
aO:
	ev = *(*int32)(unsafe.Add(a, uint32(k)))
	at = cx
	aN = ev
	goto O
P:
	cy = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cy {
		d = b
		e = as
		goto a
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cz
	if cz != 0 {
		d = b
		e = as
		goto a
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	d = b
	e = as
	goto a
Q:
	if 1073741823 < aM {
		ao = an
		goto p
	}
	cg = aM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cg
	if cg != 0 {
		ao = an
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	ao = an
	goto p
aP:
	ej = *(*int32)(unsafe.Add(a, uint32(j)))
	an = cd
	aM = ej
	goto Q
R:
	ce = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ce {
		d = b
		e = am
		goto a
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cf
	if cf != 0 {
		d = b
		e = am
		goto a
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	d = b
	e = am
	goto a
S:
	if 1073741823 < aK {
		ae = ad
		goto l
	}
	bE = aK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bE
	if bE != 0 {
		ae = ad
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	ae = ad
	goto l
as:
	bD = m.Env.PySequence_Tuple(m, h)
	a = m.M
	if bD != 0 {
		goto aQ
	}
	al = h
	am = 112
	goto R
at:
	bC = by + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = bC
	ad = h
	aK = bC
	goto S
k:
	ac = 112
	bz = m.G1
	Fn9468(m, bz+33935, ac, bz+2696)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bA {
		d = b
		e = ac
		goto a
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bB
	if bB != 0 {
		d = b
		e = ac
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	d = b
	e = ac
	goto a
B:
	dM = *(*int32)(unsafe.Add(a, uint32(ab)+152))
	br = m.T0[dM].(func(*base.Module, int32, int32) int32)(m, ab, 0)
	a = m.M
	if br != 0 {
		u = br
		goto aq
	}
	bs = m.G5
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < bt {
		I = bs
		goto k
	}
	bu = m.G5
	*(*int32)(unsafe.Add(a, uint32(bu))) = bt + 1
	I = bu
	goto k
aQ:
	dV = *(*int32)(unsafe.Add(a, uint32(h)))
	ad = bD
	aK = dV
	goto S
T:
	if 1073741823 < aL {
		ai = ah
		goto n
	}
	bW = aL + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bW
	if bW != 0 {
		ai = ah
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	ai = ah
	goto n
aw:
	bV = m.Env.PySequence_Tuple(m, i)
	a = m.M
	if bV != 0 {
		goto aR
	}
	ar = i
	as = 113
	goto P
ax:
	bU = bQ + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = bU
	ah = i
	aL = bU
	goto T
m:
	ag = 113
	bR = m.G1
	Fn9468(m, bR+33935, ag, bR+2696)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bS {
		d = b
		e = ag
		goto a
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bT
	if bT != 0 {
		d = b
		e = ag
		goto a
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	d = b
	e = ag
	goto a
D:
	dY = *(*int32)(unsafe.Add(a, uint32(af)+152))
	bJ = m.T0[dY].(func(*base.Module, int32, int32) int32)(m, af, 0)
	a = m.M
	if bJ != 0 {
		w = bJ
		goto au
	}
	bK = m.G5
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < bL {
		K = bK
		goto m
	}
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(bM))) = bL + 1
	K = bM
	goto m
aR:
	d7 = *(*int32)(unsafe.Add(a, uint32(i)))
	ah = bV
	aL = d7
	goto T
aA:
	cd = m.Env.PySequence_Tuple(m, j)
	a = m.M
	if cd != 0 {
		goto aP
	}
	al = j
	am = 114
	goto R
aB:
	cc = b8 + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = cc
	an = j
	aM = cc
	goto Q
o:
	ak = 114
	b9 = m.G1
	Fn9468(m, b9+33935, ak, b9+2696)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ca {
		d = b
		e = ak
		goto a
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cb
	if cb != 0 {
		d = b
		e = ak
		goto a
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	d = b
	e = ak
	goto a
F:
	ea = *(*int32)(unsafe.Add(a, uint32(aj)+152))
	b1 = m.T0[ea].(func(*base.Module, int32, int32) int32)(m, aj, 0)
	a = m.M
	if b1 != 0 {
		y = b1
		goto ay
	}
	b2 = m.G5
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < b3 {
		N = b2
		goto o
	}
	b4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b4))) = b3 + 1
	N = b4
	goto o
aE:
	cx = m.Env.PySequence_Tuple(m, k)
	a = m.M
	if cx != 0 {
		goto aO
	}
	ar = k
	as = 115
	goto P
aF:
	cw = cs + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = cw
	at = k
	aN = cw
	goto O
q:
	aq = 115
	ct = m.G1
	Fn9468(m, ct+33935, aq, ct+2696)
	a = m.M
	cu = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cu {
		d = b
		e = aq
		goto a
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cv
	if cv != 0 {
		d = b
		e = aq
		goto a
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	d = b
	e = aq
	goto a
H:
	em = *(*int32)(unsafe.Add(a, uint32(ap)+152))
	cl = m.T0[em].(func(*base.Module, int32, int32) int32)(m, ap, 0)
	a = m.M
	if cl != 0 {
		A = cl
		goto aC
	}
	cm = m.G5
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < cn {
		P = cm
		goto q
	}
	co = m.G5
	*(*int32)(unsafe.Add(a, uint32(co))) = cn + 1
	P = co
	goto q
aG:
	cD = m.Env.PyErr_Occurred(m)
	a = m.M
	if cD == 0 {
		goto U
	}
	ey = m.G22
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = m.Env.PyErr_GivenExceptionMatches(m, cD, ez)
	a = m.M
	if eA != 0 {
		goto aS
	}
	d = b
	e = 117
	goto a
U:
	cE = Fn9471(m, aO)
	a = m.M
	if cE != 0 {
		n = cE
		goto J
	}
	d = b
	e = 117
	goto a
aS:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto U
aH:
	eE = m.Env.PyObject_GetAttr(m, n, cF)
	a = m.M
	p = eE
	goto aI
aJ:
	aT = 117
	if 1073741823 < av {
		d = b
		e = aT
		goto a
	}
	db = av + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = db
	if db != 0 {
		d = b
		e = aT
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	d = b
	e = aT
	goto a
aK:
	aP = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < cI {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cI + 1
aT:
	cJ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < cJ {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = cJ + 1
aU:
	cK = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cK {
		goto V
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cL
	if cL != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
V:
	D = aQ
	cM = c + 56
	R = aP
	cN = 2
	goto aL
d:
	c7 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c7 {
		goto W
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = c8
	if c8 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
W:
	if g == 0 {
		d = b
		e = E
		goto a
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c9 {
		d = b
		e = E
		goto a
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = da
	if da != 0 {
		d = b
		e = E
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	d = b
	e = E
	goto a
aM:
	aR = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cV = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < cV {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = cV + 1
aV:
	cW = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < cW {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = cW + 1
aW:
	cX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cX {
		goto X
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cY
	if cY != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
X:
	cZ = c + 56
	U = aR
	G = aS
	c0 = 2
	goto aN
}
func Fn9738(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aX, dP, b, W, ar, aY, dQ, dR, r, dS, aZ, dT, a0, as, a1, dU int32
	var a2, dV, a3, at, a4, dW, a5, dX, a6, au, a7, dY, a8, dZ, a9, av int32
	var ba, d0, bb, d1, bc, aw, bd, d2, be, d3, bf, ax, bg, d4, bh, d5 int32
	var bi, d6, c, d7, bj, d8, bk, d9, bl, ea, bm, eb, bn, ec, bo, ed int32
	var n, X, ee, ef, eg, bp, bq, Y, br, bs, Z, bt, bu, aa, bv, bw int32
	var ab, bx, by, ac, bz, bA, ad, bB, bC, bD, ae, af, ay, az, aA, aB int32
	var ag, bE, eh, aC, ei, I, bF, bG, ej, ek, el, bH, e, em, bI, en int32
	var aD, eo, J, bJ, bK, ep, eq, er, bL, g, es, et, aE, aF, bM, bN int32
	var bO, bP, K, bQ, s, bR, bS, bT, bU, bV, bW, bX, bY, bZ, f, b0 int32
	var eu, aG, ev, L, b1, b2, ew, ex, ey, b3, h, ez, b4, eA, b5, eB int32
	var eC, i, b6, b7, b8, eD, eE, aH, aI, b9, ca, cb, cc, t, o, cd int32
	var ce, eF, p, cf, u, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, eG int32
	var cq, eH, aJ, eI, N, cr, cs, eJ, eK, eL, ct, j, eM, cu, eN, cv int32
	var eO, eP, k, cw, ah, cx, cy, eQ, eR, aK, aL, cz, cA, cB, cC, cD int32
	var O, cE, v, cF, cG, cH, cI, cJ, cK, cL, cM, ai, eS, cN, eT, aM int32
	var eU, P, cO, cP, eV, eW, eX, cQ, l, eY, eZ, aN, aO, cR, cS, cT int32
	var cU, cV, w, cW, Q, cX, cY, cZ, c0, c1, c2, c3, c4, aj, c5, d int32
	var e0, c6, e1, e2, c7, c8, c9, da, e3, e4, e5, e6, x, y, db, dc int32
	var dd, de, df, dg, dh, aP, R, S, T, U, di, aQ, aR, aS, aT, aU int32
	var aV, dj, z, A, B, C, D, E, F, G, dk, dl, dm, dn, do, dp int32
	var dq, dr, ds, dt, du, dv, dw, dx, dy, dz, H, dA, q, ak, dB, dC int32
	var al, dD, dE, am, dF, dG, an, dH, dI, ao, dJ, dK, ap, dL, dM, aq int32
	var dN, dO, V int32
	var aW, e7, e8, e9, fa int64
	_ = eg
	aX = 0
	dP = m.G0
	b = dP - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aX
	aW = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aW
	W = m.G1
	e7 = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[343])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[344])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fa
	if l3 == aX {
		goto E
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ar <= -1 {
		goto a
	}
	if ar == 0 {
		goto E
	}
	if l2 != 0 {
		goto F
	}
	aY = 0
	dQ = m.G1
	dR = Fn9730(m, l3, l1+l2<<2, b+32, b+64, aY, ar, dQ+13396)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if dR < aY {
		goto ak
	}
	if r != 0 {
		as = r
		goto al
	}
	dS = m.G5
	aZ = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < aZ {
		goto am
	}
	dT = m.G5
	*(*int32)(unsafe.Add(a, uint32(dT))) = aZ + 1
am:
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a0
	as = a0
al:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if a1 != 0 {
		at = a1
		goto an
	}
	dU = m.G5
	a2 = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < a2 {
		goto ao
	}
	dV = m.G5
	*(*int32)(unsafe.Add(a, uint32(dV))) = a2 + 1
ao:
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a3
	at = a3
an:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a4 != 0 {
		au = a4
		goto ap
	}
	dW = m.G5
	a5 = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < a5 {
		goto aq
	}
	dX = m.G5
	*(*int32)(unsafe.Add(a, uint32(dX))) = a5 + 1
aq:
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a6
	au = a6
ap:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if a7 != 0 {
		av = a7
		goto ar
	}
	dY = m.G5
	a8 = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < a8 {
		goto as
	}
	dZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(dZ))) = a8 + 1
as:
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a9
	av = a9
ar:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ba != 0 {
		aw = ba
		goto at
	}
	d0 = m.G5
	bb = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < bb {
		goto au
	}
	d1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d1))) = bb + 1
au:
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bc
	aw = bc
at:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bd != 0 {
		ax = bd
		goto av
	}
	d2 = m.G5
	be = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < be {
		goto aw
	}
	d3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d3))) = be + 1
aw:
	bf = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bf
	ax = bf
av:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bg != 0 {
		ae = bg
		af = as
		ay = at
		az = au
		aA = av
		aB = aw
		ag = ax
		goto G
	}
	d4 = m.G5
	bh = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < bh {
		goto ax
	}
	d5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d5))) = bh + 1
ax:
	bi = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bi
	ae = bi
	af = as
	ay = at
	az = au
	aA = av
	aB = aw
	ag = ax
G:
	bE = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[347])))
	aC = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[348])))
	ei = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, eh, aC, ei)
	a = m.M
	if I == 0 {
		goto ay
	}
	bF = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bF {
		e = I
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bF + 1
	e = I
H:
	em = m.G5
	if af == em {
		goto az
	}
	bI = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[347])))
	aD = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[349])))
	eo = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, en, aD, eo)
	a = m.M
	if J == 0 {
		goto aA
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bJ {
		g = J
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bJ + 1
	g = J
I:
	es = *(*int32)(unsafe.Add(a, uint32(g)+4))
	et = m.G12
	if es == et {
		goto aB
	}
	K = g
	bQ = -2147483647
	s = 0
	bR = b + 36
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s
	bS = Fn9612(m, K, bR, bQ)
	a = m.M
	if s == 0 {
		goto e
	}
	bT = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bT {
		goto e
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bU
	if bU != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
e:
	bV = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bV {
		goto J
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bW
	if bW != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
J:
	if bS == 0 {
		goto f
	}
	f = bS
K:
	b0 = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[347])))
	aG = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[350])))
	ev = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, eu, aG, ev)
	a = m.M
	if L == 0 {
		goto aD
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b1 {
		h = L
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = b1 + 1
	h = L
L:
	ez = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[351])))
	eA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(eA)+72))
	if b5 == 0 {
		goto aE
	}
	eB = m.T0[b5].(func(*base.Module, int32, int32) int32)(m, h, b4)
	a = m.M
	i = eB
aF:
	b6 = 500
	if i != 0 {
		goto aG
	}
	R = h
	S = 0
	T = b6
	U = f
c:
	di = 0
	aQ = di
	aR = R
	aS = S
	aT = T
	aU = di
	aV = U
M:
	dj = 0
	z = dj
	A = aQ
	B = aR
	C = dj
	D = aS
	E = aT
	F = aU
	G = aV
N:
	dk = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dk {
		goto O
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dl
	if dl != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
O:
	if G == 0 {
		goto g
	}
	dm = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dm {
		goto g
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dn
	if dn != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
g:
	if D == 0 {
		goto h
	}
	do = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < do {
		goto h
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dp
	if dp != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
h:
	if B == 0 {
		goto i
	}
	dq = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dq {
		goto i
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dr
	if dr != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
i:
	if F == 0 {
		goto j
	}
	ds = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ds {
		goto j
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dt
	if dt != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
j:
	if A == 0 {
		goto k
	}
	du = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < du {
		goto k
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dv
	if dv != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
k:
	if C == 0 {
		goto l
	}
	dw = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dw {
		goto l
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dx
	if dx != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
l:
	if z == 0 {
		H = E
		goto b
	}
	dy = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dy {
		H = E
		goto b
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dz
	if dz != 0 {
		H = E
		goto b
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	H = E
b:
	dA = m.G1
	Fn9626(m, dA+13381, H, dA+2429)
	a = m.M
	q = 0
m:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ak == 0 {
		goto n
	}
	dB = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dB {
		goto n
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dC
	if dC != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
n:
	al = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if al == 0 {
		goto o
	}
	dD = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dD {
		goto o
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dE
	if dE != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
o:
	am = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if am == 0 {
		goto p
	}
	dF = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dF {
		goto p
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dG
	if dG != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
p:
	an = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if an == 0 {
		goto q
	}
	dH = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dH {
		goto q
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dI
	if dI != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
q:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ao == 0 {
		goto r
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dJ {
		goto r
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dK
	if dK != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
r:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ap == 0 {
		goto s
	}
	dL = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dL {
		goto s
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dM
	if dM != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
s:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aq == 0 {
		V = q
		goto d
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dN {
		V = q
		goto d
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dO
	if dO != 0 {
		V = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	V = q
d:
	m.G0 = b + 96
	return V
a:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if Y == 0 {
		goto t
	}
	br = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < br {
		goto t
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bs
	if bs != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
t:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Z == 0 {
		goto u
	}
	bt = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bt {
		goto u
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bu
	if bu != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
u:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aa == 0 {
		goto v
	}
	bv = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bv {
		goto v
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bw
	if bw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
v:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ab == 0 {
		goto w
	}
	bx = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bx {
		goto w
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = by
	if by != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
w:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ac == 0 {
		goto x
	}
	bz = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bz {
		goto x
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bA
	if bA != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
x:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ad == 0 {
		goto y
	}
	bB = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bB {
		goto y
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bC
	if bC != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
y:
	bD = m.G1
	Fn9626(m, bD+13381, 417, bD+2429)
	a = m.M
	V = 0
	goto d
ak:
	if r == 0 {
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bp {
		goto a
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bq
	if bq != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto a
F:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = X + 13396
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = X + 27538
	ee = m.G15
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = m.Env.PyErr_Format(m, ef, X+124398, b)
	a = m.M
	goto a
E:
	if l2 != 0 {
		goto F
	}
	d6 = m.G5
	c = *(*int32)(unsafe.Add(a, uint32(d6)))
	if c < 1073741824 {
		goto aH
	}
	d7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d7
aI:
	d8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d8
aJ:
	d9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d9
aK:
	ea = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ea
aL:
	eb = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eb
aM:
	ec = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ec
P:
	n = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	ae = n
	af = n
	ay = n
	az = n
	aA = n
	aB = n
	ag = n
	goto G
aN:
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(bo))) = c + 6
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bo
	if 1073741817 < c {
		goto P
	}
	ed = m.G5
	*(*int32)(unsafe.Add(a, uint32(ed))) = c + 7
	goto P
aO:
	bn = m.G5
	*(*int32)(unsafe.Add(a, uint32(bn))) = c + 5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bn
	if c != 1073741819 {
		goto aN
	}
	goto aM
aP:
	bm = m.G5
	*(*int32)(unsafe.Add(a, uint32(bm))) = c + 4
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bm
	if c < 1073741820 {
		goto aO
	}
	goto aL
aQ:
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(bl))) = c + 3
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bl
	if c != 1073741821 {
		goto aP
	}
	goto aK
aR:
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(bk))) = c + 2
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bk
	if c < 1073741822 {
		goto aQ
	}
	goto aJ
aH:
	bj = m.G5
	*(*int32)(unsafe.Add(a, uint32(bj))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bj
	if c != 1073741823 {
		goto aR
	}
	goto aI
ay:
	bG = m.Env.PyErr_Occurred(m)
	a = m.M
	if bG == 0 {
		goto Q
	}
	ej = m.G22
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = m.Env.PyErr_GivenExceptionMatches(m, bG, ek)
	a = m.M
	if el != 0 {
		goto aS
	}
	H = 497
	goto b
Q:
	bH = Fn9629(m, aC)
	a = m.M
	if bH != 0 {
		e = bH
		goto H
	}
	H = 497
	goto b
aS:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Q
f:
	aP = 0
	R = aP
	S = aP
	T = 499
	U = aP
	goto c
az:
	bX = m.G5
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < bY {
		f = bX
		goto K
	}
	bZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bZ))) = bY + 1
	f = bZ
	goto K
aA:
	bK = m.Env.PyErr_Occurred(m)
	a = m.M
	if bK == 0 {
		goto aT
	}
	ep = m.G22
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = m.Env.PyErr_GivenExceptionMatches(m, bK, eq)
	a = m.M
	if er == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aT:
	bL = Fn9629(m, aD)
	a = m.M
	if bL == 0 {
		goto f
	}
	g = bL
	goto I
aB:
	aE = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bM {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bM + 1
aU:
	bN = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bN {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bN + 1
aV:
	bO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bO {
		goto R
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bP
	if bP != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
R:
	K = aE
	bQ = 2
	s = aF
	bR = b + 32
	goto aC
S:
	dh = 0
	R = dh
	S = dh
	T = 500
	U = f
	goto c
aD:
	b2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b2 == 0 {
		goto aW
	}
	ew = m.G22
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = m.Env.PyErr_GivenExceptionMatches(m, b2, ex)
	a = m.M
	if ey == 0 {
		goto S
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aW:
	b3 = Fn9629(m, aG)
	a = m.M
	if b3 == 0 {
		goto S
	}
	h = b3
	goto L
aE:
	eC = m.Env.PyObject_GetAttr(m, h, b4)
	a = m.M
	i = eC
	goto aF
aG:
	b7 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b7 {
		goto T
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b8
	if b8 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
T:
	eD = *(*int32)(unsafe.Add(a, uint32(i)+4))
	eE = m.G12
	if eD == eE {
		goto aX
	}
	t = i
	o = 0
	cd = b + 32 | 4
	ce = -2147483648
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	eF = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[352])))
	if p == 0 {
		cn = t
		co = o
		goto aZ
	}
	cf = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cf {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = cf + 1
a0:
	u = m.Env.PyObject_Vectorcall(m, t, cd, ce, p)
	a = m.M
	if o == 0 {
		goto z
	}
	cg = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cg {
		goto z
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ch
	if ch != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
z:
	ci = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ci {
		goto U
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cj
	if cj != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
U:
	ck = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ck {
		goto V
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cl
	if cl != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
V:
	if u != 0 {
		goto a1
	}
	cm = 0
	cn = cm
	co = cm
aZ:
	cp = 0
	aQ = cn
	aR = cp
	aS = cp
	aT = b6
	aU = co
	aV = f
	goto M
aX:
	aH = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(i)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < b9 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = b9 + 1
a2:
	ca = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ca {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = ca + 1
a3:
	cb = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cb {
		goto W
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cc
	if cc != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
W:
	t = aH
	o = aI
	cd = b + 32
	ce = 1
	goto aY
a1:
	eG = m.G5
	if ag == eG {
		goto a4
	}
	cq = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[347])))
	aJ = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[350])))
	eI = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, eH, aJ, eI)
	a = m.M
	if N == 0 {
		goto a5
	}
	cr = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cr {
		j = N
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = cr + 1
	j = N
X:
	eM = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[353])))
	eN = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(eN)+72))
	if cv == 0 {
		goto a6
	}
	eO = m.T0[cv].(func(*base.Module, int32, int32) int32)(m, j, cu)
	a = m.M
	k = eO
a7:
	cw = 501
	if k != 0 {
		goto a8
	}
	ah = 0
	z = ah
	A = ah
	B = ah
	C = j
	D = u
	E = cw
	F = ah
	G = f
	goto N
Y:
	R = 0
	S = u
	T = 501
	U = f
	goto c
A:
	eS = m.G5
	if ae == eS {
		goto a9
	}
	cN = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[347])))
	aM = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[354])))
	eU = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, eT, aM, eU)
	a = m.M
	if P == 0 {
		goto ba
	}
	cO = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cO {
		l = P
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = cO + 1
	l = P
Z:
	eY = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eZ = m.G12
	if eY == eZ {
		goto bb
	}
	cV = b + 36
	w = 0
	cW = -2147483647
	Q = l
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	cX = Fn9612(m, Q, cV, cW)
	a = m.M
	if w == 0 {
		goto B
	}
	cY = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cY {
		goto B
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cZ
	if cZ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
B:
	c0 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < c0 {
		goto aa
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = c1
	if c1 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aa:
	if cX == 0 {
		goto C
	}
	aj = cX
ab:
	c5 = 497
	d = m.Env.PyTuple_New(m, int32(5))
	a = m.M
	if d == 0 {
		df = aj
		dg = c5
		goto ac
	}
	e0 = m.G10
	c6 = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < c6 {
		goto bd
	}
	e1 = m.G10
	*(*int32)(unsafe.Add(a, uint32(e1))) = c6 + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aj
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ai
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = f
	e2 = m.G10
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = e2
	c7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+52))
	c9 = *(*int32)(unsafe.Add(a, uint32(c7)+56))
	if c9 == 0 {
		goto ad
	}
	da = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	if da == 0 {
		goto ad
	}
	e3 = m.T0[da].(func(*base.Module, int32, int32) int32)(m, e, d)
	a = m.M
	x = e3
ae:
	if x != 0 {
		goto be
	}
	y = 0
	z = d
	A = y
	B = y
	C = y
	D = y
	E = c5
	F = y
	G = y
	goto N
a4:
	cK = m.G5
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < cL {
		ai = cK
		goto A
	}
	cM = m.G5
	*(*int32)(unsafe.Add(a, uint32(cM))) = cL + 1
	ai = cM
	goto A
a5:
	cs = m.Env.PyErr_Occurred(m)
	a = m.M
	if cs == 0 {
		goto bf
	}
	eJ = m.G22
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = m.Env.PyErr_GivenExceptionMatches(m, cs, eK)
	a = m.M
	if eL == 0 {
		goto Y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bf:
	ct = Fn9629(m, aJ)
	a = m.M
	if ct == 0 {
		goto Y
	}
	j = ct
	goto X
a6:
	eP = m.Env.PyObject_GetAttr(m, j, cu)
	a = m.M
	k = eP
	goto a7
a8:
	cx = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cx {
		goto af
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cy
	if cy != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
af:
	eQ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eR = m.G12
	if eQ == eR {
		goto bg
	}
	cD = b + 36
	O = k
	cE = -2147483647
	v = 0
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v
	cF = Fn9612(m, O, cD, cE)
	a = m.M
	if v == 0 {
		goto D
	}
	cG = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cG {
		goto D
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cH
	if cH != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
D:
	cI = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cI {
		goto ag
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cJ
	if cJ != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ag:
	if cF != 0 {
		ai = cF
		goto A
	}
	R = 0
	S = u
	T = cw
	U = f
	goto c
bg:
	aK = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cz = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cz {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = cz + 1
bi:
	cA = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < cA {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = cA + 1
bj:
	cB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cB {
		goto ah
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cC
	if cC != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ah:
	cD = b + 32
	O = aK
	cE = 2
	v = aL
	goto bh
ac:
	aQ = ai
	aR = df
	aS = u
	aT = dg
	aU = 0
	aV = f
	goto M
C:
	df = 0
	dg = 502
	goto ac
a9:
	c2 = m.G5
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < c3 {
		aj = c2
		goto ab
	}
	c4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c4))) = c3 + 1
	aj = c4
	goto ab
ba:
	cP = m.Env.PyErr_Occurred(m)
	a = m.M
	if cP == 0 {
		goto bk
	}
	eV = m.G22
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	eX = m.Env.PyErr_GivenExceptionMatches(m, cP, eW)
	a = m.M
	if eX == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bk:
	cQ = Fn9629(m, aM)
	a = m.M
	if cQ == 0 {
		goto C
	}
	l = cQ
	goto Z
bb:
	aN = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cR = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cR {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = cR + 1
bl:
	cS = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < cS {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = cS + 1
bm:
	cT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cT {
		goto ai
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cU
	if cU != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ai:
	cV = b + 32
	w = aO
	cW = 2
	Q = aN
	goto bc
ad:
	if c8 == 0 {
		goto bn
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(c8)+12))
	if e4 != 0 {
		e5 = Fn9634(m, e, d)
		a = m.M
		x = e5
		goto ae
	}
bn:
	e6 = Fn9635(m, e, d)
	a = m.M
	x = e6
	goto ae
be:
	db = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < db {
		goto aj
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dc
	if dc != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aj:
	dd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dd {
		q = x
		goto m
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = de
	if de != 0 {
		q = x
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	q = x
	goto m
}
func Fn10165(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dv, b, a2, dw, ab, a3, aB, a4, aC, a5, dx, dy, aD, a6, aE, a7 int32
	var ac, dz, dA, dB, dC, dD, a8, aF, aG, a9, dE, ba, bb, aH, F, G int32
	var dF, dG, dH, dI, bc, dJ, N, H, dK, dL, bd, be, dM, dN, bf, f int32
	var bg, dO, aI, dP, O, bh, bi, dQ, dR, dS, bj, o, dT, dU, aJ, aK int32
	var bk, bl, bm, bn, P, I, bo, bp, bq, i, br, bs, bt, bu, bv, dV int32
	var dW, dX, dY, bw, bx, by, bz, bA, bB, bC, dZ, d0, d1, d2, bD, bE int32
	var bF, d3, bG, d4, bH, d5, d6, v, bI, ad, d7, d8, bJ, bK, w, bL int32
	var bM, d9, ea, h, bN, bO, bP, eb, bQ, ec, bR, ed, ee, j, J, aL int32
	var ef, bS, eg, bT, eh, ei, x, ej, ek, aM, g, bU, bV, aN, el, bW int32
	var bX, em, en, eo, ep, eq, er, es, et, eu, ev, ew, ae, ex, af, aO int32
	var bY, k, bZ, ey, ez, eA, b0, s, b1, b2, eB, eC, eD, b3, b4, K int32
	var b5, b6, b7, b8, b9, c, ca, cb, cc, cd, ce, cf, eE, aP, eF, Q int32
	var cg, ch, eG, eH, eI, ci, y, cj, ck, cl, eJ, eK, l, aQ, eL, cm int32
	var eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, ag, cn, eX, aR, eY int32
	var R, co, cp, eZ, e0, e1, cq, n, e2, cr, e3, cs, e4, e5, p, ah int32
	var ct, e6, e7, aS, aT, cu, cv, cw, cx, L, S, cy, cz, ai, cA, cB int32
	var cC, cD, cE, cF, aj, cG, cH, cI, cJ, q, cK, e8, e9, fa, cL, T int32
	var cM, cN, fb, fc, aU, aV, cO, cP, cQ, cR, cS, U, aW, cT, V, cU int32
	var cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, ak int32
	var al, am, aX, z, A, t, r, B, C, da, db, dc, dd, an, ao, ap int32
	var aq, de, df, W, X, Y, ar, as, at, dg, dh, aY, aZ, a0, d, e int32
	var di, fd, au, a1, av, dj, D, E, dk, dl, u, aw, dm, dn, ax, do int32
	var dp, Z, ay, fe, ff, fg, az, dq, dr, aA, ds, dt, du, aa int32
	var fh int64
	_, _ = dB, fg
	dv = m.G0
	b = dv - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	a2 = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dw
	fh = *(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[356])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fh
	if l3 == 0 {
		goto u
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ab < 0 {
		goto d
	}
	if ab == 0 {
		goto u
	}
	a3 = l1 + l2<<2
	switch l2 {
	case 0:
		goto al
	case 1:
		goto v
	case 2:
		goto am
	default:
	}
an:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ac + 38344
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ac + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ac + 27538
	dz = m.G15
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = m.Env.PyErr_Format(m, dA, ac+124398, b)
	a = m.M
e:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aA == 0 {
		goto k
	}
	ds = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ds {
		goto k
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dt
	if dt != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
k:
	du = m.G1
	Fn10027(m, du+38315, 143, du+1596)
	a = m.M
	aa = 0
f:
	m.G0 = b + 96
	return aa
d:
	az = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if az == 0 {
		goto e
	}
	dq = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dq {
		goto e
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dr
	if dr != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ay = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ay + 38344
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ay + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ay + 27538
	fe = m.G15
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = m.Env.PyErr_Format(m, ff, ay+124398, b+32)
	a = m.M
	goto d
ao:
	Z = F + 2
	goto c
ap:
	Z = F + 3
	goto c
g:
	dJ = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(b)+68))
	H = *(*int32)(unsafe.Add(a, uint32(b)+64))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[357])))
	dL = m.Env.PyObject_IsInstance(m, H, dK)
	a = m.M
	switch dL + 1 {
	case 0:
		goto w
	case 1:
		goto aq
	default:
	}
	bd = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bd {
		f = H
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bd + 1
	f = H
x:
	bg = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[358])))
	aI = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[359])))
	dP = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, dO, aI, dP)
	a = m.M
	if O == 0 {
		goto ar
	}
	bh = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bh {
		o = O
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bh + 1
	o = O
y:
	dT = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dU = m.G12
	if dT == dU {
		goto as
	}
	P = o
	I = 0
	bo = b + 84
	bp = -2147483648
at:
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	i = Fn10026(m, P, bo, bp)
	a = m.M
	if I == bq {
		goto l
	}
	br = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < br {
		goto l
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bs
	if bs != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
l:
	bt = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bt {
		goto z
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bu
	if bu != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
z:
	bv = 149
	if i != 0 {
		goto au
	}
	d = 0
	e = bv
a:
	di = m.G1
	Fn10027(m, di+38315, e, di+1596)
	a = m.M
	fd = *(*int32)(unsafe.Add(a, uint32(f)))
	au = d
	a1 = fd
	av = 0
av:
	if 1073741823 < a1 {
		D = au
		E = av
		goto m
	}
	dj = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dj
	if dj != 0 {
		D = au
		E = av
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	D = au
	E = av
m:
	if D == 0 {
		u = E
		goto h
	}
	dk = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dk {
		u = E
		goto h
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dl
	if dl != 0 {
		u = E
		goto h
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	u = E
h:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aw == 0 {
		goto n
	}
	dm = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dm {
		goto n
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dn
	if dn != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
n:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ax == 0 {
		aa = u
		goto f
	}
	do = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < do {
		aa = u
		goto f
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dp
	if dp != 0 {
		aa = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	aa = u
	goto f
A:
	a8 = (2 - l2) & 3
	if a8 == 0 {
		aH = l2
		goto aw
	}
	aF = l2
	aG = b + 64 + l2<<2
	a9 = a8
ax:
	dE = *(*int32)(unsafe.Add(a, uint32(aG)))
	if dE == 0 {
		Z = aF
		goto c
	}
	ba = aF + 1
	bb = a9 + -1
	if bb != 0 {
		aF = ba
		aG = aG + 4
		a9 = bb
		goto ax
	}
	aH = ba
aw:
	if uint32(l2+1) < 3 {
		goto g
	}
	F = aH
	G = b + 64 + aH<<2
ay:
	dF = *(*int32)(unsafe.Add(a, uint32(G)))
	if dF == 0 {
		Z = F
		goto c
	}
	dG = *(*int32)(unsafe.Add(a, uint32(G+4)))
	if dG != 0 {
		goto az
	}
	Z = F + 1
	goto c
al:
	dC = m.G1
	dD = Fn10147(m, l3, a3, b+80, b+64, l2, ab, dC+38344)
	a = m.M
	if dD < 0 {
		goto d
	}
	goto A
u:
	if l2 != 2 {
		goto an
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	a6 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < a6 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = a6 + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < a7 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = a7 + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aE
	goto g
v:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	a5 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < a5 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = a5 + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aC
	dx = m.G1
	dy = Fn10147(m, l3, a3, b+80, b+64, l2, ab, dx+38344)
	a = m.M
	if dy < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto A
am:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < a4 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = a4 + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aB
	goto v
az:
	dH = *(*int32)(unsafe.Add(a, uint32(G+8)))
	if dH == 0 {
		goto ao
	}
	dI = *(*int32)(unsafe.Add(a, uint32(G+12)))
	if dI == 0 {
		goto ap
	}
	bc = F + 4
	if bc != 2 {
		F = bc
		G = G + 16
		goto ay
	}
	goto g
B:
	d = 0
	e = 149
	goto a
o:
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	d = aY
	e = a0
	goto a
C:
	dg = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dg {
		d = ar
		e = at
		goto a
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dh
	if dh != 0 {
		d = ar
		e = at
		goto a
	}
	aY = ar
	aZ = as
	a0 = at
	goto o
i:
	if X == 0 {
		d = W
		e = Y
		goto a
	}
	ar = W
	as = X
	at = Y
	goto C
D:
	de = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < de {
		W = an
		X = ao
		Y = ap
		goto i
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = df
	if df != 0 {
		W = an
		X = ao
		Y = ap
		goto i
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	W = an
	X = ao
	Y = ap
	goto i
b:
	da = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < da {
		goto E
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = db
	if db != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
E:
	if r == 0 {
		goto p
	}
	dc = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dc {
		goto p
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dd
	if dd != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
p:
	if C == 0 {
		W = z
		X = A
		Y = B
		goto i
	}
	an = z
	ao = A
	ap = B
	aq = C
	goto D
j:
	aX = 0
	z = ak
	A = aX
	t = al
	r = aX
	B = am
	C = aX
	goto b
F:
	bA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bA {
		goto G
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bB
	if bB != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
G:
	bC = 0
	if bz != 0 {
		aj = bC
		goto q
	}
	dZ = m.G18
	if N == dZ {
		goto H
	}
	d0 = m.G17
	if N == d0 {
		goto H
	}
	d1 = m.G5
	if N != d1 {
		goto aE
	}
H:
	d2 = m.G18
	bF = base.B2i32(N == d2)
aF:
	if bF != 0 {
		aj = bC
		goto q
	}
	d3 = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[360])))
	d4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(d4)+72))
	if bH == 0 {
		goto aG
	}
	d5 = m.T0[bH].(func(*base.Module, int32, int32) int32)(m, f, bG)
	a = m.M
	v = d5
aH:
	if v != 0 {
		goto aI
	}
	d = 0
	e = 151
	goto a
w:
	by = m.G1
	Fn10027(m, by+38315, 148, by+1596)
	a = m.M
	u = 0
	goto h
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = be
	dM = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[357])))
	bf = Fn10026(m, dN, b+84, -2147483647)
	a = m.M
	if bf == be {
		goto w
	}
	f = bf
	goto x
ar:
	bi = m.Env.PyErr_Occurred(m)
	a = m.M
	if bi == 0 {
		goto aJ
	}
	dQ = m.G22
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = m.Env.PyErr_GivenExceptionMatches(m, bi, dR)
	a = m.M
	if dS == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aJ:
	bj = Fn10030(m, aI)
	a = m.M
	if bj == 0 {
		goto B
	}
	o = bj
	goto y
as:
	aJ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bk {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bk + 1
aK:
	bl = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bl {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bl + 1
aL:
	bm = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bm {
		goto I
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bn
	if bn != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
I:
	P = aJ
	I = aK
	bo = b + 80
	bp = 1
	goto at
au:
	dV = m.G18
	if i == dV {
		goto J
	}
	dW = m.G17
	if i == dW {
		goto J
	}
	dX = m.G5
	if i != dX {
		goto aM
	}
J:
	dY = m.G18
	bz = base.B2i32(i == dY)
	goto F
aM:
	bw = 0
	bx = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if bw <= bx {
		bz = bx
		goto F
	}
	ak = bw
	al = i
	am = 149
	goto j
K:
	c9 = 0
	z = c5
	A = c9
	t = c6
	r = c9
	B = c7
	C = c8
	goto b
L:
	c4 = 0
	z = c4
	A = c3
	t = h
	r = c4
	B = J
	C = j
	goto b
r:
	cK = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[362])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e9
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	fa = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cL = *(*int32)(unsafe.Add(a, uint32(q)+16))
	T = Fn10166(m, b+80, 3, fa+76, cL<<25>>31+int32(uint32(cL)>>2)&7)
	a = m.M
	if T != 0 {
		goto aN
	}
	c5 = c
	c6 = l
	c7 = 156
	c8 = q
	goto K
aO:
	if ah <= 1073741823 {
		goto aP
	}
	d = c
	e = 157
	goto a
q:
	cG = *(*int32)(unsafe.Add(a, uint32(f)))
	if cG <= 1073741823 {
		goto aQ
	}
	D = aj
	E = f
	goto m
aE:
	bD = 0
	bE = m.Env.PyObject_IsTrue(m, N)
	a = m.M
	if bE < bD {
		d = bD
		e = bv
		goto a
	}
	bF = bE
	goto aF
aG:
	d6 = m.Env.PyObject_GetAttr(m, f, bG)
	a = m.M
	v = d6
	goto aH
aI:
	bI = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[363])))
	d7 = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[364])))
	d8 = m.Env.PyObject_GetOptionalAttr(m, v, d7, b+80)
	a = m.M
	if d8 != 0 {
		goto aR
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bJ {
		w = ad
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bJ + 1
	w = ad
M:
	bL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bL {
		goto N
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bM
	if bM != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
N:
	d9 = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[365])))
	h = m.Env.PyNumber_Add(m, w, ea)
	a = m.M
	if h != 0 {
		goto aS
	}
	bN = 0
	an = bN
	ao = bN
	ap = 152
	aq = w
	goto D
aR:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bK != 0 {
		w = bK
		goto M
	}
	ak = 0
	al = v
	am = 151
	goto j
aS:
	bO = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bO {
		goto O
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bP
	if bP != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
O:
	eb = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[360])))
	ec = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(ec)+72))
	if bR == 0 {
		goto aT
	}
	ed = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, f, bQ)
	a = m.M
	j = ed
aU:
	J = 153
	aL = 0
	if j == aL {
		ak = aL
		al = h
		am = J
		goto j
	}
	ef = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[360])))
	eg = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(eg)+72))
	if bT == 0 {
		goto aV
	}
	eh = m.T0[bT].(func(*base.Module, int32, int32) int32)(m, f, bS)
	a = m.M
	x = eh
aW:
	if x == 0 {
		c5 = aL
		c6 = h
		c7 = J
		c8 = j
		goto K
	}
	ej = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[366])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aM
	g = Fn10026(m, ek, b+84, -2147483647)
	a = m.M
	if g != 0 {
		goto aX
	}
	z = aM
	A = 0
	t = h
	r = x
	B = J
	C = j
	goto b
aT:
	ee = m.Env.PyObject_GetAttr(m, f, bQ)
	a = m.M
	j = ee
	goto aU
aV:
	ei = m.Env.PyObject_GetAttr(m, f, bS)
	a = m.M
	x = ei
	goto aW
aX:
	bU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bU {
		goto P
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bV
	if bV != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
P:
	aN = *(*int32)(unsafe.Add(a, uint32(g)+4))
	el = m.G27
	if aN != el {
		goto aY
	}
	bW = *(*int32)(unsafe.Add(a, uint32(g)))
	if bW <= 1073741823 {
		goto aZ
	}
	k = g
s:
	bZ = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[367])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[368])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ez
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	eA = *(*int32)(unsafe.Add(a, uint32(k)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	s = Fn10166(m, b+80, 3, eA+22, b0<<25>>31+int32(uint32(b0)>>2)&7)
	a = m.M
	if s != 0 {
		goto a0
	}
	z = aM
	A = 0
	t = h
	r = k
	B = J
	C = j
	goto b
Q:
	if 1073741823 < aO {
		k = af
		goto s
	}
	bY = aO + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bY
	if bY != 0 {
		k = af
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	k = af
	goto s
aY:
	em = m.G26
	if aN != em {
		goto a1
	}
	en = m.G26
	eo = *(*int32)(unsafe.Add(a, uint32(en)+44))
	ep = m.T0[eo].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	ae = ep
R:
	if ae == 0 {
		c3 = g
		goto L
	}
	ex = *(*int32)(unsafe.Add(a, uint32(g)))
	af = ae
	aO = ex
	goto Q
aZ:
	bX = bW + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = bX
	af = g
	aO = bX
	goto Q
a1:
	eq = m.G10
	if aN == eq {
		er = m.G10
		es = *(*int32)(unsafe.Add(a, uint32(er)+44))
		et = m.T0[es].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		ae = et
		goto R
	}
	eu = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[369])))
	ew = m.Env.PyObject_Format(m, g, ev)
	a = m.M
	ae = ew
	goto R
a0:
	b1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b1 {
		goto S
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b2
	if b2 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
S:
	eB = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[370])))
	eD = m.Env.PyObject_GetOptionalAttr(m, j, eC, b+72)
	a = m.M
	if eD != 0 {
		goto a2
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b3 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = b3 + 1
a3:
	K = s
a4:
	b5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b5 {
		goto T
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b6
	if b6 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
T:
	b7 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b7 {
		goto U
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b8
	if b8 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
U:
	b9 = 0
	c = Fn10167(m, h, K, b9)
	a = m.M
	if c != 0 {
		goto a5
	}
	ca = 0
	z = ca
	A = ca
	t = h
	r = K
	B = J
	C = b9
	goto b
a2:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if b4 == 0 {
		c3 = s
		goto L
	}
	K = b4
	goto a4
a5:
	cb = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cb {
		goto V
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cc
	if cc != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
V:
	cd = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cd {
		goto W
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ce
	if ce != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
W:
	cf = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[358])))
	aP = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[371])))
	eF = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, eE, aP, eF)
	a = m.M
	if Q == 0 {
		goto a6
	}
	cg = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cg {
		y = Q
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = cg + 1
	y = Q
X:
	cj = m.Env.PySequence_Contains(m, y, c)
	a = m.M
	if 0 <= cj {
		goto a7
	}
	ar = c
	as = y
	at = 155
	goto C
a6:
	ch = m.Env.PyErr_Occurred(m)
	a = m.M
	if ch == 0 {
		goto Y
	}
	eG = m.G22
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = m.Env.PyErr_GivenExceptionMatches(m, ch, eH)
	a = m.M
	if eI != 0 {
		goto a8
	}
	d = c
	e = 155
	goto a
Y:
	ci = Fn10030(m, aP)
	a = m.M
	if ci != 0 {
		y = ci
		goto X
	}
	d = c
	e = 155
	goto a
a8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Y
a7:
	ck = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ck {
		goto Z
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cl
	if cl != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
Z:
	if cj != 1 {
		goto a9
	}
	eJ = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[372])))
	l = Fn10020(m, eK)
	a = m.M
	if l != 0 {
		goto ba
	}
	d = c
	e = 156
	goto a
a9:
	cn = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[358])))
	aR = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[371])))
	eY = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, eX, aR, eY)
	a = m.M
	if R == 0 {
		goto bb
	}
	co = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < co {
		n = R
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = co + 1
	n = R
aa:
	e2 = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[373])))
	e3 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(e3)+72))
	if cs == 0 {
		goto bc
	}
	e4 = m.T0[cs].(func(*base.Module, int32, int32) int32)(m, n, cr)
	a = m.M
	p = e4
bd:
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	if p == 0 {
		goto aO
	}
	if 1073741823 < ah {
		goto ab
	}
	ct = ah + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ct
	if ct != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ab:
	e6 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	e7 = m.G12
	if e6 == e7 {
		goto be
	}
	L = 0
	S = p
	cy = b + 76
	cz = -2147483647
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	ai = Fn10026(m, S, cy, cz)
	a = m.M
	if L == 0 {
		goto t
	}
	cA = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cA {
		goto t
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cB
	if cB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
t:
	cC = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cC {
		goto ac
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cD
	if cD != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ac:
	if ai != 0 {
		goto bg
	}
	d = c
	e = 157
	goto a
ba:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eL = m.G27
	if aQ != eL {
		goto bh
	}
	cm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cm {
		q = c
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cm + 1
	q = c
	goto r
bh:
	eM = m.G26
	if aQ != eM {
		goto bi
	}
	eN = m.G26
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+44))
	eP = m.T0[eO].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	ag = eP
ad:
	if ag != 0 {
		q = ag
		goto r
	}
	ak = c
	al = l
	am = 156
	goto j
bi:
	eQ = m.G10
	if aQ == eQ {
		eR = m.G10
		eS = *(*int32)(unsafe.Add(a, uint32(eR)+44))
		eT = m.T0[eS].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		ag = eT
		goto ad
	}
	eU = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[369])))
	eW = m.Env.PyObject_Format(m, c, eV)
	a = m.M
	ag = eW
	goto ad
bb:
	cp = m.Env.PyErr_Occurred(m)
	a = m.M
	if cp == 0 {
		goto ae
	}
	eZ = m.G22
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = m.Env.PyErr_GivenExceptionMatches(m, cp, e0)
	a = m.M
	if e1 != 0 {
		goto bj
	}
	d = c
	e = 157
	goto a
ae:
	cq = Fn10030(m, aR)
	a = m.M
	if cq != 0 {
		n = cq
		goto aa
	}
	d = c
	e = 157
	goto a
bj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ae
bc:
	e5 = m.Env.PyObject_GetAttr(m, n, cr)
	a = m.M
	p = e5
	goto bd
be:
	aS = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < cu {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = cu + 1
bk:
	cv = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < cv {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = cv + 1
bl:
	cw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cw {
		goto af
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cx
	if cx != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
af:
	L = aT
	S = aS
	cy = b + 72
	cz = 2
	goto bf
bg:
	cE = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cE {
		goto ag
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cF
	if cF != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ag:
	aj = c
	goto q
aQ:
	cH = cG + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = cH
	au = aj
	a1 = cH
	av = f
	goto av
aP:
	cI = ah + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cI
	cJ = 157
	if cI != 0 {
		d = c
		e = cJ
		goto a
	}
	aY = c
	aZ = n
	a0 = cJ
	goto o
aN:
	cM = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cM {
		goto ah
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cN
	if cN != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ah:
	fb = *(*int32)(unsafe.Add(a, uint32(l)+4))
	fc = m.G12
	if fb == fc {
		goto bm
	}
	cS = b + 76
	U = l
	aW = 0
	cT = -2147483647
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = T
	V = Fn10026(m, U, cS, cT)
	a = m.M
	Fn10003(m, aW)
	a = m.M
	cU = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cU {
		goto ai
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cV
	if cV != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ai:
	cW = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cW {
		goto aj
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cX
	if cX != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aj:
	cY = 156
	if V == 0 {
		d = c
		e = cY
		goto a
	}
	cZ = 0
	Fn10062(m, V, cZ, cZ)
	a = m.M
	c0 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < c0 {
		d = c
		e = cY
		goto a
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = c1
	c2 = 156
	if c1 == 0 {
		aY = c
		aZ = V
		a0 = c2
		goto o
	}
	d = c
	e = c2
	goto a
bm:
	aU = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < cO {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = cO + 1
bo:
	cP = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < cP {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = cP + 1
bp:
	cQ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cQ {
		goto ak
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cR
	if cR != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ak:
	cS = b + 72
	U = aU
	aW = aV
	cT = 2
	goto bn
}
func Fn11155(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dZ, b, bx, d0, ai, by, aV, bz, aW, bA, aX, d1, d2, aY, bB, aZ int32
	var bC, aj, d3, d4, d5, a0, d6, d7, bD, a1, a2, bE, d8, bF, bG, a3 int32
	var N, O, d9, ea, eb, ec, bH, ed, bI, ee, P, ef, bJ, eg, eh, g int32
	var bK, ei, a4, bL, bM, bN, bO, ej, a5, ek, T, bP, bQ, el, em, en int32
	var bR, r, eo, bS, ep, bT, eq, er, s, ak, bU, bV, es, et, eu, bW int32
	var bX, bY, bZ, a6, b0, ev, b1, b2, d, b3, c, b4, b5, ew, ex, b6 int32
	var b7, b8, al, ey, b9, U, a7, e, am, a8, ca, j, i, n, ez, eA int32
	var cb, eB, a9, cc, ba, cd, ce, bb, bc, cf, cg, eC, eD, eE, bd, ch int32
	var ci, cj, h, V, ck, cl, cm, eF, be, eG, W, cn, co, eH, eI, eJ int32
	var cp, t, eK, eL, bf, bg, cq, cr, cs, ct, X, cu, Q, cv, o, cw int32
	var cx, cy, cz, cA, R, cB, cC, eM, eN, f, cD, bh, cE, cF, cG, cH int32
	var cI, cJ, cK, eO, eP, p, cL, cM, eQ, eR, eS, eT, cN, cO, cP, cQ int32
	var cR, eU, bi, eV, Y, cS, cT, eW, eX, eY, cU, q, eZ, cV, e0, cW int32
	var e1, e2, E, bj, e3, e4, bk, bl, cX, cY, cZ, c0, c1, S, F, c2 int32
	var e5, G, c3, k, c4, c5, c6, c7, c8, c9, da, db, e6, an, e7, ao int32
	var e8, e9, fa, fb, fc, fd, fe, ff, fg, bm, H, dc, dd, de, fh, fi int32
	var fj, ap, df, dg, dh, aq, bn, fk, fl, fm, di, dj, fn, fo, fp, l int32
	var dk, dl, dm, dn, ar, as, Z, at, au, av, aw, do, dp, dq, dr, ds int32
	var dt, du, dv, bo, bp, bq, br, bs, bt, bu, dw, bv, bw, dx, u, v int32
	var w, D, x, y, z, A, B, dy, dz, dA, dB, dC, dD, dE, dF, aa int32
	var ab, ac, ad, ae, ax, ay, az, dG, aA, aB, aC, aD, aE, dH, aF, aG int32
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, dI, dJ, I, C, J, K, L int32
	var dK, dL, dM, dN, dO, dP, aQ, dQ, dR, aR, dS, dT, af, aS, fq, fr int32
	var fs, aT, dU, dV, aU, dW, dX, dY, ag, ah int32
	var ft int64
	_, _ = d5, fs
	dZ = m.G0
	b = dZ - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	bx = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d0
	ft = *(*int64)(unsafe.Add(a, uint32(bx)+uint32(_consts[375])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ft
	if l3 == 0 {
		goto E
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ai < 0 {
		goto d
	}
	if ai == 0 {
		goto E
	}
	by = l1 + l2<<2
	switch l2 {
	case 0:
		goto ak
	case 1:
		goto F
	case 2:
		goto al
	default:
	}
am:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aj + 25036
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aj + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aj + 27538
	d3 = m.G15
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = m.Env.PyErr_Format(m, d4, aj+124398, b)
	a = m.M
e:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aU == 0 {
		goto l
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < dW {
		goto l
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = dX
	if dX != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
l:
	dY = m.G1
	Fn11015(m, dY+24993, 213, dY+2158)
	a = m.M
	ag = b
	ah = 0
f:
	m.G0 = ag + 96
	return ah
d:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aT == 0 {
		goto e
	}
	dU = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dU {
		goto e
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = dV
	if dV != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aS = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aS + 25036
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aS + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aS + 27538
	fq = m.G15
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	fs = m.Env.PyErr_Format(m, fr, aS+124398, b+32)
	a = m.M
	goto d
an:
	af = N + 2
	goto b
ao:
	af = N + 3
	goto b
g:
	ed = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[376])))
	ee = *(*int32)(unsafe.Add(a, uint32(b)+60))
	P = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ef = *(*int32)(unsafe.Add(a, uint32(P)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(ef)+72))
	if bJ == 0 {
		goto ap
	}
	eg = m.T0[bJ].(func(*base.Module, int32, int32) int32)(m, P, bI)
	a = m.M
	g = eg
aq:
	if g != 0 {
		goto ar
	}
	bK = 0
	ax = bK
	ay = 214
	az = bK
m:
	dG = 0
	aA = dG
	aB = dG
	aC = ax
	aD = ay
	aE = az
n:
	dH = m.G1
	Fn11015(m, dH+24993, aD, dH+2158)
	a = m.M
	aF = aA
	aG = aB
	aH = aC
	aI = 0
	aJ = aE
G:
	if aH == 0 {
		I = aF
		C = b
		J = aG
		K = aI
		L = aJ
		goto o
	}
	aK = aF
	aL = b
	aM = aG
	aN = aH
	aO = aI
	aP = aJ
as:
	dI = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dI {
		I = aK
		C = aL
		J = aM
		K = aO
		L = aP
		goto o
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dJ
	if dJ != 0 {
		I = aK
		C = aL
		J = aM
		K = aO
		L = aP
		goto o
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	I = aK
	C = aL
	J = aM
	K = aO
	L = aP
o:
	if L == 0 {
		goto p
	}
	dK = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dK {
		goto p
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dL
	if dL != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
p:
	if I == 0 {
		goto q
	}
	dM = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dM {
		goto q
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dN
	if dN != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
q:
	if J == 0 {
		goto r
	}
	dO = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dO {
		goto r
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dP
	if dP != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
r:
	aQ = *(*int32)(unsafe.Add(a, uint32(C)+56))
	if aQ == 0 {
		goto s
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dQ {
		goto s
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dR
	if dR != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
s:
	aR = *(*int32)(unsafe.Add(a, uint32(C)+60))
	if aR == 0 {
		ag = C
		ah = K
		goto f
	}
	dS = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dS {
		ag = C
		ah = K
		goto f
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = dT
	if dT != 0 {
		ag = C
		ah = K
		goto f
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	ag = C
	ah = K
	goto f
H:
	bD = (2 - l2) & 3
	if bD == 0 {
		a3 = l2
		goto at
	}
	a1 = l2
	a2 = b + 56 + l2<<2
	bE = bD
au:
	d8 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if d8 == 0 {
		af = a1
		goto b
	}
	bF = a1 + 1
	bG = bE + -1
	if bG != 0 {
		a1 = bF
		a2 = a2 + 4
		bE = bG
		goto au
	}
	a3 = bF
at:
	if uint32(l2+1) < 3 {
		goto g
	}
	N = a3
	O = b + 56 + a3<<2
av:
	d9 = *(*int32)(unsafe.Add(a, uint32(O)))
	if d9 == 0 {
		af = N
		goto b
	}
	ea = *(*int32)(unsafe.Add(a, uint32(O+4)))
	if ea != 0 {
		goto aw
	}
	af = N + 1
	goto b
ak:
	a0 = 0
	d6 = m.G1
	d7 = Fn11120(m, l3, by, b+64, a0, b+56, l2, ai, d6+25036, a0)
	a = m.M
	if d7 < a0 {
		goto d
	}
	goto H
E:
	if l2 != 2 {
		goto am
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l1)))
	bB = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bB {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bB + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bC {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bC + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aZ
	goto g
F:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)))
	bA = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bA {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bA + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aW
	aX = 0
	d1 = m.G1
	d2 = Fn11120(m, l3, by, b+64, aX, b+56, l2, ai, d1+25036, aX)
	a = m.M
	if d2 < aX {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto H
al:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bz {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bz + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aV
	goto F
aw:
	eb = *(*int32)(unsafe.Add(a, uint32(O+8)))
	if eb == 0 {
		goto an
	}
	ec = *(*int32)(unsafe.Add(a, uint32(O+12)))
	if ec == 0 {
		goto ao
	}
	bH = N + 4
	if bH != 2 {
		N = bH
		O = O + 16
		goto av
	}
	goto g
ap:
	eh = m.Env.PyObject_GetAttr(m, P, bI)
	a = m.M
	g = eh
	goto aq
ar:
	ei = m.G5
	if g != ei {
		goto aB
	}
	a4 = 0
	bL = m.G5
	bM = m.Env.PyDict_New(m)
	a = m.M
	if bM == a4 {
		goto aC
	}
	bN = 0
	aK = bN
	aL = b
	aM = bN
	aN = bL
	aO = bM
	aP = a4
	goto as
aB:
	bO = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[377])))
	a5 = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[378])))
	ek = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, ej, a5, ek)
	a = m.M
	if T == 0 {
		goto aD
	}
	bP = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bP {
		r = T
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bP + 1
	r = T
I:
	eo = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[379])))
	ep = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(ep)+72))
	if bT == 0 {
		goto aE
	}
	eq = m.T0[bT].(func(*base.Module, int32, int32) int32)(m, r, bS)
	a = m.M
	s = eq
aF:
	if s != 0 {
		goto aG
	}
	ak = 0
	ar = ak
	as = ak
	Z = r
	at = ak
	au = g
	av = 218
	aw = ak
J:
	do = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < do {
		goto K
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dp
	if dp != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
K:
	if at == 0 {
		aa = ar
		ab = as
		ac = au
		ad = av
		ae = aw
		goto h
	}
	dq = ar
	dr = as
	ds = at
	dt = au
	du = av
	dv = aw
aH:
	bo = dq
	bp = dr
	bq = ds
	br = dt
	bs = du
	bt = dv
	bu = 0
L:
	dw = 0
	u = bo
	v = bp
	w = dw
	D = bq
	x = br
	y = bs
	z = bt
	A = bu
	B = dw
c:
	dy = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dy {
		goto M
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dz
	if dz != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
M:
	if w == 0 {
		goto t
	}
	dA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dA {
		goto t
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dB
	if dB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
t:
	if A == 0 {
		goto u
	}
	dC = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dC {
		goto u
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dD
	if dD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
u:
	if B == 0 {
		aa = u
		ab = v
		ac = x
		ad = y
		ae = z
		goto h
	}
	dE = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dE {
		aa = u
		ab = v
		ac = x
		ad = y
		ae = z
		goto h
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dF
	if dF != 0 {
		aa = u
		ab = v
		ac = x
		ad = y
		ae = z
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	aa = u
	ab = v
	ac = x
	ad = y
	ae = z
h:
	aA = ab
	aB = aa
	aC = ac
	aD = ad
	aE = ae
	goto n
aC:
	ax = bL
	ay = 216
	az = a4
	goto m
N:
	ax = g
	ay = 218
	az = 0
	goto m
aD:
	bQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bQ == 0 {
		goto aI
	}
	el = m.G22
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = m.Env.PyErr_GivenExceptionMatches(m, bQ, em)
	a = m.M
	if en == 0 {
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aI:
	bR = Fn11018(m, a5)
	a = m.M
	if bR == 0 {
		goto N
	}
	r = bR
	goto I
aE:
	er = m.Env.PyObject_GetAttr(m, r, bS)
	a = m.M
	s = er
	goto aF
v:
	dx = 0
	u = i
	v = h
	w = dx
	D = e
	x = d
	y = bv
	z = c
	A = bw
	B = dx
	goto c
O:
	bv = 223
	bw = 0
	goto v
P:
	bo = f
	bp = h
	bq = e
	br = d
	bs = 226
	bt = c
	bu = R
	goto L
aG:
	bU = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bU {
		goto Q
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bV
	if bV != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Q:
	es = *(*int32)(unsafe.Add(a, uint32(g)+4))
	et = int32(*(*uint8)(unsafe.Add(a, uint32(es)+87)))
	if et&16 != 0 {
		goto aJ
	}
	eu = m.Env.PyObject_IsInstance(m, g, s)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bW {
		goto R
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bX
	if bX != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
R:
	if eu != 0 {
		goto i
	}
	d = g
aK:
	b3 = 0
	c = m.Env.PyDict_New(m)
	a = m.M
	if c != 0 {
		goto aL
	}
	b4 = 0
	aA = b3
	aB = b4
	aC = d
	aD = 221
	aE = b4
	goto n
i:
	a6 = m.Env.PyList_New(m, int32(1))
	a = m.M
	if a6 != 0 {
		goto aM
	}
	ax = g
	ay = 219
	az = 0
	goto m
aJ:
	bY = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bY {
		goto i
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bZ
	if bZ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto i
aM:
	b0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b0 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = b0 + 1
aN:
	ev = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	*(*int32)(unsafe.Add(a, uint32(ev))) = g
	b1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b1 {
		goto S
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b2
	if b2 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
S:
	d = a6
	goto aK
aL:
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ew = m.G14
	if b5 == ew {
		goto aO
	}
	ex = m.G13
	if b5 != ex {
		goto aP
	}
aO:
	b6 = 0
	b7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b7 {
		a7 = b6
		e = d
		am = b6
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b7 + 1
	b8 = 0
	a7 = b8
	e = d
	am = b8
T:
	a8 = b + 68
	ca = 0
	j = ca
	i = ca
	n = a7
j:
	if am != 0 {
		goto aQ
	}
	ez = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eA = m.G14
	cb = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ez != eA {
		goto aR
	}
	if cb <= n {
		goto k
	}
	eB = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(eB+n<<2)))
	cc = *(*int32)(unsafe.Add(a, uint32(a9)))
	if cc < 1073741824 {
		ce = cc
		bb = a9
		goto U
	}
	bc = a9
V:
	h = bc
	V = n + 1
aS:
	if j == 0 {
		goto w
	}
	ck = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ck {
		goto w
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cl
	if cl != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	cm = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[377])))
	be = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[380])))
	eG = *(*int32)(unsafe.Add(a, uint32(be)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, eF, be, eG)
	a = m.M
	if W == 0 {
		goto aT
	}
	cn = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cn {
		t = W
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = cn + 1
	t = W
W:
	eK = *(*int32)(unsafe.Add(a, uint32(t)+4))
	eL = m.G12
	if eK == eL {
		goto aU
	}
	X = t
	cu = -2147483647
	Q = 0
	cv = a8
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	o = Fn11003(m, X, cv, cu)
	a = m.M
	if Q == 0 {
		goto x
	}
	cw = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cw {
		goto x
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cx
	if cx != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
x:
	cy = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cy {
		goto X
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cz
	if cz != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
X:
	cA = 223
	R = 0
	if o == R {
		bv = cA
		bw = R
		goto v
	}
	cB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cB {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = cB + 1
aW:
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cC
	eM = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[381])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	f = m.Env.PyObject_VectorcallMethod(m, eN, b+64, int32(-2147483647), cC)
	a = m.M
	cD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cD {
		goto y
	}
	bh = cD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bh
	if bh != 0 {
		cF = bh
		goto aX
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	cE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cE {
		goto y
	}
	cF = cE
aX:
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cG
	if cG != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
y:
	if f == 0 {
		bv = cA
		bw = R
		goto v
	}
	if i == 0 {
		goto z
	}
	cH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cH {
		goto z
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cI
	if cI != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	cJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cJ {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cJ + 1
aY:
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cK
	eO = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	p = m.Env.PyObject_VectorcallMethod(m, eP, b+64, int32(-2147483647), cK)
	a = m.M
	cL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cL {
		goto Y
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cM
	if cM != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Y:
	if p != 0 {
		goto aZ
	}
	bo = f
	bp = h
	bq = e
	br = d
	bs = 224
	bt = c
	bu = R
	goto L
aP:
	al = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if al == 0 {
		aA = b3
		aB = 0
		aC = d
		aD = 222
		aE = c
		goto n
	}
	ey = *(*int32)(unsafe.Add(a, uint32(al)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(ey)+112))
	if b9 != 0 {
		a7 = -1
		e = al
		am = b9
		goto T
	}
	U = 0
	u = U
	v = U
	w = U
	D = al
	x = d
	y = 222
	z = c
	A = U
	B = U
	goto c
a0:
	ar = f
	as = h
	Z = k
	at = e
	au = d
	av = 225
	aw = c
	goto J
k:
	ch = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ch {
		goto Z
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ci
	if ci != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Z:
	cj = *(*int32)(unsafe.Add(a, uint32(c)))
	if cj <= 1073741823 {
		goto a1
	}
	aF = j
	aG = i
	aH = d
	aI = c
	aJ = c
	goto G
aQ:
	cf = m.T0[am].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if cf != 0 {
		h = cf
		V = n
		goto aS
	}
	cg = m.Env.PyErr_Occurred(m)
	a = m.M
	if cg == 0 {
		goto k
	}
	eC = m.G25
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = Fn11039(m, cg, eD)
	a = m.M
	if eE != 0 {
		goto a2
	}
	bd = 0
	u = i
	v = j
	w = bd
	D = e
	x = d
	y = 222
	z = c
	A = bd
	B = bd
	goto c
U:
	*(*int32)(unsafe.Add(a, uint32(bb))) = ce + 1
	bc = bb
	goto V
aR:
	if cb <= n {
		goto k
	}
	ba = *(*int32)(unsafe.Add(a, uint32(e+16+n<<2)))
	cd = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < cd {
		bc = ba
		goto V
	}
	ce = cd
	bb = ba
	goto U
a2:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
a1:
	*(*int32)(unsafe.Add(a, uint32(c))) = cj + 1
	aF = j
	aG = i
	aH = d
	aI = c
	aJ = c
	goto G
aT:
	co = m.Env.PyErr_Occurred(m)
	a = m.M
	if co == 0 {
		goto a3
	}
	eH = m.G22
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = m.Env.PyErr_GivenExceptionMatches(m, co, eI)
	a = m.M
	if eJ == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a3:
	cp = Fn11018(m, be)
	a = m.M
	if cp == 0 {
		goto O
	}
	t = cp
	goto W
aU:
	bf = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < cq {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = cq + 1
a4:
	cr = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < cr {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = cr + 1
a5:
	cs = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cs {
		goto aa
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ct
	if ct != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aa:
	X = bf
	cu = 2
	Q = bg
	cv = b + 64
	goto aV
aZ:
	eQ = m.G18
	if p == eQ {
		goto ab
	}
	eR = m.G17
	if p == eR {
		goto ab
	}
	eS = m.G5
	if p != eS {
		goto a6
	}
ab:
	eT = m.G18
	cO = base.B2i32(p == eT)
a7:
	cP = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cP {
		goto ac
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cQ
	if cQ != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ac:
	if cO == 0 {
		j = h
		i = f
		n = V
		goto j
	}
	cR = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[377])))
	bi = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[383])))
	eV = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, eU, bi, eV)
	a = m.M
	if Y == 0 {
		goto a8
	}
	cS = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cS {
		q = Y
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cS + 1
	q = Y
ad:
	eZ = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[384])))
	e0 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(e0)+72))
	if cW == 0 {
		goto a9
	}
	e1 = m.T0[cW].(func(*base.Module, int32, int32) int32)(m, P, cV)
	a = m.M
	E = e1
ba:
	bj = 226
	if E != 0 {
		goto bb
	}
	u = f
	v = h
	w = q
	D = e
	x = d
	y = bj
	z = c
	A = R
	B = 0
	goto c
a6:
	cN = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if 0 <= cN {
		cO = cN
		goto a7
	}
	ar = f
	as = h
	Z = p
	at = e
	au = d
	av = 224
	aw = c
	goto J
a8:
	cT = m.Env.PyErr_Occurred(m)
	a = m.M
	if cT == 0 {
		goto bc
	}
	eW = m.G22
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = m.Env.PyErr_GivenExceptionMatches(m, cT, eX)
	a = m.M
	if eY == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bc:
	cU = Fn11018(m, bi)
	a = m.M
	if cU == 0 {
		goto P
	}
	q = cU
	goto ad
a9:
	e2 = m.Env.PyObject_GetAttr(m, P, cV)
	a = m.M
	E = e2
	goto ba
bb:
	e3 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	e4 = m.G12
	if e3 == e4 {
		goto bd
	}
	c1 = -2147483647
	S = q
	F = 0
	c2 = b + 64 | 4
be:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ee
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	e5 = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[385])))
	if G == 0 {
		u = f
		v = h
		w = S
		D = e
		x = d
		y = bj
		z = c
		A = F
		B = E
		goto c
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < c3 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = c3 + 1
bf:
	k = m.Env.PyObject_Vectorcall(m, S, c2, c1, G)
	a = m.M
	if F == 0 {
		goto A
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < c4 {
		goto A
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = c5
	if c5 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
A:
	c6 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < c6 {
		goto ae
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = c7
	if c7 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ae:
	c8 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < c8 {
		goto af
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = c9
	if c9 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
af:
	da = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < da {
		goto ag
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = db
	if db != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ag:
	if k == 0 {
		dq = f
		dr = h
		ds = e
		dt = d
		du = bj
		dv = c
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = k
	e6 = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[386])))
	if an == 0 {
		goto bg
	}
	e7 = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[387])))
	switch ao + -128 {
	case 0:
		goto bh
	case 1:
		bm = ao
		goto B
	case 2:
		goto bi
	default:
	}
	if ao != 8 {
		bm = ao
		goto B
	}
	e8 = m.T0[an].(func(*base.Module, int32, int32) int32)(m, c, k)
	a = m.M
	l = e8
a:
	if l == 0 {
		goto C
	}
	dk = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dk {
		goto ah
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dl
	if dl != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ah:
	dm = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dm {
		j = h
		i = f
		n = V
		goto j
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dn
	if dn != 0 {
		j = h
		i = f
		n = V
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	j = h
	i = f
	n = V
	goto j
bd:
	bk = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cX = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < cX {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = cX + 1
bj:
	cY = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < cY {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = cY + 1
bk:
	cZ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cZ {
		goto ai
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c0
	if c0 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ai:
	c1 = 2
	S = bk
	F = bl
	c2 = b + 64
	goto be
C:
	goto a0
bh:
	fp = m.T0[an].(func(*base.Module, int32, int32, int32) int32)(m, c, b+92, 1)
	a = m.M
	l = fp
	goto a
D:
	dh = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[388])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bn = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	fk = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[389])))
	if bn != fk {
		goto bl
	}
	di = 24
bm:
	dj = *(*int32)(unsafe.Add(a, uint32(aq+di)))
	if dj == 0 {
		goto aj
	}
	fn = m.T0[dj].(func(*base.Module, int32, int32, int32, int32) int32)(m, aq, a8, -2147483646, 0)
	a = m.M
	l = fn
	goto a
B:
	if bm&1 == 0 {
		goto D
	}
	H = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if H == 0 {
		goto C
	}
	dc = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dc {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = dc + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = k
	dd = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[386])))
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(dd)+uint32(_consts[387]))))
	if fh&2 == 0 {
		goto bo
	}
	fi = m.T0[de].(func(*base.Module, int32, int32, int32) int32)(m, c, H, 0)
	a = m.M
	ap = fi
bp:
	df = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < df {
		l = ap
		goto a
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dg
	if dg != 0 {
		l = ap
		goto a
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	l = ap
	goto a
bg:
	fa = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[388])))
	if fb != 0 {
		goto D
	}
	fc = Fn11156(m)
	a = m.M
	if fc < 0 {
		goto C
	}
	fd = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[386])))
	if fe == 0 {
		goto D
	}
	ff = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[387])))
	bm = fg
	goto B
bi:
	e9 = m.T0[an].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, b+92, 1, 0)
	a = m.M
	l = e9
	goto a
bo:
	fj = m.T0[de].(func(*base.Module, int32, int32) int32)(m, c, H)
	a = m.M
	ap = fj
	goto bp
aj:
	fo = m.Env.PyObject_VectorcallDict(m, aq, a8, int32(-2147483646), int32(0))
	a = m.M
	l = fo
	goto a
bl:
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+85)))
	if fl&8 == 0 {
		goto aj
	}
	fm = *(*int32)(unsafe.Add(a, uint32(bn)+28))
	di = fm
	goto bm
}
func Fn11687(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aO, dl, c, dm, aq, ar, aP, as, dn, do, B, ac, dp, dq, dr, ad int32
	var aQ, b, ds, aR, dt, aS, du, ae, dv, dw, dx, aT, aU, dy, E, aV int32
	var aW, dz, dA, aX, dB, aY, dC, dD, C, aZ, dE, at, dF, N, a0, a1 int32
	var dG, dH, dI, a2, F, a3, a4, a5, a6, dJ, dK, r, dL, a7, dM, a8 int32
	var dN, dO, h, a9, ba, bb, dP, bc, dQ, bd, dR, dS, s, be, dT, bf int32
	var bg, af, dU, dV, dW, bh, t, bi, bj, bk, dX, dY, dZ, bl, O, bm int32
	var bn, d0, d1, au, av, bo, bp, bq, br, aw, P, bs, bt, Q, bu, bv int32
	var bw, bx, by, ax, ay, bz, bA, bB, az, bC, bD, bE, bF, bG, d2, d3 int32
	var d, bH, bI, d4, d5, bJ, d6, bK, d7, d8, k, bL, bM, d9, aA, ea int32
	var R, bN, bO, eb, ec, ed, bP, G, bQ, bR, bS, bT, ee, bU, ef, bV int32
	var eg, eh, u, ei, bW, ej, bX, ek, el, bY, bZ, b0, b1, em, b2, en int32
	var b3, eo, ep, v, eq, b4, er, b5, es, et, b6, b7, b8, b9, eu, ca int32
	var ev, cb, ew, ex, w, ey, cc, ez, cd, eA, eB, ce, cf, cg, ch, eC int32
	var ci, eD, cj, eE, eF, D, ck, eG, aB, eH, S, cl, cm, eI, eJ, eK int32
	var cn, H, co, cp, cq, cr, eL, eM, x, eN, cs, eO, ct, eP, eQ, i int32
	var cu, cv, eR, cw, eS, cx, eT, eU, g, aC, cy, aD, eV, cz, cA, eW int32
	var eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, ag, e7, ah, aE, cB, j int32
	var cC, e8, e9, fa, cD, T, cE, cF, fb, fc, aF, aG, cG, cH, cI, cJ int32
	var aH, U, cK, cL, V, cM, cN, cO, cP, cQ, aI, cR, cS, cT, fd, cU int32
	var fe, cV, ff, fg, I, cW, cX, fh, fi, fj, cY, fk, cZ, fl, fm, fn int32
	var fo, c0, fp, c1, c2, c3, c4, c5, c6, aJ, W, J, X, Y, Z, c7 int32
	var c8, aK, aL, aM, aN, ai, aj, ak, al, aa, c9, da, l, n, o, p int32
	var db, dc, y, z, A, dd, de, am, an, ao, e, f, df, K, L, dg int32
	var dh, q, ap, di, dj, dk, ab int32
	var fq int64
	_, _ = dr, dx
	aO = 0
	dl = m.G0
	c = dl - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aO
	dm = m.G1
	fq = *(*int64)(unsafe.Add(a, uint32(dm)+uint32(_consts[390])))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = fq
	if l3 == aO {
		goto n
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aq < 0 {
		goto c
	}
	if aq == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto Z
	default:
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae + 61783
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ae + 4654
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ae + 124857
	dv = m.G15
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = m.Env.PyErr_Format(m, dw, ae+124398, c)
	a = m.M
c:
	dk = m.G1
	Fn11507(m, dk+61753, 557, dk+2541)
	a = m.M
	ab = 0
g:
	m.G0 = c + 80
	return ab
p:
	if E != 0 {
		goto ab
	}
	e = 0
	f = 561
a:
	df = m.G1
	Fn11507(m, df+61753, f, df+2541)
	a = m.M
	K = 0
	L = e
q:
	if L == 0 {
		q = K
		goto d
	}
	dg = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dg {
		q = K
		goto d
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dh
	if dh != 0 {
		q = K
		goto d
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	q = K
d:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if ap == 0 {
		ab = q
		goto g
	}
	di = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < di {
		ab = q
		goto g
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dj
	if dj != 0 {
		ab = q
		goto g
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	ab = q
	goto g
ac:
	dy = m.Env.PyObject_GetAttr(m, b, aR)
	a = m.M
	E = dy
	goto p
ad:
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
j:
	ds = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[391])))
	dt = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(dt)+72))
	if aS == 0 {
		goto ac
	}
	du = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, b, aR)
	a = m.M
	E = du
	goto p
n:
	if l2 != 1 {
		goto aa
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	aQ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aQ {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aQ + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ad
	b = ad
	goto j
o:
	as = 0
	dn = m.G1
	do = Fn11625(m, l3, l1+l2<<2, c+64, as, c+52, l2, aq, dn+61783, as)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if do < as {
		goto ad
	}
	if l2 != 0 {
		b = B
		goto j
	}
	if B != 0 {
		b = B
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ac + 61783
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ac + 4654
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ac + 124857
	dp = m.G15
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = m.Env.PyErr_Format(m, dq, ac+124398, c+32)
	a = m.M
	goto c
Z:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aP {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aP + 1
af:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ar
	goto o
ab:
	aV = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aV {
		goto r
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aW
	if aW != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
r:
	dz = m.G5
	if E == dz {
		goto ag
	}
	dA = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[393])))
	dB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(dB)+72))
	if aY == 0 {
		goto ah
	}
	dC = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, b, aX)
	a = m.M
	C = dC
ai:
	if C != 0 {
		goto aj
	}
	e = 0
	f = 562
	goto a
h:
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	e = am
	f = ao
	goto a
e:
	if z == 0 {
		e = y
		f = A
		goto a
	}
	dd = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dd {
		e = y
		f = A
		goto a
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = de
	if de != 0 {
		e = y
		f = A
		goto a
	}
	am = y
	an = z
	ao = A
	goto h
b:
	db = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < db {
		y = l
		z = o
		A = p
		goto e
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dc
	if dc != 0 {
		y = l
		z = o
		A = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	y = l
	z = o
	A = p
	goto e
k:
	c9 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < c9 {
		goto s
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = da
	if da != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
s:
	if aj == 0 {
		y = ai
		z = ak
		A = al
		goto e
	}
	l = ai
	n = aj
	o = ak
	p = al
	goto b
l:
	ai = aK
	aj = 0
	ak = aL
	al = aM
	aa = aN
	goto k
i:
	c7 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < c7 {
		goto t
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = c8
	if c8 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
t:
	if Z == 0 {
		y = W
		z = X
		A = Y
		goto e
	}
	aK = W
	aL = X
	aM = Y
	aN = Z
	goto l
u:
	aJ = 0
	W = aJ
	J = C
	X = aJ
	Y = 562
	Z = aJ
	goto i
ag:
	bF = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bF {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bF + 1
ak:
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = bG
	d2 = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[392])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = b
	d = m.Env.PyObject_VectorcallMethod(m, d3, c+64, int32(-2147483647), bG)
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bH {
		goto v
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bI
	if bI != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
v:
	if d != 0 {
		goto al
	}
	e = 0
	f = 568
	goto a
ah:
	dD = m.Env.PyObject_GetAttr(m, b, aX)
	a = m.M
	C = dD
	goto ai
aj:
	aZ = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[394])))
	at = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[395])))
	dF = *(*int32)(unsafe.Add(a, uint32(at)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, dE, at, dF)
	a = m.M
	if N == 0 {
		goto am
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a0 {
		F = N
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = a0 + 1
	F = N
w:
	a3 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a3 {
		goto x
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a4
	if a4 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
x:
	a5 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a5 {
		goto y
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a6
	if a6 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
y:
	if C != F {
		goto an
	}
	dJ = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[397])))
	r = Fn11493(m, dK)
	a = m.M
	if r != 0 {
		goto ao
	}
	e = 0
	f = 563
	goto a
am:
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 == 0 {
		goto ap
	}
	dG = m.G22
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = m.Env.PyErr_GivenExceptionMatches(m, a1, dH)
	a = m.M
	if dI == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ap:
	a2 = Fn11510(m, at)
	a = m.M
	if a2 == 0 {
		goto u
	}
	F = a2
	goto w
an:
	bC = m.G5
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < bD {
		q = bC
		goto d
	}
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(bE))) = bD + 1
	q = bE
	goto d
ao:
	dL = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[398])))
	dM = *(*int32)(unsafe.Add(a, uint32(r)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(dM)+72))
	if a8 == 0 {
		goto aq
	}
	dN = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, r, a7)
	a = m.M
	h = dN
ar:
	if h != 0 {
		goto as
	}
	a9 = 0
	aK = a9
	aL = a9
	aM = 563
	aN = r
	goto l
aq:
	dO = m.Env.PyObject_GetAttr(m, r, a7)
	a = m.M
	h = dO
	goto ar
as:
	ba = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ba {
		goto z
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bb
	if bb != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
z:
	dP = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[399])))
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(dQ)+72))
	if bd == 0 {
		goto at
	}
	dR = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, b, bc)
	a = m.M
	s = dR
au:
	if s != 0 {
		goto av
	}
	be = 0
	l = be
	n = h
	o = be
	p = 564
	goto b
at:
	dS = m.Env.PyObject_GetAttr(m, b, bc)
	a = m.M
	s = dS
	goto au
av:
	dT = m.G1
	bf = 564
	bg = 0
	af = m.Env.PyObject_Repr(m, s)
	a = m.M
	if af == 0 {
		ai = bg
		aj = h
		ak = 0
		al = bf
		aa = s
		goto k
	}
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[400])))
	dV = *(*int32)(unsafe.Add(a, uint32(af)+4))
	dW = m.G27
	if dV == dW {
		t = af
		goto A
	}
	bh = Fn11672(m, af, dU)
	a = m.M
	if bh != 0 {
		t = bh
		goto A
	}
	ai = bg
	aj = h
	ak = 0
	al = bf
	aa = s
	goto k
A:
	bi = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bi {
		goto B
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bj
	if bj != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
B:
	bk = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[401])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[402])))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = dY
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = t
	dZ = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(t)+16))
	O = Fn11688(m, c+64, 3, dZ+63, bl<<25>>31+int32(uint32(bl)>>2)&7)
	a = m.M
	if O == 0 {
		l = 0
		n = h
		o = t
		p = 564
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bm {
		goto C
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bn
	if bn != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
C:
	d0 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d1 = m.G12
	if d0 == d1 {
		goto aw
	}
	aw = 0
	P = h
	bs = c + 60
	bt = -2147483647
ax:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aw
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = O
	Q = Fn11494(m, P, bs, bt, 0)
	a = m.M
	Fn11476(m, aw)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bu {
		goto D
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bv
	if bv != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
D:
	bw = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bw {
		goto E
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bx
	if bx != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
E:
	by = 563
	ax = 0
	if Q == ax {
		e = ax
		f = by
		goto a
	}
	ay = 0
	Fn11542(m, Q, ay, ay, ay)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bz {
		e = ax
		f = by
		goto a
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bA
	bB = 563
	az = 0
	if bA == az {
		am = az
		an = Q
		ao = bB
		goto h
	}
	e = az
	f = bB
	goto a
aw:
	au = *(*int32)(unsafe.Add(a, uint32(h)+8))
	av = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bo {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bo + 1
ay:
	bp = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bp {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bp + 1
az:
	bq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bq {
		goto F
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = br
	if br != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	aw = av
	P = au
	bs = c + 56
	bt = 2
	goto ax
al:
	d4 = m.G5
	if d == d4 {
		goto f
	}
	d5 = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[393])))
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(d6)+72))
	if bK == 0 {
		goto aA
	}
	d7 = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, b, bJ)
	a = m.M
	k = d7
aB:
	bL = 570
	if k == 0 {
		e = d
		f = bL
		goto a
	}
	bM = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[394])))
	aA = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[395])))
	ea = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, d9, aA, ea)
	a = m.M
	if R == 0 {
		goto aC
	}
	bN = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bN {
		G = R
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bN + 1
	G = R
G:
	bQ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bQ {
		goto H
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bR
	if bR != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
H:
	bS = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bS {
		goto I
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bT
	if bT != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
I:
	if k != G {
		goto f
	}
	ee = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[403])))
	ef = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(ef)+72))
	if bV == 0 {
		goto aD
	}
	eg = m.T0[bV].(func(*base.Module, int32, int32) int32)(m, d, bU)
	a = m.M
	u = eg
aE:
	if u != 0 {
		goto aF
	}
	e = d
	f = 571
	goto a
J:
	l = d
	n = D
	o = 0
	p = 575
	goto b
K:
	c4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c4 {
		e = d
		f = bL
		goto a
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c5
	c6 = 570
	if c5 != 0 {
		e = d
		f = c6
		goto a
	}
	am = d
	an = k
	ao = c6
	goto h
f:
	eC = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[393])))
	eD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(eD)+72))
	if cj == 0 {
		goto aG
	}
	eE = m.T0[cj].(func(*base.Module, int32, int32) int32)(m, b, ci)
	a = m.M
	D = eE
aH:
	if D != 0 {
		goto aI
	}
	e = d
	f = 575
	goto a
aA:
	d8 = m.Env.PyObject_GetAttr(m, b, bJ)
	a = m.M
	k = d8
	goto aB
aC:
	bO = m.Env.PyErr_Occurred(m)
	a = m.M
	if bO == 0 {
		goto aJ
	}
	eb = m.G22
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = m.Env.PyErr_GivenExceptionMatches(m, bO, ec)
	a = m.M
	if ed == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aJ:
	bP = Fn11510(m, aA)
	a = m.M
	if bP == 0 {
		goto K
	}
	G = bP
	goto G
aD:
	eh = m.Env.PyObject_GetAttr(m, d, bU)
	a = m.M
	u = eh
	goto aE
aF:
	ei = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[393])))
	ej = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(ej)+76))
	if bX == 0 {
		goto aK
	}
	ek = m.T0[bX].(func(*base.Module, int32, int32, int32) int32)(m, b, bW, u)
	a = m.M
	bY = ek
aL:
	bZ = 0
	if bZ <= bY {
		goto aM
	}
	l = d
	n = u
	o = bZ
	p = 571
	goto b
aK:
	el = m.Env.PyObject_SetAttr(m, b, bW, u)
	a = m.M
	bY = el
	goto aL
aM:
	b0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b0 {
		goto L
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b1
	if b1 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
L:
	em = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[393])))
	en = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(en)+72))
	if b3 == 0 {
		goto aN
	}
	eo = m.T0[b3].(func(*base.Module, int32, int32) int32)(m, b, b2)
	a = m.M
	v = eo
aO:
	if v != 0 {
		goto aP
	}
	e = d
	f = 572
	goto a
aN:
	ep = m.Env.PyObject_GetAttr(m, b, b2)
	a = m.M
	v = ep
	goto aO
aP:
	eq = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[404])))
	er = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(er)+76))
	if b5 == 0 {
		goto aQ
	}
	es = m.T0[b5].(func(*base.Module, int32, int32, int32) int32)(m, b, b4, v)
	a = m.M
	b6 = es
aR:
	b7 = 0
	if b7 <= b6 {
		goto aS
	}
	l = d
	n = v
	o = b7
	p = 572
	goto b
aQ:
	et = m.Env.PyObject_SetAttr(m, b, b4, v)
	a = m.M
	b6 = et
	goto aR
aS:
	b8 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b8 {
		goto M
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b9
	if b9 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
M:
	eu = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[393])))
	ev = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(ev)+72))
	if cb == 0 {
		goto aT
	}
	ew = m.T0[cb].(func(*base.Module, int32, int32) int32)(m, b, ca)
	a = m.M
	w = ew
aU:
	if w != 0 {
		goto aV
	}
	e = d
	f = 573
	goto a
aT:
	ex = m.Env.PyObject_GetAttr(m, b, ca)
	a = m.M
	w = ex
	goto aU
aV:
	ey = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[405])))
	ez = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(ez)+76))
	if cd == 0 {
		goto aW
	}
	eA = m.T0[cd].(func(*base.Module, int32, int32, int32) int32)(m, b, cc, w)
	a = m.M
	ce = eA
aX:
	cf = 0
	if cf <= ce {
		goto aY
	}
	l = d
	n = w
	o = cf
	p = 573
	goto b
aW:
	eB = m.Env.PyObject_SetAttr(m, b, cc, w)
	a = m.M
	ce = eB
	goto aX
aY:
	cg = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cg {
		goto f
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ch
	if ch != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto f
aG:
	eF = m.Env.PyObject_GetAttr(m, b, ci)
	a = m.M
	D = eF
	goto aH
aI:
	ck = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[394])))
	aB = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[395])))
	eH = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, eG, aB, eH)
	a = m.M
	if S == 0 {
		goto aZ
	}
	cl = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cl {
		H = S
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = cl + 1
	H = S
N:
	co = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < co {
		goto O
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cp
	if cp != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
O:
	cq = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cq {
		goto P
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cr
	if cr != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
P:
	if D != H {
		goto a0
	}
	eL = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[397])))
	x = Fn11493(m, eM)
	a = m.M
	if x != 0 {
		goto a1
	}
	e = d
	f = 576
	goto a
aZ:
	cm = m.Env.PyErr_Occurred(m)
	a = m.M
	if cm == 0 {
		goto a2
	}
	eI = m.G22
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = m.Env.PyErr_GivenExceptionMatches(m, cm, eJ)
	a = m.M
	if eK == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a2:
	cn = Fn11510(m, aB)
	a = m.M
	if cn == 0 {
		goto J
	}
	H = cn
	goto N
a0:
	fd = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[396])))
	fe = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(fe)+72))
	if cV == 0 {
		goto a3
	}
	ff = m.T0[cV].(func(*base.Module, int32, int32) int32)(m, b, cU)
	a = m.M
	I = ff
a4:
	if I != 0 {
		goto a5
	}
	e = d
	f = 578
	goto a
a1:
	eN = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[398])))
	eO = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(eO)+72))
	if ct == 0 {
		goto a6
	}
	eP = m.T0[ct].(func(*base.Module, int32, int32) int32)(m, x, cs)
	a = m.M
	i = eP
a7:
	if i != 0 {
		goto a8
	}
	aK = d
	aL = 0
	aM = 576
	aN = x
	goto l
a6:
	eQ = m.Env.PyObject_GetAttr(m, x, cs)
	a = m.M
	i = eQ
	goto a7
a8:
	cu = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cu {
		goto Q
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cv
	if cv != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Q:
	eR = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[399])))
	eS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(eS)+72))
	if cx == 0 {
		goto a9
	}
	eT = m.T0[cx].(func(*base.Module, int32, int32) int32)(m, b, cw)
	a = m.M
	g = eT
ba:
	aC = 576
	cy = 0
	if g != 0 {
		goto bb
	}
	W = d
	J = i
	X = cy
	Y = aC
	Z = 0
	goto i
a9:
	eU = m.Env.PyObject_GetAttr(m, b, cw)
	a = m.M
	g = eU
	goto ba
bb:
	aD = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eV = m.G27
	if aD != eV {
		goto bc
	}
	cz = *(*int32)(unsafe.Add(a, uint32(g)))
	if cz <= 1073741823 {
		goto bd
	}
	j = g
m:
	cC = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[406])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[407])))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = e9
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = j
	fa = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(j)+16))
	T = Fn11688(m, c+64, 3, fa+37, cD<<25>>31+int32(uint32(cD)>>2)&7)
	a = m.M
	if T != 0 {
		goto be
	}
	W = d
	J = i
	X = j
	Y = aC
	Z = 0
	goto i
R:
	if 1073741823 < aE {
		j = ah
		goto m
	}
	cB = aE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cB
	if cB != 0 {
		j = ah
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	j = ah
	goto m
bc:
	eW = m.G26
	if aD != eW {
		goto bf
	}
	eX = m.G26
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+44))
	eZ = m.T0[eY].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	ag = eZ
S:
	if ag == 0 {
		W = d
		J = i
		X = cy
		Y = aC
		Z = g
		goto i
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(g)))
	ah = ag
	aE = e7
	goto R
bd:
	cA = cz + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = cA
	ah = g
	aE = cA
	goto R
bf:
	e0 = m.G10
	if aD == e0 {
		e1 = m.G10
		e2 = *(*int32)(unsafe.Add(a, uint32(e1)+44))
		e3 = m.T0[e2].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		ag = e3
		goto S
	}
	e4 = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[400])))
	e6 = m.Env.PyObject_Format(m, g, e5)
	a = m.M
	ag = e6
	goto S
be:
	cE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cE {
		goto T
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cF
	if cF != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
T:
	fb = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fc = m.G12
	if fb == fc {
		goto bg
	}
	aH = 0
	U = i
	cK = c + 60
	cL = -2147483647
bh:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aH
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = T
	V = Fn11494(m, U, cK, cL, 0)
	a = m.M
	Fn11476(m, aH)
	a = m.M
	cM = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cM {
		goto U
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cN
	if cN != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
U:
	cO = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cO {
		goto V
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cP
	if cP != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
V:
	cQ = 576
	if V == 0 {
		e = d
		f = cQ
		goto a
	}
	aI = 0
	Fn11542(m, V, aI, aI, aI)
	a = m.M
	cR = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cR {
		e = d
		f = cQ
		goto a
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cS
	cT = 576
	if cS == 0 {
		am = d
		an = V
		ao = cT
		goto h
	}
	e = d
	f = cT
	goto a
bg:
	aF = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cG {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = cG + 1
bi:
	cH = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cH {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = cH + 1
bj:
	cI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cI {
		goto W
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cJ
	if cJ != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
W:
	aH = aG
	U = aF
	cK = c + 56
	cL = 2
	goto bh
a3:
	fg = m.Env.PyObject_GetAttr(m, b, cU)
	a = m.M
	I = fg
	goto a4
a5:
	cW = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cW {
		goto X
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cX
	if cX != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
X:
	fh = m.G17
	if I != fh {
		goto Y
	}
	fi = m.G5
	if d != fi {
		goto Y
	}
	fj = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[408])))
	fk = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(fk)+76))
	if cZ == 0 {
		goto bk
	}
	fl = m.G18
	fm = m.T0[cZ].(func(*base.Module, int32, int32, int32) int32)(m, b, cY, fl)
	a = m.M
	c0 = fm
bl:
	fp = m.G5
	if !(0 <= c0) {
		e = fp
		f = 579
		goto a
	}
Y:
	c1 = m.G5
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < c2 {
		K = c1
		L = d
		goto q
	}
	c3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c3))) = c2 + 1
	K = c3
	L = d
	goto q
bk:
	fn = m.G18
	fo = m.Env.PyObject_SetAttr(m, b, cY, fn)
	a = m.M
	c0 = fo
	goto bl
}
