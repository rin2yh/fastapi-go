//go:build !arm64 && !amd64

package p90

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p89"
	"unsafe"
)

func Fn873(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cV, b, x, cW, W, X, av, Y, aw, Z, ax, aa, ay, ab, az, ac int32
	var aA, cX, cY, aB, cZ, aC, c0, aD, ad, aE, c1, aF, c2, aG, ae, aH int32
	var c3, aI, c4, aJ, af, aK, c5, aL, c6, aM, ag, c7, c8, aN, c9, da int32
	var db, y, dc, dd, de, z, aO, aP, e, q, ah, aQ, aR, A, aS, aT int32
	var aU, B, aV, aW, aX, aY, C, aZ, a0, a1, a2, a3, D, a4, ai, aj int32
	var ak, al, a5, am, a6, df, a7, dg, a8, an, dh, a9, di, ba, ao, dj int32
	var bb, dk, bc, ap, dl, bd, dm, be, aq, dn, bf, do, dp, i, j, g int32
	var r, dq, c, dr, ds, bg, n, dt, bh, bi, bj, du, dv, dw, E, bk int32
	var bl, F, bm, bn, G, bo, bp, H, bq, br, I, bs, bt, bu, bv, dx int32
	var dy, bw, dz, dA, s, bx, by, bz, bA, dB, dC, dD, bB, bC, dE, dF int32
	var bD, dG, dH, t, bE, bF, bG, bH, k, dI, bI, dJ, bJ, dK, dL, bK int32
	var bL, bM, dM, bN, dN, bO, dO, dP, bP, bQ, bR, bS, dQ, bT, dR, dS int32
	var bU, dT, bV, dU, bW, dV, dW, bX, bY, dX, ar, dY, u, bZ, b0, dZ int32
	var d0, d1, b1, f, d2, b2, d3, b3, d4, d5, h, J, b4, d6, d7, as int32
	var at, b5, b6, b7, b8, b9, o, v, ca, cb, l, cc, cd, ce, cf, d8 int32
	var cg, d9, ch, ea, eb, ci, cj, ck, ec, cl, ed, cm, ee, ef, eg, eh int32
	var cn, ei, co, ej, cp, ek, el, em, en, cq, eo, ep, eq, er, cr, cs int32
	var ct, cu, cv, es, et, K, cw, cx, cy, cz, eu, cA, ev, cB, ew, ex int32
	var cC, cD, cE, cF, L, N, cG, cH, O, P, d, cI, p, Q, cJ, cK int32
	var R, cL, cM, S, cN, cO, T, cP, cQ, U, cR, cS, V, cT, cU, w int32
	var au, ey, ez, eA int64
	_, _, _ = de, dt, dw
	cV = m.G0
	b = cV - 128
	m.G0 = b
	au = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = au
	x = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cW
	ey = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eA
	if l3 == 0 {
		goto t
	}
	W = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if W < 0 {
		goto g
	}
	if W == 0 {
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
		goto y
	case 5:
		goto z
	case 6:
		goto R
	default:
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 93776
	dt = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto T
	}
	bh = n + 6718
U:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bh
	if l2 < 1 {
		goto V
	}
	bi = 6
W:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bi
	if l2 < 1 {
		goto X
	}
	bj = n + 27538
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bj
	du = m.G15
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = m.Env.PyErr_Format(m, dv, n+124398, b)
	a = m.M
b:
	E = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if E == 0 {
		goto h
	}
	bk = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bk {
		goto h
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bl
	if bl != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
h:
	F = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if F == 0 {
		goto i
	}
	bm = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bm {
		goto i
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bn
	if bn != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
i:
	G = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if G == 0 {
		goto j
	}
	bo = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bo {
		goto j
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bp
	if bp != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
j:
	H = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if H == 0 {
		goto k
	}
	bq = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bq {
		goto k
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = br
	if br != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
k:
	I = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if I == 0 {
		goto l
	}
	bs = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bs {
		goto l
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bt
	if bt != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
l:
	bu = m.G1
	Fn761(m, bu+88336, 140, bu+3916)
	a = m.M
	w = 0
c:
	m.G0 = b + 128
	return w
m:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if Q == 0 {
		goto n
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cJ {
		goto n
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cK
	if cK != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
n:
	R = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if R == 0 {
		goto o
	}
	cL = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cL {
		goto o
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cM
	if cM != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
o:
	S = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if S == 0 {
		goto p
	}
	cN = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cN {
		goto p
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cO
	if cO != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
p:
	T = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if T == 0 {
		goto q
	}
	cP = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cP {
		goto q
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cQ
	if cQ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
q:
	U = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if U == 0 {
		goto r
	}
	cR = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cR {
		goto r
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cS
	if cS != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
r:
	V = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if V == 0 {
		w = p
		goto c
	}
	cT = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cT {
		w = p
		goto c
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cU
	if cU != 0 {
		w = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	w = p
	goto c
a:
	cI = m.G1
	Fn761(m, cI+88336, d, cI+3916)
	a = m.M
	p = 0
	goto m
d:
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	d = O
	goto a
A:
	dB = m.G5
	if i == dB {
		goto B
	}
	dC = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[6])))
	bB = Fn874(m, i, dD)
	a = m.M
	if 0 <= bB {
		goto Z
	}
	d = 150
	goto a
aa:
	if bg == 0 {
		goto A
	}
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bv
	dx = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dy
	bw = 149
	dz = m.G9
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	s = Fn754(m, dA, b+68, -2147483647)
	a = m.M
	if s == bv {
		d = bw
		goto a
	}
	bx = 0
	Fn796(m, s, bx, bx)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < by {
		d = bw
		goto a
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bz
	bA = 149
	if bz == 0 {
		O = bA
		P = s
		goto d
	}
	d = bA
	goto a
e:
	dq = m.G5
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if j == dq {
		goto A
	}
	dr = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[6])))
	bg = Fn874(m, j, ds)
	a = m.M
	if 0 <= bg {
		goto aa
	}
	d = 148
	goto a
t:
	e = 0
	q = 1
	switch l2 + -1 {
	case 0:
		ai = e
		aj = e
		ak = e
		al = e
		a5 = q
		goto C
	case 1:
		a0 = e
		a1 = q
		a2 = e
		a3 = e
		goto D
	case 2:
		aW = e
		aX = q
		aY = e
		goto E
	case 3:
		aT = e
		aU = q
		goto F
	case 4:
		aR = q
		goto G
	case 5:
		goto ab
	default:
		goto S
	}
g:
	z = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if z == 0 {
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aO {
		goto b
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aP
	if aP != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto b
u:
	cX = m.G1
	cY = Fn848(m, l3, l1+l2<<2, b+64, b+96, l2, W, cX+93776)
	a = m.M
	if cY < 0 {
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aB != 0 {
		ad = aB
		goto ac
	}
	cZ = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < aC {
		goto ad
	}
	c0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c0))) = aC + 1
ad:
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aD
	ad = aD
ac:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aE != 0 {
		ae = aE
		goto ae
	}
	c1 = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < aF {
		goto af
	}
	c2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c2))) = aF + 1
af:
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aG
	ae = aG
ae:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aH != 0 {
		af = aH
		goto ag
	}
	c3 = m.G18
	aI = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < aI {
		goto ah
	}
	c4 = m.G18
	*(*int32)(unsafe.Add(a, uint32(c4))) = aI + 1
ah:
	aJ = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aJ
	af = aJ
ag:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aK != 0 {
		ag = aK
		goto ai
	}
	c5 = m.G5
	aL = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < aL {
		goto aj
	}
	c6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c6))) = aL + 1
aj:
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aM
	ag = aM
ai:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if c7 != 0 {
		goto ak
	}
	c8 = m.G17
	aN = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < aN {
		goto al
	}
	c9 = m.G17
	*(*int32)(unsafe.Add(a, uint32(c9))) = aN + 1
al:
	da = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = da
ak:
	if l2 != 0 {
		i = ag
		j = ad
		g = ae
		r = af
		goto e
	}
	db = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if db != 0 {
		i = ag
		j = ad
		g = ae
		r = af
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 93776
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 124857
	dc = m.G15
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = m.Env.PyErr_Format(m, dd, y+124398, b+32)
	a = m.M
	goto g
v:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aA {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aA + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ac
	goto u
w:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < az {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = az + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ab
	goto v
x:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ay {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ay + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aa
	goto w
y:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ax {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ax + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Z
	goto x
z:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aw {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aw + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Y
	goto y
R:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	av = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < av {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = av + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = X
	goto z
C:
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	a6 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < a6 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = a6 + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = am
	if aj != 0 {
		an = aj
		goto at
	}
	df = m.G5
	a7 = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < a7 {
		goto au
	}
	dg = m.G5
	*(*int32)(unsafe.Add(a, uint32(dg))) = a7 + 1
au:
	a8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a8
	an = a8
at:
	if ak != 0 {
		ao = ak
		goto av
	}
	dh = m.G5
	a9 = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < a9 {
		goto aw
	}
	di = m.G5
	*(*int32)(unsafe.Add(a, uint32(di))) = a9 + 1
aw:
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ba
	ao = ba
av:
	if al != 0 {
		ap = al
		goto ax
	}
	dj = m.G18
	bb = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < bb {
		goto ay
	}
	dk = m.G18
	*(*int32)(unsafe.Add(a, uint32(dk))) = bb + 1
ay:
	bc = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bc
	ap = bc
ax:
	if ai != 0 {
		aq = ai
		goto az
	}
	dl = m.G5
	bd = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < bd {
		goto aA
	}
	dm = m.G5
	*(*int32)(unsafe.Add(a, uint32(dm))) = bd + 1
aA:
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = be
	aq = be
az:
	if a5 == 0 {
		i = aq
		j = an
		g = ao
		r = ap
		goto e
	}
	dn = m.G17
	bf = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < bf {
		goto aB
	}
	do = m.G17
	*(*int32)(unsafe.Add(a, uint32(do))) = bf + 1
aB:
	dp = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dp
	i = aq
	j = an
	g = ao
	r = ap
	goto e
D:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a4 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = a4 + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	ai = a0
	aj = D
	ak = a3
	al = a2
	a5 = a1
	goto C
E:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aZ {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aZ + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	a0 = aW
	a1 = aX
	a2 = aY
	a3 = C
	goto D
F:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aV {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aV + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
	aW = aT
	aX = aU
	aY = B
	goto E
G:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aS {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aS + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = A
	aT = A
	aU = aR
	goto F
ab:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aQ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aQ {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aQ + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ah
	aR = 0
	goto G
T:
	bh = n + 7192
	goto U
V:
	bi = 1
	goto W
X:
	bj = n + 124857
	goto Y
B:
	k = m.Env.PyDict_New(m)
	a = m.M
	if k != 0 {
		goto aH
	}
	d = 152
	goto a
Z:
	if bB == 0 {
		goto B
	}
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bC
	dE = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dF
	bD = 151
	dG = m.G9
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	t = Fn754(m, dH, b+68, -2147483647)
	a = m.M
	if t == bC {
		d = bD
		goto a
	}
	bE = 0
	Fn796(m, t, bE, bE)
	a = m.M
	bF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bF {
		d = bD
		goto a
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bG
	bH = 151
	if bG == 0 {
		O = bH
		P = t
		goto d
	}
	d = bH
	goto a
aH:
	dI = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[4])))
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(dJ)+76))
	if bJ == 0 {
		goto aI
	}
	dK = m.T0[bJ].(func(*base.Module, int32, int32, int32) int32)(m, c, bI, k)
	a = m.M
	bK = dK
aJ:
	if 0 <= bK {
		goto aK
	}
	L = 152
	N = k
aL:
	cG = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cG {
		d = L
		goto a
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cH
	if cH != 0 {
		d = L
		goto a
	}
	O = L
	P = N
	goto d
aI:
	dL = m.Env.PyObject_SetAttr(m, c, bI, k)
	a = m.M
	bK = dL
	goto aJ
aK:
	bL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bL {
		goto H
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bM
	if bM != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
H:
	dM = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[5])))
	dN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(dN)+76))
	if bO == 0 {
		goto aM
	}
	dO = m.T0[bO].(func(*base.Module, int32, int32, int32) int32)(m, c, bN, j)
	a = m.M
	bP = dO
aN:
	if 0 <= bP {
		goto aO
	}
	d = 153
	goto a
aM:
	dP = m.Env.PyObject_SetAttr(m, c, bN, j)
	a = m.M
	bP = dP
	goto aN
aO:
	bQ = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[6])))
	bS = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[7])))
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(dQ)+76))
	if bT == 0 {
		goto aP
	}
	dR = m.T0[bT].(func(*base.Module, int32, int32, int32) int32)(m, c, bS, bR)
	a = m.M
	bU = dR
aQ:
	if 0 <= bU {
		goto aR
	}
	d = 154
	goto a
aP:
	dS = m.Env.PyObject_SetAttr(m, c, bS, bR)
	a = m.M
	bU = dS
	goto aQ
aR:
	dT = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[8])))
	dU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(dU)+76))
	if bW == 0 {
		goto aS
	}
	dV = m.T0[bW].(func(*base.Module, int32, int32, int32) int32)(m, c, bV, i)
	a = m.M
	bX = dV
aT:
	if 0 <= bX {
		goto aU
	}
	d = 155
	goto a
aS:
	dW = m.Env.PyObject_SetAttr(m, c, bV, i)
	a = m.M
	bX = dW
	goto aT
aU:
	bY = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[9])))
	ar = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[10])))
	dY = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, dX, ar, dY)
	a = m.M
	if u == 0 {
		goto aV
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bZ {
		f = u
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bZ + 1
	f = u
I:
	d2 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[11])))
	d3 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(d3)+72))
	if b3 == 0 {
		goto aW
	}
	d4 = m.T0[b3].(func(*base.Module, int32, int32) int32)(m, f, b2)
	a = m.M
	h = d4
aX:
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if h == 0 {
		goto aY
	}
	if 1073741823 < J {
		goto J
	}
	b4 = J + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b4
	if b4 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
J:
	d6 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d7 = m.G12
	if d6 == d7 {
		goto aZ
	}
	b9 = b + 68
	o = 0
	v = h
	ca = -2147483648
a0:
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	l = Fn754(m, v, b9, ca)
	a = m.M
	if o == cb {
		goto s
	}
	cc = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cc {
		goto s
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cd
	if cd != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
s:
	ce = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ce {
		goto K
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cf
	if cf != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
K:
	if l != 0 {
		goto a1
	}
	d = 156
	goto a
aV:
	b0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b0 == 0 {
		goto L
	}
	dZ = m.G22
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = m.Env.PyErr_GivenExceptionMatches(m, b0, d0)
	a = m.M
	if d1 != 0 {
		goto a2
	}
	d = 156
	goto a
L:
	b1 = Fn764(m, ar)
	a = m.M
	if b1 != 0 {
		f = b1
		goto I
	}
	d = 156
	goto a
a2:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto L
aW:
	d5 = m.Env.PyObject_GetAttr(m, f, b2)
	a = m.M
	h = d5
	goto aX
M:
	if cu == 0 {
		goto f
	}
	cv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cv {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cv + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	es = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	K = m.Env.PyObject_VectorcallMethod(m, et, b+64, int32(-2147483646), int32(0))
	a = m.M
	cw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cw {
		goto N
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cx
	if cx != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
N:
	if K != 0 {
		goto a4
	}
	d = 163
	goto a
aY:
	if J <= 1073741823 {
		goto a5
	}
	d = 156
	goto a
aZ:
	as = *(*int32)(unsafe.Add(a, uint32(h)+8))
	at = *(*int32)(unsafe.Add(a, uint32(h)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < b5 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = b5 + 1
a6:
	b6 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < b6 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = b6 + 1
a7:
	b7 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b7 {
		goto O
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b8
	if b8 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
O:
	b9 = b + 64
	o = at
	v = as
	ca = 1
	goto a0
a1:
	d8 = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[12])))
	d9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(d9)+76))
	if ch == 0 {
		goto a8
	}
	ea = m.T0[ch].(func(*base.Module, int32, int32, int32) int32)(m, c, cg, l)
	a = m.M
	ci = ea
a9:
	if 0 <= ci {
		goto ba
	}
	L = 156
	N = l
	goto aL
a8:
	eb = m.Env.PyObject_SetAttr(m, c, cg, l)
	a = m.M
	ci = eb
	goto a9
ba:
	cj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cj {
		goto P
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ck
	if ck != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
P:
	ec = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[13])))
	ed = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(ed)+76))
	if cm == 0 {
		goto bb
	}
	ee = m.G17
	ef = m.T0[cm].(func(*base.Module, int32, int32, int32) int32)(m, c, cl, ee)
	a = m.M
	cn = ef
bc:
	if 0 <= cn {
		goto bd
	}
	d = 159
	goto a
bb:
	eg = m.G17
	eh = m.Env.PyObject_SetAttr(m, c, cl, eg)
	a = m.M
	cn = eh
	goto bc
bd:
	ei = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[14])))
	ej = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(ej)+76))
	if cp == 0 {
		goto be
	}
	ek = m.G17
	el = m.T0[cp].(func(*base.Module, int32, int32, int32) int32)(m, c, co, ek)
	a = m.M
	cq = el
bf:
	if 0 <= cq {
		goto bg
	}
	d = 161
	goto a
be:
	em = m.G17
	en = m.Env.PyObject_SetAttr(m, c, co, em)
	a = m.M
	cq = en
	goto bf
bg:
	eo = m.G18
	if g == eo {
		goto Q
	}
	ep = m.G17
	if g == ep {
		goto Q
	}
	eq = m.G5
	if g != eq {
		goto bh
	}
Q:
	er = m.G18
	cu = base.B2i32(g == er)
	goto M
bh:
	cr = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= cr {
		cu = cr
		goto M
	}
	d = 162
	goto a
a5:
	cs = J + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cs
	ct = 156
	if cs != 0 {
		d = ct
		goto a
	}
	O = ct
	P = f
	goto d
f:
	eu = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[14])))
	ev = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(ev)+76))
	if cB == 0 {
		goto bi
	}
	ew = m.T0[cB].(func(*base.Module, int32, int32, int32) int32)(m, c, cA, r)
	a = m.M
	cC = ew
bj:
	if 0 <= cC {
		goto bk
	}
	d = 164
	goto a
a4:
	cy = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cy {
		goto f
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cz
	if cz != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto f
bi:
	ex = m.Env.PyObject_SetAttr(m, c, cA, r)
	a = m.M
	cC = ex
	goto bj
bk:
	cD = m.G5
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < cE {
		p = cD
		goto m
	}
	cF = m.G5
	*(*int32)(unsafe.Add(a, uint32(cF))) = cE + 1
	p = cF
	goto m
}
func Fn3653(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cG, b, aC, cH, P, aD, af, aE, ag, aF, ah, cI, cJ, ai, aG, aj int32
	var aH, Q, cK, cL, cM, ak, cN, cO, aI, al, am, aJ, cP, aK, aL, an int32
	var v, w, cQ, cR, cS, cT, aM, d, g, aN, cU, aO, cV, aP, cW, cX int32
	var h, cY, cZ, c0, c1, aQ, aR, aS, c2, aT, c3, aU, c4, c5, n, A int32
	var aV, aW, aX, aY, c6, aZ, c7, a0, c8, c9, j, da, db, dc, dd, a1 int32
	var a2, a3, a4, de, a5, df, a6, dg, dh, o, a7, a8, a9, di, ba, dj int32
	var dk, dl, dm, B, ao, bb, bc, dn, bd, do, dp, dq, dr, ds, be, dt int32
	var bf, du, C, bg, dv, bh, dw, bi, R, dx, dy, dz, bj, bk, x, dA int32
	var dB, y, bl, bm, ap, dC, dD, D, bn, bo, S, bp, bq, br, bs, dE int32
	var bt, dF, bu, dG, dH, i, bv, bw, bx, dI, dJ, c, by, bz, bA, bB int32
	var dK, dL, dM, dN, bC, bD, dO, T, dP, dQ, dR, bE, z, dS, bF, bG int32
	var dT, bH, aq, bI, bJ, dU, dV, dW, dX, E, ar, bK, bL, dY, bM, bN int32
	var bO, F, as, bP, bQ, U, dZ, bR, bS, bT, d0, d1, d2, at, d3, d4 int32
	var bU, bV, d5, G, au, bW, bX, k, bY, d6, bZ, d7, b0, d8, d9, l int32
	var V, ea, b1, eb, b2, ec, ed, p, ee, ef, b3, b4, b5, b6, b7, b8 int32
	var b9, ca, cb, q, r, s, cc, cd, av, eg, eh, H, aw, ce, cf, ax int32
	var ei, ej, I, cg, ch, ay, ci, cj, ck, az, aA, cl, J, cm, cn, co int32
	var cp, W, X, Y, e, f, Z, cq, cr, cs, aB, K, L, ct, cu, t int32
	var u, cv, cw, aa, cx, cy, ab, cz, cA, N, ac, ek, el, em, ad, cB int32
	var cC, ae, cD, cE, cF, O int32
	var en int64
	_, _ = cM, em
	cG = m.G0
	b = cG - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aC = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cH
	en = *(*int64)(unsafe.Add(a, uint32(aC)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = en
	if l3 == 0 {
		goto w
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if P < 0 {
		goto f
	}
	if P == 0 {
		goto w
	}
	aD = l1 + l2<<2
	switch l2 {
	case 0:
		goto U
	case 1:
		goto x
	case 2:
		goto V
	default:
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q + 63995
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q + 27538
	cK = m.G15
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = m.Env.PyErr_Format(m, cL, Q+124398, b)
	a = m.M
g:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ae == 0 {
		goto n
	}
	cD = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cD {
		goto n
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cE
	if cE != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
n:
	cF = m.G1
	Fn3445(m, cF+63940, 409, cF+4445)
	a = m.M
	O = 0
h:
	m.G0 = b + 96
	return O
f:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ad == 0 {
		goto g
	}
	cB = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cB {
		goto g
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cC
	if cC != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ac + 63995
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ac + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ac + 27538
	ek = m.G15
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = m.Env.PyErr_Format(m, el, ac+124398, b+32)
	a = m.M
	goto f
X:
	N = v + 2
	goto d
Y:
	N = v + 3
	goto d
i:
	d = *(*int32)(unsafe.Add(a, uint32(b)+60))
	g = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aN
	cU = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[20])))
	cV = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(cV)+72))
	if aP == aN {
		goto Z
	}
	cW = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, g, aO)
	a = m.M
	h = cW
aa:
	if h != 0 {
		goto ab
	}
	e = 0
	f = 411
a:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if Z == 0 {
		goto o
	}
	cq = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cq {
		goto o
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cr
	if cr != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
o:
	cs = m.G1
	Fn3445(m, cs+63940, f, cs+4445)
	a = m.M
	aB = 0
	if h == aB {
		t = aB
		u = e
		goto p
	}
	K = aB
	L = e
y:
	ct = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ct {
		t = K
		u = L
		goto p
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cu
	if cu != 0 {
		t = K
		u = L
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	t = K
	u = L
p:
	if u == 0 {
		goto q
	}
	cv = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cv {
		goto q
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cw
	if cw != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
q:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aa == 0 {
		goto r
	}
	cx = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cx {
		goto r
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cy
	if cy != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
r:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ab == 0 {
		O = t
		goto h
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cz {
		O = t
		goto h
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cA
	if cA != 0 {
		O = t
		goto h
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	O = t
	goto h
z:
	aI = (2 - l2) & 3
	if aI == 0 {
		an = l2
		goto ac
	}
	al = l2
	am = b + 56 + l2<<2
	aJ = aI
ad:
	cP = *(*int32)(unsafe.Add(a, uint32(am)))
	if cP == 0 {
		N = al
		goto d
	}
	aK = al + 1
	aL = aJ + -1
	if aL != 0 {
		al = aK
		am = am + 4
		aJ = aL
		goto ad
	}
	an = aK
ac:
	if uint32(l2+1) < 3 {
		goto i
	}
	v = an
	w = b + 56 + an<<2
ae:
	cQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if cQ == 0 {
		N = v
		goto d
	}
	cR = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if cR != 0 {
		goto af
	}
	N = v + 1
	goto d
U:
	ak = 0
	cN = m.G1
	cO = Fn3571(m, l3, aD, b+64, ak, b+56, l2, P, cN+63995, ak)
	a = m.M
	if cO < ak {
		goto f
	}
	goto z
w:
	if l2 != 2 {
		goto W
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aG {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aG + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aH {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aH + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj
	goto i
x:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aF {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aF + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ag
	ah = 0
	cI = m.G1
	cJ = Fn3571(m, l3, aD, b+64, ah, b+56, l2, P, cI+63995, ah)
	a = m.M
	if cJ < ah {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto z
V:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aE {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aE + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = af
	goto x
af:
	cS = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if cS == 0 {
		goto X
	}
	cT = *(*int32)(unsafe.Add(a, uint32(w+12)))
	if cT == 0 {
		goto Y
	}
	aM = v + 4
	if aM != 2 {
		v = aM
		w = w + 16
		goto ae
	}
	goto i
Z:
	cX = m.Env.PyObject_GetAttr(m, g, aO)
	a = m.M
	h = cX
	goto aa
ab:
	cY = m.G18
	if d == cY {
		goto A
	}
	cZ = m.G17
	if d == cZ {
		goto A
	}
	c0 = m.G5
	if d != c0 {
		goto ak
	}
A:
	c1 = m.G18
	aS = base.B2i32(d == c1)
al:
	if aS == 0 {
		goto c
	}
	c2 = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[21])))
	c3 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(c3)+72))
	if aU == 0 {
		goto am
	}
	c4 = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, h, aT)
	a = m.M
	n = c4
an:
	A = 412
	if n != 0 {
		goto ao
	}
	e = 0
	f = A
	goto a
ak:
	aQ = 0
	aR = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if aQ <= aR {
		aS = aR
		goto al
	}
	e = aQ
	f = 412
	goto a
j:
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	e = W
	f = Y
	goto a
s:
	cm = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cm {
		e = aV
		f = A
		goto a
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cn
	co = 0
	cp = 412
	if cn != 0 {
		e = co
		f = cp
		goto a
	}
	W = co
	X = J
	Y = cp
	goto j
t:
	cl = m.G1
	Fn3445(m, cl+63940, aA, cl+4445)
	a = m.M
	K = 0
	L = az
	goto y
B:
	az = c
	aA = 416
	goto t
C:
	av = 416
	eg = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[22])))
	H = Fn3655(m, b+92, eh)
	a = m.M
	if H == 0 {
		e = c
		f = av
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ce = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ce {
		goto D
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = cf
	if cf != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
D:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
	ei = m.G9
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	I = Fn3456(m, ej, b+68, -2147483647, ax)
	a = m.M
	cg = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cg {
		goto E
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ch
	if ch != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
E:
	if I == 0 {
		e = c
		f = av
		goto a
	}
	ay = 0
	Fn3493(m, I, ay, ay, ay)
	a = m.M
	ci = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ci {
		e = c
		f = av
		goto a
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cj
	ck = 416
	if cj == 0 {
		W = c
		X = I
		Y = ck
		goto j
	}
	e = c
	f = ck
	goto a
e:
	cc = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cc {
		e = q
		f = s
		goto a
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cd
	if cd == 0 {
		W = q
		X = r
		Y = s
		goto j
	}
	e = q
	f = s
	goto a
k:
	dE = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[23])))
	dF = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(dF)+72))
	if bu == 0 {
		goto ap
	}
	dG = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, g, bt)
	a = m.M
	i = dG
aq:
	bv = 414
	if i != 0 {
		goto ar
	}
	e = 0
	f = bv
	goto a
c:
	dw = m.G1
	bi = 413
	R = m.Env.PyObject_Repr(m, d)
	a = m.M
	if R != 0 {
		goto as
	}
	e = 0
	f = bi
	goto a
am:
	c5 = m.Env.PyObject_GetAttr(m, h, aT)
	a = m.M
	n = c5
	goto an
ao:
	aV = 0
	aW = m.Env.PySequence_Contains(m, d, n)
	a = m.M
	if !(aV <= aW) {
		J = n
		goto s
	}
	aX = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aX {
		goto F
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aY
	if aY != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
F:
	if aW == 1 {
		goto c
	}
	c6 = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[24])))
	c7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(c7)+72))
	if a0 == 0 {
		goto at
	}
	c8 = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, h, aZ)
	a = m.M
	j = c8
au:
	if j != 0 {
		goto av
	}
	e = 0
	f = A
	goto a
at:
	c9 = m.Env.PyObject_GetAttr(m, h, aZ)
	a = m.M
	j = c9
	goto au
av:
	da = m.G18
	if j == da {
		goto G
	}
	db = m.G17
	if j == db {
		goto G
	}
	dc = m.G5
	if j != dc {
		goto aw
	}
G:
	dd = m.G18
	a2 = base.B2i32(j == dd)
ax:
	a3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a3 {
		goto H
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a4
	if a4 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
H:
	if a2 == 0 {
		goto I
	}
	de = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[24])))
	df = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(df)+72))
	if a6 == 0 {
		goto ay
	}
	dg = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, h, a5)
	a = m.M
	o = dg
az:
	if o != 0 {
		goto aA
	}
	e = 0
	f = A
	goto a
aw:
	a1 = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if 0 <= a1 {
		a2 = a1
		goto ax
	}
	J = j
	goto s
I:
	di = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[25])))
	if d == ba {
		goto c
	}
	dj = m.G5
	if d == dj {
		goto k
	}
	dk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dl = m.G27
	if dk != dl {
		goto aB
	}
	dm = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dm != 1 {
		goto k
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ao = B & 32
	bb = int32(uint32(B)>>2) & 7
	if bb == 1 {
		goto aC
	}
	if bb != 2 {
		goto aD
	}
	if ao == 0 {
		goto aE
	}
	if B&64 != 0 {
		goto aF
	}
	bc = 28
aG:
	dn = int32(*(*uint16)(unsafe.Add(a, uint32(d+bc))))
	C = dn
l:
	if C == 46 {
		goto c
	}
	goto k
ay:
	dh = m.Env.PyObject_GetAttr(m, h, a5)
	a = m.M
	o = dh
	goto az
aA:
	a7 = m.Env.PySequence_Contains(m, d, o)
	a = m.M
	if !(0 <= a7) {
		J = o
		goto s
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a8 {
		goto J
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a9
	if a9 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
J:
	if a7 == 1 {
		goto c
	}
	goto I
aB:
	bg = 0
	dv = m.Env.PyObject_RichCompare(m, d, ba, int32(2))
	a = m.M
	bh = Fn3579(m, dv)
	a = m.M
	if bh < bg {
		e = bg
		f = A
		goto a
	}
	if bh == 0 {
		goto k
	}
	goto c
aD:
	if ao == 0 {
		goto aH
	}
	if B&64 != 0 {
		goto aI
	}
	be = 28
aJ:
	bf = d + be
aK:
	du = *(*int32)(unsafe.Add(a, uint32(bf)))
	C = du
	goto l
aE:
	dr = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ds = int32(*(*uint16)(unsafe.Add(a, uint32(dr))))
	C = ds
	goto l
aC:
	if ao == 0 {
		goto aL
	}
	if B&64 != 0 {
		goto aM
	}
	bd = 28
aN:
	do = int32(*(*uint8)(unsafe.Add(a, uint32(d+bd))))
	C = do
	goto l
aF:
	bc = 20
	goto aG
aL:
	dp = *(*int32)(unsafe.Add(a, uint32(d)+28))
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(dp))))
	C = dq
	goto l
aM:
	bd = 20
	goto aN
aH:
	dt = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bf = dt
	goto aK
aI:
	be = 20
	goto aJ
as:
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[26])))
	dy = *(*int32)(unsafe.Add(a, uint32(R)+4))
	dz = m.G27
	if dy == dz {
		x = R
		goto aO
	}
	bj = 0
	bk = Fn3595(m, R, dx)
	a = m.M
	if bk == bj {
		e = bj
		f = bi
		goto a
	}
	x = bk
aO:
	dA = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[27])))
	y = m.Env.PyUnicode_Concat(m, dB, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = y
	if y == 0 {
		q = 0
		r = x
		s = 413
		goto e
	}
	bl = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bl {
		goto K
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bm
	if bm != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
K:
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	dC = m.G9
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	D = Fn3456(m, dD, b+68, -2147483647, ap)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bn {
		goto L
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bo
	if bo != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	if D == 0 {
		az = ap
		aA = 413
		goto t
	}
	S = 0
	Fn3493(m, D, S, S, S)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(D)))
	if !(bp <= 1073741823) {
		e = S
		f = 413
		goto a
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bq
	br = 0
	bs = 413
	if bq != 0 {
		e = br
		f = bs
		goto a
	}
	W = br
	X = D
	Y = bs
	goto j
ap:
	dH = m.Env.PyObject_GetAttr(m, g, bt)
	a = m.M
	i = dH
	goto aq
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = i
	bw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bw {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bw + 1
aP:
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bx
	dI = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	c = m.Env.PyObject_VectorcallMethod(m, dJ, b+64, int32(-2147483647), bx)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < by {
		goto M
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bz
	if bz != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	bA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bA {
		goto N
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bB
	if bB != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
N:
	if c == 0 {
		e = 0
		f = bv
		goto a
	}
	dK = m.G18
	if c == dK {
		goto O
	}
	dL = m.G17
	if c == dL {
		goto O
	}
	dM = m.G5
	if c != dM {
		goto aQ
	}
O:
	dN = m.G18
	bD = base.B2i32(c == dN)
aR:
	if bD != 0 {
		goto aS
	}
	dO = m.G1
	T = m.Env.PyObject_Repr(m, g)
	a = m.M
	if T != 0 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	goto B
aQ:
	bC = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= bC {
		bD = bC
		goto aR
	}
	e = c
	f = 415
	goto a
aS:
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dS = m.G14
	if z != dS {
		goto aU
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bF == 0 {
		goto m
	}
	bG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bG {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bG + 1
aV:
	dT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bH = dT + bF<<2 + -4
	aq = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = d
	bI = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bI {
		goto u
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = bJ
	if bJ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
u:
	bY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bY {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bY + 1
aW:
	d6 = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[29])))
	d7 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(d7)+72))
	if b0 == 0 {
		goto aX
	}
	d8 = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, g, bZ)
	a = m.M
	l = d8
aY:
	V = 418
	if l == 0 {
		q = c
		r = g
		s = V
		goto e
	}
	ea = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[30])))
	eb = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(eb)+72))
	if b2 == 0 {
		goto aZ
	}
	ec = m.T0[b2].(func(*base.Module, int32, int32) int32)(m, g, b1)
	a = m.M
	p = ec
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = p
	if p == 0 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	ee = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	b3 = m.Env.PyObject_VectorcallMethod(m, ef, b+64, int32(-2147483644), int32(0))
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b4 {
		goto P
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b5
	if b5 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
P:
	b6 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b6 {
		goto Q
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b7
	if b7 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Q:
	b8 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b8 {
		goto R
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b9
	if b9 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	if b3 != 0 {
		K = b3
		L = c
		goto y
	}
	az = c
	aA = 418
	goto t
aT:
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[26])))
	dQ = *(*int32)(unsafe.Add(a, uint32(T)+4))
	dR = m.G27
	if dQ == dR {
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = T
		goto C
	}
	bE = Fn3595(m, T, dP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bE
	if bE == 0 {
		goto B
	}
	goto C
b:
	if 0 <= k {
		goto u
	}
	e = c
	f = 417
	goto a
m:
	G = m.Env.PyLong_FromSsize_t(m, int32(-1))
	a = m.M
	if G != 0 {
		goto a2
	}
	e = c
	f = 417
	goto a
aU:
	dU = m.G16
	if z != dU {
		goto a3
	}
	dV = m.G16
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+56))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+8))
	E = m.Env.PyLong_FromSsize_t(m, int32(-1))
	a = m.M
	if E != 0 {
		goto a4
	}
	e = c
	f = 417
	goto a
a3:
	dY = *(*int32)(unsafe.Add(a, uint32(z)+84))
	bM = dY & 96
	if bM == 32 {
		goto v
	}
	bN = *(*int32)(unsafe.Add(a, uint32(z)+56))
	if bN == 0 {
		goto v
	}
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	if bO == 0 {
		goto v
	}
	F = m.Env.PyLong_FromSsize_t(m, int32(-1))
	a = m.M
	if F != 0 {
		goto a5
	}
	e = c
	f = 417
	goto a
a4:
	ar = m.T0[dX].(func(*base.Module, int32, int32, int32) int32)(m, c, E, d)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bK {
		k = ar
		goto b
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bL
	if bL != 0 {
		k = ar
		goto b
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	k = ar
	goto b
v:
	U = *(*int32)(unsafe.Add(a, uint32(z)+52))
	if U == 0 {
		goto S
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(U)+20))
	if dZ == 0 {
		goto S
	}
	bR = -1
	bS = *(*int32)(unsafe.Add(a, uint32(U)))
	if bS == 0 {
		at = bR
		goto T
	}
	bT = m.T0[bS].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if bT < 0 {
		goto a6
	}
	at = bT + -1
T:
	d3 = *(*int32)(unsafe.Add(a, uint32(U)+20))
	d4 = m.T0[d3].(func(*base.Module, int32, int32, int32) int32)(m, c, at, d)
	a = m.M
	k = d4
	goto b
a5:
	as = m.T0[bO].(func(*base.Module, int32, int32, int32) int32)(m, c, F, d)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bP {
		k = as
		goto b
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bQ
	if bQ != 0 {
		k = as
		goto b
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	k = as
	goto b
S:
	if bM != 32 {
		goto m
	}
	bU = *(*int32)(unsafe.Add(a, uint32(z)+56))
	if bU == 0 {
		goto m
	}
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+8))
	if bV == 0 {
		goto m
	}
	d5 = Fn3654(m, c, bV, -1, d)
	a = m.M
	k = d5
	goto b
a6:
	d0 = m.G34
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = m.Env.PyErr_ExceptionMatches(m, d1)
	a = m.M
	if d2 == 0 {
		e = c
		f = 417
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	at = bR
	goto T
a2:
	au = m.Env.PyObject_SetItem(m, c, G, d)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bW {
		k = au
		goto b
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bX
	if bX != 0 {
		k = au
		goto b
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	k = au
	goto b
aX:
	d9 = m.Env.PyObject_GetAttr(m, g, bZ)
	a = m.M
	l = d9
	goto aY
aZ:
	ed = m.Env.PyObject_GetAttr(m, g, b1)
	a = m.M
	p = ed
	goto a0
a1:
	ca = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ca {
		q = c
		r = g
		s = V
		goto e
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cb
	if cb != 0 {
		q = c
		r = g
		s = V
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	q = c
	r = g
	s = V
	goto e
}
func Fn3671(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a5, dk, b, a6, aH, aI, a7, aJ, a8, aK, dl, dm, a9, dn, ba, do int32
	var bb, al, dp, aL, dq, aM, bc, aN, bd, dr, be, ds, bf, am, dt, du int32
	var dv, n, k, bg, c, bh, aO, dw, dx, dy, bi, dz, dA, bj, bk, bl int32
	var bm, bn, bo, d, dB, dC, bp, dD, bq, dE, dF, v, dG, br, dH, aP int32
	var dI, X, bs, bt, dJ, dK, dL, dM, dN, bu, z, bv, bw, bx, by, dO int32
	var dP, A, bz, dQ, bA, dR, bB, dS, e, dT, bC, dU, bD, dV, dW, g int32
	var dX, dY, dZ, d0, bE, bF, bG, bH, bI, bJ, d1, d2, bK, bL, d3, aQ int32
	var bM, d4, d5, f, d6, bN, d7, bO, d8, d9, h, bP, ea, eb, ec, ed int32
	var bQ, bR, bS, bT, bU, ee, ef, bV, bW, bX, eg, aR, bY, eh, ei, aS int32
	var ej, bZ, aT, b0, l, b1, ek, aU, el, Y, b2, b3, em, en, eo, b4 int32
	var i, ep, b5, eq, b6, er, es, o, b7, b8, et, b9, eu, ca, ev, ew int32
	var w, cb, cc, ex, ey, aV, aW, cd, ce, cf, cg, x, ch, B, ci, ez int32
	var eA, y, cj, j, ck, cl, cm, cn, co, cp, cq, cr, aX, cs, ct, cu int32
	var an, ao, ap, aq, ar, as, cv, eB, eC, p, cw, cx, cy, eD, eE, aY int32
	var aZ, cz, cA, cB, cC, C, Z, cD, cE, cF, aa, cG, cH, cI, cJ, cK int32
	var cL, eF, eG, eH, ab, cM, cN, a0, at, au, av, aw, ax, ay, az, cO int32
	var cP, ac, ad, ae, af, ag, ah, cQ, D, E, F, ai, G, H, I, cR int32
	var cS, cT, cU, q, r, s, t, u, cV, cW, J, K, L, N, a1, a2 int32
	var a3, a4, O, P, Q, R, S, cX, T, U, aj, V, W, cY, cZ, c0 int32
	var c1, c2, c3, c4, c5, aA, c6, c7, aB, c8, c9, aC, da, db, dc, aD int32
	var eI, eJ, eK, aE, dd, de, aF, df, dg, aG, dh, di, dj, ak int32
	var eL, eM int64
	_, _ = dv, eK
	a5 = 0
	dk = m.G0
	b = dk - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	a6 = m.G1
	eL = *(*int64)(unsafe.Add(a, uint32(a6)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(a6)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eM
	if l3 == a5 {
		goto w
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aH < 0 {
		goto j
	}
	if aH == 0 {
		goto w
	}
	switch l2 {
	case 0:
		goto x
	case 1:
		goto y
	case 2:
		goto ac
	default:
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = am + 54114
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = am + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = am + 27538
	dt = m.G15
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = m.Env.PyErr_Format(m, du, am+124398, b)
	a = m.M
d:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aF == 0 {
		goto k
	}
	df = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < df {
		goto k
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dg
	if dg != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
k:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aG == 0 {
		goto l
	}
	dh = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dh {
		goto l
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = di
	if di != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
l:
	dj = m.G1
	Fn3445(m, dj+54058, 547, dj+4445)
	a = m.M
	ak = 0
e:
	m.G0 = b + 96
	return ak
j:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aE == 0 {
		goto d
	}
	dd = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dd {
		goto d
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = de
	if de != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	goto d
z:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = dc
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aD + 54114
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aD + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aD + 27538
	eI = m.G15
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = m.Env.PyErr_Format(m, eJ, aD+124398, b+32)
	a = m.M
	goto j
f:
	k = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bg = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bg {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bg + 1
ae:
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bh = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bh {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bh + 1
af:
	aO = 0
	dw = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[34])))
	dy = m.Env.PyObject_HasAttrWithError(m, k, dx)
	a = m.M
	switch dy + 1 {
	case 0:
		O = k
		P = aO
		Q = n
		R = 552
		S = aO
		goto b
	case 1:
		goto ag
	default:
		d = k
	}
ah:
	dB = m.G5
	if n != dB {
		e = n
		goto g
	}
	dC = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[20])))
	dD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(dD)+72))
	if bq == 0 {
		goto ai
	}
	dE = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, c, bp)
	a = m.M
	v = dE
aj:
	dG = m.G5
	if v != 0 {
		goto ak
	}
	a1 = d
	a2 = 0
	a3 = dG
	a4 = 555
A:
	O = a1
	P = a2
	Q = a3
	R = a4
	S = 0
b:
	cX = m.G1
	Fn3445(m, cX+54058, R, cX+4445)
	a = m.M
	T = O
	U = P
	aj = Q
	V = aO
	W = S
B:
	if W == 0 {
		goto m
	}
	cY = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cY {
		goto m
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cZ
	if cZ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
m:
	if U == 0 {
		goto n
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < c0 {
		goto n
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = c1
	if c1 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
n:
	if T == 0 {
		goto o
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < c2 {
		goto o
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = c3
	if c3 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
o:
	c4 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < c4 {
		goto C
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = c5
	if c5 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
C:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aA == 0 {
		goto p
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < c6 {
		goto p
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = c7
	if c7 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
p:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aB == 0 {
		goto q
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < c8 {
		goto q
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = c9
	if c9 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
q:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aC == 0 {
		ak = V
		goto e
	}
	da = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < da {
		ak = V
		goto e
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = db
	if db != 0 {
		ak = V
		goto e
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	ak = V
	goto e
w:
	if l2 != 2 {
		goto ad
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1)))
	bc = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bc {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bc + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bd {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bd + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aN
	dr = m.G5
	be = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < be {
		goto an
	}
	ds = m.G5
	*(*int32)(unsafe.Add(a, uint32(ds))) = be + 1
an:
	bf = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bf
	n = bf
	goto f
x:
	aK = 0
	dl = m.G1
	dm = Fn3571(m, l3, l1+l2<<2, b+80, aK, b+64, l2, aH, dl+54114, aK)
	a = m.M
	if dm < aK {
		goto j
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a9 != 0 {
		al = a9
		goto ao
	}
	dn = m.G5
	ba = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < ba {
		goto ap
	}
	do = m.G5
	*(*int32)(unsafe.Add(a, uint32(do))) = ba + 1
ap:
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bb
	al = bb
ao:
	if 1 < uint32(l2) {
		n = al
		goto f
	}
	dp = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if dp == 0 {
		dc = l2
		goto z
	}
	aL = l2 + 1
	if aL == 2 {
		n = al
		goto f
	}
	dq = *(*int32)(unsafe.Add(a, uint32(b+64+aL<<2)))
	if dq == 0 {
		dc = aL
		goto z
	}
	n = al
	goto f
y:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < a8 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = a8 + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aJ
	goto x
ac:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < a7 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = a7 + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aI
	goto y
ag:
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bi {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bi + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	dz = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	bj = 0
	bk = m.Env.PyObject_VectorcallMethod(m, dA, b+80, int32(-2147483646), bj)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bl {
		goto D
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bm
	if bm != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	if bk == 0 {
		a1 = k
		a2 = bj
		a3 = n
		a4 = 553
		goto A
	}
	bn = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bn {
		goto E
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bo
	if bo != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
E:
	d = bk
	goto ah
a:
	O = J
	P = 0
	Q = K
	R = L
	S = N
	goto b
c:
	if u == 0 {
		J = q
		K = r
		L = s
		N = t
		goto a
	}
	cV = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cV {
		J = q
		K = r
		L = s
		N = t
		goto a
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cW
	if cW != 0 {
		J = q
		K = r
		L = s
		N = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	J = q
	K = r
	L = s
	N = t
	goto a
r:
	cR = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cR {
		goto F
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cS
	if cS != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
F:
	if D == 0 {
		q = E
		r = F
		s = G
		t = H
		u = I
		goto c
	}
	cT = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cT {
		q = E
		r = F
		s = G
		t = H
		u = I
		goto c
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cU
	if cU != 0 {
		q = E
		r = F
		s = G
		t = H
		u = I
		goto c
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	q = E
	r = F
	s = G
	t = H
	u = I
	goto c
h:
	cQ = 0
	if ae == cQ {
		q = ac
		r = ad
		s = af
		t = ag
		u = ah
		goto c
	}
	D = cQ
	E = ac
	F = ad
	ai = ae
	G = af
	H = ag
	I = ah
	goto r
G:
	cO = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cO {
		ac = au
		ad = av
		ae = aw
		af = ax
		ag = ay
		ah = az
		goto h
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = cP
	if cP != 0 {
		ac = au
		ad = av
		ae = aw
		af = ax
		ag = ay
		ah = az
		goto h
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	ac = au
	ad = av
	ae = aw
	af = ax
	ag = ay
	ah = az
	goto h
H:
	a0 = 0
	at = v
	au = d
	av = cN
	aw = a0
	ax = 555
	ay = a0
	az = a0
	goto G
g:
	dT = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[35])))
	dU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(dU)+72))
	if bD == 0 {
		goto at
	}
	dV = m.T0[bD].(func(*base.Module, int32, int32) int32)(m, c, bC)
	a = m.M
	g = dV
au:
	if g == 0 {
		goto I
	}
	dX = m.G18
	if g == dX {
		goto J
	}
	dY = m.G17
	if g == dY {
		goto J
	}
	dZ = m.G5
	if g != dZ {
		goto av
	}
J:
	d0 = m.G18
	bH = base.B2i32(g == d0)
aw:
	bI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bI {
		goto K
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bJ
	if bJ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
K:
	if bH == 0 {
		goto ax
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d2 = m.G27
	if d1 != d2 {
		goto ay
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bK {
		f = c
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bK + 1
	f = c
i:
	d6 = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[35])))
	d7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(d7)+72))
	if bO == 0 {
		goto az
	}
	d8 = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, d, bN)
	a = m.M
	h = d8
aA:
	bP = 560
	if h == 0 {
		J = d
		K = e
		L = bP
		N = f
		goto a
	}
	ea = m.G18
	if h == ea {
		goto L
	}
	eb = m.G17
	if h == eb {
		goto L
	}
	ec = m.G5
	if h != ec {
		goto aB
	}
L:
	ed = m.G18
	bS = base.B2i32(h == ed)
aC:
	bT = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bT {
		goto M
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bU
	if bU != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
M:
	if bS == 0 {
		goto aD
	}
	ee = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ef = m.G27
	if ee != ef {
		goto aE
	}
	bV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bV {
		l = d
		goto aF
	}
	bW = bV + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bW
	bZ = d
	aT = bW
aG:
	if 1073741823 < aT {
		goto N
	}
	b0 = aT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b0
	if b0 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
N:
	l = bZ
aF:
	b1 = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[36])))
	aU = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[37])))
	el = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, ek, aU, el)
	a = m.M
	if Y == 0 {
		goto aH
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b2 {
		i = Y
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = b2 + 1
	i = Y
O:
	ep = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[20])))
	eq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(eq)+72))
	if b6 == 0 {
		goto aI
	}
	er = m.T0[b6].(func(*base.Module, int32, int32) int32)(m, c, b5)
	a = m.M
	o = er
aJ:
	b7 = 561
	if o != 0 {
		goto aK
	}
	b8 = 0
	D = b8
	E = l
	F = e
	ai = i
	G = b7
	H = f
	I = b8
	goto r
ai:
	dF = m.Env.PyObject_GetAttr(m, c, bp)
	a = m.M
	v = dF
	goto aj
ak:
	br = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[36])))
	aP = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[38])))
	dI = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, dH, aP, dI)
	a = m.M
	if X == 0 {
		goto aL
	}
	bs = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bs {
		z = X
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bs + 1
	z = X
P:
	bv = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bv {
		goto Q
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bw
	if bw != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Q:
	bx = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bx {
		goto R
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = by
	if by != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
R:
	dO = m.G17
	dP = m.G18
	if v == z {
		goto aM
	}
	A = dO
aN:
	bz = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bz {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bz + 1
aO:
	dQ = m.G5
	bA = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < bA {
		e = A
		goto g
	}
	dR = m.G5
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = bB
	if bB != 0 {
		e = A
		goto g
	}
	dS = m.G5
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
	e = A
	goto g
aL:
	bt = m.Env.PyErr_Occurred(m)
	a = m.M
	if bt == 0 {
		goto aP
	}
	dJ = m.G22
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = m.G5
	dM = m.Env.PyErr_GivenExceptionMatches(m, bt, dK)
	a = m.M
	if dM == 0 {
		cN = dL
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aP:
	dN = m.G5
	bu = Fn3464(m, aP)
	a = m.M
	if bu == 0 {
		cN = dN
		goto H
	}
	z = bu
	goto P
aM:
	A = dP
	goto aN
at:
	dW = m.Env.PyObject_GetAttr(m, c, bC)
	a = m.M
	g = dW
	goto au
I:
	a1 = d
	a2 = 0
	a3 = e
	a4 = 559
	goto A
S:
	O = l
	P = 0
	Q = e
	R = 561
	S = f
	goto b
aQ:
	cv = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cv {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cv + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l
	eB = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j
	p = m.Env.PyObject_VectorcallMethod(m, eC, b+80, int32(-2147483646), int32(0))
	a = m.M
	cw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cw {
		goto T
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cx
	if cx != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
T:
	cy = 562
	if p == 0 {
		O = l
		P = j
		Q = e
		R = cy
		S = f
		goto b
	}
	eD = *(*int32)(unsafe.Add(a, uint32(p)+4))
	eE = m.G12
	if eD == eE {
		goto aS
	}
	C = 0
	Z = p
	cD = b + 84
	cE = -2147483647
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	cF = 0
	aa = Fn3456(m, Z, cD, cE, cF)
	a = m.M
	if C == cF {
		goto s
	}
	cG = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cG {
		goto s
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cH
	if cH != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
s:
	cI = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cI {
		goto U
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cJ
	if cJ != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
U:
	if aa == 0 {
		O = l
		P = j
		Q = e
		R = cy
		S = f
		goto b
	}
	cK = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cK {
		goto V
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cL
	if cL != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
V:
	eF = m.G5
	eG = m.G18
	eH = m.G17
	if aa == eF {
		goto aU
	}
	ab = eG
aV:
	cM = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cM {
		T = l
		U = j
		aj = e
		V = ab
		W = f
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cM + 1
	T = l
	U = j
	aj = e
	V = ab
	W = f
	goto B
t:
	if an == 0 {
		ac = ao
		ad = e
		ae = ap
		af = aq
		ag = ar
		ah = as
		goto h
	}
	at = an
	au = ao
	av = e
	aw = ap
	ax = aq
	ay = ar
	az = as
	goto G
av:
	bE = 0
	bF = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if bE <= bF {
		bH = bF
		goto aw
	}
	bG = 0
	an = g
	ao = d
	ap = bE
	aq = 559
	ar = bG
	as = bG
	goto t
ax:
	d3 = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[40])))
	bM = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bM {
		f = aQ
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bM + 1
	d4 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[40])))
	f = d5
	goto i
ay:
	bL = m.Env.PyObject_Str(m, c)
	a = m.M
	if bL == 0 {
		goto I
	}
	f = bL
	goto i
az:
	d9 = m.Env.PyObject_GetAttr(m, d, bN)
	a = m.M
	h = d9
	goto aA
aB:
	bQ = 0
	bR = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if bQ <= bR {
		bS = bR
		goto aC
	}
	an = h
	ao = d
	ap = bQ
	aq = 560
	ar = f
	as = 0
	goto t
u:
	ej = *(*int32)(unsafe.Add(a, uint32(d)))
	bZ = aS
	aT = ej
	goto aG
aD:
	eg = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[40])))
	bY = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bY {
		aS = aR
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bY + 1
	eh = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[40])))
	aS = ei
	goto u
aE:
	bX = m.Env.PyObject_Str(m, d)
	a = m.M
	if bX != 0 {
		aS = bX
		goto u
	}
	J = d
	K = e
	L = bP
	N = f
	goto a
aH:
	b3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b3 == 0 {
		goto aW
	}
	em = m.G22
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = m.Env.PyErr_GivenExceptionMatches(m, b3, en)
	a = m.M
	if eo == 0 {
		goto S
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aW:
	b4 = Fn3464(m, aU)
	a = m.M
	if b4 == 0 {
		goto S
	}
	i = b4
	goto O
aI:
	es = m.Env.PyObject_GetAttr(m, c, b5)
	a = m.M
	o = es
	goto aJ
aK:
	et = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[21])))
	eu = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(eu)+72))
	if ca == 0 {
		goto aX
	}
	ev = m.T0[ca].(func(*base.Module, int32, int32) int32)(m, o, b9)
	a = m.M
	w = ev
aY:
	if w != 0 {
		goto aZ
	}
	D = o
	E = l
	F = e
	ai = i
	G = b7
	H = f
	I = 0
	goto r
aX:
	ew = m.Env.PyObject_GetAttr(m, o, b9)
	a = m.M
	w = ew
	goto aY
aZ:
	cb = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cb {
		goto W
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cc
	if cc != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
W:
	ex = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ey = m.G12
	if ex == ey {
		goto a0
	}
	x = 0
	ch = b + 80 | 4
	B = i
	ci = -2147483646
a1:
	ez = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ez
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	eA = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[41])))
	if y == 0 {
		cs = x
		ct = B
		cu = w
		goto a2
	}
	cj = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cj {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = cj + 1
a3:
	j = m.Env.PyObject_Vectorcall(m, B, ch, ci, y)
	a = m.M
	if x == 0 {
		goto v
	}
	ck = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ck {
		goto v
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cl
	if cl != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
v:
	cm = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cm {
		goto X
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cn
	if cn != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
X:
	co = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < co {
		goto Y
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cp
	if cp != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
Y:
	cq = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cq {
		goto Z
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cr
	if cr != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
Z:
	if j != 0 {
		goto aQ
	}
	aX = 0
	cs = aX
	ct = aX
	cu = aX
a2:
	an = cs
	ao = l
	ap = ct
	aq = 561
	ar = f
	as = cu
	goto t
a0:
	aV = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cd = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cd {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = cd + 1
a4:
	ce = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ce {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = ce + 1
a5:
	cf = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cf {
		goto aa
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cg
	if cg != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aa:
	x = aW
	ch = b + 80
	B = aV
	ci = 3
	goto a1
aS:
	aY = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cz = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < cz {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cz + 1
a6:
	cA = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cA {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = cA + 1
a7:
	cB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cB {
		goto ab
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cC
	if cC != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ab:
	C = aZ
	Z = aY
	cD = b + 80
	cE = 2
	goto aT
aU:
	ab = eH
	goto aV
}
func Fn4085(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cK, b, aA, cL, K, aB, af, aC, ag, aD, ah, cM, cN, ai, aE, aj int32
	var aF, L, cO, cP, cQ, ak, cR, cS, aG, al, am, aH, cT, aI, aJ, an int32
	var t, u, cU, cV, cW, cX, aK, cY, cZ, ao, l, ap, aL, c0, aq, c1 int32
	var C, aM, aN, c2, c3, c4, aO, ar, k, c5, c6, N, O, aP, aQ, aR int32
	var aS, D, v, aT, aU, aV, c7, n, aW, aX, aY, aZ, a0, a1, a2, a3 int32
	var a4, c8, o, a5, a6, p, c9, a7, a8, a9, d, da, ba, bb, q, bc int32
	var bd, be, P, db, bf, r, dc, Q, as, bg, bh, bi, bj, w, E, bk int32
	var bl, at, c, bm, bn, bo, bp, bq, br, bs, F, dd, au, s, de, bt int32
	var av, bu, aw, bv, df, R, e, f, bw, dg, dh, S, bx, by, bz, bA int32
	var T, bB, bC, bD, bE, bF, bG, bH, di, bI, dj, bJ, dk, bK, x, y int32
	var z, A, dl, bL, dm, dn, do, bM, dp, dq, dr, ds, h, bN, bO, bP int32
	var bQ, dt, du, dv, dw, dx, ax, bR, bS, dy, ay, bT, U, bU, bV, bW int32
	var bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, V, b9, ca, cb int32
	var cc, cd, ce, cf, cg, ch, ci, dz, dA, cj, dB, dC, dD, dE, B, ck int32
	var cl, cm, cn, dF, dG, az, co, cp, dH, dI, g, W, X, cq, cr, G int32
	var H, Y, cs, ct, Z, cu, cv, cw, i, j, cx, cy, cz, cA, aa, cB int32
	var cC, ab, cD, cE, I, ac, dJ, dK, dL, ad, cF, cG, ae, cH, cI, cJ int32
	var J int32
	var dM int64
	_, _ = cQ, dL
	cK = m.G0
	b = cK - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	aA = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cL
	dM = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dM
	if l3 == 0 {
		goto E
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K < 0 {
		goto e
	}
	if K == 0 {
		goto E
	}
	aB = l1 + l2<<2
	switch l2 {
	case 0:
		goto Z
	case 1:
		goto F
	case 2:
		goto aa
	default:
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = L + 23097
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L + 27538
	cO = m.G15
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = m.Env.PyErr_Format(m, cP, L+124398, b)
	a = m.M
f:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ae == 0 {
		goto j
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cH {
		goto j
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cI
	if cI != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
j:
	cJ = m.G1
	Fn3922(m, cJ+23044, 431, cJ+2454)
	a = m.M
	J = 0
g:
	m.G0 = b + 96
	return J
e:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ad == 0 {
		goto f
	}
	cF = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cF {
		goto f
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cG
	if cG != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ac + 23097
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ac + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ac + 27538
	dJ = m.G15
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = m.Env.PyErr_Format(m, dK, ac+124398, b+32)
	a = m.M
	goto e
ac:
	I = t + 2
	goto b
ad:
	I = t + 3
	goto b
h:
	cY = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ao
	l = m.Env.PyMemoryView_FromObject(m, cZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l
	if l != 0 {
		goto ae
	}
	G = 436
	H = ao
i:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if Y == 0 {
		goto k
	}
	cs = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cs {
		goto k
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ct
	if ct != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
k:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if Z == 0 {
		goto l
	}
	cu = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cu {
		goto l
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cv
	if cv != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
l:
	cw = m.G1
	Fn3922(m, cw+23044, G, cw+2454)
	a = m.M
	i = 0
	j = H
c:
	if l == 0 {
		goto m
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cx {
		goto m
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cy
	if cy != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	if j == 0 {
		goto n
	}
	cz = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cz {
		goto n
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cA
	if cA != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aa == 0 {
		goto o
	}
	cB = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cB {
		goto o
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cC
	if cC != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
o:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ab == 0 {
		J = i
		goto g
	}
	cD = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cD {
		J = i
		goto g
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cE
	if cE != 0 {
		J = i
		goto g
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	J = i
	goto g
G:
	aG = (2 - l2) & 3
	if aG == 0 {
		an = l2
		goto af
	}
	al = l2
	am = b + 64 + l2<<2
	aH = aG
ag:
	cT = *(*int32)(unsafe.Add(a, uint32(am)))
	if cT == 0 {
		I = al
		goto b
	}
	aI = al + 1
	aJ = aH + -1
	if aJ != 0 {
		al = aI
		am = am + 4
		aH = aJ
		goto ag
	}
	an = aI
af:
	if uint32(l2+1) < 3 {
		goto h
	}
	t = an
	u = b + 64 + an<<2
ah:
	cU = *(*int32)(unsafe.Add(a, uint32(u)))
	if cU == 0 {
		I = t
		goto b
	}
	cV = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if cV != 0 {
		goto ai
	}
	I = t + 1
	goto b
Z:
	ak = 0
	cR = m.G1
	cS = Fn4005(m, l3, aB, b+72, ak, b+64, l2, K, cR+23097, ak)
	a = m.M
	if cS < ak {
		goto e
	}
	goto G
E:
	if l2 != 2 {
		goto ab
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aE {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aE + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aF {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aF + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aj
	goto h
F:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aD {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aD + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ag
	ah = 0
	cM = m.G1
	cN = Fn4005(m, l3, aB, b+72, ah, b+64, l2, K, cM+23097, ah)
	a = m.M
	if cN < ah {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto G
aa:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aC {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aC + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = af
	goto F
ai:
	cW = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if cW == 0 {
		goto ac
	}
	cX = *(*int32)(unsafe.Add(a, uint32(u+12)))
	if cX == 0 {
		goto ad
	}
	aK = t + 4
	if aK != 2 {
		t = aK
		u = u + 16
		goto ah
	}
	goto h
ae:
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ap
	aL = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[44])))
	aq = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[45])))
	c1 = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, c0, aq, c1)
	a = m.M
	if C == ap {
		goto an
	}
	aM = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aM {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aM + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	k = C
ap:
	c5 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c6 = m.G12
	if c5 == c6 {
		goto aq
	}
	D = k
	v = 0
	aT = b + 76
	aU = -2147483647
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cY
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	aV = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c7
	n = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[47])))
	if n == 0 {
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aW {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aW + 1
as:
	aX = m.Env.PyObject_Vectorcall(m, D, aT, aU, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aX
	if v == 0 {
		goto p
	}
	aY = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aY {
		goto p
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aZ
	if aZ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a0 {
		goto H
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a1
	if a1 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
H:
	a2 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a2 {
		goto I
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a3
	if a3 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
I:
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a4
	if aX == a4 {
		goto d
	}
	c8 = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(b)+92))
	a5 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[48])))
	p = m.Env.X_PyType_Lookup(m, a5, a6)
	a = m.M
	if p == 0 {
		goto at
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(c9)+136))
	if a7 != 0 {
		goto au
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a8 {
		d = p
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = a8 + 1
	d = p
J:
	da = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[49])))
	q = m.Env.X_PyType_Lookup(m, ba, bb)
	a = m.M
	if q == 0 {
		goto av
	}
	bc = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+136))
	if bd != 0 {
		goto aw
	}
	be = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < be {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = be + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	bf = bc
	r = q
ay:
	dc = m.G12
	if bf == dc {
		goto az
	}
	w = 0
	E = r
	bk = b + 76
	bl = -2147483648
aA:
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	c = Fn3921(m, E, bk, bl, at)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	if w == at {
		goto q
	}
	bm = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bm {
		goto q
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bn
	if bn != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
q:
	bo = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bo {
		goto K
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bp
	if bp != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
K:
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bq
	if c == bq {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	br = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < br {
		goto L
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bs
	if bs != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
L:
	F = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dd = *(*int32)(unsafe.Add(a, uint32(F)+92))
	au = dd
aB:
	s = *(*int32)(unsafe.Add(a, uint32(au)))
	if s == 0 {
		goto aC
	}
	de = m.G5
	if s != de {
		goto aD
	}
aC:
	bt = *(*int32)(unsafe.Add(a, uint32(au)+4))
	if bt != 0 {
		au = bt
		goto aB
	}
	av = 0
	R = av
	e = av
	f = av
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bw {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bw + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	dg = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	S = m.Env.PyObject_VectorcallMethod(m, dh, b+72, int32(-2147483646), int32(0))
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bx {
		goto M
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = by
	if by != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
M:
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bz
	if S == bz {
		goto aG
	}
	bA = *(*int32)(unsafe.Add(a, uint32(F)+92))
	T = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = R
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bB
	if T == bB {
		goto s
	}
	bC = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bC {
		goto s
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bD
	if bD != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
s:
	if e == 0 {
		goto t
	}
	bE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bE {
		goto t
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bF
	if bF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	if f == 0 {
		goto u
	}
	bG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bG {
		goto u
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bH
	if bH != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	di = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[51])))
	dj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(dj)+64))
	if bJ != 0 {
		goto aH
	}
	dk = m.Env.PyObject_Call(m, d, bI, int32(0))
	a = m.M
	B = dk
N:
	ck = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ck {
		goto O
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cl
	if cl != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
O:
	if B == 0 {
		g = c
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cm {
		i = S
		j = c
		goto c
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cn
	if cn != 0 {
		i = S
		j = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	i = S
	j = c
	goto c
a:
	W = 437
	X = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if X == 0 {
		G = W
		H = g
		goto i
	}
	cq = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cq {
		G = W
		H = g
		goto i
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cr
	if cr != 0 {
		G = W
		H = g
		goto i
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	G = W
	H = g
	goto i
d:
	g = 0
	goto a
an:
	aN = m.Env.PyErr_Occurred(m)
	a = m.M
	if aN == 0 {
		goto P
	}
	c2 = m.G22
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = m.Env.PyErr_GivenExceptionMatches(m, aN, c3)
	a = m.M
	if c4 != 0 {
		goto aI
	}
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aO
	g = aO
	goto a
P:
	ar = Fn3929(m, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ar
	if ar == 0 {
		goto d
	}
	k = ar
	goto ap
aI:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto P
aq:
	N = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = N
	O = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aP {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aP + 1
aJ:
	aQ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aQ {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aQ + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = O
	aR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aR {
		goto Q
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aS
	if aS != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Q:
	D = O
	v = N
	aT = b + 72
	aU = 2
	goto ar
at:
	dH = m.G4
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	m.Env.PyErr_SetObject(m, dI, a6)
	a = m.M
	goto d
au:
	a9 = m.T0[a7].(func(*base.Module, int32, int32, int32) int32)(m, p, o, a5)
	a = m.M
	if a9 == 0 {
		goto d
	}
	d = a9
	goto J
r:
	az = 0
	co = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < co {
		g = az
		goto a
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cp
	if cp != 0 {
		g = az
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = az
	goto a
av:
	dF = m.G4
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	m.Env.PyErr_SetObject(m, dG, bb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	goto r
aw:
	P = m.T0[bd].(func(*base.Module, int32, int32, int32) int32)(m, q, o, ba)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	if P == 0 {
		goto r
	}
	db = *(*int32)(unsafe.Add(a, uint32(P)+4))
	bf = db
	r = P
	goto ay
az:
	Q = *(*int32)(unsafe.Add(a, uint32(r)+8))
	as = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bg {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bg + 1
aL:
	bh = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bh {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bh + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Q
	bi = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bi {
		goto R
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bj
	if bj != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
R:
	w = as
	E = Q
	bk = b + 72
	bl = 1
	goto aA
aD:
	bu = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bu {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bu + 1
aN:
	aw = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bv {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bv + 1
aO:
	df = m.Env.PyException_GetTraceback(m, s)
	a = m.M
	R = s
	e = aw
	f = df
	goto aE
aH:
	dz = m.G1
	dA = m.Env.Py_EnterRecursiveCall(m, dz+12755)
	a = m.M
	if dA != 0 {
		goto S
	}
	cj = m.T0[bJ].(func(*base.Module, int32, int32, int32) int32)(m, d, bI, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cj != 0 {
		B = cj
		goto N
	}
	dB = m.Env.PyErr_Occurred(m)
	a = m.M
	if dB != 0 {
		goto S
	}
	dC = m.G1
	dD = m.G20
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	m.Env.PyErr_SetString(m, dE, dC+51292)
	a = m.M
S:
	B = 0
	goto N
aG:
	bK = m.G1
	Fn3922(m, bK+23044, 438, bK+2454)
	a = m.M
	Fn4030(m, F, b+88, b+92, b+84)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	z = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	A = m.Env.PyTuple_FromArray(m, b+72, int32(3))
	a = m.M
	if A == 0 {
		goto v
	}
	dl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(dl)+64))
	if bL != 0 {
		goto aP
	}
	dm = m.Env.PyObject_Call(m, d, A, int32(0))
	a = m.M
	h = dm
T:
	bN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bN {
		goto U
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bO
	if bO != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
U:
	bP = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bP {
		goto V
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bQ
	if bQ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
V:
	if h == 0 {
		goto v
	}
	dt = m.G18
	if h == dt {
		goto W
	}
	du = m.G17
	if h == du {
		goto W
	}
	dv = m.G5
	if h != dv {
		goto aQ
	}
W:
	dw = m.G18
	ax = base.B2i32(h == dw)
aR:
	bR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bR {
		goto X
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bS
	if bS != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
X:
	if ax < 0 {
		goto v
	}
	if ax != 0 {
		goto aS
	}
	dy = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn3945(m, dy, x, y, z)
	a = m.M
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ay
v:
	bT = *(*int32)(unsafe.Add(a, uint32(F)+92))
	U = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = R
	if U == 0 {
		goto w
	}
	bU = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bU {
		goto w
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bV
	if bV != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
w:
	if e == 0 {
		goto x
	}
	bW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bW {
		goto x
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bX
	if bX != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	if f == 0 {
		g = c
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bY {
		g = c
		goto a
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bZ
	if bZ != 0 {
		g = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = c
	goto a
aS:
	if x == 0 {
		goto y
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b0 {
		goto y
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b1
	if b1 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
y:
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b2
	if y == b2 {
		goto z
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b3 {
		goto z
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b4
	if b4 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
z:
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b5
	if z == b5 {
		goto A
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b6 {
		goto A
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b7
	if b7 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
A:
	b8 = *(*int32)(unsafe.Add(a, uint32(F)+92))
	V = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = R
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b9
	if V == b9 {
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
	if f == 0 {
		goto D
	}
	ce = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ce {
		goto D
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cf
	if cf != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	cg = m.G5
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < ch {
		i = cg
		j = c
		goto c
	}
	ci = m.G5
	*(*int32)(unsafe.Add(a, uint32(ci))) = ch + 1
	i = ci
	j = c
	goto c
aP:
	dn = m.G1
	do = m.Env.Py_EnterRecursiveCall(m, dn+12755)
	a = m.M
	if do != 0 {
		goto Y
	}
	bM = m.T0[bL].(func(*base.Module, int32, int32, int32) int32)(m, d, A, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bM != 0 {
		h = bM
		goto T
	}
	dp = m.Env.PyErr_Occurred(m)
	a = m.M
	if dp != 0 {
		goto Y
	}
	dq = m.G1
	dr = m.G20
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	m.Env.PyErr_SetString(m, ds, dq+51292)
	a = m.M
Y:
	h = 0
	goto T
aQ:
	dx = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	ax = dx
	goto aR
}
func Fn7202(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cN, b, aH, cO, Y, aI, ah, aJ, ai, aK, cP, cQ, aj, aL, ak, aM int32
	var Z, cR, cS, cT, cU, cV, aN, al, am, aO, cW, aP, aQ, an, C, D int32
	var cX, cY, cZ, c0, aR, ao, c1, d, c2, c3, c4, E, aS, c5, c6, i int32
	var ap, K, aT, aU, c7, aV, c8, aW, c9, da, e, aX, db, dc, aY, dd int32
	var aZ, de, df, f, dg, w, dh, a0, aq, di, dj, dk, dl, a1, a2, o int32
	var dm, dn, do, dp, dq, ar, a3, a4, a5, a6, dr, ds, F, dt, du, dv int32
	var L, a7, a8, dw, dx, dy, a9, as, ba, bb, g, dz, bc, dA, bd, dB int32
	var dC, c, be, dD, at, dE, N, bf, bg, bh, dF, dG, dH, au, dI, O int32
	var av, bi, dJ, bj, dK, bk, dL, dM, G, bl, bm, dN, dO, dP, q, dQ int32
	var bn, dR, bo, dS, dT, P, bp, bq, br, bs, bt, dU, aw, dV, Q, bu int32
	var bv, dW, dX, dY, bw, p, dZ, bx, d0, by, d1, d2, R, bz, bA, bB int32
	var bC, bD, bE, h, bF, bG, d3, ax, d4, S, bH, bI, d5, d6, d7, bJ int32
	var j, d8, bK, d9, bL, ea, eb, H, bM, ec, ed, ay, az, bN, bO, bP int32
	var bQ, T, bR, I, bS, J, bT, bU, bV, bW, bX, bY, aA, ee, x, bZ int32
	var ef, eg, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd int32
	var ce, cf, cg, U, V, aa, ch, ci, cj, ck, cl, cm, cn, co, aB, aC int32
	var cp, cq, k, l, n, cr, aD, aE, aF, cs, ab, ct, cu, cv, aG, r int32
	var s, t, u, cw, cx, y, z, A, B, cy, cz, cA, cB, cC, cD, v int32
	var ac, cE, cF, ad, cG, cH, W, ae, eh, ei, ej, af, cI, cJ, ag, cK int32
	var cL, cM, X int32
	var ek int64
	_, _ = cT, ej
	cN = m.G0
	b = cN - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aH = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cO
	ek = *(*int64)(unsafe.Add(a, uint32(aH)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ek
	if l3 == 0 {
		goto w
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Y < 0 {
		goto e
	}
	if Y == 0 {
		goto w
	}
	aI = l1 + l2<<2
	switch l2 {
	case 0:
		goto ab
	case 1:
		goto x
	case 2:
		goto ac
	default:
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Z + 15765
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z + 27538
	cR = m.G15
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = m.Env.PyErr_Format(m, cS, Z+124398, b)
	a = m.M
f:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ag == 0 {
		goto l
	}
	cK = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cK {
		goto l
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cL
	if cL != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
l:
	cM = m.G1
	Fn7156(m, cM+15735, 50, cM+3439)
	a = m.M
	X = 0
g:
	m.G0 = b + 80
	return X
e:
	af = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if af == 0 {
		goto f
	}
	cI = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cI {
		goto f
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cJ
	if cJ != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ae + 15765
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ae + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ae + 27538
	eh = m.G15
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = m.Env.PyErr_Format(m, ei, ae+124398, b+32)
	a = m.M
	goto e
ae:
	W = C + 2
	goto c
af:
	W = C + 3
	goto c
h:
	ao = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	c2 = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[55])))
	c4 = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[56])))
	E = Fn7149(m, c3, b+64, 1, c4, 2)
	a = m.M
	if E != 0 {
		goto ag
	}
	aS = m.G1
	Fn7156(m, aS+15735, 60, aS+3439)
	a = m.M
	v = 0
i:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ac == 0 {
		goto m
	}
	cE = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cE {
		goto m
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cF
	if cF != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
m:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ad == 0 {
		X = v
		goto g
	}
	cG = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cG {
		X = v
		goto g
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cH
	if cH != 0 {
		X = v
		goto g
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	X = v
	goto g
y:
	aN = (2 - l2) & 3
	if aN == 0 {
		an = l2
		goto ah
	}
	al = l2
	am = b + 56 + l2<<2
	aO = aN
ai:
	cW = *(*int32)(unsafe.Add(a, uint32(am)))
	if cW == 0 {
		W = al
		goto c
	}
	aP = al + 1
	aQ = aO + -1
	if aQ != 0 {
		al = aP
		am = am + 4
		aO = aQ
		goto ai
	}
	an = aP
ah:
	if uint32(l2+1) < 3 {
		goto h
	}
	C = an
	D = b + 56 + an<<2
aj:
	cX = *(*int32)(unsafe.Add(a, uint32(D)))
	if cX == 0 {
		W = C
		goto c
	}
	cY = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if cY != 0 {
		goto ak
	}
	W = C + 1
	goto c
ab:
	cU = m.G1
	cV = Fn7196(m, l3, aI, b+64, b+56, l2, Y, cU+15765)
	a = m.M
	if cV < 0 {
		goto e
	}
	goto y
w:
	if l2 != 2 {
		goto ad
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	aL = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aL {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aL + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aM {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aM + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ak
	goto h
x:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aK {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aK + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ai
	cP = m.G1
	cQ = Fn7196(m, l3, aI, b+64, b+56, l2, Y, cP+15765)
	a = m.M
	if cQ < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto y
ac:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aJ {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aJ + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ah
	goto x
ak:
	cZ = *(*int32)(unsafe.Add(a, uint32(D+8)))
	if cZ == 0 {
		goto ae
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(D+12)))
	if c0 == 0 {
		goto af
	}
	aR = C + 4
	if aR != 2 {
		C = aR
		D = D + 16
		goto aj
	}
	goto h
ag:
	c5 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[54])))
	i = Fn7150(m, E, c6)
	a = m.M
	if i != 0 {
		goto ap
	}
	ap = 0
	aD = ap
	aE = ap
	aF = ap
	cs = 60
	ab = E
aq:
	ct = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ct {
		goto z
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cu
	if cu != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
z:
	cv = m.G1
	Fn7156(m, cv+15735, cs, cv+3439)
	a = m.M
	aG = 0
	if i == aG {
		y = aD
		z = aE
		A = aF
		B = aG
		goto n
	}
	r = aD
	s = aE
	t = aF
	u = aG
d:
	cw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cw {
		y = r
		z = s
		A = t
		B = u
		goto n
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cx
	if cx != 0 {
		y = r
		z = s
		A = t
		B = u
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	y = r
	z = s
	A = t
	B = u
n:
	if y == 0 {
		goto o
	}
	cy = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cy {
		goto o
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cz
	if cz != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
o:
	if A == 0 {
		goto p
	}
	cA = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cA {
		goto p
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cB
	if cB != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
p:
	if z == 0 {
		v = B
		goto i
	}
	cC = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cC {
		v = B
		goto i
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cD
	if cD != 0 {
		v = B
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	v = B
	goto i
ap:
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < K {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = K + 1
	if K == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = K
	if K != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	aT = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aT {
		goto A
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aU
	if aU != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
A:
	c7 = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[57])))
	c8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(c8)+72))
	if aW == 0 {
		goto ar
	}
	c9 = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, d, aV)
	a = m.M
	e = c9
as:
	if e != 0 {
		goto at
	}
	cp = 62
au:
	cq = 0
	k = cq
	l = cq
	n = cp
a:
	cr = m.G1
	Fn7156(m, cr+15735, n, cr+3439)
	a = m.M
	r = e
	s = k
	t = l
	u = 0
	goto d
ar:
	da = m.Env.PyObject_GetAttr(m, d, aV)
	a = m.M
	e = da
	goto as
at:
	aX = 0
	db = m.Env.PyObject_IsInstance(m, e, i)
	a = m.M
	switch db + 1 {
	case 0:
		k = aX
		l = aX
		n = 63
		goto a
	case 1:
		goto av
	default:
	}
	dc = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[58])))
	dd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(dd)+72))
	if aZ == 0 {
		goto aw
	}
	de = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, d, aY)
	a = m.M
	f = de
ax:
	if f != 0 {
		goto ay
	}
	cp = 64
	goto au
r:
	k = 0
	l = aB
	n = aC
	goto a
B:
	aB = f
	aC = 69
	goto r
C:
	dz = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[57])))
	dA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(dA)+72))
	if bd == 0 {
		goto az
	}
	dB = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, e, bc)
	a = m.M
	c = dB
aA:
	if c != 0 {
		goto aB
	}
	aB = g
	aC = 72
	goto r
j:
	dt = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[59])))
	dv = *(*int32)(unsafe.Add(a, uint32(F)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, du, F, dv)
	a = m.M
	if L == 0 {
		goto aC
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a7 {
		as = L
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = a7 + 1
	as = L
D:
	ba = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ba {
		goto E
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bb
	if bb != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	g = as
	goto C
F:
	if a6 == 0 {
		g = f
		goto C
	}
	dr = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[60])))
	F = ds
	goto j
k:
	a2 = 68
	o = m.Env.PyObject_RichCompare(m, f, w, int32(2))
	a = m.M
	if o == 0 {
		aB = f
		aC = a2
		goto r
	}
	dm = m.G18
	if o == dm {
		goto G
	}
	dn = m.G17
	if o == dn {
		goto G
	}
	do = m.G5
	if o != do {
		goto aD
	}
G:
	dp = m.G18
	ar = base.B2i32(o == dp)
aE:
	a3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a3 {
		goto H
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a4
	if a4 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
H:
	a5 = 0
	if ar < a5 {
		k = a5
		l = f
		n = a2
		goto a
	}
	a6 = ar
	goto F
av:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a1 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a1 + 1
aF:
	r = e
	s = 0
	t = 0
	u = d
	goto d
aw:
	df = m.Env.PyObject_GetAttr(m, d, aY)
	a = m.M
	f = df
	goto ax
ay:
	dg = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[60])))
	dh = m.G5
	if w != dh {
		goto aG
	}
	a0 = m.G5
	if f == a0 {
		F = a0
		goto j
	}
	goto k
aG:
	aq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	di = m.G10
	if aq == di {
		goto k
	}
	dj = m.G26
	if aq != dj {
		goto aH
	}
	if f != w {
		goto k
	}
	F = w
	goto j
aH:
	dk = m.G27
	if aq != dk {
		goto k
	}
	if f == w {
		F = w
		goto j
	}
	dl = m.Env.PyUnicode_Equal(m, f, w)
	a = m.M
	a6 = base.B2i32(dl != 0)
	goto F
aD:
	dq = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	ar = dq
	goto aE
aC:
	a8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a8 == 0 {
		goto aI
	}
	dw = m.G22
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = m.Env.PyErr_GivenExceptionMatches(m, a8, dx)
	a = m.M
	if dy == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aI:
	a9 = Fn7158(m, F)
	a = m.M
	if a9 == 0 {
		goto B
	}
	as = a9
	goto D
az:
	dC = m.Env.PyObject_GetAttr(m, e, bc)
	a = m.M
	c = dC
	goto aA
aB:
	be = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[59])))
	at = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[61])))
	dE = *(*int32)(unsafe.Add(a, uint32(at)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, dD, at, dE)
	a = m.M
	if N == 0 {
		goto aJ
	}
	bf = *(*int32)(unsafe.Add(a, uint32(N)))
	if bf < 1073741824 {
		goto aK
	}
	if c == N {
		goto s
	}
	h = c
b:
	bF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bF {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bF + 1
aL:
	bG = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[59])))
	ax = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[62])))
	d4 = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, d3, ax, d4)
	a = m.M
	if S == 0 {
		goto aM
	}
	bH = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bH {
		j = S
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bH + 1
	j = S
I:
	d8 = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[63])))
	d9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(d9)+72))
	if bL == 0 {
		goto aN
	}
	ea = m.T0[bL].(func(*base.Module, int32, int32) int32)(m, d, bK)
	a = m.M
	H = ea
aO:
	bM = 81
	if H != 0 {
		goto aP
	}
	b8 = j
	b9 = 0
	ca = bM
aQ:
	cd = b8
	ce = b9
	cf = ca
aR:
	cg = h
	U = cd
	V = ce
	aa = d
	ch = cf
aS:
	ci = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ci {
		goto J
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cj
	if cj != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
J:
	if V == 0 {
		goto t
	}
	ck = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ck {
		goto t
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cl
	if cl != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
t:
	if U == 0 {
		goto u
	}
	cm = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cm {
		goto u
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cn
	if cn != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
u:
	co = m.G1
	Fn7156(m, co+15735, ch, co+3439)
	a = m.M
	r = e
	s = cg
	t = g
	u = 0
	goto d
s:
	dJ = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[64])))
	dK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(dK)+72))
	if bk == 0 {
		goto aT
	}
	dL = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, e, bj)
	a = m.M
	G = dL
aU:
	if G != 0 {
		goto aV
	}
	k = c
	l = g
	n = 74
	goto a
K:
	if 1073741823 < av {
		goto L
	}
	bi = av + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bi
	if bi != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	if c == O {
		goto s
	}
	h = c
	goto b
aJ:
	bh = m.Env.PyErr_Occurred(m)
	a = m.M
	if bh == 0 {
		goto M
	}
	dF = m.G22
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = m.Env.PyErr_GivenExceptionMatches(m, bh, dG)
	a = m.M
	if dH != 0 {
		goto aW
	}
	k = c
	l = g
	n = 73
	goto a
aK:
	bg = bf + 1
	*(*int32)(unsafe.Add(a, uint32(N))) = bg
	O = N
	av = bg
	goto K
M:
	au = Fn7158(m, at)
	a = m.M
	if au != 0 {
		goto aX
	}
	k = c
	l = g
	n = 73
	goto a
aW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto M
aX:
	dI = *(*int32)(unsafe.Add(a, uint32(au)))
	O = au
	av = dI
	goto K
L:
	if c == O {
		goto s
	}
	h = c
	goto b
aT:
	dM = m.Env.PyObject_GetAttr(m, e, bj)
	a = m.M
	G = dM
	goto aU
aV:
	bl = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bl {
		goto N
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bm
	if bm != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
N:
	dN = m.G5
	if G != dN {
		goto aY
	}
	dO = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[65])))
	q = Fn7151(m, dP)
	a = m.M
	if q != 0 {
		goto aZ
	}
	k = c
	l = g
	n = 75
	goto a
O:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = bE
	goto b
aY:
	bt = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[59])))
	aw = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[66])))
	dV = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, dU, aw, dV)
	a = m.M
	if Q == 0 {
		goto a0
	}
	bu = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bu {
		p = Q
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bu + 1
	p = Q
P:
	dZ = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[67])))
	d0 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	by = *(*int32)(unsafe.Add(a, uint32(d0)+72))
	if by == 0 {
		goto a1
	}
	d1 = m.T0[by].(func(*base.Module, int32, int32) int32)(m, p, bx)
	a = m.M
	R = d1
a2:
	if R != 0 {
		goto a3
	}
	bz = 0
	cg = c
	U = bz
	V = bz
	aa = p
	ch = 78
	goto aS
aZ:
	dQ = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[68])))
	dR = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(dR)+72))
	if bo == 0 {
		goto a4
	}
	dS = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, q, bn)
	a = m.M
	P = dS
a5:
	if P != 0 {
		goto a6
	}
	aD = e
	aE = c
	aF = g
	cs = 75
	ab = q
	goto aq
a4:
	dT = m.Env.PyObject_GetAttr(m, q, bn)
	a = m.M
	P = dT
	goto a5
a6:
	bp = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bp {
		goto Q
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bq
	if bq != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Q:
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < br {
		h = P
		goto b
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bs
	if bs == 0 {
		bE = P
		goto O
	}
	h = P
	goto b
a0:
	bv = m.Env.PyErr_Occurred(m)
	a = m.M
	if bv == 0 {
		goto R
	}
	dW = m.G22
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = m.Env.PyErr_GivenExceptionMatches(m, bv, dX)
	a = m.M
	if dY != 0 {
		goto a7
	}
	k = c
	l = g
	n = 78
	goto a
R:
	bw = Fn7158(m, aw)
	a = m.M
	if bw != 0 {
		p = bw
		goto P
	}
	k = c
	l = g
	n = 78
	goto a
a7:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto R
a1:
	d2 = m.Env.PyObject_GetAttr(m, p, bx)
	a = m.M
	R = d2
	goto a2
a3:
	bA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bA {
		goto S
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bB
	if bB != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
S:
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bC {
		h = R
		goto b
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bD
	if bD != 0 {
		h = R
		goto b
	}
	bE = R
	goto O
T:
	cd = cb
	ce = 0
	cf = cc
	goto aR
U:
	cb = 0
	cc = 81
	goto T
aM:
	bI = m.Env.PyErr_Occurred(m)
	a = m.M
	if bI == 0 {
		goto a8
	}
	d5 = m.G22
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = m.Env.PyErr_GivenExceptionMatches(m, bI, d6)
	a = m.M
	if d7 == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a8:
	bJ = Fn7158(m, ax)
	a = m.M
	if bJ == 0 {
		goto U
	}
	j = bJ
	goto I
aN:
	eb = m.Env.PyObject_GetAttr(m, d, bK)
	a = m.M
	H = eb
	goto aO
aP:
	ec = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ed = m.G12
	if ec == ed {
		goto a9
	}
	T = j
	bR = b + 64 | 4
	I = 0
	bS = -2147483645
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I
	J = Fn7155(m, T, bR, bS)
	a = m.M
	if I == 0 {
		goto v
	}
	bT = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bT {
		goto v
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bU
	if bU != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
v:
	bV = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bV {
		goto V
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bW
	if bW != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
V:
	bX = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bX {
		goto W
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bY
	if bY != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
W:
	aA = 0
	if J == aA {
		cb = aA
		cc = bM
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	ee = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[69])))
	if x == 0 {
		goto bb
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bZ {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bZ + 1
bc:
	ef = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[70])))
	b0 = m.Env.PyObject_VectorcallMethod(m, eg, b+64, int32(-2147483647), x)
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b1 {
		goto X
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b2
	if b2 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
X:
	b3 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b3 {
		goto Y
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b4
	if b4 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
Y:
	b5 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b5 {
		goto Z
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b6
	if b6 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Z:
	if b0 == 0 {
		goto bd
	}
	r = e
	s = h
	t = g
	u = b0
	goto d
a9:
	ay = *(*int32)(unsafe.Add(a, uint32(j)+8))
	az = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bN {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bN + 1
be:
	bO = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bO {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bO + 1
bf:
	bP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bP {
		goto aa
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bQ
	if bQ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aa:
	T = ay
	bR = b + 64
	I = az
	bS = 4
	goto ba
bb:
	b8 = aA
	b9 = J
	ca = 79
	goto aQ
bd:
	b7 = m.G1
	Fn7156(m, b7+15735, 79, b7+3439)
	a = m.M
	r = e
	s = h
	t = g
	u = 0
	goto d
}
func Fn7220(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aM, cV, b, am, an, cW, cX, cY, aN, cZ, aO, c0, aP, w, ao, aQ int32
	var ap, aR, O, aS, c1, c2, c3, c4, c5, z, aT, aU, aq, c6, c7, c8 int32
	var c9, ar, aV, da, as, db, A, aW, aX, dc, dd, de, aY, f, df, dg int32
	var P, at, aZ, a0, a1, a2, B, a3, a4, a5, c, Q, a6, a7, R, a8 int32
	var a9, dh, di, dj, dk, ba, S, dl, dm, dn, bb, bc, x, bd, do, be int32
	var dp, dq, dr, bf, ds, dt, bg, du, bh, bi, bj, bk, o, bl, bm, dv int32
	var dw, au, av, bn, bo, dx, T, U, C, aw, ax, g, bp, bq, ay, p int32
	var q, dy, az, br, bs, aA, bt, bu, aB, bv, dz, aC, dA, D, bw, bx int32
	var dB, dC, dD, by, h, dE, dF, V, aD, bz, bA, bB, bC, E, bD, bE int32
	var bF, dG, W, bG, bH, bI, bJ, F, dH, bK, bL, bM, bN, bO, bP, d int32
	var bQ, dI, aE, dJ, G, bR, bS, dK, dL, dM, bT, aF, n, bU, aG, dN int32
	var dO, e, bV, bW, bX, bY, dP, dQ, dR, aH, bZ, b0, aI, dS, aJ, H int32
	var b1, dT, dU, X, aK, b2, b3, b4, b5, I, r, b6, b7, dV, dW, s int32
	var b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, Y, J, K, cj, ck int32
	var cl, cm, t, cn, co, cp, i, j, k, Z, cq, cr, L, cs, ct, u int32
	var l, y, aa, cu, cv, cw, cx, cy, aL, ab, ac, cz, cA, v, ad, cB int32
	var cC, ae, cD, cE, af, cF, cG, ag, cH, cI, ah, cJ, cK, ai, cL, cM int32
	var aj, cN, cO, ak, cP, cQ, al, cR, cS, cT, N int32
	var cU, dX, dY, dZ int64
	_, _, _, _ = c5, c9, dn, dr
	aM = 0
	cV = m.G0
	b = cV - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aM
	cU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cU
	am = m.G1
	dX = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dZ
	if l3 == aM {
		goto B
	}
	an = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if an < 0 {
		goto a
	}
	if an == 0 {
		goto B
	}
	if l2 != 0 {
		goto C
	}
	cW = m.G1
	cX = Fn7196(m, l3, l1+l2<<2, b+80, b+112, 0, an, cW+61076)
	a = m.M
	if -1 < cX {
		goto ae
	}
	cY = *(*int32)(unsafe.Add(a, uint32(b)+112))
	z = cY
af:
	if z == 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aT {
		goto a
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aU
	if aU != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
a:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ai == 0 {
		goto i
	}
	cL = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cL {
		goto i
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cM
	if cM != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
i:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aj == 0 {
		goto j
	}
	cN = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cN {
		goto j
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cO
	if cO != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
j:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ak == 0 {
		goto k
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cP {
		goto k
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cQ
	if cQ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
k:
	al = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if al == 0 {
		goto l
	}
	cR = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cR {
		goto l
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cS
	if cS != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
l:
	cT = m.G1
	Fn7156(m, cT+61046, 168, cT+3439)
	a = m.M
	N = 0
e:
	m.G0 = b + 144
	return N
f:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ad == 0 {
		goto m
	}
	cB = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cB {
		goto m
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cC
	if cC != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
m:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ae == 0 {
		goto n
	}
	cD = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cD {
		goto n
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cE
	if cE != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
n:
	af = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if af == 0 {
		goto o
	}
	cF = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cF {
		goto o
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cG
	if cG != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
o:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ag == 0 {
		goto p
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cH {
		goto p
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cI
	if cI != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
p:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ah == 0 {
		N = v
		goto e
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cJ {
		N = v
		goto e
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cK
	if cK != 0 {
		N = v
		goto e
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	N = v
	goto e
D:
	cz = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cz {
		v = ac
		goto f
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cA
	if cA != 0 {
		v = ac
		goto f
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	v = ac
	goto f
b:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aa == 0 {
		goto q
	}
	cu = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cu {
		goto q
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cv
	if cv != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
q:
	if l == 0 {
		goto r
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cw {
		goto r
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cx
	if cx != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
r:
	cy = m.G1
	Fn7156(m, cy+61046, y, cy+3439)
	a = m.M
	aL = 0
	if u == aL {
		v = aL
		goto f
	}
	ab = u
	ac = aL
	goto D
c:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if Z == 0 {
		goto s
	}
	cq = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cq {
		goto s
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cr
	if cr != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
s:
	L = 0
	if i == L {
		u = j
		l = L
		y = k
		goto b
	}
	cs = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cs {
		u = j
		l = L
		y = k
		goto b
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ct
	if ct != 0 {
		u = j
		l = L
		y = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	u = j
	l = L
	y = k
	goto b
E:
	cp = 0
	i = cp
	j = cp
	k = 188
	goto c
F:
	if bb == 0 {
		d = c
		goto G
	}
	bc = 191
	x = m.Env.PyDict_New(m)
	a = m.M
	if x == 0 {
		i = R
		j = c
		k = bc
		goto c
	}
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bd
	do = m.G5
	if c != do {
		goto ag
	}
	be = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = be + 20011
	dp = m.G4
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = m.Env.PyErr_Format(m, dq, be+124562, b+64)
	a = m.M
	t = bd
d:
	cn = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cn {
		goto H
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = co
	if co != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
H:
	i = t
	j = c
	k = bc
	goto c
C:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = S + 61076
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = S + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = S + 27538
	dl = m.G15
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = m.Env.PyErr_Format(m, dm, S+124398, b+16)
	a = m.M
	goto a
ah:
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ar
	aV = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[59])))
	as = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[74])))
	db = *(*int32)(unsafe.Add(a, uint32(as)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, da, as, db)
	a = m.M
	if A == ar {
		goto ai
	}
	aW = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aW {
		f = A
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aW + 1
	f = A
I:
	df = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dg = m.G12
	if df == dg {
		goto aj
	}
	B = f
	a3 = 0
	a4 = b + 80 | 4
	a5 = -2147483644
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a3
	c = Fn7155(m, B, a4, a5)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if Q == 0 {
		goto t
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < a6 {
		goto t
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = a7
	if a7 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
t:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = R
	a8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a8 {
		goto J
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a9
	if a9 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
J:
	if c != 0 {
		goto al
	}
	i = R
	j = 0
	k = 188
	goto c
B:
	if l2 != 0 {
		goto C
	}
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aq + 61076
	c6 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c6
	c7 = m.G15
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = m.Env.PyErr_Format(m, c8, aq+109593, b)
	a = m.M
	goto a
ae:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aN != 0 {
		w = aN
		goto am
	}
	cZ = m.G17
	aO = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < aO {
		goto an
	}
	c0 = m.G17
	*(*int32)(unsafe.Add(a, uint32(c0))) = aO + 1
an:
	aP = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aP
	w = aP
am:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ao != 0 {
		goto ao
	}
	O = b + 80
u:
	aS = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(O)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aS + 61076
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c2
	c3 = m.G15
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = m.Env.PyErr_Format(m, c4, aS+109593, b+48)
	a = m.M
	z = ao
	goto af
ao:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aQ == 0 {
		O = b + 80 | 4
		goto u
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ap == 0 {
		O = b + 80 | 8
		goto u
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aR != 0 {
		goto ah
	}
	O = b + 80 | 12
	goto u
ai:
	aX = m.Env.PyErr_Occurred(m)
	a = m.M
	if aX == 0 {
		goto ap
	}
	dc = m.G22
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = m.Env.PyErr_GivenExceptionMatches(m, aX, dd)
	a = m.M
	if de == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ap:
	aY = Fn7158(m, as)
	a = m.M
	if aY == 0 {
		goto E
	}
	f = aY
	goto I
aj:
	P = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = P
	at = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aZ {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aZ + 1
aq:
	a0 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < a0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = a0 + 1
ar:
	a1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a1 {
		goto K
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a2
	if a2 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
K:
	B = at
	a3 = P
	a4 = b + 80
	a5 = 5
	goto ak
al:
	dh = m.G18
	if w == dh {
		goto L
	}
	di = m.G17
	if w == di {
		goto L
	}
	dj = m.G5
	if w != dj {
		goto as
	}
L:
	dk = m.G18
	bb = base.B2i32(w == dk)
	goto F
as:
	ba = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if 0 <= ba {
		bb = ba
		goto F
	}
	i = 0
	j = c
	k = 190
	goto c
M:
	if K == 0 {
		goto v
	}
	cj = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cj {
		goto v
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ck
	if ck != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
v:
	if J == 0 {
		t = g
		goto d
	}
	cl = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cl {
		t = g
		goto d
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cm
	if cm != 0 {
		t = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	t = g
	goto d
g:
	J = aA
	K = az
	goto M
G:
	bQ = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[59])))
	aE = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[65])))
	dJ = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, dI, aE, dJ)
	a = m.M
	if G == 0 {
		goto at
	}
	bR = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bR {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bR + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = G
	n = G
av:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d
	bU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bU {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bU + 1
aw:
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aG
	dN = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	e = m.Env.PyObject_VectorcallMethod(m, dO, b+80, int32(-2147483647), aG)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bV {
		goto N
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bW
	if bW != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
N:
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bX
	bY = 193
	if e == bX {
		u = d
		l = aG
		y = bY
		goto b
	}
	dP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dQ = m.G14
	if dP != dQ {
		goto O
	}
	dR = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, e)
	a = m.M
	if dR == 0 {
		goto O
	}
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aH {
		b0 = aH
		goto ax
	}
	bZ = aH + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bZ
	b0 = bZ
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = e
	aJ = b0
	H = e
ay:
	if 1073741823 < aJ {
		goto P
	}
	b1 = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b1
	if b1 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
P:
	dT = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dU = m.G12
	if dT == dU {
		goto az
	}
	I = n
	r = 0
	b6 = b + 84
	b7 = -2147483648
aA:
	dV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dV
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = r
	dW = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[77])))
	if s == 0 {
		Y = r
		goto w
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b8 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = b8 + 1
aB:
	b9 = m.Env.PyObject_Vectorcall(m, I, b6, b7, s)
	a = m.M
	if r == 0 {
		goto x
	}
	ca = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ca {
		goto x
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cb
	if cb != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
x:
	cc = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cc {
		goto Q
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cd
	if cd != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	ce = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ce {
		goto R
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cf
	if cf != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
R:
	cg = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cg {
		goto S
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ch
	if ch != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
S:
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ci
	if b9 != 0 {
		ab = d
		ac = b9
		goto D
	}
	Y = ci
w:
	i = Y
	j = d
	k = 193
	goto c
ag:
	bf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ds = m.G16
	dt = m.G1
	if bf == ds {
		goto aC
	}
	bg = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[78])))
	du = m.G35
	if bf != du {
		goto aD
	}
aC:
	bh = m.Env.PyDict_Size(m, c)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	if bi <= 1073741823 {
		goto aE
	}
	C = c
	aw = 1
	ax = bh
T:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = C
	if C != 0 {
		g = C
		bp = aw
		bq = ax
		goto U
	}
	t = 0
	goto d
U:
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ay
	p = ay
	q = ay
aF:
	dy = Fn7209(m, g, bq, b+136, b+140, b+132, bp)
	a = m.M
	switch dy + 1 {
	case 0:
		J = p
		K = q
		goto M
	case 1:
		goto aG
	default:
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if q == 0 {
		goto y
	}
	br = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < br {
		goto y
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bs
	if bs != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
y:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if p == 0 {
		goto z
	}
	bt = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bt {
		goto z
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bu
	if bu != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
z:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aB
	bv = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[59])))
	aC = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[79])))
	dA = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, dz, aC, dA)
	a = m.M
	if D == aB {
		goto aH
	}
	bw = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bw {
		h = D
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bw + 1
	h = D
V:
	dE = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dF = m.G12
	if dE == dF {
		goto aI
	}
	E = h
	bD = 0
	bE = -2147483646
	bF = b + 84
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bD
	dG = Fn7155(m, E, bF, bE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dG
	W = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if W == 0 {
		goto A
	}
	bG = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bG {
		goto A
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bH
	if bH != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	bI = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bI {
		goto W
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bJ
	if bJ != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
W:
	F = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if F == 0 {
		goto g
	}
	dH = m.Env.PyDict_SetItem(m, x, az, F)
	a = m.M
	if dH != 0 {
		goto g
	}
	bK = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bK {
		goto X
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bL
	if bL != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	p = aA
	q = az
	goto aF
Y:
	g = o
	bp = bk
	bq = 0
	goto U
aD:
	if bg == 0 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	bk = 0
	o = m.Env.PyObject_VectorcallMethod(m, bg, b+80, int32(-2147483647), bk)
	a = m.M
	if o != 0 {
		goto aL
	}
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bl
	t = bl
	goto d
aE:
	bj = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bi + bj
	C = c
	aw = bj
	ax = bh
	goto T
h:
	C = T
	aw = 0
	ax = U
	goto T
aK:
	dx = m.Env.PyObject_GetIter(m, c)
	a = m.M
	T = dx
	U = 0
	goto h
aL:
	bm = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dv = m.G13
	if bm == dv {
		goto Y
	}
	dw = m.G14
	if bm == dw {
		goto Y
	}
	au = m.Env.PyObject_GetIter(m, o)
	a = m.M
	av = 0
	bn = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bn {
		T = au
		U = av
		goto h
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bo
	if bo != 0 {
		T = au
		U = av
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	T = au
	U = av
	goto h
aG:
	bM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bM {
		goto Z
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bN
	if bN != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Z:
	Fn7143(m, q)
	a = m.M
	Fn7143(m, p)
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bO {
		goto aa
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bP
	if bP != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aa:
	d = x
	goto G
aH:
	bx = m.Env.PyErr_Occurred(m)
	a = m.M
	if bx == 0 {
		goto aM
	}
	dB = m.G22
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = m.Env.PyErr_GivenExceptionMatches(m, bx, dC)
	a = m.M
	if dD == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aM:
	by = Fn7158(m, aC)
	a = m.M
	if by == 0 {
		goto g
	}
	h = by
	goto V
aI:
	V = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = V
	aD = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bz {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bz + 1
aN:
	bA = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bA {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bA + 1
aO:
	bB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bB {
		goto ab
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bC
	if bC != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ab:
	E = aD
	bD = V
	bE = 3
	bF = b + 80
	goto aJ
at:
	bS = m.Env.PyErr_Occurred(m)
	a = m.M
	if bS == 0 {
		goto ac
	}
	dK = m.G22
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = m.Env.PyErr_GivenExceptionMatches(m, bS, dL)
	a = m.M
	if dM != 0 {
		goto aP
	}
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bT
	Y = bT
	goto w
ac:
	aF = Fn7158(m, aE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aF
	if aF == 0 {
		Y = R
		goto w
	}
	n = aF
	goto av
aP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ac
O:
	aI = m.Env.PySequence_List(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aI
	if aI == 0 {
		u = d
		l = e
		y = bY
		goto b
	}
	dS = *(*int32)(unsafe.Add(a, uint32(e)))
	aJ = dS
	H = aI
	goto ay
az:
	X = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(n)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < b2 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = b2 + 1
aQ:
	b3 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b3 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = b3 + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = X
	b4 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b4 {
		goto ad
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b5
	if b5 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ad:
	I = X
	r = aK
	b6 = b + 80
	b7 = 1
	goto aA
}
func Fn7593(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cX, b, a0, cY, V, a1, as, a2, at, a3, cZ, c0, au, a4, av, a5 int32
	var W, c1, c2, c3, c4, c5, a6, aw, ax, a7, c6, a8, a9, ay, w, x int32
	var c7, c8, c9, da, ba, d, c, az, bb, D, db, aA, r, dc, bc, aB int32
	var bd, aC, be, dd, aD, i, j, E, de, bf, df, dg, dh, di, bg, dj int32
	var F, aE, bh, aF, bi, bj, bk, bl, G, bm, aG, aH, aI, dk, dl, aJ int32
	var bn, dm, dn, do, dp, dq, bo, dr, ds, bp, dt, X, aK, Y, du, dv int32
	var aL, bq, dw, Z, br, dx, dy, dz, bs, dA, dB, dC, dD, k, dE, dF int32
	var dG, dH, dI, aa, bt, bu, y, dJ, dK, H, bv, ab, z, bw, dL, aM int32
	var dM, I, bx, by, dN, dO, dP, bz, e, g, bA, dQ, aN, dR, J, bB int32
	var bC, dS, dT, dU, bD, l, dV, dW, aO, aP, bE, bF, bG, bH, K, bI int32
	var bJ, A, s, bK, bL, bM, bN, dX, dY, dZ, ac, bO, d0, d1, ad, aQ int32
	var bP, bQ, bR, bS, bT, aR, bU, L, d2, d3, B, bV, bW, bX, bY, ae int32
	var aS, bZ, b0, n, b1, b2, b3, b4, b5, af, b6, b7, t, N, b8, d4 int32
	var o, h, d5, b9, d6, d7, d8, d9, ea, ca, aT, cb, aU, aV, cc, cd int32
	var aW, ce, eb, O, cf, ec, aX, cg, aY, ed, ch, ee, ef, eg, eh, ei int32
	var ej, ek, el, em, en, eo, ag, u, P, ep, eq, Q, ci, cj, ck, er int32
	var es, R, cl, cm, C, cn, co, f, p, cp, ah, cq, cr, cs, ct, cu int32
	var cv, ai, cw, cx, aj, cy, cz, ak, cA, cB, cC, cD, cE, aZ, cF, cG int32
	var cH, al, cI, cJ, cK, cL, cM, cN, am, an, cO, cP, q, v, ao, cQ int32
	var cR, S, ap, et, eu, ev, aq, cS, cT, ar, cU, cV, cW, T, U int32
	var ew int64
	var ex, ey float64
	_, _ = c3, ev
	cX = m.G0
	b = cX - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	a0 = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cY
	ew = *(*int64)(unsafe.Add(a, uint32(a0)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ew
	if l3 == 0 {
		goto F
	}
	V = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if V < 0 {
		goto j
	}
	if V == 0 {
		goto F
	}
	a1 = l1 + l2<<2
	switch l2 {
	case 0:
		goto aa
	case 1:
		goto G
	case 2:
		goto ab
	default:
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = W + 37937
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = W + 27538
	c1 = m.G15
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = m.Env.PyErr_Format(m, c2, W+124398, b)
	a = m.M
k:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ar == 0 {
		goto q
	}
	cU = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cU {
		goto q
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cV
	if cV != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
q:
	cW = m.G1
	Fn7462(m, cW+37906, 276, cW+1676)
	a = m.M
	T = b
	U = 0
l:
	m.G0 = T + 96
	return U
j:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aq == 0 {
		goto k
	}
	cS = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cS {
		goto k
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cT
	if cT != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	goto k
g:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ap + 37937
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ap + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ap + 27538
	et = m.G15
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = m.Env.PyErr_Format(m, eu, ap+124398, b+32)
	a = m.M
	goto j
ad:
	S = w + 2
	goto g
ae:
	S = w + 3
	goto g
m:
	d = *(*int32)(unsafe.Add(a, uint32(b)+68))
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = az
	bb = b + 76
	D = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	db = *(*int32)(unsafe.Add(a, uint32(D)+92))
	aA = db
af:
	r = *(*int32)(unsafe.Add(a, uint32(aA)))
	if r == 0 {
		goto ag
	}
	dc = m.G5
	if r != dc {
		goto ah
	}
ag:
	bc = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	if bc != 0 {
		aA = bc
		goto af
	}
	aB = 0
	aD = aB
	i = aB
	j = aB
ai:
	E = *(*int32)(unsafe.Add(a, uint32(c)+4))
	de = m.G10
	if E != de {
		goto aj
	}
	bf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	df = m.G10
	if bf != df {
		goto ak
	}
	ex = *(*float64)(unsafe.Add(a, uint32(c)+8))
	ey = *(*float64)(unsafe.Add(a, uint32(d)+8))
	if base.F64_ge(ex, ey) != 0 {
		goto a
	}
r:
	bw = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[82])))
	aM = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[83])))
	dM = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, dL, aM, dM)
	a = m.M
	if I == 0 {
		goto al
	}
	bx = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bx {
		e = I
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bx + 1
	e = I
H:
	g = m.Env.PyDict_New(m)
	a = m.M
	if g == 0 {
		goto c
	}
	bA = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[82])))
	aN = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[84])))
	dR = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, dQ, aN, dR)
	a = m.M
	if J == 0 {
		goto am
	}
	bB = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bB {
		l = J
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bB + 1
	l = J
I:
	dV = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dW = m.G12
	if dV == dW {
		goto an
	}
	K = l
	bI = bb
	bJ = -2147483647
	A = 0
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	s = Fn7459(m, K, bI, bJ)
	a = m.M
	if A == 0 {
		goto s
	}
	bK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bK {
		goto s
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bL
	if bL != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
s:
	bM = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bM {
		goto J
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bN
	if bN != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
J:
	if s == 0 {
		goto c
	}
	dX = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[85])))
	dZ = m.Env.PyDict_SetItem(m, g, dY, s)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if dZ < 0 {
		goto ap
	}
	if 1073741823 < ac {
		goto K
	}
	bO = ac + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bO
	if bO != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
K:
	d0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d1 = m.G12
	if d0 == d1 {
		goto aq
	}
	bT = -2147483646
	aR = 0
	bU = bb
	L = e
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aR
	d2 = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d3
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	B = Fn7459(m, L, bU, bT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = B
	Fn7445(m, aR)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bV {
		goto L
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bW
	if bW != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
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
	ae = 279
	if B == 0 {
		n = ae
		goto b
	}
	aS = 0
	Fn7495(m, B, aS, aS, aS)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bZ {
		n = ae
		goto b
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = b0
	if b0 != 0 {
		n = ae
		goto b
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	n = ae
b:
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b1
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b1
	t = n
n:
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N
	b8 = *(*int32)(unsafe.Add(a, uint32(D)+88))
	d4 = m.G15
	if b8 == N {
		f = N
		p = t
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	h = *(*int32)(unsafe.Add(a, uint32(d4)))
	if o == h {
		goto as
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(d5)+84))
	if b9&67108864 == 0 {
		goto at
	}
	d6 = Fn7559(m, o, h)
	a = m.M
	aX = d6
N:
	if aX == 0 {
		f = N
		p = t
		goto d
	}
as:
	cg = m.G1
	Fn7462(m, cg+37906, t, cg+1676)
	a = m.M
	Fn7560(m, D, b+92, b+88, b+84)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ed = m.G27
	if aY != ed {
		goto au
	}
	ch = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ch {
		u = c
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ch + 1
	u = c
O:
	P = 282
	ep = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[87])))
	Q = m.Env.PyUnicode_Concat(m, eq, u)
	a = m.M
	if Q != 0 {
		goto av
	}
	f = u
	p = P
d:
	cp = *(*int32)(unsafe.Add(a, uint32(D)+92))
	ah = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = aD
	if ah == 0 {
		goto t
	}
	cq = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cq {
		goto t
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cr
	if cr != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
t:
	if i == 0 {
		goto u
	}
	cs = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cs {
		goto u
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ct
	if ct != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	if j == 0 {
		goto v
	}
	cu = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cu {
		goto v
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cv
	if cv != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ai == 0 {
		goto w
	}
	cw = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cw {
		goto w
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cx
	if cx != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
w:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aj == 0 {
		goto x
	}
	cy = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cy {
		goto x
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cz
	if cz != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
x:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ak == 0 {
		goto y
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cA {
		goto y
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cB
	if cB != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
y:
	if f == 0 {
		goto z
	}
	cC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cC {
		goto z
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cD
	if cD != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	cE = m.G1
	Fn7462(m, cE+37906, p, cE+1676)
	a = m.M
	aZ = 0
	cF = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cF == aZ {
		q = b
		v = aZ
		goto A
	}
	am = cF
	an = aZ
aw:
	cO = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cO {
		q = b
		v = an
		goto A
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cP
	if cP != 0 {
		q = b
		v = an
		goto A
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	q = b
	v = an
A:
	ao = *(*int32)(unsafe.Add(a, uint32(q)+68))
	if ao == 0 {
		T = q
		U = v
		goto l
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cQ {
		T = q
		U = v
		goto l
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cR
	if cR != 0 {
		T = q
		U = v
		goto l
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	T = q
	U = v
	goto l
P:
	a6 = (2 - l2) & 3
	if a6 == 0 {
		ay = l2
		goto ax
	}
	aw = l2
	ax = b + 64 + l2<<2
	a7 = a6
ay:
	c6 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if c6 == 0 {
		S = aw
		goto g
	}
	a8 = aw + 1
	a9 = a7 + -1
	if a9 != 0 {
		aw = a8
		ax = ax + 4
		a7 = a9
		goto ay
	}
	ay = a8
ax:
	if uint32(l2+1) < 3 {
		goto m
	}
	w = ay
	x = b + 64 + ay<<2
az:
	c7 = *(*int32)(unsafe.Add(a, uint32(x)))
	if c7 == 0 {
		S = w
		goto g
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(x+4)))
	if c8 != 0 {
		goto aA
	}
	S = w + 1
	goto g
aa:
	c4 = m.G1
	c5 = Fn7553(m, l3, a1, b+72, b+64, l2, V, c4+37937)
	a = m.M
	if c5 < 0 {
		goto j
	}
	goto P
F:
	if l2 != 2 {
		goto ac
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < a4 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = a4 + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = au
	av = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < a5 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = a5 + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = av
	goto m
G:
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < a3 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = a3 + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	cZ = m.G1
	c0 = Fn7553(m, l3, a1, b+72, b+64, l2, V, cZ+37937)
	a = m.M
	if c0 < 0 {
		goto j
	}
	if 1 < uint32(l2) {
		goto m
	}
	goto P
ab:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < a2 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = a2 + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = as
	goto G
aA:
	c9 = *(*int32)(unsafe.Add(a, uint32(x+8)))
	if c9 == 0 {
		goto ad
	}
	da = *(*int32)(unsafe.Add(a, uint32(x+12)))
	if da == 0 {
		goto ae
	}
	ba = w + 4
	if ba != 2 {
		w = ba
		x = x + 16
		goto az
	}
	goto m
ah:
	bd = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bd {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bd + 1
aF:
	aC = *(*int32)(unsafe.Add(a, uint32(r)+4))
	be = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < be {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = be + 1
aG:
	dd = m.Env.PyException_GetTraceback(m, r)
	a = m.M
	aD = r
	i = aC
	j = dd
	goto ai
a:
	cG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cG {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cG + 1
aH:
	cH = *(*int32)(unsafe.Add(a, uint32(D)+92))
	al = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = aD
	if al == 0 {
		goto B
	}
	cI = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cI {
		goto B
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cJ
	if cJ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
B:
	if i == 0 {
		goto C
	}
	cK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cK {
		goto C
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cL
	if cL != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	if j == 0 {
		goto D
	}
	cM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cM {
		goto D
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cN
	if cN != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
D:
	am = c
	an = c
	goto aw
c:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	b3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b3 {
		goto Q
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b4
	if b4 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Q:
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b5
	af = 279
	if g == b5 {
		t = af
		goto n
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b6 {
		t = af
		goto n
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b7
	if b7 != 0 {
		t = af
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	t = af
	goto n
ap:
	if 1073741823 < ac {
		goto c
	}
	b2 = ac + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b2
	if b2 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto c
e:
	if z != 0 {
		goto a
	}
	goto r
o:
	z = int32(uint32(ab^-1) >> 31)
	goto e
E:
	if H == 0 {
		goto a
	}
	if F&2 != 0 {
		goto aI
	}
	bv = H
aJ:
	ab = bv
	goto o
aK:
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	H = dJ - dK
	goto E
R:
	z = int32(uint32(bo^-1) >> 31)
	goto e
h:
	if 0 <= y {
		z = y
		goto e
	}
	n = 278
	goto b
f:
	k = m.Env.PyObject_RichCompare(m, c, d, int32(5))
	a = m.M
	if k != 0 {
		goto aL
	}
	n = 278
	goto b
aj:
	di = m.G26
	if E != di {
		goto aM
	}
	if c == d {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dj = m.G26
	if bg != dj {
		goto aN
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if F != aE {
		goto aO
	}
	G = int32(uint32(F) >> 3)
aP:
	if G == 0 {
		goto a
	}
	if G == 1 {
		goto aK
	}
	bm = G<<2 + 8
	aG = G
	aH = c + bm
	aI = d + bm
aQ:
	dk = *(*int32)(unsafe.Add(a, uint32(aH)))
	dl = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = dk - dl
	if uint32(aG) < 2 {
		H = aJ
		goto E
	}
	bn = -4
	if aJ == 0 {
		aG = aG + -1
		aH = aH + bn
		aI = aI + bn
		goto aQ
	}
	H = aJ
	goto E
ak:
	dg = m.G26
	if bf != dg {
		goto f
	}
	dh = Fn7594(m, c, d)
	a = m.M
	y = dh
	goto h
aM:
	do = m.G27
	if E != do {
		goto aR
	}
	if c == d {
		goto a
	}
	dp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dq = m.G27
	if dp != dq {
		goto f
	}
	bo = m.Env.PyUnicode_Compare(m, c, d)
	a = m.M
	if bo != -1 {
		goto R
	}
	dr = m.Env.PyErr_Occurred(m)
	a = m.M
	if dr == 0 {
		goto R
	}
	n = 278
	goto b
aN:
	dm = m.G10
	if bg != dm {
		goto f
	}
	dn = Fn7595(m, c, d)
	a = m.M
	y = dn
	goto h
aO:
	bh = 3
	aF = F & bh
	bi = aE & bh
	if !(uint32(aF) <= uint32(bi)) {
		ab = -1
		goto o
	}
	if !(uint32(bi) <= uint32(aF)) {
		ab = 1
		goto o
	}
	bj = 3
	bk = int32(uint32(F) >> (uint(bj) % 32))
	bl = (bk - int32(uint32(aE)>>(uint(bj)%32))) * (1 - aF)
	if bl != 0 {
		ab = bl
		goto o
	}
	G = bk
	goto aP
aR:
	ds = m.G31
	if E != ds {
		goto aS
	}
	if c == d {
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dt = m.G31
	if bp != dt {
		goto aT
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if X < aK {
		goto aU
	}
	Y = aK
aV:
	if Y != 0 {
		goto aW
	}
	if X != 0 {
		goto a
	}
	goto r
aS:
	dz = m.G32
	if E != dz {
		goto f
	}
	if c == d {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dA = m.G32
	if bs != dA {
		goto aX
	}
	dB = Fn7597(m, c, d)
	a = m.M
	z = dB
	goto e
aT:
	dx = m.G32
	if bp != dx {
		goto f
	}
	dy = Fn7596(m, c, d)
	a = m.M
	z = dy
	goto e
aW:
	du = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	aL = du - dv
	if Y < 2 {
		Z = aL
		goto S
	}
	if aL != 0 {
		Z = aL
		goto S
	}
	bq = 16
	dw = m.Env.Memcmp(m, c+bq, d+bq, Y)
	a = m.M
	Z = dw
S:
	if Z != 0 {
		goto aY
	}
	br = X - aK
aZ:
	if br <= -1 {
		goto r
	}
	goto a
aU:
	Y = X
	goto aV
aY:
	br = Z
	goto aZ
aX:
	dC = m.G31
	if bs != dC {
		goto f
	}
	dD = Fn7598(m, c, d)
	a = m.M
	z = dD
	goto e
aL:
	dE = m.G18
	if k == dE {
		goto T
	}
	dF = m.G17
	if k == dF {
		goto T
	}
	dG = m.G5
	if k != dG {
		goto a0
	}
T:
	dH = m.G18
	aa = base.B2i32(k == dH)
a1:
	bt = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bt {
		y = aa
		goto h
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bu
	if bu != 0 {
		y = aa
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	y = aa
	goto h
a0:
	dI = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	aa = dI
	goto a1
aI:
	bv = 0 - H
	goto aJ
al:
	by = m.Env.PyErr_Occurred(m)
	a = m.M
	if by == 0 {
		goto U
	}
	dN = m.G22
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = m.Env.PyErr_GivenExceptionMatches(m, by, dO)
	a = m.M
	if dP != 0 {
		goto a2
	}
	n = 279
	goto b
U:
	bz = Fn7469(m, aM)
	a = m.M
	if bz != 0 {
		e = bz
		goto H
	}
	n = 279
	goto b
a2:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto U
am:
	bC = m.Env.PyErr_Occurred(m)
	a = m.M
	if bC == 0 {
		goto a3
	}
	dS = m.G22
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = m.Env.PyErr_GivenExceptionMatches(m, bC, dT)
	a = m.M
	if dU == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a3:
	bD = Fn7469(m, aN)
	a = m.M
	if bD == 0 {
		goto c
	}
	l = bD
	goto I
an:
	aO = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bE {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bE + 1
a4:
	bF = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bF {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bF + 1
a5:
	bG = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bG {
		goto V
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bH
	if bH != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
V:
	K = aO
	bI = b + 72
	bJ = 2
	A = aP
	goto ao
aq:
	ad = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bP {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bP + 1
a6:
	bQ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bQ {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bQ + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ad
	bR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bR {
		goto W
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bS
	if bS != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
W:
	bT = 3
	aR = aQ
	bU = b + 72
	L = ad
	goto ar
at:
	d7 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)+84))
	if -1 < d8 {
		goto p
	}
	if -1 < b9 {
		goto p
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(o)+84))
	if d9&1073741824 == 0 {
		goto p
	}
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if ea&64 == 0 {
		goto p
	}
	ca = 1
	if o == h {
		O = ca
		goto i
	}
	aT = *(*int32)(unsafe.Add(a, uint32(o)+172))
	if aT == 0 {
		goto a8
	}
	cb = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	if 1 <= cb {
		goto a9
	}
	cf = 0
ba:
	aX = cf
	goto N
p:
	ec = m.Env.PyErr_GivenExceptionMatches(m, o, h)
	a = m.M
	aX = ec
	goto N
i:
	cf = O
	goto ba
a8:
	aW = o
bb:
	if aW == 0 {
		goto bc
	}
	ce = *(*int32)(unsafe.Add(a, uint32(aW)+128))
	if ce != h {
		aW = ce
		goto bb
	}
	O = ca
	goto i
a9:
	aU = aT + 16
	aV = cb + -1
bd:
	cc = *(*int32)(unsafe.Add(a, uint32(aU)))
	cd = base.B2i32(cc == h)
	if cc == h {
		O = cd
		goto i
	}
	if aV != 0 {
		aU = aU + 4
		aV = aV + -1
		goto bd
	}
	O = cd
	goto i
bc:
	eb = m.G24
	O = base.B2i32(h == eb)
	goto i
au:
	ee = m.G26
	if aY != ee {
		goto be
	}
	ef = m.G26
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+44))
	eh = m.T0[eg].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	ag = eh
X:
	if ag == 0 {
		f = N
		p = 282
		goto d
	}
	u = ag
	goto O
be:
	ei = m.G10
	if aY == ei {
		ej = m.G10
		ek = *(*int32)(unsafe.Add(a, uint32(ej)+44))
		el = m.T0[ek].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		ag = el
		goto X
	}
	em = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[88])))
	eo = m.Env.PyObject_Format(m, c, en)
	a = m.M
	ag = eo
	goto X
av:
	ci = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ci {
		goto Y
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cj
	if cj != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
Y:
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ck
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Q
	er = m.G15
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	R = Fn7459(m, es, b+76, -2147483647)
	a = m.M
	cl = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cl {
		goto Z
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cm
	if cm != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
Z:
	if R == 0 {
		f = ck
		p = P
		goto d
	}
	C = 0
	Fn7495(m, R, C, C, C)
	a = m.M
	cn = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cn {
		f = C
		p = P
		goto d
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = co
	if co != 0 {
		f = C
		p = P
		goto d
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	f = C
	p = P
	goto d
}
func Fn8032(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cA, b, aD, cB, af, ag, aE, cC, cD, aF, cE, aG, cF, aH, ah, cG int32
	var P, cH, cI, cJ, Q, aI, aJ, ai, aK, cK, aL, cL, aM, s, c, j int32
	var cM, aN, cN, aO, cO, R, cP, cQ, cR, S, aP, aQ, aR, cS, k, aS int32
	var aT, cT, aU, cU, aV, cV, cW, t, T, aW, aX, aY, cX, aZ, cY, aj int32
	var cZ, H, a0, a1, c0, c1, c2, ak, al, a2, a3, am, c3, c4, an, a4 int32
	var a5, a6, ao, a7, o, h, a8, ap, c5, z, c6, a9, c7, ba, c8, c9 int32
	var da, bb, bc, bd, be, db, dc, dd, de, df, dg, dh, p, bf, bg, bh int32
	var aq, di, dj, A, bi, bj, dk, dl, U, ar, bk, bl, bm, bn, I, B int32
	var bo, bp, d, bq, br, bs, bt, bu, bv, bw, bx, dm, C, dn, as, u int32
	var do, by, at, bz, au, bA, dp, V, v, w, bB, dq, av, dr, J, bC int32
	var bD, ds, dt, du, bE, aw, bF, l, bG, bH, bI, bJ, dv, dw, dx, dy int32
	var q, bK, bL, bM, W, ax, bN, bO, bP, bQ, bR, bS, ay, X, dz, dA int32
	var dB, dC, bT, i, bU, dD, dE, dF, dG, bV, bW, bX, bY, dH, dI, bZ int32
	var b0, b1, b2, b3, az, b4, b5, aA, b6, b7, b8, b9, ca, dJ, dK, Y int32
	var dL, dM, K, cb, cc, cd, D, Z, ce, cf, dN, dO, dP, dQ, dR, dS int32
	var E, cg, ch, L, N, aa, ci, cj, ck, cl, cm, e, f, g, ab, cn int32
	var co, n, F, G, ac, cp, cq, cr, cs, ct, aB, aC, x, y, cu, cv int32
	var r, ad, cw, cx, ae, cy, cz, O int32
	var dT int64
	_, _ = cJ, cR
	cA = m.G0
	b = cA - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aD = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cB
	dT = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dT
	if l3 == 0 {
		goto q
	}
	af = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if af < 0 {
		goto h
	}
	if af == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto T
	default:
	}
U:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 71338
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R + 124857
	cP = m.G15
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = m.Env.PyErr_Format(m, cQ, R+124398, b)
	a = m.M
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if S == 0 {
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aP {
		goto i
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = aQ
	if aQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
i:
	aR = m.G1
	Fn7895(m, aR+71284, 113, aR+2740)
	a = m.M
	O = 0
e:
	m.G0 = b + 112
	return O
s:
	aS = 0
	aT = 127
	if k != 0 {
		goto V
	}
	e = aS
	f = 0
	g = aT
a:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ab == 0 {
		n = e
		F = f
		G = g
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cn {
		n = e
		F = f
		G = g
		goto b
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = co
	if co != 0 {
		n = e
		F = f
		G = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	n = e
	F = f
	G = g
b:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ac == 0 {
		goto j
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cp {
		goto j
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cq
	if cq != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
j:
	if n == 0 {
		goto k
	}
	cr = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cr {
		goto k
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cs
	if cs != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	ct = m.G1
	Fn7895(m, ct+71284, G, ct+2740)
	a = m.M
	aB = 0
	aC = F
W:
	if aC == 0 {
		r = aB
		goto f
	}
	x = aB
	y = aC
g:
	cu = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cu {
		r = x
		goto f
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cv
	if cv != 0 {
		r = x
		goto f
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	r = x
f:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ad == 0 {
		goto l
	}
	cw = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cw {
		goto l
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cx
	if cx != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
l:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ae == 0 {
		O = r
		goto e
	}
	cy = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cy {
		O = r
		goto e
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cz
	if cz != 0 {
		O = r
		goto e
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	O = r
	goto e
X:
	cS = m.Env.PyObject_GetAttr(m, c, aN)
	a = m.M
	k = cS
	goto s
m:
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	cM = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[91])))
	cN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(cN)+72))
	if aO == j {
		goto X
	}
	cO = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, c, aN)
	a = m.M
	k = cO
	goto s
q:
	if l2 != 1 {
		goto U
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aK {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aK + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ai
	cK = m.G17
	aL = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < aL {
		goto Z
	}
	cL = m.G17
	*(*int32)(unsafe.Add(a, uint32(cL))) = aL + 1
Z:
	aM = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aM
	s = aM
	goto m
h:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Q == 0 {
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aI {
		goto d
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = aJ
	if aJ != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto d
r:
	cC = m.G1
	cD = Fn8023(m, l3, l1+l2<<2, b+64, b+56, l2, af, cC+71338)
	a = m.M
	if cD < 0 {
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aF != 0 {
		ah = aF
		goto aa
	}
	cE = m.G17
	aG = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < aG {
		goto ab
	}
	cF = m.G17
	*(*int32)(unsafe.Add(a, uint32(cF))) = aG + 1
ab:
	aH = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aH
	ah = aH
aa:
	if l2 != 0 {
		s = ah
		goto m
	}
	cG = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if cG != 0 {
		s = ah
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = P + 71338
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = P + 124857
	cH = m.G15
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = m.Env.PyErr_Format(m, cI, P+124398, b+32)
	a = m.M
	goto h
T:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aE {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aE + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ag
	goto r
V:
	cT = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[92])))
	cU = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(cU)+72))
	if aV == 0 {
		goto ad
	}
	cV = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, k, aU)
	a = m.M
	t = cV
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = t
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	if t == 0 {
		goto af
	}
	if 1073741823 < T {
		goto t
	}
	aW = T + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aW
	if aW != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
t:
	aX = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aX {
		goto u
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aY
	if aY != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	cX = m.G5
	if t != cX {
		goto ag
	}
	aZ = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[93])))
	aj = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[94])))
	cZ = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, cY, aj, cZ)
	a = m.M
	if H == 0 {
		goto ah
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = a0 + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
	o = H
aj:
	h = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = h
	a8 = 0
	ap = 128
	if h != 0 {
		goto ak
	}
	e = a8
	f = 0
	g = ap
	goto a
ad:
	cW = m.Env.PyObject_GetAttr(m, k, aU)
	a = m.M
	t = cW
	goto ae
v:
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
	e = 0
	f = cl
	g = cm
	goto a
af:
	if T <= 1073741823 {
		goto al
	}
	e = aS
	f = 0
	g = aT
	goto a
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a3 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a3 + 1
am:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = am
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	an = m.Env.PyObject_VectorcallMethod(m, c4, b+64, int32(-2147483647), am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = an
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a4 {
		goto w
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	if a5 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	if an != 0 {
		r = an
		goto f
	}
	e = am
	f = 0
	g = 137
	goto a
ah:
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 == 0 {
		goto x
	}
	c0 = m.G22
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = m.Env.PyErr_GivenExceptionMatches(m, a1, c1)
	a = m.M
	if c2 != 0 {
		goto an
	}
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ak
	n = ak
	F = ak
	G = 128
	goto b
x:
	al = Fn7900(m, aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = al
	if al != 0 {
		o = al
		goto aj
	}
	a2 = 0
	n = a2
	F = a2
	G = 128
	goto b
an:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
al:
	a6 = T + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a6
	ao = 0
	a7 = 127
	if a6 != 0 {
		e = ao
		f = ao
		g = a7
		goto a
	}
	ck = k
	cl = ao
	cm = a7
	goto v
ak:
	c5 = m.G26
	z = *(*int32)(unsafe.Add(a, uint32(c5)))
	if z < 1073741824 {
		goto ao
	}
	c6 = m.G26
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = c6
ap:
	c7 = m.G26
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = c7
y:
	c9 = m.G26
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = c9
	da = m.G13
	bb = *(*int32)(unsafe.Add(a, uint32(da)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+52))
	bd = *(*int32)(unsafe.Add(a, uint32(bb)+56))
	if bd == 0 {
		goto z
	}
	be = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	if be == 0 {
		goto z
	}
	db = m.G13
	dc = m.T0[be].(func(*base.Module, int32, int32) int32)(m, db, h)
	a = m.M
	p = dc
A:
	if p != 0 {
		goto aq
	}
	e = a8
	f = 0
	g = ap
	goto a
ar:
	ba = m.G26
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = ba
	*(*int32)(unsafe.Add(a, uint32(ba))) = z + 2
	if 1073741821 < z {
		goto y
	}
	c8 = m.G26
	*(*int32)(unsafe.Add(a, uint32(c8))) = z + 3
	goto y
ao:
	a9 = m.G26
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = a9
	*(*int32)(unsafe.Add(a, uint32(a9))) = z + 1
	if z != 1073741823 {
		goto ar
	}
	goto ap
z:
	if bc == 0 {
		goto as
	}
	dd = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	if dd != 0 {
		de = m.G13
		df = Fn7898(m, de, h)
		a = m.M
		p = df
		goto A
	}
as:
	dg = m.G13
	dh = Fn7899(m, dg, h)
	a = m.M
	p = dh
	goto A
aq:
	bf = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bf {
		goto B
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bg
	if bg != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
B:
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bh {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bh + 1
at:
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aq
	di = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	A = m.Env.PyObject_VectorcallMethod(m, dj, b+64, int32(-2147483647), aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = A
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bi {
		goto C
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bj
	if bj != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	if A == 0 {
		e = p
		f = aq
		g = ap
		goto a
	}
	dk = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dl = m.G12
	if dk == dl {
		goto au
	}
	I = o
	B = 0
	bo = b + 68
	bp = -2147483646
av:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	d = Fn7888(m, I, bo, bp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d
	if B == 0 {
		goto n
	}
	bq = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bq {
		goto n
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = br
	if br != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
n:
	bs = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bs {
		goto D
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bt
	if bt != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
D:
	bu = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bu {
		goto E
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bv
	if bv != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	bw = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bw {
		goto F
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bx
	if bx != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if d != 0 {
		goto aw
	}
	dm = *(*int32)(unsafe.Add(a, uint32(b)+108))
	L = dm
	N = 128
ax:
	aa = 0
	if L == aa {
		e = aa
		f = d
		g = N
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ci {
		e = aa
		f = d
		g = N
		goto a
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cj
	if cj != 0 {
		e = aa
		f = d
		g = N
		goto a
	}
	ck = L
	cl = d
	cm = N
	goto v
au:
	U = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bk {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bk + 1
ay:
	bl = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bl {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bl + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = U
	bm = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bm {
		goto G
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bn
	if bn != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
G:
	I = U
	B = ar
	bo = b + 64
	bp = 3
	goto av
aw:
	C = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dn = *(*int32)(unsafe.Add(a, uint32(C)+92))
	as = dn
aA:
	u = *(*int32)(unsafe.Add(a, uint32(as)))
	if u == 0 {
		goto aB
	}
	do = m.G5
	if u != do {
		goto aC
	}
aB:
	by = *(*int32)(unsafe.Add(a, uint32(as)+4))
	if by != 0 {
		as = by
		goto aA
	}
	at = 0
	V = at
	v = at
	w = at
aD:
	bB = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[93])))
	av = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[97])))
	dr = *(*int32)(unsafe.Add(a, uint32(av)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, dq, av, dr)
	a = m.M
	if J == 0 {
		goto aE
	}
	bC = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bC {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bC + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = J
	l = J
aG:
	bG = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+52))
	bI = *(*int32)(unsafe.Add(a, uint32(bG)+56))
	if bI == 0 {
		goto H
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	if bJ == 0 {
		goto H
	}
	dv = m.T0[bJ].(func(*base.Module, int32, int32) int32)(m, l, d)
	a = m.M
	q = dv
I:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = q
	if q != 0 {
		goto aH
	}
	ay = l
J:
	Fn7861(m, ay)
	a = m.M
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = X
	dz = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn7861(m, dz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = X
	dA = m.G36
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = Fn8033(m, C, dB)
	a = m.M
	if dC != 0 {
		goto aI
	}
	cg = X
	ch = 130
aJ:
	Fn8035(m, C, v, V, w)
	a = m.M
	L = cg
	N = ch
	goto ax
aC:
	bz = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bz {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bz + 1
aK:
	au = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bA {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bA + 1
aL:
	dp = m.Env.PyException_GetTraceback(m, u)
	a = m.M
	V = u
	v = au
	w = dp
	goto aD
aE:
	bD = m.Env.PyErr_Occurred(m)
	a = m.M
	if bD == 0 {
		goto K
	}
	ds = m.G22
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = m.Env.PyErr_GivenExceptionMatches(m, bD, dt)
	a = m.M
	if du != 0 {
		goto aM
	}
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bE
	ay = bE
	goto J
K:
	aw = Fn7900(m, av)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aw
	bF = 0
	if aw == bF {
		ay = bF
		goto J
	}
	l = aw
	goto aG
aM:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto K
H:
	if bH == 0 {
		goto aN
	}
	dw = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	if dw != 0 {
		dx = Fn7898(m, l, d)
		a = m.M
		q = dx
		goto I
	}
aN:
	dy = Fn7899(m, l, d)
	a = m.M
	q = dy
	goto I
aH:
	bK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bK {
		goto L
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bL
	if bL != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
L:
	bM = *(*int32)(unsafe.Add(a, uint32(C)+92))
	W = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = V
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ax
	if W == ax {
		goto o
	}
	bN = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bN {
		goto o
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bO
	if bO != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
o:
	if v == 0 {
		goto p
	}
	bP = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bP {
		goto p
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bQ
	if bQ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
p:
	if w == 0 {
		x = q
		y = d
		goto g
	}
	bR = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bR {
		x = q
		y = d
		goto g
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bS
	if bS != 0 {
		x = q
		y = d
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	x = q
	y = d
	goto g
aI:
	bT = m.G1
	Fn7895(m, bT+71284, 130, bT+2740)
	a = m.M
	Fn8034(m, C, b+104, b+108, b+100)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bU = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bU {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bU + 1
aO:
	dD = m.G18
	if s == dD {
		goto M
	}
	dE = m.G17
	if s == dE {
		goto M
	}
	dF = m.G5
	if s != dF {
		goto aP
	}
M:
	dG = m.G18
	bW = base.B2i32(s == dG)
aQ:
	if bW == 0 {
		goto aR
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bX {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bX + 1
aS:
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bY
	dH = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bZ = m.Env.PyObject_VectorcallMethod(m, dI, b+64, int32(-2147483647), bY)
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b0 {
		goto N
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b1
	if b1 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
N:
	if bZ != 0 {
		goto aT
	}
	D = 133
c:
	Z = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	Fn8036(m, Z, b+84, b+80, b+76)
	a = m.M
	Fn8034(m, Z, b+96, b+92, b+88)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ce {
		goto O
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cf
	if cf != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
O:
	dN = *(*int32)(unsafe.Add(a, uint32(b)+84))
	dO = *(*int32)(unsafe.Add(a, uint32(b)+80))
	dP = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn8035(m, Z, dN, dO, dP)
	a = m.M
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+96))
	dR = *(*int32)(unsafe.Add(a, uint32(b)+92))
	dS = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn7923(m, Z, dQ, dR, dS)
	a = m.M
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	cg = i
	ch = D
	goto aJ
aP:
	bV = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if 0 <= bV {
		bW = bV
		goto aQ
	}
	D = 132
	goto c
aR:
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ca
	dJ = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dK
	Y = 135
	dL = m.G9
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	K = Fn7888(m, dM, b+68, -2147483647)
	a = m.M
	if K == ca {
		D = Y
		goto c
	}
	cb = 0
	Fn7933(m, K, cb, cb, i)
	a = m.M
	cc = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cc {
		D = Y
		goto c
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cd
	if cd != 0 {
		D = Y
		goto c
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	D = Y
	goto c
aT:
	b2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b2 {
		goto P
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b3
	if b3 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	az = *(*int32)(unsafe.Add(a, uint32(b)+104))
	b4 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < b4 {
		goto Q
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = b5
	if b5 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	aA = *(*int32)(unsafe.Add(a, uint32(b)+100))
	b6 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < b6 {
		goto R
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = b7
	if b7 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	b8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b8 {
		goto S
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b9
	if b9 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	Fn8035(m, C, v, V, w)
	a = m.M
	aB = bZ
	aC = d
	goto W
}
func Fn8485(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aH, ca, b, cb, c, d, cc, cd, aI, i, j, aJ, aK, k, l, aL int32
	var ce, aM, aN, aO, cf, cg, n, aP, o, aQ, ch, aR, aS, ci, cj, ck int32
	var p, aT, cl, q, aU, cm, r, aV, cn, s, aW, co, t, aX, cp, u int32
	var aY, cq, v, aZ, cr, w, a0, cs, x, a1, ct, y, a2, cu, z, a3 int32
	var cv, A, a4, cw, B, a5, cx, C, a6, cy, D, a7, cz, E, a8, cA int32
	var F, a9, cB, G, ba, cC, H, bb, cD, I, bc, cE, J, bd, cF, K int32
	var be, cG, L, bf, cH, N, bg, cI, O, bh, cJ, P, bi, cK, Q, bj int32
	var cL, R, bk, cM, S, bl, cN, T, bm, cO, U, bn, cP, V, bo, cQ int32
	var W, bp, cR, X, bq, e, br, cS, Y, bs, cT, Z, bt, cU, aa, bu int32
	var cV, ab, bv, cW, ac, bw, cX, ad, bx, cY, ae, by, cZ, af, bz, c0 int32
	var ag, bA, c1, ah, bB, c2, ai, bC, c3, aj, bD, c4, ak, bE, c5, al int32
	var bF, c6, am, bG, c7, an, bH, c8, ao, bI, c9, ap, bJ, da, aq, bK int32
	var db, ar, bL, dc, as, bM, dd, at, bN, de, au, bO, df, av, bP, dg int32
	var aw, bQ, dh, ax, bR, di, ay, bS, dj, az, bT, dk, aA, bU, dl, aB int32
	var bV, dm, aC, bW, dn, aD, bX, do, aE, bY, bZ, f, dp, dq, dr, b0 int32
	var aF, g, b1, b2, b3, b4, ds, b5, dt, aG, h, b6, b7, du, b8, b9 int32
	_ = dr
	aH = 0
	ca = m.G0
	b = ca - 320
	m.G0 = b
	base.MemoryFill(m, b+176, aH, int32(136))
	cb = m.G1
	base.MemoryCopy(m, b+32, cb+890160, int32(140))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == aH {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if d < 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	if l2 != 0 {
		goto f
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(cc)+87)))
	if cd&4 == 0 {
		goto j
	}
	aI = l1 + l2<<2
	i = 0
k:
	j = i << 2
	aJ = *(*int32)(unsafe.Add(a, uint32(l3+16+j)))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aK == 0 {
		goto l
	}
	k = b + 176
	l = b + 32 | 4
	aL = aK
m:
	ce = *(*int32)(unsafe.Add(a, uint32(aL)))
	if ce == aJ {
		goto n
	}
	aM = 4
	aN = *(*int32)(unsafe.Add(a, uint32(l)))
	if aN != 0 {
		k = k + aM
		l = l + aM
		aL = aN
		goto m
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = 0
	aO = b + 32
	cf = m.G1
	cg = Fn8425(m, aJ, aO, aO, b+316, cf+70389)
	a = m.M
	switch cg + 1 {
	case 0:
		goto a
	default:
	case 2:
		goto o
	}
g:
	aR = i + 1
	if aR != d {
		i = aR
		goto k
	}
p:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if ck != 0 {
		goto q
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aT {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aT + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = p
q:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if cl != 0 {
		goto s
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aU {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aU + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = q
s:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if cm != 0 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aV {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aV + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = r
u:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if cn != 0 {
		goto w
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aW = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aW {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aW + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = s
w:
	co = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if co != 0 {
		goto y
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aX = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aX {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aX + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = t
y:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if cp != 0 {
		goto A
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aY = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aY {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aY + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = u
A:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if cq != 0 {
		goto C
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aZ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aZ {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aZ + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = v
C:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if cr != 0 {
		goto E
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+36))
	a0 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = a0 + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = w
E:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if cs != 0 {
		goto G
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+40))
	a1 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a1 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = a1 + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = x
G:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if ct != 0 {
		goto I
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+44))
	a2 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a2 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = a2 + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = y
I:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if cu != 0 {
		goto K
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+48))
	a3 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a3 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = a3 + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = z
K:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if cv != 0 {
		goto M
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+52))
	a4 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a4 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = a4 + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = A
M:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if cw != 0 {
		goto O
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+56))
	a5 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a5 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = a5 + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = B
O:
	cx = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if cx != 0 {
		goto Q
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+60))
	a6 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a6 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = a6 + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = C
Q:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if cy != 0 {
		goto S
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+64))
	a7 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a7 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = a7 + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = D
S:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if cz != 0 {
		goto U
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+68))
	a8 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a8 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = a8 + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = E
U:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if cA != 0 {
		goto W
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+72))
	a9 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a9 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = a9 + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = F
W:
	cB = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if cB != 0 {
		goto Y
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+76))
	ba = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ba {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ba + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = G
Y:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if cC != 0 {
		goto aa
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+80))
	bb = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bb {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bb + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = H
aa:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if cD != 0 {
		goto ac
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+84))
	bc = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bc {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bc + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = I
ac:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if cE != 0 {
		goto ae
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+88))
	bd = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bd {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bd + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = J
ae:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if cF != 0 {
		goto ag
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+92))
	be = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < be {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = be + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = K
ag:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if cG != 0 {
		goto ai
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+96))
	bf = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bf {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bf + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = L
ai:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if cH != 0 {
		goto ak
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+100))
	bg = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bg {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bg + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = N
ak:
	cI = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if cI != 0 {
		goto am
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+104))
	bh = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bh {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bh + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = O
am:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if cJ != 0 {
		goto ao
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+108))
	bi = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bi {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bi + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = P
ao:
	cK = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if cK != 0 {
		goto aq
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+112))
	bj = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bj {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bj + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = Q
aq:
	cL = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if cL != 0 {
		goto as
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+116))
	bk = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bk {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bk + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = R
as:
	cM = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if cM != 0 {
		goto au
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+120))
	bl = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bl {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bl + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = S
au:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if cN != 0 {
		goto aw
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+124))
	bm = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bm {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bm + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = T
aw:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if cO != 0 {
		goto ay
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+128))
	bn = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bn {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bn + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = U
ay:
	cP = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if cP != 0 {
		goto aA
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+132))
	bo = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bo {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bo + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = V
aA:
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if cQ != 0 {
		goto aC
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+136))
	bp = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bp {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bp + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = W
aC:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if cR != 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+140))
	bq = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bq {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bq + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = X
b:
	ds = m.G5
	b5 = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < b5 {
		goto aF
	}
	dt = m.G5
	*(*int32)(unsafe.Add(a, uint32(dt))) = b5 + 1
aF:
	aG = 0
aG:
	h = *(*int32)(unsafe.Add(a, uint32(b+176+aG)))
	if h == 0 {
		goto c
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b6 {
		goto c
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b7
	if b7 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
c:
	du = m.G5
	b8 = aG + 4
	if b8 != 136 {
		aG = b8
		goto aG
	}
	b9 = du
aH:
	m.G0 = b + 320
	return b9
h:
	aF = b0
aI:
	g = *(*int32)(unsafe.Add(a, uint32(b+176+aF)))
	if g == 0 {
		goto d
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b1 {
		goto d
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b2
	if b2 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
d:
	b3 = aF + 4
	if b3 != 136 {
		aF = b3
		goto aI
	}
	b4 = m.G1
	Fn8298(m, b4+70348, 1288, b4+2515)
	a = m.M
	b9 = 0
	goto aH
a:
	b0 = 0
	goto h
f:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bZ
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 70389
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f + 27538
	dp = m.G15
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = m.Env.PyErr_Format(m, dq, f+124398, b)
	a = m.M
	b0 = bZ
	goto h
e:
	if l2 != 0 {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	br = *(*int32)(unsafe.Add(a, uint32(e)))
	if br < 1073741824 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = e
i:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bs {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bs + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = Y
aL:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if cT != 0 {
		goto aM
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bt {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bt + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = Z
aM:
	cU = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if cU != 0 {
		goto aO
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bu = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bu {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bu + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aa
aO:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if cV != 0 {
		goto aQ
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bv = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bv {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bv + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ab
aQ:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if cW != 0 {
		goto aS
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bw = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bw {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bw + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ac
aS:
	cX = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if cX != 0 {
		goto aU
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bx = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bx {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bx + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ad
aU:
	cY = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if cY != 0 {
		goto aW
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+36))
	by = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < by {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = by + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ae
aW:
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if cZ != 0 {
		goto aY
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bz = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bz {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bz + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = af
aY:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if c0 != 0 {
		goto a0
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bA = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bA {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bA + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ag
a0:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if c1 != 0 {
		goto a2
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bB = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bB {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bB + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ah
a2:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if c2 != 0 {
		goto a4
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bC = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bC {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bC + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ai
a4:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if c3 != 0 {
		goto a6
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bD = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bD {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bD + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = aj
a6:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if c4 != 0 {
		goto a8
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bE = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bE {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bE + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = ak
a8:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if c5 != 0 {
		goto ba
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bF = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bF {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bF + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = al
ba:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if c6 != 0 {
		goto bc
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+68))
	bG = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bG {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bG + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = am
bc:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if c7 != 0 {
		goto be
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+72))
	bH = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bH {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bH + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = an
be:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if c8 != 0 {
		goto bg
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+76))
	bI = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bI {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bI + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ao
bg:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if c9 != 0 {
		goto bi
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+80))
	bJ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bJ {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bJ + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ap
bi:
	da = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if da != 0 {
		goto bk
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+84))
	bK = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bK {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bK + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = aq
bk:
	db = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if db != 0 {
		goto bm
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+88))
	bL = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bL {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bL + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ar
bm:
	dc = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if dc != 0 {
		goto bo
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+92))
	bM = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bM {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bM + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = as
bo:
	dd = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if dd != 0 {
		goto bq
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+96))
	bN = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bN {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bN + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = at
bq:
	de = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if de != 0 {
		goto bs
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+100))
	bO = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bO {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bO + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = au
bs:
	df = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if df != 0 {
		goto bu
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+104))
	bP = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bP {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bP + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = av
bu:
	dg = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if dg != 0 {
		goto bw
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+108))
	bQ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bQ {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bQ + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = aw
bw:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if dh != 0 {
		goto by
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+112))
	bR = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bR {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bR + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = ax
by:
	di = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if di != 0 {
		goto bA
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+116))
	bS = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bS {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bS + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = ay
bA:
	dj = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if dj != 0 {
		goto bC
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+120))
	bT = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bT {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bT + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = az
bC:
	dk = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if dk != 0 {
		goto bE
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+124))
	bU = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bU {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bU + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = aA
bE:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if dl != 0 {
		goto bG
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+128))
	bV = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bV {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bV + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = aB
bG:
	dm = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if dm != 0 {
		goto bI
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+132))
	bW = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bW {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bW + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = aC
bI:
	dn = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if dn != 0 {
		goto bK
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+136))
	bX = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bX {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bX + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = aD
bK:
	do = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if do != 0 {
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+140))
	bY = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bY {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bY + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = aE
	goto b
j:
	aS = 0
	ci = m.G1
	cj = Fn8427(m, l3, b+32, b+176, aS, d, ci+70389, 1)
	a = m.M
	if cj < aS {
		goto a
	}
	goto p
o:
	o = *(*int32)(unsafe.Add(a, uint32(aI+j)))
	aQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aQ {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aQ + 1
bN:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+316))
	*(*int32)(unsafe.Add(a, uint32(b+176+ch<<2))) = o
	goto g
n:
	n = *(*int32)(unsafe.Add(a, uint32(aI+j)))
	aP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aP {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aP + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(k))) = n
	goto g
aJ:
	*(*int32)(unsafe.Add(a, uint32(e))) = br + 1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = e
	cS = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if cS != 0 {
		goto aL
	}
	goto i
	goto i
}
func Fn9044(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cJ, b, aH, cK, Z, aI, aq, aJ, ar, aK, cL, cM, as, aL, at, aM int32
	var aa, cN, cO, cP, cQ, cR, aN, au, av, aO, cS, aP, aQ, aw, D, E int32
	var cT, cU, cV, cW, aR, cX, aS, ax, c, cY, aT, cZ, c0, ab, aU, e int32
	var ay, aV, c1, aW, c2, aX, c3, c4, n, aY, aZ, c5, c6, f, a0, az int32
	var a1, a2, a3, aA, c7, c8, a4, c9, a5, da, db, p, a6, a7, a8, a9 int32
	var ba, dc, dd, de, df, q, bb, bc, bd, be, F, bf, dg, dh, di, ac int32
	var bg, bh, bi, dj, dk, aB, d, bj, bk, dl, dm, bl, dn, bm, do, dp int32
	var y, dq, bn, dr, bo, bp, ds, bq, dt, br, du, dv, z, dw, bs, dx int32
	var bt, bu, bv, dy, aC, dz, O, bw, bx, dA, dB, dC, dD, dE, by, bz int32
	var bA, bB, bC, o, dF, bD, dG, bE, dH, dI, k, dJ, bF, bG, dK, A int32
	var bH, dL, dM, P, bI, bJ, bK, bL, bM, bN, bO, dN, Q, ad, r, ae int32
	var aD, bP, bQ, bR, aE, bS, bT, bU, bV, G, dO, dP, aF, aG, bW, bX int32
	var bY, bZ, R, b0, H, b1, l, b2, b3, b4, b5, b6, b7, b8, dQ, dR int32
	var b9, dS, ca, dT, dU, B, dV, dW, cb, cc, dX, cd, dY, ce, dZ, d0 int32
	var C, d1, d2, cf, cg, d3, s, d4, d5, d6, d7, af, ch, ci, d8, t int32
	var u, v, w, cj, ck, cl, cm, cn, co, g, h, i, j, I, J, K int32
	var L, N, cp, ag, ah, ai, aj, ak, cq, cr, S, T, U, V, W, cs int32
	var ct, cu, cv, cw, cx, cy, cz, x, al, cA, cB, am, cC, cD, X, an int32
	var d9, ea, eb, ao, cE, cF, ap, cG, cH, cI, Y int32
	var ec int64
	_, _ = cP, eb
	cJ = m.G0
	b = cJ - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aH = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cK
	ec = *(*int64)(unsafe.Add(a, uint32(aH)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ec
	if l3 == 0 {
		goto t
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Z < 0 {
		goto e
	}
	if Z == 0 {
		goto t
	}
	aI = l1 + l2<<2
	switch l2 {
	case 0:
		goto Q
	case 1:
		goto u
	case 2:
		goto R
	default:
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aa + 81447
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aa + 27538
	cN = m.G15
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_Format(m, cO, aa+124398, b)
	a = m.M
f:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ap == 0 {
		goto l
	}
	cG = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cG {
		goto l
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cH
	if cH != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
l:
	cI = m.G1
	Fn8736(m, cI+81407, 2474, cI+3760)
	a = m.M
	Y = 0
g:
	m.G0 = b + 80
	return Y
e:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ao == 0 {
		goto f
	}
	cE = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cE {
		goto f
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cF
	if cF != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = an + 81447
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = an + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = an + 27538
	d9 = m.G15
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = m.Env.PyErr_Format(m, ea, an+124398, b+32)
	a = m.M
	goto e
T:
	X = D + 2
	goto d
U:
	X = D + 3
	goto d
h:
	cX = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[101])))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(cY)+72))
	if aT == 0 {
		goto V
	}
	cZ = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, c, aS)
	a = m.M
	ab = cZ
W:
	if ab != 0 {
		goto X
	}
	aU = m.G1
	Fn8736(m, aU+81407, 2484, aU+3760)
	a = m.M
	x = 0
i:
	al = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if al == 0 {
		goto m
	}
	cA = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cA {
		goto m
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cB
	if cB != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
m:
	am = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if am == 0 {
		Y = x
		goto g
	}
	cC = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cC {
		Y = x
		goto g
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cD
	if cD != 0 {
		Y = x
		goto g
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	Y = x
	goto g
v:
	aN = (2 - l2) & 3
	if aN == 0 {
		aw = l2
		goto Y
	}
	au = l2
	av = b + 72 + l2<<2
	aO = aN
Z:
	cS = *(*int32)(unsafe.Add(a, uint32(av)))
	if cS == 0 {
		X = au
		goto d
	}
	aP = au + 1
	aQ = aO + -1
	if aQ != 0 {
		au = aP
		av = av + 4
		aO = aQ
		goto Z
	}
	aw = aP
Y:
	if uint32(l2+1) < 3 {
		goto h
	}
	D = aw
	E = b + 72 + aw<<2
aa:
	cT = *(*int32)(unsafe.Add(a, uint32(E)))
	if cT == 0 {
		X = D
		goto d
	}
	cU = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if cU != 0 {
		goto ab
	}
	X = D + 1
	goto d
Q:
	cQ = m.G1
	cR = Fn8873(m, l3, aI, b+56, b+72, l2, Z, cQ+81447)
	a = m.M
	if cR < 0 {
		goto e
	}
	goto v
t:
	if l2 != 2 {
		goto S
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	aL = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aL {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aL + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = as
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aM {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aM + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = at
	goto h
u:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aK {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aK + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ar
	cL = m.G1
	cM = Fn8873(m, l3, aI, b+56, b+72, l2, Z, cL+81447)
	a = m.M
	if cM < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto v
R:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aJ {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aJ + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aq
	goto u
ab:
	cV = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if cV == 0 {
		goto T
	}
	cW = *(*int32)(unsafe.Add(a, uint32(E+12)))
	if cW == 0 {
		goto U
	}
	aR = D + 4
	if aR != 2 {
		D = aR
		E = E + 16
		goto aa
	}
	goto h
V:
	c0 = m.Env.PyObject_GetAttr(m, c, aS)
	a = m.M
	ab = c0
	goto W
X:
	e = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if e != 0 {
		goto ag
	}
	ay = 0
	Q = ab
	ad = ay
	r = ay
	ae = ay
	aD = 2484
w:
	bP = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bP {
		goto x
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bQ
	if bQ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
x:
	if r == 0 {
		goto j
	}
	bR = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bR {
		goto j
	}
	aE = bR + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aE
	if aE != 0 {
		bT = aE
		goto ah
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bS {
		goto j
	}
	bT = bS
ah:
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bU
	if bU != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	bV = m.G1
	Fn8736(m, bV+81407, aD, bV+3760)
	a = m.M
	G = 0
	if e != 0 {
		ag = ad
		ah = G
		ai = ae
		aj = G
		ak = G
		goto k
	}
	S = G
	T = ad
	U = G
	V = G
	W = ae
ai:
	if T == 0 {
		goto n
	}
	cs = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cs {
		goto n
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ct
	if ct != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
n:
	if V == 0 {
		goto o
	}
	cu = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cu {
		goto o
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cv
	if cv != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
o:
	if W == 0 {
		goto p
	}
	cw = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cw {
		goto p
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cx
	if cx != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
p:
	if U == 0 {
		x = S
		goto i
	}
	cy = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cy {
		x = S
		goto i
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cz
	if cz != 0 {
		x = S
		goto i
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	x = S
	goto i
k:
	cq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cq {
		goto y
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cr
	if cr != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	S = ak
	T = ag
	U = aj
	V = ah
	W = ai
	goto ai
b:
	cp = m.G1
	Fn8736(m, cp+81407, N, cp+3760)
	a = m.M
	ag = I
	ah = J
	ai = K
	aj = L
	ak = aY
	goto k
a:
	I = g
	J = h
	K = i
	L = 0
	N = j
	goto b
z:
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
	g = f
	h = cm
	i = cn
	j = co
	goto a
c:
	cj = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cj {
		g = f
		h = u
		i = v
		j = w
		goto a
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ck
	if ck != 0 {
		g = f
		h = u
		i = v
		j = w
		goto a
	}
	cl = t
	cm = u
	cn = v
	co = w
	goto z
aj:
	dO = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dP = m.G12
	if dO == dP {
		goto ak
	}
	R = o
	b0 = b + 60
	H = 0
	b1 = -2147483647
al:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = H
	l = Fn8729(m, R, b0, b1)
	a = m.M
	if H == 0 {
		goto q
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b2 {
		goto q
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = b3
	if b3 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
q:
	b4 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b4 {
		goto A
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = b5
	if b5 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
A:
	b6 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b6 {
		goto B
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = b7
	if b7 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
B:
	b8 = 0
	dQ = m.G5
	if l != 0 {
		goto am
	}
	I = dQ
	J = 0
	K = d
	L = b8
	N = 2496
	goto b
ag:
	aV = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < aV {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = aV + 1
an:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ab
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ax
	c1 = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[102])))
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(c2)+72))
	if aX == 0 {
		goto ao
	}
	c3 = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, c, aW)
	a = m.M
	n = c3
ap:
	aY = 0
	if n == aY {
		goto aq
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aZ {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aZ + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	c5 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	f = m.Env.PyObject_VectorcallMethod(m, c6, b+56, int32(-2147483646), int32(0))
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a0 {
		goto r
	}
	az = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = az
	if az != 0 {
		a2 = az
		goto as
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a1 {
		goto r
	}
	a2 = a1
as:
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a3
	if a3 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	if f != 0 {
		goto at
	}
aq:
	aA = 0
	g = aA
	h = aA
	i = aA
	j = 2485
	goto a
ao:
	c4 = m.Env.PyObject_GetAttr(m, c, aW)
	a = m.M
	n = c4
	goto ap
at:
	c7 = m.G5
	if f == c7 {
		goto au
	}
	c8 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[104])))
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(c9)+72))
	if a5 == 0 {
		goto av
	}
	da = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, c, a4)
	a = m.M
	p = da
aw:
	if p != 0 {
		goto ax
	}
	a6 = 0
	g = f
	h = a6
	i = a6
	j = 2487
	goto a
s:
	dF = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[105])))
	dG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(dG)+72))
	if bE == 0 {
		goto ay
	}
	dH = m.T0[bE].(func(*base.Module, int32, int32) int32)(m, c, bD)
	a = m.M
	k = dH
az:
	dJ = m.G5
	bF = 2496
	if k != 0 {
		goto aA
	}
	Q = o
	ad = dJ
	r = 0
	ae = d
	aD = bF
	goto w
C:
	bz = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bz {
		g = f
		h = q
		i = bf
		j = be
		goto a
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bA
	bB = 2488
	bC = 0
	if bA != 0 {
		g = f
		h = q
		i = bC
		j = bB
		goto a
	}
	cl = F
	cm = q
	cn = bC
	co = bB
	goto z
au:
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bi {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bi + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	dj = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	aB = 0
	d = m.Env.PyObject_VectorcallMethod(m, dk, b+56, int32(-2147483646), aB)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bj {
		goto D
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bk
	if bk != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	dl = m.G5
	if d != 0 {
		goto aC
	}
	g = dl
	h = aB
	i = 0
	j = 2490
	goto a
av:
	db = m.Env.PyObject_GetAttr(m, c, a4)
	a = m.M
	p = db
	goto aw
ax:
	a7 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+52))
	a9 = *(*int32)(unsafe.Add(a, uint32(a7)+56))
	if a9 == 0 {
		goto E
	}
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	if ba == 0 {
		goto E
	}
	dc = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, p, e)
	a = m.M
	q = dc
F:
	if q != 0 {
		goto aD
	}
	bb = 0
	t = p
	u = bb
	v = bb
	w = 2487
	goto c
E:
	if a8 == 0 {
		goto aE
	}
	dd = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	if dd != 0 {
		de = Fn8740(m, p, e)
		a = m.M
		q = de
		goto F
	}
aE:
	df = Fn8741(m, p, e)
	a = m.M
	q = df
	goto F
aD:
	bc = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bc {
		goto G
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bd
	if bd != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
G:
	be = 2488
	F = m.Env.PyDict_New(m)
	a = m.M
	if F == 0 {
		g = f
		h = q
		i = 0
		j = be
		goto a
	}
	bf = 0
	dg = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[107])))
	di = m.Env.PyDict_SetItem(m, F, dh, q)
	a = m.M
	if di < bf {
		goto C
	}
	ac = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if ac == 0 {
		goto C
	}
	bg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bg {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bg + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(ac)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = f
	bh = 0
	ag = f
	ah = q
	ai = bh
	aj = bh
	ak = ac
	goto k
aC:
	dm = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[102])))
	dn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(dn)+72))
	if bm == 0 {
		goto aG
	}
	do = m.T0[bm].(func(*base.Module, int32, int32) int32)(m, c, bl)
	a = m.M
	y = do
aH:
	dq = m.G5
	if y != 0 {
		goto aI
	}
	g = dq
	h = aB
	i = d
	j = 2493
	goto a
aG:
	dp = m.Env.PyObject_GetAttr(m, c, bl)
	a = m.M
	y = dp
	goto aH
aI:
	bn = 0
	dr = m.Env.PyObject_SetItem(m, y, e, d)
	a = m.M
	if !(bn <= dr) {
		t = y
		u = bn
		v = d
		w = 2493
		goto c
	}
	bo = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bo {
		goto H
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bp
	if bp != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
H:
	ds = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[108])))
	dt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	br = *(*int32)(unsafe.Add(a, uint32(dt)+72))
	if br == 0 {
		goto aJ
	}
	du = m.T0[br].(func(*base.Module, int32, int32) int32)(m, c, bq)
	a = m.M
	z = du
aK:
	dw = m.G5
	if z != 0 {
		goto aL
	}
	g = dw
	h = 0
	i = d
	j = 2494
	goto a
aJ:
	dv = m.Env.PyObject_GetAttr(m, c, bq)
	a = m.M
	z = dv
	goto aK
aL:
	bs = 0
	dx = m.Env.PyObject_SetItem(m, z, d, e)
	a = m.M
	if !(bs <= dx) {
		t = z
		u = bs
		v = d
		w = 2494
		goto c
	}
	bt = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bt {
		goto I
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bu
	if bu != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
I:
	bv = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[109])))
	aC = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[110])))
	dz = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, dy, aC, dz)
	a = m.M
	if O == 0 {
		goto aM
	}
	bw = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bw {
		o = O
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bw + 1
	o = O
	goto s
aM:
	bx = m.Env.PyErr_Occurred(m)
	a = m.M
	if bx == 0 {
		goto J
	}
	dA = m.G22
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = m.G5
	dD = m.Env.PyErr_GivenExceptionMatches(m, bx, dB)
	a = m.M
	if dD != 0 {
		goto aN
	}
	g = dC
	h = 0
	i = d
	j = 2496
	goto a
J:
	dE = m.G5
	by = Fn8739(m, aC)
	a = m.M
	if by != 0 {
		o = by
		goto s
	}
	g = dE
	h = 0
	i = d
	j = 2496
	goto a
aN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto J
ay:
	dI = m.Env.PyObject_GetAttr(m, c, bD)
	a = m.M
	k = dI
	goto az
aA:
	bG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bG {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bG + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	dK = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[111])))
	if A == 0 {
		bO = k
		goto aP
	}
	bH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bH {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bH + 1
aQ:
	dL = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[112])))
	P = m.Env.PyObject_VectorcallMethod(m, dM, b+56, int32(-2147483647), A)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bI {
		goto K
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bJ
	if bJ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
K:
	bK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bK {
		goto L
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bL
	if bL != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
L:
	bM = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bM {
		goto M
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bN
	if bN != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
M:
	if P != 0 {
		goto aj
	}
	bO = 0
aP:
	dN = m.G5
	Q = o
	ad = dN
	r = bO
	ae = d
	aD = bF
	goto w
ak:
	aF = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bW {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bW + 1
aR:
	bX = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bX {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bX + 1
aS:
	bY = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bY {
		goto N
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bZ
	if bZ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
N:
	R = aF
	b0 = b + 56
	H = aG
	b1 = 2
	goto al
am:
	dR = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[104])))
	dS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(dS)+72))
	if ca == 0 {
		goto aT
	}
	dT = m.T0[ca].(func(*base.Module, int32, int32) int32)(m, c, b9)
	a = m.M
	B = dT
aU:
	dV = m.G5
	if B != 0 {
		goto aV
	}
	I = dV
	J = l
	K = d
	L = b8
	N = 2497
	goto b
aT:
	dU = m.Env.PyObject_GetAttr(m, c, b9)
	a = m.M
	B = dU
	goto aU
aV:
	dW = m.Env.PyObject_SetItem(m, B, e, l)
	a = m.M
	if !(0 <= dW) {
		t = B
		u = l
		v = d
		w = 2497
		goto c
	}
	cb = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cb {
		goto O
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cc
	if cc != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
O:
	dX = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[113])))
	dY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(dY)+72))
	if ce == 0 {
		goto aW
	}
	dZ = m.T0[ce].(func(*base.Module, int32, int32) int32)(m, c, cd)
	a = m.M
	C = dZ
aX:
	d1 = m.G5
	if C != 0 {
		goto aY
	}
	I = d1
	J = l
	K = d
	L = 0
	N = 2498
	goto b
aW:
	d0 = m.Env.PyObject_GetAttr(m, c, cd)
	a = m.M
	C = d0
	goto aX
aY:
	d2 = m.Env.PyObject_SetItem(m, C, l, d)
	a = m.M
	if !(0 <= d2) {
		t = C
		u = l
		v = d
		w = 2498
		goto c
	}
	cf = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cf {
		goto P
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cg
	if cg != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
P:
	d3 = m.G5
	s = m.Env.PyDict_New(m)
	a = m.M
	if s == 0 {
		I = d3
		J = l
		K = d
		L = 0
		N = 2499
		goto b
	}
	d4 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[107])))
	d6 = m.Env.PyDict_SetItem(m, s, d5, l)
	a = m.M
	if !(0 <= d6) {
		t = s
		u = l
		v = d
		w = 2499
		goto c
	}
	d7 = m.G5
	af = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if af == 0 {
		I = d7
		J = l
		K = d
		L = s
		N = 2500
		goto b
	}
	ch = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ch {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ch + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = d
	ci = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ci {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ci + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(af)+20)) = s
	d8 = m.G5
	ag = d8
	ah = l
	ai = d
	aj = s
	ak = af
	goto k
}
func Fn9265(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bo, b, h, bp, y, z, J, bq, br, K, bs, L, bt, N, O, P int32
	var bu, Q, bv, R, S, T, bw, U, bx, V, W, X, by, Y, bz, Z int32
	var aa, ab, bA, ac, bB, ad, ae, af, bC, ag, bD, ah, ai, aj, bE, ak int32
	var bF, al, am, an, bG, ao, bH, ap, aq, bI, ar, as, bJ, bK, bL, bM int32
	var bN, A, bO, bP, bQ, bR, t, bS, bT, bU, c, at, au, bV, B, bW int32
	var o, av, aw, bX, bY, bZ, ax, d, b0, ay, b1, az, b2, b3, e, aA int32
	var aB, aC, b4, b5, C, D, aD, aE, aF, aG, f, i, aH, aI, b6, g int32
	var aJ, p, aK, aL, aM, aN, aO, aP, aQ, aR, aS, b7, b8, E, F, aT int32
	var aU, aV, aW, aX, aY, q, j, aZ, a0, a1, a2, a3, a4, a5, u, b9 int32
	var ca, cb, G, k, l, n, a6, a7, a8, a9, ba, bb, v, bc, bd, r int32
	var be, bf, H, w, bg, bh, bi, I, x, bj, bk, bl, bm, bn int32
	var s, cc, cd, ce, cf, cg int64
	_, _, _, _ = bN, bR, bU, cb
	bo = m.G0
	b = bo - 192
	m.G0 = b
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = s
	h = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bp
	cc = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cg
	if l3 == 0 {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto a
	}
	if y == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t + 69712
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t + 124857
	bS = m.G15
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_Format(m, bT, t+124398, b+16)
	a = m.M
a:
	I = 0
y:
	x = *(*int32)(unsafe.Add(a, uint32(b+144+I)))
	if x == 0 {
		goto c
	}
	bj = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bj {
		goto c
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bk
	if bk != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
c:
	bl = I + 4
	if bl != 40 {
		I = bl
		goto y
	}
	bm = m.G1
	Fn9125(m, bm+69643, 515, bm+2093)
	a = m.M
	bn = 0
z:
	m.G0 = b + 192
	return bn
l:
	H = 0
A:
	w = *(*int32)(unsafe.Add(a, uint32(b+144+H)))
	if w == 0 {
		goto d
	}
	bg = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bg {
		goto d
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bh
	if bh != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
d:
	bi = H + 4
	if bi != 40 {
		H = bi
		goto A
	}
	bn = bf
	goto z
b:
	be = m.G1
	Fn9125(m, be+69643, r, be+2093)
	a = m.M
	bf = 0
	goto l
e:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a6 {
		goto m
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a7
	if a7 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if k == 0 {
		goto f
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a8 {
		goto f
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a9
	if a9 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
f:
	if n == 0 {
		goto g
	}
	ba = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ba {
		goto g
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bb
	if bb != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	v = 549
	if l == 0 {
		r = v
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bc {
		r = v
		goto b
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bd
	if bd != 0 {
		r = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	r = v
	goto b
n:
	G = 0
	k = G
	l = G
	n = G
	goto e
B:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u + 69712
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u + 124857
	b9 = m.G15
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_Format(m, ca, u+124398, b+48)
	a = m.M
	goto a
C:
	c = *(*int32)(unsafe.Add(a, uint32(b)+144))
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = at + 1
D:
	au = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[121])))
	B = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[122])))
	bW = *(*int32)(unsafe.Add(a, uint32(B)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bV, B, bW)
	a = m.M
	if o == 0 {
		goto E
	}
	av = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < av {
		d = o
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = av + 1
	d = o
o:
	b0 = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[123])))
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	az = *(*int32)(unsafe.Add(a, uint32(b1)+72))
	if az == 0 {
		goto F
	}
	b2 = m.T0[az].(func(*base.Module, int32, int32) int32)(m, d, ay)
	a = m.M
	e = b2
G:
	if e != 0 {
		goto H
	}
	aA = 0
	k = aA
	l = aA
	n = d
	goto e
j:
	if l2 != 1 {
		goto x
	}
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 69712
	bO = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bO
	bP = m.G15
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_Format(m, bQ, A+109593, b)
	a = m.M
	goto a
k:
	bq = m.G1
	br = Fn9182(m, l3, l1+l2<<2, b+96, b+144, l2, y, bq+69712)
	a = m.M
	if br < 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if K != 0 {
		O = K
		goto I
	}
	bs = m.G5
	L = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < L {
		goto J
	}
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(bt))) = L + 1
J:
	N = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = N
	O = N
I:
	P = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if P != 0 {
		S = P
		goto K
	}
	bu = m.G5
	Q = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < Q {
		goto L
	}
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(bv))) = Q + 1
L:
	R = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = R
	S = R
K:
	T = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if T != 0 {
		W = T
		goto M
	}
	bw = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < U {
		goto N
	}
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(bx))) = U + 1
N:
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = V
	W = V
M:
	X = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if X != 0 {
		aa = X
		goto O
	}
	by = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < Y {
		goto P
	}
	bz = m.G5
	*(*int32)(unsafe.Add(a, uint32(bz))) = Y + 1
P:
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = Z
	aa = Z
O:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if ab != 0 {
		ae = ab
		goto Q
	}
	bA = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < ac {
		goto R
	}
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(bB))) = ac + 1
R:
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ad
	ae = ad
Q:
	af = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if af != 0 {
		ai = af
		goto S
	}
	bC = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < ag {
		goto T
	}
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(bD))) = ag + 1
T:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ah
	ai = ah
S:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if aj != 0 {
		am = aj
		goto U
	}
	bE = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < ak {
		goto V
	}
	bF = m.G5
	*(*int32)(unsafe.Add(a, uint32(bF))) = ak + 1
V:
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = al
	am = al
U:
	an = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if an != 0 {
		aq = an
		goto W
	}
	bG = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < ao {
		goto X
	}
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(bH))) = ao + 1
X:
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ap
	aq = ap
W:
	if l2 != 0 {
		goto Y
	}
	bI = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bI == 0 {
		goto B
	}
Y:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if ar != 0 {
		goto C
	}
	as = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = as + 69712
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bK
	bL = m.G15
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, as+109593, b+80)
	a = m.M
	goto a
w:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < J {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = J + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = z
	goto k
E:
	aw = m.Env.PyErr_Occurred(m)
	a = m.M
	if aw == 0 {
		goto aa
	}
	bX = m.G22
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_GivenExceptionMatches(m, aw, bY)
	a = m.M
	if bZ == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aa:
	ax = Fn9128(m, B)
	a = m.M
	if ax == 0 {
		goto n
	}
	d = ax
	goto o
F:
	b3 = m.Env.PyObject_GetAttr(m, d, ay)
	a = m.M
	e = b3
	goto G
H:
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aB {
		goto p
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aC
	if aC != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b5 = m.G12
	if b4 == b5 {
		goto ab
	}
	f = 0
	i = e
	aH = b + 96 | 4
	aI = -2147483648
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = f
	b6 = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[124])))
	if g == 0 {
		aR = f
		aS = i
		goto ad
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aJ {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aJ + 1
ae:
	p = m.Env.PyObject_Vectorcall(m, i, aH, aI, g)
	a = m.M
	if f == 0 {
		goto h
	}
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aK {
		goto h
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aL
	if aL != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
h:
	aM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aM {
		goto q
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aN
	if aN != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aO {
		goto r
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aP
	if aP != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	if p != 0 {
		goto af
	}
	aQ = 0
	aR = aQ
	aS = aQ
ad:
	k = aR
	l = aS
	n = 0
	goto e
ab:
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	D = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aD {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aD + 1
ag:
	aE = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aE {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aE + 1
ah:
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aF {
		goto s
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aG
	if aG != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	f = D
	i = C
	aH = b + 96
	aI = 1
	goto ac
af:
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b8 = m.G12
	if b7 == b8 {
		goto ai
	}
	aX = -2147483647
	aY = b + 100
	q = c
	j = 0
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = j
	aZ = Fn9118(m, q, aY, aX)
	a = m.M
	if j == 0 {
		goto i
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a0 {
		goto i
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a1
	if a1 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	a2 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a2 {
		goto t
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a3
	if a3 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
t:
	a4 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a4 {
		goto u
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a5
	if a5 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
u:
	if aZ != 0 {
		bf = aZ
		goto l
	}
	r = 548
	goto b
ai:
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aT {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aT + 1
ak:
	aU = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aU {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aU + 1
al:
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aV {
		goto v
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	if aW != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	aX = 2
	aY = b + 96
	q = E
	j = F
	goto aj
}
func Fn9859(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cY, b, aM, cZ, R, aN, aq, aO, ar, aP, c0, c1, as, aQ, at, aR int32
	var S, c2, c3, c4, c5, c6, aS, au, av, aT, c7, aU, aV, aw, v, w int32
	var c8, c9, da, db, aW, dc, B, C, dd, ax, p, de, aX, ay, aY, az int32
	var aZ, df, aA, g, h, a0, a1, dg, aB, dh, D, a2, a3, di, dj, dk int32
	var a4, i, dl, a5, dm, a6, dn, do, e, a7, a8, dp, dq, T, U, a9 int32
	var ba, bb, bc, bd, x, E, be, y, bf, bg, bh, bi, bj, bk, V, bl int32
	var bm, bn, bo, bp, bq, F, W, br, bs, f, bt, X, bu, bv, bw, bx int32
	var by, Y, bz, bA, bB, bC, dr, Z, q, k, ds, bD, dt, du, dv, dw int32
	var dx, aC, bE, aD, bF, dy, bG, aE, bH, dz, dA, aF, bI, d, bJ, bK int32
	var dB, aG, dC, G, bL, bM, dD, dE, dF, bN, c, bO, l, dG, dH, bP int32
	var bQ, r, dI, dJ, dK, bR, bS, dL, dM, aH, aI, bT, bU, bV, bW, H int32
	var z, bX, bY, bZ, dN, dO, I, b0, b1, b2, b3, b4, b5, J, b6, b7 int32
	var aa, b8, s, t, u, K, ab, b9, ca, cb, cc, cd, ce, cf, j, aJ int32
	var dP, cg, ch, aK, ci, L, cj, aL, ck, N, cl, O, cm, cn, co, ac int32
	var cp, cq, cr, cs, ct, cu, A, ad, ae, dQ, dR, af, cv, cw, cx, cy int32
	var ag, cz, cA, n, cB, ah, cC, cD, cE, cF, cG, cH, ai, cI, cJ, aj int32
	var cK, cL, ak, cM, cN, cO, o, al, cP, cQ, am, cR, cS, P, an, dS int32
	var dT, dU, ao, cT, cU, ap, cV, cW, cX, Q int32
	var dV int64
	_, _, _ = c4, dR, dU
	cY = m.G0
	b = cY - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aM = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cZ
	dV = *(*int64)(unsafe.Add(a, uint32(aM)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dV
	if l3 == 0 {
		goto L
	}
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if R < 0 {
		goto d
	}
	if R == 0 {
		goto L
	}
	aN = l1 + l2<<2
	switch l2 {
	case 0:
		goto ad
	case 1:
		goto M
	case 2:
		goto ae
	default:
	}
af:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = S + 67165
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = S + 27538
	c2 = m.G15
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = m.Env.PyErr_Format(m, c3, S+124398, b)
	a = m.M
e:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ap == 0 {
		goto k
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cV {
		goto k
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cW
	if cW != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
k:
	cX = m.G1
	Fn9626(m, cX+67098, 2442, cX+2429)
	a = m.M
	Q = 0
f:
	m.G0 = b + 112
	return Q
d:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ao == 0 {
		goto e
	}
	cT = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cT {
		goto e
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cU
	if cU != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = an + 67165
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = an + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = an + 27538
	dS = m.G15
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = m.Env.PyErr_Format(m, dT, an+124398, b+32)
	a = m.M
	goto d
ag:
	P = v + 2
	goto c
ah:
	P = v + 3
	goto c
g:
	dc = *(*int32)(unsafe.Add(a, uint32(b)+60))
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	C = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dd = *(*int32)(unsafe.Add(a, uint32(C)+92))
	ax = dd
ai:
	p = *(*int32)(unsafe.Add(a, uint32(ax)))
	if p == 0 {
		goto aj
	}
	de = m.G5
	if p != de {
		goto ak
	}
aj:
	aX = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	if aX != 0 {
		ax = aX
		goto ai
	}
	ay = 0
	aA = ay
	g = ay
	h = ay
al:
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a0
	a1 = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[127])))
	aB = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[128])))
	dh = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, dg, aB, dh)
	a = m.M
	if D == a0 {
		goto am
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a2 {
		i = D
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = a2 + 1
	i = D
N:
	dl = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[129])))
	dm = *(*int32)(unsafe.Add(a, uint32(i)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(dm)+72))
	if a6 == 0 {
		goto an
	}
	dn = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, i, a5)
	a = m.M
	e = dn
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	if e == 0 {
		f = i
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a7 {
		goto O
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a8
	if a8 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
O:
	dp = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dq = m.G12
	if dp == dq {
		goto ap
	}
	bd = b + 68
	x = 0
	E = e
	be = -2147483647
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dc
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	y = Fn9612(m, E, bd, be)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = y
	if x == 0 {
		goto l
	}
	bf = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bf {
		goto l
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bg
	if bg != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	bh = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bh {
		goto P
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bi
	if bi != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
P:
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bj
	if y == bj {
		goto ar
	}
	bk = *(*int32)(unsafe.Add(a, uint32(C)+92))
	V = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = aA
	if V == 0 {
		goto m
	}
	bl = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bl {
		goto m
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bm
	if bm != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
m:
	if g == 0 {
		goto n
	}
	bn = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bn {
		goto n
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bo
	if bo != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if h == 0 {
		o = y
		goto h
	}
	bp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bp {
		o = y
		goto h
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bq
	if bq != 0 {
		o = y
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	o = y
h:
	al = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if al == 0 {
		goto o
	}
	cP = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cP {
		goto o
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cQ
	if cQ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
o:
	am = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if am == 0 {
		Q = o
		goto f
	}
	cR = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cR {
		Q = o
		goto f
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cS
	if cS != 0 {
		Q = o
		goto f
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	Q = o
	goto f
Q:
	aS = (2 - l2) & 3
	if aS == 0 {
		aw = l2
		goto as
	}
	au = l2
	av = b + 56 + l2<<2
	aT = aS
at:
	c7 = *(*int32)(unsafe.Add(a, uint32(av)))
	if c7 == 0 {
		P = au
		goto c
	}
	aU = au + 1
	aV = aT + -1
	if aV != 0 {
		au = aU
		av = av + 4
		aT = aV
		goto at
	}
	aw = aU
as:
	if uint32(l2+1) < 3 {
		goto g
	}
	v = aw
	w = b + 56 + aw<<2
au:
	c8 = *(*int32)(unsafe.Add(a, uint32(w)))
	if c8 == 0 {
		P = v
		goto c
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if c9 != 0 {
		goto av
	}
	P = v + 1
	goto c
ad:
	c5 = m.G1
	c6 = Fn9730(m, l3, aN, b+64, b+56, l2, R, c5+67165)
	a = m.M
	if c6 < 0 {
		goto d
	}
	goto Q
L:
	if l2 != 2 {
		goto af
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	aQ = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aQ {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aQ + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = as
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aR {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aR + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = at
	goto g
M:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aP {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aP + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ar
	c0 = m.G1
	c1 = Fn9730(m, l3, aN, b+64, b+56, l2, R, c0+67165)
	a = m.M
	if c1 < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto Q
ae:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aO {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aO + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aq
	goto M
av:
	da = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if da == 0 {
		goto ag
	}
	db = *(*int32)(unsafe.Add(a, uint32(w+12)))
	if db == 0 {
		goto ah
	}
	aW = v + 4
	if aW != 2 {
		v = aW
		w = w + 16
		goto au
	}
	goto g
ak:
	aY = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aY {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aY + 1
aA:
	az = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < aZ {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = aZ + 1
aB:
	df = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	aA = p
	g = az
	h = df
	goto al
a:
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bt
	X = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if X == bt {
		goto p
	}
	bu = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bu {
		goto p
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bv
	if bv != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
p:
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bw
	if f == bw {
		goto q
	}
	bx = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bx {
		goto q
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = by
	if by != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if Y == 0 {
		goto r
	}
	bz = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bz {
		goto r
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bA
	if bA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
r:
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(C)+88))
	dr = m.G9
	Z = 2453
	if bC == bB {
		n = Z
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	k = *(*int32)(unsafe.Add(a, uint32(dr)))
	if q == k {
		goto s
	}
	ds = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(ds)+84))
	if bD&67108864 == 0 {
		goto aC
	}
	dt = Fn9824(m, q, k)
	a = m.M
	aF = dt
R:
	if aF == 0 {
		n = Z
		goto b
	}
s:
	bI = m.G1
	Fn9626(m, bI+67098, 2453, bI+2429)
	a = m.M
	Fn9742(m, C, b+108, b+100, b+104)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bJ {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bJ + 1
aD:
	bK = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[127])))
	aG = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[130])))
	dC = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, dB, aG, dC)
	a = m.M
	if G == 0 {
		goto aE
	}
	bL = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bL {
		c = G
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bL + 1
	c = G
S:
	bO = 0
	l = m.Env.PyDict_New(m)
	a = m.M
	if l != 0 {
		goto aF
	}
	s = 0
	t = c
	u = bO
t:
	K = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ab
	if t == ab {
		goto u
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b9 {
		goto u
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ca
	if ca != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
u:
	if s == 0 {
		goto v
	}
	cb = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cb {
		goto v
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cc
	if cc != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
v:
	if u == 0 {
		goto w
	}
	cd = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cd {
		goto w
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ce
	if ce != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
w:
	cf = *(*int32)(unsafe.Add(a, uint32(K)+92))
	j = *(*int32)(unsafe.Add(a, uint32(cf)))
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(cf))) = aJ
	if j == aJ {
		goto aG
	}
	dP = m.G5
	if j != dP {
		goto aH
	}
aG:
	if j == 0 {
		goto x
	}
	cg = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cg {
		goto x
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ch
	if ch != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
x:
	ck = 0
	N = ck
	cl = aJ
	O = ck
aI:
	Fn9742(m, K, b+96, b+92, b+88)
	a = m.M
	cm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cm {
		goto T
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cn
	if cn != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
T:
	co = *(*int32)(unsafe.Add(a, uint32(K)+92))
	ac = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cl
	if ac == 0 {
		goto y
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cp {
		goto y
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cq
	if cq != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
y:
	if O == 0 {
		goto z
	}
	cr = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cr {
		goto z
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cs
	if cs != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
z:
	if N == 0 {
		goto A
	}
	ct = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ct {
		goto A
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cu
	if cu != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
A:
	A = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ae == 0 {
		goto U
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	if dQ == A {
		goto U
	}
	dR = m.Env.PyException_SetTraceback(m, ae, A)
	a = m.M
U:
	af = *(*int32)(unsafe.Add(a, uint32(K)+88))
	*(*int32)(unsafe.Add(a, uint32(K)+88)) = ae
	if af == 0 {
		goto B
	}
	cv = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cv {
		goto B
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cw
	if cw != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
B:
	if ad == 0 {
		goto C
	}
	cx = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cx {
		goto C
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cy
	if cy != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
C:
	ag = 2455
	if A == 0 {
		n = ag
		goto b
	}
	cz = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cz {
		n = ag
		goto b
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cA
	if cA != 0 {
		n = ag
		goto b
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	n = ag
b:
	cB = *(*int32)(unsafe.Add(a, uint32(C)+92))
	ah = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = aA
	if ah == 0 {
		goto D
	}
	cC = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cC {
		goto D
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cD
	if cD != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
D:
	if g == 0 {
		goto E
	}
	cE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cE {
		goto E
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cF
	if cF != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
E:
	if h == 0 {
		goto F
	}
	cG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cG {
		goto F
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cH
	if cH != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ai == 0 {
		goto G
	}
	cI = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cI {
		goto G
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cJ
	if cJ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
G:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aj == 0 {
		goto H
	}
	cK = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cK {
		goto H
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cL
	if cL != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
H:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ak == 0 {
		goto I
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cM {
		goto I
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cN
	if cN != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
I:
	cO = m.G1
	Fn9626(m, cO+67098, n, cO+2429)
	a = m.M
	o = 0
	goto h
am:
	a3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a3 == 0 {
		goto V
	}
	di = m.G22
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = m.Env.PyErr_GivenExceptionMatches(m, a3, dj)
	a = m.M
	if dk != 0 {
		goto aJ
	}
	f = 0
	goto a
V:
	a4 = Fn9629(m, aB)
	a = m.M
	if a4 != 0 {
		i = a4
		goto N
	}
	f = 0
	goto a
aJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto V
an:
	do = m.Env.PyObject_GetAttr(m, i, a5)
	a = m.M
	e = do
	goto ao
ap:
	T = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < a9 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = a9 + 1
aK:
	ba = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ba {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ba + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = U
	bb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bb {
		goto W
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bc
	if bc != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
W:
	bd = b + 64
	x = T
	E = U
	be = 2
	goto aq
ar:
	F = 0
	W = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if W == F {
		f = F
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < br {
		f = F
		goto a
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bs
	if bs != 0 {
		f = F
		goto a
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	f = F
	goto a
aC:
	du = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(du)+84))
	if -1 < dv {
		goto i
	}
	if -1 < bD {
		goto i
	}
	dw = *(*int32)(unsafe.Add(a, uint32(q)+84))
	if dw&1073741824 == 0 {
		goto i
	}
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(k)+87)))
	if dx&64 == 0 {
		goto i
	}
	aC = *(*int32)(unsafe.Add(a, uint32(q)+172))
	if aC == 0 {
		goto aM
	}
	bE = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	if bE < 1 {
		n = Z
		goto b
	}
	aD = aC + 16
	bF = bE
aN:
	dy = *(*int32)(unsafe.Add(a, uint32(aD)))
	if dy == k {
		goto s
	}
	bG = bF + -1
	if bG == 0 {
		n = Z
		goto b
	}
	aD = aD + 4
	bF = bG
	goto aN
i:
	dA = m.Env.PyErr_GivenExceptionMatches(m, q, k)
	a = m.M
	aF = dA
	goto R
aM:
	aE = q
aO:
	if aE == 0 {
		goto aP
	}
	bH = *(*int32)(unsafe.Add(a, uint32(aE)+128))
	if bH != k {
		aE = bH
		goto aO
	}
	goto s
aP:
	dz = m.G24
	aF = base.B2i32(k == dz)
	goto R
j:
	b8 = 0
	s = b8
	t = b8
	u = aa
	goto t
J:
	aa = 0
	goto j
aE:
	bM = m.Env.PyErr_Occurred(m)
	a = m.M
	if bM == 0 {
		goto aQ
	}
	dD = m.G22
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = m.Env.PyErr_GivenExceptionMatches(m, bM, dE)
	a = m.M
	if dF == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aQ:
	bN = Fn9629(m, aG)
	a = m.M
	if bN == 0 {
		goto J
	}
	c = bN
	goto S
aF:
	dG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dH = m.G27
	if dG != dH {
		goto aR
	}
	bP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bP {
		r = d
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bP + 1
	r = d
X:
	dI = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[131])))
	dK = m.Env.PyDict_SetItem(m, l, dJ, r)
	a = m.M
	if 0 <= dK {
		goto aS
	}
	s = l
	t = c
	u = r
	goto t
aR:
	bQ = m.Env.PyObject_Str(m, d)
	a = m.M
	if bQ == 0 {
		s = l
		t = c
		u = bO
		goto t
	}
	r = bQ
	goto X
aS:
	bR = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bR {
		goto Y
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bS
	if bS != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Y:
	dL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dM = m.G12
	if dL == dM {
		goto aT
	}
	H = c
	z = 0
	bX = b + 64 | 4
	bY = -2147483645
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	bZ = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dO
	I = Fn9612(m, H, bX, bY)
	a = m.M
	if z == 0 {
		goto K
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b0 {
		goto K
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b1
	if b1 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
K:
	b2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b2 {
		goto Z
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b3
	if b3 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Z:
	b4 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b4 {
		goto aa
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = b5
	if b5 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aa:
	if I == 0 {
		goto J
	}
	J = 0
	Fn9667(m, I, J, J)
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b6 {
		aa = J
		goto j
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = b7
	if b7 != 0 {
		aa = J
		goto j
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	aa = J
	goto j
aT:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bT {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bT + 1
aV:
	bU = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bU {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bU + 1
aW:
	bV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bV {
		goto ab
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bW
	if bW != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ab:
	H = aH
	z = aI
	bX = b + 64
	bY = 4
	goto aU
aH:
	aK = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ci {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = ci + 1
aX:
	L = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if L != 0 {
		goto aY
	}
	aL = 0
ac:
	N = aL
	cl = j
	O = aK
	goto aI
aY:
	cj = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cj {
		aL = L
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = cj + 1
	aL = L
	goto ac
}
func Fn10178(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bg, dj, b, dk, aQ, aR, bh, dl, dm, H, ai, dn, do, dp, aj, bi int32
	var k, aS, h, ak, dq, dr, ds, bj, bk, bl, dt, bm, du, dv, dw, bn int32
	var dx, dy, bo, dz, bp, bq, br, bs, I, bt, bu, dA, dB, aT, aU, bv int32
	var bw, dC, al, am, R, aV, aW, q, bx, by, J, f, bz, d, e, bA int32
	var bB, r, s, o, t, dD, aX, bC, bD, bE, an, bF, bG, bH, dE, aY int32
	var dF, S, bI, bJ, dG, dH, dI, bK, aZ, bL, bM, bN, bO, T, dJ, dK int32
	var bP, dL, bQ, a0, c, bR, bS, bT, bU, bV, dM, dN, dO, dP, bW, bX int32
	var bY, dQ, dR, bZ, b0, ao, b1, dS, b2, a1, b3, b4, U, dT, dU, dV int32
	var dW, a2, b5, b6, b7, dX, dY, dZ, V, b8, a3, b9, ap, i, d0, a4 int32
	var P, ca, d1, d2, cb, cc, g, cd, ce, cf, l, cg, ch, ci, d3, d4 int32
	var cj, ck, cl, aq, cm, d5, cn, a5, a6, ar, K, p, L, d6, d7, co int32
	var d8, a7, cp, a8, cq, a9, cr, as, ba, cs, d9, ea, eb, ct, cu, n int32
	var cv, cw, cx, cy, cz, ec, ed, ee, W, ef, eg, cA, cB, eh, ei, j int32
	var bb, ej, ek, cC, at, cD, el, em, en, eo, cE, au, cF, cG, cH, cI int32
	var N, cJ, cK, ep, eq, cL, cM, cN, er, X, Y, Z, aa, cO, cP, cQ int32
	var cR, es, cS, cT, et, eu, ev, bc, bd, be, u, v, w, x, y, z int32
	var av, aw, ax, ay, az, aA, aB, aC, cU, cV, cW, aD, aE, Q, ab, ac int32
	var ad, ae, aF, af, ag, O, aG, cX, cY, aH, cZ, c0, c1, c2, c3, ew int32
	var aI, aJ, aK, bf, aL, aM, aN, aO, c4, A, B, C, D, E, F, G int32
	var c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, aP, dh, di, ah int32
	var ex int64
	_, _, _, _, _, _ = dp, ds, dw, dW, dZ, ev
	bg = 0
	dj = m.G0
	b = dj - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bg
	dk = m.G1
	ex = *(*int64)(unsafe.Add(a, uint32(dk)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ex
	if l3 == bg {
		goto G
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aQ < 0 {
		goto b
	}
	if aQ == 0 {
		goto G
	}
	switch l2 {
	case 0:
		goto H
	case 1:
		goto Z
	default:
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ak + 17295
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ak + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ak + 124857
	dq = m.G15
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = m.Env.PyErr_Format(m, dr, ak+124398, b+80)
	a = m.M
b:
	cW = m.G1
	Fn10027(m, cW+17266, 195, cW+1596)
	a = m.M
	ah = 0
g:
	m.G0 = b + 160
	return ah
c:
	if B == 0 {
		goto o
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < c5 {
		goto o
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = c6
	if c6 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
o:
	if D == 0 {
		goto p
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < c7 {
		goto p
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = c8
	if c8 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
p:
	if E == 0 {
		goto q
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < c9 {
		goto q
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = da
	if da != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
q:
	if F == 0 {
		goto r
	}
	db = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < db {
		goto r
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dc
	if dc != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
r:
	if G == 0 {
		goto s
	}
	dd = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dd {
		goto s
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = de
	if de != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
s:
	if A == 0 {
		goto t
	}
	df = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < df {
		goto t
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dg
	if dg != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
t:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aP == 0 {
		ah = C
		goto g
	}
	dh = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dh {
		ah = C
		goto g
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = di
	if di != 0 {
		ah = C
		goto g
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	ah = C
	goto g
I:
	if 1073741823 < bf {
		A = aI
		B = aJ
		C = aK
		D = aL
		E = aM
		F = aN
		G = aO
		goto c
	}
	c4 = bf + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = c4
	if c4 != 0 {
		A = aI
		B = aJ
		C = aK
		D = aL
		E = aM
		F = aN
		G = aO
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	A = aI
	B = aJ
	C = aK
	D = aL
	E = aM
	F = aN
	G = aO
	goto c
h:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aG == 0 {
		goto u
	}
	cX = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cX {
		goto u
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = cY
	if cY != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
u:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aH == 0 {
		goto v
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < cZ {
		goto v
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = c0
	if c0 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
v:
	if O == 0 {
		goto w
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < c1 {
		goto w
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = c2
	if c2 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
w:
	c3 = m.G1
	Fn10027(m, c3+17266, aF, c3+1596)
	a = m.M
	if h != 0 {
		goto ab
	}
	A = ab
	B = ac
	C = 0
	D = ad
	E = ae
	F = af
	G = ag
	goto c
i:
	Q = 0
	ab = Q
	ac = aD
	ad = Q
	ae = Q
	aF = aE
	af = Q
	ag = Q
	O = Q
	goto h
ac:
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bl
	dt = m.G5
	if k != dt {
		goto ad
	}
	bm = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bm + 20011
	du = m.G4
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = m.Env.PyErr_Format(m, dv, bm+124562, b)
	a = m.M
	aD = bl
	aE = 197
	goto i
ae:
	if H == 0 {
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bj {
		goto b
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bk
	if bk != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto b
x:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aS
	h = m.Env.PyDict_New(m)
	a = m.M
	if h != 0 {
		goto ac
	}
	aD = aS
	aE = 196
	goto i
G:
	if l2 != 1 {
		goto aa
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	bi = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bi {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bi + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aj
	k = aj
	goto x
H:
	dl = m.G1
	dm = Fn10147(m, l3, l1+l2<<2, b+152, b+136, l2, aQ, dl+17295)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if dm < 0 {
		goto ae
	}
	if l2 != 0 {
		k = H
		goto x
	}
	if H != 0 {
		k = H
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b+128))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 1
	ai = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ai + 17295
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ai + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ai + 124857
	dn = m.G15
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = m.Env.PyErr_Format(m, do, ai+124398, b+112)
	a = m.M
	goto b
Z:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)))
	bh = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bh {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bh + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aR
	goto H
ad:
	bn = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dx = m.G16
	dy = m.G1
	if bn == dx {
		goto ah
	}
	bo = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[135])))
	dz = m.G35
	if bn != dz {
		goto ai
	}
ah:
	bp = m.Env.PyDict_Size(m, k)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bq {
		R = k
		aV = bp
		aW = 1
		goto J
	}
	br = 1
	*(*int32)(unsafe.Add(a, uint32(k))) = bq + br
	R = k
	aV = bp
	aW = br
J:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = R
	if R != 0 {
		q = R
		bx = aV
		by = aW
		goto K
	}
	aD = 0
	aE = 197
	goto i
K:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = J
	f = J
	bz = J
	d = J
	e = J
	bA = J
	bB = J
aj:
	r = bB
	s = bA
	o = bz
ak:
	t = 0
	dD = Fn10179(m, q, bx, b+148, b+144, b+140, by)
	a = m.M
	switch dD + 1 {
	case 0:
		av = f
		aw = r
		ax = s
		ay = o
		az = 197
		aA = e
		aB = d
		aC = t
		goto al
	case 1:
		goto am
	default:
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if r == 0 {
		goto y
	}
	bC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bC {
		goto y
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bD
	if bD != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
y:
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bE
	an = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if s == bE {
		goto z
	}
	bF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bF {
		goto z
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bG
	if bG != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
z:
	bH = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[136])))
	aY = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[137])))
	dF = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, dE, aY, dF)
	a = m.M
	if S == 0 {
		goto an
	}
	bI = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bI {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bI + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = S
	T = S
ap:
	dJ = m.Env.PyObject_GetOptionalAttr(m, an, T, b+152)
	a = m.M
	if dJ != 0 {
		goto aq
	}
	dK = m.G5
	bP = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < bP {
		goto ar
	}
	dL = m.G5
	*(*int32)(unsafe.Add(a, uint32(dL))) = bP + 1
ar:
	bQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bQ
	c = bQ
as:
	bR = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bR {
		goto L
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bS
	if bS != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
L:
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bT
	if o == bT {
		goto A
	}
	bU = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bU {
		goto A
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bV
	if bV != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	dM = m.G18
	if c == dM {
		goto M
	}
	dN = m.G17
	if c == dN {
		goto M
	}
	dO = m.G5
	if c != dO {
		goto at
	}
M:
	dP = m.G18
	bX = base.B2i32(c == dP)
au:
	if bX == 0 {
		r = aX
		s = an
		o = c
		goto ak
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dQ = m.G13
	if bY == dQ {
		goto av
	}
	dR = m.G14
	if bY != dR {
		goto aw
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bZ != 2 {
		U = bZ
		goto N
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < b1 {
		b2 = b0
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = b1 + 1
	dS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b2 = dS
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ao
	a1 = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < b3 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = b3 + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a1
	g = ao
d:
	if e == 0 {
		goto B
	}
	cd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cd {
		goto B
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ce
	if ce != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cf
	l = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if d == cf {
		goto C
	}
	cg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cg {
		goto C
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ch
	if ch != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	ci = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d3 = m.G14
	if ci == d3 {
		goto az
	}
	d4 = m.G13
	if ci != d4 {
		goto aA
	}
az:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = g
	cj = 0
	ck = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ck {
		a5 = g
		a6 = cj
		ar = cj
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ck + 1
	cl = 0
	a5 = g
	a6 = cl
	ar = cl
O:
	K = f
	p = a5
	L = a6
aB:
	if ar != 0 {
		goto aC
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	d7 = m.G14
	co = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if d6 != d7 {
		goto aD
	}
	if co <= L {
		goto j
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(d8+L<<2)))
	cp = *(*int32)(unsafe.Add(a, uint32(a7)))
	if cp < 1073741824 {
		a9 = a7
		cr = cp
		goto P
	}
	as = a7
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = as
	n = as
	cv = L + 1
aE:
	if K == 0 {
		goto D
	}
	cw = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cw {
		goto D
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cx
	if cx != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
D:
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cy
	cz = m.Env.PyDict_Contains(m, h, n)
	a = m.M
	if cy <= cz {
		goto aF
	}
	Y = n
	Z = 202
	aa = 0
k:
	u = Y
	v = c
	w = Z
	x = g
	y = l
	z = aa
a:
	av = u
	aw = aX
	ax = an
	ay = v
	az = w
	aA = x
	aB = y
	aC = z
al:
	cU = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cU {
		ab = av
		ac = aw
		ad = ax
		ae = ay
		aF = az
		af = aA
		ag = aB
		O = aC
		goto h
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cV
	if cV != 0 {
		ab = av
		ac = aw
		ad = ax
		ae = ay
		aF = az
		af = aA
		ag = aB
		O = aC
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	ab = av
	ac = aw
	ad = ax
	ae = ay
	aF = az
	af = aA
	ag = aB
	O = aC
	goto h
R:
	q = I
	bx = 0
	by = bs
	goto K
ai:
	if bo == 0 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = k
	bs = 0
	I = m.Env.PyObject_VectorcallMethod(m, bo, b+152, int32(-2147483647), bs)
	a = m.M
	if I != 0 {
		goto aH
	}
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bt
	aD = bt
	aE = 197
	goto i
l:
	R = al
	aV = am
	aW = 0
	goto J
aG:
	dC = m.Env.PyObject_GetIter(m, k)
	a = m.M
	al = dC
	am = 0
	goto l
aH:
	bu = *(*int32)(unsafe.Add(a, uint32(I)+4))
	dA = m.G13
	if bu == dA {
		goto R
	}
	dB = m.G14
	if bu == dB {
		goto R
	}
	aT = m.Env.PyObject_GetIter(m, I)
	a = m.M
	aU = 0
	bv = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bv {
		al = aT
		am = aU
		goto l
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bw
	if bw != 0 {
		al = aT
		am = aU
		goto l
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	al = aT
	am = aU
	goto l
E:
	u = f
	v = o
	w = 198
	x = e
	y = d
	z = be
	goto a
F:
	u = f
	v = c
	w = bc
	x = e
	y = d
	z = bd
	goto a
S:
	cP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cP {
		goto T
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cQ
	if cQ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
T:
	cR = 0
	es = Fn10181(m)
	a = m.M
	if es != 0 {
		bc = ap
		bd = cR
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cO
	cS = m.G1
	if P != 0 {
		goto aI
	}
	cT = 27538
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cS + cT
	et = m.G9
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = m.Env.PyErr_Format(m, eu, cS+52812, b+64)
	a = m.M
	u = f
	v = c
	w = ap
	x = e
	y = d
	z = cR
	goto a
aK:
	Y = n
	Z = X
	aa = 0
	goto k
am:
	bL = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bL {
		goto U
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bM
	if bM != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
U:
	bN = *(*int32)(unsafe.Add(a, uint32(h)))
	if bN <= 1073741823 {
		goto aL
	}
	A = f
	B = r
	C = h
	D = s
	E = o
	F = e
	G = d
	goto c
an:
	bJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bJ == 0 {
		goto V
	}
	dG = m.G22
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = m.Env.PyErr_GivenExceptionMatches(m, bJ, dH)
	a = m.M
	if dI != 0 {
		goto aM
	}
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bK
	be = bK
	goto E
V:
	aZ = Fn10030(m, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aZ
	if aZ != 0 {
		T = aZ
		goto ap
	}
	be = t
	goto E
aM:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto V
aL:
	bO = bN + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = bO
	aI = f
	aJ = r
	aK = h
	bf = bO
	aL = s
	aM = o
	aN = e
	aO = d
	goto I
aq:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a0
	if a0 == 0 {
		be = t
		goto E
	}
	c = a0
	goto as
at:
	bW = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= bW {
		bX = bW
		goto au
	}
	u = f
	v = c
	w = 199
	x = e
	y = d
	z = 0
	goto a
aw:
	ap = 200
	i = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if i == 0 {
		bc = ap
		bd = t
		goto F
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(d0)+112))
	P = m.T0[a4].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = P
	if P != 0 {
		goto aN
	}
	cO = 0
	goto S
aO:
	V = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = V
	b8 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b8 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = b8 + 1
aP:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a3
	b9 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < b9 {
		g = V
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = b9 + 1
	g = V
	goto d
N:
	if U < 3 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	dT = m.G1
	dU = m.G9
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = m.Env.PyErr_Format(m, dV, dT+124482, b+32)
	a = m.M
	u = f
	v = c
	w = 200
	x = e
	y = d
	z = t
	goto a
av:
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if b4 == 2 {
		goto aO
	}
	U = b4
	goto N
aQ:
	a2 = 0
	b5 = 200
	if U < a2 {
		bc = b5
		bd = a2
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = U
	b6 = m.G1
	if U == 1 {
		goto aR
	}
	b7 = 27538
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b6 + b7
	dX = m.G9
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = m.Env.PyErr_Format(m, dY, b6+52812, b+48)
	a = m.M
	u = f
	v = c
	w = b5
	x = e
	y = d
	z = a2
	goto a
aR:
	b7 = 124857
	goto aS
aN:
	ca = m.T0[a4].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ca
	if ca == 0 {
		cO = 1
		goto S
	}
	d1 = m.T0[a4].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	d2 = Fn10180(m, d1)
	a = m.M
	if !(0 <= d2) {
		u = f
		v = c
		w = ap
		x = e
		y = d
		z = i
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cb {
		g = P
		goto d
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cc
	if cc != 0 {
		g = P
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	g = P
	goto d
aA:
	aq = m.Env.PyObject_GetIter(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aq
	cm = 201
	if aq == 0 {
		Y = f
		Z = cm
		aa = t
		goto k
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(d5)+112))
	if cn == 0 {
		Y = f
		Z = cm
		aa = t
		goto k
	}
	a5 = aq
	a6 = -1
	ar = cn
	goto O
j:
	ct = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ct {
		goto W
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cu
	if cu != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	f = K
	bz = c
	d = l
	e = g
	bA = an
	bB = aX
	goto aj
aC:
	ba = m.T0[ar].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ba
	if ba != 0 {
		n = ba
		cv = L
		goto aE
	}
	cs = m.Env.PyErr_Occurred(m)
	a = m.M
	if cs == 0 {
		goto j
	}
	d9 = m.G25
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = Fn10051(m, cs, ea)
	a = m.M
	if eb != 0 {
		goto aT
	}
	Y = K
	Z = 201
	aa = t
	goto k
P:
	*(*int32)(unsafe.Add(a, uint32(a9))) = cr + 1
	as = a9
	goto Q
aD:
	if co <= L {
		goto j
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(p+L<<2+16)))
	cq = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < cq {
		as = a8
		goto Q
	}
	a9 = a8
	cr = cq
	goto P
aT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
aF:
	if cz != 1 {
		goto aU
	}
	ec = m.Env.PyDict_GetItemRef(m, h, n, b+152)
	a = m.M
	if ec != 0 {
		goto e
	}
	ed = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(ed)+87)))
	if ee&4 == 0 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	W = m.Env.PyTuple_Pack(m, int32(1), b+16)
	a = m.M
	if W == 0 {
		goto e
	}
	ef = m.G36
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	m.Env.PyErr_SetObject(m, eg, W)
	a = m.M
	cA = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cA {
		goto e
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cB
	if cB != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
e:
	j = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = j
	bb = 203
	if j == 0 {
		X = bb
		goto f
	}
	ej = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ek = m.G14
	if ej != ek {
		goto aW
	}
	cC = *(*int32)(unsafe.Add(a, uint32(j)+16))
	at = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if cC <= at {
		goto X
	}
	if at <= cC>>1 {
		goto X
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cD {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = cD + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = at + 1
	el = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(el+at<<2))) = l
m:
	cH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cH {
		goto n
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cI
	if cI == 0 {
		cN = j
		goto Y
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	er = *(*int32)(unsafe.Add(a, uint32(b)+140))
	K = n
	p = er
	L = cv
	goto aB
f:
	goto aK
Y:
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
	goto n
aU:
	N = m.Env.PyList_New(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = N
	cJ = 205
	if N == 0 {
		X = cJ
		goto f
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cK {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = cK + 1
aY:
	ep = *(*int32)(unsafe.Add(a, uint32(N)+12))
	*(*int32)(unsafe.Add(a, uint32(ep))) = l
	eq = m.Env.PyDict_SetItem(m, h, n, N)
	a = m.M
	if eq < 0 {
		X = cJ
		goto f
	}
	cL = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cL {
		goto n
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cM
	if cM != 0 {
		goto n
	}
	cN = N
	goto Y
aV:
	eh = m.G36
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	m.Env.PyErr_SetObject(m, ei, n)
	a = m.M
	goto e
aW:
	en = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = j
	cE = 0
	au = m.Env.PyObject_VectorcallMethod(m, eo, b+152, int32(-2147483646), cE)
	a = m.M
	if au == cE {
		X = bb
		goto f
	}
	cF = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cF {
		goto m
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = cG
	if cG != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	goto m
X:
	em = m.Env.PyList_Append(m, j, l)
	a = m.M
	if 0 <= em {
		goto m
	}
	X = bb
	goto f
aI:
	cT = 124857
	goto aJ
ab:
	ew = *(*int32)(unsafe.Add(a, uint32(h)))
	aI = ab
	aJ = ac
	aK = 0
	bf = ew
	aL = ad
	aM = ae
	aN = af
	aO = ag
	goto I
}
func Fn11158(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cB, b, av, cC, N, aw, X, ax, Y, ay, Z, cD, cE, aa, az, ab int32
	var aA, O, cF, cG, cH, ac, cI, cJ, aB, ad, ae, aC, cK, aD, aE, af int32
	var s, t, cL, cM, cN, cO, aF, aG, c, cP, ag, cQ, A, aH, aI, cR int32
	var cS, cT, aJ, f, cU, aK, cV, aL, cW, cX, h, aM, cY, ah, cZ, B int32
	var aN, aO, c0, c1, c2, aP, u, c3, c4, ai, aj, aQ, aR, aS, aT, C int32
	var aU, v, aV, i, aW, aX, aY, aZ, a0, a1, a2, a3, c5, c6, c7, c8 int32
	var a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, c9, ak, be, da, db, bf int32
	var bg, dc, dd, j, bh, bi, de, df, dg, dh, bj, bk, bl, bm, di, bn int32
	var dj, al, dk, D, bo, bp, dl, dm, dn, bq, e, br, do, am, dp, E int32
	var bs, bt, dq, dr, ds, bu, k, dt, bv, du, bw, dv, dw, w, dx, dy int32
	var an, ao, bx, by, bz, bA, x, F, bB, bC, G, bD, bE, bF, bG, bH int32
	var bI, dz, dA, ap, aq, bJ, bK, bL, bM, y, bN, bO, H, l, bP, bQ int32
	var bR, bS, bT, bU, ar, dB, dC, dD, dE, bV, bW, bX, bY, dF, bZ, dG int32
	var b0, dH, dI, g, dJ, dK, dL, dM, b1, b2, b3, b4, dN, b5, dO, b6 int32
	var dP, dQ, r, b7, z, b8, b9, n, ca, cb, dR, dS, dT, dU, cc, cd int32
	var ce, cf, dV, dW, as, cg, dX, dY, P, I, Q, ch, ci, cj, ck, cl int32
	var cm, J, cn, R, dZ, co, d0, d1, o, p, cp, cq, at, au, d, cr int32
	var q, S, cs, ct, T, cu, cv, K, U, d2, d3, d4, V, cw, cx, W int32
	var cy, cz, cA, L int32
	var d5 int64
	_, _ = cH, d4
	cB = m.G0
	b = cB - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	av = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cC
	d5 = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d5
	if l3 == 0 {
		goto q
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if N < 0 {
		goto e
	}
	if N == 0 {
		goto q
	}
	aw = l1 + l2<<2
	switch l2 {
	case 0:
		goto ac
	case 1:
		goto r
	case 2:
		goto ad
	default:
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 5510
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O + 27538
	cF = m.G15
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = m.Env.PyErr_Format(m, cG, O+124398, b)
	a = m.M
f:
	W = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if W == 0 {
		goto j
	}
	cy = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cy {
		goto j
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cz
	if cz != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
j:
	cA = m.G1
	Fn11015(m, cA+5467, 231, cA+2158)
	a = m.M
	L = 0
g:
	m.G0 = b + 80
	return L
e:
	V = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if V == 0 {
		goto f
	}
	cw = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cw {
		goto f
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cx
	if cx != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U + 5510
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U + 27538
	d2 = m.G15
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = m.Env.PyErr_Format(m, d3, U+124398, b+32)
	a = m.M
	goto e
af:
	K = s + 2
	goto c
ag:
	K = s + 3
	goto c
h:
	aG = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	cP = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[141])))
	ag = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[142])))
	cQ = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, cP, ag, cQ)
	a = m.M
	if A == 0 {
		goto ah
	}
	aH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aH {
		f = A
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aH + 1
	f = A
s:
	cU = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[143])))
	cV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(cV)+72))
	if aL == 0 {
		goto ai
	}
	cW = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, c, aK)
	a = m.M
	h = cW
aj:
	if h == 0 {
		goto k
	}
	aM = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[141])))
	ah = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[144])))
	cZ = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, cY, ah, cZ)
	a = m.M
	if B == 0 {
		goto ak
	}
	aN = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aN {
		u = B
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aN + 1
	u = B
t:
	c3 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c4 = m.G12
	if c3 == c4 {
		goto al
	}
	C = f
	aU = b + 68
	v = 0
	aV = -2147483646
am:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	i = Fn11003(m, C, aU, aV)
	a = m.M
	if v == 0 {
		goto l
	}
	aW = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aW {
		goto l
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aX
	if aX != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
l:
	aY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aY {
		goto u
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aZ
	if aZ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	a0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a0 {
		goto v
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a1
	if a1 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
v:
	a2 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a2 {
		goto w
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a3
	if a3 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
w:
	if i != 0 {
		goto an
	}
	d = 235
a:
	cr = m.G1
	Fn11015(m, cr+5467, d, cr+2158)
	a = m.M
	q = 0
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if S == 0 {
		goto m
	}
	cs = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cs {
		goto m
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ct
	if ct != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
m:
	T = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if T == 0 {
		L = q
		goto g
	}
	cu = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cu {
		L = q
		goto g
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cv
	if cv != 0 {
		L = q
		goto g
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	L = q
	goto g
x:
	aB = (2 - l2) & 3
	if aB == 0 {
		af = l2
		goto ao
	}
	ad = l2
	ae = b + 56 + l2<<2
	aC = aB
ap:
	cK = *(*int32)(unsafe.Add(a, uint32(ae)))
	if cK == 0 {
		K = ad
		goto c
	}
	aD = ad + 1
	aE = aC + -1
	if aE != 0 {
		ad = aD
		ae = ae + 4
		aC = aE
		goto ap
	}
	af = aD
ao:
	if uint32(l2+1) < 3 {
		goto h
	}
	s = af
	t = b + 56 + af<<2
aq:
	cL = *(*int32)(unsafe.Add(a, uint32(t)))
	if cL == 0 {
		K = s
		goto c
	}
	cM = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if cM != 0 {
		goto ar
	}
	K = s + 1
	goto c
ac:
	ac = 0
	cI = m.G1
	cJ = Fn11120(m, l3, aw, b+64, ac, b+56, l2, N, cI+5510, ac)
	a = m.M
	if cJ < ac {
		goto e
	}
	goto x
q:
	if l2 != 2 {
		goto ae
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < az {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = az + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aA {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aA + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab
	goto h
r:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ay {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ay + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Y
	Z = 0
	cD = m.G1
	cE = Fn11120(m, l3, aw, b+64, Z, b+56, l2, N, cD+5510, Z)
	a = m.M
	if cE < Z {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto x
ad:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ax {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ax + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X
	goto r
ar:
	cN = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if cN == 0 {
		goto af
	}
	cO = *(*int32)(unsafe.Add(a, uint32(t+12)))
	if cO == 0 {
		goto ag
	}
	aF = s + 4
	if aF != 2 {
		s = aF
		t = t + 16
		goto aq
	}
	goto h
ah:
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI == 0 {
		goto y
	}
	cR = m.G22
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = m.Env.PyErr_GivenExceptionMatches(m, aI, cS)
	a = m.M
	if cT != 0 {
		goto aw
	}
	d = 235
	goto a
y:
	aJ = Fn11018(m, ag)
	a = m.M
	if aJ != 0 {
		f = aJ
		goto s
	}
	d = 235
	goto a
aw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
ai:
	cX = m.Env.PyObject_GetAttr(m, c, aK)
	a = m.M
	h = cX
	goto aj
n:
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	d = at
	goto a
b:
	cp = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cp {
		d = o
		goto a
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cq
	if cq != 0 {
		d = o
		goto a
	}
	at = o
	au = p
	goto n
z:
	bc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bc {
		goto A
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bd
	if bd != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
A:
	if bb == 0 {
		goto ax
	}
	c9 = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[145])))
	be = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < be {
		q = ak
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = be + 1
	da = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[145])))
	q = db
	goto d
k:
	a5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a5 {
		goto B
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a6
	if a6 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	a7 = 235
	if h == 0 {
		d = a7
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a8 {
		d = a7
		goto a
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a9
	ba = 235
	if a9 != 0 {
		d = ba
		goto a
	}
	at = ba
	au = h
	goto n
ak:
	aO = m.Env.PyErr_Occurred(m)
	a = m.M
	if aO == 0 {
		goto ay
	}
	c0 = m.G22
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = m.Env.PyErr_GivenExceptionMatches(m, aO, c1)
	a = m.M
	if c2 == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ay:
	aP = Fn11018(m, ah)
	a = m.M
	if aP == 0 {
		goto k
	}
	u = aP
	goto t
al:
	ai = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aQ {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aQ + 1
az:
	aR = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aR {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aR + 1
aA:
	aS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aS {
		goto C
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aT
	if aT != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	C = ai
	aU = b + 64
	v = aj
	aV = 3
	goto am
an:
	c5 = m.G18
	if i == c5 {
		goto D
	}
	c6 = m.G17
	if i == c6 {
		goto D
	}
	c7 = m.G5
	if i != c7 {
		goto aB
	}
D:
	c8 = m.G18
	bb = base.B2i32(i == c8)
	goto z
aB:
	a4 = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= a4 {
		bb = a4
		goto z
	}
	o = 235
	p = i
	goto b
ax:
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bf {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bf + 1
aC:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bg
	dc = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	j = m.Env.PyObject_VectorcallMethod(m, dd, b+64, int32(-2147483647), bg)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bh {
		goto E
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bi
	if bi != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
E:
	if j == 0 {
		d = 238
		goto a
	}
	de = m.G18
	if j == de {
		goto F
	}
	df = m.G17
	if j == df {
		goto F
	}
	dg = m.G5
	if j != dg {
		goto aD
	}
F:
	dh = m.G18
	bk = base.B2i32(j == dh)
aE:
	bl = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bl {
		goto G
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bm
	if bm != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
G:
	di = m.G17
	if bk != 0 {
		J = di
		goto H
	}
	bn = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[141])))
	al = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[147])))
	dk = *(*int32)(unsafe.Add(a, uint32(al)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, dj, al, dk)
	a = m.M
	if D == 0 {
		goto aF
	}
	bo = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bo {
		e = D
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bo + 1
	e = D
I:
	br = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[141])))
	am = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[148])))
	dp = *(*int32)(unsafe.Add(a, uint32(am)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, do, am, dp)
	a = m.M
	if E == 0 {
		goto aG
	}
	bs = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bs {
		k = E
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bs + 1
	k = E
J:
	dt = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[149])))
	du = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(du)+72))
	if bw == 0 {
		goto aH
	}
	dv = m.T0[bw].(func(*base.Module, int32, int32) int32)(m, c, bv)
	a = m.M
	w = dv
aI:
	if w == 0 {
		I = k
		Q = e
		goto K
	}
	dx = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dy = m.G12
	if dx == dy {
		goto aJ
	}
	x = 0
	F = k
	bB = b + 68
	bC = -2147483647
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	G = Fn11003(m, F, bB, bC)
	a = m.M
	if x == 0 {
		goto o
	}
	bD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bD {
		goto o
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bE
	if bE != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
o:
	bF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bF {
		goto L
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bG
	if bG != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
L:
	bH = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bH {
		goto M
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bI
	if bI != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
M:
	if G == 0 {
		P = e
		goto i
	}
	dz = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dA = m.G12
	if dz == dA {
		goto aL
	}
	y = 0
	bN = -2147483647
	bO = b + 68
	H = e
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	l = Fn11003(m, H, bO, bN)
	a = m.M
	if y == 0 {
		goto p
	}
	bP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bP {
		goto p
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bQ
	if bQ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
p:
	bR = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bR {
		goto N
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bS
	if bS != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
N:
	bT = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bT {
		goto O
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bU
	if bU != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
O:
	ar = 240
	if l == 0 {
		d = ar
		goto a
	}
	dB = m.G18
	if l == dB {
		goto P
	}
	dC = m.G17
	if l == dC {
		goto P
	}
	dD = m.G5
	if l != dD {
		goto aN
	}
P:
	dE = m.G18
	bW = base.B2i32(l == dE)
aO:
	bX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bX {
		goto Q
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bY
	if bY != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Q:
	if bW == 0 {
		goto R
	}
	dF = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[150])))
	dG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(dG)+72))
	if b0 == 0 {
		goto aP
	}
	dH = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, c, bZ)
	a = m.M
	g = dH
aQ:
	if g == 0 {
		d = ar
		goto a
	}
	dJ = m.G18
	if g == dJ {
		goto S
	}
	dK = m.G17
	if g == dK {
		goto S
	}
	dL = m.G5
	if g != dL {
		goto aR
	}
S:
	dM = m.G18
	b2 = base.B2i32(g == dM)
aS:
	b3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b3 {
		goto T
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b4
	if b4 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
T:
	if b2 == 0 {
		goto R
	}
	dN = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[150])))
	dO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(dO)+72))
	if b6 == 0 {
		goto aT
	}
	dP = m.T0[b6].(func(*base.Module, int32, int32) int32)(m, c, b5)
	a = m.M
	r = dP
aU:
	if r == 0 {
		d = ar
		goto a
	}
	b7 = 240
	z = Fn11159(m, r)
	a = m.M
	if z == 0 {
		o = b7
		p = r
		goto b
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b8 {
		goto U
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b9
	if b9 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
U:
	n = Fn11160(m, z)
	a = m.M
	if n == 0 {
		P = z
		goto i
	}
	ca = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ca {
		goto V
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cb
	if cb != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
V:
	dR = m.G18
	if n == dR {
		goto W
	}
	dS = m.G17
	if n == dS {
		goto W
	}
	dT = m.G5
	if n != dT {
		goto aV
	}
W:
	dU = m.G18
	cd = base.B2i32(n == dU)
aW:
	ce = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ce {
		goto X
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cf
	if cf != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
X:
	dV = m.G18
	if cd != 0 {
		J = dV
		goto H
	}
R:
	dW = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[145])))
	cg = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cg {
		q = as
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = cg + 1
	dX = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[145])))
	q = dY
	goto d
aD:
	bj = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if 0 <= bj {
		bk = bj
		goto aE
	}
	o = 238
	p = j
	goto b
H:
	cn = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cn {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cn + 1
aX:
	R = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if R != 0 {
		goto aY
	}
	o = 245
	p = J
	goto b
aF:
	bp = m.Env.PyErr_Occurred(m)
	a = m.M
	if bp == 0 {
		goto Y
	}
	dl = m.G22
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = m.Env.PyErr_GivenExceptionMatches(m, bp, dm)
	a = m.M
	if dn != 0 {
		goto aZ
	}
	d = 240
	goto a
Y:
	bq = Fn11018(m, al)
	a = m.M
	if bq != 0 {
		e = bq
		goto I
	}
	d = 240
	goto a
aZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Y
K:
	ch = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ch {
		goto Z
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ci
	if ci != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
Z:
	cj = 240
	if I == 0 {
		d = cj
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ck {
		d = cj
		goto a
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cl
	cm = 240
	if cl == 0 {
		at = cm
		au = I
		goto n
	}
	d = cm
	goto a
i:
	I = 0
	Q = P
	goto K
aG:
	bt = m.Env.PyErr_Occurred(m)
	a = m.M
	if bt == 0 {
		goto a0
	}
	dq = m.G22
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = m.Env.PyErr_GivenExceptionMatches(m, bt, dr)
	a = m.M
	if ds == 0 {
		P = e
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a0:
	bu = Fn11018(m, am)
	a = m.M
	if bu == 0 {
		P = e
		goto i
	}
	k = bu
	goto J
aH:
	dw = m.Env.PyObject_GetAttr(m, c, bv)
	a = m.M
	w = dw
	goto aI
aJ:
	an = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bx {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bx + 1
a1:
	by = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < by {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = by + 1
a2:
	bz = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bz {
		goto aa
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bA
	if bA != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aa:
	x = ao
	F = an
	bB = b + 64
	bC = 2
	goto aK
aL:
	ap = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bJ {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bJ + 1
a3:
	bK = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bK {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bK + 1
a4:
	bL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bL {
		goto ab
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bM
	if bM != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ab:
	y = aq
	bN = 2
	bO = b + 64
	H = ap
	goto aM
aN:
	bV = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= bV {
		bW = bV
		goto aO
	}
	o = 240
	p = l
	goto b
aP:
	dI = m.Env.PyObject_GetAttr(m, c, bZ)
	a = m.M
	g = dI
	goto aQ
aR:
	b1 = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= b1 {
		b2 = b1
		goto aS
	}
	o = 240
	p = g
	goto b
aT:
	dQ = m.Env.PyObject_GetAttr(m, c, b5)
	a = m.M
	r = dQ
	goto aU
aV:
	cc = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if cc < 0 {
		o = b7
		p = n
		goto b
	}
	cd = cc
	goto aW
aY:
	dZ = m.G18
	co = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < co {
		goto a5
	}
	d0 = m.G18
	*(*int32)(unsafe.Add(a, uint32(d0))) = co + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = J
	d1 = m.G18
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = d1
	q = R
	goto d
}
func Fn11717(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aX, cS, b, aY, V, aZ, ao, a0, ap, a1, aq, a2, ar, cT, cU, as int32
	var a3, at, a4, au, a5, W, cV, cW, cX, av, cY, cZ, a6, a7, aw, ax int32
	var c0, ay, az, w, x, c1, c2, c3, c4, a8, y, aA, aB, z, c5, a9 int32
	var c6, ba, c7, c8, c, aC, c9, d, da, db, dc, dd, de, aD, bb, bc int32
	var bd, be, bf, df, aE, dg, H, bg, bh, dh, di, dj, bi, aF, I, aG int32
	var bj, bk, bl, bm, bn, bo, dk, aH, dl, J, bp, bq, dm, dn, do, br int32
	var o, bs, X, bt, bu, bv, bw, dp, aI, dq, K, bx, by, dr, ds, dt int32
	var bz, p, bA, bB, bC, bD, bE, bF, L, bG, du, dv, bH, bI, bJ, dw int32
	var aJ, dx, N, bK, bL, dy, dz, dA, bM, aK, A, B, bN, bO, aL, aM int32
	var bP, bQ, q, O, Y, Z, bR, aN, bS, bT, aa, dB, dC, dD, aO, bU int32
	var dE, bV, dF, dG, g, h, dH, ab, dI, dJ, dK, bW, C, bX, bY, dL int32
	var dM, P, bZ, b0, aP, dN, dO, Q, b1, b2, R, dP, b3, b4, r, s int32
	var aQ, aR, aS, dQ, dR, dS, dT, dU, dV, i, dW, b5, dX, b6, dY, dZ int32
	var t, b7, d0, d1, ac, aT, b8, b9, ca, cb, S, D, cc, cd, ce, aU int32
	var cf, cg, ch, ci, cj, ck, cl, ad, aV, E, F, cm, j, k, l, n int32
	var ae, cn, co, cp, cq, cr, cs, ct, e, f, G, af, cu, cv, ag, cw int32
	var cx, cy, cz, cA, cB, cC, aW, u, cD, cE, v, ah, cF, cG, ai, cH int32
	var cI, aj, cJ, cK, T, ak, d2, d3, d4, al, cL, cM, am, cN, cO, an int32
	var cP, cQ, cR, U int32
	var d5, d6 int64
	_, _ = cX, d4
	aX = 0
	cS = m.G0
	b = cS - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	aY = m.G1
	d5 = *(*int64)(unsafe.Add(a, uint32(aY)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(aY)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d6
	if l3 == aX {
		goto x
	}
	V = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if V < 0 {
		goto f
	}
	if V == 0 {
		goto x
	}
	aZ = l1 + l2<<2
	switch l2 {
	case 0:
		goto Z
	case 1:
		goto y
	case 2:
		goto z
	case 3:
		goto aa
	default:
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = W + 58755
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = W + 27538
	cV = m.G15
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = m.Env.PyErr_Format(m, cW, W+124398, b)
	a = m.M
g:
	am = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if am == 0 {
		goto l
	}
	cN = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cN {
		goto l
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cO
	if cO != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
l:
	an = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if an == 0 {
		goto m
	}
	cP = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cP {
		goto m
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cQ
	if cQ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
m:
	cR = m.G1
	Fn11507(m, cR+58725, 1035, cR+2541)
	a = m.M
	U = 0
h:
	m.G0 = b + 128
	return U
f:
	al = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if al == 0 {
		goto g
	}
	cL = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cL {
		goto g
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cM
	if cM != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ak + 58755
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ak + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ak + 27538
	d2 = m.G15
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = m.Env.PyErr_Format(m, d3, ak+124398, b+32)
	a = m.M
	goto f
ac:
	T = x + 2
	goto c
ad:
	T = x + 3
	goto c
ae:
	T = l2 + ax
	goto c
i:
	y = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+92))
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = z
	c5 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[153])))
	c6 = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(c6)+72))
	if ba == z {
		goto af
	}
	c7 = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, aB, a9)
	a = m.M
	c = c7
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c
	if c != 0 {
		goto ah
	}
	cs = 1040
ai:
	ct = 0
	e = ct
	f = ct
	G = cs
d:
	af = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if af == 0 {
		goto n
	}
	cu = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cu {
		goto n
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cv
	if cv != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
n:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ag == 0 {
		goto o
	}
	cw = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cw {
		goto o
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cx
	if cx != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
o:
	if e == 0 {
		goto p
	}
	cy = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cy {
		goto p
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cz
	if cz != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	if f == 0 {
		goto q
	}
	cA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cA {
		goto q
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cB
	if cB != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	cC = m.G1
	Fn11507(m, cC+58725, G, cC+2541)
	a = m.M
	aW = 0
	if c == aW {
		v = aW
		goto r
	}
	u = aW
j:
	cD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cD {
		v = u
		goto r
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cE
	if cE != 0 {
		v = u
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	v = u
r:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ah == 0 {
		goto s
	}
	cF = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cF {
		goto s
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cG
	if cG != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
s:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ai == 0 {
		goto t
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cH {
		goto t
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cI
	if cI != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
t:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aj == 0 {
		U = v
		goto h
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cJ {
		U = v
		goto h
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cK
	if cK != 0 {
		U = v
		goto h
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	U = v
	goto h
A:
	a6 = 3
	a7 = l2 & a6
	if a7 == a6 {
		az = l2
		goto aj
	}
	aw = b + 88 + l2<<2
	ax = 0
ak:
	c0 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if c0 == 0 {
		goto ae
	}
	ay = ax + 1
	if a7^ay != 3 {
		aw = aw + 4
		ax = ay
		goto ak
	}
	az = l2 + ay
aj:
	if uint32(l2) < 3 {
		goto i
	}
	w = b + 88 + az<<2
	x = az
al:
	c1 = *(*int32)(unsafe.Add(a, uint32(w)))
	if c1 == 0 {
		T = x
		goto c
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if c2 != 0 {
		goto am
	}
	T = x + 1
	goto c
Z:
	av = 0
	cY = m.G1
	cZ = Fn11625(m, l3, aZ, b+64, av, b+88, l2, V, cY+58755, av)
	a = m.M
	if cZ < av {
		goto f
	}
	goto A
x:
	if l2 != 3 {
		goto ab
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < a3 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = a3 + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = as
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < a4 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = a4 + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = at
	au = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < a5 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = a5 + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = au
	goto i
y:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < a2 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = a2 + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aq
	ar = 0
	cT = m.G1
	cU = Fn11625(m, l3, aZ, b+64, ar, b+88, l2, V, cT+58755, ar)
	a = m.M
	if cU < ar {
		goto f
	}
	if 2 < uint32(l2) {
		goto i
	}
	goto A
z:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < a1 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = a1 + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ap
	goto y
aa:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < a0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = a0 + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ao
	goto z
am:
	c3 = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if c3 == 0 {
		goto ac
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(w+12)))
	if c4 == 0 {
		goto ad
	}
	a8 = x + 4
	if a8 != 3 {
		w = w + 16
		x = a8
		goto al
	}
	goto i
af:
	c8 = m.Env.PyObject_GetAttr(m, aB, a9)
	a = m.M
	c = c8
	goto ag
ah:
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aC
	c9 = m.G16
	d = m.Env.PyObject_RichCompare(m, c, c9, int32(2))
	a = m.M
	if d == aC {
		cr = aC
		goto B
	}
	da = m.G18
	if d == da {
		goto C
	}
	db = m.G17
	if d == db {
		goto C
	}
	dc = m.G5
	if d != dc {
		goto at
	}
C:
	dd = m.G18
	aD = base.B2i32(d == dd)
au:
	bb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bb {
		goto D
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bc
	if bc != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
D:
	bd = 0
	be = 1042
	if aD < bd {
		E = bd
		F = be
		goto a
	}
	if aD != 0 {
		goto av
	}
	bf = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[154])))
	aE = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[155])))
	dg = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, df, aE, dg)
	a = m.M
	if H == 0 {
		goto aw
	}
	bg = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bg {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bg + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = H
	I = H
ay:
	aG = 0
	bj = Fn11692(m, c, I)
	a = m.M
	if bj < aG {
		E = aG
		F = be
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bk {
		goto E
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bl
	if bl != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
E:
	if bj == 0 {
		goto az
	}
av:
	bm = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bm {
		u = y
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bm + 1
	u = y
	goto j
B:
	e = 0
	f = cr
	G = 1042
	goto d
at:
	de = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	aD = de
	goto au
e:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ae == 0 {
		goto u
	}
	cn = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cn {
		goto u
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = co
	if co != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
u:
	if j == 0 {
		e = k
		f = l
		G = n
		goto d
	}
	cp = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cp {
		e = k
		f = l
		G = n
		goto d
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cq
	if cq != 0 {
		e = k
		f = l
		G = n
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	e = k
	f = l
	G = n
	goto d
a:
	cm = 0
	j = cm
	k = cm
	l = E
	n = F
	goto e
az:
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bn {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bn + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c
	bo = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[154])))
	aH = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[156])))
	dl = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, dk, aH, dl)
	a = m.M
	if J == 0 {
		goto aB
	}
	bp = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bp {
		o = J
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bp + 1
	o = J
F:
	bs = 0
	X = 1044
	bt = Fn11692(m, c, o)
	a = m.M
	if bs <= bt {
		goto aC
	}
	j = o
	k = 0
	l = bs
	n = X
	goto e
aw:
	bh = m.Env.PyErr_Occurred(m)
	a = m.M
	if bh == 0 {
		goto G
	}
	dh = m.G22
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_GivenExceptionMatches(m, bh, di)
	a = m.M
	if dj != 0 {
		goto aD
	}
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bi
	cr = bi
	goto B
G:
	aF = Fn11510(m, aE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aF
	if aF != 0 {
		I = aF
		goto ay
	}
	cs = 1042
	goto ai
aD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto G
H:
	E = aG
	F = 1044
	goto a
aB:
	bq = m.Env.PyErr_Occurred(m)
	a = m.M
	if bq == 0 {
		goto aE
	}
	dm = m.G22
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = m.Env.PyErr_GivenExceptionMatches(m, bq, dn)
	a = m.M
	if do == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aE:
	br = Fn11510(m, aH)
	a = m.M
	if br == 0 {
		goto H
	}
	o = br
	goto F
aC:
	bu = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bu {
		goto I
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bv
	if bv != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
I:
	if bt != 0 {
		goto aF
	}
	bw = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[154])))
	aI = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[157])))
	dq = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, dp, aI, dq)
	a = m.M
	if K == 0 {
		goto aG
	}
	bx = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bx {
		p = K
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bx + 1
	p = K
J:
	bA = 0
	bB = Fn11692(m, c, p)
	a = m.M
	if bA <= bB {
		goto aH
	}
	j = p
	k = 0
	l = bA
	n = X
	goto e
v:
	E = 0
	F = aV
	goto a
K:
	dW = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[158])))
	dX = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(dX)+72))
	if b6 == 0 {
		goto aI
	}
	dY = m.T0[b6].(func(*base.Module, int32, int32) int32)(m, aA, b5)
	a = m.M
	t = dY
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = t
	b7 = 1045
	if t == 0 {
		aV = b7
		goto v
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d1 = m.G12
	if d0 == d1 {
		goto aK
	}
	S = i
	D = 0
	cc = b + 68
	cd = -2147483646
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	ce = 0
	aU = Fn11494(m, S, cc, cd, ce)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aU
	if D == ce {
		goto w
	}
	cf = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cf {
		goto w
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cg
	if cg != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
w:
	ch = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ch {
		goto L
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ci
	if ci != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
L:
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ck {
		goto M
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cl
	if cl != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
M:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ad
	if aU == ad {
		j = ad
		k = ad
		l = cj
		n = b7
		goto e
	}
	u = aU
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = O
	bR = 0
	aN = Fn11494(m, q, Y, Z, bR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aN
	Fn11476(m, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bS {
		goto N
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bT
	if bT != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
N:
	if aN != 0 {
		goto aM
	}
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aa
	dB = m.G15
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = Fn11660(m, L, dC)
	a = m.M
	if dD != 0 {
		goto aN
	}
	r = 0
	s = 1049
b:
	aQ = 0
	aR = r
	aS = s
O:
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	dR = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dS = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn11661(m, L, dQ, dR, dS)
	a = m.M
	j = aa
	k = aQ
	l = aR
	n = aS
	goto e
aO:
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = A
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bN {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bN + 1
aP:
	bO = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bO {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bO + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = B
	aL = 2
	aM = b + 64
	bP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bP {
		q = B
		O = A
		Y = aM
		Z = aL
		goto k
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bQ
	if bQ != 0 {
		q = B
		O = A
		Y = aM
		Z = aL
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = B
	O = A
	Y = aM
	Z = aL
	goto k
P:
	bJ = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[154])))
	aJ = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[156])))
	dx = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, dw, aJ, dx)
	a = m.M
	if N == 0 {
		goto aR
	}
	bK = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bK {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bK + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = N
	i = N
	goto K
aF:
	bH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bH {
		goto Q
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bI
	if bI != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	goto P
aG:
	by = m.Env.PyErr_Occurred(m)
	a = m.M
	if by == 0 {
		goto aT
	}
	dr = m.G22
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = m.Env.PyErr_GivenExceptionMatches(m, by, ds)
	a = m.M
	if dt == 0 {
		aV = X
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aT:
	bz = Fn11510(m, aI)
	a = m.M
	if bz == 0 {
		aV = X
		goto v
	}
	p = bz
	goto J
aH:
	bC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bC {
		goto R
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bD
	if bD != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
R:
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bE {
		goto S
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bF
	if bF != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	if bB != 0 {
		goto P
	}
	L = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn11662(m, L, b+112, b+108, b+104)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bG {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bG + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	du = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dv = m.G12
	if du == dv {
		goto aO
	}
	q = c
	O = 0
	Y = b + 68
	Z = -2147483647
	goto k
aR:
	bL = m.Env.PyErr_Occurred(m)
	a = m.M
	if bL == 0 {
		goto T
	}
	dy = m.G22
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = m.Env.PyErr_GivenExceptionMatches(m, bL, dz)
	a = m.M
	if dA != 0 {
		goto aV
	}
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bM
	E = bM
	F = 1045
	goto a
T:
	aK = Fn11510(m, aJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aK
	if aK != 0 {
		i = aK
		goto K
	}
	E = 0
	F = 1045
	goto a
aV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto T
aM:
	dT = *(*int32)(unsafe.Add(a, uint32(b)+112))
	dU = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dV = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn11661(m, L, dT, dU, dV)
	a = m.M
	u = aN
	goto j
aN:
	aO = m.G1
	Fn11507(m, aO+58725, 1049, aO+2541)
	a = m.M
	Fn11653(m, L, b+124, b+116, b+120)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[159])))
	dE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(dE)+72))
	if bV == 0 {
		goto aW
	}
	dF = m.T0[bV].(func(*base.Module, int32, int32) int32)(m, c, bU)
	a = m.M
	g = dF
aX:
	h = 1051
	if g != 0 {
		goto aY
	}
	r = 0
	s = h
	goto b
aW:
	dG = m.Env.PyObject_GetAttr(m, c, bU)
	a = m.M
	g = dG
	goto aX
aY:
	dH = m.G1
	ab = m.Env.PyObject_Repr(m, g)
	a = m.M
	if ab == 0 {
		aQ = g
		aR = 0
		aS = h
		goto O
	}
	dI = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[160])))
	dJ = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	dK = m.G27
	if dJ == dK {
		C = ab
		goto U
	}
	bW = Fn11672(m, ab, dI)
	a = m.M
	if bW != 0 {
		C = bW
		goto U
	}
	aQ = g
	aR = 0
	aS = h
	goto O
U:
	bX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bX {
		goto V
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bY
	if bY != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
V:
	dL = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[161])))
	P = m.Env.PyUnicode_Concat(m, dM, C)
	a = m.M
	if P == 0 {
		r = C
		s = h
		goto b
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bZ {
		goto W
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = b0
	if b0 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
W:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	dN = m.G6
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	Q = Fn11494(m, dO, b+68, -2147483647, aP)
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b1 {
		goto X
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = b2
	if b2 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
X:
	if Q == 0 {
		r = aP
		s = h
		goto b
	}
	R = 0
	dP = m.G5
	Fn11542(m, Q, R, R, dP)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b3 {
		r = R
		s = h
		goto b
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = b4
	if b4 != 0 {
		r = R
		s = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	r = R
	s = h
	goto b
aI:
	dZ = m.Env.PyObject_GetAttr(m, aA, b5)
	a = m.M
	t = dZ
	goto aJ
aK:
	ac = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(i)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < b8 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = b8 + 1
aZ:
	b9 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < b9 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = b9 + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ac
	ca = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ca {
		goto Y
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cb
	if cb != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Y:
	S = ac
	D = aT
	cc = b + 64
	cd = 3
	goto aL
}
