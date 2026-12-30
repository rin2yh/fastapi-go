//go:build !arm64 && !amd64

package p75

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p74"
	"unsafe"
)

func Fn614(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cM = Fn574(m, l3, l1+l2<<2, b+32, b+80, aE, ac, cL+18721)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cM < aE {
		goto S
	}
	if r != 0 {
		ad = r
		goto T
	}
	cN = m.G12
	aF = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < aF {
		goto U
	}
	cO = m.G12
	*(*int32)(unsafe.Add(a, uint32(cO))) = aF + 1
U:
	aG = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aG
	ad = aG
T:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aH != 0 {
		ae = aH
		goto V
	}
	cP = m.G12
	aI = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < aI {
		goto W
	}
	cQ = m.G12
	*(*int32)(unsafe.Add(a, uint32(cQ))) = aI + 1
W:
	aJ = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aJ
	ae = aJ
V:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aK != 0 {
		af = aK
		goto X
	}
	cR = m.G12
	aL = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < aL {
		goto Y
	}
	cS = m.G12
	*(*int32)(unsafe.Add(a, uint32(cS))) = aL + 1
Y:
	aM = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aM
	af = aM
X:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aN != 0 {
		ag = aN
		goto Z
	}
	cT = m.G12
	aO = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < aO {
		goto aa
	}
	cU = m.G12
	*(*int32)(unsafe.Add(a, uint32(cU))) = aO + 1
aa:
	aP = m.G12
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
	Fn363(m, bq+18703, 462, bq+1587)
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
	Fn363(m, bp+18703, 449, bp+1587)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 18721
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J + 18628
	dg = m.G13
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = m.Env.PyErr_Format(m, dh, J+88888, b)
	a = m.M
	goto a
y:
	if l2 != 0 {
		goto z
	}
	c3 = m.G12
	k = *(*int32)(unsafe.Add(a, uint32(c3)))
	if k < 1073741824 {
		goto aj
	}
	c4 = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c4
ak:
	c5 = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c5
al:
	c6 = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c6
B:
	c8 = m.G12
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
	I = m.G12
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
	a4 = m.G12
	*(*int32)(unsafe.Add(a, uint32(a4))) = k + 3
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a4
	if k == 1073741821 {
		goto B
	}
	c7 = m.G12
	*(*int32)(unsafe.Add(a, uint32(c7))) = k + 4
	goto B
aq:
	a3 = m.G12
	*(*int32)(unsafe.Add(a, uint32(a3))) = k + 2
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a3
	if k < 1073741822 {
		goto ap
	}
	goto al
aj:
	a2 = m.G12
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
	Fn363(m, cq+18703, w, cq+1587)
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
	dE = m.G11
	if d == dE {
		goto F
	}
	dF = m.G12
	if d == dF {
		goto F
	}
	dG = m.G5
	if d != dG {
		goto av
	}
F:
	dH = m.G11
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
	dS = m.G28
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
	i = Fn352(m, A, bO, bP, bQ)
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
	dK = m.G15
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = m.Env.PyErr_GivenExceptionMatches(m, bD, dL)
	a = m.M
	if dM == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aF:
	bE = Fn366(m, as)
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
	e = Fn350(m, dX)
	a = m.M
	if e == 0 {
		goto M
	}
	dY = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[17])))
	av = Fn350(m, dZ)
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
	Fn363(m, cb+18703, 471, cb+1587)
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
	C = Fn352(m, d2, b+32|4, -2147483645, aw)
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
	d4 = m.G28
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
	b6 = Fn352(m, D, b4, b5, 0)
	a = m.M
	Fn315(m, az)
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
func Fn1118(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ai, cs, b, aD, aE, d, ct, aj, ak, aF, aG, aH, cu, aI, cv, h int32
	var aJ, aK, aL, aM, aN, aO, aP, aQ, P, aR, i, aS, aT, aU, cw, cx int32
	var c, aV, aW, Q, R, cy, cz, cA, aX, aY, al, aZ, a0, cB, am, S int32
	var G, an, ao, ap, e, a1, a2, a3, cC, a4, cD, cE, cF, a5, cG, cH int32
	var a6, cI, a7, a8, a9, t, ba, bb, cJ, cK, aq, ar, bc, bd, cL, T int32
	var U, H, as, at, k, be, bf, bg, V, W, X, l, n, cM, f, bh int32
	var bi, bj, j, bk, bl, I, bm, bn, bo, bp, bq, br, cN, cO, cP, cQ int32
	var o, cR, cS, bs, bt, bu, cT, cU, bv, bw, cV, au, cW, J, bx, by int32
	var cX, cY, cZ, bz, g, bA, bB, bC, bD, c0, c1, c2, c3, u, av, c4 int32
	var c5, Y, aw, bE, bF, bG, bH, bI, bJ, K, bK, bL, c6, Z, bM, bN int32
	var bO, bP, bQ, bR, L, bS, c7, ax, bT, bU, bV, c8, bW, bX, c9, da int32
	var ay, az, aA, aB, bY, bZ, b0, B, C, b1, b2, v, w, x, y, z int32
	var b3, b4, b5, b6, D, E, p, F, N, aa, b7, b8, ab, b9, ca, cb int32
	var cc, cd, db, ac, ad, ae, af, aC, ce, q, r, A, s, cf, cg, ch int32
	var ci, cj, ck, ag, cl, cm, cn, co, ah, dc, dd, de, cp, cq, cr, O int32
	var df int64
	_, _, _ = cA, cF, de
	ai = 0
	cs = m.G0
	b = cs - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ai
	aD = 1
	if aD < l2 {
		goto R
	}
	aE = aD
S:
	d = m.Env.PyTuple_FromArray(m, l1+4, aE+-1)
	a = m.M
	if d == 0 {
		O = ai
		goto c
	}
	ct = m.G1
	df = *(*int64)(unsafe.Add(a, uint32(ct)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = df
	if l3 == 0 {
		goto v
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aj < 0 {
		goto a
	}
	if aj == 0 {
		goto v
	}
	if l2 == 0 {
		goto T
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aF {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aF + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ak
T:
	aG = 1
	if l2 < aG {
		goto V
	}
	aH = aG
W:
	cu = m.G1
	aI = 0
	cv = Fn1094(m, l3, l1+l2<<2, b+72, 0, b+68, aH, aj, cu+43989, aI)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if cv < aI {
		goto X
	}
	if 0 < l2 {
		i = h
		goto h
	}
	aJ = (1 - l2) & 7
	if aJ == 0 {
		aO = l2
		goto Y
	}
	aK = l2
	aL = aJ
Z:
	if h == 0 {
		goto w
	}
	aM = aK + 1
	aN = aL + -1
	if aN != 0 {
		aK = aM
		aL = aN
		goto Z
	}
	aO = aM
Y:
	if uint32(l2+6) < 7 {
		i = h
		goto h
	}
	aP = aO + -1
aa:
	if h == 0 {
		goto w
	}
	aQ = aP + 8
	if aQ != 0 {
		aP = aQ
		goto aa
	}
	i = h
h:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aT {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aT + 1
ab:
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aU
	cw = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	c = m.Env.PyObject_VectorcallMethod(m, cx, b+72, int32(-2147483647), aU)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aV {
		goto x
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aW
	if aW != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	if c != 0 {
		goto ac
	}
	Q = 0
	D = Q
	E = Q
	p = Q
	F = Q
	N = 215
d:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aa == 0 {
		goto i
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b7 {
		goto i
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = b8
	if b8 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
i:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ab == 0 {
		goto j
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b9 {
		goto j
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ca
	if ca != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
j:
	if p == 0 {
		goto k
	}
	cb = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cb {
		goto k
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cc
	if cc != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	cd = m.G1
	Fn956(m, cd+43971, N, cd+1451)
	a = m.M
	if c != 0 {
		goto ad
	}
	q = D
	r = E
	A = 0
	s = F
e:
	if q == 0 {
		goto l
	}
	cf = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cf {
		goto l
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cg
	if cg != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	if s == 0 {
		goto m
	}
	ch = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ch {
		goto m
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ci
	if ci != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	if r == 0 {
		goto n
	}
	cj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cj {
		goto n
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ck
	if ck != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
n:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ag == 0 {
		goto o
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cl {
		goto o
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cm
	if cm != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
o:
	cn = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cn {
		O = A
		goto c
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = co
	if co != 0 {
		O = A
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	O = A
c:
	m.G0 = b + 96
	return O
R:
	aE = l2
	goto S
a:
	cp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cp {
		goto y
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cq
	if cq != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	cr = m.G1
	Fn956(m, cr+43971, 214, cr+1451)
	a = m.M
	O = ai
	goto c
w:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ah + 43989
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ah + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ah + 89434
	dc = m.G13
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = m.Env.PyErr_Format(m, dd, ah+88888, b+48)
	a = m.M
	goto a
z:
	if 1073741823 < aC {
		q = ac
		r = ad
		A = ae
		s = af
		goto e
	}
	ce = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ce
	if ce != 0 {
		q = ac
		r = ad
		A = ae
		s = af
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = ac
	r = ad
	A = ae
	s = af
	goto e
ac:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		a0 = al
		goto ae
	}
	aZ = al + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aZ
	a0 = aZ
ae:
	cB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= cB {
		goto af
	}
	am = 0
	ay = am
	az = am
	aA = a0
	aB = am
ag:
	if 1073741823 < aA {
		goto A
	}
	bY = aA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bY
	if bY != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if bZ <= 1073741823 {
		goto ah
	}
	q = ay
	r = az
	A = c
	s = aB
	goto e
X:
	if h == 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aX {
		goto a
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aY
	if aY != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
ai:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 43989
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R + 89434
	cy = m.G13
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = m.Env.PyErr_Format(m, cz, R+88888, b)
	a = m.M
	goto a
v:
	if l2 < 1 {
		goto ai
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aR {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aR + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	i = P
	goto h
V:
	aH = l2
	goto W
f:
	b3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b3 {
		goto B
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b4
	if b4 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	if y == 0 {
		D = e
		E = v
		p = w
		F = x
		N = z
		goto d
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b5 {
		D = e
		E = v
		p = w
		F = x
		N = z
		goto d
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b6
	if b6 != 0 {
		D = e
		E = v
		p = w
		F = x
		N = z
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	D = e
	E = v
	p = w
	F = x
	N = z
	goto d
C:
	v = an
	w = 0
	x = ao
	y = b1
	z = b2
	goto f
b:
	v = j
	w = B
	x = f
	y = k
	z = C
	goto f
D:
	B = I
	C = 219
	goto b
af:
	S = 0
	G = S
	an = S
	ao = S
	ap = S
ak:
	e = *(*int32)(unsafe.Add(a, uint32(d+16+ap<<2)))
	a1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a1 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = a1 + 1
al:
	if G == 0 {
		goto p
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a2 {
		goto p
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a3
	if a3 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	cC = m.G5
	if e != cC {
		goto am
	}
	a4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a4 + 13808
	cD = m.G4
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = m.Env.PyErr_Format(m, cE, a4+89139, b+32)
	a = m.M
an:
	b1 = 0
	b2 = 217
	goto C
ao:
	da = *(*int32)(unsafe.Add(a, uint32(d)))
	ay = e
	az = l
	aA = da
	aB = n
	goto ag
E:
	bg = ap + 1
	V = an
	W = b + 88
	X = ao
q:
	*(*int32)(unsafe.Add(a, uint32(W))) = 0
	l = V
	n = X
ap:
	cM = Fn1119(m, k, be, b+92, b+88, b+84, bf)
	a = m.M
	switch cM + 1 {
	case 0:
		v = l
		w = 0
		x = n
		y = k
		z = 217
		goto f
	case 1:
		goto aq
	default:
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if n == 0 {
		goto r
	}
	bh = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bh {
		goto r
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bi
	if bi != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bj
	j = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if l == bj {
		goto s
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bk {
		goto s
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bl
	if bl != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I
	bm = 218
	bn = m.Env.PySequence_Contains(m, c, f)
	a = m.M
	if bn < I {
		B = I
		C = bm
		goto b
	}
	if bn != 1 {
		goto t
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+52))
	bq = *(*int32)(unsafe.Add(a, uint32(bo)+56))
	if bq == 0 {
		goto F
	}
	br = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	if br == 0 {
		goto F
	}
	cN = m.T0[br].(func(*base.Module, int32, int32) int32)(m, c, f)
	a = m.M
	o = cN
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o
	if o == 0 {
		B = I
		C = bm
		goto b
	}
	cR = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+84))
	bs = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bs {
		goto H
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bt
	if bt != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
H:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bu
	if cS&536870912 == bu {
		goto t
	}
	cT = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(cT)+87)))
	if cU&32 == 0 {
		goto t
	}
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bv
	bw = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[21])))
	au = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[22])))
	cW = *(*int32)(unsafe.Add(a, uint32(au)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, cV, au, cW)
	a = m.M
	if J == bv {
		goto ar
	}
	bx = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bx {
		g = J
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bx + 1
	g = J
I:
	bA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+52))
	bC = *(*int32)(unsafe.Add(a, uint32(bA)+56))
	if bC == 0 {
		goto J
	}
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	if bD == 0 {
		goto J
	}
	c0 = m.T0[bD].(func(*base.Module, int32, int32) int32)(m, c, f)
	a = m.M
	u = c0
K:
	av = 219
	if u != 0 {
		goto as
	}
	v = j
	w = g
	x = f
	y = k
	z = av
	goto f
L:
	k = t
	be = 0
	bf = 0
	goto E
am:
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cG = m.G9
	cH = m.G1
	if a5 == cG {
		goto at
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[23])))
	cI = m.G22
	if a5 != cI {
		goto au
	}
at:
	a7 = m.Env.PyDict_Size(m, e)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a8 <= 1073741823 {
		goto av
	}
	H = e
	as = a7
	at = 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	if H != 0 {
		k = H
		be = as
		bf = at
		goto E
	}
	goto an
au:
	if a6 == 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	t = m.Env.PyObject_VectorcallMethod(m, a6, b+72, int32(-2147483647), int32(0))
	a = m.M
	if t != 0 {
		goto ax
	}
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ba
	b1 = ba
	b2 = 217
	goto C
av:
	a9 = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = a8 + a9
	H = e
	as = a7
	at = a9
	goto M
g:
	H = T
	as = U
	at = 0
	goto M
aw:
	cL = m.Env.PyObject_GetIter(m, e)
	a = m.M
	T = cL
	U = 0
	goto g
ax:
	bb = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cJ = m.G21
	if bb == cJ {
		goto L
	}
	cK = m.G20
	if bb == cK {
		goto L
	}
	aq = m.Env.PyObject_GetIter(m, t)
	a = m.M
	ar = 0
	bc = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bc {
		T = aq
		U = ar
		goto g
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bd
	if bd != 0 {
		T = aq
		U = ar
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	T = aq
	U = ar
	goto g
aq:
	bW = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bW {
		goto N
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bX
	if bX != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
N:
	c9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bg < c9 {
		G = e
		an = l
		ao = n
		ap = bg
		goto ak
	}
	goto ao
ay:
	B = bV
	C = 221
	goto b
t:
	bV = 0
	c8 = m.Env.PyObject_SetItem(m, c, f, j)
	a = m.M
	if bV <= c8 {
		l = j
		n = f
		goto ap
	}
	goto ay
F:
	if bp == 0 {
		goto az
	}
	cO = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	if cO != 0 {
		cP = Fn960(m, c, f)
		a = m.M
		o = cP
		goto G
	}
az:
	cQ = Fn961(m, c, f)
	a = m.M
	o = cQ
	goto G
ar:
	by = m.Env.PyErr_Occurred(m)
	a = m.M
	if by == 0 {
		goto aA
	}
	cX = m.G15
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = m.Env.PyErr_GivenExceptionMatches(m, by, cY)
	a = m.M
	if cZ == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aA:
	bz = Fn959(m, au)
	a = m.M
	if bz == 0 {
		goto D
	}
	g = bz
	goto I
J:
	if bB == 0 {
		goto aB
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	if c1 != 0 {
		c2 = Fn960(m, c, f)
		a = m.M
		u = c2
		goto K
	}
aB:
	c3 = Fn961(m, c, f)
	a = m.M
	u = c3
	goto K
as:
	c4 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c5 = m.G28
	if c4 == c5 {
		goto aC
	}
	bI = -2147483646
	bJ = 0
	K = g
	bK = b + 76
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bJ
	bL = 0
	c6 = Fn949(m, K, bK, bI, bL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c6
	Z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if Z == bL {
		goto u
	}
	bM = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bM {
		goto u
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bN
	if bN != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	bO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bO {
		goto O
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bP
	if bP != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
O:
	bQ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bQ {
		goto P
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bR
	if bR != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
P:
	L = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if L != 0 {
		goto aE
	}
	B = 0
	C = av
	goto b
aC:
	Y = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Y
	aw = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bE {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bE + 1
aF:
	bF = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bF {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bF + 1
aG:
	bG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bG {
		goto Q
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bH
	if bH != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Q:
	bI = 3
	bJ = Y
	K = aw
	bK = b + 72
	goto aD
aE:
	bS = 0
	c7 = m.Env.PyObject_SetItem(m, c, f, L)
	a = m.M
	if c7 < bS {
		B = bS
		C = av
		goto b
	}
	ax = b + 84
	bT = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bT {
		V = j
		W = ax
		X = f
		goto q
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bU
	if bU != 0 {
		V = j
		W = ax
		X = f
		goto q
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	V = j
	W = ax
	X = f
	goto q
ah:
	b0 = bZ + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = b0
	ac = ay
	ad = az
	ae = c
	af = aB
	aC = b0
	goto z
ad:
	db = *(*int32)(unsafe.Add(a, uint32(c)))
	ac = D
	ad = E
	ae = 0
	af = F
	aC = db
	goto z
}
func Fn1381(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cr = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cr
	dG = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[25])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = Q + 25306
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q + 18628
	cu = m.G13
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = m.Env.PyErr_Format(m, cv, Q+88888, b)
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
	Fn1227(m, cl+25283, 179, cl+1069)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Z + 25306
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Z + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Z + 18628
	dD = m.G13
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = m.Env.PyErr_Format(m, dE, Z+88888, b+32)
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
	aJ = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[26])))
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
	aL = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[27])))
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
	Fn1227(m, bY+25283, d, bY+1069)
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
	cy = Fn1354(m, l3, az, b+64, b+56, l2, P, cx+25306)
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
	ct = Fn1354(m, l3, az, b+64, b+56, l2, P, cs+25306)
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
	Fn1227(m, ca+25283, W, ca+1069)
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
	Fn1227(m, b6+25283, V, b6+1069)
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
	Fn1227(m, a0+25283, 180, a0+1069)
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
	cN = m.G27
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
	cO = m.G26
	if aP == cO {
		dI = m.Env.PyLong_AsDouble(m, k)
		a = m.M
		ac = dI
		goto B
	}
	dJ = Fn1382(m, k)
	a = m.M
	ac = dJ
	goto B
C:
	cQ = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[27])))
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
	cU = m.G27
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
	cV = m.G26
	if aT == cV {
		dL = m.Env.PyLong_AsDouble(m, e)
		a = m.M
		O = dL
		goto D
	}
	dM = Fn1382(m, e)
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
		cY = m.G51
		cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
		m.Env.PyErr_SetString(m, cZ, cX+34376)
		a = m.M
		d = aS
		goto a
	}
	aW = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[28])))
	al = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[29])))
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
	c2 = m.G15
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = m.Env.PyErr_GivenExceptionMatches(m, aY, c3)
	a = m.M
	if c4 != 0 {
		goto ay
	}
	d = 183
	goto a
G:
	aZ = Fn1230(m, al)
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
	c6 = m.G28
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
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c8
	g = Fn1223(m, y, a5, a6)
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
	c9 = m.G11
	if g == c9 {
		goto J
	}
	da = m.G12
	if g == da {
		goto J
	}
	db = m.G5
	if g != db {
		goto aB
	}
J:
	dc = m.G11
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
	dd = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[28])))
	ap = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[29])))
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
	df = m.G15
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
	bk = Fn1230(m, ap)
	a = m.M
	if bk == 0 {
		d = ao
		goto a
	}
	h = bk
	goto L
aE:
	di = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dj = m.G28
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
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dl
	i = Fn1223(m, B, bp, bq)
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
	dm = m.G11
	if i == dm {
		goto Q
	}
	dn = m.G12
	if i == dn {
		goto Q
	}
	do = m.G5
	if i != do {
		goto aN
	}
Q:
	dp = m.G11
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
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[32])))
	l = Fn1220(m, dr)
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
	bB = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[33])))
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
	bG = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[27])))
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
	dB = m.G28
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
	o = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[34])))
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
	Fn1203(m, R)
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
	Fn1264(m, C, bV, bV)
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
func Fn1436(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	el = *(*int64)(unsafe.Add(a, uint32(a3)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = el
	em = *(*int64)(unsafe.Add(a, uint32(a3)+uint32(_consts[36])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = U + 24620
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = U + 18628
	c9 = m.G13
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = m.Env.PyErr_Format(m, da, U+88888, b)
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
	Fn1227(m, c5+24597, 498, c5+1069)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aq + 24620
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aq + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aq + 18628
	ei = m.G13
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = m.Env.PyErr_Format(m, ej, aq+88888, b+32)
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
	Fn1203(m, a0)
	a = m.M
	Fn1203(m, aY)
	a = m.M
	Fn1203(m, aX)
	a = m.M
	Fn1203(m, aZ)
	a = m.M
	cO = m.G1
	Fn1227(m, cO+24597, a1, cO+1069)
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
	dd = Fn1354(m, l3, a4, b+64, b+80, l2, T, dc+24620)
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
	c8 = Fn1354(m, l3, a4, b+64, b+80, l2, T, c7+24620)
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
	bf = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[26])))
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
	bh = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[37])))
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
	bo = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[26])))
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
	bq = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[37])))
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
	bu = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[38])))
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
	by = Fn1408(m, F, u)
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
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[32])))
	k = Fn1220(m, dF)
	a = m.M
	if k == aH {
		ac = aH
		ad = v
		goto g
	}
	dG = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[39])))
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
	dL = m.G28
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
	w = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[40])))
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
	Fn1203(m, X)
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
	bT = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[26])))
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
	bV = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[41])))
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
	b1 = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[26])))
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
	b3 = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[41])))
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
	Fn1264(m, L, N, N)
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
	b7 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[42])))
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
	cb = Fn1369(m, I, c)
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
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[32])))
	l = Fn1220(m, ea)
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
	cg = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[43])))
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
	eg = m.G28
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
	y = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[40])))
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
	Fn1203(m, Z)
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
	Fn1264(m, Q, aP, aP)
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
func Fn1969(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cX = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cX
	dU = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[47])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = X + 32066
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = X + 18628
	dj = m.G13
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = m.Env.PyErr_Format(m, dk, X+88888, b)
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
	Fn1783(m, cV+32040, 2682, cV+2303)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = af + 32066
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = af + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = af + 18628
	dR = m.G13
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = m.Env.PyErr_Format(m, dS, af+88888, b+32)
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
	Fn1783(m, cv+32040, h, cv+2303)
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
	dB = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[48])))
	ay = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[49])))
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
	dG = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[48])))
	az = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[49])))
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
	dM = m.G28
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
	dN = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dN
	l = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[51])))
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
	dm = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[48])))
	au = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[52])))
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
	be = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[53])))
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
	cZ = Fn1888(m, l3, l1+l2<<2, b+96, ap, b+64, l2, am, cY+32066, ap)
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
	do = m.G15
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = m.Env.PyErr_GivenExceptionMatches(m, bc, dp)
	a = m.M
	if dq != 0 {
		goto aD
	}
	h = 2721
	goto a
N:
	bd = Fn1799(m, au)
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
	dw = m.G28
	if dv == dw {
		goto aE
	}
	q = e
	bm = b + 96 | 4
	i = 0
	bn = -2147483646
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = i
	dx = m.G44
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dy
	ax = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dA
	j = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[56])))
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
	dD = m.G15
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = m.Env.PyErr_GivenExceptionMatches(m, bC, dE)
	a = m.M
	if dF != 0 {
		goto aL
	}
	h = 2727
	goto a
S:
	bD = Fn1799(m, ay)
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
	dI = m.G15
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = m.Env.PyErr_GivenExceptionMatches(m, bG, dJ)
	a = m.M
	if dK == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aM:
	bH = Fn1799(m, az)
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
	dP = m.G28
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
	dQ = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dQ
	o = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[58])))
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
func Fn1978(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cV, b, V, cW, am, an, aM, ao, cX, cY, aN, cZ, aO, c0, aP, v int32
	var aQ, c1, aR, c2, aS, w, aT, c3, aU, c4, aV, x, aW, c5, aX, c6 int32
	var aY, y, aZ, c7, a0, c8, a1, z, c9, W, da, db, dc, X, a2, a3 int32
	var ap, a4, dd, p, de, a5, a6, df, a7, dg, dh, a8, aq, di, dj, a9 int32
	var Y, dk, dl, dm, Z, ba, bb, aa, bc, bd, ab, be, bf, ac, bg, bh int32
	var ad, bi, bj, bk, bl, ae, g, bm, dn, ar, do, A, bn, bo, dp, dq int32
	var dr, bp, d, ds, bq, dt, br, du, dv, e, bs, bt, dw, dx, as, at int32
	var bu, bv, bw, bx, i, by, q, bz, dy, dz, au, dA, dB, j, bA, af int32
	var bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, dC, dD, av, dE, dF int32
	var r, dG, bM, B, C, D, E, F, G, H, I, bN, dH, aw, dI, J int32
	var bO, bP, dJ, dK, dL, bQ, c, bR, dM, ax, dN, K, bS, bT, dO, dP int32
	var dQ, bU, f, dR, dS, ay, az, bV, bW, bX, bY, bZ, s, k, b0, b1 int32
	var dT, l, b2, t, b3, b4, b5, b6, b7, b8, b9, ca, cb, dU, dV, aA int32
	var aB, cc, cd, ce, cf, cg, u, n, ch, ci, dW, o, cj, ck, cl, cm int32
	var cn, co, cp, cq, cr, cs, aC, ct, cu, cv, L, aD, aE, aF, cw, cx int32
	var N, cy, cz, aG, aH, O, aI, aJ, aK, cA, cB, P, Q, R, S, cC int32
	var cD, cE, cF, cG, cH, h, cI, T, ag, cJ, cK, ah, cL, cM, ai, cN int32
	var cO, aj, cP, cQ, ak, cR, cS, al, cT, cU, U int32
	var aL, dX, dY, dZ int64
	_, _ = dc, dm
	cV = m.G0
	b = cV - 128
	m.G0 = b
	aL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aL
	V = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cW
	dX = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dZ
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
		goto X
	default:
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Y + 32534
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Y + 89434
	dk = m.G13
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = m.Env.PyErr_Format(m, dl, Y+88888, b)
	a = m.M
c:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if Z == 0 {
		goto f
	}
	ba = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ba {
		goto f
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bb
	if bb != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
f:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aa == 0 {
		goto g
	}
	bc = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bc {
		goto g
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bd
	if bd != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
g:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ab == 0 {
		goto h
	}
	be = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < be {
		goto h
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bf
	if bf != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
h:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ac == 0 {
		goto i
	}
	bg = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bg {
		goto i
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bh
	if bh != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
i:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ad == 0 {
		goto j
	}
	bi = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bi {
		goto j
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bj
	if bj != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
j:
	bk = m.G1
	Fn1783(m, bk+32508, 2987, bk+2303)
	a = m.M
	U = 0
d:
	m.G0 = b + 128
	return U
y:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ag == 0 {
		goto k
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cJ {
		goto k
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cK
	if cK != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
k:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ah == 0 {
		goto l
	}
	cL = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cL {
		goto l
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cM
	if cM != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
l:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ai == 0 {
		goto m
	}
	cN = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cN {
		goto m
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cO
	if cO != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
m:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aj == 0 {
		goto n
	}
	cP = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cP {
		goto n
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cQ
	if cQ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
n:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ak == 0 {
		goto o
	}
	cR = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cR {
		goto o
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cS
	if cS != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
o:
	al = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if al == 0 {
		U = T
		goto d
	}
	cT = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cT {
		U = T
		goto d
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cU
	if cU != 0 {
		U = T
		goto d
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	U = T
	goto d
a:
	cI = m.G1
	Fn1783(m, cI+32508, h, cI+2303)
	a = m.M
	T = 0
	goto y
z:
	if R == 0 {
		goto p
	}
	cC = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cC {
		goto p
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cD
	if cD != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
p:
	if P == 0 {
		goto q
	}
	cE = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cE {
		goto q
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cF
	if cF != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
q:
	if Q == 0 {
		h = S
		goto a
	}
	cG = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cG {
		h = S
		goto a
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cH
	if cH != 0 {
		h = S
		goto a
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	h = S
	goto a
r:
	cA = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cA {
		goto A
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cB
	if cB != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
A:
	P = aJ
	Q = aH
	R = aI
	S = aK
	goto z
B:
	aG = 0
	aH = aG
	O = cy
	aI = aG
	aJ = aG
	aK = cz
	goto r
C:
	cy = c
	cz = 3028
	goto B
D:
	if L == 0 {
		goto s
	}
	cw = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cw {
		goto s
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cx
	if cx != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
s:
	N = 0
	if aD == N {
		P = N
		Q = N
		R = aE
		S = aF
		goto z
	}
	aH = N
	O = aD
	aI = aE
	aJ = N
	aK = aF
	goto r
b:
	bN = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[48])))
	aw = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[49])))
	dI = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, dH, aw, dI)
	a = m.M
	if J == 0 {
		goto Z
	}
	bO = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bO {
		c = J
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bO + 1
	c = J
E:
	bR = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[48])))
	ax = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[49])))
	dN = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, dM, ax, dN)
	a = m.M
	if K == 0 {
		goto aa
	}
	bS = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bS {
		f = K
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bS + 1
	f = K
F:
	dR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dS = m.G28
	if dR == dS {
		goto ab
	}
	bZ = -2147483648
	s = f
	k = 0
	b0 = H
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = G
	b1 = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dT
	l = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[51])))
	if l == 0 {
		ca = s
		cb = k
		goto ad
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b2 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = b2 + 1
ae:
	t = m.Env.PyObject_Vectorcall(m, s, b0, bZ, l)
	a = m.M
	if k == 0 {
		goto t
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b3 {
		goto t
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b4
	if b4 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
t:
	b5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b5 {
		goto G
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b6
	if b6 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
G:
	b7 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b7 {
		goto H
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b8
	if b8 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
H:
	if t != 0 {
		goto af
	}
	b9 = 0
	ca = b9
	cb = b9
ad:
	aH = ca
	O = c
	aI = 0
	aJ = cb
	aK = 3028
	goto r
I:
	dE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dE
	if 1073741823 < av {
		goto ag
	}
	dF = m.G5
	*(*int32)(unsafe.Add(a, uint32(dF))) = av + 1
ag:
	r = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	dG = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bM = b + 96 | 4
	B = r
	C = r
	D = r
	E = r
	F = r
	G = dG
	H = bM
	I = bM
	goto b
J:
	dC = m.G5
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	av = dD
	goto I
K:
	bl = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(b)+64))
	g = b + 96 | 4
	if v != bl {
		goto ah
	}
	B = bl
	C = w
	D = x
	E = y
	F = z
	G = ae
	H = g
	I = g
	goto b
w:
	if l2 != 1 {
		goto Y
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < a4 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = a4 + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ap
	dd = m.G5
	p = *(*int32)(unsafe.Add(a, uint32(dd)))
	if p < 1073741824 {
		goto aj
	}
	de = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = de
ak:
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a6
	df = *(*int32)(unsafe.Add(a, uint32(a6)))
	aq = df
al:
	di = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = di
	if 1073741823 < aq {
		goto J
	}
	dj = m.G5
	a9 = aq + 1
	*(*int32)(unsafe.Add(a, uint32(dj))) = a9
	av = a9
	goto I
e:
	X = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if X == 0 {
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < a2 {
		goto c
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = a3
	if a3 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	goto c
x:
	ao = 0
	cX = m.G1
	cY = Fn1888(m, l3, l1+l2<<2, b+96, ao, b+64, l2, am, cX+32534, ao)
	a = m.M
	if cY < ao {
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aN != 0 {
		v = aN
		goto am
	}
	cZ = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < aO {
		goto an
	}
	c0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c0))) = aO + 1
an:
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aP
	v = aP
am:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aQ != 0 {
		w = aQ
		goto ao
	}
	c1 = m.G5
	aR = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < aR {
		goto ap
	}
	c2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c2))) = aR + 1
ap:
	aS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aS
	w = aS
ao:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aT != 0 {
		x = aT
		goto aq
	}
	c3 = m.G5
	aU = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < aU {
		goto ar
	}
	c4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c4))) = aU + 1
ar:
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aV
	x = aV
aq:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aW != 0 {
		y = aW
		goto as
	}
	c5 = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < aX {
		goto at
	}
	c6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c6))) = aX + 1
at:
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aY
	y = aY
as:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aZ != 0 {
		z = aZ
		goto au
	}
	c7 = m.G5
	a0 = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < a0 {
		goto av
	}
	c8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c8))) = a0 + 1
av:
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a1
	z = a1
au:
	if l2 != 0 {
		goto K
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if c9 != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = W + 32534
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = W + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = W + 89434
	da = m.G13
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = m.Env.PyErr_Format(m, db, W+88888, b+32)
	a = m.M
	goto e
X:
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	aM = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aM {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aM + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = an
	goto x
ax:
	a7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a7))) = p + 2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a7
	if p < 1073741822 {
		goto ay
	}
	dg = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dg
	goto J
aj:
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a5))) = p + 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a5
	if p != 1073741823 {
		goto ax
	}
	goto ak
ay:
	dh = m.G5
	a8 = p + 3
	*(*int32)(unsafe.Add(a, uint32(dh))) = a8
	aq = a8
	goto al
ah:
	bm = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[48])))
	ar = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[52])))
	do = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, dn, ar, do)
	a = m.M
	if A == 0 {
		goto az
	}
	bn = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bn {
		d = A
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bn + 1
	d = A
L:
	ds = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[53])))
	dt = *(*int32)(unsafe.Add(a, uint32(d)+4))
	br = *(*int32)(unsafe.Add(a, uint32(dt)+72))
	if br == 0 {
		goto aA
	}
	du = m.T0[br].(func(*base.Module, int32, int32) int32)(m, d, bq)
	a = m.M
	e = du
aB:
	if e != 0 {
		goto aC
	}
	cy = d
	cz = 3020
	goto B
az:
	bo = m.Env.PyErr_Occurred(m)
	a = m.M
	if bo == 0 {
		goto M
	}
	dp = m.G15
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = m.Env.PyErr_GivenExceptionMatches(m, bo, dq)
	a = m.M
	if dr != 0 {
		goto aD
	}
	h = 3020
	goto a
M:
	bp = Fn1799(m, ar)
	a = m.M
	if bp != 0 {
		d = bp
		goto L
	}
	h = 3020
	goto a
aD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto M
aA:
	dv = m.Env.PyObject_GetAttr(m, d, bq)
	a = m.M
	e = dv
	goto aB
aC:
	bs = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bs {
		goto N
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bt
	if bt != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
N:
	dw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dx = m.G28
	if dw == dx {
		goto aE
	}
	i = 0
	by = b + 96 | 4
	q = e
	bz = -2147483646
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = i
	dy = m.G44
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dz
	au = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dB
	j = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[56])))
	if j == 0 {
		bI = i
		bJ = q
		goto aG
	}
	bA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bA {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bA + 1
aH:
	af = m.Env.PyObject_Vectorcall(m, q, by, bz, j)
	a = m.M
	if i == 0 {
		goto u
	}
	bB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bB {
		goto u
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bC
	if bC != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	bD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bD {
		goto O
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bE
	if bE != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
O:
	bF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bF {
		goto P
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bG
	if bG != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
P:
	if af != 0 {
		goto aI
	}
	bH = 0
	bI = bH
	bJ = bH
aG:
	L = bI
	aD = 0
	aE = bJ
	aF = 3020
	goto D
aE:
	as = *(*int32)(unsafe.Add(a, uint32(e)+8))
	at = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bu {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bu + 1
aJ:
	bv = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bv {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bv + 1
aK:
	bw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bw {
		goto Q
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bx
	if bx != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Q:
	i = at
	by = b + 96
	q = as
	bz = 3
	goto aF
aI:
	bK = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bK {
		B = v
		C = w
		D = x
		E = y
		F = z
		G = ae
		H = g
		I = g
		goto b
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = bL
	if bL != 0 {
		B = v
		C = w
		D = x
		E = y
		F = z
		G = ae
		H = g
		I = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	B = v
	C = w
	D = x
	E = y
	F = z
	G = ae
	H = g
	I = g
	goto b
Z:
	bP = m.Env.PyErr_Occurred(m)
	a = m.M
	if bP == 0 {
		goto R
	}
	dJ = m.G15
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = m.Env.PyErr_GivenExceptionMatches(m, bP, dK)
	a = m.M
	if dL != 0 {
		goto aL
	}
	h = 3026
	goto a
R:
	bQ = Fn1799(m, aw)
	a = m.M
	if bQ != 0 {
		c = bQ
		goto E
	}
	h = 3026
	goto a
aL:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto R
aa:
	bT = m.Env.PyErr_Occurred(m)
	a = m.M
	if bT == 0 {
		goto aM
	}
	dO = m.G15
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = m.Env.PyErr_GivenExceptionMatches(m, bT, dP)
	a = m.M
	if dQ == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aM:
	bU = Fn1799(m, ax)
	a = m.M
	if bU == 0 {
		goto C
	}
	f = bU
	goto F
ab:
	ay = *(*int32)(unsafe.Add(a, uint32(f)+8))
	az = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bV {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bV + 1
aN:
	bW = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bW {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bW + 1
aO:
	bX = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bX {
		goto S
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bY
	if bY != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
S:
	bZ = 1
	s = ay
	k = az
	b0 = b + 96
	goto ac
af:
	dU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dV = m.G28
	if dU == dV {
		goto aP
	}
	cg = -2147483648
	u = c
	n = 0
	ch = I
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = t
	ci = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dW
	o = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[65])))
	if o == 0 {
		ct = t
		cu = u
		cv = n
		goto aR
	}
	cj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cj {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = cj + 1
aS:
	ck = m.Env.PyObject_Vectorcall(m, u, ch, cg, o)
	a = m.M
	if n == 0 {
		goto v
	}
	cl = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cl {
		goto v
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cm
	if cm != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
v:
	cn = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cn {
		goto T
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = co
	if co != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
T:
	cp = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cp {
		goto U
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cq
	if cq != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
U:
	cr = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cr {
		goto V
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cs
	if cs != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
V:
	if ck != 0 {
		T = ck
		goto y
	}
	aC = 0
	ct = aC
	cu = aC
	cv = aC
aR:
	L = ct
	aD = cu
	aE = cv
	aF = 3026
	goto D
aP:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cc {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = cc + 1
aT:
	cd = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cd {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = cd + 1
aU:
	ce = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ce {
		goto W
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cf
	if cf != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
W:
	cg = 1
	u = aA
	n = aB
	ch = b + 96
	goto aQ
}
func Fn3422(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aD, cQ, b, cR, ao, ap, aE, cS, cT, w, X, cU, cV, cW, Y, aF int32
	var c, cX, aG, cY, aH, cZ, Z, c0, c1, c2, aI, aJ, c3, j, aK, aL int32
	var aM, c4, c5, aa, aN, aq, aO, aP, aQ, aR, aS, c6, aT, c7, aU, c8 int32
	var c9, k, aV, aW, aX, da, db, d, aY, ar, aZ, a0, a1, a2, dc, dd int32
	var a3, a4, ab, a5, de, as, ac, a6, df, a7, at, a8, a9, K, dg, dh int32
	var di, dj, ba, bb, bc, dk, dl, dm, ad, bd, ae, be, au, bf, bg, bh int32
	var bi, av, L, N, O, bj, bk, g, bl, bm, dn, do, af, x, bn, dp int32
	var D, dq, P, dr, ds, bo, bp, bq, br, bs, bt, l, p, i, dt, bu int32
	var du, bv, dv, dw, bw, bx, by, bz, dx, bA, dy, bB, dz, dA, bC, bD int32
	var bE, bF, dB, bG, dC, bH, dD, dE, bI, bJ, bK, bL, dF, bM, dG, bN int32
	var dH, dI, n, dJ, dK, dL, dM, bO, bP, bQ, bR, dN, bS, dO, bT, dP int32
	var dQ, u, dR, bU, bV, ag, dS, dT, dU, bW, h, bX, bY, dV, bZ, dW int32
	var b0, dX, dY, e, Q, E, b1, b2, dZ, b3, b4, b5, ah, d0, d1, b6 int32
	var d2, d3, d4, d5, y, d6, d7, v, b7, b8, b9, ca, cb, d8, d9, cc int32
	var ea, eb, aw, cd, ce, cf, cg, R, ch, ci, cj, ck, ec, ed, ai, cl int32
	var cm, cn, co, cp, cq, cr, ee, cs, ef, eg, ct, cu, cv, cw, aj, ax int32
	var ay, cx, cy, eh, ei, ej, ek, el, cz, S, q, r, o, s, t, cA int32
	var cB, az, aA, aB, aC, F, G, H, I, cC, cD, T, U, V, ak, al int32
	var am, cE, cF, z, A, cG, cH, B, C, cI, cJ, cK, cL, f, cM, J int32
	var an, cN, cO, cP, W int32
	var em int64
	_, _, _, _, _ = cW, c2, dj, dm, el
	aD = 0
	cQ = m.G0
	b = cQ - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aD
	cR = m.G1
	em = *(*int64)(unsafe.Add(a, uint32(cR)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = em
	if l3 == aD {
		goto q
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ao < 0 {
		goto c
	}
	if ao == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto P
	default:
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Z + 53628
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Z + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Z + 89434
	c0 = m.G13
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = m.Env.PyErr_Format(m, c1, Z+88888, b+48)
	a = m.M
c:
	cP = m.G1
	Fn3332(m, cP+53616, 90, cP+682)
	a = m.M
	W = 0
e:
	m.G0 = b + 128
	return W
s:
	aK = 92
	if j == 0 {
		f = aK
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aL {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aL + 1
R:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aM
	c4 = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = j
	aa = m.Env.PyObject_VectorcallMethod(m, c5, b+112, int32(-2147483647), aM)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aN {
		goto h
	}
	aq = aN + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aq
	if aq != 0 {
		aP = aq
		goto S
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aO {
		goto h
	}
	aP = aO
S:
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aQ
	if aQ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	if aa == 0 {
		f = aK
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aR {
		goto t
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = aS
	if aS != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
t:
	c6 = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[69])))
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(c7)+72))
	if aU == 0 {
		goto T
	}
	c8 = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, c, aT)
	a = m.M
	k = c8
U:
	aV = 93
	if k == 0 {
		f = aV
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aW {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aW + 1
V:
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aX
	da = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = k
	d = m.Env.PyObject_VectorcallMethod(m, db, b+112, int32(-2147483647), aX)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aY {
		goto i
	}
	ar = aY + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ar
	if ar != 0 {
		a0 = ar
		goto W
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aZ {
		goto i
	}
	a0 = aZ
W:
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a1
	if a1 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	if d == 0 {
		f = aV
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dc = m.G21
	if a2 == dc {
		goto X
	}
	dd = m.G20
	if a2 != dd {
		goto Y
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if a3 != 3 {
		K = a3
		goto u
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < a5 {
		as = a4
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = a5 + 1
	de = *(*int32)(unsafe.Add(a, uint32(d)+12))
	as = de
Z:
	ac = *(*int32)(unsafe.Add(a, uint32(as)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < a6 {
		a7 = as
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = a6 + 1
	df = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a7 = df
aa:
	at = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(at)))
	if a8 <= 1073741823 {
		bg = ac
		bh = a8
		bi = ab
		av = at
		goto v
	}
	L = ac
	N = ab
	O = at
w:
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bj {
		l = L
		p = N
		i = O
		goto f
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bk
	if bk == 0 {
		bq = L
		br = d
		bs = N
		bt = O
		goto x
	}
	l = L
	p = N
	i = O
f:
	dt = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[71])))
	du = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(du)+76))
	if bv == 0 {
		goto ab
	}
	dv = m.T0[bv].(func(*base.Module, int32, int32, int32) int32)(m, c, bu, p)
	a = m.M
	bw = dv
ac:
	bx = 0
	if bx <= bw {
		goto ad
	}
	q = l
	r = 93
	o = p
	s = i
	t = bx
b:
	cA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cA {
		goto y
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cB
	if cB != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
y:
	az = q
	aA = t
	aB = r
	aC = s
ae:
	if az == 0 {
		T = aA
		U = aB
		V = aC
		goto j
	}
	F = az
	G = aA
	H = aB
	I = aC
k:
	cC = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cC {
		T = G
		U = H
		V = I
		goto j
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cD
	if cD != 0 {
		T = G
		U = H
		V = I
		goto j
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	T = G
	U = H
	V = I
j:
	if V == 0 {
		z = T
		A = U
		goto l
	}
	ak = T
	al = U
	am = V
af:
	cE = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cE {
		z = ak
		A = al
		goto l
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cF
	if cF != 0 {
		z = ak
		A = al
		goto l
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	z = ak
	A = al
l:
	if z == 0 {
		f = A
		goto a
	}
	cG = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cG {
		f = A
		goto a
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cH
	if cH == 0 {
		cK = z
		cL = A
		goto z
	}
	f = A
a:
	cM = m.G1
	Fn3332(m, cM+53616, f, cM+682)
	a = m.M
	J = 0
A:
	an = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if an == 0 {
		W = J
		goto e
	}
	cN = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cN {
		W = J
		goto e
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cO
	if cO != 0 {
		W = J
		goto e
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	W = J
	goto e
ag:
	c3 = m.Env.PyObject_GetAttr(m, c, aG)
	a = m.M
	j = c3
	goto s
ah:
	if w == 0 {
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aI {
		goto c
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aJ
	if aJ != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto c
m:
	cX = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[67])))
	cY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(cY)+72))
	if aH == 0 {
		goto ag
	}
	cZ = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, c, aG)
	a = m.M
	j = cZ
	goto s
q:
	if l2 != 1 {
		goto Q
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aF {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aF + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Y
	c = Y
	goto m
r:
	cS = m.G1
	cT = Fn3411(m, l3, l1+l2<<2, b+112, b+100, l2, ao, cS+53628)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if cT < 0 {
		goto ah
	}
	if l2 != 0 {
		c = w
		goto m
	}
	if w != 0 {
		c = w
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = X + 53628
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = X + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = X + 89434
	cU = m.G13
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = m.Env.PyErr_Format(m, cV, X+88888, b+80)
	a = m.M
	goto c
P:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aE {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aE + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ap
	goto r
T:
	c9 = m.Env.PyObject_GetAttr(m, c, aT)
	a = m.M
	k = c9
	goto U
z:
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
	f = cL
	goto a
d:
	cI = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cI {
		f = C
		goto a
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cJ
	if cJ != 0 {
		f = C
		goto a
	}
	cK = B
	cL = C
	goto z
n:
	cx = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cx {
		goto B
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cy
	if cy != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	eh = Fn3426(m)
	a = m.M
	if eh != 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ax
	ei = m.G1
	ej = m.G38
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = m.Env.PyErr_Format(m, ek, ei+37992, b+32)
	a = m.M
ak:
	cz = 93
	S = 0
	if x == S {
		az = aj
		aA = S
		aB = cz
		aC = S
		goto ae
	}
	q = aj
	r = cz
	o = x
	s = S
	t = S
	goto b
x:
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	l = bq
	p = bs
	i = bt
	goto f
Y:
	g = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if g != 0 {
		goto al
	}
	B = d
	C = 93
	goto d
v:
	*(*int32)(unsafe.Add(a, uint32(av))) = bh + 1
	L = bg
	N = bi
	O = av
	goto w
am:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bd {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bd + 1
an:
	ae = *(*int32)(unsafe.Add(a, uint32(d)+20))
	be = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < be {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = be + 1
ao:
	au = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bf = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741824 <= bf {
		L = ae
		N = ad
		O = au
		goto w
	}
	bg = ae
	bh = bf
	bi = ad
	av = au
	goto v
u:
	if K < 4 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	dg = m.G1
	dh = m.G38
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_Format(m, di, dg+88972, b)
	a = m.M
	B = d
	C = 93
	goto d
X:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if a9 == 3 {
		goto am
	}
	K = a9
	goto u
ap:
	ba = 93
	if K < 0 {
		B = d
		C = ba
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = K
	bb = m.G1
	if K == 1 {
		goto aq
	}
	bc = 18628
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bb + bc
	dk = m.G38
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = m.Env.PyErr_Format(m, dl, bb+37992, b+16)
	a = m.M
	B = d
	C = ba
	goto d
aq:
	bc = 89434
	goto ar
al:
	bl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bl {
		goto C
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bm
	if bm != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	dn = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(g)+4))
	af = *(*int32)(unsafe.Add(a, uint32(do)+112))
	x = m.T0[af].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if x == 0 {
		bn = 0
		aj = bn
		ax = dn + 18628
		ay = bn
		goto n
	}
	dp = m.G1
	D = m.T0[af].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if D == 0 {
		aj = 0
		ax = dp + 89434
		ay = 1
		goto n
	}
	dq = m.G1
	P = m.T0[af].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if P == 0 {
		aj = D
		ax = dq + 18628
		ay = 2
		goto n
	}
	dr = m.T0[af].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	ds = Fn3423(m, dr, 3)
	a = m.M
	if !(0 <= ds) {
		q = D
		r = 93
		o = x
		s = P
		t = g
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bo {
		l = D
		p = x
		i = P
		goto f
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bp
	if bp != 0 {
		l = D
		p = x
		i = P
		goto f
	}
	bq = D
	br = g
	bs = x
	bt = P
	goto x
ab:
	dw = m.Env.PyObject_SetAttr(m, c, bu, p)
	a = m.M
	bw = dw
	goto ac
ad:
	by = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < by {
		goto D
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bz
	if bz != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
D:
	dx = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[67])))
	dy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(dy)+76))
	if bB == 0 {
		goto as
	}
	dz = m.T0[bB].(func(*base.Module, int32, int32, int32) int32)(m, c, bA, l)
	a = m.M
	bC = dz
at:
	bD = 0
	if bD <= bC {
		goto au
	}
	F = l
	G = bD
	H = 93
	I = i
	goto k
as:
	dA = m.Env.PyObject_SetAttr(m, c, bA, l)
	a = m.M
	bC = dA
	goto at
au:
	bE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bE {
		goto E
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bF
	if bF != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
E:
	dB = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[72])))
	dC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(dC)+76))
	if bH == 0 {
		goto av
	}
	dD = m.T0[bH].(func(*base.Module, int32, int32, int32) int32)(m, c, bG, i)
	a = m.M
	bI = dD
aw:
	bJ = 0
	if bJ <= bI {
		goto ax
	}
	ak = bJ
	al = 93
	am = i
	goto af
av:
	dE = m.Env.PyObject_SetAttr(m, c, bG, i)
	a = m.M
	bI = dE
	goto aw
ax:
	bK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bK {
		goto F
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bL
	if bL != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
F:
	dF = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[73])))
	dG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(dG)+72))
	if bN == 0 {
		goto ay
	}
	dH = m.T0[bN].(func(*base.Module, int32, int32) int32)(m, c, bM)
	a = m.M
	n = dH
az:
	if n != 0 {
		goto aA
	}
	f = 94
	goto a
ay:
	dI = m.Env.PyObject_GetAttr(m, c, bM)
	a = m.M
	n = dI
	goto az
aA:
	dJ = m.G11
	if n == dJ {
		goto G
	}
	dK = m.G12
	if n == dK {
		goto G
	}
	dL = m.G5
	if n != dL {
		goto aB
	}
G:
	dM = m.G11
	bP = base.B2i32(n == dM)
aC:
	bQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bQ {
		goto H
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bR
	if bR != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
H:
	if bP == 0 {
		goto g
	}
	dN = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[67])))
	dO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(dO)+72))
	if bT == 0 {
		goto aD
	}
	dP = m.T0[bT].(func(*base.Module, int32, int32) int32)(m, c, bS)
	a = m.M
	u = dP
aE:
	if u != 0 {
		goto aF
	}
	f = 96
	goto a
aB:
	bO = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if 0 <= bO {
		bP = bO
		goto aC
	}
	B = n
	C = 94
	goto d
g:
	cp = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[74])))
	cr = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[75])))
	ee = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(ee)+76))
	if cs == 0 {
		goto aG
	}
	ef = m.T0[cs].(func(*base.Module, int32, int32, int32) int32)(m, c, cr, cq)
	a = m.M
	ct = ef
aH:
	if 0 <= ct {
		goto aI
	}
	f = 97
	goto a
aD:
	dQ = m.Env.PyObject_GetAttr(m, c, bS)
	a = m.M
	u = dQ
	goto aE
aF:
	dR = m.G1
	bU = 0
	bV = 96
	ag = m.Env.PyObject_Str(m, u)
	a = m.M
	if ag == 0 {
		F = u
		G = bU
		H = bV
		I = 0
		goto k
	}
	dS = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[76])))
	dT = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	dU = m.G10
	if dT == dU {
		h = ag
		goto I
	}
	bW = Fn3421(m, ag, dS)
	a = m.M
	if bW != 0 {
		h = bW
		goto I
	}
	F = u
	G = bU
	H = bV
	I = 0
	goto k
I:
	bX = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bX {
		goto J
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bY
	if bY != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
J:
	dV = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[72])))
	dW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(dW)+72))
	if b0 == 0 {
		goto aJ
	}
	dX = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, c, bZ)
	a = m.M
	e = dX
aK:
	Q = 96
	E = 0
	if e != 0 {
		goto aL
	}
	b1 = 0
	q = b1
	r = Q
	o = h
	s = E
	t = b1
	goto b
aJ:
	dY = m.Env.PyObject_GetAttr(m, c, bZ)
	a = m.M
	e = dY
	goto aK
aL:
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(b2)+87)))
	if dZ&1 == 0 {
		goto aM
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b3 {
		y = e
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = b3 + 1
	y = e
o:
	d6 = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[77])))
	v = m.Env.PyObject_Format(m, y, d7)
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b7 {
		goto K
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b8
	if b8 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
K:
	if v != 0 {
		goto aN
	}
	q = e
	r = Q
	o = h
	s = E
	t = 0
	goto b
aM:
	b4 = *(*int32)(unsafe.Add(a, uint32(b2)+48))
	if b4 == 0 {
		goto p
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+64))
	if b5 == 0 {
		goto p
	}
	ah = m.T0[b5].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if ah == 0 {
		goto p
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	d1 = m.G26
	if d0 == d1 {
		y = ah
		goto o
	}
	b6 = Fn3424(m, ah)
	a = m.M
	if b6 != 0 {
		y = b6
		goto o
	}
	q = e
	r = Q
	o = h
	s = E
	t = 0
	goto b
p:
	d2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d2 != 0 {
		q = e
		r = Q
		o = h
		s = E
		t = 0
		goto b
	}
	d3 = m.G1
	d4 = m.G13
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	m.Env.PyErr_SetString(m, d5, d3+57143)
	a = m.M
	q = e
	r = Q
	o = h
	s = E
	t = 0
	goto b
aN:
	b9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b9 {
		goto L
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ca
	if ca != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
L:
	cb = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d9
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h
	cc = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = v
	ea = *(*int32)(unsafe.Add(a, uint32(h)+8))
	eb = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aw = 25
	cd = *(*int32)(unsafe.Add(a, uint32(v)+16))
	ce = 31
	cf = 2
	cg = 7
	R = Fn3425(m, b+112, 4, ea+eb+aw, cd<<(uint(aw)%32)>>(uint(ce)%32)+int32(uint32(cd)>>(uint(cf)%32))&cg|(cc<<(uint(aw)%32)>>(uint(ce)%32)+int32(uint32(cc)>>(uint(cf)%32))&cg))
	a = m.M
	if R == 0 {
		q = 0
		r = 95
		o = h
		s = E
		t = v
		goto b
	}
	ch = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ch {
		goto M
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ci
	if ci != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
M:
	cj = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cj {
		goto N
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ck
	if ck != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	ec = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = R
	ai = Fn3324(m, ed, b+108, -2147483647)
	a = m.M
	cl = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cl {
		goto O
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cm
	if cm != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
O:
	if ai == 0 {
		f = 95
		goto a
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
aG:
	eg = m.Env.PyObject_SetAttr(m, c, cr, cq)
	a = m.M
	ct = eg
	goto aH
aI:
	cu = m.G5
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < cv {
		J = cu
		goto A
	}
	cw = m.G5
	*(*int32)(unsafe.Add(a, uint32(cw))) = cv + 1
	J = cw
	goto A
}
func Fn3996(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	eg = *(*int64)(unsafe.Add(a, uint32(dd)+uint32(_consts[81])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = am + 5943
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = am + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = am + 89434
	dl = m.G13
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = m.Env.PyErr_Format(m, dm, am+88888, b+48)
	a = m.M
b:
	db = m.G1
	Fn3895(m, db+5891, 292, db+820)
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
	do = m.G21
	if a8 == do {
		goto ac
	}
	dp = m.G20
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
	dB = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[83])))
	aF = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[84])))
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
	bA = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[85])))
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
	Fn3895(m, c2+5891, L, c2+820)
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
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[82])))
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
	Fn3895(m, a5+5891, 299, a5+820)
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
	df = Fn3974(m, l3, l1+l2<<2, b+112, b+108, l2, ax, de+5943)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ak + 5943
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ak + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ak + 89434
	dg = m.G13
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = m.Env.PyErr_Format(m, dh, ak+88888, b+80)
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
	ec = Fn3998(m)
	a = m.M
	if ec != 0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cD
	cG = m.G1
	if q != 0 {
		goto ap
	}
	cH = 18628
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cG + cH
	ed = m.G38
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = m.Env.PyErr_Format(m, ee, cG+37992, b+32)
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
	ds = m.G38
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = m.Env.PyErr_Format(m, dt, dr+88972, b)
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
	bh = 18628
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bg + bh
	dv = m.G38
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = m.Env.PyErr_Format(m, dw, bg+37992, b+16)
	a = m.M
	aV = bf
	aW = aA
	goto o
aw:
	bh = 89434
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
	dA = Fn3997(m, dz, 2)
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
	Fn3895(m, cC+5891, u, cC+820)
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
	dD = m.G15
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = m.Env.PyErr_GivenExceptionMatches(m, by, dE)
	a = m.M
	if dF == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ay:
	bz = Fn3919(m, aF)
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
	dT = m.G28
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
	t = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[88])))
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
	bD = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[86])))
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
	bF = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[87])))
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
	dV = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[83])))
	aK = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[89])))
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
	d1 = m.G28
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
	V = Fn3901(m, U, cd, ce)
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
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[90])))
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
	d5 = m.G11
	if j == d5 {
		goto U
	}
	d6 = m.G12
	if j == d6 {
		goto U
	}
	d7 = m.G5
	if j != d7 {
		goto aQ
	}
U:
	d8 = m.G11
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
	d9 = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d9
	ea = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[91])))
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
	dX = m.G15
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
	b8 = Fn3919(m, aK)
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
	cH = 89434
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
func Fn5122(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cQ, b, ap, cR, T, aP, aq, aQ, ar, aR, as, aS, at, aT, cS, cT int32
	var au, aU, av, aV, aw, aW, ax, aX, U, cU, cV, cW, cX, cY, aY, aZ int32
	var ay, a0, az, cZ, a1, a2, aA, y, z, c0, c1, c2, c3, a3, a4, c4 int32
	var a5, a6, a7, a8, c, c5, a9, c6, c7, j, aB, ba, A, bb, r, bc int32
	var bd, be, bf, c8, bg, c9, bh, da, db, bi, aC, bj, bk, dc, bl, dd int32
	var bm, de, df, k, dg, bn, dh, bo, di, dj, s, bp, bq, br, bs, bt int32
	var bu, dk, dl, e, dm, bv, dn, bw, do, dp, t, G, B, dq, dr, f int32
	var bx, by, ds, dt, bz, bA, bB, du, aD, V, bC, d, aE, dv, bD, bE int32
	var dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, W, dH, aF, X, bF int32
	var h, bG, dI, dJ, dK, bH, H, bI, bJ, dL, dM, aG, aH, bK, bL, bM int32
	var bN, I, bO, aI, bP, J, bQ, bR, bS, bT, bU, aJ, bV, bW, bX, dN int32
	var bY, dO, bZ, dP, dQ, l, b0, aK, dR, b1, aL, dS, K, dT, C, b2 int32
	var b3, u, b4, b5, b6, b7, dU, b8, dV, b9, dW, dX, ca, cb, cc, cd int32
	var dY, ce, dZ, d0, d1, d2, d3, d4, d5, aM, aN, cf, cg, ch, ci, cj int32
	var i, n, o, p, q, ck, cl, Y, L, Z, aa, ab, cm, cn, N, O int32
	var P, Q, co, cp, D, E, F, ac, ad, ae, cq, cr, v, w, cs, ct int32
	var cu, cv, g, cw, aO, cx, af, ag, cy, cz, x, ah, cA, cB, ai, cC int32
	var cD, aj, cE, cF, R, ak, d6, d7, d8, al, cG, cH, am, cI, cJ, an int32
	var cK, cL, ao, cM, cN, cO, S int32
	var cP, d9, ea int64
	_, _, _ = cW, d5, d8
	cQ = m.G0
	b = cQ - 144
	m.G0 = b
	cP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cP
	ap = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cR
	d9 = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ea
	if l3 == 0 {
		goto s
	}
	T = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if T < 0 {
		goto d
	}
	if T == 0 {
		goto s
	}
	aP = l1 + l2<<2
	switch l2 {
	case 0:
		goto U
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto v
	case 4:
		goto V
	default:
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = U + 49959
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = U + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = U + 18628
	cU = m.G13
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = m.Env.PyErr_Format(m, cV, U+88888, b+16)
	a = m.M
e:
	am = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if am == 0 {
		goto i
	}
	cI = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cI {
		goto i
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cJ
	if cJ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
i:
	an = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if an == 0 {
		goto j
	}
	cK = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cK {
		goto j
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cL
	if cL != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
j:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ao == 0 {
		goto k
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cM {
		goto k
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cN
	if cN != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
k:
	cO = m.G1
	Fn5010(m, cO+49865, 97, cO+1176)
	a = m.M
	S = 0
f:
	m.G0 = b + 144
	return S
d:
	al = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if al == 0 {
		goto e
	}
	cG = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cG {
		goto e
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cH
	if cH != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 4
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ak + 49959
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ak + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ak + 18628
	d6 = m.G13
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = m.Env.PyErr_Format(m, d7, ak+88888, b+48)
	a = m.M
	goto d
X:
	R = z + 2
	goto c
Y:
	R = z + 3
	goto c
g:
	c4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[95])))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	c = *(*int32)(unsafe.Add(a, uint32(b)+112))
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(c5)+72))
	if a9 == 0 {
		goto Z
	}
	c6 = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, c, a5)
	a = m.M
	j = c6
aa:
	aB = 98
	if j == 0 {
		g = aB
		goto a
	}
	ba = 0
	A = Fn5123(m, a6, a7)
	a = m.M
	if A != 0 {
		goto ab
	}
	bb = 0
	i = j
	n = bb
	o = ba
	p = bb
	q = aB
b:
	ck = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ck {
		goto w
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cl
	if cl != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	if n == 0 {
		D = o
		E = p
		F = q
		goto h
	}
	Y = 0
	L = n
	Z = o
	aa = p
	ab = q
x:
	cm = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cm {
		goto y
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cn
	if cn != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
y:
	if Y == 0 {
		D = Z
		E = aa
		F = ab
		goto h
	}
	N = Y
	O = Z
	P = aa
	Q = ab
z:
	co = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < co {
		D = O
		E = P
		F = Q
		goto h
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cp
	if cp != 0 {
		D = O
		E = P
		F = Q
		goto h
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	D = O
	E = P
	F = Q
h:
	if D == 0 {
		v = E
		w = F
		goto l
	}
	ac = D
	ad = E
	ae = F
ac:
	cq = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cq {
		v = ad
		w = ae
		goto l
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cr
	if cr != 0 {
		v = ad
		w = ae
		goto l
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	v = ad
	w = ae
l:
	if v == 0 {
		g = w
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cs {
		g = w
		goto a
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ct
	if ct != 0 {
		g = w
		goto a
	}
	cu = v
	cv = w
ad:
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
	g = cv
a:
	cw = m.G1
	Fn5010(m, cw+49865, g, cw+1176)
	a = m.M
	aO = 0
	cx = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cx == aO {
		x = aO
		goto m
	}
	af = cx
	ag = aO
ae:
	cy = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cy {
		x = ag
		goto m
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cz
	if cz != 0 {
		x = ag
		goto m
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	x = ag
m:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ah == 0 {
		goto n
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cA {
		goto n
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cB
	if cB != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
n:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ai == 0 {
		goto o
	}
	cC = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cC {
		goto o
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cD
	if cD != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
o:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aj == 0 {
		S = x
		goto f
	}
	cE = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cE {
		S = x
		goto f
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cF
	if cF != 0 {
		S = x
		goto f
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	S = x
	goto f
A:
	aY = 0
	aZ = (aY - l2) & 3
	if aZ == aY {
		aA = l2
		goto af
	}
	ay = b + 112 + l2<<2
	a0 = aZ
	az = l2
ag:
	cZ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if cZ == 0 {
		R = az
		goto c
	}
	a1 = az + 1
	a2 = a0 + -1
	if a2 != 0 {
		ay = ay + 4
		a0 = a2
		az = a1
		goto ag
	}
	aA = a1
af:
	if uint32(l2+-1) < 3 {
		goto g
	}
	y = b + 112 + aA<<2
	z = aA
ah:
	c0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if c0 == 0 {
		R = z
		goto c
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if c1 != 0 {
		goto ai
	}
	R = z + 1
	goto c
U:
	cX = m.G1
	cY = Fn5114(m, l3, aP, b+80, b+112, l2, T, cX+49959)
	a = m.M
	if cY < 0 {
		goto d
	}
	goto A
s:
	if l2 != 4 {
		goto W
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	aU = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < aU {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = aU + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = au
	av = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aV {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aV + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < aW {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = aW + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < aX {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = aX + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ax
	goto g
t:
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aT {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aT + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = at
	cS = m.G1
	cT = Fn5114(m, l3, aP, b+80, b+112, l2, T, cS+49959)
	a = m.M
	if cT < 0 {
		goto d
	}
	if 3 < uint32(l2) {
		goto g
	}
	goto A
u:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aS {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aS + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = as
	goto t
v:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aR {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aR + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ar
	goto u
V:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aQ {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aQ + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aq
	goto v
ai:
	c2 = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if c2 == 0 {
		goto X
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(y+12)))
	if c3 == 0 {
		goto Y
	}
	a3 = 4
	a4 = z + a3
	if a4 != a3 {
		y = y + 16
		z = a4
		goto ah
	}
	goto g
Z:
	c7 = m.Env.PyObject_GetAttr(m, c, a5)
	a = m.M
	j = c7
	goto aa
ab:
	r = Fn5124(m, j, A)
	a = m.M
	if r == 0 {
		i = j
		n = A
		o = ba
		p = 0
		q = aB
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bc {
		goto B
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bd
	if bd != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
	be = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < be {
		goto C
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bf
	if bf != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
C:
	c8 = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[95])))
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(c9)+76))
	if bh == 0 {
		goto ar
	}
	da = m.T0[bh].(func(*base.Module, int32, int32, int32) int32)(m, c, bg, r)
	a = m.M
	bi = da
as:
	aC = 0
	if aC <= bi {
		goto at
	}
	N = r
	O = 0
	P = aC
	Q = 98
	goto z
ar:
	db = m.Env.PyObject_SetAttr(m, c, bg, r)
	a = m.M
	bi = db
	goto as
at:
	bj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bj {
		goto D
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bk
	if bk != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
D:
	dc = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[95])))
	dd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(dd)+72))
	if bm == 0 {
		goto au
	}
	de = m.T0[bm].(func(*base.Module, int32, int32) int32)(m, c, bl)
	a = m.M
	k = de
av:
	if k != 0 {
		goto aw
	}
	g = 99
	goto a
au:
	df = m.Env.PyObject_GetAttr(m, c, bl)
	a = m.M
	k = df
	goto av
aw:
	dg = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[96])))
	dh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(dh)+72))
	if bo == 0 {
		goto ax
	}
	di = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, c, bn)
	a = m.M
	s = di
ay:
	if s != 0 {
		goto az
	}
	N = k
	O = 0
	P = aC
	Q = 99
	goto z
ax:
	dj = m.Env.PyObject_GetAttr(m, c, bn)
	a = m.M
	s = dj
	goto ay
az:
	bp = 0
	bq = Fn5125(m, k, s)
	a = m.M
	if !(bp <= bq) {
		Y = k
		L = s
		Z = bp
		aa = 0
		ab = 99
		goto x
	}
	br = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < br {
		goto E
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bs
	if bs != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
E:
	bt = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bt {
		goto F
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bu
	if bu != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
F:
	if bq == 0 {
		goto aA
	}
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[97])))
	e = Fn5006(m, dl)
	a = m.M
	if e != 0 {
		goto aB
	}
	g = 100
	goto a
G:
	cj = 0
	i = cg
	n = ch
	o = cj
	p = cj
	q = ci
	goto b
aA:
	dN = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[98])))
	dO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(dO)+72))
	if bZ == 0 {
		goto aC
	}
	dP = m.T0[bZ].(func(*base.Module, int32, int32) int32)(m, c, bY)
	a = m.M
	l = dP
aD:
	if l != 0 {
		goto aE
	}
	g = 101
	goto a
aB:
	dm = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[96])))
	dn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(dn)+72))
	if bw == 0 {
		goto aF
	}
	do = m.T0[bw].(func(*base.Module, int32, int32) int32)(m, c, bv)
	a = m.M
	t = do
aG:
	G = 100
	B = 0
	if t == B {
		cg = e
		ch = B
		ci = G
		goto G
	}
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[99])))
	f = Fn5126(m, t, dr)
	a = m.M
	if f != 0 {
		goto aH
	}
	i = e
	n = B
	o = t
	p = 0
	q = G
	goto b
aF:
	dp = m.Env.PyObject_GetAttr(m, c, bv)
	a = m.M
	t = dp
	goto aG
aH:
	bx = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bx {
		goto H
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = by
	if by != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
H:
	ds = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dt = m.G26
	if ds != dt {
		goto aI
	}
	bz = *(*int32)(unsafe.Add(a, uint32(f)))
	if bz <= 1073741823 {
		goto aJ
	}
	d = f
p:
	aE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dv = m.G10
	if aE != dv {
		goto aK
	}
	bD = *(*int32)(unsafe.Add(a, uint32(d)))
	if bD <= 1073741823 {
		goto aL
	}
	h = d
q:
	bG = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dJ
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	dK = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(h)+16))
	H = Fn5127(m, b+80, dK+34, bH<<25>>31+int32(uint32(bH)>>2)&7)
	a = m.M
	if H != 0 {
		goto aM
	}
	i = e
	n = B
	o = 0
	p = h
	q = G
	goto b
I:
	if 1073741823 < aD {
		d = V
		goto p
	}
	bC = aD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bC
	if bC != 0 {
		d = V
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	d = V
	goto p
aI:
	bB = m.Env.PyNumber_Long(m, f)
	a = m.M
	if bB != 0 {
		goto aN
	}
	i = e
	n = B
	o = 0
	p = f
	q = G
	goto b
aJ:
	bA = bz + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bA
	aD = bA
	V = f
	goto I
aN:
	du = *(*int32)(unsafe.Add(a, uint32(f)))
	aD = du
	V = bB
	goto I
J:
	if 1073741823 < aF {
		h = X
		goto q
	}
	bF = aF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bF
	if bF != 0 {
		h = X
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = X
	goto q
aK:
	dw = m.G26
	if aE != dw {
		goto aO
	}
	dx = m.G26
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+44))
	dz = m.T0[dy].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	W = dz
K:
	if W != 0 {
		goto aP
	}
	i = e
	n = B
	o = d
	p = 0
	q = G
	goto b
aL:
	bE = bD + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bE
	aF = bE
	X = d
	goto J
aO:
	dA = m.G27
	if aE == dA {
		dB = m.G27
		dC = *(*int32)(unsafe.Add(a, uint32(dB)+44))
		dD = m.T0[dC].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		W = dD
		goto K
	}
	dE = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[102])))
	dG = m.Env.PyObject_Format(m, d, dF)
	a = m.M
	W = dG
	goto K
aP:
	dH = *(*int32)(unsafe.Add(a, uint32(d)))
	aF = dH
	X = W
	goto J
aM:
	bI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bI {
		goto L
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bJ
	if bJ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
L:
	dL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dM = m.G28
	if dL == dM {
		goto aQ
	}
	I = e
	bO = b + 140
	aI = 0
	bP = -2147483647
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = H
	J = Fn5017(m, I, bO, bP)
	a = m.M
	Fn4996(m, aI)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bQ {
		goto M
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bR
	if bR != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
M:
	bS = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bS {
		goto N
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bT
	if bT != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
N:
	bU = 100
	if J == 0 {
		g = bU
		goto a
	}
	aJ = 0
	Fn5051(m, J, aJ, aJ, aJ)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bV {
		g = bU
		goto a
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bW
	bX = 100
	if bW != 0 {
		g = bX
		goto a
	}
	cu = J
	cv = bX
	goto ad
aQ:
	aG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bK {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bK + 1
aS:
	bL = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bL {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bL + 1
aT:
	bM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bM {
		goto O
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bN
	if bN != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
O:
	I = aG
	bO = b + 136
	aI = aH
	bP = 2
	goto aR
aC:
	dQ = m.Env.PyObject_GetAttr(m, c, bY)
	a = m.M
	l = dQ
	goto aD
aE:
	b0 = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(b0)+56))
	if aK == 0 {
		goto P
	}
	dR = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	if dR == 0 {
		goto P
	}
	b1 = 101
	aL = 0
	dS = m.G5
	K = m.Env.PySlice_New(m, a7, a6, dS)
	a = m.M
	if K == aL {
		aM = aL
		aN = b1
		goto r
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	C = m.T0[dT].(func(*base.Module, int32, int32) int32)(m, a8, K)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < b2 {
		goto Q
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = b3
	if b3 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
Q:
	if C == 0 {
		aM = aL
		aN = b1
		goto r
	}
	u = Fn5124(m, l, C)
	a = m.M
	if u != 0 {
		goto aU
	}
	cg = C
	ch = l
	ci = 101
	goto G
r:
	cf = 0
	Y = cf
	L = l
	Z = aM
	aa = cf
	ab = aN
	goto x
P:
	d1 = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = d1
	d2 = m.G1
	d3 = m.G13
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = m.Env.PyErr_Format(m, d4, d2+52105, b)
	a = m.M
	aM = 0
	aN = 101
	goto r
aU:
	b4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b4 {
		goto R
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b5
	if b5 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
R:
	b6 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b6 {
		goto S
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = b7
	if b7 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
S:
	dU = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[98])))
	dV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(dV)+76))
	if b9 == 0 {
		goto aV
	}
	dW = m.T0[b9].(func(*base.Module, int32, int32, int32) int32)(m, c, b8, u)
	a = m.M
	ca = dW
aW:
	cb = 0
	if cb <= ca {
		goto aX
	}
	ac = u
	ad = cb
	ae = 101
	goto ac
aV:
	dX = m.Env.PyObject_SetAttr(m, c, b8, u)
	a = m.M
	ca = dX
	goto aW
aX:
	cc = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cc {
		goto T
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cd
	if cd != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
T:
	dY = m.G5
	ce = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < ce {
		goto aY
	}
	dZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(dZ))) = ce + 1
aY:
	d0 = m.G5
	af = c
	ag = d0
	goto ae
}
func Fn6615(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cK = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cK
	d4 = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[105])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 18628
	cU = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto U
	}
	aR = x + 4318
V:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aR
	if l2 < 3 {
		goto W
	}
	aS = 4
X:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aS
	cV = m.G13
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = m.Env.PyErr_Format(m, cW, x+88888, b)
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
	Fn6328(m, cH+63674, 490, cH+2057)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aa + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aa + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aa + 18628
	d1 = m.G13
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = m.Env.PyErr_Format(m, d2, aa+88888, b+80)
	a = m.M
	goto g
b:
	cY = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(b)+152))
	k = *(*int32)(unsafe.Add(a, uint32(b)+148))
	d = *(*int32)(unsafe.Add(a, uint32(b)+144))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[106])))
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
	c0 = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[114])))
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
	c2 = m.G11
	if i == c2 {
		goto A
	}
	c3 = m.G12
	if i == c3 {
		goto A
	}
	c4 = m.G5
	if i != c4 {
		goto Z
	}
A:
	c5 = m.G11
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
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[115])))
	c8 = m.G50
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	Fn6363(m, c9, c7, 0)
	a = m.M
	e = aY
a:
	cq = m.G1
	Fn6328(m, cq+63674, e, cq+2057)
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
	cM = Fn6525(m, l3, l1+l2<<2, b+112, al, b+144, l2, ag, cL+68419, al)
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
	aR = x + 5029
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
	a3 = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[107])))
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
	a6 = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[108])))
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
	a9 = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[109])))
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
	dm = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[110])))
	as = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[111])))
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
	ds = m.G28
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
	c = Fn6326(m, z, bk, bl, bm)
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
	dt = m.G21
	if br == dt {
		goto aA
	}
	du = m.G20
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
	bT = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[112])))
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
	bZ = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[116])))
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
	do = m.G15
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = m.Env.PyErr_GivenExceptionMatches(m, be, dp)
	a = m.M
	if dq != 0 {
		goto aL
	}
	e = 495
	goto a
M:
	bf = Fn6335(m, as)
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
	dW = Fn6559(m)
	a = m.M
	if dW != 0 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = az
	dX = m.G1
	dY = m.G38
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = m.Env.PyErr_Format(m, dZ, dX+37992, b+64)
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
	dy = m.G38
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = m.Env.PyErr_Format(m, dz, dx+88972, b+32)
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
	bB = 18628
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bA + bB
	dB = m.G38
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = m.Env.PyErr_Format(m, dC, bA+37992, b+48)
	a = m.M
	q = bz
	r = c
	goto c
aU:
	bB = 89434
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
		az = dE + 18628
		aA = bM
		goto s
	}
	dG = m.G1
	t = m.T0[P].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if t == 0 {
		Q = 0
		az = dG + 89434
		aA = 1
		goto s
	}
	dH = m.G1
	F = m.T0[P].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if F == 0 {
		Q = t
		az = dH + 18628
		aA = 2
		goto s
	}
	dI = m.T0[P].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	dJ = Fn6558(m, dI, 3)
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
	b5 = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[117])))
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
func Fn6641(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dN = Fn6525(m, l3, l1+l2<<2, b+36, g, b+24, bq, aO, dM+25980, 1)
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
	bt = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[118])))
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
	Fn6328(m, bA+25785, 659, bA+2057)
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
	Fn6328(m, dK+25785, 658, dK+2057)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = ak + 25980
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ak + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ak + 18628
	dS = m.G13
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = m.Env.PyErr_Format(m, dT, ak+88888, b)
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
	dW = m.G20
	if bB == dW {
		goto ar
	}
	dX = m.G21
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
	d1 = m.G20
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
	cg = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[119])))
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
	el = m.G28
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
	Fn6328(m, dA+25785, s, dA+2057)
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
	d6 = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[110])))
	aX = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[120])))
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
	ec = m.G28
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
	Q = Fn6326(m, w, as, ar, b1)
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
	Fn6363(m, Q, b7, b7)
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
	d3 = m.G37
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = Fn6364(m, bP, d4)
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
	d8 = m.G15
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
	bW = Fn6335(m, aX)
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
	em = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[110])))
	a5 = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[120])))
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
	eo = m.G15
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = m.Env.PyErr_GivenExceptionMatches(m, cK, ep)
	a = m.M
	if eq == 0 {
		goto a5
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a4:
	cL = Fn6335(m, a5)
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
func Fn7013(m *base.Module, l0 int32) int32 {
	var a, b int32
	a = m.G5
	b = Fn7014(m, l0, a, 1)
	return b
}
func Fn7321(m *base.Module, l0 int32) int32 {
	a := m.M
	var cE, d, cF, aM, cG, cH, cI, aN, aO, J, Y, aP, aQ, aR, aS, aT int32
	var aU, Z, cJ, cK, cL, cM, aa, aV, ab, aW, cN, aX, ac, cO, aY, cP int32
	var aZ, a0, a1, a2, ad, a3, a4, ae, K, af, ag, a5, cQ, a6, a7, L int32
	var cR, N, cS, a8, ah, cT, cU, cV, a9, cW, cX, ai, cY, cZ, c0, c1 int32
	var aj, c2, c3, ba, c4, c5, k, ak, al, am, an, ao, ap, aq, ar, q int32
	var l, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, c6, c7, c8, bl, bm int32
	var bn, c9, as, da, y, at, db, bo, bp, bq, dc, dd, r, br, de, bs int32
	var z, df, dg, dh, bt, bu, bv, bw, bx, di, dj, s, by, dk, bz, A int32
	var dl, dm, dn, bA, bB, bC, bD, B, bE, bF, do, dp, dq, bG, bH, bI int32
	var bJ, h, n, i, bK, bL, O, bM, bN, bO, e, b, dr, ds, dt, du int32
	var dv, E, F, dw, P, bP, dx, Q, au, G, av, aw, ax, dy, dz, dA int32
	var dB, dC, bQ, bR, ay, bS, dD, R, bT, j, az, t, bU, g, bV, bW int32
	var aA, bX, bY, bZ, b0, b1, b2, dE, dF, b3, b4, b5, C, c, D, S int32
	var b6, b7, b8, b9, ca, cb, dG, u, T, cc, cd, dH, o, ce, dI, U int32
	var aB, H, aC, aD, aE, dJ, cf, cg, I, aF, dK, aG, ch, ci, cj, v int32
	var dL, dM, ck, aH, aI, dN, p, V, aJ, W, cl, cm, aK, w, cn, co int32
	var cp, cq, cr, dO, dP, cs, dQ, ct, cu, f, dR, dS, cv, x, dT, cw int32
	var cx, cy, cz, cA, dU, X, dV, cB, cC, dW, dX, cD, aL int32
	var dY, dZ, d0, d1, d2 int64
	_, _, _ = cN, dF, dT
	cE = m.G0
	d = cE - 240
	m.G0 = d
	cF = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[121])))
	if aM == 0 {
		goto D
	}
	if aM != l0 {
		goto E
	}
	aL = 0
m:
	m.G0 = d + 240
	return aL
D:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aN {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aN + 1
F:
	aO = m.G1
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[121]))) = l0
	J = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[122]))) = J
	Y = 0
	if J != 0 {
		goto G
	}
	e = Y
	b = 1
a:
	dr = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[121])))
	if ds == 0 {
		goto H
	}
	dt = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[122])))
	if e^1|base.B2i32(du == 0) != 0 {
		goto c
	}
	dv = m.G1
	E = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[123])))
	if F == 0 {
		goto g
	}
	dw = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[124])))
	if P < 1 {
		goto n
	}
	bP = P + -1
	dx = *(*int32)(unsafe.Add(a, uint32(F+bP<<3)+4))
	if dx < b {
		goto g
	}
	if P == 1 {
		goto n
	}
	Q = 0
	au = bP
I:
	G = int32(uint32(au-Q)>>1) + Q
	av = *(*int32)(unsafe.Add(a, uint32(F+G<<3)+4))
	if b < av {
		aw = Q
		ax = G
		goto J
	}
	if b <= av {
		ay = G
		goto K
	}
	aw = G + 1
	ax = au
J:
	if aw < ax {
		Q = aw
		au = ax
		goto I
	}
	bQ = G
	bR = av
L:
	ay = bQ + base.B2i32(bR < b)
K:
	if P <= ay {
		goto g
	}
	bS = F + ay<<3
	dD = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	if dD != b {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bT {
		f = R
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bT + 1
	f = R
b:
	dR = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[122])))
	cv = 0
	x = m.Env.PyFrame_New(m, E, f, dS, cv)
	a = m.M
	if x == cv {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = b
	dT = m.Env.PyTraceBack_Here(m, x)
	a = m.M
M:
	cw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cw {
		goto o
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cx
	if cx != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	if x == 0 {
		goto c
	}
	cy = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cy {
		goto c
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cz
	if cz != 0 {
		goto c
	}
	cA = x
N:
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
c:
	dU = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[121])))
	if X == 0 {
		goto d
	}
	dV = m.G1
	*(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[121]))) = 0
	cB = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cB {
		goto d
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cC
	if cC != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
d:
	dW = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[121])))
	if dX != 0 {
		goto O
	}
	cD = -1
P:
	aL = cD
	goto m
E:
	cG = m.G1
	cH = m.G6
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	m.Env.PyErr_SetString(m, cI, cG+84264)
	a = m.M
	aL = -1
	goto m
G:
	aP = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aP {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aP + 1
Q:
	aQ = m.G1
	aR = m.Env.PyImport_AddModuleRef(m, aQ+13360)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[125]))) = aR
	if aR == 0 {
		e = Y
		b = 1
		goto a
	}
	aS = m.G1
	aT = m.Env.PyImport_AddModuleRef(m, aS+49106)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[126]))) = aT
	if aT == 0 {
		e = Y
		b = 1
		goto a
	}
	aU = 0
	Z = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[121])))
	cK = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[125])))
	cL = m.Env.PyObject_SetAttrString(m, cJ, Z+71284, cK)
	a = m.M
	if !(aU <= cL) {
		e = aU
		b = 1
		goto a
	}
	cM = m.G7
	aa = *(*int32)(unsafe.Add(a, uint32(cM)))
	if aa&-65536 == 51314688 {
		goto R
	}
	aV = 16
	*(*int32)(unsafe.Add(a, uint32(d+aV))) = int32(uint32(aa) >> 24)
	*(*int32)(unsafe.Add(a, uint32(d+20))) = int32(uint32(aa)>>(uint(aV)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(d))) = 64424509443
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ab + 8930
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ab + 38923
	aW = d + 32
	cN = m.Env.PyOS_snprintf(m, aW, int32(200), ab+58098, d)
	a = m.M
	aX = 1
	ac = 0
	cO = m.Env.PyErr_WarnEx(m, ac, aW, aX)
	a = m.M
	if cO < ac {
		e = ac
		b = aX
		goto a
	}
R:
	aY = 0
	cP = m.G1
	aZ = m.Env.PyTuple_New(m, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[127]))) = aZ
	if aZ == 0 {
		e = aY
		b = 1
		goto a
	}
	a0 = 0
	a1 = m.G1
	a2 = m.Env.PyBytes_FromStringAndSize(m, a1+89434, a0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[128]))) = a2
	if a2 == 0 {
		e = a0
		b = 1
		goto a
	}
	ad = 0
	a3 = m.G1
	a4 = m.Env.PyUnicode_FromStringAndSize(m, a3+89434, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[129]))) = a4
	if a4 == ad {
		e = ad
		b = 1
		goto a
	}
	ae = 0
	K = ae
	af = ae
	ag = ae
S:
	a5 = m.G1
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(a5+418768+K))))
	a6 = cQ & 31
	a7 = 0
	L = m.Env.PyUnicode_DecodeUTF8(m, a5+418864+af, a6, a7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = L
	if L == a7 {
		N = L
		goto p
	}
	if uint32(ag) < 2 {
		N = L
		goto p
	}
	m.Env.PyUnicode_InternInPlace(m, d+32)
	a = m.M
	cR = *(*int32)(unsafe.Add(a, uint32(d)+32))
	N = cR
p:
	if N == 0 {
		goto q
	}
	cS = m.G1
	*(*int32)(unsafe.Add(a, uint32(cS+815316+K+24))) = N
	a8 = ag + 1
	if a8 != 22 {
		K = K + 4
		af = af + a6
		ag = a8
		goto S
	}
	ah = 24
T:
	cT = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(cT+815316+ah)))
	cV = m.Env.PyObject_Hash(m, cU)
	a = m.M
	if cV == -1 {
		goto q
	}
	a9 = ah + 4
	if a9 != 112 {
		ah = a9
		goto T
	}
	cW = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[130])))
	if cX == 0 {
		goto U
	}
	ai = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[121])))
	cZ = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[131])))
	c0 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[132])))
	c1 = m.Env.PyObject_SetAttr(m, cY, cZ, c0)
	a = m.M
	if c1 < 0 {
		goto f
	}
U:
	aj = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if aj == 0 {
		goto f
	}
	c2 = m.G1
	c3 = m.Env.PyDict_GetItemString(m, aj, c2+8930)
	a = m.M
	if c3 != 0 {
		goto V
	}
	ba = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[121])))
	c5 = m.Env.PyDict_SetItemString(m, aj, ba+8930, c4)
	a = m.M
	if c5 < 0 {
		goto f
	}
V:
	k = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[133])))
	al = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[134])))
	am = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[135])))
	an = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[136])))
	ao = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[137])))
	ap = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[138])))
	aq = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[139])))
	ar = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[140])))
	q = m.Env.PyList_New(m, int32(8))
	a = m.M
	if q == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = ak
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = al
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = am
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = an
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(l))) = ar
	bb = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bb {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bb + 1
W:
	bc = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bc {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bc + 1
X:
	bd = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bd {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bd + 1
Y:
	be = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < be {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = be + 1
Z:
	bf = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bf {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bf + 1
aa:
	bg = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bg {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bg + 1
ab:
	bh = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bh {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bh + 1
ac:
	bi = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bi {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bi + 1
ad:
	bj = 0
	bk = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[122])))
	c7 = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[141])))
	c8 = m.Env.PyDict_SetItem(m, c6, c7, q)
	a = m.M
	if c8 < bj {
		bI = q
		bJ = bj
		goto r
	}
	bl = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bl {
		goto s
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bm
	if bm != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
s:
	bn = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = c9
	as = 1
	da = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[143])))
	y = Fn7322(m, da, d+32)
	a = m.M
	if y != 0 {
		goto ae
	}
	e = as
	b = 13
	goto a
q:
	e = 0
	b = 1
	goto a
f:
	bO = 1
	e = bO
	b = bO
	goto a
e:
	bK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bK {
		goto t
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bL
	if bL != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	O = 1
	if i == 0 {
		e = O
		b = h
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bM {
		e = O
		b = h
		goto a
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bN
	if bN != 0 {
		e = O
		b = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	e = O
	b = h
	goto a
r:
	h = 1
	n = bI
	i = bJ
	goto e
ae:
	at = 0
	db = Fn7323(m, y)
	a = m.M
	if !(at <= db) {
		h = 13
		n = y
		i = at
		goto e
	}
	bo = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bo {
		goto u
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bp
	if bp != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
u:
	bq = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[143])))
	r = Fn7322(m, dd, d+32)
	a = m.M
	if r == 0 {
		e = as
		b = 14
		goto a
	}
	br = 14
	de = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[144])))
	z = Fn7324(m, r, bs)
	a = m.M
	if z == 0 {
		h = br
		n = r
		i = at
		goto e
	}
	df = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[122])))
	dh = m.Env.PyDict_SetItem(m, dg, bs, z)
	a = m.M
	if !(0 <= dh) {
		h = br
		n = r
		i = z
		goto e
	}
	bt = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bt {
		goto v
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bu
	if bu != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
v:
	bv = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bv {
		goto w
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bw
	if bw != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
w:
	bx = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[143])))
	s = Fn7322(m, dj, d+32)
	a = m.M
	if s == 0 {
		e = as
		b = 15
		goto a
	}
	by = 15
	dk = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[145])))
	A = Fn7324(m, s, bz)
	a = m.M
	if A == 0 {
		h = by
		n = s
		i = 0
		goto e
	}
	dl = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[122])))
	dn = m.Env.PyDict_SetItem(m, dm, bz, A)
	a = m.M
	if dn < 0 {
		h = by
		n = s
		i = A
		goto e
	}
	bA = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bA {
		goto x
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bB
	if bB != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
x:
	bC = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bC {
		goto y
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bD
	if bD != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
y:
	B = m.Env.PyDict_New(m)
	a = m.M
	if B == 0 {
		goto f
	}
	bE = 0
	bF = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[122])))
	dp = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[146])))
	dq = m.Env.PyDict_SetItem(m, do, dp, B)
	a = m.M
	if dq < bE {
		bI = B
		bJ = bE
		goto r
	}
	bG = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bG {
		goto d
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bH
	if bH != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto d
g:
	j = *(*int32)(unsafe.Add(a, uint32(E)+88))
	az = 0
	*(*int32)(unsafe.Add(a, uint32(E)+88)) = az
	if j == az {
		goto af
	}
	t = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bU {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bU + 1
ag:
	g = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if g == 0 {
		goto z
	}
	bV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bV {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bV + 1
z:
	bW = m.G1
	aA = m.Env.PyCode_NewEmpty(m, bW+837, bW+8925, b)
	a = m.M
	if aA != 0 {
		goto ah
	}
	bX = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bX {
		goto A
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bY
	if bY != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
A:
	bZ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bZ {
		goto B
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b0
	if b0 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
	if g == 0 {
		goto c
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b1 {
		goto c
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b2
	if b2 == 0 {
		cA = g
		goto N
	}
	goto c
n:
	dC = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bQ = 0
	bR = dC
	goto L
H:
	dy = m.Env.PyErr_Occurred(m)
	a = m.M
	if dy != 0 {
		goto d
	}
	dz = m.G1
	dA = m.G3
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	m.Env.PyErr_SetString(m, dB, dz+8925)
	a = m.M
	goto d
h:
	S = *(*int32)(unsafe.Add(a, uint32(E)+88))
	*(*int32)(unsafe.Add(a, uint32(E)+88)) = j
	if S == 0 {
		goto i
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b6 {
		goto i
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b7
	if b7 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
i:
	if D == 0 {
		goto j
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b8 {
		goto j
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = b9
	if b9 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
j:
	if C == 0 {
		goto k
	}
	ca = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ca {
		goto k
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cb
	if cb != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
k:
	dG = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[123])))
	if u != 0 {
		goto ai
	}
	T = m.Env.PyMem_Malloc(m, int32(512))
	a = m.M
	if T == 0 {
		f = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(T))) = c
	cc = m.G1
	*(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[123]))) = T
	*(*int64)(unsafe.Add(a, uint32(cc)+uint32(_consts[124]))) = 274877906945
	cd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cd {
		f = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cd + 1
	f = c
	goto b
af:
	b3 = 0
	b4 = m.G1
	b5 = m.Env.PyCode_NewEmpty(m, b4+837, b4+8925, b)
	a = m.M
	if b5 == b3 {
		goto c
	}
	C = b3
	c = b5
	D = az
	goto h
ah:
	dE = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if dE == g {
		C = g
		c = aA
		D = t
		goto h
	}
	dF = m.Env.PyException_SetTraceback(m, j, g)
	a = m.M
	C = g
	c = aA
	D = t
	goto h
ai:
	dH = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[124])))
	if o < 1 {
		goto C
	}
	ce = o + -1
	dI = *(*int32)(unsafe.Add(a, uint32(u+ce<<3)+4))
	if dI < b {
		v = o
		goto l
	}
	if o == 1 {
		goto C
	}
	U = 0
	aB = ce
aj:
	H = int32(uint32(aB-U)>>1) + U
	aC = *(*int32)(unsafe.Add(a, uint32(u+H<<3)+4))
	if b < aC {
		aD = U
		aE = H
		goto ak
	}
	if b <= aC {
		I = H
		goto al
	}
	aD = H + 1
	aE = aB
ak:
	if aD < aE {
		U = aD
		aB = aE
		goto aj
	}
	cf = H
	cg = aC
am:
	I = cf + base.B2i32(cg < b)
al:
	if o <= I {
		v = I
		goto l
	}
	aF = u + I<<3
	dK = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	if dK != b {
		v = I
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = c
	ch = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ch {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ch + 1
an:
	ci = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ci {
		f = c
		goto b
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = cj
	if cj != 0 {
		f = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	f = c
	goto b
l:
	dL = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[147])))
	if o != dM {
		p = o
		V = u
		goto ao
	}
	ck = o + 64
	aH = m.Env.PyMem_Realloc(m, u, ck<<3)
	a = m.M
	if aH == 0 {
		f = c
		goto b
	}
	aI = m.G1
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[147]))) = ck
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[123]))) = aH
	dN = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[124])))
	p = dN
	V = aH
ao:
	if p <= v {
		cs = p
		goto ap
	}
	aJ = (p - v) & 3
	if aJ == 0 {
		aK = p
		goto aq
	}
	W = p<<3 + V + -8
	cl = aJ
ar:
	dY = *(*int64)(unsafe.Add(a, uint32(W)))
	*(*int64)(unsafe.Add(a, uint32(W+8))) = dY
	cm = cl + -1
	if cm != 0 {
		W = W + -8
		cl = cm
		goto ar
	}
	aK = p - aJ
aq:
	if 4294967292 < uint32(v-p) {
		goto as
	}
	w = aK<<3 + V + -32
	cn = aK
at:
	co = w + 24
	dZ = *(*int64)(unsafe.Add(a, uint32(co)))
	*(*int64)(unsafe.Add(a, uint32(w+32))) = dZ
	cp = w + 16
	d0 = *(*int64)(unsafe.Add(a, uint32(cp)))
	cq = w + 8
	d1 = *(*int64)(unsafe.Add(a, uint32(cq)))
	*(*int64)(unsafe.Add(a, uint32(cp))) = d1
	*(*int64)(unsafe.Add(a, uint32(co))) = d0
	d2 = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(cq))) = d2
	cr = cn + -4
	if v < cr {
		w = w + -32
		cn = cr
		goto at
	}
as:
	dO = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[124])))
	cs = dP
ap:
	dQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[124]))) = cs + 1
	ct = V + v<<3
	*(*int32)(unsafe.Add(a, uint32(ct))) = c
	*(*int32)(unsafe.Add(a, uint32(ct)+4)) = b
	cu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cu {
		f = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cu + 1
	f = c
	goto b
C:
	dJ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cf = 0
	cg = dJ
	goto am
O:
	cD = 0
	goto P
}
func Fn7421(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bW, b, av, bX, D, aw, Y, ax, Z, ay, bY, bZ, aa, az, ab, aA int32
	var E, b0, b1, b2, b3, b4, aB, ac, ad, aC, b5, aD, aE, ae, q, r int32
	var b6, b7, b8, b9, aF, F, s, e, t, ca, af, l, cb, aG, ag, aH int32
	var ah, aI, cc, G, n, o, cd, aJ, ce, aK, cf, cg, f, aL, ch, ci int32
	var cj, ck, cl, cm, ai, aj, cn, ak, h, co, aM, cp, aN, cq, cr, aO int32
	var cs, ct, cu, cv, al, x, aP, aQ, aR, aS, aT, H, aU, aV, aW, aX int32
	var aY, aZ, u, am, cw, cx, cy, cz, a0, c, a1, y, cA, a2, cB, a3 int32
	var cC, cD, i, a4, a5, cE, cF, j, cG, a6, cH, a7, cI, cJ, d, a8 int32
	var a9, cK, cL, cM, cN, cO, cP, cQ, z, ba, bb, bc, an, cR, ao, bd int32
	var be, k, ap, cS, cT, aq, bf, bg, bh, bi, ar, bj, bk, bl, bm, as int32
	var bn, bo, cU, cV, cW, bp, bq, p, at, cX, cY, cZ, c0, c1, br, au int32
	var c2, bs, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, I, v, de int32
	var df, A, bt, bu, J, dg, bv, bw, w, dh, di, dj, K, L, dk, dl int32
	var dm, bx, by, dn, do, dp, dq, dr, ds, bz, N, bA, bB, O, bC, bD int32
	var P, bE, bF, Q, bG, bH, R, bI, bJ, S, bK, bL, bM, g, T, bN int32
	var bO, U, bP, bQ, B, V, dt, du, dv, W, bR, bS, X, bT, bU, bV int32
	var C int32
	var dw int64
	_, _ = b2, dv
	bW = m.G0
	b = bW - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	av = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bX
	dw = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dw
	if l3 == 0 {
		goto u
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto f
	}
	if D == 0 {
		goto u
	}
	aw = l1 + l2<<2
	switch l2 {
	case 0:
		goto O
	case 1:
		goto v
	case 2:
		goto P
	default:
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 12635
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 18628
	b0 = m.G13
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, E+88888, b)
	a = m.M
g:
	X = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if X == 0 {
		goto k
	}
	bT = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bT {
		goto k
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bU
	if bU != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
k:
	bV = m.G1
	Fn7350(m, bV+12625, 243, bV+2462)
	a = m.M
	C = 0
h:
	m.G0 = b + 128
	return C
f:
	W = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if W == 0 {
		goto g
	}
	bR = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bR {
		goto g
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bS
	if bS != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	goto g
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V + 12635
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = V + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = V + 18628
	dt = m.G13
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = m.Env.PyErr_Format(m, du, V+88888, b+32)
	a = m.M
	goto f
R:
	B = q + 2
	goto b
S:
	B = q + 3
	goto b
i:
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	t = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(t)+92))
	af = ca
T:
	l = *(*int32)(unsafe.Add(a, uint32(af)))
	if l == 0 {
		goto U
	}
	cb = m.G5
	if l != cb {
		goto V
	}
U:
	aG = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if aG != 0 {
		af = aG
		goto T
	}
	ag = 0
	G = ag
	n = ag
	o = ag
W:
	cd = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[150])))
	ce = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(ce)+72))
	if aK == 0 {
		goto X
	}
	cf = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, s, aJ)
	a = m.M
	f = cf
Y:
	aL = 0
	if f == aL {
		u = aL
		goto c
	}
	ch = m.G5
	if F != ch {
		goto Z
	}
	ci = m.G1
	cj = m.G13
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	m.Env.PyErr_SetString(m, ck, ci+48097)
	a = m.M
	u = 0
c:
	Fn7327(m, f)
	a = m.M
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = am
	Fn7327(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = am
	cw = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn7327(m, cw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = am
	cx = m.G46
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = Fn7413(m, t, cy)
	a = m.M
	if cz != 0 {
		goto aa
	}
	bz = 245
ab:
	Fn7416(m, t, n, G, o)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if N == 0 {
		goto l
	}
	bA = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bA {
		goto l
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bB
	if bB != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
l:
	O = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if O == 0 {
		goto m
	}
	bC = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bC {
		goto m
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bD
	if bD != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
m:
	P = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if P == 0 {
		goto n
	}
	bE = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bE {
		goto n
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bF
	if bF != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
n:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if Q == 0 {
		goto o
	}
	bG = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bG {
		goto o
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bH
	if bH != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
o:
	R = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if R == 0 {
		goto p
	}
	bI = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bI {
		goto p
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bJ
	if bJ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if S == 0 {
		goto q
	}
	bK = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bK {
		goto q
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bL
	if bL != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
q:
	bM = m.G1
	Fn7350(m, bM+12625, bz, bM+2462)
	a = m.M
	g = 0
d:
	T = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if T == 0 {
		goto r
	}
	bN = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bN {
		goto r
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bO
	if bO != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
r:
	U = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if U == 0 {
		C = g
		goto h
	}
	bP = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bP {
		C = g
		goto h
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bQ
	if bQ != 0 {
		C = g
		goto h
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	C = g
	goto h
w:
	aB = (2 - l2) & 3
	if aB == 0 {
		ae = l2
		goto ac
	}
	ac = l2
	ad = b + 72 + l2<<2
	aC = aB
ad:
	b5 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if b5 == 0 {
		B = ac
		goto b
	}
	aD = ac + 1
	aE = aC + -1
	if aE != 0 {
		ac = aD
		ad = ad + 4
		aC = aE
		goto ad
	}
	ae = aD
ac:
	if uint32(l2+1) < 3 {
		goto i
	}
	q = ae
	r = b + 72 + ae<<2
ae:
	b6 = *(*int32)(unsafe.Add(a, uint32(r)))
	if b6 == 0 {
		B = q
		goto b
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if b7 != 0 {
		goto af
	}
	B = q + 1
	goto b
O:
	b3 = m.G1
	b4 = Fn7406(m, l3, aw, b+56, b+72, l2, D, b3+12635)
	a = m.M
	if b4 < 0 {
		goto f
	}
	goto w
u:
	if l2 != 2 {
		goto Q
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < az {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = az + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aA {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aA + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ab
	goto i
v:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ay {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ay + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Z
	bY = m.G1
	bZ = Fn7406(m, l3, aw, b+56, b+72, l2, D, bY+12635)
	a = m.M
	if bZ < 0 {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto w
P:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ax {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ax + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Y
	goto v
af:
	b8 = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if b8 == 0 {
		goto R
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if b9 == 0 {
		goto S
	}
	aF = q + 4
	if aF != 2 {
		q = aF
		r = r + 16
		goto ae
	}
	goto i
V:
	aH = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aH {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aH + 1
ak:
	ah = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aI {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aI + 1
al:
	cc = m.Env.PyException_GetTraceback(m, l)
	a = m.M
	G = l
	n = ah
	o = cc
	goto W
X:
	cg = m.Env.PyObject_GetAttr(m, s, aJ)
	a = m.M
	f = cg
	goto Y
Z:
	cl = *(*int32)(unsafe.Add(a, uint32(F)+4))
	cm = m.G9
	if cl != cm {
		goto am
	}
	ai = m.Env.PyDict_Copy(m, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ai
	if ai != 0 {
		h = ai
		goto x
	}
	u = 0
	goto c
x:
	co = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[151])))
	cp = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(cp)+64))
	if aN == 0 {
		goto an
	}
	cq = m.G1
	cr = m.Env.Py_EnterRecursiveCall(m, cq+9520)
	a = m.M
	if cr != 0 {
		goto y
	}
	aO = m.T0[aN].(func(*base.Module, int32, int32, int32) int32)(m, f, aM, h)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aO != 0 {
		x = aO
		goto z
	}
	cs = m.Env.PyErr_Occurred(m)
	a = m.M
	if cs != 0 {
		goto y
	}
	ct = m.G1
	cu = m.G16
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	m.Env.PyErr_SetString(m, cv, ct+36487)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	u = h
	goto c
am:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aj
	cn = m.G9
	ak = Fn7342(m, cn, b+60, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ak
	if ak == aj {
		u = aj
		goto c
	}
	h = ak
	goto x
z:
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aP {
		goto A
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ
	if aQ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	aR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aR {
		goto B
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aS
	if aS != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
B:
	aT = *(*int32)(unsafe.Add(a, uint32(t)+92))
	H = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = G
	if H == 0 {
		goto s
	}
	aU = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aU {
		goto s
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aV
	if aV != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
s:
	if n == 0 {
		goto t
	}
	aW = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aW {
		goto t
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aX
	if aX != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	if o == 0 {
		g = x
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aY {
		g = x
		goto d
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aZ
	if aZ != 0 {
		g = x
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = x
	goto d
an:
	al = m.Env.PyObject_Call(m, f, aM, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = al
	if al != 0 {
		x = al
		goto z
	}
	u = h
	goto c
aa:
	a0 = m.G1
	Fn7350(m, a0+12625, 245, a0+2462)
	a = m.M
	Fn7422(m, t, b+116, b+120, b+124)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+120))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a1 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a1 + 1
ao:
	y = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn7412(m, y, b+112, b+108, b+104)
	a = m.M
	cA = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[150])))
	cB = *(*int32)(unsafe.Add(a, uint32(s)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(cB)+72))
	if a3 == 0 {
		goto ap
	}
	cC = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, s, a2)
	a = m.M
	i = cC
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = i
	a4 = 0
	if i == a4 {
		p = a4
		goto a
	}
	a5 = 0
	cE = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[152])))
	j = Fn7338(m, cF)
	a = m.M
	if j == a5 {
		p = a5
		goto a
	}
	cG = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[153])))
	cH = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(cH)+72))
	if a7 == 0 {
		goto ar
	}
	cI = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, j, a6)
	a = m.M
	d = cI
as:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	if d != 0 {
		goto at
	}
	p = j
a:
	Fn7327(m, i)
	a = m.M
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = at
	cX = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Fn7327(m, cX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = at
	Fn7327(m, p)
	a = m.M
	cY = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn7327(m, cY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = at
	cZ = m.G46
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = Fn7413(m, y, c0)
	a = m.M
	if c1 != 0 {
		goto au
	}
	w = 248
e:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+112))
	di = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dj = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn7416(m, y, dh, di, dj)
	a = m.M
	K = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = L
	dk = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn7327(m, dk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = L
	dl = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Fn7327(m, dl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = L
	dm = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn7327(m, dm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = L
	Fn7424(m, K, b+88, b+84, b+80)
	a = m.M
	Fn7422(m, K, b+104, b+108, b+112)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bx {
		goto C
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = by
	if by != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	dn = *(*int32)(unsafe.Add(a, uint32(b)+88))
	do = *(*int32)(unsafe.Add(a, uint32(b)+84))
	dp = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn7416(m, K, dn, do, dp)
	a = m.M
	dq = *(*int32)(unsafe.Add(a, uint32(b)+104))
	dr = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ds = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn7415(m, K, dq, dr, ds)
	a = m.M
	bz = w
	goto ab
ap:
	cD = m.Env.PyObject_GetAttr(m, s, a2)
	a = m.M
	i = cD
	goto aq
ar:
	cJ = m.Env.PyObject_GetAttr(m, j, a6)
	a = m.M
	d = cJ
	goto as
at:
	a8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a8 {
		goto D
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a9
	if a9 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
D:
	cK = m.G5
	if d == cK {
		cL = m.G1
		cM = m.G13
		cN = *(*int32)(unsafe.Add(a, uint32(cM)))
		m.Env.PyErr_SetString(m, cN, cL+48097)
		a = m.M
		p = 0
		goto a
	}
	cO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cP = m.G9
	if cO != cP {
		goto av
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if cQ != 1 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	k = d
j:
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ap
	cS = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[151])))
	aq = Fn7402(m, i, cT, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aq
	if aq == ap {
		p = ap
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bf {
		goto E
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bg
	if bg != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	bh = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bh {
		goto F
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bi
	if bi != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
F:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bj = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bj {
		goto G
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = bk
	if bk != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
G:
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bl {
		goto H
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bm
	if bm != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
H:
	as = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bn = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bn {
		goto I
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = bo
	if bo != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
I:
	cU = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cV = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cW = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn7416(m, y, cU, cV, cW)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bp {
		goto J
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bq
	if bq != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
J:
	Fn7416(m, t, n, G, o)
	a = m.M
	g = aq
	goto d
av:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = an
	cR = m.G9
	ao = Fn7342(m, cR, b+60, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ao
	if ao == an {
		p = an
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bd {
		goto K
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = be
	if be != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
K:
	k = ao
	goto j
aw:
	z = m.Env.PyDict_Copy(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = z
	ba = 0
	if z == ba {
		p = ba
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(d)))
	if !(bb <= 1073741823) {
		k = z
		goto j
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bc
	if bc != 0 {
		k = z
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = z
	goto j
au:
	br = m.G1
	Fn7350(m, br+12625, 248, br+2462)
	a = m.M
	Fn7422(m, y, b+92, b+96, b+100)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c2 = m.G10
	if au != c2 {
		goto ax
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bs {
		v = c
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bs + 1
	v = c
L:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	de = m.G4
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	A = Fn7342(m, df, b+60, -2147483647)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bt {
		goto M
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bu
	if bu != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
M:
	J = 250
	if A == 0 {
		w = J
		goto e
	}
	dg = m.G5
	Fn7423(m, A, dg)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bv {
		w = J
		goto e
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bw
	if bw != 0 {
		w = J
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	w = J
	goto e
ax:
	c3 = m.G26
	if au != c3 {
		goto ay
	}
	c4 = m.G26
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+44))
	c6 = m.T0[c5].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	I = c6
N:
	if I != 0 {
		v = I
		goto L
	}
	w = 250
	goto e
ay:
	c7 = m.G27
	if au == c7 {
		c8 = m.G27
		c9 = *(*int32)(unsafe.Add(a, uint32(c8)+44))
		da = m.T0[c9].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		I = da
		goto N
	}
	db = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[154])))
	dd = m.Env.PyObject_Format(m, c, dc)
	a = m.M
	I = dd
	goto N
}
func Fn7906(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var am, cF, b, aL, an, ao, aM, ap, aN, aq, aO, ar, cG, cH, aP, cI int32
	var aQ, cJ, aR, S, cK, as, cL, T, aS, at, au, aT, av, aU, cM, aV int32
	var cN, aW, I, cO, aX, aY, cP, cQ, cR, f, q, j, aZ, c, a0, cS int32
	var U, cT, cU, cV, a1, g, a2, a3, a4, cW, cX, a5, a6, a7, a8, a9 int32
	var V, cY, ba, cZ, aw, W, X, Y, bb, e, Z, J, r, l, c0, c1 int32
	var bc, c2, ax, bd, ay, be, az, bf, aA, bg, bh, c3, c4, c5, bi, bj int32
	var d, aB, bk, bl, bm, bn, c6, c7, n, bo, bp, c8, c9, da, db, bq int32
	var br, bs, bt, K, bu, bv, bw, dc, dd, de, F, bx, by, df, dg, dh int32
	var di, dj, bz, h, bA, bB, bC, dk, dl, bD, bE, bF, aa, dm, bG, dn int32
	var aC, bH, bI, bJ, bK, k, bL, aD, o, s, do, dp, bM, dq, aE, bN int32
	var aF, bO, bP, aG, aH, bQ, bR, dr, ds, dt, bS, bT, i, aI, bU, bV int32
	var bW, du, dv, L, N, bX, bY, aJ, aK, bZ, b0, ab, t, ac, z, p int32
	var b1, b2, b3, b4, b5, dw, dx, dy, dz, b6, b7, b8, b9, O, ca, cb int32
	var cc, dA, dB, dC, G, cd, ce, dD, dE, cf, cg, H, dF, dG, ch, ad int32
	var ae, A, B, u, C, ci, cj, v, w, x, ck, cl, D, E, cm, P int32
	var Q, cn, co, cp, cq, y, af, cr, cs, ag, ct, cu, ah, cv, cw, cx int32
	var ai, dH, dI, dJ, aj, cy, cz, ak, cA, cB, al, cC, cD, cE, R int32
	var dK, dL int64
	_, _, _ = cO, cR, dJ
	am = 0
	cF = m.G0
	b = cF - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	aL = m.G1
	dK = *(*int64)(unsafe.Add(a, uint32(aL)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(aL)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dL
	if l3 == am {
		goto v
	}
	an = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if an < 0 {
		goto l
	}
	if an == 0 {
		goto v
	}
	switch l2 {
	case 0:
		goto w
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		goto ac
	default:
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = I + 6661
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I + 18628
	cO = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto ae
	}
	aX = I + 4318
af:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aX
	if l2 < 2 {
		goto ag
	}
	aY = 3
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aY
	cP = m.G13
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = m.Env.PyErr_Format(m, cQ, I+88888, b)
	a = m.M
f:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ak == 0 {
		goto m
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cA {
		goto m
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cB
	if cB != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
m:
	al = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if al == 0 {
		goto n
	}
	cC = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cC {
		goto n
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cD
	if cD != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
n:
	cE = m.G1
	Fn7766(m, cE+6652, 447, cE+1722)
	a = m.M
	R = 0
g:
	m.G0 = b + 96
	return R
l:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aj == 0 {
		goto f
	}
	cy = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cy {
		goto f
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cz
	if cz != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	goto f
z:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = cx
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ai = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ai + 6661
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ai + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ai + 18628
	dH = m.G13
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = m.Env.PyErr_Format(m, dI, ai+88888, b+32)
	a = m.M
	goto l
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	j = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aZ = 0
	c = m.Env.PyList_New(m, aZ)
	a = m.M
	if c != 0 {
		goto ai
	}
	a0 = m.G1
	Fn7766(m, a0+6652, 455, a0+1722)
	a = m.M
	y = aZ
h:
	af = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if af == 0 {
		goto o
	}
	cr = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cr {
		goto o
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cs
	if cs != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
o:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ag == 0 {
		goto p
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ct {
		goto p
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cu
	if cu != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
p:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ah == 0 {
		R = y
		goto g
	}
	cv = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cv {
		R = y
		goto g
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cw
	if cw != 0 {
		R = y
		goto g
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	R = y
	goto g
v:
	switch l2 + -2 {
	case 0:
		at = am
		goto A
	case 1:
		goto aj
	default:
		goto ad
	}
w:
	ar = 0
	cG = m.G1
	cH = Fn7840(m, l3, l1+l2<<2, b+64, ar, b+80, l2, an, cG+6661, ar)
	a = m.M
	if cH < ar {
		goto l
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aP != 0 {
		S = aP
		goto ak
	}
	cI = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < aQ {
		goto al
	}
	cJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cJ))) = aQ + 1
al:
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aR
	S = aR
ak:
	if 1 < uint32(l2) {
		f = S
		goto d
	}
	cK = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if cK == 0 {
		cx = l2
		goto z
	}
	as = l2 + 1
	if as == 2 {
		f = S
		goto d
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b+80+as<<2)))
	if cL == 0 {
		cx = as
		goto z
	}
	f = S
	goto d
x:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	aO = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aO {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aO + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aq
	goto w
y:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aN {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aN + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ap
	goto x
ac:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aM {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aM + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ao
	goto y
A:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < aT {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = aT + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = au
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	aU = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aU {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aU + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = av
	if at != 0 {
		f = at
		goto d
	}
	cM = m.G5
	aV = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < aV {
		goto ar
	}
	cN = m.G5
	*(*int32)(unsafe.Add(a, uint32(cN))) = aV + 1
ar:
	aW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aW
	f = aW
	goto d
aj:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aS {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aS + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = T
	at = T
	goto A
ae:
	aX = I + 5029
	goto af
ag:
	aY = 2
	goto ah
ai:
	cS = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if f != cS {
		goto at
	}
	if 1073741823 < U {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = U + 1
au:
	cT = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cT
	cU = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	a1 = 0
	g = m.Env.PyObject_VectorcallMethod(m, cV, b+64, int32(-2147483646), a1)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a2 {
		goto B
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a3
	if a3 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
	if g != 0 {
		goto av
	}
	D = a1
	E = 460
a:
	cm = m.G1
	Fn7766(m, cm+6652, E, cm+1722)
	a = m.M
	P = 0
	Q = D
aw:
	cn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cn {
		goto C
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = co
	if co != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	if Q == 0 {
		y = P
		goto h
	}
	cp = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cp {
		y = P
		goto h
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cq
	if cq != 0 {
		y = P
		goto h
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	y = P
	goto h
b:
	ck = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ck {
		D = w
		E = x
		goto a
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cl
	if cl != 0 {
		D = w
		E = x
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	D = w
	E = x
	goto a
c:
	ci = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ci {
		goto D
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cj
	if cj != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
D:
	if A == 0 {
		D = B
		E = C
		goto a
	}
	v = A
	w = B
	x = C
	goto b
i:
	A = 0
	B = ad
	u = k
	C = ae
	goto c
e:
	dF = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[158])))
	ch = m.Env.PyUnicode_Join(m, dG, c)
	a = m.M
	if ch != 0 {
		P = ch
		Q = H
		goto aw
	}
	D = H
	E = 469
	goto a
E:
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
	H = cg
	goto e
at:
	if 1073741823 < U {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = U + 1
ax:
	dh = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dh
	di = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	bz = 0
	h = m.Env.PyObject_VectorcallMethod(m, dj, b+64, int32(-2147483646), bz)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bA {
		goto F
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bB
	if bB != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	if h != 0 {
		goto ay
	}
	D = bz
	E = 465
	goto a
av:
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cW = m.G20
	if a4 == cW {
		goto az
	}
	cX = m.G21
	if a4 != cX {
		goto aA
	}
az:
	a5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if a5 <= 1073741823 {
		goto aB
	}
	e = g
	Z = 0
	J = 0
q:
	r = Z
	l = 0
G:
	if J != 0 {
		goto aC
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c1 = m.G20
	bc = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if c0 != c1 {
		goto aD
	}
	if bc <= r {
		goto j
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(c2+r<<2)))
	bd = *(*int32)(unsafe.Add(a, uint32(ax)))
	if bd < 1073741824 {
		az = ax
		bf = bd
		goto H
	}
	aA = ax
I:
	d = aA
	aB = r + 1
aE:
	if l == 0 {
		goto r
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bk {
		goto r
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bl
	if bl != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
r:
	bm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bm {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bm + 1
aF:
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bn
	c6 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	n = m.Env.PyObject_VectorcallMethod(m, c7, b+64, int32(-2147483647), bn)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bo {
		goto J
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bp
	if bp != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
J:
	if n != 0 {
		goto aG
	}
	v = e
	w = d
	x = 461
	goto b
K:
	if 1073741823 < aw {
		e = W
		Z = X
		J = Y
		goto q
	}
	bb = aw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bb
	if bb != 0 {
		e = W
		Z = X
		J = Y
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	e = W
	Z = X
	J = Y
	goto q
aA:
	a8 = 460
	a9 = 0
	V = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if V != 0 {
		goto aH
	}
	A = 0
	B = a9
	u = g
	C = a8
	goto c
aB:
	a6 = a5 + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = a6
	a7 = 0
	aw = a6
	W = g
	X = a7
	Y = a7
	goto K
aH:
	cY = *(*int32)(unsafe.Add(a, uint32(V)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(cY)+112))
	if ba == 0 {
		A = V
		B = a9
		u = g
		C = a8
		goto c
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(g)))
	aw = cZ
	W = V
	X = -1
	Y = ba
	goto K
aI:
	v = e
	w = d
	x = 463
	goto b
j:
	bi = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bi {
		H = l
		goto e
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bj
	if bj == 0 {
		cf = e
		cg = l
		goto E
	}
	H = l
	goto e
aC:
	bg = m.T0[J].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if bg != 0 {
		d = bg
		aB = r
		goto aE
	}
	bh = m.Env.PyErr_Occurred(m)
	a = m.M
	if bh == 0 {
		goto j
	}
	c3 = m.G37
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = Fn7786(m, bh, c4)
	a = m.M
	if c5 != 0 {
		goto aJ
	}
	v = e
	w = l
	x = 460
	goto b
H:
	*(*int32)(unsafe.Add(a, uint32(az))) = bf + 1
	aA = az
	goto I
aD:
	if bc <= r {
		goto j
	}
	ay = *(*int32)(unsafe.Add(a, uint32(e+16+r<<2)))
	be = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < be {
		aA = ay
		goto I
	}
	az = ay
	bf = be
	goto H
aJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
aG:
	c8 = m.G11
	if n == c8 {
		goto L
	}
	c9 = m.G12
	if n == c9 {
		goto L
	}
	da = m.G5
	if n != da {
		goto aK
	}
L:
	db = m.G11
	br = base.B2i32(n == db)
aL:
	bs = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bs {
		goto M
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bt
	if bt != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
M:
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if br == 0 {
		goto aM
	}
	F = K
N:
	bx = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if bx <= F {
		goto O
	}
	if F <= bx>>1 {
		goto O
	}
	by = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < by {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = by + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F + 1
	df = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(df+F<<2))) = d
	r = aB
	l = d
	goto G
aK:
	bq = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if 0 <= bq {
		br = bq
		goto aL
	}
	A = e
	B = d
	u = n
	C = 461
	goto c
aM:
	bu = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if bu <= K {
		goto P
	}
	if K <= bu>>1 {
		goto P
	}
	bv = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bv {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bv + 1
aO:
	bw = K + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bw
	dc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(dc+K<<2))) = q
	F = bw
	goto N
P:
	dd = m.Env.PyList_Append(m, c, q)
	a = m.M
	if dd == -1 {
		v = e
		w = d
		x = 462
		goto b
	}
	de = *(*int32)(unsafe.Add(a, uint32(c)+8))
	F = de
	goto N
O:
	dg = m.Env.PyList_Append(m, c, d)
	a = m.M
	if dg != -1 {
		r = aB
		l = d
		goto G
	}
	goto aI
ay:
	bC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dk = m.G20
	if bC == dk {
		goto aP
	}
	dl = m.G21
	if bC != dl {
		goto aQ
	}
aP:
	bD = *(*int32)(unsafe.Add(a, uint32(h)))
	if bD <= 1073741823 {
		goto aR
	}
	k = h
	bL = 0
	aD = 0
aS:
	o = 0
	s = bL
Q:
	if aD != 0 {
		goto aT
	}
	do = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dp = m.G20
	bM = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if do != dp {
		goto aU
	}
	if bM <= s {
		goto k
	}
	dq = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(dq+s<<2)))
	bN = *(*int32)(unsafe.Add(a, uint32(aE)))
	if bN < 1073741824 {
		bP = bN
		aG = aE
		goto R
	}
	aH = aE
S:
	i = aH
	aI = s + 1
aV:
	if o == 0 {
		goto s
	}
	bU = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bU {
		goto s
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bV
	if bV != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
s:
	bW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bW {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bW + 1
aW:
	du = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dv = m.G28
	if du == dv {
		goto aX
	}
	ab = -2147483647
	t = 0
	ac = b + 68
	z = f
t:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	p = Fn7762(m, z, ac, ab)
	a = m.M
	if t == 0 {
		goto u
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b1 {
		goto u
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b2
	if b2 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
u:
	b3 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b3 {
		goto T
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b4
	if b4 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
T:
	b5 = 466
	if p != 0 {
		goto aY
	}
	ad = i
	ae = b5
	goto i
U:
	if 1073741823 < aC {
		goto V
	}
	bK = aC + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bK
	if bK != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
V:
	k = bH
	bL = bI
	aD = bJ
	goto aS
aQ:
	aa = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if aa != 0 {
		goto aZ
	}
	v = h
	w = 0
	x = 465
	goto b
aR:
	bE = bD + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = bE
	bF = 0
	aC = bE
	bH = h
	bI = bF
	bJ = bF
	goto U
aZ:
	dm = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(dm)+112))
	if bG == 0 {
		A = h
		B = 0
		u = aa
		C = 465
		goto c
	}
	dn = *(*int32)(unsafe.Add(a, uint32(h)))
	aC = dn
	bH = aa
	bI = -1
	bJ = bG
	goto U
W:
	ad = i
	ae = 468
	goto i
k:
	bS = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bS {
		H = o
		goto e
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bT
	if bT != 0 {
		H = o
		goto e
	}
	cf = k
	cg = o
	goto E
aT:
	bQ = m.T0[aD].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if bQ != 0 {
		i = bQ
		aI = s
		goto aV
	}
	bR = m.Env.PyErr_Occurred(m)
	a = m.M
	if bR == 0 {
		goto k
	}
	dr = m.G37
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = Fn7786(m, bR, ds)
	a = m.M
	if dt != 0 {
		goto a0
	}
	ad = o
	ae = 465
	goto i
R:
	*(*int32)(unsafe.Add(a, uint32(aG))) = bP + 1
	aH = aG
	goto S
aU:
	if bM <= s {
		goto k
	}
	aF = *(*int32)(unsafe.Add(a, uint32(k+16+s<<2)))
	bO = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bO {
		aH = aF
		goto S
	}
	bP = bO
	aG = aF
	goto R
a0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
aX:
	L = *(*int32)(unsafe.Add(a, uint32(f)+8))
	N = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bX {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bX + 1
a1:
	bY = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bY {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bY + 1
a2:
	aJ = 2
	aK = b + 64
	bZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bZ {
		ab = aJ
		t = N
		ac = aK
		z = L
		goto t
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b0
	if b0 != 0 {
		ab = aJ
		t = N
		ac = aK
		z = L
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	ab = aJ
	t = N
	ac = aK
	z = L
	goto t
aY:
	dw = m.G11
	if p == dw {
		goto X
	}
	dx = m.G12
	if p == dx {
		goto X
	}
	dy = m.G5
	if p != dy {
		goto a3
	}
X:
	dz = m.G11
	b7 = base.B2i32(p == dz)
a4:
	b8 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b8 {
		goto Y
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b9
	if b9 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Y:
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if b7 != 0 {
		goto a5
	}
	G = O
Z:
	cd = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if cd <= G {
		goto aa
	}
	if G <= cd>>1 {
		goto aa
	}
	ce = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ce {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ce + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G + 1
	dD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(dD+G<<2))) = i
	o = i
	s = aI
	goto Q
a3:
	b6 = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if 0 <= b6 {
		b7 = b6
		goto a4
	}
	A = p
	B = i
	u = k
	C = b5
	goto c
a5:
	ca = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ca <= O {
		goto ab
	}
	if O <= ca>>1 {
		goto ab
	}
	cb = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cb {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = cb + 1
a7:
	cc = O + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cc
	dA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(dA+O<<2))) = q
	G = cc
	goto Z
ab:
	dB = m.Env.PyList_Append(m, c, q)
	a = m.M
	if dB == -1 {
		ad = i
		ae = 467
		goto i
	}
	dC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = dC
	goto Z
aa:
	dE = m.Env.PyList_Append(m, c, i)
	a = m.M
	if dE != -1 {
		o = i
		s = aI
		goto Q
	}
	goto W
	goto W
}
func Fn9808(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Z, cr, b, ap, aa, ab, aq, ac, ar, ad, as, cs, ct, at, cu, au int32
	var cv, av, F, cw, ae, cx, G, aw, af, ag, ax, ah, ay, cy, az, cz int32
	var aA, A, cA, aB, aC, cB, cC, cD, B, cE, n, aD, aE, cF, cG, h int32
	var aF, aG, ai, cH, aH, aI, o, cI, aJ, aK, aL, d, cJ, aM, aN, p int32
	var aO, aP, aQ, H, cK, aR, q, cL, I, aj, aS, aT, aU, aV, C, v int32
	var aW, aX, aY, c, aZ, a0, a1, a2, a3, a4, a5, D, cM, ak, r, cN int32
	var a6, al, a7, am, a8, cO, J, e, f, a9, ba, cP, cQ, K, bb, bc int32
	var bd, be, L, bf, bg, bh, bi, bj, bk, bl, cR, bm, cS, bn, cT, bo int32
	var i, w, x, y, cU, bp, cV, cW, cX, bq, cY, cZ, c0, c1, g, br int32
	var bs, bt, bu, c2, c3, c4, c5, c6, an, bv, bw, c7, N, s, bx, O int32
	var by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, P int32
	var bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, c8, c9, bX, da, db, dc int32
	var dd, z, bY, bZ, b0, b1, de, df, b2, b3, dg, dh, t, j, Q, b4 int32
	var b5, R, b6, b7, b8, b9, ca, ao, k, l, cb, cc, u, S, cd, ce int32
	var T, cf, cg, U, ch, ci, cj, V, di, dj, dk, W, ck, cl, X, cm int32
	var cn, Y, co, cp, cq, E int32
	var dl, dm int64
	_, _, _ = cA, cD, dk
	Z = 0
	cr = m.G0
	b = cr - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	ap = m.G1
	dl = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dm
	if l3 == Z {
		goto D
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aa < 0 {
		goto g
	}
	if aa == 0 {
		goto D
	}
	switch l2 {
	case 0:
		goto E
	case 1:
		goto F
	case 2:
		goto G
	case 3:
		goto Y
	default:
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 58093
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 18628
	cA = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aa
	}
	aB = A + 4318
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aB
	if l2 < 2 {
		goto ac
	}
	aC = 3
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aC
	cB = m.G13
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_Format(m, cC, A+88888, b)
	a = m.M
e:
	X = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if X == 0 {
		goto h
	}
	cm = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cm {
		goto h
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cn
	if cn != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
h:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Y == 0 {
		goto i
	}
	co = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < co {
		goto i
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cp
	if cp != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
i:
	cq = m.G1
	Fn9467(m, cq+57966, 1712, cq+2593)
	a = m.M
	E = 0
f:
	m.G0 = b + 112
	return E
g:
	W = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if W == 0 {
		goto e
	}
	ck = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ck {
		goto e
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cl
	if cl != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	goto e
H:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V + 58093
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = V + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = V + 18628
	di = m.G13
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = m.Env.PyErr_Format(m, dj, V+88888, b+32)
	a = m.M
	goto g
b:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+68))
	n = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	aD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aD {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aD + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = B
	aE = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = n
	h = m.Env.PyObject_VectorcallMethod(m, cG, b+80, int32(-2147483644), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = h
	aF = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aF {
		goto I
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aG
	if aG != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
I:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ai
	if h == ai {
		goto a
	}
	cH = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[164])))
	o = m.Env.X_PyType_Lookup(m, aH, aI)
	a = m.M
	if o == 0 {
		goto af
	}
	cI = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(cI)+136))
	if aJ != 0 {
		goto ag
	}
	aK = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aK {
		d = o
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aK + 1
	d = o
J:
	cJ = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[165])))
	p = m.Env.X_PyType_Lookup(m, aM, aN)
	a = m.M
	if p == 0 {
		goto ah
	}
	aO = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+136))
	if aP != 0 {
		goto ai
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aQ {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aQ + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = p
	aR = aO
	q = p
ak:
	cL = m.G28
	if aR == cL {
		goto al
	}
	C = q
	v = 0
	aW = b + 84
	aX = -2147483648
am:
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = v
	c = Fn9476(m, C, aW, aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	if v == aY {
		goto j
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aZ {
		goto j
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a0
	if a0 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	a1 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a1 {
		goto K
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a2
	if a2 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
K:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a3
	if c == a3 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	a4 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a4 {
		goto L
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a5
	if a5 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
L:
	D = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cM = *(*int32)(unsafe.Add(a, uint32(D)+92))
	ak = cM
an:
	r = *(*int32)(unsafe.Add(a, uint32(ak)))
	if r == 0 {
		goto ao
	}
	cN = m.G5
	if r != cN {
		goto ap
	}
ao:
	a6 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	if a6 != 0 {
		ak = a6
		goto an
	}
	al = 0
	J = al
	e = al
	f = al
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a9 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a9 + 1
ar:
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ba
	cP = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	K = m.Env.PyObject_VectorcallMethod(m, cQ, b+80, int32(-2147483647), ba)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bb {
		goto M
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	if bc != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
M:
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bd
	if K == bd {
		goto as
	}
	be = *(*int32)(unsafe.Add(a, uint32(D)+92))
	L = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(be))) = J
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bf
	if L == bf {
		goto l
	}
	bg = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bg {
		goto l
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bh
	if bh != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
l:
	if e == 0 {
		goto m
	}
	bi = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bi {
		goto m
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bj
	if bj != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if f == 0 {
		goto n
	}
	bk = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bk {
		goto n
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bl
	if bl != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	cR = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[167])))
	cS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(cS)+64))
	if bn != 0 {
		goto at
	}
	cT = m.Env.PyObject_Call(m, d, bm, int32(0))
	a = m.M
	z = cT
N:
	bY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bY {
		goto O
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bZ
	if bZ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
O:
	if z != 0 {
		goto au
	}
	t = c
	j = 0
c:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if Q == 0 {
		goto o
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b4 {
		goto o
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = b5
	if b5 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
o:
	R = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if R == 0 {
		goto p
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b6 {
		goto p
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = b7
	if b7 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
p:
	if j == 0 {
		goto q
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b8 {
		goto q
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b9
	if b9 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	ca = m.G1
	Fn9467(m, ca+57966, 1715, ca+2593)
	a = m.M
	ao = 0
	if t == ao {
		u = ao
		goto r
	}
	k = t
	l = ao
d:
	cb = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cb {
		u = l
		goto r
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cc
	if cc != 0 {
		u = l
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	u = l
r:
	S = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if S == 0 {
		goto s
	}
	cd = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cd {
		goto s
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ce
	if ce != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
s:
	T = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if T == 0 {
		goto t
	}
	cf = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cf {
		goto t
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cg
	if cg != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
t:
	U = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if U == 0 {
		E = u
		goto f
	}
	ch = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ch {
		E = u
		goto f
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ci
	if ci != 0 {
		E = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	E = u
	goto f
D:
	switch l2 + -2 {
	case 0:
		af = Z
		goto P
	case 1:
		goto av
	default:
		goto Z
	}
E:
	cs = m.G1
	ct = Fn9620(m, l3, l1+l2<<2, b+80, b+64, l2, aa, cs+58093)
	a = m.M
	if ct < 0 {
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if at != 0 {
		F = at
		goto aw
	}
	cu = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < au {
		goto ax
	}
	cv = m.G5
	*(*int32)(unsafe.Add(a, uint32(cv))) = au + 1
ax:
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = av
	F = av
aw:
	if 1 < uint32(l2) {
		B = F
		goto b
	}
	cw = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if cw == 0 {
		cj = l2
		goto H
	}
	ae = l2 + 1
	if ae == 2 {
		B = F
		goto b
	}
	cx = *(*int32)(unsafe.Add(a, uint32(b+64+ae<<2)))
	if cx == 0 {
		cj = ae
		goto H
	}
	B = F
	goto b
F:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < as {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = as + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	goto E
G:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ar {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = ar + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ac
	goto F
Y:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aq {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aq + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ab
	goto G
P:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ax {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = ax + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ay {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = ay + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ah
	if af != 0 {
		B = af
		goto b
	}
	cy = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < az {
		goto aD
	}
	cz = m.G5
	*(*int32)(unsafe.Add(a, uint32(cz))) = az + 1
aD:
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aA
	B = aA
	goto b
av:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aw {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aw + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	af = G
	goto P
aa:
	aB = A + 5029
	goto ab
ac:
	aC = 2
	goto ad
a:
	t = 0
	j = ai
	goto c
af:
	dg = m.G4
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	m.Env.PyErr_SetObject(m, dh, aI)
	a = m.M
	goto a
ag:
	aL = m.T0[aJ].(func(*base.Module, int32, int32, int32) int32)(m, o, h, aH)
	a = m.M
	if aL == 0 {
		goto a
	}
	d = aL
	goto J
k:
	b2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b2 {
		goto a
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b3
	if b3 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
ah:
	de = m.G4
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	m.Env.PyErr_SetObject(m, df, aN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	goto k
ai:
	H = m.T0[aP].(func(*base.Module, int32, int32, int32) int32)(m, p, h, aM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = H
	if H == 0 {
		goto k
	}
	cK = *(*int32)(unsafe.Add(a, uint32(H)+4))
	aR = cK
	q = H
	goto ak
al:
	I = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aS {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aS + 1
aF:
	aT = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aT {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aT + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = I
	aU = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aU {
		goto Q
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aV
	if aV != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Q:
	C = I
	v = aj
	aW = b + 80
	aX = 1
	goto am
ap:
	a7 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a7 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = a7 + 1
aH:
	am = *(*int32)(unsafe.Add(a, uint32(r)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < a8 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = a8 + 1
aI:
	cO = m.Env.PyException_GetTraceback(m, r)
	a = m.M
	J = r
	e = am
	f = cO
	goto aq
at:
	c8 = m.G1
	c9 = m.Env.Py_EnterRecursiveCall(m, c8+9520)
	a = m.M
	if c9 != 0 {
		goto R
	}
	bX = m.T0[bn].(func(*base.Module, int32, int32, int32) int32)(m, d, bm, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bX != 0 {
		z = bX
		goto N
	}
	da = m.Env.PyErr_Occurred(m)
	a = m.M
	if da != 0 {
		goto R
	}
	db = m.G1
	dc = m.G16
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	m.Env.PyErr_SetString(m, dd, db+36487)
	a = m.M
R:
	z = 0
	goto N
as:
	bo = m.G1
	Fn9467(m, bo+57966, 1716, bo+2593)
	a = m.M
	Fn9468(m, D, b+100, b+108, b+104)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	w = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	y = m.Env.PyTuple_FromArray(m, b+80, int32(3))
	a = m.M
	if y == 0 {
		s = i
		goto u
	}
	cU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(cU)+64))
	if bp != 0 {
		goto aJ
	}
	cV = m.Env.PyObject_Call(m, d, y, int32(0))
	a = m.M
	g = cV
S:
	br = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < br {
		goto T
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bs
	if bs != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
T:
	bt = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bt {
		goto U
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bu
	if bu != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
U:
	if g == 0 {
		s = i
		goto u
	}
	c2 = m.G11
	if g == c2 {
		goto V
	}
	c3 = m.G12
	if g == c3 {
		goto V
	}
	c4 = m.G5
	if g != c4 {
		goto aK
	}
V:
	c5 = m.G11
	an = base.B2i32(g == c5)
aL:
	bv = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bv {
		goto W
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bw
	if bw != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
W:
	if an < 0 {
		s = i
		goto u
	}
	if an != 0 {
		goto aM
	}
	c7 = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn9508(m, c7, i, w, x)
	a = m.M
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = N
	s = N
u:
	bx = *(*int32)(unsafe.Add(a, uint32(D)+92))
	O = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = J
	if O == 0 {
		goto v
	}
	by = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < by {
		goto v
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bz
	if bz != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
v:
	if e == 0 {
		goto w
	}
	bA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bA {
		goto w
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bB
	if bB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	if f == 0 {
		t = c
		j = s
		goto c
	}
	bC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bC {
		t = c
		j = s
		goto c
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bD
	if bD != 0 {
		t = c
		j = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	t = c
	j = s
	goto c
aM:
	if i == 0 {
		goto x
	}
	bE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bE {
		goto x
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bF
	if bF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bG
	if w == bG {
		goto y
	}
	bH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bH {
		goto y
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bI
	if bI != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
y:
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bJ
	if x == bJ {
		goto z
	}
	bK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bK {
		goto z
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bL
	if bL != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
z:
	bM = *(*int32)(unsafe.Add(a, uint32(D)+92))
	P = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = J
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bN
	if P == bN {
		goto A
	}
	bO = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bO {
		goto A
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bP
	if bP != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
A:
	if e == 0 {
		goto B
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bQ {
		goto B
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bR
	if bR != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	if f == 0 {
		goto C
	}
	bS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bS {
		goto C
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bT
	if bT != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	bU = m.G5
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < bV {
		k = c
		l = bU
		goto d
	}
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(bW))) = bV + 1
	k = c
	l = bW
	goto d
aJ:
	cW = m.G1
	cX = m.Env.Py_EnterRecursiveCall(m, cW+9520)
	a = m.M
	if cX != 0 {
		goto X
	}
	bq = m.T0[bp].(func(*base.Module, int32, int32, int32) int32)(m, d, y, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bq != 0 {
		g = bq
		goto S
	}
	cY = m.Env.PyErr_Occurred(m)
	a = m.M
	if cY != 0 {
		goto X
	}
	cZ = m.G1
	c0 = m.G16
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	m.Env.PyErr_SetString(m, c1, cZ+36487)
	a = m.M
X:
	g = 0
	goto S
aK:
	c6 = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	an = c6
	goto aL
au:
	b0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b0 {
		k = c
		l = K
		goto d
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b1
	if b1 != 0 {
		k = c
		l = K
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	k = c
	l = K
	goto d
}
func Fn10540(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	db = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = db
	eo = *(*int64)(unsafe.Add(a, uint32(ba)+uint32(_consts[169])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aw + 38482
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aw + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aw + 18628
	de = m.G13
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = m.Env.PyErr_Format(m, df, aw+88888, b)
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
	Fn10439(m, c9+38465, 43, c9+2030)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aP + 38482
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aP + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aP + 18628
	el = m.G13
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = m.Env.PyErr_Format(m, em, aP+88888, b+32)
	a = m.M
	goto d
ac:
	at = A + 2
	goto c
ad:
	at = A + 3
	goto c
g:
	do = m.G11
	dp = *(*int32)(unsafe.Add(a, uint32(b)+60))
	e = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if do == e {
		goto w
	}
	dq = m.G12
	if e == dq {
		goto w
	}
	dr = m.G5
	if e != dr {
		goto ae
	}
w:
	ds = m.G11
	bm = base.B2i32(e == ds)
af:
	if bm != 0 {
		goto ag
	}
	dt = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[170])))
	bn = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bn {
		h = aZ
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bn + 1
	du = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[170])))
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
	di = Fn10529(m, l3, bb, b+64, b+56, l2, av, dh+38482)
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
	dd = Fn10529(m, l3, bb, b+64, b+56, l2, av, dc+38482)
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
	Fn10439(m, c0+38465, cZ, c0+2030)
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
	dw = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[171])))
	a0 = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[172])))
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
	bt = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[173])))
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
	Fn10439(m, cQ+38465, aM, cQ+2030)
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
	dy = m.G15
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = m.Env.PyErr_GivenExceptionMatches(m, br, dz)
	a = m.M
	if dA == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aw:
	bs = Fn10446(m, a0)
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
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[174])))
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
	dH = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[171])))
	a1 = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[172])))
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
	bF = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[175])))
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
	Fn10439(m, cA+38465, o, cA+2030)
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
	dJ = m.G15
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = m.Env.PyErr_GivenExceptionMatches(m, bD, dK)
	a = m.M
	if dL == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aB:
	bE = Fn10446(m, a1)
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
	bJ = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[176])))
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
	ax = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[177])))
	a3 = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[178])))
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
	d0 = m.G21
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
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[179])))
	d = Fn10430(m, d3, U, U)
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
	d4 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[171])))
	a5 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[180])))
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
	ea = m.G28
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
	n = Fn10447(m, W, b9, ca)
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
	d6 = m.G15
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
	b4 = Fn10446(m, a5)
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
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[181])))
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
	ed = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[171])))
	a8 = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[182])))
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
	u = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[183])))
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
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[184])))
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
	ef = m.G15
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = m.Env.PyErr_GivenExceptionMatches(m, ci, eg)
	a = m.M
	if eh == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a0:
	cj = Fn10446(m, a8)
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
