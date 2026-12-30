//go:build !arm64 && !amd64

package p86

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p85"
	"unsafe"
)

func Fn1582(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 40741
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 27635
	d7 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto ai
	}
	bX = y + 6745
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
	ea = m.Env.PyErr_Format(m, d9, y+124861, b)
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
	Fn1491(m, dD+40635, 845, dD+4270)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aw + 40741
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aw + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aw + 27635
	eO = m.G15
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = m.Env.PyErr_Format(m, eP, aw+124861, b+32)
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
	Fn1491(m, dc+40635, ap, dc+4270)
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
	B = Fn1483(m, A, b9, ca, cb)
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
	b0 = Fn1493(m, aZ)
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
	dK = Fn1538(m, bg, b+64, aJ, b+124, dJ+40741)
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
	dN = Fn1539(m, l3, b+64, b+96, l2, V, dM+40741, 1)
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
	bX = y + 7219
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
	b4 = Fn1493(m, a0)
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
		Fn1491(m, cn+40635, 856, cn+4270)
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
	Fn1491(m, c3+40635, k, c3+4270)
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
	cy = Fn1493(m, a3)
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
	cM = Fn1493(m, a4)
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
func Fn1583(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dv, b, U, dw, V, aC, a9, aD, ba, aE, bb, aF, bc, dx, dy, aG int32
	var bd, aH, aI, aJ, be, bf, aK, aL, bg, dz, bh, bi, dA, dB, aM, bj int32
	var aN, bk, dC, bl, dD, dE, bm, dF, W, bn, X, bo, dG, Y, bp, Z int32
	var bq, dH, br, dI, bs, aa, bt, dJ, bu, dK, bv, ab, bw, aO, bx, aP int32
	var dL, by, bz, aQ, p, q, dM, dN, dO, dP, bA, aR, ac, bB, bC, ad int32
	var bD, aS, aT, aU, bE, aV, bF, dQ, ae, bG, bH, dR, af, bI, bJ, dS int32
	var ag, dT, bK, dU, aW, w, r, ah, s, c, bL, aX, bM, dV, aY, dW int32
	var x, bN, y, dX, bO, bP, dY, dZ, d0, bQ, d1, d2, d3, bR, i, bS int32
	var d4, aZ, d5, z, bT, bU, d6, d7, d8, bV, f, d9, ea, a0, a1, bW int32
	var bX, bY, bZ, A, b0, b1, t, b2, B, b3, b4, b5, b6, b7, eb, ec int32
	var e, b8, b9, ca, cb, cc, cd, ce, ed, cf, ee, cg, ef, eg, d, ai int32
	var eh, ei, ej, ek, ch, ci, cj, ck, cl, cm, el, a2, em, C, cn, co int32
	var en, eo, ep, cp, g, eq, cq, er, cr, es, et, u, cs, ct, eu, ev int32
	var aj, cu, cv, cw, cx, cy, cz, cA, ew, a3, ex, D, cB, cC, ey, ez int32
	var eA, cD, cE, cF, h, eB, eC, a4, a5, cG, cH, cI, cJ, j, cK, cL int32
	var n, eD, o, cM, cN, cO, cP, cQ, cR, cS, cT, k, cU, cV, cW, a6 int32
	var E, v, F, G, H, cX, cY, ak, al, am, an, cZ, c0, I, J, K int32
	var L, N, O, c1, c2, P, ao, c3, a7, Q, R, c4, c5, l, ap, c6 int32
	var c7, aq, c8, c9, ar, da, db, as, dc, dd, at, de, df, au, dg, dh int32
	var S, av, eE, eF, eG, aw, di, dj, ax, dk, dl, ay, dm, dn, az, do int32
	var dp, aA, dq, dr, aB, ds, dt, du, T int32
	var a8, eH, eI, eJ int64
	_, _, _ = dX, d0, eG
	dv = m.G0
	b = dv - 128
	m.G0 = b
	a8 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a8
	U = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dw
	eH = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eJ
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
		goto af
	default:
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 51029
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 27635
	dX = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto ah
	}
	bO = y + 6745
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bO
	if l2 < 2 {
		goto aj
	}
	bP = 4
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bP
	dY = m.G15
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = m.Env.PyErr_Format(m, dZ, y+124861, b)
	a = m.M
e:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ax == 0 {
		goto l
	}
	dk = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dk {
		goto l
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dl
	if dl != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
l:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ay == 0 {
		goto m
	}
	dm = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dm {
		goto m
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dn
	if dn != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
m:
	az = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if az == 0 {
		goto n
	}
	do = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < do {
		goto n
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dp
	if dp != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
n:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aA == 0 {
		goto o
	}
	dq = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dq {
		goto o
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dr
	if dr != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
o:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aB == 0 {
		goto p
	}
	ds = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ds {
		goto p
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dt
	if dt != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
p:
	du = m.G1
	Fn1491(m, du+50932, 878, du+4270)
	a = m.M
	T = 0
f:
	m.G0 = b + 128
	return T
d:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aw == 0 {
		goto e
	}
	di = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < di {
		goto e
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dj
	if dj != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	av = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = av + 51029
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = av + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = av + 27635
	eE = m.G15
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = m.Env.PyErr_Format(m, eF, av+124861, b+32)
	a = m.M
	goto d
al:
	S = p + 2
	goto b
am:
	S = p + 3
	goto b
c:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ap == 0 {
		goto q
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c6 {
		goto q
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = c7
	if c7 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
q:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aq == 0 {
		goto r
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < c8 {
		goto r
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = c9
	if c9 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
r:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ar == 0 {
		goto s
	}
	da = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < da {
		goto s
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = db
	if db != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
s:
	as = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if as == 0 {
		goto t
	}
	dc = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dc {
		goto t
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dd
	if dd != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
t:
	at = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if at == 0 {
		goto u
	}
	de = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < de {
		goto u
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = df
	if df != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
u:
	au = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if au == 0 {
		T = l
		goto f
	}
	dg = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dg {
		T = l
		goto f
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dh
	if dh != 0 {
		T = l
		goto f
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	T = l
	goto f
v:
	c4 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < c4 {
		l = R
		goto c
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = c5
	if c5 != 0 {
		l = R
		goto c
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	l = R
	goto c
g:
	c3 = m.G1
	Fn1491(m, c3+50932, ao, c3+4270)
	a = m.M
	a7 = 0
	if P == a7 {
		l = a7
		goto c
	}
	Q = P
	R = a7
	goto v
w:
	c1 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < c1 {
		P = L
		ao = N
		goto g
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = c2
	if c2 != 0 {
		P = L
		ao = N
		goto g
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	P = L
	ao = N
	goto g
h:
	if K == 0 {
		P = I
		ao = J
		goto g
	}
	L = I
	N = J
	O = K
	goto w
G:
	cZ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cZ {
		I = ak
		J = am
		K = an
		goto h
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = c0
	if c0 != 0 {
		I = ak
		J = am
		K = an
		goto h
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	I = ak
	J = am
	K = an
	goto h
i:
	cX = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cX {
		goto H
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cY
	if cY != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
H:
	if F == 0 {
		I = E
		J = G
		K = H
		goto h
	}
	ak = E
	al = F
	am = G
	an = H
	goto G
I:
	a6 = 0
	E = a6
	v = c
	F = a6
	G = 891
	H = a6
	goto i
x:
	bS = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[4])))
	aZ = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[18])))
	d5 = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, d4, aZ, d5)
	a = m.M
	if z == 0 {
		goto an
	}
	bT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bT {
		f = z
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bT + 1
	f = z
J:
	d9 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ea = m.G12
	if d9 == ea {
		goto ao
	}
	A = f
	b0 = b + 68
	b1 = -2147483646
	t = 0
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	b2 = 0
	B = Fn1483(m, A, b0, b1, b2)
	a = m.M
	if t == b2 {
		goto y
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b3 {
		goto y
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b4
	if b4 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
y:
	b5 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b5 {
		goto K
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b6
	if b6 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
K:
	if B != 0 {
		goto aq
	}
	b7 = 0
	E = b7
	v = c
	F = i
	G = 894
	H = b7
	goto i
ar:
	bQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bQ == 0 {
		goto as
	}
	d1 = m.G22
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = m.Env.PyErr_GivenExceptionMatches(m, bQ, d2)
	a = m.M
	if d3 == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
as:
	bR = Fn1493(m, aY)
	a = m.M
	if bR == 0 {
		goto I
	}
	i = bR
	goto x
j:
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bL {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bL + 1
at:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bM = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[4])))
	aY = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[19])))
	dW = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, dV, aY, dW)
	a = m.M
	if x == 0 {
		goto ar
	}
	bN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bN {
		i = x
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bN + 1
	i = x
	goto x
B:
	aR = 0
	switch l2 + -2 {
	case 0:
		aS = aR
		aT = aR
		goto L
	case 1:
		bC = aR
		goto M
	case 2:
		goto au
	default:
		goto ag
	}
C:
	dx = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(dx)+87)))
	if dy&4 == 0 {
		goto av
	}
	aG = l2 << 2
	bd = l1 + aG
	aH = b + 64 + aG
	aI = 0
aw:
	aJ = aI << 2
	be = *(*int32)(unsafe.Add(a, uint32(l3+16+aJ)))
	bf = *(*int32)(unsafe.Add(a, uint32(aH)))
	if bf == 0 {
		goto ax
	}
	aK = aH + 4
	aL = b + 96 + aG
	bg = bf
ay:
	dz = *(*int32)(unsafe.Add(a, uint32(bg)))
	if dz == be {
		goto az
	}
	bh = 4
	bi = *(*int32)(unsafe.Add(a, uint32(aK)))
	if bi != 0 {
		aK = aK + bh
		aL = aL + bh
		bg = bi
		goto ay
	}
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	dA = m.G1
	dB = Fn1538(m, be, b+64, aH, b+124, dA+51029)
	a = m.M
	switch dB + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto aA
	}
N:
	bl = aI + 1
	if bl != V {
		aI = bl
		goto aw
	}
aB:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bm != 0 {
		X = bm
		goto aC
	}
	dF = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[7])))
	bn = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bn {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bn + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = W
	X = W
aC:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bo != 0 {
		Z = bo
		goto aE
	}
	dG = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[7])))
	bp = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bp {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bp + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Y
	Z = Y
aE:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bq != 0 {
		aa = bq
		goto aG
	}
	dH = m.G5
	br = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < br {
		goto aH
	}
	dI = m.G5
	*(*int32)(unsafe.Add(a, uint32(dI))) = br + 1
aH:
	bs = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bs
	aa = bs
aG:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bt != 0 {
		ab = bt
		goto aI
	}
	dJ = m.G5
	bu = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < bu {
		goto aJ
	}
	dK = m.G5
	*(*int32)(unsafe.Add(a, uint32(dK))) = bu + 1
aJ:
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bv
	ab = bv
aI:
	if 1 < l2 {
		w = aa
		r = X
		ah = ab
		s = Z
		goto j
	}
	bw = (2 - l2) & 3
	if bw == 0 {
		aQ = l2
		goto aK
	}
	aO = l2
	bx = bw
	aP = b + 96 + l2<<2
aL:
	dL = *(*int32)(unsafe.Add(a, uint32(aP)))
	if dL == 0 {
		S = aO
		goto b
	}
	by = aO + 1
	bz = bx + -1
	if bz != 0 {
		aO = by
		bx = bz
		aP = aP + 4
		goto aL
	}
	aQ = by
aK:
	if uint32(l2+1) < 3 {
		w = aa
		r = X
		ah = ab
		s = Z
		goto j
	}
	p = aQ
	q = b + 96 + aQ<<2
aM:
	dM = *(*int32)(unsafe.Add(a, uint32(q)))
	if dM == 0 {
		S = p
		goto b
	}
	dN = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if dN != 0 {
		goto aN
	}
	S = p + 1
	goto b
D:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	bc = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bc {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bc + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aF
	goto C
E:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bb {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bb + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aE
	goto D
F:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ba {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = ba + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aD
	goto E
af:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < a9 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = a9 + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aC
	goto F
av:
	dD = m.G1
	dE = Fn1539(m, l3, b+64, b+96, l2, V, dD+51029, 1)
	a = m.M
	if dE < 0 {
		goto d
	}
	goto aB
aA:
	aN = *(*int32)(unsafe.Add(a, uint32(bd+aJ)))
	bk = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bk {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bk + 1
aS:
	dC = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b+96+dC<<2))) = aN
	goto N
az:
	aM = *(*int32)(unsafe.Add(a, uint32(bd+aJ)))
	bj = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bj {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bj + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(aL))) = aM
	goto N
aN:
	dO = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if dO == 0 {
		goto al
	}
	dP = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if dP == 0 {
		goto am
	}
	bA = p + 4
	if bA != 2 {
		p = bA
		q = q + 16
		goto aM
	}
	w = aa
	r = X
	ah = ab
	s = Z
	goto j
L:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bE {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bE + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	bF = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bF {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bF + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aV
	if aS != 0 {
		bH = aS
		goto aW
	}
	dQ = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[7])))
	bG = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bG {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bG + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ae
	bH = ae
aW:
	if aT != 0 {
		bJ = aT
		goto aY
	}
	dR = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[7])))
	bI = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bI {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bI + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = af
	bJ = af
aY:
	dS = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(dS)))
	if ag < 1073741824 {
		goto a0
	}
	dT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dT
O:
	aW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aW
	w = aW
	r = bH
	ah = aW
	s = bJ
	goto j
M:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bD {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bD + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ad
	aS = ad
	aT = bC
	goto L
au:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bB {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bB + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ac
	bC = ac
	goto M
a0:
	bK = m.G5
	*(*int32)(unsafe.Add(a, uint32(bK))) = ag + 1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bK
	if ag == 1073741823 {
		goto O
	}
	dU = m.G5
	*(*int32)(unsafe.Add(a, uint32(dU))) = ag + 2
	goto O
ah:
	bO = y + 7219
	goto ai
aj:
	bP = 2
	goto ak
P:
	cW = 0
	E = cW
	v = c
	F = i
	G = 894
	H = cW
	goto i
an:
	bU = m.Env.PyErr_Occurred(m)
	a = m.M
	if bU == 0 {
		goto a3
	}
	d6 = m.G22
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = m.Env.PyErr_GivenExceptionMatches(m, bU, d7)
	a = m.M
	if d8 == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a3:
	bV = Fn1493(m, aZ)
	a = m.M
	if bV == 0 {
		goto P
	}
	f = bV
	goto J
ao:
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bW {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bW + 1
a4:
	bX = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < bX {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = bX + 1
a5:
	bY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bY {
		goto Q
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bZ
	if bZ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Q:
	A = a0
	b0 = b + 64
	b1 = 3
	t = a1
	goto ap
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aX
	eb = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	e = m.Env.PyObject_VectorcallMethod(m, ec, b+64, int32(-2147483642), int32(0))
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b8 {
		goto R
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b9
	if b9 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
R:
	ca = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ca {
		goto S
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cb
	if cb != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
S:
	cc = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cc {
		goto T
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cd
	if cd != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
T:
	if e == 0 {
		ce = m.G1
		Fn1491(m, ce+50932, 889, ce+4270)
		a = m.M
		l = 0
		goto c
	}
	ed = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[9])))
	ee = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(ee)+72))
	if cg == 0 {
		goto a6
	}
	ef = m.T0[cg].(func(*base.Module, int32, int32) int32)(m, e, cf)
	a = m.M
	d = ef
a7:
	ai = 896
	if d == 0 {
		k = ai
		goto a
	}
	eh = m.G18
	if d == eh {
		goto U
	}
	ei = m.G17
	if d == ei {
		goto U
	}
	ej = m.G5
	if d != ej {
		goto a8
	}
U:
	ek = m.G18
	ci = base.B2i32(d == ek)
a9:
	cj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cj {
		goto V
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ck
	if ck != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
V:
	if ci == 0 {
		goto k
	}
	cl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cl {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cl + 1
ba:
	cm = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[4])))
	a2 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[20])))
	em = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, el, a2, em)
	a = m.M
	if C == 0 {
		goto bb
	}
	cn = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cn {
		g = C
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = cn + 1
	g = C
W:
	eq = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[11])))
	er = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(er)+72))
	if cr == 0 {
		goto bc
	}
	es = m.T0[cr].(func(*base.Module, int32, int32) int32)(m, g, cq)
	a = m.M
	u = es
bd:
	if u != 0 {
		goto be
	}
	ak = e
	al = g
	am = 899
	an = c
	goto G
a6:
	eg = m.Env.PyObject_GetAttr(m, e, cf)
	a = m.M
	d = eg
	goto a7
X:
	L = e
	N = 899
	O = c
	goto w
bf:
	cV = 904
	if j == 0 {
		L = e
		N = cV
		O = n
		goto w
	}
	E = e
	v = j
	F = 0
	G = cV
	H = n
	goto i
a:
	cU = m.G1
	Fn1491(m, cU+50932, k, cU+4270)
	a = m.M
	Q = e
	R = 0
	goto v
z:
	eB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eC = m.G12
	if eB == eC {
		goto bg
	}
	j = 0
	cK = b + 64 | 4
	cL = -2147483647
	n = h
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	eD = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[21])))
	if o == 0 {
		goto bf
	}
	cM = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cM {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = cM + 1
bi:
	cN = m.Env.PyObject_Vectorcall(m, n, cK, cL, o)
	a = m.M
	if j == 0 {
		goto A
	}
	cO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cO {
		goto A
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cP
	if cP != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	cQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cQ {
		goto Y
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cR
	if cR != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Y:
	cS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cS {
		goto Z
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cT
	if cT != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Z:
	if cN != 0 {
		Q = e
		R = cN
		goto v
	}
	k = 904
	goto a
bj:
	cE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cE {
		k = ai
		goto a
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cF
	if cF != 0 {
		k = ai
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = ai
	goto a
a8:
	ch = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if ch < 0 {
		goto bj
	}
	ci = ch
	goto a9
k:
	cA = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[4])))
	a3 = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[19])))
	ex = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, ew, a3, ex)
	a = m.M
	if D == 0 {
		goto bk
	}
	cB = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cB {
		h = D
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = cB + 1
	h = D
	goto z
bb:
	co = m.Env.PyErr_Occurred(m)
	a = m.M
	if co == 0 {
		goto bl
	}
	en = m.G22
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = m.Env.PyErr_GivenExceptionMatches(m, co, eo)
	a = m.M
	if ep == 0 {
		goto X
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bl:
	cp = Fn1493(m, a2)
	a = m.M
	if cp == 0 {
		goto X
	}
	g = cp
	goto W
bc:
	et = m.Env.PyObject_GetAttr(m, g, cq)
	a = m.M
	u = et
	goto bd
be:
	cs = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cs {
		goto aa
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ct
	if ct != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aX
	eu = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aj = m.Env.PyObject_VectorcallMethod(m, ev, b+64, int32(-2147483642), int32(0))
	a = m.M
	cu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cu {
		goto ab
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cv
	if cv != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ab:
	cw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cw {
		goto ac
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cx
	if cx != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ac:
	if aj == 0 {
		k = 897
		goto a
	}
	cy = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cy {
		goto k
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cz
	if cz != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	goto k
bk:
	cC = m.Env.PyErr_Occurred(m)
	a = m.M
	if cC == 0 {
		goto ad
	}
	ey = m.G22
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = m.Env.PyErr_GivenExceptionMatches(m, cC, ez)
	a = m.M
	if eA != 0 {
		goto bm
	}
	k = 904
	goto a
ad:
	cD = Fn1493(m, a3)
	a = m.M
	if cD != 0 {
		h = cD
		goto z
	}
	k = 904
	goto a
bm:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ad
bg:
	a4 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < cG {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = cG + 1
bn:
	cH = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < cH {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = cH + 1
bo:
	cI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cI {
		goto ae
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cJ
	if cJ != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ae:
	j = a5
	cK = b + 64
	cL = 2
	n = a4
	goto bh
}
func Fn1584(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 66530
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 27635
	d7 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto ai
	}
	bX = y + 6745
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
	ea = m.Env.PyErr_Format(m, d9, y+124861, b)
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
	Fn1491(m, dD+66426, 911, dD+4270)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aw + 66530
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aw + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aw + 27635
	eO = m.G15
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = m.Env.PyErr_Format(m, eP, aw+124861, b+32)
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
	Fn1491(m, dc+66426, ap, dc+4270)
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
	B = Fn1483(m, A, b9, ca, cb)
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
	b0 = Fn1493(m, aZ)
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
	aZ = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[22])))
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
	dK = Fn1538(m, bg, b+64, aJ, b+124, dJ+66530)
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
	dN = Fn1539(m, l3, b+64, b+96, l2, V, dM+66530, 1)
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
	bX = y + 7219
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
	b4 = Fn1493(m, a0)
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
		Fn1491(m, cn+66426, 922, cn+4270)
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
	a3 = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[23])))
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
	Fn1491(m, c3+66426, k, c3+4270)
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
	a4 = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[22])))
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
	cy = Fn1493(m, a3)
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
	cM = Fn1493(m, a4)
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
func Fn1585(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 40362
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 27635
	d7 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto ai
	}
	bX = y + 6745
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
	ea = m.Env.PyErr_Format(m, d9, y+124861, b)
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
	Fn1491(m, dD+40248, 944, dD+4270)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aw + 40362
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aw + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aw + 27635
	eO = m.G15
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = m.Env.PyErr_Format(m, eP, aw+124861, b+32)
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
	Fn1491(m, dc+40248, ap, dc+4270)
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
	G = 957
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
	B = Fn1483(m, A, b9, ca, cb)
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
	G = 960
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
	b0 = Fn1493(m, aZ)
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
	aZ = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[24])))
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
	dK = Fn1538(m, bg, b+64, aJ, b+124, dJ+40362)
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
	dN = Fn1539(m, l3, b+64, b+96, l2, V, dM+40362, 1)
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
	bX = y + 7219
	goto aj
ak:
	bY = 2
	goto al
Q:
	c5 = 0
	E = c5
	w = c
	F = i
	G = 960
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
	b4 = Fn1493(m, a0)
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
		Fn1491(m, cn+40248, 955, cn+4270)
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
	aj = 962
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
	a3 = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[25])))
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
	an = 965
	ao = c
	goto H
bb:
	eq = m.Env.PyObject_GetAttr(m, e, co)
	a = m.M
	d = eq
	goto bc
Y:
	L = e
	N = 965
	O = c
	goto w
bk:
	c4 = 970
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
	Fn1491(m, c3+40248, k, c3+4270)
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
	k = 970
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
	a4 = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[24])))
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
	cy = Fn1493(m, a3)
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
		k = 963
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
	k = 970
	goto a
ae:
	cM = Fn1493(m, a4)
	a = m.M
	if cM != 0 {
		h = cM
		goto z
	}
	k = 970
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
func Fn3730(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aW, dg, b, dh, ax, ay, aX, az, di, dj, w, aj, dk, dl, dm, ak int32
	var aY, I, aA, aZ, al, a0, dn, a1, a2, R, do, am, dp, dq, dr, a3 int32
	var a4, ds, a5, a6, a7, a8, a9, ba, bb, d, bc, dt, x, du, dv, bd int32
	var aB, aC, c, be, bf, dw, aD, dx, S, bg, bh, dy, dz, dA, bi, aE int32
	var y, dB, bj, dC, bk, dD, dE, n, o, bl, bm, dF, dG, an, aF, bn int32
	var bo, bp, bq, T, J, br, bs, bt, p, bu, bv, bw, bx, t, dH, by int32
	var bz, z, dI, bA, bB, bC, f, dJ, bD, bE, A, bF, bG, bH, ao, dK int32
	var bI, B, dL, ap, aG, bJ, bK, bL, bM, K, U, bN, bO, aH, g, bP int32
	var bQ, bR, bS, bT, bU, bV, aq, dM, aI, C, dN, bW, aJ, bX, aK, bY int32
	var dO, D, E, F, e, bZ, aL, aM, aN, V, q, b0, b1, b2, b3, dP int32
	var dQ, dR, dS, b4, b5, b6, b7, b8, b9, ca, dT, cb, dU, cc, dV, dW int32
	var aO, cd, ce, dX, aP, dY, dZ, cf, d0, d1, d2, d3, L, cg, ch, ci int32
	var cj, d4, d5, ck, cl, aQ, d6, d7, d8, d9, W, aR, cm, cn, ea, co int32
	var eb, ec, ed, ee, ef, cp, eg, cq, eh, X, cr, ei, ej, ek, cs, ar int32
	var ct, el, cu, cv, G, em, en, cw, cx, cy, cz, cA, eo, ep, eq, cB int32
	var as, cC, er, cD, cE, H, es, et, cF, cG, cH, cI, eu, ev, r, s int32
	var u, cJ, cK, ew, Y, ex, ey, ez, eA, eB, cL, cM, cN, Z, aS, cO int32
	var cP, cQ, v, cR, cS, eC, aa, eD, eE, eF, eG, eH, cT, cU, cV, ab int32
	var aT, cW, cX, cY, h, i, j, k, l, at, cZ, c0, ac, ad, ae, af int32
	var ag, au, c1, c2, av, c3, c4, c5, N, O, ah, P, Q, c6, c7, c8 int32
	var c9, da, db, dc, dd, aw, de, df, ai int32
	var eI, aU, aV int64
	_, _, _, _, _, _, _ = dm, do, dr, ek, em, eq, es
	aW = 0
	dg = m.G0
	b = dg - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aW
	dh = m.G1
	eI = *(*int64)(unsafe.Add(a, uint32(dh)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eI
	if l3 == aW {
		goto z
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ax < 0 {
		goto c
	}
	if ax == 0 {
		goto z
	}
	switch l2 {
	case 0:
		goto A
	case 1:
		goto Z
	default:
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = am + 39434
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = am + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = am + 125320
	dp = m.G15
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = m.Env.PyErr_Format(m, dq, am+124861, b+32)
	a = m.M
c:
	bb = m.G1
	Fn3457(m, bb+39421, 1028, bb+4472)
	a = m.M
	ai = 0
e:
	m.G0 = b + 112
	return ai
h:
	if N == 0 {
		goto i
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < c6 {
		goto i
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = c7
	if c7 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
i:
	if Q == 0 {
		goto j
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < c8 {
		goto j
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = c9
	if c9 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
j:
	if P == 0 {
		goto k
	}
	da = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < da {
		goto k
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = db
	if db != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
k:
	dc = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dc {
		goto B
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dd
	if dd != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
B:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aw == 0 {
		ai = O
		goto e
	}
	de = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < de {
		ai = O
		goto e
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = df
	if df != 0 {
		ai = O
		goto e
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	ai = O
	goto e
d:
	au = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if au == 0 {
		goto l
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < c1 {
		goto l
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = c2
	if c2 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
l:
	av = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if av == 0 {
		goto m
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < c3 {
		goto m
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = c4
	if c4 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
m:
	c5 = m.G1
	Fn3457(m, c5+39421, af, c5+4472)
	a = m.M
	N = ac
	O = 0
	ah = ad
	P = ae
	Q = ag
	goto h
a:
	at = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if at == 0 {
		ac = h
		ad = i
		ae = j
		af = k
		ag = l
		goto d
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cZ {
		ac = h
		ad = i
		ae = j
		af = k
		ag = l
		goto d
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = c0
	if c0 != 0 {
		ac = h
		ad = i
		ae = j
		af = k
		ag = l
		goto d
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	ac = h
	ad = i
	ae = j
	af = k
	ag = l
	goto d
C:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = I
	bc = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bc {
		x = I
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bc + 1
	dt = *(*int32)(unsafe.Add(a, uint32(d)+8))
	x = dt
ab:
	du = *(*int32)(unsafe.Add(a, uint32(x)+4))
	dv = m.G27
	if du != dv {
		goto ac
	}
	bd = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bd {
		c = x
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bd + 1
	c = x
D:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = be
	bf = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[27])))
	aD = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[28])))
	dx = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, dw, aD, dx)
	a = m.M
	if S == be {
		goto ad
	}
	bg = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bg {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bg + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = S
	y = S
af:
	dB = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[29])))
	dC = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(dC)+72))
	if bk == 0 {
		goto ag
	}
	dD = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, y, bj)
	a = m.M
	n = dD
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = n
	o = 1035
	if n != 0 {
		goto ai
	}
	r = 0
	s = o
b:
	h = c
	i = d
	j = r
	k = s
	l = 0
	goto a
E:
	ds = *(*int32)(unsafe.Add(a, uint32(al)+152))
	a5 = m.T0[ds].(func(*base.Module, int32, int32) int32)(m, al, 0)
	a = m.M
	if a5 != 0 {
		d = a5
		goto C
	}
	a6 = m.G5
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < a7 {
		a9 = a6
		goto aj
	}
	a8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a8))) = a7 + 1
	a9 = a8
aj:
	ba = 0
	h = ba
	i = a9
	j = 0
	k = 1028
	l = ba
	goto a
ak:
	if w == 0 {
		goto c
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a3 {
		goto c
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a4
	if a4 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto c
n:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aA
	aZ = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[30])))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[31])))
	if a0 < 1 {
		goto E
	}
	dn = *(*int32)(unsafe.Add(a, uint32(al)+16))
	if dn != 12 {
		goto E
	}
	a1 = m.G1
	a2 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[31]))) = a2
	R = *(*int32)(unsafe.Add(a, uint32(a1+977316+a2<<2)+3680))
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(R))) = 0
	do = m.Env.PyObject_Init(m, R, al)
	a = m.M
	m.Env.PyObject_GC_Track(m, R)
	a = m.M
	d = R
	goto C
z:
	if l2 != 1 {
		goto aa
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	aY = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aY {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aY + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ak
	I = ak
	goto n
A:
	az = 0
	di = m.G1
	dj = Fn3584(m, l3, l1+l2<<2, b+88, az, b+84, l2, ax, di+39434, az)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if dj < az {
		goto ak
	}
	if l2 != 0 {
		I = w
		goto n
	}
	if w != 0 {
		I = w
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aj + 39434
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aj + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aj + 125320
	dk = m.G15
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = m.Env.PyErr_Format(m, dl, aj+124861, b+64)
	a = m.M
	goto c
Z:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	aX = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < aX {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = aX + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ay
	goto A
ac:
	aB = m.Env.PyObject_Str(m, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aB
	if aB != 0 {
		c = aB
		goto D
	}
	aC = 0
	ac = aC
	ad = d
	ae = aC
	af = 1034
	ag = aC
	goto d
o:
	aT = 1038
	cW = m.G1
	Fn3457(m, cW+33895, aT, cW+4472)
	a = m.M
	cX = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cX {
		goto F
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cY
	if cY != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	h = c
	i = d
	j = e
	k = aT
	l = g
	goto a
G:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = d
	cR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cR {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cR + 1
an:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = e
	cS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cS {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cS + 1
ao:
	eC = m.G2
	aa = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[32])))
	eE = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[33])))
	eF = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[34])))
	eG = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[35])))
	eH = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[36])))
	cT = Fn3596(m, eD, eC+1818, eE, v, eF, eG, eH)
	a = m.M
	if cT == 0 {
		ab = v
		goto o
	}
	cU = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cU {
		goto H
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cV
	if cV != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	N = c
	O = cT
	ah = d
	P = e
	Q = g
	goto h
p:
	aS = 1040
	cO = m.G1
	Fn3457(m, cO+33895, aS, cO+4472)
	a = m.M
	cP = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cP {
		goto I
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cQ
	if cQ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	h = c
	i = d
	j = e
	k = aS
	l = g
	goto a
J:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = d
	cJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cJ {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cJ + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = e
	cK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cK {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cK + 1
aq:
	ew = m.G2
	Y = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[32])))
	ey = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[37])))
	ez = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[34])))
	eA = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[35])))
	eB = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[36])))
	cL = Fn3596(m, ex, ew+1817, ey, u, ez, eA, eB)
	a = m.M
	if cL == 0 {
		Z = u
		goto p
	}
	cM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cM {
		goto K
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cN
	if cN != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	N = c
	O = cL
	ah = d
	P = e
	Q = g
	goto h
ad:
	bh = m.Env.PyErr_Occurred(m)
	a = m.M
	if bh == 0 {
		goto L
	}
	dy = m.G22
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = m.Env.PyErr_GivenExceptionMatches(m, bh, dz)
	a = m.M
	if dA != 0 {
		goto ar
	}
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bi
	r = bi
	s = 1035
	goto b
L:
	aE = Fn3476(m, aD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aE
	if aE != 0 {
		y = aE
		goto af
	}
	r = 0
	s = 1035
	goto b
ar:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto L
ag:
	dE = m.Env.PyObject_GetAttr(m, y, bj)
	a = m.M
	n = dE
	goto ah
ai:
	bl = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bl {
		goto M
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bm
	if bm != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	dF = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dG = m.G12
	if dF == dG {
		goto as
	}
	T = n
	J = 0
	br = b + 92
	bs = -2147483647
at:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = J
	bt = 0
	p = Fn3468(m, T, br, bs, bt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = p
	if J == bt {
		goto q
	}
	bu = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bu {
		goto q
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bv
	if bv != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
q:
	bw = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bw {
		goto N
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bx
	if bx != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
N:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = t
	if p == t {
		r = t
		s = o
		goto b
	}
	dH = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[38])))
	z = m.Env.X_PyType_Lookup(m, by, bz)
	a = m.M
	if z == 0 {
		goto au
	}
	dI = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(dI)+136))
	if bA != 0 {
		goto av
	}
	bB = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bB {
		f = z
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bB + 1
	f = z
O:
	dJ = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[39])))
	A = m.Env.X_PyType_Lookup(m, bD, bE)
	a = m.M
	if A == 0 {
		goto aw
	}
	bF = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+136))
	if bG != 0 {
		goto ax
	}
	bH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bH {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bH + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = A
	bI = bF
	B = A
az:
	dL = m.G12
	if bI == dL {
		goto aA
	}
	K = 0
	U = B
	bN = b + 92
	bO = -2147483648
aB:
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	g = Fn3468(m, U, bN, bO, aH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = g
	if K == aH {
		goto r
	}
	bP = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bP {
		goto r
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bQ
	if bQ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
r:
	bR = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bR {
		goto P
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bS
	if bS != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
P:
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bT
	if g == bT {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	bU = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bU {
		goto Q
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bV
	if bV != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	aq = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dM = *(*int32)(unsafe.Add(a, uint32(aq)+92))
	aI = dM
aC:
	C = *(*int32)(unsafe.Add(a, uint32(aI)))
	if C == 0 {
		goto aD
	}
	dN = m.G5
	if C != dN {
		goto aE
	}
aD:
	bW = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	if bW != 0 {
		aI = bW
		goto aC
	}
	aJ = 0
	D = aJ
	E = aJ
	F = aJ
aF:
	e = m.Env.PySequence_List(m, g)
	a = m.M
	if e != 0 {
		goto aG
	}
	bZ = m.G1
	Fn3457(m, bZ+39421, 1036, bZ+4472)
	a = m.M
	Fn3458(m, aq, b+104, b+108, b+100)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aN
	V = m.Env.PyTuple_FromArray(m, b+88, int32(3))
	a = m.M
	if V == 0 {
		goto t
	}
	q = Fn3506(m, f, V, 0)
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b0 {
		goto R
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b1
	if b1 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
R:
	b2 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b2 {
		goto S
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b3
	if b3 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
S:
	if q == 0 {
		goto t
	}
	dP = m.G18
	if q == dP {
		goto T
	}
	dQ = m.G17
	if q == dQ {
		goto T
	}
	dR = m.G5
	if q != dR {
		goto aH
	}
T:
	dS = m.G18
	aO = base.B2i32(q == dS)
aI:
	cd = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cd {
		goto U
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ce
	if ce != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
U:
	if aO < 0 {
		goto t
	}
	if aO != 0 {
		goto aJ
	}
	dX = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn3496(m, dX, aL, aM, aN)
	a = m.M
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aP
t:
	Fn3459(m, aq, E, D, F)
	a = m.M
	h = c
	i = d
	j = 0
	k = o
	l = g
	goto a
as:
	an = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bn {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bn + 1
aK:
	bo = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bo {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bo + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = an
	bp = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bp {
		goto V
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bq
	if bq != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
V:
	T = an
	J = aF
	br = b + 88
	bs = 2
	goto at
au:
	eu = m.G4
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	m.Env.PyErr_SetObject(m, ev, bz)
	a = m.M
	r = t
	s = o
	goto b
av:
	bC = m.T0[bA].(func(*base.Module, int32, int32, int32) int32)(m, z, p, by)
	a = m.M
	if bC == 0 {
		r = t
		s = o
		goto b
	}
	f = bC
	goto O
f:
	d6 = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[40])))
	if c == d7 {
		goto aM
	}
	d8 = m.G5
	if c == d8 {
		goto u
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d9 != 1 {
		goto u
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aR = W & 32
	cm = int32(uint32(W)>>2) & 7
	if cm == 1 {
		goto aN
	}
	if cm != 2 {
		goto aO
	}
	if aR == 0 {
		goto aP
	}
	if W&64 != 0 {
		goto aQ
	}
	cn = 28
aR:
	ea = int32(*(*uint16)(unsafe.Add(a, uint32(c+cn))))
	X = ea
g:
	if X != 46 {
		goto u
	}
aM:
	if e != 0 {
		goto aS
	}
	cr = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = cr + 25538
	ei = m.G41
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = m.Env.PyErr_Format(m, ej, cr+9038, b)
	a = m.M
	h = c
	i = d
	j = 0
	k = 1038
	l = g
	goto a
aJ:
	Fn3438(m, aL)
	a = m.M
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aQ
	Fn3438(m, aM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aQ
	Fn3438(m, aN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aQ
	Fn3459(m, aq, E, D, F)
	a = m.M
	goto f
s:
	ck = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ck {
		r = t
		s = o
		goto b
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cl
	if cl != 0 {
		r = t
		s = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	r = t
	s = o
	goto b
aw:
	d4 = m.G4
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	m.Env.PyErr_SetObject(m, d5, bE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	goto s
ax:
	ao = m.T0[bG].(func(*base.Module, int32, int32, int32) int32)(m, A, p, bD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ao
	if ao == 0 {
		goto s
	}
	dK = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	bI = dK
	B = ao
	goto az
aA:
	ap = *(*int32)(unsafe.Add(a, uint32(B)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(B)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bJ {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bJ + 1
aT:
	bK = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bK {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bK + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ap
	bL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bL {
		goto W
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bM
	if bM != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
W:
	K = aG
	U = ap
	bN = b + 88
	bO = 1
	goto aB
aE:
	bX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bX {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bX + 1
aV:
	aK = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bY {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bY + 1
aW:
	dO = m.Env.PyException_GetTraceback(m, C)
	a = m.M
	D = C
	E = aK
	F = dO
	goto aF
v:
	cg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cg {
		goto X
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ch
	if ch != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
X:
	if L == 0 {
		h = c
		i = d
		j = e
		k = o
		l = g
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ci {
		goto f
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cj
	if cj != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	goto f
aX:
	dY = m.G1
	dZ = m.Env.Py_EnterRecursiveCall(m, dY+12782)
	a = m.M
	if dZ != 0 {
		goto Y
	}
	cf = m.T0[cc].(func(*base.Module, int32, int32, int32) int32)(m, f, cb, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cf != 0 {
		L = cf
		goto v
	}
	d0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d0 != 0 {
		goto Y
	}
	d1 = m.G1
	d2 = m.G20
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	m.Env.PyErr_SetString(m, d3, d1+51519)
	a = m.M
Y:
	L = 0
	goto v
aH:
	dW = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	aO = dW
	goto aI
aG:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b4
	if E == b4 {
		goto w
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b5 {
		goto w
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b6
	if b6 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
w:
	if D == 0 {
		goto x
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b7 {
		goto x
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = b8
	if b8 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
x:
	if F == 0 {
		goto y
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b9 {
		goto y
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ca
	if ca != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
y:
	dT = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[41])))
	dU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(dU)+64))
	if cc != 0 {
		goto aX
	}
	dV = m.Env.PyObject_Call(m, f, cb, int32(0))
	a = m.M
	L = dV
	goto v
u:
	if e != 0 {
		goto aY
	}
	cA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cA + 25538
	eo = m.G41
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = m.Env.PyErr_Format(m, ep, cA+9038, b+16)
	a = m.M
	h = c
	i = d
	j = 0
	k = 1040
	l = g
	goto a
aO:
	if aR == 0 {
		goto aZ
	}
	if W&64 != 0 {
		goto a0
	}
	cp = 28
a1:
	cq = c + cp
a2:
	eh = *(*int32)(unsafe.Add(a, uint32(cq)))
	X = eh
	goto g
aP:
	ee = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ef = int32(*(*uint16)(unsafe.Add(a, uint32(ee))))
	X = ef
	goto g
aN:
	if aR == 0 {
		goto a3
	}
	if W&64 != 0 {
		goto a4
	}
	co = 28
a5:
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(c+co))))
	X = eb
	goto g
aQ:
	cn = 20
	goto aR
a3:
	ec = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(ec))))
	X = ed
	goto g
a4:
	co = 20
	goto a5
aZ:
	eg = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cq = eg
	goto a2
a0:
	cp = 20
	goto a1
aS:
	cs = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[42])))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[43])))
	if ct < 1 {
		goto a6
	}
	el = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	if el == 28 {
		cu = m.G1
		cv = ct + -1
		*(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[43]))) = cv
		G = *(*int32)(unsafe.Add(a, uint32(cu+977316+cv<<2)+3716))
		*(*int32)(unsafe.Add(a, uint32(G)+24)) = 0
		aU = 0
		*(*int64)(unsafe.Add(a, uint32(G)+16)) = aU
		*(*int64)(unsafe.Add(a, uint32(G)+8)) = aU
		*(*int64)(unsafe.Add(a, uint32(G))) = aU
		em = m.Env.PyObject_Init(m, G, ar)
		a = m.M
		m.Env.PyObject_GC_Track(m, G)
		a = m.M
		v = G
		goto G
	}
a6:
	en = *(*int32)(unsafe.Add(a, uint32(ar)+152))
	cw = m.T0[en].(func(*base.Module, int32, int32) int32)(m, ar, 0)
	a = m.M
	if cw != 0 {
		v = cw
		goto G
	}
	cx = m.G5
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < cy {
		ab = cx
		goto o
	}
	cz = m.G5
	*(*int32)(unsafe.Add(a, uint32(cz))) = cy + 1
	ab = cz
	goto o
aY:
	cB = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[44])))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[45])))
	if cC < 1 {
		goto a7
	}
	er = *(*int32)(unsafe.Add(a, uint32(as)+16))
	if er == 28 {
		cD = m.G1
		cE = cC + -1
		*(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[45]))) = cE
		H = *(*int32)(unsafe.Add(a, uint32(cD+977316+cE<<2)+3752))
		*(*int32)(unsafe.Add(a, uint32(H)+24)) = 0
		aV = 0
		*(*int64)(unsafe.Add(a, uint32(H)+16)) = aV
		*(*int64)(unsafe.Add(a, uint32(H)+8)) = aV
		*(*int64)(unsafe.Add(a, uint32(H))) = aV
		es = m.Env.PyObject_Init(m, H, as)
		a = m.M
		m.Env.PyObject_GC_Track(m, H)
		a = m.M
		u = H
		goto J
	}
a7:
	et = *(*int32)(unsafe.Add(a, uint32(as)+152))
	cF = m.T0[et].(func(*base.Module, int32, int32) int32)(m, as, 0)
	a = m.M
	if cF != 0 {
		u = cF
		goto J
	}
	cG = m.G5
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < cH {
		Z = cG
		goto p
	}
	cI = m.G5
	*(*int32)(unsafe.Add(a, uint32(cI))) = cH + 1
	Z = cI
	goto p
I:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	h = c
	i = d
	j = e
	k = aS
	l = g
	goto a
F:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	h = c
	i = d
	j = e
	k = aT
	l = g
	goto a
}
func Fn6055(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ef, b, aP, eg, ao, bx, aQ, by, aR, bz, aS, bA, aT, bB, eh, ei int32
	var aU, bC, aV, bD, aW, bE, aX, bF, ap, ej, ek, el, em, en, bG, bH int32
	var aY, bI, aZ, eo, bJ, bK, a0, D, E, ep, eq, er, es, bL, bM, et int32
	var d, eu, F, bN, ev, ew, c, bO, bP, bQ, bR, ex, ey, bS, bT, aq int32
	var bU, ez, bV, a1, bW, bX, J, eA, eB, eC, eD, bY, bZ, eE, eF, eG int32
	var ar, b0, a2, b1, b2, a3, b3, K, L, b4, b5, g, b6, b7, eH, a4 int32
	var q, N, b8, eI, eJ, O, b9, ca, cb, cc, cd, i, j, ce, eK, a5 int32
	var eL, P, cf, cg, eM, eN, eO, ch, k, eP, ci, eQ, cj, eR, eS, e int32
	var ck, cl, eT, cm, eU, cn, eV, eW, f, as, co, eX, a6, eY, Q, cp int32
	var cq, eZ, e0, e1, cr, h, e2, cs, e3, ct, e4, e5, G, cu, cv, e6 int32
	var e7, a7, a8, cw, cx, cy, cz, R, cA, H, cB, l, cC, cD, cE, cF int32
	var cG, cH, at, e8, cI, e9, cJ, fa, fb, n, fc, cK, fd, cL, fe, ff int32
	var p, fg, cM, fh, cN, fi, fj, r, fk, fl, a9, ba, cO, cP, cQ, cR int32
	var cS, I, cT, s, fm, t, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3 int32
	var c4, c5, c6, c7, c8, c9, da, db, u, dc, dd, de, df, dg, dh, di int32
	var dj, dk, dl, dm, dn, do, bb, bc, bd, be, bf, bg, bh, bi, bj, bk int32
	var bl, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, fn, dz, dA, fo, fp int32
	var fq, v, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, S, T, U, V int32
	var W, X, Y, Z, aa, ab, dB, dC, ac, ad, ae, af, ag, ah, ai, w int32
	var aj, dD, dE, au, av, aw, ax, ay, az, aA, aB, dF, dG, x, y, z int32
	var ak, aC, A, al, dH, dI, dJ, dK, dL, dM, dN, dO, dP, bw, aD, aE int32
	var aF, dQ, dR, B, C, dS, dT, dU, dV, dW, o, aG, dX, dY, aH, dZ int32
	var d0, aI, d1, d2, aJ, d3, d4, am, aK, fr, fs, ft, aL, d5, d6, aM int32
	var d7, d8, aN, d9, ea, aO, eb, ec, ed, an int32
	var ee, fu, fv int64
	_, _, _, _, _ = el, eD, eG, fq, ft
	ef = m.G0
	b = ef - 160
	m.G0 = b
	ee = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ee
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ee
	aP = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = eg
	fu = *(*int64)(unsafe.Add(a, uint32(aP)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(aP)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fv
	if l3 == 0 {
		goto y
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ao < 0 {
		goto c
	}
	if ao == 0 {
		goto y
	}
	bx = l1 + l2<<2
	switch l2 {
	case 0:
		goto ah
	case 1:
		goto z
	case 2:
		goto A
	case 3:
		goto B
	case 4:
		goto ai
	default:
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 4
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ap + 84920
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ap + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ap + 27635
	ej = m.G15
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = m.Env.PyErr_Format(m, ek, ap+124861, b+48)
	a = m.M
d:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aM == 0 {
		goto i
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < d7 {
		goto i
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = d8
	if d8 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
i:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aN == 0 {
		goto j
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < d9 {
		goto j
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ea
	if ea != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
j:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aO == 0 {
		goto k
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eb {
		goto k
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = ec
	if ec != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
k:
	ed = m.G1
	Fn5700(m, ed+84869, 1301, ed+3818)
	a = m.M
	an = 0
e:
	m.G0 = b + 160
	return an
c:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aL == 0 {
		goto d
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < d5 {
		goto d
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = d6
	if d6 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 4
	aK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aK + 84920
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aK + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aK + 27635
	fr = m.G15
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = m.Env.PyErr_Format(m, fs, aK+124861, b+80)
	a = m.M
	goto c
ak:
	am = E + 2
	goto a
al:
	am = E + 3
	goto a
f:
	et = *(*int32)(unsafe.Add(a, uint32(b)+124))
	d = *(*int32)(unsafe.Add(a, uint32(b)+120))
	eu = *(*int32)(unsafe.Add(a, uint32(b)+116))
	F = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bN = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bN {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bN + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = et
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = eu
	ev = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = F
	c = m.Env.PyObject_VectorcallMethod(m, ew, b+128, int32(-2147483644), int32(0))
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bO {
		goto C
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bP
	if bP != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
C:
	if c != 0 {
		goto an
	}
	bQ = m.G1
	Fn5700(m, bQ+84869, 1308, bQ+3818)
	a = m.M
	o = 0
b:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aG == 0 {
		goto l
	}
	dX = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dX {
		goto l
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dY
	if dY != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
l:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aH == 0 {
		goto m
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dZ {
		goto m
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = d0
	if d0 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
m:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aI == 0 {
		goto n
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < d1 {
		goto n
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = d2
	if d2 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
n:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aJ == 0 {
		an = o
		goto e
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < d3 {
		an = o
		goto e
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = d4
	if d4 != 0 {
		an = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	an = o
	goto e
D:
	bG = 0
	bH = (bG - l2) & 3
	if bH == bG {
		a0 = l2
		goto ao
	}
	aY = b + 112 + l2<<2
	bI = bH
	aZ = l2
ap:
	eo = *(*int32)(unsafe.Add(a, uint32(aY)))
	if eo == 0 {
		am = aZ
		goto a
	}
	bJ = aZ + 1
	bK = bI + -1
	if bK != 0 {
		aY = aY + 4
		bI = bK
		aZ = bJ
		goto ap
	}
	a0 = bJ
ao:
	if uint32(l2+-1) < 3 {
		goto f
	}
	D = b + 112 + a0<<2
	E = a0
aq:
	ep = *(*int32)(unsafe.Add(a, uint32(D)))
	if ep == 0 {
		am = E
		goto a
	}
	eq = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if eq != 0 {
		goto ar
	}
	am = E + 1
	goto a
ah:
	em = m.G1
	en = Fn5903(m, l3, bx, b+128, b+112, l2, ao, em+84920)
	a = m.M
	if en < 0 {
		goto c
	}
	goto D
y:
	if l2 != 4 {
		goto aj
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	bC = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bC {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bC + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bD {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bD + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bE {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bE + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bF {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bF + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aX
	goto f
z:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)))
	bB = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bB {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bB + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aT
	eh = m.G1
	ei = Fn5903(m, l3, bx, b+128, b+112, l2, ao, eh+84920)
	a = m.M
	if ei < 0 {
		goto c
	}
	if 3 < uint32(l2) {
		goto f
	}
	goto D
A:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bA {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bA + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aS
	goto z
B:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bz {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bz + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aR
	goto A
ai:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	by = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < by {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = by + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aQ
	goto B
ar:
	er = *(*int32)(unsafe.Add(a, uint32(D+8)))
	if er == 0 {
		goto ak
	}
	es = *(*int32)(unsafe.Add(a, uint32(D+12)))
	if es == 0 {
		goto al
	}
	bL = 4
	bM = E + bL
	if bM != bL {
		D = D + 16
		E = bM
		goto aq
	}
	goto f
an:
	bR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ex = m.G13
	if bR == ex {
		goto aA
	}
	ey = m.G14
	if bR != ey {
		goto aB
	}
	bS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bS != 2 {
		J = bS
		goto E
	}
	bT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bU {
		bV = bT
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bU + 1
	ez = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bV = ez
aC:
	a1 = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(a1)))
	if bW <= 1073741823 {
		b2 = bW
		a3 = a1
		b3 = aq
		goto F
	}
	K = a1
	L = aq
G:
	b4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b4 {
		i = K
		j = L
		goto g
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b5
	if b5 == 0 {
		cb = c
		cc = K
		cd = L
		goto H
	}
	i = K
	j = L
g:
	ce = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[50])))
	a5 = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[51])))
	eL = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, eK, a5, eL)
	a = m.M
	if P == 0 {
		goto aD
	}
	cf = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cf {
		k = P
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = cf + 1
	k = P
I:
	eP = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[52])))
	eQ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(eQ)+72))
	if cj == 0 {
		goto aE
	}
	eR = m.T0[cj].(func(*base.Module, int32, int32) int32)(m, k, ci)
	a = m.M
	e = eR
aF:
	if e != 0 {
		goto aG
	}
	dl = 0
	dm = k
	dn = 1309
aH:
	do = 0
	bb = dl
	bc = dm
	bd = do
	be = dn
	bf = do
J:
	bg = bb
	bh = 0
	bi = bc
	bj = bd
	bk = be
	bl = bf
K:
	dp = bg
	dq = bh
	dr = bi
	ds = bj
	dt = 0
	du = bk
	dv = bl
aI:
	S = dp
	T = dq
	U = dr
	V = ds
	W = dt
	X = i
	Y = du
	Z = dv
	aa = 0
	ab = j
L:
	dB = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dB {
		ac = S
		ad = T
		ae = V
		af = W
		ag = X
		ah = Y
		ai = Z
		w = aa
		aj = ab
		goto o
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dC
	if dC != 0 {
		ac = S
		ad = T
		ae = V
		af = W
		ag = X
		ah = Y
		ai = Z
		w = aa
		aj = ab
		goto o
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	ac = S
	ad = T
	ae = V
	af = W
	ag = X
	ah = Y
	ai = Z
	w = aa
	aj = ab
o:
	if w == 0 {
		goto p
	}
	dD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dD {
		goto p
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dE
	if dE != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
p:
	if ac == 0 {
		x = ad
		y = ae
		z = af
		ak = ag
		aC = ah
		A = ai
		al = aj
		goto q
	}
	au = ac
	av = ad
	aw = ae
	ax = af
	ay = ag
	az = ah
	aA = ai
	aB = aj
aJ:
	dF = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dF {
		x = av
		y = aw
		z = ax
		ak = ay
		aC = az
		A = aA
		al = aB
		goto q
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dG
	if dG != 0 {
		x = av
		y = aw
		z = ax
		ak = ay
		aC = az
		A = aA
		al = aB
		goto q
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	x = av
	y = aw
	z = ax
	ak = ay
	aC = az
	A = aA
	al = aB
q:
	if y == 0 {
		goto r
	}
	dH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dH {
		goto r
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dI
	if dI != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
r:
	if A == 0 {
		goto s
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dJ {
		goto s
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dK
	if dK != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
s:
	if x == 0 {
		goto t
	}
	dL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dL {
		goto t
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dM
	if dM != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
t:
	if z == 0 {
		goto u
	}
	dN = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dN {
		goto u
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dO
	if dO != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
u:
	dP = m.G1
	Fn5700(m, dP+84869, aC, dP+3818)
	a = m.M
	bw = 0
	if al == bw {
		B = bw
		C = ak
		goto v
	}
	aD = bw
	aE = ak
	aF = al
aK:
	dQ = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dQ {
		B = aD
		C = aE
		goto v
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dR
	if dR != 0 {
		B = aD
		C = aE
		goto v
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	B = aD
	C = aE
v:
	if C == 0 {
		o = B
		goto b
	}
	dS = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dS {
		o = B
		goto b
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dT
	if dT != 0 {
		o = B
		goto b
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	o = B
	goto b
h:
	dU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dU {
		goto M
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dV
	if dV != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
M:
	dW = m.G1
	Fn5700(m, dW+84869, 1308, dW+3818)
	a = m.M
	o = 0
	goto b
N:
	if bo == 0 {
		ac = bm
		ad = bn
		ae = bp
		af = bq
		ag = br
		ah = bs
		ai = bt
		w = bu
		aj = bv
		goto o
	}
	S = bm
	T = bn
	U = bo
	V = bp
	W = bq
	X = br
	Y = bs
	Z = bt
	aa = bu
	ab = bv
	goto L
O:
	dx = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dx {
		goto P
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dy
	if dy != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
P:
	fn = Fn5919(m)
	a = m.M
	if fn != 0 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dw
	dz = m.G1
	if q != 0 {
		goto aM
	}
	dA = 27635
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dz + dA
	fo = m.G9
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	fq = m.Env.PyErr_Format(m, fp, dz+53039, b+32)
	a = m.M
aL:
	v = 0
	bm = v
	bn = v
	bo = q
	bp = v
	bq = v
	br = v
	bs = 1308
	bt = v
	bu = v
	bv = 0
	goto N
H:
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
	i = cc
	j = cd
	goto g
aB:
	g = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if g == 0 {
		goto h
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b6 {
		goto Q
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b7
	if b7 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Q:
	eH = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(eH)+112))
	q = m.T0[a4].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if q != 0 {
		goto aO
	}
	dw = 0
	goto O
F:
	*(*int32)(unsafe.Add(a, uint32(a3))) = b2 + 1
	K = a3
	L = b3
	goto G
aP:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b0 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < b0 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = b0 + 1
aQ:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	b1 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741824 <= b1 {
		K = a2
		L = ar
		goto G
	}
	b2 = b1
	a3 = a2
	b3 = ar
	goto F
E:
	if J < 3 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	eA = m.G1
	eB = m.G9
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = m.Env.PyErr_Format(m, eC, eA+124945, b)
	a = m.M
	goto h
aA:
	bX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bX == 2 {
		goto aP
	}
	J = bX
	goto E
aR:
	if J < 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = J
	bY = m.G1
	if J == 1 {
		goto aS
	}
	bZ = 27635
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bY + bZ
	eE = m.G9
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = m.Env.PyErr_Format(m, eF, bY+53039, b+16)
	a = m.M
	goto h
aS:
	bZ = 125320
	goto aT
aO:
	N = m.T0[a4].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if N == 0 {
		dw = 1
		goto O
	}
	b8 = 0
	eI = m.T0[a4].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	eJ = Fn5922(m, eI, 2)
	a = m.M
	if !(b8 <= eJ) {
		O = 0
		S = g
		T = O
		U = q
		V = b8
		W = O
		X = O
		Y = 1308
		Z = O
		aa = N
		ab = O
		goto L
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b9 {
		i = N
		j = q
		goto g
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ca
	if ca != 0 {
		i = N
		j = q
		goto g
	}
	cb = g
	cc = N
	cd = q
	goto H
R:
	dl = e
	dm = f
	dn = 1312
	goto aH
S:
	aD = dk
	aE = i
	aF = j
	goto aK
T:
	dj = m.G1
	Fn5700(m, dj+84869, 1309, dj+3818)
	a = m.M
	dk = 0
	goto S
aD:
	cg = m.Env.PyErr_Occurred(m)
	a = m.M
	if cg == 0 {
		goto aU
	}
	eM = m.G22
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = m.Env.PyErr_GivenExceptionMatches(m, cg, eN)
	a = m.M
	if eO == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aU:
	ch = Fn5703(m, a5)
	a = m.M
	if ch == 0 {
		goto T
	}
	k = ch
	goto I
aE:
	eS = m.Env.PyObject_GetAttr(m, k, ci)
	a = m.M
	e = eS
	goto aF
aG:
	ck = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ck {
		goto U
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cl
	if cl != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
U:
	eT = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[53])))
	eU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(eU)+72))
	if cn == 0 {
		goto aV
	}
	eV = m.T0[cn].(func(*base.Module, int32, int32) int32)(m, d, cm)
	a = m.M
	f = eV
aW:
	if f != 0 {
		goto aX
	}
	as = 0
	au = e
	av = as
	aw = as
	ax = as
	ay = i
	az = 1311
	aA = as
	aB = j
	goto aJ
aV:
	eW = m.Env.PyObject_GetAttr(m, d, cm)
	a = m.M
	f = eW
	goto aW
aX:
	co = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[50])))
	a6 = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[54])))
	eY = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, eX, a6, eY)
	a = m.M
	if Q == 0 {
		goto aY
	}
	cp = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cp {
		h = Q
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = cp + 1
	h = Q
V:
	e2 = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[55])))
	e3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(e3)+72))
	if ct == 0 {
		goto aZ
	}
	e4 = m.T0[ct].(func(*base.Module, int32, int32) int32)(m, d, cs)
	a = m.M
	G = e4
a0:
	cu = 1312
	if G != 0 {
		goto a1
	}
	cv = 0
	bg = e
	bh = h
	bi = f
	bj = cv
	bk = cu
	bl = cv
	goto K
aY:
	cq = m.Env.PyErr_Occurred(m)
	a = m.M
	if cq == 0 {
		goto a2
	}
	eZ = m.G22
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = m.Env.PyErr_GivenExceptionMatches(m, cq, e0)
	a = m.M
	if e1 == 0 {
		goto R
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a2:
	cr = Fn5703(m, a6)
	a = m.M
	if cr == 0 {
		goto R
	}
	h = cr
	goto V
aZ:
	e5 = m.Env.PyObject_GetAttr(m, d, cs)
	a = m.M
	G = e5
	goto a0
a1:
	e6 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e7 = m.G12
	if e6 == e7 {
		goto a3
	}
	R = h
	cA = b + 132
	H = 0
	cB = -2147483647
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = H
	l = Fn5687(m, R, cA, cB)
	a = m.M
	if H == 0 {
		goto w
	}
	cC = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cC {
		goto w
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cD
	if cD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
w:
	cE = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cE {
		goto W
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cF
	if cF != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
W:
	cG = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cG {
		goto X
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cH
	if cH != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
X:
	at = 0
	if l != 0 {
		goto a5
	}
	bb = e
	bc = f
	bd = 0
	be = cu
	bf = at
	goto J
a3:
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cw = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < cw {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = cw + 1
a6:
	cx = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < cx {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = cx + 1
a7:
	cy = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cy {
		goto Y
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cz
	if cz != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Y:
	R = a7
	cA = b + 128
	H = a8
	cB = 2
	goto a4
a5:
	e8 = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[56])))
	e9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(e9)+72))
	if cJ == 0 {
		goto a8
	}
	fa = m.T0[cJ].(func(*base.Module, int32, int32) int32)(m, d, cI)
	a = m.M
	n = fa
a9:
	if n != 0 {
		goto ba
	}
	bb = e
	bc = f
	bd = l
	be = 1313
	bf = at
	goto J
a8:
	fb = m.Env.PyObject_GetAttr(m, d, cI)
	a = m.M
	n = fb
	goto a9
ba:
	fc = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[57])))
	fd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(fd)+72))
	if cL == 0 {
		goto bb
	}
	fe = m.T0[cL].(func(*base.Module, int32, int32) int32)(m, d, cK)
	a = m.M
	p = fe
bc:
	if p != 0 {
		goto bd
	}
	bg = e
	bh = n
	bi = f
	bj = l
	bk = 1314
	bl = at
	goto K
bb:
	ff = m.Env.PyObject_GetAttr(m, d, cK)
	a = m.M
	p = ff
	goto bc
bd:
	fg = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[58])))
	fh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(fh)+72))
	if cN == 0 {
		goto be
	}
	fi = m.T0[cN].(func(*base.Module, int32, int32) int32)(m, d, cM)
	a = m.M
	r = fi
bf:
	if r != 0 {
		goto bg
	}
	dp = e
	dq = n
	dr = f
	ds = l
	dt = p
	du = 1315
	dv = at
	goto aI
be:
	fj = m.Env.PyObject_GetAttr(m, d, cM)
	a = m.M
	r = fj
	goto bf
bg:
	fk = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fl = m.G12
	if fk == fl {
		goto bh
	}
	cS = b + 128 | 4
	I = e
	cT = -2147483647
	s = 0
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = s
	fm = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[59])))
	if t != 0 {
		goto bj
	}
	dc = I
	dd = n
	de = f
	df = l
	dg = p
	dh = r
	di = s
bk:
	bm = dc
	bn = dd
	bo = de
	bp = df
	bq = dg
	br = i
	bs = 1309
	bt = dh
	bu = di
	bv = j
	goto N
bh:
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < cO {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = cO + 1
bl:
	cP = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cP {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = cP + 1
bm:
	cQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cQ {
		goto Z
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cR
	if cR != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Z:
	cS = b + 128
	I = a9
	cT = 2
	s = ba
	goto bi
bj:
	cU = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cU {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = cU + 1
bn:
	cV = m.Env.PyObject_Vectorcall(m, I, cS, cT, t)
	a = m.M
	if s == 0 {
		goto x
	}
	cW = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cW {
		goto x
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cX
	if cX != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
x:
	cY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cY {
		goto aa
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cZ
	if cZ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aa:
	c0 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c0 {
		goto ab
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = c1
	if c1 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ab:
	c2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c2 {
		goto ac
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c3
	if c3 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ac:
	c4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c4 {
		goto ad
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c5
	if c5 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ad:
	c6 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < c6 {
		goto ae
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = c7
	if c7 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ae:
	c8 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c8 {
		goto af
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c9
	if c9 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
af:
	da = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < da {
		goto ag
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = db
	if db != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ag:
	if cV != 0 {
		dk = cV
		goto S
	}
	u = 0
	dc = u
	dd = u
	de = u
	df = u
	dg = u
	dh = u
	di = u
	goto bk
aM:
	dA = 125320
	goto aN
}
func Fn9090(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dN = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dN
	eY = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[63])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 79724
	d5 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto ai
	}
	bU = z + 6745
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
	bW = z + 27635
an:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bW
	d6 = m.G15
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = m.Env.PyErr_Format(m, d7, z+124861, b)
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
	Fn8765(m, b7+79703, 2727, b7+3787)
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
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[66])))
	h = Fn8751(m, y, ea)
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
	Fn8765(m, dv+79703, az, dv+3787)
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
	d2 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[67])))
	bS = 1
	d4 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[68])))
	y = Fn8750(m, d3, b+64, bS, d4, bS)
	a = m.M
	if y != 0 {
		goto ao
	}
	bT = m.G1
	Fn8765(m, bT+79703, 2760, bT+3787)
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
	dP = Fn8903(m, l3, l1+l2<<2, b+64, b+96, l2, aG, dO+79724)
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
	aa = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[64])))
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
	ac = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[65])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ad + 79724
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ad + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ad + 125320
	dV = m.G15
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = m.Env.PyErr_Format(m, dW, ad+124861, b+32)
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
	al = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[64])))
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
	an = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[65])))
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
	bU = z + 7219
	goto aj
ak:
	bV = 1
	goto al
am:
	bW = z + 125320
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
	q = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[69])))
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
	Fn8765(m, co+79703, 2762, co+3787)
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
	cq = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[70])))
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
	Fn8765(m, c7+79703, o, c7+3787)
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
	c9 = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[70])))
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
	ei = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[71])))
	a6 = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[72])))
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
	cw = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[73])))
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
	cv = Fn8768(m, a6)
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
	cH = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[70])))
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
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[74])))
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
	ey = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ey
	ay = 2770
	ez = m.G4
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	R = Fn8758(m, eA, b+68, -2147483647)
	a = m.M
	if R == cS {
		o = ay
		goto a
	}
	a8 = 0
	Fn8800(m, R, a8, a8, a8)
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
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[76])))
	if eC == 0 {
		goto U
	}
	eD = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[70])))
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
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[72])))
	n = Fn8752(m, eI)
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
	cX = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[73])))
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
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[77])))
	eP = m.G57
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	c6 = 0
	Fn8800(m, eQ, eO, c6, c6)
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
	u = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[78])))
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
	eX = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[79])))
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
func Fn9092(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aT, cu, b, aU, G, aV, aj, aW, ak, aX, al, aY, cv, cw, am, aZ int32
	var an, a0, ao, a1, H, cx, cy, cz, cA, cB, a2, a3, ap, aq, cC, ar int32
	var as, u, v, cD, cE, cF, cG, a4, d, e, c, z, cH, a5, cI, cJ int32
	var cK, cL, a6, cM, A, at, a7, au, a8, a9, ba, bb, B, bc, av, aw int32
	var ax, cN, cO, ay, bd, cP, az, cQ, be, n, cR, cS, cT, cU, cV, I int32
	var bf, bg, cW, cX, cY, bh, cZ, c0, bi, c1, J, aA, K, c2, c3, aB int32
	var bj, c4, L, bk, c5, c6, c7, bl, c8, c9, da, db, o, dc, dd, de int32
	var df, dg, N, bm, bn, s, bo, dh, di, bp, C, bq, O, dj, br, bs int32
	var dk, dl, dm, bt, dn, bu, aC, do, aD, bv, dp, dq, t, bw, dr, bx int32
	var by, ds, dt, du, dv, bz, dw, bA, k, aE, bB, bC, dx, dy, p, dz int32
	var dA, dB, dC, dD, aF, bD, bE, bF, bG, bH, bI, w, dE, bJ, dF, dG int32
	var dH, dI, dJ, dK, dL, dM, dN, dO, dP, P, dQ, bK, dR, dS, dT, dU int32
	var dV, dW, dX, dY, dZ, d0, d1, Q, g, aG, d2, bL, d3, d4, d5, d6 int32
	var d7, d8, d9, ea, eb, ec, ed, D, x, aH, ee, bM, ef, eg, eh, ei int32
	var ej, ek, el, em, en, eo, ep, R, q, aI, eq, er, es, bN, et, eu int32
	var ev, bO, aJ, aK, aL, aM, bP, bQ, bR, bS, aN, bT, bU, bV, bW, ew int32
	var ex, S, T, bX, bY, aO, bZ, aP, ey, b0, ez, eA, eB, eC, eD, eE int32
	var eF, eG, eH, eI, eJ, U, l, aQ, eK, b1, eL, eM, eN, eO, eP, eQ int32
	var eR, eS, eT, eU, eV, V, b2, r, b3, eW, eX, b4, eY, eZ, aR, b5 int32
	var b6, b7, b8, W, b9, ca, cb, cc, cd, aS, ce, h, i, j, cf, X int32
	var Y, Z, aa, ab, cg, f, ac, ch, ci, ad, cj, ck, ae, cl, cm, E int32
	var af, e0, e1, e2, ag, cn, co, ah, cp, cq, ai, cr, cs, ct, F int32
	var e3, e4 int64
	var e5, e6, y, e7, e8 float64
	_, _ = cz, e2
	aT = 0
	cu = m.G0
	b = cu - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	aU = m.G1
	e3 = *(*int64)(unsafe.Add(a, uint32(aU)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(aU)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e4
	if l3 == aT {
		goto u
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto h
	}
	if G == 0 {
		goto u
	}
	aV = l1 + l2<<2
	switch l2 {
	case 0:
		goto X
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto Y
	default:
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 13858
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H + 27635
	cx = m.G15
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = m.Env.PyErr_Format(m, cy, H+124861, b)
	a = m.M
i:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ah == 0 {
		goto n
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cp {
		goto n
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cq
	if cq != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
n:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ai == 0 {
		goto o
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cr {
		goto o
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cs
	if cs != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
o:
	ct = m.G1
	Fn8765(m, ct+13837, 2846, ct+3787)
	a = m.M
	F = 0
j:
	m.G0 = b + 112
	return F
h:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ag == 0 {
		goto i
	}
	cn = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cn {
		goto i
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = co
	if co != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	goto i
g:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = af + 13858
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = af + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = af + 27635
	e0 = m.G15
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = m.Env.PyErr_Format(m, e1, af+124861, b+32)
	a = m.M
	goto h
aa:
	E = v + 2
	goto g
ab:
	E = v + 3
	goto g
ac:
	E = l2 + aq
	goto g
k:
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	e = *(*int32)(unsafe.Add(a, uint32(b)+64))
	c = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cH = m.G10
	if z != cH {
		goto ad
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cI = m.G10
	if a5 != cI {
		goto ae
	}
	e5 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	e6 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	if base.F64_gt(e5, e6) == 0 {
		goto a
	}
b:
	do = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[82])))
	bv = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bv {
		f = aD
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bv + 1
	dp = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[82])))
	f = dq
c:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ac == 0 {
		goto p
	}
	ch = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ch {
		goto p
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ci
	if ci != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
p:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ad == 0 {
		goto q
	}
	cj = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cj {
		goto q
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ck
	if ck != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
q:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ae == 0 {
		F = f
		goto j
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cl {
		F = f
		goto j
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cm
	if cm != 0 {
		F = f
		goto j
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	F = f
	goto j
x:
	a2 = 3
	a3 = l2 & a2
	if a3 == a2 {
		as = l2
		goto af
	}
	ap = b + 64 + l2<<2
	aq = 0
ag:
	cC = *(*int32)(unsafe.Add(a, uint32(ap)))
	if cC == 0 {
		goto ac
	}
	ar = aq + 1
	if a3^ar != 3 {
		ap = ap + 4
		aq = ar
		goto ag
	}
	as = l2 + ar
af:
	if uint32(l2) < 3 {
		goto k
	}
	u = b + 64 + as<<2
	v = as
ah:
	cD = *(*int32)(unsafe.Add(a, uint32(u)))
	if cD == 0 {
		E = v
		goto g
	}
	cE = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if cE != 0 {
		goto ai
	}
	E = v + 1
	goto g
X:
	cA = m.G1
	cB = Fn8903(m, l3, aV, b+80, b+64, l2, G, cA+13858)
	a = m.M
	if cB < 0 {
		goto h
	}
	goto x
u:
	if l2 != 3 {
		goto Z
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	aZ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aZ {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aZ + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = am
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < a0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = a0 + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < a1 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = a1 + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ao
	goto k
v:
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	aY = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aY {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aY + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = al
	cv = m.G1
	cw = Fn8903(m, l3, aV, b+80, b+64, l2, G, cv+13858)
	a = m.M
	if cw < 0 {
		goto h
	}
	if 2 < uint32(l2) {
		goto k
	}
	goto x
w:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aX {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aX + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ak
	goto v
Y:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aW {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aW + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aj
	goto w
ai:
	cF = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if cF == 0 {
		goto aa
	}
	cG = *(*int32)(unsafe.Add(a, uint32(u+12)))
	if cG == 0 {
		goto ab
	}
	a4 = v + 4
	if a4 != 3 {
		u = u + 16
		v = a4
		goto ah
	}
	goto k
l:
	Fn8733(m, Z)
	a = m.M
	Fn8733(m, X)
	a = m.M
	Fn8733(m, Y)
	a = m.M
	Fn8733(m, aa)
	a = m.M
	cg = m.G1
	Fn8765(m, cg+13837, ab, cg+3787)
	a = m.M
	f = 0
	goto c
d:
	cf = 0
	X = cf
	Y = cf
	Z = h
	aa = i
	ab = j
	goto l
r:
	ce = 0
	h = ce
	i = ce
	j = aS
	goto d
y:
	h = cd
	i = 0
	j = 2848
	goto d
ap:
	t = 0
	bw = Fn8904(m, c, d)
	a = m.M
	if t <= bw {
		goto aq
	}
	h = 0
	i = t
	j = 2850
	goto d
a:
	dj = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[83])))
	if d == br {
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dk = m.G26
	if bs != dk {
		goto ar
	}
	dl = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aC = dl & 1
z:
	if aC == 0 {
		goto ap
	}
	goto b
m:
	if 0 < O {
		goto b
	}
	goto a
s:
	if C == 0 {
		goto a
	}
	if A&2 != 0 {
		goto as
	}
	bq = C
at:
	O = bq
	goto m
t:
	aS = 2848
	goto r
A:
	if bp == 0 {
		goto a
	}
	goto b
au:
	dh = *(*int32)(unsafe.Add(a, uint32(c)+12))
	di = *(*int32)(unsafe.Add(a, uint32(d)+12))
	C = dh - di
	goto s
e:
	bo = 0
	if bo <= s {
		bp = s
		goto A
	}
	cd = bo
	goto y
f:
	o = m.Env.PyObject_RichCompare(m, c, d, int32(4))
	a = m.M
	if o == 0 {
		goto t
	}
	dc = m.G18
	if o == dc {
		goto B
	}
	dd = m.G17
	if o == dd {
		goto B
	}
	de = m.G5
	if o != de {
		goto av
	}
B:
	df = m.G18
	N = base.B2i32(o == df)
aw:
	bm = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bm {
		s = N
		goto e
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bn
	if bn != 0 {
		s = N
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	s = N
	goto e
ad:
	cL = m.G26
	if z != cL {
		goto ax
	}
	if c == d {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cM = m.G26
	if a6 != cM {
		goto ay
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	at = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if A != at {
		goto az
	}
	B = int32(uint32(A) >> 3)
aA:
	if B == 0 {
		goto a
	}
	if B == 1 {
		goto au
	}
	bc = B<<2 + 8
	av = B
	aw = c + bc
	ax = d + bc
aB:
	cN = *(*int32)(unsafe.Add(a, uint32(aw)))
	cO = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = cN - cO
	if uint32(av) < 2 {
		C = ay
		goto s
	}
	bd = -4
	if ay == 0 {
		av = av + -1
		aw = aw + bd
		ax = ax + bd
		goto aB
	}
	C = ay
	goto s
ae:
	cJ = m.G26
	if a5 != cJ {
		goto f
	}
	cK = Fn9002(m, c, d)
	a = m.M
	s = cK
	goto e
ax:
	cW = m.G27
	if z != cW {
		goto aC
	}
	if c == d {
		goto a
	}
	cX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cY = m.G27
	if cX != cY {
		goto f
	}
	bh = m.Env.PyUnicode_Compare(m, c, d)
	a = m.M
	if bh != -1 {
		goto aD
	}
	cZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cZ != 0 {
		goto t
	}
aD:
	if bh <= 0 {
		goto a
	}
	goto b
ay:
	cP = m.G10
	if a6 != cP {
		goto f
	}
	y = *(*float64)(unsafe.Add(a, uint32(d)+8))
	az = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(az) {
		goto aE
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.F64_lt(y, base.F64_convert_i32_s(cQ*(1-az&3))) == 0 {
		goto a
	}
	goto b
az:
	a7 = 3
	au = A & a7
	a8 = at & a7
	if !(uint32(au) <= uint32(a8)) {
		O = -1
		goto m
	}
	if !(uint32(a8) <= uint32(au)) {
		O = 1
		goto m
	}
	a9 = 3
	ba = int32(uint32(A) >> (uint(a9) % 32))
	bb = (ba - int32(uint32(at)>>(uint(a9)%32))) * (1 - au)
	if bb != 0 {
		O = bb
		goto m
	}
	B = ba
	goto aA
aE:
	if uint64(base.I64_reinterpret_f64(y)<<1) < 18437736874454810624 {
		goto aF
	}
	if base.F64_lt(y, float64(0)) == 0 {
		goto a
	}
	goto b
aF:
	be = az & 3
	if base.F64_ge(y, float64(0)) == 0 {
		goto aG
	}
	if 1 < uint32(be) {
		goto a
	}
	if base.F64_lt(y, float64(1.073741824e+09)) != 0 {
		goto b
	}
aH:
	n = m.Env.PyObject_RichCompare(m, c, d, int32(4))
	a = m.M
	if n == 0 {
		goto t
	}
	cR = m.G18
	if n == cR {
		goto C
	}
	cS = m.G17
	if n == cS {
		goto C
	}
	cT = m.G5
	if n != cT {
		goto aI
	}
C:
	cU = m.G18
	I = base.B2i32(n == cU)
aJ:
	bf = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bf {
		s = I
		goto e
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bg
	if bg != 0 {
		s = I
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	s = I
	goto e
aG:
	if be == 0 {
		goto b
	}
	if base.F64_gt(y, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto aH
aI:
	cV = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	I = cV
	goto aJ
aC:
	c0 = m.G31
	if z != c0 {
		goto aK
	}
	if c == d {
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c1 = m.G31
	if bi != c1 {
		goto aL
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if J < aA {
		goto aM
	}
	K = aA
aN:
	if K != 0 {
		goto aO
	}
	if J == 0 {
		goto a
	}
	goto b
aK:
	c7 = m.G32
	if z != c7 {
		goto f
	}
	if c == d {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c8 = m.G32
	if bl != c8 {
		goto aP
	}
	c9 = Fn9094(m, c, d)
	a = m.M
	if c9 == 0 {
		goto a
	}
	goto b
aL:
	c5 = m.G32
	if bi != c5 {
		goto f
	}
	c6 = Fn9093(m, c, d)
	a = m.M
	if c6 == 0 {
		goto a
	}
	goto b
aO:
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	aB = c2 - c3
	if K < 2 {
		L = aB
		goto D
	}
	if aB != 0 {
		L = aB
		goto D
	}
	bj = 16
	c4 = m.Env.Memcmp(m, c+bj, d+bj, K)
	a = m.M
	L = c4
D:
	if L != 0 {
		goto aQ
	}
	bk = J - aA
aR:
	if 0 < bk {
		goto b
	}
	goto a
aM:
	K = J
	goto aN
aQ:
	bk = L
	goto aR
aP:
	da = m.G31
	if bl != da {
		goto f
	}
	db = Fn9095(m, c, d)
	a = m.M
	bp = db
	goto A
av:
	dg = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	N = dg
	goto aw
as:
	bq = 0 - C
	goto at
ar:
	dm = m.G10
	if bs == dm {
		e7 = *(*float64)(unsafe.Add(a, uint32(d)+8))
		aC = base.F64_eq(e7, float64(0))
		goto z
	}
	bt = 0
	dn = m.Env.PyObject_RichCompare(m, d, br, int32(2))
	a = m.M
	bu = Fn8919(m, dn)
	a = m.M
	if bu < bt {
		cd = bt
		goto y
	}
	aC = bu
	goto z
aq:
	if bw == 0 {
		goto aS
	}
	dr = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[84])))
	if c == bx {
		goto aT
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ds = m.G26
	if by != ds {
		goto aU
	}
	dt = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dt&-6 != 8 {
		goto E
	}
	du = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aO = base.B2i32(du == 1)
F:
	if aO == 0 {
		goto E
	}
aT:
	bZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bZ {
		f = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bZ + 1
	f = e
	goto c
E:
	aP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ey = m.G27
	if aP != ey {
		goto aV
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b0 {
		l = e
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = b0 + 1
	l = e
G:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eK = m.G27
	if aQ != eK {
		goto aW
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b1 {
		r = c
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b1 + 1
	r = c
H:
	b3 = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eX
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l
	b4 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	eY = *(*int32)(unsafe.Add(a, uint32(l)+8))
	eZ = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aR = 2
	b5 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	b6 = 25
	b7 = 31
	b8 = 7
	W = Fn8938(m, b+80, 4, eY+eZ+aR, b5<<(uint(b6)%32)>>(uint(b7)%32)+int32(uint32(b5)>>(uint(aR)%32))&b8|(b4<<(uint(b6)%32)>>(uint(b7)%32)+int32(uint32(b4)>>(uint(aR)%32))&b8))
	a = m.M
	if W != 0 {
		goto aX
	}
	X = l
	Y = r
	Z = 0
	aa = t
	ab = 2851
	goto l
aS:
	k = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = k
	aE = 2852
	if k != 0 {
		goto aY
	}
	h = 0
	i = t
	j = aE
	goto d
aU:
	dv = m.G10
	if by == dv {
		e8 = *(*float64)(unsafe.Add(a, uint32(c)+8))
		aO = base.F64_eq(e8, float64(1))
		goto F
	}
	bz = 0
	dw = m.Env.PyObject_RichCompare(m, c, bx, int32(2))
	a = m.M
	bA = Fn8919(m, dw)
	a = m.M
	if bz <= bA {
		aO = bA
		goto F
	}
	h = bz
	i = 0
	j = 2851
	goto d
aY:
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bB {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bB + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = c
	bC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bC {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bC + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = d
	dx = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[87])))
	p = m.Env.PyObject_RichCompare(m, k, dy, int32(2))
	a = m.M
	if p == 0 {
		h = k
		i = t
		j = aE
		goto d
	}
	dz = m.G18
	if p == dz {
		goto I
	}
	dA = m.G17
	if p == dA {
		goto I
	}
	dB = m.G5
	if p != dB {
		goto a1
	}
I:
	dC = m.G18
	aF = base.B2i32(p == dC)
a2:
	bD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bD {
		goto J
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bE
	if bE != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
J:
	bF = 0
	if aF < bF {
		h = k
		i = bF
		j = aE
		goto d
	}
	bG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bG {
		goto K
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bH
	if bH != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
K:
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bI
	w = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aF == bI {
		goto a3
	}
	dE = m.G27
	if w != dE {
		goto a4
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bJ {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bJ + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = e
a6:
	ew = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[88])))
	S = Fn8935(m, b+108, ex)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if S != 0 {
		goto a7
	}
	h = T
	i = 0
	j = 2853
	goto d
a1:
	dD = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	aF = dD
	goto a2
a3:
	dQ = m.G27
	if w != dQ {
		goto a8
	}
	bK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bK {
		g = e
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bK + 1
	g = e
L:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d2 = m.G27
	if aG != d2 {
		goto a9
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bL {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bL + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	x = c
bb:
	aH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ee = m.G27
	if aH != ee {
		goto bc
	}
	bM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bM {
		q = d
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bM + 1
	q = d
M:
	aI = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = er
	es = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = es
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	bN = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	et = *(*int32)(unsafe.Add(a, uint32(g)+8))
	eu = *(*int32)(unsafe.Add(a, uint32(x)+8))
	ev = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(x)+16))
	aJ = 25
	aK = 31
	aL = 2
	aM = 7
	bP = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bQ = Fn8938(m, b+80, 6, et+eu+ev+3, bO<<(uint(aJ)%32)>>(uint(aK)%32)+int32(uint32(bO)>>(uint(aL)%32))&aM|(bN<<(uint(aJ)%32)>>(uint(aK)%32)+int32(uint32(bN)>>(uint(aL)%32))&aM)|(bP<<(uint(aJ)%32)>>(uint(aK)%32)+int32(uint32(bP)>>(uint(aL)%32))&aM))
	a = m.M
	if bQ != 0 {
		goto bd
	}
	X = 0
	Y = q
	Z = x
	aa = g
	ab = 2854
	goto l
a4:
	dF = m.G26
	if w != dF {
		goto be
	}
	dG = m.G26
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+44))
	dI = m.T0[dH].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	P = dI
N:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = P
	if P != 0 {
		goto a6
	}
	aS = 2853
	goto r
be:
	dJ = m.G10
	if w == dJ {
		dK = m.G10
		dL = *(*int32)(unsafe.Add(a, uint32(dK)+44))
		dM = m.T0[dL].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		P = dM
		goto N
	}
	dN = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[90])))
	dP = m.Env.PyObject_Format(m, e, dO)
	a = m.M
	P = dP
	goto N
a8:
	dR = m.G26
	if w != dR {
		goto bf
	}
	dS = m.G26
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+44))
	dU = m.T0[dT].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	Q = dU
O:
	if Q != 0 {
		g = Q
		goto L
	}
	aS = 2854
	goto r
bf:
	dV = m.G10
	if w == dV {
		dW = m.G10
		dX = *(*int32)(unsafe.Add(a, uint32(dW)+44))
		dY = m.T0[dX].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		Q = dY
		goto O
	}
	dZ = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[90])))
	d1 = m.Env.PyObject_Format(m, e, d0)
	a = m.M
	Q = d1
	goto O
a9:
	d3 = m.G26
	if aG != d3 {
		goto bg
	}
	d4 = m.G26
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+44))
	d6 = m.T0[d5].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	D = d6
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = D
	if D != 0 {
		x = D
		goto bb
	}
	h = 0
	i = g
	j = 2854
	goto d
bg:
	d7 = m.G10
	if aG == d7 {
		d8 = m.G10
		d9 = *(*int32)(unsafe.Add(a, uint32(d8)+44))
		ea = m.T0[d9].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		D = ea
		goto P
	}
	eb = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[90])))
	ed = m.Env.PyObject_Format(m, c, ec)
	a = m.M
	D = ed
	goto P
bc:
	ef = m.G26
	if aH != ef {
		goto bh
	}
	eg = m.G26
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+44))
	ei = m.T0[eh].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	R = ei
Q:
	if R != 0 {
		q = R
		goto M
	}
	h = x
	i = g
	j = 2854
	goto d
bh:
	ej = m.G10
	if aH == ej {
		ek = m.G10
		el = *(*int32)(unsafe.Add(a, uint32(ek)+44))
		em = m.T0[el].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		R = em
		goto Q
	}
	en = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[90])))
	ep = m.Env.PyObject_Format(m, d, eo)
	a = m.M
	R = ep
	goto Q
bd:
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
	aN = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bT = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bT {
		goto S
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = bU
	if bU != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	bV = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bV {
		goto T
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bW
	if bW != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
T:
	f = bQ
	goto c
a7:
	bX = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bX {
		f = S
		goto c
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bY
	if bY != 0 {
		f = S
		goto c
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	f = S
	goto c
aV:
	ez = m.G26
	if aP != ez {
		goto bi
	}
	eA = m.G26
	eB = *(*int32)(unsafe.Add(a, uint32(eA)+44))
	eC = m.T0[eB].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	U = eC
U:
	if U != 0 {
		l = U
		goto G
	}
	h = 0
	i = t
	j = 2851
	goto d
bi:
	eD = m.G10
	if aP == eD {
		eE = m.G10
		eF = *(*int32)(unsafe.Add(a, uint32(eE)+44))
		eG = m.T0[eF].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		U = eG
		goto U
	}
	eH = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[90])))
	eJ = m.Env.PyObject_Format(m, e, eI)
	a = m.M
	U = eJ
	goto U
aW:
	eL = m.G26
	if aQ != eL {
		goto bj
	}
	eM = m.G26
	eN = *(*int32)(unsafe.Add(a, uint32(eM)+44))
	eO = m.T0[eN].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	V = eO
V:
	if V != 0 {
		r = V
		goto H
	}
	b2 = 0
	X = l
	Y = b2
	Z = b2
	aa = t
	ab = 2851
	goto l
bj:
	eP = m.G10
	if aQ == eP {
		eQ = m.G10
		eR = *(*int32)(unsafe.Add(a, uint32(eQ)+44))
		eS = m.T0[eR].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		V = eS
		goto V
	}
	eT = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[90])))
	eV = m.Env.PyObject_Format(m, c, eU)
	a = m.M
	V = eV
	goto V
aX:
	b9 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b9 {
		goto W
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ca
	if ca != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
W:
	cb = *(*int32)(unsafe.Add(a, uint32(r)))
	if !(cb <= 1073741823) {
		f = W
		goto c
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cc
	if cc != 0 {
		f = W
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	f = W
	goto c
}
func Fn10554(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cQ, b, aQ, cR, W, aR, as, aS, at, aT, au, cS, cT, av, aU, aw int32
	var aV, X, cU, cV, cW, ax, cX, cY, aW, ay, az, aX, cZ, aY, aZ, aA int32
	var D, E, c0, c1, c2, c3, a0, c4, a1, a2, g, c5, a3, c6, c7, i int32
	var a4, c8, c9, p, a5, aB, a6, a7, a8, da, a9, Y, ba, db, dc, dd int32
	var bb, bc, bd, c, Z, de, df, be, dg, bf, dh, bg, di, dj, h, dk int32
	var bh, dl, bi, aC, dm, dn, bj, do, dp, dq, dr, bk, aa, bl, bm, bn int32
	var bo, ds, bp, dt, bq, du, dv, j, br, dw, bs, dx, bt, dy, dz, bu int32
	var dA, dB, dC, dD, bv, bw, f, bx, by, dE, v, dF, ab, bz, dG, aD int32
	var bA, dH, bB, bC, w, dI, dJ, dK, dL, dM, ac, bD, bE, dN, G, aE int32
	var bF, aF, bG, bH, bI, bJ, H, bK, aG, aH, aI, dO, dP, aJ, bL, dQ int32
	var dR, I, dS, dT, J, bM, ad, q, bN, bO, dU, bP, dV, bQ, dW, dX int32
	var k, dY, dZ, d0, d1, bR, x, y, z, bS, bT, aK, bU, bV, bW, bX int32
	var d2, d3, d, bY, bZ, b0, d4, d5, b1, b2, d6, d7, e, K, aL, d8 int32
	var b3, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ae, b4, b5, aM int32
	var af, b6, A, ek, el, L, ag, b7, b8, em, en, N, b9, ca, cb, cc int32
	var aN, cd, ce, cf, eo, C, cg, ep, eq, ah, ch, ci, cj, ck, cl, cm int32
	var O, cn, aO, aP, ai, co, cp, cq, cr, cs, ct, cu, aj, ak, al, am int32
	var r, s, t, cv, cw, cx, l, n, o, cy, cz, cA, P, Q, R, S int32
	var cB, cC, cD, cE, cF, cG, B, u, an, cH, cI, ao, cJ, cK, T, ap int32
	var er, es, et, aq, cL, cM, ar, cN, cO, cP, U, V int32
	var eu int64
	var F float64
	_, _ = cW, et
	cQ = m.G0
	b = cQ - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aQ = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cR
	eu = *(*int64)(unsafe.Add(a, uint32(aQ)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eu
	if l3 == 0 {
		goto y
	}
	W = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if W < 0 {
		goto g
	}
	if W == 0 {
		goto y
	}
	aR = l1 + l2<<2
	switch l2 {
	case 0:
		goto W
	case 1:
		goto z
	case 2:
		goto X
	default:
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = X + 46542
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = X + 27635
	cU = m.G15
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = m.Env.PyErr_Format(m, cV, X+124861, b)
	a = m.M
h:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ar == 0 {
		goto r
	}
	cN = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cN {
		goto r
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cO
	if cO != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
r:
	cP = m.G1
	Fn10502(m, cP+46512, 117, cP+3312)
	a = m.M
	U = 0
	V = b
i:
	m.G0 = V + 80
	return U
g:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aq == 0 {
		goto h
	}
	cL = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cL {
		goto h
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cM
	if cM != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	goto h
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ap + 46542
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ap + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ap + 27635
	er = m.G15
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = m.Env.PyErr_Format(m, es, ap+124861, b+32)
	a = m.M
	goto g
Z:
	T = D + 2
	goto e
aa:
	T = D + 3
	goto e
j:
	c4 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[93])))
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	g = *(*int32)(unsafe.Add(a, uint32(b)+56))
	c5 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(c5)+72))
	if a3 == 0 {
		goto ab
	}
	c6 = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, g, a1)
	a = m.M
	i = c6
ac:
	if i == 0 {
		goto A
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a4 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = a4 + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a2
	c8 = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	p = m.Env.PyObject_VectorcallMethod(m, c9, b+64, int32(-2147483646), int32(0))
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a5 {
		goto s
	}
	aB = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aB
	if aB != 0 {
		a7 = aB
		goto ae
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a6 {
		goto s
	}
	a7 = a6
ae:
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a8
	if a8 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	if p == 0 {
		goto A
	}
	da = *(*int32)(unsafe.Add(a, uint32(p)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(da)+84))
	if a9&268435456 == 0 {
		goto af
	}
	Y = m.Env.PyDict_New(m)
	a = m.M
	if Y != 0 {
		goto ag
	}
	cw = 126
ah:
	cx = 0
	l = cx
	n = cx
	o = cw
a:
	cy = m.G1
	Fn10502(m, cy+46512, o, cy+3312)
	a = m.M
	cz = l
	cA = n
ai:
	P = cz
	Q = 0
	R = b
	S = cA
aj:
	cB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cB {
		goto B
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cC
	if cC != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
B:
	if P == 0 {
		goto t
	}
	cD = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cD {
		goto t
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cE
	if cE != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
t:
	if S == 0 {
		B = Q
		u = R
		goto k
	}
	cF = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cF {
		B = Q
		u = R
		goto k
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cG
	if cG != 0 {
		B = Q
		u = R
		goto k
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	B = Q
	u = R
k:
	an = *(*int32)(unsafe.Add(a, uint32(u)+56))
	if an == 0 {
		goto u
	}
	cH = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cH {
		goto u
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cI
	if cI != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
u:
	ao = *(*int32)(unsafe.Add(a, uint32(u)+60))
	if ao == 0 {
		U = B
		V = u
		goto i
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cJ {
		U = B
		V = u
		goto i
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cK
	if cK != 0 {
		U = B
		V = u
		goto i
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	U = B
	V = u
	goto i
C:
	aW = (2 - l2) & 3
	if aW == 0 {
		aA = l2
		goto ak
	}
	ay = l2
	az = b + 56 + l2<<2
	aX = aW
al:
	cZ = *(*int32)(unsafe.Add(a, uint32(az)))
	if cZ == 0 {
		T = ay
		goto e
	}
	aY = ay + 1
	aZ = aX + -1
	if aZ != 0 {
		ay = aY
		az = az + 4
		aX = aZ
		goto al
	}
	aA = aY
ak:
	if uint32(l2+1) < 3 {
		goto j
	}
	D = aA
	E = b + 56 + aA<<2
am:
	c0 = *(*int32)(unsafe.Add(a, uint32(E)))
	if c0 == 0 {
		T = D
		goto e
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if c1 != 0 {
		goto an
	}
	T = D + 1
	goto e
W:
	ax = 0
	cX = m.G1
	cY = Fn10544(m, l3, aR, b+64, ax, b+56, l2, W, cX+46542, ax)
	a = m.M
	if cY < ax {
		goto g
	}
	goto C
y:
	if l2 != 2 {
		goto Y
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	aU = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aU {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aU + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < aV {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = aV + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aw
	goto j
z:
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aT {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aT + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = at
	au = 0
	cS = m.G1
	cT = Fn10544(m, l3, aR, b+64, au, b+56, l2, W, cS+46542, au)
	a = m.M
	if cT < au {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto C
X:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aS {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aS + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = as
	goto z
an:
	c2 = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if c2 == 0 {
		goto Z
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(E+12)))
	if c3 == 0 {
		goto aa
	}
	a0 = D + 4
	if a0 != 2 {
		D = a0
		E = E + 16
		goto am
	}
	goto j
ab:
	c7 = m.Env.PyObject_GetAttr(m, g, a1)
	a = m.M
	i = c7
	goto ac
b:
	cv = m.G1
	Fn10502(m, cv+46512, t, cv+3312)
	a = m.M
	cz = r
	cA = s
	goto ai
l:
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	r = aj
	s = al
	t = am
	goto b
m:
	cr = *(*int32)(unsafe.Add(a, uint32(j)))
	if cr <= 1073741823 {
		goto as
	}
	r = c
	s = 0
	t = 135
	goto b
at:
	if ag <= 1073741823 {
		goto au
	}
	r = c
	s = d
	t = 138
	goto b
D:
	if 1073741823 < aO {
		r = c
		s = d
		t = ai
		goto b
	}
	co = aO + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = co
	if co == 0 {
		aj = c
		ak = aP
		al = d
		am = ai
		goto l
	}
	r = c
	s = d
	t = ai
	goto b
av:
	aO = ce
	aP = c
	ai = 139
	goto D
f:
	cn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cn {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cn + 1
aw:
	P = c
	Q = c
	R = b
	S = O
	goto aj
E:
	bV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bV {
		goto F
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bW
	if bW != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
F:
	if bU != 0 {
		goto ax
	}
	O = 0
	goto f
d:
	bS = *(*int32)(unsafe.Add(a, uint32(y)))
	if bS <= 1073741823 {
		goto ay
	}
	r = x
	s = 0
	t = z
	goto b
n:
	Z = 0
	de = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[95])))
	be = m.Env.PySequence_Contains(m, c, df)
	a = m.M
	if Z <= be {
		goto az
	}
	l = c
	n = Z
	o = 132
	goto a
A:
	bd = m.G1
	Fn10502(m, bd+46512, 123, bd+3312)
	a = m.M
	B = 0
	u = b
	goto k
aA:
	x = ba
	y = Y
	z = 126
	goto d
af:
	if a9&536870912 == 0 {
		goto aB
	}
	bb = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bb {
		c = p
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bb + 1
	c = p
	goto n
ag:
	ba = 0
	db = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[95])))
	dd = m.Env.PyDict_SetItem(m, Y, dc, p)
	a = m.M
	if dd < ba {
		goto aA
	}
	c = Y
	goto n
aB:
	bc = m.Env.PyDict_New(m)
	a = m.M
	if bc != 0 {
		c = bc
		goto n
	}
	cw = 130
	goto ah
az:
	if be != 1 {
		goto o
	}
	dg = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[96])))
	dh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(dh)+72))
	if bg == 0 {
		goto aC
	}
	di = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, c, bf)
	a = m.M
	h = di
aD:
	if h != 0 {
		goto aE
	}
	l = c
	n = Z
	o = 133
	goto a
o:
	ds = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[94])))
	dt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(dt)+72))
	if bq == 0 {
		goto aF
	}
	du = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, c, bp)
	a = m.M
	j = du
aG:
	br = 135
	if j == 0 {
		l = c
		n = Z
		o = br
		goto a
	}
	dw = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[97])))
	dx = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(dx)+64))
	if bt == 0 {
		goto aH
	}
	dy = m.G1
	dz = m.Env.Py_EnterRecursiveCall(m, dy+12782)
	a = m.M
	if dz != 0 {
		goto m
	}
	bu = m.T0[bt].(func(*base.Module, int32, int32, int32) int32)(m, j, bs, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bu != 0 {
		f = bu
		goto G
	}
	dA = m.Env.PyErr_Occurred(m)
	a = m.M
	if dA != 0 {
		goto m
	}
	dB = m.G1
	dC = m.G20
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	m.Env.PyErr_SetString(m, dD, dB+51519)
	a = m.M
	goto m
aC:
	dj = m.Env.PyObject_GetAttr(m, c, bf)
	a = m.M
	h = dj
	goto aD
aE:
	dk = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[98])))
	dl = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(dl)+64))
	if bi == 0 {
		goto aI
	}
	aC = 133
	dm = m.G1
	dn = m.Env.Py_EnterRecursiveCall(m, dm+12782)
	a = m.M
	if dn != 0 {
		x = c
		y = h
		z = aC
		goto d
	}
	bj = m.T0[bi].(func(*base.Module, int32, int32, int32) int32)(m, h, bh, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bj != 0 {
		aa = bj
		goto H
	}
	do = m.Env.PyErr_Occurred(m)
	a = m.M
	if do != 0 {
		x = c
		y = h
		z = aC
		goto d
	}
	dp = m.G1
	dq = m.G20
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	m.Env.PyErr_SetString(m, dr, dp+51519)
	a = m.M
	x = c
	y = h
	z = aC
	goto d
H:
	bl = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bl {
		goto I
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bm
	if bm != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
I:
	bn = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bn {
		goto o
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bo
	if bo != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	goto o
aI:
	bk = m.Env.PyObject_Call(m, h, bh, int32(0))
	a = m.M
	if bk != 0 {
		aa = bk
		goto H
	}
	x = c
	y = h
	z = 133
	goto d
aF:
	dv = m.Env.PyObject_GetAttr(m, c, bp)
	a = m.M
	j = dv
	goto aG
G:
	bx = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bx {
		goto J
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = by
	if by != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
J:
	dE = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[99])))
	dF = m.G5
	if v == dF {
		goto K
	}
	ab = 1
	if f == v {
		q = ab
		goto c
	}
	bz = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dG = m.G10
	if bz != dG {
		goto aJ
	}
	F = *(*float64)(unsafe.Add(a, uint32(f)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if 15 < uint32(aD) {
		goto aK
	}
	bA = 1
	dH = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if base.F64_le(F, base.F64_convert_i32_s(dH*(bA-aD&3))) != 0 {
		q = bA
		goto c
	}
v:
	q = 0
c:
	bN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bN {
		goto L
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bO
	if bO != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
L:
	if q != 0 {
		goto aL
	}
	O = 0
	goto f
aH:
	bv = 0
	bw = m.Env.PyObject_Call(m, j, bs, bv)
	a = m.M
	if bw == bv {
		goto m
	}
	f = bw
	goto G
M:
	x = c
	y = f
	z = 135
	goto d
p:
	q = base.B2i32(ad < 1)
	goto c
w:
	if J != 0 {
		goto aM
	}
	q = 1
	goto c
aN:
	dS = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dT = *(*int32)(unsafe.Add(a, uint32(v)+12))
	J = dS - dT
	goto w
q:
	if I < 0 {
		goto M
	}
	q = I
	goto c
K:
	dQ = m.Env.PyObject_RichCompare(m, f, v, int32(1))
	a = m.M
	dR = Fn10555(m, dQ)
	a = m.M
	I = dR
	goto q
aJ:
	dN = m.G26
	if bz != dN {
		goto K
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if G != aE {
		goto aO
	}
	H = int32(uint32(G) >> 3)
aP:
	if H == 0 {
		q = ab
		goto c
	}
	if H == 1 {
		goto aN
	}
	bK = H<<2 + 8
	aG = H
	aH = f + bK
	aI = v + bK
aQ:
	dO = *(*int32)(unsafe.Add(a, uint32(aH)))
	dP = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = dO - dP
	if uint32(aG) < 2 {
		J = aJ
		goto w
	}
	bL = -4
	if aJ == 0 {
		aG = aG + -1
		aH = aH + bL
		aI = aI + bL
		goto aQ
	}
	J = aJ
	goto w
aK:
	if uint64(base.I64_reinterpret_f64(F)<<1) < 18437736874454810624 {
		goto aR
	}
	if base.F64_le(F, float64(0)) == 0 {
		goto v
	}
	q = ab
	goto c
aR:
	bB = aD & 3
	if base.F64_ge(F, float64(0)) == 0 {
		goto aS
	}
	bC = 1
	if uint32(bC) < uint32(bB) {
		goto v
	}
	if base.F64_lt(F, float64(1.073741824e+09)) != 0 {
		q = bC
		goto c
	}
aT:
	w = m.Env.PyObject_RichCompare(m, f, v, int32(1))
	a = m.M
	if w == 0 {
		goto M
	}
	dI = m.G18
	if w == dI {
		goto N
	}
	dJ = m.G17
	if w == dJ {
		goto N
	}
	dK = m.G5
	if w != dK {
		goto aU
	}
N:
	dL = m.G18
	ac = base.B2i32(w == dL)
aV:
	bD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bD {
		I = ac
		goto q
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bE
	if bE != 0 {
		I = ac
		goto q
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	I = ac
	goto q
aS:
	if bB == 0 {
		q = ab
		goto c
	}
	if base.F64_gt(F, float64(-1.073741824e+09)) != 0 {
		goto v
	}
	goto aT
aU:
	dM = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	ac = dM
	goto aV
aO:
	bF = 3
	aF = G & bF
	bG = aE & bF
	if !(uint32(aF) <= uint32(bG)) {
		ad = -1
		goto p
	}
	if !(uint32(bG) <= uint32(aF)) {
		ad = 1
		goto p
	}
	bH = 3
	bI = int32(uint32(G) >> (uint(bH) % 32))
	bJ = (bI - int32(uint32(aE)>>(uint(bH)%32))) * (1 - aF)
	if bJ != 0 {
		ad = bJ
		goto p
	}
	H = bI
	goto aP
aM:
	if G&2 != 0 {
		goto aW
	}
	bM = J
aX:
	ad = bM
	goto p
aW:
	bM = 0 - J
	goto aX
aL:
	dU = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[100])))
	dV = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(dV)+72))
	if bQ == 0 {
		goto aY
	}
	dW = m.T0[bQ].(func(*base.Module, int32, int32) int32)(m, g, bP)
	a = m.M
	k = dW
aZ:
	if k != 0 {
		goto a0
	}
	l = c
	n = 0
	o = br
	goto a
aY:
	dX = m.Env.PyObject_GetAttr(m, g, bP)
	a = m.M
	k = dX
	goto aZ
a0:
	dY = m.G18
	if k == dY {
		goto O
	}
	dZ = m.G17
	if k == dZ {
		goto O
	}
	d0 = m.G5
	if k != d0 {
		goto a1
	}
O:
	d1 = m.G18
	bU = base.B2i32(k == d1)
	goto E
a1:
	bR = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if 0 <= bR {
		bU = bR
		goto E
	}
	x = c
	y = k
	z = 135
	goto d
ay:
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bT
	aK = 0
	if bT == aK {
		aj = x
		ak = y
		al = aK
		am = z
		goto l
	}
	r = x
	s = aK
	t = z
	goto b
ax:
	bX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bX {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bX + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a2
	d2 = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	d = m.Env.PyObject_VectorcallMethod(m, d3, b+64, int32(-2147483646), int32(0))
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bY {
		goto P
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bZ
	if bZ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
P:
	if d == 0 {
		l = c
		n = 0
		o = 136
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(b0)+87)))
	if d4&16 != 0 {
		goto a3
	}
	d5 = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[101])))
	b2 = *(*int32)(unsafe.Add(a, uint32(b0)+72))
	if b2 == 0 {
		goto a4
	}
	d6 = m.T0[b2].(func(*base.Module, int32, int32) int32)(m, d, b1)
	a = m.M
	e = d6
a5:
	K = 138
	if e == 0 {
		l = c
		n = d
		o = K
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d8 = m.G27
	if aL != d8 {
		goto a6
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if b3 <= 1073741823 {
		goto a7
	}
	A = e
x:
	ek = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[102])))
	L = m.Env.PyUnicode_Concat(m, el, A)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(A)))
	if L == 0 {
		goto at
	}
	if 1073741823 < ag {
		goto Q
	}
	b7 = ag + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b7
	if b7 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
Q:
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = L
	em = m.G15
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	N = Fn10497(m, en, b+68, -2147483647, b8)
	a = m.M
	b9 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b9 {
		goto R
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ca
	if ca != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
R:
	if N == 0 {
		l = c
		n = d
		o = K
		goto a
	}
	Fn10556(m, N)
	a = m.M
	cb = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cb {
		l = c
		n = d
		o = K
		goto a
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cc
	if cc != 0 {
		l = c
		n = d
		o = K
		goto a
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	l = c
	n = d
	o = K
	goto a
a3:
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		ce = aN
		goto a8
	}
	cd = aN + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = cd
	ce = cd
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	cf = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eo
	C = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[103])))
	if C == 0 {
		goto av
	}
	cg = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cg {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = cg + 1
a9:
	ep = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[104])))
	ah = m.Env.PyObject_VectorcallMethod(m, eq, b+64, int32(-2147483647), C)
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
	cj = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cj {
		goto T
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ck
	if ck != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
T:
	if ah != 0 {
		goto ba
	}
	r = c
	s = d
	t = 139
	goto b
a4:
	d7 = m.Env.PyObject_GetAttr(m, d, b1)
	a = m.M
	e = d7
	goto a5
U:
	if 1073741823 < aM {
		A = af
		goto x
	}
	b6 = aM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b6
	if b6 != 0 {
		A = af
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	A = af
	goto x
a7:
	b5 = b3 + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = b5
	aM = b5
	af = e
	goto U
a6:
	d9 = m.G26
	if aL != d9 {
		goto bb
	}
	ea = m.G26
	eb = *(*int32)(unsafe.Add(a, uint32(ea)+44))
	ec = m.T0[eb].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	ae = ec
V:
	b4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if ae != 0 {
		aM = b4
		af = ae
		goto U
	}
	aO = b4
	aP = e
	ai = 138
	goto D
bb:
	ed = m.G10
	if aL == ed {
		ee = m.G10
		ef = *(*int32)(unsafe.Add(a, uint32(ee)+44))
		eg = m.T0[ef].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		ae = eg
		goto V
	}
	eh = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[105])))
	ej = m.Env.PyObject_Format(m, e, ei)
	a = m.M
	ae = ej
	goto V
ba:
	cl = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cl {
		O = d
		goto f
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cm
	if cm != 0 {
		O = d
		goto f
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	O = d
	goto f
au:
	cp = ag + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cp
	cq = 138
	if cp != 0 {
		r = c
		s = d
		t = cq
		goto b
	}
	aj = c
	ak = A
	al = d
	am = cq
	goto l
as:
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cs
	ct = 135
	cu = 0
	if cs != 0 {
		r = c
		s = cu
		t = ct
		goto b
	}
	aj = c
	ak = j
	al = cu
	am = ct
	goto l
}
func Fn10568(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dR, b, bg, dS, at, bh, aN, bi, aO, bj, aP, dT, dU, aQ, bk, aR int32
	var bl, au, dV, dW, dX, aS, dY, dZ, bm, aT, aU, bn, d0, bo, bp, aV int32
	var S, T, d1, d2, d3, d4, bq, d5, br, E, g, d6, bs, d7, d8, p int32
	var bt, d9, aW, ea, af, bu, bv, eb, ec, ed, bw, F, bx, by, bz, bA int32
	var bB, G, ee, aX, H, ef, bC, aY, av, bD, ag, bE, aZ, bF, eg, U int32
	var q, r, bG, eh, a0, ei, ah, bH, bI, ej, ek, el, bJ, h, em, bK int32
	var en, bL, eo, ep, V, eq, er, ai, aj, bM, bN, a1, a2, bO, bP, A int32
	var I, aw, ax, bQ, B, bR, bS, bT, bU, bV, bW, es, bX, et, bY, eu int32
	var ev, bZ, ay, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc int32
	var cd, ce, ew, cf, a3, J, C, ex, cg, ey, ez, eA, eB, eC, a4, ch int32
	var a5, ci, eD, cj, a6, ck, eE, eF, a7, W, cl, d, cm, cn, eG, co int32
	var i, cp, n, cq, cr, cs, ct, ak, cu, cv, cw, cx, s, j, k, cy int32
	var cz, a8, eH, cA, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, az int32
	var cB, o, cC, e, eT, cD, eU, cE, eV, eW, c, X, a9, eX, cF, cG int32
	var eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, aA, e9, ba, aB, cH int32
	var f, aC, fa, fb, fc, cI, fd, fe, cJ, cK, cL, cM, cN, cO, cP, cQ int32
	var bb, ff, l, aD, cR, cS, fg, cT, cU, cV, Y, bc, al, am, bd, cW int32
	var fh, cX, cY, cZ, fi, c0, c1, c2, c3, c4, c5, aE, fj, fk, an, c6 int32
	var c7, c8, c9, be, fl, fm, fn, da, db, dc, dd, de, aF, aG, bf, Z int32
	var aa, ab, ac, ad, df, K, L, N, O, P, Q, R, dg, aH, dh, di int32
	var dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, t, u, v, w int32
	var x, y, z, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, ao int32
	var ap, dH, ae, D, aI, dI, dJ, aJ, dK, dL, aq, aK, fo, fp, fq, aL int32
	var dM, dN, aM, dO, dP, dQ, ar, as int32
	var fr int64
	_, _ = dX, fq
	dR = m.G0
	b = dR - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	bg = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dS
	fr = *(*int64)(unsafe.Add(a, uint32(bg)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fr
	if l3 == 0 {
		goto G
	}
	at = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if at < 0 {
		goto f
	}
	if at == 0 {
		goto G
	}
	bh = l1 + l2<<2
	switch l2 {
	case 0:
		goto ag
	case 1:
		goto H
	case 2:
		goto ah
	default:
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	au = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = au + 56712
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = au + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = au + 27635
	dV = m.G15
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = m.Env.PyErr_Format(m, dW, au+124861, b)
	a = m.M
g:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aM == 0 {
		goto n
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dO {
		goto n
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dP
	if dP != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
n:
	dQ = m.G1
	Fn10502(m, dQ+56693, 186, dQ+3312)
	a = m.M
	ar = 0
	as = b
h:
	m.G0 = as + 112
	return ar
f:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aL == 0 {
		goto g
	}
	dM = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dM {
		goto g
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dN
	if dN != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aK + 56712
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aK + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aK + 27635
	fo = m.G15
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	fq = m.Env.PyErr_Format(m, fp, aK+124861, b+32)
	a = m.M
	goto f
aj:
	aq = S + 2
	goto d
ak:
	aq = S + 3
	goto d
i:
	d5 = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[108])))
	E = *(*int32)(unsafe.Add(a, uint32(b)+68))
	g = *(*int32)(unsafe.Add(a, uint32(b)+64))
	d6 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(d6)+72))
	if bs == 0 {
		goto al
	}
	d7 = m.T0[bs].(func(*base.Module, int32, int32) int32)(m, g, br)
	a = m.M
	p = d7
am:
	if p != 0 {
		goto an
	}
	ao = b
	ap = 187
j:
	dH = m.G1
	Fn10502(m, dH+56693, ap, dH+3312)
	a = m.M
	ae = 0
	D = ao
I:
	aI = *(*int32)(unsafe.Add(a, uint32(D)+64))
	if aI == 0 {
		goto o
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dI {
		goto o
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dJ
	if dJ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
o:
	aJ = *(*int32)(unsafe.Add(a, uint32(D)+68))
	if aJ == 0 {
		ar = ae
		as = D
		goto h
	}
	dK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dK {
		ar = ae
		as = D
		goto h
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dL
	if dL != 0 {
		ar = ae
		as = D
		goto h
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	ar = ae
	as = D
	goto h
J:
	bm = (2 - l2) & 3
	if bm == 0 {
		aV = l2
		goto ao
	}
	aT = l2
	aU = b + 64 + l2<<2
	bn = bm
ap:
	d0 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if d0 == 0 {
		aq = aT
		goto d
	}
	bo = aT + 1
	bp = bn + -1
	if bp != 0 {
		aT = bo
		aU = aU + 4
		bn = bp
		goto ap
	}
	aV = bo
ao:
	if uint32(l2+1) < 3 {
		goto i
	}
	S = aV
	T = b + 64 + aV<<2
aq:
	d1 = *(*int32)(unsafe.Add(a, uint32(T)))
	if d1 == 0 {
		aq = S
		goto d
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(T+4)))
	if d2 != 0 {
		goto ar
	}
	aq = S + 1
	goto d
ag:
	aS = 0
	dY = m.G1
	dZ = Fn10544(m, l3, bh, b+80, aS, b+64, l2, at, dY+56712, aS)
	a = m.M
	if dZ < aS {
		goto f
	}
	goto J
G:
	if l2 != 2 {
		goto ai
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bk = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bk {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bk + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bl {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bl + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aR
	goto i
H:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)))
	bj = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bj {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bj + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aO
	aP = 0
	dT = m.G1
	dU = Fn10544(m, l3, bh, b+80, aP, b+64, l2, at, dT+56712, aP)
	a = m.M
	if dU < aP {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto J
ah:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bi {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bi + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aN
	goto H
ar:
	d3 = *(*int32)(unsafe.Add(a, uint32(T+8)))
	if d3 == 0 {
		goto aj
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(T+12)))
	if d4 == 0 {
		goto ak
	}
	bq = S + 4
	if bq != 2 {
		S = bq
		T = T + 16
		goto aq
	}
	goto i
al:
	d8 = m.Env.PyObject_GetAttr(m, g, br)
	a = m.M
	p = d8
	goto am
an:
	bt = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[109])))
	aW = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[110])))
	ea = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, d9, aW, ea)
	a = m.M
	if af == 0 {
		goto aw
	}
	bu = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bu {
		F = af
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bu + 1
	F = af
K:
	bx = m.Env.PyObject_IsInstance(m, p, F)
	a = m.M
	if bx == -1 {
		av = F
		goto L
	}
	by = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < by {
		goto M
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bz
	if bz != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
M:
	bA = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bA {
		goto N
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bB
	if bB != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
N:
	if bx != 0 {
		goto k
	}
	G = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ee = *(*int32)(unsafe.Add(a, uint32(G)+92))
	aX = ee
ax:
	H = *(*int32)(unsafe.Add(a, uint32(aX)))
	if H == 0 {
		goto ay
	}
	ef = m.G5
	if H != ef {
		goto az
	}
ay:
	bC = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	if bC != 0 {
		aX = bC
		goto ax
	}
	aY = 0
	U = aY
	q = aY
	r = aY
aA:
	bG = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[109])))
	a0 = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[110])))
	ei = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, eh, a0, ei)
	a = m.M
	if ah == 0 {
		goto aB
	}
	bH = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bH {
		h = ah
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bH + 1
	h = ah
O:
	em = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[108])))
	en = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(en)+72))
	if bL == 0 {
		goto aC
	}
	eo = m.T0[bL].(func(*base.Module, int32, int32) int32)(m, g, bK)
	a = m.M
	V = eo
aD:
	if V == 0 {
		goto aE
	}
	eq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	er = m.G12
	if eq == er {
		goto aF
	}
	A = 0
	I = h
	aw = b + 84
	ax = -2147483647
p:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	bQ = 0
	B = Fn10497(m, I, aw, ax, bQ)
	a = m.M
	if A == bQ {
		goto q
	}
	bR = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bR {
		goto q
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bS
	if bS != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
q:
	bT = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bT {
		goto P
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bU
	if bU != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
P:
	bV = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bV {
		goto Q
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bW
	if bW != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
Q:
	if B == 0 {
		goto a
	}
	es = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[108])))
	et = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(et)+76))
	if bY == 0 {
		goto aG
	}
	eu = m.T0[bY].(func(*base.Module, int32, int32, int32) int32)(m, g, bX, B)
	a = m.M
	bZ = eu
aH:
	ay = *(*int32)(unsafe.Add(a, uint32(B)))
	if bZ < 0 {
		goto aI
	}
	if 1073741823 < ay {
		goto R
	}
	b0 = ay + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = b0
	if b0 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
R:
	if r == 0 {
		goto r
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b1 {
		goto r
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b2
	if b2 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
r:
	if U == 0 {
		goto s
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b3 {
		goto s
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = b4
	if b4 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
s:
	if q == 0 {
		goto k
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b5 {
		goto k
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b6
	if b6 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	b7 = m.G5
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < b8 {
		ae = b7
		D = b
		goto I
	}
	b9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b9))) = b8 + 1
	ae = b9
	D = b
	goto I
b:
	if v == 0 {
		goto t
	}
	dv = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dv {
		goto t
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dw
	if dw != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
t:
	if z == 0 {
		goto u
	}
	dx = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dx {
		goto u
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dy
	if dy != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
u:
	if y == 0 {
		goto v
	}
	dz = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dz {
		goto v
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dA
	if dA != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
v:
	if x == 0 {
		goto w
	}
	dB = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dB {
		goto w
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dC
	if dC != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
w:
	if t == 0 {
		goto x
	}
	dD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dD {
		goto x
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dE
	if dE != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
x:
	if w == 0 {
		ao = b
		ap = u
		goto j
	}
	dF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dF {
		ao = b
		ap = u
		goto j
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dG
	if dG != 0 {
		ao = b
		ap = u
		goto j
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	ao = b
	ap = u
	goto j
S:
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
	t = dn
	u = dp
	v = dq
	w = dr
	x = ds
	y = dt
	z = du
	goto b
l:
	dg = *(*int32)(unsafe.Add(a, uint32(G)+92))
	aH = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = U
	if aH == 0 {
		goto y
	}
	dh = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dh {
		goto y
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = di
	if di != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
y:
	if r == 0 {
		goto z
	}
	dj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dj {
		goto z
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dk
	if dk != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
z:
	if q == 0 {
		t = K
		u = L
		v = N
		w = O
		x = P
		y = Q
		z = R
		goto b
	}
	dl = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dl {
		t = K
		u = L
		v = N
		w = O
		x = P
		y = Q
		z = R
		goto b
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dm
	if dm != 0 {
		t = K
		u = L
		v = N
		w = O
		x = P
		y = Q
		z = R
		goto b
	}
	dn = K
	do = q
	dp = L
	dq = N
	dr = O
	ds = P
	dt = Q
	du = R
	goto S
c:
	df = 0
	K = df
	L = Z
	N = aa
	O = df
	P = ab
	Q = ac
	R = ad
	goto l
A:
	bf = 0
	Z = cf
	aa = a3
	ab = bf
	ac = bf
	ad = bf
	goto c
T:
	eT = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[108])))
	eU = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(eU)+72))
	if cE == 0 {
		goto aJ
	}
	eV = m.T0[cE].(func(*base.Module, int32, int32) int32)(m, g, cD)
	a = m.M
	c = eV
aK:
	X = 191
	if c == 0 {
		Z = X
		aa = j
		ab = e
		ac = k
		ad = d
		goto c
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eX = m.G27
	if a9 != eX {
		goto aL
	}
	cF = *(*int32)(unsafe.Add(a, uint32(c)))
	if cF <= 1073741823 {
		goto aM
	}
	f = c
B:
	aC = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fc
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	cI = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f
	fd = *(*int32)(unsafe.Add(a, uint32(e)+8))
	fe = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cJ = fd + fe + 37
	cK = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cL = 25
	cM = 31
	cN = 2
	cO = 7
	cP = cK<<(uint(cL)%32)>>(uint(cM)%32) + int32(uint32(cK)>>(uint(cN)%32))&cO | (cI<<(uint(cL)%32)>>(uint(cM)%32) + int32(uint32(cI)>>(uint(cN)%32))&cO)
	cQ = 4
	if cP < cQ {
		goto aN
	}
	bb = cQ
aO:
	ff = *(*int32)(unsafe.Add(a, uint32(aC+721312+bb<<2)))
	l = m.Env.PyUnicode_New(m, cJ, ff)
	a = m.M
	if l == 0 {
		aF = f
		aG = e
		goto C
	}
	aD = bb >> 1
	cR = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if cR&32 == 0 {
		goto aP
	}
	if cR&64 != 0 {
		goto aQ
	}
	cS = 28
aR:
	cT = l + cS
aS:
	cU = int32(base.Ui32(int32(2147483647)) >> (uint(aD) % 32))
	if cU < cJ {
		goto U
	}
	cV = 0
	Y = cV
	bc = cV
aT:
	al = *(*int32)(unsafe.Add(a, uint32(b+80+bc)))
	am = *(*int32)(unsafe.Add(a, uint32(al)+8))
	if am == 0 {
		c0 = Y
		goto aU
	}
	if cU-am < Y {
		goto U
	}
	bd = *(*int32)(unsafe.Add(a, uint32(al)+16))
	if bd&32 == 0 {
		goto aV
	}
	if bd&64 != 0 {
		goto aW
	}
	cW = 28
aX:
	cX = al + cW
aY:
	if int32(uint32(bd)>>2)&7 != int32(1)<<(uint(aD)%32) {
		goto aZ
	}
	cY = am << (uint(aD) % 32)
	if cY == 0 {
		goto D
	}
	base.MemoryCopy(m, int32(int64(cT)+int64(Y<<(uint(aD)%32))), cX, cY)
D:
	c0 = am + Y
aU:
	c1 = bc + 4
	if c1 != 20 {
		Y = c0
		bc = c1
		goto aT
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c2 {
		goto V
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c3
	if c3 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
V:
	c4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c4 {
		goto W
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c5
	if c5 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
W:
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	fj = m.G9
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	an = Fn10497(m, fk, b+76, -2147483647, aE)
	a = m.M
	c6 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c6 {
		goto X
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = c7
	if c7 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
X:
	if an == 0 {
		Z = X
		aa = j
		ab = aE
		ac = k
		ad = d
		goto c
	}
	Fn10556(m, an)
	a = m.M
	c8 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c8 {
		Z = X
		aa = j
		ab = aE
		ac = k
		ad = d
		goto c
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c9
	be = 0
	if c9 != 0 {
		Z = X
		aa = j
		ab = be
		ac = k
		ad = d
		goto c
	}
	dc = be
	dd = be
	de = an
a0:
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
	aF = dc
	aG = dd
C:
	K = 0
	L = X
	N = j
	O = aF
	P = aG
	Q = k
	R = d
	goto l
a1:
	cB = bD + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cB
	o = 0
	cC = 187
	if cB != 0 {
		t = o
		u = cC
		v = av
		w = o
		x = o
		y = o
		z = o
		goto b
	}
	dn = o
	do = p
	dp = cC
	dq = av
	dr = o
	ds = o
	dt = o
	du = o
	goto S
a:
	ce = *(*int32)(unsafe.Add(a, uint32(G)+88))
	ew = m.G9
	cf = 189
	a3 = 0
	if ce == a3 {
		goto A
	}
	J = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	C = *(*int32)(unsafe.Add(a, uint32(ew)))
	if J == C {
		goto E
	}
	ex = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(ex)+84))
	if cg&67108864 == 0 {
		goto a2
	}
	ey = Fn10569(m, J, C)
	a = m.M
	a7 = ey
Y:
	W = 0
	if a7 == W {
		K = W
		L = cf
		N = a3
		O = W
		P = W
		Q = W
		R = W
		goto l
	}
E:
	cl = m.G1
	Fn10502(m, cl+56693, 189, cl+3312)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(G)+88))
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(G)+88)) = cm
	if d != 0 {
		goto a3
	}
	cn = *(*int32)(unsafe.Add(a, uint32(G)+92))
	eG = *(*int32)(unsafe.Add(a, uint32(cn)))
	co = 0
	*(*int32)(unsafe.Add(a, uint32(cn))) = co
	s = eG
	j = cm
	k = co
e:
	if s == 0 {
		goto F
	}
	cy = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cy {
		goto F
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cz
	if cz != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
F:
	a8 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	eH = m.G27
	if a8 != eH {
		goto a4
	}
	cA = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cA {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = cA + 1
a5:
	e = E
	goto T
Z:
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
	goto a
aE:
	cb = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cb {
		goto a
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cc
	if cc != 0 {
		goto a
	}
	cd = h
	goto Z
aI:
	if 1073741823 < ay {
		goto a
	}
	ca = ay + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ca
	if ca == 0 {
		cd = B
		goto Z
	}
	goto a
az:
	bE = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bE {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bE + 1
a6:
	aZ = *(*int32)(unsafe.Add(a, uint32(H)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bF {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bF + 1
a7:
	eg = m.Env.PyException_GetTraceback(m, H)
	a = m.M
	U = H
	q = eg
	r = aZ
	goto aA
L:
	bD = *(*int32)(unsafe.Add(a, uint32(p)))
	if bD <= 1073741823 {
		goto a1
	}
	ag = 0
	t = ag
	u = 187
	v = av
	w = ag
	x = ag
	y = ag
	z = ag
	goto b
aw:
	bv = m.Env.PyErr_Occurred(m)
	a = m.M
	if bv == 0 {
		goto a8
	}
	eb = m.G22
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = m.Env.PyErr_GivenExceptionMatches(m, bv, ec)
	a = m.M
	if ed == 0 {
		goto a9
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a8:
	bw = Fn10504(m, aW)
	a = m.M
	if bw != 0 {
		F = bw
		goto K
	}
a9:
	av = 0
	goto L
aB:
	bI = m.Env.PyErr_Occurred(m)
	a = m.M
	if bI == 0 {
		goto ba
	}
	ej = m.G22
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = m.Env.PyErr_GivenExceptionMatches(m, bI, ek)
	a = m.M
	if el == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ba:
	bJ = Fn10504(m, a0)
	a = m.M
	if bJ == 0 {
		goto a
	}
	h = bJ
	goto O
aC:
	ep = m.Env.PyObject_GetAttr(m, g, bK)
	a = m.M
	V = ep
	goto aD
aF:
	ai = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bM {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bM + 1
bb:
	bN = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bN {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bN + 1
bc:
	a1 = 2
	a2 = b + 80
	bO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bO {
		A = aj
		I = ai
		aw = a2
		ax = a1
		goto p
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bP
	if bP != 0 {
		A = aj
		I = ai
		aw = a2
		ax = a1
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	A = aj
	I = ai
	aw = a2
	ax = a1
	goto p
aG:
	ev = m.Env.PyObject_SetAttr(m, g, bX, B)
	a = m.M
	bZ = ev
	goto aH
a2:
	ez = *(*int32)(unsafe.Add(a, uint32(J)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+84))
	if -1 < eA {
		goto m
	}
	if -1 < cg {
		goto m
	}
	eB = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if eB&1073741824 == 0 {
		goto m
	}
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(C)+87)))
	if eC&64 == 0 {
		goto m
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(J)+172))
	if a4 == 0 {
		goto bd
	}
	ch = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	if ch < 1 {
		goto A
	}
	a5 = a4 + 16
	ci = ch
be:
	eD = *(*int32)(unsafe.Add(a, uint32(a5)))
	if eD == C {
		goto E
	}
	cj = ci + -1
	if cj == 0 {
		goto A
	}
	a5 = a5 + 4
	ci = cj
	goto be
m:
	eF = m.Env.PyErr_GivenExceptionMatches(m, J, C)
	a = m.M
	a7 = eF
	goto Y
bd:
	a6 = J
bf:
	if a6 == 0 {
		goto bg
	}
	ck = *(*int32)(unsafe.Add(a, uint32(a6)+128))
	if ck != C {
		a6 = ck
		goto bf
	}
	goto E
bg:
	eE = m.G24
	a7 = base.B2i32(C == eE)
	goto Y
a3:
	i = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cp {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cp + 1
bh:
	n = m.Env.PyException_GetTraceback(m, d)
	a = m.M
	if n == 0 {
		goto aa
	}
	cq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cq {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = cq + 1
aa:
	cr = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cr {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cr + 1
bi:
	cs = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cs {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cs + 1
bj:
	ct = *(*int32)(unsafe.Add(a, uint32(G)+92))
	ak = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = d
	cu = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cu {
		goto ab
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cv
	if cv != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	if n == 0 {
		s = ak
		j = i
		k = 0
		goto e
	}
bk:
	cw = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cw {
		s = ak
		j = i
		k = n
		goto e
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cx
	if cx != 0 {
		s = ak
		j = i
		k = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	s = ak
	j = i
	k = n
	goto e
ab:
	if n != 0 {
		goto bk
	}
	s = ak
	j = i
	k = 0
	goto e
a4:
	eI = m.G26
	if a8 != eI {
		goto bl
	}
	eJ = m.G26
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+44))
	eL = m.T0[eK].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	az = eL
ac:
	if az != 0 {
		e = az
		goto T
	}
	Z = 191
	aa = j
	ab = 0
	ac = k
	ad = d
	goto c
bl:
	eM = m.G10
	if a8 == eM {
		eN = m.G10
		eO = *(*int32)(unsafe.Add(a, uint32(eN)+44))
		eP = m.T0[eO].(func(*base.Module, int32) int32)(m, E)
		a = m.M
		az = eP
		goto ac
	}
	eQ = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[105])))
	eS = m.Env.PyObject_Format(m, E, eR)
	a = m.M
	az = eS
	goto ac
aJ:
	eW = m.Env.PyObject_GetAttr(m, g, cD)
	a = m.M
	c = eW
	goto aK
ad:
	if 1073741823 < ba {
		f = aB
		goto B
	}
	cH = ba + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cH
	if cH != 0 {
		f = aB
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = aB
	goto B
aL:
	eY = m.G26
	if a9 != eY {
		goto bm
	}
	eZ = m.G26
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)+44))
	e1 = m.T0[e0].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	aA = e1
ae:
	if aA != 0 {
		goto bn
	}
	K = c
	L = X
	N = j
	O = 0
	P = e
	Q = k
	R = d
	goto l
aM:
	cG = cF + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = cG
	ba = cG
	aB = c
	goto ad
bm:
	e2 = m.G10
	if a9 == e2 {
		e3 = m.G10
		e4 = *(*int32)(unsafe.Add(a, uint32(e3)+44))
		e5 = m.T0[e4].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		aA = e5
		goto ae
	}
	e6 = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[105])))
	e8 = m.Env.PyObject_Format(m, c, e7)
	a = m.M
	aA = e8
	goto ae
bn:
	e9 = *(*int32)(unsafe.Add(a, uint32(c)))
	ba = e9
	aB = aA
	goto ad
aN:
	bb = cP
	goto aO
aP:
	fg = *(*int32)(unsafe.Add(a, uint32(l)+28))
	cT = fg
	goto aS
aQ:
	cS = 20
	goto aR
af:
	da = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < da {
		aF = f
		aG = e
		goto C
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = db
	if db != 0 {
		aF = f
		aG = e
		goto C
	}
	dc = f
	dd = e
	de = l
	goto a0
U:
	fl = m.G1
	fm = m.G34
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	m.Env.PyErr_SetString(m, fn, fl+55380)
	a = m.M
	goto af
aV:
	fh = *(*int32)(unsafe.Add(a, uint32(al)+28))
	cX = fh
	goto aY
aW:
	cW = 20
	goto aX
aZ:
	cZ = 0
	fi = m.Env.PyUnicode_CopyCharacters(m, l, Y, al, cZ, am)
	a = m.M
	if fi < cZ {
		goto af
	}
	goto D
	goto D
}
func Fn10769(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bc, dF, b, bd, ab, be, aB, bf, aC, bg, aD, bh, aE, dG, dH, aF int32
	var bi, aG, bj, aH, bk, ac, dI, dJ, dK, aI, dL, dM, bl, bm, aJ, aK int32
	var dN, aL, aM, C, D, dO, dP, dQ, dR, bn, h, f, bo, ad, dS, bp int32
	var dT, bq, dU, dV, q, dW, dX, dY, dZ, br, bs, bt, bu, bv, aN, d0 int32
	var bw, d1, bx, d2, d3, E, by, aO, d4, d, bz, bA, aP, aQ, bB, aR int32
	var d5, d6, bC, d7, bD, d8, d9, s, ea, bE, eb, bF, ec, ed, r, ae int32
	var bG, bH, bI, ee, ef, eg, bJ, c, bK, aS, bL, bM, bN, eh, ei, ej int32
	var ek, bO, bP, bQ, bR, el, bS, em, bT, en, eo, v, ep, w, bU, eq int32
	var er, g, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, es, et, b5, b6 int32
	var af, b7, eu, b8, aT, b9, ca, O, ev, ew, ex, ey, cb, cc, cd, ez int32
	var eA, eB, ag, ce, aU, cf, aV, cg, ch, P, Q, ci, cj, o, ck, cl int32
	var eC, aW, u, R, cm, eD, eE, cn, co, cp, cq, cr, e, p, cs, ct int32
	var eF, eG, eH, eI, cu, cv, eJ, eK, t, x, cw, eL, eM, cx, eN, cy int32
	var eO, eP, F, cz, eQ, eR, aX, aY, cA, cB, cC, cD, cE, aZ, cF, S int32
	var T, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, eS int32
	var cU, cV, eT, eU, eV, ah, cW, ai, aj, ak, G, al, am, an, cX, cY int32
	var y, z, A, B, cZ, c0, c1, c2, c3, a0, a1, a2, a3, a4, a5, U int32
	var c4, c5, ao, ap, aq, ar, as, c6, c7, a6, a7, a8, a9, ba, bb, c8 int32
	var c9, da, V, W, X, H, eW, I, db, eX, eY, at, dc, dd, de, df int32
	var dg, dh, di, i, j, k, l, n, dj, J, K, L, Y, N, dk, dl int32
	var dm, dn, do, dp, dq, dr, au, ds, dt, av, du, dv, aw, dw, dx, Z int32
	var ax, eZ, e0, e1, ay, dy, dz, az, dA, dB, aA, dC, dD, dE, aa int32
	var e2, e3 int64
	_, _, _, _, _ = dK, ey, eB, eV, e1
	bc = 0
	dF = m.G0
	b = dF - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
	bd = m.G1
	e2 = *(*int64)(unsafe.Add(a, uint32(bd)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(bd)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e3
	if l3 == bc {
		goto u
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ab < 0 {
		goto d
	}
	if ab == 0 {
		goto u
	}
	be = l1 + l2<<2
	switch l2 {
	case 0:
		goto ae
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto af
	default:
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 3
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ac + 27661
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ac + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac + 27635
	dI = m.G15
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = m.Env.PyErr_Format(m, dJ, ac+124861, b+48)
	a = m.M
e:
	az = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if az == 0 {
		goto i
	}
	dA = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dA {
		goto i
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dB
	if dB != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
i:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aA == 0 {
		goto j
	}
	dC = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dC {
		goto j
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dD
	if dD != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
j:
	dE = m.G1
	Fn10601(m, dE+27637, 455, dE+2275)
	a = m.M
	aa = 0
f:
	m.G0 = b + 160
	return aa
d:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ay == 0 {
		goto e
	}
	dy = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dy {
		goto e
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dz
	if dz != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 3
	ax = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ax + 27661
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ax + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ax + 27635
	eZ = m.G15
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = m.Env.PyErr_Format(m, e0, ax+124861, b+80)
	a = m.M
	goto d
ah:
	Z = D + 2
	goto b
ai:
	Z = D + 3
	goto b
aj:
	Z = l2 + aK
	goto b
g:
	h = *(*int32)(unsafe.Add(a, uint32(b)+112))
	f = *(*int32)(unsafe.Add(a, uint32(b)+120))
	bo = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bo {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bo + 1
ak:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+116))
	dS = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[116])))
	dT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(dT)+72))
	if bq == 0 {
		goto al
	}
	dU = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, h, bp)
	a = m.M
	q = dU
am:
	if q != 0 {
		goto an
	}
	aP = 0
	aQ = 456
x:
	bB = 0
	i = bB
	j = bB
	k = aP
	l = f
	n = aQ
a:
	dj = m.G1
	Fn10601(m, dj+27637, n, dj+2275)
	a = m.M
	J = i
	K = j
	L = k
	Y = l
	N = 0
y:
	if K == 0 {
		goto k
	}
	dk = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dk {
		goto k
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dl
	if dl != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
k:
	if J == 0 {
		goto l
	}
	dm = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dm {
		goto l
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dn
	if dn != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
l:
	if L == 0 {
		goto m
	}
	do = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < do {
		goto m
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dp
	if dp != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
m:
	dq = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dq {
		goto z
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dr
	if dr != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
z:
	au = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if au == 0 {
		goto n
	}
	ds = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ds {
		goto n
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dt
	if dt != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
n:
	av = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if av == 0 {
		goto o
	}
	du = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < du {
		goto o
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dv
	if dv != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
o:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aw == 0 {
		aa = N
		goto f
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dw {
		aa = N
		goto f
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dx
	if dx != 0 {
		aa = N
		goto f
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	aa = N
	goto f
A:
	bl = 3
	bm = l2 & bl
	if bm == bl {
		aM = l2
		goto ao
	}
	aJ = b + 112 + l2<<2
	aK = 0
ap:
	dN = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if dN == 0 {
		goto aj
	}
	aL = aK + 1
	if bm^aL != 3 {
		aJ = aJ + 4
		aK = aL
		goto ap
	}
	aM = l2 + aL
ao:
	if uint32(l2) < 3 {
		goto g
	}
	C = b + 112 + aM<<2
	D = aM
aq:
	dO = *(*int32)(unsafe.Add(a, uint32(C)))
	if dO == 0 {
		Z = D
		goto b
	}
	dP = *(*int32)(unsafe.Add(a, uint32(C+4)))
	if dP != 0 {
		goto ar
	}
	Z = D + 1
	goto b
ae:
	aI = 0
	dL = m.G1
	dM = Fn10720(m, l3, be, b+128, aI, b+112, l2, ab, dL+27661, aI)
	a = m.M
	if dM < aI {
		goto d
	}
	goto A
u:
	if l2 != 3 {
		goto ag
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	bi = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bi {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bi + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bj {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bj + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bk {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bk + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aH
	goto g
v:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	bh = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bh {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bh + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aD
	aE = 0
	dG = m.G1
	dH = Fn10720(m, l3, be, b+128, aE, b+112, l2, ab, dG+27661, aE)
	a = m.M
	if dH < aE {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto A
w:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bg {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bg + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aC
	goto v
af:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bf {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bf + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aB
	goto w
ar:
	dQ = *(*int32)(unsafe.Add(a, uint32(C+8)))
	if dQ == 0 {
		goto ah
	}
	dR = *(*int32)(unsafe.Add(a, uint32(C+12)))
	if dR == 0 {
		goto ai
	}
	bn = D + 4
	if bn != 3 {
		C = C + 16
		D = bn
		goto aq
	}
	goto g
al:
	dV = m.Env.PyObject_GetAttr(m, h, bp)
	a = m.M
	q = dV
	goto am
p:
	eW = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[117])))
	db = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < db {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = db + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = h
	eX = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = I
	at = m.Env.PyObject_VectorcallMethod(m, eY, b+128, int32(-2147483644), int32(0))
	a = m.M
	dc = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dc {
		goto B
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dd
	if dd != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
B:
	if at != 0 {
		goto az
	}
	i = V
	j = W
	k = X
	l = H
	n = 465
	goto a
C:
	i = 0
	j = d
	k = c9
	l = f
	n = da
	goto a
D:
	c9 = c8
	da = 459
	goto C
q:
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	i = a7
	j = a8
	k = a9
	l = ba
	n = bb
	goto a
E:
	c6 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if c6 <= 1073741823 {
		goto aA
	}
	i = ap
	j = d
	k = aq
	l = ar
	n = as
	goto a
F:
	if U == 0 {
		goto r
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < c4 {
		goto r
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = c5
	if c5 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
r:
	if a1 != 0 {
		ao = a1
		ap = a2
		aq = a3
		ar = a4
		as = a5
		goto E
	}
	i = a2
	j = d
	k = a3
	l = a4
	n = a5
	goto a
aB:
	c3 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = c3
	a0 = 0
	if c3 == a0 {
		a6 = y
		a7 = z
		a8 = A
		a9 = a0
		ba = f
		bb = B
		goto q
	}
	i = z
	j = A
	k = a0
	l = f
	n = B
	goto a
G:
	i = c0
	j = c1
	k = 0
	l = f
	n = c2
	goto a
c:
	cZ = *(*int32)(unsafe.Add(a, uint32(y)))
	if cZ <= 1073741823 {
		goto aB
	}
	c0 = z
	c1 = A
	c2 = B
	goto G
aC:
	aR = 0
	d5 = m.Env.PyDict_Pop(m, d, ad, aR)
	a = m.M
	if d5 != -1 {
		goto aD
	}
	c9 = aR
	da = 458
	goto C
an:
	dW = m.G18
	if q == dW {
		goto H
	}
	dX = m.G17
	if q == dX {
		goto H
	}
	dY = m.G5
	if q != dY {
		goto aE
	}
H:
	dZ = m.G18
	bt = base.B2i32(q == dZ)
aF:
	bu = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bu {
		goto I
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bv
	if bv != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
I:
	if bt != 0 {
		goto aG
	}
	aN = 0
	V = aN
	W = aN
	X = aN
	H = f
	goto p
aE:
	br = 0
	bs = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if br <= bs {
		bt = bs
		goto aF
	}
	y = q
	z = 0
	A = br
	B = 456
	goto c
aG:
	d0 = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[119])))
	d1 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(d1)+72))
	if bx == 0 {
		goto aH
	}
	d2 = m.T0[bx].(func(*base.Module, int32, int32) int32)(m, h, bw)
	a = m.M
	E = d2
aI:
	by = 457
	if E != 0 {
		goto aJ
	}
	aP = 0
	aQ = by
	goto x
aH:
	d3 = m.Env.PyObject_GetAttr(m, h, bw)
	a = m.M
	E = d3
	goto aI
aJ:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = E
	d4 = m.G16
	d = Fn10598(m, d4, b+132, -2147483647, aO)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bz {
		goto J
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bA
	if bA != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
J:
	if d != 0 {
		goto aC
	}
	aP = aO
	aQ = by
	goto x
aD:
	d6 = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[120])))
	d7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(d7)+72))
	if bD == 0 {
		goto aK
	}
	d8 = m.T0[bD].(func(*base.Module, int32, int32) int32)(m, h, bC)
	a = m.M
	s = d8
aL:
	if s == 0 {
		c8 = aR
		goto D
	}
	ea = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[121])))
	eb = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(eb)+72))
	if bF == 0 {
		goto aM
	}
	ec = m.T0[bF].(func(*base.Module, int32, int32) int32)(m, s, bE)
	a = m.M
	r = ec
aN:
	if r != 0 {
		goto aO
	}
	ae = 0
	ai = ae
	aj = f
	ak = 459
	G = s
	al = ae
	am = ae
	an = ae
s:
	cX = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cX {
		goto K
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cY
	if cY != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
K:
	a1 = am
	a2 = ai
	a3 = an
	a4 = aj
	a5 = ak
	U = al
	goto F
aK:
	d9 = m.Env.PyObject_GetAttr(m, h, bC)
	a = m.M
	s = d9
	goto aL
aM:
	ed = m.Env.PyObject_GetAttr(m, s, bE)
	a = m.M
	r = ed
	goto aN
aO:
	bG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bG {
		goto L
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bH
	if bH != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
L:
	bI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bI {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bI + 1
aP:
	ee = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ee
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ad
	ef = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = r
	bJ = 0
	c = m.Env.PyObject_VectorcallMethod(m, eg, b+128, int32(-2147483645), bJ)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bK {
		goto t
	}
	aS = bK + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aS
	if aS != 0 {
		bM = aS
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bL {
		goto t
	}
	bM = bL
aQ:
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bN
	if bN != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
t:
	if c == 0 {
		c8 = bJ
		goto D
	}
	eh = m.G18
	if c == eh {
		goto M
	}
	ei = m.G17
	if c == ei {
		goto M
	}
	ej = m.G5
	if c != ej {
		goto aR
	}
M:
	ek = m.G18
	bQ = base.B2i32(c == ek)
aS:
	if bQ != 0 {
		goto aT
	}
	V = c
	W = d
	X = 0
	H = f
	goto p
aR:
	bO = 0
	bP = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if bO <= bP {
		bQ = bP
		goto aS
	}
	i = c
	j = d
	k = bO
	l = f
	n = 460
	goto a
aT:
	bR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bR {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bR + 1
aU:
	el = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[123])))
	em = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(em)+72))
	if bT == 0 {
		goto aV
	}
	en = m.T0[bT].(func(*base.Module, int32, int32) int32)(m, h, bS)
	a = m.M
	v = en
aW:
	if v != 0 {
		goto aX
	}
	ao = c
	ap = c
	aq = 0
	ar = f
	as = 461
	goto E
aV:
	eo = m.Env.PyObject_GetAttr(m, h, bS)
	a = m.M
	v = eo
	goto aW
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c
	ep = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[124])))
	if w != 0 {
		goto aY
	}
	b2 = c
	b3 = v
aZ:
	a1 = b2
	a2 = c
	a3 = 0
	a4 = f
	a5 = 461
	U = b3
	goto F
a0:
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	es = m.G13
	if b4 == es {
		goto a1
	}
	et = m.G14
	if b4 != et {
		goto a2
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if b5 != 2 {
		O = b5
		goto N
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	af = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < b7 {
		b8 = b6
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = b7 + 1
	eu = *(*int32)(unsafe.Add(a, uint32(g)+12))
	b8 = eu
a3:
	aT = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if b9 <= 1073741823 {
		aV = aT
		cg = af
		ch = b9
		goto O
	}
	P = aT
	Q = af
P:
	ci = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ci {
		e = P
		p = Q
		goto h
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cj
	if cj == 0 {
		cp = g
		cq = P
		cr = Q
		goto Q
	}
	e = P
	p = Q
h:
	cs = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cs {
		goto R
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ct
	if ct != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
R:
	eF = m.G18
	if e == eF {
		goto S
	}
	eG = m.G17
	if e == eG {
		goto S
	}
	eH = m.G5
	if e != eH {
		goto a4
	}
S:
	eI = m.G18
	cv = base.B2i32(e == eI)
a5:
	if cv != 0 {
		goto a6
	}
	V = c
	W = d
	X = e
	H = p
	goto p
aY:
	bU = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bU {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bU + 1
a7:
	eq = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[125])))
	g = m.Env.PyObject_VectorcallMethod(m, er, b+128, int32(-2147483645), w)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bV {
		goto T
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bW
	if bW != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
T:
	bX = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bX {
		goto U
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bY
	if bY != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
U:
	bZ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bZ {
		goto V
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = b0
	if b0 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
V:
	if g != 0 {
		goto a0
	}
	b1 = 0
	b2 = b1
	b3 = b1
	goto aZ
W:
	cS = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cS {
		goto X
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cT
	if cT != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
X:
	eS = Fn10753(m)
	a = m.M
	if eS != 0 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cR
	cU = m.G1
	if u != 0 {
		goto a9
	}
	cV = 27635
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cU + cV
	eT = m.G9
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = m.Env.PyErr_Format(m, eU, cU+53039, b+32)
	a = m.M
a8:
	ah = 0
	cW = 461
	if u == ah {
		c0 = c
		c1 = d
		c2 = cW
		goto G
	}
	ai = c
	aj = f
	ak = cW
	G = u
	al = ah
	am = ah
	an = ah
	goto s
Q:
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
	e = cq
	p = cr
	goto h
a2:
	o = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if o != 0 {
		goto bb
	}
	y = g
	z = c
	A = d
	B = 461
	goto c
O:
	*(*int32)(unsafe.Add(a, uint32(aV))) = ch + 1
	P = aV
	Q = cg
	goto P
bc:
	ag = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ce = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ce {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = ce + 1
bd:
	aU = *(*int32)(unsafe.Add(a, uint32(g)+20))
	cf = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741824 <= cf {
		P = aU
		Q = ag
		goto P
	}
	aV = aU
	cg = ag
	ch = cf
	goto O
N:
	if O < 3 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	ev = m.G1
	ew = m.G9
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = m.Env.PyErr_Format(m, ex, ev+124945, b)
	a = m.M
	y = g
	z = c
	A = d
	B = 461
	goto c
a1:
	ca = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ca == 2 {
		goto bc
	}
	O = ca
	goto N
be:
	cb = 461
	if O < 0 {
		y = g
		z = c
		A = d
		B = cb
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = O
	cc = m.G1
	if O == 1 {
		goto bf
	}
	cd = 27635
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cc + cd
	ez = m.G9
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = m.Env.PyErr_Format(m, eA, cc+53039, b+16)
	a = m.M
	y = g
	z = c
	A = d
	B = cb
	goto c
bf:
	cd = 125320
	goto bg
bb:
	ck = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ck {
		goto Y
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cl
	if cl != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Y:
	eC = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(eC)+112))
	u = m.T0[aW].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if u == 0 {
		cR = 0
		goto W
	}
	R = m.T0[aW].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if R == 0 {
		cR = 1
		goto W
	}
	cm = 0
	eD = m.T0[aW].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	eE = Fn10756(m, eD, 2)
	a = m.M
	if !(cm <= eE) {
		ai = c
		aj = f
		ak = 461
		G = u
		al = R
		am = o
		an = cm
		goto s
	}
	cn = *(*int32)(unsafe.Add(a, uint32(o)))
	if !(cn <= 1073741823) {
		e = R
		p = u
		goto h
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = co
	if co != 0 {
		e = R
		p = u
		goto h
	}
	cp = o
	cq = R
	cr = u
	goto Q
a4:
	cu = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= cu {
		cv = cu
		goto a5
	}
	i = c
	j = d
	k = e
	l = p
	n = 462
	goto a
a6:
	eJ = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[126])))
	t = Fn10590(m, eK)
	a = m.M
	if t == 0 {
		i = c
		j = d
		k = e
		l = p
		n = 463
		goto a
	}
	x = m.Env.PyList_New(m, int32(1))
	a = m.M
	if x != 0 {
		goto bh
	}
	cz = 0
bi:
	ai = c
	aj = p
	ak = 463
	G = t
	al = 0
	am = cz
	an = e
	goto s
bj:
	eQ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	eR = m.G12
	if eQ == eR {
		goto bk
	}
	cE = b + 132
	aZ = 0
	cF = -2147483646
	S = t
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = x
	T = Fn10598(m, S, cE, cF, 0)
	a = m.M
	Fn10572(m, aZ)
	a = m.M
	cG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cG {
		goto Z
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cH
	if cH != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Z:
	cI = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cI {
		goto aa
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cJ
	if cJ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aa:
	cK = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cK {
		goto ab
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cL
	if cL != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ab:
	cM = 463
	if T == 0 {
		i = c
		j = d
		k = e
		l = p
		n = cM
		goto a
	}
	cN = 0
	Fn10638(m, T, cN, cN)
	a = m.M
	cO = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cO {
		i = c
		j = d
		k = e
		l = p
		n = cM
		goto a
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cP
	cQ = 463
	if cP == 0 {
		a6 = T
		a7 = c
		a8 = d
		a9 = e
		ba = p
		bb = cQ
		goto q
	}
	i = c
	j = d
	k = e
	l = p
	n = cQ
	goto a
bh:
	cw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cw {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cw + 1
bm:
	eL = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(eL))) = e
	eM = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[123])))
	eN = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(eN)+72))
	if cy == 0 {
		goto bn
	}
	eO = m.T0[cy].(func(*base.Module, int32, int32) int32)(m, h, cx)
	a = m.M
	F = eO
bo:
	if F != 0 {
		goto bj
	}
	cz = x
	goto bi
bn:
	eP = m.Env.PyObject_GetAttr(m, h, cx)
	a = m.M
	F = eP
	goto bo
bk:
	aX = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cA = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cA {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = cA + 1
bp:
	cB = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cB {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = cB + 1
bq:
	cC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cC {
		goto ac
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cD
	if cD != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ac:
	cE = b + 128
	aZ = aY
	cF = 3
	S = aX
	goto bl
a9:
	cV = 125320
	goto ba
aA:
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = c7
	if c7 != 0 {
		i = ap
		j = d
		k = aq
		l = ar
		n = as
		goto a
	}
	a6 = ao
	a7 = ap
	a8 = d
	a9 = aq
	ba = ar
	bb = as
	goto q
az:
	de = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < de {
		goto ad
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = df
	if df != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ad:
	dg = m.G5
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	if !(dh <= 1073741823) {
		J = V
		K = W
		L = X
		Y = H
		N = dg
		goto y
	}
	di = m.G5
	*(*int32)(unsafe.Add(a, uint32(di))) = dh + 1
	J = V
	K = W
	L = X
	Y = H
	N = di
	goto y
}
func Fn11192(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	d0 = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d0
	ft = *(*int64)(unsafe.Add(a, uint32(bx)+uint32(_consts[128])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aj + 25127
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aj + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aj + 27635
	d3 = m.G15
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = m.Env.PyErr_Format(m, d4, aj+124861, b)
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
	Fn11051(m, dY+25084, 213, dY+2158)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aS + 25127
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aS + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aS + 27635
	fq = m.G15
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	fs = m.Env.PyErr_Format(m, fr, aS+124861, b+32)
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
	bI = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[129])))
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
	Fn11051(m, dH+25084, aD, dH+2158)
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
	d7 = Fn11157(m, l3, by, b+64, a0, b+56, l2, ai, d6+25127, a0)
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
	d2 = Fn11157(m, l3, by, b+64, aX, b+56, l2, ai, d1+25127, aX)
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
	ej = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[130])))
	a5 = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[131])))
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
	bS = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[132])))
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
	bR = Fn11054(m, a5)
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
	eF = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[130])))
	be = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[133])))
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
	o = Fn11039(m, X, cv, cu)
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
	eN = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[134])))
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
	eP = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[135])))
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
	eE = Fn11075(m, cg, eD)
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
	cp = Fn11054(m, be)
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
	eU = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[130])))
	bi = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[136])))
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
	cV = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[137])))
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
	cU = Fn11054(m, bi)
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
	G = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[138])))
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
	an = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[139])))
	if an == 0 {
		goto bg
	}
	e7 = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[140])))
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
	aq = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bn = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	fk = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[142])))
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
	de = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[139])))
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(dd)+uint32(_consts[140]))))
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
	fb = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[141])))
	if fb != 0 {
		goto D
	}
	fc = Fn11193(m)
	a = m.M
	if fc < 0 {
		goto C
	}
	fd = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[139])))
	if fe == 0 {
		goto D
	}
	ff = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[140])))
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
func Fn11727(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	fq = *(*int64)(unsafe.Add(a, uint32(dm)+uint32(_consts[143])))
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
	*(*int32)(unsafe.Add(a, uint32(c))) = ae + 62028
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ae + 4681
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ae + 125320
	dv = m.G15
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = m.Env.PyErr_Format(m, dw, ae+124861, c)
	a = m.M
c:
	dk = m.G1
	Fn11546(m, dk+61998, 557, dk+2541)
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
	Fn11546(m, df+61998, f, df+2541)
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
	aR = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[144])))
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
	do = Fn11665(m, l3, l1+l2<<2, c+64, as, c+52, l2, aq, dn+62028, as)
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
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ac + 62028
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ac + 4681
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ac + 125320
	dp = m.G15
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = m.Env.PyErr_Format(m, dq, ac+124861, c+32)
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
	aX = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[146])))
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
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[145])))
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
	dE = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[147])))
	at = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[148])))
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
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[150])))
	r = Fn11532(m, dK)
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
	a2 = Fn11549(m, at)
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
	a7 = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[151])))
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
	bc = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[152])))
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
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[153])))
	dV = *(*int32)(unsafe.Add(a, uint32(af)+4))
	dW = m.G27
	if dV == dW {
		t = af
		goto A
	}
	bh = Fn11712(m, af, dU)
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
	dX = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = dY
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = t
	dZ = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(t)+16))
	O = Fn11728(m, c+64, 3, dZ+63, bl<<25>>31+int32(uint32(bl)>>2)&7)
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
	Q = Fn11533(m, P, bs, bt, 0)
	a = m.M
	Fn11515(m, aw)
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
	Fn11581(m, Q, ay, ay, ay)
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
	bJ = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[146])))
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
	d9 = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[147])))
	aA = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[148])))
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
	bU = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[156])))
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
	ci = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[146])))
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
	bP = Fn11549(m, aA)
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
	bW = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[146])))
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
	b2 = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[146])))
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
	b4 = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[157])))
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
	ca = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[146])))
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
	cc = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[158])))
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
	eG = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[147])))
	aB = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[148])))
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
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[150])))
	x = Fn11532(m, eM)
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
	cn = Fn11549(m, aB)
	a = m.M
	if cn == 0 {
		goto J
	}
	H = cn
	goto N
a0:
	fd = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[149])))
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
	cs = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[151])))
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
	cw = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[152])))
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
	e8 = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = e9
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = j
	fa = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(j)+16))
	T = Fn11728(m, c+64, 3, fa+37, cD<<25>>31+int32(uint32(cD)>>2)&7)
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
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[153])))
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
	V = Fn11533(m, U, cK, cL, 0)
	a = m.M
	Fn11515(m, aH)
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
	Fn11581(m, V, aI, aI, aI)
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
	cY = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[161])))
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
