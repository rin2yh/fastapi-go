//go:build !arm64 && !amd64

package p91

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p90"
	"unsafe"
)

func Fn714(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, cI, b, Y, D, Z, aI, aa, aJ, ab, aK, ac, aL, ad, aM, cJ int32
	var cK, ae, aN, af, ag, ah, aO, aP, aQ, ai, aj, cL, aR, aS, cM, cN int32
	var ak, aT, al, aU, cO, aV, cP, cQ, aW, cR, aX, cS, aY, E, aZ, cT int32
	var a0, cU, a1, F, a2, cV, a3, cW, a4, G, a5, am, an, a6, cX, a7 int32
	var a8, ao, p, q, cY, cZ, c0, c1, a9, ap, H, ba, bb, I, bc, bd int32
	var be, J, bf, aq, ar, as, at, bg, au, bh, c2, bi, c3, bj, av, c4 int32
	var bk, c5, bl, aw, c6, bm, c7, bn, r, s, t, bo, bp, c8, ax, c9 int32
	var x, bq, y, da, br, bs, db, dc, dd, bt, de, df, dg, bu, d, dh int32
	var di, dj, dk, dl, bv, ay, az, bw, bx, dm, by, dn, aA, do, z, bz int32
	var bA, dp, dq, dr, bB, ds, aB, dt, A, bC, bD, du, dv, dw, bE, bF int32
	var bG, f, dx, dy, aC, aD, bH, bI, bJ, bK, j, u, bL, bM, dz, k int32
	var bN, bO, bP, bQ, bR, bS, bT, bU, g, dA, bV, dB, bW, dC, dD, h int32
	var bX, bY, dE, dF, aE, aF, bZ, b0, b1, b2, i, b3, b4, e, dG, l int32
	var b5, b6, b7, b8, b9, ca, cb, cc, K, cd, ce, aG, L, aH, cf, cg int32
	var n, o, ch, ci, cj, ck, c, cl, v, N, cm, cn, O, co, cp, P int32
	var cq, cr, Q, cs, ct, R, cu, cv, B, S, dH, dI, dJ, T, cw, cx int32
	var U, cy, cz, V, cA, cB, W, cC, cD, X, cE, cF, cG, C int32
	var cH, dK, dL, dM int64
	_, _, _ = da, dd, dJ
	w = 0
	cI = m.G0
	b = cI - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = w
	cH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cH
	Y = m.G1
	dK = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dM
	if l3 == w {
		goto u
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto d
	}
	if D == 0 {
		goto u
	}
	switch l2 {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	case 3:
		goto y
	case 4:
		goto z
	case 5:
		goto S
	default:
	}
T:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 42603
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 27185
	da = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto U
	}
	br = y + 6388
V:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = br
	if l2 < 2 {
		goto W
	}
	bs = 5
X:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bs
	db = m.G10
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = m.Env.PyErr_Format(m, dc, y+122245, b)
	a = m.M
e:
	U = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if U == 0 {
		goto h
	}
	cy = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cy {
		goto h
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cz
	if cz != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
h:
	V = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if V == 0 {
		goto i
	}
	cA = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cA {
		goto i
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cB
	if cB != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
i:
	W = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if W == 0 {
		goto j
	}
	cC = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cC {
		goto j
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cD
	if cD != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
j:
	X = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if X == 0 {
		goto k
	}
	cE = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cE {
		goto k
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cF
	if cF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
k:
	cG = m.G1
	Fn646(m, cG+42400, 433, cG+3939)
	a = m.M
	C = 0
f:
	m.G0 = b + 128
	return C
d:
	T = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if T == 0 {
		goto e
	}
	cw = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cw {
		goto e
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cx
	if cx != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = S + 42603
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = S + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = S + 27185
	dH = m.G10
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = m.Env.PyErr_Format(m, dI, S+122245, b+32)
	a = m.M
	goto d
Y:
	B = q + 2
	goto b
Z:
	B = q + 3
	goto b
l:
	N = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if N == 0 {
		goto m
	}
	cm = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cm {
		goto m
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cn
	if cn != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
m:
	O = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if O == 0 {
		goto n
	}
	co = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < co {
		goto n
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cp
	if cp != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
n:
	P = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if P == 0 {
		goto o
	}
	cq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cq {
		goto o
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cr
	if cr != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
o:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if Q == 0 {
		goto p
	}
	cs = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cs {
		goto p
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ct
	if ct != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
p:
	R = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if R == 0 {
		C = v
		goto f
	}
	cu = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cu {
		C = v
		goto f
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cv
	if cv != 0 {
		C = v
		goto f
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	C = v
	goto f
a:
	cl = m.G1
	Fn646(m, cl+42400, c, cl+3939)
	a = m.M
	v = 0
	goto l
q:
	dh = m.G22
	if d == dh {
		goto A
	}
	di = m.G21
	if d == di {
		goto A
	}
	dj = m.G5
	if d != dj {
		goto aa
	}
A:
	dk = m.G22
	dl = *(*int32)(unsafe.Add(a, uint32(d)))
	az = dl
	bw = base.B2i32(d == dk)
ab:
	if 1073741823 < az {
		goto B
	}
	bx = az + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bx
	if bx != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	dm = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[3])))
	if bw == 0 {
		goto ac
	}
	dn = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[4])))
	do = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, by, aA, do)
	a = m.M
	if z == 0 {
		goto ad
	}
	bz = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bz {
		g = z
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bz + 1
	g = z
C:
	dA = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[5])))
	dB = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(dB)+72))
	if bW == 0 {
		goto ae
	}
	dC = m.T0[bW].(func(*base.Module, int32, int32) int32)(m, g, bV)
	a = m.M
	h = dC
af:
	if h != 0 {
		goto ag
	}
	aG = 0
	L = g
	aH = 442
ah:
	cf = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cf {
		goto D
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cg
	if cg != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
D:
	if aG == 0 {
		c = aH
		goto a
	}
	n = aG
	o = aH
g:
	ch = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ch {
		c = o
		goto a
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ci
	if ci != 0 {
		c = o
		goto a
	}
	cj = n
	ck = o
ai:
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
	c = ck
	goto a
aj:
	bt = m.Env.PyErr_Occurred(m)
	a = m.M
	if bt == 0 {
		goto E
	}
	de = m.G13
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = m.Env.PyErr_GivenExceptionMatches(m, bt, df)
	a = m.M
	if dg != 0 {
		goto ak
	}
	c = 441
	goto a
c:
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c8 = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[3])))
	ax = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[4])))
	c9 = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, c8, ax, c9)
	a = m.M
	if x == 0 {
		goto aj
	}
	bq = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bq {
		d = x
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bq + 1
	d = x
	goto q
u:
	ap = 0
	switch l2 + -2 {
	case 0:
		aq = w
		ar = ap
		as = ap
		goto F
	case 1:
		bd = ap
		be = w
		goto G
	case 2:
		bb = w
		goto H
	case 3:
		goto al
	default:
		goto T
	}
v:
	cJ = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(cJ)+87)))
	if cK&4 == 0 {
		goto am
	}
	ae = l2 << 2
	aN = l1 + ae
	af = b + 64 + ae
	ag = 0
an:
	ah = ag << 2
	aO = *(*int32)(unsafe.Add(a, uint32(l3+16+ah)))
	aP = *(*int32)(unsafe.Add(a, uint32(af)))
	if aP == 0 {
		goto ao
	}
	aQ = aP
	ai = af + 4
	aj = b + 96 + ae
ap:
	cL = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if cL == aO {
		goto aq
	}
	aR = 4
	aS = *(*int32)(unsafe.Add(a, uint32(ai)))
	if aS != 0 {
		aQ = aS
		ai = ai + aR
		aj = aj + aR
		goto ap
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	cM = m.G1
	cN = Fn693(m, aO, b+64, af, b+124, cM+42603)
	a = m.M
	switch cN + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto ar
	}
I:
	aV = ag + 1
	if aV != D {
		ag = aV
		goto an
	}
as:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aW != 0 {
		E = aW
		goto at
	}
	cR = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < aX {
		goto au
	}
	cS = m.G5
	*(*int32)(unsafe.Add(a, uint32(cS))) = aX + 1
au:
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aY
	E = aY
at:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aZ != 0 {
		F = aZ
		goto av
	}
	cT = m.G5
	a0 = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < a0 {
		goto aw
	}
	cU = m.G5
	*(*int32)(unsafe.Add(a, uint32(cU))) = a0 + 1
aw:
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a1
	F = a1
av:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if a2 != 0 {
		G = a2
		goto ax
	}
	cV = m.G5
	a3 = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < a3 {
		goto ay
	}
	cW = m.G5
	*(*int32)(unsafe.Add(a, uint32(cW))) = a3 + 1
ay:
	a4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a4
	G = a4
ax:
	if 1 < l2 {
		r = G
		s = E
		t = F
		goto c
	}
	a5 = (2 - l2) & 3
	if a5 == 0 {
		ao = l2
		goto az
	}
	am = b + 96 + l2<<2
	an = l2
	a6 = a5
aA:
	cX = *(*int32)(unsafe.Add(a, uint32(am)))
	if cX == 0 {
		B = an
		goto b
	}
	a7 = an + 1
	a8 = a6 + -1
	if a8 != 0 {
		am = am + 4
		an = a7
		a6 = a8
		goto aA
	}
	ao = a7
az:
	if uint32(l2+1) < 3 {
		r = G
		s = E
		t = F
		goto c
	}
	p = b + 96 + ao<<2
	q = ao
aB:
	cY = *(*int32)(unsafe.Add(a, uint32(p)))
	if cY == 0 {
		B = q
		goto b
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if cZ != 0 {
		goto aC
	}
	B = q + 1
	goto b
w:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	aM = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aM {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aM + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ad
	goto v
x:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aL {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aL + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ac
	goto w
y:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aK {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aK + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ab
	goto x
z:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aJ {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aJ + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aa
	goto y
S:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aI {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aI + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Z
	goto z
am:
	cP = m.G1
	cQ = Fn694(m, l3, b+64, b+96, l2, D, cP+42603, 1)
	a = m.M
	if cQ < 0 {
		goto d
	}
	goto as
ar:
	al = *(*int32)(unsafe.Add(a, uint32(aN+ah)))
	aU = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aU {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aU + 1
aI:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b+96+cO<<2))) = al
	goto I
aq:
	ak = *(*int32)(unsafe.Add(a, uint32(aN+ah)))
	aT = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aT {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aT + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(aj))) = ak
	goto I
aC:
	c0 = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if c0 == 0 {
		goto Y
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if c1 == 0 {
		goto Z
	}
	a9 = q + 4
	if a9 != 2 {
		p = p + 16
		q = a9
		goto aB
	}
	r = G
	s = E
	t = F
	goto c
F:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bg {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bg + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = at
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	bh = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bh {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bh + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = au
	if ar != 0 {
		av = ar
		goto aM
	}
	c2 = m.G5
	bi = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < bi {
		goto aN
	}
	c3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c3))) = bi + 1
aN:
	bj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bj
	av = bj
aM:
	if as != 0 {
		aw = as
		goto aO
	}
	c4 = m.G5
	bk = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < bk {
		goto aP
	}
	c5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c5))) = bk + 1
aP:
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bl
	aw = bl
aO:
	if aq != 0 {
		r = aq
		s = av
		t = aw
		goto c
	}
	c6 = m.G5
	bm = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < bm {
		goto aQ
	}
	c7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c7))) = bm + 1
aQ:
	bn = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bn
	r = bn
	s = av
	t = aw
	goto c
G:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bf {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bf + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = J
	aq = be
	ar = J
	as = bd
	goto F
H:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bc {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bc + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
	bd = I
	be = bb
	goto G
al:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ba = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ba {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ba + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = H
	bb = H
	goto H
U:
	br = y + 6849
	goto V
W:
	bs = 2
	goto X
E:
	bu = Fn648(m, ax)
	a = m.M
	if bu != 0 {
		d = bu
		goto q
	}
	c = 441
	goto a
ak:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
r:
	dx = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dy = m.G27
	if dx == dy {
		goto aU
	}
	j = 0
	u = f
	bL = b + 64 | 4
	bM = -2147483647
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	dz = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[6])))
	if k == 0 {
		goto aW
	}
	bN = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bN {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bN + 1
aX:
	bO = m.Env.PyObject_Vectorcall(m, u, bL, bM, k)
	a = m.M
	if j == 0 {
		goto s
	}
	bP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bP {
		goto s
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bQ
	if bQ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	bR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bR {
		goto J
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bS
	if bS != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
J:
	bT = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bT {
		goto K
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bU
	if bU != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
K:
	if bO != 0 {
		v = bO
		goto l
	}
	c = 448
	goto a
aY:
	if ay <= 1073741823 {
		goto aZ
	}
	c = 441
	goto a
aa:
	bv = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if bv < 0 {
		goto aY
	}
	az = ay
	bw = bv
	goto ab
ac:
	ds = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[7])))
	dt = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, by, aB, dt)
	a = m.M
	if A == 0 {
		goto a0
	}
	bC = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bC {
		f = A
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bC + 1
	f = A
	goto r
ad:
	bA = m.Env.PyErr_Occurred(m)
	a = m.M
	if bA == 0 {
		goto L
	}
	dp = m.G13
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = m.Env.PyErr_GivenExceptionMatches(m, bA, dq)
	a = m.M
	if dr != 0 {
		goto a1
	}
	c = 442
	goto a
L:
	bB = Fn648(m, aA)
	a = m.M
	if bB != 0 {
		g = bB
		goto C
	}
	c = 442
	goto a
a1:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto L
a0:
	bD = m.Env.PyErr_Occurred(m)
	a = m.M
	if bD == 0 {
		goto M
	}
	du = m.G13
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = m.Env.PyErr_GivenExceptionMatches(m, bD, dv)
	a = m.M
	if dw != 0 {
		goto a2
	}
	c = 448
	goto a
M:
	bE = Fn648(m, aB)
	a = m.M
	if bE != 0 {
		f = bE
		goto r
	}
	c = 448
	goto a
a2:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto M
aZ:
	bF = ay + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bF
	bG = 441
	if bF == 0 {
		cj = d
		ck = bG
		goto ai
	}
	c = bG
	goto a
aU:
	aC = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bH {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bH + 1
a3:
	bI = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bI {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bI + 1
a4:
	bJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bJ {
		goto N
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bK
	if bK != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
N:
	j = aD
	u = aC
	bL = b + 64
	bM = 2
	goto aV
aW:
	aG = j
	L = u
	aH = 448
	goto ah
ae:
	dD = m.Env.PyObject_GetAttr(m, g, bV)
	a = m.M
	h = dD
	goto af
ag:
	bX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bX {
		goto O
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bY
	if bY != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
O:
	dE = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dF = m.G27
	if dE == dF {
		goto a5
	}
	i = h
	b3 = b + 64 | 4
	b4 = -2147483647
	e = 0
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	dG = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[6])))
	if l == 0 {
		goto a7
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b5 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = b5 + 1
a8:
	b6 = m.Env.PyObject_Vectorcall(m, i, b3, b4, l)
	a = m.M
	if e == 0 {
		goto t
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b7 {
		goto t
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b8
	if b8 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	b9 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b9 {
		goto P
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ca
	if ca != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
P:
	cb = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cb {
		goto Q
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cc
	if cc != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Q:
	if b6 != 0 {
		v = b6
		goto l
	}
	c = 442
	goto a
a5:
	aE = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bZ {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bZ + 1
a9:
	b0 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < b0 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = b0 + 1
ba:
	b1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b1 {
		goto R
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b2
	if b2 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
R:
	i = aE
	b3 = b + 64
	b4 = 2
	e = aF
	goto a6
a7:
	K = 442
	if e == 0 {
		n = i
		o = K
		goto g
	}
	cd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cd {
		n = i
		o = K
		goto g
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ce
	if ce != 0 {
		n = i
		o = K
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	n = i
	o = K
	goto g
}
func Fn1866(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, bT, b, bU, ae, af, at, bV, bW, z, Q, bX, bY, bZ, R, au int32
	var d, b0, av, ag, b1, aw, b2, S, b3, b4, b5, ax, ay, b6, g, v int32
	var ah, b7, az, aA, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, T int32
	var D, cj, ai, U, aB, c, aC, ck, aj, cl, K, aD, aE, cm, cn, co int32
	var aF, w, cp, aG, cq, aH, cr, cs, A, L, aI, i, ak, aJ, aK, aL int32
	var aM, al, ct, aN, aO, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE int32
	var V, cF, am, W, aP, e, aQ, cG, an, cH, N, aR, aS, cI, cJ, cK int32
	var aT, x, cL, aU, cM, aV, cN, cO, B, aW, j, aX, aY, aZ, a0, a1 int32
	var ao, cP, a2, a3, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, X int32
	var c1, Y, ap, a4, f, c2, a5, c3, a6, c4, c5, C, E, c6, c7, k int32
	var a7, a8, a9, c8, ba, c9, bb, da, db, y, bc, bd, dc, Z, dd, de int32
	var df, be, t, bf, bg, dg, bh, dh, bi, di, dj, h, aq, dk, bj, bk int32
	var dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, aa, dw, ab, ar, bl int32
	var u, F, dx, dy, dz, dA, dB, dC, bm, dD, dE, dF, dG, dH, dI, bn int32
	var G, H, I, J, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz int32
	var bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, ac, bK, bL, bM, bN, bO int32
	var l, n, o, p, q, r, s, bP, O, ad, bQ, bR, bS, P int32
	var dJ int64
	_, _ = bZ, b5
	as = 0
	bT = m.G0
	b = bT - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = as
	bU = m.G1
	dJ = *(*int64)(unsafe.Add(a, uint32(bU)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dJ
	if l3 == as {
		goto i
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ae < 0 {
		goto b
	}
	if ae == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto O
	default:
	}
P:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = S + 97689
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = S + 122704
	b3 = m.G10
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, S+122245, b)
	a = m.M
b:
	bS = m.G1
	Fn1707(m, bS+96508, 519, bS+3009)
	a = m.M
	P = 0
c:
	m.G0 = b + 112
	return P
k:
	v = 0
	if g == v {
		l = v
		n = v
		o = v
		p = v
		q = v
		r = v
		s = v
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b7 = m.G26
	if ah != b7 {
		goto Q
	}
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if az <= 1073741823 {
		goto R
	}
	c = g
d:
	aC = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[11])))
	aj = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[12])))
	cl = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, ck, aj, cl)
	a = m.M
	if K == 0 {
		goto S
	}
	aD = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aD {
		w = K
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aD + 1
	w = K
l:
	cp = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[13])))
	cq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(cq)+72))
	if aH == 0 {
		goto T
	}
	cr = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, d, aG)
	a = m.M
	A = cr
U:
	if A != 0 {
		goto V
	}
	L = 0
	l = w
	n = L
	o = L
	p = L
	q = L
	r = L
	s = c
a:
	Fn1684(m, l)
	a = m.M
	Fn1684(m, s)
	a = m.M
	Fn1684(m, p)
	a = m.M
	Fn1684(m, n)
	a = m.M
	Fn1684(m, o)
	a = m.M
	Fn1684(m, q)
	a = m.M
	Fn1684(m, r)
	a = m.M
	bP = m.G1
	Fn1707(m, bP+96508, 520, bP+3009)
	a = m.M
	O = v
W:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ad == 0 {
		P = O
		goto c
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bQ {
		P = O
		goto c
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bR
	if bR != 0 {
		P = O
		goto c
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	P = O
	goto c
X:
	b6 = m.Env.PyObject_GetAttr(m, ag, av)
	a = m.M
	g = b6
	goto k
Y:
	if z == 0 {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ax {
		goto b
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ay
	if ay != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto b
e:
	b0 = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[9])))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(b1)+72))
	if aw == 0 {
		goto X
	}
	b2 = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, ag, av)
	a = m.M
	g = b2
	goto k
i:
	if l2 != 1 {
		goto P
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < au {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = au + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	d = R
	goto e
j:
	bV = m.G1
	bW = Fn1792(m, l3, l1+l2<<2, b+64, b+60, l2, ae, bV+97689)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bW < 0 {
		goto Y
	}
	if l2 != 0 {
		d = z
		goto e
	}
	if z != 0 {
		d = z
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 97689
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 122704
	bX = m.G10
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, Q+122245, b+32)
	a = m.M
	goto b
O:
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < at {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = at + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = af
	goto j
m:
	if 1073741823 < ai {
		c = U
		goto d
	}
	aB = ai + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aB
	if aB != 0 {
		c = U
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	c = U
	goto d
Q:
	b8 = m.G24
	if ah != b8 {
		goto ab
	}
	b9 = m.G24
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+44))
	cb = m.T0[ca].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	T = cb
n:
	if T != 0 {
		goto ac
	}
	D = 0
	l = g
	n = D
	o = D
	p = D
	q = D
	r = D
	s = D
	goto a
R:
	aA = az + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	ai = aA
	U = g
	goto m
ab:
	cc = m.G25
	if ah == cc {
		cd = m.G25
		ce = *(*int32)(unsafe.Add(a, uint32(cd)+44))
		cf = m.T0[ce].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		T = cf
		goto n
	}
	cg = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[10])))
	ci = m.Env.PyObject_Format(m, g, ch)
	a = m.M
	T = ci
	goto n
ac:
	cj = *(*int32)(unsafe.Add(a, uint32(g)))
	ai = cj
	U = T
	goto m
o:
	l = 0
	n = bK
	o = bL
	p = bM
	q = bN
	r = bO
	s = c
	goto a
p:
	ac = 0
	bK = bJ
	bL = ac
	bM = ac
	bN = ac
	bO = ac
	goto o
q:
	bJ = 0
	goto p
S:
	aE = m.Env.PyErr_Occurred(m)
	a = m.M
	if aE == 0 {
		goto ad
	}
	cm = m.G13
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_GivenExceptionMatches(m, aE, cn)
	a = m.M
	if co == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ad:
	aF = Fn1710(m, aj)
	a = m.M
	if aF == 0 {
		goto q
	}
	w = aF
	goto l
T:
	cs = m.Env.PyObject_GetAttr(m, d, aG)
	a = m.M
	A = cs
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aI
	i = Fn1696(m, w, b+68, -2147483647)
	a = m.M
	if i == 0 {
		ak = 0
		l = w
		n = ak
		o = aI
		p = A
		q = ak
		r = ak
		s = c
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aJ {
		goto r
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aK
	if aK != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
r:
	aL = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aL {
		goto s
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aM
	if aM != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
s:
	al = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ct = m.G26
	if al != ct {
		goto ae
	}
	aN = *(*int32)(unsafe.Add(a, uint32(i)))
	if aN <= 1073741823 {
		goto af
	}
	e = i
f:
	aQ = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[11])))
	an = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[14])))
	cH = *(*int32)(unsafe.Add(a, uint32(an)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, cG, an, cH)
	a = m.M
	if N == 0 {
		goto ag
	}
	aR = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aR {
		x = N
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aR + 1
	x = N
t:
	cL = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[15])))
	cM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(cM)+72))
	if aV == 0 {
		goto ah
	}
	cN = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, d, aU)
	a = m.M
	B = cN
ai:
	if B == 0 {
		bF = x
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = B
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aW
	j = Fn1696(m, x, b+68, -2147483647)
	a = m.M
	if j != 0 {
		goto aj
	}
	aX = 0
	l = B
	n = x
	o = aX
	p = e
	q = aW
	r = aX
	s = c
	goto a
v:
	if 1073741823 < am {
		e = W
		goto f
	}
	aP = am + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aP
	if aP != 0 {
		e = W
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	e = W
	goto f
ae:
	cu = m.G24
	if al != cu {
		goto ak
	}
	cv = m.G24
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+44))
	cx = m.T0[cw].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	V = cx
w:
	if V == 0 {
		bJ = i
		goto p
	}
	cF = *(*int32)(unsafe.Add(a, uint32(i)))
	am = cF
	W = V
	goto v
af:
	aO = aN + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = aO
	am = aO
	W = i
	goto v
ak:
	cy = m.G25
	if al == cy {
		cz = m.G25
		cA = *(*int32)(unsafe.Add(a, uint32(cz)+44))
		cB = m.T0[cA].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		V = cB
		goto w
	}
	cC = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[10])))
	cE = m.Env.PyObject_Format(m, i, cD)
	a = m.M
	V = cE
	goto w
x:
	bI = 0
	bK = bG
	bL = bH
	bM = e
	bN = bI
	bO = bI
	goto o
u:
	bG = bF
	bH = 0
	goto x
y:
	bF = 0
	goto u
ag:
	aS = m.Env.PyErr_Occurred(m)
	a = m.M
	if aS == 0 {
		goto al
	}
	cI = m.G13
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_GivenExceptionMatches(m, aS, cJ)
	a = m.M
	if cK == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
al:
	aT = Fn1710(m, an)
	a = m.M
	if aT == 0 {
		goto y
	}
	x = aT
	goto t
ah:
	cO = m.Env.PyObject_GetAttr(m, d, aU)
	a = m.M
	B = cO
	goto ai
aj:
	aY = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aY {
		goto z
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aZ
	if aZ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
z:
	a0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a0 {
		goto A
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a1
	if a1 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
A:
	ao = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cP = m.G26
	if ao != cP {
		goto am
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a2 <= 1073741823 {
		goto an
	}
	f = j
g:
	c2 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[16])))
	c3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(c3)+72))
	if a6 == 0 {
		goto ao
	}
	c4 = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, d, a5)
	a = m.M
	C = c4
ap:
	E = 0
	if C != 0 {
		goto aq
	}
	bc = 0
ar:
	bd = 0
	l = f
	n = bc
	o = bd
	p = e
	q = bd
	r = E
	s = c
	goto a
B:
	if 1073741823 < ap {
		f = Y
		goto g
	}
	a4 = ap + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a4
	if a4 != 0 {
		f = Y
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	f = Y
	goto g
am:
	cQ = m.G24
	if ao != cQ {
		goto as
	}
	cR = m.G24
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+44))
	cT = m.T0[cS].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	X = cT
C:
	if X != 0 {
		goto at
	}
	bG = 0
	bH = j
	goto x
an:
	a3 = a2 + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = a3
	Y = j
	ap = a3
	goto B
as:
	cU = m.G25
	if ao == cU {
		cV = m.G25
		cW = *(*int32)(unsafe.Add(a, uint32(cV)+44))
		cX = m.T0[cW].(func(*base.Module, int32) int32)(m, j)
		a = m.M
		X = cX
		goto C
	}
	cY = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[10])))
	c0 = m.Env.PyObject_Format(m, j, cZ)
	a = m.M
	X = c0
	goto C
at:
	c1 = *(*int32)(unsafe.Add(a, uint32(j)))
	Y = X
	ap = c1
	goto B
ao:
	c5 = m.Env.PyObject_GetAttr(m, d, a5)
	a = m.M
	C = c5
	goto ap
au:
	dc = m.G1
	Z = m.Env.PyObject_Repr(m, y)
	a = m.M
	if Z != 0 {
		goto av
	}
	l = f
	n = k
	o = y
	p = e
	q = 0
	r = E
	s = c
	goto a
aq:
	c6 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[17])))
	k = m.Env.PyObject_Format(m, C, c7)
	a = m.M
	if k == 0 {
		a7 = 0
		l = f
		n = a7
		o = C
		p = e
		q = a7
		r = E
		s = c
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a8 {
		goto D
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a9
	if a9 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
D:
	c8 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[18])))
	c9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(c9)+72))
	if bb == 0 {
		goto aw
	}
	da = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, d, ba)
	a = m.M
	y = da
ax:
	if y != 0 {
		goto au
	}
	bc = k
	goto ar
aw:
	db = m.Env.PyObject_GetAttr(m, d, ba)
	a = m.M
	y = db
	goto ax
av:
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[10])))
	de = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	df = m.G26
	if de == df {
		t = Z
		goto E
	}
	be = Fn1867(m, Z, dd)
	a = m.M
	if be != 0 {
		t = be
		goto E
	}
	l = f
	n = k
	o = y
	p = e
	q = 0
	r = E
	s = c
	goto a
E:
	bf = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bf {
		goto F
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bg
	if bg != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
F:
	dg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[19])))
	dh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(dh)+72))
	if bi == 0 {
		goto ay
	}
	di = m.T0[bi].(func(*base.Module, int32, int32) int32)(m, d, bh)
	a = m.M
	h = di
az:
	if h != 0 {
		goto aA
	}
	l = f
	n = k
	o = 0
	p = e
	q = t
	r = E
	s = c
	goto a
ay:
	dj = m.Env.PyObject_GetAttr(m, d, bh)
	a = m.M
	h = dj
	goto az
aA:
	aq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dk = m.G26
	if aq != dk {
		goto aB
	}
	bj = *(*int32)(unsafe.Add(a, uint32(h)))
	if bj <= 1073741823 {
		goto aC
	}
	u = h
h:
	F = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dC
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bm = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	dD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dE = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dF = *(*int32)(unsafe.Add(a, uint32(f)+8))
	dG = *(*int32)(unsafe.Add(a, uint32(k)+8))
	dH = *(*int32)(unsafe.Add(a, uint32(t)+8))
	dI = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(e)+16))
	G = 25
	H = 31
	I = 2
	J = 7
	bo = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(t)+16))
	br = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bs = Fn1697(m, b+64, 12, dD+dE+dF+dG+dH+dI+67, bn<<(uint(G)%32)>>(uint(H)%32)+int32(uint32(bn)>>(uint(I)%32))&J|(bm<<(uint(G)%32)>>(uint(H)%32)+int32(uint32(bm)>>(uint(I)%32))&J)|(bo<<(uint(G)%32)>>(uint(H)%32)+int32(uint32(bo)>>(uint(I)%32))&J)|(bp<<(uint(G)%32)>>(uint(H)%32)+int32(uint32(bp)>>(uint(I)%32))&J)|(bq<<(uint(G)%32)>>(uint(H)%32)+int32(uint32(bq)>>(uint(I)%32))&J)|(br<<(uint(G)%32)>>(uint(H)%32)+int32(uint32(br)>>(uint(I)%32))&J))
	a = m.M
	if bs != 0 {
		goto aD
	}
	l = f
	n = k
	o = 0
	p = e
	q = t
	r = u
	s = c
	goto a
G:
	if 1073741823 < ar {
		u = ab
		goto h
	}
	bl = ar + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bl
	if bl != 0 {
		u = ab
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	u = ab
	goto h
aB:
	dl = m.G24
	if aq != dl {
		goto aE
	}
	dm = m.G24
	dn = *(*int32)(unsafe.Add(a, uint32(dm)+44))
	do = m.T0[dn].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	aa = do
H:
	if aa == 0 {
		l = f
		n = k
		o = h
		p = e
		q = t
		r = E
		s = c
		goto a
	}
	dw = *(*int32)(unsafe.Add(a, uint32(h)))
	ab = aa
	ar = dw
	goto G
aC:
	bk = bj + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = bk
	ab = h
	ar = bk
	goto G
aE:
	dp = m.G25
	if aq == dp {
		dq = m.G25
		dr = *(*int32)(unsafe.Add(a, uint32(dq)+44))
		ds = m.T0[dr].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		aa = ds
		goto H
	}
	dt = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[10])))
	dv = m.Env.PyObject_Format(m, h, du)
	a = m.M
	aa = dv
	goto H
aD:
	bt = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bt {
		goto I
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bu
	if bu != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, c)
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
	bx = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bx {
		goto K
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = by
	if by != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
K:
	bz = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bz {
		goto L
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bA
	if bA != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
L:
	bB = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bB {
		goto M
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bC
	if bC != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
M:
	bD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bD {
		goto N
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bE
	if bE != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
N:
	O = bs
	goto W
}
func Fn3625(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ax, cu, b, cv, am, an, ay, cw, cx, w, X, cy, cz, cA, Y, az int32
	var q, ao, cB, aA, cC, aB, cD, Z, cE, cF, cG, aC, aD, cH, x, ap int32
	var i, aE, aF, aG, k, cI, aH, aI, y, cJ, aJ, aK, cK, cL, aL, d int32
	var cM, aM, aN, z, aO, aP, aQ, aa, cN, aR, A, cO, ab, aq, aS, aT int32
	var aU, aV, P, G, aW, aX, aY, c, aZ, a0, a1, a2, a3, a4, a5, ac int32
	var cP, ar, B, cQ, a6, as, a7, at, a8, cR, C, e, f, cS, a9, cT int32
	var ba, cU, cV, g, cW, cX, cY, cZ, bb, c0, c1, au, av, bc, bd, Q int32
	var R, be, bf, bg, bh, bi, c2, c3, j, bj, bk, c4, bl, c5, bm, c6 int32
	var c7, r, ad, c8, ae, bn, bo, bp, bq, br, bs, bt, bu, bv, c9, bw int32
	var da, bx, db, by, D, E, bz, bA, S, bB, l, H, I, J, dc, bC int32
	var dd, de, df, bD, dg, dh, di, dj, h, bE, bF, bG, bH, dk, dl, dm int32
	var dn, do, aw, bI, bJ, dp, af, F, bK, ag, bL, bM, bN, bO, ah, bP int32
	var bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, ai, b0, b1, b2, b3, b4 int32
	var b5, b6, dq, dr, b7, ds, dt, du, dv, K, b8, b9, ca, cb, cc, n int32
	var o, p, aj, cd, ce, s, t, u, v, ak, cf, cg, ch, ci, T, U int32
	var V, cj, ck, cl, cm, L, N, O, cn, co, cp, cq, al, cr, cs, ct int32
	var W int32
	var dw int64
	_, _ = cA, cG
	ax = 0
	cu = m.G0
	b = cu - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ax
	cv = m.G1
	dw = *(*int64)(unsafe.Add(a, uint32(cv)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dw
	if l3 == ax {
		goto B
	}
	am = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if am < 0 {
		goto a
	}
	if am == 0 {
		goto B
	}
	switch l2 {
	case 0:
		goto C
	case 1:
		goto ab
	default:
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Z + 43040
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z + 122704
	cE = m.G10
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = m.Env.PyErr_Format(m, cF, Z+122245, b)
	a = m.M
a:
	ct = m.G1
	Fn3370(m, ct+43022, 1545, ct+3301)
	a = m.M
	W = 0
f:
	m.G0 = b + 80
	return W
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	if x != 0 {
		goto ad
	}
	ap = 0
	s = ap
	t = ap
	u = ap
	v = 1546
g:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ak == 0 {
		goto j
	}
	cf = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cf {
		goto j
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cg
	if cg != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
j:
	if t == 0 {
		T = s
		U = u
		V = v
		goto h
	}
	ch = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ch {
		T = s
		U = u
		V = v
		goto h
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ci
	if ci != 0 {
		T = s
		U = u
		V = v
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	T = s
	U = u
	V = v
h:
	cj = m.G1
	Fn3370(m, cj+43022, V, cj+3301)
	a = m.M
	L = T
	N = 0
	O = U
E:
	if O == 0 {
		goto k
	}
	cn = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cn {
		goto k
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = co
	if co != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
k:
	if L == 0 {
		goto l
	}
	cp = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cp {
		goto l
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cq
	if cq != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
l:
	al = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if al == 0 {
		W = N
		goto f
	}
	cr = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cr {
		W = N
		goto f
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cs
	if cs != 0 {
		W = N
		goto f
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	W = N
	goto f
ae:
	cH = m.Env.PyObject_GetAttr(m, q, aA)
	a = m.M
	x = cH
	goto D
af:
	if w == 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aC {
		goto a
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aD
	if aD != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto a
m:
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ao
	cB = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[27])))
	cC = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(cC)+72))
	if aB == ao {
		goto ae
	}
	cD = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, q, aA)
	a = m.M
	x = cD
	goto D
B:
	if l2 != 1 {
		goto ac
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < az {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = az + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Y
	q = Y
	goto m
C:
	cw = m.G1
	cx = Fn3462(m, l3, l1+l2<<2, b+56, b+52, l2, am, cw+43040)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cx < 0 {
		goto af
	}
	if l2 != 0 {
		q = w
		goto m
	}
	if w != 0 {
		q = w
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = X + 43040
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = X + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = X + 122704
	cy = m.G10
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = m.Env.PyErr_Format(m, cz, X+122245, b+32)
	a = m.M
	goto a
ab:
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ay {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = ay + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = an
	goto C
b:
	ck = m.G5
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < cl {
		L = c
		N = ck
		O = i
		goto E
	}
	cm = m.G5
	*(*int32)(unsafe.Add(a, uint32(cm))) = cl + 1
	L = c
	N = cm
	O = i
	goto E
ad:
	i = Fn3380(m, x, -1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	if i != 0 {
		goto ai
	}
	Q = 0
	R = 1546
i:
	n = 0
	o = Q
	p = R
c:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aj == 0 {
		s = n
		t = o
		u = i
		v = p
		goto g
	}
	cd = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cd {
		s = n
		t = o
		u = i
		v = p
		goto g
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ce
	if ce != 0 {
		s = n
		t = o
		u = i
		v = p
		goto g
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	s = n
	t = o
	u = i
	v = p
	goto g
F:
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
	goto b
n:
	b8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b8 {
		goto G
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b9
	if b9 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
G:
	if K != 0 {
		goto aj
	}
	n = c
	o = 0
	p = 1547
	goto c
ak:
	dq = m.G1
	dr = m.Env.Py_EnterRecursiveCall(m, dq+12537)
	a = m.M
	if dr != 0 {
		goto H
	}
	b7 = m.T0[bx].(func(*base.Module, int32, int32, int32) int32)(m, d, bw, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if b7 != 0 {
		K = b7
		goto n
	}
	ds = m.Env.PyErr_Occurred(m)
	a = m.M
	if ds != 0 {
		goto H
	}
	dt = m.G1
	du = m.G16
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	m.Env.PyErr_SetString(m, dv, dt+50997)
	a = m.M
H:
	K = 0
	goto n
d:
	bB = m.G1
	Fn3370(m, bB+43022, S, bB+3301)
	a = m.M
	Fn3371(m, ac, b+68, b+72, b+76)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	H = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	I = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I
	J = m.Env.PyTuple_FromArray(m, b+56, int32(3))
	a = m.M
	if J == 0 {
		F = l
		goto o
	}
	dc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(dc)+64))
	if bC != 0 {
		goto al
	}
	dd = m.Env.PyObject_Call(m, d, J, int32(0))
	a = m.M
	h = dd
I:
	bE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bE {
		goto J
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bF
	if bF != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
J:
	bG = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bG {
		goto K
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bH
	if bH != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
K:
	if h == 0 {
		F = l
		goto o
	}
	dk = m.G22
	if h == dk {
		goto L
	}
	dl = m.G21
	if h == dl {
		goto L
	}
	dm = m.G5
	if h != dm {
		goto am
	}
L:
	dn = m.G22
	aw = base.B2i32(h == dn)
an:
	bI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bI {
		goto M
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bJ
	if bJ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
M:
	if aw < 0 {
		F = l
		goto o
	}
	if aw != 0 {
		goto ao
	}
	dp = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn3409(m, dp, l, H, I)
	a = m.M
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = af
	F = af
o:
	bK = *(*int32)(unsafe.Add(a, uint32(ac)+92))
	ag = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = C
	if ag == 0 {
		goto p
	}
	bL = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bL {
		goto p
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = bM
	if bM != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
p:
	if f == 0 {
		goto q
	}
	bN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bN {
		goto q
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bO
	if bO != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	ah = 1547
	if e == 0 {
		n = c
		o = F
		p = ah
		goto c
	}
	bP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bP {
		n = c
		o = F
		p = ah
		goto c
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bQ
	if bQ != 0 {
		n = c
		o = F
		p = ah
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	n = c
	o = F
	p = ah
	goto c
e:
	bz = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bz {
		S = E
		goto d
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bA
	if bA != 0 {
		S = E
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	S = E
	goto d
N:
	bf = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bf {
		goto O
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bg
	if bg != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	if be != 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bh {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bh + 1
ap:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bi
	c2 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	j = m.Env.PyObject_VectorcallMethod(m, c3, b+56, int32(-2147483647), bi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bj {
		goto Q
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bk
	if bk != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	if j != 0 {
		goto aq
	}
	S = 1549
	goto d
ai:
	aE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aE {
		goto R
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aF
	if aF != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
R:
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aG
	k = m.Env.PyMemoryView_FromObject(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	if k == 0 {
		T = aG
		U = i
		V = 1547
		goto h
	}
	cI = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[29])))
	y = m.Env.X_PyType_Lookup(m, aH, aI)
	a = m.M
	if y == 0 {
		goto ar
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(cJ)+136))
	if aJ != 0 {
		goto as
	}
	aK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aK {
		d = y
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aK + 1
	d = y
S:
	cM = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[30])))
	z = m.Env.X_PyType_Lookup(m, aM, aN)
	a = m.M
	if z == 0 {
		goto at
	}
	aO = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+136))
	if aP != 0 {
		goto au
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aQ {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aQ + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = z
	aR = aO
	A = z
aw:
	cO = m.G27
	if aR == cO {
		goto ax
	}
	P = A
	G = 0
	aW = b + 60
	aX = -2147483648
ay:
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	c = Fn3379(m, P, aW, aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	if G == aY {
		goto r
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aZ {
		goto r
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a0
	if a0 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
r:
	a1 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < a1 {
		goto T
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = a2
	if a2 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
T:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a3
	if c == a3 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	a4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a4 {
		goto U
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a5
	if a5 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	ac = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cP = *(*int32)(unsafe.Add(a, uint32(ac)+92))
	ar = cP
az:
	B = *(*int32)(unsafe.Add(a, uint32(ar)))
	if B == 0 {
		goto aA
	}
	cQ = m.G5
	if B != cQ {
		goto aB
	}
aA:
	a6 = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if a6 != 0 {
		ar = a6
		goto az
	}
	as = 0
	C = as
	e = as
	f = as
aC:
	cS = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[31])))
	cT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(cT)+72))
	if ba == 0 {
		goto aD
	}
	cU = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, c, a9)
	a = m.M
	g = cU
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	if g != 0 {
		goto aF
	}
	S = 1548
	goto d
V:
	Q = 0
	R = 1547
	goto i
as:
	aL = m.T0[aJ].(func(*base.Module, int32, int32, int32) int32)(m, y, k, aH)
	a = m.M
	if aL != 0 {
		d = aL
		goto S
	}
	goto V
ar:
	cK = m.G4
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	m.Env.PyErr_SetObject(m, cL, aI)
	a = m.M
	goto V
s:
	au = 1547
	av = 0
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bc {
		Q = av
		R = au
		goto i
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bd
	if bd != 0 {
		Q = av
		R = au
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	Q = av
	R = au
	goto i
at:
	c0 = m.G4
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	m.Env.PyErr_SetObject(m, c1, aN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	goto s
au:
	aa = m.T0[aP].(func(*base.Module, int32, int32, int32) int32)(m, z, k, aM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	if aa == 0 {
		goto s
	}
	cN = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	aR = cN
	A = aa
	goto aw
ax:
	ab = *(*int32)(unsafe.Add(a, uint32(A)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(A)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aS {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aS + 1
aG:
	aT = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aT {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aT + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ab
	aU = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aU {
		goto W
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aV
	if aV != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
W:
	P = ab
	G = aq
	aW = b + 56
	aX = 1
	goto ay
aB:
	a7 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a7 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = a7 + 1
aI:
	at = *(*int32)(unsafe.Add(a, uint32(B)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < a8 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = a8 + 1
aJ:
	cR = m.Env.PyException_GetTraceback(m, B)
	a = m.M
	C = B
	e = cR
	f = at
	goto aC
aD:
	cV = m.Env.PyObject_GetAttr(m, c, a9)
	a = m.M
	g = cV
	goto aE
aF:
	cW = m.G22
	if g == cW {
		goto X
	}
	cX = m.G21
	if g == cX {
		goto X
	}
	cY = m.G5
	if g != cY {
		goto aK
	}
X:
	cZ = m.G22
	be = base.B2i32(g == cZ)
	goto N
aK:
	bb = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= bb {
		be = bb
		goto N
	}
	D = g
	E = 1548
	goto e
aL:
	if 1073741823 < ae {
		D = j
		E = ad
		goto e
	}
	by = ae + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = by
	if by != 0 {
		D = j
		E = ad
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	D = j
	E = ad
	goto e
P:
	if f == 0 {
		goto t
	}
	bq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bq {
		goto t
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = br
	if br != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	if C == 0 {
		goto u
	}
	bs = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bs {
		goto u
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bt
	if bt != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
u:
	if e == 0 {
		goto v
	}
	bu = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bu {
		goto v
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bv
	if bv != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	c9 = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[32])))
	da = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(da)+64))
	if bx != 0 {
		goto ak
	}
	db = m.Env.PyObject_Call(m, d, bw, int32(0))
	a = m.M
	K = db
	goto n
aq:
	c4 = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[27])))
	c5 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(c5)+72))
	if bm == 0 {
		goto aM
	}
	c6 = m.T0[bm].(func(*base.Module, int32, int32) int32)(m, q, bl)
	a = m.M
	r = c6
aN:
	ad = 1549
	if r == 0 {
		D = j
		E = ad
		goto e
	}
	c8 = Fn3626(m, r, -1, j)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(r)))
	if c8 < 0 {
		goto aL
	}
	if 1073741823 < ae {
		goto Y
	}
	bn = ae + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bn
	if bn != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	bo = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bo {
		goto Z
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bp
	if bp != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	goto P
aM:
	c7 = m.Env.PyObject_GetAttr(m, q, bl)
	a = m.M
	r = c7
	goto aN
ao:
	if l == 0 {
		goto w
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bR {
		goto w
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bS
	if bS != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
w:
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bT
	if H == bT {
		goto x
	}
	bU = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bU {
		goto x
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bV
	if bV != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
x:
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bW
	if I == bW {
		goto y
	}
	bX = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bX {
		goto y
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bY
	if bY != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
y:
	bZ = *(*int32)(unsafe.Add(a, uint32(ac)+92))
	ai = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = C
	b0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b0
	if ai == b0 {
		goto z
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < b1 {
		goto z
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = b2
	if b2 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
z:
	if f == 0 {
		goto A
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b3 {
		goto A
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b4
	if b4 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	if e == 0 {
		goto b
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b5 {
		goto b
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b6
	if b6 == 0 {
		cc = e
		goto F
	}
	goto b
al:
	de = m.G1
	df = m.Env.Py_EnterRecursiveCall(m, de+12537)
	a = m.M
	if df != 0 {
		goto aa
	}
	bD = m.T0[bC].(func(*base.Module, int32, int32, int32) int32)(m, d, J, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bD != 0 {
		h = bD
		goto I
	}
	dg = m.Env.PyErr_Occurred(m)
	a = m.M
	if dg != 0 {
		goto aa
	}
	dh = m.G1
	di = m.G16
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	m.Env.PyErr_SetString(m, dj, dh+50997)
	a = m.M
aa:
	h = 0
	goto I
am:
	do = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	aw = do
	goto an
aj:
	ca = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ca {
		goto b
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cb
	if cb != 0 {
		goto b
	}
	cc = K
	goto F
}
func Fn5287(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aj, cF, b, aD, ak, al, aE, am, aF, an, aG, cG, cH, aH, cI, aI int32
	var cJ, aJ, P, cK, ao, cL, Q, aK, ap, aq, aL, ar, aM, cM, aN, cN int32
	var aO, x, cO, aP, aQ, cP, cQ, cR, i, aR, R, j, as, aS, cS, aT int32
	var aU, y, cT, cU, aV, aW, aX, aY, aZ, f, a0, a1, cV, at, cW, z int32
	var a2, a3, cX, cY, cZ, a4, k, c0, c1, au, av, a5, a6, a7, a8, a9 int32
	var A, v, ba, c, bb, bc, bd, be, c2, c3, c4, c5, bf, bg, bh, c6 int32
	var aw, c7, B, bi, bj, c8, c9, da, bk, db, dc, dd, de, bl, bm, ax int32
	var df, bn, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, S, l, bo int32
	var dr, ds, dt, bp, C, T, bq, du, dv, D, br, bs, bt, ay, bu, bv int32
	var bw, bx, by, q, bz, bA, bB, bC, U, bD, dw, bE, bF, r, dx, dy int32
	var bG, bH, bI, bJ, s, bK, dz, E, dA, dB, dC, dD, dE, bL, bM, bN int32
	var bO, bP, g, bQ, V, bR, dF, bS, bT, t, dG, F, bU, bV, bW, bX int32
	var bY, dH, bZ, b0, b1, b2, n, b3, b4, dI, G, dJ, dK, dL, dM, dN int32
	var h, H, b5, b6, b7, b8, b9, ca, cb, dO, dP, cc, cd, ce, dQ, W int32
	var az, cf, w, cg, ch, o, ci, cj, X, Y, Z, ck, cl, I, J, K int32
	var d, e, cm, dR, aA, aB, aa, cn, L, N, co, u, p, cp, cq, ab int32
	var cr, cs, ac, ct, cu, ad, cv, cw, cx, ae, dS, dT, dU, af, cy, cz int32
	var ag, cA, cB, ah, cC, cD, cE, O int32
	var dV, dW, aC, ai int64
	_, _, _, _, _, _ = cO, cR, cT, dx, dG, dU
	aj = 0
	cF = m.G0
	b = cF - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	aD = m.G1
	dV = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dW
	if l3 == aj {
		goto q
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ak < 0 {
		goto i
	}
	if ak == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto R
	default:
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 22090
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 27185
	cO = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto T
	}
	aP = x + 6388
U:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aP
	if l2 < 2 {
		goto V
	}
	aQ = 3
W:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aQ
	cP = m.G10
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = m.Env.PyErr_Format(m, cQ, x+122245, b)
	a = m.M
c:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ag == 0 {
		goto j
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cA {
		goto j
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cB
	if cB != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
j:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ah == 0 {
		goto k
	}
	cC = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cC {
		goto k
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cD
	if cD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
k:
	cE = m.G1
	Fn4944(m, cE+22039, 1115, cE+3579)
	a = m.M
	O = 0
d:
	m.G0 = b + 112
	return O
i:
	af = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if af == 0 {
		goto c
	}
	cy = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cy {
		goto c
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cz
	if cz != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	goto c
u:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = cx
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ae + 22090
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ae + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ae + 27185
	dS = m.G10
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = m.Env.PyErr_Format(m, dT, ae+122245, b+32)
	a = m.M
	goto i
b:
	aR = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[35])))
	j = *(*int32)(unsafe.Add(a, uint32(b)+92))
	as = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[36])))
	if aS < 1 {
		goto v
	}
	cS = *(*int32)(unsafe.Add(a, uint32(R)+16))
	if cS != 12 {
		goto v
	}
	aT = m.G1
	aU = aS + -1
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[36]))) = aU
	y = *(*int32)(unsafe.Add(a, uint32(aT+940308+aU<<2)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(y))) = 0
	cT = m.Env.PyObject_Init(m, y, R)
	a = m.M
	m.Env.PyObject_GC_Track(m, y)
	a = m.M
	f = y
X:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = as
	a0 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < a0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = a0 + 1
Y:
	a1 = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[37])))
	at = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[38])))
	cW = *(*int32)(unsafe.Add(a, uint32(at)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, cV, at, cW)
	a = m.M
	if z == 0 {
		goto Z
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a2 {
		k = z
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = a2 + 1
	k = z
w:
	c0 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c1 = m.G27
	if c0 == c1 {
		goto aa
	}
	a9 = b + 68
	A = k
	v = 0
	ba = -2147483647
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	c = Fn4931(m, A, a9, ba)
	a = m.M
	if v == 0 {
		goto l
	}
	bb = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bb {
		goto l
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bc
	if bc != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
l:
	bd = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bd {
		goto x
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = be
	if be != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
x:
	if c != 0 {
		goto ac
	}
	L = f
	N = 1116
e:
	co = m.G1
	Fn4944(m, co+22039, N, co+3579)
	a = m.M
	u = L
	p = 0
f:
	cp = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cp {
		goto y
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cq
	if cq != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
y:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ab == 0 {
		goto m
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cr {
		goto m
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cs
	if cs != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
m:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ac == 0 {
		goto n
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ct {
		goto n
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cu
	if cu != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
n:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ad == 0 {
		O = p
		goto d
	}
	cv = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cv {
		O = p
		goto d
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cw
	if cw != 0 {
		O = p
		goto d
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	O = p
	goto d
q:
	switch l2 + -2 {
	case 0:
		ap = aj
		goto z
	case 1:
		goto ad
	default:
		goto S
	}
r:
	cG = m.G1
	cH = Fn5146(m, l3, l1+l2<<2, b+64, b+88, l2, ak, cG+22090)
	a = m.M
	if cH < 0 {
		goto i
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aH != 0 {
		P = aH
		goto ae
	}
	cI = m.G21
	aI = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < aI {
		goto af
	}
	cJ = m.G21
	*(*int32)(unsafe.Add(a, uint32(cJ))) = aI + 1
af:
	aJ = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aJ
	P = aJ
ae:
	if 1 < uint32(l2) {
		i = P
		goto b
	}
	cK = *(*int32)(unsafe.Add(a, uint32(b+88+l2<<2)))
	if cK == 0 {
		cx = l2
		goto u
	}
	ao = l2 + 1
	if ao == 2 {
		i = P
		goto b
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b+88+ao<<2)))
	if cL == 0 {
		cx = ao
		goto u
	}
	i = P
	goto b
s:
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aG {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aG + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = an
	goto r
t:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aF {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aF + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = am
	goto s
R:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aE {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aE + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = al
	goto t
z:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aL {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aL + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	aM = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aM {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aM + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ar
	if ap != 0 {
		i = ap
		goto b
	}
	cM = m.G21
	aN = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < aN {
		goto al
	}
	cN = m.G21
	*(*int32)(unsafe.Add(a, uint32(cN))) = aN + 1
al:
	aO = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aO
	i = aO
	goto b
ad:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aK {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aK + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Q
	ap = Q
	goto z
T:
	aP = x + 6849
	goto U
V:
	aQ = 2
	goto W
v:
	cU = *(*int32)(unsafe.Add(a, uint32(R)+152))
	aV = m.T0[cU].(func(*base.Module, int32, int32) int32)(m, R, 0)
	a = m.M
	if aV != 0 {
		f = aV
		goto X
	}
	aW = 1115
	aX = m.G5
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < aY {
		L = aX
		N = aW
		goto e
	}
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aZ))) = aY + 1
	L = aZ
	N = aW
	goto e
Z:
	a3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a3 == 0 {
		goto A
	}
	cX = m.G13
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = m.Env.PyErr_GivenExceptionMatches(m, a3, cY)
	a = m.M
	if cZ != 0 {
		goto an
	}
	L = f
	N = 1116
	goto e
A:
	a4 = Fn4947(m, at)
	a = m.M
	if a4 != 0 {
		k = a4
		goto w
	}
	L = f
	N = 1116
	goto e
an:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
aa:
	au = *(*int32)(unsafe.Add(a, uint32(k)+8))
	av = *(*int32)(unsafe.Add(a, uint32(k)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < a5 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = a5 + 1
ao:
	a6 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < a6 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = a6 + 1
ap:
	a7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a7 {
		goto B
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a8
	if a8 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
B:
	a9 = b + 64
	A = au
	v = av
	ba = 2
	goto ab
ac:
	c2 = m.G22
	if c == c2 {
		goto C
	}
	c3 = m.G21
	if c == c3 {
		goto C
	}
	c4 = m.G5
	if c != c4 {
		goto aq
	}
C:
	c5 = m.G22
	bg = base.B2i32(c == c5)
ar:
	if bg == 0 {
		goto as
	}
	bh = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[37])))
	aw = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[43])))
	c7 = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, c6, aw, c7)
	a = m.M
	if B == 0 {
		goto at
	}
	bi = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bi {
		q = B
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bi + 1
	q = B
D:
	bz = m.Env.PyObject_IsInstance(m, j, q)
	a = m.M
	if bz != -1 {
		goto au
	}
	X = c
	Y = q
	Z = 1118
av:
	ck = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ck {
		d = X
		e = Z
		goto a
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cl
	if cl != 0 {
		d = X
		e = Z
		goto a
	}
	I = X
	J = Y
	K = Z
g:
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	d = I
	e = K
a:
	cm = m.G1
	Fn4944(m, cm+22039, e, cm+3579)
	a = m.M
	dR = *(*int32)(unsafe.Add(a, uint32(d)))
	aA = d
	aB = dR
	aa = 0
aw:
	if 1073741823 < aB {
		u = f
		p = aa
		goto f
	}
	cn = aB + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = cn
	if cn != 0 {
		u = f
		p = aa
		goto f
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	u = f
	p = aa
	goto f
aq:
	bf = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= bf {
		bg = bf
		goto ar
	}
	d = c
	e = 1117
	goto a
h:
	ci = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ci {
		u = f
		p = o
		goto f
	}
	cj = ci + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = cj
	aA = o
	aB = cj
	aa = o
	goto aw
as:
	db = m.G22
	if i == db {
		goto E
	}
	dc = m.G21
	if i == dc {
		goto E
	}
	dd = m.G5
	if i != dd {
		goto ax
	}
E:
	de = m.G22
	bm = base.B2i32(i == de)
ay:
	if bm != 0 {
		goto az
	}
	o = c
	goto h
at:
	bj = m.Env.PyErr_Occurred(m)
	a = m.M
	if bj == 0 {
		goto F
	}
	c8 = m.G13
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = m.Env.PyErr_GivenExceptionMatches(m, bj, c9)
	a = m.M
	if da != 0 {
		goto aA
	}
	d = c
	e = 1118
	goto a
F:
	bk = Fn4947(m, aw)
	a = m.M
	if bk != 0 {
		q = bk
		goto D
	}
	d = c
	e = 1118
	goto a
aA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto F
ax:
	bl = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= bl {
		bm = bl
		goto ay
	}
	d = c
	e = 1125
	goto a
az:
	ax = *(*int32)(unsafe.Add(a, uint32(j)+4))
	df = m.G26
	if ax != df {
		goto aB
	}
	bn = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bn {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bn + 1
aC:
	l = j
aD:
	bo = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ds
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	dt = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(l)+16))
	C = Fn5155(m, b+64, 3, dt+52, bp<<25>>31+int32(uint32(bp)>>2)&7)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if C == 0 {
		goto aE
	}
	if 1073741823 < T {
		goto G
	}
	bq = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bq
	if bq != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = C
	du = m.G10
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	D = Fn4931(m, dv, b+108, -2147483647)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < br {
		goto H
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bs
	if bs != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
H:
	bt = 1126
	if D == 0 {
		d = c
		e = bt
		goto a
	}
	ay = 0
	Fn4979(m, D, ay, ay, ay)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bu {
		d = c
		e = bt
		goto a
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bv
	bw = 1126
	if bv == 0 {
		I = c
		J = D
		K = bw
		goto g
	}
	d = c
	e = bw
	goto a
aB:
	dg = m.G24
	if ax != dg {
		goto aF
	}
	dh = m.G24
	di = *(*int32)(unsafe.Add(a, uint32(dh)+44))
	dj = m.T0[di].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	S = dj
I:
	if S != 0 {
		l = S
		goto aD
	}
	d = c
	e = 1126
	goto a
aF:
	dk = m.G25
	if ax == dk {
		dl = m.G25
		dm = *(*int32)(unsafe.Add(a, uint32(dl)+44))
		dn = m.T0[dm].(func(*base.Module, int32) int32)(m, j)
		a = m.M
		S = dn
		goto I
	}
	do = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[39])))
	dq = m.Env.PyObject_Format(m, j, dp)
	a = m.M
	S = dq
	goto I
aE:
	if !(T <= 1073741823) {
		d = c
		e = 1126
		goto a
	}
	bx = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bx
	by = 1126
	if bx != 0 {
		d = c
		e = by
		goto a
	}
	I = c
	J = l
	K = by
	goto g
au:
	bA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bA {
		goto J
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bB
	if bB != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
J:
	if bz == 0 {
		g = c
		goto aG
	}
	bC = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[44])))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[45])))
	if bD < 1 {
		goto K
	}
	dw = *(*int32)(unsafe.Add(a, uint32(U)+16))
	if dw != 28 {
		goto K
	}
	bE = m.G1
	bF = bD + -1
	*(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[45]))) = bF
	r = *(*int32)(unsafe.Add(a, uint32(bE+940308+bF<<2)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = 0
	aC = 0
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = aC
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = aC
	*(*int64)(unsafe.Add(a, uint32(r))) = aC
	dx = m.Env.PyObject_Init(m, r, U)
	a = m.M
	m.Env.PyObject_GC_Track(m, r)
	a = m.M
	s = r
aH:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = c
	bK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bK {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bK + 1
aI:
	dz = m.G2
	E = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[47])))
	dB = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[48])))
	dC = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[49])))
	dD = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[50])))
	dE = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[51])))
	bL = Fn5289(m, dA, dz+2627, dB, s, dC, dD, dE)
	a = m.M
	if bL == 0 {
		F = s
		goto o
	}
	bM = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bM {
		goto L
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bN
	if bN != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
L:
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bO {
		goto M
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bP
	if bP != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
M:
	g = bL
aG:
	bQ = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[52])))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[53])))
	if bR < 1 {
		goto N
	}
	dF = *(*int32)(unsafe.Add(a, uint32(V)+16))
	if dF != 32 {
		goto N
	}
	bS = m.G1
	bT = bR + -1
	*(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[53]))) = bT
	t = *(*int32)(unsafe.Add(a, uint32(bS+940308+bT<<2)+uint32(_consts[54])))
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = ai
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = ai
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = ai
	*(*int64)(unsafe.Add(a, uint32(t))) = ai
	dG = m.Env.PyObject_Init(m, t, V)
	a = m.M
	m.Env.PyObject_GC_Track(m, t)
	a = m.M
	n = t
aJ:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = f
	b3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b3 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = b3 + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = g
	b4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b4 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = b4 + 1
aL:
	dI = m.G2
	G = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[47])))
	dK = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[55])))
	dL = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[49])))
	dM = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[50])))
	dN = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[51])))
	h = Fn5289(m, dJ, dI+2628, dK, n, dL, dM, dN)
	a = m.M
	if h != 0 {
		goto aM
	}
	H = n
O:
	b5 = 1124
	b6 = m.G1
	Fn4944(m, b6+32807, b5, b6+3579)
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b7 {
		d = g
		e = b5
		goto a
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = b8
	b9 = 1124
	if b8 == 0 {
		I = g
		J = H
		K = b9
		goto g
	}
	d = g
	e = b9
	goto a
aM:
	ca = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ca {
		goto P
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cb
	if cb != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
P:
	dO = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dP = m.G29
	if dO != dP {
		goto aN
	}
	cc = *(*int32)(unsafe.Add(a, uint32(h)))
	if cc <= 1073741823 {
		goto aO
	}
	w = h
p:
	cg = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cg {
		o = w
		goto h
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ch
	if ch != 0 {
		o = w
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	o = w
	goto h
N:
	dH = *(*int32)(unsafe.Add(a, uint32(V)+152))
	bZ = m.T0[dH].(func(*base.Module, int32, int32) int32)(m, V, 0)
	a = m.M
	if bZ != 0 {
		n = bZ
		goto aJ
	}
	b0 = m.G5
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < b1 {
		H = b0
		goto O
	}
	b2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b2))) = b1 + 1
	H = b2
	goto O
o:
	bU = 1123
	bV = m.G1
	Fn4944(m, bV+32807, bU, bV+3579)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bW {
		d = c
		e = bU
		goto a
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bX
	bY = 1123
	if bX == 0 {
		I = c
		J = F
		K = bY
		goto g
	}
	d = c
	e = bY
	goto a
K:
	dy = *(*int32)(unsafe.Add(a, uint32(U)+152))
	bG = m.T0[dy].(func(*base.Module, int32, int32) int32)(m, U, 0)
	a = m.M
	if bG != 0 {
		s = bG
		goto aH
	}
	bH = m.G5
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < bI {
		F = bH
		goto o
	}
	bJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bI + 1
	F = bJ
	goto o
Q:
	if 1073741823 < az {
		w = W
		goto p
	}
	cf = az + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cf
	if cf != 0 {
		w = W
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	w = W
	goto p
aN:
	ce = m.Env.PySequence_Tuple(m, h)
	a = m.M
	if ce != 0 {
		goto aP
	}
	X = g
	Y = h
	Z = 1124
	goto av
aO:
	cd = cc + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = cd
	W = h
	az = cd
	goto Q
aP:
	dQ = *(*int32)(unsafe.Add(a, uint32(h)))
	W = ce
	az = dQ
	goto Q
}
func Fn6083(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aQ, cN, b, cO, am, an, aR, cP, cQ, E, U, cR, cS, cT, V, aS int32
	var J, y, W, cU, cV, cW, aT, aU, cX, aV, cY, aW, cZ, c0, h, ao int32
	var ap, aX, c1, c2, aY, aZ, a0, X, a1, c3, a2, c4, aq, Y, Z, aa int32
	var a3, f, ab, K, ar, i, j, z, k, c5, c6, a4, c7, as, a5, at int32
	var a6, a7, au, av, a8, a9, c8, c9, da, aw, ba, bb, bc, bd, be, bf int32
	var bg, bh, ac, c, bi, bj, bk, bl, db, ax, dc, L, bm, bn, dd, de int32
	var df, bo, F, bp, bq, br, bs, ad, bt, dg, dh, bu, bv, bw, d, di int32
	var bx, dj, dk, dl, by, dm, bz, dn, do, bA, dp, bB, bC, bD, bE, G int32
	var bF, dq, dr, ay, az, bG, bH, ds, ae, af, ag, aA, aB, g, bI, bJ int32
	var bK, bL, A, B, dt, du, aC, bM, dv, aD, aE, bN, dw, bO, dx, aF int32
	var dy, aG, bP, dz, aH, dA, dB, aI, bQ, bR, aJ, bS, aK, bT, bU, dC int32
	var dD, dE, ah, bV, bW, bX, bY, bZ, dF, dG, dH, e, dI, dJ, N, O int32
	var b0, P, b1, b2, b3, Q, dK, dL, dM, dN, dO, b4, b5, b6, dP, C int32
	var b7, b8, b9, dQ, aL, H, R, ca, dR, cb, cc, dS, dT, dU, ai, cd int32
	var ce, dV, dW, dX, dY, aM, cf, cg, dZ, d0, d1, aj, ch, ci, cj, ck int32
	var cl, l, n, cm, cn, co, cp, d2, cq, d3, d4, aN, aO, aP, I, cr int32
	var cs, o, p, q, r, s, t, ct, cu, cv, cw, cx, cy, u, v, w int32
	var x, cz, cA, cB, cC, cD, cE, cF, cG, ak, cH, cI, S, cJ, D, al int32
	var cK, cL, cM, T int32
	var d5 int64
	_, _, _, _, _, _, _ = cT, cW, dl, dP, dU, dY, d4
	aQ = 0
	cN = m.G0
	b = cN - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aQ
	cO = m.G1
	d5 = *(*int64)(unsafe.Add(a, uint32(cO)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d5
	if l3 == aQ {
		goto C
	}
	am = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if am < 0 {
		goto d
	}
	if am == 0 {
		goto C
	}
	switch l2 {
	case 0:
		goto D
	case 1:
		goto W
	default:
	}
X:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = W + 73951
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = W + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = W + 122704
	cU = m.G10
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = m.Env.PyErr_Format(m, cV, W+122245, b+80)
	a = m.M
d:
	cM = m.G1
	Fn5991(m, cM+73896, 91, cM+1799)
	a = m.M
	T = 0
j:
	m.G0 = b + 160
	return T
g:
	al = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if al == 0 {
		T = D
		goto j
	}
	cK = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cK {
		T = D
		goto j
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cL
	if cL != 0 {
		T = D
		goto j
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	T = D
	goto j
h:
	cJ = m.G1
	Fn5991(m, cJ+73896, S, cJ+1799)
	a = m.M
	D = 0
	goto g
Y:
	cX = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[57])))
	cY = *(*int32)(unsafe.Add(a, uint32(J)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(cY)+72))
	if aW == 0 {
		goto Z
	}
	cZ = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, J, aV)
	a = m.M
	h = cZ
aa:
	ao = 0
	if h != 0 {
		goto ab
	}
	ap = 0
	u = ap
	v = ap
	w = ao
	x = ap
e:
	cz = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cz {
		goto E
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cA
	if cA != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
E:
	if v == 0 {
		goto n
	}
	cB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cB {
		goto n
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cC
	if cC != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
n:
	if x == 0 {
		goto o
	}
	cD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cD {
		goto o
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cE
	if cE != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
o:
	if w == 0 {
		goto p
	}
	cF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cF {
		goto p
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cG
	if cG != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
p:
	ak = 97
	if u == 0 {
		S = ak
		goto h
	}
	cH = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cH {
		S = ak
		goto h
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cI
	if cI != 0 {
		S = ak
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	S = ak
	goto h
ac:
	if E == 0 {
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aT {
		goto d
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aU
	if aU != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto d
q:
	y = m.Env.PyDict_New(m)
	a = m.M
	if y != 0 {
		goto Y
	}
	S = 96
	goto h
C:
	if l2 != 1 {
		goto X
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aS {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aS + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = V
	J = V
	goto q
D:
	cP = m.G1
	cQ = Fn6073(m, l3, l1+l2<<2, b+144, b+140, l2, am, cP+73951)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if cQ < 0 {
		goto ac
	}
	if l2 != 0 {
		J = E
		goto q
	}
	if E != 0 {
		J = E
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b+128))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 1
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = U + 73951
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = U + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = U + 122704
	cR = m.G10
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = m.Env.PyErr_Format(m, cS, U+122245, b+112)
	a = m.M
	goto d
W:
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aR {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aR + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = an
	goto D
Z:
	c0 = m.Env.PyObject_GetAttr(m, J, aV)
	a = m.M
	h = c0
	goto aa
ab:
	aX = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c1 = m.G28
	if aX == c1 {
		goto af
	}
	c2 = m.G29
	if aX != c2 {
		goto ag
	}
af:
	aY = *(*int32)(unsafe.Add(a, uint32(h)))
	if aY <= 1073741823 {
		goto ah
	}
	f = h
	ab = 0
	K = 0
r:
	ar = 0
	i = ar
	j = ar
	z = ab
	k = ar
s:
	if K != 0 {
		goto ai
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c6 = m.G28
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if c5 != c6 {
		goto aj
	}
	if a4 <= z {
		goto k
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	as = *(*int32)(unsafe.Add(a, uint32(c7+z<<2)))
	a5 = *(*int32)(unsafe.Add(a, uint32(as)))
	if a5 < 1073741824 {
		a7 = a5
		au = as
		goto F
	}
	av = as
G:
	ac = z + 1
	c = av
ak:
	if k == 0 {
		goto t
	}
	bi = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bi {
		goto t
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bj
	if bj != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
t:
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bk
	bl = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[58])))
	ax = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[59])))
	dc = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, db, ax, dc)
	a = m.M
	if L == bk {
		goto al
	}
	bm = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bm {
		F = L
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bm + 1
	F = L
H:
	bp = m.Env.PyObject_IsInstance(m, c, F)
	a = m.M
	if bp != -1 {
		goto am
	}
	bq = 0
	o = i
	p = j
	q = F
	r = bq
	s = bq
	t = c
f:
	if o == 0 {
		goto u
	}
	ct = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ct {
		goto u
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cu
	if cu != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
u:
	if t == 0 {
		goto v
	}
	cv = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cv {
		goto v
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cw
	if cw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
v:
	if p == 0 {
		u = q
		v = r
		w = s
		x = f
		goto e
	}
	cx = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cx {
		u = q
		v = r
		w = s
		x = f
		goto e
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cy
	if cy != 0 {
		u = q
		v = r
		w = s
		x = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	u = q
	v = r
	w = s
	x = f
	goto e
I:
	if 1073741823 < aq {
		f = Y
		ab = Z
		K = aa
		goto r
	}
	a3 = aq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a3
	if a3 != 0 {
		f = Y
		ab = Z
		K = aa
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	f = Y
	ab = Z
	K = aa
	goto r
ag:
	X = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if X != 0 {
		goto an
	}
	a1 = 0
	u = a1
	v = h
	w = ao
	x = a1
	goto e
ah:
	aZ = aY + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = aZ
	a0 = 0
	aq = aZ
	Y = h
	Z = a0
	aa = a0
	goto I
an:
	c3 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(c3)+112))
	if a2 == 0 {
		u = 0
		v = h
		w = ao
		x = X
		goto e
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(h)))
	aq = c4
	Y = X
	Z = -1
	aa = a2
	goto I
J:
	cs = 0
	o = i
	p = j
	q = cs
	r = cs
	s = cr
	t = c
	goto f
w:
	cr = 0
	goto J
b:
	o = A
	p = B
	q = 0
	r = g
	s = I
	t = c
	goto f
x:
	Fn5973(m, C)
	a = m.M
	Fn5973(m, aN)
	a = m.M
	Fn5973(m, aO)
	a = m.M
	Fn5973(m, aP)
	a = m.M
	I = 0
	goto b
K:
	aN = H
	aO = R
	aP = 0
	goto x
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 2
	d3 = m.G1
	d4 = m.Env.PyErr_Format(m, b4, d3+122329, b+64)
	a = m.M
	I = Q
	goto b
ap:
	cq = 0
	o = l
	p = n
	q = cq
	r = g
	s = cq
	t = c
	goto f
k:
	ba = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ba {
		goto L
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bb
	if bb != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
L:
	if i == 0 {
		goto y
	}
	bc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bc {
		goto y
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bd
	if bd != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	if k == 0 {
		goto z
	}
	be = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < be {
		goto z
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bf
	if bf != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
z:
	if j == 0 {
		D = y
		goto g
	}
	bg = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bg {
		D = y
		goto g
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bh
	if bh != 0 {
		D = y
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	D = y
	goto g
ai:
	a8 = m.T0[K].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if a8 != 0 {
		ac = z
		c = a8
		goto ak
	}
	a9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a9 == 0 {
		goto k
	}
	c8 = m.G18
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = Fn6014(m, a9, c9)
	a = m.M
	if da != 0 {
		goto aq
	}
	aw = 0
	o = i
	p = j
	q = aw
	r = aw
	s = aw
	t = k
	goto f
F:
	*(*int32)(unsafe.Add(a, uint32(au))) = a7 + 1
	av = au
	goto G
aj:
	if a4 <= z {
		goto k
	}
	at = *(*int32)(unsafe.Add(a, uint32(f+16+z<<2)))
	a6 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < a6 {
		av = at
		goto G
	}
	a7 = a6
	au = at
	goto F
aq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
al:
	bn = m.Env.PyErr_Occurred(m)
	a = m.M
	if bn == 0 {
		goto ar
	}
	dd = m.G13
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = m.Env.PyErr_GivenExceptionMatches(m, bn, de)
	a = m.M
	if df == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ar:
	bo = Fn5993(m, ax)
	a = m.M
	if bo == 0 {
		goto w
	}
	F = bo
	goto H
am:
	br = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < br {
		goto M
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bs
	if bs != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
M:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if bp == 0 {
		goto as
	}
	if 1073741823 < ad {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ad + 1
at:
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bt
	dg = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	bu = m.Env.PyObject_VectorcallMethod(m, dh, b+144, int32(-2147483647), bt)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bv {
		goto N
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bw
	if bw != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
N:
	if bu == 0 {
		goto w
	}
	d = bu
O:
	di = m.G5
	if d != di {
		goto au
	}
	bx = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bx + 19817
	dj = m.G4
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = m.Env.PyErr_Format(m, dk, bx+122409, b)
	a = m.M
	by = 0
	dm = m.G5
	o = i
	p = j
	q = by
	r = by
	s = dm
	t = c
	goto f
as:
	if 1073741823 < ad {
		d = c
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ad + 1
	d = c
	goto O
au:
	bz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dn = m.G9
	do = m.G1
	if bz == dn {
		goto av
	}
	bA = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[61])))
	dp = m.G33
	if bz != dp {
		goto aw
	}
av:
	bB = m.Env.PyDict_Size(m, d)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(d)))
	if bC <= 1073741823 {
		goto ax
	}
	ag = d
	aA = bB
	aB = 1
P:
	if ag != 0 {
		g = ag
		bI = aA
		bJ = aB
		goto Q
	}
	cr = d
	goto J
Q:
	bK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bK {
		goto R
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bL
	if bL != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
R:
	A = i
	B = j
ay:
	if bJ == 0 {
		goto az
	}
	dt = m.Env.PyDict_Size(m, g)
	a = m.M
	if bI != dt {
		goto aA
	}
	du = m.Env.PyDict_Next(m, g, b+152, b+144, b+156)
	a = m.M
	if du == 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+144))
	bM = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bM {
		aD = aC
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bM + 1
	dv = *(*int32)(unsafe.Add(a, uint32(b)+144))
	aD = dv
aB:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+156))
	bN = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bN {
		l = aD
		n = aE
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bN + 1
	dw = *(*int32)(unsafe.Add(a, uint32(b)+156))
	l = aD
	n = dw
c:
	if A == 0 {
		goto A
	}
	cm = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cm {
		goto A
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cn
	if cn != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
A:
	if B == 0 {
		goto B
	}
	co = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < co {
		goto B
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cp
	if cp != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
B:
	d2 = m.Env.PyDict_SetItem(m, y, l, n)
	a = m.M
	if d2 == 0 {
		A = l
		B = n
		goto ay
	}
	goto ap
S:
	g = G
	bI = 0
	bJ = 0
	goto Q
aw:
	if bA == 0 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = d
	bE = 0
	G = m.Env.PyObject_VectorcallMethod(m, bA, b+144, int32(-2147483647), bE)
	a = m.M
	if G != 0 {
		goto aD
	}
	o = i
	p = j
	q = bE
	r = 0
	s = d
	t = c
	goto f
ax:
	bD = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bC + bD
	ag = d
	aA = bB
	aB = bD
	goto P
l:
	ag = ae
	aA = af
	aB = 0
	goto P
aC:
	ds = m.Env.PyObject_GetIter(m, d)
	a = m.M
	ae = ds
	af = 0
	goto l
aD:
	bF = *(*int32)(unsafe.Add(a, uint32(G)+4))
	dq = m.G29
	if bF == dq {
		goto S
	}
	dr = m.G28
	if bF == dr {
		goto S
	}
	ay = m.Env.PyObject_GetIter(m, G)
	a = m.M
	az = 0
	bG = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bG {
		ae = ay
		af = az
		goto l
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bH
	if bH != 0 {
		ae = ay
		af = az
		goto l
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	ae = ay
	af = az
	goto l
m:
	dI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(dI)+87)))
	if dJ&4 == 0 {
		goto aE
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if N != 2 {
		goto aF
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)+16))
	b0 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b0 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = b0 + 1
aG:
	P = *(*int32)(unsafe.Add(a, uint32(e)+20))
	b1 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b1 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = b1 + 1
aH:
	b2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b2 {
		l = O
		n = P
		goto c
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b3
	if b3 != 0 {
		l = O
		n = P
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	l = O
	n = P
	goto c
aA:
	dF = m.G1
	dG = m.G6
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	m.Env.PyErr_SetString(m, dH, dF+48271)
	a = m.M
	I = 0
	goto b
a:
	bY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bY {
		i = A
		j = B
		z = ac
		k = c
		goto s
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bZ
	if bZ != 0 {
		i = A
		j = B
		z = ac
		k = c
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	i = A
	j = B
	z = ac
	k = c
	goto s
az:
	bO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dx = m.G29
	if bO != dx {
		goto aI
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+152))
	dy = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if dy <= aF {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aF + 1
	aG = *(*int32)(unsafe.Add(a, uint32(g+16+aF<<2)))
	bP = *(*int32)(unsafe.Add(a, uint32(aG)))
	if bP < 1073741824 {
		bR = bP
		aJ = aG
		goto T
	}
	e = aG
	goto m
aJ:
	bS = m.Env.PyIter_Next(m, g)
	a = m.M
	if bS != 0 {
		e = bS
		goto m
	}
	aK = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(aK)+88))
	if bT == 0 {
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	if bU == 0 {
		goto a
	}
	dC = m.G18
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = Fn6014(m, bU, dD)
	a = m.M
	if dE != 0 {
		goto aK
	}
	I = 0
	goto b
T:
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bR + 1
	e = aJ
	goto m
aI:
	dz = m.G28
	if bO != dz {
		goto aJ
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+152))
	dA = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if dA <= aH {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aH + 1
	dB = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(dB+aH<<2)))
	bQ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741824 <= bQ {
		e = aI
		goto m
	}
	bR = bQ
	aJ = aI
	goto T
aK:
	ah = *(*int32)(unsafe.Add(a, uint32(aK)+88))
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(aK)+88)) = bV
	if ah == bV {
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bW {
		goto a
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = bX
	if bX != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	goto a
aE:
	C = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if C != 0 {
		goto aL
	}
	b7 = 0
	aN = b7
	aO = b7
	aP = e
	goto x
aF:
	Q = 0
	if N < Q {
		I = Q
		goto b
	}
	dK = m.G5
	if e == dK {
		dL = m.G1
		dM = m.G10
		dN = *(*int32)(unsafe.Add(a, uint32(dM)))
		m.Env.PyErr_SetString(m, dN, dL+64693)
		a = m.M
		I = Q
		goto b
	}
	dO = m.G17
	b4 = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1 < uint32(N) {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = N
	b5 = m.G1
	if N == 1 {
		goto aM
	}
	b6 = 27185
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b5 + b6
	dP = m.Env.PyErr_Format(m, b4, b5+52540, b+48)
	a = m.M
	I = Q
	goto b
aM:
	b6 = 122704
	goto aN
aL:
	b8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b8 {
		goto U
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b9
	if b9 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
U:
	dQ = *(*int32)(unsafe.Add(a, uint32(C)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(dQ)+112))
	H = m.T0[aL].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	if H != 0 {
		goto aO
	}
	ca = 0
aP:
	dR = Fn6084(m)
	a = m.M
	if dR != 0 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ca
	cb = m.G1
	if H != 0 {
		goto aR
	}
	cc = 27185
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cb + cc
	dS = m.G17
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = m.Env.PyErr_Format(m, dT, cb+52540, b+16)
	a = m.M
aQ:
	aN = H
	aO = 0
	aP = 0
	goto x
aT:
	ai = m.T0[aL].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	if ai == 0 {
		goto aU
	}
	cd = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cd {
		goto V
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ce
	if ce != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	dV = m.G1
	dW = m.G17
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = m.Env.PyErr_Format(m, dX, dV+122329, b+32)
	a = m.M
	goto K
aO:
	R = m.T0[aL].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	if R != 0 {
		goto aT
	}
	ca = 1
	goto aP
aR:
	cc = 122704
	goto aS
aU:
	aM = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cf = *(*int32)(unsafe.Add(a, uint32(aM)+88))
	if cf == 0 {
		goto i
	}
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	if cg == 0 {
		goto i
	}
	dZ = m.G18
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = Fn6014(m, cg, d0)
	a = m.M
	if d1 == 0 {
		goto K
	}
	aj = *(*int32)(unsafe.Add(a, uint32(aM)+88))
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(aM)+88)) = ch
	if aj == ch {
		goto i
	}
	ci = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ci {
		goto i
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cj
	if cj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
i:
	ck = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ck {
		l = H
		n = R
		goto c
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cl
	if cl != 0 {
		l = H
		n = R
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	l = H
	n = R
	goto c
}
func Fn7334(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cx, b, V, cy, W, X, ay, Y, az, Z, aA, aa, aB, cz, cA, aC int32
	var cB, aD, cC, aE, u, cD, ab, cE, ac, cF, J, aF, ad, ae, aG, af int32
	var aH, ag, aI, cG, aJ, cH, aK, v, cI, aL, aM, cJ, cK, cL, o, aN int32
	var cM, cN, cO, cP, ah, cQ, w, aO, aP, cR, cS, cT, aQ, g, aR, cU int32
	var ai, cV, x, aS, aT, cW, cX, cY, aU, i, cZ, c0, aj, ak, aV, aW int32
	var aX, aY, y, aZ, p, a0, c, a1, a2, a3, a4, K, a5, c1, al, c2 int32
	var z, a6, a7, c3, c4, c5, a8, j, c6, c7, am, an, a9, ba, bb, bc int32
	var q, bd, A, be, h, bf, bg, bh, bi, ao, bj, c8, ap, c9, B, bk int32
	var bl, da, db, dc, bm, k, dd, de, aq, ar, bn, bo, bp, bq, br, C int32
	var bs, r, n, bt, bu, bv, bw, bx, df, as, dg, D, by, bz, dh, di int32
	var dj, bA, l, dk, dl, at, au, bB, bC, bD, bE, E, bF, bG, s, F int32
	var bH, bI, bJ, bK, dm, dn, av, aw, bL, bM, bN, bO, G, bP, bQ, t int32
	var bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, d int32
	var e, f, b6, b7, b8, b9, ca, cb, cc, cd, ce, H, L, cf, cg, N int32
	var ch, ci, O, cj, ck, P, cl, cm, ax, Q, do, dp, dq, R, cn, co int32
	var S, cp, cq, T, cr, cs, U, ct, cu, cv, I int32
	var cw, dr, ds int64
	_, _, _ = cI, cL, dq
	cx = m.G0
	b = cx - 112
	m.G0 = b
	cw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cw
	V = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cy
	dr = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ds
	if l3 == 0 {
		goto u
	}
	W = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if W < 0 {
		goto f
	}
	if W == 0 {
		goto u
	}
	switch l2 {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	case 3:
		goto y
	case 4:
		goto X
	default:
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 84694
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 27185
	cI = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto Z
	}
	aL = v + 6388
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aL
	if l2 < 3 {
		goto ab
	}
	aM = 4
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aM
	cJ = m.G10
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = m.Env.PyErr_Format(m, cK, v+122245, b)
	a = m.M
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if S == 0 {
		goto g
	}
	cp = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cp {
		goto g
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cq
	if cq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
g:
	T = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if T == 0 {
		goto h
	}
	cr = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cr {
		goto h
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cs
	if cs != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
h:
	U = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if U == 0 {
		goto i
	}
	ct = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ct {
		goto i
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cu
	if cu != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
i:
	cv = m.G1
	Fn7159(m, cv+84648, 340, cv+2508)
	a = m.M
	I = 0
e:
	m.G0 = b + 112
	return I
f:
	R = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if R == 0 {
		goto d
	}
	cn = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cn {
		goto d
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = co
	if co != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 84694
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 27185
	do = m.G10
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = m.Env.PyErr_Format(m, dp, Q+122245, b+32)
	a = m.M
	goto f
b:
	aN = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cN = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cO = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cP = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[65])))
	ah = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[66])))
	cQ = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, cP, ah, cQ)
	a = m.M
	if w == 0 {
		goto ad
	}
	aO = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aO {
		g = w
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aO + 1
	g = w
z:
	aR = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[65])))
	ai = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[67])))
	cV = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, cU, ai, cV)
	a = m.M
	if x == 0 {
		goto ae
	}
	aS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aS {
		i = x
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aS + 1
	i = x
A:
	cZ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c0 = m.G27
	if cZ == c0 {
		goto af
	}
	y = i
	aZ = b + 84
	p = 0
	a0 = -2147483647
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cO
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p
	c = Fn7152(m, y, aZ, a0)
	a = m.M
	if p == 0 {
		goto k
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a1 {
		goto k
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a2
	if a2 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	a3 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a3 {
		goto B
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a4
	if a4 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
B:
	K = 0
	if c == K {
		b4 = K
		goto C
	}
	a5 = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[65])))
	al = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[67])))
	c2 = *(*int32)(unsafe.Add(a, uint32(al)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, c1, al, c2)
	a = m.M
	if z == 0 {
		goto ah
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a6 {
		j = z
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = a6 + 1
	j = z
D:
	c6 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c7 = m.G27
	if c6 == c7 {
		goto ai
	}
	q = 0
	bd = b + 84
	A = j
	be = -2147483647
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cN
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = q
	h = Fn7152(m, A, bd, be)
	a = m.M
	if q == 0 {
		goto l
	}
	bf = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bf {
		goto l
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bg
	if bg != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	bh = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bh {
		goto E
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bi
	if bi != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
E:
	ao = 0
	if h != 0 {
		goto ak
	}
	d = ao
	e = c
	f = 0
a:
	b6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b6 {
		goto F
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b7
	if b7 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
F:
	if e == 0 {
		goto m
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b8 {
		goto m
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b9
	if b9 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if f == 0 {
		goto n
	}
	ca = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ca {
		goto n
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cb
	if cb != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	if d == 0 {
		goto c
	}
	cc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cc {
		goto c
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cd
	if cd != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
c:
	ce = m.G1
	Fn7159(m, ce+84648, 352, ce+2508)
	a = m.M
	H = 0
al:
	L = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if L == 0 {
		goto o
	}
	cf = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cf {
		goto o
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cg
	if cg != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
o:
	N = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if N == 0 {
		goto p
	}
	ch = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ch {
		goto p
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ci
	if ci != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
p:
	O = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if O == 0 {
		goto q
	}
	cj = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cj {
		goto q
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ck
	if ck != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
q:
	P = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if P == 0 {
		I = H
		goto e
	}
	cl = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cl {
		I = H
		goto e
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cm
	if cm != 0 {
		I = H
		goto e
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	I = H
	goto e
u:
	switch l2 + -3 {
	case 0:
		ad = 0
		goto G
	case 1:
		goto am
	default:
		goto Y
	}
v:
	cz = m.G1
	cA = Fn7287(m, l3, l1+l2<<2, b+80, b+64, l2, W, cz+84694)
	a = m.M
	if cA < 0 {
		goto f
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aC != 0 {
		u = aC
		goto an
	}
	cB = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < aD {
		goto ao
	}
	cC = m.G5
	*(*int32)(unsafe.Add(a, uint32(cC))) = aD + 1
ao:
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aE
	u = aE
an:
	if 2 < uint32(l2) {
		o = u
		goto b
	}
	cD = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if cD != 0 {
		goto ap
	}
	ax = l2
	goto j
w:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aB {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aB + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aa
	goto v
x:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aA {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aA + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Z
	goto w
y:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	az = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < az {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = az + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Y
	goto x
X:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ay {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ay + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = X
	goto y
ap:
	ab = l2 + 1
	if ab == 3 {
		o = u
		goto b
	}
	cE = *(*int32)(unsafe.Add(a, uint32(b+64+ab<<2)))
	if cE == 0 {
		ax = ab
		goto j
	}
	ac = l2 + 2
	if ac == 3 {
		o = u
		goto b
	}
	cF = *(*int32)(unsafe.Add(a, uint32(b+64+ac<<2)))
	if cF == 0 {
		ax = ac
		goto j
	}
	o = u
	goto b
G:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aG {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aG + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aH {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aH + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aI {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aI + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ag
	if ad != 0 {
		o = ad
		goto b
	}
	cG = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < aJ {
		goto ax
	}
	cH = m.G5
	*(*int32)(unsafe.Add(a, uint32(cH))) = aJ + 1
ax:
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aK
	o = aK
	goto b
am:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aF {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aF + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	ad = J
	goto G
Z:
	aL = v + 6849
	goto aa
ab:
	aM = 3
	goto ac
ad:
	aP = m.Env.PyErr_Occurred(m)
	a = m.M
	if aP == 0 {
		goto az
	}
	cR = m.G13
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = m.Env.PyErr_GivenExceptionMatches(m, aP, cS)
	a = m.M
	if cT == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
az:
	aQ = Fn7164(m, ah)
	a = m.M
	if aQ == 0 {
		goto c
	}
	g = aQ
	goto z
C:
	b5 = 0
	d = b4
	e = b5
	f = b5
	goto a
H:
	b4 = 0
	goto C
ae:
	aT = m.Env.PyErr_Occurred(m)
	a = m.M
	if aT == 0 {
		goto aA
	}
	cW = m.G13
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.Env.PyErr_GivenExceptionMatches(m, aT, cX)
	a = m.M
	if cY == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aA:
	aU = Fn7164(m, ai)
	a = m.M
	if aU == 0 {
		goto H
	}
	i = aU
	goto A
af:
	aj = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aV {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aV + 1
aB:
	aW = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aW {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aW + 1
aC:
	aX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aX {
		goto I
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aY
	if aY != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	y = aj
	aZ = b + 80
	p = ak
	a0 = 2
	goto ag
ah:
	a7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a7 == 0 {
		goto J
	}
	c3 = m.G13
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = m.Env.PyErr_GivenExceptionMatches(m, a7, c4)
	a = m.M
	if c5 != 0 {
		goto aD
	}
	d = K
	e = c
	f = 0
	goto a
J:
	a8 = Fn7164(m, al)
	a = m.M
	if a8 != 0 {
		j = a8
		goto D
	}
	d = K
	e = c
	f = 0
	goto a
aD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto J
ai:
	am = *(*int32)(unsafe.Add(a, uint32(j)+8))
	an = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < a9 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = a9 + 1
aE:
	ba = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ba {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = ba + 1
aF:
	bb = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bb {
		goto K
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bc
	if bc != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
K:
	q = an
	bd = b + 80
	A = am
	be = 2
	goto aj
ak:
	bj = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[65])))
	ap = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[67])))
	c9 = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, c8, ap, c9)
	a = m.M
	if B == 0 {
		goto aG
	}
	bk = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bk {
		k = B
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bk + 1
	k = B
L:
	dd = *(*int32)(unsafe.Add(a, uint32(k)+4))
	de = m.G27
	if dd == de {
		goto aH
	}
	br = b + 84
	C = k
	bs = -2147483647
	r = 0
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cM
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = r
	n = Fn7152(m, C, br, bs)
	a = m.M
	if r == 0 {
		goto r
	}
	bt = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bt {
		goto r
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bu
	if bu != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
r:
	bv = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bv {
		goto M
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bw
	if bw != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
M:
	if n != 0 {
		goto aJ
	}
	d = 0
	e = c
	f = h
	goto a
aG:
	bl = m.Env.PyErr_Occurred(m)
	a = m.M
	if bl == 0 {
		goto aK
	}
	da = m.G13
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = m.Env.PyErr_GivenExceptionMatches(m, bl, db)
	a = m.M
	if dc == 0 {
		d = ao
		e = c
		f = h
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aK:
	bm = Fn7164(m, ap)
	a = m.M
	if bm == 0 {
		d = ao
		e = c
		f = h
		goto a
	}
	k = bm
	goto L
aH:
	aq = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bn {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bn + 1
aL:
	bo = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bo {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bo + 1
aM:
	bp = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bp {
		goto N
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bq
	if bq != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
N:
	br = b + 80
	C = aq
	bs = 2
	r = ar
	goto aI
aJ:
	bx = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[65])))
	as = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[68])))
	dg = *(*int32)(unsafe.Add(a, uint32(as)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, df, as, dg)
	a = m.M
	if D == 0 {
		goto aN
	}
	by = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < by {
		l = D
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = by + 1
	l = D
O:
	dk = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dl = m.G27
	if dk == dl {
		goto aO
	}
	E = l
	bF = -2147483647
	bG = b + 84
	s = 0
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	F = Fn7152(m, E, bG, bF)
	a = m.M
	if s == 0 {
		goto s
	}
	bH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bH {
		goto s
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bI
	if bI != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	bJ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bJ {
		goto P
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bK
	if bK != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
P:
	if F == 0 {
		d = n
		e = c
		f = h
		goto a
	}
	dm = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dn = m.G27
	if dm == dn {
		goto aQ
	}
	G = g
	bP = b + 80 | 4
	bQ = -2147483644
	t = 0
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	bR = Fn7152(m, G, bP, bQ)
	a = m.M
	if t == 0 {
		goto t
	}
	bS = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bS {
		goto t
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bT
	if bT != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
t:
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bU {
		goto Q
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bV
	if bV != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Q:
	bW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bW {
		goto R
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bX
	if bX != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
R:
	bY = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bY {
		goto S
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bZ
	if bZ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
S:
	b0 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b0 {
		goto T
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = b1
	if b1 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
T:
	b2 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b2 {
		goto U
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = b3
	if b3 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
U:
	if bR != 0 {
		H = bR
		goto al
	}
	goto c
aN:
	bz = m.Env.PyErr_Occurred(m)
	a = m.M
	if bz == 0 {
		goto aS
	}
	dh = m.G13
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_GivenExceptionMatches(m, bz, di)
	a = m.M
	if dj == 0 {
		d = n
		e = c
		f = h
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aS:
	bA = Fn7164(m, as)
	a = m.M
	if bA == 0 {
		d = n
		e = c
		f = h
		goto a
	}
	l = bA
	goto O
aO:
	at = *(*int32)(unsafe.Add(a, uint32(l)+8))
	au = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bB {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bB + 1
aT:
	bC = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bC {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bC + 1
aU:
	bD = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bD {
		goto V
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bE
	if bE != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
V:
	E = at
	bF = 2
	bG = b + 80
	s = au
	goto aP
aQ:
	av = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bL {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bL + 1
aV:
	bM = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bM {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bM + 1
aW:
	bN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bN {
		goto W
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bO
	if bO != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
W:
	G = av
	bP = b + 80
	bQ = 5
	t = aw
	goto aR
}
func Fn7343(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ay, cm, b, cn, ad, ae, az, co, cp, v, N, cq, cr, cs, O, aA int32
	var c, ct, aB, aC, aD, P, cu, cv, cw, aE, aF, Q, cx, af, w, cy int32
	var aG, ag, aH, ah, aI, cz, z, l, n, aJ, cA, aK, aL, cB, cC, i int32
	var aM, aN, cD, cE, cF, cG, aO, aP, aQ, aR, ai, aS, aT, cH, cI, cJ int32
	var cK, cL, cM, cN, o, aU, cO, cP, cQ, aV, aW, aj, cR, cS, cT, aX int32
	var aY, aZ, a0, a1, a2, a3, a4, cU, ak, cV, E, a5, a6, cW, cX, cY int32
	var a7, al, a8, x, cZ, a9, c0, ba, c1, c2, k, bb, bc, am, c3, c4 int32
	var R, an, bd, be, bf, bg, bh, F, bi, bj, c5, c6, c7, S, bk, bl int32
	var ao, bm, bn, bo, bp, bq, p, c8, c9, da, db, br, bs, bt, bu, bv int32
	var bw, bx, by, ap, dc, dd, A, aq, de, df, G, bz, bA, H, bB, bC int32
	var bD, bE, T, U, bF, bG, j, q, bH, dg, y, u, dh, bI, di, dj int32
	var dk, dl, dm, ar, bJ, bK, as, dn, bL, at, bM, do, dp, au, V, dq int32
	var av, dr, I, bN, bO, ds, dt, du, bP, h, dv, bQ, dw, bR, aw, dx int32
	var dy, bS, dz, dA, dB, dC, bT, J, bU, bV, B, ax, bW, bX, d, e int32
	var bY, W, bZ, b0, b1, b2, b3, b4, b5, b6, b7, f, g, K, X, b8 int32
	var b9, r, s, C, Y, ca, cb, Z, cc, cd, ce, cf, cg, ch, ci, t int32
	var aa, cj, ck, cl, L int32
	var dD int64
	var dE, dF, dG, ab, dH, dI, dJ, ac, D float64
	_, _, _ = cs, cw, cL
	ay = 0
	cm = m.G0
	b = cm - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ay
	cn = m.G1
	dD = *(*int64)(unsafe.Add(a, uint32(cn)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dD
	if l3 == ay {
		goto v
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ad < 0 {
		goto c
	}
	if ad == 0 {
		goto v
	}
	switch l2 {
	case 0:
		goto w
	case 1:
		goto U
	default:
	}
V:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = P + 84345
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = P + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = P + 122704
	cu = m.G10
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = m.Env.PyErr_Format(m, cv, P+122245, b+16)
	a = m.M
c:
	cl = m.G1
	Fn7159(m, cl+84294, 382, cl+2508)
	a = m.M
	L = 0
g:
	m.G0 = b + 96
	return L
d:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aa == 0 {
		L = t
		goto g
	}
	cj = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cj {
		L = t
		goto g
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ck
	if ck != 0 {
		L = t
		goto g
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	L = t
	goto g
W:
	Q = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cx = *(*int32)(unsafe.Add(a, uint32(Q)+92))
	af = cx
X:
	w = *(*int32)(unsafe.Add(a, uint32(af)))
	if w == 0 {
		goto Y
	}
	cy = m.G5
	if w != cy {
		goto Z
	}
Y:
	aG = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if aG != 0 {
		af = aG
		goto X
	}
	ag = 0
	z = ag
	l = ag
	n = ag
aa:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+87)))
	if cA&16 == 0 {
		aj = aJ
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aK {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aK + 1
ab:
	aL = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	i = m.Env.PyObject_VectorcallMethod(m, cC, b+72, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = i
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aM {
		goto y
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	if aN != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	if i != 0 {
		goto ac
	}
	j = 397
e:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = q
	bH = *(*int32)(unsafe.Add(a, uint32(Q)+88))
	dg = m.G17
	if bH == q {
		d = q
		e = j
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	u = *(*int32)(unsafe.Add(a, uint32(dg)))
	if y == u {
		goto i
	}
	dh = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(dh)+84))
	if bI&67108864 == 0 {
		goto ad
	}
	di = Fn7301(m, y, u)
	a = m.M
	au = di
z:
	if au == 0 {
		d = q
		e = j
		goto a
	}
i:
	V = m.G1
	Fn7159(m, V+84294, j, V+2508)
	a = m.M
	Fn7298(m, Q, b+92, b+88, b+84)
	a = m.M
	dq = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[65])))
	av = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[72])))
	dr = *(*int32)(unsafe.Add(a, uint32(av)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, dq, av, dr)
	a = m.M
	if I == 0 {
		goto ae
	}
	bN = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bN {
		h = I
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bN + 1
	h = I
A:
	dv = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[73])))
	dw = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(dw)+64))
	if bR == 0 {
		goto af
	}
	aw = 402
	dx = m.G1
	dy = m.Env.Py_EnterRecursiveCall(m, dx+12537)
	a = m.M
	if dy == 0 {
		goto ag
	}
	d = h
	e = aw
a:
	bY = *(*int32)(unsafe.Add(a, uint32(Q)+92))
	W = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = z
	if W == 0 {
		goto j
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bZ {
		goto j
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = b0
	if b0 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
j:
	if l == 0 {
		goto k
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b1 {
		goto k
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b2
	if b2 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	if n == 0 {
		f = d
		g = e
		goto b
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b3 {
		f = d
		g = e
		goto b
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b4
	if b4 != 0 {
		f = d
		g = e
		goto b
	}
	b5 = n
	b6 = d
	b7 = e
ah:
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
	f = b6
	g = b7
b:
	K = 0
	X = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if X == K {
		r = K
		s = f
		C = g
		goto f
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b8 {
		r = K
		s = f
		C = g
		goto f
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = b9
	if b9 != 0 {
		r = K
		s = f
		C = g
		goto f
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	r = K
	s = f
	C = g
f:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if Y == 0 {
		goto l
	}
	ca = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ca {
		goto l
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cb
	if cb != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
l:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if Z == 0 {
		goto m
	}
	cc = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cc {
		goto m
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cd
	if cd != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
m:
	if s == 0 {
		goto n
	}
	ce = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ce {
		goto n
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cf
	if cf != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	if r == 0 {
		goto o
	}
	cg = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cg {
		goto o
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ch
	if ch != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
o:
	ci = m.G1
	Fn7159(m, ci+84294, C, ci+2508)
	a = m.M
	t = 0
	goto d
ai:
	if v == 0 {
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aE {
		goto c
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aF
	if aF != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	ct = m.G5
	if c != ct {
		goto W
	}
	aB = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < aC {
		t = aB
		goto d
	}
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(aD))) = aC + 1
	t = aD
	goto d
v:
	if l2 != 1 {
		goto V
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aA {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aA + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = O
	c = O
	goto p
w:
	co = m.G1
	cp = Fn7287(m, l3, l1+l2<<2, b+72, b+68, l2, ad, co+84345)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if cp < 0 {
		goto ai
	}
	if l2 != 0 {
		c = v
		goto p
	}
	if v != 0 {
		c = v
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = N + 84345
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N + 122704
	cq = m.G10
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = m.Env.PyErr_Format(m, cr, N+122245, b+48)
	a = m.M
	goto c
U:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < az {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = az + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ae
	goto w
Z:
	aH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aH {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aH + 1
al:
	ah = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aI {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aI + 1
am:
	cz = m.Env.PyException_GetTraceback(m, w)
	a = m.M
	z = w
	l = ah
	n = cz
	goto aa
B:
	bF = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bF {
		j = U
		goto e
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bG
	if bG != 0 {
		j = U
		goto e
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	j = U
	goto e
q:
	if l == 0 {
		goto r
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aX {
		goto r
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aY
	if aY != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
r:
	if z == 0 {
		goto s
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aZ {
		goto s
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a0
	if a0 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
s:
	if n == 0 {
		goto t
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a1 {
		goto t
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a2
	if a2 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a3
	a4 = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[65])))
	ak = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[74])))
	cV = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, cU, ak, cV)
	a = m.M
	if E == a3 {
		goto an
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a5 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = a5 + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = E
	x = E
ap:
	cZ = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[75])))
	c0 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(c0)+72))
	if ba == 0 {
		goto aq
	}
	c1 = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, x, a9)
	a = m.M
	k = c1
ar:
	if k != 0 {
		goto as
	}
	f = 0
	g = 404
	goto b
x:
	cR = m.G25
	if aj != cR {
		goto at
	}
	dH = *(*float64)(unsafe.Add(a, uint32(c)+8))
	ac = dH
C:
	if base.F64_ne(ac, float64(-1)) != 0 {
		D = ac
		goto q
	}
	cT = m.Env.PyErr_Occurred(m)
	a = m.M
	if cT == 0 {
		D = float64(-1)
		goto q
	}
	j = 400
	goto e
ac:
	cD = m.G22
	if i == cD {
		goto D
	}
	cE = m.G21
	if i == cE {
		goto D
	}
	cF = m.G5
	if i != cF {
		goto au
	}
D:
	cG = m.G22
	aP = base.B2i32(i == cG)
av:
	aQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aQ {
		goto E
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aR
	if aR != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aP == 0 {
		aj = ai
		goto x
	}
	aS = *(*int32)(unsafe.Add(a, uint32(ai)+56))
	if aS == 0 {
		goto aw
	}
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	if aT != 0 {
		goto ax
	}
aw:
	cH = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = cH
	cI = m.G1
	cJ = m.G10
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = m.Env.PyErr_Format(m, cK, cI+64768, b)
	a = m.M
	j = 398
	goto e
au:
	aO = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= aO {
		aP = aO
		goto av
	}
	T = i
	U = 397
	goto B
ax:
	cM = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[76])))
	o = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, c, cN)
	a = m.M
	if o == 0 {
		j = 398
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cO = m.G25
	if aU != cO {
		goto ay
	}
	dE = *(*float64)(unsafe.Add(a, uint32(o)+8))
	ab = dE
F:
	if base.F64_ne(ab, float64(-1)) != 0 {
		goto G
	}
	cQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cQ == 0 {
		goto G
	}
	T = o
	U = 398
	goto B
ay:
	cP = m.G24
	if aU == cP {
		dF = m.Env.PyLong_AsDouble(m, o)
		a = m.M
		ab = dF
		goto F
	}
	dG = Fn7336(m, o)
	a = m.M
	ab = dG
	goto F
G:
	aV = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aV {
		goto H
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aW
	if aW != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	D = base.F64_div(ab, float64(100))
	goto q
at:
	cS = m.G24
	if aj == cS {
		dI = m.Env.PyLong_AsDouble(m, c)
		a = m.M
		ac = dI
		goto C
	}
	dJ = Fn7336(m, c)
	a = m.M
	ac = dJ
	goto C
an:
	a6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a6 == 0 {
		goto I
	}
	cW = m.G13
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.Env.PyErr_GivenExceptionMatches(m, a6, cX)
	a = m.M
	if cY != 0 {
		goto az
	}
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a7
	a8 = a7
aA:
	r = a8
	s = 0
	C = 404
	goto f
I:
	al = Fn7164(m, ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = al
	if al != 0 {
		x = al
		goto ap
	}
	a8 = 0
	goto aA
az:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
aq:
	c2 = m.Env.PyObject_GetAttr(m, x, a9)
	a = m.M
	k = c2
	goto ar
as:
	bb = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bb {
		goto J
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bc
	if bc != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
J:
	am = m.Env.PyFloat_FromDouble(m, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = am
	if am == 0 {
		r = k
		s = 0
		C = 404
		goto f
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c4 = m.G27
	if c3 == c4 {
		goto aB
	}
	bh = 0
	F = k
	bi = -2147483646
	bj = b + 76
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bh
	c5 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c6
	c7 = Fn7152(m, F, bj, bi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c7
	S = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if S == 0 {
		goto u
	}
	bk = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bk {
		goto u
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bl
	if bl != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	ao = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bm = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bm {
		goto K
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = bn
	if bn != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	bo = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bo {
		goto L
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bp
	if bp != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
L:
	bq = 404
	p = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if p != 0 {
		goto aD
	}
	f = 0
	g = bq
	goto b
aB:
	R = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = R
	an = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bd {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bd + 1
aE:
	be = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < be {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = be + 1
aF:
	bf = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bf {
		goto M
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bg
	if bg != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
M:
	bh = R
	F = an
	bi = 3
	bj = b + 72
	goto aC
aD:
	c8 = m.G22
	if p == c8 {
		goto N
	}
	c9 = m.G21
	if p == c9 {
		goto N
	}
	da = m.G5
	if p != da {
		goto aG
	}
N:
	db = m.G22
	bt = base.B2i32(p == db)
aH:
	bu = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bu {
		goto O
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bv
	if bv != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
O:
	if bt == 0 {
		goto aI
	}
	bw = m.G5
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < bx {
		t = bw
		goto d
	}
	by = m.G5
	*(*int32)(unsafe.Add(a, uint32(by))) = bx + 1
	t = by
	goto d
aG:
	br = 0
	bs = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if bs < br {
		f = br
		g = bq
		goto b
	}
	bt = bs
	goto aH
aI:
	if base.F64_ge(D, float64(0)) == 0 {
		goto P
	}
	if base.F64_le(D, float64(1)) == 0 {
		goto P
	}
	ap = m.Env.PyFloat_FromDouble(m, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ap
	if ap != 0 {
		t = ap
		goto d
	}
	f = 0
	g = 407
	goto b
P:
	dc = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[72])))
	A = Fn7146(m, dd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = A
	aq = 409
	if A == 0 {
		f = 0
		g = aq
		goto b
	}
	de = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[78])))
	G = Fn7198(m, A, df)
	a = m.M
	if G == 0 {
		f = 0
		g = aq
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bz {
		goto Q
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bA
	if bA != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
Q:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H
	Fn7197(m, G, H, H, H)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bB {
		f = H
		g = aq
		goto b
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bC
	bD = 409
	bE = 0
	if bC != 0 {
		f = bE
		g = bD
		goto b
	}
	b5 = G
	b6 = bE
	b7 = bD
	goto ah
ad:
	dj = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+84))
	if -1 < dk {
		goto h
	}
	if -1 < bI {
		goto h
	}
	dl = *(*int32)(unsafe.Add(a, uint32(y)+84))
	if dl&1073741824 == 0 {
		goto h
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(u)+87)))
	if dm&64 == 0 {
		goto h
	}
	ar = *(*int32)(unsafe.Add(a, uint32(y)+172))
	if ar == 0 {
		goto aJ
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	if bJ < 1 {
		d = q
		e = j
		goto a
	}
	bK = bJ
	as = ar + 16
aK:
	dn = *(*int32)(unsafe.Add(a, uint32(as)))
	if dn == u {
		goto i
	}
	bL = bK + -1
	if bL == 0 {
		d = q
		e = j
		goto a
	}
	bK = bL
	as = as + 4
	goto aK
h:
	dp = m.Env.PyErr_GivenExceptionMatches(m, y, u)
	a = m.M
	au = dp
	goto z
aJ:
	at = y
aL:
	if at == 0 {
		goto aM
	}
	bM = *(*int32)(unsafe.Add(a, uint32(at)+128))
	if bM != u {
		at = bM
		goto aL
	}
	goto i
aM:
	do = m.G15
	au = base.B2i32(u == do)
	goto z
ae:
	bO = m.Env.PyErr_Occurred(m)
	a = m.M
	if bO == 0 {
		goto R
	}
	ds = m.G13
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = m.Env.PyErr_GivenExceptionMatches(m, bO, dt)
	a = m.M
	if du != 0 {
		goto aN
	}
	d = q
	e = 402
	goto a
R:
	bP = Fn7164(m, av)
	a = m.M
	if bP != 0 {
		h = bP
		goto A
	}
	d = q
	e = 402
	goto a
aN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto R
S:
	bU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bU {
		goto T
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bV
	if bV != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
T:
	B = 0
	Fn7197(m, J, B, B, B)
	a = m.M
	ax = 402
	bW = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bW {
		d = B
		e = ax
		goto a
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bX
	if bX != 0 {
		d = B
		e = ax
		goto a
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	d = B
	e = ax
	goto a
af:
	bT = m.Env.PyObject_Call(m, h, bQ, int32(0))
	a = m.M
	if bT != 0 {
		J = bT
		goto S
	}
	d = h
	e = 402
	goto a
ag:
	bS = m.T0[bR].(func(*base.Module, int32, int32, int32) int32)(m, h, bQ, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bS != 0 {
		J = bS
		goto S
	}
	dz = m.Env.PyErr_Occurred(m)
	a = m.M
	if dz != 0 {
		d = h
		e = aw
		goto a
	}
	dA = m.G1
	dB = m.G16
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	m.Env.PyErr_SetString(m, dC, dA+50997)
	a = m.M
	d = h
	e = aw
	goto a
}
func Fn7432(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, cK, b, h, aJ, am, an, aK, aL, cL, D, ao, aM, ap, aN, E int32
	var cM, aO, aP, cN, cO, cP, aQ, aR, aq, aS, ar, ae, O, x, aT, af int32
	var aU, cQ, aV, aW, P, cR, as, cS, aX, aY, aZ, a0, a1, c, cT, cU int32
	var y, cV, cW, ag, cX, cY, Q, a2, a3, a4, at, cZ, c0, c1, a5, c2 int32
	var c3, d, R, au, a6, a7, a8, a9, c4, av, c5, S, ba, bb, c6, c7 int32
	var c8, bc, s, c9, bd, da, be, db, dc, j, bf, bg, bh, dd, aw, de int32
	var T, bi, bj, df, dg, dh, bk, n, di, dj, ax, ay, bl, bm, bn, bo int32
	var t, o, bp, bq, az, dk, dl, z, br, ah, bs, bt, bu, bv, bw, bx int32
	var by, bz, bA, bB, bC, dm, aA, dn, U, bD, bE, do, dp, dq, bF, i int32
	var bG, dr, aB, ds, V, bH, bI, dt, du, dv, bJ, F, dw, dx, aC, aD int32
	var bK, bL, bM, bN, W, bO, G, bP, bQ, bR, bS, bT, bU, bV, bW, bX int32
	var bY, bZ, H, A, b0, b1, b2, aE, b3, b4, p, dy, b5, b6, dz, aF int32
	var dA, X, b7, b8, dB, dC, dD, b9, q, ca, dE, aG, dF, Y, cb, cc int32
	var dG, dH, dI, cd, I, dJ, dK, aH, aI, ce, cf, cg, ch, Z, ci, J int32
	var cj, ck, cl, cm, cn, co, cp, cq, cr, K, L, N, cs, ct, u, v int32
	var k, ai, aj, l, cu, dL, dM, dN, cv, dO, dP, dQ, aa, dR, dS, dT int32
	var dU, r, ab, ac, cw, cx, e, f, g, cy, w, B, C, cz, cA, cB int32
	var cC, ak, cD, cE, cF, cG, cH, cI, cJ, ad int32
	_, _ = cP, cR
	al = 0
	cK = m.G0
	b = cK - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = al
	h = m.Env.PyDict_New(m)
	a = m.M
	if h == al {
		ad = al
		goto d
	}
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aJ
	if l3 == aJ {
		goto u
	}
	am = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if am <= -1 {
		goto c
	}
	if am == 0 {
		goto u
	}
	switch l2 {
	case 0:
		goto v
	case 1:
		goto aa
	default:
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 55929
	cM = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cM
	if -1 < l2 {
		goto ac
	}
	aO = E + 6849
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aO
	if -1 < l2 {
		goto ae
	}
	aP = E + 27185
af:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aP
	cN = m.G10
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_Format(m, cO, E+122245, b)
	a = m.M
c:
	cH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cH {
		goto w
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cI
	if cI != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	cJ = m.G1
	Fn7373(m, cJ+55913, 1231, cJ+3081)
	a = m.M
	ad = 0
d:
	m.G0 = b + 48
	return ad
x:
	aT = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[79])))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[80])))
	if aU < 1 {
		goto y
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(af)+16))
	if cQ != 12 {
		goto y
	}
	aV = m.G1
	aW = aU + -1
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[80]))) = aW
	P = *(*int32)(unsafe.Add(a, uint32(aV+967012+aW<<2)+908))
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(P))) = 0
	cR = m.Env.PyObject_Init(m, P, af)
	a = m.M
	m.Env.PyObject_GC_Track(m, P)
	a = m.M
	c = P
ag:
	cT = m.G5
	if x == cT {
		goto z
	}
	cU = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if cU == 0 {
		goto z
	}
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y
	cV = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cW
	ag = 1266
	cX = m.G17
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	Q = Fn7371(m, cY, b+36, -2147483647, y)
	a = m.M
	if Q == y {
		e = y
		f = c
		g = ag
		goto a
	}
	Fn7433(m, Q)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < a2 {
		e = y
		f = c
		g = ag
		goto a
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = a3
	if a3 != 0 {
		e = y
		f = c
		g = ag
		goto a
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	e = y
	f = c
	g = ag
a:
	cy = m.G1
	Fn7373(m, cy+55913, g, cy+3081)
	a = m.M
	w = e
	B = f
	C = 0
e:
	if w == 0 {
		goto i
	}
	cz = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cz {
		goto i
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cA
	if cA != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
i:
	cB = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cB {
		goto A
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cC
	if cC != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
A:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ak == 0 {
		goto j
	}
	cD = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cD {
		goto j
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cE
	if cE != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
j:
	cF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cF {
		ad = C
		goto d
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cG
	if cG != 0 {
		ad = C
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	ad = C
	goto d
f:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = O
	x = O
	goto x
k:
	*(*int32)(unsafe.Add(a, uint32(ae))) = ar + 1
	O = ae
	goto f
ah:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741824 <= aS {
		O = aq
		goto f
	}
	ar = aS
	ae = aq
	goto k
ai:
	if D == 0 {
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aQ {
		goto c
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aR
	if aR != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto c
u:
	switch l2 {
	case 0:
		goto aj
	case 1:
		goto ah
	default:
		goto ab
	}
v:
	aL = 0
	cL = Fn7424(m, l3, l1+l2<<2, b+32, h, b+28, aL, am, 1)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if cL < aL {
		goto ai
	}
	if D != 0 {
		x = D
		goto x
	}
	ao = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(ao)))
	if aM < 1073741824 {
		ar = aM
		ae = ao
		goto k
	}
	O = ao
	goto f
aa:
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aK {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aK + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = an
	goto v
aj:
	ap = m.G5
	aN = *(*int32)(unsafe.Add(a, uint32(ap)))
	if aN < 1073741824 {
		ar = aN
		ae = ap
		goto k
	}
	O = ap
	goto f
ac:
	aO = E + 6388
	goto ad
ae:
	aP = E + 122704
	goto af
y:
	as = 0
	cS = *(*int32)(unsafe.Add(a, uint32(af)+152))
	aX = m.T0[cS].(func(*base.Module, int32, int32) int32)(m, af, as)
	a = m.M
	if aX != 0 {
		c = aX
		goto ag
	}
	aY = 1231
	aZ = m.G5
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < a0 {
		e = as
		f = aZ
		g = aY
		goto a
	}
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a1))) = a0 + 1
	e = as
	f = a1
	g = aY
	goto a
z:
	a4 = 1268
	at = 0
	cZ = m.Env.PyDict_Size(m, h)
	a = m.M
	switch cZ + 1 {
	case 0:
		e = at
		f = c
		g = a4
		goto a
	default:
		p = at
	case 2:
		goto al
	}
l:
	dy = m.G5
	if x == dy {
		goto am
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b5 {
		k = p
		ai = x
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = b5 + 1
	k = p
	ai = x
m:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ai
	aj = 1278
	l = m.Env.PyDict_New(m)
	a = m.M
	if l == 0 {
		e = k
		f = c
		g = aj
		goto a
	}
	cu = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[85])))
	dM = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[86])))
	dN = m.Env.PyDict_SetItem(m, l, dL, dM)
	a = m.M
	if dN < 0 {
		goto n
	}
	cv = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[87])))
	dP = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[86])))
	dQ = m.Env.PyDict_SetItem(m, l, dO, dP)
	a = m.M
	if dQ < 0 {
		goto n
	}
	aa = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[88])))
	dS = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[89])))
	dT = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[81])))
	dU = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[90])))
	r = Fn7372(m, aa+838232, dR, c, dS, dT, dU)
	a = m.M
	if r == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(r)+76)) = l
	ab = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ab {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ab + 1
	if ab == 1073741823 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ab
	if ab != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	ac = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741824 <= ac {
		w = k
		B = c
		C = r
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ac + 1
	if ac == 1073741823 {
		w = k
		B = c
		C = r
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ac
	if ac != 0 {
		w = k
		B = c
		C = r
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	w = k
	B = c
	C = r
	goto e
b:
	e = u
	f = c
	g = v
	goto a
g:
	cs = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cs {
		u = L
		v = N
		goto b
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ct
	if ct != 0 {
		u = L
		v = N
		goto b
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	u = L
	v = N
	goto b
al:
	c0 = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[91])))
	a5 = m.Env.PyDict_GetItemWithError(m, h, c1)
	a = m.M
	if a5 != 0 {
		d = a5
		goto an
	}
	c2 = m.G5
	c3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c3 != 0 {
		e = at
		f = c
		g = a4
		goto a
	}
	d = c2
an:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < R {
		goto ao
	}
	au = R + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if R != 1073741823 {
		goto ap
	}
ao:
	a6 = m.G5
	if d == a6 {
		p = a6
		goto l
	}
B:
	a9 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[81])))
	av = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[92])))
	c5 = *(*int32)(unsafe.Add(a, uint32(av)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, c4, av, c5)
	a = m.M
	if S == 0 {
		goto aq
	}
	ba = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ba {
		s = S
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ba + 1
	s = S
C:
	c9 = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[93])))
	da = *(*int32)(unsafe.Add(a, uint32(s)+4))
	be = *(*int32)(unsafe.Add(a, uint32(da)+72))
	if be == 0 {
		goto ar
	}
	db = m.T0[be].(func(*base.Module, int32, int32) int32)(m, s, bd)
	a = m.M
	j = db
as:
	if j != 0 {
		goto at
	}
	H = 0
	A = s
h:
	b0 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b0 {
		goto D
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b1
	if b1 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
D:
	b2 = 1269
	if H == 0 {
		u = d
		v = b2
		goto b
	}
	K = H
	L = d
	N = b2
	goto g
ap:
	*(*int32)(unsafe.Add(a, uint32(d))) = R + 2
	if 1073741821 < R {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	a7 = m.G5
	if d != a7 {
		goto B
	}
	p = a7
	goto l
E:
	a8 = m.G5
	if d == a8 {
		p = a8
		goto l
	}
	goto B
p:
	u = d
	v = 1269
	goto b
aq:
	bb = m.Env.PyErr_Occurred(m)
	a = m.M
	if bb == 0 {
		goto au
	}
	c6 = m.G13
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = m.Env.PyErr_GivenExceptionMatches(m, bb, c7)
	a = m.M
	if c8 == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
au:
	bc = Fn7375(m, av)
	a = m.M
	if bc == 0 {
		goto p
	}
	s = bc
	goto C
ar:
	dc = m.Env.PyObject_GetAttr(m, s, bd)
	a = m.M
	j = dc
	goto as
q:
	u = d
	v = 1274
	goto b
F:
	aE = 1274
	b3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b3 {
		u = d
		v = aE
		goto b
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b4
	if b4 != 0 {
		u = d
		v = aE
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	u = d
	v = aE
	goto b
at:
	bf = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bf {
		goto G
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bg
	if bg != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
G:
	bh = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[81])))
	aw = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[94])))
	de = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, dd, aw, de)
	a = m.M
	if T == 0 {
		goto av
	}
	bi = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bi {
		n = T
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bi + 1
	n = T
H:
	di = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dj = m.G27
	if di == dj {
		goto aw
	}
	t = j
	o = 0
	bp = b + 32 | 4
	bq = -2147483647
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	az = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dl
	z = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[97])))
	if z == 0 {
		goto ay
	}
	br = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < br {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = br + 1
az:
	ah = m.Env.PyObject_Vectorcall(m, t, bp, bq, z)
	a = m.M
	if o == 0 {
		goto r
	}
	bs = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bs {
		goto r
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bt
	if bt != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
r:
	bu = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bu {
		goto I
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bv
	if bv != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
I:
	bw = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bw {
		goto J
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bx
	if bx != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
J:
	by = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < by {
		goto K
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bz
	if bz != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
K:
	if ah == 0 {
		goto p
	}
	bA = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bA {
		goto L
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = bB
	if bB != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
L:
	bC = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[81])))
	aA = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[82])))
	dn = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, dm, aA, dn)
	a = m.M
	if U == 0 {
		goto aA
	}
	bD = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bD {
		i = U
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bD + 1
	i = U
M:
	bG = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[81])))
	aB = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[83])))
	ds = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, dr, aB, ds)
	a = m.M
	if V == 0 {
		goto aB
	}
	bH = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bH {
		F = V
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bH + 1
	F = V
N:
	dw = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dx = m.G27
	if dw == dx {
		goto aC
	}
	W = i
	bO = b + 36
	G = 0
	bP = -2147483646
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G
	bQ = 0
	bR = Fn7371(m, W, bO, bP, bQ)
	a = m.M
	if G == bQ {
		goto s
	}
	bS = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bS {
		goto s
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bT
	if bT != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
s:
	bU = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bU {
		goto O
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bV
	if bV != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
O:
	bW = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bW {
		goto P
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bX
	if bX != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
P:
	if bR == 0 {
		goto q
	}
	k = d
	ai = bR
	goto m
av:
	bj = m.Env.PyErr_Occurred(m)
	a = m.M
	if bj == 0 {
		goto Q
	}
	df = m.G13
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = m.Env.PyErr_GivenExceptionMatches(m, bj, dg)
	a = m.M
	if dh != 0 {
		goto aE
	}
	K = j
	L = d
	N = 1271
	goto g
Q:
	bk = Fn7375(m, aw)
	a = m.M
	if bk != 0 {
		n = bk
		goto H
	}
	K = j
	L = d
	N = 1271
	goto g
aE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Q
aw:
	ax = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bl {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bl + 1
aF:
	bm = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bm {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bm + 1
aG:
	bn = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bn {
		goto R
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bo
	if bo != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
R:
	t = ax
	o = ay
	bp = b + 32
	bq = 2
	goto ax
ay:
	if o == 0 {
		H = t
		A = n
		goto h
	}
	bY = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bY {
		H = t
		A = n
		goto h
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bZ
	if bZ != 0 {
		H = t
		A = n
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	H = t
	A = n
	goto h
aA:
	bE = m.Env.PyErr_Occurred(m)
	a = m.M
	if bE == 0 {
		goto aH
	}
	do = m.G13
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = m.Env.PyErr_GivenExceptionMatches(m, bE, dp)
	a = m.M
	if dq == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aH:
	bF = Fn7375(m, aA)
	a = m.M
	if bF == 0 {
		goto q
	}
	i = bF
	goto M
aB:
	bI = m.Env.PyErr_Occurred(m)
	a = m.M
	if bI == 0 {
		goto aI
	}
	dt = m.G13
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = m.Env.PyErr_GivenExceptionMatches(m, bI, du)
	a = m.M
	if dv == 0 {
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aI:
	bJ = Fn7375(m, aB)
	a = m.M
	if bJ == 0 {
		goto F
	}
	F = bJ
	goto N
aC:
	aC = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bK {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bK + 1
aJ:
	bL = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bL {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bL + 1
aK:
	bM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bM {
		goto S
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bN
	if bN != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
S:
	W = aC
	bO = b + 32
	G = aD
	bP = 3
	goto aD
am:
	b6 = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[81])))
	aF = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[82])))
	dA = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, dz, aF, dA)
	a = m.M
	if X == 0 {
		goto aL
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b7 {
		q = X
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = b7 + 1
	q = X
T:
	ca = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[81])))
	aG = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[83])))
	dF = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, dE, aG, dF)
	a = m.M
	if Y == 0 {
		goto aM
	}
	cb = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cb {
		I = Y
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cb + 1
	I = Y
U:
	dJ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dK = m.G27
	if dJ == dK {
		goto aN
	}
	Z = q
	ci = b + 36
	J = 0
	cj = -2147483646
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J
	ck = 0
	cl = Fn7371(m, Z, ci, cj, ck)
	a = m.M
	if J == ck {
		goto t
	}
	cm = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cm {
		goto t
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cn
	if cn != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
t:
	co = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < co {
		goto V
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cp
	if cp != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
V:
	cq = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cq {
		goto W
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cr
	if cr != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
W:
	if cl != 0 {
		k = p
		ai = cl
		goto m
	}
	e = p
	f = c
	g = 1276
	goto a
aL:
	b8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b8 == 0 {
		goto X
	}
	dB = m.G13
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = m.Env.PyErr_GivenExceptionMatches(m, b8, dC)
	a = m.M
	if dD != 0 {
		goto aP
	}
	e = p
	f = c
	g = 1276
	goto a
X:
	b9 = Fn7375(m, aF)
	a = m.M
	if b9 != 0 {
		q = b9
		goto T
	}
	e = p
	f = c
	g = 1276
	goto a
aP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto X
Y:
	K = q
	L = p
	N = 1276
	goto g
aM:
	cc = m.Env.PyErr_Occurred(m)
	a = m.M
	if cc == 0 {
		goto aQ
	}
	dG = m.G13
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = m.Env.PyErr_GivenExceptionMatches(m, cc, dH)
	a = m.M
	if dI == 0 {
		goto Y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aQ:
	cd = Fn7375(m, aG)
	a = m.M
	if cd == 0 {
		goto Y
	}
	I = cd
	goto U
aN:
	aH = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(q)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ce {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = ce + 1
aR:
	cf = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < cf {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = cf + 1
aS:
	cg = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cg {
		goto Z
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ch
	if ch != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Z:
	Z = aH
	ci = b + 32
	J = aI
	cj = 3
	goto aO
n:
	cw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cw {
		e = k
		f = c
		g = aj
		goto a
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cx
	if cx != 0 {
		e = k
		f = c
		g = aj
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	e = k
	f = c
	g = aj
	goto a
}
func Fn7733(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a2, c9, b, da, ax, ay, a3, az, db, dc, A, ae, dd, de, df, af int32
	var a4, k, a5, dg, aA, dh, I, a6, di, ag, dj, dk, dl, a7, a8, a9 int32
	var ba, dm, dn, do, aB, dp, aC, J, bb, bc, bd, aD, be, dq, aE, dr int32
	var K, bf, bg, ds, dt, du, bh, l, dv, bi, dw, bj, dx, dy, h, aF int32
	var bk, bl, bm, dz, aG, dA, L, bn, bo, dB, dC, dD, bp, D, dE, dF int32
	var aH, aI, bq, br, bs, bt, N, E, bu, bv, bw, i, bx, by, bz, bA int32
	var bB, bC, bD, dG, aJ, dH, O, bE, bF, dI, dJ, dK, bG, n, dL, bH int32
	var dM, bI, dN, dO, e, bJ, aK, bK, bL, bM, dP, dQ, bN, bO, bP, ah int32
	var dR, bQ, dS, aL, ai, aj, ak, bR, c, al, P, o, p, dT, dU, bS int32
	var dV, aM, bT, aN, bU, bV, aO, aP, bW, bX, dW, dX, dY, bY, bZ, b0 int32
	var j, am, b1, b2, dZ, d0, d1, b3, d2, d3, B, b4, d4, b5, b6, b7 int32
	var b8, b9, d5, aQ, d6, Q, ca, cb, d7, d8, d9, cc, q, ea, eb, aR int32
	var aS, cd, ce, cf, cg, ch, F, R, ci, cj, ck, cl, cm, cn, co, cp int32
	var f, ec, r, cq, G, aT, d, cr, cs, ed, ee, ct, ef, eg, eh, ei int32
	var cu, cv, ej, ek, el, cw, em, en, g, cx, aU, cy, cz, eo, ep, H int32
	var cA, aV, cB, cC, cD, eq, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN int32
	var cO, cP, u, v, w, x, s, y, cQ, cR, an, ao, ap, aq, ar, cS int32
	var cT, S, T, U, V, W, X, Y, Z, cU, cV, aa, ab, as, cW, cX int32
	var cY, aW, er, cZ, aX, c0, c1, aY, c2, aZ, a0, a1, at, au, av, c3 int32
	var c4, C, c5, z, t, aw, c6, c7, c8, ac, ad int32
	var es int64
	_, _, _ = df, dl, ei
	a2 = 0
	c9 = m.G0
	b = c9 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a2
	da = m.G1
	es = *(*int64)(unsafe.Add(a, uint32(da)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = es
	if l3 == a2 {
		goto t
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ax < 0 {
		goto c
	}
	if ax == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto ag
	default:
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ag + 998
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ag + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ag + 122704
	dj = m.G10
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = m.Env.PyErr_Format(m, dk, ag+122245, b+16)
	a = m.M
c:
	c8 = m.G1
	Fn7562(m, c8+972, 993, c8+2283)
	a = m.M
	ac = 0
	ad = b
e:
	m.G0 = ad + 80
	return ac
d:
	aw = *(*int32)(unsafe.Add(a, uint32(t)+68))
	if aw == 0 {
		ac = z
		ad = t
		goto e
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < c6 {
		ac = z
		ad = t
		goto e
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = c7
	if c7 != 0 {
		ac = z
		ad = t
		goto e
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	ac = z
	ad = t
	goto e
a:
	c5 = m.G1
	Fn7562(m, c5+972, C, c5+2283)
	a = m.M
	z = 0
	t = b
	goto d
v:
	C = 998
	goto a
w:
	c3 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < c3 {
		z = at
		t = av
		goto d
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = c4
	if c4 != 0 {
		z = at
		t = av
		goto d
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	z = at
	t = av
	goto d
x:
	if a0 == 0 {
		z = aZ
		t = a1
		goto d
	}
	at = aZ
	au = a0
	av = a1
	goto w
y:
	if 1073741823 < aX {
		goto z
	}
	c2 = aX + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = c2
	if c2 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
z:
	aZ = cZ
	a0 = c0
	a1 = c1
	goto x
A:
	er = *(*int32)(unsafe.Add(a, uint32(aW)))
	cZ = 0
	aX = er
	c0 = cX
	c1 = cY
	aY = aW
	goto y
f:
	cW = m.G1
	Fn7562(m, cW+972, as, cW+2283)
	a = m.M
	if ab == 0 {
		goto ai
	}
	cX = aa
	cY = b
	aW = ab
	goto A
i:
	cU = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cU {
		aa = X
		ab = Y
		as = Z
		goto f
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cV
	if cV != 0 {
		aa = X
		ab = Y
		as = Z
		goto f
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	aa = X
	ab = Y
	as = Z
	goto f
g:
	if S == 0 {
		aa = T
		ab = U
		as = V
		goto f
	}
	W = S
	X = T
	Y = U
	Z = V
	goto i
B:
	cS = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cS {
		S = an
		T = ao
		U = aq
		V = ar
		goto g
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cT
	if cT != 0 {
		S = an
		T = ao
		U = aq
		V = ar
		goto g
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	S = an
	T = ao
	U = aq
	V = ar
	goto g
b:
	cQ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cQ {
		goto C
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cR
	if cR != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
C:
	if w == 0 {
		S = u
		T = v
		U = x
		V = y
		goto g
	}
	an = u
	ao = v
	ap = w
	aq = x
	ar = y
	goto B
D:
	u = cL
	v = cM
	w = 0
	x = cN
	s = cO
	y = cP
	goto b
E:
	ec = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[99])))
	cq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cq {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = cq + 1
aj:
	G = cp
	aT = 16
ak:
	d = *(*int32)(unsafe.Add(a, uint32(r+aT)))
	cr = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cr {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cr + 1
al:
	cs = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ed = m.G26
	if cs == ed {
		goto F
	}
	ee = m.G5
	if d == ee {
		goto F
	}
	ct = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = ct + 27570
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ef
	eg = m.G10
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = m.Env.PyErr_Format(m, eh, ct+27086, b)
	a = m.M
	u = 0
	v = G
	w = d
	x = f
	s = r
	y = 1006
	goto b
j:
	b9 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[100])))
	aQ = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[101])))
	d6 = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, d5, aQ, d6)
	a = m.M
	if Q == 0 {
		goto am
	}
	ca = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ca {
		q = Q
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ca + 1
	q = Q
G:
	ea = *(*int32)(unsafe.Add(a, uint32(q)+4))
	eb = m.G27
	if ea == eb {
		goto an
	}
	ch = b + 76
	F = 0
	R = q
	ci = -2147483647
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	cj = 0
	ck = Fn7547(m, R, ch, ci, cj)
	a = m.M
	if F == cj {
		goto k
	}
	cl = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cl {
		goto k
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cm
	if cm != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
k:
	cn = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cn {
		goto H
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = co
	if co != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
H:
	if ck != 0 {
		cp = 0
		f = ck
		goto E
	}
	C = 1004
	goto a
l:
	be = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[100])))
	aE = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[102])))
	dr = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, dq, aE, dr)
	a = m.M
	if K == 0 {
		goto ap
	}
	bf = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bf {
		l = K
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bf + 1
	l = K
I:
	dv = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[103])))
	dw = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(dw)+72))
	if bj == 0 {
		goto aq
	}
	dx = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, l, bi)
	a = m.M
	h = dx
ar:
	if h != 0 {
		goto as
	}
	aF = 0
	an = aF
	ao = aF
	ap = l
	aq = aF
	ar = 1000
	goto B
J:
	bb = k + 4
	bc = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if 1073741823 < aC {
		goto K
	}
	bd = aC + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bd
	if bd != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	if bc == J {
		aD = bb
		goto l
	}
	goto j
at:
	ba = m.Env.PyErr_Occurred(m)
	a = m.M
	if ba == 0 {
		goto au
	}
	dm = m.G13
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = m.Env.PyErr_GivenExceptionMatches(m, ba, dn)
	a = m.M
	if do == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
au:
	aB = Fn7565(m, aA)
	a = m.M
	if aB == 0 {
		goto v
	}
	dp = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = dp
	J = aB
	goto J
av:
	a9 = a6 + 1
	*(*int32)(unsafe.Add(a, uint32(I))) = a9
	aC = a9
	J = I
	goto J
aw:
	if A == 0 {
		goto c
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a7 {
		goto c
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a8
	if a8 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto c
m:
	a5 = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[100])))
	aA = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[102])))
	dh = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, dg, aA, dh)
	a = m.M
	if I == 0 {
		goto at
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if a6 < 1073741824 {
		goto av
	}
	di = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if di != I {
		goto j
	}
	aD = k + 4
	goto l
t:
	if l2 != 1 {
		goto ah
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < a4 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = a4 + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = af
	k = af
	goto m
u:
	az = 0
	db = m.G1
	dc = Fn7687(m, l3, l1+l2<<2, b+72, az, b+68, l2, ax, db+998, az)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if dc < az {
		goto aw
	}
	if l2 != 0 {
		k = A
		goto m
	}
	if A != 0 {
		k = A
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ae + 998
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ae + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ae + 122704
	dd = m.G10
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = m.Env.PyErr_Format(m, de, ae+122245, b+48)
	a = m.M
	goto c
ag:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < a3 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = a3 + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ay
	goto u
K:
	if bc != J {
		goto j
	}
	aD = bb
	goto l
ap:
	bg = m.Env.PyErr_Occurred(m)
	a = m.M
	if bg == 0 {
		goto L
	}
	ds = m.G13
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = m.Env.PyErr_GivenExceptionMatches(m, bg, dt)
	a = m.M
	if du != 0 {
		goto az
	}
	C = 1000
	goto a
L:
	bh = Fn7565(m, aE)
	a = m.M
	if bh != 0 {
		l = bh
		goto I
	}
	C = 1000
	goto a
az:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto L
aq:
	dy = m.Env.PyObject_GetAttr(m, l, bi)
	a = m.M
	h = dy
	goto ar
as:
	bk = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bk {
		goto M
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bl
	if bl != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
M:
	bm = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[100])))
	aG = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[102])))
	dA = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, dz, aG, dA)
	a = m.M
	if L == 0 {
		goto aA
	}
	bn = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bn {
		D = L
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bn + 1
	D = L
N:
	dE = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dF = m.G27
	if dE == dF {
		goto aB
	}
	N = h
	E = 0
	bu = b + 76
	bv = -2147483647
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	bw = 0
	i = Fn7547(m, N, bu, bv, bw)
	a = m.M
	if E == bw {
		goto n
	}
	bx = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bx {
		goto n
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = by
	if by != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
n:
	bz = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bz {
		goto O
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bA
	if bA != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
O:
	bB = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bB {
		goto P
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bC
	if bC != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
P:
	if i != 0 {
		goto aD
	}
	C = 1000
	goto a
Q:
	b8 = 0
	W = h
	X = b8
	Y = b8
	Z = 1000
	goto i
aA:
	bo = m.Env.PyErr_Occurred(m)
	a = m.M
	if bo == 0 {
		goto aE
	}
	dB = m.G13
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = m.Env.PyErr_GivenExceptionMatches(m, bo, dC)
	a = m.M
	if dD == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aE:
	bp = Fn7565(m, aG)
	a = m.M
	if bp == 0 {
		goto Q
	}
	D = bp
	goto N
aB:
	aH = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bq {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bq + 1
aF:
	br = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < br {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = br + 1
aG:
	bs = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bs {
		goto R
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bt
	if bt != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
R:
	N = aH
	E = aI
	bu = b + 72
	bv = 2
	goto aC
aD:
	bD = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[100])))
	aJ = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[102])))
	dH = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, dG, aJ, dH)
	a = m.M
	if O == 0 {
		goto aH
	}
	bE = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bE {
		n = O
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bE + 1
	n = O
S:
	dL = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[104])))
	dM = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(dM)+72))
	if bI == 0 {
		goto aI
	}
	dN = m.T0[bI].(func(*base.Module, int32, int32) int32)(m, n, bH)
	a = m.M
	e = dN
aJ:
	bJ = 1001
	if e != 0 {
		goto aK
	}
	aK = 0
	u = aK
	v = aK
	w = aK
	x = i
	s = n
	y = bJ
	goto b
T:
	b7 = m.G1
	Fn7562(m, b7+972, 1001, b7+2283)
	a = m.M
	cX = 0
	cY = b
	aW = i
	goto A
aH:
	bF = m.Env.PyErr_Occurred(m)
	a = m.M
	if bF == 0 {
		goto aL
	}
	dI = m.G13
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = m.Env.PyErr_GivenExceptionMatches(m, bF, dJ)
	a = m.M
	if dK == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aL:
	bG = Fn7565(m, aJ)
	a = m.M
	if bG == 0 {
		goto T
	}
	n = bG
	goto S
aI:
	dO = m.Env.PyObject_GetAttr(m, n, bH)
	a = m.M
	e = dO
	goto aJ
aK:
	bK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bK {
		goto U
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bL
	if bL != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
U:
	bM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dP = m.G28
	if bM == dP {
		goto aM
	}
	dQ = m.G29
	if bM != dQ {
		goto aN
	}
aM:
	bN = *(*int32)(unsafe.Add(a, uint32(e)))
	if bN <= 1073741823 {
		goto aO
	}
	c = e
	al = 0
	P = 0
o:
	o = 0
	p = al
p:
	if P != 0 {
		goto aP
	}
	dT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dU = m.G28
	bS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dT != dU {
		goto aQ
	}
	if bS <= p {
		goto h
	}
	dV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(dV+p<<2)))
	bT = *(*int32)(unsafe.Add(a, uint32(aM)))
	if bT < 1073741824 {
		bV = bT
		aO = aM
		goto V
	}
	aP = aM
W:
	j = aP
	am = p + 1
aR:
	if o == 0 {
		goto q
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b1 {
		goto q
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b2
	if b2 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
q:
	dZ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(dZ)+87)))
	if d0&16 == 0 {
		goto X
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aD)))
	b3 = *(*int32)(unsafe.Add(a, uint32(d1)+72))
	if b3 == 0 {
		goto X
	}
	d2 = m.T0[b3].(func(*base.Module, int32, int32) int32)(m, k, j)
	a = m.M
	B = d2
aS:
	b4 = 0
	if B != 0 {
		goto aT
	}
	u = 0
	v = j
	w = b4
	x = i
	s = c
	y = 1002
	goto b
Y:
	if 1073741823 < aL {
		c = ai
		al = aj
		P = ak
		goto o
	}
	bR = aL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bR
	if bR != 0 {
		c = ai
		al = aj
		P = ak
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = ai
	al = aj
	P = ak
	goto o
aN:
	ah = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if ah != 0 {
		goto aU
	}
	W = e
	X = 0
	Y = i
	Z = 1001
	goto i
aO:
	bO = bN + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bO
	bP = 0
	aL = bO
	ai = e
	aj = bP
	ak = bP
	goto Y
aU:
	dR = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(dR)+112))
	if bQ == 0 {
		cL = e
		cM = 0
		cN = i
		cO = ah
		cP = 1001
		goto D
	}
	dS = *(*int32)(unsafe.Add(a, uint32(e)))
	aL = dS
	ai = ah
	aj = -1
	ak = bQ
	goto Y
h:
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bZ {
		goto Z
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b0
	if b0 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Z:
	cp = o
	f = i
	goto E
aP:
	bW = m.T0[P].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if bW != 0 {
		j = bW
		am = p
		goto aR
	}
	bX = m.Env.PyErr_Occurred(m)
	a = m.M
	if bX == 0 {
		goto h
	}
	dW = m.G18
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = Fn7585(m, bX, dX)
	a = m.M
	if dY != 0 {
		goto aV
	}
	bY = 0
	u = bY
	v = o
	w = bY
	x = i
	s = c
	y = bJ
	goto b
V:
	*(*int32)(unsafe.Add(a, uint32(aO))) = bV + 1
	aP = aO
	goto W
aQ:
	if bS <= p {
		goto h
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c+16+p<<2)))
	bU = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bU {
		aP = aN
		goto W
	}
	bV = bU
	aO = aN
	goto V
aV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
X:
	d3 = m.Env.PyObject_GetAttr(m, k, j)
	a = m.M
	B = d3
	goto aS
aT:
	d4 = m.Env.PyObject_SetAttr(m, i, j, B)
	a = m.M
	if d4 == -1 {
		u = B
		v = j
		w = b4
		x = i
		s = c
		y = 1002
		goto b
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b5 {
		o = j
		p = am
		goto p
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = b6
	if b6 != 0 {
		o = j
		p = am
		goto p
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	o = j
	p = am
	goto p
am:
	cb = m.Env.PyErr_Occurred(m)
	a = m.M
	if cb == 0 {
		goto aa
	}
	d7 = m.G13
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = m.Env.PyErr_GivenExceptionMatches(m, cb, d8)
	a = m.M
	if d9 != 0 {
		goto aW
	}
	C = 1004
	goto a
aa:
	cc = Fn7565(m, aQ)
	a = m.M
	if cc != 0 {
		q = cc
		goto G
	}
	C = 1004
	goto a
aW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aa
an:
	aR = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cd = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < cd {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = cd + 1
aX:
	ce = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ce {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = ce + 1
aY:
	cf = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cf {
		goto ab
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cg
	if cg != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ab:
	ch = b + 72
	F = aS
	R = aR
	ci = 2
	goto ao
ac:
	cL = aU
	cM = d
	cN = f
	cO = r
	cP = cx
	goto D
aZ:
	cH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cH {
		goto ad
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cI
	if cI != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ad:
	cJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if cJ <= 1073741823 {
		goto a0
	}
	at = f
	au = d
	av = b
	goto w
F:
	if G == 0 {
		goto r
	}
	cu = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cu {
		goto r
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cv
	if cv != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
r:
	ej = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(ej)+87)))
	if ek&16 == 0 {
		goto ae
	}
	el = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(el)+72))
	if cw == 0 {
		goto ae
	}
	em = m.T0[cw].(func(*base.Module, int32, int32) int32)(m, f, d)
	a = m.M
	g = em
a1:
	cx = 1008
	aU = 0
	if g == aU {
		goto ac
	}
	cy = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cy {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cy + 1
a2:
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cz
	eo = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	H = m.Env.PyObject_VectorcallMethod(m, ep, b+72, int32(-2147483647), cz)
	a = m.M
	cA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cA {
		goto s
	}
	aV = cA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aV
	if aV != 0 {
		cC = aV
		goto a3
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	cB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cB {
		goto s
	}
	cC = cB
a3:
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cD
	if cD != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	if H == 0 {
		goto ac
	}
	eq = m.Env.PyObject_SetAttr(m, f, d, H)
	a = m.M
	if eq != -1 {
		goto a4
	}
	u = aU
	v = d
	w = H
	x = f
	s = r
	y = cx
	goto b
ae:
	en = m.Env.PyObject_GetAttr(m, f, d)
	a = m.M
	g = en
	goto a1
a4:
	cE = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cE {
		goto af
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cF
	if cF != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
af:
	cG = aT + 4
	if cG != 28 {
		G = d
		aT = cG
		goto ak
	}
	goto aZ
a0:
	cK = cJ + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = cK
	cZ = f
	aX = cK
	c0 = d
	c1 = b
	aY = f
	goto y
ai:
	aZ = 0
	a0 = aa
	a1 = b
	goto x
}
func Fn8255(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cQ, b, aT, cR, ag, aU, as, aV, at, aW, cS, cT, au, aX, av, aY int32
	var ah, cU, cV, cW, cX, cY, aZ, aw, ax, a0, cZ, a1, a2, ay, F, G int32
	var c0, c1, c2, c3, a3, c4, a4, z, v, c5, a5, c6, c7, o, az, c8 int32
	var L, c9, da, aA, db, dc, dd, a6, w, de, df, dg, dh, di, aB, a7 int32
	var a8, a9, dj, N, ba, bb, aC, aD, c, bc, bd, dk, dl, be, bf, bg int32
	var ai, dm, bh, d, aE, aj, bi, p, q, A, dn, do, bj, dp, aF, bk int32
	var aG, bl, bm, aH, aI, bn, bo, dq, dr, ds, bp, bq, x, dt, br, du int32
	var dv, dw, bs, aJ, r, bt, dx, bu, dy, aK, bv, bw, bx, dz, dA, dB int32
	var by, bz, bA, dC, aL, ak, bB, y, bC, dD, dE, dF, bD, bE, e, bF int32
	var bG, bH, bI, bJ, dG, dH, s, bK, bL, al, bM, bN, bO, dI, dJ, O int32
	var bP, dK, bQ, bR, f, bS, am, bT, dL, bU, bV, P, dM, dN, bW, bX int32
	var bY, bZ, B, b0, dO, Q, dP, dQ, dR, dS, dT, t, b1, b2, dU, dV int32
	var b3, dW, dX, dY, R, b4, b5, b6, b7, dZ, d0, aM, b8, u, b9, ca int32
	var d1, d2, d3, d4, cb, cc, cd, ce, cf, aN, d5, d6, S, cg, ch, T int32
	var U, V, ci, d7, d8, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, aO int32
	var n, g, h, i, j, k, l, ct, cu, cv, cw, cx, cy, W, X, Y int32
	var Z, aa, ab, ac, ad, cz, aP, aQ, aR, aS, H, I, J, K, cA, cB int32
	var C, D, E, cC, cD, cE, cF, an, cG, cH, ao, cI, cJ, ae, ap, d9 int32
	var ea, eb, aq, cK, cL, ar, cM, cN, cO, af int32
	var ec, cP int64
	_, _, _, _ = cW, dM, d0, eb
	cQ = m.G0
	b = cQ - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aT = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cR
	ec = *(*int64)(unsafe.Add(a, uint32(aT)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ec
	if l3 == 0 {
		goto z
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ag < 0 {
		goto d
	}
	if ag == 0 {
		goto z
	}
	aU = l1 + l2<<2
	switch l2 {
	case 0:
		goto Y
	case 1:
		goto A
	case 2:
		goto Z
	default:
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ah + 26799
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ah + 27185
	cU = m.G10
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = m.Env.PyErr_Format(m, cV, ah+122245, b)
	a = m.M
e:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ar == 0 {
		goto l
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cM {
		goto l
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cN
	if cN != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
l:
	cO = m.G1
	Fn8000(m, cO+26759, 1431, cO+3548)
	a = m.M
	af = 0
f:
	m.G0 = b + 80
	return af
d:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aq == 0 {
		goto e
	}
	cK = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cK {
		goto e
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cL
	if cL != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ap + 26799
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ap + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ap + 27185
	d9 = m.G10
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = m.Env.PyErr_Format(m, ea, ap+122245, b+32)
	a = m.M
	goto d
ab:
	ae = F + 2
	goto b
ac:
	ae = F + 3
	goto b
g:
	c4 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[107])))
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	c5 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(c5)+72))
	if a5 == 0 {
		goto ad
	}
	c6 = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, v, a4)
	a = m.M
	o = c6
ae:
	if o != 0 {
		goto af
	}
	az = 0
	aa = az
	ab = az
	ac = 1442
	ad = az
h:
	cz = m.G1
	Fn8000(m, cz+26759, ac, cz+3548)
	a = m.M
	aP = aa
	aQ = ab
	aR = 0
	aS = ad
ag:
	if aS == 0 {
		C = aP
		D = aQ
		E = aR
		goto m
	}
	H = aP
	I = aQ
	J = aR
	K = aS
n:
	cA = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cA {
		C = H
		D = I
		E = J
		goto m
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cB
	if cB != 0 {
		C = H
		D = I
		E = J
		goto m
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	C = H
	D = I
	E = J
m:
	if D == 0 {
		goto o
	}
	cC = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cC {
		goto o
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cD
	if cD != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
o:
	if C == 0 {
		goto p
	}
	cE = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cE {
		goto p
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cF
	if cF != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
p:
	an = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if an == 0 {
		goto q
	}
	cG = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cG {
		goto q
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cH
	if cH != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
q:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ao == 0 {
		af = E
		goto f
	}
	cI = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cI {
		af = E
		goto f
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cJ
	if cJ != 0 {
		af = E
		goto f
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	af = E
	goto f
B:
	aZ = (2 - l2) & 3
	if aZ == 0 {
		ay = l2
		goto ah
	}
	aw = l2
	ax = b + 72 + l2<<2
	a0 = aZ
ai:
	cZ = *(*int32)(unsafe.Add(a, uint32(ax)))
	if cZ == 0 {
		ae = aw
		goto b
	}
	a1 = aw + 1
	a2 = a0 + -1
	if a2 != 0 {
		aw = a1
		ax = ax + 4
		a0 = a2
		goto ai
	}
	ay = a1
ah:
	if uint32(l2+1) < 3 {
		goto g
	}
	F = ay
	G = b + 72 + ay<<2
aj:
	c0 = *(*int32)(unsafe.Add(a, uint32(G)))
	if c0 == 0 {
		ae = F
		goto b
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(G+4)))
	if c1 != 0 {
		goto ak
	}
	ae = F + 1
	goto b
Y:
	cX = m.G1
	cY = Fn8137(m, l3, aU, b+56, b+72, l2, ag, cX+26799)
	a = m.M
	if cY < 0 {
		goto d
	}
	goto B
z:
	if l2 != 2 {
		goto aa
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	aX = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < aX {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = aX + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = au
	av = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aY {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aY + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = av
	goto g
A:
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	aW = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aW {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aW + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = at
	cS = m.G1
	cT = Fn8137(m, l3, aU, b+56, b+72, l2, ag, cS+26799)
	a = m.M
	if cT < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto B
Z:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aV {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aV + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = as
	goto A
ak:
	c2 = *(*int32)(unsafe.Add(a, uint32(G+8)))
	if c2 == 0 {
		goto ab
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(G+12)))
	if c3 == 0 {
		goto ac
	}
	a3 = F + 4
	if a3 != 2 {
		F = a3
		G = G + 16
		goto aj
	}
	goto g
ad:
	c7 = m.Env.PyObject_GetAttr(m, v, a4)
	a = m.M
	o = c7
	goto ae
af:
	c8 = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[108])))
	c9 = m.G5
	if L != c9 {
		goto ap
	}
	da = m.G5
	if o != da {
		goto i
	}
	N = 1
j:
	ba = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ba {
		goto C
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bb
	if bb != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
C:
	if N != 0 {
		goto aq
	}
	aC = 0
	T = aC
	U = aC
	V = aC
r:
	ci = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ci {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ci + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	d7 = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	cj = m.Env.PyObject_VectorcallMethod(m, d8, b+56, int32(-2147483646), int32(0))
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ck {
		goto D
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cl
	if cl != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
D:
	if cj == 0 {
		goto as
	}
	aP = T
	aQ = U
	aR = cj
	aS = V
	goto ag
c:
	aa = W
	ab = X
	ac = Y
	ad = Z
	goto h
a:
	ct = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ct {
		goto E
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cu
	if cu != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
E:
	if g == 0 {
		goto s
	}
	cv = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cv {
		goto s
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cw
	if cw != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	if l == 0 {
		W = h
		X = i
		Y = j
		Z = k
		goto c
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cx {
		W = h
		X = i
		Y = j
		Z = k
		goto c
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cy
	if cy != 0 {
		W = h
		X = i
		Y = j
		Z = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	W = h
	X = i
	Y = j
	Z = k
	goto c
F:
	aO = 0
	n = cp
	g = aO
	h = aO
	i = cq
	j = cr
	k = cs
	l = aO
	goto a
G:
	cp = cm
	cq = 0
	cr = cn
	cs = co
	goto F
at:
	dj = m.Env.PyUnicode_Equal(m, o, L)
	a = m.M
	N = base.B2i32(dj != 0)
	goto j
i:
	a6 = 1442
	w = m.Env.PyObject_RichCompare(m, o, L, int32(2))
	a = m.M
	if w != 0 {
		goto au
	}
	cm = o
	cn = a6
	co = 0
	goto G
ap:
	aA = *(*int32)(unsafe.Add(a, uint32(o)+4))
	db = m.G25
	if aA == db {
		goto i
	}
	dc = m.G24
	if aA != dc {
		goto av
	}
	if o != L {
		goto i
	}
	N = 1
	goto j
av:
	dd = m.G26
	if aA != dd {
		goto i
	}
	if o != L {
		goto at
	}
	N = 1
	goto j
au:
	de = m.G22
	if w == de {
		goto H
	}
	df = m.G21
	if w == df {
		goto H
	}
	dg = m.G5
	if w != dg {
		goto aw
	}
H:
	dh = m.G22
	aB = base.B2i32(w == dh)
ax:
	a7 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a7 {
		goto I
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a8
	if a8 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
I:
	a9 = 0
	if a9 <= aB {
		N = aB
		goto j
	}
	cp = o
	cq = a9
	cr = a6
	cs = 0
	goto F
aw:
	di = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	aB = di
	goto ax
aq:
	aD = 0
	c = m.Env.PyList_New(m, aD)
	a = m.M
	if c == 0 {
		bc = 0
		aa = bc
		ab = aD
		ac = 1443
		ad = bc
		goto h
	}
	bd = *(*int32)(unsafe.Add(a, uint32(z)+4))
	dk = m.G28
	if bd == dk {
		goto ay
	}
	dl = m.G29
	if bd != dl {
		goto az
	}
ay:
	be = 0
	bf = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bf {
		d = z
		aE = be
		aj = be
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bf + 1
	bg = 0
	d = z
	aE = bg
	aj = bg
J:
	bi = 0
	p = bi
	q = bi
	A = aE
aA:
	if aj != 0 {
		goto aB
	}
	dn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	do = m.G28
	bj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dn != do {
		goto aC
	}
	if bj <= A {
		goto k
	}
	dp = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(dp+A<<2)))
	bk = *(*int32)(unsafe.Add(a, uint32(aF)))
	if bk < 1073741824 {
		bm = bk
		aH = aF
		goto K
	}
	aI = aF
L:
	e = aI
	bF = A + 1
aD:
	if q == 0 {
		goto t
	}
	bG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bG {
		goto t
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bH
	if bH != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
t:
	bI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bI {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bI + 1
aE:
	bJ = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	s = m.Env.PyObject_VectorcallMethod(m, dH, b+56, int32(-2147483646), int32(0))
	a = m.M
	bK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bK {
		goto M
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bL
	if bL != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
M:
	al = 0
	if s != 0 {
		goto aF
	}
	n = d
	g = 0
	h = p
	i = e
	j = 1445
	k = c
	l = al
	goto a
az:
	ai = m.Env.PyObject_GetIter(m, z)
	a = m.M
	if ai == 0 {
		aa = 0
		ab = aD
		ac = 1444
		ad = c
		goto h
	}
	dm = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(dm)+112))
	if bh != 0 {
		d = ai
		aE = -1
		aj = bh
		goto J
	}
	cm = ai
	cn = 1444
	co = c
	goto G
u:
	cg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cg {
		T = S
		U = e
		V = c
		goto r
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ch
	if ch != 0 {
		T = S
		U = e
		V = c
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	T = S
	U = e
	V = c
	goto r
aG:
	n = d
	g = aN
	h = f
	i = e
	j = 1460
	k = c
	l = 0
	goto a
aH:
	dz = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dA = m.G28
	if dz != dA {
		goto N
	}
	dB = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, r)
	a = m.M
	if dB == 0 {
		goto N
	}
	by = *(*int32)(unsafe.Add(a, uint32(r)))
	if by <= 1073741823 {
		goto aI
	}
	y = r
v:
	bC = 0
	dD = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[110])))
	dF = m.Env.PyDict_SetItem(m, x, dE, y)
	a = m.M
	if bC <= dF {
		goto aJ
	}
	n = x
	g = y
	h = p
	i = q
	j = aK
	k = c
	l = bC
	goto a
O:
	n = bv
	g = bw
	h = p
	i = q
	j = bx
	k = c
	l = 0
	goto a
k:
	bp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bp {
		goto P
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bq
	if bq != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
P:
	x = m.Env.PyDict_New(m)
	a = m.M
	if x != 0 {
		goto aK
	}
	aa = p
	ab = q
	ac = 1463
	ad = c
	goto h
aB:
	bn = m.T0[aj].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if bn != 0 {
		e = bn
		bF = A
		goto aD
	}
	bo = m.Env.PyErr_Occurred(m)
	a = m.M
	if bo == 0 {
		goto k
	}
	dq = m.G18
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = Fn8024(m, bo, dr)
	a = m.M
	if ds != 0 {
		goto aL
	}
	bv = d
	bw = 0
	bx = 1444
	goto O
K:
	*(*int32)(unsafe.Add(a, uint32(aH))) = bm + 1
	aI = aH
	goto L
aC:
	if bj <= A {
		goto k
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d+16+A<<2)))
	bl = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bl {
		aI = aG
		goto L
	}
	bm = bl
	aH = aG
	goto K
aL:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
aK:
	dt = m.G9
	br = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < br {
		goto aM
	}
	du = m.G9
	*(*int32)(unsafe.Add(a, uint32(du))) = br + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	dv = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[112])))
	bs = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bs
	aJ = 0
	r = m.Env.PyObject_VectorcallMethod(m, dw, b+56, int32(-2147483646), aJ)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < bt {
		goto Q
	}
	dx = m.G9
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = bu
	if bu != 0 {
		goto Q
	}
	dy = m.G9
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
Q:
	aK = 1463
	if r != 0 {
		goto aH
	}
	bv = x
	bw = aJ
	bx = aK
	goto O
R:
	if 1073741823 < aL {
		y = ak
		goto v
	}
	bB = aL + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bB
	if bB != 0 {
		y = ak
		goto v
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	y = ak
	goto v
N:
	bA = m.Env.PySequence_List(m, r)
	a = m.M
	if bA != 0 {
		goto aN
	}
	n = x
	g = aJ
	h = p
	i = q
	j = aK
	k = c
	l = r
	goto a
aI:
	bz = by + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = bz
	aL = bz
	ak = r
	goto R
aN:
	dC = *(*int32)(unsafe.Add(a, uint32(r)))
	aL = dC
	ak = bA
	goto R
aJ:
	bD = *(*int32)(unsafe.Add(a, uint32(y)))
	if !(bD <= 1073741823) {
		H = p
		I = q
		J = x
		K = c
		goto n
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bE
	if bE != 0 {
		H = p
		I = q
		J = x
		K = c
		goto n
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	H = p
	I = q
	J = x
	K = c
	goto n
aF:
	if p == 0 {
		goto w
	}
	bM = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bM {
		goto w
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bN
	if bN != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
w:
	bO = m.G5
	if s == bO {
		S = bO
		goto u
	}
	dI = *(*int32)(unsafe.Add(a, uint32(s)+4))
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(dI)+87)))
	if dJ&2 == 0 {
		goto aO
	}
	f = s
x:
	bS = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[113])))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[114])))
	if bT < 1 {
		goto S
	}
	dL = *(*int32)(unsafe.Add(a, uint32(am)+16))
	if dL != 16 {
		goto S
	}
	bU = m.G1
	bV = bT + -1
	*(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[114]))) = bV
	P = *(*int32)(unsafe.Add(a, uint32(bU+973380+bV<<2)+uint32(_consts[115])))
	cP = 0
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = cP
	*(*int64)(unsafe.Add(a, uint32(P))) = cP
	dM = m.Env.PyObject_Init(m, P, am)
	a = m.M
	m.Env.PyObject_GC_Track(m, P)
	a = m.M
	B = P
aP:
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = f
	b0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b0 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = b0 + 1
aQ:
	dO = m.G2
	Q = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[116])))
	dQ = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[117])))
	dR = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[118])))
	dS = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[119])))
	dT = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[120])))
	t = Fn8140(m, dP, dO+4370, dQ, B, dR, dS, dT)
	a = m.M
	if t == 0 {
		R = B
		goto y
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b1 {
		goto T
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = b2
	if b2 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
T:
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(t)+60)))
	dV = 1
	*(*uint8)(unsafe.Add(a, uint32(t)+60)) = uint8(dV)
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b3
	if dU == b3 {
		goto aR
	}
	dW = m.G1
	dX = m.G17
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	m.Env.PyErr_SetString(m, dY, dW+54409)
	a = m.M
	n = d
	g = t
	h = f
	i = e
	j = 1451
	k = c
	l = al
	goto a
aO:
	O = m.Env.PyList_New(m, int32(1))
	a = m.M
	if O == 0 {
		n = d
		g = 0
		h = s
		i = e
		j = 1450
		k = c
		l = al
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bP {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bP + 1
aS:
	dK = *(*int32)(unsafe.Add(a, uint32(O)+12))
	*(*int32)(unsafe.Add(a, uint32(dK))) = s
	bQ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bQ {
		f = O
		goto x
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bR
	if bR != 0 {
		f = O
		goto x
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	f = O
	goto x
aR:
	dZ = m.G5
	d0 = Fn8018(m, t, dZ, b+56)
	a = m.M
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+60)) = uint8(aM)
	b8 = 1451
	u = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if u == aM {
		n = d
		g = t
		h = f
		i = e
		j = b8
		k = c
		l = aM
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b9 {
		goto U
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ca
	if ca != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
U:
	d1 = m.G22
	if u == d1 {
		goto V
	}
	d2 = m.G21
	if u == d2 {
		goto V
	}
	d3 = m.G5
	if u != d3 {
		goto aT
	}
V:
	d4 = m.G22
	cd = base.B2i32(u == d4)
aU:
	ce = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ce {
		goto W
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cf
	if cf != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
W:
	if cd == 0 {
		S = f
		goto u
	}
	aN = 0
	d5 = m.Env.PyObject_Size(m, e)
	a = m.M
	switch d5 + 1 {
	case 0:
		n = d
		g = aN
		h = f
		i = e
		j = 1453
		k = c
		l = aN
		goto a
	default:
		S = f
		goto u
	case 2:
		goto aV
	}
y:
	b4 = 1451
	b5 = m.G1
	Fn8000(m, b5+33100, b4, b5+3548)
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b6 {
		goto X
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = b7
	if b7 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
X:
	n = d
	g = 0
	h = f
	i = e
	j = b4
	k = c
	l = al
	goto a
S:
	dN = *(*int32)(unsafe.Add(a, uint32(am)+152))
	bW = m.T0[dN].(func(*base.Module, int32, int32) int32)(m, am, 0)
	a = m.M
	if bW != 0 {
		B = bW
		goto aP
	}
	bX = m.G5
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < bY {
		R = bX
		goto y
	}
	bZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bZ))) = bY + 1
	R = bZ
	goto y
aT:
	cb = 0
	cc = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if cb <= cc {
		cd = cc
		goto aU
	}
	n = d
	g = cb
	h = f
	i = e
	j = b8
	k = c
	l = u
	goto a
aV:
	d6 = m.Env.PyList_Extend(m, c, f)
	a = m.M
	if d6 != -1 {
		p = f
		q = e
		A = bF
		goto aA
	}
	goto aG
as:
	W = T
	X = U
	Y = 1465
	Z = V
	goto c
}
func Fn8282(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cR, b, aY, cS, aj, aZ, aA, a0, aB, a1, cT, cU, aC, a2, aD, a3 int32
	var ak, cV, cW, cX, cY, cZ, a4, aE, aF, a5, c0, a6, a7, aG, u, v int32
	var c1, c2, c3, c4, a8, j, c, a9, d, ba, c5, c6, bb, c7, c8, c9 int32
	var g, aH, aI, bc, bd, da, db, be, bf, bg, al, dc, bh, dd, aJ, am int32
	var an, ao, bi, ap, e, E, n, h, de, df, bj, dg, aK, bk, aL, bl int32
	var aM, bm, aN, bn, bo, dh, di, dj, bp, bq, br, bs, dk, bt, dl, bu int32
	var dm, dn, i, bv, F, do, G, dp, dq, aO, dr, ds, dt, o, du, dv int32
	var dw, dx, dy, aP, bw, bx, by, bz, dz, H, bA, bB, bC, bD, bE, bF int32
	var I, bG, dA, dB, J, bH, bI, bJ, bK, aQ, dC, dD, w, bL, bM, bN int32
	var bO, dE, bP, bQ, bR, bS, dF, dG, bT, bU, bV, f, aq, bW, bX, bY int32
	var dH, dI, k, bZ, b0, b1, ar, dJ, dK, dL, dM, b2, b3, b4, b5, b6 int32
	var b7, dN, dO, b8, dP, dQ, dR, x, as, b9, dS, dT, p, ca, dU, dV int32
	var aR, cb, cc, cd, ce, l, cf, cg, ch, ci, cj, dW, aS, dX, dY, ck int32
	var cl, cm, aT, aU, aV, cn, co, cp, cq, K, L, N, O, P, Q, aW int32
	var cr, cs, y, z, A, B, C, aX, R, q, S, T, U, D, V, W int32
	var ct, cu, cv, cw, X, Y, Z, aa, ab, ac, cx, cy, r, s, at, au int32
	var t, cz, cA, cB, cC, cD, cE, ad, ae, cF, af, ag, cG, cH, av, cI int32
	var cJ, aw, cK, cL, ah, ax, dZ, d0, d1, ay, cM, cN, az, cO, cP, cQ int32
	var ai int32
	var d2 int64
	_, _ = cX, d1
	cR = m.G0
	b = cR - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aY = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cS
	d2 = *(*int64)(unsafe.Add(a, uint32(aY)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d2
	if l3 == 0 {
		goto z
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aj < 0 {
		goto c
	}
	if aj == 0 {
		goto z
	}
	aZ = l1 + l2<<2
	switch l2 {
	case 0:
		goto aa
	case 1:
		goto A
	case 2:
		goto ab
	default:
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ak + 76418
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ak + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ak + 27185
	cV = m.G10
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = m.Env.PyErr_Format(m, cW, ak+122245, b)
	a = m.M
d:
	az = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if az == 0 {
		goto l
	}
	cO = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cO {
		goto l
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = cP
	if cP != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
l:
	cQ = m.G1
	Fn8000(m, cQ+76378, 1948, cQ+3548)
	a = m.M
	ai = 0
e:
	m.G0 = b + 80
	return ai
c:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ay == 0 {
		goto d
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cM {
		goto d
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = cN
	if cN != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ax = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ax + 76418
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ax + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ax + 27185
	dZ = m.G10
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = m.Env.PyErr_Format(m, d0, ax+122245, b+32)
	a = m.M
	goto c
ad:
	ah = u + 2
	goto a
ae:
	ah = u + 3
	goto a
f:
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a9 = 0
	d = m.Env.PyList_New(m, a9)
	a = m.M
	if d != 0 {
		goto af
	}
	ad = 0
	ae = 1957
g:
	cF = m.G1
	Fn8000(m, cF+76378, ae, cF+3548)
	a = m.M
	af = a9
	ag = ad
ag:
	if ag == 0 {
		goto m
	}
	cG = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cG {
		goto m
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cH
	if cH != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
m:
	av = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if av == 0 {
		goto n
	}
	cI = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cI {
		goto n
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = cJ
	if cJ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
n:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aw == 0 {
		ai = af
		goto e
	}
	cK = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cK {
		ai = af
		goto e
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = cL
	if cL != 0 {
		ai = af
		goto e
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	ai = af
	goto e
B:
	a4 = (2 - l2) & 3
	if a4 == 0 {
		aG = l2
		goto ah
	}
	aE = l2
	aF = b + 56 + l2<<2
	a5 = a4
ai:
	c0 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if c0 == 0 {
		ah = aE
		goto a
	}
	a6 = aE + 1
	a7 = a5 + -1
	if a7 != 0 {
		aE = a6
		aF = aF + 4
		a5 = a7
		goto ai
	}
	aG = a6
ah:
	if uint32(l2+1) < 3 {
		goto f
	}
	u = aG
	v = b + 56 + aG<<2
aj:
	c1 = *(*int32)(unsafe.Add(a, uint32(v)))
	if c1 == 0 {
		ah = u
		goto a
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if c2 != 0 {
		goto ak
	}
	ah = u + 1
	goto a
aa:
	cY = m.G1
	cZ = Fn8137(m, l3, aZ, b+64, b+56, l2, aj, cY+76418)
	a = m.M
	if cZ < 0 {
		goto c
	}
	goto B
z:
	if l2 != 2 {
		goto ac
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < a2 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = a2 + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < a3 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = a3 + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aD
	goto f
A:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	a1 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < a1 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = a1 + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aB
	cT = m.G1
	cU = Fn8137(m, l3, aZ, b+64, b+56, l2, aj, cT+76418)
	a = m.M
	if cU < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto B
ab:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < a0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = a0 + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aA
	goto A
ak:
	c3 = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if c3 == 0 {
		goto ad
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(v+12)))
	if c4 == 0 {
		goto ae
	}
	a8 = u + 4
	if a8 != 2 {
		u = a8
		v = v + 16
		goto aj
	}
	goto f
af:
	ba = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c5 = m.G9
	c6 = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[123])))
	if ba == c5 {
		goto ap
	}
	c7 = m.G33
	if ba != c7 {
		goto aq
	}
ap:
	c8 = Fn8158(m, j, bb)
	a = m.M
	g = c8
ar:
	aH = 1959
	aI = 0
	if g != 0 {
		goto as
	}
	bc = 0
	y = bc
	z = aI
	A = bc
	B = d
	C = aH
b:
	aX = 0
	R = aX
	q = y
	S = aX
	T = z
	U = A
	D = B
	V = C
	W = aX
o:
	ct = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ct {
		goto C
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cu
	if cu != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
C:
	if q == 0 {
		goto p
	}
	cv = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cv {
		goto p
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cw
	if cw != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	if U == 0 {
		r = R
		s = S
		at = T
		au = V
		t = W
		goto q
	}
	X = R
	Y = S
	Z = T
	aa = U
	ab = V
	ac = W
D:
	cx = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cx {
		r = X
		s = Y
		at = Z
		au = ab
		t = ac
		goto q
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cy
	if cy != 0 {
		r = X
		s = Y
		at = Z
		au = ab
		t = ac
		goto q
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	r = X
	s = Y
	at = Z
	au = ab
	t = ac
q:
	if t == 0 {
		goto r
	}
	cz = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cz {
		goto r
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cA
	if cA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
r:
	if s == 0 {
		goto s
	}
	cB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cB {
		goto s
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cC
	if cC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	if r == 0 {
		goto t
	}
	cD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cD {
		goto t
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cE
	if cE != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
t:
	ad = at
	ae = au
	goto g
aq:
	c9 = m.Env.PyObject_GetItem(m, j, bb)
	a = m.M
	g = c9
	goto ar
as:
	bd = *(*int32)(unsafe.Add(a, uint32(g)+4))
	da = m.G28
	if bd == da {
		goto at
	}
	db = m.G29
	if bd != db {
		goto au
	}
at:
	be = *(*int32)(unsafe.Add(a, uint32(g)))
	if be <= 1073741823 {
		goto av
	}
	ap = 0
	e = g
	E = 0
u:
	n = ap
	h = 0
v:
	if E != 0 {
		goto aw
	}
	de = *(*int32)(unsafe.Add(a, uint32(e)+4))
	df = m.G28
	bj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if de != df {
		goto ax
	}
	if bj <= n {
		goto h
	}
	dg = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(dg+n<<2)))
	bk = *(*int32)(unsafe.Add(a, uint32(aK)))
	if bk < 1073741824 {
		aM = aK
		bm = bk
		goto E
	}
	aN = aK
F:
	f = aN
	aq = n + 1
ay:
	if h == 0 {
		goto w
	}
	bW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bW {
		goto w
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bX
	if bX != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	bY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bY {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bY + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	dH = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	k = m.Env.PyObject_VectorcallMethod(m, dI, b+64, int32(-2147483646), int32(0))
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bZ {
		goto G
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b0
	if b0 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	b1 = 1960
	ar = 0
	if k == ar {
		cm = b1
		goto H
	}
	dJ = m.G22
	if k == dJ {
		goto I
	}
	dK = m.G21
	if k == dK {
		goto I
	}
	dL = m.G5
	if k != dL {
		goto aA
	}
I:
	dM = m.G22
	b4 = base.B2i32(k == dM)
aB:
	b5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b5 {
		goto J
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b6
	if b6 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
J:
	if b4 == 0 {
		n = aq
		h = f
		goto v
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dN = m.G9
	dO = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[125])))
	if b7 == dN {
		goto aC
	}
	dP = m.G33
	if b7 != dP {
		goto aD
	}
aC:
	dQ = Fn8158(m, f, b8)
	a = m.M
	x = dQ
aE:
	as = 1958
	if x == 0 {
		cm = as
		goto H
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b9 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b9 + 1
aF:
	dS = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dS
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	dT = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[126])))
	if p == 0 {
		cn = ar
		co = x
		cp = c
		cq = as
		goto K
	}
	ca = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ca {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ca + 1
aG:
	dU = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[127])))
	aR = m.Env.PyObject_VectorcallMethod(m, dV, b+64, int32(-2147483646), p)
	a = m.M
	cb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cb {
		goto L
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cc
	if cc != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
L:
	cd = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cd {
		goto M
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ce
	if ce != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
M:
	if aR == 0 {
		aT = ar
		aU = x
		aV = as
		goto x
	}
	l = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if l != 0 {
		goto aH
	}
	cf = x
	cg = as
	ch = aR
aI:
	ci = 0
	K = f
	L = ci
	N = cf
	O = ci
	P = cg
	Q = ch
N:
	aW = 0
	cr = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cr {
		R = L
		q = N
		S = O
		T = aW
		U = e
		D = d
		V = P
		W = Q
		goto o
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cs
	if cs != 0 {
		R = L
		q = N
		S = O
		T = aW
		U = e
		D = d
		V = P
		W = Q
		goto o
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	R = L
	q = N
	S = O
	T = aW
	U = e
	D = d
	V = P
	W = Q
	goto o
O:
	if 1073741823 < aJ {
		ap = am
		e = an
		E = ao
		goto u
	}
	bi = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bi
	if bi != 0 {
		ap = am
		e = an
		E = ao
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	ap = am
	e = an
	E = ao
	goto u
au:
	al = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if al != 0 {
		goto aJ
	}
	y = g
	z = aI
	A = 0
	B = d
	C = aH
	goto b
av:
	bf = be + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = bf
	bg = 0
	aJ = bf
	am = bg
	an = g
	ao = bg
	goto O
aJ:
	dc = *(*int32)(unsafe.Add(a, uint32(al)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(dc)+112))
	if bh == 0 {
		y = g
		z = aI
		A = al
		B = d
		C = aH
		goto b
	}
	dd = *(*int32)(unsafe.Add(a, uint32(g)))
	aJ = dd
	am = -1
	an = al
	ao = bh
	goto O
K:
	K = f
	L = cn
	N = co
	O = cp
	P = cq
	Q = 0
	goto N
x:
	cn = aT
	co = aU
	cp = 0
	cq = aV
	goto K
H:
	aT = ar
	aU = 0
	aV = cm
	goto x
P:
	aT = l
	aU = 0
	aV = 1957
	goto x
aK:
	do = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[128])))
	dp = m.G5
	if G != dp {
		goto aL
	}
	dq = m.G5
	if i != dq {
		goto i
	}
	H = 1
j:
	bA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bA {
		goto Q
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bB
	if bB != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Q:
	if H == 0 {
		goto k
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bC {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bC + 1
aM:
	bD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bD {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bD + 1
aN:
	bE = 0
	bF = 1963
	I = m.Env.PyList_New(m, bE)
	a = m.M
	if I != 0 {
		goto aO
	}
	X = bE
	Y = 0
	Z = d
	aa = c
	ab = bF
	ac = j
	goto D
aP:
	bv = 1959
	F = 0
	if h != 0 {
		K = h
		L = F
		N = F
		O = F
		P = bv
		Q = F
		goto N
	}
	y = F
	z = 0
	A = e
	B = d
	C = bv
	goto b
h:
	bp = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bp {
		goto R
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bq
	if bq != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
R:
	if h == 0 {
		goto y
	}
	br = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < br {
		goto y
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bs
	if bs != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	dk = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[129])))
	dl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(dl)+72))
	if bu == 0 {
		goto aQ
	}
	dm = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, c, bt)
	a = m.M
	i = dm
aR:
	if i != 0 {
		goto aK
	}
	ad = d
	ae = 1962
	goto g
aw:
	bn = m.T0[E].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if bn != 0 {
		f = bn
		aq = n
		goto ay
	}
	bo = m.Env.PyErr_Occurred(m)
	a = m.M
	if bo == 0 {
		goto h
	}
	dh = m.G18
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = Fn8024(m, bo, di)
	a = m.M
	if dj == 0 {
		goto aP
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
E:
	*(*int32)(unsafe.Add(a, uint32(aM))) = bm + 1
	aN = aM
	goto F
ax:
	if bj <= n {
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, uint32(e+16+n<<2)))
	bl = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bl {
		aN = aL
		goto F
	}
	aM = aL
	bm = bl
	goto E
aQ:
	dn = m.Env.PyObject_GetAttr(m, c, bt)
	a = m.M
	i = dn
	goto aR
aS:
	dz = m.Env.PyUnicode_Equal(m, i, G)
	a = m.M
	H = base.B2i32(dz != 0)
	goto j
i:
	o = m.Env.PyObject_RichCompare(m, i, G, int32(2))
	a = m.M
	if o != 0 {
		goto aT
	}
	bz = 0
aU:
	y = bz
	z = d
	A = 0
	B = i
	C = 1962
	goto b
aL:
	aO = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dr = m.G25
	if aO == dr {
		goto i
	}
	ds = m.G24
	if aO != ds {
		goto aV
	}
	if i != G {
		goto i
	}
	H = 1
	goto j
aV:
	dt = m.G26
	if aO != dt {
		goto i
	}
	if i != G {
		goto aS
	}
	H = 1
	goto j
aT:
	du = m.G22
	if o == du {
		goto S
	}
	dv = m.G21
	if o == dv {
		goto S
	}
	dw = m.G5
	if o != dw {
		goto aW
	}
S:
	dx = m.G22
	aP = base.B2i32(o == dx)
aX:
	bw = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bw {
		goto T
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bx
	if bx != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
T:
	by = 0
	if by <= aP {
		H = aP
		goto j
	}
	bz = by
	goto aU
aW:
	dy = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	aP = dy
	goto aX
k:
	bS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bS {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bS + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	dF = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bT = m.Env.PyObject_VectorcallMethod(m, dG, b+64, int32(-2147483646), int32(0))
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bU {
		goto U
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bV
	if bV != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
U:
	if bT == 0 {
		goto aZ
	}
	af = bT
	ag = d
	goto ag
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	bG = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	J = m.Env.PyObject_VectorcallMethod(m, dB, b+64, int32(-2147483645), int32(0))
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bH {
		goto V
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bI
	if bI != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
V:
	bJ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bJ {
		goto W
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bK
	if bK != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
W:
	if J == 0 {
		aQ = 0
		X = aQ
		Y = aQ
		Z = d
		aa = c
		ab = bF
		ac = aQ
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J
	dC = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	w = m.Env.PyObject_VectorcallMethod(m, dD, b+64, int32(-2147483646), int32(0))
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bL {
		goto X
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bM
	if bM != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
X:
	bN = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bN {
		goto Y
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bO
	if bO != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
Y:
	if w == 0 {
		ad = d
		ae = 1963
		goto g
	}
	dE = m.Env.PyList_Extend(m, d, w)
	a = m.M
	if dE == -1 {
		bP = 0
		y = bP
		z = d
		A = bP
		B = w
		C = 1963
		goto b
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bQ {
		goto k
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bR
	if bR != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto k
aZ:
	ad = d
	ae = 1964
	goto g
aH:
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = aR
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = x
	cj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cj {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cj + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = f
	dW = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dW <= aS {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aS + 1
	dX = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(dX+aS<<2))) = l
	n = aq
	h = f
	goto v
aA:
	b2 = 0
	b3 = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if b3 < b2 {
		cf = k
		cg = b1
		ch = b2
		goto aI
	}
	b4 = b3
	goto aB
aD:
	dR = m.Env.PyObject_GetItem(m, f, b8)
	a = m.M
	x = dR
	goto aE
a1:
	dY = m.Env.PyList_Append(m, d, l)
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ck {
		goto Z
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cl
	if cl != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Z:
	if dY == 0 {
		n = aq
		h = f
		goto v
	}
	goto P
	goto P
}
func Fn8320(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a2, c8, b, c9, aC, aD, a3, da, db, y, aj, dc, dd, de, ak, a4 int32
	var d, a5, z, aE, al, df, dg, dh, a6, a7, a8, di, a9, dj, ba, dk int32
	var dl, c, R, dm, bb, dn, do, dp, dq, bc, dr, ds, bd, dt, be, bf int32
	var bg, bh, A, bi, bj, du, dv, aF, aG, bk, bl, dw, am, an, S, aH int32
	var aI, bm, bn, bo, bp, aJ, t, bq, br, bs, bt, u, h, e, i, aK int32
	var dx, v, bu, bv, bw, dy, dz, bx, by, bz, aL, dA, bA, aM, ao, f int32
	var s, B, w, dB, dC, bB, dD, aN, bC, aO, bD, bE, aP, aQ, bF, bG int32
	var dE, dF, dG, bH, bI, T, bJ, bK, bL, bM, dH, aR, dI, U, bN, bO int32
	var dJ, dK, dL, bP, j, dM, bQ, dN, bR, dO, dP, k, ap, bS, dQ, C int32
	var bT, dR, dS, V, bU, bV, bW, bX, bY, bZ, dT, dU, aS, aT, b0, b1 int32
	var b2, b3, J, W, b4, b5, aq, b6, b7, b8, b9, ca, cb, cc, cd, ce int32
	var cf, dV, cg, ch, dW, dX, x, dY, ci, dZ, cj, d0, d1, q, ck, cl int32
	var d2, cm, d3, cn, d4, d5, D, d6, co, d7, cp, d8, d9, K, ea, eb int32
	var L, X, cq, cr, aU, aV, cs, ct, E, ar, as, at, cu, ec, cv, cw int32
	var cx, cy, cz, cA, cB, Y, Z, aa, ab, ac, ad, cC, cD, cE, N, O int32
	var P, Q, aW, aX, aY, aZ, a0, au, av, aw, ax, ay, az, cF, cG, cH int32
	var cI, cJ, cK, cL, cM, cN, l, r, n, o, p, g, aA, cO, cP, cQ int32
	var cR, cS, a1, cT, cU, cV, F, G, H, I, cW, ae, af, ag, ah, cX int32
	var cY, cZ, c0, c1, c2, c3, c4, aB, c5, c6, c7, ai int32
	var ed int64
	_, _, _ = de, dh, dp
	a2 = 0
	c8 = m.G0
	b = c8 - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a2
	c9 = m.G1
	ed = *(*int64)(unsafe.Add(a, uint32(c9)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ed
	if l3 == a2 {
		goto v
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aC < 0 {
		goto c
	}
	if aC == 0 {
		goto v
	}
	switch l2 {
	case 0:
		goto w
	case 1:
		goto W
	default:
	}
X:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	al = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = al + 54954
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = al + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = al + 122704
	df = m.G10
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = m.Env.PyErr_Format(m, dg, al+122245, b+16)
	a = m.M
c:
	c7 = m.G1
	Fn8000(m, c7+54914, 2695, c7+3548)
	a = m.M
	ai = 0
e:
	m.G0 = b + 112
	return ai
x:
	if z == 0 {
		goto h
	}
	cX = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cX {
		goto h
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cY
	if cY != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	if af == 0 {
		goto i
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cZ {
		goto i
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = c0
	if c0 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
i:
	if ae == 0 {
		goto j
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < c1 {
		goto j
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = c2
	if c2 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
j:
	if ah == 0 {
		goto k
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < c3 {
		goto k
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = c4
	if c4 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
k:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aB == 0 {
		ai = ag
		goto e
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < c5 {
		ai = ag
		goto e
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = c6
	if c6 != 0 {
		ai = ag
		goto e
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	ai = ag
	goto e
a:
	cW = m.G1
	Fn8000(m, cW+54914, H, cW+3548)
	a = m.M
	ae = F
	af = G
	ag = a5
	ah = I
	goto x
Y:
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a8
	di = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[134])))
	dj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(dj)+72))
	if ba == a8 {
		goto Z
	}
	dk = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, d, a9)
	a = m.M
	c = dk
aa:
	if c != 0 {
		goto ab
	}
	R = 0
	l = R
	r = R
	n = R
	o = 2697
	p = R
	g = R
b:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aA == 0 {
		goto l
	}
	cO = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cO {
		goto l
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = cP
	if cP != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
l:
	if r == 0 {
		goto m
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cQ {
		goto m
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cR
	if cR != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	if g == 0 {
		F = l
		G = n
		H = o
		I = p
		goto a
	}
	cS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cS {
		F = l
		G = n
		H = o
		I = p
		goto a
	}
	a1 = cS + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a1
	if a1 != 0 {
		cU = a1
		goto ac
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	cT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cT {
		F = l
		G = n
		H = o
		I = p
		goto a
	}
	cU = cT
ac:
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cV
	if cV != 0 {
		F = l
		G = n
		H = o
		I = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	F = l
	G = n
	H = o
	I = p
	goto a
ad:
	if y == 0 {
		goto c
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a6 {
		goto c
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a7
	if a7 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto c
n:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a5
	z = m.Env.PyDict_New(m)
	a = m.M
	if z != 0 {
		goto Y
	}
	aE = 0
	F = aE
	G = aE
	H = 2696
	I = aE
	goto a
v:
	if l2 != 1 {
		goto X
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < a4 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = a4 + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ak
	d = ak
	goto n
w:
	da = m.G1
	db = Fn8137(m, l3, l1+l2<<2, b+80, b+76, l2, aC, da+54954)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if db < 0 {
		goto ad
	}
	if l2 != 0 {
		d = y
		goto n
	}
	if y != 0 {
		d = y
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aj + 54954
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aj + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj + 122704
	dc = m.G10
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = m.Env.PyErr_Format(m, dd, aj+122245, b+48)
	a = m.M
	goto c
W:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < a3 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = a3 + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aD
	goto w
Z:
	dl = m.Env.PyObject_GetAttr(m, d, a9)
	a = m.M
	c = dl
	goto aa
ab:
	dm = m.G5
	if c != dm {
		goto ag
	}
	bb = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bb + 22721
	dn = m.G4
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = m.Env.PyErr_Format(m, do, bb+122409, b)
	a = m.M
	dq = m.G5
	bn = 0
	bo = 2697
	bp = dq
ah:
	aJ = 0
	Y = aJ
	Z = bn
	aa = aJ
	ab = bo
	ac = aJ
	ad = bp
y:
	cC = *(*int32)(unsafe.Add(a, uint32(ad)))
	if cC <= 1073741823 {
		goto ai
	}
	l = Y
	r = Z
	n = aa
	o = ab
	p = ac
	g = 0
	goto b
z:
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
	l = cH
	r = cI
	n = cJ
	o = cK
	p = cL
	g = cM
	goto b
A:
	cF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cF {
		l = au
		r = av
		n = aw
		o = ax
		p = ay
		g = az
		goto b
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cG
	if cG != 0 {
		l = au
		r = av
		n = aw
		o = ax
		p = ay
		g = az
		goto b
	}
	cH = au
	cI = av
	cJ = aw
	cK = ax
	cL = ay
	cM = az
	cN = t
	goto z
o:
	au = aW
	av = aX
	aw = v
	ax = aY
	ay = aZ
	az = a0
	goto A
B:
	aW = h
	aX = 0
	aY = 2698
	aZ = i
	a0 = u
	goto o
d:
	aW = T
	aX = N
	aY = O
	aZ = P
	a0 = Q
	goto o
C:
	N = 0
	O = 2699
	P = f
	Q = u
	goto d
D:
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bs {
		goto E
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bt
	if bt != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
E:
	u = 0
	h = u
	e = u
	i = u
p:
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aK
	dx = Fn8157(m, t, bq, b+108, aK, b+104, br)
	a = m.M
	switch dx + 1 {
	case 0:
		au = h
		av = aK
		aw = e
		ax = 2697
		ay = i
		az = u
		goto A
	case 1:
		goto aj
	default:
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if e == 0 {
		goto q
	}
	bu = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bu {
		goto q
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bv
	if bv != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	bw = *(*int32)(unsafe.Add(a, uint32(v)+4))
	dy = m.G28
	if bw == dy {
		goto ak
	}
	dz = m.G29
	if bw != dz {
		goto al
	}
ak:
	bx = 0
	by = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < by {
		aM = bx
		ao = bx
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = by + 1
	bz = 0
	aM = bz
	ao = bz
F:
	f = i
	s = h
	B = aM
am:
	w = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ao != 0 {
		goto an
	}
	dB = *(*int32)(unsafe.Add(a, uint32(w)+4))
	dC = m.G28
	bB = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if dB != dC {
		goto ao
	}
	if bB <= B {
		goto f
	}
	dD = *(*int32)(unsafe.Add(a, uint32(w)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(dD+B<<2)))
	bC = *(*int32)(unsafe.Add(a, uint32(aN)))
	if bC < 1073741824 {
		bE = bC
		aP = aN
		goto G
	}
	aQ = aN
H:
	T = aQ
	bJ = B + 1
ap:
	if s == 0 {
		goto r
	}
	bK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bK {
		goto r
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bL
	if bL != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	bM = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[135])))
	aR = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[136])))
	dI = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, dH, aR, dI)
	a = m.M
	if U == 0 {
		goto aq
	}
	bN = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bN {
		j = U
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bN + 1
	j = U
I:
	dM = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[137])))
	dN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(dN)+72))
	if bR == 0 {
		goto ar
	}
	dO = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, d, bQ)
	a = m.M
	k = dO
as:
	ap = 2699
	if k == 0 {
		N = j
		O = ap
		P = f
		Q = u
		goto d
	}
	bS = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bS {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bS + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k
	dQ = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[138])))
	if C != 0 {
		goto au
	}
	N = j
	O = ap
	P = f
	Q = k
	goto d
J:
	t = A
	bq = 0
	br = bh
	goto D
ag:
	bc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dr = m.G9
	ds = m.G1
	if bc == dr {
		goto av
	}
	bd = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[139])))
	dt = m.G33
	if bc != dt {
		goto aw
	}
av:
	be = m.Env.PyDict_Size(m, c)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	if bf <= 1073741823 {
		goto ax
	}
	S = c
	aH = be
	aI = 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = S
	if S != 0 {
		t = S
		bq = aH
		br = aI
		goto D
	}
	bm = 0
ay:
	bn = bm
	bo = 2697
	bp = c
	goto ah
aw:
	if bd == 0 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	bh = 0
	A = m.Env.PyObject_VectorcallMethod(m, bd, b+80, int32(-2147483647), bh)
	a = m.M
	if A != 0 {
		goto aA
	}
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bi
	bm = bi
	goto ay
ax:
	bg = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bf + bg
	S = c
	aH = be
	aI = bg
	goto K
g:
	S = am
	aH = an
	aI = 0
	goto K
az:
	dw = m.Env.PyObject_GetIter(m, c)
	a = m.M
	am = dw
	an = 0
	goto g
aA:
	bj = *(*int32)(unsafe.Add(a, uint32(A)+4))
	du = m.G29
	if bj == du {
		goto J
	}
	dv = m.G28
	if bj == dv {
		goto J
	}
	aF = m.Env.PyObject_GetIter(m, A)
	a = m.M
	aG = 0
	bk = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bk {
		am = aF
		an = aG
		goto g
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bl
	if bl != 0 {
		am = aF
		an = aG
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	am = aF
	an = aG
	goto g
aj:
	cg = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cg {
		goto L
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ch
	if ch != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	dW = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[140])))
	x = Fn7987(m, dX)
	a = m.M
	if x != 0 {
		goto aB
	}
	F = h
	G = e
	H = 2702
	I = i
	goto a
aC:
	N = cf
	O = 2700
	P = aq
	Q = 0
	goto d
al:
	aL = m.Env.PyObject_GetIter(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aL
	if aL == 0 {
		goto B
	}
	dA = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(dA)+112))
	if bA == 0 {
		goto B
	}
	aM = -1
	ao = bA
	goto F
f:
	bH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bH {
		h = s
		e = v
		i = f
		goto p
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bI
	if bI != 0 {
		h = s
		e = v
		i = f
		goto p
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	h = s
	e = v
	i = f
	goto p
an:
	bF = m.T0[ao].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if bF != 0 {
		T = bF
		bJ = B
		goto ap
	}
	bG = m.Env.PyErr_Occurred(m)
	a = m.M
	if bG == 0 {
		goto f
	}
	dE = m.G18
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = Fn8024(m, bG, dF)
	a = m.M
	if dG != 0 {
		goto aD
	}
	aW = s
	aX = 0
	aY = 2698
	aZ = f
	a0 = u
	goto o
G:
	*(*int32)(unsafe.Add(a, uint32(aP))) = bE + 1
	aQ = aP
	goto H
ao:
	if bB <= B {
		goto f
	}
	aO = *(*int32)(unsafe.Add(a, uint32(w+B<<2+16)))
	bD = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bD {
		aQ = aO
		goto H
	}
	bE = bD
	aP = aO
	goto G
aD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
aq:
	bO = m.Env.PyErr_Occurred(m)
	a = m.M
	if bO == 0 {
		goto aE
	}
	dJ = m.G13
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = m.Env.PyErr_GivenExceptionMatches(m, bO, dK)
	a = m.M
	if dL == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aE:
	bP = Fn8003(m, aR)
	a = m.M
	if bP == 0 {
		goto C
	}
	j = bP
	goto I
ar:
	dP = m.Env.PyObject_GetAttr(m, d, bQ)
	a = m.M
	k = dP
	goto as
au:
	bT = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bT {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bT + 1
aF:
	dR = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[141])))
	V = m.Env.PyObject_VectorcallMethod(m, dS, b+80, int32(-2147483647), C)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bU {
		goto M
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bV
	if bV != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
M:
	bW = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bW {
		goto N
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bX
	if bX != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
N:
	bY = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bY {
		goto O
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bZ
	if bZ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
O:
	if V == 0 {
		N = j
		O = ap
		P = f
		Q = 0
		goto d
	}
	dT = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dU = m.G27
	if dT == dU {
		goto aG
	}
	J = 0
	W = j
	b4 = -2147483647
	b5 = b + 84
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	aq = Fn7993(m, W, b5, b4)
	a = m.M
	if J == 0 {
		goto s
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b6 {
		goto s
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b7
	if b7 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
s:
	b8 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b8 {
		goto P
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b9
	if b9 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
P:
	ca = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ca {
		goto Q
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cb
	if cb != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
Q:
	if aq != 0 {
		goto aI
	}
	cc = 0
	N = cc
	O = ap
	P = f
	Q = cc
	goto d
aG:
	aS = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(j)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < b0 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = b0 + 1
aJ:
	b1 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < b1 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = b1 + 1
aK:
	b2 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b2 {
		goto R
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b3
	if b3 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
R:
	J = aT
	W = aS
	b4 = 2
	b5 = b + 80
	goto aH
aI:
	if f == 0 {
		goto t
	}
	cd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cd {
		goto t
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ce
	if ce != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	cf = 0
	dV = m.Env.PyDict_SetItem(m, z, T, aq)
	a = m.M
	if cf <= dV {
		f = aq
		s = T
		B = bJ
		goto am
	}
	goto aC
aB:
	dY = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[142])))
	dZ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(dZ)+72))
	if cj == 0 {
		goto aL
	}
	d0 = m.T0[cj].(func(*base.Module, int32, int32) int32)(m, x, ci)
	a = m.M
	q = d0
aM:
	if q != 0 {
		goto aN
	}
	Y = h
	Z = 0
	aa = e
	ab = 2702
	ac = i
	ad = x
	goto y
aL:
	d1 = m.Env.PyObject_GetAttr(m, x, ci)
	a = m.M
	q = d1
	goto aM
aN:
	ck = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ck {
		goto S
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cl
	if cl != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
S:
	d2 = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[134])))
	d3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(d3)+72))
	if cn == 0 {
		goto aO
	}
	d4 = m.T0[cn].(func(*base.Module, int32, int32) int32)(m, d, cm)
	a = m.M
	D = d4
aP:
	if D != 0 {
		goto aQ
	}
	l = h
	r = q
	n = e
	o = 2703
	p = i
	g = 0
	goto b
aO:
	d5 = m.Env.PyObject_GetAttr(m, d, cm)
	a = m.M
	D = d5
	goto aP
aQ:
	d6 = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[143])))
	d7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(d7)+72))
	if cp == 0 {
		goto aR
	}
	d8 = m.T0[cp].(func(*base.Module, int32, int32) int32)(m, d, co)
	a = m.M
	K = d8
aS:
	if K != 0 {
		goto aT
	}
	Y = h
	Z = q
	aa = e
	ab = 2703
	ac = i
	ad = D
	goto y
aR:
	d9 = m.Env.PyObject_GetAttr(m, d, co)
	a = m.M
	K = d9
	goto aS
aT:
	ea = *(*int32)(unsafe.Add(a, uint32(q)+4))
	eb = m.G27
	if ea == eb {
		goto aU
	}
	E = q
	ar = 0
	as = -2147483645
	at = b + 80 | 4
u:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
	cu = Fn7993(m, E, at, as)
	a = m.M
	ec = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn7968(m, ec)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	cv = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cv {
		goto T
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cw
	if cw != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
T:
	cx = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cx {
		goto U
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cy
	if cy != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
U:
	cz = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cz {
		goto V
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cA
	if cA != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
V:
	if cu == 0 {
		goto aV
	}
	ae = h
	af = e
	ag = cu
	ah = i
	goto x
aU:
	L = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = L
	X = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cq {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = cq + 1
aW:
	cr = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cr {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cr + 1
aX:
	aU = 4
	aV = b + 80
	cs = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cs {
		E = X
		ar = L
		as = aU
		at = aV
		goto u
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ct
	if ct != 0 {
		E = X
		ar = L
		as = aU
		at = aV
		goto u
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	E = X
	ar = L
	as = aU
	at = aV
	goto u
aV:
	cB = 0
	l = h
	r = cB
	n = e
	o = 2702
	p = i
	g = cB
	goto b
ai:
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cD
	cE = 0
	if cD != 0 {
		l = Y
		r = Z
		n = aa
		o = ab
		p = ac
		g = cE
		goto b
	}
	cH = Y
	cI = Z
	cJ = aa
	cK = ab
	cL = ac
	cM = cE
	cN = ad
	goto z
}
func Fn9692(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cy, b, W, cz, J, ay, X, az, Y, aA, Z, aB, aa, aC, cA, cB int32
	var ab, aD, ac, aE, ad, aF, ae, aG, K, cC, cD, cE, cF, cG, aH, aI int32
	var af, aJ, ag, cH, aK, aL, ah, o, p, cI, cJ, cK, cL, aM, aN, aO int32
	var cM, cN, cO, cP, cQ, ai, cR, v, aP, aQ, cS, cT, cU, aR, g, aS int32
	var cV, aj, cW, w, aT, aU, cX, cY, cZ, aV, i, c0, c1, ak, al, aW int32
	var aX, aY, aZ, x, q, a0, a1, c, a2, a3, a4, a5, L, a6, c2, am int32
	var c3, y, a7, a8, c4, c5, c6, a9, j, c7, c8, an, ao, ba, bb, bc int32
	var bd, r, be, z, bf, h, bg, bh, bi, bj, ap, bk, c9, aq, da, A int32
	var bl, bm, db, dc, dd, bn, k, de, df, ar, as, bo, bp, bq, br, bs int32
	var B, s, bt, n, bu, bv, bw, bx, by, dg, at, dh, C, bz, bA, di int32
	var dj, dk, bB, l, dl, dm, au, av, bC, bD, bE, bF, D, t, bG, bH int32
	var E, bI, bJ, bK, bL, dn, do, aw, ax, bM, bN, bO, bP, F, bQ, u int32
	var bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6 int32
	var d, e, f, b7, b8, b9, ca, cb, cc, cd, ce, cf, G, N, cg, ch int32
	var O, ci, cj, P, ck, cl, Q, cm, cn, H, R, dp, dq, dr, S, co int32
	var cp, T, cq, cr, U, cs, ct, V, cu, cv, cw, I int32
	var cx, ds, dt int64
	_, _ = cE, dr
	cy = m.G0
	b = cy - 112
	m.G0 = b
	cx = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cx
	W = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cz
	ds = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dt
	if l3 == 0 {
		goto u
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto d
	}
	if J == 0 {
		goto u
	}
	ay = l1 + l2<<2
	switch l2 {
	case 0:
		goto W
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto x
	case 4:
		goto X
	default:
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 84694
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K + 27185
	cC = m.G10
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = m.Env.PyErr_Format(m, cD, K+122245, b)
	a = m.M
e:
	T = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if T == 0 {
		goto h
	}
	cq = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cq {
		goto h
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cr
	if cr != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
h:
	U = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if U == 0 {
		goto i
	}
	cs = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cs {
		goto i
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ct
	if ct != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
i:
	V = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if V == 0 {
		goto j
	}
	cu = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cu {
		goto j
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cv
	if cv != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
j:
	cw = m.G1
	Fn9512(m, cw+84676, 280, cw+2533)
	a = m.M
	I = 0
f:
	m.G0 = b + 112
	return I
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if S == 0 {
		goto e
	}
	co = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < co {
		goto e
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cp
	if cp != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R + 84694
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R + 27185
	dp = m.G10
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = m.Env.PyErr_Format(m, dq, R+122245, b+32)
	a = m.M
	goto d
Z:
	H = p + 2
	goto c
aa:
	H = p + 3
	goto c
g:
	aO = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cN = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cO = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cP = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cQ = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[147])))
	ai = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[148])))
	cR = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, cQ, ai, cR)
	a = m.M
	if v == 0 {
		goto ab
	}
	aP = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aP {
		g = v
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aP + 1
	g = v
y:
	aS = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[147])))
	aj = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[149])))
	cW = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, cV, aj, cW)
	a = m.M
	if w == 0 {
		goto ac
	}
	aT = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aT {
		i = w
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aT + 1
	i = w
z:
	c0 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c1 = m.G27
	if c0 == c1 {
		goto ad
	}
	x = i
	q = 0
	a0 = b + 84
	a1 = -2147483647
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cP
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = q
	c = Fn9505(m, x, a0, a1)
	a = m.M
	if q == 0 {
		goto k
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a2 {
		goto k
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a3
	if a3 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	a4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a4 {
		goto A
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a5
	if a5 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
A:
	L = 0
	if c == L {
		b5 = L
		goto B
	}
	a6 = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[147])))
	am = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[149])))
	c3 = *(*int32)(unsafe.Add(a, uint32(am)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, c2, am, c3)
	a = m.M
	if y == 0 {
		goto af
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a7 {
		j = y
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = a7 + 1
	j = y
C:
	c7 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c8 = m.G27
	if c7 == c8 {
		goto ag
	}
	r = 0
	be = b + 84
	z = j
	bf = -2147483647
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cO
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = r
	h = Fn9505(m, z, be, bf)
	a = m.M
	if r == 0 {
		goto l
	}
	bg = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bg {
		goto l
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bh
	if bh != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	bi = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bi {
		goto D
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bj
	if bj != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
D:
	ap = 0
	if h != 0 {
		goto ai
	}
	d = ap
	e = 0
	f = c
a:
	b7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b7 {
		goto E
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b8
	if b8 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
E:
	if f == 0 {
		goto m
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b9 {
		goto m
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ca
	if ca != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	if e == 0 {
		goto n
	}
	cb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cb {
		goto n
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cc
	if cc != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	if d == 0 {
		goto b
	}
	cd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cd {
		goto b
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ce
	if ce != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
b:
	cf = m.G1
	Fn9512(m, cf+84676, 281, cf+2533)
	a = m.M
	G = 0
aj:
	N = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if N == 0 {
		goto o
	}
	cg = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cg {
		goto o
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ch
	if ch != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
o:
	O = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if O == 0 {
		goto p
	}
	ci = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ci {
		goto p
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cj
	if cj != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
p:
	P = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if P == 0 {
		goto q
	}
	ck = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ck {
		goto q
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cl
	if cl != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
q:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Q == 0 {
		I = G
		goto f
	}
	cm = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cm {
		I = G
		goto f
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cn
	if cn != 0 {
		I = G
		goto f
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	I = G
	goto f
F:
	aH = 0
	aI = (aH - l2) & 3
	if aI == aH {
		ah = l2
		goto ak
	}
	af = b + 64 + l2<<2
	aJ = aI
	ag = l2
al:
	cH = *(*int32)(unsafe.Add(a, uint32(af)))
	if cH == 0 {
		H = ag
		goto c
	}
	aK = ag + 1
	aL = aJ + -1
	if aL != 0 {
		af = af + 4
		aJ = aL
		ag = aK
		goto al
	}
	ah = aK
ak:
	if uint32(l2+-1) < 3 {
		goto g
	}
	o = b + 64 + ah<<2
	p = ah
am:
	cI = *(*int32)(unsafe.Add(a, uint32(o)))
	if cI == 0 {
		H = p
		goto c
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if cJ != 0 {
		goto an
	}
	H = p + 1
	goto c
W:
	cF = m.G1
	cG = Fn9645(m, l3, ay, b+80, b+64, l2, J, cF+84694)
	a = m.M
	if cG < 0 {
		goto d
	}
	goto F
u:
	if l2 != 4 {
		goto Y
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aD {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aD + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aE {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aE + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aF {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aF + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aG {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aG + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ae
	goto g
v:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aC {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aC + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aa
	cA = m.G1
	cB = Fn9645(m, l3, ay, b+80, b+64, l2, J, cA+84694)
	a = m.M
	if cB < 0 {
		goto d
	}
	if 3 < uint32(l2) {
		goto g
	}
	goto F
w:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aB {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aB + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Z
	goto v
x:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aA {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aA + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Y
	goto w
X:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	az = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < az {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = az + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = X
	goto x
an:
	cK = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if cK == 0 {
		goto Z
	}
	cL = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if cL == 0 {
		goto aa
	}
	aM = 4
	aN = p + aM
	if aN != aM {
		o = o + 16
		p = aN
		goto am
	}
	goto g
ab:
	aQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aQ == 0 {
		goto aw
	}
	cS = m.G13
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_GivenExceptionMatches(m, aQ, cT)
	a = m.M
	if cU == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aw:
	aR = Fn9515(m, ai)
	a = m.M
	if aR == 0 {
		goto b
	}
	g = aR
	goto y
B:
	b6 = 0
	d = b5
	e = b6
	f = b6
	goto a
G:
	b5 = 0
	goto B
ac:
	aU = m.Env.PyErr_Occurred(m)
	a = m.M
	if aU == 0 {
		goto ax
	}
	cX = m.G13
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = m.Env.PyErr_GivenExceptionMatches(m, aU, cY)
	a = m.M
	if cZ == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ax:
	aV = Fn9515(m, aj)
	a = m.M
	if aV == 0 {
		goto G
	}
	i = aV
	goto z
ad:
	ak = *(*int32)(unsafe.Add(a, uint32(i)+8))
	al = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aW {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aW + 1
ay:
	aX = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aX {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aX + 1
az:
	aY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aY {
		goto H
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aZ
	if aZ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
H:
	x = ak
	q = al
	a0 = b + 80
	a1 = 2
	goto ae
af:
	a8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a8 == 0 {
		goto I
	}
	c4 = m.G13
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = m.Env.PyErr_GivenExceptionMatches(m, a8, c5)
	a = m.M
	if c6 != 0 {
		goto aA
	}
	d = L
	e = 0
	f = c
	goto a
I:
	a9 = Fn9515(m, am)
	a = m.M
	if a9 != 0 {
		j = a9
		goto C
	}
	d = L
	e = 0
	f = c
	goto a
aA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
ag:
	an = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ba {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = ba + 1
aB:
	bb = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bb {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bb + 1
aC:
	bc = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bc {
		goto J
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bd
	if bd != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
J:
	r = ao
	be = b + 80
	z = an
	bf = 2
	goto ah
ai:
	bk = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[147])))
	aq = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[149])))
	da = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, c9, aq, da)
	a = m.M
	if A == 0 {
		goto aD
	}
	bl = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bl {
		k = A
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bl + 1
	k = A
K:
	de = *(*int32)(unsafe.Add(a, uint32(k)+4))
	df = m.G27
	if de == df {
		goto aE
	}
	bs = b + 84
	B = k
	s = 0
	bt = -2147483647
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cN
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	n = Fn9505(m, B, bs, bt)
	a = m.M
	if s == 0 {
		goto r
	}
	bu = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bu {
		goto r
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bv
	if bv != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	bw = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bw {
		goto L
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bx
	if bx != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
L:
	if n != 0 {
		goto aG
	}
	d = 0
	e = h
	f = c
	goto a
aD:
	bm = m.Env.PyErr_Occurred(m)
	a = m.M
	if bm == 0 {
		goto aH
	}
	db = m.G13
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = m.Env.PyErr_GivenExceptionMatches(m, bm, dc)
	a = m.M
	if dd == 0 {
		d = ap
		e = h
		f = c
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aH:
	bn = Fn9515(m, aq)
	a = m.M
	if bn == 0 {
		d = ap
		e = h
		f = c
		goto a
	}
	k = bn
	goto K
aE:
	ar = *(*int32)(unsafe.Add(a, uint32(k)+8))
	as = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bo {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bo + 1
aI:
	bp = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bp {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bp + 1
aJ:
	bq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bq {
		goto M
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = br
	if br != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
M:
	bs = b + 80
	B = ar
	s = as
	bt = 2
	goto aF
aG:
	by = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[147])))
	at = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[150])))
	dh = *(*int32)(unsafe.Add(a, uint32(at)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, dg, at, dh)
	a = m.M
	if C == 0 {
		goto aK
	}
	bz = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bz {
		l = C
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bz + 1
	l = C
N:
	dl = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dm = m.G27
	if dl == dm {
		goto aL
	}
	D = l
	t = 0
	bG = b + 84
	bH = -2147483647
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cM
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	E = Fn9505(m, D, bG, bH)
	a = m.M
	if t == 0 {
		goto s
	}
	bI = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bI {
		goto s
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bJ
	if bJ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	bK = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bK {
		goto O
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bL
	if bL != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
O:
	if E == 0 {
		d = n
		e = h
		f = c
		goto a
	}
	dn = *(*int32)(unsafe.Add(a, uint32(g)+4))
	do = m.G27
	if dn == do {
		goto aN
	}
	F = g
	bQ = b + 80 | 4
	u = 0
	bR = -2147483644
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	bS = Fn9505(m, F, bQ, bR)
	a = m.M
	if u == 0 {
		goto t
	}
	bT = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bT {
		goto t
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bU
	if bU != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
t:
	bV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bV {
		goto P
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bW
	if bW != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
P:
	bX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bX {
		goto Q
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bY
	if bY != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Q:
	bZ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bZ {
		goto R
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b0
	if b0 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
R:
	b1 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b1 {
		goto S
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b2
	if b2 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
S:
	b3 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b3 {
		goto T
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = b4
	if b4 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
T:
	if bS != 0 {
		G = bS
		goto aj
	}
	goto b
aK:
	bA = m.Env.PyErr_Occurred(m)
	a = m.M
	if bA == 0 {
		goto aP
	}
	di = m.G13
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = m.Env.PyErr_GivenExceptionMatches(m, bA, dj)
	a = m.M
	if dk == 0 {
		d = n
		e = h
		f = c
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aP:
	bB = Fn9515(m, at)
	a = m.M
	if bB == 0 {
		d = n
		e = h
		f = c
		goto a
	}
	l = bB
	goto N
aL:
	au = *(*int32)(unsafe.Add(a, uint32(l)+8))
	av = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bC {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bC + 1
aQ:
	bD = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bD {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bD + 1
aR:
	bE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bE {
		goto U
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bF
	if bF != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
U:
	D = au
	t = av
	bG = b + 80
	bH = 2
	goto aM
aN:
	aw = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bM {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bM + 1
aS:
	bN = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bN {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bN + 1
aT:
	bO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bO {
		goto V
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bP
	if bP != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
V:
	F = aw
	bQ = b + 80
	u = ax
	bR = 5
	goto aO
}
func Fn9985(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, cm, b, e, ao, ap, n, aq, ar, cn, ab, ac, as, at, au, co int32
	var cp, w, av, aw, ax, ay, az, aA, aB, aC, aD, aE, S, aF, T, cq int32
	var cr, cs, c, F, U, aG, ct, cu, cv, cw, aH, cx, aI, cy, cz, f int32
	var cA, H, cB, cC, ad, cD, cE, cF, aJ, x, aK, cG, cH, cI, cJ, cK int32
	var ae, aL, aM, aN, cL, I, aO, aP, cM, aQ, cN, cO, cP, C, aR, t int32
	var aS, aT, aU, y, af, cQ, aV, cR, cS, aW, aX, aY, cT, aZ, V, a0 int32
	var a1, a2, a3, a4, a5, cU, a6, cV, a7, cW, cX, z, cY, a8, cZ, a9 int32
	var c0, c1, o, ba, bb, c2, c3, c4, c5, bc, bd, be, bf, bg, bh, bi int32
	var c6, c7, W, bj, bk, bl, bm, c8, c9, da, db, bn, dc, bo, dd, de int32
	var g, ag, ah, u, df, bp, dg, dh, bq, ai, br, di, bs, X, bt, bu int32
	var bv, bw, bx, by, Y, bz, dj, dk, dl, dm, bA, dn, bB, do, dp, h int32
	var dq, J, dr, ds, aj, dt, du, dv, bC, A, dw, dx, dy, dz, dA, ak int32
	var bD, bE, bF, dB, K, bG, bH, dC, bI, dD, dE, dF, D, bJ, p, bK int32
	var bL, v, al, dG, bM, am, dH, dI, bN, dJ, dK, dL, dM, bO, Z, bP int32
	var bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, dN, dO, dP, i int32
	var j, k, l, b2, b3, q, r, s, b4, b5, L, N, O, P, b6, b7 int32
	var d, b8, an, b9, Q, R, ca, cb, G, cc, cd, ce, cf, cg, aa, dQ int32
	var dR, dS, ch, ci, cj, ck, cl, E int32
	var dT int64
	_, _, _, _, _, _ = cs, cv, cP, dl, dF, dS
	B = 0
	cm = m.G0
	b = cm - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = B
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == B {
		E = B
		goto e
	}
	ao = 1
	if ao < l2 {
		goto W
	}
	ap = ao
X:
	n = m.Env.PyTuple_FromArray(m, l1+4, ap+-1)
	a = m.M
	if n != 0 {
		goto Y
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		E = B
		goto e
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar == 0 {
		cg = B
		goto q
	}
	E = B
e:
	m.G0 = b + 128
	return E
d:
	ch = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ch {
		goto r
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ci
	if ci != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	cj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cj {
		goto s
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ck
	if ck != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	cl = m.G1
	Fn9830(m, cl+9855, 312, cl+2063)
	a = m.M
	E = B
	goto e
t:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aa + 9915
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aa + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aa + 122704
	dQ = m.G10
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = m.Env.PyErr_Format(m, dR, aa+122245, b+96)
	a = m.M
	goto d
q:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	E = cg
	goto e
Y:
	cn = m.G1
	dT = *(*int64)(unsafe.Add(a, uint32(cn)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dT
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
	if l2 == 0 {
		goto Z
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < as {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = as + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ac
Z:
	at = 1
	if l2 < at {
		goto ab
	}
	au = at
ac:
	co = m.G1
	cp = Fn9948(m, l3, l1+l2<<2, b+120, e, b+116, au, ab, co+9915, 1)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cp < 0 {
		goto ad
	}
	if 0 < l2 {
		c = w
		goto n
	}
	av = (1 - l2) & 7
	if av == 0 {
		aA = l2
		goto ae
	}
	aw = l2
	ax = av
af:
	if w == 0 {
		goto t
	}
	ay = aw + 1
	az = ax + -1
	if az != 0 {
		aw = ay
		ax = az
		goto af
	}
	aA = ay
ae:
	if uint32(l2+6) < 7 {
		c = w
		goto n
	}
	aB = aA + -1
ag:
	if w == 0 {
		goto t
	}
	aC = aB + 8
	if aC != 0 {
		aB = aC
		goto ag
	}
	c = w
n:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	U = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if U != 0 {
		goto ah
	}
	aG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aG + 56250
	ct = m.G11
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = m.Env.PyErr_Format(m, cu, aG+61685, b+32)
	a = m.M
	d = 314
a:
	b8 = m.G1
	Fn9830(m, b8+9855, d, b8+2063)
	a = m.M
	an = 0
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if b9 == an {
		G = an
		goto o
	}
	Q = b9
	R = an
v:
	ca = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ca {
		G = R
		goto o
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cb
	if cb != 0 {
		G = R
		goto o
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	G = R
o:
	cc = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cc {
		goto w
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cd
	if cd != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
w:
	ce = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ce {
		E = G
		goto e
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cf
	if cf != 0 {
		E = G
		goto e
	}
	cg = G
	goto q
W:
	ap = l2
	goto X
u:
	if l2 < 1 {
		goto ai
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aF {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aF + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = S
	c = S
	goto n
ab:
	au = l2
	goto ac
ad:
	if w == 0 {
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aD {
		goto d
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aE
	if aE != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto d
ai:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = T + 9915
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T + 122704
	cq = m.G10
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = m.Env.PyErr_Format(m, cr, T+122245, b)
	a = m.M
	goto d
ah:
	cw = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[152])))
	cx = *(*int32)(unsafe.Add(a, uint32(U)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(cx)+72))
	if aI == 0 {
		goto ak
	}
	cy = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, U, aH)
	a = m.M
	f = cy
al:
	if f != 0 {
		goto am
	}
	d = 314
	goto a
ak:
	cz = m.Env.PyObject_GetAttr(m, U, aH)
	a = m.M
	f = cz
	goto al
am:
	cA = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[153])))
	cB = m.G5
	if H != cB {
		goto an
	}
	cC = m.G5
	if f != cC {
		goto g
	}
	I = 1
h:
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aO {
		goto x
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aP
	if aP != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	if I == 0 {
		goto i
	}
	cM = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if cM != 0 {
		goto ao
	}
	aQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aQ + 10089
	cN = m.G11
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_Format(m, cO, aQ+61685, b+80)
	a = m.M
ap:
	d = 315
	goto a
p:
	b6 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b6 {
		d = P
		goto a
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b7
	if b7 != 0 {
		d = P
		goto a
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	d = P
	goto a
j:
	if L == 0 {
		d = N
		goto a
	}
	O = L
	P = N
	goto p
c:
	b4 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b4 {
		L = r
		N = s
		goto j
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b5
	if b5 != 0 {
		L = r
		N = s
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	L = r
	N = s
	goto j
b:
	b2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b2 {
		goto y
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b3
	if b3 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	if j == 0 {
		L = k
		N = l
		goto j
	}
	q = j
	r = k
	s = l
	goto c
aq:
	cL = m.Env.PyUnicode_Equal(m, f, H)
	a = m.M
	I = base.B2i32(cL != 0)
	goto h
g:
	aJ = 314
	x = m.Env.PyObject_RichCompare(m, f, H, int32(2))
	a = m.M
	if x != 0 {
		goto ar
	}
	aK = 0
	i = f
	j = aK
	k = aK
	l = aJ
	goto b
an:
	ad = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cD = m.G25
	if ad == cD {
		goto g
	}
	cE = m.G24
	if ad != cE {
		goto as
	}
	if f != H {
		goto g
	}
	I = 1
	goto h
as:
	cF = m.G26
	if ad != cF {
		goto g
	}
	if f != H {
		goto aq
	}
	I = 1
	goto h
ar:
	cG = m.G22
	if x == cG {
		goto z
	}
	cH = m.G21
	if x == cH {
		goto z
	}
	cI = m.G5
	if x != cI {
		goto at
	}
z:
	cJ = m.G22
	ae = base.B2i32(x == cJ)
au:
	aL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aL {
		goto A
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aM
	if aM != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
A:
	aN = 0
	if aN <= ae {
		I = ae
		goto h
	}
	i = f
	j = 0
	k = aN
	l = aJ
	goto b
at:
	cK = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	ae = cK
	goto au
B:
	i = y
	j = t
	k = 0
	l = 315
	goto b
C:
	dN = m.G1
	dO = m.G16
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	m.Env.PyErr_SetString(m, dP, dN+50997)
	a = m.M
	i = bY
	j = bZ
	k = b0
	l = b1
	goto b
i:
	cU = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[154])))
	cV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(cV)+72))
	if a7 == 0 {
		goto av
	}
	cW = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, c, a6)
	a = m.M
	z = cW
aw:
	if z != 0 {
		goto ax
	}
	d = 317
	goto a
ao:
	C = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if C == 0 {
		goto ap
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aR {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aR + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = c
	t = m.Env.PyNumber_Add(m, C, n)
	a = m.M
	if t == 0 {
		aS = 0
		i = C
		j = aS
		k = aS
		l = 315
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aT {
		goto D
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aU
	if aU != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
D:
	y = m.Env.PyDict_Copy(m, e)
	a = m.M
	if y == 0 {
		q = t
		r = 0
		s = 315
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(F)+20))
	cQ = *(*int32)(unsafe.Add(a, uint32(af)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(cQ)+64))
	if aV == 0 {
		goto az
	}
	cR = m.G1
	cS = m.Env.Py_EnterRecursiveCall(m, cR+12537)
	a = m.M
	if cS != 0 {
		goto B
	}
	aW = m.T0[aV].(func(*base.Module, int32, int32, int32) int32)(m, af, t, y)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aW != 0 {
		V = aW
		goto E
	}
	aX = 0
	aY = 315
	cT = m.Env.PyErr_Occurred(m)
	a = m.M
	if cT != 0 {
		i = y
		j = t
		k = aX
		l = aY
		goto b
	}
	bY = y
	bZ = t
	b0 = aX
	b1 = aY
	goto C
E:
	a0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a0 {
		goto F
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a1
	if a1 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
F:
	a2 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a2 {
		goto G
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a3
	if a3 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
G:
	a4 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < a4 {
		goto i
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = a5
	if a5 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto i
az:
	aZ = m.Env.PyObject_Call(m, af, t, y)
	a = m.M
	if aZ == 0 {
		goto B
	}
	V = aZ
	goto E
av:
	cX = m.Env.PyObject_GetAttr(m, c, a6)
	a = m.M
	z = cX
	goto aw
ax:
	cY = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[155])))
	cZ = *(*int32)(unsafe.Add(a, uint32(z)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(cZ)+72))
	if a9 == 0 {
		goto aA
	}
	c0 = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, z, a8)
	a = m.M
	o = c0
aB:
	if o != 0 {
		goto aC
	}
	O = z
	P = 317
	goto p
aA:
	c1 = m.Env.PyObject_GetAttr(m, z, a8)
	a = m.M
	o = c1
	goto aB
aC:
	ba = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ba {
		goto H
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bb
	if bb != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
H:
	c2 = m.G22
	if o == c2 {
		goto I
	}
	c3 = m.G21
	if o == c3 {
		goto I
	}
	c4 = m.G5
	if o != c4 {
		goto aD
	}
I:
	c5 = m.G22
	be = base.B2i32(o == c5)
aE:
	bf = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bf {
		goto J
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bg
	if bg != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
J:
	if be == 0 {
		goto f
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bh {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bh + 1
aF:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bi
	c6 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	W = m.Env.PyObject_VectorcallMethod(m, c7, b+120, int32(-2147483647), bi)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bj {
		goto K
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bk
	if bk != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
K:
	if W != 0 {
		goto aG
	}
	d = 318
	goto a
aD:
	bc = 0
	bd = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if bc <= bd {
		be = bd
		goto aE
	}
	i = o
	j = 0
	k = bc
	l = 317
	goto b
f:
	Y = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if Y != 0 {
		goto aH
	}
	bz = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bz + 56250
	dj = m.G11
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = m.Env.PyErr_Format(m, dk, bz+61685, b+48)
	a = m.M
	d = 322
	goto a
aG:
	bl = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bl {
		goto L
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bm
	if bm != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
L:
	c8 = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[157])))
	da = m.Env.PyObject_HasAttrWithError(m, c, c9)
	a = m.M
	switch da + 1 {
	case 0:
		d = 319
		goto a
	case 1:
		goto f
	default:
	}
	db = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[157])))
	dc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(dc)+72))
	if bo == 0 {
		goto aI
	}
	dd = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, c, bn)
	a = m.M
	g = dd
aJ:
	if g != 0 {
		goto aK
	}
	d = 320
	goto a
aI:
	de = m.Env.PyObject_GetAttr(m, c, bn)
	a = m.M
	g = de
	goto aJ
aK:
	ag = 0
	ah = 320
	u = m.Env.PyDict_Copy(m, e)
	a = m.M
	if u == 0 {
		i = g
		j = ag
		k = 0
		l = ah
		goto b
	}
	df = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(df)+64))
	if bp == 0 {
		goto aL
	}
	dg = m.G1
	dh = m.Env.Py_EnterRecursiveCall(m, dg+12537)
	a = m.M
	if dh != 0 {
		i = g
		j = ag
		k = u
		l = ah
		goto b
	}
	bq = m.T0[bp].(func(*base.Module, int32, int32, int32) int32)(m, g, n, u)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bq != 0 {
		X = bq
		goto M
	}
	ai = 0
	br = 320
	di = m.Env.PyErr_Occurred(m)
	a = m.M
	if di == ai {
		bY = g
		bZ = ai
		b0 = u
		b1 = br
		goto C
	}
	i = g
	j = ai
	k = u
	l = br
	goto b
M:
	bt = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bt {
		goto N
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bu
	if bu != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
N:
	bv = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bv {
		goto O
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bw
	if bw != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
O:
	bx = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bx {
		goto f
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = by
	if by != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	goto f
aL:
	bs = m.Env.PyObject_Call(m, g, n, u)
	a = m.M
	if bs == 0 {
		i = g
		j = ag
		k = u
		l = ah
		goto b
	}
	X = bs
	goto M
aH:
	dm = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[152])))
	dn = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(dn)+72))
	if bB == 0 {
		goto aM
	}
	do = m.T0[bB].(func(*base.Module, int32, int32) int32)(m, Y, bA)
	a = m.M
	h = do
aN:
	if h != 0 {
		goto aO
	}
	d = 322
	goto a
aM:
	dp = m.Env.PyObject_GetAttr(m, Y, bA)
	a = m.M
	h = dp
	goto aN
aO:
	dq = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[158])))
	dr = m.G5
	if J != dr {
		goto aP
	}
	ds = m.G5
	if h != ds {
		goto k
	}
	K = 1
l:
	bG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bG {
		goto P
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bH
	if bH != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
P:
	if K == 0 {
		goto m
	}
	dC = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if dC != 0 {
		goto aQ
	}
	bI = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bI + 10089
	dD = m.G11
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = m.Env.PyErr_Format(m, dE, bI+61685, b+64)
	a = m.M
	d = 323
	goto a
aR:
	dB = m.Env.PyUnicode_Equal(m, h, J)
	a = m.M
	K = base.B2i32(dB != 0)
	goto l
k:
	bC = 322
	A = m.Env.PyObject_RichCompare(m, h, J, int32(2))
	a = m.M
	if A != 0 {
		goto aS
	}
	q = h
	r = 0
	s = bC
	goto c
aP:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dt = m.G25
	if aj == dt {
		goto k
	}
	du = m.G24
	if aj != du {
		goto aT
	}
	if h != J {
		goto k
	}
	K = 1
	goto l
aT:
	dv = m.G26
	if aj != dv {
		goto k
	}
	if h != J {
		goto aR
	}
	K = 1
	goto l
aS:
	dw = m.G22
	if A == dw {
		goto Q
	}
	dx = m.G21
	if A == dx {
		goto Q
	}
	dy = m.G5
	if A != dy {
		goto aU
	}
Q:
	dz = m.G22
	ak = base.B2i32(A == dz)
aV:
	bD = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bD {
		goto R
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bE
	if bE != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
R:
	bF = 0
	if ak < bF {
		q = h
		r = bF
		s = bC
		goto c
	}
	K = ak
	goto l
aU:
	dA = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	ak = dA
	goto aV
m:
	bV = m.G5
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < bW {
		Q = c
		R = bV
		goto v
	}
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(bX))) = bW + 1
	Q = c
	R = bX
	goto v
aQ:
	D = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if D == 0 {
		d = 323
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bJ {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bJ + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = c
	p = m.Env.PyNumber_Add(m, D, n)
	a = m.M
	if p == 0 {
		q = D
		r = 0
		s = 323
		goto c
	}
	bK = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bK {
		goto S
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bL
	if bL != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
S:
	v = m.Env.PyDict_Copy(m, e)
	a = m.M
	if v == 0 {
		O = p
		P = 323
		goto p
	}
	al = *(*int32)(unsafe.Add(a, uint32(F)+20))
	dG = *(*int32)(unsafe.Add(a, uint32(al)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(dG)+64))
	if bM == 0 {
		goto aX
	}
	am = 323
	dH = m.G1
	dI = m.Env.Py_EnterRecursiveCall(m, dH+12537)
	a = m.M
	if dI != 0 {
		q = v
		r = p
		s = am
		goto c
	}
	bN = m.T0[bM].(func(*base.Module, int32, int32, int32) int32)(m, al, p, v)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bN != 0 {
		Z = bN
		goto T
	}
	dJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dJ != 0 {
		q = v
		r = p
		s = am
		goto c
	}
	dK = m.G1
	dL = m.G16
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	m.Env.PyErr_SetString(m, dM, dK+50997)
	a = m.M
	q = v
	r = p
	s = am
	goto c
T:
	bP = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bP {
		goto U
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bQ
	if bQ != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
U:
	bR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bR {
		goto V
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bS
	if bS != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
V:
	bT = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bT {
		goto m
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bU
	if bU != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	goto m
aX:
	bO = m.Env.PyObject_Call(m, al, p, v)
	a = m.M
	if bO != 0 {
		Z = bO
		goto T
	}
	q = v
	r = p
	s = 323
	goto c
}
func Fn10595(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aJ, cu, b, aK, Y, aL, al, aM, am, aN, an, aO, cv, cw, ao, aP int32
	var ap, aQ, aq, aR, Z, cx, cy, cz, cA, cB, aS, aT, ar, as, cC, at int32
	var au, z, A, cD, cE, cF, cG, aU, aV, cH, av, g, cI, aw, cJ, E int32
	var aW, aX, cK, cL, cM, aY, j, cN, aZ, cO, a0, cP, cQ, B, ax, cR int32
	var cS, ay, az, a1, a2, a3, a4, F, C, a5, a6, a7, n, a8, a9, ba int32
	var bb, bc, bd, cT, be, cU, bf, cV, cW, h, bg, aa, bh, cX, cY, G int32
	var e, bi, aA, bj, bk, bl, cZ, c0, c1, c2, bm, bn, bo, bp, v, bq int32
	var c3, c4, c5, c6, aB, c7, br, bs, c8, aC, c9, w, D, aD, c, da int32
	var bt, db, bu, dc, dd, d, de, df, dg, dh, bv, bw, bx, di, by, dj int32
	var bz, dk, dl, i, dm, dn, do, dp, dq, bA, ab, dr, bB, k, ds, bC int32
	var dt, bD, du, dv, bE, dw, dx, dy, bF, ac, bG, bH, bI, bJ, dz, dA int32
	var bK, bL, bM, bN, bO, dB, o, aE, bP, bQ, H, I, J, K, bR, aF int32
	var l, f, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, bS int32
	var bT, bU, bV, bW, bX, dP, dQ, dR, bY, bZ, b0, b1, p, q, r, s int32
	var t, b2, aG, ad, aH, aI, b3, b4, b5, b6, x, L, N, y, O, P int32
	var Q, b7, b8, R, S, T, U, V, b9, ca, cb, cc, cd, ce, cf, cg int32
	var u, ae, ch, ci, af, cj, ck, ag, cl, cm, W, ah, dS, dT, dU, ai int32
	var cn, co, aj, cp, cq, ak, cr, cs, ct, X int32
	var dV, dW int64
	_, _ = cz, dU
	aJ = 0
	cu = m.G0
	b = cu - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	aK = m.G1
	dV = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dW
	if l3 == aJ {
		goto x
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Y < 0 {
		goto f
	}
	if Y == 0 {
		goto x
	}
	aL = l1 + l2<<2
	switch l2 {
	case 0:
		goto V
	case 1:
		goto y
	case 2:
		goto z
	case 3:
		goto W
	default:
	}
X:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Z + 12004
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z + 27185
	cx = m.G10
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = m.Env.PyErr_Format(m, cy, Z+122245, b)
	a = m.M
g:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aj == 0 {
		goto m
	}
	cp = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cp {
		goto m
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cq
	if cq != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
m:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ak == 0 {
		goto n
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cr {
		goto n
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cs
	if cs != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
n:
	ct = m.G1
	Fn10462(m, ct+11977, 119, ct+1578)
	a = m.M
	X = 0
h:
	m.G0 = b + 96
	return X
f:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ai == 0 {
		goto g
	}
	cn = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cn {
		goto g
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = co
	if co != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ah + 12004
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ah + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ah + 27185
	dS = m.G10
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = m.Env.PyErr_Format(m, dT, ah+122245, b+32)
	a = m.M
	goto f
Y:
	W = A + 2
	goto d
Z:
	W = A + 3
	goto d
aa:
	W = l2 + as
	goto d
i:
	aV = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(b)+88))
	av = *(*int32)(unsafe.Add(a, uint32(b)+84))
	g = *(*int32)(unsafe.Add(a, uint32(b)+80))
	cI = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[161])))
	aw = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[162])))
	cJ = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, cI, aw, cJ)
	a = m.M
	if E == 0 {
		goto ab
	}
	aW = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aW {
		j = E
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aW + 1
	j = E
A:
	cN = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[163])))
	cO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(cO)+72))
	if a0 == 0 {
		goto ac
	}
	cP = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, g, aZ)
	a = m.M
	B = cP
ad:
	if B != 0 {
		goto ae
	}
	ax = 0
	aG = ax
	ad = j
	aH = ax
	aI = ax
	b3 = 120
af:
	b4 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < b4 {
		goto B
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = b5
	if b5 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
B:
	b6 = m.G1
	Fn10462(m, b6+11977, b3, b6+1578)
	a = m.M
	x = 0
	if aI == x {
		R = aG
		S = x
		T = x
		U = aH
		V = x
		goto ag
	}
	L = aG
	N = aH
	y = aI
	O = x
	P = x
	Q = x
j:
	b7 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b7 {
		goto C
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b8
	if b8 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
C:
	R = L
	S = P
	T = Q
	U = N
	V = O
ag:
	if R == 0 {
		goto o
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b9 {
		goto o
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ca
	if ca != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
o:
	if U == 0 {
		goto p
	}
	cb = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cb {
		goto p
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cc
	if cc != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
p:
	if S == 0 {
		goto q
	}
	cd = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cd {
		goto q
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ce
	if ce != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
q:
	if T == 0 {
		u = V
		goto k
	}
	cf = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cf {
		u = V
		goto k
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cg
	if cg != 0 {
		u = V
		goto k
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	u = V
k:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ae == 0 {
		goto r
	}
	ch = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ch {
		goto r
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ci
	if ci != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
r:
	af = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if af == 0 {
		goto s
	}
	cj = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cj {
		goto s
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ck
	if ck != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
s:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ag == 0 {
		X = u
		goto h
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cl {
		X = u
		goto h
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cm
	if cm != 0 {
		X = u
		goto h
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	X = u
	goto h
D:
	aS = 3
	aT = l2 & aS
	if aT == aS {
		au = l2
		goto ah
	}
	ar = b + 80 + l2<<2
	as = 0
ai:
	cC = *(*int32)(unsafe.Add(a, uint32(ar)))
	if cC == 0 {
		goto aa
	}
	at = as + 1
	if aT^at != 3 {
		ar = ar + 4
		as = at
		goto ai
	}
	au = l2 + at
ah:
	if uint32(l2) < 3 {
		goto i
	}
	z = b + 80 + au<<2
	A = au
aj:
	cD = *(*int32)(unsafe.Add(a, uint32(z)))
	if cD == 0 {
		W = A
		goto d
	}
	cE = *(*int32)(unsafe.Add(a, uint32(z+4)))
	if cE != 0 {
		goto ak
	}
	W = A + 1
	goto d
V:
	cA = m.G1
	cB = Fn10563(m, l3, aL, b+64, b+80, l2, Y, cA+12004)
	a = m.M
	if cB < 0 {
		goto f
	}
	goto D
x:
	if l2 != 3 {
		goto X
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aP {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aP + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aQ {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aQ + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aR {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aR + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aq
	goto i
y:
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	aO = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aO {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aO + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = an
	cv = m.G1
	cw = Fn10563(m, l3, aL, b+64, b+80, l2, Y, cv+12004)
	a = m.M
	if cw < 0 {
		goto f
	}
	if 2 < uint32(l2) {
		goto i
	}
	goto D
z:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aN {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aN + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = am
	goto y
W:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aM {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aM + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = al
	goto z
ak:
	cF = *(*int32)(unsafe.Add(a, uint32(z+8)))
	if cF == 0 {
		goto Y
	}
	cG = *(*int32)(unsafe.Add(a, uint32(z+12)))
	if cG == 0 {
		goto Z
	}
	aU = A + 4
	if aU != 3 {
		z = z + 16
		A = aU
		goto aj
	}
	goto i
a:
	b2 = m.G1
	Fn10462(m, b2+11977, t, b2+1578)
	a = m.M
	L = p
	N = q
	y = n
	O = 0
	P = r
	Q = s
	goto j
E:
	b1 = 0
	p = bZ
	q = b1
	r = b1
	s = G
	t = b0
	goto a
F:
	bZ = 0
	b0 = bg
	goto E
e:
	f = m.Env.PyDict_New(m)
	a = m.M
	if f != 0 {
		goto ar
	}
	p = c
	q = d
	r = l
	s = G
	t = 128
	goto a
l:
	if I != 0 {
		aG = H
		ad = I
		aH = J
		aI = n
		b3 = K
		goto af
	}
	bR = m.G1
	Fn10462(m, bR+11977, K, bR+1578)
	a = m.M
	aF = 0
	L = H
	N = J
	y = n
	O = aF
	P = aF
	Q = aF
	goto j
G:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if bp != 0 {
		goto as
	}
	if 1073741823 < v {
		goto H
	}
	bq = v + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bq
	if bq != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
H:
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[164])))
	c5 = m.Env.PyObject_GetOptionalAttr(m, g, c4, b+64)
	a = m.M
	if c5 != 0 {
		goto at
	}
	c6 = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < aB {
		bs = aB
		goto au
	}
	c7 = m.G5
	br = aB + 1
	*(*int32)(unsafe.Add(a, uint32(c7))) = br
	bs = br
au:
	c8 = m.G5
	w = c8
	D = bs
av:
	if 1073741823 < D {
		c = w
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = D + 1
	if D == 1073741823 {
		c = w
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = D
	if D == 0 {
		aD = w
		goto I
	}
	c = w
b:
	da = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[165])))
	db = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(db)+72))
	if bu == 0 {
		goto aw
	}
	dc = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, g, bt)
	a = m.M
	d = dc
ax:
	if d != 0 {
		goto ay
	}
	bZ = c
	b0 = 122
	goto E
t:
	bo = m.G1
	Fn10462(m, bo+11977, 120, bo+1578)
	a = m.M
	u = 0
	goto k
ab:
	aX = m.Env.PyErr_Occurred(m)
	a = m.M
	if aX == 0 {
		goto az
	}
	cK = m.G13
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = m.Env.PyErr_GivenExceptionMatches(m, aX, cL)
	a = m.M
	if cM == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
az:
	aY = Fn10465(m, aw)
	a = m.M
	if aY == 0 {
		goto t
	}
	j = aY
	goto A
ac:
	cQ = m.Env.PyObject_GetAttr(m, g, aZ)
	a = m.M
	B = cQ
	goto ad
ae:
	cR = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cS = m.G27
	if cR == cS {
		goto aA
	}
	F = j
	C = 0
	a5 = b + 68
	a6 = -2147483647
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = C
	a7 = 0
	n = Fn10468(m, F, a5, a6, a7)
	a = m.M
	if C == a7 {
		goto u
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a8 {
		goto u
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a9
	if a9 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
u:
	ba = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ba {
		goto J
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bb
	if bb != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
J:
	bc = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bc {
		goto K
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bd
	if bd != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
K:
	if n == 0 {
		goto t
	}
	cT = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[166])))
	cU = *(*int32)(unsafe.Add(a, uint32(av)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(cU)+72))
	if bf == 0 {
		goto aC
	}
	cV = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, av, be)
	a = m.M
	h = cV
aD:
	bg = 121
	if h != 0 {
		goto aE
	}
	aa = 0
	p = aa
	q = aa
	r = aa
	s = aa
	t = bg
	goto a
aA:
	ay = *(*int32)(unsafe.Add(a, uint32(j)+8))
	az = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < a1 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = a1 + 1
aF:
	a2 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < a2 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = a2 + 1
aG:
	a3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a3 {
		goto L
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a4
	if a4 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
L:
	F = ay
	C = az
	a5 = b + 64
	a6 = 2
	goto aB
aC:
	cW = m.Env.PyObject_GetAttr(m, av, be)
	a = m.M
	h = cW
	goto aD
aE:
	bh = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bh {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bh + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	cX = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	G = 0
	e = m.Env.PyObject_VectorcallMethod(m, cY, b+64, int32(-2147483646), G)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bi {
		goto v
	}
	aA = bi + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aA
	if aA != 0 {
		bk = aA
		goto aI
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bj {
		goto v
	}
	bk = bj
aI:
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bl
	if bl != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	if e == 0 {
		goto F
	}
	cZ = m.G22
	if e == cZ {
		goto M
	}
	c0 = m.G21
	if e == c0 {
		goto M
	}
	c1 = m.G5
	if e != c1 {
		goto aJ
	}
M:
	c2 = m.G22
	bp = base.B2i32(e == c2)
	goto G
aJ:
	bm = 0
	bn = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if bm <= bn {
		bp = bn
		goto G
	}
	H = 0
	I = e
	J = bm
	K = 121
	goto l
I:
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	c = aD
	goto b
as:
	if 1073741823 < v {
		c = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = v + 1
	if v == 1073741823 {
		c = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v != 0 {
		c = e
		goto b
	}
	aD = e
	goto I
at:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aC == 0 {
		goto F
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(aC)))
	w = aC
	D = c9
	goto av
aw:
	dd = m.Env.PyObject_GetAttr(m, g, bt)
	a = m.M
	d = dd
	goto ax
ay:
	de = m.G22
	if c == de {
		goto N
	}
	df = m.G21
	if c == df {
		goto N
	}
	dg = m.G5
	if c != dg {
		goto aK
	}
N:
	dh = m.G22
	bx = base.B2i32(c == dh)
aL:
	if bx == 0 {
		goto aM
	}
	di = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[168])))
	dj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(dj)+72))
	if bz == 0 {
		goto aN
	}
	dk = m.T0[bz].(func(*base.Module, int32, int32) int32)(m, c, by)
	a = m.M
	i = dk
aO:
	if i != 0 {
		goto aP
	}
	p = c
	q = d
	r = 0
	s = G
	t = 124
	goto a
aK:
	bv = 0
	bw = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if bv <= bw {
		bx = bw
		goto aL
	}
	p = c
	q = d
	r = bv
	s = 0
	t = 123
	goto a
c:
	aE = 124
	bP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bP {
		H = c
		I = o
		J = d
		K = aE
		goto l
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bQ
	if bQ != 0 {
		H = c
		I = o
		J = d
		K = aE
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	H = c
	I = o
	J = d
	K = aE
	goto l
O:
	dB = *(*int32)(unsafe.Add(a, uint32(bO)))
	m.Env.PyErr_SetString(m, dB, bN)
	a = m.M
	o = bM
	goto c
aQ:
	bM = k
	bN = dw + 50997
	bO = dx
	goto O
aM:
	dz = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dA = m.G26
	if dz != dA {
		goto aR
	}
	bK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bK {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bK + 1
aS:
	l = g
	goto e
aN:
	dl = m.Env.PyObject_GetAttr(m, c, by)
	a = m.M
	i = dl
	goto aO
aP:
	dm = m.G1
	dn = m.G5
	do = m.G10
	if d == dn {
		bM = 0
		bN = dm + 61584
		bO = do
		goto O
	}
	dp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dq = m.G9
	if dp != dq {
		goto aT
	}
	bA = m.Env.PyDict_Copy(m, d)
	a = m.M
	if bA != 0 {
		k = bA
		goto P
	}
	o = 0
	goto c
P:
	ds = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[169])))
	dt = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(dt)+64))
	if bD == 0 {
		goto aU
	}
	du = m.G1
	dv = m.Env.Py_EnterRecursiveCall(m, du+12537)
	a = m.M
	if dv == 0 {
		goto aV
	}
	o = k
	goto c
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	dr = m.G9
	bB = Fn10468(m, dr, b+68, -2147483647, ab)
	a = m.M
	if bB == ab {
		o = ab
		goto c
	}
	k = bB
	goto P
Q:
	bG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bG {
		goto R
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bH
	if bH != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
R:
	bI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bI {
		l = ac
		goto e
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bJ
	if bJ != 0 {
		l = ac
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	l = ac
	goto e
aU:
	bF = m.Env.PyObject_Call(m, i, bC, k)
	a = m.M
	if bF != 0 {
		ac = bF
		goto Q
	}
	o = k
	goto c
aV:
	bE = m.T0[bD].(func(*base.Module, int32, int32, int32) int32)(m, i, bC, k)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bE != 0 {
		ac = bE
		goto Q
	}
	dw = m.G1
	dx = m.G16
	dy = m.Env.PyErr_Occurred(m)
	a = m.M
	if dy == 0 {
		goto aQ
	}
	o = k
	goto c
aR:
	bL = m.Env.PyObject_Str(m, g)
	a = m.M
	if bL != 0 {
		l = bL
		goto e
	}
	p = c
	q = d
	r = 0
	s = G
	t = 126
	goto a
ar:
	dC = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[170])))
	dE = m.Env.PyDict_SetItem(m, f, dD, cH)
	a = m.M
	if dE < 0 {
		goto w
	}
	dF = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[171])))
	dH = m.Env.PyDict_SetItem(m, f, dG, l)
	a = m.M
	if dH < 0 {
		goto w
	}
	dI = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[172])))
	dK = m.Env.PyDict_SetItem(m, f, dJ, n)
	a = m.M
	if dK < 0 {
		goto w
	}
	dL = m.G22
	if d == dL {
		goto S
	}
	dM = m.G21
	if d == dM {
		goto S
	}
	dN = m.G5
	if d != dN {
		goto aW
	}
S:
	dO = m.G22
	bX = base.B2i32(d == dO)
aX:
	if bX == 0 {
		goto T
	}
	dP = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[173])))
	dR = m.Env.PyDict_SetItem(m, f, dQ, d)
	a = m.M
	if 0 <= dR {
		goto T
	}
	p = c
	q = d
	r = l
	s = f
	t = 131
	goto a
w:
	bT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bT {
		goto U
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bU
	if bU != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
U:
	bV = m.G1
	Fn10462(m, bV+11977, 128, bV+1578)
	a = m.M
	bW = 0
	L = c
	N = d
	y = n
	O = bW
	P = l
	Q = bW
	goto j
aW:
	bS = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= bS {
		bX = bS
		goto aX
	}
	p = c
	q = d
	r = l
	s = f
	t = 130
	goto a
T:
	bY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bY {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bY + 1
aY:
	L = c
	N = d
	y = n
	O = f
	P = l
	Q = f
	goto j
}
func Fn11323(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ct, b, aB, cu, aa, aC, ah, aD, ai, aE, aj, cv, cw, ak, aF, al int32
	var aG, ab, cx, cy, cz, am, cA, cB, aH, an, ao, aI, cC, aJ, aK, ap int32
	var K, L, cD, cE, cF, cG, aL, cH, aM, c, i, cI, aN, cJ, cK, e int32
	var cL, cM, cN, cO, aO, aP, aQ, aR, aS, cP, cQ, aT, aU, cR, cS, j int32
	var aV, aW, aX, cT, aq, cU, N, aY, aZ, cV, cW, cX, a0, t, ac, l int32
	var cY, a1, a2, n, cZ, c0, c1, c2, c3, ar, a3, a4, a5, a6, a7, a8 int32
	var a9, ba, c4, as, c5, O, bb, bc, c6, c7, c8, bd, D, be, bf, bg int32
	var c9, bh, da, bi, db, dc, f, bj, bk, bl, dd, de, g, bm, at, bn int32
	var bo, bp, bq, df, au, dg, P, br, bs, dh, di, dj, bt, u, o, av int32
	var dk, bu, bv, p, dl, dm, dn, do, dp, aw, bw, bx, by, bz, bA, bB int32
	var bC, dq, bD, dr, bE, ds, dt, h, bF, du, ax, dv, Q, bG, bH, dw int32
	var dx, dy, bI, q, bJ, bK, bL, bM, dz, dA, dB, dC, k, bN, bO, bP int32
	var bQ, dD, bR, dE, bS, dF, dG, r, bT, bU, bV, bW, dH, ay, dI, R int32
	var bX, bY, dJ, dK, dL, bZ, E, b0, b1, b2, b3, b4, F, b5, dM, az int32
	var dN, S, b6, b7, dO, dP, dQ, b8, G, dR, b9, ca, cb, T, U, V int32
	var v, s, w, x, cc, cd, y, z, A, ce, cf, W, X, B, C, cg int32
	var ch, d, ci, aA, cj, H, I, ck, cl, J, ad, cm, cn, Y, ae, dS int32
	var dT, dU, af, co, cp, ag, cq, cr, cs, Z int32
	var dV int64
	_, _ = cz, dU
	ct = m.G0
	b = ct - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aB = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cu
	dV = *(*int64)(unsafe.Add(a, uint32(aB)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dV
	if l3 == 0 {
		goto q
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aa < 0 {
		goto g
	}
	if aa == 0 {
		goto q
	}
	aC = l1 + l2<<2
	switch l2 {
	case 0:
		goto ae
	case 1:
		goto r
	case 2:
		goto af
	default:
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ab + 7107
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ab + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ab + 27185
	cx = m.G10
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = m.Env.PyErr_Format(m, cy, ab+122245, b)
	a = m.M
h:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ag == 0 {
		goto m
	}
	cq = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cq {
		goto m
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cr
	if cr != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
m:
	cs = m.G1
	Fn11121(m, cs+7080, 529, cs+2982)
	a = m.M
	Z = 0
i:
	m.G0 = b + 80
	return Z
g:
	af = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if af == 0 {
		goto h
	}
	co = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < co {
		goto h
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cp
	if cp != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	goto h
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ae + 7107
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ae + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ae + 27185
	dS = m.G10
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = m.Env.PyErr_Format(m, dT, ae+122245, b+32)
	a = m.M
	goto g
ah:
	Y = K + 2
	goto e
ai:
	Y = K + 3
	goto e
j:
	cH = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[176])))
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cI = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(cI)+72))
	if aN == 0 {
		goto aj
	}
	cJ = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, i, aM)
	a = m.M
	e = cJ
ak:
	if e != 0 {
		goto al
	}
	d = 531
a:
	ci = m.G1
	Fn11121(m, ci+7080, d, ci+2982)
	a = m.M
	aA = 0
	cj = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cj == aA {
		J = aA
		goto n
	}
	H = aA
	I = cj
k:
	ck = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ck {
		J = H
		goto n
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cl
	if cl != 0 {
		J = H
		goto n
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	J = H
n:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ad == 0 {
		Z = J
		goto i
	}
	cm = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cm {
		Z = J
		goto i
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cn
	if cn != 0 {
		Z = J
		goto i
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	Z = J
	goto i
s:
	aH = (2 - l2) & 3
	if aH == 0 {
		ap = l2
		goto am
	}
	an = l2
	ao = b + 72 + l2<<2
	aI = aH
an:
	cC = *(*int32)(unsafe.Add(a, uint32(ao)))
	if cC == 0 {
		Y = an
		goto e
	}
	aJ = an + 1
	aK = aI + -1
	if aK != 0 {
		an = aJ
		ao = ao + 4
		aI = aK
		goto an
	}
	ap = aJ
am:
	if uint32(l2+1) < 3 {
		goto j
	}
	K = ap
	L = b + 72 + ap<<2
ao:
	cD = *(*int32)(unsafe.Add(a, uint32(L)))
	if cD == 0 {
		Y = K
		goto e
	}
	cE = *(*int32)(unsafe.Add(a, uint32(L+4)))
	if cE != 0 {
		goto ap
	}
	Y = K + 1
	goto e
ae:
	am = 0
	cA = m.G1
	cB = Fn11252(m, l3, aC, b+56, am, b+72, l2, aa, cA+7107, am)
	a = m.M
	if cB < am {
		goto g
	}
	goto s
q:
	if l2 != 2 {
		goto ag
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aF {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aF + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aG {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aG + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = al
	goto j
r:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aE {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aE + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	aj = 0
	cv = m.G1
	cw = Fn11252(m, l3, aC, b+56, aj, b+72, l2, aa, cv+7107, aj)
	a = m.M
	if cw < aj {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto s
af:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aD {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aD + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ah
	goto r
ap:
	cF = *(*int32)(unsafe.Add(a, uint32(L+8)))
	if cF == 0 {
		goto ah
	}
	cG = *(*int32)(unsafe.Add(a, uint32(L+12)))
	if cG == 0 {
		goto ai
	}
	aL = K + 4
	if aL != 2 {
		K = aL
		L = L + 16
		goto ao
	}
	goto j
aj:
	cK = m.Env.PyObject_GetAttr(m, i, aM)
	a = m.M
	e = cK
	goto ak
al:
	cL = m.G22
	if e == cL {
		goto t
	}
	cM = m.G21
	if e == cM {
		goto t
	}
	cN = m.G5
	if e != cN {
		goto au
	}
t:
	cO = m.G22
	aQ = base.B2i32(e == cO)
av:
	aR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aR {
		goto u
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aS
	if aS != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	if aQ == 0 {
		goto v
	}
	cP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(cP)+87)))
	if cQ&32 == 0 {
		goto w
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aT {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aT + 1
aw:
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aU
	cR = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	j = m.Env.PyObject_VectorcallMethod(m, cS, b+56, int32(-2147483647), aU)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aV {
		goto x
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	if aW != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	if j != 0 {
		goto ax
	}
	d = 532
	goto a
c:
	cg = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cg {
		d = C
		goto a
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ch
	if ch != 0 {
		d = C
		goto a
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	d = C
	goto a
l:
	if W == 0 {
		d = X
		goto a
	}
	B = W
	C = X
	goto c
d:
	ce = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ce {
		W = y
		X = A
		goto l
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cf
	if cf != 0 {
		W = y
		X = A
		goto l
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	W = y
	X = A
	goto l
b:
	cc = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cc {
		goto y
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cd
	if cd != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
y:
	if w == 0 {
		W = v
		X = x
		goto l
	}
	y = v
	z = w
	A = x
	goto d
f:
	v = T
	s = U
	w = 0
	x = V
	goto b
au:
	aO = 0
	aP = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if aO <= aP {
		aQ = aP
		goto av
	}
	T = aO
	U = e
	V = 531
	goto f
z:
	T = 0
	U = j
	V = 532
	goto f
A:
	T = 0
	U = h
	V = 534
	goto f
B:
	y = 0
	z = F
	A = 536
	goto d
v:
	cb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cb {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cb + 1
ay:
	H = c
	I = i
	goto k
o:
	F = m.Env.PyDict_New(m)
	a = m.M
	if F != 0 {
		goto az
	}
	d = 536
	goto a
C:
	dq = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[178])))
	dr = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(dr)+72))
	if bE == 0 {
		goto aA
	}
	ds = m.T0[bE].(func(*base.Module, int32, int32) int32)(m, i, bD)
	a = m.M
	h = ds
aB:
	if h != 0 {
		goto aC
	}
	d = 534
	goto a
w:
	ba = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[179])))
	as = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[180])))
	c5 = *(*int32)(unsafe.Add(a, uint32(as)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, c4, as, c5)
	a = m.M
	if O == 0 {
		goto aD
	}
	bb = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bb {
		D = O
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bb + 1
	D = O
D:
	be = m.Env.PyObject_IsInstance(m, c, D)
	a = m.M
	if be != -1 {
		goto aE
	}
	B = D
	C = 533
	goto c
ax:
	aX = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[179])))
	aq = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[181])))
	cU = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, cT, aq, cU)
	a = m.M
	if N == 0 {
		goto aF
	}
	aY = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aY {
		t = N
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aY + 1
	t = N
E:
	ac = 532
	l = m.Env.PySet_New(m, int32(0))
	a = m.M
	if l != 0 {
		goto aG
	}
	v = 0
	s = j
	w = t
	x = ac
	goto b
aF:
	aZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aZ == 0 {
		goto aH
	}
	cV = m.G13
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = m.Env.PyErr_GivenExceptionMatches(m, aZ, cW)
	a = m.M
	if cX == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aH:
	a0 = Fn11124(m, aq)
	a = m.M
	if a0 == 0 {
		goto z
	}
	t = a0
	goto E
aG:
	cY = m.Env.PySet_Add(m, l, t)
	a = m.M
	if cY < 0 {
		v = l
		s = j
		w = t
		x = ac
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a1 {
		goto F
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a2
	if a2 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
F:
	n = m.Env.PyObject_RichCompare(m, j, l, int32(2))
	a = m.M
	if n == 0 {
		T = l
		U = j
		V = ac
		goto f
	}
	cZ = m.G22
	if n == cZ {
		goto G
	}
	c0 = m.G21
	if n == c0 {
		goto G
	}
	c1 = m.G5
	if n != c1 {
		goto aI
	}
G:
	c2 = m.G22
	ar = base.B2i32(n == c2)
aJ:
	a3 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a3 {
		goto H
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a4
	if a4 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
H:
	a5 = 0
	if ar < a5 {
		v = l
		s = j
		w = a5
		x = ac
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a6 {
		goto I
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a7
	if a7 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
I:
	a8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a8 {
		goto J
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a9
	if a9 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
J:
	if ar != 0 {
		goto C
	}
	goto w
aI:
	c3 = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	ar = c3
	goto aJ
aD:
	bc = m.Env.PyErr_Occurred(m)
	a = m.M
	if bc == 0 {
		goto K
	}
	c6 = m.G13
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = m.Env.PyErr_GivenExceptionMatches(m, bc, c7)
	a = m.M
	if c8 != 0 {
		goto aK
	}
	d = 533
	goto a
K:
	bd = Fn11124(m, as)
	a = m.M
	if bd != 0 {
		D = bd
		goto D
	}
	d = 533
	goto a
aK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto K
aE:
	bf = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bf {
		goto L
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bg
	if bg != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
L:
	if be == 0 {
		goto o
	}
	c9 = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[178])))
	da = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(da)+72))
	if bi == 0 {
		goto aL
	}
	db = m.T0[bi].(func(*base.Module, int32, int32) int32)(m, c, bh)
	a = m.M
	f = db
aM:
	bj = 533
	if f == 0 {
		d = bj
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bk {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bk + 1
aN:
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bl
	dd = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	g = m.Env.PyObject_VectorcallMethod(m, de, b+56, int32(-2147483647), bl)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bm {
		goto p
	}
	at = bm + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = at
	if at != 0 {
		bo = at
		goto aO
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bn {
		goto p
	}
	bo = bn
aO:
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bp
	if bp != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	if g == 0 {
		d = bj
		goto a
	}
	bq = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[179])))
	au = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[181])))
	dg = *(*int32)(unsafe.Add(a, uint32(au)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, df, au, dg)
	a = m.M
	if P == 0 {
		goto aP
	}
	br = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < br {
		u = P
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = br + 1
	u = P
M:
	o = m.Env.PySet_New(m, int32(0))
	a = m.M
	if o != 0 {
		goto aQ
	}
	y = g
	z = u
	A = 533
	goto d
aL:
	dc = m.Env.PyObject_GetAttr(m, c, bh)
	a = m.M
	f = dc
	goto aM
aP:
	bs = m.Env.PyErr_Occurred(m)
	a = m.M
	if bs == 0 {
		goto N
	}
	dh = m.G13
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_GivenExceptionMatches(m, bs, di)
	a = m.M
	if dj != 0 {
		goto aR
	}
	B = g
	C = 533
	goto c
N:
	bt = Fn11124(m, au)
	a = m.M
	if bt != 0 {
		u = bt
		goto M
	}
	B = g
	C = 533
	goto c
aR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto N
aQ:
	av = 533
	dk = m.Env.PySet_Add(m, o, u)
	a = m.M
	if dk < 0 {
		v = g
		s = o
		w = u
		x = av
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bu {
		goto O
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bv
	if bv != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
O:
	p = m.Env.PyObject_RichCompare(m, g, o, int32(2))
	a = m.M
	if p == 0 {
		T = g
		U = o
		V = av
		goto f
	}
	dl = m.G22
	if p == dl {
		goto P
	}
	dm = m.G21
	if p == dm {
		goto P
	}
	dn = m.G5
	if p != dn {
		goto aS
	}
P:
	do = m.G22
	aw = base.B2i32(p == do)
aT:
	bw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bw {
		goto Q
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bx
	if bx != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Q:
	by = 0
	if aw < by {
		v = g
		s = o
		w = by
		x = av
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bz {
		goto R
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bA
	if bA != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
R:
	bB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bB {
		goto S
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bC
	if bC != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
S:
	if aw == 0 {
		goto o
	}
	goto C
aS:
	dp = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	aw = dp
	goto aT
aA:
	dt = m.Env.PyObject_GetAttr(m, i, bD)
	a = m.M
	h = dt
	goto aB
aC:
	bF = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[179])))
	ax = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[181])))
	dv = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, du, ax, dv)
	a = m.M
	if Q == 0 {
		goto aU
	}
	bG = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bG {
		q = Q
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bG + 1
	q = Q
T:
	bJ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+52))
	bL = *(*int32)(unsafe.Add(a, uint32(bJ)+56))
	if bL == 0 {
		goto U
	}
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	if bM == 0 {
		goto U
	}
	dz = m.T0[bM].(func(*base.Module, int32, int32) int32)(m, h, q)
	a = m.M
	k = dz
V:
	if k != 0 {
		goto aV
	}
	v = q
	s = h
	w = 0
	x = 534
	goto b
aU:
	bH = m.Env.PyErr_Occurred(m)
	a = m.M
	if bH == 0 {
		goto aW
	}
	dw = m.G13
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = m.Env.PyErr_GivenExceptionMatches(m, bH, dx)
	a = m.M
	if dy == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aW:
	bI = Fn11124(m, ax)
	a = m.M
	if bI == 0 {
		goto A
	}
	q = bI
	goto T
U:
	if bK == 0 {
		goto aX
	}
	dA = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	if dA != 0 {
		dB = Fn11310(m, h, q)
		a = m.M
		k = dB
		goto V
	}
aX:
	dC = Fn11311(m, h, q)
	a = m.M
	k = dC
	goto V
aV:
	bN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bN {
		goto W
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bO
	if bO != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
W:
	bP = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bP {
		goto X
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bQ
	if bQ != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
X:
	dD = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[182])))
	dE = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(dE)+72))
	if bS == 0 {
		goto aY
	}
	dF = m.T0[bS].(func(*base.Module, int32, int32) int32)(m, k, bR)
	a = m.M
	r = dF
aZ:
	bT = 534
	if r != 0 {
		goto a0
	}
	y = 0
	z = k
	A = bT
	goto d
aY:
	dG = m.Env.PyObject_GetAttr(m, k, bR)
	a = m.M
	r = dG
	goto aZ
a0:
	bU = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bU {
		goto Y
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bV
	if bV != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Y:
	bW = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[179])))
	ay = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[183])))
	dI = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, dH, ay, dI)
	a = m.M
	if R == 0 {
		goto a1
	}
	bX = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bX {
		E = R
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bX + 1
	E = R
Z:
	b0 = m.Env.PySequence_Contains(m, E, r)
	a = m.M
	if b0 < 0 {
		y = r
		z = E
		A = bT
		goto d
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b1 {
		goto aa
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b2
	if b2 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aa:
	b3 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b3 {
		goto ab
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b4
	if b4 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ab:
	if b0 != 1 {
		goto v
	}
	goto o
a1:
	bY = m.Env.PyErr_Occurred(m)
	a = m.M
	if bY == 0 {
		goto ac
	}
	dJ = m.G13
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = m.Env.PyErr_GivenExceptionMatches(m, bY, dK)
	a = m.M
	if dL != 0 {
		goto a2
	}
	B = r
	C = 534
	goto c
ac:
	bZ = Fn11124(m, ay)
	a = m.M
	if bZ != 0 {
		E = bZ
		goto Z
	}
	B = r
	C = 534
	goto c
a2:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ac
az:
	b5 = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[179])))
	az = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[181])))
	dN = *(*int32)(unsafe.Add(a, uint32(az)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, dM, az, dN)
	a = m.M
	if S == 0 {
		goto a3
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b6 {
		G = S
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = b6 + 1
	G = S
ad:
	dR = m.Env.PyDict_SetItem(m, F, G, c)
	a = m.M
	if 0 <= dR {
		goto a4
	}
	y = G
	z = F
	A = 536
	goto d
a3:
	b7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b7 == 0 {
		goto a5
	}
	dO = m.G13
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = m.Env.PyErr_GivenExceptionMatches(m, b7, dP)
	a = m.M
	if dQ == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a5:
	b8 = Fn11124(m, az)
	a = m.M
	if b8 == 0 {
		goto B
	}
	G = b8
	goto ad
a4:
	b9 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b9 {
		H = F
		I = i
		goto k
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ca
	if ca != 0 {
		H = F
		I = i
		goto k
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	H = F
	I = i
	goto k
}
