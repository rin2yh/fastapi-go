//go:build !arm64 && !amd64

package p90

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p89"
	"unsafe"
)

func Fn877(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 94045
	dt = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto T
	}
	bh = n + 6745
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
	bj = n + 27635
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bj
	du = m.G15
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = m.Env.PyErr_Format(m, dv, n+124861, b)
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
	Fn764(m, bu+88605, 140, bu+3943)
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
	Fn764(m, cI+88605, d, cI+3943)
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
	bB = Fn878(m, i, dD)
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
	s = Fn757(m, dA, b+68, -2147483647)
	a = m.M
	if s == bv {
		d = bw
		goto a
	}
	bx = 0
	Fn799(m, s, bx, bx)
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
	bg = Fn878(m, j, ds)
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
	cY = Fn852(m, l3, l1+l2<<2, b+64, b+96, l2, W, cX+94045)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 125320
	dc = m.G15
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = m.Env.PyErr_Format(m, dd, y+124861, b+32)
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
	bh = n + 7219
	goto U
V:
	bi = 1
	goto W
X:
	bj = n + 125320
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
	t = Fn757(m, dH, b+68, -2147483647)
	a = m.M
	if t == bC {
		d = bD
		goto a
	}
	bE = 0
	Fn799(m, t, bE, bE)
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
	l = Fn757(m, v, b9, ca)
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
	b1 = Fn767(m, ar)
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
func Fn2982(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var N, c4, b, f, c5, c6, aP, c7, c8, c9, da, u, aQ, db, dc, dd int32
	var aR, aS, de, df, r, aT, aU, aV, E, dg, aW, aX, y, dh, aY, aZ int32
	var di, dj, a0, g, dk, a1, a2, z, a3, a4, a5, W, dl, a6, A, dm int32
	var X, ai, a7, a8, a9, ba, F, O, bb, bc, bd, P, be, bf, bg, bh int32
	var bi, bj, bk, bl, bm, dn, aj, B, do, bn, ak, bo, al, bp, dp, l int32
	var n, o, dq, dr, bq, ds, dt, du, Q, dv, p, br, dw, am, dx, bs int32
	var dy, dz, an, dA, dB, dC, dD, ao, c, bt, bu, dE, ap, dF, dG, dH int32
	var dI, dJ, dK, bv, bw, dL, bx, by, bz, bA, dM, dN, dO, dP, bB, dQ int32
	var dR, Y, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, aq int32
	var ar, as, at, bC, bD, bE, bF, bG, bH, d5, d6, bI, bJ, h, d7, au int32
	var d8, d9, ea, eb, ec, av, bK, bL, ed, ee, ef, eg, eh, ei, aw, bM int32
	var bN, d, ej, bO, ek, el, em, en, eo, ep, bP, bQ, eq, bR, bS, R int32
	var bT, bU, er, bV, es, bW, bX, et, eu, Z, bY, bZ, b0, G, e, ax int32
	var b1, b2, ev, ew, aa, b3, b4, ex, ay, H, az, s, I, b5, ab, b6 int32
	var b7, b8, b9, ca, cb, cc, ey, cd, ez, ce, eA, cf, eB, eC, eD, cg int32
	var eE, eF, eG, eH, J, ch, ci, cj, ck, v, C, w, q, x, D, cl int32
	var cm, eI, eJ, eK, S, t, cn, co, cp, cq, eL, eM, eN, eO, eP, aA int32
	var cr, cs, eQ, eR, eS, eT, aB, eU, aC, eV, eW, ct, cu, eX, k, ac int32
	var cv, cw, ad, cx, cy, ae, cz, cA, eY, cB, cC, eZ, i, e0, j, e1 int32
	var e2, e3, e4, cD, e5, cE, aD, cF, aE, aF, cG, cH, aG, cI, e6, T int32
	var cJ, aH, aI, cK, e7, cL, aJ, K, e8, e9, fa, af, aK, cM, aL, cN int32
	var fb, cO, aM, cP, fc, cQ, U, aN, fd, aO, ag, cR, cS, ah, cT, cU int32
	var cV, fe, ff, L, V, cW, cX, fg, fh, cY, cZ, c0, c1, fi, c2 int32
	var c3 int64
	_, _, _, _ = dd, du, d4, ec
	N = 0
	c4 = m.G0
	b = c4 - 112
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = N
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch c5 {
	case 0:
		goto aa
	case 1:
		goto ab
	default:
		c2 = N
	}
ac:
	m.G0 = b + 112
	return c2
A:
	fi = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c2 = fi
	goto ac
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2874(m, l0)
	a = m.M
	goto A
b:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ac == 0 {
		goto l
	}
	cv = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cv {
		goto l
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cw
	if cw != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
l:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ad == 0 {
		goto m
	}
	cx = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cx {
		goto m
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cy
	if cy != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
m:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ae == 0 {
		goto n
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cz {
		goto n
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cA
	if cA != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
n:
	eY = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if eY == 0 {
		goto f
	}
	cB = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+88))
	if cC != 0 {
		goto ad
	}
	i = 0
ae:
	e0 = m.G25
	j = *(*int32)(unsafe.Add(a, uint32(e0)))
	if i == j {
		goto af
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)+84))
	if -1 < e2 {
		goto o
	}
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if e3&64 == 0 {
		goto o
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(e4)+84))
	if -1 < cD {
		goto B
	}
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+87)))
	if e5&64 == 0 {
		goto B
	}
	cE = 1
	if i == j {
		T = cE
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if aD == 0 {
		goto ag
	}
	cF = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	if 1 <= cF {
		goto ah
	}
	cJ = 0
ai:
	aO = cJ
C:
	if aO == 0 {
		goto d
	}
af:
	Fn2974(m, cB, b+76, b+108, b+104)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ag == 0 {
		goto p
	}
	cR = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cR {
		goto p
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cS
	if cS != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
p:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ah == 0 {
		goto q
	}
	cT = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cT {
		goto q
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cU
	if cU != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
q:
	cV = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = cV + 48752
	fe = m.G6
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	L = m.Env.PyObject_CallFunction(m, ff, cV+27635, b)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if L != 0 {
		goto aj
	}
	if V == 0 {
		goto d
	}
	cW = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cW {
		goto d
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cX
	if cX == 0 {
		c0 = V
		goto D
	}
d:
	c1 = m.G1
	Fn2861(m, c1+41699, k, c1+2605)
	a = m.M
	goto f
c:
	Fn2841(m, C)
	a = m.M
	cl = 0
	Fn2841(m, cl)
	a = m.M
	Fn2841(m, D)
	a = m.M
	cm = m.G1
	Fn2861(m, cm+41636, 54, cm+2605)
	a = m.M
	Fn2974(m, l1, b+92, b+96, b+88)
	a = m.M
	eI = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eK
	S = m.Env.PyTuple_FromArray(m, b+76, int32(3))
	a = m.M
	if S == cl {
		goto r
	}
	t = Fn2897(m, q, S, 0)
	a = m.M
	cn = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cn {
		goto E
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = co
	if co != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
E:
	cp = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cp {
		goto F
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cq
	if cq != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
F:
	if t == 0 {
		goto r
	}
	eL = m.G18
	if t == eL {
		goto G
	}
	eM = m.G17
	if t == eM {
		goto G
	}
	eN = m.G5
	if t != eN {
		goto ak
	}
G:
	eO = m.G18
	aA = base.B2i32(t == eO)
al:
	cr = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cr {
		goto H
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cs
	if cs != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
H:
	if aA < 0 {
		goto r
	}
	if aA != 0 {
		goto am
	}
	eQ = m.Env.PyThreadState_Get(m)
	a = m.M
	eR = *(*int32)(unsafe.Add(a, uint32(b)+92))
	eS = *(*int32)(unsafe.Add(a, uint32(b)+96))
	eT = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn2890(m, eQ, eR, eS, eT)
	a = m.M
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aB
r:
	Fn2973(m, l1, v, w, x)
	a = m.M
	k = 53
	goto b
s:
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	ab = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = az
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ay
	if ab == b6 {
		goto t
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b7 {
		goto t
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = b8
	if b8 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
t:
	if H == 0 {
		goto u
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b9 {
		goto u
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ca
	if ca != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
u:
	if I == 0 {
		goto v
	}
	cb = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cb {
		goto v
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cc
	if cc != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
v:
	ey = *(*int32)(unsafe.Add(a, uint32(b)+100))
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cd
	if s == cd {
		goto j
	}
	ez = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[18])))
	eA = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(eA)+64))
	if cf != 0 {
		goto an
	}
	eB = m.Env.PyObject_Call(m, s, ce, int32(0))
	a = m.M
	J = eB
I:
	ch = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ch {
		goto J
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ci
	if ci != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
J:
	if J != 0 {
		goto ao
	}
	k = 53
	goto b
a:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+92))
	b1 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < b1 {
		goto K
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = b2
	if b2 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
K:
	if e == 1 {
		goto ap
	}
	if e == 0 {
		goto aq
	}
	ev = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ew = *(*int32)(unsafe.Add(a, uint32(b)+96))
	v = l
	C = ew
	w = n
	q = g
	x = o
	D = ev
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = G
	e = 1
	goto a
w:
	ej = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[19])))
	if bO != ek {
		goto ar
	}
	el = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if el == 0 {
		goto as
	}
	em = m.G1
	en = m.G6
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	m.Env.PyErr_SetString(m, eo, em+4991)
	a = m.M
	R = -1
L:
	bT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bT {
		e = R
		goto a
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bU
	if bU == 0 {
		b0 = R
		goto M
	}
	e = R
	goto a
k:
	if h != 0 {
		goto at
	}
	Fn2983(m, c)
	a = m.M
	e = -1
	goto a
x:
	bI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bI {
		k = E
		goto b
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bJ
	if bJ != 0 {
		k = E
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	k = E
	goto b
au:
	d5 = m.G4
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	m.Env.PyErr_SetObject(m, d6, a2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	goto x
av:
	bH = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bH {
		ay = l2
		H = aq
		az = at
		s = ar
		I = as
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bH + 1
	ay = l2
	H = aq
	az = at
	s = ar
	I = as
	goto s
N:
	bG = 0
	v = bC
	C = bG
	w = bD
	q = bE
	x = bF
	D = bG
	goto c
ab:
	aq = *(*int32)(unsafe.Add(a, uint32(f)+24))
	ar = *(*int32)(unsafe.Add(a, uint32(f)+20))
	c3 = 0
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = c3
	as = *(*int32)(unsafe.Add(a, uint32(f)+32))
	at = *(*int32)(unsafe.Add(a, uint32(f)+28))
	*(*int64)(unsafe.Add(a, uint32(f)+28)) = c3
	if l2 != 0 {
		goto av
	}
	bC = aq
	bD = at
	bE = ar
	bF = as
	goto N
aa:
	c6 = m.G5
	if l2 == c6 {
		goto aw
	}
	aP = 51
	if l2 == 0 {
		k = aP
		goto b
	}
	c7 = m.G1
	c8 = m.G15
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	m.Env.PyErr_SetString(m, c9, c7+63250)
	a = m.M
	k = aP
	goto b
aw:
	da = *(*int32)(unsafe.Add(a, uint32(f)+8))
	u = *(*int32)(unsafe.Add(a, uint32(da)+12))
	if u == 0 {
		aQ = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = aQ + 57040
		db = m.G11
		dc = *(*int32)(unsafe.Add(a, uint32(db)))
		dd = m.Env.PyErr_Format(m, dc, aQ+62705, b+16)
		a = m.M
		k = 53
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = u
	aR = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aR {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aR + 1
ax:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aS
	de = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	r = m.Env.PyObject_VectorcallMethod(m, df, b+76, int32(-2147483647), aS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = r
	aT = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aT {
		goto O
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aU
	if aU != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
O:
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aV
	E = 53
	if r == aV {
		k = E
		goto b
	}
	dg = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[21])))
	y = m.Env.X_PyType_Lookup(m, aW, aX)
	a = m.M
	if y == 0 {
		goto ay
	}
	dh = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(dh)+136))
	if aY != 0 {
		goto az
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aZ {
		g = y
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aZ + 1
	g = y
P:
	dk = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[22])))
	z = m.Env.X_PyType_Lookup(m, a1, a2)
	a = m.M
	if z == 0 {
		goto au
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+136))
	if a4 != 0 {
		goto aA
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a5 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = a5 + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	a6 = a3
	A = z
aC:
	dm = m.G12
	if a6 == dm {
		goto aD
	}
	F = 0
	O = A
	bb = b + 80
	bc = -2147483648
aE:
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	P = Fn2853(m, O, bb, bc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = P
	if F == bd {
		goto y
	}
	be = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < be {
		goto y
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bf
	if bf != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
y:
	bg = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bg {
		goto Q
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bh
	if bh != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
Q:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bi
	if P == bi {
		goto x
	}
	bj = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bj {
		goto R
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bk
	if bk != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	bl = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bl {
		goto S
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bm
	if bm != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	dn = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aj = dn
aF:
	B = *(*int32)(unsafe.Add(a, uint32(aj)))
	if B == 0 {
		goto aG
	}
	do = m.G5
	if B != do {
		goto aH
	}
aG:
	bn = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	if bn != 0 {
		aj = bn
		goto aF
	}
	ak = 0
	l = ak
	n = ak
	o = ak
aI:
	dq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+8))
	if dr != 0 {
		goto aJ
	}
	bq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bq + 73546
	ds = m.G11
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = m.Env.PyErr_Format(m, dt, bq+62705, b+32)
	a = m.M
	bC = l
	bD = n
	bE = g
	bF = o
	goto N
az:
	a0 = m.T0[aY].(func(*base.Module, int32, int32, int32) int32)(m, y, r, aW)
	a = m.M
	if a0 == 0 {
		k = E
		goto b
	}
	g = a0
	goto P
ay:
	di = m.G4
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	m.Env.PyErr_SetObject(m, dj, aX)
	a = m.M
	k = E
	goto b
aA:
	W = m.T0[a4].(func(*base.Module, int32, int32, int32) int32)(m, z, r, a1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = W
	if W == 0 {
		goto x
	}
	dl = *(*int32)(unsafe.Add(a, uint32(W)+4))
	a6 = dl
	A = W
	goto aC
aD:
	X = *(*int32)(unsafe.Add(a, uint32(A)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(A)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < a7 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = a7 + 1
aK:
	a8 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < a8 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = a8 + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = X
	a9 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a9 {
		goto T
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ba
	if ba != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
T:
	F = ai
	O = X
	bb = b + 76
	bc = 1
	goto aE
aH:
	bo = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bo {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bo + 1
aM:
	al = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bp {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bp + 1
aN:
	dp = m.Env.PyException_GetTraceback(m, B)
	a = m.M
	l = al
	n = B
	o = dp
	goto aI
aJ:
	Q = 0
	dv = *(*int32)(unsafe.Add(a, uint32(f)+16))
	p = m.Env.PyDict_Copy(m, dv)
	a = m.M
	if p == 0 {
		v = l
		C = 0
		w = n
		q = g
		x = o
		D = Q
		goto c
	}
	br = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dw = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(dw)+8))
	dx = *(*int32)(unsafe.Add(a, uint32(am)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(dx)+64))
	if bs == 0 {
		goto aO
	}
	dy = m.G1
	dz = m.Env.Py_EnterRecursiveCall(m, dy+12782)
	a = m.M
	if dz != 0 {
		v = l
		C = p
		w = n
		q = g
		x = o
		D = Q
		goto c
	}
	an = m.T0[bs].(func(*base.Module, int32, int32, int32) int32)(m, am, br, p)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if an == 0 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = an
	c = an
aQ:
	bt = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bt {
		goto U
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bu
	if bu != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	dE = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[19])))
	if ap != dF {
		goto aR
	}
	dG = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if dG == 0 {
		goto aS
	}
	dH = m.G1
	dI = m.G6
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	m.Env.PyErr_SetString(m, dJ, dH+4991)
	a = m.M
	e = -1
	goto a
aO:
	ao = m.Env.PyObject_Call(m, am, br, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ao
	if ao == 0 {
		v = l
		C = p
		w = n
		q = g
		x = o
		D = Q
		goto c
	}
	c = ao
	goto aQ
aP:
	dA = m.Env.PyErr_Occurred(m)
	a = m.M
	if dA != 0 {
		v = l
		C = p
		w = n
		q = g
		x = o
		D = Q
		goto c
	}
	dB = m.G1
	dC = m.G20
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	m.Env.PyErr_SetString(m, dD, dB+51519)
	a = m.M
	v = l
	C = p
	w = n
	q = g
	x = o
	D = Q
	goto c
aR:
	bz = *(*int32)(unsafe.Add(a, uint32(ap)+40))
	if bz == 0 {
		goto V
	}
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	if bA == 0 {
		goto V
	}
	dM = m.T0[bA].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	h = dM
	goto k
aS:
	dK = m.G5
	bv = Fn2879(m, c, dK, b+100)
	a = m.M
	if bv != 1 {
		e = bv
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bw {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bw + 1
aT:
	dL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(dL)+40))
	if bx == 0 {
		G = c
		goto e
	}
	by = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	if by == 0 {
		G = c
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = by
	G = c
	goto e
V:
	dN = m.G50
	if ap != dN {
		goto W
	}
	dO = m.Env.PyGen_GetCode(m, c)
	a = m.M
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(dO)+25)))
	if dP&1 == 0 {
		goto W
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= bB {
		d = c
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bB + 1
	d = c
	goto w
W:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	dQ = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[23])))
	Y = m.Env.PyObject_VectorcallMethod(m, dR, b+76, int32(-2147483647), int32(0))
	a = m.M
	if Y != 0 {
		h = Y
		goto k
	}
	dS = m.G4
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = m.Env.PyErr_ExceptionMatches(m, dT)
	a = m.M
	if dU == 0 {
		h = Y
		goto k
	}
	dV = m.G1
	dW = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	dX = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[23])))
	dY = m.Env.PyObject_HasAttr(m, c, dX)
	a = m.M
	m.Env.PyErr_SetRaisedException(m, dW)
	a = m.M
	if dY != 0 {
		h = Y
		goto k
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d0
	d1 = m.G1
	d2 = m.G15
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = m.Env.PyErr_Format(m, d3, d1+48958, b+64)
	a = m.M
	e = -1
	goto a
at:
	d7 = m.Env.PyIter_Check(m, h)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if d7 != 0 {
		goto aU
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(au)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d8
	d9 = m.G1
	ea = m.G15
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = m.Env.PyErr_Format(m, eb, d9+125114, b+48)
	a = m.M
	av = -1
	bK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bK {
		e = av
		goto a
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bL
	if bL != 0 {
		e = av
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	e = av
	goto a
aU:
	ed = m.G51
	ee = m.G1
	if au == ed {
		goto aV
	}
	ef = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[19])))
	if au != ef {
		d = h
		goto w
	}
aV:
	eg = m.G1
	eh = m.G15
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	m.Env.PyErr_SetString(m, ei, eg+63377)
	a = m.M
	aw = -1
	bM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bM {
		e = aw
		goto a
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bN
	if bN != 0 {
		e = aw
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	e = aw
	goto a
M:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = b0
	goto a
ar:
	er = *(*int32)(unsafe.Add(a, uint32(bO)+112))
	bV = m.T0[er].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bV
	if bV == 0 {
		goto aW
	}
	es = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(es)+40))
	if bW == 0 {
		G = d
		goto e
	}
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	if bX == 0 {
		G = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bX
	G = d
	goto e
as:
	ep = m.G5
	bP = Fn2879(m, d, ep, b+100)
	a = m.M
	if bP != 1 {
		R = bP
		goto L
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bQ {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bQ + 1
aX:
	eq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(eq)+40))
	if bR == 0 {
		goto X
	}
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	if bS == 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bS
X:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = d
	R = 1
	goto L
aW:
	et = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eu = Fn2894(m, et, b+100)
	a = m.M
	if eu != 0 {
		goto aY
	}
	Z = 0
aZ:
	bY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bY {
		e = Z
		goto a
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bZ
	if bZ != 0 {
		e = Z
		goto a
	}
	b0 = Z
	goto M
aY:
	Z = -1
	goto aZ
aq:
	ex = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ay = ex
	H = l
	az = n
	s = g
	I = o
	goto s
ap:
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = g
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aa == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	b3 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b3 {
		goto z
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = b4
	if b4 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto A
j:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ey
	goto f
an:
	eC = m.G1
	eD = m.Env.Py_EnterRecursiveCall(m, eC+12782)
	a = m.M
	if eD != 0 {
		goto Y
	}
	cg = m.T0[cf].(func(*base.Module, int32, int32, int32) int32)(m, s, ce, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cg != 0 {
		J = cg
		goto I
	}
	eE = m.Env.PyErr_Occurred(m)
	a = m.M
	if eE != 0 {
		goto Y
	}
	eF = m.G1
	eG = m.G20
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	m.Env.PyErr_SetString(m, eH, eF+51519)
	a = m.M
Y:
	J = 0
	goto I
ao:
	cj = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cj {
		goto j
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ck
	if ck != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto j
am:
	eU = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn2841(m, eU)
	a = m.M
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aC
	eV = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Fn2841(m, eV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aC
	eW = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn2841(m, eW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aC
	Fn2973(m, l1, v, w, x)
	a = m.M
	ct = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < cu {
		goto f
	}
	eX = m.G5
	*(*int32)(unsafe.Add(a, uint32(eX))) = cu + 1
	goto f
ak:
	eP = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	aA = eP
	goto al
ad:
	eZ = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	i = eZ
	goto ae
o:
	fd = m.Env.PyErr_GivenExceptionMatches(m, i, j)
	a = m.M
	aO = fd
	goto C
B:
	if cD&67108864 == 0 {
		goto o
	}
	aH = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= aH {
		goto a0
	}
	aN = 0
Z:
	aO = aN
	goto C
g:
	cJ = T
	goto ai
ag:
	aG = i
a1:
	if aG == 0 {
		goto a2
	}
	cI = *(*int32)(unsafe.Add(a, uint32(aG)+128))
	if cI != j {
		aG = cI
		goto a1
	}
	T = cE
	goto g
ah:
	aE = aD + 16
	aF = cF + -1
a3:
	cG = *(*int32)(unsafe.Add(a, uint32(aE)))
	cH = base.B2i32(cG == j)
	if cG == j {
		T = cH
		goto g
	}
	if aF != 0 {
		aE = aE + 4
		aF = aF + -1
		goto a3
	}
	T = cH
	goto g
a2:
	e6 = m.G24
	T = base.B2i32(j == e6)
	goto g
a0:
	aI = j + 16
	cK = aH
a4:
	e7 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if i == e7 {
		goto a5
	}
	cL = cK + -1
	if cL != 0 {
		aI = aI + 4
		cK = cL
		goto a4
	}
	aJ = 0
a6:
	K = *(*int32)(unsafe.Add(a, uint32(j+16+aJ<<2)))
	e8 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)+84))
	if -1 < e9 {
		goto h
	}
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(K)+87)))
	if fa&64 == 0 {
		goto h
	}
	af = 1
	if i == K {
		U = af
		goto i
	}
	aK = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if aK == 0 {
		goto a7
	}
	cM = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	if cM < 1 {
		goto h
	}
	aL = aK + 16
	cN = cM
a8:
	fb = *(*int32)(unsafe.Add(a, uint32(aL)))
	if fb == K {
		U = af
		goto i
	}
	cO = cN + -1
	if cO == 0 {
		goto h
	}
	aL = aL + 4
	cN = cO
	goto a8
a5:
	aN = 1
	goto Z
i:
	aN = U
	goto Z
a9:
	U = 0
	goto i
h:
	cQ = aJ + 1
	if cQ != aH {
		aJ = cQ
		goto a6
	}
	goto a9
a7:
	aM = i
ba:
	if aM == 0 {
		goto bb
	}
	cP = *(*int32)(unsafe.Add(a, uint32(aM)+128))
	if cP != K {
		aM = cP
		goto ba
	}
	U = af
	goto i
bb:
	fc = m.G24
	if K == fc {
		U = af
		goto i
	}
	goto h
D:
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
	goto d
aj:
	m.Env.PyException_SetCause(m, L, V)
	a = m.M
	fg = m.G6
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	m.Env.PyErr_SetObject(m, fh, L)
	a = m.M
	cY = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cY {
		goto d
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cZ
	if cZ != 0 {
		goto d
	}
	c0 = L
	goto D
}
func Fn3666(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cH = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cH
	en = *(*int64)(unsafe.Add(a, uint32(aC)+uint32(_consts[25])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = Q + 64240
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q + 27635
	cK = m.G15
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = m.Env.PyErr_Format(m, cL, Q+124861, b)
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
	Fn3457(m, cF+64185, 409, cF+4472)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ac + 64240
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ac + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ac + 27635
	ek = m.G15
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = m.Env.PyErr_Format(m, el, ac+124861, b+32)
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
	aO = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[26])))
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
	Fn3457(m, cs+64185, f, cs+4472)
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
	cO = Fn3584(m, l3, aD, b+64, ak, b+56, l2, P, cN+64240, ak)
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
	cJ = Fn3584(m, l3, aD, b+64, ah, b+56, l2, P, cI+64240, ah)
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
	aT = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[27])))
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
	Fn3457(m, cl+64185, aA, cl+4472)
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
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[28])))
	H = Fn3668(m, b+92, eh)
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
	I = Fn3468(m, ej, b+68, -2147483647, ax)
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
	Fn3505(m, I, ay, ay, ay)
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
	bt = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[29])))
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
	aZ = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[30])))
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
	a5 = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[30])))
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
	ba = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[31])))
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
	bh = Fn3592(m, dv)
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
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[32])))
	dy = *(*int32)(unsafe.Add(a, uint32(R)+4))
	dz = m.G27
	if dy == dz {
		x = R
		goto aO
	}
	bj = 0
	bk = Fn3608(m, R, dx)
	a = m.M
	if bk == bj {
		e = bj
		f = bi
		goto a
	}
	x = bk
aO:
	dA = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[33])))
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
	D = Fn3468(m, dD, b+68, -2147483647, ap)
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
	Fn3505(m, D, S, S, S)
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
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[34])))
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
	bZ = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[35])))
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
	b1 = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[36])))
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
	ef = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[37])))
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
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[32])))
	dQ = *(*int32)(unsafe.Add(a, uint32(T)+4))
	dR = m.G27
	if dQ == dR {
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = T
		goto C
	}
	bE = Fn3608(m, T, dP)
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
	d5 = Fn3667(m, c, bV, -1, d)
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
func Fn3684(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	eL = *(*int64)(unsafe.Add(a, uint32(a6)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(a6)+uint32(_consts[39])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = am + 54341
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = am + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = am + 27635
	dt = m.G15
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = m.Env.PyErr_Format(m, du, am+124861, b)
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
	Fn3457(m, dj+54285, 547, dj+4472)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aD + 54341
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aD + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aD + 27635
	eI = m.G15
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = m.Env.PyErr_Format(m, eJ, aD+124861, b+32)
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
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[40])))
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
	bp = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[26])))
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
	Fn3457(m, cX+54285, R, cX+4472)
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
	dm = Fn3584(m, l3, l1+l2<<2, b+80, aK, b+64, l2, aH, dl+54341, aK)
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
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[40])))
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
	bC = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[41])))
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
	bN = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[41])))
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
	ek = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[42])))
	aU = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[43])))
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
	b5 = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[26])))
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
	dH = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[42])))
	aP = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[44])))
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
	bu = Fn3476(m, aP)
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
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[45])))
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
	aa = Fn3468(m, Z, cD, cE, cF)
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
	aQ = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[46])))
	bM = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bM {
		f = aQ
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bM + 1
	d4 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[46])))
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
	aR = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[46])))
	bY = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bY {
		aS = aR
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bY + 1
	eh = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[46])))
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
	b4 = Fn3476(m, aU)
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
	b9 = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[27])))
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
	y = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[47])))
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
func Fn3736(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var dI, c, b, dJ, dK, bh, dL, dM, dN, bi, dO, aC, dP, J, bj, bk int32
	var dQ, dR, dS, bl, ad, aD, bm, bn, dT, i, dU, bo, dV, bp, dW, dX int32
	var j, bq, br, dY, dZ, aE, aF, bs, bt, bu, bv, A, K, bw, bx, d0 int32
	var d1, d2, by, ae, bz, bA, bB, bC, bD, bE, B, d3, d4, bF, bG, aG int32
	var L, d5, d6, d7, d8, bH, bI, bJ, d9, aH, ea, N, bK, bL, eb, ec int32
	var ed, bM, k, ee, bN, ef, bO, eg, eh, aI, af, bP, bQ, aJ, bR, bS int32
	var bT, ei, aK, ej, O, bU, bV, ek, el, em, bW, l, en, bX, eo, bY int32
	var ep, eq, n, aL, bZ, b0, er, es, aM, aN, b1, b2, b3, b4, C, P int32
	var b5, b6, et, eu, b7, s, b8, b9, ca, cb, ag, ev, ew, cc, cd, ah int32
	var ex, ce, cf, aO, v, t, ey, cg, ez, aP, ch, aQ, ci, aR, cj, aS int32
	var ck, D, aT, cl, cm, eA, eB, eC, cn, E, co, cp, cq, cr, cs, d int32
	var ct, g, cu, cv, eD, eE, cw, cx, ai, cy, eF, aU, aj, cz, eG, cA int32
	var aV, cB, cC, Q, eH, eI, eJ, eK, cD, cE, cF, eL, eM, eN, ak, cG int32
	var al, cH, aW, cI, aX, cJ, cK, cL, R, S, T, cM, cN, f, cO, cP int32
	var eO, cQ, eP, am, w, eQ, F, eR, U, eS, eT, cR, cS, cT, cU, cV int32
	var cW, V, W, X, an, cX, cY, ao, cZ, c0, ap, c1, c2, eU, h, eV int32
	var eW, eX, Y, aY, c3, c4, eY, c5, eZ, e0, e1, e2, e3, c6, e4, c7 int32
	var e5, Z, c8, c9, da, db, e6, e7, e8, e9, fa, fb, fc, dc, dd, aZ int32
	var de, df, G, dg, fd, fe, ff, dh, a0, di, dj, dk, dl, aa, a1, dm int32
	var fg, dn, a2, do, fh, dp, aq, dq, dr, ar, a3, a4, ds, dt, fi, fj int32
	var fk, fl, fm, du, ab, a5, a6, a7, a8, ac, a9, dv, dw, ba, bb, bc int32
	var bd, be, as, at, au, av, aw, dx, dy, u, H, I, dz, dA, o, p int32
	var q, r, ax, ay, az, aA, dB, dC, x, y, z, dD, dE, dF, dG, e int32
	var bf, fn, dH, aB, bg int32
	var fo, fp int64
	_, _, _, _ = eK, eN, fa, fm
	dI = m.G0
	c = dI - 96
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dJ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch dJ {
	case 0:
		goto ad
	case 1:
		goto ae
	default:
		bg = 0
	}
v:
	m.G0 = c + 96
	return bg
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn3484(m, l0)
	a = m.M
	bg = aB
	goto v
a:
	bf = 0
	fn = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if fn == bf {
		aB = bf
		goto e
	}
	dH = m.G1
	Fn3599(m)
	a = m.M
	Fn3457(m, dH+52982, e, dH+4472)
	a = m.M
	aB = bf
	goto e
f:
	if y == 0 {
		goto k
	}
	dD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dD {
		goto k
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dE
	if dE != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
k:
	if x == 0 {
		e = z
		goto a
	}
	dF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dF {
		e = z
		goto a
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dG
	if dG != 0 {
		e = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	e = z
	goto a
w:
	dB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dB {
		x = ax
		y = ay
		z = az
		goto f
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dC
	if dC != 0 {
		x = ax
		y = ay
		z = az
		goto f
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	x = ax
	y = ay
	z = az
	goto f
b:
	if r == 0 {
		x = o
		y = p
		z = q
		goto f
	}
	ax = o
	ay = p
	az = q
	aA = r
	goto w
c:
	dz = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dz {
		goto x
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dA
	if dA != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
x:
	o = 0
	p = 0
	q = H
	r = I
	goto b
y:
	dx = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dx {
		o = at
		p = au
		q = av
		r = aw
		goto b
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dy
	if dy != 0 {
		o = at
		p = au
		q = av
		r = aw
		goto b
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	o = at
	p = au
	q = av
	r = aw
	goto b
z:
	if ba == 0 {
		o = bb
		p = bc
		q = bd
		r = be
		goto b
	}
	as = ba
	at = bb
	au = bc
	av = bd
	aw = be
	goto y
l:
	dv = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dv {
		goto A
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dw
	if dw != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
A:
	ba = a5
	bb = a9
	bc = a6
	bd = a7
	be = a8
	goto z
m:
	ds = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ds {
		goto B
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dt
	if dt != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	fi = Fn3653(m)
	a = m.M
	if fi != 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = a4
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = a3
	fj = m.G1
	fk = m.G9
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	fm = m.Env.PyErr_Format(m, fl, fj+53039, c+48)
	a = m.M
af:
	du = 1088
	ab = 0
	if w == ab {
		ba = ar
		bb = ab
		bc = ab
		bd = du
		be = g
		goto z
	}
	a5 = ar
	a6 = ab
	a7 = du
	a8 = g
	ac = w
	a9 = ab
	goto l
ag:
	aa = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if aa != 0 {
		goto ah
	}
	u = a0
	H = 1091
	I = g
	goto c
C:
	o = 0
	p = dk
	q = 1091
	r = dl
	goto b
D:
	cv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eD = m.G13
	if cv == eD {
		goto ai
	}
	eE = m.G14
	if cv != eE {
		goto aj
	}
	cw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cw != 3 {
		Q = cw
		goto E
	}
	cx = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cy {
		aU = cx
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = cy + 1
	eF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aU = eF
ak:
	aj = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cz {
		cA = aU
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = cz + 1
	eG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cA = eG
al:
	aV = *(*int32)(unsafe.Add(a, uint32(cA)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(aV)))
	if cB <= 1073741823 {
		aX = aV
		cJ = ai
		cK = cB
		cL = aj
		goto F
	}
	R = aV
	S = ai
	T = aj
G:
	cM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cM {
		V = R
		W = S
		X = T
		goto g
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cN
	if cN == 0 {
		cT = d
		cU = R
		cV = S
		cW = T
		goto H
	}
	V = R
	W = S
	X = T
g:
	an = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = W
	if an == 0 {
		goto n
	}
	cX = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cX {
		goto n
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cY
	if cY != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
n:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = X
	if ao == 0 {
		goto o
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cZ {
		goto o
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = c0
	if c0 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
o:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = V
	if ap == 0 {
		goto p
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c1 {
		goto p
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = c2
	if c2 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
p:
	eU = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(b)+32))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[31])))
	if h == eV {
		goto am
	}
	eW = m.G5
	if h == eW {
		goto d
	}
	eX = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if eX != 1 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aY = Y & 32
	c3 = int32(uint32(Y)>>2) & 7
	if c3 == 1 {
		goto an
	}
	if c3 != 2 {
		goto ao
	}
	if aY == 0 {
		goto ap
	}
	if Y&64 != 0 {
		goto aq
	}
	c4 = 28
ar:
	eY = int32(*(*uint16)(unsafe.Add(a, uint32(h+c4))))
	Z = eY
h:
	if Z != 46 {
		goto d
	}
am:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+4))
	da = *(*int32)(unsafe.Add(a, uint32(c9)+56))
	if da == 0 {
		goto as
	}
	db = *(*int32)(unsafe.Add(a, uint32(da)+4))
	if db != 0 {
		goto at
	}
as:
	e6 = *(*int32)(unsafe.Add(a, uint32(c9)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = e6
	e7 = m.G1
	e8 = m.G15
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	fa = m.Env.PyErr_Format(m, e9, e7+65850, c)
	a = m.M
au:
	dd = 0
	o = dd
	p = dd
	q = 1090
	r = g
	goto b
i:
	co = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < co {
		goto I
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cp
	if cp != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
I:
	cq = m.G5
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < cr {
		aB = cq
		goto e
	}
	cs = m.G5
	*(*int32)(unsafe.Add(a, uint32(cs))) = cr + 1
	aB = cs
	goto e
J:
	cl = m.T0[aT].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	if cl != 0 {
		d = cl
		ct = ck
		g = D
		cu = aT
		goto D
	}
	cm = m.Env.PyErr_Occurred(m)
	a = m.M
	if cm == 0 {
		E = D
		goto i
	}
	eA = m.G25
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = Fn3495(m, cm, eB)
	a = m.M
	if eC != 0 {
		goto av
	}
	cn = 0
	o = cn
	p = cn
	q = 1088
	r = D
	goto b
q:
	ey = m.G14
	cg = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if aO != ey {
		goto aw
	}
	if cg <= v {
		E = t
		goto i
	}
	ez = *(*int32)(unsafe.Add(a, uint32(t)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(ez+v<<2)))
	ch = *(*int32)(unsafe.Add(a, uint32(aP)))
	if ch < 1073741824 {
		aR = aP
		cj = ch
		goto K
	}
	aS = aP
L:
	d = aS
	ct = v + 1
	g = t
	cu = 0
	goto D
r:
	dU = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[49])))
	dV = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(dV)+72))
	if bp == 0 {
		goto ax
	}
	dW = m.T0[bp].(func(*base.Module, int32, int32) int32)(m, i, bo)
	a = m.M
	j = dW
ay:
	if j != 0 {
		goto az
	}
	u = i
	H = 1083
	I = 0
	goto c
ae:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aD
	if l2 == aD {
		dk = aD
		dl = ad
		goto C
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bn = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bn != 0 {
		ck = bm
		D = ad
		aT = bn
		goto J
	}
	dT = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	aO = dT
	v = bm
	t = ad
	goto q
ad:
	dK = m.G5
	if l2 == dK {
		goto aA
	}
	bh = 1081
	if l2 == 0 {
		e = bh
		goto a
	}
	dL = m.G1
	dM = m.G15
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	m.Env.PyErr_SetString(m, dN, dL+36591)
	a = m.M
	e = bh
	goto a
aA:
	bi = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[42])))
	aC = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[48])))
	dP = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, dO, aC, dP)
	a = m.M
	if J == 0 {
		goto aB
	}
	bj = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bj {
		i = J
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bj + 1
	i = J
	goto r
aB:
	bk = m.Env.PyErr_Occurred(m)
	a = m.M
	if bk == 0 {
		goto M
	}
	dQ = m.G22
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = m.Env.PyErr_GivenExceptionMatches(m, bk, dR)
	a = m.M
	if dS != 0 {
		goto aC
	}
	e = 1083
	goto a
M:
	bl = Fn3476(m, aC)
	a = m.M
	if bl != 0 {
		i = bl
		goto r
	}
	e = 1083
	goto a
aC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto M
ax:
	dX = m.Env.PyObject_GetAttr(m, i, bo)
	a = m.M
	j = dX
	goto ay
az:
	bq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bq {
		goto N
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = br
	if br != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
N:
	dY = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dZ = m.G12
	if dY == dZ {
		goto aD
	}
	A = 0
	K = j
	bw = -2147483644
	bx = c + 64 | 4
aE:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = A
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = d0
	d1 = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = d2
	fo = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+76)) = base.I64_rotl(fo, int64(32))
	by = 0
	ae = Fn3468(m, K, bx, bw, by)
	a = m.M
	if A == by {
		goto s
	}
	bz = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bz {
		goto s
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bA
	if bA != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
s:
	bB = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bB {
		goto O
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bC
	if bC != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
O:
	if ae != 0 {
		goto aF
	}
	e = 1083
	goto a
aD:
	aE = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bs {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bs + 1
aG:
	bt = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bt {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bt + 1
aH:
	bu = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bu {
		goto P
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bv
	if bv != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
P:
	A = aF
	K = aE
	bw = 5
	bx = c + 64
	goto aE
aF:
	bD = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bD {
		goto Q
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bE
	if bE != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
Q:
	B = *(*int32)(unsafe.Add(a, uint32(b)+36))
	d3 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	d4 = m.G27
	if d3 != d4 {
		goto aI
	}
	bF = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bF {
		aG = B
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bF + 1
	aG = B
R:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aG
	L = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d5 = m.G18
	if L == d5 {
		goto S
	}
	d6 = m.G17
	if L == d6 {
		goto S
	}
	d7 = m.G5
	if L != d7 {
		goto aJ
	}
S:
	d8 = m.G18
	bI = base.B2i32(L == d8)
aK:
	if bI != 0 {
		goto j
	}
	bJ = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[42])))
	aH = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[51])))
	ea = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, d9, aH, ea)
	a = m.M
	if N == 0 {
		goto aL
	}
	bK = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bK {
		k = N
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bK + 1
	k = N
T:
	ee = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[53])))
	ef = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(ef)+72))
	if bO == 0 {
		goto aM
	}
	eg = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, k, bN)
	a = m.M
	aI = eg
aN:
	if aI != 0 {
		goto aO
	}
	af = 0
	a5 = af
	a6 = af
	a7 = 1086
	a8 = af
	ac = k
	a9 = af
	goto l
aI:
	bG = m.Env.PyObject_Str(m, B)
	a = m.M
	if bG != 0 {
		aG = bG
		goto R
	}
	e = 1084
	goto a
aJ:
	bH = m.Env.PyObject_IsTrue(m, L)
	a = m.M
	if 0 <= bH {
		bI = bH
		goto aK
	}
	e = 1085
	goto a
j:
	bT = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[42])))
	aK = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[51])))
	ej = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, ei, aK, ej)
	a = m.M
	if O == 0 {
		goto aP
	}
	bU = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bU {
		l = O
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bU + 1
	l = O
U:
	en = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[52])))
	eo = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(eo)+72))
	if bY == 0 {
		goto aQ
	}
	ep = m.T0[bY].(func(*base.Module, int32, int32) int32)(m, l, bX)
	a = m.M
	n = ep
aR:
	if n != 0 {
		goto aS
	}
	aL = 0
	as = l
	at = aL
	au = aL
	av = 1087
	aw = aL
	goto y
aL:
	bL = m.Env.PyErr_Occurred(m)
	a = m.M
	if bL == 0 {
		goto V
	}
	eb = m.G22
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = m.Env.PyErr_GivenExceptionMatches(m, bL, ec)
	a = m.M
	if ed != 0 {
		goto aT
	}
	e = 1086
	goto a
V:
	bM = Fn3476(m, aH)
	a = m.M
	if bM != 0 {
		k = bM
		goto T
	}
	e = 1086
	goto a
aT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto V
aM:
	eh = m.Env.PyObject_GetAttr(m, k, bN)
	a = m.M
	aI = eh
	goto aN
aO:
	bP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bP {
		goto W
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bQ
	if bQ != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
W:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aI
	bR = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bR {
		goto j
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bS
	if bS != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	goto j
aP:
	bV = m.Env.PyErr_Occurred(m)
	a = m.M
	if bV == 0 {
		goto X
	}
	ek = m.G22
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = m.Env.PyErr_GivenExceptionMatches(m, bV, el)
	a = m.M
	if em != 0 {
		goto aU
	}
	e = 1087
	goto a
X:
	bW = Fn3476(m, aK)
	a = m.M
	if bW != 0 {
		l = bW
		goto U
	}
	e = 1087
	goto a
aU:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto X
aQ:
	eq = m.Env.PyObject_GetAttr(m, l, bX)
	a = m.M
	n = eq
	goto aR
aS:
	bZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bZ {
		goto Y
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b0
	if b0 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Y:
	er = *(*int32)(unsafe.Add(a, uint32(n)+4))
	es = m.G12
	if er == es {
		goto aV
	}
	C = 0
	P = n
	b5 = -2147483644
	b6 = c + 64 | 4
aW:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = C
	et = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = eu
	fp = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+76)) = base.I64_rotl(fp, int64(32))
	b7 = 0
	s = Fn3468(m, P, b6, b5, b7)
	a = m.M
	if C == b7 {
		goto t
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b8 {
		goto t
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = b9
	if b9 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
t:
	ca = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ca {
		goto Z
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cb
	if cb != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
Z:
	if s != 0 {
		goto aX
	}
	e = 1087
	goto a
aV:
	aM = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(n)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < b1 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = b1 + 1
aY:
	b2 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < b2 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = b2 + 1
aZ:
	b3 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b3 {
		goto aa
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b4
	if b4 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aa:
	C = aN
	P = aM
	b5 = 5
	b6 = c + 64
	goto aW
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	ag = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ev = m.G14
	if ag == ev {
		goto a0
	}
	ew = m.G13
	if ag != ew {
		goto a1
	}
a0:
	cc = 0
	cd = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cd {
		aO = ag
		v = cc
		t = s
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = cd + 1
	aO = ag
	v = cc
	t = s
	goto q
a1:
	ah = m.Env.PyObject_GetIter(m, s)
	a = m.M
	if ah == 0 {
		e = 1088
		goto a
	}
	ex = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(ex)+112))
	if ce != 0 {
		ck = -1
		D = ah
		aT = ce
		goto J
	}
	cf = 0
	ax = cf
	ay = cf
	az = 1088
	aA = ah
	goto w
K:
	*(*int32)(unsafe.Add(a, uint32(aR))) = cj + 1
	aS = aR
	goto L
aw:
	if cg <= v {
		E = t
		goto i
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(t+v<<2+16)))
	ci = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ci {
		aS = aQ
		goto L
	}
	aR = aQ
	cj = ci
	goto K
av:
	m.Env.PyErr_Clear(m)
	a = m.M
	E = D
	goto i
H:
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
	V = cU
	W = cV
	X = cW
	goto g
aj:
	f = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if f != 0 {
		goto a2
	}
	u = d
	H = 1088
	I = g
	goto c
F:
	*(*int32)(unsafe.Add(a, uint32(aX))) = cK + 1
	R = aX
	S = cJ
	T = cL
	goto G
a3:
	ak = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cG = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cG {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = cG + 1
a4:
	al = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cH = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cH {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = cH + 1
a5:
	aW = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cI = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741824 <= cI {
		R = aW
		S = ak
		T = al
		goto G
	}
	aX = aW
	cJ = ak
	cK = cI
	cL = al
	goto F
E:
	if Q < 4 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 3
	eH = m.G1
	eI = m.G9
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = m.Env.PyErr_Format(m, eJ, eH+124945, c+16)
	a = m.M
	u = d
	H = 1088
	I = g
	goto c
ai:
	cC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cC == 3 {
		goto a3
	}
	Q = cC
	goto E
a6:
	cD = 1088
	if Q < 0 {
		u = d
		H = cD
		I = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = Q
	cE = m.G1
	if Q == 1 {
		goto a7
	}
	cF = 27635
a8:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = cE + cF
	eL = m.G9
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = m.Env.PyErr_Format(m, eM, cE+53039, c+32)
	a = m.M
	u = d
	H = cD
	I = g
	goto c
a7:
	cF = 125320
	goto a8
a2:
	cO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cO {
		goto ab
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cP
	if cP != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ab:
	eO = m.G1
	cQ = 0
	eP = *(*int32)(unsafe.Add(a, uint32(f)+4))
	am = *(*int32)(unsafe.Add(a, uint32(eP)+112))
	w = m.T0[am].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if w == 0 {
		ar = cQ
		a3 = eO + 27635
		a4 = 0
		goto m
	}
	eQ = m.G1
	F = m.T0[am].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if F == 0 {
		ar = cQ
		a3 = eQ + 125320
		a4 = 1
		goto m
	}
	eR = m.G1
	U = m.T0[am].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if U == 0 {
		ar = F
		a3 = eR + 27635
		a4 = 2
		goto m
	}
	eS = m.T0[am].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	eT = Fn3652(m, eS, 3)
	a = m.M
	if !(0 <= eT) {
		a5 = F
		a6 = U
		a7 = 1088
		a8 = g
		ac = w
		a9 = f
		goto l
	}
	cR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cR {
		V = U
		W = w
		X = F
		goto g
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cS
	if cS != 0 {
		V = U
		W = w
		X = F
		goto g
	}
	cT = f
	cU = U
	cV = w
	cW = F
	goto H
d:
	G = *(*int32)(unsafe.Add(a, uint32(b)+36))
	dg = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dg {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = dg + 1
a9:
	fd = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = fd
	fe = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = G
	dh = 0
	a0 = m.Env.PyObject_VectorcallMethod(m, ff, c+64, int32(-2147483646), dh)
	a = m.M
	di = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < di {
		goto ac
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dj
	if dj != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ac:
	if a0 != 0 {
		goto ag
	}
	dk = dh
	dl = g
	goto C
ao:
	if aY == 0 {
		goto ba
	}
	if Y&64 != 0 {
		goto bb
	}
	c6 = 28
bc:
	c7 = h + c6
bd:
	e5 = *(*int32)(unsafe.Add(a, uint32(c7)))
	Z = e5
	goto h
ap:
	e2 = *(*int32)(unsafe.Add(a, uint32(h)+28))
	e3 = int32(*(*uint16)(unsafe.Add(a, uint32(e2))))
	Z = e3
	goto h
an:
	if aY == 0 {
		goto be
	}
	if Y&64 != 0 {
		goto bf
	}
	c5 = 28
bg:
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(h+c5))))
	Z = eZ
	goto h
aq:
	c4 = 20
	goto ar
be:
	e0 = *(*int32)(unsafe.Add(a, uint32(h)+28))
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(e0))))
	Z = e1
	goto h
bf:
	c5 = 20
	goto bg
ba:
	e4 = *(*int32)(unsafe.Add(a, uint32(h)+28))
	c7 = e4
	goto bd
bb:
	c6 = 20
	goto bc
bh:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dc
	de = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < de {
		goto d
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = df
	if df != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	goto d
at:
	fb = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[55])))
	dc = m.T0[db].(func(*base.Module, int32, int32) int32)(m, c8, fc)
	a = m.M
	if dc != 0 {
		goto bh
	}
	goto au
ah:
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dm {
		dn = a1
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = dm + 1
	fg = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dn = fg
bi:
	*(*int32)(unsafe.Add(a, uint32(aa)+20)) = dn
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	do = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < do {
		dp = a2
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = do + 1
	fh = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dp = fh
bj:
	*(*int32)(unsafe.Add(a, uint32(aa)+24)) = dp
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cu
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ct
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aq == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	dq = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dq {
		goto u
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dr
	if dr != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	bg = aa
	goto v
}
func Fn4100(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cL = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cL
	dM = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[57])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = L + 23188
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L + 27635
	cO = m.G15
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = m.Env.PyErr_Format(m, cP, L+124861, b)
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
	Fn3936(m, cJ+23135, 431, cJ+2454)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ac + 23188
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ac + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ac + 27635
	dJ = m.G15
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = m.Env.PyErr_Format(m, dK, ac+124861, b+32)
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
	Fn3936(m, cw+23135, G, cw+2454)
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
	cS = Fn4020(m, l3, aB, b+72, ak, b+64, l2, K, cR+23188, ak)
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
	cN = Fn4020(m, l3, aB, b+72, ah, b+64, l2, K, cM+23188, ah)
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
	c0 = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[58])))
	aq = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[59])))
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
	c7 = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c7
	n = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[61])))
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
	a6 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[62])))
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
	bb = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[63])))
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
	c = Fn3935(m, E, bk, bl, at)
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
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[64])))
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
	bI = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[65])))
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
	ar = Fn3943(m, aq)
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
	dA = m.Env.Py_EnterRecursiveCall(m, dz+12782)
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
	m.Env.PyErr_SetString(m, dE, dC+51519)
	a = m.M
S:
	B = 0
	goto N
aG:
	bK = m.G1
	Fn3936(m, bK+23135, 438, bK+2454)
	a = m.M
	Fn4045(m, F, b+88, b+92, b+84)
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
	Fn3959(m, dy, x, y, z)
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
	do = m.Env.Py_EnterRecursiveCall(m, dn+12782)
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
	m.Env.PyErr_SetString(m, ds, dq+51519)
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
func Fn4380(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, al, b, am, s, t, w, an, ao, f, k, ap, aq, ar, l, x int32
	var c, y, z, as, at, g, A, B, u, j, n, C, D, au, av, h int32
	var E, F, o, aw, ax, ay, G, H, I, az, aA, d, J, K, aB, aC int32
	var L, p, N, aD, aE, aF, O, q, P, Q, R, S, aG, T, U, V int32
	var W, X, Y, Z, aa, ab, ac, ad, ae, i, af, ag, ah, ai, e, aj int32
	var ak, r int32
	var aH int64
	_, _ = ar, ay
	v = 0
	al = m.G0
	b = al - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	am = m.G1
	aH = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aH
	if l3 == v {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto a
	}
	if s == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 54974
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 125320
	aw = m.G15
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, o+124861, b)
	a = m.M
a:
	ac = m.G1
	Fn4121(m, ac+54956, 1552, ac+3506)
	a = m.M
	r = 0
e:
	m.G0 = b + 64
	return r
b:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		r = e
		goto e
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		r = e
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	r = e
	goto e
f:
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < af {
		goto i
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ag
	if ag != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	if h == 0 {
		e = i
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ah {
		e = i
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ai
	if ai != 0 {
		e = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	e = i
	goto b
j:
	i = 0
	goto f
k:
	ae = m.G1
	Fn4121(m, ae+54956, ad, ae+3506)
	a = m.M
	goto j
c:
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto l
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	Z = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aa {
		i = Z
		goto f
	}
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(ab))) = aa + 1
	i = ab
	goto f
w:
	W = m.G1
	Fn4121(m, W+54956, 1553, W+3506)
	a = m.M
	e = 0
	goto b
m:
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < T {
		goto n
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	V = m.G1
	Fn4121(m, V+54956, 1555, V+3506)
	a = m.M
	goto j
o:
	aG = m.Env.PyList_Append(m, c, d)
	a = m.M
	if 0 <= aG {
		goto c
	}
	goto m
x:
	if 1073741823 < n {
		goto p
	}
	R = n + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = R
	if R != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	S = m.G1
	Fn4121(m, S+54956, 1553, S+3506)
	a = m.M
	e = 0
	goto b
y:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = I + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	az = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	d = m.Env.PyObject_VectorcallMethod(m, aA, b+56, int32(-2147483646), int32(0))
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		goto q
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	if d != 0 {
		goto A
	}
	ad = 1555
	goto k
B:
	if f == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < G {
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	if H != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
d:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = y + 1
C:
	z = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = as
	at = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	g = m.Env.PyObject_VectorcallMethod(m, at, b+56, int32(-2147483646), int32(0))
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		goto r
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	if g == 0 {
		goto w
	}
	u = 0
	j = Fn4131(m, g, u, u)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	if j == u {
		goto x
	}
	if 1073741823 < n {
		goto s
	}
	C = n + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = C
	if C != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = D + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	h = m.Env.PyObject_VectorcallMethod(m, av, b+56, int32(-2147483646), int32(0))
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		goto t
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	if h != 0 {
		goto y
	}
	ad = 1554
	goto k
g:
	if l2 != 1 {
		goto v
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < x {
		c = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = x + 1
	c = l
	goto d
h:
	an = m.G1
	ao = Fn4214(m, l3, l1+l2<<2, b+56, b+52, l2, s, an+54974)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ao < 0 {
		goto B
	}
	if l2 != 0 {
		c = f
		goto d
	}
	if f != 0 {
		c = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 54974
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 125320
	ap = m.G15
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, k+124861, b+32)
	a = m.M
	goto a
u:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < w {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = w + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	goto h
A:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aC = m.G14
	if aB != aC {
		goto F
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+16))
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if L <= p {
		goto o
	}
	if p <= L>>1 {
		goto o
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < N {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = N + 1
G:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p + 1
	aD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(aD+p<<2))) = d
	goto c
F:
	aE = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	O = 0
	q = m.Env.PyObject_VectorcallMethod(m, aF, b+56, int32(-2147483646), O)
	a = m.M
	if q == O {
		goto m
	}
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < P {
		goto c
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Q
	if Q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto c
}
func Fn6139(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dy, b, aZ, dz, ai, a0, aw, a1, ax, a2, dA, dB, ay, a3, az, a4 int32
	var aj, dC, dD, dE, dF, dG, a5, aA, aB, a6, dH, a7, a8, aC, L, N int32
	var dI, dJ, dK, dL, a9, W, X, ba, bb, dM, dN, bc, bd, ak, aD, dO int32
	var be, aE, e, aF, bf, aG, o, d, p, f, h, dP, dQ, bg, dR, aH int32
	var bh, aI, bi, bj, aJ, aK, bk, bl, dS, dT, dU, aL, bm, bn, bo, c int32
	var al, bp, bq, br, dV, aM, dW, Y, bs, bt, dX, dY, dZ, bu, j, d0 int32
	var bv, d1, bw, d2, d3, q, am, aN, d4, bx, d5, by, d6, d7, r, d8 int32
	var bz, d9, bA, ea, eb, z, bB, bC, ec, ed, aO, aP, bD, bE, bF, bG int32
	var bH, A, O, bI, bJ, ee, B, bK, g, bL, bM, bN, bO, bP, bQ, bR int32
	var bS, bT, bU, an, bV, bW, bX, bY, bZ, b0, ef, eg, eh, ei, b1, b2 int32
	var b3, b4, b5, aQ, b6, b7, aR, b8, b9, ca, cb, ej, i, cc, cd, ce int32
	var ek, aS, el, Z, cf, cg, em, en, eo, ch, k, ep, ci, eq, cj, er int32
	var es, s, aa, aT, aU, et, ck, eu, cl, ev, ew, ao, cm, cn, n, co int32
	var cp, cq, cr, cs, ct, ex, ey, ez, eA, l, cu, cv, cw, cx, eB, cy int32
	var eC, cz, eD, eE, P, cA, eF, eG, aV, aW, cB, cC, cD, cE, ab, Q int32
	var cF, cG, ap, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, aX, cS int32
	var cT, cU, cV, cW, cX, aY, C, D, E, F, G, H, I, J, K, cY int32
	var t, R, u, v, w, x, y, S, T, U, V, cZ, c0, c1, c2, c3 int32
	var c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, ac, aq, ad int32
	var ae, af, dh, di, dj, dk, dl, dm, dn, do, ar, dp, dq, as, dr, ds int32
	var ag, at, eH, eI, eJ, au, dt, du, av, dv, dw, dx, ah int32
	var eK int64
	_, _ = dE, eJ
	dy = m.G0
	b = dy - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aZ = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dz
	eK = *(*int64)(unsafe.Add(a, uint32(aZ)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eK
	if l3 == 0 {
		goto y
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ai < 0 {
		goto d
	}
	if ai == 0 {
		goto y
	}
	a0 = l1 + l2<<2
	switch l2 {
	case 0:
		goto ad
	case 1:
		goto z
	case 2:
		goto ae
	default:
	}
af:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aj + 17079
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aj + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aj + 27635
	dC = m.G15
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = m.Env.PyErr_Format(m, dD, aj+124861, b)
	a = m.M
e:
	av = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if av == 0 {
		goto i
	}
	dv = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dv {
		goto i
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dw
	if dw != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
i:
	dx = m.G1
	Fn5700(m, dx+17043, 2671, dx+3818)
	a = m.M
	ah = 0
f:
	m.G0 = b + 80
	return ah
d:
	au = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if au == 0 {
		goto e
	}
	dt = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dt {
		goto e
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = du
	if du != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = at + 17079
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = at + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = at + 27635
	eH = m.G15
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = m.Env.PyErr_Format(m, eI, at+124861, b+32)
	a = m.M
	goto d
ag:
	ag = L + 2
	goto b
ah:
	ag = L + 3
	goto b
g:
	W = *(*int32)(unsafe.Add(a, uint32(b)+60))
	X = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ba = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ba {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ba + 1
ai:
	bb = *(*int32)(unsafe.Add(a, uint32(W)+4))
	dM = m.G14
	if bb == dM {
		goto aj
	}
	dN = m.G13
	if bb != dN {
		goto ak
	}
aj:
	bc = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bc {
		bd = 0
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bc + 1
	bd = 0
al:
	e = W
	aF = bd
	bf = 0
am:
	aG = 0
	o = aG
	d = X
	p = bf
	f = aG
	h = aG
j:
	if aF != 0 {
		goto an
	}
	dP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dQ = m.G14
	bg = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dP != dQ {
		goto ao
	}
	if bg <= p {
		goto h
	}
	dR = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(dR+p<<2)))
	bh = *(*int32)(unsafe.Add(a, uint32(aH)))
	if bh < 1073741824 {
		bj = bh
		aJ = aH
		goto A
	}
	aK = aH
B:
	c = aK
	al = p + 1
ap:
	if o == 0 {
		goto k
	}
	bp = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bp {
		goto k
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bq
	if bq != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	br = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[73])))
	aM = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[74])))
	dW = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, dV, aM, dW)
	a = m.M
	if Y == 0 {
		goto aq
	}
	bs = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bs {
		j = Y
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bs + 1
	j = Y
C:
	d0 = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[75])))
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(d1)+72))
	if bw == 0 {
		goto ar
	}
	d2 = m.T0[bw].(func(*base.Module, int32, int32) int32)(m, c, bv)
	a = m.M
	q = d2
as:
	am = 2689
	aN = 0
	if q != 0 {
		goto at
	}
	C = 0
	D = c
	E = aN
	F = j
	G = e
	H = f
	I = am
	J = h
	K = d
a:
	cY = 0
	t = C
	R = D
	u = cY
	v = cY
	w = E
	x = F
	y = G
	S = H
	T = I
	U = J
	V = K
c:
	cZ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cZ {
		goto D
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = c0
	if c0 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
D:
	if w == 0 {
		goto l
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < c1 {
		goto l
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = c2
	if c2 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
l:
	if x == 0 {
		goto m
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c3 {
		goto m
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c4
	if c4 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
m:
	if t == 0 {
		goto n
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c5 {
		goto n
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c6
	if c6 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	if v == 0 {
		goto o
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c7 {
		goto o
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c8
	if c8 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
o:
	if u == 0 {
		goto p
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c9 {
		goto p
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = da
	if da != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
p:
	db = R
	dc = V
	dd = S
	de = T
	df = U
au:
	dg = m.G1
	Fn5700(m, dg+17043, de, dg+3818)
	a = m.M
	ac = db
	aq = dc
	ad = dd
	ae = df
	af = 0
av:
	if ac == 0 {
		goto q
	}
	dh = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dh {
		goto q
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = di
	if di != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
q:
	if ae == 0 {
		goto r
	}
	dj = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dj {
		goto r
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dk
	if dk != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
r:
	if ad == 0 {
		goto s
	}
	dl = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dl {
		goto s
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dm
	if dm != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
s:
	dn = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dn {
		goto E
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = do
	if do != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
E:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ar == 0 {
		goto t
	}
	dp = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dp {
		goto t
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dq
	if dq != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
t:
	as = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if as == 0 {
		ah = af
		goto f
	}
	dr = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dr {
		ah = af
		goto f
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = ds
	if ds != 0 {
		ah = af
		goto f
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	ah = af
	goto f
F:
	a5 = (2 - l2) & 3
	if a5 == 0 {
		aC = l2
		goto aw
	}
	aA = l2
	aB = b + 56 + l2<<2
	a6 = a5
ax:
	dH = *(*int32)(unsafe.Add(a, uint32(aB)))
	if dH == 0 {
		ag = aA
		goto b
	}
	a7 = aA + 1
	a8 = a6 + -1
	if a8 != 0 {
		aA = a7
		aB = aB + 4
		a6 = a8
		goto ax
	}
	aC = a7
aw:
	if uint32(l2+1) < 3 {
		goto g
	}
	L = aC
	N = b + 56 + aC<<2
ay:
	dI = *(*int32)(unsafe.Add(a, uint32(N)))
	if dI == 0 {
		ag = L
		goto b
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(N+4)))
	if dJ != 0 {
		goto az
	}
	ag = L + 1
	goto b
ad:
	dF = m.G1
	dG = Fn5903(m, l3, a0, b+64, b+56, l2, ai, dF+17079)
	a = m.M
	if dG < 0 {
		goto d
	}
	goto F
y:
	if l2 != 2 {
		goto af
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < a3 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = a3 + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < a4 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = a4 + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = az
	goto g
z:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < a2 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = a2 + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ax
	dA = m.G1
	dB = Fn5903(m, l3, a0, b+64, b+56, l2, ai, dA+17079)
	a = m.M
	if dB < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto F
ae:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < a1 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = a1 + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aw
	goto z
az:
	dK = *(*int32)(unsafe.Add(a, uint32(N+8)))
	if dK == 0 {
		goto ag
	}
	dL = *(*int32)(unsafe.Add(a, uint32(N+12)))
	if dL == 0 {
		goto ah
	}
	a9 = L + 4
	if a9 != 2 {
		L = a9
		N = N + 16
		goto ay
	}
	goto g
G:
	aY = 0
	C = aY
	D = cS
	E = aY
	F = aY
	G = cT
	H = cU
	I = cV
	J = cW
	K = cX
	goto a
ak:
	ak = m.Env.PyObject_GetIter(m, W)
	a = m.M
	if ak == 0 {
		aD = 0
		db = aD
		dc = X
		dd = aD
		de = 2686
		df = aD
		goto au
	}
	dO = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	be = *(*int32)(unsafe.Add(a, uint32(dO)+112))
	if be != 0 {
		e = ak
		aF = be
		bf = -1
		goto am
	}
	aE = 0
	cS = aE
	cT = ak
	cU = aE
	cV = 2686
	cW = aE
	cX = X
	goto G
H:
	cS = c
	cT = e
	cU = f
	cV = 2689
	cW = h
	cX = d
	goto G
I:
	aX = 0
	C = aX
	D = c
	E = aX
	F = aX
	G = e
	H = i
	I = cR
	J = g
	K = d
	goto a
J:
	cR = 2692
	goto I
aE:
	cQ = 0
	t = cQ
	R = c
	u = cP
	v = k
	w = aT
	x = cQ
	y = e
	S = i
	T = aa
	U = g
	V = d
	goto c
h:
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bm {
		goto K
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bn
	if bn != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
K:
	bo = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bo {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bo + 1
aF:
	ac = o
	aq = d
	ad = f
	ae = h
	af = d
	goto av
an:
	bk = m.T0[aF].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if bk != 0 {
		c = bk
		al = p
		goto ap
	}
	bl = m.Env.PyErr_Occurred(m)
	a = m.M
	if bl == 0 {
		goto h
	}
	dS = m.G25
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = Fn5724(m, bl, dT)
	a = m.M
	if dU != 0 {
		goto aG
	}
	aL = 0
	C = aL
	D = o
	E = aL
	F = aL
	G = e
	H = f
	I = 2686
	J = h
	K = d
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bj + 1
	aK = aJ
	goto B
ao:
	if bg <= p {
		goto h
	}
	aI = *(*int32)(unsafe.Add(a, uint32(e+16+p<<2)))
	bi = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bi {
		aK = aI
		goto B
	}
	bj = bi
	aJ = aI
	goto A
aG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
aq:
	bt = m.Env.PyErr_Occurred(m)
	a = m.M
	if bt == 0 {
		goto aH
	}
	dX = m.G22
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = m.Env.PyErr_GivenExceptionMatches(m, bt, dY)
	a = m.M
	if dZ == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aH:
	bu = Fn5703(m, aM)
	a = m.M
	if bu == 0 {
		goto H
	}
	j = bu
	goto C
ar:
	d3 = m.Env.PyObject_GetAttr(m, c, bv)
	a = m.M
	q = d3
	goto as
at:
	d4 = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[76])))
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	by = *(*int32)(unsafe.Add(a, uint32(d5)+72))
	if by == 0 {
		goto aI
	}
	d6 = m.T0[by].(func(*base.Module, int32, int32) int32)(m, c, bx)
	a = m.M
	r = d6
aJ:
	if r == 0 {
		C = q
		D = c
		E = aN
		F = j
		G = e
		H = f
		I = am
		J = h
		K = d
		goto a
	}
	d8 = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[77])))
	d9 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(d9)+72))
	if bA == 0 {
		goto aK
	}
	ea = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, r, bz)
	a = m.M
	z = ea
aL:
	if z != 0 {
		goto aM
	}
	t = q
	R = c
	u = 0
	v = r
	w = aN
	x = j
	y = e
	S = f
	T = am
	U = h
	V = d
	goto c
aI:
	d7 = m.Env.PyObject_GetAttr(m, c, bx)
	a = m.M
	r = d7
	goto aJ
aK:
	eb = m.Env.PyObject_GetAttr(m, r, bz)
	a = m.M
	z = eb
	goto aL
aM:
	bB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bB {
		goto L
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bC
	if bC != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
L:
	ec = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ed = m.G12
	if ec == ed {
		goto aN
	}
	bH = -2147483647
	A = 0
	O = j
	bI = b + 64 | 4
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = A
	bJ = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ee
	B = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[79])))
	if B == 0 {
		bV = q
		bW = z
		bX = A
		bY = O
		goto aP
	}
	bK = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bK {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bK + 1
aQ:
	g = m.Env.PyObject_Vectorcall(m, O, bI, bH, B)
	a = m.M
	if A == 0 {
		goto u
	}
	bL = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bL {
		goto u
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bM
	if bM != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
u:
	bN = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bN {
		goto M
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bO
	if bO != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
M:
	bP = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bP {
		goto N
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bQ
	if bQ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
N:
	bR = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bR {
		goto O
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bS
	if bS != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
O:
	bT = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bT {
		goto P
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bU
	if bU != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
P:
	if g != 0 {
		goto aR
	}
	an = 0
	bV = an
	bW = an
	bX = an
	bY = an
aP:
	t = bV
	R = c
	u = bW
	v = 0
	w = bX
	x = bY
	y = e
	S = f
	T = am
	U = h
	V = d
	goto c
aN:
	aO = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bD {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bD + 1
aS:
	bE = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bE {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bE + 1
aT:
	bF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bF {
		goto Q
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bG
	if bG != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
Q:
	bH = 2
	A = aP
	O = aO
	bI = b + 64
	goto aO
aR:
	if h == 0 {
		goto v
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bZ {
		goto v
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b0
	if b0 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	ef = m.G18
	if g == ef {
		goto R
	}
	eg = m.G17
	if g == eg {
		goto R
	}
	eh = m.G5
	if g != eh {
		goto aU
	}
R:
	ei = m.G18
	b4 = base.B2i32(g == ei)
aV:
	if b4 == 0 {
		goto aW
	}
	b5 = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[80])))
	b6 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741824 <= b6 {
		i = aQ
		goto S
	}
	b9 = b5 + 1002400
	ca = b6
	cb = aQ
aX:
	*(*int32)(unsafe.Add(a, uint32(cb))) = ca + 1
	ej = *(*int32)(unsafe.Add(a, uint32(b9)))
	i = ej
S:
	if f == 0 {
		goto w
	}
	cc = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cc {
		goto w
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cd
	if cd != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	ce = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[73])))
	aS = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[81])))
	el = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, ek, aS, el)
	a = m.M
	if Z == 0 {
		goto aY
	}
	cf = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cf {
		k = Z
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = cf + 1
	k = Z
T:
	ep = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[76])))
	eq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(eq)+72))
	if cj == 0 {
		goto aZ
	}
	er = m.T0[cj].(func(*base.Module, int32, int32) int32)(m, c, ci)
	a = m.M
	s = er
a0:
	aa = 2692
	aT = 0
	if s != 0 {
		goto a1
	}
	aU = 0
	t = aU
	R = c
	u = aU
	v = k
	w = aT
	x = aU
	y = e
	S = i
	T = aa
	U = g
	V = d
	goto c
aU:
	b1 = 0
	b2 = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if b1 <= b2 {
		b4 = b2
		goto aV
	}
	b3 = 0
	C = b3
	D = c
	E = b1
	F = b3
	G = e
	H = f
	I = 2690
	J = g
	K = d
	goto a
aW:
	b7 = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[82])))
	b8 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < b8 {
		i = aR
		goto S
	}
	b9 = b7 + 1002160
	ca = b8
	cb = aR
	goto aX
aY:
	cg = m.Env.PyErr_Occurred(m)
	a = m.M
	if cg == 0 {
		goto a2
	}
	em = m.G22
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = m.Env.PyErr_GivenExceptionMatches(m, cg, en)
	a = m.M
	if eo == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a2:
	ch = Fn5703(m, aS)
	a = m.M
	if ch == 0 {
		goto J
	}
	k = ch
	goto T
aZ:
	es = m.Env.PyObject_GetAttr(m, c, ci)
	a = m.M
	s = es
	goto a0
a1:
	et = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[77])))
	eu = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(eu)+72))
	if cl == 0 {
		goto a3
	}
	ev = m.T0[cl].(func(*base.Module, int32, int32) int32)(m, s, ck)
	a = m.M
	ao = ev
a4:
	if ao == 0 {
		cP = s
		goto U
	}
	cm = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cm {
		goto V
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cn
	if cn != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
V:
	n = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if n != 0 {
		goto a5
	}
	co = 0
	t = ao
	R = c
	u = co
	v = k
	w = aT
	x = co
	y = e
	S = i
	T = aa
	U = g
	V = d
	goto c
a3:
	ew = m.Env.PyObject_GetAttr(m, s, ck)
	a = m.M
	ao = ew
	goto a4
U:
	goto aE
a5:
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = ao
	cp = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cp {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cp + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = i
	cq = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+52))
	cs = *(*int32)(unsafe.Add(a, uint32(cq)+56))
	if cs == 0 {
		goto W
	}
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	if ct == 0 {
		goto W
	}
	ex = m.T0[ct].(func(*base.Module, int32, int32) int32)(m, k, n)
	a = m.M
	l = ex
X:
	if l == 0 {
		cP = n
		goto U
	}
	cu = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cu {
		goto Y
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cv
	if cv != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Y:
	cw = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cw {
		goto Z
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cx
	if cx != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Z:
	eB = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[75])))
	eC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(eC)+72))
	if cz == 0 {
		goto a7
	}
	eD = m.T0[cz].(func(*base.Module, int32, int32) int32)(m, c, cy)
	a = m.M
	P = eD
a8:
	if P != 0 {
		goto a9
	}
	cA = 0
	C = l
	D = c
	E = cA
	F = cA
	G = e
	H = i
	I = aa
	J = g
	K = d
	goto a
W:
	if cr == 0 {
		goto ba
	}
	ey = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	if ey != 0 {
		ez = Fn5704(m, k, n)
		a = m.M
		l = ez
		goto X
	}
ba:
	eA = Fn5705(m, k, n)
	a = m.M
	l = eA
	goto X
a7:
	eE = m.Env.PyObject_GetAttr(m, c, cy)
	a = m.M
	P = eE
	goto a8
a9:
	eF = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eG = m.G12
	if eF == eG {
		goto bb
	}
	ab = l
	Q = 0
	cF = -2147483646
	cG = b + 68
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	ap = Fn5687(m, ab, cG, cF)
	a = m.M
	if Q == 0 {
		goto x
	}
	cH = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cH {
		goto x
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cI
	if cI != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
x:
	cJ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cJ {
		goto aa
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cK
	if cK != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aa:
	cL = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cL {
		goto ab
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cM
	if cM != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ab:
	if ap == 0 {
		cR = aa
		goto I
	}
	cN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cN {
		o = c
		d = ap
		p = al
		f = i
		h = g
		goto j
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cO
	if cO != 0 {
		o = c
		d = ap
		p = al
		f = i
		h = g
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	o = c
	d = ap
	p = al
	f = i
	h = g
	goto j
bb:
	aV = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cB {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = cB + 1
bd:
	cC = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < cC {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = cC + 1
be:
	cD = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cD {
		goto ac
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cE
	if cE != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ac:
	ab = aV
	Q = aW
	cF = 3
	cG = b + 64
	goto bc
}
func Fn6143(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dj, b, aR, dk, aa, aS, at, aT, au, aU, dl, dm, av, aV, aw, aW int32
	var ab, dn, do, dp, dq, dr, aX, ax, ay, aY, ds, aZ, a0, az, A, B int32
	var dt, du, dv, dw, a1, dx, a2, C, c, dy, a3, dz, dA, e, dB, dC int32
	var dD, dE, a4, a5, a6, a7, a8, a9, ba, dF, aA, dG, J, bb, bc, dH int32
	var dI, dJ, bd, dK, be, dL, bf, dM, dN, t, bg, dO, aB, dP, K, bh int32
	var bi, dQ, dR, dS, bj, D, bk, bl, bm, bn, bo, dT, aC, dU, L, bp int32
	var bq, dV, dW, dX, br, bs, l, dY, bt, dZ, bu, d0, d1, f, bv, bw int32
	var d2, bx, d3, by, d4, d5, o, bz, d6, bA, d7, bB, d8, d9, u, ea int32
	var eb, aD, aE, bC, bD, bE, bF, E, v, bG, bH, ec, w, bI, bJ, bK int32
	var bL, bM, bN, bO, bP, bQ, bR, bS, bT, ac, bU, bV, bW, bX, aF, aG int32
	var aH, aI, aJ, aK, ad, ae, af, ag, ah, bY, bZ, n, ed, b0, ee, b1 int32
	var ef, eg, d, b2, b3, b4, eh, b5, ei, b6, ej, ek, h, b7, b8, el int32
	var aL, em, N, b9, ca, en, eo, ep, cb, i, eq, cc, er, cd, es, et int32
	var F, eu, ev, aM, aN, ce, cf, cg, ch, O, ci, G, cj, x, ck, cl int32
	var cm, cn, co, cp, aO, ew, cq, ex, cr, ey, ez, y, eA, eB, aP, aQ int32
	var cs, ct, cu, cv, j, H, cw, cx, eC, z, cy, cz, cA, cB, cC, cD int32
	var cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, P int32
	var Q, I, R, S, cT, cU, ai, aj, ak, al, cV, cW, cX, cY, cZ, c0 int32
	var c1, c2, p, q, k, r, c3, c4, T, U, V, c5, c6, W, X, am int32
	var an, c7, c8, g, c9, s, ao, da, db, ap, dc, dd, Y, aq, eD, eE int32
	var eF, ar, de, df, as, dg, dh, di, Z int32
	var eG int64
	_, _ = dp, eF
	dj = m.G0
	b = dj - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aR = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dk
	eG = *(*int64)(unsafe.Add(a, uint32(aR)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eG
	if l3 == 0 {
		goto r
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aa < 0 {
		goto d
	}
	if aa == 0 {
		goto r
	}
	aS = l1 + l2<<2
	switch l2 {
	case 0:
		goto ad
	case 1:
		goto s
	case 2:
		goto ae
	default:
	}
af:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ab + 9772
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ab + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ab + 27635
	dn = m.G15
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = m.Env.PyErr_Format(m, do, ab+124861, b)
	a = m.M
e:
	as = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if as == 0 {
		goto i
	}
	dg = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dg {
		goto i
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dh
	if dh != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
i:
	di = m.G1
	Fn5700(m, di+9736, 2768, di+3818)
	a = m.M
	Z = 0
f:
	m.G0 = b + 96
	return Z
d:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ar == 0 {
		goto e
	}
	de = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < de {
		goto e
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = df
	if df != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aq + 9772
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aq + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aq + 27635
	eD = m.G15
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = m.Env.PyErr_Format(m, eE, aq+124861, b+32)
	a = m.M
	goto d
ag:
	Y = A + 2
	goto c
ah:
	Y = A + 3
	goto c
g:
	dx = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[85])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	dy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(dy)+72))
	if a3 == 0 {
		goto ai
	}
	dz = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, c, a2)
	a = m.M
	e = dz
aj:
	if e != 0 {
		goto ak
	}
	g = 2778
a:
	c9 = m.G1
	Fn5700(m, c9+9736, g, c9+3818)
	a = m.M
	s = 0
h:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ao == 0 {
		goto j
	}
	da = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < da {
		goto j
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = db
	if db != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
j:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ap == 0 {
		Z = s
		goto f
	}
	dc = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dc {
		Z = s
		goto f
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dd
	if dd != 0 {
		Z = s
		goto f
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	Z = s
	goto f
t:
	aX = (2 - l2) & 3
	if aX == 0 {
		az = l2
		goto al
	}
	ax = l2
	ay = b + 56 + l2<<2
	aY = aX
am:
	ds = *(*int32)(unsafe.Add(a, uint32(ay)))
	if ds == 0 {
		Y = ax
		goto c
	}
	aZ = ax + 1
	a0 = aY + -1
	if a0 != 0 {
		ax = aZ
		ay = ay + 4
		aY = a0
		goto am
	}
	az = aZ
al:
	if uint32(l2+1) < 3 {
		goto g
	}
	A = az
	B = b + 56 + az<<2
an:
	dt = *(*int32)(unsafe.Add(a, uint32(B)))
	if dt == 0 {
		Y = A
		goto c
	}
	du = *(*int32)(unsafe.Add(a, uint32(B+4)))
	if du != 0 {
		goto ao
	}
	Y = A + 1
	goto c
ad:
	dq = m.G1
	dr = Fn5903(m, l3, aS, b+64, b+56, l2, aa, dq+9772)
	a = m.M
	if dr < 0 {
		goto d
	}
	goto t
r:
	if l2 != 2 {
		goto af
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	aV = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aV {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aV + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < aW {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = aW + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aw
	goto g
s:
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	aU = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < aU {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = aU + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = au
	dl = m.G1
	dm = Fn5903(m, l3, aS, b+64, b+56, l2, aa, dl+9772)
	a = m.M
	if dm < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto t
ae:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aT {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aT + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = at
	goto s
ao:
	dv = *(*int32)(unsafe.Add(a, uint32(B+8)))
	if dv == 0 {
		goto ag
	}
	dw = *(*int32)(unsafe.Add(a, uint32(B+12)))
	if dw == 0 {
		goto ah
	}
	a1 = A + 4
	if a1 != 2 {
		A = a1
		B = B + 16
		goto an
	}
	goto g
ai:
	dA = m.Env.PyObject_GetAttr(m, c, a2)
	a = m.M
	e = dA
	goto aj
ak:
	dB = m.G18
	if e == dB {
		goto u
	}
	dC = m.G17
	if e == dC {
		goto u
	}
	dD = m.G5
	if e != dD {
		goto at
	}
u:
	dE = m.G18
	a7 = base.B2i32(e == dE)
au:
	a8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a8 {
		goto v
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a9
	if a9 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	if a7 == 0 {
		goto av
	}
	ba = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[73])))
	aA = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[86])))
	dG = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, dF, aA, dG)
	a = m.M
	if J == 0 {
		goto aw
	}
	bb = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bb {
		n = J
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bb + 1
	n = J
w:
	ed = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[87])))
	ee = *(*int32)(unsafe.Add(a, uint32(n)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(ee)+72))
	if b1 == 0 {
		goto ax
	}
	ef = m.T0[b1].(func(*base.Module, int32, int32) int32)(m, n, b0)
	a = m.M
	d = ef
ay:
	b2 = 2779
	if d != 0 {
		goto az
	}
	cP = 0
	cQ = n
	cR = b2
aA:
	cS = 0
	P = cS
	Q = cP
	I = cQ
	R = cS
	S = cR
k:
	cT = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cT {
		goto x
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cU
	if cU != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
x:
	if Q != 0 {
		ai = P
		aj = Q
		ak = R
		al = S
		goto y
	}
	p = P
	q = 0
	k = R
	r = S
b:
	if k == 0 {
		goto l
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c3 {
		goto l
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c4
	if c4 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	if p == 0 {
		W = q
		X = r
		goto m
	}
	T = p
	U = q
	V = r
z:
	c5 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < c5 {
		W = U
		X = V
		goto m
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = c6
	if c6 != 0 {
		W = U
		X = V
		goto m
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	W = U
	X = V
m:
	if W == 0 {
		g = X
		goto a
	}
	am = W
	an = X
aB:
	c7 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < c7 {
		g = an
		goto a
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = c8
	if c8 != 0 {
		g = an
		goto a
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	g = an
	goto a
A:
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
	p = cY
	q = c0
	k = c1
	r = c2
	goto b
B:
	bY = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bY {
		p = ad
		q = af
		k = ag
		r = ah
		goto b
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bZ
	if bZ == 0 {
		cY = ad
		cZ = ae
		c0 = af
		c1 = ag
		c2 = ah
		goto A
	}
	p = ad
	q = af
	k = ag
	r = ah
	goto b
C:
	aK = 0
	ad = aK
	ae = t
	af = aK
	ag = aK
	ah = 2785
	goto B
D:
	if aG == 0 {
		p = aF
		q = aH
		k = aI
		r = aJ
		goto b
	}
	ad = aF
	ae = aG
	af = aH
	ag = aI
	ah = aJ
	goto B
at:
	a4 = 0
	a5 = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if a4 <= a5 {
		a7 = a5
		goto au
	}
	a6 = 0
	aF = a6
	aG = e
	aH = a4
	aI = a6
	aJ = 2778
	goto D
av:
	dK = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[88])))
	dL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(dL)+72))
	if bf == 0 {
		goto aC
	}
	dM = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, c, be)
	a = m.M
	t = dM
aD:
	if t != 0 {
		goto aE
	}
	g = 2785
	goto a
aw:
	bc = m.Env.PyErr_Occurred(m)
	a = m.M
	if bc == 0 {
		goto E
	}
	dH = m.G22
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = m.Env.PyErr_GivenExceptionMatches(m, bc, dI)
	a = m.M
	if dJ != 0 {
		goto aF
	}
	g = 2779
	goto a
E:
	bd = Fn5703(m, aA)
	a = m.M
	if bd != 0 {
		n = bd
		goto w
	}
	g = 2779
	goto a
aF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
aC:
	dN = m.Env.PyObject_GetAttr(m, c, be)
	a = m.M
	t = dN
	goto aD
aE:
	bg = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[73])))
	aB = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[89])))
	dP = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, dO, aB, dP)
	a = m.M
	if K == 0 {
		goto aG
	}
	bh = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bh {
		D = K
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bh + 1
	D = K
F:
	bk = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bk {
		goto G
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bl
	if bl != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
G:
	bm = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bm {
		goto H
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bn
	if bn != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
H:
	if t == D {
		goto aH
	}
	bo = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[73])))
	aC = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[86])))
	dU = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, dT, aC, dU)
	a = m.M
	if L == 0 {
		goto aI
	}
	bp = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bp {
		l = L
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bp + 1
	l = L
I:
	dY = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[87])))
	dZ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(dZ)+72))
	if bu == 0 {
		goto aJ
	}
	d0 = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, l, bt)
	a = m.M
	f = d0
aK:
	if f != 0 {
		goto aL
	}
	am = l
	an = 2786
	goto aB
aG:
	bi = m.Env.PyErr_Occurred(m)
	a = m.M
	if bi == 0 {
		goto aM
	}
	dQ = m.G22
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = m.Env.PyErr_GivenExceptionMatches(m, bi, dR)
	a = m.M
	if dS == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aM:
	bj = Fn5703(m, aB)
	a = m.M
	if bj == 0 {
		goto C
	}
	D = bj
	goto F
aH:
	bs = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bs {
		s = C
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bs + 1
	s = C
	goto h
aI:
	bq = m.Env.PyErr_Occurred(m)
	a = m.M
	if bq == 0 {
		goto J
	}
	dV = m.G22
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = m.Env.PyErr_GivenExceptionMatches(m, bq, dW)
	a = m.M
	if dX != 0 {
		goto aN
	}
	g = 2786
	goto a
J:
	br = Fn5703(m, aC)
	a = m.M
	if br != 0 {
		l = br
		goto I
	}
	g = 2786
	goto a
aN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto J
aJ:
	d1 = m.Env.PyObject_GetAttr(m, l, bt)
	a = m.M
	f = d1
	goto aK
aL:
	bv = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bv {
		goto K
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bw
	if bw != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
K:
	d2 = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[88])))
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	by = *(*int32)(unsafe.Add(a, uint32(d3)+72))
	if by == 0 {
		goto aO
	}
	d4 = m.T0[by].(func(*base.Module, int32, int32) int32)(m, c, bx)
	a = m.M
	o = d4
aP:
	bz = 2787
	if o != 0 {
		goto aQ
	}
	T = f
	U = 0
	V = bz
	goto z
aO:
	d5 = m.Env.PyObject_GetAttr(m, c, bx)
	a = m.M
	o = d5
	goto aP
aQ:
	d6 = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[90])))
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(d7)+72))
	if bB == 0 {
		goto aR
	}
	d8 = m.T0[bB].(func(*base.Module, int32, int32) int32)(m, c, bA)
	a = m.M
	u = d8
aS:
	if u == 0 {
		T = f
		U = o
		V = bz
		goto z
	}
	ea = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eb = m.G12
	if ea == eb {
		goto aT
	}
	E = f
	v = 0
	bG = b + 64 | 4
	bH = -2147483647
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	ec = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[91])))
	if w == 0 {
		bU = E
		bV = v
		bW = o
		bX = u
		goto aV
	}
	bI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bI {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bI + 1
aW:
	bJ = m.Env.PyObject_Vectorcall(m, E, bG, bH, w)
	a = m.M
	if v == 0 {
		goto n
	}
	bK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bK {
		goto n
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bL
	if bL != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
n:
	bM = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bM {
		goto L
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bN
	if bN != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
L:
	bO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bO {
		goto M
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bP
	if bP != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
M:
	bQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bQ {
		goto N
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bR
	if bR != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
N:
	bS = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bS {
		goto O
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bT
	if bT != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
O:
	if bJ != 0 {
		s = bJ
		goto h
	}
	ac = 0
	bU = ac
	bV = ac
	bW = ac
	bX = ac
aV:
	aF = bU
	aG = bV
	aH = bW
	aI = bX
	aJ = 2786
	goto D
aR:
	d9 = m.Env.PyObject_GetAttr(m, c, bA)
	a = m.M
	u = d9
	goto aS
aT:
	aD = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bC {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bC + 1
aX:
	bD = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bD {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bD + 1
aY:
	bE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bE {
		goto P
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bF
	if bF != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
P:
	E = aD
	v = aE
	bG = b + 64
	bH = 2
	goto aU
ax:
	eg = m.Env.PyObject_GetAttr(m, n, b0)
	a = m.M
	d = eg
	goto ay
y:
	cV = *(*int32)(unsafe.Add(a, uint32(aj)))
	if cV <= 1073741823 {
		goto aZ
	}
	p = ai
	q = 0
	k = ak
	r = al
	goto b
az:
	b3 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b3 {
		goto Q
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b4
	if b4 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Q:
	eh = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[85])))
	ei = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(ei)+72))
	if b6 == 0 {
		goto a0
	}
	ej = m.T0[b6].(func(*base.Module, int32, int32) int32)(m, c, b5)
	a = m.M
	h = ej
a1:
	if h != 0 {
		goto a2
	}
	b7 = 0
	ai = b7
	aj = d
	ak = b7
	al = 2781
	goto y
a0:
	ek = m.Env.PyObject_GetAttr(m, c, b5)
	a = m.M
	h = ek
	goto a1
a2:
	b8 = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[73])))
	aL = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[92])))
	em = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, el, aL, em)
	a = m.M
	if N == 0 {
		goto a3
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b9 {
		i = N
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = b9 + 1
	i = N
R:
	eq = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[85])))
	er = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(er)+72))
	if cd == 0 {
		goto a4
	}
	es = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, c, cc)
	a = m.M
	F = es
a5:
	if F == 0 {
		cO = i
		goto S
	}
	eu = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ev = m.G12
	if eu == ev {
		goto a6
	}
	O = i
	ci = b + 68
	G = 0
	cj = -2147483647
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	x = Fn5687(m, O, ci, cj)
	a = m.M
	if G == 0 {
		goto o
	}
	ck = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ck {
		goto o
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cl
	if cl != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
o:
	cm = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cm {
		goto T
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cn
	if cn != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
T:
	co = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < co {
		goto U
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cp
	if cp != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
U:
	aO = 0
	if x == aO {
		cO = aO
		goto S
	}
	ew = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[90])))
	ex = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(ex)+72))
	if cr == 0 {
		goto a8
	}
	ey = m.T0[cr].(func(*base.Module, int32, int32) int32)(m, c, cq)
	a = m.M
	y = ey
a9:
	if y != 0 {
		goto ba
	}
	P = aO
	Q = d
	I = h
	R = x
	S = 2783
	goto k
V:
	cP = d
	cQ = h
	cR = 2782
	goto aA
a3:
	ca = m.Env.PyErr_Occurred(m)
	a = m.M
	if ca == 0 {
		goto bb
	}
	en = m.G22
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = m.Env.PyErr_GivenExceptionMatches(m, ca, eo)
	a = m.M
	if ep == 0 {
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bb:
	cb = Fn5703(m, aL)
	a = m.M
	if cb == 0 {
		goto V
	}
	i = cb
	goto R
a4:
	et = m.Env.PyObject_GetAttr(m, c, cc)
	a = m.M
	F = et
	goto a5
S:
	P = cO
	Q = d
	I = h
	R = 0
	S = 2782
	goto k
a6:
	aM = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ce {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = ce + 1
bc:
	cf = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < cf {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = cf + 1
bd:
	cg = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cg {
		goto W
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ch
	if ch != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
W:
	O = aM
	ci = b + 64
	G = aN
	cj = 2
	goto a7
a8:
	ez = m.Env.PyObject_GetAttr(m, c, cq)
	a = m.M
	y = ez
	goto a9
ba:
	eA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eB = m.G12
	if eA == eB {
		goto be
	}
	j = 0
	H = d
	cw = b + 64 | 4
	cx = -2147483647
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	eC = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[93])))
	if z == 0 {
		goto bg
	}
	cy = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cy {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = cy + 1
bh:
	cz = m.Env.PyObject_Vectorcall(m, H, cw, cx, z)
	a = m.M
	if j == 0 {
		goto p
	}
	cA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cA {
		goto p
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cB
	if cB != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
p:
	cC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cC {
		goto X
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cD
	if cD != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
X:
	cE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cE {
		goto Y
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cF
	if cF != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Y:
	cG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cG {
		goto Z
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cH
	if cH != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
Z:
	cI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cI {
		goto aa
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cJ
	if cJ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aa:
	cK = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cK {
		goto ab
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cL
	if cL != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ab:
	if cz != 0 {
		s = cz
		goto h
	}
	g = 2779
	goto a
be:
	aP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < cs {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cs + 1
bi:
	ct = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ct {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = ct + 1
bj:
	cu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cu {
		goto ac
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cv
	if cv != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ac:
	j = aQ
	H = aP
	cw = b + 64
	cx = 2
	goto bf
bg:
	if j == 0 {
		goto q
	}
	cM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cM {
		goto q
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cN
	if cN != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	P = y
	Q = H
	I = h
	R = x
	S = b2
	goto k
aZ:
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cW
	cX = 0
	if cW != 0 {
		p = ai
		q = cX
		k = ak
		r = al
		goto b
	}
	cY = ai
	cZ = aj
	c0 = cX
	c1 = ak
	c2 = al
	goto A
}
func Fn7227(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cO = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cO
	ek = *(*int64)(unsafe.Add(a, uint32(aH)+uint32(_consts[95])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = Z + 15856
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z + 27635
	cR = m.G15
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = m.Env.PyErr_Format(m, cS, Z+124861, b)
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
	Fn7181(m, cM+15826, 50, cM+3466)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ae + 15856
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ae + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ae + 27635
	eh = m.G15
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = m.Env.PyErr_Format(m, ei, ae+124861, b+32)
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
	c2 = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[97])))
	c4 = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[98])))
	E = Fn7174(m, c3, b+64, 1, c4, 2)
	a = m.M
	if E != 0 {
		goto ag
	}
	aS = m.G1
	Fn7181(m, aS+15826, 60, aS+3466)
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
	cV = Fn7221(m, l3, aI, b+64, b+56, l2, Y, cU+15856)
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
	cQ = Fn7221(m, l3, aI, b+64, b+56, l2, Y, cP+15856)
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
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[96])))
	i = Fn7175(m, E, c6)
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
	Fn7181(m, cv+15826, cs, cv+3466)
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
	aV = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[99])))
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
	Fn7181(m, cr+15826, n, cr+3466)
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
	aY = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[100])))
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
	bc = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[99])))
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
	du = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[101])))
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
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[102])))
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
	w = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[102])))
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
	a9 = Fn7183(m, F)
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
	dD = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[101])))
	at = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[103])))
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
	d3 = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[101])))
	ax = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[104])))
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
	bK = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[105])))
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
	Fn7181(m, co+15826, ch, co+3466)
	a = m.M
	r = e
	s = cg
	t = g
	u = 0
	goto d
s:
	dJ = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[106])))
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
	au = Fn7183(m, at)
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
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[107])))
	q = Fn7176(m, dP)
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
	dU = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[101])))
	aw = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[108])))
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
	bx = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[109])))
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
	bn = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[110])))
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
	bw = Fn7183(m, aw)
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
	bJ = Fn7183(m, ax)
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
	J = Fn7180(m, T, bR, bS)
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
	x = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[111])))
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
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[112])))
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
	Fn7181(m, b7+15826, 79, b7+3466)
	a = m.M
	r = e
	s = h
	t = g
	u = 0
	goto d
}
func Fn7619(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cY = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cY
	ew = *(*int64)(unsafe.Add(a, uint32(a0)+uint32(_consts[114])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = W + 38034
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = W + 27635
	c1 = m.G15
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = m.Env.PyErr_Format(m, c2, W+124861, b)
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
	Fn7487(m, cW+38003, 276, cW+1676)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ap + 38034
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ap + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ap + 27635
	et = m.G15
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = m.Env.PyErr_Format(m, eu, ap+124861, b+32)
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
	dL = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[115])))
	aM = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[116])))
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
	dQ = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[115])))
	aN = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[117])))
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
	s = Fn7484(m, K, bI, bJ)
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
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[118])))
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
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d3
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	B = Fn7484(m, L, bU, bT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = B
	Fn7470(m, aR)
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
	Fn7520(m, B, aS, aS, aS)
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
	d6 = Fn7585(m, o, h)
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
	Fn7487(m, cg+38003, t, cg+1676)
	a = m.M
	Fn7586(m, D, b+92, b+88, b+84)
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
	eq = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[120])))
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
	Fn7487(m, cE+38003, p, cE+1676)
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
	c5 = Fn7579(m, l3, a1, b+72, b+64, l2, V, c4+38034)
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
	c0 = Fn7579(m, l3, a1, b+72, b+64, l2, V, cZ+38034)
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
	dh = Fn7620(m, c, d)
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
	dn = Fn7621(m, c, d)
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
	dB = Fn7623(m, c, d)
	a = m.M
	z = dB
	goto e
aT:
	dx = m.G32
	if bp != dx {
		goto f
	}
	dy = Fn7622(m, c, d)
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
	dD = Fn7624(m, c, d)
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
	bz = Fn7494(m, aM)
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
	bD = Fn7494(m, aN)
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
	en = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[121])))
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
	R = Fn7484(m, es, b+76, -2147483647)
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
	Fn7520(m, R, C, C, C)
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
func Fn9074(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cK = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cK
	ec = *(*int64)(unsafe.Add(a, uint32(aH)+uint32(_consts[123])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aa + 81692
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aa + 27635
	cN = m.G15
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_Format(m, cO, aa+124861, b)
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
	Fn8765(m, cI+81652, 2474, cI+3787)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = an + 81692
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = an + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = an + 27635
	d9 = m.G15
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = m.Env.PyErr_Format(m, ea, an+124861, b+32)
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
	aS = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[124])))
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
	Fn8765(m, aU+81652, 2484, aU+3787)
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
	cR = Fn8903(m, l3, aI, b+56, b+72, l2, Z, cQ+81692)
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
	cM = Fn8903(m, l3, aI, b+56, b+72, l2, Z, cL+81692)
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
	Fn8765(m, bV+81652, aD, bV+3787)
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
	Fn8765(m, cp+81652, N, cp+3787)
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
	l = Fn8758(m, R, b0, b1)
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
	aW = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[125])))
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
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[126])))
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
	a4 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[127])))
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
	bD = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[128])))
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
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[129])))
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
		de = Fn8769(m, p, e)
		a = m.M
		q = de
		goto F
	}
aE:
	df = Fn8770(m, p, e)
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
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[130])))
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
	bl = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[125])))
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
	bq = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[131])))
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
	dy = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[132])))
	aC = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[133])))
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
	by = Fn8768(m, aC)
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
	A = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[134])))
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
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[135])))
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
	b9 = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[127])))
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
	cd = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[136])))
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
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[130])))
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
func Fn9891(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cZ = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cZ
	dV = *(*int64)(unsafe.Add(a, uint32(aM)+uint32(_consts[138])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = S + 67410
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = S + 27635
	c2 = m.G15
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = m.Env.PyErr_Format(m, c3, S+124861, b)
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
	Fn9657(m, cX+67343, 2442, cX+2429)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = an + 67410
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = an + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = an + 27635
	dS = m.G15
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = m.Env.PyErr_Format(m, dT, an+124861, b+32)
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
	dg = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[139])))
	aB = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[140])))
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
	a5 = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[141])))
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
	y = Fn9643(m, E, bd, be)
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
	c6 = Fn9762(m, l3, aN, b+64, b+56, l2, R, c5+67410)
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
	c1 = Fn9762(m, l3, aN, b+64, b+56, l2, R, c0+67410)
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
	dt = Fn9856(m, q, k)
	a = m.M
	aF = dt
R:
	if aF == 0 {
		n = Z
		goto b
	}
s:
	bI = m.G1
	Fn9657(m, bI+67343, 2453, bI+2429)
	a = m.M
	Fn9774(m, C, b+108, b+100, b+104)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bJ {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bJ + 1
aD:
	bK = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[139])))
	aG = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[142])))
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
	Fn9774(m, K, b+96, b+92, b+88)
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
	Fn9657(m, cO+67343, n, cO+2429)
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
	a4 = Fn9660(m, aB)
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
	bN = Fn9660(m, aG)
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
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[143])))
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
	dN = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dO
	I = Fn9643(m, H, bX, bY)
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
	Fn9698(m, I, J, J)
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
func Fn10425(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cU, b, aP, cV, an, ao, aQ, cW, cX, aR, cY, aS, cZ, aT, ap, c0 int32
	var U, c1, c2, c3, V, aU, aV, aq, aW, c4, aX, c5, aY, v, c, h int32
	var c6, aZ, c7, a0, c8, W, c9, da, db, X, a1, a2, a3, dc, i, a4 int32
	var ar, dd, a5, de, a6, df, dg, w, Y, a7, a8, a9, dh, ba, di, as int32
	var dj, K, bb, bc, dk, dl, dm, at, au, bd, be, av, dn, do, aw, bf int32
	var bg, bh, Z, bi, r, bj, dp, ax, dq, L, bk, bl, dr, ds, dt, bm int32
	var g, e, ay, bn, du, C, dv, bo, dw, bp, dx, dy, bq, br, bs, bt int32
	var dz, dA, dB, dC, s, bu, bv, bw, bx, by, az, dD, dE, D, bz, bA int32
	var dF, dG, aa, aA, bB, bC, bD, bE, E, N, bF, bG, d, bH, bI, bJ int32
	var bK, bL, bM, bN, bO, dH, F, dI, aB, x, dJ, bP, aC, bQ, aD, bR int32
	var dK, ab, y, z, bS, dL, aE, dM, O, bT, bU, dN, dO, dP, bV, aF int32
	var bW, p, bX, bY, bZ, b0, dQ, dR, dS, dT, t, b1, b2, b3, ac, aG int32
	var b4, b5, b6, b7, b8, b9, aH, ad, dU, dV, dW, dX, ca, f, cb, dY int32
	var dZ, d0, d1, cc, cd, ce, cf, d2, d3, cg, ch, ci, cj, ck, aI, cl int32
	var cm, aJ, cn, co, cp, cq, cr, d4, d5, ae, d6, d7, P, cs, ct, cu int32
	var G, af, cv, cw, d8, d9, ea, eb, ec, ed, H, cx, cy, Q, R, ag int32
	var cz, cA, cB, cC, cD, aK, aL, aM, ah, ai, cE, j, k, l, n, aj int32
	var cF, cG, cH, cI, q, I, J, ak, cJ, cK, cL, cM, cN, aN, aO, A int32
	var B, cO, cP, o, u, al, cQ, cR, am, cS, cT, S, T int32
	var ee int64
	_, _ = c3, db
	cU = m.G0
	b = cU - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aP = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cV
	ee = *(*int64)(unsafe.Add(a, uint32(aP)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ee
	if l3 == 0 {
		goto t
	}
	an = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if an < 0 {
		goto i
	}
	if an == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto Z
	default:
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = W + 71583
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = W + 125320
	c9 = m.G15
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = m.Env.PyErr_Format(m, da, W+124861, b)
	a = m.M
d:
	X = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if X == 0 {
		goto j
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < a1 {
		goto j
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = a2
	if a2 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
j:
	a3 = m.G1
	Fn10282(m, a3+71559, 92, a3+2765)
	a = m.M
	S = b
	T = 0
e:
	m.G0 = S + 112
	return T
v:
	a4 = 93
	ar = 0
	if i == ar {
		ah = ar
		ai = a4
		goto f
	}
	dd = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[148])))
	de = *(*int32)(unsafe.Add(a, uint32(i)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(de)+72))
	if a6 == 0 {
		goto ab
	}
	df = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, i, a5)
	a = m.M
	w = df
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = w
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if w == 0 {
		goto ad
	}
	if 1073741823 < Y {
		goto w
	}
	a7 = Y + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a7
	if a7 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	a8 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a8 {
		goto x
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a9
	if a9 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	dh = m.G5
	if w != dh {
		goto ae
	}
	ba = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[149])))
	as = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[150])))
	dj = *(*int32)(unsafe.Add(a, uint32(as)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, di, as, dj)
	a = m.M
	if K == 0 {
		goto af
	}
	bb = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bb {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bb + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = K
	r = K
ah:
	bj = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[149])))
	ax = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[151])))
	dq = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, dp, ax, dq)
	a = m.M
	if L == 0 {
		goto ai
	}
	bk = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bk {
		g = L
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bk + 1
	g = L
y:
	e = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	ay = 94
	bn = 0
	if e != 0 {
		goto aj
	}
	j = g
	k = bn
	l = 0
	n = ay
a:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aj == 0 {
		goto k
	}
	cF = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cF {
		goto k
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cG
	if cG != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
k:
	if j == 0 {
		q = k
		I = l
		J = n
		goto b
	}
	cH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cH {
		q = k
		I = l
		J = n
		goto b
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cI
	if cI != 0 {
		q = k
		I = l
		J = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	q = k
	I = l
	J = n
b:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ak == 0 {
		goto l
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cJ {
		goto l
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cK
	if cK != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
l:
	if q == 0 {
		goto m
	}
	cL = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cL {
		goto m
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cM
	if cM != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
m:
	cN = m.G1
	Fn10282(m, cN+71559, J, cN+2765)
	a = m.M
	aN = 0
	aO = I
ak:
	if aO == 0 {
		o = b
		u = aN
		goto g
	}
	A = aN
	B = aO
h:
	cO = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cO {
		o = b
		u = A
		goto g
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cP
	if cP != 0 {
		o = b
		u = A
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	o = b
	u = A
g:
	al = *(*int32)(unsafe.Add(a, uint32(o)+56))
	if al == 0 {
		goto n
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cQ {
		goto n
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cR
	if cR != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
n:
	am = *(*int32)(unsafe.Add(a, uint32(o)+60))
	if am == 0 {
		S = o
		T = u
		goto e
	}
	cS = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cS {
		S = o
		T = u
		goto e
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cT
	if cT != 0 {
		S = o
		T = u
		goto e
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	S = o
	T = u
	goto e
al:
	dc = m.Env.PyObject_GetAttr(m, c, aZ)
	a = m.M
	i = dc
	goto v
o:
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h
	c6 = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[152])))
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(c7)+72))
	if a0 == h {
		goto al
	}
	c8 = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, c, aZ)
	a = m.M
	i = c8
	goto v
t:
	if l2 != 1 {
		goto aa
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	aW = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aW {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aW + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aq
	c4 = m.G17
	aX = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < aX {
		goto an
	}
	c5 = m.G17
	*(*int32)(unsafe.Add(a, uint32(c5))) = aX + 1
an:
	aY = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aY
	v = aY
	goto o
i:
	V = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if V == 0 {
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aU {
		goto d
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = aV
	if aV != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto d
u:
	cW = m.G1
	cX = Fn10416(m, l3, l1+l2<<2, b+64, b+56, l2, an, cW+71583)
	a = m.M
	if cX < 0 {
		goto i
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aR != 0 {
		ap = aR
		goto ao
	}
	cY = m.G17
	aS = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < aS {
		goto ap
	}
	cZ = m.G17
	*(*int32)(unsafe.Add(a, uint32(cZ))) = aS + 1
ap:
	aT = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aT
	ap = aT
ao:
	if l2 != 0 {
		v = ap
		goto o
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if c0 != 0 {
		v = ap
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U + 71583
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U + 125320
	c1 = m.G15
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = m.Env.PyErr_Format(m, c2, U+124861, b+32)
	a = m.M
	goto i
Z:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	aQ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aQ {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aQ + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ao
	goto u
f:
	cE = 0
	j = cE
	k = ah
	l = cE
	n = ai
	goto a
ab:
	dg = m.Env.PyObject_GetAttr(m, i, a5)
	a = m.M
	w = dg
	goto ac
z:
	ah = 0
	ai = 94
	goto f
p:
	j = 0
	k = aK
	l = aL
	n = aM
	goto a
A:
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
	aK = 0
	aL = cC
	aM = cD
	goto p
ad:
	if 1073741823 < Y {
		ah = ar
		ai = a4
		goto f
	}
	bh = Y + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bh
	Z = 0
	bi = 93
	if bh != 0 {
		j = Z
		k = Z
		l = Z
		n = bi
		goto a
	}
	cB = i
	cC = Z
	cD = bi
	goto A
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < be {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = be + 1
ar:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = av
	dn = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aw = m.Env.PyObject_VectorcallMethod(m, do, b+64, int32(-2147483647), av)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aw
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bf {
		goto B
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bg
	if bg != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	if aw != 0 {
		o = b
		u = aw
		goto g
	}
	ah = av
	ai = 103
	goto f
af:
	bc = m.Env.PyErr_Occurred(m)
	a = m.M
	if bc == 0 {
		goto C
	}
	dk = m.G22
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = m.Env.PyErr_GivenExceptionMatches(m, bc, dl)
	a = m.M
	if dm != 0 {
		goto as
	}
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = at
	q = at
	I = at
	J = 94
	goto b
C:
	au = Fn10285(m, as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = au
	if au != 0 {
		r = au
		goto ah
	}
	bd = 0
	q = bd
	I = bd
	J = 94
	goto b
as:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto C
ai:
	bl = m.Env.PyErr_Occurred(m)
	a = m.M
	if bl == 0 {
		goto at
	}
	dr = m.G22
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = m.Env.PyErr_GivenExceptionMatches(m, bl, ds)
	a = m.M
	if dt == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
at:
	bm = Fn10285(m, ax)
	a = m.M
	if bm == 0 {
		goto z
	}
	g = bm
	goto y
aj:
	du = m.G26
	C = *(*int32)(unsafe.Add(a, uint32(du)))
	if C < 1073741824 {
		goto au
	}
	dv = m.G26
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = dv
av:
	dw = m.G26
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = dw
D:
	dy = m.G26
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = dy
	bq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+52))
	bs = *(*int32)(unsafe.Add(a, uint32(bq)+56))
	if bs == 0 {
		goto E
	}
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	if bt == 0 {
		goto E
	}
	dz = m.T0[bt].(func(*base.Module, int32, int32) int32)(m, g, e)
	a = m.M
	s = dz
F:
	if s != 0 {
		goto aw
	}
	j = g
	k = bn
	l = 0
	n = ay
	goto a
ax:
	bp = m.G26
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bp
	*(*int32)(unsafe.Add(a, uint32(bp))) = C + 2
	if 1073741821 < C {
		goto D
	}
	dx = m.G26
	*(*int32)(unsafe.Add(a, uint32(dx))) = C + 3
	goto D
au:
	bo = m.G26
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = bo
	*(*int32)(unsafe.Add(a, uint32(bo))) = C + 1
	if C != 1073741823 {
		goto ax
	}
	goto av
E:
	if br == 0 {
		goto ay
	}
	dA = *(*int32)(unsafe.Add(a, uint32(br)+12))
	if dA != 0 {
		dB = Fn10286(m, g, e)
		a = m.M
		s = dB
		goto F
	}
ay:
	dC = Fn10287(m, g, e)
	a = m.M
	s = dC
	goto F
aw:
	bu = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bu {
		goto G
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bv
	if bv != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
G:
	bw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bw {
		goto H
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bx
	if bx != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
H:
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < by {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = by + 1
az:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = az
	dD = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	D = m.Env.PyObject_VectorcallMethod(m, dE, b+64, int32(-2147483647), az)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	bz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bz {
		goto I
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bA
	if bA != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
I:
	if D == 0 {
		j = az
		k = s
		l = 0
		n = ay
		goto a
	}
	dF = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dG = m.G12
	if dF == dG {
		goto aA
	}
	E = 0
	N = r
	bF = b + 68
	bG = -2147483646
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	d = Fn10275(m, N, bF, bG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d
	if E == 0 {
		goto q
	}
	bH = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bH {
		goto q
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bI
	if bI != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
q:
	bJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bJ {
		goto J
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bK
	if bK != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
J:
	bL = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bL {
		goto K
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bM
	if bM != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	bN = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bN {
		goto L
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bO
	if bO != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if d != 0 {
		goto aC
	}
	dH = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Q = dH
	R = 94
aD:
	ag = 0
	if Q == ag {
		aK = ag
		aL = d
		aM = R
		goto p
	}
	cz = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cz {
		aK = ag
		aL = d
		aM = R
		goto p
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cA
	if cA != 0 {
		j = 0
		k = ag
		l = d
		n = R
		goto a
	}
	cB = Q
	cC = d
	cD = R
	goto A
aA:
	aa = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bB {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bB + 1
aE:
	bC = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bC {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bC + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aa
	bD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bD {
		goto M
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bE
	if bE != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
M:
	E = aA
	N = aa
	bF = b + 64
	bG = 3
	goto aB
aC:
	F = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dI = *(*int32)(unsafe.Add(a, uint32(F)+92))
	aB = dI
aG:
	x = *(*int32)(unsafe.Add(a, uint32(aB)))
	if x == 0 {
		goto aH
	}
	dJ = m.G5
	if x != dJ {
		goto aI
	}
aH:
	bP = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	if bP != 0 {
		aB = bP
		goto aG
	}
	aC = 0
	ab = aC
	y = aC
	z = aC
aJ:
	bS = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[149])))
	aE = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[155])))
	dM = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, dL, aE, dM)
	a = m.M
	if O == 0 {
		goto aK
	}
	bT = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bT {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bT + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
	p = O
aM:
	bX = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+52))
	bZ = *(*int32)(unsafe.Add(a, uint32(bX)+56))
	if bZ == 0 {
		goto N
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	if b0 == 0 {
		goto N
	}
	dQ = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, p, d)
	a = m.M
	t = dQ
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = t
	if t != 0 {
		goto aN
	}
	aH = p
P:
	Fn10248(m, aH)
	a = m.M
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ad
	dU = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn10248(m, dU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ad
	dV = m.G36
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = Fn10426(m, F, dW)
	a = m.M
	if dX != 0 {
		goto aO
	}
	cx = ad
	cy = 96
aP:
	Fn10428(m, F, y, ab, z)
	a = m.M
	Q = cx
	R = cy
	goto aD
aI:
	bQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bQ {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bQ + 1
aQ:
	aD = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bR {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bR + 1
aR:
	dK = m.Env.PyException_GetTraceback(m, x)
	a = m.M
	ab = x
	y = aD
	z = dK
	goto aJ
aK:
	bU = m.Env.PyErr_Occurred(m)
	a = m.M
	if bU == 0 {
		goto Q
	}
	dN = m.G22
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = m.Env.PyErr_GivenExceptionMatches(m, bU, dO)
	a = m.M
	if dP != 0 {
		goto aS
	}
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bV
	aH = bV
	goto P
Q:
	aF = Fn10285(m, aE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aF
	bW = 0
	if aF == bW {
		aH = bW
		goto P
	}
	p = aF
	goto aM
aS:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Q
N:
	if bY == 0 {
		goto aT
	}
	dR = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	if dR != 0 {
		dS = Fn10286(m, p, d)
		a = m.M
		t = dS
		goto O
	}
aT:
	dT = Fn10287(m, p, d)
	a = m.M
	t = dT
	goto O
aN:
	b1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b1 {
		goto R
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b2
	if b2 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
R:
	b3 = *(*int32)(unsafe.Add(a, uint32(F)+92))
	ac = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = ab
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aG
	if ac == aG {
		goto r
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < b4 {
		goto r
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = b5
	if b5 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
r:
	if y == 0 {
		goto s
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b6 {
		goto s
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b7
	if b7 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
s:
	if z == 0 {
		A = t
		B = d
		goto h
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b8 {
		A = t
		B = d
		goto h
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b9
	if b9 != 0 {
		A = t
		B = d
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	A = t
	B = d
	goto h
aO:
	ca = m.G1
	Fn10282(m, ca+71559, 96, ca+2765)
	a = m.M
	Fn10427(m, F, b+104, b+108, b+100)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cb = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cb {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cb + 1
aU:
	dY = m.G18
	if v == dY {
		goto S
	}
	dZ = m.G17
	if v == dZ {
		goto S
	}
	d0 = m.G5
	if v != d0 {
		goto aV
	}
S:
	d1 = m.G18
	cd = base.B2i32(v == d1)
aW:
	if cd == 0 {
		goto aX
	}
	ce = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ce {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ce + 1
aY:
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cf
	d2 = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	cg = m.Env.PyObject_VectorcallMethod(m, d3, b+64, int32(-2147483647), cf)
	a = m.M
	ch = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ch {
		goto T
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ci
	if ci != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
T:
	if cg != 0 {
		goto aZ
	}
	G = 99
c:
	af = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	Fn10429(m, af, b+84, b+80, b+76)
	a = m.M
	Fn10427(m, af, b+96, b+92, b+88)
	a = m.M
	cv = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cv {
		goto U
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cw
	if cw != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
U:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ea = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn10428(m, af, d8, d9, ea)
	a = m.M
	eb = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ec = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ed = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn10310(m, af, eb, ec, ed)
	a = m.M
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	cx = f
	cy = G
	goto aP
aV:
	cc = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if 0 <= cc {
		cd = cc
		goto aW
	}
	G = 98
	goto c
aX:
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cr
	d4 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d5
	ae = 101
	d6 = m.G9
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	P = Fn10275(m, d7, b+68, -2147483647)
	a = m.M
	if P == cr {
		G = ae
		goto c
	}
	cs = 0
	Fn10320(m, P, cs, cs, f)
	a = m.M
	ct = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ct {
		G = ae
		goto c
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cu
	if cu != 0 {
		G = ae
		goto c
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	G = ae
	goto c
aZ:
	cj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cj {
		goto V
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ck
	if ck != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	aI = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cl = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < cl {
		goto W
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = cm
	if cm != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	cn = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < cn {
		goto X
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = co
	if co != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	cp = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cp {
		goto Y
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cq
	if cq != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	Fn10428(m, F, y, ab, z)
	a = m.M
	aN = cg
	aO = d
	goto ak
}
func Fn11757(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	d5 = *(*int64)(unsafe.Add(a, uint32(aY)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(aY)+uint32(_consts[158])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = W + 58982
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = W + 27635
	cV = m.G15
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = m.Env.PyErr_Format(m, cW, W+124861, b)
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
	Fn11546(m, cR+58952, 1035, cR+2541)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ak + 58982
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ak + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ak + 27635
	d2 = m.G15
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = m.Env.PyErr_Format(m, d3, ak+124861, b+32)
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
	a9 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[159])))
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
	Fn11546(m, cC+58952, G, cC+2541)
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
	cZ = Fn11665(m, l3, aZ, b+64, av, b+88, l2, V, cY+58982, av)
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
	cU = Fn11665(m, l3, aZ, b+64, ar, b+88, l2, V, cT+58982, ar)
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
	df = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[160])))
	aE = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[161])))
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
	bj = Fn11732(m, c, I)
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
	dk = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[160])))
	aH = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[162])))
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
	bt = Fn11732(m, c, o)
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
	aF = Fn11549(m, aE)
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
	br = Fn11549(m, aH)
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
	dp = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[160])))
	aI = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[163])))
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
	bB = Fn11732(m, c, p)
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
	b5 = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[164])))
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
	aU = Fn11533(m, S, cc, cd, ce)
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
	aN = Fn11533(m, q, Y, Z, bR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aN
	Fn11515(m, O)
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
	dD = Fn11700(m, L, dC)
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
	Fn11701(m, L, dQ, dR, dS)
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
	dw = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[160])))
	aJ = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[162])))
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
	bz = Fn11549(m, aI)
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
	Fn11702(m, L, b+112, b+108, b+104)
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
	aK = Fn11549(m, aJ)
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
	Fn11701(m, L, dT, dU, dV)
	a = m.M
	u = aN
	goto j
aN:
	aO = m.G1
	Fn11546(m, aO+58952, 1049, aO+2541)
	a = m.M
	Fn11693(m, L, b+124, b+116, b+120)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[165])))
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
	dI = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[166])))
	dJ = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	dK = m.G27
	if dJ == dK {
		C = ab
		goto U
	}
	bW = Fn11712(m, ab, dI)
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
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[167])))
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
	Q = Fn11533(m, dO, b+68, -2147483647, aP)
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
	Fn11581(m, Q, R, R, dP)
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
