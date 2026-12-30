//go:build !arm64 && !amd64

package p84

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p83"
	"unsafe"
)

func Fn841(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 40200
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 27185
	d7 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto ai
	}
	bX = y + 6388
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bX
	if l2 < 2 {
		goto ak
	}
	bY = 5
al:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bY
	d8 = m.G10
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = m.Env.PyErr_Format(m, d9, y+122245, b)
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
	Fn750(m, dD+40094, 845, dD+3987)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aw + 40200
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aw + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aw + 27185
	eO = m.G10
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = m.Env.PyErr_Format(m, eP, aw+122245, b+32)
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
	Fn750(m, dc+40094, ap, dc+3987)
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
	ek = m.G27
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
	B = Fn742(m, A, b9, ca, cb)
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
	eb = m.G13
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = m.Env.PyErr_GivenExceptionMatches(m, bZ, ec)
	a = m.M
	if ed == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
at:
	b0 = Fn752(m, aZ)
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
	dK = Fn797(m, bg, b+64, aJ, b+124, dJ+40200)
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
	dN = Fn798(m, l3, b+64, b+96, l2, V, dM+40200, 1)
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
	bX = y + 6849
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
	eg = m.G13
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = m.Env.PyErr_GivenExceptionMatches(m, b3, eh)
	a = m.M
	if ei == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a8:
	b4 = Fn752(m, a0)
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
		Fn750(m, cn+40094, 856, cn+3987)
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
	er = m.G22
	if d == er {
		goto V
	}
	es = m.G21
	if d == es {
		goto V
	}
	et = m.G5
	if d != et {
		goto bd
	}
V:
	eu = m.G22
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
	Fn750(m, c3+40094, k, c3+3987)
	a = m.M
	Q = e
	R = 0
	goto v
z:
	eL = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eM = m.G27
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
	ex = m.G13
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = m.Env.PyErr_GivenExceptionMatches(m, cx, ey)
	a = m.M
	if ez == 0 {
		goto Y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bq:
	cy = Fn752(m, a3)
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
	eI = m.G13
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = m.Env.PyErr_GivenExceptionMatches(m, cL, eJ)
	a = m.M
	if eK != 0 {
		goto br
	}
	k = 871
	goto a
ae:
	cM = Fn752(m, a4)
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
func Fn843(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 65332
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 27185
	d7 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto ai
	}
	bX = y + 6388
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bX
	if l2 < 2 {
		goto ak
	}
	bY = 5
al:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bY
	d8 = m.G10
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = m.Env.PyErr_Format(m, d9, y+122245, b)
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
	Fn750(m, dD+65228, 911, dD+3987)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aw + 65332
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aw + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aw + 27185
	eO = m.G10
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = m.Env.PyErr_Format(m, eP, aw+122245, b+32)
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
	Fn750(m, dc+65228, ap, dc+3987)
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
	ek = m.G27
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
	B = Fn742(m, A, b9, ca, cb)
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
	eb = m.G13
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = m.Env.PyErr_GivenExceptionMatches(m, bZ, ec)
	a = m.M
	if ed == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
at:
	b0 = Fn752(m, aZ)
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
	dK = Fn797(m, bg, b+64, aJ, b+124, dJ+65332)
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
	dN = Fn798(m, l3, b+64, b+96, l2, V, dM+65332, 1)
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
	bX = y + 6849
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
	eg = m.G13
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = m.Env.PyErr_GivenExceptionMatches(m, b3, eh)
	a = m.M
	if ei == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a8:
	b4 = Fn752(m, a0)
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
		Fn750(m, cn+65228, 922, cn+3987)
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
	er = m.G22
	if d == er {
		goto V
	}
	es = m.G21
	if d == es {
		goto V
	}
	et = m.G5
	if d != et {
		goto bd
	}
V:
	eu = m.G22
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
	Fn750(m, c3+65228, k, c3+3987)
	a = m.M
	Q = e
	R = 0
	goto v
z:
	eL = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eM = m.G27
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
	ex = m.G13
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = m.Env.PyErr_GivenExceptionMatches(m, cx, ey)
	a = m.M
	if ez == 0 {
		goto Y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bq:
	cy = Fn752(m, a3)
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
	eI = m.G13
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = m.Env.PyErr_GivenExceptionMatches(m, cL, eJ)
	a = m.M
	if eK != 0 {
		goto br
	}
	k = 937
	goto a
ae:
	cM = Fn752(m, a4)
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
func Fn844(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 39821
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 27185
	d7 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto ai
	}
	bX = y + 6388
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bX
	if l2 < 2 {
		goto ak
	}
	bY = 5
al:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bY
	d8 = m.G10
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = m.Env.PyErr_Format(m, d9, y+122245, b)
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
	Fn750(m, dD+39707, 944, dD+3987)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aw + 39821
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aw + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aw + 27185
	eO = m.G10
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = m.Env.PyErr_Format(m, eP, aw+122245, b+32)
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
	Fn750(m, dc+39707, ap, dc+3987)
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
	ek = m.G27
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
	B = Fn742(m, A, b9, ca, cb)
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
	eb = m.G13
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = m.Env.PyErr_GivenExceptionMatches(m, bZ, ec)
	a = m.M
	if ed == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
at:
	b0 = Fn752(m, aZ)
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
	aZ = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[16])))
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
	dK = Fn797(m, bg, b+64, aJ, b+124, dJ+39821)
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
	dN = Fn798(m, l3, b+64, b+96, l2, V, dM+39821, 1)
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
	bX = y + 6849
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
	eg = m.G13
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = m.Env.PyErr_GivenExceptionMatches(m, b3, eh)
	a = m.M
	if ei == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a8:
	b4 = Fn752(m, a0)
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
		Fn750(m, cn+39707, 955, cn+3987)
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
	er = m.G22
	if d == er {
		goto V
	}
	es = m.G21
	if d == es {
		goto V
	}
	et = m.G5
	if d != et {
		goto bd
	}
V:
	eu = m.G22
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
	a3 = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[17])))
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
	Fn750(m, c3+39707, k, c3+3987)
	a = m.M
	Q = e
	R = 0
	goto v
z:
	eL = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eM = m.G27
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
	a4 = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[16])))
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
	ex = m.G13
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = m.Env.PyErr_GivenExceptionMatches(m, cx, ey)
	a = m.M
	if ez == 0 {
		goto Y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bq:
	cy = Fn752(m, a3)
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
	eI = m.G13
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = m.Env.PyErr_GivenExceptionMatches(m, cL, eJ)
	a = m.M
	if eK != 0 {
		goto br
	}
	k = 970
	goto a
ae:
	cM = Fn752(m, a4)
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
func Fn2981(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	eI = *(*int64)(unsafe.Add(a, uint32(dh)+uint32(_consts[18])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = am + 38930
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = am + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = am + 122704
	dp = m.G10
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = m.Env.PyErr_Format(m, dq, am+122245, b+32)
	a = m.M
c:
	bb = m.G1
	Fn2709(m, bb+38917, 1028, bb+4148)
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
	Fn2709(m, c5+38917, af, c5+4148)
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
	dv = m.G26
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
	dw = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[19])))
	aD = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[20])))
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
	bj = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[21])))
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
	al = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[22])))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[23])))
	if a0 < 1 {
		goto E
	}
	dn = *(*int32)(unsafe.Add(a, uint32(al)+16))
	if dn != 12 {
		goto E
	}
	a1 = m.G1
	a2 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[23]))) = a2
	R = *(*int32)(unsafe.Add(a, uint32(a1+917572+a2<<2)+3680))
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
	dj = Fn2835(m, l3, l1+l2<<2, b+88, az, b+84, l2, ax, di+38930, az)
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aj + 38930
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aj + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aj + 122704
	dk = m.G10
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = m.Env.PyErr_Format(m, dl, aj+122245, b+64)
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
	Fn2709(m, cW+33417, aT, cW+4148)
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
	eD = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[24])))
	eE = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[25])))
	eF = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[26])))
	eG = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[27])))
	eH = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[28])))
	cT = Fn2847(m, eD, eC+1416, eE, v, eF, eG, eH)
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
	Fn2709(m, cO+33417, aS, cO+4148)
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
	ex = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[24])))
	ey = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[29])))
	ez = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[26])))
	eA = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[27])))
	eB = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[28])))
	cL = Fn2847(m, ex, ew+1415, ey, u, ez, eA, eB)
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
	dy = m.G13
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
	aE = Fn2728(m, aD)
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
	dG = m.G27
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
	p = Fn2720(m, T, br, bs, bt)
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
	bz = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[30])))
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
	bE = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[31])))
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
	dL = m.G27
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
	g = Fn2720(m, U, bN, bO, aH)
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
	Fn2709(m, bZ+38917, 1036, bZ+4148)
	a = m.M
	Fn2710(m, aq, b+104, b+108, b+100)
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
	q = Fn2758(m, f, V, 0)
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
	dP = m.G22
	if q == dP {
		goto T
	}
	dQ = m.G21
	if q == dQ {
		goto T
	}
	dR = m.G5
	if q != dR {
		goto aH
	}
T:
	dS = m.G22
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
	Fn2748(m, dX, aL, aM, aN)
	a = m.M
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aP
t:
	Fn2711(m, aq, E, D, F)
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
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[32])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = cr + 25123
	ei = m.G41
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = m.Env.PyErr_Format(m, ej, cr+8717, b)
	a = m.M
	h = c
	i = d
	j = 0
	k = 1038
	l = g
	goto a
aJ:
	Fn2690(m, aL)
	a = m.M
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aQ
	Fn2690(m, aM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aQ
	Fn2690(m, aN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aQ
	Fn2711(m, aq, E, D, F)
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
	dZ = m.Env.Py_EnterRecursiveCall(m, dY+12537)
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
	d2 = m.G16
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	m.Env.PyErr_SetString(m, d3, d1+50997)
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
	cb = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[33])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cA + 25123
	eo = m.G41
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = m.Env.PyErr_Format(m, ep, cA+8717, b+16)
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
	ar = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[34])))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[35])))
	if ct < 1 {
		goto a6
	}
	el = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	if el == 28 {
		cu = m.G1
		cv = ct + -1
		*(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[35]))) = cv
		G = *(*int32)(unsafe.Add(a, uint32(cu+917572+cv<<2)+3716))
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
	as = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[36])))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[37])))
	if cC < 1 {
		goto a7
	}
	er = *(*int32)(unsafe.Add(a, uint32(as)+16))
	if er == 28 {
		cD = m.G1
		cE = cC + -1
		*(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[37]))) = cE
		H = *(*int32)(unsafe.Add(a, uint32(cD+917572+cE<<2)+3752))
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
func Fn5270(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a3, dB, b, a4, R, a5, as, a6, at, a7, au, a8, dC, dD, av, a9 int32
	var aw, ba, ax, bb, S, dE, dF, dG, dH, dI, bc, bd, ay, az, dJ, aA int32
	var aB, w, x, dK, dL, dM, dN, be, h, aC, aD, aE, dO, bf, j, dP int32
	var aF, u, dQ, bg, aG, bh, aH, bi, dR, T, f, g, bj, dS, aI, dT int32
	var G, bk, bl, dU, dV, dW, bm, k, dX, bn, dY, bo, dZ, d0, i, bp int32
	var bq, d1, br, d2, bs, d3, d4, l, d5, bt, d6, bu, d7, d8, v, bv int32
	var bw, d9, ea, U, aJ, bx, by, bz, bA, y, H, bB, bC, z, bD, bE int32
	var bF, bG, bH, bI, bJ, bK, V, bL, bM, bN, bO, bP, bQ, W, bR, bS int32
	var X, Y, bT, bU, A, Z, bV, bW, aa, bX, bY, r, aK, bZ, B, b0 int32
	var C, b1, n, c, b2, eb, aL, ec, I, b3, b4, ed, ee, ef, b5, o int32
	var eg, b6, eh, b7, ei, ej, d, b8, b9, ek, el, em, en, ca, eo, cb int32
	var aM, cc, aN, aO, cd, ce, aP, cf, ep, J, cg, aQ, aR, ch, eq, ci int32
	var aS, D, er, es, et, ab, aT, cj, aU, ck, eu, cl, aV, cm, ev, cn int32
	var K, aW, ew, ac, co, cp, ex, ey, ad, cq, cr, cs, ct, cu, cv, E int32
	var ae, ez, aX, eA, L, cw, cx, eB, eC, eD, cy, p, eE, cz, eF, cA int32
	var eG, eH, q, cB, cC, cD, eI, eJ, aY, aZ, cE, cF, cG, cH, F, cI int32
	var N, cJ, af, cK, cL, cM, cN, cO, cP, cQ, a0, cR, cS, a1, cT, cU int32
	var a2, cV, cW, cX, ag, cY, cZ, c0, c1, c2, c3, c4, c5, s, t, O int32
	var c6, ah, c7, c8, c9, da, db, dc, ai, dd, de, df, dg, aj, dh, di int32
	var ak, dj, dk, dl, dm, dn, e, al, do, dp, am, dq, dr, an, ds, dt int32
	var P, ao, eK, eL, eM, ap, du, dv, aq, dw, dx, ar, dy, dz, dA, Q int32
	var eN, eO int64
	_, _, _ = dG, ey, eM
	a3 = 0
	dB = m.G0
	b = dB - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	a4 = m.G1
	eN = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eO
	if l3 == a3 {
		goto N
	}
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if R < 0 {
		goto f
	}
	if R == 0 {
		goto N
	}
	a5 = l1 + l2<<2
	switch l2 {
	case 0:
		goto ao
	case 1:
		goto O
	case 2:
		goto P
	case 3:
		goto ap
	default:
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = S + 48697
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = S + 27185
	dE = m.G10
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = m.Env.PyErr_Format(m, dF, S+122245, b)
	a = m.M
g:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aq == 0 {
		goto l
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dw {
		goto l
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dx
	if dx != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
l:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ar == 0 {
		goto m
	}
	dy = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dy {
		goto m
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dz
	if dz != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
m:
	dA = m.G1
	Fn4944(m, dA+48646, 801, dA+3579)
	a = m.M
	Q = 0
h:
	m.G0 = b + 112
	return Q
f:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ap == 0 {
		goto g
	}
	du = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < du {
		goto g
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dv
	if dv != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	goto g
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	ao = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ao + 48697
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ao + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ao + 27185
	eK = m.G10
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = m.Env.PyErr_Format(m, eL, ao+122245, b+32)
	a = m.M
	goto f
ar:
	P = x + 2
	goto b
as:
	P = x + 3
	goto b
at:
	P = l2 + az
	goto b
i:
	h = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aE
	dO = m.G5
	if aD != dO {
		goto au
	}
	bf = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bf {
		e = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bf + 1
	e = h
a:
	al = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if al == 0 {
		goto n
	}
	do = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < do {
		goto n
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dp
	if dp != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
n:
	am = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if am == 0 {
		goto o
	}
	dq = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dq {
		goto o
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dr
	if dr != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
o:
	an = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if an == 0 {
		Q = e
		goto h
	}
	ds = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ds {
		Q = e
		goto h
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dt
	if dt != 0 {
		Q = e
		goto h
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	Q = e
	goto h
Q:
	bc = 3
	bd = l2 & bc
	if bd == bc {
		aB = l2
		goto av
	}
	ay = b + 64 + l2<<2
	az = 0
aw:
	dJ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if dJ == 0 {
		goto at
	}
	aA = az + 1
	if bd^aA != 3 {
		ay = ay + 4
		az = aA
		goto aw
	}
	aB = l2 + aA
av:
	if uint32(l2) < 3 {
		goto i
	}
	w = b + 64 + aB<<2
	x = aB
ax:
	dK = *(*int32)(unsafe.Add(a, uint32(w)))
	if dK == 0 {
		P = x
		goto b
	}
	dL = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if dL != 0 {
		goto ay
	}
	P = x + 1
	goto b
ao:
	dH = m.G1
	dI = Fn5146(m, l3, a5, b+80, b+64, l2, R, dH+48697)
	a = m.M
	if dI < 0 {
		goto f
	}
	goto Q
N:
	if l2 != 3 {
		goto aq
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	a9 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < a9 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = a9 + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ba {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = ba + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bb {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bb + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ax
	goto i
O:
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < a8 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = a8 + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = au
	dC = m.G1
	dD = Fn5146(m, l3, a5, b+80, b+64, l2, R, dC+48697)
	a = m.M
	if dD < 0 {
		goto f
	}
	if 2 < uint32(l2) {
		goto i
	}
	goto Q
P:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < a7 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = a7 + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = at
	goto O
ap:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < a6 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = a6 + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = as
	goto P
ay:
	dM = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if dM == 0 {
		goto ar
	}
	dN = *(*int32)(unsafe.Add(a, uint32(w+12)))
	if dN == 0 {
		goto as
	}
	be = x + 4
	if be != 3 {
		w = w + 16
		x = be
		goto ax
	}
	goto i
au:
	j = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dP = *(*int32)(unsafe.Add(a, uint32(j)+92))
	aF = dP
aF:
	u = *(*int32)(unsafe.Add(a, uint32(aF)))
	if u == 0 {
		goto aG
	}
	dQ = m.G5
	if u != dQ {
		goto aH
	}
aG:
	bg = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	if bg != 0 {
		aF = bg
		goto aF
	}
	aG = 0
	T = aG
	f = aG
	g = aG
aI:
	bj = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[40])))
	aI = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[41])))
	dT = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, dS, aI, dT)
	a = m.M
	if G == 0 {
		goto aJ
	}
	bk = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bk {
		k = G
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bk + 1
	k = G
R:
	dX = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[42])))
	dY = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(dY)+72))
	if bo == 0 {
		goto aK
	}
	dZ = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, k, bn)
	a = m.M
	i = dZ
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = i
	if i != 0 {
		goto aM
	}
	X = k
	Y = 807
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	bT = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bT {
		A = Y
		goto j
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bU
	if bU != 0 {
		A = Y
		goto j
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	A = Y
j:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if Z == 0 {
		goto p
	}
	bV = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bV {
		goto p
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bW
	if bW != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
p:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aa == 0 {
		goto q
	}
	bX = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bX {
		goto q
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bY
	if bY != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
q:
	r = *(*int32)(unsafe.Add(a, uint32(j)+88))
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = r
	if r != 0 {
		goto aO
	}
	bZ = 0
	n = bZ
	c = bZ
r:
	b2 = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[40])))
	aL = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[41])))
	ec = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, eb, aL, ec)
	a = m.M
	if I == 0 {
		goto aP
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b3 {
		o = I
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = b3 + 1
	o = I
S:
	eg = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[43])))
	eh = *(*int32)(unsafe.Add(a, uint32(o)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(eh)+72))
	if b7 == 0 {
		goto aQ
	}
	ei = m.T0[b7].(func(*base.Module, int32, int32) int32)(m, o, b6)
	a = m.M
	d = ei
aR:
	if d != 0 {
		goto aS
	}
	s = o
	t = 0
	O = 812
k:
	c6 = *(*int32)(unsafe.Add(a, uint32(j)+92))
	ah = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = T
	if ah == 0 {
		goto s
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < c7 {
		goto s
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = c8
	if c8 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
s:
	if f == 0 {
		goto t
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c9 {
		goto t
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = da
	if da != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	if g == 0 {
		goto u
	}
	db = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < db {
		goto u
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dc
	if dc != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ai == 0 {
		goto v
	}
	dd = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dd {
		goto v
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = de
	if de != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
v:
	if s == 0 {
		goto w
	}
	df = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < df {
		goto w
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dg
	if dg != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
w:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aj == 0 {
		goto x
	}
	dh = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dh {
		goto x
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = di
	if di != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
x:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ak == 0 {
		goto y
	}
	dj = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dj {
		goto y
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dk
	if dk != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
y:
	if t == 0 {
		goto z
	}
	dl = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dl {
		goto z
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dm
	if dm != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
z:
	dn = m.G1
	Fn4944(m, dn+48646, O, dn+3579)
	a = m.M
	e = 0
	goto a
aH:
	bh = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bh {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bh + 1
aT:
	aH = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bi {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bi + 1
aU:
	dR = m.Env.PyException_GetTraceback(m, u)
	a = m.M
	T = u
	f = aH
	g = dR
	goto aI
A:
	A = 807
	goto j
aJ:
	bl = m.Env.PyErr_Occurred(m)
	a = m.M
	if bl == 0 {
		goto aV
	}
	dU = m.G13
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = m.Env.PyErr_GivenExceptionMatches(m, bl, dV)
	a = m.M
	if dW == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aV:
	bm = Fn4947(m, aI)
	a = m.M
	if bm == 0 {
		goto A
	}
	k = bm
	goto R
aK:
	d0 = m.Env.PyObject_GetAttr(m, k, bn)
	a = m.M
	i = d0
	goto aL
aM:
	bp = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bp {
		goto T
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bq
	if bq != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
T:
	d1 = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[44])))
	d2 = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(d2)+72))
	if bs == 0 {
		goto aW
	}
	d3 = m.T0[bs].(func(*base.Module, int32, int32) int32)(m, aC, br)
	a = m.M
	l = d3
aX:
	if l != 0 {
		goto aY
	}
	A = 810
	goto j
aW:
	d4 = m.Env.PyObject_GetAttr(m, aC, br)
	a = m.M
	l = d4
	goto aX
aY:
	d5 = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[45])))
	d6 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(d6)+72))
	if bu == 0 {
		goto aZ
	}
	d7 = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, l, bt)
	a = m.M
	v = d7
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = v
	if v != 0 {
		goto a1
	}
	X = l
	Y = 810
	goto aN
aZ:
	d8 = m.Env.PyObject_GetAttr(m, l, bt)
	a = m.M
	v = d8
	goto a0
a1:
	bv = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bv {
		goto U
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bw
	if bw != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
U:
	d9 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ea = m.G27
	if d9 == ea {
		goto a2
	}
	y = 0
	H = i
	bB = b + 80 | 4
	bC = -2147483645
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	z = Fn4931(m, H, bB, bC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = z
	if y == 0 {
		goto B
	}
	bD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bD {
		goto B
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bE
	if bE != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
B:
	bF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bF {
		goto V
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bG
	if bG != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	bH = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bH {
		goto W
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bI
	if bI != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
W:
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bJ
	if z == bJ {
		goto a4
	}
	bK = *(*int32)(unsafe.Add(a, uint32(j)+92))
	V = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = T
	if V == 0 {
		goto C
	}
	bL = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bL {
		goto C
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bM
	if bM != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
C:
	if f == 0 {
		goto D
	}
	bN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bN {
		goto D
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bO
	if bO != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	if g != 0 {
		goto a5
	}
	e = z
	goto a
a2:
	U = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bx {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bx + 1
a6:
	by = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < by {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = by + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = U
	bz = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bz {
		goto X
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bA
	if bA != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
X:
	y = aJ
	H = U
	bB = b + 80
	bC = 4
	goto a3
a4:
	W = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if W == 0 {
		goto E
	}
	bR = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bR {
		goto E
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bS
	if bS != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	goto A
a5:
	bP = *(*int32)(unsafe.Add(a, uint32(g)))
	if !(bP <= 1073741823) {
		e = z
		goto a
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bQ
	if bQ != 0 {
		e = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	e = z
	goto a
aO:
	B = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
	b0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b0 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = b0 + 1
a8:
	C = *(*int32)(unsafe.Add(a, uint32(r)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	if C == 0 {
		n = 0
		c = B
		goto r
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b1 {
		n = C
		c = B
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = b1 + 1
	n = C
	c = B
	goto r
Y:
	s = 0
	t = c4
	O = c5
	goto k
Z:
	c4 = 0
	c5 = 812
	goto Y
aP:
	b4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b4 == 0 {
		goto a9
	}
	ed = m.G13
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = m.Env.PyErr_GivenExceptionMatches(m, b4, ee)
	a = m.M
	if ef == 0 {
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a9:
	b5 = Fn4947(m, aL)
	a = m.M
	if b5 == 0 {
		goto Z
	}
	o = b5
	goto S
aQ:
	ej = m.Env.PyObject_GetAttr(m, o, b6)
	a = m.M
	d = ej
	goto aR
aS:
	b8 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b8 {
		goto aa
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b9
	if b9 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aa:
	if c == d {
		ac = 1
		goto F
	}
	ek = *(*int32)(unsafe.Add(a, uint32(c)+4))
	el = *(*int32)(unsafe.Add(a, uint32(ek)+84))
	if -1 < el {
		goto G
	}
	em = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if em&64 == 0 {
		goto G
	}
	en = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(en)+84))
	if -1 < ca {
		goto ab
	}
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if eo&64 == 0 {
		goto ab
	}
	cb = 1
	if c == d {
		J = cb
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if aM == 0 {
		goto ba
	}
	cc = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	if 1 <= cc {
		goto bb
	}
	cg = 0
bc:
	ac = cg
F:
	co = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < co {
		goto ac
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cp
	if cp != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ac:
	if r == 0 {
		goto ad
	}
	ex = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if ex == n {
		goto ad
	}
	ey = m.Env.PyException_SetTraceback(m, r, n)
	a = m.M
ad:
	ad = *(*int32)(unsafe.Add(a, uint32(j)+88))
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = r
	if ad == 0 {
		goto H
	}
	cq = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cq {
		goto H
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cr
	if cr != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
H:
	if c == 0 {
		goto I
	}
	cs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cs {
		goto I
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ct
	if ct != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
I:
	if n == 0 {
		goto J
	}
	cu = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cu {
		goto J
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cv
	if cv != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
J:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = E
	if ac != 0 {
		goto bd
	}
	s = E
	t = 0
	O = A
	goto k
G:
	ew = m.Env.PyErr_GivenExceptionMatches(m, c, d)
	a = m.M
	ac = ew
	goto F
ab:
	if ca&67108864 == 0 {
		goto G
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= aQ {
		goto be
	}
	aW = 0
ae:
	ac = aW
	goto F
c:
	cg = J
	goto bc
ba:
	aP = c
bf:
	if aP == 0 {
		goto bg
	}
	cf = *(*int32)(unsafe.Add(a, uint32(aP)+128))
	if cf != d {
		aP = cf
		goto bf
	}
	J = cb
	goto c
bb:
	aN = aM + 16
	aO = cc + -1
bh:
	cd = *(*int32)(unsafe.Add(a, uint32(aN)))
	ce = base.B2i32(cd == d)
	if cd == d {
		J = ce
		goto c
	}
	if aO != 0 {
		aN = aN + 4
		aO = aO + -1
		goto bh
	}
	J = ce
	goto c
bg:
	ep = m.G15
	J = base.B2i32(d == ep)
	goto c
be:
	aR = d + 16
	ch = aQ
bi:
	eq = *(*int32)(unsafe.Add(a, uint32(aR)))
	if c == eq {
		goto bj
	}
	ci = ch + -1
	if ci != 0 {
		aR = aR + 4
		ch = ci
		goto bi
	}
	aS = 0
bk:
	D = *(*int32)(unsafe.Add(a, uint32(d+16+aS<<2)))
	er = *(*int32)(unsafe.Add(a, uint32(D)+4))
	es = *(*int32)(unsafe.Add(a, uint32(er)+84))
	if -1 < es {
		goto d
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(D)+87)))
	if et&64 == 0 {
		goto d
	}
	ab = 1
	if c == D {
		K = ab
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if aT == 0 {
		goto bl
	}
	cj = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	if cj < 1 {
		goto d
	}
	aU = aT + 16
	ck = cj
bm:
	eu = *(*int32)(unsafe.Add(a, uint32(aU)))
	if eu == D {
		K = ab
		goto e
	}
	cl = ck + -1
	if cl == 0 {
		goto d
	}
	aU = aU + 4
	ck = cl
	goto bm
bj:
	aW = 1
	goto ae
e:
	aW = K
	goto ae
bn:
	K = 0
	goto e
d:
	cn = aS + 1
	if cn != aQ {
		aS = cn
		goto bk
	}
	goto bn
bl:
	aV = c
bo:
	if aV == 0 {
		goto bp
	}
	cm = *(*int32)(unsafe.Add(a, uint32(aV)+128))
	if cm != D {
		aV = cm
		goto bo
	}
	K = ab
	goto e
bp:
	ev = m.G15
	if D == ev {
		K = ab
		goto e
	}
	goto d
bd:
	ae = m.G1
	Fn4944(m, ae+48646, A, ae+3579)
	a = m.M
	Fn5254(m, j, b+100, b+104, b+108)
	a = m.M
	ez = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[40])))
	aX = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[41])))
	eA = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, ez, aX, eA)
	a = m.M
	if L == 0 {
		goto bq
	}
	cw = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cw {
		p = L
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = cw + 1
	p = L
af:
	eE = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[46])))
	eF = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(eF)+72))
	if cA == 0 {
		goto br
	}
	eG = m.T0[cA].(func(*base.Module, int32, int32) int32)(m, p, cz)
	a = m.M
	q = eG
bs:
	cB = 814
	if q == 0 {
		s = E
		t = p
		O = cB
		goto k
	}
	cC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cC {
		goto ag
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cD
	if cD != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ag:
	eI = *(*int32)(unsafe.Add(a, uint32(q)+4))
	eJ = m.G27
	if eI == eJ {
		goto bt
	}
	F = 0
	cI = -2147483646
	N = q
	cJ = b + 84
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	af = Fn4931(m, N, cJ, cI)
	a = m.M
	if F == 0 {
		goto K
	}
	cK = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cK {
		goto K
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cL
	if cL != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
K:
	cM = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cM {
		goto ah
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cN
	if cN != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ah:
	if af != 0 {
		goto bv
	}
	c4 = 0
	c5 = cB
	goto Y
ai:
	s = E
	t = 0
	O = 814
	goto k
bq:
	cx = m.Env.PyErr_Occurred(m)
	a = m.M
	if cx == 0 {
		goto bw
	}
	eB = m.G13
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = m.Env.PyErr_GivenExceptionMatches(m, cx, eC)
	a = m.M
	if eD == 0 {
		goto ai
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bw:
	cy = Fn4947(m, aX)
	a = m.M
	if cy == 0 {
		goto ai
	}
	p = cy
	goto af
br:
	eH = m.Env.PyObject_GetAttr(m, p, cz)
	a = m.M
	q = eH
	goto bs
bt:
	aY = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < cE {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cE + 1
bx:
	cF = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cF {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = cF + 1
by:
	cG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cG {
		goto aj
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cH
	if cH != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aj:
	F = aZ
	cI = 3
	N = aY
	cJ = b + 80
	goto bu
bv:
	cO = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cO {
		goto ak
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cP
	if cP != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ak:
	cQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cQ {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = cQ + 1
bz:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cR = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < cR {
		goto al
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = cS
	if cS != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
al:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cT = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < cT {
		goto am
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = cU
	if cU != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
am:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	cV = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < cV {
		goto an
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = cW
	if cW != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
an:
	cX = *(*int32)(unsafe.Add(a, uint32(j)+92))
	ag = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = T
	if ag == 0 {
		goto L
	}
	cY = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cY {
		goto L
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cZ
	if cZ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
L:
	if f == 0 {
		goto M
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c0 {
		goto M
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c1
	if c1 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
M:
	if g == 0 {
		e = h
		goto a
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c2 {
		e = h
		goto a
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c3
	if c3 != 0 {
		e = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	e = h
	goto a
}
func Fn6863(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	c7 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c7
	eQ = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[48])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = Y + 37209
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Y + 27185
	da = m.G10
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = m.Env.PyErr_Format(m, db, Y+122245, b)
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
	Fn6726(m, c5+37178, 285, c5+1482)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = as + 37209
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = as + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = as + 27185
	eN = m.G10
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	eP = m.Env.PyErr_Format(m, eO, as+122245, b+32)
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
	dn = m.G25
	if J != dn {
		goto an
	}
	bj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	do = m.G25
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
	d4 = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[49])))
	aT = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[50])))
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
	d9 = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[49])))
	aU = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[51])))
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
	ef = m.G27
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
	v = Fn6723(m, Q, bS, bT)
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
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[52])))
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
	ek = m.G27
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
	em = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = em
	E = Fn6723(m, R, b4, b3)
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
	Fn6759(m, E, aY, aY, aY)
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
	en = m.G10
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
	ep = Fn6823(m, x, s)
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
	Fn6726(m, cq+37178, q, cq+1482)
	a = m.M
	Fn6824(m, I, b+92, b+88, b+84)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ex = m.G26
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
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[54])))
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
	Fn6726(m, cO+37178, i, cO+1482)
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
	de = Fn6817(m, l3, a5, b+72, b+64, l2, X, dd+37209)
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
	c9 = Fn6817(m, l3, a5, b+72, b+64, l2, X, c8+37209)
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
	dw = m.G24
	if J != dw {
		goto aO
	}
	if c == d {
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dx = m.G24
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
	dp = m.G24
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
	dr = m.G22
	if l == dr {
		goto U
	}
	ds = m.G21
	if l == ds {
		goto U
	}
	dt = m.G5
	if l != dt {
		goto aY
	}
U:
	du = m.G22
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
	dH = m.G26
	if J != dH {
		goto a0
	}
	if c == d {
		goto a
	}
	dI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dJ = m.G26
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
	dA = m.G25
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
	dC = m.G22
	if n == dC {
		goto V
	}
	dD = m.G21
	if n == dD {
		goto V
	}
	dE = m.G5
	if n != dE {
		goto a6
	}
V:
	dF = m.G22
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
	dL = m.G30
	if J != dL {
		goto a8
	}
	if c == d {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dM = m.G30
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
	dS = m.G31
	if J != dS {
		goto h
	}
	if c == d {
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dT = m.G31
	if bC != dT {
		goto bd
	}
	dU = Fn6865(m, c, d)
	a = m.M
	B = dU
	goto g
a9:
	dQ = m.G31
	if bz != dQ {
		goto h
	}
	dR = Fn6864(m, c, d)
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
	dV = m.G30
	if bC != dV {
		goto h
	}
	dW = Fn6866(m, c, d)
	a = m.M
	B = dW
	goto g
aN:
	dX = m.G22
	if o == dX {
		goto X
	}
	dY = m.G21
	if o == dY {
		goto X
	}
	dZ = m.G5
	if o != dZ {
		goto bg
	}
X:
	d0 = m.G22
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
	d6 = m.G13
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = m.Env.PyErr_GivenExceptionMatches(m, bI, d7)
	a = m.M
	if d8 != 0 {
		goto bi
	}
	g = 288
	goto c
Y:
	bJ = Fn6733(m, aT)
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
	eb = m.G13
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = m.Env.PyErr_GivenExceptionMatches(m, bM, ec)
	a = m.M
	if ed == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bj:
	bN = Fn6733(m, aU)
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
	ev = m.G15
	a2 = base.B2i32(s == ev)
	goto P
ax:
	ey = m.G24
	if a3 != ey {
		goto bs
	}
	ez = m.G24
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
	eC = m.G25
	if a3 == eC {
		eD = m.G25
		eE = *(*int32)(unsafe.Add(a, uint32(eD)+44))
		eF = m.T0[eE].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		ak = eF
		goto ab
	}
	eG = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[55])))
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
	eL = m.G10
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	U = Fn6723(m, eM, b+76, -2147483647)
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
	Fn6759(m, U, F, F, F)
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
func Fn6867(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c4, b, a4, c5, W, a5, au, a6, av, a7, c6, c7, aw, a8, ax, a9 int32
	var X, c8, c9, da, db, dc, ba, ay, az, bb, dd, bc, bd, aA, z, A int32
	var de, df, dg, dh, be, d, c, aB, bf, H, di, aC, u, dj, bg, aD int32
	var bh, aE, bi, dk, aF, j, k, I, dl, bj, dm, dn, aG, do, bk, l int32
	var dp, dq, dr, ds, dt, Y, bl, bm, du, bn, dv, J, aH, bo, aI, bp int32
	var bq, br, bs, K, bt, aJ, aK, aL, dw, dx, aM, bu, dy, aN, dz, bv int32
	var n, dA, dB, dC, dD, dE, Z, bw, bx, dF, dG, dH, by, dI, dJ, bz int32
	var dK, aa, aO, ab, dL, dM, aP, bA, dN, ac, bB, dO, dP, dQ, bC, dR int32
	var dS, dT, dU, o, dV, dW, dX, dY, dZ, ad, bD, bE, aQ, aR, r, d0 int32
	var d1, L, bF, ae, B, bG, d2, aS, d3, N, bH, bI, d4, d5, d6, bJ int32
	var f, h, bK, d7, aT, d8, O, bL, bM, d9, ea, eb, bN, p, ec, ed int32
	var aU, aV, bO, bP, bQ, bR, P, bS, C, bT, v, bU, bV, bW, bX, ee int32
	var ef, eg, af, bY, eh, ei, ag, aW, bZ, b0, b1, b2, b3, aX, b4, Q int32
	var ej, ek, D, b5, b6, b7, b8, ah, aY, b9, ca, g, cb, cc, cd, ce int32
	var cf, ai, cg, ch, q, w, ci, el, x, s, em, cj, en, eo, ep, eq int32
	var er, aZ, ck, a0, cl, es, cm, a1, cn, et, eu, a2, co, a3, ev, cp int32
	var ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, aj, y, R, eH, eI int32
	var S, cq, cr, cs, eJ, eK, T, ct, cu, E, cv, cw, e, i, cx, ak int32
	var cy, cz, cA, cB, cC, cD, al, cE, cF, am, cG, cH, an, cI, cJ, cK int32
	var cL, cM, cN, cO, ao, cP, cQ, cR, cS, cT, cU, t, ap, cV, cW, aq int32
	var cX, cY, U, ar, eL, eM, eN, as, cZ, c0, at, c1, c2, c3, V int32
	var eO int64
	var eP, eQ, F, G float64
	_, _ = da, eN
	c4 = m.G0
	b = c4 - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	a4 = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c5
	eO = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eO
	if l3 == 0 {
		goto G
	}
	W = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if W < 0 {
		goto j
	}
	if W == 0 {
		goto G
	}
	a5 = l1 + l2<<2
	switch l2 {
	case 0:
		goto ad
	case 1:
		goto H
	case 2:
		goto ae
	default:
	}
af:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = X + 37470
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = X + 27185
	c8 = m.G10
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = m.Env.PyErr_Format(m, c9, X+122245, b)
	a = m.M
k:
	at = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if at == 0 {
		goto r
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < c1 {
		goto r
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = c2
	if c2 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
r:
	c3 = m.G1
	Fn6726(m, c3+37439, 294, c3+1482)
	a = m.M
	V = 0
l:
	m.G0 = b + 96
	return V
j:
	as = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if as == 0 {
		goto k
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cZ {
		goto k
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = c0
	if c0 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	goto k
i:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ar + 37470
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ar + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ar + 27185
	eL = m.G10
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = m.Env.PyErr_Format(m, eM, ar+122245, b+32)
	a = m.M
	goto j
ag:
	U = z + 2
	goto i
ah:
	U = z + 3
	goto i
m:
	d = *(*int32)(unsafe.Add(a, uint32(b)+68))
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aB
	bf = b + 76
	H = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	di = *(*int32)(unsafe.Add(a, uint32(H)+92))
	aC = di
ai:
	u = *(*int32)(unsafe.Add(a, uint32(aC)))
	if u == 0 {
		goto aj
	}
	dj = m.G5
	if u != dj {
		goto ak
	}
aj:
	bg = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	if bg != 0 {
		aC = bg
		goto ai
	}
	aD = 0
	aF = aD
	j = aD
	k = aD
al:
	I = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dl = m.G25
	if I != dl {
		goto am
	}
	bj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dm = m.G25
	if bj != dm {
		goto an
	}
	eP = *(*float64)(unsafe.Add(a, uint32(c)+8))
	eQ = *(*float64)(unsafe.Add(a, uint32(d)+8))
	if base.F64_le(eP, eQ) != 0 {
		goto a
	}
b:
	bG = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[49])))
	aS = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[50])))
	d3 = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, d2, aS, d3)
	a = m.M
	if N == 0 {
		goto ao
	}
	bH = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bH {
		f = N
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bH + 1
	f = N
I:
	h = m.Env.PyDict_New(m)
	a = m.M
	if h == 0 {
		goto e
	}
	bK = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[49])))
	aT = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[51])))
	d8 = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, d7, aT, d8)
	a = m.M
	if O == 0 {
		goto ap
	}
	bL = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bL {
		p = O
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bL + 1
	p = O
J:
	ec = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ed = m.G27
	if ec == ed {
		goto aq
	}
	P = p
	bS = bf
	C = 0
	bT = -2147483647
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	v = Fn6723(m, P, bS, bT)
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
	bW = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bW {
		goto K
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bX
	if bX != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
K:
	if v == 0 {
		goto e
	}
	ee = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[58])))
	eg = m.Env.PyDict_SetItem(m, h, ef, v)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(v)))
	if eg < 0 {
		goto as
	}
	if 1073741823 < af {
		goto L
	}
	bY = af + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bY
	if bY != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
L:
	eh = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ei = m.G27
	if eh == ei {
		goto at
	}
	b3 = -2147483646
	aX = 0
	b4 = bf
	Q = f
au:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aX
	ej = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ek
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	D = Fn6723(m, Q, b4, b3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = D
	Fn6709(m, aX)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b5 {
		goto M
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b6
	if b6 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	b7 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b7 {
		goto N
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = b8
	if b8 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
N:
	ah = 297
	if D == 0 {
		g = ah
		goto c
	}
	aY = 0
	Fn6759(m, D, aY, aY, aY)
	a = m.M
	b9 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b9 {
		g = ah
		goto c
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ca
	if ca != 0 {
		g = ah
		goto c
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	g = ah
c:
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cb
	q = g
n:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	ci = *(*int32)(unsafe.Add(a, uint32(H)+88))
	el = m.G10
	if ci == w {
		e = w
		i = q
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	s = *(*int32)(unsafe.Add(a, uint32(el)))
	if x == s {
		goto t
	}
	em = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(em)+84))
	if cj&67108864 == 0 {
		goto av
	}
	en = Fn6823(m, x, s)
	a = m.M
	a2 = en
O:
	if a2 == 0 {
		e = w
		i = q
		goto d
	}
t:
	co = m.G1
	Fn6726(m, co+37439, q, co+1482)
	a = m.M
	Fn6824(m, H, b+92, b+88, b+84)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ev = m.G26
	if a3 != ev {
		goto aw
	}
	cp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cp {
		y = c
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cp + 1
	y = c
P:
	R = 300
	eH = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[60])))
	S = m.Env.PyUnicode_Concat(m, eI, y)
	a = m.M
	if S != 0 {
		goto ax
	}
	e = y
	i = R
d:
	cx = *(*int32)(unsafe.Add(a, uint32(H)+92))
	ak = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = aF
	if ak == 0 {
		goto u
	}
	cy = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cy {
		goto u
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cz
	if cz != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
u:
	if j == 0 {
		goto v
	}
	cA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cA {
		goto v
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cB
	if cB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	if k == 0 {
		goto w
	}
	cC = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cC {
		goto w
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cD
	if cD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
w:
	al = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if al == 0 {
		goto x
	}
	cE = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cE {
		goto x
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cF
	if cF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
x:
	am = *(*int32)(unsafe.Add(a, uint32(b)+88))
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
	an = *(*int32)(unsafe.Add(a, uint32(b)+84))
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
	if e == 0 {
		goto A
	}
	cK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cK {
		goto A
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cL
	if cL != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	cM = m.G1
	Fn6726(m, cM+37439, i, cM+1482)
	a = m.M
	t = 0
o:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ap == 0 {
		goto B
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cV {
		goto B
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cW
	if cW != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
B:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aq == 0 {
		V = t
		goto l
	}
	cX = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cX {
		V = t
		goto l
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cY
	if cY != 0 {
		V = t
		goto l
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	V = t
	goto l
Q:
	ba = (2 - l2) & 3
	if ba == 0 {
		aA = l2
		goto ay
	}
	ay = l2
	az = b + 64 + l2<<2
	bb = ba
az:
	dd = *(*int32)(unsafe.Add(a, uint32(az)))
	if dd == 0 {
		U = ay
		goto i
	}
	bc = ay + 1
	bd = bb + -1
	if bd != 0 {
		ay = bc
		az = az + 4
		bb = bd
		goto az
	}
	aA = bc
ay:
	if uint32(l2+1) < 3 {
		goto m
	}
	z = aA
	A = b + 64 + aA<<2
aA:
	de = *(*int32)(unsafe.Add(a, uint32(A)))
	if de == 0 {
		U = z
		goto i
	}
	df = *(*int32)(unsafe.Add(a, uint32(A+4)))
	if df != 0 {
		goto aB
	}
	U = z + 1
	goto i
ad:
	db = m.G1
	dc = Fn6817(m, l3, a5, b+72, b+64, l2, W, db+37470)
	a = m.M
	if dc < 0 {
		goto j
	}
	goto Q
G:
	if l2 != 2 {
		goto af
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < a8 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = a8 + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < a9 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = a9 + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ax
	goto m
H:
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	a7 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < a7 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = a7 + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	c6 = m.G1
	c7 = Fn6817(m, l3, a5, b+72, b+64, l2, W, c6+37470)
	a = m.M
	if c7 < 0 {
		goto j
	}
	if 1 < uint32(l2) {
		goto m
	}
	goto Q
ae:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < a6 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = a6 + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = au
	goto H
aB:
	dg = *(*int32)(unsafe.Add(a, uint32(A+8)))
	if dg == 0 {
		goto ag
	}
	dh = *(*int32)(unsafe.Add(a, uint32(A+12)))
	if dh == 0 {
		goto ah
	}
	be = z + 4
	if be != 2 {
		z = be
		A = A + 16
		goto aA
	}
	goto m
ak:
	bh = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bh {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bh + 1
aG:
	aE = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bi {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bi + 1
aH:
	dk = m.Env.PyException_GetTraceback(m, u)
	a = m.M
	aF = u
	j = aE
	k = dk
	goto al
a:
	cN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cN {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cN + 1
aI:
	cO = *(*int32)(unsafe.Add(a, uint32(H)+92))
	ao = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = aF
	if ao == 0 {
		goto C
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cP {
		goto C
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cQ
	if cQ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
C:
	if j == 0 {
		goto D
	}
	cR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cR {
		goto D
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cS
	if cS != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
D:
	if k == 0 {
		t = c
		goto o
	}
	cT = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cT {
		t = c
		goto o
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cU
	if cU != 0 {
		t = c
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	t = c
	goto o
e:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	cd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cd {
		goto R
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ce
	if ce != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
R:
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cf
	ai = 297
	if h == cf {
		q = ai
		goto n
	}
	cg = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cg {
		q = ai
		goto n
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ch
	if ch != 0 {
		q = ai
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	q = ai
	goto n
as:
	if 1073741823 < af {
		goto e
	}
	cc = af + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cc
	if cc != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto e
g:
	if B != 0 {
		goto a
	}
	goto b
p:
	B = base.B2i32(ae < 1)
	goto g
E:
	if L == 0 {
		goto a
	}
	if J&2 != 0 {
		goto aJ
	}
	bF = L
aK:
	ae = bF
	goto p
aL:
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d1 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	L = d0 - d1
	goto E
S:
	B = base.B2i32(by < 1)
	goto g
f:
	if 0 <= r {
		B = r
		goto g
	}
	g = 296
	goto c
F:
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	r = aR
	goto f
h:
	o = m.Env.PyObject_RichCompare(m, c, d, int32(1))
	a = m.M
	if o != 0 {
		goto aM
	}
	g = 296
	goto c
am:
	du = m.G24
	if I != du {
		goto aN
	}
	if c == d {
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dv = m.G24
	if bn != dv {
		goto aO
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if J != aH {
		goto aP
	}
	K = int32(uint32(J) >> 3)
aQ:
	if K == 0 {
		goto a
	}
	if K == 1 {
		goto aL
	}
	bt = K<<2 + 8
	aJ = K
	aK = c + bt
	aL = d + bt
aR:
	dw = *(*int32)(unsafe.Add(a, uint32(aK)))
	dx = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = dw - dx
	if uint32(aJ) < 2 {
		L = aM
		goto E
	}
	bu = -4
	if aM == 0 {
		aJ = aJ + -1
		aK = aK + bu
		aL = aL + bu
		goto aR
	}
	L = aM
	goto E
an:
	dn = m.G24
	if bj != dn {
		goto h
	}
	F = *(*float64)(unsafe.Add(a, uint32(c)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(aG) {
		goto aS
	}
	do = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if base.F64_le(F, base.F64_convert_i32_s(do*(1-aG&3))) != 0 {
		goto a
	}
	goto b
aS:
	if uint64(base.I64_reinterpret_f64(F)<<1) < 18437736874454810624 {
		goto aT
	}
	if base.F64_le(F, float64(0)) != 0 {
		goto a
	}
	goto b
aT:
	bk = aG & 3
	if base.F64_ge(F, float64(0)) == 0 {
		goto aU
	}
	if 1 < uint32(bk) {
		goto b
	}
	if base.F64_lt(F, float64(1.073741824e+09)) != 0 {
		goto a
	}
aV:
	l = m.Env.PyObject_RichCompare(m, c, d, int32(1))
	a = m.M
	if l != 0 {
		goto aW
	}
	g = 296
	goto c
aU:
	if bk == 0 {
		goto a
	}
	if base.F64_gt(F, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto aV
aW:
	dp = m.G22
	if l == dp {
		goto T
	}
	dq = m.G21
	if l == dq {
		goto T
	}
	dr = m.G5
	if l != dr {
		goto aX
	}
T:
	ds = m.G22
	Y = base.B2i32(l == ds)
aY:
	bl = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bl {
		r = Y
		goto f
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bm
	if bm == 0 {
		aQ = l
		aR = Y
		goto F
	}
	r = Y
	goto f
aX:
	dt = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	Y = dt
	goto aY
aN:
	dF = m.G26
	if I != dF {
		goto aZ
	}
	if c == d {
		goto a
	}
	dG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dH = m.G26
	if dG != dH {
		goto h
	}
	by = m.Env.PyUnicode_Compare(m, c, d)
	a = m.M
	if by != -1 {
		goto S
	}
	dI = m.Env.PyErr_Occurred(m)
	a = m.M
	if dI == 0 {
		goto S
	}
	g = 296
	goto c
aO:
	dy = m.G25
	if bn != dy {
		goto h
	}
	G = *(*float64)(unsafe.Add(a, uint32(d)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(aN) {
		goto a0
	}
	dz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.F64_ge(G, base.F64_convert_i32_s(dz*(1-aN&3))) != 0 {
		goto a
	}
	goto b
aP:
	bo = 3
	aI = J & bo
	bp = aH & bo
	if !(uint32(aI) <= uint32(bp)) {
		ae = -1
		goto p
	}
	if !(uint32(bp) <= uint32(aI)) {
		ae = 1
		goto p
	}
	bq = 3
	br = int32(uint32(J) >> (uint(bq) % 32))
	bs = (br - int32(uint32(aH)>>(uint(bq)%32))) * (1 - aI)
	if bs != 0 {
		ae = bs
		goto p
	}
	K = br
	goto aQ
a0:
	if uint64(base.I64_reinterpret_f64(G)<<1) < 18437736874454810624 {
		goto a1
	}
	if base.F64_ge(G, float64(0)) != 0 {
		goto a
	}
	goto b
a1:
	bv = aN & 3
	if base.F64_ge(G, float64(0)) == 0 {
		goto a2
	}
	if 1 < uint32(bv) {
		goto a
	}
	if base.F64_lt(G, float64(1.073741824e+09)) != 0 {
		goto b
	}
a3:
	n = m.Env.PyObject_RichCompare(m, c, d, int32(1))
	a = m.M
	if n != 0 {
		goto a4
	}
	g = 296
	goto c
a2:
	if bv == 0 {
		goto b
	}
	if base.F64_gt(G, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto a3
a4:
	dA = m.G22
	if n == dA {
		goto U
	}
	dB = m.G21
	if n == dB {
		goto U
	}
	dC = m.G5
	if n != dC {
		goto a5
	}
U:
	dD = m.G22
	Z = base.B2i32(n == dD)
a6:
	bw = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bw {
		r = Z
		goto f
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bx
	if bx == 0 {
		aQ = n
		aR = Z
		goto F
	}
	r = Z
	goto f
a5:
	dE = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	Z = dE
	goto a6
aZ:
	dJ = m.G30
	if I != dJ {
		goto a7
	}
	if c == d {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dK = m.G30
	if bz != dK {
		goto a8
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aa < aO {
		goto a9
	}
	ab = aO
ba:
	if ab != 0 {
		goto bb
	}
	if aa == 0 {
		goto a
	}
	goto b
a7:
	dQ = m.G31
	if I != dQ {
		goto h
	}
	if c == d {
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dR = m.G31
	if bC != dR {
		goto bc
	}
	dS = Fn6869(m, c, d)
	a = m.M
	B = dS
	goto g
a8:
	dO = m.G31
	if bz != dO {
		goto h
	}
	dP = Fn6868(m, c, d)
	a = m.M
	B = dP
	goto g
bb:
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	aP = dL - dM
	if ab < 2 {
		ac = aP
		goto V
	}
	if aP != 0 {
		ac = aP
		goto V
	}
	bA = 16
	dN = m.Env.Memcmp(m, c+bA, d+bA, ab)
	a = m.M
	ac = dN
V:
	if ac != 0 {
		goto bd
	}
	bB = aa - aO
be:
	if 1 <= bB {
		goto b
	}
	goto a
a9:
	ab = aa
	goto ba
bd:
	bB = ac
	goto be
bc:
	dT = m.G30
	if bC != dT {
		goto h
	}
	dU = Fn6870(m, c, d)
	a = m.M
	B = dU
	goto g
aM:
	dV = m.G22
	if o == dV {
		goto W
	}
	dW = m.G21
	if o == dW {
		goto W
	}
	dX = m.G5
	if o != dX {
		goto bf
	}
W:
	dY = m.G22
	ad = base.B2i32(o == dY)
bg:
	bD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bD {
		r = ad
		goto f
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bE
	if bE != 0 {
		r = ad
		goto f
	}
	aQ = o
	aR = ad
	goto F
bf:
	dZ = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	ad = dZ
	goto bg
aJ:
	bF = 0 - L
	goto aK
ao:
	bI = m.Env.PyErr_Occurred(m)
	a = m.M
	if bI == 0 {
		goto X
	}
	d4 = m.G13
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = m.Env.PyErr_GivenExceptionMatches(m, bI, d5)
	a = m.M
	if d6 != 0 {
		goto bh
	}
	g = 297
	goto c
X:
	bJ = Fn6733(m, aS)
	a = m.M
	if bJ != 0 {
		f = bJ
		goto I
	}
	g = 297
	goto c
bh:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto X
ap:
	bM = m.Env.PyErr_Occurred(m)
	a = m.M
	if bM == 0 {
		goto bi
	}
	d9 = m.G13
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = m.Env.PyErr_GivenExceptionMatches(m, bM, ea)
	a = m.M
	if eb == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bi:
	bN = Fn6733(m, aT)
	a = m.M
	if bN == 0 {
		goto e
	}
	p = bN
	goto J
aq:
	aU = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bO {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bO + 1
bj:
	bP = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bP {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bP + 1
bk:
	bQ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bQ {
		goto Y
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bR
	if bR != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Y:
	P = aU
	bS = b + 72
	C = aV
	bT = 2
	goto ar
at:
	ag = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bZ {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bZ + 1
bl:
	b0 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < b0 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = b0 + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ag
	b1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b1 {
		goto Z
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b2
	if b2 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Z:
	b3 = 3
	aX = aW
	b4 = b + 72
	Q = ag
	goto au
av:
	eo = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+84))
	if -1 < ep {
		goto q
	}
	if -1 < cj {
		goto q
	}
	eq = *(*int32)(unsafe.Add(a, uint32(x)+84))
	if eq&1073741824 == 0 {
		goto q
	}
	er = int32(*(*uint8)(unsafe.Add(a, uint32(s)+87)))
	if er&64 == 0 {
		goto q
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(x)+172))
	if aZ == 0 {
		goto bn
	}
	ck = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	if ck < 1 {
		e = w
		i = q
		goto d
	}
	a0 = aZ + 16
	cl = ck
bo:
	es = *(*int32)(unsafe.Add(a, uint32(a0)))
	if es == s {
		goto t
	}
	cm = cl + -1
	if cm == 0 {
		e = w
		i = q
		goto d
	}
	a0 = a0 + 4
	cl = cm
	goto bo
q:
	eu = m.Env.PyErr_GivenExceptionMatches(m, x, s)
	a = m.M
	a2 = eu
	goto O
bn:
	a1 = x
bp:
	if a1 == 0 {
		goto bq
	}
	cn = *(*int32)(unsafe.Add(a, uint32(a1)+128))
	if cn != s {
		a1 = cn
		goto bp
	}
	goto t
bq:
	et = m.G15
	a2 = base.B2i32(s == et)
	goto O
aw:
	ew = m.G24
	if a3 != ew {
		goto br
	}
	ex = m.G24
	ey = *(*int32)(unsafe.Add(a, uint32(ex)+44))
	ez = m.T0[ey].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	aj = ez
aa:
	if aj == 0 {
		e = w
		i = 300
		goto d
	}
	y = aj
	goto P
br:
	eA = m.G25
	if a3 == eA {
		eB = m.G25
		eC = *(*int32)(unsafe.Add(a, uint32(eB)+44))
		eD = m.T0[eC].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		aj = eD
		goto aa
	}
	eE = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[55])))
	eG = m.Env.PyObject_Format(m, c, eF)
	a = m.M
	aj = eG
	goto aa
ax:
	cq = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cq {
		goto ab
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cr
	if cr != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ab:
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cs
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = S
	eJ = m.G10
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	T = Fn6723(m, eK, b+76, -2147483647)
	a = m.M
	ct = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ct {
		goto ac
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cu
	if cu != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ac:
	if T == 0 {
		e = cs
		i = R
		goto d
	}
	E = 0
	Fn6759(m, T, E, E, E)
	a = m.M
	cv = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cv {
		e = E
		i = R
		goto d
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cw
	if cw != 0 {
		e = E
		i = R
		goto d
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	e = E
	i = R
	goto d
}
func Fn8324(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dN = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dN
	eY = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[64])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 78379
	d5 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto ai
	}
	bU = z + 6388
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
	bW = z + 27185
an:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bW
	d6 = m.G10
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = m.Env.PyErr_Format(m, d7, z+122245, b)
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
	Fn8000(m, b7+78358, 2727, b7+3548)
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
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[67])))
	h = Fn7986(m, y, ea)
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
	Fn8000(m, dv+78358, az, dv+3548)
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
	d2 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[68])))
	bS = 1
	d4 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[69])))
	y = Fn7985(m, d3, b+64, bS, d4, bS)
	a = m.M
	if y != 0 {
		goto ao
	}
	bT = m.G1
	Fn8000(m, bT+78358, 2760, bT+3548)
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
	dP = Fn8137(m, l3, l1+l2<<2, b+64, b+96, l2, aG, dO+78379)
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
	aa = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[65])))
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
	ac = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[66])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ad + 78379
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ad + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ad + 122704
	dV = m.G10
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = m.Env.PyErr_Format(m, dW, ad+122245, b+32)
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
	al = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[65])))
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
	an = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[66])))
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
	bU = z + 6849
	goto aj
ak:
	bV = 1
	goto al
am:
	bW = z + 122704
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
	ec = m.G27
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
	q = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[70])))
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
	Fn8000(m, co+78358, 2762, co+3548)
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
	cq = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[71])))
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
	Fn8000(m, c7+78358, o, c7+3548)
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
	c9 = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[71])))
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
	ei = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[72])))
	a6 = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[73])))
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
	cw = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[74])))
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
	ek = m.G13
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = m.Env.PyErr_GivenExceptionMatches(m, cu, el)
	a = m.M
	if em == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bf:
	cv = Fn8003(m, a6)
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
	cH = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[71])))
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
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[75])))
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
	ey = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ey
	ay = 2770
	ez = m.G4
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	R = Fn7993(m, eA, b+68, -2147483647)
	a = m.M
	if R == cS {
		o = ay
		goto a
	}
	a8 = 0
	Fn8035(m, R, a8, a8, a8)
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
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[77])))
	if eC == 0 {
		goto U
	}
	eD = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[71])))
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
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[73])))
	n = Fn7987(m, eI)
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
	cX = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[74])))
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
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[78])))
	eP = m.G55
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	c6 = 0
	Fn8035(m, eQ, eO, c6, c6)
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
	u = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[79])))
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
	eX = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[80])))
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
func Fn9002(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	e7 = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[84])))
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
	dR = Fn8994(m, l3, l1+l2<<2, b+32, b+64, aY, ar, dQ+13178)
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
	eh = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[85])))
	aC = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[86])))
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
	en = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[85])))
	aD = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[87])))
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
	et = m.G27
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
	bS = Fn8876(m, K, bR, bQ)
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
	eu = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[85])))
	aG = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[88])))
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
	b4 = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[89])))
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
	Fn8890(m, dA+13163, H, dA+2197)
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
	Fn8890(m, bD+13163, 417, bD+2197)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = X + 13178
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = X + 27185
	ee = m.G10
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = m.Env.PyErr_Format(m, ef, X+122245, b)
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
	ej = m.G13
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = m.Env.PyErr_GivenExceptionMatches(m, bG, ek)
	a = m.M
	if el != 0 {
		goto aS
	}
	H = 497
	goto b
Q:
	bH = Fn8893(m, aC)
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
	ep = m.G13
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = m.Env.PyErr_GivenExceptionMatches(m, bK, eq)
	a = m.M
	if er == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aT:
	bL = Fn8893(m, aD)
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
	ew = m.G13
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = m.Env.PyErr_GivenExceptionMatches(m, b2, ex)
	a = m.M
	if ey == 0 {
		goto S
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aW:
	b3 = Fn8893(m, aG)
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
	eE = m.G27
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
	p = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[90])))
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
	eH = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[85])))
	aJ = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[88])))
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
	cu = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[91])))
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
	eT = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[85])))
	aM = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[92])))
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
	eZ = m.G27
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
	cX = Fn8876(m, Q, cV, cW)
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
	e0 = m.G25
	c6 = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < c6 {
		goto bd
	}
	e1 = m.G25
	*(*int32)(unsafe.Add(a, uint32(e1))) = c6 + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aj
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ai
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = f
	e2 = m.G25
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
	eJ = m.G13
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = m.Env.PyErr_GivenExceptionMatches(m, cs, eK)
	a = m.M
	if eL == 0 {
		goto Y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bf:
	ct = Fn8893(m, aJ)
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
	eR = m.G27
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
	cF = Fn8876(m, O, cD, cE)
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
	eV = m.G13
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	eX = m.Env.PyErr_GivenExceptionMatches(m, cP, eW)
	a = m.M
	if eX == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bk:
	cQ = Fn8893(m, aM)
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
		e5 = Fn8898(m, e, d)
		a = m.M
		x = e5
		goto ae
	}
bn:
	e6 = Fn8899(m, e, d)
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
func Fn9429(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dw = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dw
	fh = *(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[94])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = ac + 37937
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ac + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ac + 27185
	dz = m.G10
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = m.Env.PyErr_Format(m, dA, ac+122245, b)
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
	Fn9291(m, du+37908, 143, du+1402)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ay + 37937
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ay + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ay + 27185
	fe = m.G10
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = m.Env.PyErr_Format(m, ff, ay+122245, b+32)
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
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[95])))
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
	dO = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[96])))
	aI = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[97])))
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
	dU = m.G27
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
	i = Fn9290(m, P, bo, bp)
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
	Fn9291(m, di+37908, e, di+1402)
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
	dD = Fn9411(m, l3, a3, b+80, b+64, l2, ab, dC+37937)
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
	dy = Fn9411(m, l3, a3, b+80, b+64, l2, ab, dx+37937)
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
	dZ = m.G22
	if N == dZ {
		goto H
	}
	d0 = m.G21
	if N == d0 {
		goto H
	}
	d1 = m.G5
	if N != d1 {
		goto aE
	}
H:
	d2 = m.G22
	bF = base.B2i32(N == d2)
aF:
	if bF != 0 {
		aj = bC
		goto q
	}
	d3 = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[98])))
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
	Fn9291(m, by+37908, 148, by+1402)
	a = m.M
	u = 0
	goto h
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = be
	dM = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[95])))
	bf = Fn9290(m, dN, b+84, -2147483647)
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
	dQ = m.G13
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = m.Env.PyErr_GivenExceptionMatches(m, bi, dR)
	a = m.M
	if dS == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aJ:
	bj = Fn9294(m, aI)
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
	dV = m.G22
	if i == dV {
		goto J
	}
	dW = m.G21
	if i == dW {
		goto J
	}
	dX = m.G5
	if i != dX {
		goto aM
	}
J:
	dY = m.G22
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
	e8 = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e9
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	fa = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cL = *(*int32)(unsafe.Add(a, uint32(q)+16))
	T = Fn9430(m, b+80, 3, fa+76, cL<<25>>31+int32(uint32(cL)>>2)&7)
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
	ad = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[101])))
	d7 = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[102])))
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
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[103])))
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
	bQ = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[98])))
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
	bS = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[98])))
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
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aM
	g = Fn9290(m, ek, b+84, -2147483647)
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
	el = m.G26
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
	ey = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ez
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	eA = *(*int32)(unsafe.Add(a, uint32(k)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	s = Fn9430(m, b+80, 3, eA+22, b0<<25>>31+int32(uint32(b0)>>2)&7)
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
	em = m.G24
	if aN != em {
		goto a1
	}
	en = m.G24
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
	eq = m.G25
	if aN == eq {
		er = m.G25
		es = *(*int32)(unsafe.Add(a, uint32(er)+44))
		et = m.T0[es].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		ae = et
		goto R
	}
	eu = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[107])))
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
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[108])))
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
	c = Fn9431(m, h, K, b9)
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
	eE = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[96])))
	aP = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[109])))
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
	eG = m.G13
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
	ci = Fn9294(m, aP)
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
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[110])))
	l = Fn9284(m, eK)
	a = m.M
	if l != 0 {
		goto ba
	}
	d = c
	e = 156
	goto a
a9:
	cn = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[96])))
	aR = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[109])))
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
	cr = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[111])))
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
	e7 = m.G27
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
	ai = Fn9290(m, S, cy, cz)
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
	eL = m.G26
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
	eM = m.G24
	if aQ != eM {
		goto bi
	}
	eN = m.G24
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
	eQ = m.G25
	if aQ == eQ {
		eR = m.G25
		eS = *(*int32)(unsafe.Add(a, uint32(eR)+44))
		eT = m.T0[eS].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		ag = eT
		goto ad
	}
	eU = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[107])))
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
	eZ = m.G13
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
	cq = Fn9294(m, aR)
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
	fc = m.G27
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
	V = Fn9290(m, U, cS, cT)
	a = m.M
	Fn9267(m, aW)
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
	Fn9326(m, V, cZ, cZ)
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
func Fn9475(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dH = *(*int64)(unsafe.Add(a, uint32(cs)+uint32(_consts[112])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = W + 17430
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = W + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = W + 122704
	cA = m.G10
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = m.Env.PyErr_Format(m, cB, W+122245, b+32)
	a = m.M
b:
	aS = m.G1
	Fn9291(m, aS+17401, 355, aS+1402)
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
	Fn9291(m, cm+17401, S, cm+1402)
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
	cD = m.G13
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
	cy = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[96])))
	an = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[113])))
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
	cu = Fn9411(m, l3, l1+l2<<2, b+88, b+96, l2, al, ct+17430)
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U + 17430
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = U + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = U + 122704
	cv = m.G10
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = m.Env.PyErr_Format(m, cw, U+122245, b+64)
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
	ao = Fn9294(m, an)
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
	aU = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[114])))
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
	cK = m.G28
	if aW == cK {
		goto ah
	}
	cL = m.G29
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
	cO = m.G28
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
	b8 = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[115])))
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
	cW = m.Env.Py_EnterRecursiveCall(m, cV+12537)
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
	cR = m.G18
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = Fn9315(m, a6, cS)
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
	cZ = m.G16
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	m.Env.PyErr_SetString(m, c0, cY+50997)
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
		*(*int32)(unsafe.Add(a, uint32(b))) = bm + 19817
		c2 = m.G4
		c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
		c4 = m.Env.PyErr_Format(m, c3, bm+122409, b)
		a = m.M
		c5 = m.G5
		f = p
		g = c5
		h = bl
		i = 359
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c6 = m.G9
	c7 = m.G1
	if bn == c6 {
		goto ax
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[116])))
	c8 = m.G33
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
	dd = Fn9443(m, E, bx, b+100, b+108, b+104, bw)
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
	de = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[96])))
	aa = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[117])))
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
	dn = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[96])))
	ab = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[118])))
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
	da = m.G29
	if bt == da {
		aA = ax
		aB = r
		goto w
	}
	db = m.G28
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
	dz = m.Env.PyErr_Format(m, dy, dw+70190, b+16)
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
	dg = m.G13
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
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[119])))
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
	dp = m.G13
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
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[119])))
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
func Fn10419(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	d0 = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d0
	ft = *(*int64)(unsafe.Add(a, uint32(bx)+uint32(_consts[121])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aj + 24712
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aj + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aj + 27185
	d3 = m.G10
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = m.Env.PyErr_Format(m, d4, aj+122245, b)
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
	Fn10279(m, dY+24669, 213, dY+1946)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aS + 24712
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aS + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aS + 27185
	fq = m.G10
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	fs = m.Env.PyErr_Format(m, fr, aS+122245, b+32)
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
	bI = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[122])))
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
	Fn10279(m, dH+24669, aD, dH+1946)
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
	d7 = Fn10384(m, l3, by, b+64, a0, b+56, l2, ai, d6+24712, a0)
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
	d2 = Fn10384(m, l3, by, b+64, aX, b+56, l2, ai, d1+24712, aX)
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
	ej = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[123])))
	a5 = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[124])))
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
	bS = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[125])))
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
	el = m.G13
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = m.Env.PyErr_GivenExceptionMatches(m, bQ, em)
	a = m.M
	if en == 0 {
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aI:
	bR = Fn10282(m, a5)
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
	ew = m.G28
	if b5 == ew {
		goto aO
	}
	ex = m.G29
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
	eA = m.G28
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
	eF = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[123])))
	be = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[126])))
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
	eL = m.G27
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
	o = Fn10267(m, X, cv, cu)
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
	eN = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[127])))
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
	eP = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[128])))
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
	eC = m.G18
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = Fn10303(m, cg, eD)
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
	eH = m.G13
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = m.Env.PyErr_GivenExceptionMatches(m, co, eI)
	a = m.M
	if eJ == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a3:
	cp = Fn10282(m, be)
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
	eQ = m.G22
	if p == eQ {
		goto ab
	}
	eR = m.G21
	if p == eR {
		goto ab
	}
	eS = m.G5
	if p != eS {
		goto a6
	}
ab:
	eT = m.G22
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
	eU = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[123])))
	bi = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[129])))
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
	cV = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[130])))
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
	eW = m.G13
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = m.Env.PyErr_GivenExceptionMatches(m, cT, eX)
	a = m.M
	if eY == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bc:
	cU = Fn10282(m, bi)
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
	e4 = m.G27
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
	G = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[131])))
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
	an = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[132])))
	if an == 0 {
		goto bg
	}
	e7 = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[133])))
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
	aq = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bn = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	fk = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[135])))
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
	de = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[132])))
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(dd)+uint32(_consts[133]))))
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
	fb = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[134])))
	if fb != 0 {
		goto D
	}
	fc = Fn10420(m)
	a = m.M
	if fc < 0 {
		goto C
	}
	fd = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[132])))
	if fe == 0 {
		goto D
	}
	ff = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[133])))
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
func Fn10951(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	fq = *(*int64)(unsafe.Add(a, uint32(dm)+uint32(_consts[136])))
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
	*(*int32)(unsafe.Add(a, uint32(c))) = ae + 61056
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ae + 4357
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ae + 122704
	dv = m.G10
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = m.Env.PyErr_Format(m, dw, ae+122245, c)
	a = m.M
c:
	dk = m.G1
	Fn10771(m, dk+61026, 557, dk+2309)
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
	Fn10771(m, df+61026, f, df+2309)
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
	aR = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[137])))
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
	do = Fn10889(m, l3, l1+l2<<2, c+64, as, c+52, l2, aq, dn+61056, as)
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
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ac + 61056
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ac + 4357
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ac + 122704
	dp = m.G10
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = m.Env.PyErr_Format(m, dq, ac+122245, c+32)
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
	aX = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[139])))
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
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[138])))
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
	dE = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[140])))
	at = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[141])))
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
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[143])))
	r = Fn10757(m, dK)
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
	dG = m.G13
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = m.Env.PyErr_GivenExceptionMatches(m, a1, dH)
	a = m.M
	if dI == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ap:
	a2 = Fn10774(m, at)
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
	a7 = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[144])))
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
	bc = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[145])))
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
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[146])))
	dV = *(*int32)(unsafe.Add(a, uint32(af)+4))
	dW = m.G26
	if dV == dW {
		t = af
		goto A
	}
	bh = Fn10936(m, af, dU)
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
	dX = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = dY
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = t
	dZ = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(t)+16))
	O = Fn10952(m, c+64, 3, dZ+63, bl<<25>>31+int32(uint32(bl)>>2)&7)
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
	d1 = m.G27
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
	Q = Fn10758(m, P, bs, bt, 0)
	a = m.M
	Fn10740(m, aw)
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
	Fn10806(m, Q, ay, ay, ay)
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
	bJ = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[139])))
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
	d9 = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[140])))
	aA = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[141])))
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
	bU = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[149])))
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
	ci = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[139])))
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
	eb = m.G13
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = m.Env.PyErr_GivenExceptionMatches(m, bO, ec)
	a = m.M
	if ed == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aJ:
	bP = Fn10774(m, aA)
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
	bW = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[139])))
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
	b2 = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[139])))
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
	b4 = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[150])))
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
	ca = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[139])))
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
	cc = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[151])))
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
	eG = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[140])))
	aB = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[141])))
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
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[143])))
	x = Fn10757(m, eM)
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
	eI = m.G13
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = m.Env.PyErr_GivenExceptionMatches(m, cm, eJ)
	a = m.M
	if eK == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a2:
	cn = Fn10774(m, aB)
	a = m.M
	if cn == 0 {
		goto J
	}
	H = cn
	goto N
a0:
	fd = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[142])))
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
	cs = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[144])))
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
	cw = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[145])))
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
	eV = m.G26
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
	e8 = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = e9
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = j
	fa = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(j)+16))
	T = Fn10952(m, c+64, 3, fa+37, cD<<25>>31+int32(uint32(cD)>>2)&7)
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
	eW = m.G24
	if aD != eW {
		goto bf
	}
	eX = m.G24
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
	e0 = m.G25
	if aD == e0 {
		e1 = m.G25
		e2 = *(*int32)(unsafe.Add(a, uint32(e1)+44))
		e3 = m.T0[e2].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		ag = e3
		goto S
	}
	e4 = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[146])))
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
	fc = m.G27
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
	V = Fn10758(m, U, cK, cL, 0)
	a = m.M
	Fn10740(m, aH)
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
	Fn10806(m, V, aI, aI, aI)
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
	fh = m.G21
	if I != fh {
		goto Y
	}
	fi = m.G5
	if d != fi {
		goto Y
	}
	fj = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[154])))
	fk = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(fk)+76))
	if cZ == 0 {
		goto bk
	}
	fl = m.G22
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
	fn = m.G22
	fo = m.Env.PyObject_SetAttr(m, b, cY, fn)
	a = m.M
	c0 = fo
	goto bl
}
