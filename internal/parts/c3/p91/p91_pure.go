//go:build !arm64 && !amd64

package p91

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p90"
	"unsafe"
)

func Fn1474(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cJ, b, x, cK, ac, aE, cL, cM, r, cN, aF, cO, aG, ad, aH, cP int32
	var aI, cQ, aJ, ae, aK, cR, aL, cS, aM, af, aN, cT, aO, cU, aP, ag int32
	var aQ, cV, aR, cW, aS, ah, aT, cX, aU, cY, aV, ai, aW, cZ, aX, c0 int32
	var aY, aj, aZ, c1, a0, c2, a1, c3, k, c4, a2, c5, a3, c6, a4, c7 int32
	var c8, c9, s, da, a5, a6, db, a7, dc, dd, a8, ak, de, df, y, I int32
	var J, dg, dh, di, a9, ba, K, bb, bc, L, bd, be, N, bf, bg, O int32
	var bh, bi, P, bj, bk, Q, bl, bm, R, bn, bo, bp, al, d, am, an int32
	var ao, ap, aq, ar, c, bq, br, dj, dk, dl, bs, dm, dn, do, bt, dp int32
	var dq, dr, bu, ds, dt, du, bv, dv, dw, dx, bw, dy, dz, dA, S, dB int32
	var dC, dD, dE, dF, dG, dH, bx, by, bz, bA, bB, dI, as, dJ, z, bC int32
	var bD, dK, dL, dM, bE, g, dN, bF, dO, bG, dP, dQ, h, bH, bI, bJ int32
	var dR, dS, at, au, bK, bL, bM, bN, bO, t, A, bP, bQ, i, bR, bS int32
	var bT, bU, B, f, bV, dT, dU, dV, bW, bX, dW, dX, e, dY, dZ, av int32
	var u, aw, d0, d1, d2, C, bY, bZ, d3, d4, ax, ay, b0, b1, b2, b3 int32
	var D, az, b4, b5, b6, b7, b8, b9, ca, cb, E, cc, cd, ce, v, aA int32
	var aB, l, n, o, cf, cg, aC, ch, ci, cj, ck, cl, cm, cn, j, q int32
	var w, co, cp, cq, aD, F, G, cr, cs, p, T, ct, cu, U, cv, cw int32
	var V, cx, cy, W, cz, cA, X, cB, cC, Y, cD, cE, Z, cF, cG, aa int32
	var cH, cI, H int32
	var ab, d5, d6, d7, d8 int64
	_ = di
	cJ = m.G0
	b = cJ - 112
	m.G0 = b
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ab
	x = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cK
	d5 = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d8
	if l3 == 0 {
		goto y
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ac <= -1 {
		goto a
	}
	if ac == 0 {
		goto y
	}
	if l2 != 0 {
		goto z
	}
	aE = 0
	cL = m.G1
	cM = Fn1434(m, l3, l1+l2<<2, b+32, b+80, aE, ac, cL+22013)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cM < aE {
		goto S
	}
	if r != 0 {
		ad = r
		goto T
	}
	cN = m.G10
	aF = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < aF {
		goto U
	}
	cO = m.G10
	*(*int32)(unsafe.Add(a, uint32(cO))) = aF + 1
U:
	aG = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aG
	ad = aG
T:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aH != 0 {
		ae = aH
		goto V
	}
	cP = m.G10
	aI = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < aI {
		goto W
	}
	cQ = m.G10
	*(*int32)(unsafe.Add(a, uint32(cQ))) = aI + 1
W:
	aJ = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aJ
	ae = aJ
V:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aK != 0 {
		af = aK
		goto X
	}
	cR = m.G10
	aL = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < aL {
		goto Y
	}
	cS = m.G10
	*(*int32)(unsafe.Add(a, uint32(cS))) = aL + 1
Y:
	aM = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aM
	af = aM
X:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aN != 0 {
		ag = aN
		goto Z
	}
	cT = m.G10
	aO = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < aO {
		goto aa
	}
	cU = m.G10
	*(*int32)(unsafe.Add(a, uint32(cU))) = aO + 1
aa:
	aP = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aP
	ag = aP
Z:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aQ != 0 {
		ah = aQ
		goto ab
	}
	cV = m.G5
	aR = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < aR {
		goto ac
	}
	cW = m.G5
	*(*int32)(unsafe.Add(a, uint32(cW))) = aR + 1
ac:
	aS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aS
	ah = aS
ab:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aT != 0 {
		ai = aT
		goto ad
	}
	cX = m.G5
	aU = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < aU {
		goto ae
	}
	cY = m.G5
	*(*int32)(unsafe.Add(a, uint32(cY))) = aU + 1
ae:
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aV
	ai = aV
ad:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aW != 0 {
		aj = aW
		goto af
	}
	cZ = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < aX {
		goto ag
	}
	c0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c0))) = aX + 1
ag:
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aY
	aj = aY
af:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aZ != 0 {
		al = ag
		d = aZ
		am = ad
		an = ae
		ao = af
		ap = ah
		aq = ai
		ar = aj
		goto A
	}
	c1 = m.G5
	a0 = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < a0 {
		goto ah
	}
	c2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c2))) = a0 + 1
ah:
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a1
	al = ag
	d = a1
	am = ad
	an = ae
	ao = af
	ap = ah
	aq = ai
	ar = aj
A:
	c = m.Env.PyDict_New(m)
	a = m.M
	if c != 0 {
		goto ai
	}
	bq = m.G1
	Fn1222(m, bq+21995, 462, bq+1806)
	a = m.M
	p = 0
e:
	T = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if T == 0 {
		goto h
	}
	ct = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ct {
		goto h
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cu
	if cu != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
h:
	U = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if U == 0 {
		goto i
	}
	cv = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cv {
		goto i
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cw
	if cw != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
i:
	V = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if V == 0 {
		goto j
	}
	cx = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cx {
		goto j
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cy
	if cy != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
j:
	W = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if W == 0 {
		goto k
	}
	cz = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cz {
		goto k
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cA
	if cA != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
k:
	X = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if X == 0 {
		goto l
	}
	cB = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cB {
		goto l
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cC
	if cC != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
l:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if Y == 0 {
		goto m
	}
	cD = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cD {
		goto m
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cE
	if cE != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
m:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if Z == 0 {
		goto n
	}
	cF = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cF {
		goto n
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cG
	if cG != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
n:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aa == 0 {
		H = p
		goto f
	}
	cH = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cH {
		H = p
		goto f
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cI
	if cI != 0 {
		H = p
		goto f
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	H = p
f:
	m.G0 = b + 112
	return H
a:
	K = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if K == 0 {
		goto o
	}
	bb = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bb {
		goto o
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bc
	if bc != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
o:
	L = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if L == 0 {
		goto p
	}
	bd = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bd {
		goto p
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = be
	if be != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
p:
	N = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if N == 0 {
		goto q
	}
	bf = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bf {
		goto q
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bg
	if bg != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
q:
	O = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if O == 0 {
		goto r
	}
	bh = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bh {
		goto r
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bi
	if bi != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
r:
	P = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if P == 0 {
		goto s
	}
	bj = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bj {
		goto s
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bk
	if bk != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
s:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if Q == 0 {
		goto t
	}
	bl = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bl {
		goto t
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bm
	if bm != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
t:
	R = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if R == 0 {
		goto u
	}
	bn = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bn {
		goto u
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bo
	if bo != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
u:
	bp = m.G1
	Fn1222(m, bp+21995, 449, bp+1806)
	a = m.M
	H = 0
	goto f
S:
	if r == 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a9 {
		goto a
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ba
	if ba != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 22013
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J + 21920
	dg = m.G12
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = m.Env.PyErr_Format(m, dh, J+104287, b)
	a = m.M
	goto a
y:
	if l2 != 0 {
		goto z
	}
	c3 = m.G10
	k = *(*int32)(unsafe.Add(a, uint32(c3)))
	if k < 1073741824 {
		goto aj
	}
	c4 = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c4
ak:
	c5 = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c5
al:
	c6 = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c6
B:
	c8 = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c8
	c9 = m.G5
	s = *(*int32)(unsafe.Add(a, uint32(c9)))
	if s < 1073741824 {
		goto am
	}
	da = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = da
an:
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a6
	db = *(*int32)(unsafe.Add(a, uint32(a6)))
	ak = db
ao:
	de = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = de
	if 1073741823 < ak {
		goto C
	}
	df = m.G5
	*(*int32)(unsafe.Add(a, uint32(df))) = ak + 1
C:
	y = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = y
	I = m.G10
	al = I
	d = y
	am = I
	an = I
	ao = I
	ap = y
	aq = y
	ar = y
	goto A
ap:
	a4 = m.G10
	*(*int32)(unsafe.Add(a, uint32(a4))) = k + 3
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a4
	if k == 1073741821 {
		goto B
	}
	c7 = m.G10
	*(*int32)(unsafe.Add(a, uint32(c7))) = k + 4
	goto B
aq:
	a3 = m.G10
	*(*int32)(unsafe.Add(a, uint32(a3))) = k + 2
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a3
	if k < 1073741822 {
		goto ap
	}
	goto al
aj:
	a2 = m.G10
	*(*int32)(unsafe.Add(a, uint32(a2))) = k + 1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a2
	if k != 1073741823 {
		goto aq
	}
	goto ak
ar:
	a7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a7))) = s + 2
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a7
	if s < 1073741822 {
		goto as
	}
	dc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dc
	goto C
am:
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a5))) = s + 1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a5
	if s != 1073741823 {
		goto ar
	}
	goto an
as:
	dd = m.G5
	a8 = s + 3
	*(*int32)(unsafe.Add(a, uint32(dd))) = a8
	ak = a8
	goto ao
ai:
	br = 0
	dj = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[5])))
	dl = m.Env.PyDict_SetItem(m, c, dk, am)
	a = m.M
	if dl < br {
		v = br
		goto b
	}
	bs = 0
	dm = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[6])))
	do = m.Env.PyDict_SetItem(m, c, dn, an)
	a = m.M
	if do < bs {
		v = bs
		goto b
	}
	bt = 0
	dp = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[7])))
	dr = m.Env.PyDict_SetItem(m, c, dq, ao)
	a = m.M
	if dr < bt {
		v = bt
		goto b
	}
	bu = 0
	ds = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[8])))
	du = m.Env.PyDict_SetItem(m, c, dt, al)
	a = m.M
	if du < bu {
		v = bu
		goto b
	}
	bv = 0
	dv = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[9])))
	dx = m.Env.PyDict_SetItem(m, c, dw, ap)
	a = m.M
	if dx < bv {
		v = bv
		goto b
	}
	bw = 0
	dy = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[10])))
	dA = m.Env.PyDict_SetItem(m, c, dz, aq)
	a = m.M
	if dA < bw {
		v = bw
		goto b
	}
	S = 0
	dB = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[11])))
	dD = m.Env.PyDict_SetItem(m, c, dC, ar)
	a = m.M
	if S <= dD {
		goto at
	}
	l = S
	n = 0
	o = 462
g:
	cf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cf {
		goto D
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cg
	if cg != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	aC = 0
	if l == aC {
		j = n
		q = aC
		w = o
		goto c
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ch {
		j = n
		q = aC
		w = o
		goto c
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ci
	cj = 0
	if ci != 0 {
		j = n
		q = cj
		w = o
		goto c
	}
	ck = l
	cl = n
	cm = cj
	cn = o
au:
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
	j = cl
	q = cm
	w = cn
c:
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
	cq = m.G1
	Fn1222(m, cq+21995, w, cq+1806)
	a = m.M
	aD = 0
	if q == aD {
		p = aD
		goto e
	}
	F = aD
	G = q
E:
	cr = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cr {
		p = F
		goto e
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cs
	if cs != 0 {
		p = F
		goto e
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	p = F
	goto e
w:
	l = 0
	n = aA
	o = aB
	goto g
b:
	aA = v
	aB = 462
	goto w
at:
	dE = m.G9
	if d == dE {
		goto F
	}
	dF = m.G10
	if d == dF {
		goto F
	}
	dG = m.G5
	if d != dG {
		goto av
	}
F:
	dH = m.G9
	bz = base.B2i32(d == dH)
aw:
	if bz != 0 {
		goto ax
	}
	bA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bA {
		f = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bA + 1
	f = d
d:
	bV = 0
	dT = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[12])))
	dV = m.Env.PyDict_SetItem(m, c, dU, f)
	a = m.M
	if bV <= dV {
		goto ay
	}
	l = f
	n = bV
	o = 462
	goto g
av:
	bx = 0
	by = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if bx <= by {
		bz = by
		goto aw
	}
	aA = bx
	aB = 469
	goto w
G:
	l = S
	n = 0
	o = 469
	goto g
ax:
	bB = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[13])))
	as = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[14])))
	dJ = *(*int32)(unsafe.Add(a, uint32(as)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, dI, as, dJ)
	a = m.M
	if z == 0 {
		goto az
	}
	bC = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bC {
		g = z
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bC + 1
	g = z
H:
	dN = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[15])))
	dO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(dO)+72))
	if bG == 0 {
		goto aA
	}
	dP = m.T0[bG].(func(*base.Module, int32, int32) int32)(m, g, bF)
	a = m.M
	h = dP
aB:
	bH = 469
	if h == 0 {
		l = S
		n = g
		o = bH
		goto g
	}
	bI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bI {
		goto I
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bJ
	if bJ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
I:
	dR = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dS = m.G21
	if dR == dS {
		goto aC
	}
	bO = b + 36
	t = 0
	A = h
	bP = -2147483647
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t
	bQ = 0
	i = Fn1211(m, A, bO, bP, bQ)
	a = m.M
	if t == bQ {
		goto x
	}
	bR = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bR {
		goto x
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bS
	if bS != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
x:
	bT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bT {
		goto J
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bU
	if bU != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
J:
	if i != 0 {
		goto aE
	}
	aA = 0
	aB = bH
	goto w
az:
	bD = m.Env.PyErr_Occurred(m)
	a = m.M
	if bD == 0 {
		goto aF
	}
	dK = m.G16
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = m.Env.PyErr_GivenExceptionMatches(m, bD, dL)
	a = m.M
	if dM == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aF:
	bE = Fn1225(m, as)
	a = m.M
	if bE == 0 {
		goto G
	}
	g = bE
	goto H
aA:
	dQ = m.Env.PyObject_GetAttr(m, g, bF)
	a = m.M
	h = dQ
	goto aB
aC:
	at = *(*int32)(unsafe.Add(a, uint32(h)+8))
	au = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bK {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bK + 1
aG:
	bL = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bL {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bL + 1
aH:
	bM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bM {
		goto K
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bN
	if bN != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
K:
	bO = b + 32
	t = au
	A = at
	bP = 2
	goto aD
aE:
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < B {
		f = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = B + 1
	if B == 1073741823 {
		f = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	if B != 0 {
		f = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	f = i
	goto d
ay:
	bW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bW {
		goto L
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bX
	if bX != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
L:
	dW = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[16])))
	e = Fn1209(m, dX)
	a = m.M
	if e == 0 {
		goto M
	}
	dY = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[17])))
	av = Fn1209(m, dZ)
	a = m.M
	if av != 0 {
		goto aI
	}
	E = 0
N:
	cc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cc {
		j = E
		q = c
		w = 471
		goto c
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cd
	ce = 471
	if cd != 0 {
		j = E
		q = c
		w = ce
		goto c
	}
	ck = e
	cl = E
	cm = c
	cn = ce
	goto au
M:
	cb = m.G1
	Fn1222(m, cb+21995, 471, cb+1806)
	a = m.M
	F = 0
	G = c
	goto E
aI:
	u = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if u == 0 {
		E = av
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = av
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = u
	d0 = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d1
	d2 = m.G8
	C = Fn1211(m, d2, b+32|4, -2147483645, aw)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bY {
		goto O
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bZ
	if bZ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
O:
	if C == 0 {
		E = aw
		goto N
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d4 = m.G21
	if d3 == d4 {
		goto aJ
	}
	D = e
	az = 0
	b4 = b + 36
	b5 = -2147483647
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C
	b6 = Fn1211(m, D, b4, b5, 0)
	a = m.M
	Fn1174(m, az)
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b7 {
		goto P
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = b8
	if b8 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
P:
	b9 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b9 {
		goto Q
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ca
	if ca != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
Q:
	if b6 != 0 {
		F = b6
		G = c
		goto E
	}
	goto M
aJ:
	ax = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < b0 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = b0 + 1
aL:
	b1 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < b1 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = b1 + 1
aM:
	b2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b2 {
		goto R
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b3
	if b3 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
R:
	D = ax
	az = ay
	b4 = b + 32
	b5 = 2
	goto aK
}
func Fn2244(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cq, b, ay, cr, P, az, ad, aA, ae, aB, cs, ct, af, aC, ag, aD int32
	var Q, cu, cv, cw, cx, cy, aE, ah, ai, aF, cz, aG, aH, aj, q, r int32
	var cA, cB, cC, cD, aI, cE, aJ, k, ak, cF, aK, cG, cH, c, cI, aL int32
	var cJ, aM, cK, cL, s, aN, aO, cM, aP, cN, cO, cP, cQ, aQ, cR, aR int32
	var cS, cT, e, aS, aT, cU, cV, cW, aU, aV, cX, cY, cZ, aW, c0, al int32
	var c1, w, aX, aY, c2, c3, c4, aZ, a0, f, x, c5, c6, am, an, a1 int32
	var a2, a3, a4, y, a5, t, a6, c7, c8, g, a7, a8, a9, ba, bb, bc int32
	var ao, c9, da, db, dc, bd, be, bf, bg, bh, dd, ap, de, z, bi, bj int32
	var df, dg, dh, bk, h, A, di, dj, aq, ar, bl, bm, bn, bo, u, bp int32
	var B, bq, dk, dl, i, br, bs, bt, bu, bv, bw, dm, dn, do, dp, bx int32
	var by, bz, bA, dq, dr, l, ds, bB, dt, bC, du, dv, j, bD, bE, bF int32
	var dw, bG, dx, bH, dy, dz, n, dA, dB, as, at, bI, bJ, bK, bL, v int32
	var R, bM, bN, dC, o, bO, C, bP, bQ, bR, bS, bT, bU, bV, au, bW int32
	var bX, d, bY, av, S, aw, bZ, b0, b1, D, E, F, b2, b3, G, H int32
	var T, U, b4, b5, V, b6, b7, I, J, b8, b9, W, ca, K, cb, cc int32
	var p, X, cd, ce, Y, cf, cg, L, Z, dD, dE, dF, aa, ch, ci, ab int32
	var cj, ck, cl, N int32
	var dG int64
	var dH, dI, dJ, ac, dK, dL, dM, O, ax, cm, cn, co, cp float64
	_, _ = cw, dF
	cq = m.G0
	b = cq - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ay = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cr
	dG = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dG
	if l3 == 0 {
		goto s
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if P < 0 {
		goto c
	}
	if P == 0 {
		goto s
	}
	az = l1 + l2<<2
	switch l2 {
	case 0:
		goto X
	case 1:
		goto t
	case 2:
		goto Y
	default:
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q + 29888
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q + 21920
	cu = m.G12
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = m.Env.PyErr_Format(m, cv, Q+104287, b)
	a = m.M
d:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ab == 0 {
		goto j
	}
	cj = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cj {
		goto j
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ck
	if ck != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
j:
	cl = m.G1
	Fn2089(m, cl+29865, 179, cl+1200)
	a = m.M
	N = 0
e:
	m.G0 = b + 80
	return N
c:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aa == 0 {
		goto d
	}
	ch = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ch {
		goto d
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ci
	if ci != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Z + 29888
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Z + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Z + 21920
	dD = m.G12
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = m.Env.PyErr_Format(m, dE, Z+104287, b+32)
	a = m.M
	goto c
aa:
	L = q + 2
	goto b
ab:
	L = q + 3
	goto b
f:
	cE = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[21])))
	k = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+60))
	cF = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(cF)+72))
	if aK == 0 {
		goto ac
	}
	cG = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, ak, aJ)
	a = m.M
	c = cG
ad:
	if c == 0 {
		goto ae
	}
	cI = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[22])))
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(cJ)+72))
	if aM == 0 {
		goto af
	}
	cK = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, c, aL)
	a = m.M
	s = cK
ag:
	if s != 0 {
		goto ah
	}
	d = 181
a:
	bY = m.G1
	Fn2089(m, bY+29865, d, bY+1200)
	a = m.M
u:
	K = 0
v:
	cb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cb {
		p = K
		goto k
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cc
	if cc != 0 {
		p = K
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	p = K
k:
	X = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if X == 0 {
		goto l
	}
	cd = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cd {
		goto l
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ce
	if ce != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
l:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Y == 0 {
		N = p
		goto e
	}
	cf = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cf {
		N = p
		goto e
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cg
	if cg != 0 {
		N = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	N = p
	goto e
w:
	aE = (2 - l2) & 3
	if aE == 0 {
		aj = l2
		goto ai
	}
	ah = l2
	ai = b + 56 + l2<<2
	aF = aE
aj:
	cz = *(*int32)(unsafe.Add(a, uint32(ai)))
	if cz == 0 {
		L = ah
		goto b
	}
	aG = ah + 1
	aH = aF + -1
	if aH != 0 {
		ah = aG
		ai = ai + 4
		aF = aH
		goto aj
	}
	aj = aG
ai:
	if uint32(l2+1) < 3 {
		goto f
	}
	q = aj
	r = b + 56 + aj<<2
ak:
	cA = *(*int32)(unsafe.Add(a, uint32(r)))
	if cA == 0 {
		L = q
		goto b
	}
	cB = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if cB != 0 {
		goto al
	}
	L = q + 1
	goto b
X:
	cx = m.G1
	cy = Fn2217(m, l3, az, b+64, b+56, l2, P, cx+29888)
	a = m.M
	if cy < 0 {
		goto c
	}
	goto w
s:
	if l2 != 2 {
		goto Z
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aC {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aC + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aD {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aD + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ag
	goto f
t:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aB {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aB + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ae
	cs = m.G1
	ct = Fn2217(m, l3, az, b+64, b+56, l2, P, cs+29888)
	a = m.M
	if ct < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto w
Y:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aA {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aA + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	goto t
al:
	cC = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if cC == 0 {
		goto aa
	}
	cD = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if cD == 0 {
		goto ab
	}
	aI = q + 4
	if aI != 2 {
		q = aI
		r = r + 16
		goto ak
	}
	goto f
ac:
	cH = m.Env.PyObject_GetAttr(m, ak, aJ)
	a = m.M
	c = cH
	goto ad
g:
	ca = m.G1
	Fn2089(m, ca+29865, W, ca+1200)
	a = m.M
	goto u
m:
	b8 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b8 {
		W = J
		goto g
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = b9
	if b9 != 0 {
		W = J
		goto g
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	W = J
	goto g
n:
	b7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b7 {
		K = k
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = b7 + 1
	K = k
	goto v
h:
	b6 = m.G1
	Fn2089(m, b6+29865, V, b6+1200)
	a = m.M
	goto u
x:
	b4 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b4 {
		V = T
		goto h
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = b5
	if b5 != 0 {
		V = T
		goto h
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	V = T
	goto h
i:
	if H == 0 {
		V = G
		goto h
	}
	T = G
	U = H
	goto x
o:
	b2 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b2 {
		G = E
		H = F
		goto i
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = b3
	if b3 != 0 {
		G = E
		H = F
		goto i
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	G = E
	H = F
	goto i
y:
	bZ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bZ {
		goto z
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b0
	if b0 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
z:
	b1 = 184
	if av == 0 {
		G = b1
		H = aw
		goto i
	}
	D = av
	E = b1
	F = aw
	goto o
p:
	ax = base.F64_div(ac, O)
	cm = base.F64_copysign(base.F64_sub(ax, base.F64_trunc(ax)), ax)
	cn = float64(0)
	if base.F64_lt(cm, cn) != 0 {
		goto aq
	}
	co = cn
ar:
	cp = base.F64_add(cm, co)
	x = m.Env.PyFloat_FromDouble(m, cp)
	a = m.M
	if x != 0 {
		goto as
	}
	D = f
	E = 183
	F = 0
	goto o
ae:
	a0 = m.G1
	Fn2089(m, a0+29865, 180, a0+1200)
	a = m.M
	p = 0
	goto k
af:
	cL = m.Env.PyObject_GetAttr(m, c, aL)
	a = m.M
	s = cL
	goto ag
ah:
	aN = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aN {
		goto A
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aO
	if aO != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
A:
	cM = m.G5
	if s == cM {
		goto n
	}
	aP = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cN = m.G29
	if aP != cN {
		goto at
	}
	dH = *(*float64)(unsafe.Add(a, uint32(k)+8))
	ac = dH
B:
	if base.F64_ne(ac, float64(-1)) != 0 {
		goto C
	}
	cP = m.Env.PyErr_Occurred(m)
	a = m.M
	if cP == 0 {
		goto C
	}
	d = 182
	goto a
at:
	cO = m.G28
	if aP == cO {
		dI = m.Env.PyLong_AsDouble(m, k)
		a = m.M
		ac = dI
		goto B
	}
	dJ = Fn2245(m, k)
	a = m.M
	ac = dJ
	goto B
C:
	cQ = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[22])))
	cR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(cR)+72))
	if aR == 0 {
		goto au
	}
	cS = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, c, aQ)
	a = m.M
	e = cS
av:
	aS = 182
	if e == 0 {
		d = aS
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cU = m.G29
	if aT != cU {
		goto aw
	}
	dK = *(*float64)(unsafe.Add(a, uint32(e)+8))
	O = dK
D:
	if base.F64_ne(O, float64(-1)) != 0 {
		goto E
	}
	cW = m.Env.PyErr_Occurred(m)
	a = m.M
	if cW == 0 {
		goto E
	}
	I = e
	J = 182
	goto m
au:
	cT = m.Env.PyObject_GetAttr(m, c, aQ)
	a = m.M
	e = cT
	goto av
aw:
	cV = m.G28
	if aT == cV {
		dL = m.Env.PyLong_AsDouble(m, e)
		a = m.M
		O = dL
		goto D
	}
	dM = Fn2245(m, e)
	a = m.M
	O = dM
	goto D
E:
	aU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aU {
		goto F
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aV
	if aV != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
F:
	if base.F64_ne(O, float64(0)) == 0 {
		cX = m.G1
		cY = m.G53
		cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
		m.Env.PyErr_SetString(m, cZ, cX+40588)
		a = m.M
		d = aS
		goto a
	}
	aW = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[23])))
	al = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[24])))
	c1 = *(*int32)(unsafe.Add(a, uint32(al)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, c0, al, c1)
	a = m.M
	if w == 0 {
		goto ax
	}
	aX = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aX {
		f = w
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aX + 1
	f = w
	goto p
ax:
	aY = m.Env.PyErr_Occurred(m)
	a = m.M
	if aY == 0 {
		goto G
	}
	c2 = m.G16
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = m.Env.PyErr_GivenExceptionMatches(m, aY, c3)
	a = m.M
	if c4 != 0 {
		goto ay
	}
	d = 183
	goto a
G:
	aZ = Fn2092(m, al)
	a = m.M
	if aZ != 0 {
		f = aZ
		goto p
	}
	d = 183
	goto a
ay:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto G
as:
	c5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c6 = m.G21
	if c5 == c6 {
		goto az
	}
	y = f
	a5 = b + 68
	t = 0
	a6 = -2147483646
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	c7 = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c8
	g = Fn2085(m, y, a5, a6)
	a = m.M
	if t == 0 {
		goto q
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a7 {
		goto q
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a8
	if a8 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
q:
	a9 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a9 {
		goto H
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ba
	if ba != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
H:
	bb = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bb {
		goto I
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bc
	if bc != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
I:
	ao = 183
	if g == 0 {
		d = ao
		goto a
	}
	c9 = m.G9
	if g == c9 {
		goto J
	}
	da = m.G10
	if g == da {
		goto J
	}
	db = m.G5
	if g != db {
		goto aB
	}
J:
	dc = m.G9
	be = base.B2i32(g == dc)
aC:
	bf = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bf {
		goto K
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bg
	if bg != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
K:
	if be != 0 {
		goto n
	}
	bh = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[23])))
	ap = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[24])))
	de = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, dd, ap, de)
	a = m.M
	if z == 0 {
		goto aD
	}
	bi = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bi {
		h = z
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bi + 1
	h = z
L:
	A = m.Env.PyFloat_FromDouble(m, cp)
	a = m.M
	if A != 0 {
		goto aE
	}
	T = 183
	U = h
	goto x
aq:
	co = float64(1)
	goto ar
az:
	am = *(*int32)(unsafe.Add(a, uint32(f)+8))
	an = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < a1 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = a1 + 1
aF:
	a2 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < a2 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = a2 + 1
aG:
	a3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a3 {
		goto M
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a4
	if a4 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
M:
	y = am
	a5 = b + 64
	t = an
	a6 = 3
	goto aA
aB:
	bd = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= bd {
		be = bd
		goto aC
	}
	I = g
	J = 183
	goto m
aD:
	bj = m.Env.PyErr_Occurred(m)
	a = m.M
	if bj == 0 {
		goto aH
	}
	df = m.G16
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = m.Env.PyErr_GivenExceptionMatches(m, bj, dg)
	a = m.M
	if dh == 0 {
		d = ao
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aH:
	bk = Fn2092(m, ap)
	a = m.M
	if bk == 0 {
		d = ao
		goto a
	}
	h = bk
	goto L
aE:
	di = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dj = m.G21
	if di == dj {
		goto aI
	}
	u = 0
	bp = b + 68
	B = h
	bq = -2147483646
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dl
	i = Fn2085(m, B, bp, bq)
	a = m.M
	if u == 0 {
		goto r
	}
	br = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < br {
		goto r
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bs
	if bs != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
r:
	bt = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bt {
		goto N
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bu
	if bu != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
N:
	bv = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bv {
		goto O
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bw
	if bw != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
O:
	if i != 0 {
		goto aK
	}
	d = 183
	goto a
aI:
	aq = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bl {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bl + 1
aL:
	bm = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bm {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bm + 1
aM:
	bn = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bn {
		goto P
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bo
	if bo != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
P:
	u = ar
	bp = b + 64
	B = aq
	bq = 3
	goto aJ
aK:
	dm = m.G9
	if i == dm {
		goto Q
	}
	dn = m.G10
	if i == dn {
		goto Q
	}
	do = m.G5
	if i != do {
		goto aN
	}
Q:
	dp = m.G9
	by = base.B2i32(i == dp)
aO:
	bz = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bz {
		goto R
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bA
	if bA != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
R:
	if by != 0 {
		goto n
	}
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[27])))
	l = Fn2082(m, dr)
	a = m.M
	if l != 0 {
		goto aP
	}
	d = 184
	goto a
aN:
	bx = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= bx {
		by = bx
		goto aO
	}
	I = i
	J = 183
	goto m
aP:
	ds = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[28])))
	dt = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(dt)+72))
	if bC == 0 {
		goto aQ
	}
	du = m.T0[bC].(func(*base.Module, int32, int32) int32)(m, l, bB)
	a = m.M
	j = du
aR:
	if j != 0 {
		goto aS
	}
	bD = 0
	av = bD
	S = l
	aw = bD
	goto y
aQ:
	dv = m.Env.PyObject_GetAttr(m, l, bB)
	a = m.M
	j = dv
	goto aR
aS:
	bE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bE {
		goto S
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bF
	if bF != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
S:
	dw = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[22])))
	dx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(dx)+72))
	if bH == 0 {
		goto aT
	}
	dy = m.T0[bH].(func(*base.Module, int32, int32) int32)(m, c, bG)
	a = m.M
	n = dy
aU:
	if n != 0 {
		goto aV
	}
	D = j
	E = 184
	F = 0
	goto o
aT:
	dz = m.Env.PyObject_GetAttr(m, c, bG)
	a = m.M
	n = dz
	goto aU
aV:
	dA = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dB = m.G21
	if dA == dB {
		goto aW
	}
	v = j
	R = 0
	bM = b + 68
	bN = -2147483648
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	dC = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[29])))
	if o == 0 {
		av = v
		S = n
		aw = R
		goto y
	}
	bO = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bO {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bO + 1
aY:
	C = m.Env.PyObject_Vectorcall(m, v, bM, bN, o)
	a = m.M
	Fn2065(m, R)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bP {
		goto T
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bQ
	if bQ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
T:
	bR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bR {
		goto U
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bS
	if bS != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
U:
	bT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bT {
		goto V
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bU
	if bU != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
V:
	if C != 0 {
		goto aZ
	}
	W = 184
	goto g
aW:
	as = *(*int32)(unsafe.Add(a, uint32(j)+8))
	at = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bI {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bI + 1
a0:
	bJ = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bJ {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bJ + 1
a1:
	bK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bK {
		goto W
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bL
	if bL != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
W:
	v = as
	R = at
	bM = b + 64
	bN = 1
	goto aX
aZ:
	bV = 0
	Fn2126(m, C, bV, bV)
	a = m.M
	au = 184
	bW = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bW {
		d = au
		goto a
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bX
	if bX != 0 {
		d = au
		goto a
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	d = au
	goto a
}
func Fn2299(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a2, c6, b, a3, T, a4, au, a5, av, a6, aw, a7, c7, c8, ax, a8 int32
	var ay, a9, az, ba, U, c9, da, db, dc, dd, bb, bc, aA, aB, de, aC int32
	var aD, B, C, df, dg, dh, di, bd, D, d, be, V, aE, dj, bf, dk int32
	var bg, dl, dm, e, W, dn, bh, do, bi, dp, dq, E, bj, bk, bl, bm int32
	var bn, dr, ds, bo, dt, bp, du, dv, f, dw, bq, dx, br, dy, dz, K int32
	var bs, bt, dA, bu, dB, bv, dC, dD, aF, t, u, bw, F, bx, by, aG int32
	var bz, bA, v, aH, dE, dF, k, dG, bB, dH, bC, dI, dJ, g, bD, bE int32
	var dK, dL, aI, aJ, bF, bG, bH, bI, X, bJ, G, bK, dM, w, bL, L int32
	var bM, bN, bO, bP, bQ, N, bR, bS, dN, bT, dO, bU, dP, dQ, h, O int32
	var x, dR, bV, dS, bW, dT, dU, H, bX, bY, bZ, b0, dV, dW, b1, dX int32
	var b2, dY, dZ, i, d0, b3, d1, b4, d2, d3, P, b5, b6, d4, b7, d5 int32
	var b8, d6, d7, aK, c, d8, b9, I, aL, ca, cb, cc, cd, ce, Y, cf int32
	var d9, ea, l, aM, eb, cg, ec, ch, ed, ee, j, ci, cj, ck, ef, eg int32
	var aN, aO, cl, cm, cn, co, J, cp, Z, cq, eh, y, cr, Q, cs, ct int32
	var cu, cv, cw, cx, cy, cz, aP, cA, cB, cC, aQ, aa, ab, cD, aR, aS int32
	var aT, cE, cF, cG, ac, ad, cH, ae, af, ag, ah, cI, n, o, p, q int32
	var r, s, aU, aV, cJ, cK, cL, cM, cN, aW, aX, aY, aZ, a0, ai, a1 int32
	var aj, cO, ak, al, am, cP, cQ, z, A, cR, cS, an, cT, cU, ao, cV int32
	var cW, ap, cX, cY, R, aq, ei, ej, ek, ar, cZ, c0, as, c1, c2, at int32
	var c3, c4, c5, S int32
	var el, em int64
	_, _ = db, ek
	a2 = 0
	c6 = m.G0
	b = c6 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	a3 = m.G1
	el = *(*int64)(unsafe.Add(a, uint32(a3)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = el
	em = *(*int64)(unsafe.Add(a, uint32(a3)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = em
	if l3 == a2 {
		goto t
	}
	T = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if T < 0 {
		goto c
	}
	if T == 0 {
		goto t
	}
	a4 = l1 + l2<<2
	switch l2 {
	case 0:
		goto Q
	case 1:
		goto u
	case 2:
		goto v
	case 3:
		goto R
	default:
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = U + 29202
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = U + 21920
	c9 = m.G12
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = m.Env.PyErr_Format(m, da, U+104287, b)
	a = m.M
d:
	as = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if as == 0 {
		goto h
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < c1 {
		goto h
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = c2
	if c2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
h:
	at = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if at == 0 {
		goto i
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < c3 {
		goto i
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = c4
	if c4 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
i:
	c5 = m.G1
	Fn2089(m, c5+29179, 498, c5+1200)
	a = m.M
	S = 0
e:
	m.G0 = b + 96
	return S
c:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ar == 0 {
		goto d
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cZ {
		goto d
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = c0
	if c0 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aq + 29202
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aq + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aq + 21920
	ei = m.G12
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = m.Env.PyErr_Format(m, ej, aq+104287, b+32)
	a = m.M
	goto c
T:
	R = C + 2
	goto b
U:
	R = C + 3
	goto b
V:
	R = l2 + aB
	goto b
f:
	D = *(*int32)(unsafe.Add(a, uint32(b)+88))
	d = *(*int32)(unsafe.Add(a, uint32(b)+84))
	be = 0
	V = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aE = m.Env.PyObject_Size(m, V)
	a = m.M
	if aE != -1 {
		goto W
	}
	aU = 0
	aV = 499
w:
	cJ = 0
	cK = aU
	cL = cJ
	cM = cJ
	cN = aV
X:
	aW = 0
	aX = cK
	aY = cL
	aZ = cM
	a0 = aW
	ai = aW
	a1 = cN
	aj = aW
x:
	Fn2065(m, a0)
	a = m.M
	Fn2065(m, aY)
	a = m.M
	Fn2065(m, aX)
	a = m.M
	Fn2065(m, aZ)
	a = m.M
	cO = m.G1
	Fn2089(m, cO+29179, a1, cO+1200)
	a = m.M
	if aj == 0 {
		z = ai
		A = be
		goto j
	}
	ak = ai
	al = be
	am = aj
Y:
	cP = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cP {
		z = ak
		A = al
		goto j
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cQ
	if cQ != 0 {
		z = ak
		A = al
		goto j
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	z = ak
	A = al
j:
	if z == 0 {
		goto k
	}
	cR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cR {
		goto k
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cS
	if cS != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
k:
	an = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if an == 0 {
		goto l
	}
	cT = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cT {
		goto l
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cU
	if cU != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
l:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ao == 0 {
		goto m
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cV {
		goto m
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cW
	if cW != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
m:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ap == 0 {
		S = A
		goto e
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cX {
		S = A
		goto e
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cY
	if cY != 0 {
		S = A
		goto e
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	S = A
	goto e
y:
	bb = 3
	bc = l2 & bb
	if bc == bb {
		aD = l2
		goto Z
	}
	aA = b + 80 + l2<<2
	aB = 0
aa:
	de = *(*int32)(unsafe.Add(a, uint32(aA)))
	if de == 0 {
		goto V
	}
	aC = aB + 1
	if bc^aC != 3 {
		aA = aA + 4
		aB = aC
		goto aa
	}
	aD = l2 + aC
Z:
	if uint32(l2) < 3 {
		goto f
	}
	B = b + 80 + aD<<2
	C = aD
ab:
	df = *(*int32)(unsafe.Add(a, uint32(B)))
	if df == 0 {
		R = C
		goto b
	}
	dg = *(*int32)(unsafe.Add(a, uint32(B+4)))
	if dg != 0 {
		goto ac
	}
	R = C + 1
	goto b
Q:
	dc = m.G1
	dd = Fn2217(m, l3, a4, b+64, b+80, l2, T, dc+29202)
	a = m.M
	if dd < 0 {
		goto c
	}
	goto y
t:
	if l2 != 3 {
		goto S
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < a8 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = a8 + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < a9 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = a9 + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ba {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = ba + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = az
	goto f
u:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	a7 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < a7 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = a7 + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aw
	c7 = m.G1
	c8 = Fn2217(m, l3, a4, b+64, b+80, l2, T, c7+29202)
	a = m.M
	if c8 < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto y
v:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < a6 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = a6 + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = av
	goto u
R:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < a5 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = a5 + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = au
	goto v
ac:
	dh = *(*int32)(unsafe.Add(a, uint32(B+8)))
	if dh == 0 {
		goto T
	}
	di = *(*int32)(unsafe.Add(a, uint32(B+12)))
	if di == 0 {
		goto U
	}
	bd = C + 4
	if bd != 3 {
		B = B + 16
		C = bd
		goto ab
	}
	goto f
W:
	dj = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[21])))
	dk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(dk)+72))
	if bg == 0 {
		goto aj
	}
	dl = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, d, bf)
	a = m.M
	e = dl
ak:
	W = 501
	if e == 0 {
		goto z
	}
	dn = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[32])))
	do = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(do)+72))
	if bi == 0 {
		goto al
	}
	dp = m.T0[bi].(func(*base.Module, int32, int32) int32)(m, e, bh)
	a = m.M
	E = dp
am:
	if E != 0 {
		goto an
	}
	bj = 0
	cK = bj
	cL = e
	cM = bj
	cN = W
	goto X
aj:
	dm = m.Env.PyObject_GetAttr(m, d, bf)
	a = m.M
	e = dm
	goto ak
z:
	aU = 0
	aV = W
	goto w
al:
	dq = m.Env.PyObject_GetAttr(m, e, bh)
	a = m.M
	E = dq
	goto am
an:
	bk = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bk {
		goto A
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bl
	if bl != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	bm = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bm {
		goto B
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bn
	if bn != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
B:
	dr = m.G5
	if E == dr {
		goto ao
	}
	ds = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[21])))
	dt = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(dt)+72))
	if bp == 0 {
		goto ap
	}
	du = m.T0[bp].(func(*base.Module, int32, int32) int32)(m, d, bo)
	a = m.M
	f = du
aq:
	if f == 0 {
		goto z
	}
	dw = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[32])))
	dx = *(*int32)(unsafe.Add(a, uint32(f)+4))
	br = *(*int32)(unsafe.Add(a, uint32(dx)+72))
	if br == 0 {
		goto ar
	}
	dy = m.T0[br].(func(*base.Module, int32, int32) int32)(m, f, bq)
	a = m.M
	K = dy
as:
	if K == 0 {
		aU = f
		aV = W
		goto w
	}
	bs = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bs {
		u = K
		goto n
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bt
	if bt != 0 {
		u = K
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	u = K
n:
	bw = 502
	F = m.Env.PyLong_FromSsize_t(m, aE)
	a = m.M
	if F != 0 {
		goto at
	}
	aa = 0
	ab = bw
o:
	cD = 0
	ae = aa
	af = cD
	ag = cD
	ah = ab
p:
	cI = 0
	n = ae
	o = af
	p = ag
	q = cI
	r = cI
	s = ah
a:
	aX = n
	aY = o
	aZ = p
	a0 = q
	ai = r
	a1 = s
	aj = u
	goto x
ao:
	dA = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[33])))
	dB = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(dB)+72))
	if bv == 0 {
		goto au
	}
	dC = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, D, bu)
	a = m.M
	aF = dC
av:
	t = 0
	if aF == t {
		aX = t
		aY = t
		aZ = t
		a0 = t
		ai = t
		a1 = W
		aj = t
		goto x
	}
	u = aF
	goto n
ap:
	dv = m.Env.PyObject_GetAttr(m, d, bo)
	a = m.M
	f = dv
	goto aq
ar:
	dz = m.Env.PyObject_GetAttr(m, f, bq)
	a = m.M
	K = dz
	goto as
au:
	dD = m.Env.PyObject_GetAttr(m, D, bu)
	a = m.M
	aF = dD
	goto av
g:
	cH = 0
	ae = cH
	af = ac
	ag = cH
	ah = ad
	goto p
C:
	ae = cE
	af = cF
	ag = 0
	ah = cG
	goto p
q:
	ae = 0
	af = aR
	ag = aS
	ah = aT
	goto p
at:
	bx = 0
	by = Fn2271(m, F, u)
	a = m.M
	if !(bx <= by) {
		aG = 0
		n = bx
		o = aG
		p = aG
		q = F
		r = aG
		s = bw
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bz {
		goto D
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bA
	if bA != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
D:
	if by == 0 {
		goto aw
	}
	v = 503
	aH = 0
	dE = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[27])))
	k = Fn2082(m, dF)
	a = m.M
	if k == aH {
		ac = aH
		ad = v
		goto g
	}
	dG = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[34])))
	dH = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(dH)+72))
	if bC == 0 {
		goto ax
	}
	dI = m.T0[bC].(func(*base.Module, int32, int32) int32)(m, k, bB)
	a = m.M
	g = dI
ay:
	if g == 0 {
		cE = k
		cF = aH
		cG = v
		goto C
	}
	bD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bD {
		goto E
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bE
	if bE != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
E:
	dK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dL = m.G21
	if dK == dL {
		goto az
	}
	X = 0
	bJ = b + 68
	G = g
	bK = -2147483648
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = X
	dM = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[35])))
	if w == 0 {
		aR = X
		aS = G
		aT = v
		goto q
	}
	bL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bL {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bL + 1
aB:
	L = m.Env.PyObject_Vectorcall(m, G, bJ, bK, w)
	a = m.M
	Fn2065(m, X)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bM {
		goto F
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bN
	if bN != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
F:
	bO = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bO {
		goto G
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bP
	if bP != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
G:
	if L != 0 {
		goto aC
	}
	bQ = 0
	aR = bQ
	aS = bQ
	aT = v
	goto q
aw:
	dN = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[21])))
	dO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(dO)+72))
	if bU == 0 {
		goto aD
	}
	dP = m.T0[bU].(func(*base.Module, int32, int32) int32)(m, d, bT)
	a = m.M
	h = dP
aE:
	O = 505
	x = 0
	if h == x {
		ac = x
		ad = O
		goto g
	}
	dR = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[36])))
	dS = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(dS)+72))
	if bW == 0 {
		goto aF
	}
	dT = m.T0[bW].(func(*base.Module, int32, int32) int32)(m, h, bV)
	a = m.M
	H = dT
aG:
	if H == 0 {
		aR = x
		aS = h
		aT = O
		goto q
	}
	bX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bX {
		goto H
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bY
	if bY != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
H:
	bZ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bZ {
		goto I
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = b0
	if b0 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
I:
	dV = m.G5
	if H == dV {
		goto aH
	}
	dW = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[21])))
	dX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(dX)+72))
	if b2 == 0 {
		goto aI
	}
	dY = m.T0[b2].(func(*base.Module, int32, int32) int32)(m, d, b1)
	a = m.M
	i = dY
aJ:
	if i == 0 {
		ac = x
		ad = O
		goto g
	}
	d0 = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[36])))
	d1 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(d1)+72))
	if b4 == 0 {
		goto aK
	}
	d2 = m.T0[b4].(func(*base.Module, int32, int32) int32)(m, i, b3)
	a = m.M
	P = d2
aL:
	if P == 0 {
		cE = i
		cF = x
		cG = O
		goto C
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b5 {
		c = P
		goto r
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b6
	if b6 != 0 {
		c = P
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	c = P
r:
	d8 = m.G5
	if c == d8 {
		goto J
	}
	b9 = 506
	I = m.Env.PyLong_FromSsize_t(m, aE)
	a = m.M
	if I != 0 {
		goto aM
	}
	aL = 0
	n = aL
	o = x
	p = aL
	q = aL
	r = c
	s = b9
	goto a
ax:
	dJ = m.Env.PyObject_GetAttr(m, k, bB)
	a = m.M
	g = dJ
	goto ay
az:
	aI = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bF {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bF + 1
aN:
	bG = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bG {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bG + 1
aO:
	bH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bH {
		goto K
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bI
	if bI != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
K:
	X = aJ
	bJ = b + 64
	G = aI
	bK = 1
	goto aA
aC:
	N = 0
	Fn2126(m, L, N, N)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bR {
		aa = N
		ab = v
		goto o
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bS
	if bS != 0 {
		aa = N
		ab = v
		goto o
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	aa = N
	ab = v
	goto o
aD:
	dQ = m.Env.PyObject_GetAttr(m, d, bT)
	a = m.M
	h = dQ
	goto aE
aF:
	dU = m.Env.PyObject_GetAttr(m, h, bV)
	a = m.M
	H = dU
	goto aG
aH:
	d4 = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[37])))
	d5 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(d5)+72))
	if b8 == 0 {
		goto aP
	}
	d6 = m.T0[b8].(func(*base.Module, int32, int32) int32)(m, D, b7)
	a = m.M
	aK = d6
aQ:
	if aK == 0 {
		ac = x
		ad = O
		goto g
	}
	c = aK
	goto r
aI:
	dZ = m.Env.PyObject_GetAttr(m, d, b1)
	a = m.M
	i = dZ
	goto aJ
aK:
	d3 = m.Env.PyObject_GetAttr(m, i, b3)
	a = m.M
	P = d3
	goto aL
aP:
	d7 = m.Env.PyObject_GetAttr(m, D, b7)
	a = m.M
	aK = d7
	goto aQ
s:
	aQ = 0
	n = aP
	o = aQ
	p = aQ
	q = aQ
	r = c
	s = Y
	goto a
J:
	cC = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cC {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = cC + 1
aR:
	ak = c
	al = V
	am = u
	goto Y
aM:
	ca = 0
	cb = Fn2232(m, I, c)
	a = m.M
	if !(ca <= cb) {
		cc = 0
		n = cc
		o = cc
		p = ca
		q = I
		r = c
		s = b9
		goto a
	}
	cd = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cd {
		goto L
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ce
	if ce != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
L:
	if cb == 0 {
		goto J
	}
	Y = 507
	cf = 0
	d9 = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[27])))
	l = Fn2082(m, ea)
	a = m.M
	if l == 0 {
		aM = 0
		n = aM
		o = aM
		p = cf
		q = aM
		r = c
		s = Y
		goto a
	}
	eb = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[38])))
	ec = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(ec)+72))
	if ch == 0 {
		goto aS
	}
	ed = m.T0[ch].(func(*base.Module, int32, int32) int32)(m, l, cg)
	a = m.M
	j = ed
aT:
	if j != 0 {
		goto aU
	}
	ci = 0
	n = l
	o = ci
	p = cf
	q = ci
	r = c
	s = Y
	goto a
aS:
	ee = m.Env.PyObject_GetAttr(m, l, cg)
	a = m.M
	j = ee
	goto aT
aU:
	cj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cj {
		goto M
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ck
	if ck != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
M:
	ef = *(*int32)(unsafe.Add(a, uint32(j)+4))
	eg = m.G21
	if ef == eg {
		goto aV
	}
	J = j
	cp = b + 68
	Z = 0
	cq = -2147483648
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	eh = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[35])))
	if y == 0 {
		cx = J
		cy = Z
		goto aX
	}
	cr = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cr {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = cr + 1
aY:
	Q = m.Env.PyObject_Vectorcall(m, J, cp, cq, y)
	a = m.M
	Fn2065(m, Z)
	a = m.M
	cs = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cs {
		goto N
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ct
	if ct != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
N:
	cu = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cu {
		goto O
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cv
	if cv != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
O:
	if Q != 0 {
		goto aZ
	}
	cw = 0
	cx = cw
	cy = cw
aX:
	cz = 0
	n = cz
	o = cx
	p = cy
	q = cz
	r = c
	s = Y
	goto a
aV:
	aN = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cl {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = cl + 1
a0:
	cm = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < cm {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = cm + 1
a1:
	cn = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cn {
		goto P
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = co
	if co != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
P:
	J = aN
	cp = b + 64
	Z = aO
	cq = 1
	goto aW
aZ:
	aP = 0
	Fn2126(m, Q, aP, aP)
	a = m.M
	cA = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cA {
		goto s
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cB
	if cB != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto s
}
func Fn2835(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cW, b, U, cX, am, an, aO, ao, aP, ap, cY, cZ, aQ, c0, aR, c1 int32
	var aS, u, aT, c2, aU, c3, aV, v, aW, c4, aX, c5, aY, w, aZ, c6 int32
	var a0, c7, a1, x, c8, aq, c9, a2, V, W, g, ar, a3, as, a4, da int32
	var p, db, a5, a6, dc, a7, dd, de, a8, at, df, dg, y, dh, di, a9 int32
	var X, dj, dk, dl, ba, dm, au, dn, z, bb, bc, do, dp, dq, bd, d int32
	var dr, be, ds, bf, dt, du, e, bg, bh, dv, dw, av, aw, bi, bj, bk int32
	var bl, q, bm, i, bn, dx, dy, ax, dz, dA, j, bo, Y, bp, bq, br int32
	var bs, bt, bu, bv, bw, bx, by, bz, A, B, C, D, E, F, G, H int32
	var bA, dB, ay, dC, I, bB, bC, dD, dE, dF, bD, c, bE, dG, az, dH int32
	var J, bF, bG, dI, dJ, dK, bH, f, dL, dM, aA, aB, bI, bJ, bK, bL int32
	var r, k, bM, bN, bO, dN, l, bP, s, bQ, bR, bS, bT, bU, bV, bW int32
	var bX, bY, dO, dP, aC, aD, bZ, b0, b1, b2, n, t, b3, b4, b5, dQ int32
	var o, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, aE, cg, ch, ci, aF int32
	var K, aG, aH, cj, ck, L, cl, cm, aI, aJ, aK, N, aL, aM, cn, co int32
	var O, P, Q, R, cp, cq, cr, cs, ct, cu, h, cv, S, Z, cw, cx int32
	var aa, cy, cz, ab, cA, cB, ac, cC, cD, ad, cE, cF, ae, cG, cH, cI int32
	var af, dR, dS, dT, ag, cJ, cK, ah, cL, cM, ai, cN, cO, aj, cP, cQ int32
	var ak, cR, cS, al, cT, cU, cV, T int32
	var aN, dU, dV, dW int64
	_, _ = dl, dT
	cW = m.G0
	b = cW - 128
	m.G0 = b
	aN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aN
	U = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cX
	dU = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dW
	if l3 == 0 {
		goto w
	}
	am = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if am < 0 {
		goto e
	}
	if am == 0 {
		goto w
	}
	switch l2 {
	case 0:
		goto x
	case 1:
		goto y
	case 2:
		goto Y
	default:
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = X + 38142
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = X + 21920
	dj = m.G12
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = m.Env.PyErr_Format(m, dk, X+104287, b)
	a = m.M
c:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ah == 0 {
		goto f
	}
	cL = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cL {
		goto f
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cM
	if cM != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
f:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ai == 0 {
		goto g
	}
	cN = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cN {
		goto g
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cO
	if cO != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
g:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aj == 0 {
		goto h
	}
	cP = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cP {
		goto h
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cQ
	if cQ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
h:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ak == 0 {
		goto i
	}
	cR = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cR {
		goto i
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cS
	if cS != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
i:
	al = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if al == 0 {
		goto j
	}
	cT = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cT {
		goto j
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cU
	if cU != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
j:
	cV = m.G1
	Fn2648(m, cV+38116, 2682, cV+2613)
	a = m.M
	T = 0
d:
	m.G0 = b + 128
	return T
e:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ag == 0 {
		goto c
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cJ {
		goto c
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cK
	if cK != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	goto c
z:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = cI
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = af + 38142
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = af + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = af + 21920
	dR = m.G12
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = m.Env.PyErr_Format(m, dS, af+104287, b+32)
	a = m.M
	goto e
A:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if Z == 0 {
		goto k
	}
	cw = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cw {
		goto k
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cx
	if cx != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
k:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aa == 0 {
		goto l
	}
	cy = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cy {
		goto l
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cz
	if cz != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
l:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ab == 0 {
		goto m
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cA {
		goto m
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cB
	if cB != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
m:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ac == 0 {
		goto n
	}
	cC = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cC {
		goto n
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cD
	if cD != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
n:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ad == 0 {
		goto o
	}
	cE = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cE {
		goto o
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cF
	if cF != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
o:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ae == 0 {
		T = S
		goto d
	}
	cG = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cG {
		T = S
		goto d
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cH
	if cH != 0 {
		T = S
		goto d
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	T = S
	goto d
a:
	cv = m.G1
	Fn2648(m, cv+38116, h, cv+2613)
	a = m.M
	S = 0
	goto A
B:
	if O == 0 {
		goto p
	}
	cp = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cp {
		goto p
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cq
	if cq != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
p:
	if Q == 0 {
		goto q
	}
	cr = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cr {
		goto q
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cs
	if cs != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
q:
	if P == 0 {
		h = R
		goto a
	}
	ct = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ct {
		h = R
		goto a
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cu
	if cu != 0 {
		h = R
		goto a
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	h = R
	goto a
r:
	cn = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cn {
		goto C
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = co
	if co != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
C:
	O = aJ
	P = aK
	Q = aM
	R = aL
	goto B
D:
	aI = 0
	aJ = aI
	aK = aI
	N = cl
	aL = cm
	aM = aI
	goto r
E:
	cl = c
	cm = 2729
	goto D
F:
	if K == 0 {
		goto s
	}
	cj = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cj {
		goto s
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ck
	if ck != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
s:
	L = 0
	if aG == L {
		O = aF
		P = L
		Q = L
		R = aH
		goto B
	}
	aJ = aF
	aK = L
	N = aG
	aL = aH
	aM = L
	goto r
b:
	bA = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[43])))
	ay = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[44])))
	dC = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, dB, ay, dC)
	a = m.M
	if I == 0 {
		goto aa
	}
	bB = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bB {
		c = I
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bB + 1
	c = I
G:
	bE = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[43])))
	az = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[44])))
	dH = *(*int32)(unsafe.Add(a, uint32(az)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, dG, az, dH)
	a = m.M
	if J == 0 {
		goto ab
	}
	bF = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bF {
		f = J
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bF + 1
	f = J
H:
	dL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dM = m.G21
	if dL == dM {
		goto ac
	}
	r = f
	k = 0
	bM = G
	bN = -2147483648
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = F
	bO = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dN
	l = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[46])))
	if l == 0 {
		bX = r
		bY = k
		goto ae
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bP {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bP + 1
af:
	s = m.Env.PyObject_Vectorcall(m, r, bM, bN, l)
	a = m.M
	if k == 0 {
		goto t
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bQ {
		goto t
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bR
	if bR != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
t:
	bS = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bS {
		goto I
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bT
	if bT != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
I:
	bU = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bU {
		goto J
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bV
	if bV != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
J:
	if s != 0 {
		goto ag
	}
	bW = 0
	bX = bW
	bY = bW
ae:
	aJ = 0
	aK = bX
	N = c
	aL = 2729
	aM = bY
	goto r
ah:
	ba = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[43])))
	au = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[47])))
	dn = *(*int32)(unsafe.Add(a, uint32(au)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, dm, au, dn)
	a = m.M
	if z == 0 {
		goto ai
	}
	bb = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bb {
		d = z
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bb + 1
	d = z
K:
	dr = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[48])))
	ds = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(ds)+72))
	if bf == 0 {
		goto aj
	}
	dt = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, d, be)
	a = m.M
	e = dt
ak:
	if e != 0 {
		goto al
	}
	cl = d
	cm = 2721
	goto D
w:
	if l2 != 2 {
		goto Z
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < a3 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = a3 + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < a4 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = a4 + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = as
	da = m.G5
	p = *(*int32)(unsafe.Add(a, uint32(da)))
	if p < 1073741824 {
		goto ao
	}
	db = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = db
ap:
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a6
	dc = *(*int32)(unsafe.Add(a, uint32(a6)))
	at = dc
aq:
	df = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = df
	if 1073741823 < at {
		goto L
	}
	dg = m.G5
	*(*int32)(unsafe.Add(a, uint32(dg))) = at + 1
L:
	y = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	dh = *(*int32)(unsafe.Add(a, uint32(b)+64))
	di = *(*int32)(unsafe.Add(a, uint32(b)+68))
	a9 = b + 96 | 4
	A = y
	B = y
	C = y
	D = y
	E = di
	F = dh
	G = a9
	H = a9
	goto b
x:
	ap = 0
	cY = m.G1
	cZ = Fn2754(m, l3, l1+l2<<2, b+96, ap, b+64, l2, am, cY+38142, ap)
	a = m.M
	if cZ < ap {
		goto e
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aQ != 0 {
		u = aQ
		goto ar
	}
	c0 = m.G5
	aR = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < aR {
		goto as
	}
	c1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c1))) = aR + 1
as:
	aS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aS
	u = aS
ar:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aT != 0 {
		v = aT
		goto at
	}
	c2 = m.G5
	aU = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < aU {
		goto au
	}
	c3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c3))) = aU + 1
au:
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aV
	v = aV
at:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aW != 0 {
		w = aW
		goto av
	}
	c4 = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < aX {
		goto aw
	}
	c5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c5))) = aX + 1
aw:
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aY
	w = aY
av:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aZ != 0 {
		x = aZ
		goto ax
	}
	c6 = m.G5
	a0 = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < a0 {
		goto ay
	}
	c7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c7))) = a0 + 1
ay:
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a1
	x = a1
ax:
	if 1 < uint32(l2) {
		goto M
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if c8 == 0 {
		cI = l2
		goto z
	}
	aq = l2 + 1
	if aq == 2 {
		goto M
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(b+64+aq<<2)))
	if c9 == 0 {
		cI = aq
		goto z
	}
M:
	a2 = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(b)+68))
	W = *(*int32)(unsafe.Add(a, uint32(b)+64))
	g = b + 96 | 4
	if u != a2 {
		goto ah
	}
	A = a2
	B = v
	C = w
	D = x
	E = V
	F = W
	G = g
	H = g
	goto b
y:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aP {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aP + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ao
	goto x
Y:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aO {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aO + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = an
	goto y
aB:
	a7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a7))) = p + 2
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a7
	if p < 1073741822 {
		goto aC
	}
	dd = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dd
	goto L
ao:
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a5))) = p + 1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a5
	if p != 1073741823 {
		goto aB
	}
	goto ap
aC:
	de = m.G5
	a8 = p + 3
	*(*int32)(unsafe.Add(a, uint32(de))) = a8
	at = a8
	goto aq
ai:
	bc = m.Env.PyErr_Occurred(m)
	a = m.M
	if bc == 0 {
		goto N
	}
	do = m.G16
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = m.Env.PyErr_GivenExceptionMatches(m, bc, dp)
	a = m.M
	if dq != 0 {
		goto aD
	}
	h = 2721
	goto a
N:
	bd = Fn2664(m, au)
	a = m.M
	if bd != 0 {
		d = bd
		goto K
	}
	h = 2721
	goto a
aD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto N
aj:
	du = m.Env.PyObject_GetAttr(m, d, be)
	a = m.M
	e = du
	goto ak
al:
	bg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bg {
		goto O
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bh
	if bh != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
O:
	dv = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dw = m.G21
	if dv == dw {
		goto aE
	}
	q = e
	bm = b + 96 | 4
	i = 0
	bn = -2147483646
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = i
	dx = m.G42
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dy
	ax = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dA
	j = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[51])))
	if j == 0 {
		bw = q
		bx = i
		goto aG
	}
	bo = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bo {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bo + 1
aH:
	Y = m.Env.PyObject_Vectorcall(m, q, bm, bn, j)
	a = m.M
	if i == 0 {
		goto u
	}
	bp = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bp {
		goto u
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bq
	if bq != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	br = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < br {
		goto P
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bs
	if bs != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
P:
	bt = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bt {
		goto Q
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bu
	if bu != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Q:
	if Y != 0 {
		goto aI
	}
	bv = 0
	bw = bv
	bx = bv
aG:
	aF = bw
	K = bx
	aG = 0
	aH = 2721
	goto F
aE:
	av = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bi {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bi + 1
aJ:
	bj = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bj {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bj + 1
aK:
	bk = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bk {
		goto R
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bl
	if bl != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
R:
	q = av
	bm = b + 96
	i = aw
	bn = 3
	goto aF
aI:
	by = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < by {
		A = u
		B = v
		C = w
		D = x
		E = V
		F = W
		G = g
		H = g
		goto b
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bz
	if bz != 0 {
		A = u
		B = v
		C = w
		D = x
		E = V
		F = W
		G = g
		H = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	A = u
	B = v
	C = w
	D = x
	E = V
	F = W
	G = g
	H = g
	goto b
aa:
	bC = m.Env.PyErr_Occurred(m)
	a = m.M
	if bC == 0 {
		goto S
	}
	dD = m.G16
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = m.Env.PyErr_GivenExceptionMatches(m, bC, dE)
	a = m.M
	if dF != 0 {
		goto aL
	}
	h = 2727
	goto a
S:
	bD = Fn2664(m, ay)
	a = m.M
	if bD != 0 {
		c = bD
		goto G
	}
	h = 2727
	goto a
aL:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto S
ab:
	bG = m.Env.PyErr_Occurred(m)
	a = m.M
	if bG == 0 {
		goto aM
	}
	dI = m.G16
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = m.Env.PyErr_GivenExceptionMatches(m, bG, dJ)
	a = m.M
	if dK == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aM:
	bH = Fn2664(m, az)
	a = m.M
	if bH == 0 {
		goto E
	}
	f = bH
	goto H
ac:
	aA = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bI {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bI + 1
aN:
	bJ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bJ {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bJ + 1
aO:
	bK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bK {
		goto T
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bL
	if bL != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
T:
	r = aA
	k = aB
	bM = b + 96
	bN = 1
	goto ad
ag:
	dO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dP = m.G21
	if dO == dP {
		goto aP
	}
	n = 0
	t = c
	b3 = -2147483648
	b4 = H
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = s
	b5 = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dQ
	o = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[53])))
	if o == 0 {
		cg = n
		ch = s
		ci = t
		goto aR
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b6 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = b6 + 1
aS:
	b7 = m.Env.PyObject_Vectorcall(m, t, b4, b3, o)
	a = m.M
	if n == 0 {
		goto v
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b8 {
		goto v
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b9
	if b9 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
v:
	ca = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ca {
		goto U
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cb
	if cb != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
U:
	cc = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cc {
		goto V
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cd
	if cd != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
V:
	ce = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ce {
		goto W
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cf
	if cf != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
W:
	if b7 != 0 {
		S = b7
		goto A
	}
	aE = 0
	cg = aE
	ch = aE
	ci = aE
aR:
	aF = cg
	K = ch
	aG = ci
	aH = 2727
	goto F
aP:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bZ {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bZ + 1
aT:
	b0 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < b0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = b0 + 1
aU:
	b1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b1 {
		goto X
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b2
	if b2 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
X:
	n = aD
	t = aC
	b3 = 1
	b4 = b + 96
	goto aQ
}
func Fn4867(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aY, dc, b, dd, ax, ay, aZ, de, df, p, ak, dg, dh, di, al, a0 int32
	var c, a1, a2, dj, dk, e, a3, a4, a5, am, dl, dm, dn, a6, a7, a8 int32
	var do, dp, a9, ba, an, bb, dq, bc, az, bd, be, N, dr, ds, dt, du int32
	var aA, bf, bg, bh, dv, dw, dx, ao, bi, aB, bj, bk, bl, aC, O, P int32
	var bm, bn, f, bo, bp, dy, aD, q, Q, bq, dz, dA, aE, br, bs, bt int32
	var bu, bv, h, g, bw, dB, aF, dC, R, bx, by, dD, dE, dF, bz, i int32
	var dG, bA, dH, bB, dI, dJ, k, bC, dK, bD, dL, bE, dM, dN, n, dO int32
	var bF, dP, bG, dQ, dR, r, aG, aH, dS, dT, aI, aJ, bH, bI, bJ, bK int32
	var J, bL, s, bM, dU, t, bN, d, bO, bP, bQ, bR, bS, bT, bU, bV int32
	var bW, bX, bY, bZ, S, b0, b1, b2, b3, b4, b5, dV, aK, dW, T, b6 int32
	var b7, dX, dY, dZ, b8, l, d0, d1, aL, aM, b9, ca, cb, cc, K, U int32
	var cd, ce, cf, V, cg, ch, ci, cj, ck, cl, cm, d2, cn, co, d3, d4 int32
	var j, cp, cq, d5, d6, d7, d8, cr, cs, ct, cu, cv, d9, ea, eb, ap int32
	var cw, cx, cy, cz, aq, cA, cB, u, v, cC, cD, cE, cF, ec, cG, cH int32
	var ed, ee, ef, W, aN, aO, aP, aQ, aR, aS, aT, aU, X, Y, Z, aa int32
	var ab, ac, ad, ae, cI, cJ, w, x, y, z, A, B, C, cK, cL, cM int32
	var cN, cO, cP, cQ, cR, cS, cT, aV, aW, cU, ar, as, at, au, av, cV int32
	var cW, cX, cY, cZ, c0, c1, D, L, E, F, c2, aX, af, ag, ah, ai int32
	var c3, c4, G, H, I, c5, c6, c7, c8, o, aw, c9, da, db, aj int32
	var eg int64
	_, _, _, _, _ = di, dn, du, dx, ef
	aY = 0
	dc = m.G0
	b = dc - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aY
	dd = m.G1
	eg = *(*int64)(unsafe.Add(a, uint32(dd)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eg
	if l3 == aY {
		goto r
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ax < 0 {
		goto b
	}
	if ax == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto Z
	default:
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = am + 6995
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = am + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = am + 104833
	dl = m.G12
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = m.Env.PyErr_Format(m, dm, am+104287, b+48)
	a = m.M
b:
	db = m.G1
	Fn4766(m, db+6943, 292, db+922)
	a = m.M
	aj = 0
f:
	m.G0 = b + 144
	return aj
c:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aw == 0 {
		aj = o
		goto f
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < c9 {
		aj = o
		goto f
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = da
	if da != 0 {
		aj = o
		goto f
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	aj = o
	goto f
ab:
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	do = m.G31
	if a8 == do {
		goto ac
	}
	dp = m.G32
	if a8 != dp {
		goto ad
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if a9 != 2 {
		N = a9
		goto t
	}
	ba = *(*int32)(unsafe.Add(a, uint32(e)+12))
	an = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bb {
		bc = ba
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bb + 1
	dq = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bc = dq
ae:
	az = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(az)))
	if bd <= 1073741823 {
		bk = bd
		bl = an
		aC = az
		goto u
	}
	O = an
	P = az
v:
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bm {
		h = O
		g = P
		goto g
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bn
	if bn == 0 {
		bt = e
		bu = O
		bv = P
		goto w
	}
	h = O
	g = P
g:
	bw = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[56])))
	aF = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[57])))
	dC = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, dB, aF, dC)
	a = m.M
	if R == 0 {
		goto af
	}
	bx = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bx {
		i = R
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bx + 1
	i = R
x:
	dG = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[58])))
	dH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(dH)+72))
	if bB == 0 {
		goto ag
	}
	dI = m.T0[bB].(func(*base.Module, int32, int32) int32)(m, c, bA)
	a = m.M
	k = dI
ah:
	if k != 0 {
		goto ai
	}
	bC = 0
	aG = bC
	aH = bC
y:
	X = i
	Y = 0
	Z = h
	aa = 300
	ab = 0
	ac = g
	ad = aG
	ae = aH
z:
	cI = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cI {
		w = Y
		x = Z
		y = aa
		z = ab
		A = ac
		B = ad
		C = ae
		goto h
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cJ
	if cJ != 0 {
		w = Y
		x = Z
		y = aa
		z = ab
		A = ac
		B = ad
		C = ae
		goto h
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	w = Y
	x = Z
	y = aa
	z = ab
	A = ac
	B = ad
	C = ae
h:
	if z == 0 {
		goto i
	}
	cK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cK {
		goto i
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cL
	if cL != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
i:
	if B == 0 {
		goto j
	}
	cM = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cM {
		goto j
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cN
	if cN != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
j:
	if C == 0 {
		goto k
	}
	cO = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cO {
		goto k
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cP
	if cP != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
k:
	cQ = 0
	if w != 0 {
		goto aj
	}
	D = cQ
	L = y
	E = x
	F = A
d:
	c2 = m.G1
	Fn4766(m, c2+6943, L, c2+922)
	a = m.M
	aX = 0
	if E == aX {
		G = aX
		H = D
		I = F
		goto l
	}
	af = aX
	ag = D
	ah = E
	ai = F
A:
	c3 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < c3 {
		G = af
		H = ag
		I = ai
		goto l
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = c4
	if c4 != 0 {
		G = af
		H = ag
		I = ai
		goto l
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	G = af
	H = ag
	I = ai
l:
	if I == 0 {
		goto m
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < c5 {
		goto m
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = c6
	if c6 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
m:
	if H == 0 {
		o = G
		goto c
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < c7 {
		o = G
		goto c
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = c8
	if c8 != 0 {
		o = G
		goto c
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	o = G
	goto c
ak:
	if p == 0 {
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a6 {
		goto b
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a7
	if a7 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto b
n:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a1 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a1 + 1
al:
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a2
	dj = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	e = m.Env.PyObject_VectorcallMethod(m, dk, b+112, int32(-2147483647), a2)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a3 {
		goto B
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a4
	if a4 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	if e != 0 {
		goto ab
	}
	a5 = m.G1
	Fn4766(m, a5+6943, 299, a5+922)
	a = m.M
	o = 0
	goto c
r:
	if l2 != 1 {
		goto aa
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	a0 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < a0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = a0 + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = al
	c = al
	goto n
s:
	de = m.G1
	df = Fn4845(m, l3, l1+l2<<2, b+112, b+108, l2, ax, de+6995)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if df < 0 {
		goto ak
	}
	if l2 != 0 {
		c = p
		goto n
	}
	if p != 0 {
		c = p
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ak + 6995
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ak + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ak + 104833
	dg = m.G12
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = m.Env.PyErr_Format(m, dh, ak+104287, b+80)
	a = m.M
	goto b
Z:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	aZ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < aZ {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = aZ + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ay
	goto s
C:
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
	D = cY
	L = cZ
	E = c0
	F = c1
	goto d
D:
	cV = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cV {
		D = as
		L = at
		E = au
		F = av
		goto d
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cW
	if cW != 0 {
		D = as
		L = at
		E = au
		F = av
		goto d
	}
	cX = ar
	cY = as
	cZ = at
	c0 = au
	c1 = av
	goto C
o:
	cU = 0
	ar = e
	as = cU
	at = aV
	au = aW
	av = cU
	goto D
E:
	if aN == 0 {
		w = aO
		x = aP
		y = aQ
		z = aR
		A = aS
		B = aT
		C = aU
		goto h
	}
	X = aN
	Y = aO
	Z = aP
	aa = aQ
	ab = aR
	ac = aS
	ad = aT
	ae = aU
	goto z
F:
	cE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cE {
		goto G
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cF
	if cF != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
G:
	ec = Fn4869(m)
	a = m.M
	if ec != 0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cD
	cG = m.G1
	if q != 0 {
		goto ap
	}
	cH = 21920
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cG + cH
	ed = m.G22
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = m.Env.PyErr_Format(m, ee, cG+45284, b+32)
	a = m.M
ao:
	W = 0
	aN = q
	aO = W
	aP = 0
	aQ = 299
	aR = W
	aS = W
	aT = W
	aU = W
	goto E
w:
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
	h = bu
	g = bv
	goto g
ar:
	bo = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bo {
		goto H
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bp
	if bp != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
H:
	dy = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(dy)+112))
	q = m.T0[aD].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if q != 0 {
		goto as
	}
	cD = 0
	goto F
I:
	aV = 299
	aW = 0
	goto o
ad:
	f = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if f != 0 {
		goto ar
	}
	goto I
u:
	*(*int32)(unsafe.Add(a, uint32(aC))) = bk + 1
	O = bl
	P = aC
	goto v
at:
	ao = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bi {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bi + 1
au:
	aB = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bj = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741824 <= bj {
		O = ao
		P = aB
		goto v
	}
	bk = bj
	bl = ao
	aC = aB
	goto u
t:
	if N < 3 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	dr = m.G1
	ds = m.G22
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = m.Env.PyErr_Format(m, dt, dr+104371, b)
	a = m.M
	goto I
ac:
	be = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if be == 2 {
		goto at
	}
	N = be
	goto t
av:
	aA = 0
	bf = 299
	if N < aA {
		aV = bf
		aW = aA
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = N
	bg = m.G1
	if N == 1 {
		goto aw
	}
	bh = 21920
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bg + bh
	dv = m.G22
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = m.Env.PyErr_Format(m, dw, bg+45284, b+16)
	a = m.M
	aV = bf
	aW = aA
	goto o
aw:
	bh = 104833
	goto ax
as:
	Q = m.T0[aD].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if Q == 0 {
		cD = 1
		goto F
	}
	bq = 0
	dz = m.T0[aD].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	dA = Fn4868(m, dz, 2)
	a = m.M
	if !(bq <= dA) {
		aE = 0
		X = q
		Y = aE
		Z = aE
		aa = 299
		ab = Q
		ac = aE
		ad = f
		ae = bq
		goto z
	}
	br = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < br {
		h = q
		g = Q
		goto g
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bs
	if bs != 0 {
		h = q
		g = Q
		goto g
	}
	bt = f
	bu = q
	bv = Q
	goto w
a:
	cC = m.G1
	Fn4766(m, cC+6943, u, cC+922)
	a = m.M
	af = 0
	ag = v
	ah = h
	ai = g
	goto A
J:
	u = 300
	v = 0
	goto a
af:
	by = m.Env.PyErr_Occurred(m)
	a = m.M
	if by == 0 {
		goto ay
	}
	dD = m.G16
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = m.Env.PyErr_GivenExceptionMatches(m, by, dE)
	a = m.M
	if dF == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ay:
	bz = Fn4790(m, aF)
	a = m.M
	if bz == 0 {
		goto J
	}
	i = bz
	goto x
ag:
	dJ = m.Env.PyObject_GetAttr(m, c, bA)
	a = m.M
	k = dJ
	goto ah
az:
	dS = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dT = m.G21
	if dS == dT {
		goto aA
	}
	J = i
	bL = b + 112 | 4
	s = 0
	bM = -2147483645
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = s
	dU = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[61])))
	if t == 0 {
		b0 = J
		b1 = r
		b2 = s
		b3 = k
		b4 = n
		goto aC
	}
	bN = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bN {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bN + 1
aD:
	d = m.Env.PyObject_Vectorcall(m, J, bL, bM, t)
	a = m.M
	if s == 0 {
		goto p
	}
	bO = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bO {
		goto p
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bP
	if bP != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	bQ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bQ {
		goto K
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bR
	if bR != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
K:
	bS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bS {
		goto L
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bT
	if bT != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
L:
	bU = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bU {
		goto M
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bV
	if bV != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
M:
	bW = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bW {
		goto N
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bX
	if bX != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
N:
	bY = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bY {
		goto O
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bZ
	if bZ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
O:
	if d != 0 {
		goto aE
	}
	S = 0
	b0 = S
	b1 = S
	b2 = S
	b3 = S
	b4 = S
aC:
	aN = b0
	aO = b1
	aP = h
	aQ = 300
	aR = b2
	aS = g
	aT = b3
	aU = b4
	goto E
ai:
	dK = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[59])))
	dL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(dL)+72))
	if bE == 0 {
		goto aF
	}
	dM = m.T0[bE].(func(*base.Module, int32, int32) int32)(m, c, bD)
	a = m.M
	n = dM
aG:
	if n != 0 {
		goto aH
	}
	aG = k
	aH = 0
	goto y
aF:
	dN = m.Env.PyObject_GetAttr(m, c, bD)
	a = m.M
	n = dN
	goto aG
aH:
	dO = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[60])))
	dP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(dP)+72))
	if bG == 0 {
		goto aI
	}
	dQ = m.T0[bG].(func(*base.Module, int32, int32) int32)(m, c, bF)
	a = m.M
	r = dQ
aJ:
	if r != 0 {
		goto az
	}
	aG = k
	aH = n
	goto y
aI:
	dR = m.Env.PyObject_GetAttr(m, c, bF)
	a = m.M
	r = dR
	goto aJ
aA:
	aI = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bH {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bH + 1
aK:
	bI = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bI {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bI + 1
aL:
	bJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bJ {
		goto P
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bK
	if bK != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
P:
	J = aI
	bL = b + 112
	s = aJ
	bM = 4
	goto aB
aE:
	b5 = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[56])))
	aK = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[62])))
	dW = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, dV, aK, dW)
	a = m.M
	if T == 0 {
		goto aM
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b6 {
		l = T
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = b6 + 1
	l = T
Q:
	d0 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	d1 = m.G21
	if d0 == d1 {
		goto aN
	}
	K = 0
	U = l
	cd = b + 116
	ce = -2147483648
aO:
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = K
	V = Fn4772(m, U, cd, ce)
	a = m.M
	if K == cf {
		goto q
	}
	cg = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cg {
		goto q
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ch
	if ch != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
q:
	ci = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ci {
		goto R
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cj
	if cj != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
R:
	ck = 304
	if V == 0 {
		u = ck
		v = d
		goto a
	}
	cl = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cl {
		goto S
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cm
	if cm != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
S:
	d2 = m.G5
	if V != d2 {
		goto e
	}
	cn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cn {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cn + 1
aP:
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = co
	d3 = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	j = m.Env.PyObject_VectorcallMethod(m, d4, b+112, int32(-2147483647), co)
	a = m.M
	cp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cp {
		goto T
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cq
	if cq != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
T:
	if j == 0 {
		u = ck
		v = d
		goto a
	}
	d5 = m.G9
	if j == d5 {
		goto U
	}
	d6 = m.G10
	if j == d6 {
		goto U
	}
	d7 = m.G5
	if j != d7 {
		goto aQ
	}
U:
	d8 = m.G9
	cs = base.B2i32(j == d8)
aR:
	ct = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ct {
		goto V
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cu
	if cu != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
V:
	if cs == 0 {
		goto e
	}
	cv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cv {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cv + 1
aS:
	d9 = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d9
	ea = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	ap = m.Env.PyObject_VectorcallMethod(m, eb, b+112, int32(-2147483646), int32(0))
	a = m.M
	cw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cw {
		goto W
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cx
	if cx != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
W:
	if ap != 0 {
		goto aT
	}
	u = 305
	v = d
	goto a
aM:
	b7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b7 == 0 {
		goto X
	}
	dX = m.G16
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = m.Env.PyErr_GivenExceptionMatches(m, b7, dY)
	a = m.M
	if dZ != 0 {
		goto aU
	}
	u = 304
	v = d
	goto a
X:
	b8 = Fn4790(m, aK)
	a = m.M
	if b8 != 0 {
		l = b8
		goto Q
	}
	u = 304
	v = d
	goto a
aU:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto X
aN:
	aL = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(l)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < b9 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = b9 + 1
aV:
	ca = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ca {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = ca + 1
aW:
	cb = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cb {
		goto Y
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cc
	if cc != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Y:
	K = aM
	U = aL
	cd = b + 112
	ce = 1
	goto aO
e:
	aq = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aq != 0 {
		goto aX
	}
	u = 306
	v = d
	goto a
aQ:
	cr = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if 0 <= cr {
		cs = cr
		goto aR
	}
	ar = j
	as = d
	at = 304
	au = h
	av = g
	goto D
aT:
	cy = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cy {
		goto e
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cz
	if cz != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	goto e
aX:
	cA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cA {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cA + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(aq)+16)) = d
	cB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cB {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cB + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(aq)+20)) = g
	af = aq
	ag = d
	ah = h
	ai = g
	goto A
ap:
	cH = 104833
	goto aq
aj:
	cR = *(*int32)(unsafe.Add(a, uint32(w)))
	if !(cR <= 1073741823) {
		D = cQ
		L = y
		E = x
		F = A
		goto d
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cS
	cT = 0
	if cS != 0 {
		D = cT
		L = y
		E = x
		F = A
		goto d
	}
	cX = w
	cY = cT
	cZ = y
	c0 = x
	c1 = A
	goto C
}
func Fn6724(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aR, c7, b, e, c8, c9, aS, da, db, dc, dd, am, v, de, aT, an int32
	var aU, ao, aV, df, z, A, B, dg, dh, w, aW, di, dj, dk, aX, dl int32
	var dm, dn, D, aY, aZ, a0, a1, a2, ap, a3, a4, X, a5, a6, a7, a8 int32
	var a9, i, E, j, q, ba, F, bb, G, bc, c, k, bd, do, aq, dp int32
	var H, be, bf, dq, dr, ds, bg, r, dt, bh, du, bi, dv, dw, d, bj int32
	var bk, dx, dy, dz, dA, bl, dB, bm, ar, bn, as, at, bo, bp, au, bq int32
	var dC, I, br, av, aw, bs, dD, bt, ax, C, dE, dF, dG, Y, ay, bu int32
	var az, bv, dH, bw, aA, bx, dI, by, J, aB, dJ, Z, bz, bA, dK, dL int32
	var aa, bB, bC, bD, bE, bF, bG, aC, ab, bH, bI, bJ, ac, bK, bL, dM int32
	var bM, bN, bO, ad, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, aD, K int32
	var aE, aF, aG, bZ, ae, b0, b1, b2, b3, b4, b5, b6, b7, L, N, O int32
	var b8, b9, ca, cb, cc, cd, aH, ce, dN, dO, cf, dP, dQ, dR, f, dS int32
	var P, dT, dU, aI, dV, dW, dX, cg, s, dY, dZ, d0, d1, d2, aJ, ch int32
	var ci, cj, d3, Q, ck, cl, aK, cm, d4, d5, cn, d6, d7, d8, g, co int32
	var d9, R, ea, eb, aL, ec, ed, ee, cp, t, ef, eg, eh, ei, ej, aM int32
	var cq, cr, cs, ek, S, ct, cu, el, cv, aN, em, cw, en, eo, h, ep int32
	var cx, eq, cy, aO, er, es, aP, cz, et, eu, ev, ew, cA, cB, p, cC int32
	var cD, ex, ey, ez, eA, cE, cF, cG, cH, cI, eB, eC, x, cJ, eD, eE int32
	var eF, cK, cL, eG, eH, T, cM, cN, cO, cP, cQ, cR, aQ, cS, cT, af int32
	var cU, cV, cW, cX, eI, ag, ah, ai, aj, cY, cZ, U, V, W, l, n int32
	var o, c0, c1, y, ak, c2, c3, u, eJ, c4, al, eK, c5, c6 int32
	_, _, _ = dk, dL, eF
	aR = 0
	c7 = m.G0
	b = c7 - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aR
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch c8 {
	case 0:
		goto al
	case 1:
		goto am
	case 2:
		goto an
	default:
		c5 = b
		c6 = aR
	}
ao:
	m.G0 = c5 + 32
	return c6
o:
	eK = *(*int32)(unsafe.Add(a, uint32(al)+28))
	c5 = al
	c6 = eK
	goto ao
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6535(m, l0)
	a = m.M
	al = b
	goto o
a:
	eJ = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if eJ == 0 {
		goto c
	}
	Fn6705(m, 0)
	a = m.M
	c4 = m.G1
	Fn6522(m, c4+30390, u, c4+2465)
	a = m.M
	goto c
h:
	if y == 0 {
		goto p
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < c2 {
		goto p
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = c3
	if c3 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
p:
	u = ak
	goto a
b:
	c0 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c0 {
		y = n
		ak = o
		goto h
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = c1
	if c1 != 0 {
		y = n
		ak = o
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	y = n
	ak = o
	goto h
i:
	if U == 0 {
		y = V
		ak = W
		goto h
	}
	l = U
	n = V
	o = W
	goto b
J:
	cY = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cY {
		U = ah
		V = ai
		W = aj
		goto i
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cZ
	if cZ != 0 {
		U = ah
		V = ai
		W = aj
		goto i
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	U = ah
	V = ai
	W = aj
	goto i
d:
	cW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < cX {
		goto c
	}
	eI = m.G5
	*(*int32)(unsafe.Add(a, uint32(eI))) = cX + 1
	goto c
K:
	u = 142
	goto a
L:
	if L == 0 {
		goto q
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b8 {
		goto q
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = b9
	if b9 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
q:
	if N == 0 {
		goto r
	}
	ca = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ca {
		goto r
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cb
	if cb != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
r:
	if O == 0 {
		goto s
	}
	cc = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cc {
		goto s
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cd
	if cd != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
s:
	aH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	dN = m.G11
	dO = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[65])))
	if ce == dN {
		goto ap
	}
	dP = m.G33
	if ce != dP {
		goto aq
	}
ap:
	dQ = Fn6704(m, aH, cf)
	a = m.M
	f = dQ
ar:
	if f != 0 {
		goto as
	}
	u = 139
	goto a
M:
	bZ = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	ae = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = E
	if ae == 0 {
		goto t
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < b0 {
		goto t
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = b1
	if b1 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
t:
	if i == 0 {
		goto u
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b2 {
		goto u
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b3
	if b3 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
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
	if K == 0 {
		goto w
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < b6 {
		goto w
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = b7
	if b7 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
w:
	if aD == 0 {
		U = aE
		V = aF
		W = aG
		goto i
	}
	ag = aD
	ah = aE
	ai = aF
	aj = aG
	goto J
N:
	aD = bV
	K = bW
	aE = bX
	aF = 0
	aG = bY
	goto M
O:
	bV = q
	bW = c
	bX = k
	bY = 135
	goto N
an:
	if l2 != 0 {
		goto d
	}
	goto K
j:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = 0
	if q != 0 {
		goto at
	}
	ba = 0
	c = ba
	k = ba
x:
	bd = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[66])))
	aq = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[67])))
	dp = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, do, aq, dp)
	a = m.M
	if H == 0 {
		goto au
	}
	be = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < be {
		r = H
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = be + 1
	r = H
P:
	dt = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[68])))
	du = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(du)+72))
	if bi == 0 {
		goto av
	}
	dv = m.T0[bi].(func(*base.Module, int32, int32) int32)(m, r, bh)
	a = m.M
	d = dv
aw:
	if d != 0 {
		goto ax
	}
	aD = q
	K = c
	aE = k
	aF = r
	aG = 135
	goto M
am:
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	if l2 != 0 {
		L = a8
		N = a7
		O = a9
		goto L
	}
	i = a8
	E = a7
	j = a9
	goto j
al:
	c9 = m.G5
	if l2 == c9 {
		goto ay
	}
	aS = 132
	if l2 == 0 {
		u = aS
		goto a
	}
	da = m.G1
	db = m.G12
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	m.Env.PyErr_SetString(m, dc, da+57674)
	a = m.M
	u = aS
	goto a
ay:
	dd = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	am = dd
az:
	v = *(*int32)(unsafe.Add(a, uint32(am)))
	if v == 0 {
		goto aA
	}
	de = m.G5
	if v != de {
		goto aB
	}
aA:
	aT = *(*int32)(unsafe.Add(a, uint32(am)+4))
	if aT != 0 {
		am = aT
		goto az
	}
	an = 0
	z = an
	A = an
	B = an
aC:
	dg = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+8))
	w = *(*int32)(unsafe.Add(a, uint32(dh)+52))
	if w != 0 {
		goto aD
	}
	aW = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aW + 42210
	di = m.G13
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = m.Env.PyErr_Format(m, dj, aW+57119, b)
	a = m.M
	i = z
	E = A
	j = B
	goto j
aB:
	aU = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aU {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aU + 1
aE:
	ao = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aV {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aV + 1
aF:
	df = m.Env.PyException_GetTraceback(m, v)
	a = m.M
	z = ao
	A = v
	B = df
	goto aC
aD:
	aX = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aX {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aX + 1
aG:
	dl = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dl
	dm = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w
	D = m.Env.PyObject_VectorcallMethod(m, dn, b+20, int32(-2147483646), int32(0))
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aY {
		goto Q
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aZ
	if aZ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
Q:
	if D == 0 {
		i = z
		E = A
		j = B
		goto j
	}
	a0 = Fn6702(m, l0, D, b+28)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a1 {
		goto R
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a2
	if a2 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
R:
	if a0 == 1 {
		goto aH
	}
	if a0 != 0 {
		i = z
		E = A
		j = B
		goto j
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+28))
	a3 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < a3 {
		goto S
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = a4
	if a4 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	L = z
	N = A
	O = B
	goto L
aH:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = z
	X = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if X == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < a5 {
		goto y
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = a6
	if a6 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	al = b
	goto o
at:
	F = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bb {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bb + 1
aI:
	G = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if G == 0 {
		c = F
		k = 0
		goto x
	}
	bc = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bc {
		c = F
		k = G
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bc + 1
	c = F
	k = G
	goto x
au:
	bf = m.Env.PyErr_Occurred(m)
	a = m.M
	if bf == 0 {
		goto aJ
	}
	dq = m.G16
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = m.Env.PyErr_GivenExceptionMatches(m, bf, dr)
	a = m.M
	if ds == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aJ:
	bg = Fn6525(m, aq)
	a = m.M
	if bg == 0 {
		goto O
	}
	r = bg
	goto P
av:
	dw = m.Env.PyObject_GetAttr(m, r, bh)
	a = m.M
	d = dw
	goto aw
ax:
	bj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bj {
		goto T
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bk
	if bk != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
T:
	if c == d {
		Z = 1
		goto z
	}
	dx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+84))
	if -1 < dy {
		goto A
	}
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if dz&64 == 0 {
		goto A
	}
	dA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(dA)+84))
	if -1 < bl {
		goto U
	}
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if dB&64 == 0 {
		goto U
	}
	bm = 1
	if c == d {
		I = bm
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if ar == 0 {
		goto aK
	}
	bn = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	if 1 <= bn {
		goto aL
	}
	br = 0
aM:
	Z = br
z:
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bz {
		goto V
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bA
	if bA != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
V:
	if q == 0 {
		goto W
	}
	dK = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if dK == k {
		goto W
	}
	dL = m.Env.PyException_SetTraceback(m, q, k)
	a = m.M
W:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = q
	if aa == 0 {
		goto B
	}
	bB = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bB {
		goto B
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bC
	if bC != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
B:
	if c == 0 {
		goto C
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bD {
		goto C
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bE
	if bE != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	if k == 0 {
		goto D
	}
	bF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bF {
		goto D
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bG
	if bG != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
D:
	if Z != 0 {
		goto aN
	}
	aC = 0
	bV = aC
	bW = aC
	bX = aC
	bY = 134
	goto N
A:
	dJ = m.Env.PyErr_GivenExceptionMatches(m, c, d)
	a = m.M
	Z = dJ
	goto z
U:
	if bl&67108864 == 0 {
		goto A
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= av {
		goto aO
	}
	aB = 0
X:
	Z = aB
	goto z
e:
	br = I
	goto aM
aK:
	au = c
aP:
	if au == 0 {
		goto aQ
	}
	bq = *(*int32)(unsafe.Add(a, uint32(au)+128))
	if bq != d {
		au = bq
		goto aP
	}
	I = bm
	goto e
aL:
	as = ar + 16
	at = bn + -1
aR:
	bo = *(*int32)(unsafe.Add(a, uint32(as)))
	bp = base.B2i32(bo == d)
	if bo == d {
		I = bp
		goto e
	}
	if at != 0 {
		as = as + 4
		at = at + -1
		goto aR
	}
	I = bp
	goto e
aQ:
	dC = m.G18
	I = base.B2i32(d == dC)
	goto e
aO:
	aw = d + 16
	bs = av
aS:
	dD = *(*int32)(unsafe.Add(a, uint32(aw)))
	if c == dD {
		goto aT
	}
	bt = bs + -1
	if bt != 0 {
		aw = aw + 4
		bs = bt
		goto aS
	}
	ax = 0
aU:
	C = *(*int32)(unsafe.Add(a, uint32(d+16+ax<<2)))
	dE = *(*int32)(unsafe.Add(a, uint32(C)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+84))
	if -1 < dF {
		goto f
	}
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(C)+87)))
	if dG&64 == 0 {
		goto f
	}
	Y = 1
	if c == C {
		J = Y
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if ay == 0 {
		goto aV
	}
	bu = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	if bu < 1 {
		goto f
	}
	az = ay + 16
	bv = bu
aW:
	dH = *(*int32)(unsafe.Add(a, uint32(az)))
	if dH == C {
		J = Y
		goto g
	}
	bw = bv + -1
	if bw == 0 {
		goto f
	}
	az = az + 4
	bv = bw
	goto aW
aT:
	aB = 1
	goto X
g:
	aB = J
	goto X
aX:
	J = 0
	goto g
f:
	by = ax + 1
	if by != av {
		ax = by
		goto aU
	}
	goto aX
aV:
	aA = c
aY:
	if aA == 0 {
		goto aZ
	}
	bx = *(*int32)(unsafe.Add(a, uint32(aA)+128))
	if bx != C {
		aA = bx
		goto aY
	}
	J = Y
	goto g
aZ:
	dI = m.G18
	if C == dI {
		J = Y
		goto g
	}
	goto f
aN:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = bH
	if ab == bH {
		goto E
	}
	bI = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bI {
		goto E
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bJ
	if bJ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
E:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < bL {
		goto a0
	}
	dM = m.G5
	*(*int32)(unsafe.Add(a, uint32(dM))) = bL + 1
a0:
	if ac == 0 {
		goto F
	}
	bM = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bM {
		goto F
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bN
	if bN != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
F:
	bO = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	ad = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = E
	if ad == 0 {
		goto G
	}
	bP = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bP {
		goto G
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bQ
	if bQ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
G:
	if i == 0 {
		goto H
	}
	bR = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bR {
		goto H
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bS
	if bS != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
H:
	if j == 0 {
		goto c
	}
	bT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bT {
		goto c
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bU
	if bU != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto c
aq:
	dR = m.Env.PyObject_GetItem(m, aH, cf)
	a = m.M
	f = dR
	goto ar
as:
	dS = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[70])))
	dT = m.G5
	if P != dT {
		goto a1
	}
	dU = m.G5
	if f != dU {
		goto k
	}
	Q = 1
l:
	ck = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ck {
		goto Y
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cl
	if cl != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Y:
	if Q != 0 {
		goto Z
	}
	aK = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	d4 = m.G11
	d5 = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[65])))
	if cm == d4 {
		goto a2
	}
	d6 = m.G33
	if cm != d6 {
		goto a3
	}
a2:
	d7 = Fn6704(m, aK, cn)
	a = m.M
	g = d7
a4:
	co = 140
	if g == 0 {
		u = co
		goto a
	}
	d9 = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[71])))
	ea = m.G5
	if R != ea {
		goto a5
	}
	eb = m.G5
	if g != eb {
		goto m
	}
	S = 1
n:
	ct = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ct {
		goto aa
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cu
	if cu != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aa:
	if S == 0 {
		goto d
	}
	el = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[72])))
	aN = *(*int32)(unsafe.Add(a, uint32(e)+12))
	em = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(em)+72))
	if cw == 0 {
		goto a6
	}
	en = m.T0[cw].(func(*base.Module, int32, int32) int32)(m, aN, cv)
	a = m.M
	h = en
a7:
	if h == 0 {
		u = co
		goto a
	}
	ep = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[73])))
	eq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(eq)+64))
	if cy == 0 {
		goto a8
	}
	aO = 140
	er = m.G1
	es = m.Env.Py_EnterRecursiveCall(m, er+11065)
	a = m.M
	if es == 0 {
		goto a9
	}
	l = h
	n = 0
	o = aO
	goto b
ba:
	d3 = m.Env.PyUnicode_Equal(m, f, P)
	a = m.M
	Q = base.B2i32(d3 != 0)
	goto l
k:
	cg = 139
	s = m.Env.PyObject_RichCompare(m, f, P, int32(2))
	a = m.M
	if s != 0 {
		goto bb
	}
	l = f
	n = 0
	o = cg
	goto b
a1:
	aI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dV = m.G29
	if aI == dV {
		goto k
	}
	dW = m.G28
	if aI != dW {
		goto bc
	}
	if f != P {
		goto k
	}
	Q = 1
	goto l
bc:
	dX = m.G27
	if aI != dX {
		goto k
	}
	if f != P {
		goto ba
	}
	Q = 1
	goto l
bb:
	dY = m.G9
	if s == dY {
		goto ab
	}
	dZ = m.G10
	if s == dZ {
		goto ab
	}
	d0 = m.G5
	if s != d0 {
		goto bd
	}
ab:
	d1 = m.G9
	aJ = base.B2i32(s == d1)
be:
	ch = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ch {
		goto ac
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ci
	if ci != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ac:
	cj = 0
	if cj <= aJ {
		Q = aJ
		goto l
	}
	l = f
	n = cj
	o = cg
	goto b
bd:
	d2 = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	aJ = d2
	goto be
Z:
	eB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+8))
	x = *(*int32)(unsafe.Add(a, uint32(eC)+36))
	if x != 0 {
		goto bf
	}
	cJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cJ + 7345
	eD = m.G13
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = m.Env.PyErr_Format(m, eE, cJ+57119, b+16)
	a = m.M
	goto K
a3:
	d8 = m.Env.PyObject_GetItem(m, aK, cn)
	a = m.M
	g = d8
	goto a4
bg:
	ek = m.Env.PyUnicode_Equal(m, g, R)
	a = m.M
	S = base.B2i32(ek != 0)
	goto n
m:
	cp = 140
	t = m.Env.PyObject_RichCompare(m, g, R, int32(2))
	a = m.M
	if t != 0 {
		goto bh
	}
	l = g
	n = 0
	o = cp
	goto b
a5:
	aL = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ec = m.G29
	if aL == ec {
		goto m
	}
	ed = m.G28
	if aL != ed {
		goto bi
	}
	if g != R {
		goto m
	}
	S = 1
	goto n
bi:
	ee = m.G27
	if aL != ee {
		goto m
	}
	if g != R {
		goto bg
	}
	S = 1
	goto n
bh:
	ef = m.G9
	if t == ef {
		goto ad
	}
	eg = m.G10
	if t == eg {
		goto ad
	}
	eh = m.G5
	if t != eh {
		goto bj
	}
ad:
	ei = m.G9
	aM = base.B2i32(t == ei)
bk:
	cq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cq {
		goto ae
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cr
	if cr != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ae:
	cs = 0
	if cs <= aM {
		S = aM
		goto n
	}
	l = g
	n = cs
	o = cp
	goto b
bj:
	ej = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	aM = ej
	goto bk
a6:
	eo = m.Env.PyObject_GetAttr(m, aN, cv)
	a = m.M
	h = eo
	goto a7
af:
	cC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cC {
		goto ag
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cD
	if cD != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ag:
	ex = m.G9
	if p == ex {
		goto ah
	}
	ey = m.G10
	if p == ey {
		goto ah
	}
	ez = m.G5
	if p != ez {
		goto bl
	}
ah:
	eA = m.G9
	cG = base.B2i32(p == eA)
bm:
	cH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cH {
		goto ai
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cI
	if cI != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ai:
	if cG != 0 {
		goto d
	}
	goto Z
a8:
	cA = 0
	cB = m.Env.PyObject_Call(m, h, cx, cA)
	a = m.M
	if cB != 0 {
		p = cB
		goto af
	}
	l = h
	n = cA
	o = 140
	goto b
a9:
	aP = 0
	cz = m.T0[cy].(func(*base.Module, int32, int32, int32) int32)(m, h, cx, aP)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cz != 0 {
		p = cz
		goto af
	}
	et = m.Env.PyErr_Occurred(m)
	a = m.M
	if et != 0 {
		l = h
		n = aP
		o = aO
		goto b
	}
	eu = m.G1
	ev = m.G19
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	m.Env.PyErr_SetString(m, ew, eu+43629)
	a = m.M
	l = h
	n = aP
	o = aO
	goto b
bl:
	cE = 0
	cF = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if cE <= cF {
		cG = cF
		goto bm
	}
	ag = p
	ah = cE
	ai = 0
	aj = 140
	goto J
bf:
	cK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cK {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = cK + 1
bn:
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cL
	eG = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x
	T = m.Env.PyObject_VectorcallMethod(m, eH, b+20, int32(-2147483647), cL)
	a = m.M
	cM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cM {
		goto aj
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cN
	if cN != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aj:
	cO = 142
	if T == 0 {
		u = cO
		goto a
	}
	cP = Fn6702(m, l0, T, b+28)
	a = m.M
	cQ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cQ {
		goto ak
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cR
	if cR != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ak:
	if cP == 1 {
		goto bo
	}
	if cP != 0 {
		u = cO
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cS = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < cS {
		goto d
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cT
	if cT != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	goto d
bo:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if af == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cU = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cU {
		goto I
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cV
	if cV != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	al = b
	goto o
}
func Fn8766(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cJ, b, af, cK, ag, ah, aE, ai, aF, aj, aG, ak, aH, al, cL, cM int32
	var aI, cN, aJ, cO, aK, w, cP, am, cQ, an, cR, J, aL, ao, ap, aM int32
	var aq, aN, ar, aO, cS, aP, cT, aQ, x, cU, aR, aS, cV, cW, cX, n int32
	var cY, aT, k, d, cZ, aU, aV, c0, c1, i, aW, aX, aY, c2, c3, c4 int32
	var c5, aZ, a0, a1, a2, c6, c7, c8, c9, da, a3, db, a4, dc, dd, a5 int32
	var de, a6, df, a7, dg, dh, a8, di, a9, dj, ba, dk, dl, bb, bc, dm int32
	var as, dn, y, bd, be, do, dp, dq, bf, l, dr, ds, at, au, bg, bh int32
	var bi, bj, s, z, bk, bl, bm, c, bn, bo, bp, bq, A, br, dt, du int32
	var bs, bt, K, bu, dv, av, L, bv, dw, bw, aw, bx, by, B, dx, dy int32
	var dz, dA, bz, bA, bB, dB, dC, dD, N, bC, O, bD, ax, bE, bF, bG int32
	var ay, bH, C, D, E, bI, bJ, f, bK, bL, dE, dF, P, o, bM, dG int32
	var t, dH, F, dI, dJ, bN, bO, bP, bQ, bR, bS, j, h, g, dK, bT int32
	var dL, bU, dM, dN, bV, bW, bX, bY, dO, bZ, dP, b0, dQ, dR, b1, b2 int32
	var b3, b4, dS, b5, dT, b6, dU, dV, b7, b8, b9, ca, cb, cc, cd, Q int32
	var az, aA, ce, cf, dW, dX, dY, dZ, d0, G, R, u, S, T, cg, ch int32
	var aB, H, aC, ci, cj, U, V, ck, cl, p, cm, cn, q, r, co, cp int32
	var e, cq, v, W, cr, cs, X, ct, cu, Y, cv, cw, Z, cx, cy, aD int32
	var aa, d1, d2, d3, ab, cz, cA, ac, cB, cC, ad, cD, cE, ae, cF, cG int32
	var cH, I int32
	var cI, d4, d5 int64
	_, _, _, _, _, _ = cU, cX, dA, dD, d0, d3
	cJ = m.G0
	b = cJ - 160
	m.G0 = b
	cI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cI
	af = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cK
	d4 = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d5
	if l3 == 0 {
		goto t
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ag < 0 {
		goto g
	}
	if ag == 0 {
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
		goto S
	default:
	}
T:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 21920
	cU = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto U
	}
	aR = x + 5130
V:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aR
	if l2 < 3 {
		goto W
	}
	aS = 4
X:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aS
	cV = m.G12
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = m.Env.PyErr_Format(m, cW, x+104287, b)
	a = m.M
d:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if ac == 0 {
		goto h
	}
	cB = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cB {
		goto h
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cC
	if cC != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
h:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if ad == 0 {
		goto i
	}
	cD = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cD {
		goto i
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cE
	if cE != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
i:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if ae == 0 {
		goto j
	}
	cF = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cF {
		goto j
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cG
	if cG != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
j:
	cH = m.G1
	Fn8478(m, cH+74802, 490, cH+2303)
	a = m.M
	I = 0
e:
	m.G0 = b + 160
	return I
g:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if ab == 0 {
		goto d
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cz {
		goto d
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cA
	if cA != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	goto d
k:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 3
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aa + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aa + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aa + 21920
	d1 = m.G12
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = m.Env.PyErr_Format(m, d2, aa+104287, b+80)
	a = m.M
	goto g
b:
	cY = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(b)+152))
	k = *(*int32)(unsafe.Add(a, uint32(b)+148))
	d = *(*int32)(unsafe.Add(a, uint32(b)+144))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[78])))
	if cZ == 0 {
		goto y
	}
	aU = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aU {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aU + 1
Y:
	aV = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = k
	i = m.Env.PyObject_VectorcallMethod(m, c1, b+112, int32(-2147483646), int32(0))
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aW {
		goto z
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aX
	if aX != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
z:
	aY = 491
	if i == 0 {
		e = aY
		goto a
	}
	c2 = m.G9
	if i == c2 {
		goto A
	}
	c3 = m.G10
	if i == c3 {
		goto A
	}
	c4 = m.G5
	if i != c4 {
		goto Z
	}
A:
	c5 = m.G9
	a0 = base.B2i32(i == c5)
aa:
	a1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a1 {
		goto B
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a2
	if a2 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	if a0 == 0 {
		goto y
	}
	c6 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[87])))
	c8 = m.G40
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	Fn8513(m, c9, c7, 0)
	a = m.M
	e = aY
a:
	cq = m.G1
	Fn8478(m, cq+74802, e, cq+2303)
	a = m.M
	v = 0
C:
	W = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if W == 0 {
		goto l
	}
	cr = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cr {
		goto l
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cs
	if cs != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
l:
	X = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if X == 0 {
		goto m
	}
	ct = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ct {
		goto m
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cu
	if cu != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
m:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if Y == 0 {
		goto n
	}
	cv = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cv {
		goto n
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cw
	if cw != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
n:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if Z == 0 {
		I = v
		goto e
	}
	cx = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cx {
		I = v
		goto e
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cy
	if cy != 0 {
		I = v
		goto e
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	I = v
	goto e
t:
	switch l2 + -3 {
	case 0:
		ao = 0
		goto D
	case 1:
		goto ab
	default:
		goto T
	}
u:
	al = 0
	cL = m.G1
	cM = Fn8676(m, l3, l1+l2<<2, b+112, al, b+144, l2, ag, cL+80351, al)
	a = m.M
	if cM < al {
		goto g
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aI != 0 {
		w = aI
		goto ac
	}
	cN = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < aJ {
		goto ad
	}
	cO = m.G5
	*(*int32)(unsafe.Add(a, uint32(cO))) = aJ + 1
ad:
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aK
	w = aK
ac:
	if 2 < uint32(l2) {
		n = w
		goto b
	}
	cP = *(*int32)(unsafe.Add(a, uint32(b+144+l2<<2)))
	if cP != 0 {
		goto ae
	}
	aD = l2
	goto k
v:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aH {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aH + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ak
	goto u
w:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aG {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aG + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aj
	goto v
x:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aF {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aF + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ai
	goto w
S:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aE {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aE + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ah
	goto x
ae:
	am = l2 + 1
	if am == 3 {
		n = w
		goto b
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(b+144+am<<2)))
	if cQ == 0 {
		aD = am
		goto k
	}
	an = l2 + 2
	if an == 3 {
		n = w
		goto b
	}
	cR = *(*int32)(unsafe.Add(a, uint32(b+144+an<<2)))
	if cR == 0 {
		aD = an
		goto k
	}
	n = w
	goto b
D:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aM {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aM + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aN {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aN + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	aO = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aO {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aO + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ar
	if ao != 0 {
		n = ao
		goto b
	}
	cS = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < aP {
		goto am
	}
	cT = m.G5
	*(*int32)(unsafe.Add(a, uint32(cT))) = aP + 1
am:
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aQ
	n = aQ
	goto b
ab:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aL {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aL + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = J
	ao = J
	goto D
U:
	aR = x + 5883
	goto V
W:
	aS = 3
	goto X
c:
	co = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < co {
		e = q
		goto a
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cp
	if cp != 0 {
		e = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	e = q
	goto a
y:
	da = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[79])))
	db = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(db)+76))
	if a4 == 0 {
		goto ao
	}
	dc = m.T0[a4].(func(*base.Module, int32, int32, int32) int32)(m, d, a3, k)
	a = m.M
	a5 = dc
ap:
	if 0 <= a5 {
		goto aq
	}
	e = 492
	goto a
Z:
	aZ = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= aZ {
		a0 = aZ
		goto aa
	}
	q = 491
	r = i
	goto c
ao:
	dd = m.Env.PyObject_SetAttr(m, d, a3, k)
	a = m.M
	a5 = dd
	goto ap
aq:
	de = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[80])))
	df = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(df)+76))
	if a7 == 0 {
		goto ar
	}
	dg = m.T0[a7].(func(*base.Module, int32, int32, int32) int32)(m, d, a6, aT)
	a = m.M
	a8 = dg
as:
	if 0 <= a8 {
		goto at
	}
	e = 493
	goto a
ar:
	dh = m.Env.PyObject_SetAttr(m, d, a6, aT)
	a = m.M
	a8 = dh
	goto as
at:
	di = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[81])))
	dj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(dj)+76))
	if ba == 0 {
		goto au
	}
	dk = m.T0[ba].(func(*base.Module, int32, int32, int32) int32)(m, d, a9, n)
	a = m.M
	bb = dk
av:
	if 0 <= bb {
		goto aw
	}
	e = 494
	goto a
au:
	dl = m.Env.PyObject_SetAttr(m, d, a9, n)
	a = m.M
	bb = dl
	goto av
aw:
	bc = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[82])))
	as = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[83])))
	dn = *(*int32)(unsafe.Add(a, uint32(as)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, dm, as, dn)
	a = m.M
	if y == 0 {
		goto ax
	}
	bd = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bd {
		l = y
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bd + 1
	l = y
E:
	dr = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ds = m.G21
	if dr == ds {
		goto ay
	}
	s = 0
	z = l
	bk = b + 116
	bl = -2147483647
az:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = s
	bm = 0
	c = Fn8476(m, z, bk, bl, bm)
	a = m.M
	if s == bm {
		goto o
	}
	bn = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bn {
		goto o
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bo
	if bo != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
o:
	bp = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bp {
		goto F
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bq
	if bq != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
F:
	A = 495
	if c == 0 {
		e = A
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dt = m.G31
	if br == dt {
		goto aA
	}
	du = m.G32
	if br != du {
		goto aB
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bs != 3 {
		B = bs
		goto G
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)+12))
	K = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bu {
		av = bt
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bu + 1
	dv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	av = dv
aC:
	L = *(*int32)(unsafe.Add(a, uint32(av)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bv {
		bw = av
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bv + 1
	dw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bw = dw
aD:
	aw = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(aw)))
	if bx <= 1073741823 {
		bF = K
		bG = L
		ay = aw
		bH = bx
		goto H
	}
	C = K
	D = L
	E = aw
I:
	bI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bI {
		j = C
		h = D
		g = E
		goto f
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bJ
	if bJ == 0 {
		bP = C
		bQ = D
		bR = c
		bS = E
		goto J
	}
	j = C
	h = D
	g = E
f:
	dK = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[84])))
	dL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(dL)+76))
	if bU == 0 {
		goto aE
	}
	dM = m.T0[bU].(func(*base.Module, int32, int32, int32) int32)(m, d, bT, j)
	a = m.M
	bV = dM
aF:
	bW = 0
	if bV < bW {
		R = j
		u = h
		S = g
		T = bW
		goto p
	}
	bX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bX {
		goto K
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bY
	if bY != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
K:
	dO = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[88])))
	dP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(dP)+76))
	if b0 == 0 {
		goto aG
	}
	dQ = m.T0[b0].(func(*base.Module, int32, int32, int32) int32)(m, d, bZ, h)
	a = m.M
	b1 = dQ
aH:
	b2 = 0
	if b2 <= b1 {
		goto aI
	}
	R = 0
	u = h
	S = g
	T = b2
p:
	cg = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cg {
		goto L
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ch
	if ch != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
L:
	aB = T
	H = R
	aC = S
aJ:
	if H == 0 {
		goto q
	}
	ci = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ci {
		goto q
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cj
	if cj != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
q:
	if aC == 0 {
		p = aB
		goto r
	}
	U = aB
	V = aC
aK:
	ck = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ck {
		p = U
		goto r
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cl
	if cl != 0 {
		p = U
		goto r
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	p = U
r:
	if p == 0 {
		e = A
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cm {
		e = A
		goto a
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cn
	if cn != 0 {
		e = A
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	e = A
	goto a
ax:
	be = m.Env.PyErr_Occurred(m)
	a = m.M
	if be == 0 {
		goto M
	}
	do = m.G16
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = m.Env.PyErr_GivenExceptionMatches(m, be, dp)
	a = m.M
	if dq != 0 {
		goto aL
	}
	e = 495
	goto a
M:
	bf = Fn8485(m, as)
	a = m.M
	if bf != 0 {
		l = bf
		goto E
	}
	e = 495
	goto a
aL:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto M
ay:
	at = *(*int32)(unsafe.Add(a, uint32(l)+8))
	au = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bg {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bg + 1
aM:
	bh = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bh {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bh + 1
aN:
	bi = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bi {
		goto N
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bj
	if bj != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
N:
	s = au
	z = at
	bk = b + 112
	bl = 2
	goto az
s:
	ce = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ce {
		goto O
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cf
	if cf != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
O:
	dW = Fn8710(m)
	a = m.M
	if dW != 0 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = az
	dX = m.G1
	dY = m.G22
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = m.Env.PyErr_Format(m, dZ, dX+45284, b+64)
	a = m.M
aO:
	G = 0
	if Q == G {
		aB = G
		H = o
		aC = G
		goto aJ
	}
	R = o
	u = Q
	S = G
	T = G
	goto p
J:
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
	j = bP
	h = bQ
	g = bS
	goto f
aB:
	f = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if f != 0 {
		goto aP
	}
	q = 495
	r = c
	goto c
H:
	*(*int32)(unsafe.Add(a, uint32(ay))) = bH + 1
	C = bF
	D = bG
	E = ay
	goto I
aQ:
	N = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bC {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bC + 1
aR:
	O = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bD = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bD {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bD + 1
aS:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bE = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741824 <= bE {
		C = N
		D = O
		E = ax
		goto I
	}
	bF = N
	bG = O
	ay = ax
	bH = bE
	goto H
G:
	if B < 4 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 3
	dx = m.G1
	dy = m.G22
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = m.Env.PyErr_Format(m, dz, dx+104371, b+32)
	a = m.M
	q = 495
	r = c
	goto c
aA:
	by = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if by == 3 {
		goto aQ
	}
	B = by
	goto G
aT:
	bz = 495
	if B < 0 {
		q = bz
		r = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = B
	bA = m.G1
	if B == 1 {
		goto aU
	}
	bB = 21920
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bA + bB
	dB = m.G22
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = m.Env.PyErr_Format(m, dC, bA+45284, b+48)
	a = m.M
	q = bz
	r = c
	goto c
aU:
	bB = 104833
	goto aV
aP:
	bK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bK {
		goto P
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bL
	if bL != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
P:
	dE = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	P = *(*int32)(unsafe.Add(a, uint32(dF)+112))
	o = m.T0[P].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if o == 0 {
		bM = 0
		Q = bM
		az = dE + 21920
		aA = bM
		goto s
	}
	dG = m.G1
	t = m.T0[P].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if t == 0 {
		Q = 0
		az = dG + 104833
		aA = 1
		goto s
	}
	dH = m.G1
	F = m.T0[P].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if F == 0 {
		Q = t
		az = dH + 21920
		aA = 2
		goto s
	}
	dI = m.T0[P].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	dJ = Fn8709(m, dI, 3)
	a = m.M
	if dJ < 0 {
		R = o
		u = t
		S = F
		T = f
		goto p
	}
	bN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bN {
		j = o
		h = t
		g = F
		goto f
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bO
	if bO != 0 {
		j = o
		h = t
		g = F
		goto f
	}
	bP = o
	bQ = t
	bR = f
	bS = F
	goto J
aE:
	dN = m.Env.PyObject_SetAttr(m, d, bT, j)
	a = m.M
	bV = dN
	goto aF
aG:
	dR = m.Env.PyObject_SetAttr(m, d, bZ, h)
	a = m.M
	b1 = dR
	goto aH
aI:
	b3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b3 {
		goto Q
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b4
	if b4 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Q:
	dS = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[89])))
	dT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(dT)+76))
	if b6 == 0 {
		goto aW
	}
	dU = m.T0[b6].(func(*base.Module, int32, int32, int32) int32)(m, d, b5, g)
	a = m.M
	b7 = dU
aX:
	b8 = 0
	if b7 < b8 {
		U = b8
		V = g
		goto aK
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b9 {
		goto R
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ca
	if ca != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
R:
	cb = m.G5
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < cc {
		v = cb
		goto C
	}
	cd = m.G5
	*(*int32)(unsafe.Add(a, uint32(cd))) = cc + 1
	v = cd
	goto C
aW:
	dV = m.Env.PyObject_SetAttr(m, d, b5, g)
	a = m.M
	b7 = dV
	goto aX
}
func Fn8792(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dL, b, g, bn, aO, aP, bo, aQ, bp, bq, dM, dN, K, dO, ah, br int32
	var ai, bs, aj, aR, dP, bt, dQ, bu, dR, ak, dS, dT, dU, bv, bw, al int32
	var bx, by, bz, dV, k, bA, bB, dW, dX, bC, bD, bE, am, dY, bF, bG int32
	var bH, dZ, aS, an, ao, ap, bI, aq, d, L, bJ, f, n, d0, d1, bK int32
	var d2, aT, bL, aU, bM, bN, aV, aW, bO, bP, d3, d4, d5, bQ, bR, bS int32
	var bT, d6, aX, d7, N, bU, bV, d8, d9, ea, bW, r, eb, ec, O, P int32
	var bX, bY, aY, aZ, bZ, b0, u, w, ar, as, b1, Q, b2, b3, b4, b5 int32
	var b6, b7, b8, b9, ca, h, R, cb, cc, o, ed, a0, x, ee, cd, a1 int32
	var ce, a2, cf, ef, at, i, j, eg, cg, eh, ch, ei, ej, l, S, ek int32
	var el, a3, a4, ci, cj, ck, cl, T, I, cm, cn, U, co, cp, cq, cr int32
	var cs, ct, cu, cv, cw, au, cx, cy, cz, cA, cB, cC, cD, cE, v, cF int32
	var V, cG, W, cH, p, c, cI, em, a5, en, X, cJ, cK, eo, ep, eq int32
	var cL, e, er, es, et, eu, cM, ev, cN, a6, cO, a7, a8, cP, cQ, a9 int32
	var cR, ew, Y, cS, ba, bb, cT, ex, cU, bc, J, ey, ez, eA, av, bd int32
	var cV, be, cW, eB, cX, bf, cY, eC, cZ, Z, bg, eD, aw, c0, c1, eE int32
	var eF, ax, c2, c3, c4, c5, c6, c7, bh, ay, c8, c9, da, db, az, dc int32
	var dd, de, df, dg, dh, bi, bj, bk, bl, di, aA, dj, dk, dl, dm, dn int32
	var do, aB, aC, aD, aE, aF, aG, dp, dq, aa, ab, ac, ad, ae, aH, aI int32
	var aJ, aK, aL, dr, ds, y, z, A, B, dt, du, dv, dw, dx, dy, dz int32
	var q, s, dA, bm, C, D, E, F, dB, dC, t, G, H, aM, dD, dE int32
	var aN, dF, dG, dH, dI, dJ, dK, af, ag int32
	_, _ = dU, eF
	dL = m.G0
	b = dL - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	g = m.Env.PyDict_New(m)
	a = m.M
	if g != 0 {
		goto ag
	}
	af = b
	ag = 0
g:
	m.G0 = af + 48
	return ag
ag:
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bn
	if l3 == bn {
		goto L
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aO <= -1 {
		goto b
	}
	if aO == 0 {
		goto L
	}
	if l2 != 2 {
		goto M
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bo {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bo + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bp = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bp {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bp + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aQ
	bq = 0
	dM = m.G1
	dN = Fn8676(m, l3, l1+l2<<2, b+36, g, b+24, bq, aO, dM+30743, 1)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if dN < bq {
		goto aj
	}
	dO = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aj = K
	aR = dO
ak:
	dP = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[90])))
	dQ = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(dQ)+72))
	if bu == 0 {
		goto al
	}
	dR = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, aj, bt)
	a = m.M
	k = dR
am:
	if k != 0 {
		goto an
	}
	bA = m.G1
	Fn8478(m, bA+30548, 659, bA+2303)
	a = m.M
	t = b
	G = g
	H = 0
h:
	aM = *(*int32)(unsafe.Add(a, uint32(t)+24))
	if aM == 0 {
		goto n
	}
	dD = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dD {
		goto n
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dE
	if dE != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
n:
	aN = *(*int32)(unsafe.Add(a, uint32(t)+28))
	if aN == 0 {
		goto o
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dF {
		goto o
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dG
	if dG != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
o:
	dH = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741824 <= dH {
		af = t
		ag = H
		goto g
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dI
	if dI != 0 {
		af = t
		ag = H
		goto g
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	af = t
	ag = H
	goto g
p:
	dK = m.G1
	Fn8478(m, dK+30548, 658, dK+2303)
	a = m.M
	af = b
	ag = 0
	goto g
ao:
	dJ = bz + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dJ
	if dJ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto p
al:
	dV = m.Env.PyObject_GetAttr(m, aj, bt)
	a = m.M
	k = dV
	goto am
b:
	al = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if al == 0 {
		goto q
	}
	bx = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bx {
		goto q
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = by
	if by != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
q:
	bz = *(*int32)(unsafe.Add(a, uint32(g)))
	if bz < 1073741824 {
		goto ao
	}
	goto p
aj:
	if K == 0 {
		goto b
	}
	bv = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bv {
		goto b
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bw
	if bw != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto b
M:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ak + 30743
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ak + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ak + 21920
	dS = m.G12
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = m.Env.PyErr_Format(m, dT, ak+104287, b)
	a = m.M
	goto b
L:
	if l2 != 2 {
		goto M
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	br = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < br {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = br + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bs {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bs + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ai
	aj = ah
	aR = ai
	goto ak
an:
	bB = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dW = m.G32
	if bB == dW {
		goto ar
	}
	dX = m.G31
	if bB != dX {
		goto as
	}
ar:
	bC = *(*int32)(unsafe.Add(a, uint32(k)))
	if bC <= 1073741823 {
		goto at
	}
	aq = 0
	d = k
	L = 0
r:
	bJ = b + 40
	f = 0
	n = aq
i:
	if L != 0 {
		goto au
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d1 = m.G32
	bK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if d0 != d1 {
		goto av
	}
	if bK <= n {
		goto j
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(d2+n<<2)))
	bL = *(*int32)(unsafe.Add(a, uint32(aT)))
	if bL < 1073741824 {
		bN = bL
		aV = aT
		goto N
	}
	aW = aT
O:
	h = aW
	R = n + 1
aw:
	if f == 0 {
		goto s
	}
	cb = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cb {
		goto s
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cc
	if cc != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ed = *(*int32)(unsafe.Add(a, uint32(o)+92))
	a0 = ed
ax:
	x = *(*int32)(unsafe.Add(a, uint32(a0)))
	if x == 0 {
		goto ay
	}
	ee = m.G5
	if x != ee {
		goto az
	}
ay:
	cd = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	if cd != 0 {
		a0 = cd
		goto ax
	}
	a1 = 0
	at = a1
	i = a1
	j = a1
aA:
	eg = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[91])))
	eh = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(eh)+72))
	if ch == 0 {
		goto aB
	}
	ei = m.T0[ch].(func(*base.Module, int32, int32) int32)(m, h, cg)
	a = m.M
	l = ei
aC:
	if l == 0 {
		goto c
	}
	S = m.Env.PyDict_Copy(m, g)
	a = m.M
	if S == 0 {
		goto aD
	}
	ek = *(*int32)(unsafe.Add(a, uint32(l)+4))
	el = m.G21
	if ek == el {
		goto aE
	}
	T = l
	I = 0
	cm = -2147483647
	cn = bJ
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I
	U = m.Env.PyObject_VectorcallDict(m, T, cn, cm, S)
	a = m.M
	if I == 0 {
		goto t
	}
	co = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < co {
		goto t
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cp
	if cp != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
t:
	cq = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cq {
		goto P
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cr
	if cr != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
P:
	cs = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cs {
		goto Q
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ct
	if ct != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
Q:
	if U == 0 {
		goto c
	}
	cu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cu {
		goto R
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cv
	if cv != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
R:
	cw = *(*int32)(unsafe.Add(a, uint32(o)+92))
	au = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = at
	if au == 0 {
		goto u
	}
	cx = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cx {
		goto u
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = cy
	if cy != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
u:
	if i == 0 {
		goto v
	}
	cz = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cz {
		goto v
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cA
	if cA != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	if j != 0 {
		goto aG
	}
	C = h
	D = b
	E = g
	F = U
k:
	dB = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dB {
		t = D
		G = E
		H = F
		goto h
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dC
	if dC != 0 {
		t = D
		G = E
		H = F
		goto h
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	t = D
	G = E
	H = F
	goto h
a:
	dA = m.G1
	Fn8478(m, dA+30548, s, dA+2303)
	a = m.M
	bm = 0
	if q == bm {
		t = b
		G = g
		H = bm
		goto h
	}
	C = q
	D = b
	E = g
	F = bm
	goto k
S:
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
	q = dx
	s = dz
	goto a
l:
	if y == 0 {
		goto w
	}
	dt = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dt {
		goto w
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = du
	if du != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
w:
	if z != 0 {
		goto aH
	}
	q = A
	s = B
	goto a
T:
	dr = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dr {
		y = aH
		z = aI
		A = aJ
		B = aK
		goto l
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = ds
	if ds != 0 {
		y = aH
		z = aI
		A = aJ
		B = aK
		goto l
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	y = aH
	z = aI
	A = aJ
	B = aK
	goto l
m:
	if ae == 0 {
		y = aa
		z = ab
		A = ac
		B = ad
		goto l
	}
	aH = aa
	aI = ab
	aJ = ac
	aK = ad
	aL = ae
	goto T
U:
	dp = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dp {
		aa = aB
		ab = aC
		ac = aD
		ad = aE
		ae = aG
		goto m
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dq
	if dq != 0 {
		aa = aB
		ab = aC
		ac = aD
		ad = aE
		ae = aG
		goto m
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	aa = aB
	ab = aC
	ac = aD
	ad = aE
	ae = aG
	goto m
V:
	if 1073741823 < aS {
		aq = an
		d = ao
		L = ap
		goto r
	}
	bI = aS + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bI
	if bI != 0 {
		aq = an
		d = ao
		L = ap
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	aq = an
	d = ao
	L = ap
	goto r
as:
	am = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if am != 0 {
		goto aI
	}
	bG = 0
aJ:
	bH = 0
	aB = bH
	aC = bH
	aD = 0
	aE = 659
	aF = k
	aG = bG
	goto U
at:
	bD = bC + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = bD
	bE = 0
	aS = bD
	an = bE
	ao = k
	ap = bE
	goto V
aK:
	dZ = *(*int32)(unsafe.Add(a, uint32(k)))
	aS = dZ
	an = -1
	ao = am
	ap = bF
	goto V
aI:
	dY = *(*int32)(unsafe.Add(a, uint32(am)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(dY)+112))
	if bF != 0 {
		goto aK
	}
	bG = am
	goto aJ
aL:
	di = *(*int32)(unsafe.Add(a, uint32(o)+92))
	aA = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(di))) = at
	if aA == 0 {
		goto x
	}
	dj = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dj {
		goto x
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dk
	if dk != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
x:
	if i == 0 {
		goto y
	}
	dl = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dl {
		goto y
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dm
	if dm != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	if j == 0 {
		goto z
	}
	dn = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dn {
		goto z
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = do
	if do != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	if bl == 0 {
		aa = bi
		ab = bj
		ac = h
		ad = bk
		ae = d
		goto m
	}
	aB = bi
	aC = bj
	aD = h
	aE = bk
	aF = bl
	aG = d
	goto U
j:
	bR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bR {
		goto W
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bS
	if bS != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
W:
	bT = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[82])))
	aX = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[92])))
	d7 = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, d6, aX, d7)
	a = m.M
	if N == 0 {
		goto aM
	}
	bU = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bU {
		r = N
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bU + 1
	r = N
X:
	eb = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ec = m.G21
	if eb == ec {
		goto aN
	}
	u = 0
	w = r
	ar = -2147483646
	as = bJ
A:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u
	b1 = 0
	Q = Fn8476(m, w, as, ar, b1)
	a = m.M
	if u == b1 {
		goto B
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b2 {
		goto B
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b3
	if b3 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
B:
	b4 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b4 {
		goto Y
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = b5
	if b5 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
Y:
	b6 = 664
	if Q == 0 {
		q = f
		s = b6
		goto a
	}
	b7 = 0
	Fn8513(m, Q, b7, b7)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b8 {
		q = f
		s = b6
		goto a
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = b9
	ca = 664
	if b9 == 0 {
		dx = f
		dy = Q
		dz = ca
		goto S
	}
	q = f
	s = ca
	goto a
au:
	bO = m.T0[L].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if bO != 0 {
		h = bO
		R = n
		goto aw
	}
	bP = m.Env.PyErr_Occurred(m)
	a = m.M
	if bP == 0 {
		goto j
	}
	d3 = m.G23
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = Fn8514(m, bP, d4)
	a = m.M
	if d5 != 0 {
		goto aO
	}
	bQ = 0
	aH = bQ
	aI = bQ
	aJ = f
	aK = 659
	aL = d
	goto T
N:
	*(*int32)(unsafe.Add(a, uint32(aV))) = bN + 1
	aW = aV
	goto O
av:
	if bK <= n {
		goto j
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d+16+n<<2)))
	bM = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bM {
		aW = aU
		goto O
	}
	bN = bM
	aV = aU
	goto N
aO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
aM:
	bV = m.Env.PyErr_Occurred(m)
	a = m.M
	if bV == 0 {
		goto Z
	}
	d8 = m.G16
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = m.Env.PyErr_GivenExceptionMatches(m, bV, d9)
	a = m.M
	if ea != 0 {
		goto aP
	}
	q = f
	s = 664
	goto a
Z:
	bW = Fn8485(m, aX)
	a = m.M
	if bW != 0 {
		r = bW
		goto X
	}
	q = f
	s = 664
	goto a
aP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Z
aN:
	O = *(*int32)(unsafe.Add(a, uint32(r)+8))
	P = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bX {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bX + 1
aQ:
	bY = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bY {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bY + 1
aR:
	aY = 3
	aZ = b + 36
	bZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bZ {
		u = P
		w = O
		ar = aY
		as = aZ
		goto A
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b0
	if b0 != 0 {
		u = P
		w = O
		ar = aY
		as = aZ
		goto A
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	u = P
	w = O
	ar = aY
	as = aZ
	goto A
az:
	ce = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ce {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ce + 1
aS:
	a2 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < cf {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = cf + 1
aT:
	ef = m.Env.PyException_GetTraceback(m, x)
	a = m.M
	at = x
	i = a2
	j = ef
	goto aA
aB:
	ej = m.Env.PyObject_GetAttr(m, h, cg)
	a = m.M
	l = ej
	goto aC
c:
	v = *(*int32)(unsafe.Add(a, uint32(o)+88))
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = 0
	if v != 0 {
		goto aU
	}
	cF = 0
	p = cF
	c = cF
C:
	cI = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[82])))
	a5 = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[92])))
	en = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, em, a5, en)
	a = m.M
	if X == 0 {
		goto aV
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cJ {
		e = X
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cJ + 1
	e = X
aa:
	if c == e {
		aw = 1
		goto D
	}
	er = *(*int32)(unsafe.Add(a, uint32(c)+4))
	es = *(*int32)(unsafe.Add(a, uint32(er)+84))
	if -1 < es {
		goto E
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if et&64 == 0 {
		goto E
	}
	eu = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(eu)+84))
	if -1 < cM {
		goto ab
	}
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if ev&64 == 0 {
		goto ab
	}
	cN = 1
	if c == e {
		Y = cN
		goto d
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if a6 == 0 {
		goto aW
	}
	cO = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	if 1 <= cO {
		goto aX
	}
	cS = 0
aY:
	aw = cS
D:
	c0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c0 {
		goto ac
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c1
	if c1 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ac:
	if v == 0 {
		goto ad
	}
	eE = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if eE == p {
		goto ad
	}
	eF = m.Env.PyException_SetTraceback(m, v, p)
	a = m.M
ad:
	ax = *(*int32)(unsafe.Add(a, uint32(o)+88))
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = v
	if ax == 0 {
		goto F
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < c2 {
		goto F
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = c3
	if c3 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
F:
	if c == 0 {
		goto G
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c4 {
		goto G
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c5
	if c5 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	if p == 0 {
		goto H
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c6 {
		goto H
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c7
	if c7 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
H:
	if aw != 0 {
		goto aZ
	}
	bh = 0
	bi = bh
	bj = bh
	bk = 661
	bl = bh
a0:
	goto aL
aD:
	cD = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cD {
		goto c
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cE
	if cE != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto c
aE:
	a3 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < ci {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = ci + 1
a1:
	cj = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < cj {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = cj + 1
a2:
	ck = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ck {
		goto ae
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cl
	if cl != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ae:
	T = a3
	I = a4
	cm = 2
	cn = b + 36
	goto aF
aG:
	cB = *(*int32)(unsafe.Add(a, uint32(j)))
	if !(cB <= 1073741823) {
		C = h
		D = b
		E = g
		F = U
		goto k
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cC
	if cC != 0 {
		C = h
		D = b
		E = g
		F = U
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	C = h
	D = b
	E = g
	F = U
	goto k
aU:
	V = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cG {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = cG + 1
a3:
	W = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if W == 0 {
		p = 0
		c = V
		goto C
	}
	cH = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cH {
		p = W
		c = V
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = cH + 1
	p = W
	c = V
	goto C
aV:
	cK = m.Env.PyErr_Occurred(m)
	a = m.M
	if cK == 0 {
		goto a4
	}
	eo = m.G16
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = m.Env.PyErr_GivenExceptionMatches(m, cK, ep)
	a = m.M
	if eq == 0 {
		goto a5
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a4:
	cL = Fn8485(m, a5)
	a = m.M
	if cL != 0 {
		e = cL
		goto aa
	}
a5:
	bi = v
	bj = p
	bk = 662
	bl = c
	goto a0
E:
	eD = m.Env.PyErr_GivenExceptionMatches(m, c, e)
	a = m.M
	aw = eD
	goto D
ab:
	if cM&67108864 == 0 {
		goto E
	}
	ba = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 1 <= ba {
		goto a6
	}
	bg = 0
af:
	aw = bg
	goto D
d:
	cS = Y
	goto aY
aW:
	a9 = c
a7:
	if a9 == 0 {
		goto a8
	}
	cR = *(*int32)(unsafe.Add(a, uint32(a9)+128))
	if cR != e {
		a9 = cR
		goto a7
	}
	Y = cN
	goto d
aX:
	a7 = a6 + 16
	a8 = cO + -1
a9:
	cP = *(*int32)(unsafe.Add(a, uint32(a7)))
	cQ = base.B2i32(cP == e)
	if cP == e {
		Y = cQ
		goto d
	}
	if a8 != 0 {
		a7 = a7 + 4
		a8 = a8 + -1
		goto a9
	}
	Y = cQ
	goto d
a8:
	ew = m.G18
	Y = base.B2i32(e == ew)
	goto d
a6:
	bb = e + 16
	cT = ba
ba:
	ex = *(*int32)(unsafe.Add(a, uint32(bb)))
	if c == ex {
		goto bb
	}
	cU = cT + -1
	if cU != 0 {
		bb = bb + 4
		cT = cU
		goto ba
	}
	bc = 0
bc:
	J = *(*int32)(unsafe.Add(a, uint32(e+16+bc<<2)))
	ey = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+84))
	if -1 < ez {
		goto e
	}
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(J)+87)))
	if eA&64 == 0 {
		goto e
	}
	av = 1
	if c == J {
		Z = av
		goto f
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if bd == 0 {
		goto bd
	}
	cV = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	if cV < 1 {
		goto e
	}
	be = bd + 16
	cW = cV
be:
	eB = *(*int32)(unsafe.Add(a, uint32(be)))
	if eB == J {
		Z = av
		goto f
	}
	cX = cW + -1
	if cX == 0 {
		goto e
	}
	be = be + 4
	cW = cX
	goto be
bb:
	bg = 1
	goto af
f:
	bg = Z
	goto af
bf:
	Z = 0
	goto f
e:
	cZ = bc + 1
	if cZ != ba {
		bc = cZ
		goto bc
	}
	goto bf
bd:
	bf = c
bg:
	if bf == 0 {
		goto bh
	}
	cY = *(*int32)(unsafe.Add(a, uint32(bf)+128))
	if cY != J {
		bf = cY
		goto bg
	}
	Z = av
	goto f
bh:
	eC = m.G18
	if J == eC {
		Z = av
		goto f
	}
	goto e
aZ:
	ay = *(*int32)(unsafe.Add(a, uint32(o)+88))
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = c8
	if ay == c8 {
		goto I
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < c9 {
		goto I
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = da
	if da != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
I:
	db = *(*int32)(unsafe.Add(a, uint32(o)+92))
	az = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(db))) = at
	if az == 0 {
		goto J
	}
	dc = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dc {
		goto J
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dd
	if dd != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
J:
	if i == 0 {
		goto K
	}
	de = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < de {
		goto K
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = df
	if df != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
K:
	if j == 0 {
		f = h
		n = R
		goto i
	}
	dg = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dg {
		f = h
		n = R
		goto i
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dh
	if dh != 0 {
		f = h
		n = R
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	f = h
	n = R
	goto i
aH:
	dv = *(*int32)(unsafe.Add(a, uint32(z)))
	if !(dv <= 1073741823) {
		q = A
		s = B
		goto a
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dw
	if dw != 0 {
		q = A
		s = B
		goto a
	}
	dx = A
	dy = z
	dz = B
	goto S
}
func Fn9596(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bL, d, aq, bM, aa, bN, A, ar, as, bO, bP, bQ, at, i, bR, au int32
	var bS, av, bT, bU, v, K, aw, ax, L, bV, bW, ay, az, B, aA, aB int32
	var c, aC, aD, aE, bX, ab, bY, C, aF, aG, bZ, b0, b1, aH, j, b2 int32
	var aI, b3, aJ, b4, b5, b, ac, aK, aL, aM, aN, b6, ad, b7, D, aO int32
	var aP, b8, b9, ca, aQ, k, cb, aR, cc, aS, cd, ce, f, z, N, aT int32
	var aU, ae, cf, aV, aW, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq int32
	var O, cr, P, af, aX, e, aY, cs, ag, ct, E, aZ, a0, cu, cv, cw int32
	var a1, l, cx, a2, cy, a3, cz, cA, g, a4, a5, ah, cB, a6, a7, cC int32
	var cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, Q, cN, R, ai, a8, h int32
	var aj, cO, a9, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, S, n int32
	var ba, bb, c0, bc, c1, c2, c3, bd, ak, al, am, an, be, F, bf, bg int32
	var bh, bi, bj, bk, bl, c4, c5, bm, bn, bo, bp, bq, br, bs, bt, ao int32
	var bu, bv, bw, bx, p, q, r, o, s, t, u, by, bz, T, U, V int32
	var W, X, Y, bA, bB, w, x, G, Z, y, bC, bD, bE, bF, bG, bH int32
	var bI, ap, H, I, bJ, bK, J int32
	bL = m.G0
	d = bL - 48
	m.G0 = d
	aq = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[93])))
	aa = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[94])))
	bN = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, bM, aa, bN)
	a = m.M
	if A == 0 {
		goto L
	}
	ar = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ar {
		i = A
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ar + 1
	i = A
l:
	bR = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[95])))
	bS = *(*int32)(unsafe.Add(a, uint32(i)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bS)+72))
	if av == 0 {
		goto M
	}
	bT = m.T0[av].(func(*base.Module, int32, int32) int32)(m, i, au)
	a = m.M
	v = bT
N:
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	if v == 0 {
		goto O
	}
	if 1073741823 < K {
		goto m
	}
	aw = K + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aw
	if aw != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	ax = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[96])))
	bV = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[97])))
	bW = m.Env.PyObject_GetOptionalAttr(m, v, bV, d+16)
	a = m.M
	if bW != 0 {
		goto P
	}
	ay = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ay {
		c = L
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ay + 1
	c = L
n:
	aC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aC {
		goto o
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aD
	if aD != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
o:
	aE = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[93])))
	ab = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[98])))
	bY = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, bX, ab, bY)
	a = m.M
	if C == 0 {
		goto Q
	}
	aF = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aF {
		j = C
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aF + 1
	j = C
p:
	b2 = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[99])))
	b3 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(b3)+72))
	if aJ == 0 {
		goto R
	}
	b4 = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, j, aI)
	a = m.M
	b = b4
S:
	if b != 0 {
		goto T
	}
	ac = 0
	T = j
	U = ac
	V = ac
	W = c
	X = 350
	Y = ac
U:
	bA = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bA {
		w = U
		x = V
		G = W
		Z = X
		y = Y
		goto e
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bB
	if bB != 0 {
		w = U
		x = V
		G = W
		Z = X
		y = Y
		goto e
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	w = U
	x = V
	G = W
	Z = X
	y = Y
e:
	if x == 0 {
		goto f
	}
	bC = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bC {
		goto f
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bD
	if bD != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
f:
	if w == 0 {
		goto g
	}
	bE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bE {
		goto g
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bF
	if bF != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	if y == 0 {
		goto h
	}
	bG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bG {
		goto h
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bH
	if bH != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	bI = m.G1
	Fn9503(m, bI+59150, Z, bI+2801)
	a = m.M
	ap = 0
	if G == ap {
		J = ap
		goto c
	}
	H = ap
	I = G
q:
	bJ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bJ {
		J = H
		goto c
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bK
	if bK != 0 {
		J = H
		goto c
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	J = H
c:
	m.G0 = d + 48
	return J
a:
	by = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < by {
		goto r
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bz
	if bz != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
r:
	if p == 0 {
		w = q
		x = r
		G = s
		Z = t
		y = u
		goto e
	}
	T = p
	U = q
	V = r
	W = s
	X = t
	Y = u
	goto U
b:
	aB = m.G1
	Fn9503(m, aB+59150, 349, aB+2801)
	a = m.M
	J = 0
	goto c
L:
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as == 0 {
		goto V
	}
	bO = m.G16
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_GivenExceptionMatches(m, as, bP)
	a = m.M
	if bQ == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
V:
	at = Fn9505(m, aa)
	a = m.M
	if at == 0 {
		goto b
	}
	i = at
	goto l
M:
	bU = m.Env.PyObject_GetAttr(m, i, au)
	a = m.M
	v = bU
	goto N
O:
	if 1073741823 < K {
		goto b
	}
	aA = K + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aA
	if aA != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
P:
	az = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if az != 0 {
		c = az
		goto n
	}
	B = 0
	p = B
	q = B
	r = B
	o = v
	s = B
	t = 349
	u = B
	goto a
s:
	p = bv
	q = bw
	r = b
	o = b
	s = c
	t = bx
	u = 0
	goto a
t:
	bu = 0
	bv = bu
	bw = bu
	bx = 352
	goto s
i:
	p = ao
	q = 0
	r = b
	o = b
	s = c
	t = z
	u = N
	goto a
d:
	bt = m.G1
	Fn9503(m, bt+59150, 350, bt+2801)
	a = m.M
	H = 0
	I = c
	goto q
Q:
	aG = m.Env.PyErr_Occurred(m)
	a = m.M
	if aG == 0 {
		goto W
	}
	bZ = m.G16
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_GivenExceptionMatches(m, aG, b0)
	a = m.M
	if b1 == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
W:
	aH = Fn9505(m, ab)
	a = m.M
	if aH == 0 {
		goto d
	}
	j = aH
	goto p
R:
	b5 = m.Env.PyObject_GetAttr(m, j, aI)
	a = m.M
	b = b5
	goto S
T:
	aK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aK {
		goto u
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aL
	if aL != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	aM = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aM {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aM + 1
X:
	aN = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[93])))
	ad = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[94])))
	b7 = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, b6, ad, b7)
	a = m.M
	if D == 0 {
		goto Y
	}
	aO = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aO {
		k = D
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aO + 1
	k = D
v:
	cb = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[100])))
	cc = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(cc)+72))
	if aS == 0 {
		goto Z
	}
	cd = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, k, aR)
	a = m.M
	f = cd
aa:
	z = 352
	N = 0
	if f == N {
		ao = k
		goto i
	}
	aT = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aT {
		goto w
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aU
	if aU != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
w:
	ae = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cf = m.G27
	if ae != cf {
		goto ab
	}
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	if aV <= 1073741823 {
		goto ac
	}
	e = f
j:
	aY = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[93])))
	ag = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[94])))
	ct = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, cs, ag, ct)
	a = m.M
	if E == 0 {
		goto ad
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aZ {
		l = E
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aZ + 1
	l = E
x:
	cx = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[101])))
	cy = *(*int32)(unsafe.Add(a, uint32(l)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(cy)+72))
	if a3 == 0 {
		goto ae
	}
	cz = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, l, a2)
	a = m.M
	g = cz
af:
	if g != 0 {
		goto ag
	}
	p = e
	q = l
	r = b
	o = b
	s = c
	t = z
	u = N
	goto a
Y:
	aP = m.Env.PyErr_Occurred(m)
	a = m.M
	if aP == 0 {
		goto ah
	}
	b8 = m.G16
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = m.Env.PyErr_GivenExceptionMatches(m, aP, b9)
	a = m.M
	if ca == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ah:
	aQ = Fn9505(m, ad)
	a = m.M
	if aQ == 0 {
		goto t
	}
	k = aQ
	goto v
Z:
	ce = m.Env.PyObject_GetAttr(m, k, aR)
	a = m.M
	f = ce
	goto aa
y:
	if 1073741823 < af {
		e = P
		goto j
	}
	aX = af + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aX
	if aX != 0 {
		e = P
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	e = P
	goto j
ab:
	cg = m.G28
	if ae != cg {
		goto ai
	}
	ch = m.G28
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+44))
	cj = m.T0[ci].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	O = cj
z:
	if O != 0 {
		goto aj
	}
	bv = 0
	bw = f
	bx = z
	goto s
ac:
	aW = aV + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = aW
	P = f
	af = aW
	goto y
ai:
	ck = m.G29
	if ae == ck {
		cl = m.G29
		cm = *(*int32)(unsafe.Add(a, uint32(cl)+44))
		cn = m.T0[cm].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		O = cn
		goto z
	}
	co = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[102])))
	cq = m.Env.PyObject_Format(m, f, cp)
	a = m.M
	O = cq
	goto z
aj:
	cr = *(*int32)(unsafe.Add(a, uint32(f)))
	P = O
	af = cr
	goto y
ad:
	a0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a0 == 0 {
		goto ak
	}
	cu = m.G16
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = m.Env.PyErr_GivenExceptionMatches(m, a0, cv)
	a = m.M
	if cw == 0 {
		ao = e
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ak:
	a1 = Fn9505(m, ag)
	a = m.M
	if a1 == 0 {
		ao = e
		goto i
	}
	l = a1
	goto x
ae:
	cA = m.Env.PyObject_GetAttr(m, l, a2)
	a = m.M
	g = cA
	goto af
ag:
	a4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a4 {
		goto A
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a5
	if a5 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
A:
	ah = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cB = m.G27
	if ah != cB {
		goto al
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if a6 <= 1073741823 {
		goto am
	}
	h = g
k:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cO = m.G27
	if aj != cO {
		goto an
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a9 {
		n = c
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a9 + 1
	n = c
B:
	ba = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = bb
	c0 = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bb
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = e
	bc = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = h
	c1 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	c2 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ak = 25
	al = 31
	am = 2
	an = 7
	be = *(*int32)(unsafe.Add(a, uint32(n)+16))
	F = Fn9497(m, d+16, 6, c1+c2+c3+17, bd<<(uint(ak)%32)>>(uint(al)%32)+int32(uint32(bd)>>(uint(am)%32))&an|(bc<<(uint(ak)%32)>>(uint(al)%32)+int32(uint32(bc)>>(uint(am)%32))&an)|(be<<(uint(ak)%32)>>(uint(al)%32)+int32(uint32(be)>>(uint(am)%32))&an))
	a = m.M
	if F != 0 {
		goto ao
	}
	p = e
	q = h
	r = b
	o = b
	s = c
	t = z
	u = n
	goto a
C:
	if 1073741823 < ai {
		h = R
		goto k
	}
	a8 = ai + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a8
	if a8 != 0 {
		h = R
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = R
	goto k
al:
	cC = m.G28
	if ah != cC {
		goto ap
	}
	cD = m.G28
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+44))
	cF = m.T0[cE].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	Q = cF
D:
	if Q != 0 {
		goto aq
	}
	p = e
	q = 0
	r = b
	o = b
	s = c
	t = z
	u = g
	goto a
am:
	a7 = a6 + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = a7
	R = g
	ai = a7
	goto C
ap:
	cG = m.G29
	if ah == cG {
		cH = m.G29
		cI = *(*int32)(unsafe.Add(a, uint32(cH)+44))
		cJ = m.T0[cI].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		Q = cJ
		goto D
	}
	cK = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[102])))
	cM = m.Env.PyObject_Format(m, g, cL)
	a = m.M
	Q = cM
	goto D
aq:
	cN = *(*int32)(unsafe.Add(a, uint32(g)))
	R = Q
	ai = cN
	goto C
an:
	cP = m.G28
	if aj != cP {
		goto ar
	}
	cQ = m.G28
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+44))
	cS = m.T0[cR].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	S = cS
E:
	if S != 0 {
		n = S
		goto B
	}
	p = e
	q = h
	r = b
	o = b
	s = c
	t = z
	u = N
	goto a
ar:
	cT = m.G29
	if aj == cT {
		cU = m.G29
		cV = *(*int32)(unsafe.Add(a, uint32(cU)+44))
		cW = m.T0[cV].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		S = cW
		goto E
	}
	cX = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[102])))
	cZ = m.Env.PyObject_Format(m, c, cY)
	a = m.M
	S = cZ
	goto E
ao:
	bf = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bf {
		goto F
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bg
	if bg != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
F:
	bh = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bh {
		goto G
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bi
	if bi != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
G:
	bj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bj {
		goto H
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bk
	if bk != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = F
	bl = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = b
	bm = m.Env.PyObject_VectorcallMethod(m, c5, d+4, int32(-2147483645), int32(0))
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bn {
		goto I
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bo
	if bo != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
I:
	bp = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bp {
		goto J
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bq
	if bq != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
J:
	br = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < br {
		goto K
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bs
	if bs != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
K:
	if bm != 0 {
		H = bm
		I = c
		goto q
	}
	goto d
	goto d
}
func Fn10267(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aQ, cg, b, ch, aq, ar, aR, as, ci, cj, B, R, ck, cl, cm, S int32
	var aS, d, cn, aT, co, aU, cp, T, cq, cr, cs, aV, aW, ct, e, cu int32
	var aX, cv, aY, cw, cx, w, aZ, a0, cy, cz, cA, cB, a1, a2, a3, a4 int32
	var a5, cC, U, cD, V, cE, cF, g, E, at, cG, a6, a7, cH, cI, cJ int32
	var cK, cL, cM, cN, cO, cP, cQ, cR, W, cS, au, X, a8, n, cT, a9 int32
	var cU, ba, cV, cW, h, J, av, cX, bb, bc, cY, cZ, c0, c1, c2, c3 int32
	var c4, c5, c6, c7, c8, Y, Z, c9, aa, aw, bd, x, da, db, ax, F int32
	var dc, dd, A, be, bf, bg, ab, de, df, dg, dh, bh, ac, di, dj, dk int32
	var bi, ay, az, aA, bj, ad, bk, bl, bm, bn, bo, bp, dl, dm, i, C int32
	var aB, dn, bq, br, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, ae int32
	var dz, aC, af, bs, c, dA, bt, dB, bu, dC, dD, j, aD, dE, bv, bw int32
	var dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, ag, dQ, ah, aE, bx int32
	var f, dR, dS, ai, G, aF, dT, dU, y, aG, by, bz, dV, bA, dW, bB int32
	var dX, dY, k, aH, dZ, bC, bD, d0, d1, d2, d3, d4, d5, d6, d7, d8 int32
	var d9, ea, aj, bE, eb, ak, aI, bF, o, ec, bG, ed, bH, ee, ef, l int32
	var bI, aJ, eg, bJ, bK, eh, ei, ej, ek, el, em, en, eo, ep, eq, er int32
	var al, es, am, aK, bL, z, H, et, eu, ev, ew, ex, ey, bM, ez, eA int32
	var eB, eC, eD, bN, K, L, N, O, bO, bP, bQ, an, bR, bS, bT, bU int32
	var bV, bW, bX, bY, bZ, b0, b1, b2, aL, b3, b4, b5, b6, b7, aM, aN int32
	var aO, ao, aP, b8, b9, P, p, q, r, s, t, u, v, ca, I, cb int32
	var cc, D, ap, cd, ce, cf, Q int32
	var eE int64
	_, _ = cm, cs
	aQ = 0
	cg = m.G0
	b = cg - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aQ
	ch = m.G1
	eE = *(*int64)(unsafe.Add(a, uint32(ch)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eE
	if l3 == aQ {
		goto p
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aq < 0 {
		goto b
	}
	if aq == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto S
	default:
	}
T:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = T + 87816
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T + 104833
	cq = m.G12
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = m.Env.PyErr_Format(m, cr, T+104287, b)
	a = m.M
b:
	cf = m.G1
	Fn10080(m, cf+86829, 707, cf+2360)
	a = m.M
	Q = 0
c:
	m.G0 = b + 112
	return Q
r:
	if e == 0 {
		goto U
	}
	cu = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[109])))
	cv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(cv)+72))
	if aY == 0 {
		goto V
	}
	cw = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, d, aX)
	a = m.M
	w = cw
W:
	aZ = 709
	a0 = 0
	if w == a0 {
		aP = aZ
		goto d
	}
	cy = m.G9
	if w == cy {
		goto s
	}
	cz = m.G10
	if w == cz {
		goto s
	}
	cA = m.G5
	if w != cA {
		goto X
	}
s:
	cB = m.G9
	a3 = base.B2i32(w == cB)
Y:
	a4 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a4 {
		goto t
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a5
	if a5 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
t:
	cC = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[110])))
	cD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	V = *(*int32)(unsafe.Add(a, uint32(cD)+72))
	if a3 == 0 {
		goto Z
	}
	if V == 0 {
		goto aa
	}
	cE = m.T0[V].(func(*base.Module, int32, int32) int32)(m, e, U)
	a = m.M
	g = cE
ab:
	E = 710
	if g == 0 {
		aP = E
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cG = m.G27
	if at != cG {
		goto ac
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if a6 <= 1073741823 {
		goto ad
	}
	n = g
e:
	cT = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[111])))
	cU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(cU)+72))
	if ba == 0 {
		goto ae
	}
	cV = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, e, a9)
	a = m.M
	h = cV
af:
	if h != 0 {
		goto ag
	}
	J = 0
	p = J
	q = J
	r = J
	s = n
	t = E
	u = J
	v = J
a:
	Fn10064(m, q)
	a = m.M
	Fn10064(m, s)
	a = m.M
	Fn10064(m, r)
	a = m.M
	Fn10064(m, u)
	a = m.M
	Fn10064(m, v)
	a = m.M
	Fn10064(m, p)
	a = m.M
	ca = m.G1
	Fn10080(m, ca+86829, t, ca+2360)
	a = m.M
	I = a0
f:
	cb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cb {
		D = I
		goto g
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cc
	if cc != 0 {
		D = I
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	D = I
g:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ap == 0 {
		Q = D
		goto c
	}
	cd = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cd {
		Q = D
		goto c
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ce
	if ce != 0 {
		Q = D
		goto c
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	Q = D
	goto c
ah:
	ct = m.Env.PyObject_GetAttr(m, d, aT)
	a = m.M
	e = ct
	goto r
ai:
	if B == 0 {
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aV {
		goto b
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aW
	if aW != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto b
h:
	cn = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[108])))
	co = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(co)+72))
	if aU == 0 {
		goto ah
	}
	cp = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, d, aT)
	a = m.M
	e = cp
	goto r
p:
	if l2 != 1 {
		goto T
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aS {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aS + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S
	d = S
	goto h
q:
	as = 0
	ci = m.G1
	cj = Fn10172(m, l3, l1+l2<<2, b+64, as, b+60, l2, aq, ci+87816, as)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cj < as {
		goto ai
	}
	if l2 != 0 {
		d = B
		goto h
	}
	if B != 0 {
		d = B
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R + 87816
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R + 104833
	ck = m.G12
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_Format(m, cl, R+104287, b+32)
	a = m.M
	goto b
S:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aR {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aR + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ar
	goto q
u:
	P = 0
	p = P
	q = P
	r = P
	s = P
	t = b8
	u = b9
	v = P
	goto a
d:
	b8 = aP
	b9 = 0
	goto u
i:
	ao = 0
	p = ao
	q = aM
	r = ao
	s = ao
	t = aN
	u = aO
	v = ao
	goto a
v:
	aM = b6
	aN = b7
	aO = 0
	goto i
w:
	b5 = 0
	p = b5
	q = b5
	r = x
	s = n
	t = E
	u = b4
	v = ax
	goto a
U:
	b3 = m.G1
	Fn10080(m, b3+86829, 708, b3+2360)
	a = m.M
	D = 0
	goto g
V:
	cx = m.Env.PyObject_GetAttr(m, d, aX)
	a = m.M
	w = cx
	goto W
X:
	a1 = 0
	a2 = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if a2 < a1 {
		aM = w
		aN = aZ
		aO = a1
		goto i
	}
	a3 = a2
	goto Y
j:
	I = aL
	goto f
x:
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
	aL = b2
	goto j
Z:
	if V == 0 {
		goto al
	}
	dl = m.T0[V].(func(*base.Module, int32, int32) int32)(m, e, U)
	a = m.M
	i = dl
am:
	C = 711
	if i == 0 {
		aP = C
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dn = m.G27
	if aB != dn {
		goto an
	}
	bq = *(*int32)(unsafe.Add(a, uint32(i)))
	if bq <= 1073741823 {
		goto ao
	}
	c = i
k:
	dA = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[111])))
	dB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(dB)+72))
	if bu == 0 {
		goto ap
	}
	dC = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, e, bt)
	a = m.M
	j = dC
aq:
	if j == 0 {
		b8 = C
		b9 = c
		goto u
	}
	aD = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dE = m.G27
	if aD != dE {
		goto ar
	}
	bv = *(*int32)(unsafe.Add(a, uint32(j)))
	if bv <= 1073741823 {
		goto as
	}
	f = j
l:
	dR = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	G = Fn10092(m, dS, b+68, -2147483647)
	a = m.M
	if G != 0 {
		goto at
	}
	aF = 0
	p = aF
	q = ai
	r = f
	s = aF
	t = C
	u = c
	v = aF
	goto a
aa:
	cF = m.Env.PyObject_GetAttr(m, e, U)
	a = m.M
	g = cF
	goto ab
y:
	if 1073741823 < au {
		n = X
		goto e
	}
	a8 = au + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a8
	if a8 != 0 {
		n = X
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	n = X
	goto e
ac:
	cH = m.G28
	if at != cH {
		goto au
	}
	cI = m.G28
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+44))
	cK = m.T0[cJ].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	W = cK
z:
	if W == 0 {
		b6 = g
		b7 = E
		goto v
	}
	cS = *(*int32)(unsafe.Add(a, uint32(g)))
	au = cS
	X = W
	goto y
ad:
	a7 = a6 + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = a7
	au = a7
	X = g
	goto y
au:
	cL = m.G29
	if at == cL {
		cM = m.G29
		cN = *(*int32)(unsafe.Add(a, uint32(cM)+44))
		cO = m.T0[cN].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		W = cO
		goto z
	}
	cP = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[113])))
	cR = m.Env.PyObject_Format(m, g, cQ)
	a = m.M
	W = cR
	goto z
ae:
	cW = m.Env.PyObject_GetAttr(m, e, a9)
	a = m.M
	h = cW
	goto af
ag:
	av = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cX = m.G27
	if av != cX {
		goto av
	}
	bb = *(*int32)(unsafe.Add(a, uint32(h)))
	if bb <= 1073741823 {
		goto aw
	}
	x = h
m:
	da = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ax
	F = Fn10092(m, db, b+68, -2147483647)
	a = m.M
	if F != 0 {
		goto ax
	}
	b4 = 0
	goto w
A:
	if 1073741823 < aw {
		x = aa
		goto m
	}
	bd = aw + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bd
	if bd != 0 {
		x = aa
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	x = aa
	goto m
av:
	cY = m.G28
	if av != cY {
		goto ay
	}
	cZ = m.G28
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+44))
	c1 = m.T0[c0].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	Y = c1
B:
	if Y != 0 {
		goto az
	}
	Z = 0
	p = Z
	q = h
	r = Z
	s = n
	t = E
	u = Z
	v = Z
	goto a
aw:
	bc = bb + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = bc
	aa = h
	aw = bc
	goto A
ay:
	c2 = m.G29
	if av == c2 {
		c3 = m.G29
		c4 = *(*int32)(unsafe.Add(a, uint32(c3)+44))
		c5 = m.T0[c4].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		Y = c5
		goto B
	}
	c6 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[113])))
	c8 = m.Env.PyObject_Format(m, h, c7)
	a = m.M
	Y = c8
	goto B
az:
	c9 = *(*int32)(unsafe.Add(a, uint32(h)))
	aa = Y
	aw = c9
	goto A
ax:
	dc = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[114])))
	A = m.Env.PyObject_Format(m, F, dd)
	a = m.M
	if A == 0 {
		be = 0
		p = be
		q = F
		r = x
		s = n
		t = E
		u = be
		v = ax
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bf {
		goto C
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bg
	if bg != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
C:
	ab = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = de
	df = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dh
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	bh = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	ac = 7
	di = *(*int32)(unsafe.Add(a, uint32(n)+8))
	dj = *(*int32)(unsafe.Add(a, uint32(x)+8))
	dk = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(x)+16))
	ay = 25
	az = 31
	aA = 2
	bj = *(*int32)(unsafe.Add(a, uint32(A)+16))
	ad = Fn10190(m, b+64, ac, di+dj+dk+15, bi<<(uint(ay)%32)>>(uint(az)%32)+int32(uint32(bi)>>(uint(aA)%32))&ac|(bh<<(uint(ay)%32)>>(uint(az)%32)+int32(uint32(bh)>>(uint(aA)%32))&ac)|(bj<<(uint(ay)%32)>>(uint(az)%32)+int32(uint32(bj)>>(uint(aA)%32))&ac))
	a = m.M
	if ad == 0 {
		b4 = A
		goto w
	}
	bk = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bk {
		goto D
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bl
	if bl != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
D:
	bm = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bm {
		goto E
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bn
	if bn != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
E:
	bo = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bo {
		aL = ad
		goto j
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bp
	if bp == 0 {
		b1 = A
		b2 = ad
		goto x
	}
	I = ad
	goto f
al:
	dm = m.Env.PyObject_GetAttr(m, e, U)
	a = m.M
	i = dm
	goto am
F:
	if 1073741823 < aC {
		c = af
		goto k
	}
	bs = aC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bs
	if bs != 0 {
		c = af
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	c = af
	goto k
an:
	do = m.G28
	if aB != do {
		goto aA
	}
	dp = m.G28
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+44))
	dr = m.T0[dq].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	ae = dr
G:
	if ae == 0 {
		b6 = i
		b7 = C
		goto v
	}
	dz = *(*int32)(unsafe.Add(a, uint32(i)))
	aC = dz
	af = ae
	goto F
ao:
	br = bq + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = br
	aC = br
	af = i
	goto F
aA:
	ds = m.G29
	if aB == ds {
		dt = m.G29
		du = *(*int32)(unsafe.Add(a, uint32(dt)+44))
		dv = m.T0[du].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		ae = dv
		goto G
	}
	dw = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[113])))
	dy = m.Env.PyObject_Format(m, i, dx)
	a = m.M
	ae = dy
	goto G
ap:
	dD = m.Env.PyObject_GetAttr(m, e, bt)
	a = m.M
	j = dD
	goto aq
H:
	if 1073741823 < aE {
		f = ah
		goto l
	}
	bx = aE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bx
	if bx != 0 {
		f = ah
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	f = ah
	goto l
ar:
	dF = m.G28
	if aD != dF {
		goto aB
	}
	dG = m.G28
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+44))
	dI = m.T0[dH].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	ag = dI
I:
	if ag == 0 {
		aM = j
		aN = C
		aO = c
		goto i
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(j)))
	ah = ag
	aE = dQ
	goto H
as:
	bw = bv + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = bw
	ah = j
	aE = bw
	goto H
aB:
	dJ = m.G29
	if aD == dJ {
		dK = m.G29
		dL = *(*int32)(unsafe.Add(a, uint32(dK)+44))
		dM = m.T0[dL].(func(*base.Module, int32) int32)(m, j)
		a = m.M
		ag = dM
		goto I
	}
	dN = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[113])))
	dP = m.Env.PyObject_Format(m, j, dO)
	a = m.M
	ag = dP
	goto I
at:
	dT = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[114])))
	y = m.Env.PyObject_Format(m, G, dU)
	a = m.M
	if y == 0 {
		aG = 0
		p = aG
		q = G
		r = f
		s = aG
		t = C
		u = c
		v = aG
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < by {
		goto J
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bz
	if bz != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
J:
	dV = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[119])))
	dW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(dW)+72))
	if bB == 0 {
		goto aC
	}
	dX = m.T0[bB].(func(*base.Module, int32, int32) int32)(m, d, bA)
	a = m.M
	k = dX
aD:
	if k != 0 {
		goto aE
	}
	bI = 0
aF:
	p = 0
	q = ai
	r = f
	s = y
	t = 712
	u = c
	v = bI
	goto a
aC:
	dY = m.Env.PyObject_GetAttr(m, d, bA)
	a = m.M
	k = dY
	goto aD
aG:
	aJ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eg = m.G27
	if aJ != eg {
		goto aH
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l)))
	if bJ <= 1073741823 {
		goto aI
	}
	z = l
n:
	H = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ey
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	bM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	ez = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eA = *(*int32)(unsafe.Add(a, uint32(f)+8))
	eB = *(*int32)(unsafe.Add(a, uint32(y)+8))
	eC = *(*int32)(unsafe.Add(a, uint32(o)+8))
	eD = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(f)+16))
	K = 25
	L = 31
	N = 2
	O = 7
	bO = *(*int32)(unsafe.Add(a, uint32(y)+16))
	bP = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bQ = *(*int32)(unsafe.Add(a, uint32(z)+16))
	an = Fn10190(m, b+64, 11, ez+eA+eB+eC+eD+18, bN<<(uint(K)%32)>>(uint(L)%32)+int32(uint32(bN)>>(uint(N)%32))&O|(bM<<(uint(K)%32)>>(uint(L)%32)+int32(uint32(bM)>>(uint(N)%32))&O)|(bO<<(uint(K)%32)>>(uint(L)%32)+int32(uint32(bO)>>(uint(N)%32))&O)|(bP<<(uint(K)%32)>>(uint(L)%32)+int32(uint32(bP)>>(uint(N)%32))&O)|(bQ<<(uint(K)%32)>>(uint(L)%32)+int32(uint32(bQ)>>(uint(N)%32))&O))
	a = m.M
	if an == 0 {
		p = z
		q = ai
		r = f
		s = y
		t = C
		u = c
		v = o
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bR {
		goto K
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bS
	if bS != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
K:
	bT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bT {
		goto L
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bU
	if bU != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
L:
	bV = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bV {
		goto M
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bW
	if bW != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
M:
	bX = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bX {
		goto N
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bY
	if bY != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
N:
	bZ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bZ {
		aL = an
		goto j
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b0
	if b0 != 0 {
		I = an
		goto f
	}
	b1 = z
	b2 = an
	goto x
aE:
	aH = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dZ = m.G27
	if aH != dZ {
		goto aJ
	}
	bC = *(*int32)(unsafe.Add(a, uint32(k)))
	if bC <= 1073741823 {
		goto aK
	}
	o = k
o:
	ec = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[123])))
	ed = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(ed)+72))
	if bH == 0 {
		goto aL
	}
	ee = m.T0[bH].(func(*base.Module, int32, int32) int32)(m, d, bG)
	a = m.M
	l = ee
aM:
	if l != 0 {
		goto aG
	}
	bI = o
	goto aF
O:
	if 1073741823 < aI {
		o = ak
		goto o
	}
	bF = aI + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bF
	if bF != 0 {
		o = ak
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	o = ak
	goto o
aJ:
	d0 = m.G28
	if aH != d0 {
		goto aN
	}
	d1 = m.G28
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+44))
	d3 = m.T0[d2].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	aj = d3
P:
	if aj != 0 {
		goto aO
	}
	bE = 0
	p = bE
	q = k
	r = f
	s = y
	t = 712
	u = c
	v = bE
	goto a
aK:
	bD = bC + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = bD
	ak = k
	aI = bD
	goto O
aN:
	d4 = m.G29
	if aH == d4 {
		d5 = m.G29
		d6 = *(*int32)(unsafe.Add(a, uint32(d5)+44))
		d7 = m.T0[d6].(func(*base.Module, int32) int32)(m, k)
		a = m.M
		aj = d7
		goto P
	}
	d8 = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[113])))
	ea = m.Env.PyObject_Format(m, k, d9)
	a = m.M
	aj = ea
	goto P
aO:
	eb = *(*int32)(unsafe.Add(a, uint32(k)))
	ak = aj
	aI = eb
	goto O
aL:
	ef = m.Env.PyObject_GetAttr(m, d, bG)
	a = m.M
	l = ef
	goto aM
Q:
	if 1073741823 < aK {
		z = am
		goto n
	}
	bL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bL
	if bL != 0 {
		z = am
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	z = am
	goto n
aH:
	eh = m.G28
	if aJ != eh {
		goto aP
	}
	ei = m.G28
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+44))
	ek = m.T0[ej].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	al = ek
R:
	if al != 0 {
		goto aQ
	}
	p = 0
	q = l
	r = f
	s = y
	t = 712
	u = c
	v = o
	goto a
aI:
	bK = bJ + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = bK
	am = l
	aK = bK
	goto Q
aP:
	el = m.G29
	if aJ == el {
		em = m.G29
		en = *(*int32)(unsafe.Add(a, uint32(em)+44))
		eo = m.T0[en].(func(*base.Module, int32) int32)(m, l)
		a = m.M
		al = eo
		goto R
	}
	ep = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[113])))
	er = m.Env.PyObject_Format(m, l, eq)
	a = m.M
	al = er
	goto R
aQ:
	es = *(*int32)(unsafe.Add(a, uint32(l)))
	am = al
	aK = es
	goto Q
}
func Fn10308(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dB = *(*int64)(unsafe.Add(a, uint32(cx)+uint32(_consts[107])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 51560
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J + 104833
	cI = m.G12
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_Format(m, cJ, J+104287, b)
	a = m.M
b:
	cv = m.G1
	Fn10080(m, cv+51543, 1225, cv+2360)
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
	Fn10080(m, cn+51543, 1227, cn+2360)
	a = m.M
	z = 0
	goto h
F:
	cO = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[124])))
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
	aL = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[125])))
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
	cS = m.G21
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
	cT = Fn10092(m, C, aT, aU)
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
	cX = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[126])))
	ap = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[127])))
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
	c2 = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[126])))
	ar = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[128])))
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
	c8 = m.G21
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
	u = Fn10092(m, r, P, Q)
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
	by = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[129])))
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
	cL = m.G16
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = m.Env.PyErr_GivenExceptionMatches(m, aD, cM)
	a = m.M
	if cN == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aw:
	ag = Fn10099(m, af)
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
	cG = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[126])))
	af = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[130])))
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
	cB = Fn10172(m, l3, ay, b+56, ac, b+52, l2, H, cA+51560, ac)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + 51560
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I + 104833
	cD = m.G12
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = m.Env.PyErr_Format(m, cE, I+104287, b+32)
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
	cz = Fn10172(m, l3, ay, b+56, ab, b+52, l2, H, cy+51560, ab)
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
	Fn10080(m, bN+51543, 1228, bN+2360)
	a = m.M
	Fn10081(m, O, b+72, b+76, b+68)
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
	dv = m.G9
	if f == dv {
		goto T
	}
	dw = m.G10
	if f == dw {
		goto T
	}
	dx = m.G5
	if f != dx {
		goto aB
	}
T:
	dy = m.G9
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
	Fn10170(m, dA, h, w, x)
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
	cZ = m.G16
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = m.Env.PyErr_GivenExceptionMatches(m, a9, c0)
	a = m.M
	if c1 == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aI:
	aq = Fn10099(m, ap)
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
	c4 = m.G16
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = m.Env.PyErr_GivenExceptionMatches(m, bc, c5)
	a = m.M
	if c6 != 0 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	goto g
W:
	as = Fn10099(m, ar)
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
	de = m.Env.Py_EnterRecursiveCall(m, dd+11065)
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
	dh = m.G19
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	m.Env.PyErr_SetString(m, di, dg+43629)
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
	dq = m.Env.Py_EnterRecursiveCall(m, dp+11065)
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
	dt = m.G19
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	m.Env.PyErr_SetString(m, du, ds+43629)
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
func Fn10878(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bb, dn, b, do, aJ, aK, bc, aL, dp, dq, s, ar, dr, ds, dt, as int32
	var bd, R, du, be, dv, bf, dw, at, dx, dy, dz, bg, bh, dA, k, dB int32
	var dC, aM, bi, dD, dE, bj, bk, dF, dG, bl, e, bm, bn, aN, bo, dH int32
	var dI, bp, bq, au, br, dJ, aO, av, bs, dK, bt, aP, bu, bv, S, dL int32
	var dM, dN, dO, aQ, bw, bx, by, dP, dQ, dR, aw, bz, ax, bA, aR, bB int32
	var bC, bD, bE, aS, T, U, V, bF, bG, h, bH, bI, dS, dT, ay, t int32
	var bJ, dU, u, dV, W, bK, dW, dX, bL, bM, bN, bO, bP, bQ, bR, f int32
	var c, i, dY, dZ, d0, d1, bS, bT, bU, bV, bW, bX, bY, d2, d3, bZ int32
	var d, b0, b1, b2, b3, d4, d5, b4, b5, az, b6, d6, aT, aA, b7, d7 int32
	var b8, aU, b9, ca, X, d8, d9, ea, eb, cb, cc, ec, ed, ee, aB, cd int32
	var aC, ce, aV, cf, aW, cg, ch, ci, Y, Z, aa, cj, ck, j, cl, cm int32
	var ef, eg, aD, v, cn, eh, w, ei, ab, ej, ek, co, cp, cq, cr, cs int32
	var ct, n, g, o, el, em, en, eo, cu, cv, aE, cw, cx, aF, cy, ep int32
	var cz, eq, cA, er, cB, es, et, p, q, x, aG, cC, cD, aX, aY, aZ int32
	var cE, cF, eu, ev, ew, ex, ey, a0, a1, aH, cG, cH, ez, eA, eB, eC int32
	var eD, cI, l, ac, a2, a3, a4, a5, a6, a7, a8, cJ, cK, y, z, A int32
	var B, C, D, E, cL, cM, cN, cO, cP, cQ, a9, ba, cR, ad, ae, af int32
	var ag, ah, cS, cT, cU, cV, cW, cX, cY, F, G, H, I, cZ, c0, c1 int32
	var c2, c3, ai, aj, ak, al, am, an, ao, c4, c5, ap, J, K, L, N int32
	var O, P, Q, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di int32
	var dj, r, aI, dk, dl, dm, aq int32
	var eE int64
	_, _, _, _, _, _, _, _ = dt, dz, dO, dR, eb, ee, ey, eD
	bb = 0
	dn = m.G0
	b = dn - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bb
	do = m.G1
	eE = *(*int64)(unsafe.Add(a, uint32(do)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eE
	if l3 == bb {
		goto w
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aJ < 0 {
		goto a
	}
	if aJ == 0 {
		goto w
	}
	switch l2 {
	case 0:
		goto x
	case 1:
		goto Z
	default:
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = at + 36540
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = at + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = at + 104833
	dx = m.G12
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = m.Env.PyErr_Format(m, dy, at+104287, b+96)
	a = m.M
a:
	dm = m.G1
	Fn10711(m, dm+36505, 215, dm+2414)
	a = m.M
	aq = 0
e:
	m.G0 = b + 160
	return aq
y:
	if k == 0 {
		goto ab
	}
	dB = m.G5
	if k != dB {
		goto ac
	}
	dC = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[137])))
	bi = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bi {
		c5 = aM
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bi + 1
	dD = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[137])))
	c5 = dE
ad:
	ap = 0
	J = ap
	K = c5
	L = ap
	N = 0
	O = ap
	P = ap
	Q = ap
z:
	c6 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c6 {
		goto A
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c7
	if c7 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	if N == 0 {
		goto i
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < c8 {
		goto i
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = c9
	if c9 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
i:
	if J == 0 {
		goto j
	}
	da = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < da {
		goto j
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = db
	if db != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
j:
	if P == 0 {
		goto k
	}
	dc = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dc {
		goto k
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dd
	if dd != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
k:
	if O == 0 {
		goto l
	}
	de = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < de {
		goto l
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = df
	if df != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
l:
	if Q == 0 {
		goto m
	}
	dg = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dg {
		goto m
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dh
	if dh != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
m:
	if L == 0 {
		r = K
		goto f
	}
	di = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < di {
		r = K
		goto f
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dj
	if dj != 0 {
		r = K
		goto f
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	r = K
f:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aI == 0 {
		aq = r
		goto e
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dk {
		aq = r
		goto e
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dl
	if dl != 0 {
		aq = r
		goto e
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	aq = r
	goto e
ae:
	dA = m.Env.PyObject_GetAttr(m, R, be)
	a = m.M
	k = dA
	goto y
af:
	if s == 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bg {
		goto a
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bh
	if bh != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto a
n:
	du = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[132])))
	dv = *(*int32)(unsafe.Add(a, uint32(R)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(dv)+72))
	if bf == 0 {
		goto ae
	}
	dw = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, R, be)
	a = m.M
	k = dw
	goto y
w:
	if l2 != 1 {
		goto aa
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	bd = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bd {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bd + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = as
	R = as
	goto n
x:
	aL = 0
	dp = m.G1
	dq = Fn10842(m, l3, l1+l2<<2, b+152, aL, b+148, l2, aJ, dp+36540, aL)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if dq < aL {
		goto af
	}
	if l2 != 0 {
		R = s
		goto n
	}
	if s != 0 {
		R = s
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+144))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 1
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ar + 36540
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ar + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ar + 104833
	dr = m.G12
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = m.Env.PyErr_Format(m, ds, ar+104287, b+128)
	a = m.M
	goto a
Z:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	bc = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bc {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bc + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aK
	goto x
c:
	c4 = m.G1
	Fn10711(m, c4+36505, am, c4+2414)
	a = m.M
	J = ai
	K = 0
	L = aj
	N = ak
	O = al
	P = an
	Q = ao
	goto z
B:
	c3 = 0
	ai = cZ
	aj = c3
	ak = c0
	al = bl
	am = c1
	an = c2
	ao = c3
	goto c
b:
	cZ = F
	c0 = I
	c1 = G
	c2 = H
	goto B
C:
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
	F = cU
	G = cW
	H = cX
	I = cY
	goto b
o:
	cS = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cS {
		F = ad
		G = af
		H = ag
		I = ah
		goto b
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cT
	if cT != 0 {
		F = ad
		G = af
		H = ag
		I = ah
		goto b
	}
	cU = ad
	cV = ae
	cW = af
	cX = ag
	cY = ah
	goto C
p:
	cR = 0
	ad = cR
	ae = e
	af = a9
	ag = cR
	ah = ba
	goto o
q:
	if D == 0 {
		goto r
	}
	cL = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cL {
		goto r
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cM
	if cM != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
r:
	if A == 0 {
		goto s
	}
	cN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cN {
		goto s
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cO
	if cO != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
s:
	if z == 0 {
		F = y
		G = B
		H = C
		I = E
		goto b
	}
	cP = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cP {
		F = y
		G = B
		H = C
		I = E
		goto b
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cQ
	if cQ != 0 {
		F = y
		G = B
		H = C
		I = E
		goto b
	}
	cU = y
	cV = z
	cW = B
	cX = C
	cY = E
	goto C
t:
	cJ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cJ {
		goto D
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cK
	if cK != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
D:
	y = a6
	z = a5
	A = a8
	B = a2
	C = a7
	D = a3
	E = a4
	goto q
u:
	cG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cG {
		goto E
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cH
	if cH != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	ez = Fn10874(m)
	a = m.M
	if ez != 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a0
	eA = m.G1
	eB = m.G22
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = m.Env.PyErr_Format(m, eC, eA+45284, b+80)
	a = m.M
ai:
	cI = 220
	l = 0
	if t == l {
		y = l
		z = l
		A = l
		B = cI
		C = l
		D = aH
		E = l
		goto q
	}
	ac = t
	a2 = cI
	a3 = aH
	a4 = l
	a5 = l
	a6 = l
	a7 = l
	a8 = l
	goto t
F:
	if bW == 0 {
		goto aj
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bX {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bX + 1
ak:
	bY = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c
	bZ = 0
	d = m.Env.PyObject_VectorcallMethod(m, d3, b+152, int32(-2147483646), bZ)
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b0 {
		goto G
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b1
	if b1 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	if d != 0 {
		goto al
	}
	b2 = 0
	ai = f
	aj = b2
	ak = c
	al = b2
	am = 222
	an = i
	ao = bZ
	goto c
ab:
	bV = m.G1
	Fn10711(m, bV+36505, 217, bV+2414)
	a = m.M
	r = 0
	goto f
ac:
	bj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bj {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bj + 1
am:
	bk = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = k
	bl = 0
	e = m.Env.PyObject_VectorcallMethod(m, dG, b+152, int32(-2147483646), bl)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bm {
		goto H
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bn
	if bn != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
H:
	if e == 0 {
		aN = 0
		cZ = aN
		c0 = aN
		c1 = 220
		c2 = aN
		goto B
	}
	bo = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dH = m.G31
	if bo == dH {
		goto an
	}
	dI = m.G32
	if bo != dI {
		goto ao
	}
	bp = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bp != 3 {
		S = bp
		goto I
	}
	bq = *(*int32)(unsafe.Add(a, uint32(e)+12))
	au = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < br {
		aO = bq
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = br + 1
	dJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aO = dJ
ap:
	av = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bs {
		bt = aO
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bs + 1
	dK = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bt = dK
aq:
	aP = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(aP)))
	if bu <= 1073741823 {
		bC = av
		bD = bu
		bE = au
		aS = aP
		goto J
	}
	T = av
	U = au
	V = aP
K:
	bF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bF {
		f = T
		c = U
		i = V
		goto g
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bG
	if bG == 0 {
		bO = T
		bP = e
		bQ = U
		bR = V
		goto L
	}
	f = T
	c = U
	i = V
g:
	dY = m.G9
	if f == dY {
		goto M
	}
	dZ = m.G10
	if f == dZ {
		goto M
	}
	d0 = m.G5
	if f != d0 {
		goto ar
	}
M:
	d1 = m.G9
	bW = base.B2i32(f == d1)
	goto F
L:
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
	f = bO
	c = bQ
	i = bR
	goto g
as:
	bH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bH {
		goto N
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bI
	if bI != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
N:
	dS = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(dT)+112))
	t = m.T0[ay].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if t != 0 {
		goto at
	}
	bJ = 0
	a0 = dS + 21920
	a1 = bJ
	aH = bJ
	goto u
O:
	a9 = 220
	ba = 0
	goto p
ao:
	h = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if h != 0 {
		goto as
	}
	goto O
J:
	*(*int32)(unsafe.Add(a, uint32(aS))) = bD + 1
	T = bC
	U = bE
	V = aS
	goto K
au:
	aw = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bz {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bz + 1
av:
	ax = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bA = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bA {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bA + 1
aw:
	aR = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bB = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741824 <= bB {
		T = ax
		U = aw
		V = aR
		goto K
	}
	bC = ax
	bD = bB
	bE = aw
	aS = aR
	goto J
I:
	if S < 4 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 3
	dL = m.G1
	dM = m.G22
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = m.Env.PyErr_Format(m, dN, dL+104371, b+48)
	a = m.M
	goto O
an:
	bv = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bv == 3 {
		goto au
	}
	S = bv
	goto I
ax:
	aQ = 0
	bw = 220
	if S < aQ {
		a9 = bw
		ba = aQ
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	bx = m.G1
	if S == 1 {
		goto ay
	}
	by = 21920
az:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bx + by
	dP = m.G22
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = m.Env.PyErr_Format(m, dQ, bx+45284, b+64)
	a = m.M
	a9 = bw
	ba = aQ
	goto p
ay:
	by = 104833
	goto az
at:
	dU = m.G1
	u = m.T0[ay].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if u == 0 {
		a0 = dU + 104833
		a1 = 1
		aH = 0
		goto u
	}
	dV = m.G1
	W = m.T0[ay].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if W == 0 {
		a0 = dV + 21920
		a1 = 2
		aH = u
		goto u
	}
	bK = 0
	dW = m.T0[ay].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	dX = Fn10872(m, dW, 3)
	a = m.M
	if !(bK <= dX) {
		bL = 0
		ac = t
		a2 = 220
		a3 = u
		a4 = bK
		a5 = h
		a6 = bL
		a7 = bL
		a8 = W
		goto t
	}
	bM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bM {
		f = u
		c = t
		i = W
		goto g
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bN
	if bN != 0 {
		f = u
		c = t
		i = W
		goto g
	}
	bO = u
	bP = h
	bQ = t
	bR = W
	goto L
ar:
	bS = 0
	bT = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if bS <= bT {
		bW = bT
		goto F
	}
	bU = 0
	ai = f
	aj = bU
	ak = c
	al = bU
	am = 221
	an = i
	ao = bS
	goto c
v:
	cE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cE {
		goto P
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cF
	if cF != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
P:
	eu = Fn10874(m)
	a = m.M
	if eu != 0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aX
	ev = m.G1
	ew = m.G22
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = m.Env.PyErr_Format(m, ex, ev+45284, b+32)
	a = m.M
aA:
	y = f
	z = 0
	A = v
	B = 222
	C = i
	D = aY
	E = c
	goto q
d:
	aG = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aG != 0 {
		goto aB
	}
	ai = f
	aj = p
	ak = c
	al = q
	am = 227
	an = i
	ao = x
	goto c
Q:
	if cy == 0 {
		goto aC
	}
	p = n
	q = o
	x = g
	goto d
aj:
	cv = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < aE {
		aF = cv
		goto R
	}
	cw = m.G5
	*(*int32)(unsafe.Add(a, uint32(cw))) = aE + 1
	if aE == 1073741823 {
		aF = cw
		goto R
	}
	cx = m.G5
	*(*int32)(unsafe.Add(a, uint32(cx))) = aE + 2
	aF = cx
R:
	p = aF
	q = aF
	x = 0
	goto d
al:
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d4 = m.G31
	if b3 == d4 {
		goto aD
	}
	d5 = m.G32
	if b3 != d5 {
		goto aE
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if b4 != 3 {
		X = b4
		goto S
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	az = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < b6 {
		aT = b5
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = b6 + 1
	d6 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aT = d6
aF:
	aA = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < b7 {
		b8 = aT
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = b7 + 1
	d7 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b8 = d7
aG:
	aU = *(*int32)(unsafe.Add(a, uint32(b8)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if b9 <= 1073741823 {
		aW = aU
		cg = b9
		ch = aA
		ci = az
		goto T
	}
	Y = aU
	Z = aA
	aa = az
U:
	cj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cj {
		n = Y
		g = Z
		o = aa
		goto h
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ck
	if ck == 0 {
		cq = d
		cr = Y
		cs = Z
		ct = aa
		goto V
	}
	n = Y
	g = Z
	o = aa
h:
	el = m.G9
	if g == el {
		goto W
	}
	em = m.G10
	if g == em {
		goto W
	}
	en = m.G5
	if g != en {
		goto aH
	}
W:
	eo = m.G9
	cy = base.B2i32(g == eo)
	goto Q
V:
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
	n = cr
	g = cs
	o = ct
	goto h
aI:
	cl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cl {
		goto X
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cm
	if cm != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
X:
	ef = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(eg)+112))
	v = m.T0[aD].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if v != 0 {
		goto aJ
	}
	cn = 0
	aX = ef + 21920
	aY = cn
	aZ = cn
	goto v
Y:
	ad = f
	ae = d
	af = 222
	ag = i
	ah = c
	goto o
aE:
	j = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if j != 0 {
		goto aI
	}
	goto Y
T:
	*(*int32)(unsafe.Add(a, uint32(aW))) = cg + 1
	Y = aW
	Z = ch
	aa = ci
	goto U
aK:
	aB = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cd = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cd {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = cd + 1
aL:
	aC = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ce = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ce {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = ce + 1
aM:
	aV = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cf = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741824 <= cf {
		Y = aV
		Z = aC
		aa = aB
		goto U
	}
	aW = aV
	cg = cf
	ch = aC
	ci = aB
	goto T
S:
	if X < 4 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	d8 = m.G1
	d9 = m.G22
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = m.Env.PyErr_Format(m, ea, d8+104371, b)
	a = m.M
	goto Y
aD:
	ca = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ca == 3 {
		goto aK
	}
	X = ca
	goto S
aN:
	if X < 0 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = X
	cb = m.G1
	if X == 1 {
		goto aP
	}
	cc = 21920
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cb + cc
	ec = m.G22
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = m.Env.PyErr_Format(m, ed, cb+45284, b+16)
	a = m.M
aO:
	ad = f
	ae = d
	af = 222
	ag = i
	ah = c
	goto o
aP:
	cc = 104833
	goto aQ
aJ:
	eh = m.G1
	w = m.T0[aD].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if w == 0 {
		aX = eh + 104833
		aY = 0
		aZ = 1
		goto v
	}
	ei = m.G1
	ab = m.T0[aD].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if ab == 0 {
		aX = ei + 21920
		aY = w
		aZ = 2
		goto v
	}
	ej = m.T0[aD].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	ek = Fn10872(m, ej, 3)
	a = m.M
	if !(0 <= ek) {
		ac = ab
		a2 = 222
		a3 = w
		a4 = c
		a5 = j
		a6 = f
		a7 = i
		a8 = v
		goto t
	}
	co = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < co {
		n = ab
		g = w
		o = v
		goto h
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cp
	if cp != 0 {
		n = ab
		g = w
		o = v
		goto h
	}
	cq = j
	cr = ab
	cs = w
	ct = v
	goto V
aH:
	cu = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= cu {
		cy = cu
		goto Q
	}
	ai = f
	aj = n
	ak = c
	al = o
	am = 223
	an = i
	ao = g
	goto c
aC:
	ep = m.G5
	cz = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < cz {
		goto aR
	}
	eq = m.G5
	*(*int32)(unsafe.Add(a, uint32(eq))) = cz + 1
aR:
	cA = *(*int32)(unsafe.Add(a, uint32(n)))
	er = m.G5
	if !(cA <= 1073741823) {
		p = er
		q = o
		x = g
		goto d
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cB
	es = m.G5
	if cB != 0 {
		p = es
		q = o
		x = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	et = m.G5
	p = et
	q = o
	x = g
	goto d
aB:
	cC = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cC {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = cC + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(aG)+16)) = q
	cD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cD {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = cD + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(aG)+20)) = p
	J = f
	K = aG
	L = p
	N = c
	O = q
	P = i
	Q = x
	goto z
}
func Fn10880(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bb, dn, b, do, aJ, aK, bc, aL, dp, dq, s, ar, dr, ds, dt, as int32
	var bd, R, du, be, dv, bf, dw, at, dx, dy, dz, bg, bh, dA, k, dB int32
	var dC, aM, bi, dD, dE, bj, bk, dF, dG, bl, e, bm, bn, aN, bo, dH int32
	var dI, bp, bq, au, br, dJ, aO, av, bs, dK, bt, aP, bu, bv, S, dL int32
	var dM, dN, dO, aQ, bw, bx, by, dP, dQ, dR, aw, bz, ax, bA, aR, bB int32
	var bC, bD, bE, aS, T, U, V, bF, bG, h, bH, bI, dS, dT, ay, t int32
	var bJ, dU, u, dV, W, bK, dW, dX, bL, bM, bN, bO, bP, bQ, bR, f int32
	var c, i, dY, dZ, d0, d1, bS, bT, bU, bV, bW, bX, bY, d2, d3, bZ int32
	var d, b0, b1, b2, b3, d4, d5, b4, b5, az, b6, d6, aT, aA, b7, d7 int32
	var b8, aU, b9, ca, X, d8, d9, ea, eb, cb, cc, ec, ed, ee, aB, cd int32
	var aC, ce, aV, cf, aW, cg, ch, ci, Y, Z, aa, cj, ck, j, cl, cm int32
	var ef, eg, aD, v, cn, eh, w, ei, ab, ej, ek, co, cp, cq, cr, cs int32
	var ct, n, g, o, el, em, en, eo, cu, cv, aE, cw, cx, aF, cy, ep int32
	var cz, eq, cA, er, cB, es, et, p, q, x, aG, cC, cD, aX, aY, aZ int32
	var cE, cF, eu, ev, ew, ex, ey, a0, a1, aH, cG, cH, ez, eA, eB, eC int32
	var eD, cI, l, ac, a2, a3, a4, a5, a6, a7, a8, cJ, cK, y, z, A int32
	var B, C, D, E, cL, cM, cN, cO, cP, cQ, a9, ba, cR, ad, ae, af int32
	var ag, ah, cS, cT, cU, cV, cW, cX, cY, F, G, H, I, cZ, c0, c1 int32
	var c2, c3, ai, aj, ak, al, am, an, ao, c4, c5, ap, J, K, L, N int32
	var O, P, Q, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di int32
	var dj, r, aI, dk, dl, dm, aq int32
	var eE int64
	_, _, _, _, _, _, _, _ = dt, dz, dO, dR, eb, ee, ey, eD
	bb = 0
	dn = m.G0
	b = dn - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bb
	do = m.G1
	eE = *(*int64)(unsafe.Add(a, uint32(do)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eE
	if l3 == bb {
		goto w
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aJ < 0 {
		goto a
	}
	if aJ == 0 {
		goto w
	}
	switch l2 {
	case 0:
		goto x
	case 1:
		goto Z
	default:
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = at + 36540
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = at + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = at + 104833
	dx = m.G12
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = m.Env.PyErr_Format(m, dy, at+104287, b+96)
	a = m.M
a:
	dm = m.G1
	Fn10711(m, dm+36458, 249, dm+2414)
	a = m.M
	aq = 0
e:
	m.G0 = b + 160
	return aq
y:
	if k == 0 {
		goto ab
	}
	dB = m.G5
	if k != dB {
		goto ac
	}
	dC = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[137])))
	bi = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bi {
		c5 = aM
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bi + 1
	dD = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[137])))
	c5 = dE
ad:
	ap = 0
	J = ap
	K = c5
	L = ap
	N = 0
	O = ap
	P = ap
	Q = ap
z:
	c6 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c6 {
		goto A
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c7
	if c7 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	if N == 0 {
		goto i
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < c8 {
		goto i
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = c9
	if c9 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
i:
	if J == 0 {
		goto j
	}
	da = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < da {
		goto j
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = db
	if db != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
j:
	if P == 0 {
		goto k
	}
	dc = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dc {
		goto k
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dd
	if dd != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
k:
	if O == 0 {
		goto l
	}
	de = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < de {
		goto l
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = df
	if df != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
l:
	if Q == 0 {
		goto m
	}
	dg = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dg {
		goto m
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dh
	if dh != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
m:
	if L == 0 {
		r = K
		goto f
	}
	di = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < di {
		r = K
		goto f
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dj
	if dj != 0 {
		r = K
		goto f
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	r = K
f:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aI == 0 {
		aq = r
		goto e
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dk {
		aq = r
		goto e
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dl
	if dl != 0 {
		aq = r
		goto e
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	aq = r
	goto e
ae:
	dA = m.Env.PyObject_GetAttr(m, R, be)
	a = m.M
	k = dA
	goto y
af:
	if s == 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bg {
		goto a
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bh
	if bh != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto a
n:
	du = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[132])))
	dv = *(*int32)(unsafe.Add(a, uint32(R)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(dv)+72))
	if bf == 0 {
		goto ae
	}
	dw = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, R, be)
	a = m.M
	k = dw
	goto y
w:
	if l2 != 1 {
		goto aa
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	bd = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bd {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bd + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = as
	R = as
	goto n
x:
	aL = 0
	dp = m.G1
	dq = Fn10842(m, l3, l1+l2<<2, b+152, aL, b+148, l2, aJ, dp+36540, aL)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if dq < aL {
		goto af
	}
	if l2 != 0 {
		R = s
		goto n
	}
	if s != 0 {
		R = s
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+144))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 1
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ar + 36540
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ar + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ar + 104833
	dr = m.G12
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = m.Env.PyErr_Format(m, ds, ar+104287, b+128)
	a = m.M
	goto a
Z:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	bc = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bc {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bc + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aK
	goto x
c:
	c4 = m.G1
	Fn10711(m, c4+36458, am, c4+2414)
	a = m.M
	J = ai
	K = 0
	L = aj
	N = ak
	O = al
	P = an
	Q = ao
	goto z
B:
	c3 = 0
	ai = cZ
	aj = c3
	ak = c0
	al = bl
	am = c1
	an = c2
	ao = c3
	goto c
b:
	cZ = F
	c0 = I
	c1 = G
	c2 = H
	goto B
C:
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
	F = cU
	G = cW
	H = cX
	I = cY
	goto b
o:
	cS = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cS {
		F = ad
		G = af
		H = ag
		I = ah
		goto b
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cT
	if cT != 0 {
		F = ad
		G = af
		H = ag
		I = ah
		goto b
	}
	cU = ad
	cV = ae
	cW = af
	cX = ag
	cY = ah
	goto C
p:
	cR = 0
	ad = cR
	ae = e
	af = a9
	ag = cR
	ah = ba
	goto o
q:
	if D == 0 {
		goto r
	}
	cL = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cL {
		goto r
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cM
	if cM != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
r:
	if A == 0 {
		goto s
	}
	cN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cN {
		goto s
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cO
	if cO != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
s:
	if z == 0 {
		F = y
		G = B
		H = C
		I = E
		goto b
	}
	cP = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cP {
		F = y
		G = B
		H = C
		I = E
		goto b
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cQ
	if cQ != 0 {
		F = y
		G = B
		H = C
		I = E
		goto b
	}
	cU = y
	cV = z
	cW = B
	cX = C
	cY = E
	goto C
t:
	cJ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cJ {
		goto D
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cK
	if cK != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
D:
	y = a6
	z = a5
	A = a8
	B = a2
	C = a7
	D = a3
	E = a4
	goto q
u:
	cG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cG {
		goto E
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cH
	if cH != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	ez = Fn10874(m)
	a = m.M
	if ez != 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a0
	eA = m.G1
	eB = m.G22
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = m.Env.PyErr_Format(m, eC, eA+45284, b+80)
	a = m.M
ai:
	cI = 254
	l = 0
	if t == l {
		y = l
		z = l
		A = l
		B = cI
		C = l
		D = aH
		E = l
		goto q
	}
	ac = t
	a2 = cI
	a3 = aH
	a4 = l
	a5 = l
	a6 = l
	a7 = l
	a8 = l
	goto t
F:
	if bW == 0 {
		goto aj
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bX {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bX + 1
ak:
	bY = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c
	bZ = 0
	d = m.Env.PyObject_VectorcallMethod(m, d3, b+152, int32(-2147483646), bZ)
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b0 {
		goto G
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b1
	if b1 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	if d != 0 {
		goto al
	}
	b2 = 0
	ai = f
	aj = b2
	ak = c
	al = b2
	am = 256
	an = i
	ao = bZ
	goto c
ab:
	bV = m.G1
	Fn10711(m, bV+36458, 251, bV+2414)
	a = m.M
	r = 0
	goto f
ac:
	bj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bj {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bj + 1
am:
	bk = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = k
	bl = 0
	e = m.Env.PyObject_VectorcallMethod(m, dG, b+152, int32(-2147483646), bl)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bm {
		goto H
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bn
	if bn != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
H:
	if e == 0 {
		aN = 0
		cZ = aN
		c0 = aN
		c1 = 254
		c2 = aN
		goto B
	}
	bo = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dH = m.G31
	if bo == dH {
		goto an
	}
	dI = m.G32
	if bo != dI {
		goto ao
	}
	bp = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bp != 3 {
		S = bp
		goto I
	}
	bq = *(*int32)(unsafe.Add(a, uint32(e)+12))
	au = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < br {
		aO = bq
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = br + 1
	dJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aO = dJ
ap:
	av = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bs {
		bt = aO
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bs + 1
	dK = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bt = dK
aq:
	aP = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(aP)))
	if bu <= 1073741823 {
		bC = av
		bD = bu
		bE = au
		aS = aP
		goto J
	}
	T = av
	U = au
	V = aP
K:
	bF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bF {
		f = T
		c = U
		i = V
		goto g
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bG
	if bG == 0 {
		bO = T
		bP = e
		bQ = U
		bR = V
		goto L
	}
	f = T
	c = U
	i = V
g:
	dY = m.G9
	if f == dY {
		goto M
	}
	dZ = m.G10
	if f == dZ {
		goto M
	}
	d0 = m.G5
	if f != d0 {
		goto ar
	}
M:
	d1 = m.G9
	bW = base.B2i32(f == d1)
	goto F
L:
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
	f = bO
	c = bQ
	i = bR
	goto g
as:
	bH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bH {
		goto N
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bI
	if bI != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
N:
	dS = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(dT)+112))
	t = m.T0[ay].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if t != 0 {
		goto at
	}
	bJ = 0
	a0 = dS + 21920
	a1 = bJ
	aH = bJ
	goto u
O:
	a9 = 254
	ba = 0
	goto p
ao:
	h = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if h != 0 {
		goto as
	}
	goto O
J:
	*(*int32)(unsafe.Add(a, uint32(aS))) = bD + 1
	T = bC
	U = bE
	V = aS
	goto K
au:
	aw = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bz {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bz + 1
av:
	ax = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bA = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bA {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bA + 1
aw:
	aR = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bB = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741824 <= bB {
		T = ax
		U = aw
		V = aR
		goto K
	}
	bC = ax
	bD = bB
	bE = aw
	aS = aR
	goto J
I:
	if S < 4 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 3
	dL = m.G1
	dM = m.G22
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = m.Env.PyErr_Format(m, dN, dL+104371, b+48)
	a = m.M
	goto O
an:
	bv = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bv == 3 {
		goto au
	}
	S = bv
	goto I
ax:
	aQ = 0
	bw = 254
	if S < aQ {
		a9 = bw
		ba = aQ
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	bx = m.G1
	if S == 1 {
		goto ay
	}
	by = 21920
az:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bx + by
	dP = m.G22
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = m.Env.PyErr_Format(m, dQ, bx+45284, b+64)
	a = m.M
	a9 = bw
	ba = aQ
	goto p
ay:
	by = 104833
	goto az
at:
	dU = m.G1
	u = m.T0[ay].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if u == 0 {
		a0 = dU + 104833
		a1 = 1
		aH = 0
		goto u
	}
	dV = m.G1
	W = m.T0[ay].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if W == 0 {
		a0 = dV + 21920
		a1 = 2
		aH = u
		goto u
	}
	bK = 0
	dW = m.T0[ay].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	dX = Fn10872(m, dW, 3)
	a = m.M
	if !(bK <= dX) {
		bL = 0
		ac = t
		a2 = 254
		a3 = u
		a4 = bK
		a5 = h
		a6 = bL
		a7 = bL
		a8 = W
		goto t
	}
	bM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bM {
		f = u
		c = t
		i = W
		goto g
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bN
	if bN != 0 {
		f = u
		c = t
		i = W
		goto g
	}
	bO = u
	bP = h
	bQ = t
	bR = W
	goto L
ar:
	bS = 0
	bT = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if bS <= bT {
		bW = bT
		goto F
	}
	bU = 0
	ai = f
	aj = bU
	ak = c
	al = bU
	am = 255
	an = i
	ao = bS
	goto c
v:
	cE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cE {
		goto P
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cF
	if cF != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
P:
	eu = Fn10874(m)
	a = m.M
	if eu != 0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aX
	ev = m.G1
	ew = m.G22
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = m.Env.PyErr_Format(m, ex, ev+45284, b+32)
	a = m.M
aA:
	y = f
	z = 0
	A = v
	B = 256
	C = i
	D = aY
	E = c
	goto q
d:
	aG = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aG != 0 {
		goto aB
	}
	ai = f
	aj = p
	ak = c
	al = q
	am = 261
	an = i
	ao = x
	goto c
Q:
	if cy == 0 {
		goto aC
	}
	p = n
	q = o
	x = g
	goto d
aj:
	cv = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < aE {
		aF = cv
		goto R
	}
	cw = m.G5
	*(*int32)(unsafe.Add(a, uint32(cw))) = aE + 1
	if aE == 1073741823 {
		aF = cw
		goto R
	}
	cx = m.G5
	*(*int32)(unsafe.Add(a, uint32(cx))) = aE + 2
	aF = cx
R:
	p = aF
	q = aF
	x = 0
	goto d
al:
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d4 = m.G31
	if b3 == d4 {
		goto aD
	}
	d5 = m.G32
	if b3 != d5 {
		goto aE
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if b4 != 3 {
		X = b4
		goto S
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	az = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < b6 {
		aT = b5
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = b6 + 1
	d6 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aT = d6
aF:
	aA = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < b7 {
		b8 = aT
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = b7 + 1
	d7 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b8 = d7
aG:
	aU = *(*int32)(unsafe.Add(a, uint32(b8)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if b9 <= 1073741823 {
		aW = aU
		cg = b9
		ch = aA
		ci = az
		goto T
	}
	Y = aU
	Z = aA
	aa = az
U:
	cj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cj {
		n = Y
		g = Z
		o = aa
		goto h
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ck
	if ck == 0 {
		cq = d
		cr = Y
		cs = Z
		ct = aa
		goto V
	}
	n = Y
	g = Z
	o = aa
h:
	el = m.G9
	if g == el {
		goto W
	}
	em = m.G10
	if g == em {
		goto W
	}
	en = m.G5
	if g != en {
		goto aH
	}
W:
	eo = m.G9
	cy = base.B2i32(g == eo)
	goto Q
V:
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
	n = cr
	g = cs
	o = ct
	goto h
aI:
	cl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cl {
		goto X
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cm
	if cm != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
X:
	ef = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(eg)+112))
	v = m.T0[aD].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if v != 0 {
		goto aJ
	}
	cn = 0
	aX = ef + 21920
	aY = cn
	aZ = cn
	goto v
Y:
	ad = f
	ae = d
	af = 256
	ag = i
	ah = c
	goto o
aE:
	j = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if j != 0 {
		goto aI
	}
	goto Y
T:
	*(*int32)(unsafe.Add(a, uint32(aW))) = cg + 1
	Y = aW
	Z = ch
	aa = ci
	goto U
aK:
	aB = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cd = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cd {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = cd + 1
aL:
	aC = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ce = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ce {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = ce + 1
aM:
	aV = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cf = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741824 <= cf {
		Y = aV
		Z = aC
		aa = aB
		goto U
	}
	aW = aV
	cg = cf
	ch = aC
	ci = aB
	goto T
S:
	if X < 4 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	d8 = m.G1
	d9 = m.G22
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = m.Env.PyErr_Format(m, ea, d8+104371, b)
	a = m.M
	goto Y
aD:
	ca = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ca == 3 {
		goto aK
	}
	X = ca
	goto S
aN:
	if X < 0 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = X
	cb = m.G1
	if X == 1 {
		goto aP
	}
	cc = 21920
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cb + cc
	ec = m.G22
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = m.Env.PyErr_Format(m, ed, cb+45284, b+16)
	a = m.M
aO:
	ad = f
	ae = d
	af = 256
	ag = i
	ah = c
	goto o
aP:
	cc = 104833
	goto aQ
aJ:
	eh = m.G1
	w = m.T0[aD].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if w == 0 {
		aX = eh + 104833
		aY = 0
		aZ = 1
		goto v
	}
	ei = m.G1
	ab = m.T0[aD].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if ab == 0 {
		aX = ei + 21920
		aY = w
		aZ = 2
		goto v
	}
	ej = m.T0[aD].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	ek = Fn10872(m, ej, 3)
	a = m.M
	if !(0 <= ek) {
		ac = ab
		a2 = 256
		a3 = w
		a4 = c
		a5 = j
		a6 = f
		a7 = i
		a8 = v
		goto t
	}
	co = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < co {
		n = ab
		g = w
		o = v
		goto h
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cp
	if cp != 0 {
		n = ab
		g = w
		o = v
		goto h
	}
	cq = j
	cr = ab
	cs = w
	ct = v
	goto V
aH:
	cu = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= cu {
		cy = cu
		goto Q
	}
	ai = f
	aj = n
	ak = c
	al = o
	am = 257
	an = i
	ao = g
	goto c
aC:
	ep = m.G5
	cz = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < cz {
		goto aR
	}
	eq = m.G5
	*(*int32)(unsafe.Add(a, uint32(eq))) = cz + 1
aR:
	cA = *(*int32)(unsafe.Add(a, uint32(n)))
	er = m.G5
	if !(cA <= 1073741823) {
		p = er
		q = o
		x = g
		goto d
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cB
	es = m.G5
	if cB != 0 {
		p = es
		q = o
		x = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	et = m.G5
	p = et
	q = o
	x = g
	goto d
aB:
	cC = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cC {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = cC + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(aG)+16)) = q
	cD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cD {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = cD + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(aG)+20)) = p
	J = f
	K = aG
	L = p
	N = c
	O = q
	P = i
	Q = x
	goto z
}
func Fn11236(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var an, cS, b, aV, cT, ao, cU, H, aW, cV, cW, aX, aY, aZ, cX, cY int32
	var cZ, a0, V, c0, I, ap, a1, c1, c2, a2, c3, c4, a3, aq, c5, ar int32
	var c6, J, a4, a5, c7, c8, c9, a6, as, at, da, au, db, K, a7, a8 int32
	var dc, dd, de, a9, av, p, ba, df, aw, dg, L, bb, bc, dh, di, dj int32
	var bd, ax, be, bf, ay, N, u, dk, g, bg, bh, bi, bj, bk, dl, dm int32
	var bl, bm, bn, bo, W, v, w, bp, dn, bq, do, az, X, Y, Z, br int32
	var e, aa, O, bs, bt, d, f, dp, dq, bu, dr, aA, bv, aB, bw, bx int32
	var aC, ab, aD, by, ds, dt, du, bz, bA, dv, dw, dx, q, bB, dy, dz int32
	var z, A, dA, dB, r, bC, bD, bE, bF, ac, bG, dC, dD, bH, dE, dF int32
	var dG, dH, ad, dI, dJ, bI, bJ, bK, bL, bM, c, l, bN, bO, aE, dK int32
	var aF, x, dL, bP, aG, bQ, aH, bR, dM, B, n, o, bS, dN, dO, aI int32
	var aJ, bT, bU, aK, aL, bV, bW, ae, af, bX, P, ag, s, bY, bZ, b0 int32
	var b1, b2, b3, dP, dQ, dR, ah, b4, b5, b6, b7, b8, b9, ca, cb, cc int32
	var dS, aM, dT, Q, cd, dU, ce, cf, aN, cg, ch, aO, ci, cj, ck, ai int32
	var cl, cm, cn, aj, co, cp, cq, cr, cs, ct, cu, cv, cw, dV, dW, dX int32
	var ak, dY, aP, R, cx, dZ, d0, cy, d1, aQ, d2, S, cz, cA, d3, d4 int32
	var d5, aR, t, d6, d7, cB, d8, d9, cC, cD, cE, cF, cG, cH, ea, aS int32
	var eb, T, cI, cJ, ec, ed, ee, cK, aT, C, D, E, U, cL, cM, cN int32
	var cO, aU, h, i, j, k, ef, eg, cP, al, am, F, G, cQ, cR, y int32
	_ = dH
	an = 0
	cS = m.G0
	b = cS - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = an
	aV = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[140])))
	ao = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[141])))
	cU = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, cT, ao, cU)
	a = m.M
	if H == an {
		goto Y
	}
	aW = *(*int32)(unsafe.Add(a, uint32(H)))
	if aW < 1073741824 {
		goto Z
	}
	cV = m.G5
	cW = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[140])))
	if H != cV {
		aq = aX
		goto h
	}
	at = aX
v:
	da = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[142])))
	db = *(*int32)(unsafe.Add(a, uint32(au)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, at, au, db)
	a = m.M
	if K == 0 {
		goto aa
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a7 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = a7 + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = K
	p = K
ac:
	ba = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[140])))
	aw = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[143])))
	dg = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, df, aw, dg)
	a = m.M
	if L == 0 {
		goto ad
	}
	bb = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bb {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bb + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = L
	bf = L
af:
	ay = 0
	N = 714
	u = m.Env.PyList_New(m, int32(1))
	a = m.M
	if u == ay {
		C = ay
		D = p
		E = N
		goto d
	}
	dk = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(dk))) = bf
	g = m.Env.PyNumber_Add(m, p, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if g == 0 {
		h = ay
		i = p
		j = N
		k = u
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bg {
		goto w
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bh
	if bh != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	bi = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bi {
		goto x
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bj
	if bj != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
x:
	bk = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dl = m.G32
	if bk == dl {
		goto ag
	}
	dm = m.G31
	if bk != dm {
		goto ah
	}
ag:
	bl = *(*int32)(unsafe.Add(a, uint32(g)))
	if bl <= 1073741823 {
		goto ai
	}
	e = g
	aa = 0
	O = 0
i:
	bs = 16
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bt
	d = bt
	f = aa
b:
	if O != 0 {
		goto aj
	}
	dp = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dq = m.G32
	bu = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dp != dq {
		goto ak
	}
	if bu <= f {
		goto f
	}
	dr = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(dr+f<<2)))
	bv = *(*int32)(unsafe.Add(a, uint32(aA)))
	if bv < 1073741824 {
		bx = bv
		aC = aA
		goto y
	}
	ab = aA
z:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ab
	c = ab
	l = f + 1
al:
	if d == 0 {
		goto j
	}
	bN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bN {
		goto j
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bO
	if bO != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	aE = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dK = *(*int32)(unsafe.Add(a, uint32(aE)+92))
	aF = dK
am:
	x = *(*int32)(unsafe.Add(a, uint32(aF)))
	if x == 0 {
		goto an
	}
	dL = m.G5
	if x != dL {
		goto ao
	}
an:
	bP = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	if bP != 0 {
		aF = bP
		goto am
	}
	aG = 0
	B = aG
	n = aG
	o = aG
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	bS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bS {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bS + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	dN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dO = m.G21
	if dN != dO {
		ae = -2147483648
		af = b + bs
		goto k
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bT {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bT + 1
ar:
	bU = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bU {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bU + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aJ
	aK = 1
	aL = b + 12
	bV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bV {
		ae = aK
		af = aL
		goto k
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bW
	if bW != 0 {
		ae = aK
		af = aL
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ae = aK
	af = aL
k:
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bX
	P = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P
	ag = *(*int32)(unsafe.Add(a, uint32(b)+20))
	s = Fn11007(m, ag, af, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	if P == bX {
		goto l
	}
	bY = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bY {
		goto l
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bZ
	if bZ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	b0 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < b0 {
		goto A
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = b1
	if b1 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
A:
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b2
	if s == b2 {
		goto g
	}
	b3 = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[140])))
	dQ = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[141])))
	dR = m.Env.PyDict_SetItem(m, dP, dQ, s)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(s)))
	if dR < 0 {
		goto at
	}
	if 1073741823 < ah {
		goto B
	}
	b4 = ah + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b4
	if b4 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
B:
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b5
	if n == b5 {
		goto m
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b6 {
		goto m
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b7
	if b7 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	if B == 0 {
		goto n
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b8 {
		goto n
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = b9
	if b9 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
n:
	if o == 0 {
		goto o
	}
	ca = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ca {
		goto o
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cb
	if cb != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
o:
	cc = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[140])))
	aM = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[141])))
	dT = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, dS, aM, dT)
	a = m.M
	if Q == 0 {
		goto au
	}
	cd = *(*int32)(unsafe.Add(a, uint32(Q)))
	if cd < 1073741824 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	dU = m.G5
	if Q == dU {
		d = c
		f = l
		goto b
	}
C:
	cy = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[140])))
	aQ = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[141])))
	d2 = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, d1, aQ, d2)
	a = m.M
	if S == 0 {
		goto aw
	}
	cz = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cz {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = cz + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = S
	t = S
ay:
	d6 = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[144])))
	cB = Fn11128(m, d7, t)
	a = m.M
	if cB < 0 {
		aU = t
		goto p
	}
	if cB != 0 {
		goto az
	}
	cD = 0
aA:
	cE = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cE {
		goto D
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cF
	if cF != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
D:
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cG
	if cD == cG {
		d = c
		f = l
		goto b
	}
	cH = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[140])))
	aS = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[141])))
	eb = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, ea, aS, eb)
	a = m.M
	if T == 0 {
		goto aB
	}
	cI = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cI {
		U = T
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = cI + 1
	U = T
E:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	cL = *(*int32)(unsafe.Add(a, uint32(e)))
	if cL <= 1073741823 {
		goto aC
	}
	F = c
	G = U
q:
	cQ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cQ {
		y = G
		goto e
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cR
	if cR != 0 {
		y = G
		goto e
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	y = G
e:
	m.G0 = b + 32
	return y
r:
	if al == 0 {
		y = am
		goto e
	}
	F = al
	G = am
	goto q
a:
	Fn10992(m, i)
	a = m.M
	ef = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn10992(m, ef)
	a = m.M
	Fn10992(m, k)
	a = m.M
	eg = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn10992(m, eg)
	a = m.M
	cP = m.G1
	Fn11017(m, cP+62760, j, cP+2551)
	a = m.M
	al = h
	am = 0
	goto r
p:
	h = c
	i = aU
	j = 719
	k = e
	goto a
F:
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cO
	aU = cO
	goto p
G:
	h = c
	i = 0
	j = cN
	k = e
	goto a
H:
	cN = 719
	goto G
d:
	h = C
	i = D
	j = E
	k = 0
	goto a
I:
	if 1073741823 < az {
		e = X
		aa = Y
		O = Z
		goto i
	}
	br = az + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = br
	if br != 0 {
		e = X
		aa = Y
		O = Z
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	e = X
	aa = Y
	O = Z
	goto i
aD:
	dn = *(*int32)(unsafe.Add(a, uint32(W)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(dn)+112))
	if bq != 0 {
		goto aE
	}
	h = 0
	i = bo
	j = N
	k = W
	goto a
c:
	bp = 0
	h = bp
	i = v
	j = w
	k = bp
	goto a
h:
	c5 = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[141])))
	c6 = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, aq, ar, c6)
	a = m.M
	if J == 0 {
		goto aF
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a4 {
		y = J
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = a4 + 1
	y = J
	goto e
J:
	if 1073741823 < ap {
		goto K
	}
	a1 = ap + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a1
	if a1 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	c1 = m.G5
	c2 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[140])))
	if I == c1 {
		at = a2
		goto v
	}
	aq = a2
	goto h
Y:
	aZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aZ == 0 {
		goto L
	}
	cX = m.G16
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = m.Env.PyErr_GivenExceptionMatches(m, aZ, cY)
	a = m.M
	if cZ != 0 {
		goto aG
	}
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a0
	v = a0
	w = 711
	goto c
Z:
	aY = aW + 1
	*(*int32)(unsafe.Add(a, uint32(H))) = aY
	I = H
	ap = aY
	goto J
L:
	V = Fn11023(m, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = V
	if V != 0 {
		goto aH
	}
	v = 0
	w = 711
	goto c
aG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto L
aH:
	c0 = *(*int32)(unsafe.Add(a, uint32(V)))
	I = V
	ap = c0
	goto J
K:
	c3 = m.G5
	c4 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[140])))
	if I == c3 {
		at = a3
		goto v
	}
	aq = a3
	goto h
aF:
	a5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a5 == 0 {
		goto M
	}
	c7 = m.G16
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = m.Env.PyErr_GivenExceptionMatches(m, a5, c8)
	a = m.M
	if c9 != 0 {
		goto aI
	}
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a6
	v = a6
	w = 712
	goto c
M:
	as = Fn11023(m, ar)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = as
	if as != 0 {
		y = as
		goto e
	}
	v = 0
	w = 712
	goto c
aI:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto M
aa:
	a8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a8 == 0 {
		goto N
	}
	dc = m.G16
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = m.Env.PyErr_GivenExceptionMatches(m, a8, dd)
	a = m.M
	if de != 0 {
		goto aJ
	}
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a9
	v = a9
	w = 714
	goto c
N:
	av = Fn11023(m, au)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = av
	if av != 0 {
		p = av
		goto ac
	}
	v = 0
	w = 714
	goto c
aJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto N
ad:
	bc = m.Env.PyErr_Occurred(m)
	a = m.M
	if bc == 0 {
		goto O
	}
	dh = m.G16
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_GivenExceptionMatches(m, bc, di)
	a = m.M
	if dj != 0 {
		goto aK
	}
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bd
	be = bd
aL:
	h = 0
	i = p
	j = 714
	k = be
	goto a
O:
	ax = Fn11023(m, aw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ax
	if ax != 0 {
		bf = ax
		goto af
	}
	be = 0
	goto aL
aK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto O
ah:
	bo = 0
	W = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if W != 0 {
		goto aD
	}
	v = bo
	w = N
	goto c
ai:
	bm = bl + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = bm
	bn = 0
	az = bm
	X = g
	Y = bn
	Z = bn
	goto I
aE:
	do = *(*int32)(unsafe.Add(a, uint32(g)))
	az = do
	X = W
	Y = -1
	Z = bq
	goto I
f:
	bz = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bz {
		goto P
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bA
	if bA != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
P:
	dv = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[145])))
	if dw == 0 {
		goto aM
	}
	dx = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	bB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bB {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bB + 1
aN:
	dy = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[141])))
	z = Fn11005(m, dz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z
	A = 721
	if z == 0 {
		C = d
		D = q
		E = A
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	dA = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	r = m.Env.PyObject_VectorcallMethod(m, dB, b+12, int32(-2147483646), int32(0))
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bC {
		goto Q
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bD
	if bD != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	bE = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bE {
		goto R
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bF
	if bF != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
R:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ac
	if r == ac {
		C = d
		D = ac
		E = A
		goto d
	}
	bG = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dC = m.G27
	if bG == dC {
		goto S
	}
	dD = m.G5
	if r == dD {
		goto S
	}
	bH = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = bH + 22063
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dE
	dF = m.G12
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = m.Env.PyErr_Format(m, dG, bH+21685, b)
	a = m.M
	h = d
	i = ac
	j = A
	k = r
	goto a
aj:
	aD = m.T0[O].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aD
	if aD != 0 {
		c = aD
		l = f
		goto al
	}
	by = m.Env.PyErr_Occurred(m)
	a = m.M
	if by == 0 {
		goto f
	}
	ds = m.G23
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = Fn11044(m, by, dt)
	a = m.M
	if du != 0 {
		goto aO
	}
	h = d
	i = 0
	j = N
	k = e
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(aC))) = bx + 1
	ab = aC
	goto z
ak:
	if bu <= f {
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e+bs+f<<2)))
	bw = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bw {
		ab = aB
		goto z
	}
	bx = bw
	aC = aB
	goto y
aO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
aM:
	bK = m.G5
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < bL {
		al = d
		am = bK
		goto r
	}
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(bM))) = bL + 1
	al = d
	am = bM
	goto r
S:
	ad = 0
	dI = m.G40
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	Fn11054(m, dJ, r, ad)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bI {
		C = d
		D = ad
		E = A
		goto d
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bJ
	if bJ != 0 {
		C = d
		D = ad
		E = A
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	C = d
	D = ad
	E = A
	goto d
ao:
	bQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bQ {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bQ + 1
aP:
	aH = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bR {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bR + 1
aQ:
	dM = m.Env.PyException_GetTraceback(m, x)
	a = m.M
	B = x
	n = aH
	o = dM
	goto ap
T:
	if 1073741823 < aP {
		goto U
	}
	cx = aP + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cx
	if cx != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	dZ = m.G5
	if R == dZ {
		d = c
		f = l
		goto b
	}
	goto C
au:
	cw = m.Env.PyErr_Occurred(m)
	a = m.M
	if cw == 0 {
		goto aR
	}
	dV = m.G16
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = m.Env.PyErr_GivenExceptionMatches(m, cw, dW)
	a = m.M
	if dX == 0 {
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aR:
	ak = Fn11023(m, aM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ak
	if ak == 0 {
		goto H
	}
	dY = *(*int32)(unsafe.Add(a, uint32(ak)))
	aP = dY
	R = ak
	goto T
av:
	cv = cd + 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cv
	aP = cv
	R = Q
	goto T
g:
	cf = m.G1
	Fn11017(m, cf+62760, 716, cf+2551)
	a = m.M
	Fn11018(m, aE, b+24, b+20, b+28)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cg = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < cg {
		goto V
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ch
	if ch != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	aO = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ci = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ci {
		goto W
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = cj
	if cj != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
W:
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ck
	ai = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ai == ck {
		goto s
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cl {
		goto s
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cm
	if cm != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
s:
	cn = *(*int32)(unsafe.Add(a, uint32(aE)+92))
	aj = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = B
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = co
	if aj == co {
		goto t
	}
	cp = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cp {
		goto t
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cq
	if cq != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
t:
	if n == 0 {
		goto u
	}
	cr = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cr {
		goto u
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cs
	if cs != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
u:
	if o == 0 {
		d = c
		f = l
		goto b
	}
	ct = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ct {
		d = c
		f = l
		goto b
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cu
	if cu != 0 {
		d = c
		f = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	d = c
	f = l
	goto b
at:
	if 1073741823 < ah {
		goto g
	}
	ce = ah + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ce
	if ce != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto g
U:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	d0 = m.G5
	if R == d0 {
		d = c
		f = l
		goto b
	}
	goto C
aw:
	cA = m.Env.PyErr_Occurred(m)
	a = m.M
	if cA == 0 {
		goto aS
	}
	d3 = m.G16
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = m.Env.PyErr_GivenExceptionMatches(m, cA, d4)
	a = m.M
	if d5 == 0 {
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aS:
	aR = Fn11023(m, aQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aR
	if aR == 0 {
		goto H
	}
	t = aR
	goto ay
az:
	d8 = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[148])))
	cC = Fn11129(m, t, d9)
	a = m.M
	if cC < 0 {
		aU = t
		goto p
	}
	cD = cC
	goto aA
aB:
	cJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cJ == 0 {
		goto X
	}
	ec = m.G16
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = m.Env.PyErr_GivenExceptionMatches(m, cJ, ed)
	a = m.M
	if ee != 0 {
		goto aT
	}
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cK
	h = c
	i = cK
	j = 720
	k = e
	goto a
X:
	aT = Fn11023(m, aS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aT
	if aT != 0 {
		U = aT
		goto E
	}
	cN = 720
	goto G
aT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto X
aC:
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cM
	if cM != 0 {
		F = c
		G = U
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	F = c
	G = U
	goto q
}
func Fn11976(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cT, b, ag, cU, ah, ai, aL, aj, aM, ak, aN, al, aO, cV, cW, aP int32
	var cX, aQ, cY, aR, am, aS, cZ, aT, c0, aU, an, aV, c1, aW, c2, aX int32
	var ao, c3, J, c4, c5, c6, K, aY, aZ, u, L, a0, a1, N, a2, a3 int32
	var a4, O, a5, ap, aq, ar, as, a6, c7, a7, c8, a8, at, c9, a9, da int32
	var ba, au, db, bb, dc, bc, d, t, P, e, bd, be, dd, bf, av, de int32
	var df, bg, bh, bi, dg, v, dh, bj, bk, bl, di, dj, dk, Q, bm, bn int32
	var R, bo, bp, S, bq, br, bs, dl, bt, dm, bu, dn, c, do, bv, dp int32
	var T, dq, h, bw, bx, dr, ds, dt, du, dv, by, i, dw, bz, dx, bA int32
	var dy, dz, q, U, bB, dA, dB, aw, ax, bC, bD, bE, bF, B, w, bG int32
	var bH, bI, V, bJ, bK, bL, bM, dC, dD, bN, dE, bO, bP, bQ, dF, dG int32
	var dH, bR, j, dI, bS, dJ, bT, dK, dL, r, W, bU, dM, dN, ay, az int32
	var bV, bW, bX, bY, C, x, bZ, b0, X, b1, b2, b3, b4, b5, b6, b7 int32
	var g, b8, dO, dP, b9, ca, cb, Y, dQ, cc, cd, ce, aA, dR, cf, cg int32
	var ch, ci, aB, f, Z, s, k, dS, dT, cj, dU, aC, ck, aD, cl, aE int32
	var cm, aF, cn, co, dV, dW, dX, cp, cq, cr, cs, ct, aa, y, cu, cv int32
	var cw, dY, dZ, ab, cx, cy, cz, cA, D, E, F, cB, cC, aG, aH, aI int32
	var aJ, aK, l, n, o, p, cD, z, A, G, H, cE, cF, cG, cH, cI int32
	var cJ, ac, cK, cL, ad, cM, cN, ae, cO, cP, af, cQ, cR, I int32
	var cS, d0, d1 int64
	_, _, _ = c6, dh, dk
	cT = m.G0
	b = cT - 112
	m.G0 = b
	cS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cS
	ag = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cU
	d0 = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d1
	if l3 == 0 {
		goto y
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ah < 0 {
		goto h
	}
	if ah == 0 {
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
		goto Y
	default:
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 43524
	dh = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aa
	}
	bj = v + 5130
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bj
	if l2 < 1 {
		goto ac
	}
	bk = 4
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bk
	if l2 < 1 {
		goto ae
	}
	bl = v + 21920
af:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bl
	di = m.G12
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = m.Env.PyErr_Format(m, dj, v+104287, b)
	a = m.M
c:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if Q == 0 {
		goto i
	}
	bm = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bm {
		goto i
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bn
	if bn != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
i:
	R = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if R == 0 {
		goto j
	}
	bo = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bo {
		goto j
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bp
	if bp != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
j:
	S = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if S == 0 {
		goto k
	}
	bq = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bq {
		goto k
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = br
	if br != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
k:
	bs = m.G1
	Fn11626(m, bs+43508, 1885, bs+2932)
	a = m.M
	I = 0
d:
	m.G0 = b + 112
	return I
l:
	if A == 0 {
		goto m
	}
	cE = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cE {
		goto m
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cF
	if cF != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
m:
	cG = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cG {
		goto D
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cH
	if cH != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
D:
	cI = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cI {
		goto E
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cJ
	if cJ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
E:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ac == 0 {
		goto n
	}
	cK = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cK {
		goto n
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cL
	if cL != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
n:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ad == 0 {
		goto o
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cM {
		goto o
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cN
	if cN != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
o:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+104))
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
	af = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if af == 0 {
		I = z
		goto d
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cQ {
		I = z
		goto d
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cR
	if cR != 0 {
		I = z
		goto d
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	I = z
	goto d
a:
	cD = m.G1
	Fn11626(m, cD+43508, l, cD+2932)
	a = m.M
	z = 0
	A = n
	G = o
	H = p
	goto l
F:
	do = m.G5
	bv = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[152])))
	T = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[153])))
	dq = *(*int32)(unsafe.Add(a, uint32(T)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, dp, T, dq)
	a = m.M
	if d != do {
		goto ag
	}
	if h == 0 {
		goto ah
	}
	bw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bw {
		i = h
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bw + 1
	i = h
G:
	dw = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[154])))
	dx = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(dx)+72))
	if bA == 0 {
		goto ai
	}
	dy = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, i, bz)
	a = m.M
	q = dy
aj:
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if q == 0 {
		goto ak
	}
	if 1073741823 < U {
		goto H
	}
	bB = U + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bB
	if bB != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
H:
	dA = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dB = m.G21
	if dA == dB {
		goto al
	}
	B = q
	w = 0
	bG = b + 68
	bH = -2147483648
am:
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	V = Fn11635(m, B, bG, bH)
	a = m.M
	if w == bI {
		goto q
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bJ {
		goto q
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bK
	if bK != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
q:
	bL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bL {
		goto I
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bM
	if bM != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
I:
	dC = m.G5
	if V != 0 {
		goto an
	}
	l = 1896
	n = 0
	o = c
	p = dC
	goto a
ao:
	dl = m.G5
	bt = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < bt {
		goto J
	}
	dm = m.G5
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = bu
	if bu != 0 {
		goto J
	}
	dn = m.G5
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
J:
	c = bg
	goto F
e:
	e = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bd {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bd + 1
ap:
	be = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < be {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = be + 1
aq:
	dd = m.G5
	if t != dd {
		c = t
		goto F
	}
	bf = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bf {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bf + 1
ar:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = av
	de = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	bg = m.Env.PyObject_VectorcallMethod(m, df, b+64, int32(-2147483647), av)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bh {
		goto K
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bi
	if bi != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
K:
	dg = m.G5
	if bg != 0 {
		goto ao
	}
	l = 1893
	n = av
	o = dg
	p = d
	goto a
y:
	u = 0
	switch l2 + -1 {
	case 0:
		ap = u
		aq = u
		ar = u
		goto L
	case 1:
		a3 = u
		a4 = u
		goto M
	case 2:
		a1 = u
		goto N
	case 3:
		goto as
	default:
		goto Z
	}
h:
	K = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if K == 0 {
		goto c
	}
	aY = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aY {
		goto c
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = aZ
	if aZ != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto c
z:
	cV = m.G1
	cW = Fn11780(m, l3, l1+l2<<2, b+64, b+96, l2, ah, cV+43524)
	a = m.M
	if cW < 0 {
		goto h
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aP != 0 {
		am = aP
		goto at
	}
	cX = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < aQ {
		goto au
	}
	cY = m.G5
	*(*int32)(unsafe.Add(a, uint32(cY))) = aQ + 1
au:
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aR
	am = aR
at:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aS != 0 {
		an = aS
		goto av
	}
	cZ = m.G5
	aT = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < aT {
		goto aw
	}
	c0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c0))) = aT + 1
aw:
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aU
	an = aU
av:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aV != 0 {
		ao = aV
		goto ax
	}
	c1 = m.G5
	aW = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < aW {
		goto ay
	}
	c2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c2))) = aW + 1
ay:
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aX
	ao = aX
ax:
	if l2 != 0 {
		d = am
		t = an
		P = ao
		goto e
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if c3 != 0 {
		d = am
		t = an
		P = ao
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 43524
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 104833
	c4 = m.G12
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = m.Env.PyErr_Format(m, c5, J+104287, b+32)
	a = m.M
	goto h
A:
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	aO = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aO {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aO + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = al
	goto z
B:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aN {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aN + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ak
	goto A
C:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aM {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aM + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aj
	goto B
Y:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aL {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aL + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ai
	goto C
L:
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	a6 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < a6 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = a6 + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = as
	if ap != 0 {
		at = ap
		goto aE
	}
	c7 = m.G5
	a7 = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < a7 {
		goto aF
	}
	c8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c8))) = a7 + 1
aF:
	a8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a8
	at = a8
aE:
	if aq != 0 {
		au = aq
		goto aG
	}
	c9 = m.G5
	a9 = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < a9 {
		goto aH
	}
	da = m.G5
	*(*int32)(unsafe.Add(a, uint32(da))) = a9 + 1
aH:
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ba
	au = ba
aG:
	if ar != 0 {
		d = at
		t = au
		P = ar
		goto e
	}
	db = m.G5
	bb = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < bb {
		goto aI
	}
	dc = m.G5
	*(*int32)(unsafe.Add(a, uint32(dc))) = bb + 1
aI:
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bc
	d = at
	t = au
	P = bc
	goto e
M:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < a5 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = a5 + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = O
	ap = O
	aq = a3
	ar = a4
	goto L
N:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a2 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = a2 + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = N
	a3 = N
	a4 = a1
	goto M
as:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a0 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = a0 + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = L
	a1 = L
	goto N
aa:
	bj = v + 5883
	goto ab
ac:
	bk = 1
	goto ad
ae:
	bl = v + 104833
	goto af
r:
	l = 1896
	n = 0
	o = c
	p = aK
	goto a
f:
	l = 1898
	n = 0
	o = c
	p = d
	goto a
s:
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	l = aG
	n = aH
	o = c
	p = aJ
	goto a
t:
	cB = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cB {
		l = D
		n = E
		o = c
		p = g
		goto a
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cC
	if cC != 0 {
		l = D
		n = E
		o = c
		p = g
		goto a
	}
	aG = D
	aH = E
	aI = F
	aJ = g
	goto s
u:
	s = aB
	k = 0
v:
	if Z != 0 {
		goto aM
	}
	dS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dT = m.G32
	cj = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if dS != dT {
		goto aN
	}
	if cj <= s {
		goto g
	}
	dU = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(dU+s<<2)))
	ck = *(*int32)(unsafe.Add(a, uint32(aC)))
	if ck < 1073741824 {
		aE = aC
		cm = ck
		goto O
	}
	aF = aC
P:
	aa = s + 1
	y = aF
aO:
	if k == 0 {
		goto w
	}
	cu = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cu {
		goto w
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cv
	if cv != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
w:
	cw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cw {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cw + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	dY = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	ab = m.Env.PyObject_VectorcallMethod(m, dZ, b+64, int32(-2147483644), int32(0))
	a = m.M
	cx = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cx {
		goto Q
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cy
	if cy != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Q:
	if ab != 0 {
		goto aQ
	}
	D = 1901
	E = y
	F = f
	goto t
ak:
	dR = m.G5
	if 1073741823 < U {
		aK = dR
		goto r
	}
	cf = U + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cf
	cg = 1896
	ch = 0
	ci = m.G5
	if cf != 0 {
		l = cg
		n = ch
		o = c
		p = ci
		goto a
	}
	aG = cg
	aH = ch
	aI = i
	aJ = ci
	goto s
aR:
	if 1073741823 < W {
		goto f
	}
	cd = W + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cd
	ce = 1898
	aA = 0
	if cd == aA {
		aG = ce
		aH = aA
		aI = j
		aJ = d
		goto s
	}
	l = ce
	n = aA
	o = c
	p = d
	goto a
b:
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dO = m.G32
	if b8 == dO {
		goto aS
	}
	dP = m.G31
	if b8 != dP {
		goto aT
	}
aS:
	b9 = 0
	ca = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ca {
		aB = b9
		f = c
		Z = b9
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ca + 1
	cb = 0
	aB = cb
	f = c
	Z = cb
	goto u
R:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = b7
	goto b
ag:
	if h == 0 {
		goto aU
	}
	bP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bP {
		j = h
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bP + 1
	j = h
S:
	dI = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[157])))
	dJ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(dJ)+72))
	if bT == 0 {
		goto aV
	}
	dK = m.T0[bT].(func(*base.Module, int32, int32) int32)(m, j, bS)
	a = m.M
	r = dK
aW:
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	if r == 0 {
		goto aR
	}
	if 1073741823 < W {
		goto T
	}
	bU = W + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bU
	if bU != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
T:
	dM = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dN = m.G21
	if dM == dN {
		goto aX
	}
	C = r
	x = 0
	bZ = b + 68
	b0 = -2147483647
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	X = Fn11635(m, C, bZ, b0)
	a = m.M
	if x == 0 {
		goto x
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b1 {
		goto x
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b2
	if b2 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
x:
	b3 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b3 {
		goto U
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = b4
	if b4 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
U:
	if X == 0 {
		goto f
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b5 {
		g = X
		goto b
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b6
	if b6 != 0 {
		g = X
		goto b
	}
	b7 = X
	goto R
ah:
	bx = m.Env.PyErr_Occurred(m)
	a = m.M
	if bx == 0 {
		goto aZ
	}
	dr = m.G16
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = m.G5
	du = m.Env.PyErr_GivenExceptionMatches(m, bx, ds)
	a = m.M
	if du == 0 {
		aK = dt
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aZ:
	dv = m.G5
	by = Fn11645(m, T)
	a = m.M
	if by == 0 {
		aK = dv
		goto r
	}
	i = by
	goto G
ai:
	dz = m.Env.PyObject_GetAttr(m, i, bz)
	a = m.M
	q = dz
	goto aj
al:
	aw = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bC {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bC + 1
a0:
	bD = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bD {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bD + 1
a1:
	bE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bE {
		goto V
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bF
	if bF != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
V:
	B = aw
	w = ax
	bG = b + 64
	bH = 1
	goto am
an:
	dD = m.G5
	bN = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < bN {
		g = V
		goto b
	}
	dE = m.G5
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = bO
	if bO == 0 {
		b7 = V
		goto R
	}
	g = V
	goto b
aU:
	bQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bQ == 0 {
		goto a2
	}
	dF = m.G16
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = m.Env.PyErr_GivenExceptionMatches(m, bQ, dG)
	a = m.M
	if dH == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a2:
	bR = Fn11645(m, T)
	a = m.M
	if bR == 0 {
		goto f
	}
	j = bR
	goto S
aV:
	dL = m.Env.PyObject_GetAttr(m, j, bS)
	a = m.M
	r = dL
	goto aW
aX:
	ay = *(*int32)(unsafe.Add(a, uint32(r)+8))
	az = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bV {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bV + 1
a3:
	bW = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bW {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bW + 1
a4:
	bX = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bX {
		goto W
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bY
	if bY != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
W:
	C = ay
	x = az
	bZ = b + 64
	b0 = 2
	goto aY
aT:
	Y = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if Y == 0 {
		l = 1900
		n = 0
		o = c
		p = g
		goto a
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(dQ)+112))
	if cc != 0 {
		aB = -1
		f = Y
		Z = cc
		goto u
	}
	D = 1900
	E = 0
	F = Y
	goto t
g:
	cp = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cp {
		goto X
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cq
	if cq != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
X:
	cr = m.G5
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < cs {
		z = cr
		A = k
		G = c
		H = g
		goto l
	}
	ct = m.G5
	*(*int32)(unsafe.Add(a, uint32(ct))) = cs + 1
	z = ct
	A = k
	G = c
	H = g
	goto l
aM:
	cn = m.T0[Z].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if cn != 0 {
		aa = s
		y = cn
		goto aO
	}
	co = m.Env.PyErr_Occurred(m)
	a = m.M
	if co == 0 {
		goto g
	}
	dV = m.G23
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = Fn11666(m, co, dW)
	a = m.M
	if dX != 0 {
		goto a5
	}
	D = 1900
	E = k
	F = f
	goto t
O:
	*(*int32)(unsafe.Add(a, uint32(aE))) = cm + 1
	aF = aE
	goto P
aN:
	if cj <= s {
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f+16+s<<2)))
	cl = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cl {
		aF = aD
		goto P
	}
	aE = aD
	cm = cl
	goto O
a5:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
aQ:
	cz = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cz {
		s = aa
		k = y
		goto v
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cA
	if cA != 0 {
		s = aa
		k = y
		goto v
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	s = aa
	k = y
	goto v
}
func Fn12704(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var da, b, ba, db, av, bb, aS, bc, aT, bd, dc, dd, aU, be, aV, bf int32
	var aw, de, df, dg, dh, di, bg, aW, aX, bh, dj, bi, bj, aY, A, B int32
	var dk, dl, dm, dn, bk, do, dp, e, dq, dr, ds, bl, bm, dt, aZ, bn int32
	var du, dv, bo, bp, dw, a0, dx, S, bq, br, dy, dz, dA, bs, i, dB int32
	var bt, dC, bu, dD, dE, C, bv, bw, dF, dG, f, bx, by, bz, bA, bB int32
	var dH, a1, dI, T, bC, bD, dJ, dK, dL, bE, j, dM, bF, dN, bG, dO int32
	var dP, k, bH, bI, dQ, bJ, dR, bK, dS, dT, D, a2, bL, bM, bN, bO int32
	var ax, a3, dU, dV, dW, bP, bQ, dX, dY, g, bR, bS, ay, dZ, d0, bT int32
	var bU, bV, az, d1, a4, aA, bW, c, bX, bY, bZ, b0, U, d2, d3, d int32
	var b1, d4, a5, d5, V, b2, b3, d6, d7, d8, b4, l, d9, ea, a6, a7 int32
	var b5, b6, b7, b8, E, W, b9, ca, n, cb, cc, cd, ce, cf, eb, ec int32
	var s, cg, ed, a8, ee, X, ch, ci, ef, eg, eh, cj, t, ei, u, ck int32
	var ej, ek, aB, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, Y, Z, cv int32
	var aa, ab, ac, ad, ae, af, cw, cx, cy, cz, o, p, q, r, cA, cB int32
	var ag, ah, ai, aj, cC, cD, cE, F, cF, cG, cH, cI, cJ, cK, cL, G int32
	var H, I, J, K, L, aC, aD, aE, aF, aG, aH, cM, cN, ak, al, am int32
	var an, ao, aI, aJ, aK, v, aL, cO, cP, ap, aq, ar, as, aM, cQ, a9 int32
	var N, O, P, Q, R, cR, cS, w, x, y, z, cT, cU, cV, cW, cX int32
	var cY, cZ, c0, h, aN, c1, c2, aO, c3, c4, at, aP, el, em, en, aQ int32
	var c5, c6, aR, c7, c8, c9, au int32
	var eo int64
	_, _ = dg, en
	da = m.G0
	b = da - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ba = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = db
	eo = *(*int64)(unsafe.Add(a, uint32(ba)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eo
	if l3 == 0 {
		goto u
	}
	av = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if av < 0 {
		goto d
	}
	if av == 0 {
		goto u
	}
	bb = l1 + l2<<2
	switch l2 {
	case 0:
		goto Z
	case 1:
		goto v
	case 2:
		goto aa
	default:
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	aw = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aw + 45850
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aw + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aw + 21920
	de = m.G12
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = m.Env.PyErr_Format(m, df, aw+104287, b)
	a = m.M
e:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aR == 0 {
		goto j
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < c7 {
		goto j
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = c8
	if c8 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
j:
	c9 = m.G1
	Fn12602(m, c9+45833, 43, c9+2276)
	a = m.M
	au = 0
f:
	m.G0 = b + 80
	return au
d:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aQ == 0 {
		goto e
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < c5 {
		goto e
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = c6
	if c6 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aP = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aP + 45850
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aP + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aP + 21920
	el = m.G12
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = m.Env.PyErr_Format(m, em, aP+104287, b+32)
	a = m.M
	goto d
ac:
	at = A + 2
	goto c
ad:
	at = A + 3
	goto c
g:
	do = m.G9
	dp = *(*int32)(unsafe.Add(a, uint32(b)+60))
	e = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if do == e {
		goto w
	}
	dq = m.G10
	if e == dq {
		goto w
	}
	dr = m.G5
	if e != dr {
		goto ae
	}
w:
	ds = m.G9
	bm = base.B2i32(e == ds)
af:
	if bm != 0 {
		goto ag
	}
	dt = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[160])))
	bn = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bn {
		h = aZ
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bn + 1
	du = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[160])))
	h = dv
b:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aN == 0 {
		goto k
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < c1 {
		goto k
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = c2
	if c2 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
k:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aO == 0 {
		au = h
		goto f
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < c3 {
		au = h
		goto f
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = c4
	if c4 != 0 {
		au = h
		goto f
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	au = h
	goto f
x:
	bg = (2 - l2) & 3
	if bg == 0 {
		aY = l2
		goto ah
	}
	aW = l2
	aX = b + 56 + l2<<2
	bh = bg
ai:
	dj = *(*int32)(unsafe.Add(a, uint32(aX)))
	if dj == 0 {
		at = aW
		goto c
	}
	bi = aW + 1
	bj = bh + -1
	if bj != 0 {
		aW = bi
		aX = aX + 4
		bh = bj
		goto ai
	}
	aY = bi
ah:
	if uint32(l2+1) < 3 {
		goto g
	}
	A = aY
	B = b + 56 + aY<<2
aj:
	dk = *(*int32)(unsafe.Add(a, uint32(B)))
	if dk == 0 {
		at = A
		goto c
	}
	dl = *(*int32)(unsafe.Add(a, uint32(B+4)))
	if dl != 0 {
		goto ak
	}
	at = A + 1
	goto c
Z:
	dh = m.G1
	di = Fn12693(m, l3, bb, b+64, b+56, l2, av, dh+45850)
	a = m.M
	if di < 0 {
		goto d
	}
	goto x
u:
	if l2 != 2 {
		goto ab
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	be = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < be {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = be + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bf {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bf + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aV
	goto g
v:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)))
	bd = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bd {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bd + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aT
	dc = m.G1
	dd = Fn12693(m, l3, bb, b+64, b+56, l2, av, dc+45850)
	a = m.M
	if dd < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto x
aa:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bc {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bc + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aS
	goto v
ak:
	dm = *(*int32)(unsafe.Add(a, uint32(B+8)))
	if dm == 0 {
		goto ac
	}
	dn = *(*int32)(unsafe.Add(a, uint32(B+12)))
	if dn == 0 {
		goto ad
	}
	bk = A + 4
	if bk != 2 {
		A = bk
		B = B + 16
		goto aj
	}
	goto g
y:
	c0 = m.G1
	Fn12602(m, c0+45833, cZ, c0+2276)
	a = m.M
	h = 0
	goto b
ae:
	bl = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= bl {
		bm = bl
		goto af
	}
	cZ = 44
	goto y
ag:
	bo = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bo {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bo + 1
ap:
	bp = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[161])))
	a0 = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[162])))
	dx = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, dw, a0, dx)
	a = m.M
	if S == 0 {
		goto aq
	}
	bq = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bq {
		i = S
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bq + 1
	i = S
z:
	dB = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[163])))
	dC = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(dC)+72))
	if bu == 0 {
		goto ar
	}
	dD = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, i, bt)
	a = m.M
	C = dD
as:
	if C != 0 {
		goto at
	}
	ag = i
	ah = 0
	ai = e
	aj = 47
A:
	cC = *(*int32)(unsafe.Add(a, uint32(ai)))
	if cC <= 1073741823 {
		goto au
	}
	cD = 0
	G = ag
	H = ah
	I = cD
	J = cD
	K = 0
	L = aj
h:
	if G == 0 {
		ak = H
		al = I
		am = J
		an = K
		ao = L
		goto l
	}
	aC = G
	aD = H
	aE = I
	aF = J
	aG = K
	aH = L
av:
	cM = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cM {
		ak = aD
		al = aE
		am = aF
		an = aG
		ao = aH
		goto l
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = cN
	if cN != 0 {
		ak = aD
		al = aE
		am = aF
		an = aG
		ao = aH
		goto l
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	ak = aD
	al = aE
	am = aF
	an = aG
	ao = aH
l:
	if an != 0 {
		aI = ak
		aJ = al
		aK = am
		v = an
		aL = ao
		goto B
	}
	ap = ak
	aq = al
	ar = am
	as = 0
	aM = ao
m:
	cQ = m.G1
	Fn12602(m, cQ+45833, aM, cQ+2276)
	a = m.M
	a9 = 0
	if ap == a9 {
		w = a9
		x = aq
		y = ar
		z = as
		goto n
	}
	N = ap
	O = a9
	P = aq
	Q = ar
	R = as
o:
	cR = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cR {
		w = O
		x = P
		y = Q
		z = R
		goto n
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cS
	if cS != 0 {
		w = O
		x = P
		y = Q
		z = R
		goto n
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	w = O
	x = P
	y = Q
	z = R
n:
	if x == 0 {
		goto p
	}
	cT = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cT {
		goto p
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cU
	if cU != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
p:
	if z == 0 {
		goto q
	}
	cV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cV {
		goto q
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cW
	if cW != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
q:
	if y == 0 {
		h = w
		goto b
	}
	cX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cX {
		h = w
		goto b
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cY
	if cY != 0 {
		h = w
		goto b
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	h = w
	goto b
B:
	cO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cO {
		ap = aI
		aq = aJ
		ar = aK
		as = v
		aM = aL
		goto m
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cP
	if cP != 0 {
		ap = aI
		aq = aJ
		ar = aK
		as = v
		aM = aL
		goto m
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	ap = aI
	aq = aJ
	ar = aK
	as = v
	aM = aL
	goto m
C:
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
	G = cF
	H = cG
	I = cI
	J = cJ
	K = cK
	L = cL
	goto h
D:
	cB = 0
	ag = cB
	ah = cB
	ai = e
	aj = 47
	goto A
aq:
	br = m.Env.PyErr_Occurred(m)
	a = m.M
	if br == 0 {
		goto aw
	}
	dy = m.G16
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = m.Env.PyErr_GivenExceptionMatches(m, br, dz)
	a = m.M
	if dA == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aw:
	bs = Fn12609(m, a0)
	a = m.M
	if bs == 0 {
		goto D
	}
	i = bs
	goto z
ar:
	dE = m.Env.PyObject_GetAttr(m, i, bt)
	a = m.M
	C = dE
	goto as
at:
	bv = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bv {
		goto E
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bw
	if bw != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	dF = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	f = m.Env.PyObject_VectorcallMethod(m, dG, b+64, int32(-2147483646), int32(0))
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bx {
		goto F
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = by
	if by != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
F:
	bz = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bz {
		goto G
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bA
	if bA != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
G:
	if f == 0 {
		cZ = 47
		goto y
	}
	bB = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[161])))
	a1 = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[162])))
	dI = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, dH, a1, dI)
	a = m.M
	if T == 0 {
		goto ax
	}
	bC = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bC {
		j = T
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bC + 1
	j = T
H:
	dM = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[165])))
	dN = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(dN)+72))
	if bG == 0 {
		goto ay
	}
	dO = m.T0[bG].(func(*base.Module, int32, int32) int32)(m, j, bF)
	a = m.M
	k = dO
az:
	if k != 0 {
		goto aA
	}
	ag = 0
	ah = f
	ai = j
	aj = 48
	goto A
a:
	cA = m.G1
	Fn12602(m, cA+45833, o, cA+2276)
	a = m.M
	N = f
	O = 0
	P = p
	Q = q
	R = r
	goto o
I:
	cz = 0
	o = 48
	p = cz
	q = cy
	r = cz
	goto a
J:
	cy = 0
	goto I
ax:
	bD = m.Env.PyErr_Occurred(m)
	a = m.M
	if bD == 0 {
		goto aB
	}
	dJ = m.G16
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = m.Env.PyErr_GivenExceptionMatches(m, bD, dK)
	a = m.M
	if dL == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aB:
	bE = Fn12609(m, a1)
	a = m.M
	if bE == 0 {
		goto J
	}
	j = bE
	goto H
ay:
	dP = m.Env.PyObject_GetAttr(m, j, bF)
	a = m.M
	k = dP
	goto az
aA:
	bH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bH {
		goto K
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bI
	if bI != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
K:
	dQ = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[166])))
	dR = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(dR)+72))
	if bK == 0 {
		goto aC
	}
	dS = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, k, bJ)
	a = m.M
	D = dS
aD:
	if D != 0 {
		goto aE
	}
	a2 = 0
	aC = k
	aD = f
	aE = a2
	aF = a2
	aG = a2
	aH = 48
	goto av
aC:
	dT = m.Env.PyObject_GetAttr(m, k, bJ)
	a = m.M
	D = dT
	goto aD
aE:
	bL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bL {
		goto L
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bM
	if bM != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bN = b + 68
	bO = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[167])))
	a3 = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[168])))
	if a3 != dU {
		goto aF
	}
	bP = 24
aG:
	bQ = *(*int32)(unsafe.Add(a, uint32(ax+bP)))
	if bQ == 0 {
		goto M
	}
	dX = m.T0[bQ].(func(*base.Module, int32, int32, int32, int32) int32)(m, ax, bN, -2147483646, 0)
	a = m.M
	g = dX
aH:
	bR = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bR {
		goto N
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bS
	if bS != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
N:
	ay = 0
	if g == ay {
		cy = ay
		goto I
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d0 = m.G31
	if dZ != d0 {
		goto aI
	}
	bT = *(*int32)(unsafe.Add(a, uint32(g)))
	if bT <= 1073741823 {
		goto aJ
	}
	c = g
r:
	bX = 51
	bY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bY != -1 {
		goto aK
	}
	o = bX
	p = c
	q = ay
	r = 0
	goto a
M:
	dY = m.Env.PyObject_VectorcallDict(m, ax, bN, int32(-2147483646), int32(0))
	a = m.M
	g = dY
	goto aH
aF:
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+85)))
	if dV&8 == 0 {
		goto M
	}
	dW = *(*int32)(unsafe.Add(a, uint32(a3)+28))
	bP = dW
	goto aG
s:
	cw = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cw {
		G = aa
		H = f
		I = ac
		J = ad
		K = ae
		L = af
		goto h
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cx
	if cx == 0 {
		cF = aa
		cG = f
		cH = ab
		cI = ac
		cJ = ad
		cK = ae
		cL = af
		goto C
	}
	G = aa
	H = f
	I = ac
	J = ad
	K = ae
	L = af
	goto h
O:
	if 1073741823 < a4 {
		c = aA
		goto r
	}
	bW = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bW
	if bW != 0 {
		c = aA
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	c = aA
	goto r
aI:
	bV = m.Env.PySequence_Tuple(m, g)
	a = m.M
	if bV != 0 {
		goto aL
	}
	az = 0
	aa = az
	ab = g
	ac = az
	ad = az
	ae = az
	af = 48
	goto s
aJ:
	bU = bT + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = bU
	a4 = bU
	aA = g
	goto O
aL:
	d1 = *(*int32)(unsafe.Add(a, uint32(g)))
	a4 = d1
	aA = bV
	goto O
aK:
	bZ = m.Env.PyObject_Size(m, f)
	a = m.M
	if bZ == -1 {
		o = bX
		p = c
		q = ay
		r = 0
		goto a
	}
	b0 = 0
	if bY == bZ {
		Y = b0
		Z = b0
		goto i
	}
	U = 0
	d2 = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[169])))
	d = Fn12593(m, d3, U, U)
	a = m.M
	if d != 0 {
		goto aM
	}
	o = 52
	p = c
	q = U
	r = 0
	goto a
P:
	aa = 0
	ab = s
	ac = c
	ad = n
	ae = d
	af = 59
	goto s
aN:
	aa = t
	ab = s
	ac = c
	ad = n
	ae = d
	af = 56
	goto s
i:
	cv = *(*int32)(unsafe.Add(a, uint32(c)))
	if cv <= 1073741823 {
		goto aO
	}
	N = f
	O = c
	P = c
	Q = Y
	R = Z
	goto o
aM:
	b1 = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[161])))
	a5 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[170])))
	d5 = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, d4, a5, d5)
	a = m.M
	if V == 0 {
		goto aP
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b2 {
		l = V
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = b2 + 1
	l = V
Q:
	d9 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ea = m.G21
	if d9 == ea {
		goto aQ
	}
	E = 0
	W = l
	b9 = b + 68
	ca = -2147483647
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	n = Fn12610(m, W, b9, ca)
	a = m.M
	if E == 0 {
		goto t
	}
	cb = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cb {
		goto t
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cc
	if cc != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
t:
	cd = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cd {
		goto R
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ce
	if ce != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
R:
	if n != 0 {
		goto aS
	}
	o = 54
	p = c
	q = 0
	r = d
	goto a
aP:
	b3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b3 == 0 {
		goto S
	}
	d6 = m.G16
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = m.Env.PyErr_GivenExceptionMatches(m, b3, d7)
	a = m.M
	if d8 != 0 {
		goto aT
	}
	o = 54
	p = c
	q = U
	r = d
	goto a
S:
	b4 = Fn12609(m, a5)
	a = m.M
	if b4 != 0 {
		l = b4
		goto Q
	}
	o = 54
	p = c
	q = U
	r = d
	goto a
aT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto S
aQ:
	a6 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < b5 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = b5 + 1
aU:
	b6 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < b6 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = b6 + 1
aV:
	b7 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b7 {
		goto T
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b8
	if b8 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
T:
	E = a7
	W = a6
	b9 = b + 64
	ca = 2
	goto aR
aS:
	cf = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cf {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cf + 1
aW:
	eb = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[171])))
	s = m.Env.PyNumber_Add(m, ec, n)
	a = m.M
	if s == 0 {
		aI = f
		aJ = c
		aK = n
		v = d
		aL = 58
		goto B
	}
	cg = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[161])))
	a8 = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[172])))
	ee = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, ed, a8, ee)
	a = m.M
	if X == 0 {
		goto aX
	}
	ch = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ch {
		t = X
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ch + 1
	t = X
U:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dp
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	ei = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[173])))
	if u == 0 {
		goto aN
	}
	ck = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ck {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ck + 1
aY:
	ej = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[174])))
	aB = m.Env.PyObject_VectorcallMethod(m, ek, b+64, int32(-2147483645), u)
	a = m.M
	cl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cl {
		goto V
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cm
	if cm != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
V:
	cn = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cn {
		goto W
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = co
	if co != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
W:
	cp = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cp {
		goto X
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cq
	if cq != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
X:
	cr = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cr {
		goto Y
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cs
	if cs != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
Y:
	if aB != 0 {
		goto aZ
	}
	o = 56
	p = c
	q = n
	r = d
	goto a
aX:
	ci = m.Env.PyErr_Occurred(m)
	a = m.M
	if ci == 0 {
		goto a0
	}
	ef = m.G16
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = m.Env.PyErr_GivenExceptionMatches(m, ci, eg)
	a = m.M
	if eh == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a0:
	cj = Fn12609(m, a8)
	a = m.M
	if cj == 0 {
		goto P
	}
	t = cj
	goto U
aZ:
	ct = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ct {
		Y = n
		Z = d
		goto i
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = cu
	if cu != 0 {
		Y = n
		Z = d
		goto i
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	Y = n
	Z = d
	goto i
aO:
	*(*int32)(unsafe.Add(a, uint32(c))) = cv + 1
	N = f
	O = c
	P = c
	Q = Y
	R = Z
	goto o
au:
	cE = cC + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cE
	F = 0
	if cE != 0 {
		G = ag
		H = ah
		I = F
		J = F
		K = F
		L = aj
		goto h
	}
	cF = ag
	cG = ah
	cH = ai
	cI = F
	cJ = F
	cK = F
	cL = aj
	goto C
}
