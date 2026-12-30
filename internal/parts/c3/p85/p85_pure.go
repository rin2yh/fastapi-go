//go:build !arm64 && !amd64

package p85

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p84"
	"unsafe"
)

func Fn1193(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cM = Fn1153(m, l3, l1+l2<<2, b+32, b+80, aE, ac, cL+21090)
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
	Fn942(m, bq+21072, 462, bq+1742)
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
	Fn942(m, bp+21072, 449, bp+1742)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 21090
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J + 20997
	dg = m.G15
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = m.Env.PyErr_Format(m, dh, J+99579, b)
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
	Fn942(m, cq+21072, w, cq+1742)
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
	dS = m.G23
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
	i = Fn931(m, A, bO, bP, bQ)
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
	dK = m.G18
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = m.Env.PyErr_GivenExceptionMatches(m, bD, dL)
	a = m.M
	if dM == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aF:
	bE = Fn945(m, as)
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
	e = Fn929(m, dX)
	a = m.M
	if e == 0 {
		goto M
	}
	dY = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[17])))
	av = Fn929(m, dZ)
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
	Fn942(m, cb+21072, 471, cb+1742)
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
	C = Fn931(m, d2, b+32|4, -2147483645, aw)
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
	d4 = m.G23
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
	b6 = Fn931(m, D, b4, b5, 0)
	a = m.M
	Fn894(m, az)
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
func Fn2015(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	el = *(*int64)(unsafe.Add(a, uint32(a3)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = el
	em = *(*int64)(unsafe.Add(a, uint32(a3)+uint32(_consts[20])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = U + 27999
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = U + 20997
	c9 = m.G15
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = m.Env.PyErr_Format(m, da, U+99579, b)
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
	Fn1806(m, c5+27976, 498, c5+1136)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aq + 27999
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aq + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aq + 20997
	ei = m.G15
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = m.Env.PyErr_Format(m, ej, aq+99579, b+32)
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
	Fn1782(m, a0)
	a = m.M
	Fn1782(m, aY)
	a = m.M
	Fn1782(m, aX)
	a = m.M
	Fn1782(m, aZ)
	a = m.M
	cO = m.G1
	Fn1806(m, cO+27976, a1, cO+1136)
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
	dd = Fn1933(m, l3, a4, b+64, b+80, l2, T, dc+27999)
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
	c8 = Fn1933(m, l3, a4, b+64, b+80, l2, T, c7+27999)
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
	bh = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[22])))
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
	bq = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[22])))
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
	bu = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[23])))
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
	by = Fn1987(m, F, u)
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
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[24])))
	k = Fn1799(m, dF)
	a = m.M
	if k == aH {
		ac = aH
		ad = v
		goto g
	}
	dG = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[25])))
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
	dL = m.G23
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
	w = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[26])))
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
	Fn1782(m, X)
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
	bV = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[27])))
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
	b3 = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[27])))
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
	Fn1843(m, L, N, N)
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
	b7 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[28])))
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
	cb = Fn1948(m, I, c)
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
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[24])))
	l = Fn1799(m, ea)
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
	cg = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[29])))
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
	eg = m.G23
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
	y = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[26])))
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
	Fn1782(m, Z)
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
	Fn1843(m, Q, aP, aP)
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
func Fn2514(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var be, b, i, bf, t, u, n, bg, bh, V, bi, W, bj, X, v, Y int32
	var bk, Z, bl, aa, w, ab, bm, ac, bn, ad, x, ae, bo, af, bp, ag int32
	var y, ah, bq, ai, br, aj, z, ak, bs, al, bt, am, A, an, bu, o int32
	var ao, B, ap, bv, aq, bw, ar, C, as, bx, at, by, au, D, av, bz int32
	var aw, bA, ax, bB, c, bC, ay, bD, az, bE, aA, bF, aB, bG, aC, bH int32
	var bI, bJ, p, aD, bK, j, bL, aE, bM, aF, bN, d, aG, q, bO, bP int32
	var bQ, E, F, r, aH, aI, aJ, aK, G, H, I, J, K, L, N, O int32
	var P, Q, aL, bR, R, bS, k, aM, aN, bT, bU, bV, aO, f, bW, bX int32
	var S, T, aP, aQ, aR, aS, e, g, aT, aU, aV, bY, h, aW, aX, aY int32
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, U, s, ba, bb, bc int32
	var bd int32
	var l, bZ, b0, b1, b2, b3 int64
	_ = bQ
	be = m.G0
	b = be - 128
	m.G0 = b
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	i = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bf
	bZ = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b3
	if l3 == 0 {
		goto g
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < t {
		E = t
		goto b
	}
	if u == 0 {
		goto g
	}
	if l2 != 0 {
		goto h
	}
	n = 0
	bg = m.G1
	bh = Fn2467(m, l3, l1+l2<<2, b+80, n, b+32, n, u, bg+69295, n)
	a = m.M
	if bh < n {
		E = t
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if V != 0 {
		v = V
		goto p
	}
	bi = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < W {
		goto q
	}
	bj = m.G5
	*(*int32)(unsafe.Add(a, uint32(bj))) = W + 1
q:
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = X
	v = X
p:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if Y != 0 {
		w = Y
		goto r
	}
	bk = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < Z {
		goto s
	}
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(bl))) = Z + 1
s:
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aa
	w = aa
r:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ab != 0 {
		x = ab
		goto t
	}
	bm = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < ac {
		goto u
	}
	bn = m.G5
	*(*int32)(unsafe.Add(a, uint32(bn))) = ac + 1
u:
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ad
	x = ad
t:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ae != 0 {
		y = ae
		goto v
	}
	bo = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < af {
		goto w
	}
	bp = m.G5
	*(*int32)(unsafe.Add(a, uint32(bp))) = af + 1
w:
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ag
	y = ag
v:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if ah != 0 {
		z = ah
		goto x
	}
	bq = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < ai {
		goto y
	}
	br = m.G5
	*(*int32)(unsafe.Add(a, uint32(br))) = ai + 1
y:
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aj
	z = aj
x:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ak != 0 {
		A = ak
		goto z
	}
	bs = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < al {
		goto A
	}
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(bt))) = al + 1
A:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = am
	A = am
z:
	an = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if an != 0 {
		B = an
		goto B
	}
	bu = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[36])))
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ao {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ao + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	B = o
B:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ap != 0 {
		C = ap
		goto D
	}
	bv = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < aq {
		goto E
	}
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(bw))) = aq + 1
E:
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ar
	C = ar
D:
	as = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if as != 0 {
		D = as
		goto F
	}
	bx = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < at {
		goto G
	}
	by = m.G5
	*(*int32)(unsafe.Add(a, uint32(by))) = at + 1
G:
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = au
	D = au
F:
	av = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if av != 0 {
		G = v
		H = av
		I = B
		J = w
		K = x
		L = y
		N = z
		O = A
		P = C
		Q = D
		goto i
	}
	bz = m.G5
	aw = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < aw {
		goto H
	}
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(bA))) = aw + 1
H:
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ax
	G = v
	H = ax
	I = B
	J = w
	K = x
	L = y
	N = z
	O = A
	P = C
	Q = D
i:
	aL = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[37])))
	R = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[38])))
	bS = *(*int32)(unsafe.Add(a, uint32(R)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, bR, R, bS)
	a = m.M
	if k == 0 {
		goto I
	}
	aM = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aM {
		f = k
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aM + 1
	f = k
j:
	bW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bX = m.G23
	if bW == bX {
		goto J
	}
	e = 0
	g = f
	aT = b + 80 | 4
	aU = -2147483648
K:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	aV = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bY
	h = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[40])))
	if h == 0 {
		goto L
	}
	aW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aW {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aW + 1
M:
	aX = m.Env.PyObject_Vectorcall(m, g, aT, aU, h)
	a = m.M
	if e == 0 {
		goto c
	}
	aY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aY {
		goto c
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aZ
	if aZ != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	a0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a0 {
		goto k
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a1
	if a1 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	a2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a2 {
		goto l
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a3
	if a3 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	if aX == 0 {
		goto a
	}
	a9 = aX
N:
	U = 0
O:
	s = *(*int32)(unsafe.Add(a, uint32(b+32+U)))
	if s == 0 {
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ba {
		goto d
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bb
	if bb != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
d:
	bc = U + 4
	if bc != 40 {
		U = bc
		goto O
	}
	bd = a9
P:
	m.G0 = b + 128
	return bd
b:
	F = E
Q:
	r = *(*int32)(unsafe.Add(a, uint32(b+32+F)))
	if r == 0 {
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aH {
		goto e
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aI
	if aI != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
e:
	aJ = F + 4
	if aJ != 40 {
		F = aJ
		goto Q
	}
	aK = m.G1
	Fn2362(m, aK+69269, 1160, aK+2486)
	a = m.M
	bd = 0
	goto P
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aG
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 69295
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 20997
	bO = m.G15
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, q+99579, b)
	a = m.M
	E = aG
	goto b
g:
	if l2 != 0 {
		goto h
	}
	bB = m.G5
	c = *(*int32)(unsafe.Add(a, uint32(bB)))
	if c < 1073741824 {
		goto R
	}
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bC
S:
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bD
T:
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bE
U:
	bF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bF
V:
	bG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bG
m:
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bI
	bJ = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[36])))
	aD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aD {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aD + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	bK = m.G5
	j = *(*int32)(unsafe.Add(a, uint32(bK)))
	if j < 1073741824 {
		goto X
	}
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bL
Y:
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bM
n:
	d = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	G = d
	H = d
	I = p
	J = d
	K = d
	L = d
	N = d
	O = d
	P = d
	Q = d
	goto i
Z:
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(aC))) = c + 5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aC
	if c == 1073741819 {
		goto m
	}
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(bH))) = c + 6
	goto m
aa:
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(aB))) = c + 4
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aB
	if c < 1073741820 {
		goto Z
	}
	goto V
ab:
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(aA))) = c + 3
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aA
	if c != 1073741821 {
		goto aa
	}
	goto U
ac:
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(az))) = c + 2
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = az
	if c < 1073741822 {
		goto ab
	}
	goto T
R:
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(ay))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ay
	if c != 1073741823 {
		goto ac
	}
	goto S
ad:
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(aF))) = j + 2
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aF
	if 1073741821 < j {
		goto n
	}
	bN = m.G5
	*(*int32)(unsafe.Add(a, uint32(bN))) = j + 3
	goto n
X:
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(aE))) = j + 1
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aE
	if j != 1073741823 {
		goto ad
	}
	goto Y
a:
	a8 = m.G1
	Fn2362(m, a8+69269, 1197, a8+2486)
	a = m.M
	a9 = 0
	goto N
I:
	aN = m.Env.PyErr_Occurred(m)
	a = m.M
	if aN == 0 {
		goto ae
	}
	bT = m.G18
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_GivenExceptionMatches(m, aN, bU)
	a = m.M
	if bV == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ae:
	aO = Fn2378(m, R)
	a = m.M
	if aO == 0 {
		goto a
	}
	f = aO
	goto j
J:
	S = *(*int32)(unsafe.Add(a, uint32(f)+8))
	T = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aP {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aP + 1
af:
	aQ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aQ {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aQ + 1
ag:
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aR {
		goto o
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aS
	if aS != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	e = T
	g = S
	aT = b + 80
	aU = 1
	goto K
L:
	if e == 0 {
		goto f
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a4 {
		goto f
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a5
	if a5 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a6 {
		goto a
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a7
	if a7 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
}
func Fn2548(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cX = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cX
	dU = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[44])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = X + 36290
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = X + 20997
	dj = m.G15
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = m.Env.PyErr_Format(m, dk, X+99579, b)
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
	Fn2362(m, cV+36264, 2682, cV+2486)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = af + 36290
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = af + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = af + 20997
	dR = m.G15
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = m.Env.PyErr_Format(m, dS, af+99579, b+32)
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
	Fn2362(m, cv+36264, h, cv+2486)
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
	dB = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[37])))
	ay = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[38])))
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
	dG = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[37])))
	az = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[38])))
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
	dM = m.G23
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
	dm = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[37])))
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
	cZ = Fn2467(m, l3, l1+l2<<2, b+96, ap, b+64, l2, am, cY+36290, ap)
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
	do = m.G18
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = m.Env.PyErr_GivenExceptionMatches(m, bc, dp)
	a = m.M
	if dq != 0 {
		goto aD
	}
	h = 2721
	goto a
N:
	bd = Fn2378(m, au)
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
	dw = m.G23
	if dv == dw {
		goto aE
	}
	q = e
	bm = b + 96 | 4
	i = 0
	bn = -2147483646
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = i
	dx = m.G48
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
	dD = m.G18
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = m.Env.PyErr_GivenExceptionMatches(m, bC, dE)
	a = m.M
	if dF != 0 {
		goto aL
	}
	h = 2727
	goto a
S:
	bD = Fn2378(m, ay)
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
	dI = m.G18
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = m.Env.PyErr_GivenExceptionMatches(m, bG, dJ)
	a = m.M
	if dK == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aM:
	bH = Fn2378(m, az)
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
	dP = m.G23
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
func Fn2990(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cW, b, aQ, cX, Y, aR, aA, aS, aB, aT, cY, cZ, aC, aU, aD, aV int32
	var Z, c0, c1, c2, c3, c4, aW, aE, aF, aX, c5, aY, aZ, aG, D, E int32
	var c6, c7, c8, c9, a0, da, a1, a2, c, db, a3, dc, dd, f, de, df int32
	var dg, dh, a4, a5, a6, a7, a8, a9, di, dj, G, ba, bb, bc, bd, dk int32
	var be, dl, bf, dm, dn, do, dp, bg, bh, bi, aa, dq, dr, ds, bj, d int32
	var dt, bk, du, bl, dv, dw, p, bm, u, bn, bo, dx, bp, dy, bq, dz int32
	var dA, q, aH, br, bs, bt, bu, bv, bw, aI, dB, bx, dC, by, dD, dE int32
	var n, dF, bz, dG, bA, dH, dI, v, bB, bC, i, bD, bE, bF, bG, bH int32
	var bI, bJ, bK, bL, dJ, dK, bM, bN, bO, bP, dL, aJ, ab, bQ, j, dM int32
	var bR, dN, bS, dO, dP, e, bT, bU, dQ, bV, dR, bW, dS, dT, w, dU int32
	var bX, dV, bY, dW, dX, F, bZ, dY, dZ, ac, b0, b1, b2, b3, b4, b5 int32
	var b6, b7, b8, b9, ca, cb, cc, cd, g, x, d0, ce, d1, cf, d2, d3 int32
	var y, r, cg, ch, ci, d4, cj, d5, ck, d6, d7, cl, cm, cn, co, cp int32
	var aK, d8, d9, ea, H, cq, cr, cs, ct, cu, cv, aL, aM, aN, cw, ad int32
	var ae, af, ag, ah, cx, cy, cz, ai, I, aj, ak, al, am, an, cA, cB int32
	var J, K, L, N, O, P, cC, cD, Q, R, S, T, U, ao, ap, aq int32
	var ar, as, cE, cF, z, A, B, C, cG, cH, h, k, l, cI, eb, aO int32
	var at, aP, au, cJ, s, t, cK, cL, V, cM, o, av, cN, cO, aw, cP int32
	var cQ, W, ax, ec, ed, ee, ay, cR, cS, az, cT, cU, cV, X int32
	var ef int64
	_, _ = c2, ee
	cW = m.G0
	b = cW - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aQ = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cX
	ef = *(*int64)(unsafe.Add(a, uint32(aQ)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ef
	if l3 == 0 {
		goto r
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Y < 0 {
		goto e
	}
	if Y == 0 {
		goto r
	}
	aR = l1 + l2<<2
	switch l2 {
	case 0:
		goto V
	case 1:
		goto s
	case 2:
		goto W
	default:
	}
X:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Z + 48604
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z + 20997
	c0 = m.G15
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = m.Env.PyErr_Format(m, c1, Z+99579, b)
	a = m.M
f:
	az = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if az == 0 {
		goto m
	}
	cT = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cT {
		goto m
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = cU
	if cU != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
m:
	cV = m.G1
	Fn2794(m, cV+48090, 757, cV+779)
	a = m.M
	X = 0
g:
	m.G0 = b + 96
	return X
e:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ay == 0 {
		goto f
	}
	cR = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cR {
		goto f
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = cS
	if cS != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ax = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ax + 48604
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ax + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ax + 20997
	ec = m.G15
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = m.Env.PyErr_Format(m, ed, ax+99579, b+32)
	a = m.M
	goto e
Y:
	W = D + 2
	goto b
Z:
	W = D + 3
	goto b
h:
	da = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[56])))
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	db = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(db)+72))
	if a3 == 0 {
		goto aa
	}
	dc = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, c, a1)
	a = m.M
	f = dc
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f
	if f != 0 {
		goto ac
	}
	V = 767
i:
	cM = m.G1
	Fn2794(m, cM+48090, V, cM+779)
	a = m.M
	o = 0
c:
	av = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if av == 0 {
		goto n
	}
	cN = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cN {
		goto n
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = cO
	if cO != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
n:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aw == 0 {
		X = o
		goto g
	}
	cP = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cP {
		X = o
		goto g
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = cQ
	if cQ != 0 {
		X = o
		goto g
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	X = o
	goto g
t:
	aW = (2 - l2) & 3
	if aW == 0 {
		aG = l2
		goto ad
	}
	aE = l2
	aF = b + 56 + l2<<2
	aX = aW
ae:
	c5 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if c5 == 0 {
		W = aE
		goto b
	}
	aY = aE + 1
	aZ = aX + -1
	if aZ != 0 {
		aE = aY
		aF = aF + 4
		aX = aZ
		goto ae
	}
	aG = aY
ad:
	if uint32(l2+1) < 3 {
		goto h
	}
	D = aG
	E = b + 56 + aG<<2
af:
	c6 = *(*int32)(unsafe.Add(a, uint32(E)))
	if c6 == 0 {
		W = D
		goto b
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if c7 != 0 {
		goto ag
	}
	W = D + 1
	goto b
V:
	c3 = m.G1
	c4 = Fn2901(m, l3, aR, b+64, b+56, l2, Y, c3+48604)
	a = m.M
	if c4 < 0 {
		goto e
	}
	goto t
r:
	if l2 != 2 {
		goto X
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	aU = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < aU {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = aU + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < aV {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = aV + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aD
	goto h
s:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < aT {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = aT + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aB
	cY = m.G1
	cZ = Fn2901(m, l3, aR, b+64, b+56, l2, Y, cY+48604)
	a = m.M
	if cZ < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto t
W:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < aS {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = aS + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aA
	goto s
ag:
	c8 = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if c8 == 0 {
		goto Y
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(E+12)))
	if c9 == 0 {
		goto Z
	}
	a0 = D + 4
	if a0 != 2 {
		D = a0
		E = E + 16
		goto af
	}
	goto h
aa:
	dd = m.Env.PyObject_GetAttr(m, c, a1)
	a = m.M
	f = dd
	goto ab
ac:
	de = m.G9
	if f == de {
		goto u
	}
	df = m.G10
	if f == df {
		goto u
	}
	dg = m.G5
	if f != dg {
		goto al
	}
u:
	dh = m.G9
	a5 = base.B2i32(f == dh)
am:
	a6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a6 {
		goto v
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a7
	if a7 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	if a5 != 0 {
		goto w
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a8 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a8 + 1
an:
	a9 = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	G = m.Env.PyObject_VectorcallMethod(m, dj, b+64, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = G
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ba {
		goto x
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bb
	if bb != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	if G != 0 {
		goto ao
	}
	V = 768
	goto i
d:
	if t == 0 {
		o = s
		goto c
	}
	cK = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cK {
		o = s
		goto c
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cL
	if cL != 0 {
		o = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	o = s
	goto c
y:
	if 1073741823 < aO {
		s = at
		t = au
		goto d
	}
	cJ = aO + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = cJ
	if cJ != 0 {
		s = at
		t = au
		goto d
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	s = at
	t = au
	goto d
a:
	cI = m.G1
	Fn2794(m, cI+48090, l, cI+779)
	a = m.M
	if h != 0 {
		goto ap
	}
	s = 0
	t = k
	goto d
j:
	if B == 0 {
		h = z
		k = A
		l = C
		goto a
	}
	cG = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cG {
		h = z
		k = A
		l = C
		goto a
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cH
	if cH != 0 {
		h = z
		k = A
		l = C
		goto a
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	h = z
	k = A
	l = C
	goto a
z:
	cE = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cE {
		z = ap
		A = aq
		B = ar
		C = as
		goto j
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cF
	if cF != 0 {
		z = ap
		A = aq
		B = ar
		C = as
		goto j
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	z = ap
	A = aq
	B = ar
	C = as
	goto j
k:
	if Q == 0 {
		z = R
		A = S
		B = T
		C = U
		goto j
	}
	ao = Q
	ap = R
	aq = S
	ar = T
	as = U
	goto z
o:
	cC = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cC {
		Q = J
		R = L
		S = N
		T = O
		U = P
		goto k
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cD
	if cD != 0 {
		Q = J
		R = L
		S = N
		T = O
		U = P
		goto k
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	Q = J
	R = L
	S = N
	T = O
	U = P
	goto k
p:
	cA = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cA {
		goto A
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cB
	if cB != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
A:
	if aj == 0 {
		Q = ai
		R = ak
		S = al
		T = am
		U = an
		goto k
	}
	J = ai
	K = aj
	L = ak
	N = al
	O = am
	P = an
	goto o
B:
	ai = e
	I = e
	aj = 0
	ak = d
	al = j
	am = cy
	an = cz
	goto p
l:
	cx = 0
	ai = cx
	I = ad
	aj = cx
	ak = ae
	al = af
	am = ag
	an = ah
	goto p
C:
	if aL == 0 {
		goto aq
	}
	aN = 0
	ad = aL
	ae = aN
	af = aN
	ag = aN
	ah = aM
	goto l
al:
	a4 = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= a4 {
		a5 = a4
		goto am
	}
	aL = f
	aM = 767
	goto C
w:
	bh = 772
	bi = m.Env.PyObject_Size(m, a2)
	a = m.M
	if bi == -1 {
		V = bh
		goto i
	}
	aa = m.Env.PyLong_FromSsize_t(m, bi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aa
	if aa == 0 {
		V = bh
		goto i
	}
	dq = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	dr = m.G12
	if dq == dr {
		d = aa
		goto ar
	}
	ds = Fn2991(m, b+92)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ds < 0 {
		goto as
	}
	d = bj
ar:
	dt = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[59])))
	du = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(du)+72))
	if bl == 0 {
		goto at
	}
	dv = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, c, bk)
	a = m.M
	p = dv
au:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = p
	bm = 0
	if p != 0 {
		goto av
	}
	h = d
	k = bm
	l = 773
	goto a
ao:
	bc = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bc {
		goto D
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bd
	if bd != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
D:
	dk = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[56])))
	dl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(dl)+76))
	if bf == 0 {
		goto aw
	}
	dm = m.G9
	dn = m.T0[bf].(func(*base.Module, int32, int32, int32) int32)(m, c, be, dm)
	a = m.M
	bg = dn
ax:
	if 0 <= bg {
		goto w
	}
	V = 769
	goto i
aw:
	do = m.G9
	dp = m.Env.PyObject_SetAttr(m, c, be, do)
	a = m.M
	bg = dp
	goto ax
as:
	aL = bj
	aM = 772
	goto C
at:
	dw = m.Env.PyObject_GetAttr(m, c, bk)
	a = m.M
	p = dw
	goto au
av:
	u = Fn2992(m, p, d, 0)
	a = m.M
	if u == 0 {
		ad = p
		ae = d
		af = bm
		ag = 0
		ah = 773
		goto l
	}
	bn = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bn {
		goto E
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bo
	if bo != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
E:
	dx = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[60])))
	dy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(dy)+72))
	if bq == 0 {
		goto ay
	}
	dz = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, c, bp)
	a = m.M
	q = dz
az:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = q
	if q != 0 {
		goto aA
	}
	aH = 0
	J = aH
	K = u
	L = d
	N = aH
	O = aH
	P = 773
	goto o
ay:
	dA = m.Env.PyObject_GetAttr(m, c, bp)
	a = m.M
	q = dA
	goto az
aA:
	br = 0
	bs = Fn2963(m, u, q)
	a = m.M
	if br <= bs {
		goto aB
	}
	bD = q
	bE = u
	bF = br
	bG = 773
aC:
	bH = 0
	ai = bH
	I = bD
	aj = bE
	ak = d
	al = bF
	am = bH
	an = bG
	goto p
F:
	d0 = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[59])))
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(d1)+72))
	if cf == 0 {
		goto aD
	}
	d2 = m.T0[cf].(func(*base.Module, int32, int32) int32)(m, c, ce)
	a = m.M
	y = d2
aE:
	if y != 0 {
		goto aF
	}
	h = g
	k = x
	l = 786
	goto a
aG:
	bI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bI {
		goto G
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bJ
	if bJ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	bK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bK {
		goto H
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bL
	if bL != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
H:
	dJ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dK = m.G12
	if dJ != dK {
		goto aH
	}
	bM = *(*int32)(unsafe.Add(a, uint32(i)))
	if bM <= 1073741823 {
		goto aI
	}
	j = i
q:
	dM = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[61])))
	dN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(dN)+72))
	if bS == 0 {
		goto aJ
	}
	dO = m.T0[bS].(func(*base.Module, int32, int32) int32)(m, c, bR)
	a = m.M
	e = dO
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e
	bT = 776
	if e == 0 {
		h = d
		k = j
		l = bT
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bU {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bU + 1
aL:
	dQ = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[59])))
	dR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(dR)+72))
	if bW == 0 {
		goto aM
	}
	dS = m.T0[bW].(func(*base.Module, int32, int32) int32)(m, c, bV)
	a = m.M
	w = dS
aN:
	if w != 0 {
		goto aO
	}
	cy = 0
	cz = 778
	goto B
aB:
	bt = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bt {
		goto I
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bu
	if bu != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
I:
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
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aI
	if bs == aI {
		g = d
		x = aI
		goto F
	}
	dB = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[60])))
	dC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	by = *(*int32)(unsafe.Add(a, uint32(dC)+72))
	if by == 0 {
		goto aP
	}
	dD = m.T0[by].(func(*base.Module, int32, int32) int32)(m, c, bx)
	a = m.M
	n = dD
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n
	if n != 0 {
		goto aR
	}
	h = d
	k = 0
	l = 775
	goto a
aP:
	dE = m.Env.PyObject_GetAttr(m, c, bx)
	a = m.M
	n = dE
	goto aQ
aR:
	dF = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[59])))
	dG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(dG)+72))
	if bA == 0 {
		goto aS
	}
	dH = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, c, bz)
	a = m.M
	v = dH
aT:
	bB = 775
	bC = 0
	if v != 0 {
		goto aU
	}
	ad = n
	ae = d
	af = bC
	ag = 0
	ah = bB
	goto l
aS:
	dI = m.Env.PyObject_GetAttr(m, c, bz)
	a = m.M
	v = dI
	goto aT
aU:
	i = Fn2993(m, n, v)
	a = m.M
	if i != 0 {
		goto aG
	}
	bD = n
	bE = v
	bF = bC
	bG = bB
	goto aC
K:
	if 1073741823 < aJ {
		j = ab
		goto q
	}
	bQ = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bQ
	if bQ != 0 {
		j = ab
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	j = ab
	goto q
aH:
	bO = m.Env.PyNumber_Long(m, i)
	a = m.M
	if bO != 0 {
		goto aV
	}
	bP = 0
	ao = i
	ap = d
	aq = bP
	ar = bP
	as = 775
	goto z
aI:
	bN = bM + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = bN
	aJ = bN
	ab = i
	goto K
aV:
	dL = *(*int32)(unsafe.Add(a, uint32(i)))
	aJ = dL
	ab = bO
	goto K
aJ:
	dP = m.Env.PyObject_GetAttr(m, c, bR)
	a = m.M
	e = dP
	goto aK
aM:
	dT = m.Env.PyObject_GetAttr(m, c, bV)
	a = m.M
	w = dT
	goto aN
aO:
	dU = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[60])))
	dV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(dV)+72))
	if bY == 0 {
		goto aW
	}
	dW = m.T0[bY].(func(*base.Module, int32, int32) int32)(m, c, bX)
	a = m.M
	F = dW
aX:
	if F != 0 {
		goto aY
	}
	cy = w
	cz = 779
	goto B
aW:
	dX = m.Env.PyObject_GetAttr(m, c, bX)
	a = m.M
	F = dX
	goto aX
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	bZ = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	ac = m.Env.PyObject_VectorcallMethod(m, dZ, b+64, int32(-2147483642), int32(0))
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b0 {
		goto L
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b1
	if b1 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
L:
	b2 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b2 {
		goto M
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = b3
	if b3 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
M:
	b4 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b4 {
		goto N
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = b5
	if b5 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
N:
	b6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b6 {
		goto O
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b7
	if b7 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
O:
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b8
	if ac == b8 {
		h = d
		k = j
		l = bT
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < b9 {
		goto P
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ca
	if ca != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
P:
	cb = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cb {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cb + 1
aZ:
	cc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cc {
		goto Q
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cd
	if cd != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Q:
	g = j
	x = j
	goto F
aD:
	d3 = m.Env.PyObject_GetAttr(m, c, ce)
	a = m.M
	y = d3
	goto aE
aF:
	r = Fn2992(m, y, g, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = r
	if r == 0 {
		cg = 0
		J = cg
		K = y
		L = g
		N = x
		O = cg
		P = 786
		goto o
	}
	ch = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ch {
		goto R
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ci
	if ci != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
R:
	d4 = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[59])))
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(d5)+76))
	if ck == 0 {
		goto a0
	}
	d6 = m.T0[ck].(func(*base.Module, int32, int32, int32) int32)(m, c, cj, r)
	a = m.M
	cl = d6
a1:
	cm = 0
	if cm <= cl {
		goto a2
	}
	ad = r
	ae = g
	af = x
	ag = cm
	ah = 786
	goto l
a0:
	d7 = m.Env.PyObject_SetAttr(m, c, cj, r)
	a = m.M
	cl = d7
	goto a1
a2:
	cn = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cn {
		goto S
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = co
	if co != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
S:
	cp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cp {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cp + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	aK = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	H = m.Env.PyObject_VectorcallMethod(m, ea, b+64, int32(-2147483643), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = H
	cq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cq {
		goto T
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cr
	if cr != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
T:
	if H == 0 {
		h = g
		k = x
		l = 787
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cs {
		goto U
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ct
	if ct != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	cu = *(*int32)(unsafe.Add(a, uint32(g)))
	if !(cu <= 1073741823) {
		s = g
		t = x
		goto d
	}
	cv = cu + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = cv
	aO = cv
	at = g
	aP = g
	au = x
	goto y
aq:
	cw = m.G1
	Fn2794(m, cw+48090, aM, cw+779)
	a = m.M
	o = 0
	goto c
ap:
	eb = *(*int32)(unsafe.Add(a, uint32(h)))
	aO = eb
	at = 0
	aP = h
	au = k
	goto y
}
func Fn5619(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cB, b, aN, cC, Z, aO, ap, aP, aq, aQ, ar, cD, cE, as, aR, at int32
	var aS, aa, cF, cG, cH, au, cI, cJ, aT, av, aw, aU, cK, aV, aW, ax int32
	var r, s, cL, cM, cN, cO, aX, cP, aY, ab, t, cQ, aZ, cR, cS, k int32
	var a0, a1, a2, a3, a4, a5, a6, cT, a7, cU, a8, cV, cW, j, a9, cX int32
	var ay, cY, J, ba, bb, cZ, c0, c1, bc, g, c2, c3, az, aA, bd, be int32
	var bf, bg, K, bh, u, bi, c4, c5, bj, v, bk, bl, bm, bn, aB, c6 int32
	var l, bo, c7, c8, c, bp, bq, br, bs, bt, bu, bv, bw, bx, c9, by int32
	var da, bz, db, dc, f, w, ac, bA, dd, aC, de, L, bB, bC, df, dg int32
	var dh, bD, h, di, dj, aD, aE, bE, bF, bG, bH, bI, N, x, bJ, dk int32
	var dl, bK, y, bL, bM, bN, bO, ad, dm, n, bP, dn, do, d, bQ, bR int32
	var bS, bT, bU, bV, O, dp, bW, dq, dr, ds, aF, dt, du, bX, dv, dw int32
	var bY, dx, ae, aG, bZ, b0, b1, b2, P, dy, b3, aH, aI, aJ, dz, dA int32
	var aK, b4, dB, aL, dC, dD, b5, dE, dF, dG, dH, dI, dJ, dK, dL, b6 int32
	var dM, dN, b7, dO, dP, dQ, dR, dS, dT, b8, dU, dV, dW, dX, dY, dZ int32
	var b9, aM, d0, d1, z, ca, e, cb, cc, cd, ce, cf, A, B, C, D int32
	var Q, R, af, S, T, cg, ch, U, ci, cj, E, F, G, H, ck, ag int32
	var ah, ai, aj, cl, cm, o, p, q, cn, co, cp, cq, I, cr, i, ak int32
	var cs, ct, al, cu, cv, V, am, d2, d3, d4, an, cw, cx, ao, cy, cz int32
	var cA, W int32
	var d5 int64
	var d6, d7, X, Y float64
	_, _ = cH, d4
	cB = m.G0
	b = cB - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aN = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cC
	d5 = *(*int64)(unsafe.Add(a, uint32(aN)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d5
	if l3 == 0 {
		goto w
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Z < 0 {
		goto h
	}
	if Z == 0 {
		goto w
	}
	aO = l1 + l2<<2
	switch l2 {
	case 0:
		goto P
	case 1:
		goto x
	case 2:
		goto Q
	default:
	}
R:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aa + 86133
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aa + 20997
	cF = m.G15
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = m.Env.PyErr_Format(m, cG, aa+99579, b)
	a = m.M
i:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ao == 0 {
		goto m
	}
	cy = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cy {
		goto m
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cz
	if cz != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
m:
	cA = m.G1
	Fn5423(m, cA+85726, 335, cA+1681)
	a = m.M
	W = 0
j:
	m.G0 = b + 80
	return W
h:
	an = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if an == 0 {
		goto i
	}
	cw = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cw {
		goto i
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cx
	if cx != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	goto i
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = am + 86133
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = am + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = am + 20997
	d2 = m.G15
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = m.Env.PyErr_Format(m, d3, am+99579, b+32)
	a = m.M
	goto h
S:
	V = r + 2
	goto d
T:
	V = r + 3
	goto d
k:
	cP = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[68])))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+60))
	t = *(*int32)(unsafe.Add(a, uint32(b)+56))
	cQ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(cQ)+72))
	if aZ == 0 {
		goto U
	}
	cR = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, t, aY)
	a = m.M
	k = cR
V:
	if k != 0 {
		goto W
	}
	I = 336
e:
	cr = m.G1
	Fn5423(m, cr+85726, I, cr+1681)
	a = m.M
	i = 0
f:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ak == 0 {
		goto n
	}
	cs = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cs {
		goto n
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ct
	if ct != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
n:
	al = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if al == 0 {
		W = i
		goto j
	}
	cu = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cu {
		W = i
		goto j
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cv
	if cv != 0 {
		W = i
		goto j
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	W = i
	goto j
y:
	aT = (2 - l2) & 3
	if aT == 0 {
		ax = l2
		goto X
	}
	av = l2
	aw = b + 56 + l2<<2
	aU = aT
Y:
	cK = *(*int32)(unsafe.Add(a, uint32(aw)))
	if cK == 0 {
		V = av
		goto d
	}
	aV = av + 1
	aW = aU + -1
	if aW != 0 {
		av = aV
		aw = aw + 4
		aU = aW
		goto Y
	}
	ax = aV
X:
	if uint32(l2+1) < 3 {
		goto k
	}
	r = ax
	s = b + 56 + ax<<2
Z:
	cL = *(*int32)(unsafe.Add(a, uint32(s)))
	if cL == 0 {
		V = r
		goto d
	}
	cM = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if cM != 0 {
		goto aa
	}
	V = r + 1
	goto d
P:
	au = 0
	cI = m.G1
	cJ = Fn5541(m, l3, aO, b+64, au, b+56, l2, Z, cI+86133, au)
	a = m.M
	if cJ < au {
		goto h
	}
	goto y
w:
	if l2 != 2 {
		goto R
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aR {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aR + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = as
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aS {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aS + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = at
	goto k
x:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aQ {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aQ + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aq
	ar = 0
	cD = m.G1
	cE = Fn5541(m, l3, aO, b+64, ar, b+56, l2, Z, cD+86133, ar)
	a = m.M
	if cE < ar {
		goto h
	}
	if 1 < uint32(l2) {
		goto k
	}
	goto y
Q:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aP {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aP + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ap
	goto x
aa:
	cN = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if cN == 0 {
		goto S
	}
	cO = *(*int32)(unsafe.Add(a, uint32(s+12)))
	if cO == 0 {
		goto T
	}
	aX = r + 4
	if aX != 2 {
		r = aX
		s = s + 16
		goto Z
	}
	goto k
U:
	cS = m.Env.PyObject_GetAttr(m, t, aY)
	a = m.M
	k = cS
	goto V
W:
	a0 = m.Env.PyObject_IsInstance(m, ab, k)
	a = m.M
	if a0 != -1 {
		goto af
	}
	a1 = 0
	A = a1
	B = k
	C = a1
	D = 336
g:
	Q = A
	R = 0
	af = B
	S = C
	T = D
ag:
	cg = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cg {
		goto z
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ch
	if ch != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
z:
	U = 0
	if R == U {
		E = Q
		F = U
		G = S
		H = T
		goto l
	}
	ci = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ci {
		E = Q
		F = U
		G = S
		H = T
		goto l
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cj
	if cj != 0 {
		E = Q
		F = U
		G = S
		H = T
		goto l
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	E = Q
	F = U
	G = S
	H = T
l:
	if E == 0 {
		o = F
		p = G
		q = H
		goto o
	}
	ag = E
	ah = F
	ai = G
	aj = H
ah:
	cl = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cl {
		o = ah
		p = ai
		q = aj
		goto o
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cm
	if cm != 0 {
		o = ah
		p = ai
		q = aj
		goto o
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	o = ah
	p = ai
	q = aj
o:
	if o == 0 {
		goto p
	}
	cn = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cn {
		goto p
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = co
	if co != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
p:
	if p == 0 {
		I = q
		goto e
	}
	cp = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cp {
		I = q
		goto e
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cq
	if cq != 0 {
		I = q
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	I = q
	goto e
q:
	ck = 0
	ag = j
	ah = ck
	ai = ck
	aj = 338
	goto ah
af:
	a2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a2 {
		goto A
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a3
	if a3 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	if a0 != 0 {
		goto ai
	}
	a4 = m.G10
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < a5 {
		i = a4
		goto f
	}
	a6 = m.G10
	*(*int32)(unsafe.Add(a, uint32(a6))) = a5 + 1
	i = a6
	goto f
ai:
	cT = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[69])))
	cU = *(*int32)(unsafe.Add(a, uint32(t)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(cU)+72))
	if a8 == 0 {
		goto aj
	}
	cV = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, t, a7)
	a = m.M
	j = cV
ak:
	if j != 0 {
		goto al
	}
	I = 338
	goto e
aj:
	cW = m.Env.PyObject_GetAttr(m, t, a7)
	a = m.M
	j = cW
	goto ak
al:
	a9 = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[70])))
	ay = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[71])))
	cY = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, cX, ay, cY)
	a = m.M
	if J == 0 {
		goto am
	}
	ba = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ba {
		g = J
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ba + 1
	g = J
B:
	c2 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c3 = m.G23
	if c2 == c3 {
		goto an
	}
	K = g
	bh = b + 68
	u = 0
	bi = -2147483647
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	c4 = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c5
	bj = 0
	v = Fn5418(m, K, bh, bi, bj)
	a = m.M
	if u == bj {
		goto r
	}
	bk = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bk {
		goto r
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bl
	if bl != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
r:
	bm = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bm {
		goto C
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bn
	if bn != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
C:
	if v == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aB
	c6 = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[73])))
	if l == aB {
		bw = j
		bx = v
		goto ap
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bo {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bo + 1
aq:
	c7 = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[74])))
	c = m.Env.PyObject_Vectorcall(m, c8, b+68, int32(-2147483647), l)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bp {
		goto D
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bq
	if bq != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
D:
	br = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < br {
		goto E
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bs
	if bs != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
E:
	bt = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bt {
		goto F
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bu
	if bu != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
F:
	if c != 0 {
		goto ar
	}
	bv = 0
	bw = bv
	bx = bv
ap:
	E = bw
	F = bx
	G = aB
	H = 338
	goto l
am:
	bb = m.Env.PyErr_Occurred(m)
	a = m.M
	if bb == 0 {
		goto as
	}
	cZ = m.G18
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = m.Env.PyErr_GivenExceptionMatches(m, bb, c0)
	a = m.M
	if c1 == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
as:
	bc = Fn5426(m, ay)
	a = m.M
	if bc == 0 {
		goto q
	}
	g = bc
	goto B
an:
	az = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bd {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bd + 1
at:
	be = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < be {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = be + 1
au:
	bf = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bf {
		goto G
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bg
	if bg != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
G:
	K = az
	bh = b + 64
	u = aA
	bi = 2
	goto ao
ar:
	c9 = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[69])))
	da = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(da)+72))
	if bz == 0 {
		goto av
	}
	db = m.T0[bz].(func(*base.Module, int32, int32) int32)(m, ab, by)
	a = m.M
	f = db
aw:
	w = 338
	ac = 0
	if f == ac {
		cf = ac
		goto H
	}
	bA = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[70])))
	aC = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[71])))
	de = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, dd, aC, de)
	a = m.M
	if L == 0 {
		goto ax
	}
	bB = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bB {
		h = L
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bB + 1
	h = L
I:
	di = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dj = m.G23
	if di == dj {
		goto ay
	}
	bI = b + 68
	N = h
	x = 0
	bJ = -2147483647
az:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dl
	bK = 0
	y = Fn5418(m, N, bI, bJ, bK)
	a = m.M
	if x == bK {
		goto s
	}
	bL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bL {
		goto s
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bM
	if bM != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
s:
	bN = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bN {
		goto J
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bO
	if bO != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
J:
	if y != 0 {
		goto aA
	}
	A = f
	B = c
	C = 0
	D = w
	goto g
av:
	dc = m.Env.PyObject_GetAttr(m, ab, by)
	a = m.M
	f = dc
	goto aw
H:
	A = 0
	B = c
	C = cf
	D = w
	goto g
ax:
	bC = m.Env.PyErr_Occurred(m)
	a = m.M
	if bC == 0 {
		goto aB
	}
	df = m.G18
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = m.Env.PyErr_GivenExceptionMatches(m, bC, dg)
	a = m.M
	if dh == 0 {
		A = f
		B = c
		C = ac
		D = w
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aB:
	bD = Fn5426(m, aC)
	a = m.M
	if bD == 0 {
		A = f
		B = c
		C = ac
		D = w
		goto g
	}
	h = bD
	goto I
ay:
	aD = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bE {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bE + 1
aC:
	bF = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bF {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bF + 1
aD:
	bG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bG {
		goto K
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bH
	if bH != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
K:
	bI = b + 64
	N = aD
	x = aE
	bJ = 2
	goto az
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	dm = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[73])))
	if n == ad {
		Q = f
		R = y
		af = c
		S = ad
		T = w
		goto ag
	}
	bP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bP {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bP + 1
aE:
	dn = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[74])))
	d = m.Env.PyObject_Vectorcall(m, do, b+68, int32(-2147483647), n)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bQ {
		goto L
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bR
	if bR != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
L:
	bS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bS {
		goto M
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bT
	if bT != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
M:
	bU = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bU {
		goto N
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bV
	if bV != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
N:
	if d == 0 {
		cf = ad
		goto H
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dp = m.G34
	if O != dp {
		goto aF
	}
	bW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dq = m.G34
	if bW != dq {
		goto aG
	}
	d6 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	d7 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	dr = m.G9
	if base.F64_ne(d7, d6) != 0 {
		goto b
	}
	e = dr
a:
	cb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cb {
		goto O
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cc
	if cc != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
O:
	cd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cd {
		i = e
		goto f
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ce
	if ce != 0 {
		i = e
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = e
	goto f
t:
	ca = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ca {
		e = z
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ca + 1
	e = z
	goto a
u:
	d1 = m.G10
	z = d1
	goto t
v:
	d0 = m.G9
	if aM == 0 {
		z = d0
		goto t
	}
	goto u
c:
	b9 = m.Env.PyObject_RichCompare(m, c, d, int32(2))
	a = m.M
	if b9 != 0 {
		e = b9
		goto a
	}
	A = 0
	B = c
	C = d
	D = w
	goto g
aH:
	dY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dZ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aM = dY - dZ
	goto v
aI:
	dF = m.G14
	if O != dF {
		goto aJ
	}
	dG = m.G9
	if c == d {
		e = dG
		goto a
	}
	dH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dI = m.G14
	if dH != dI {
		goto c
	}
	dJ = m.G10
	dK = m.G9
	dL = m.Env.PyUnicode_Equal(m, c, d)
	a = m.M
	if dL != 0 {
		goto aK
	}
	b6 = dJ
aL:
	e = b6
	goto a
b:
	dE = m.G10
	e = dE
	goto a
aF:
	dv = m.G12
	if O != dv {
		goto aI
	}
	dw = m.G9
	if c == d {
		e = dw
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dx = m.G12
	if bY != dx {
		goto aM
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ae != aG {
		goto aN
	}
	P = int32(uint32(ae) >> 3)
aO:
	dy = m.G9
	if P == 0 {
		z = dy
		goto t
	}
	if P == 1 {
		goto aH
	}
	b3 = P<<2 + 8
	aH = c + b3
	aI = P
	aJ = d + b3
aP:
	dz = *(*int32)(unsafe.Add(a, uint32(aH)))
	dA = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = dz - dA
	if uint32(aI) < 2 {
		aM = aK
		goto v
	}
	b4 = -4
	if aK == 0 {
		aH = aH + b4
		aI = aI + -1
		aJ = aJ + b4
		goto aP
	}
	aM = aK
	goto v
aG:
	ds = m.G12
	if bW != ds {
		goto c
	}
	X = *(*float64)(unsafe.Add(a, uint32(c)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(aF) {
		goto aQ
	}
	dt = *(*int32)(unsafe.Add(a, uint32(d)+12))
	du = m.G9
	if base.F64_ne(X, base.F64_convert_i32_s(dt*(1-aF&3))) != 0 {
		goto b
	}
	e = du
	goto a
aQ:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(X)<<1) {
		goto b
	}
	bX = aF & 3
	if base.F64_ge(X, float64(0)) == 0 {
		goto aR
	}
	if 1 < uint32(bX) {
		goto b
	}
	if base.F64_lt(X, float64(1.073741824e+09)) == 0 {
		goto c
	}
	goto b
aR:
	if bX == 0 {
		goto b
	}
	if base.F64_gt(X, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	goto b
aM:
	dB = m.G34
	if bY != dB {
		goto c
	}
	Y = *(*float64)(unsafe.Add(a, uint32(d)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(aL) {
		goto aS
	}
	dC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dD = m.G9
	if base.F64_ne(Y, base.F64_convert_i32_s(dC*(1-aL&3))) != 0 {
		goto b
	}
	e = dD
	goto a
aN:
	bZ = 3
	b0 = ae & bZ
	if b0 != aG&bZ {
		goto u
	}
	b1 = 3
	b2 = int32(uint32(ae) >> (uint(b1) % 32))
	if base.B2i32(b2-int32(uint32(aG)>>(uint(b1)%32)) != 0)&base.B2i32(b0 != 1) != 0 {
		goto u
	}
	P = b2
	goto aO
aS:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(Y)<<1) {
		goto b
	}
	b5 = aL & 3
	if base.F64_ge(Y, float64(0)) == 0 {
		goto aT
	}
	if 1 < uint32(b5) {
		goto b
	}
	if base.F64_lt(Y, float64(1.073741824e+09)) != 0 {
		goto b
	}
	goto c
aT:
	if b5 == 0 {
		goto b
	}
	if base.F64_gt(Y, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	goto b
aJ:
	dM = m.G13
	if O != dM {
		goto aU
	}
	dN = m.G9
	if c == d {
		e = dN
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dO = m.G13
	if b7 != dO {
		goto aV
	}
	dP = Fn5620(m, c, d)
	a = m.M
	e = dP
	goto a
aK:
	b6 = dK
	goto aL
aU:
	dS = m.G36
	if O != dS {
		goto c
	}
	dT = m.G9
	if c == d {
		e = dT
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dU = m.G36
	if b8 != dU {
		goto aW
	}
	dV = Fn5622(m, c, d)
	a = m.M
	e = dV
	goto a
aV:
	dQ = m.G36
	if b7 != dQ {
		goto c
	}
	dR = Fn5621(m, c, d)
	a = m.M
	e = dR
	goto a
aW:
	dW = m.G13
	if b8 != dW {
		goto c
	}
	dX = Fn5623(m, c, d)
	a = m.M
	e = dX
	goto a
}
func Fn9064(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var L, cO, b, aD, cP, ac, cQ, w, aE, cR, aF, aG, cS, cT, cU, ad int32
	var cV, x, ae, aH, cW, cX, aI, cY, af, cZ, y, aJ, aK, c0, c1, c2 int32
	var aL, e, c3, aM, c4, aN, c5, c6, h, N, aO, c7, c8, ag, ah, aP int32
	var aQ, aR, aS, r, z, aT, aU, aV, O, aW, aX, aY, aZ, a0, a1, a2 int32
	var c9, ai, da, A, a3, db, a4, a5, dc, dd, de, aj, df, B, ak, a6 int32
	var dg, dh, a7, di, al, dj, C, a8, a9, dk, dl, dm, dn, ba, do, am int32
	var bb, i, dp, dq, an, ao, bc, bd, be, bf, D, s, bg, bh, bi, q int32
	var bj, bk, bl, bm, dr, bn, ds, dt, du, bo, bp, bq, dv, ap, dw, E int32
	var br, bs, dx, dy, dz, bt, aq, ar, bu, bv, f, dA, bw, dB, bx, dC int32
	var dD, j, P, by, dE, dF, as, at, bz, bA, bB, bC, t, F, bD, bE int32
	var bF, Q, bG, bH, bI, bJ, bK, bL, au, bM, dG, g, d, bN, k, av int32
	var dH, bO, bP, aw, bQ, G, bR, ax, bS, l, n, ay, bT, dI, az, dJ int32
	var H, bU, bV, dK, dL, dM, bW, o, dN, bX, dO, bY, dP, dQ, p, bZ int32
	var b0, dR, dS, aA, aB, b1, b2, b3, b4, u, I, b5, b6, b7, R, b8 int32
	var b9, ca, cb, cc, cd, ce, S, cf, cg, ch, ci, cj, ck, v, T, U int32
	var dT, dU, V, cl, cm, cn, co, cp, cq, J, cr, W, cs, ct, cu, cv int32
	var cw, cx, X, cy, cz, cA, Y, cB, cC, cD, Z, cE, cF, cG, aa, cH int32
	var cI, cJ, dV, aC, dW, K, cK, cL, dX, dY, dZ, cM, c, cN, ab int32
	_ = dU
	L = 0
	cO = m.G0
	b = cO - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = L
	aD = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[75])))
	ac = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[76])))
	cQ = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, cP, ac, cQ)
	a = m.M
	if w == L {
		goto ac
	}
	aE = *(*int32)(unsafe.Add(a, uint32(w)))
	if aE < 1073741824 {
		goto ad
	}
	cR = m.G5
	if w == cR {
		goto e
	}
d:
	cJ = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[75])))
	aC = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[76])))
	dW = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, dV, aC, dW)
	a = m.M
	if K == 0 {
		goto ae
	}
	cK = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cK {
		ab = K
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = cK + 1
	ab = K
f:
	m.G0 = b + 32
	return ab
a:
	cN = m.G1
	Fn8917(m, cN+19251, c, cN+2374)
	a = m.M
	ab = 0
	goto f
e:
	aI = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[75])))
	af = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[77])))
	cZ = *(*int32)(unsafe.Add(a, uint32(af)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, cY, af, cZ)
	a = m.M
	if y == 0 {
		goto af
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aJ {
		e = y
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aJ + 1
	e = y
z:
	c3 = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[78])))
	c4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(c4)+72))
	if aN == 0 {
		goto ag
	}
	c5 = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, e, aM)
	a = m.M
	h = c5
ah:
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	if h == 0 {
		goto ai
	}
	if 1073741823 < N {
		goto A
	}
	aO = N + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aO
	if aO != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	c7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c8 = m.G23
	if c7 == c8 {
		goto aj
	}
	r = 0
	z = h
	aT = b + 16
	aU = -2147483648
ak:
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	O = Fn8911(m, z, aT, aU)
	a = m.M
	if r == aV {
		goto g
	}
	aW = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aW {
		goto g
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aX
	if aX != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	aY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aY {
		goto B
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aZ
	if aZ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
B:
	if O != 0 {
		goto al
	}
	c = 234
	goto a
C:
	if 1073741823 < ae {
		goto D
	}
	aH = ae + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aH
	if aH != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	cW = m.G5
	if x != cW {
		goto d
	}
	goto e
ac:
	aG = m.Env.PyErr_Occurred(m)
	a = m.M
	if aG == 0 {
		goto E
	}
	cS = m.G18
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_GivenExceptionMatches(m, aG, cT)
	a = m.M
	if cU != 0 {
		goto am
	}
	c = 233
	goto a
ad:
	aF = aE + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = aF
	x = w
	ae = aF
	goto C
E:
	ad = Fn8930(m, ac)
	a = m.M
	if ad != 0 {
		goto an
	}
	c = 233
	goto a
am:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
an:
	cV = *(*int32)(unsafe.Add(a, uint32(ad)))
	x = ad
	ae = cV
	goto C
D:
	cX = m.G5
	if x != cX {
		goto d
	}
	goto e
af:
	aK = m.Env.PyErr_Occurred(m)
	a = m.M
	if aK == 0 {
		goto F
	}
	c0 = m.G18
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = m.Env.PyErr_GivenExceptionMatches(m, aK, c1)
	a = m.M
	if c2 != 0 {
		goto ao
	}
	c = 234
	goto a
F:
	aL = Fn8930(m, af)
	a = m.M
	if aL != 0 {
		e = aL
		goto z
	}
	c = 234
	goto a
ao:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto F
ag:
	c6 = m.Env.PyObject_GetAttr(m, e, aM)
	a = m.M
	h = c6
	goto ah
b:
	bN = *(*int32)(unsafe.Add(a, uint32(d)+92))
	k = *(*int32)(unsafe.Add(a, uint32(bN)))
	av = 0
	*(*int32)(unsafe.Add(a, uint32(bN))) = av
	if k == av {
		goto ap
	}
	dH = m.G5
	if k != dH {
		goto aq
	}
ap:
	if k == 0 {
		goto h
	}
	bO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bO {
		goto h
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bP
	if bP != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	bS = 0
	l = bS
	n = bS
	ay = av
ar:
	Fn8918(m, d, b+28, b+24, b+20)
	a = m.M
	bT = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[75])))
	az = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[77])))
	dJ = *(*int32)(unsafe.Add(a, uint32(az)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, dI, az, dJ)
	a = m.M
	if H == 0 {
		goto as
	}
	bU = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bU {
		o = H
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bU + 1
	o = H
G:
	dN = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[79])))
	dO = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(dO)+72))
	if bY == 0 {
		goto at
	}
	dP = m.T0[bY].(func(*base.Module, int32, int32) int32)(m, o, bX)
	a = m.M
	p = dP
au:
	if p == 0 {
		J = o
		goto H
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bZ {
		goto I
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b0
	if b0 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
I:
	dR = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dS = m.G23
	if dR == dS {
		goto av
	}
	u = 0
	I = p
	b5 = b + 16
	b6 = -2147483648
aw:
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	R = Fn8911(m, I, b5, b6)
	a = m.M
	if u == b7 {
		goto i
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b8 {
		goto i
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b9
	if b9 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	ca = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ca {
		goto J
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cb
	if cb != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
J:
	if R == 0 {
		goto j
	}
	cc = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cc {
		goto K
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cd
	if cd != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
K:
	ce = *(*int32)(unsafe.Add(a, uint32(d)+92))
	S = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = ay
	if S == 0 {
		goto k
	}
	cf = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cf {
		goto k
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cg
	if cg != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
k:
	if n == 0 {
		goto l
	}
	ch = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ch {
		goto l
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ci
	if ci != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
l:
	if l == 0 {
		goto m
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cj {
		goto m
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ck
	if ck != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	v = *(*int32)(unsafe.Add(a, uint32(b)+20))
	T = *(*int32)(unsafe.Add(a, uint32(b)+28))
	U = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if U == 0 {
		goto L
	}
	dT = *(*int32)(unsafe.Add(a, uint32(U)+20))
	if dT == v {
		goto L
	}
	dU = m.Env.PyException_SetTraceback(m, U, v)
	a = m.M
L:
	V = *(*int32)(unsafe.Add(a, uint32(d)+88))
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = U
	if V == 0 {
		goto n
	}
	cl = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cl {
		goto n
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cm
	if cm != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
n:
	if T == 0 {
		goto o
	}
	cn = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cn {
		goto o
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = co
	if co != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
o:
	if v == 0 {
		c = g
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cp {
		c = g
		goto a
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cq
	if cq != 0 {
		c = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	c = g
	goto a
M:
	dG = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g = 236
	d = dG
	goto b
p:
	dA = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[79])))
	dB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(dB)+72))
	if bx == 0 {
		goto ax
	}
	dC = m.T0[bx].(func(*base.Module, int32, int32) int32)(m, f, bw)
	a = m.M
	j = dC
ay:
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if j == 0 {
		goto az
	}
	if 1073741823 < P {
		goto N
	}
	by = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = by
	if by != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
N:
	dE = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dF = m.G23
	if dE == dF {
		goto aA
	}
	t = 0
	F = j
	bD = b + 16
	bE = -2147483648
aB:
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	Q = Fn8911(m, F, bD, bE)
	a = m.M
	if t == bF {
		goto q
	}
	bG = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bG {
		goto q
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bH
	if bH != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
q:
	bI = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bI {
		goto O
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bJ
	if bJ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
O:
	if Q != 0 {
		goto aC
	}
	c = 239
	goto a
aD:
	aq = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ar = 237
	bu = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bu {
		g = ar
		d = aq
		goto b
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bv
	if bv != 0 {
		g = ar
		d = aq
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	g = ar
	d = aq
	goto b
c:
	bq = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[75])))
	ap = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[77])))
	dw = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, dv, ap, dw)
	a = m.M
	if E == 0 {
		goto aE
	}
	br = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < br {
		f = E
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = br + 1
	f = E
	goto p
r:
	dp = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dq = m.G23
	if dp == dq {
		goto aF
	}
	D = i
	s = 0
	bg = b + 16
	bh = -2147483648
aG:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	q = Fn8911(m, D, bg, bh)
	a = m.M
	if s == bi {
		goto s
	}
	bj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bj {
		goto s
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bk
	if bk != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	bl = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bl {
		goto P
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bm
	if bm != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
P:
	if q != 0 {
		goto aH
	}
	dr = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g = 237
	d = dr
	goto b
ai:
	am = 234
	if 1073741823 < N {
		c = am
		goto a
	}
	bb = N + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bb
	if bb != 0 {
		c = am
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = am
	goto a
aj:
	ag = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aP {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aP + 1
aI:
	aQ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aQ {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aQ + 1
aJ:
	aR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aR {
		goto Q
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aS
	if aS != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Q:
	r = ah
	z = ag
	aT = b + 12
	aU = 1
	goto ak
al:
	a0 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < a0 {
		goto R
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = a1
	if a1 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
R:
	a2 = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[75])))
	ai = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[76])))
	da = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, c9, ai, da)
	a = m.M
	if A == 0 {
		goto aK
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(A)))
	if a3 < 1073741824 {
		goto aL
	}
	db = m.G5
	if A != db {
		goto c
	}
S:
	a7 = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[75])))
	al = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[80])))
	dj = *(*int32)(unsafe.Add(a, uint32(al)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, di, al, dj)
	a = m.M
	if C == 0 {
		goto aM
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a8 {
		i = C
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = a8 + 1
	i = C
	goto r
T:
	if 1073741823 < ak {
		goto U
	}
	a6 = ak + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a6
	if a6 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	dg = m.G5
	if B == dg {
		goto S
	}
	goto c
aK:
	a5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a5 == 0 {
		goto aN
	}
	dc = m.G18
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = m.Env.PyErr_GivenExceptionMatches(m, a5, dd)
	a = m.M
	if de == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aN:
	aj = Fn8930(m, ai)
	a = m.M
	if aj == 0 {
		goto M
	}
	df = *(*int32)(unsafe.Add(a, uint32(aj)))
	B = aj
	ak = df
	goto T
aL:
	a4 = a3 + 1
	*(*int32)(unsafe.Add(a, uint32(A))) = a4
	B = A
	ak = a4
	goto T
U:
	dh = m.G5
	if B != dh {
		goto c
	}
	goto S
aM:
	a9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a9 == 0 {
		goto V
	}
	dk = m.G18
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = m.Env.PyErr_GivenExceptionMatches(m, a9, dl)
	a = m.M
	if dm != 0 {
		goto aO
	}
	dn = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g = 237
	d = dn
	goto b
V:
	ba = Fn8930(m, al)
	a = m.M
	if ba != 0 {
		i = ba
		goto r
	}
	do = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g = 237
	d = do
	goto b
aO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto V
aF:
	an = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bc {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bc + 1
aP:
	bd = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bd {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bd + 1
aQ:
	be = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < be {
		goto W
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bf
	if bf != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
W:
	D = an
	s = ao
	bg = b + 12
	bh = 1
	goto aG
aH:
	bn = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[75])))
	dt = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[76])))
	du = m.Env.PyDict_SetItem(m, ds, dt, q)
	a = m.M
	if du < 0 {
		goto aD
	}
	bo = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bo {
		goto c
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bp
	if bp != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto c
aE:
	bs = m.Env.PyErr_Occurred(m)
	a = m.M
	if bs == 0 {
		goto X
	}
	dx = m.G18
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = m.Env.PyErr_GivenExceptionMatches(m, bs, dy)
	a = m.M
	if dz != 0 {
		goto aR
	}
	c = 239
	goto a
X:
	bt = Fn8930(m, ap)
	a = m.M
	if bt != 0 {
		f = bt
		goto p
	}
	c = 239
	goto a
aR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto X
ax:
	dD = m.Env.PyObject_GetAttr(m, f, bw)
	a = m.M
	j = dD
	goto ay
az:
	au = 239
	if 1073741823 < P {
		c = au
		goto a
	}
	bM = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bM
	if bM != 0 {
		c = au
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = au
	goto a
aA:
	as = *(*int32)(unsafe.Add(a, uint32(j)+8))
	at = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bz {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bz + 1
aS:
	bA = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bA {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bA + 1
aT:
	bB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bB {
		goto Y
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bC
	if bC != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
Y:
	t = at
	F = as
	bD = b + 12
	bE = 1
	goto aB
aC:
	bK = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bK {
		goto d
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bL
	if bL != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto d
aq:
	aw = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bQ {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bQ + 1
aU:
	G = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if G != 0 {
		goto aV
	}
	ax = 0
Z:
	l = ax
	n = aw
	ay = k
	goto ar
aV:
	bR = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bR {
		ax = G
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bR + 1
	ax = G
	goto Z
H:
	cr = *(*int32)(unsafe.Add(a, uint32(d)+92))
	W = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ay
	if W == 0 {
		goto t
	}
	cs = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cs {
		goto t
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ct
	if ct != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
t:
	if n == 0 {
		goto u
	}
	cu = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cu {
		goto u
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cv
	if cv != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
u:
	if l == 0 {
		goto v
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cw {
		goto v
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cx
	if cx != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	X = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if X == 0 {
		goto w
	}
	cy = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cy {
		goto w
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cz
	if cz != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
w:
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cA
	Y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if Y == cA {
		goto x
	}
	cB = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cB {
		goto x
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cC
	if cC != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
x:
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cD
	Z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if Z == cD {
		goto y
	}
	cE = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cE {
		goto y
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cF
	if cF != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
y:
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cG
	aa = 239
	if J == cG {
		c = aa
		goto a
	}
	cH = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cH {
		c = aa
		goto a
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cI
	if cI != 0 {
		c = aa
		goto a
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	c = aa
	goto a
j:
	J = 0
	goto H
as:
	bV = m.Env.PyErr_Occurred(m)
	a = m.M
	if bV == 0 {
		goto aW
	}
	dK = m.G18
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = m.Env.PyErr_GivenExceptionMatches(m, bV, dL)
	a = m.M
	if dM == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aW:
	bW = Fn8930(m, az)
	a = m.M
	if bW == 0 {
		goto j
	}
	o = bW
	goto G
at:
	dQ = m.Env.PyObject_GetAttr(m, o, bX)
	a = m.M
	p = dQ
	goto au
av:
	aA = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(p)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < b1 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = b1 + 1
aX:
	b2 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < b2 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = b2 + 1
aY:
	b3 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b3 {
		goto aa
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b4
	if b4 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aa:
	u = aB
	I = aA
	b5 = b + 12
	b6 = 1
	goto aw
ae:
	cL = m.Env.PyErr_Occurred(m)
	a = m.M
	if cL == 0 {
		goto ab
	}
	dX = m.G18
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = m.Env.PyErr_GivenExceptionMatches(m, cL, dY)
	a = m.M
	if dZ != 0 {
		goto aZ
	}
	c = 240
	goto a
ab:
	cM = Fn8930(m, aC)
	a = m.M
	if cM != 0 {
		ab = cM
		goto f
	}
	c = 240
	goto a
aZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ab
}
func Fn9079(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var L, cO, b, aD, cP, ac, cQ, w, aE, cR, aF, aG, cS, cT, cU, ad int32
	var cV, x, ae, aH, cW, cX, aI, cY, af, cZ, y, aJ, aK, c0, c1, c2 int32
	var aL, e, c3, aM, c4, aN, c5, c6, h, N, aO, c7, c8, ag, ah, aP int32
	var aQ, aR, aS, r, z, aT, aU, aV, O, aW, aX, aY, aZ, a0, a1, a2 int32
	var c9, ai, da, A, a3, db, a4, a5, dc, dd, de, aj, df, B, ak, a6 int32
	var dg, dh, a7, di, al, dj, C, a8, a9, dk, dl, dm, dn, ba, do, am int32
	var bb, i, dp, dq, an, ao, bc, bd, be, bf, D, s, bg, bh, bi, q int32
	var bj, bk, bl, bm, dr, bn, ds, dt, du, bo, bp, bq, dv, ap, dw, E int32
	var br, bs, dx, dy, dz, bt, aq, ar, bu, bv, f, dA, bw, dB, bx, dC int32
	var dD, j, P, by, dE, dF, as, at, bz, bA, bB, bC, t, F, bD, bE int32
	var bF, Q, bG, bH, bI, bJ, bK, bL, au, bM, dG, g, d, bN, k, av int32
	var dH, bO, bP, aw, bQ, G, bR, ax, bS, l, n, ay, bT, dI, az, dJ int32
	var H, bU, bV, dK, dL, dM, bW, o, dN, bX, dO, bY, dP, dQ, p, bZ int32
	var b0, dR, dS, aA, aB, b1, b2, b3, b4, u, I, b5, b6, b7, R, b8 int32
	var b9, ca, cb, cc, cd, ce, S, cf, cg, ch, ci, cj, ck, v, T, U int32
	var dT, dU, V, cl, cm, cn, co, cp, cq, J, cr, W, cs, ct, cu, cv int32
	var cw, cx, X, cy, cz, cA, Y, cB, cC, cD, Z, cE, cF, cG, aa, cH int32
	var cI, cJ, dV, aC, dW, K, cK, cL, dX, dY, dZ, cM, c, cN, ab int32
	_ = dU
	L = 0
	cO = m.G0
	b = cO - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = L
	aD = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[75])))
	ac = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[81])))
	cQ = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, cP, ac, cQ)
	a = m.M
	if w == L {
		goto ac
	}
	aE = *(*int32)(unsafe.Add(a, uint32(w)))
	if aE < 1073741824 {
		goto ad
	}
	cR = m.G5
	if w == cR {
		goto e
	}
d:
	cJ = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[75])))
	aC = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[81])))
	dW = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, dV, aC, dW)
	a = m.M
	if K == 0 {
		goto ae
	}
	cK = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cK {
		ab = K
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = cK + 1
	ab = K
f:
	m.G0 = b + 32
	return ab
a:
	cN = m.G1
	Fn8917(m, cN+29496, c, cN+2374)
	a = m.M
	ab = 0
	goto f
e:
	aI = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[75])))
	af = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[77])))
	cZ = *(*int32)(unsafe.Add(a, uint32(af)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, cY, af, cZ)
	a = m.M
	if y == 0 {
		goto af
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aJ {
		e = y
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aJ + 1
	e = y
z:
	c3 = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[78])))
	c4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(c4)+72))
	if aN == 0 {
		goto ag
	}
	c5 = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, e, aM)
	a = m.M
	h = c5
ah:
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	if h == 0 {
		goto ai
	}
	if 1073741823 < N {
		goto A
	}
	aO = N + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aO
	if aO != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	c7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c8 = m.G23
	if c7 == c8 {
		goto aj
	}
	r = 0
	z = h
	aT = b + 16
	aU = -2147483648
ak:
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	O = Fn8911(m, z, aT, aU)
	a = m.M
	if r == aV {
		goto g
	}
	aW = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aW {
		goto g
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aX
	if aX != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	aY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aY {
		goto B
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aZ
	if aZ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
B:
	if O != 0 {
		goto al
	}
	c = 356
	goto a
C:
	if 1073741823 < ae {
		goto D
	}
	aH = ae + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aH
	if aH != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	cW = m.G5
	if x != cW {
		goto d
	}
	goto e
ac:
	aG = m.Env.PyErr_Occurred(m)
	a = m.M
	if aG == 0 {
		goto E
	}
	cS = m.G18
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_GivenExceptionMatches(m, aG, cT)
	a = m.M
	if cU != 0 {
		goto am
	}
	c = 355
	goto a
ad:
	aF = aE + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = aF
	x = w
	ae = aF
	goto C
E:
	ad = Fn8930(m, ac)
	a = m.M
	if ad != 0 {
		goto an
	}
	c = 355
	goto a
am:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
an:
	cV = *(*int32)(unsafe.Add(a, uint32(ad)))
	x = ad
	ae = cV
	goto C
D:
	cX = m.G5
	if x != cX {
		goto d
	}
	goto e
af:
	aK = m.Env.PyErr_Occurred(m)
	a = m.M
	if aK == 0 {
		goto F
	}
	c0 = m.G18
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = m.Env.PyErr_GivenExceptionMatches(m, aK, c1)
	a = m.M
	if c2 != 0 {
		goto ao
	}
	c = 356
	goto a
F:
	aL = Fn8930(m, af)
	a = m.M
	if aL != 0 {
		e = aL
		goto z
	}
	c = 356
	goto a
ao:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto F
ag:
	c6 = m.Env.PyObject_GetAttr(m, e, aM)
	a = m.M
	h = c6
	goto ah
b:
	bN = *(*int32)(unsafe.Add(a, uint32(d)+92))
	k = *(*int32)(unsafe.Add(a, uint32(bN)))
	av = 0
	*(*int32)(unsafe.Add(a, uint32(bN))) = av
	if k == av {
		goto ap
	}
	dH = m.G5
	if k != dH {
		goto aq
	}
ap:
	if k == 0 {
		goto h
	}
	bO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bO {
		goto h
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bP
	if bP != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	bS = 0
	l = bS
	n = bS
	ay = av
ar:
	Fn8918(m, d, b+28, b+24, b+20)
	a = m.M
	bT = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[75])))
	az = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[77])))
	dJ = *(*int32)(unsafe.Add(a, uint32(az)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, dI, az, dJ)
	a = m.M
	if H == 0 {
		goto as
	}
	bU = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bU {
		o = H
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bU + 1
	o = H
G:
	dN = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[79])))
	dO = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(dO)+72))
	if bY == 0 {
		goto at
	}
	dP = m.T0[bY].(func(*base.Module, int32, int32) int32)(m, o, bX)
	a = m.M
	p = dP
au:
	if p == 0 {
		J = o
		goto H
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bZ {
		goto I
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b0
	if b0 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
I:
	dR = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dS = m.G23
	if dR == dS {
		goto av
	}
	u = 0
	I = p
	b5 = b + 16
	b6 = -2147483648
aw:
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	R = Fn8911(m, I, b5, b6)
	a = m.M
	if u == b7 {
		goto i
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b8 {
		goto i
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b9
	if b9 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	ca = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ca {
		goto J
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cb
	if cb != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
J:
	if R == 0 {
		goto j
	}
	cc = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cc {
		goto K
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cd
	if cd != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
K:
	ce = *(*int32)(unsafe.Add(a, uint32(d)+92))
	S = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = ay
	if S == 0 {
		goto k
	}
	cf = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cf {
		goto k
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cg
	if cg != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
k:
	if n == 0 {
		goto l
	}
	ch = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ch {
		goto l
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ci
	if ci != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
l:
	if l == 0 {
		goto m
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cj {
		goto m
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ck
	if ck != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	v = *(*int32)(unsafe.Add(a, uint32(b)+20))
	T = *(*int32)(unsafe.Add(a, uint32(b)+28))
	U = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if U == 0 {
		goto L
	}
	dT = *(*int32)(unsafe.Add(a, uint32(U)+20))
	if dT == v {
		goto L
	}
	dU = m.Env.PyException_SetTraceback(m, U, v)
	a = m.M
L:
	V = *(*int32)(unsafe.Add(a, uint32(d)+88))
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = U
	if V == 0 {
		goto n
	}
	cl = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cl {
		goto n
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cm
	if cm != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
n:
	if T == 0 {
		goto o
	}
	cn = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cn {
		goto o
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = co
	if co != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
o:
	if v == 0 {
		c = g
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cp {
		c = g
		goto a
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cq
	if cq != 0 {
		c = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	c = g
	goto a
M:
	dG = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g = 358
	d = dG
	goto b
p:
	dA = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[79])))
	dB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(dB)+72))
	if bx == 0 {
		goto ax
	}
	dC = m.T0[bx].(func(*base.Module, int32, int32) int32)(m, f, bw)
	a = m.M
	j = dC
ay:
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if j == 0 {
		goto az
	}
	if 1073741823 < P {
		goto N
	}
	by = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = by
	if by != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
N:
	dE = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dF = m.G23
	if dE == dF {
		goto aA
	}
	t = 0
	F = j
	bD = b + 16
	bE = -2147483648
aB:
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	Q = Fn8911(m, F, bD, bE)
	a = m.M
	if t == bF {
		goto q
	}
	bG = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bG {
		goto q
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bH
	if bH != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
q:
	bI = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bI {
		goto O
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bJ
	if bJ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
O:
	if Q != 0 {
		goto aC
	}
	c = 361
	goto a
aD:
	aq = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ar = 359
	bu = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bu {
		g = ar
		d = aq
		goto b
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bv
	if bv != 0 {
		g = ar
		d = aq
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	g = ar
	d = aq
	goto b
c:
	bq = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[75])))
	ap = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[77])))
	dw = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, dv, ap, dw)
	a = m.M
	if E == 0 {
		goto aE
	}
	br = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < br {
		f = E
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = br + 1
	f = E
	goto p
r:
	dp = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dq = m.G23
	if dp == dq {
		goto aF
	}
	D = i
	s = 0
	bg = b + 16
	bh = -2147483648
aG:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	q = Fn8911(m, D, bg, bh)
	a = m.M
	if s == bi {
		goto s
	}
	bj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bj {
		goto s
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bk
	if bk != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	bl = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bl {
		goto P
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bm
	if bm != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
P:
	if q != 0 {
		goto aH
	}
	dr = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g = 359
	d = dr
	goto b
ai:
	am = 356
	if 1073741823 < N {
		c = am
		goto a
	}
	bb = N + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bb
	if bb != 0 {
		c = am
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = am
	goto a
aj:
	ag = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aP {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aP + 1
aI:
	aQ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aQ {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aQ + 1
aJ:
	aR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aR {
		goto Q
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aS
	if aS != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Q:
	r = ah
	z = ag
	aT = b + 12
	aU = 1
	goto ak
al:
	a0 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < a0 {
		goto R
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = a1
	if a1 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
R:
	a2 = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[75])))
	ai = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[81])))
	da = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, c9, ai, da)
	a = m.M
	if A == 0 {
		goto aK
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(A)))
	if a3 < 1073741824 {
		goto aL
	}
	db = m.G5
	if A != db {
		goto c
	}
S:
	a7 = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[75])))
	al = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[82])))
	dj = *(*int32)(unsafe.Add(a, uint32(al)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, di, al, dj)
	a = m.M
	if C == 0 {
		goto aM
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a8 {
		i = C
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = a8 + 1
	i = C
	goto r
T:
	if 1073741823 < ak {
		goto U
	}
	a6 = ak + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a6
	if a6 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	dg = m.G5
	if B == dg {
		goto S
	}
	goto c
aK:
	a5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a5 == 0 {
		goto aN
	}
	dc = m.G18
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = m.Env.PyErr_GivenExceptionMatches(m, a5, dd)
	a = m.M
	if de == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aN:
	aj = Fn8930(m, ai)
	a = m.M
	if aj == 0 {
		goto M
	}
	df = *(*int32)(unsafe.Add(a, uint32(aj)))
	B = aj
	ak = df
	goto T
aL:
	a4 = a3 + 1
	*(*int32)(unsafe.Add(a, uint32(A))) = a4
	B = A
	ak = a4
	goto T
U:
	dh = m.G5
	if B != dh {
		goto c
	}
	goto S
aM:
	a9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a9 == 0 {
		goto V
	}
	dk = m.G18
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = m.Env.PyErr_GivenExceptionMatches(m, a9, dl)
	a = m.M
	if dm != 0 {
		goto aO
	}
	dn = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g = 359
	d = dn
	goto b
V:
	ba = Fn8930(m, al)
	a = m.M
	if ba != 0 {
		i = ba
		goto r
	}
	do = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g = 359
	d = do
	goto b
aO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto V
aF:
	an = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bc {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bc + 1
aP:
	bd = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bd {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bd + 1
aQ:
	be = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < be {
		goto W
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bf
	if bf != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
W:
	D = an
	s = ao
	bg = b + 12
	bh = 1
	goto aG
aH:
	bn = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[75])))
	dt = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[81])))
	du = m.Env.PyDict_SetItem(m, ds, dt, q)
	a = m.M
	if du < 0 {
		goto aD
	}
	bo = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bo {
		goto c
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bp
	if bp != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto c
aE:
	bs = m.Env.PyErr_Occurred(m)
	a = m.M
	if bs == 0 {
		goto X
	}
	dx = m.G18
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = m.Env.PyErr_GivenExceptionMatches(m, bs, dy)
	a = m.M
	if dz != 0 {
		goto aR
	}
	c = 361
	goto a
X:
	bt = Fn8930(m, ap)
	a = m.M
	if bt != 0 {
		f = bt
		goto p
	}
	c = 361
	goto a
aR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto X
ax:
	dD = m.Env.PyObject_GetAttr(m, f, bw)
	a = m.M
	j = dD
	goto ay
az:
	au = 361
	if 1073741823 < P {
		c = au
		goto a
	}
	bM = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bM
	if bM != 0 {
		c = au
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = au
	goto a
aA:
	as = *(*int32)(unsafe.Add(a, uint32(j)+8))
	at = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bz {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bz + 1
aS:
	bA = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bA {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bA + 1
aT:
	bB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bB {
		goto Y
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bC
	if bC != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
Y:
	t = at
	F = as
	bD = b + 12
	bE = 1
	goto aB
aC:
	bK = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bK {
		goto d
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bL
	if bL != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto d
aq:
	aw = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bQ {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bQ + 1
aU:
	G = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if G != 0 {
		goto aV
	}
	ax = 0
Z:
	l = ax
	n = aw
	ay = k
	goto ar
aV:
	bR = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bR {
		ax = G
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bR + 1
	ax = G
	goto Z
H:
	cr = *(*int32)(unsafe.Add(a, uint32(d)+92))
	W = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ay
	if W == 0 {
		goto t
	}
	cs = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cs {
		goto t
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ct
	if ct != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
t:
	if n == 0 {
		goto u
	}
	cu = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cu {
		goto u
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cv
	if cv != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
u:
	if l == 0 {
		goto v
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cw {
		goto v
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cx
	if cx != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	X = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if X == 0 {
		goto w
	}
	cy = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cy {
		goto w
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cz
	if cz != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
w:
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cA
	Y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if Y == cA {
		goto x
	}
	cB = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cB {
		goto x
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cC
	if cC != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
x:
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cD
	Z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if Z == cD {
		goto y
	}
	cE = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cE {
		goto y
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cF
	if cF != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
y:
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cG
	aa = 361
	if J == cG {
		c = aa
		goto a
	}
	cH = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cH {
		c = aa
		goto a
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cI
	if cI != 0 {
		c = aa
		goto a
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	c = aa
	goto a
j:
	J = 0
	goto H
as:
	bV = m.Env.PyErr_Occurred(m)
	a = m.M
	if bV == 0 {
		goto aW
	}
	dK = m.G18
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = m.Env.PyErr_GivenExceptionMatches(m, bV, dL)
	a = m.M
	if dM == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aW:
	bW = Fn8930(m, az)
	a = m.M
	if bW == 0 {
		goto j
	}
	o = bW
	goto G
at:
	dQ = m.Env.PyObject_GetAttr(m, o, bX)
	a = m.M
	p = dQ
	goto au
av:
	aA = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(p)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < b1 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = b1 + 1
aX:
	b2 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < b2 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = b2 + 1
aY:
	b3 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b3 {
		goto aa
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b4
	if b4 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aa:
	u = aB
	I = aA
	b5 = b + 12
	b6 = 1
	goto aw
ae:
	cL = m.Env.PyErr_Occurred(m)
	a = m.M
	if cL == 0 {
		goto ab
	}
	dX = m.G18
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = m.Env.PyErr_GivenExceptionMatches(m, cL, dY)
	a = m.M
	if dZ != 0 {
		goto aZ
	}
	c = 362
	goto a
ab:
	cM = Fn8930(m, aC)
	a = m.M
	if cM != 0 {
		ab = cM
		goto f
	}
	c = 362
	goto a
aZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ab
}
func Fn9530(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	eE = *(*int64)(unsafe.Add(a, uint32(ch)+uint32(_consts[83])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = T + 84038
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T + 100125
	cq = m.G15
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = m.Env.PyErr_Format(m, cr, T+99579, b)
	a = m.M
b:
	cf = m.G1
	Fn9343(m, cf+83051, 707, cf+2269)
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
	aX = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[85])))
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
	U = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[86])))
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
	cG = m.G14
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
	a9 = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[87])))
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
	Fn9327(m, q)
	a = m.M
	Fn9327(m, s)
	a = m.M
	Fn9327(m, r)
	a = m.M
	Fn9327(m, u)
	a = m.M
	Fn9327(m, v)
	a = m.M
	Fn9327(m, p)
	a = m.M
	ca = m.G1
	Fn9343(m, ca+83051, t, ca+2269)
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
	aT = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[84])))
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
	cj = Fn9435(m, l3, l1+l2<<2, b+64, as, b+60, l2, aq, ci+84038, as)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R + 84038
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R + 100125
	ck = m.G15
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_Format(m, cl, R+99579, b+32)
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
	Fn9343(m, b3+83051, 708, b3+2269)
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
	dn = m.G14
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
	bt = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[87])))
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
	dE = m.G14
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
	dS = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	G = Fn9355(m, dS, b+68, -2147483647)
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
	cH = m.G12
	if at != cH {
		goto au
	}
	cI = m.G12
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
	cL = m.G34
	if at == cL {
		cM = m.G34
		cN = *(*int32)(unsafe.Add(a, uint32(cM)+44))
		cO = m.T0[cN].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		W = cO
		goto z
	}
	cP = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[89])))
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
	cX = m.G14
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
	db = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ax
	F = Fn9355(m, db, b+68, -2147483647)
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
	cY = m.G12
	if av != cY {
		goto ay
	}
	cZ = m.G12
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
	c2 = m.G34
	if av == c2 {
		c3 = m.G34
		c4 = *(*int32)(unsafe.Add(a, uint32(c3)+44))
		c5 = m.T0[c4].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		Y = c5
		goto B
	}
	c6 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[89])))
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
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[90])))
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
	de = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = de
	df = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[94])))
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
	ad = Fn9453(m, b+64, ac, di+dj+dk+15, bi<<(uint(ay)%32)>>(uint(az)%32)+int32(uint32(bi)>>(uint(aA)%32))&ac|(bh<<(uint(ay)%32)>>(uint(az)%32)+int32(uint32(bh)>>(uint(aA)%32))&ac)|(bj<<(uint(ay)%32)>>(uint(az)%32)+int32(uint32(bj)>>(uint(aA)%32))&ac))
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
	do = m.G12
	if aB != do {
		goto aA
	}
	dp = m.G12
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
	ds = m.G34
	if aB == ds {
		dt = m.G34
		du = *(*int32)(unsafe.Add(a, uint32(dt)+44))
		dv = m.T0[du].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		ae = dv
		goto G
	}
	dw = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[89])))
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
	dF = m.G12
	if aD != dF {
		goto aB
	}
	dG = m.G12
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
	dJ = m.G34
	if aD == dJ {
		dK = m.G34
		dL = *(*int32)(unsafe.Add(a, uint32(dK)+44))
		dM = m.T0[dL].(func(*base.Module, int32) int32)(m, j)
		a = m.M
		ag = dM
		goto I
	}
	dN = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[89])))
	dP = m.Env.PyObject_Format(m, j, dO)
	a = m.M
	ag = dP
	goto I
at:
	dT = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[90])))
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
	bA = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[95])))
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
	eg = m.G14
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
	et = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[94])))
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
	an = Fn9453(m, b+64, 11, ez+eA+eB+eC+eD+18, bN<<(uint(K)%32)>>(uint(L)%32)+int32(uint32(bN)>>(uint(N)%32))&O|(bM<<(uint(K)%32)>>(uint(L)%32)+int32(uint32(bM)>>(uint(N)%32))&O)|(bO<<(uint(K)%32)>>(uint(L)%32)+int32(uint32(bO)>>(uint(N)%32))&O)|(bP<<(uint(K)%32)>>(uint(L)%32)+int32(uint32(bP)>>(uint(N)%32))&O)|(bQ<<(uint(K)%32)>>(uint(L)%32)+int32(uint32(bQ)>>(uint(N)%32))&O))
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
	dZ = m.G14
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
	bG = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[99])))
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
	d0 = m.G12
	if aH != d0 {
		goto aN
	}
	d1 = m.G12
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
	d4 = m.G34
	if aH == d4 {
		d5 = m.G34
		d6 = *(*int32)(unsafe.Add(a, uint32(d5)+44))
		d7 = m.T0[d6].(func(*base.Module, int32) int32)(m, k)
		a = m.M
		aj = d7
		goto P
	}
	d8 = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[89])))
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
	eh = m.G12
	if aJ != eh {
		goto aP
	}
	ei = m.G12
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
	el = m.G34
	if aJ == el {
		em = m.G34
		en = *(*int32)(unsafe.Add(a, uint32(em)+44))
		eo = m.T0[en].(func(*base.Module, int32) int32)(m, l)
		a = m.M
		al = eo
		goto R
	}
	ep = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[89])))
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
func Fn10139(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	eE = *(*int64)(unsafe.Add(a, uint32(do)+uint32(_consts[100])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = at + 34857
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = at + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = at + 100125
	dx = m.G15
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = m.Env.PyErr_Format(m, dy, at+99579, b+96)
	a = m.M
a:
	dm = m.G1
	Fn9973(m, dm+34822, 215, dm+2323)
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
	aM = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[106])))
	bi = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bi {
		c5 = aM
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bi + 1
	dD = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[106])))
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
	be = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[101])))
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
	dq = Fn10103(m, l3, l1+l2<<2, b+152, aL, b+148, l2, aJ, dp+34857, aL)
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
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ar + 34857
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ar + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ar + 100125
	dr = m.G15
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = m.Env.PyErr_Format(m, ds, ar+99579, b+128)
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
	Fn9973(m, c4+34822, am, c4+2323)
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
	ez = Fn10135(m)
	a = m.M
	if ez != 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a0
	eA = m.G1
	eB = m.G26
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = m.Env.PyErr_Format(m, eC, eA+42843, b+80)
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
	d2 = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[105])))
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
	Fn9973(m, bV+34822, 217, bV+2323)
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
	dF = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[103])))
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
	dH = m.G32
	if bo == dH {
		goto an
	}
	dI = m.G31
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
	a0 = dS + 20997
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
	dM = m.G26
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = m.Env.PyErr_Format(m, dN, dL+99663, b+48)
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
	by = 20997
az:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bx + by
	dP = m.G26
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = m.Env.PyErr_Format(m, dQ, bx+42843, b+64)
	a = m.M
	a9 = bw
	ba = aQ
	goto p
ay:
	by = 100125
	goto az
at:
	dU = m.G1
	u = m.T0[ay].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if u == 0 {
		a0 = dU + 100125
		a1 = 1
		aH = 0
		goto u
	}
	dV = m.G1
	W = m.T0[ay].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if W == 0 {
		a0 = dV + 20997
		a1 = 2
		aH = u
		goto u
	}
	bK = 0
	dW = m.T0[ay].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	dX = Fn10133(m, dW, 3)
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
	eu = Fn10135(m)
	a = m.M
	if eu != 0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aX
	ev = m.G1
	ew = m.G26
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = m.Env.PyErr_Format(m, ex, ev+42843, b+32)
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
	d4 = m.G32
	if b3 == d4 {
		goto aD
	}
	d5 = m.G31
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
	aX = ef + 20997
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
	d9 = m.G26
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = m.Env.PyErr_Format(m, ea, d8+99663, b)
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
	cc = 20997
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cb + cc
	ec = m.G26
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = m.Env.PyErr_Format(m, ed, cb+42843, b+16)
	a = m.M
aO:
	ad = f
	ae = d
	af = 222
	ag = i
	ah = c
	goto o
aP:
	cc = 100125
	goto aQ
aJ:
	eh = m.G1
	w = m.T0[aD].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if w == 0 {
		aX = eh + 100125
		aY = 0
		aZ = 1
		goto v
	}
	ei = m.G1
	ab = m.T0[aD].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if ab == 0 {
		aX = ei + 20997
		aY = w
		aZ = 2
		goto v
	}
	ej = m.T0[aD].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	ek = Fn10133(m, ej, 3)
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
func Fn10141(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	eE = *(*int64)(unsafe.Add(a, uint32(do)+uint32(_consts[100])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = at + 34857
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = at + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = at + 100125
	dx = m.G15
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = m.Env.PyErr_Format(m, dy, at+99579, b+96)
	a = m.M
a:
	dm = m.G1
	Fn9973(m, dm+34775, 249, dm+2323)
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
	aM = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[106])))
	bi = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bi {
		c5 = aM
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bi + 1
	dD = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[106])))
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
	be = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[101])))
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
	dq = Fn10103(m, l3, l1+l2<<2, b+152, aL, b+148, l2, aJ, dp+34857, aL)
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
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ar + 34857
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ar + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ar + 100125
	dr = m.G15
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = m.Env.PyErr_Format(m, ds, ar+99579, b+128)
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
	Fn9973(m, c4+34775, am, c4+2323)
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
	ez = Fn10135(m)
	a = m.M
	if ez != 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a0
	eA = m.G1
	eB = m.G26
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = m.Env.PyErr_Format(m, eC, eA+42843, b+80)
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
	d2 = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[105])))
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
	Fn9973(m, bV+34775, 251, bV+2323)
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
	dF = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[103])))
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
	dH = m.G32
	if bo == dH {
		goto an
	}
	dI = m.G31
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
	a0 = dS + 20997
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
	dM = m.G26
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = m.Env.PyErr_Format(m, dN, dL+99663, b+48)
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
	by = 20997
az:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bx + by
	dP = m.G26
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = m.Env.PyErr_Format(m, dQ, bx+42843, b+64)
	a = m.M
	a9 = bw
	ba = aQ
	goto p
ay:
	by = 100125
	goto az
at:
	dU = m.G1
	u = m.T0[ay].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if u == 0 {
		a0 = dU + 100125
		a1 = 1
		aH = 0
		goto u
	}
	dV = m.G1
	W = m.T0[ay].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if W == 0 {
		a0 = dV + 20997
		a1 = 2
		aH = u
		goto u
	}
	bK = 0
	dW = m.T0[ay].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	dX = Fn10133(m, dW, 3)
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
	eu = Fn10135(m)
	a = m.M
	if eu != 0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aX
	ev = m.G1
	ew = m.G26
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = m.Env.PyErr_Format(m, ex, ev+42843, b+32)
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
	d4 = m.G32
	if b3 == d4 {
		goto aD
	}
	d5 = m.G31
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
	aX = ef + 20997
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
	d9 = m.G26
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = m.Env.PyErr_Format(m, ea, d8+99663, b)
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
	cc = 20997
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cb + cc
	ec = m.G26
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = m.Env.PyErr_Format(m, ed, cb+42843, b+16)
	a = m.M
aO:
	ad = f
	ae = d
	af = 256
	ag = i
	ah = c
	goto o
aP:
	cc = 100125
	goto aQ
aJ:
	eh = m.G1
	w = m.T0[aD].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if w == 0 {
		aX = eh + 100125
		aY = 0
		aZ = 1
		goto v
	}
	ei = m.G1
	ab = m.T0[aD].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if ab == 0 {
		aX = ei + 20997
		aY = w
		aZ = 2
		goto v
	}
	ej = m.T0[aD].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	ek = Fn10133(m, ej, 3)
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
func Fn10232(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aY, df, b, dg, aA, aB, aZ, aC, dh, di, s, ac, dj, dk, dl, ad int32
	var a0, w, a1, dm, aD, dn, K, a2, do, ae, dp, dq, dr, a3, a4, a5 int32
	var a6, ds, dt, du, aE, dv, aF, L, a7, dw, dx, a8, dy, aG, dz, N int32
	var a9, ba, dA, dB, dC, bb, n, dD, bc, dE, bd, dF, dG, e, be, bf int32
	var bg, dH, aH, dI, O, bh, bi, dJ, dK, dL, bj, o, dM, bk, dN, bl int32
	var dO, dP, x, bm, bn, dQ, dR, aI, aJ, bo, bp, bq, br, bs, y, P int32
	var bt, dS, dT, z, bu, bv, bw, bx, by, bz, bA, bB, dU, dV, dW, bC int32
	var bD, bE, bF, dX, aK, dY, Q, bG, bH, dZ, d0, d1, bI, p, d2, bJ int32
	var d3, bK, d4, d5, q, bL, bM, d6, d7, aL, aM, bN, bO, bP, bQ, bR int32
	var A, R, bS, c, bT, bU, bV, bW, bX, bY, d8, d9, ea, eb, bZ, b0 int32
	var af, b1, b2, b3, b4, ag, b5, b6, aN, ec, ed, d, b7, b8, b9, ee int32
	var ef, ca, cb, ah, cc, eg, cd, aO, ce, cf, S, eh, ei, ej, ek, cg int32
	var ch, ci, el, em, en, ai, cj, aP, ck, cl, aQ, cm, T, U, cn, co int32
	var g, cp, cq, cr, eo, aR, r, V, ep, eq, cs, ct, cu, cv, cw, f int32
	var l, cx, cy, er, es, aS, cz, cA, aj, B, C, D, E, F, cB, cC int32
	var cD, ak, et, cE, eu, ev, cF, cG, cH, cI, cJ, ew, cK, cL, ex, ey int32
	var ez, aT, al, am, cM, cN, cO, cP, cQ, cR, cS, cT, G, H, I, J int32
	var cU, an, ao, ap, aq, cV, cW, W, X, Y, ar, as, at, cX, cY, au int32
	var cZ, c0, c1, c2, c3, Z, aa, c4, h, i, j, k, c5, aU, aV, aW int32
	var aX, av, aw, ax, ay, c6, c7, t, u, v, c8, c9, da, db, az, dc int32
	var dd, de, ab int32
	var eA int64
	_, _, _, _, _ = dl, dr, ek, en, ez
	aY = 0
	df = m.G0
	b = df - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aY
	dg = m.G1
	eA = *(*int64)(unsafe.Add(a, uint32(dg)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eA
	if l3 == aY {
		goto r
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aA < 0 {
		goto b
	}
	if aA == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto ad
	default:
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ae + 53082
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ae + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ae + 100125
	dp = m.G15
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = m.Env.PyErr_Format(m, dq, ae+99579, b+48)
	a = m.M
b:
	de = m.G1
	Fn9973(m, de+53069, 1244, de+2323)
	a = m.M
	ab = 0
f:
	m.G0 = b + 128
	return ab
g:
	if t == 0 {
		goto k
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c8 {
		goto k
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c9
	if c9 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
k:
	if u == 0 {
		goto l
	}
	da = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < da {
		goto l
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = db
	if db != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
l:
	az = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if az == 0 {
		ab = v
		goto f
	}
	dc = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dc {
		ab = v
		goto f
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dd
	if dd != 0 {
		ab = v
		goto f
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	ab = v
	goto f
t:
	c6 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < c6 {
		t = aw
		u = ax
		v = ay
		goto g
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = c7
	if c7 != 0 {
		t = aw
		u = ax
		v = ay
		goto g
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	t = aw
	u = ax
	v = ay
	goto g
u:
	if aU == 0 {
		t = aV
		u = aW
		v = aX
		goto g
	}
	av = aU
	aw = aV
	ax = aW
	ay = aX
	goto t
a:
	c5 = m.G1
	Fn9973(m, c5+53069, k, c5+2323)
	a = m.M
	aU = h
	aV = i
	aW = j
	aX = 0
	goto u
d:
	c4 = 0
	h = Z
	i = c4
	j = c4
	k = aa
	goto a
v:
	Z = 0
	aa = 1247
	goto d
m:
	Z = 0
	aa = 1248
	goto d
w:
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
	h = cZ
	i = c1
	j = c2
	k = c3
	goto a
x:
	cX = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cX {
		Z = ar
		aa = at
		goto d
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cY
	au = 0
	if cY != 0 {
		h = ar
		i = au
		j = au
		k = at
		goto a
	}
	cZ = ar
	c0 = as
	c1 = au
	c2 = au
	c3 = at
	goto w
h:
	if Y == 0 {
		Z = W
		aa = X
		goto d
	}
	ar = W
	as = Y
	at = X
	goto x
y:
	cV = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cV {
		W = an
		X = ap
		Y = aq
		goto h
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cW
	if cW != 0 {
		W = an
		X = ap
		Y = aq
		goto h
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	W = an
	X = ap
	Y = aq
	goto h
z:
	cU = 0
	an = cU
	ao = e
	ap = 1248
	aq = cU
	goto y
A:
	Z = 0
	aa = 1250
	goto d
e:
	if H == 0 {
		W = G
		X = I
		Y = J
		goto h
	}
	an = G
	ao = H
	ap = I
	aq = J
	goto y
B:
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
	G = cP
	H = cR
	I = cS
	J = cT
	goto e
af:
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cN
	cO = 1252
	if cN != 0 {
		G = c
		H = al
		I = cO
		J = am
		goto e
	}
	cP = c
	cQ = r
	cR = al
	cS = cO
	cT = am
	goto B
ag:
	h = c
	i = 0
	j = aT
	k = 1252
	goto a
C:
	cM = *(*int32)(unsafe.Add(a, uint32(r)))
	if cM <= 1073741823 {
		goto af
	}
	G = c
	H = al
	I = 1252
	J = am
	goto e
D:
	cI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cI {
		goto E
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cJ
	if cJ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
E:
	ew = Fn10135(m)
	a = m.M
	if ew != 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cH
	cK = m.G1
	if r != 0 {
		goto ai
	}
	cL = 20997
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cK + cL
	ex = m.G26
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = m.Env.PyErr_Format(m, ey, cK+42843, b+32)
	a = m.M
ah:
	aT = 0
	if r == aT {
		goto ag
	}
	al = aT
	am = 0
	goto C
ak:
	ak = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if ak != 0 {
		goto al
	}
	h = c
	i = bX
	j = 0
	k = 1254
	goto a
am:
	*(*int32)(unsafe.Add(a, uint32(aj)+16)) = aS
	cD = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cD {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = cD + 1
an:
	*(*int32)(unsafe.Add(a, uint32(aj)+20)) = l
	av = c
	aw = f
	ax = l
	ay = aj
	goto t
i:
	cB = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cB {
		h = B
		i = D
		j = E
		k = F
		goto a
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cC
	if cC == 0 {
		cZ = B
		c0 = C
		c1 = D
		c2 = E
		c3 = F
		goto w
	}
	h = B
	i = D
	j = E
	k = F
	goto a
F:
	if b5 == 0 {
		goto ak
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b6 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b6 + 1
ao:
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aN
	ec = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	d = m.Env.PyObject_VectorcallMethod(m, ed, b+112, int32(-2147483647), aN)
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b7 {
		goto G
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b8
	if b8 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	if d != 0 {
		goto ap
	}
	h = c
	i = aN
	j = 0
	k = 1252
	goto a
H:
	b1 = *(*int32)(unsafe.Add(a, uint32(af)))
	if b1 <= 1073741823 {
		goto aq
	}
	b2 = 0
	G = b2
	H = e
	I = 1248
	J = b2
	goto e
c:
	bF = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[110])))
	aK = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[111])))
	dY = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, dX, aK, dY)
	a = m.M
	if Q == 0 {
		goto ar
	}
	bG = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bG {
		p = Q
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bG + 1
	p = Q
I:
	d2 = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[113])))
	d3 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(d3)+72))
	if bK == 0 {
		goto as
	}
	d4 = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, p, bJ)
	a = m.M
	q = d4
at:
	if q != 0 {
		goto au
	}
	ar = 0
	as = p
	at = 1250
	goto x
n:
	a8 = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[110])))
	aG = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[114])))
	dz = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, dy, aG, dz)
	a = m.M
	if N == 0 {
		goto av
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a9 {
		n = N
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = a9 + 1
	n = N
J:
	dD = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[115])))
	dE = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(dE)+72))
	if bd == 0 {
		goto aw
	}
	dF = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, n, bc)
	a = m.M
	e = dF
ax:
	if e == 0 {
		af = n
		goto H
	}
	be = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < be {
		goto K
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bf
	if bf != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
K:
	bg = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[110])))
	aH = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[114])))
	dI = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, dH, aH, dI)
	a = m.M
	if O == 0 {
		goto ay
	}
	bh = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bh {
		o = O
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bh + 1
	o = O
L:
	dM = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[116])))
	dN = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(dN)+72))
	if bl == 0 {
		goto az
	}
	dO = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, o, bk)
	a = m.M
	x = dO
aA:
	if x == 0 {
		af = o
		goto H
	}
	bm = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bm {
		goto M
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bn
	if bn != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
M:
	dQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dR = m.G23
	if dQ == dR {
		goto aB
	}
	bs = b + 116
	y = 0
	P = e
	bt = -2147483646
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = x
	dS = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dT
	z = Fn9963(m, P, bs, bt)
	a = m.M
	if y == 0 {
		goto o
	}
	bu = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bu {
		goto o
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bv
	if bv != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
o:
	bw = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bw {
		goto N
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bx
	if bx != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
N:
	by = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < by {
		goto O
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bz
	if bz != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
O:
	if z == 0 {
		goto m
	}
	bA = 0
	bB = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[110])))
	dV = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[111])))
	dW = m.Env.PyDict_SetItem(m, dU, dV, z)
	a = m.M
	if bA <= dW {
		goto aD
	}
	bC = 0
	B = bA
	C = z
	D = bC
	E = bC
	F = 1248
	goto i
P:
	if 1073741823 < aF {
		goto Q
	}
	a7 = aF + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = a7
	if a7 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	dw = m.G5
	if L == dw {
		goto n
	}
	goto c
aE:
	a6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a6 == 0 {
		goto aF
	}
	ds = m.G18
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = m.Env.PyErr_GivenExceptionMatches(m, a6, dt)
	a = m.M
	if du == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aF:
	aE = Fn9980(m, aD)
	a = m.M
	if aE == 0 {
		goto v
	}
	dv = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = dv
	L = aE
	goto P
aG:
	a5 = a2 + 1
	*(*int32)(unsafe.Add(a, uint32(K))) = a5
	aF = a5
	L = K
	goto P
aH:
	if s == 0 {
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a3 {
		goto b
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a4
	if a4 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto b
p:
	a1 = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[110])))
	aD = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[111])))
	dn = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, dm, aD, dn)
	a = m.M
	if K == 0 {
		goto aE
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(K)))
	if a2 < 1073741824 {
		goto aG
	}
	do = m.G5
	if K == do {
		goto n
	}
	goto c
r:
	if l2 != 1 {
		goto ae
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	a0 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < a0 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = a0 + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ad
	w = ad
	goto p
s:
	aC = 0
	dh = m.G1
	di = Fn10103(m, l3, l1+l2<<2, b+112, aC, b+108, l2, aA, dh+53082, aC)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if di < aC {
		goto aH
	}
	if l2 != 0 {
		w = s
		goto p
	}
	if s != 0 {
		w = s
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ac + 53082
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ac + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ac + 100125
	dj = m.G15
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = m.Env.PyErr_Format(m, dk, ac+99579, b+80)
	a = m.M
	goto b
ad:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < aZ {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = aZ + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aB
	goto s
Q:
	dx = m.G5
	if L != dx {
		goto c
	}
	goto n
av:
	ba = m.Env.PyErr_Occurred(m)
	a = m.M
	if ba == 0 {
		goto aK
	}
	dA = m.G18
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = m.Env.PyErr_GivenExceptionMatches(m, ba, dB)
	a = m.M
	if dC == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aK:
	bb = Fn9980(m, aG)
	a = m.M
	if bb == 0 {
		goto m
	}
	n = bb
	goto J
aw:
	dG = m.Env.PyObject_GetAttr(m, n, bc)
	a = m.M
	e = dG
	goto ax
ay:
	bi = m.Env.PyErr_Occurred(m)
	a = m.M
	if bi == 0 {
		goto aL
	}
	dJ = m.G18
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = m.Env.PyErr_GivenExceptionMatches(m, bi, dK)
	a = m.M
	if dL == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aL:
	bj = Fn9980(m, aH)
	a = m.M
	if bj == 0 {
		goto z
	}
	o = bj
	goto L
az:
	dP = m.Env.PyObject_GetAttr(m, o, bk)
	a = m.M
	x = dP
	goto aA
aB:
	aI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bo {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bo + 1
aM:
	bp = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bp {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bp + 1
aN:
	bq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bq {
		goto R
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = br
	if br != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
R:
	bs = b + 112
	y = aJ
	P = aI
	bt = 3
	goto aC
aD:
	bD = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bD {
		goto c
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bE
	if bE != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto c
ar:
	bH = m.Env.PyErr_Occurred(m)
	a = m.M
	if bH == 0 {
		goto aO
	}
	dZ = m.G18
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = m.Env.PyErr_GivenExceptionMatches(m, bH, d0)
	a = m.M
	if d1 == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aO:
	bI = Fn9980(m, aK)
	a = m.M
	if bI == 0 {
		goto A
	}
	p = bI
	goto I
as:
	d5 = m.Env.PyObject_GetAttr(m, p, bJ)
	a = m.M
	q = d5
	goto at
au:
	bL = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bL {
		goto S
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bM
	if bM != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
S:
	d6 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	d7 = m.G23
	if d6 == d7 {
		goto aP
	}
	bR = b + 116
	A = 0
	R = q
	bS = -2147483647
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = A
	c = Fn9963(m, R, bR, bS)
	a = m.M
	if A == 0 {
		goto q
	}
	bT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bT {
		goto q
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bU
	if bU != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
q:
	bV = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bV {
		goto T
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bW
	if bW != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
T:
	bX = 0
	if c != 0 {
		goto aR
	}
	bY = 0
	h = bY
	i = bX
	j = bY
	k = 1250
	goto a
aP:
	aL = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bN {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bN + 1
aS:
	bO = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bO {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bO + 1
aT:
	bP = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bP {
		goto U
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bQ
	if bQ != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
U:
	bR = b + 112
	A = aM
	R = aL
	bS = 2
	goto aQ
aR:
	d8 = m.G9
	if c == d8 {
		goto V
	}
	d9 = m.G10
	if c == d9 {
		goto V
	}
	ea = m.G5
	if c != ea {
		goto aU
	}
V:
	eb = m.G9
	b5 = base.B2i32(c == eb)
	goto F
aU:
	bZ = 0
	b0 = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if bZ <= b0 {
		b5 = b0
		goto F
	}
	h = c
	i = 0
	j = bZ
	k = 1251
	goto a
aq:
	b3 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = b3
	b4 = 1248
	ag = 0
	if b3 != 0 {
		G = ag
		H = e
		I = b4
		J = ag
		goto e
	}
	cP = ag
	cQ = af
	cR = e
	cS = b4
	cT = ag
	goto B
ap:
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ee = m.G32
	if b9 == ee {
		goto aV
	}
	ef = m.G31
	if b9 != ef {
		goto aW
	}
	ca = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ca != 2 {
		S = ca
		goto W
	}
	cb = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cc {
		cd = cb
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = cc + 1
	eg = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cd = eg
aX:
	aO = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(aO)))
	if ce <= 1073741823 {
		cl = ah
		aQ = aO
		cm = ce
		goto X
	}
	T = ah
	U = aO
Y:
	cn = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cn {
		f = T
		l = U
		goto j
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = co
	if co == 0 {
		cu = d
		cv = T
		cw = U
		goto Z
	}
	f = T
	l = U
j:
	cx = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cx {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cx + 1
aY:
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cy
	er = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f
	aS = m.Env.PyObject_VectorcallMethod(m, es, b+112, int32(-2147483647), cy)
	a = m.M
	cz = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cz {
		goto aa
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cA
	if cA != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aa:
	if aS != 0 {
		goto aZ
	}
	h = c
	i = f
	j = l
	k = 1253
	goto a
Z:
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
	f = cv
	l = cw
	goto j
a0:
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
	eo = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(eo)+112))
	r = m.T0[aR].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if r != 0 {
		goto a1
	}
	cH = 0
	goto D
ac:
	cp = 0
	B = c
	C = d
	D = cp
	E = cp
	F = 1252
	goto i
aW:
	g = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if g != 0 {
		goto a0
	}
	goto ac
X:
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cm + 1
	T = cl
	U = aQ
	goto Y
a2:
	ai = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cj {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = cj + 1
a3:
	aP = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ck = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741824 <= ck {
		T = ai
		U = aP
		goto Y
	}
	cl = ai
	aQ = aP
	cm = ck
	goto X
W:
	if S < 3 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	eh = m.G1
	ei = m.G26
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = m.Env.PyErr_Format(m, ej, eh+99663, b)
	a = m.M
	goto ac
aV:
	cf = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cf == 2 {
		goto a2
	}
	S = cf
	goto W
a4:
	cg = 0
	if S < cg {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = S
	ch = m.G1
	if S == 1 {
		goto a6
	}
	ci = 20997
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ch + ci
	el = m.G26
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = m.Env.PyErr_Format(m, em, ch+42843, b+16)
	a = m.M
a5:
	B = c
	C = d
	D = cg
	E = 0
	F = 1252
	goto i
a6:
	ci = 100125
	goto a7
a1:
	V = m.T0[aR].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if V == 0 {
		cH = 1
		goto D
	}
	ep = m.T0[aR].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	eq = Fn10133(m, ep, 2)
	a = m.M
	if eq < 0 {
		al = V
		am = g
		goto C
	}
	cs = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cs {
		f = r
		l = V
		goto j
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ct
	if ct != 0 {
		f = r
		l = V
		goto j
	}
	cu = g
	cv = r
	cw = V
	goto Z
aZ:
	aj = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aj != 0 {
		goto am
	}
	B = c
	C = aS
	D = f
	E = l
	F = 1253
	goto i
al:
	et = m.G5
	cE = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < cE {
		goto a8
	}
	eu = m.G5
	*(*int32)(unsafe.Add(a, uint32(eu))) = cE + 1
a8:
	ev = m.G5
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = ev
	cF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cF {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = cF + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(ak)+20)) = w
	cG = 0
	aU = c
	aV = cG
	aW = cG
	aX = ak
	goto u
ai:
	cL = 100125
	goto aj
}
func Fn10240(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aY, df, b, dg, az, aA, aZ, aB, dh, di, p, ac, dj, dk, dl, ad int32
	var a0, h, a1, a2, dm, aC, dn, I, a3, do, ae, dp, dq, dr, a4, a5 int32
	var a6, a7, ds, dt, du, aD, dv, aE, J, a8, dw, dx, a9, dy, aF, dz int32
	var K, ba, bb, dA, dB, dC, bc, j, dD, bd, dE, be, dF, dG, f, bf int32
	var bg, bh, dH, aG, dI, L, bi, bj, dJ, dK, dL, bk, k, dM, bl, dN int32
	var bm, dO, dP, y, bn, bo, dQ, dR, aH, aI, bp, bq, br, bs, bt, z int32
	var N, bu, dS, dT, A, bv, bw, bx, by, bz, bA, bB, bC, dU, dV, dW int32
	var bD, bE, bF, dX, aJ, dY, O, bG, bH, dZ, d0, d1, bI, l, d2, bJ int32
	var d3, bK, d4, d5, n, bL, bM, d6, d7, aK, aL, bN, bO, bP, bQ, bR int32
	var B, P, bS, c, bT, bU, bV, bW, d8, d9, ea, eb, bX, bY, af, bZ int32
	var b0, b1, b2, ag, b3, b4, aM, ec, ed, d, b5, b6, b7, ee, ef, b8 int32
	var b9, ah, ca, eg, cb, aN, cc, cd, Q, eh, ei, ej, ek, ce, cf, cg int32
	var el, em, en, ai, ch, aO, ci, cj, aP, ck, R, S, cl, cm, g, cn int32
	var co, eo, aQ, o, T, ep, eq, cp, cq, cr, cs, ct, i, e, cu, cv int32
	var er, es, et, eu, cw, cx, aj, cy, cz, cA, cB, cC, ev, cD, cE, ew int32
	var ex, ey, aR, ak, al, cF, cG, cH, cI, cJ, cK, cL, cM, C, D, E int32
	var F, q, r, s, cN, cO, cP, cQ, G, aS, am, cR, ez, cS, eA, eB int32
	var cT, an, ao, ap, aq, cU, cV, U, V, W, ar, as, at, cW, cX, cY int32
	var cZ, c0, c1, c2, c3, t, u, v, aT, c4, X, Y, Z, aa, c5, aU int32
	var aV, aW, aX, au, av, aw, ax, c6, c7, w, H, x, c8, c9, da, db int32
	var ay, dc, dd, de, ab int32
	var eC int64
	_, _, _, _, _ = dl, dr, ek, en, ey
	aY = 0
	df = m.G0
	b = df - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aY
	dg = m.G1
	eC = *(*int64)(unsafe.Add(a, uint32(dg)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eC
	if l3 == aY {
		goto s
	}
	az = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if az < 0 {
		goto b
	}
	if az == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto ah
	default:
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ae + 5565
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ae + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ae + 100125
	dp = m.G15
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = m.Env.PyErr_Format(m, dq, ae+99579, b+48)
	a = m.M
b:
	de = m.G1
	Fn9973(m, de+5552, 1315, de+2323)
	a = m.M
	ab = 0
g:
	m.G0 = b + 128
	return ab
h:
	if x == 0 {
		goto k
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c8 {
		goto k
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c9
	if c9 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
k:
	da = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < da {
		goto u
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = db
	if db != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
u:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ay == 0 {
		ab = w
		goto g
	}
	dc = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dc {
		ab = w
		goto g
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dd
	if dd != 0 {
		ab = w
		goto g
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	ab = w
	goto g
v:
	c6 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < c6 {
		w = av
		H = aw
		x = ax
		goto h
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = c7
	if c7 != 0 {
		w = av
		H = aw
		x = ax
		goto h
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	w = av
	H = aw
	x = ax
	goto h
w:
	if aU == 0 {
		w = aV
		H = aW
		x = aX
		goto h
	}
	au = aU
	av = aV
	aw = aW
	ax = aX
	goto v
d:
	c5 = m.G1
	Fn9973(m, c5+5552, aa, c5+2323)
	a = m.M
	aU = X
	aV = 0
	aW = Y
	aX = Z
	goto w
l:
	c4 = 0
	X = c4
	Y = h
	Z = c4
	aa = aT
	goto d
x:
	aT = 1318
	goto l
m:
	aT = 1319
	goto l
a:
	X = t
	Y = h
	Z = u
	aa = v
	goto d
y:
	t = c2
	u = 0
	v = c3
	goto a
z:
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
	c2 = cZ
	c3 = c1
	goto y
A:
	cW = 0
	cX = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cX {
		t = ar
		u = cW
		v = at
		goto a
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cY
	if cY != 0 {
		t = ar
		u = cW
		v = at
		goto a
	}
	cZ = ar
	c0 = as
	c1 = at
	goto z
i:
	if W == 0 {
		c2 = U
		c3 = V
		goto y
	}
	ar = U
	as = W
	at = V
	goto A
B:
	cU = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cU {
		U = an
		V = ap
		W = aq
		goto i
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cV
	if cV != 0 {
		U = an
		V = ap
		W = aq
		goto i
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	U = an
	V = ap
	W = aq
	goto i
C:
	cT = 0
	an = cT
	ao = f
	ap = 1319
	aq = cT
	goto B
n:
	aT = 1321
	goto l
D:
	am = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if am != 0 {
		goto aj
	}
	X = c
	Y = G
	Z = aS
	aa = 1326
	goto d
E:
	t = c
	u = cQ
	v = 1323
	goto a
e:
	cN = 0
	cO = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cO {
		t = q
		u = cN
		v = s
		goto a
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cP
	if cP == 0 {
		cZ = q
		c0 = r
		c1 = s
		goto z
	}
	t = q
	u = cN
	v = s
	goto a
f:
	if D == 0 {
		U = C
		V = E
		W = F
		goto i
	}
	an = C
	ao = D
	ap = E
	aq = F
	goto B
F:
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
	C = cI
	D = cK
	E = cL
	F = cM
	goto f
G:
	if b3 != 0 {
		goto ak
	}
	G = h
	aS = 0
	goto D
H:
	bZ = *(*int32)(unsafe.Add(a, uint32(af)))
	if bZ <= 1073741823 {
		goto al
	}
	b0 = 0
	C = b0
	D = f
	E = 1319
	F = b0
	goto f
c:
	bF = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[110])))
	aJ = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[120])))
	dY = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, dX, aJ, dY)
	a = m.M
	if O == 0 {
		goto am
	}
	bG = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bG {
		l = O
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bG + 1
	l = O
I:
	d2 = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[121])))
	d3 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(d3)+72))
	if bK == 0 {
		goto an
	}
	d4 = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, l, bJ)
	a = m.M
	n = d4
ao:
	if n != 0 {
		goto ap
	}
	ar = 0
	as = l
	at = 1321
	goto A
o:
	a9 = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[110])))
	aF = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[114])))
	dz = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, dy, aF, dz)
	a = m.M
	if K == 0 {
		goto aq
	}
	ba = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ba {
		j = K
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ba + 1
	j = K
J:
	dD = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[115])))
	dE = *(*int32)(unsafe.Add(a, uint32(j)+4))
	be = *(*int32)(unsafe.Add(a, uint32(dE)+72))
	if be == 0 {
		goto ar
	}
	dF = m.T0[be].(func(*base.Module, int32, int32) int32)(m, j, bd)
	a = m.M
	f = dF
as:
	if f == 0 {
		af = j
		goto H
	}
	bf = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bf {
		goto K
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bg
	if bg != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
K:
	bh = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[110])))
	aG = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[114])))
	dI = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, dH, aG, dI)
	a = m.M
	if L == 0 {
		goto at
	}
	bi = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bi {
		k = L
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bi + 1
	k = L
L:
	dM = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[116])))
	dN = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(dN)+72))
	if bm == 0 {
		goto au
	}
	dO = m.T0[bm].(func(*base.Module, int32, int32) int32)(m, k, bl)
	a = m.M
	y = dO
av:
	if y == 0 {
		af = k
		goto H
	}
	bn = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bn {
		goto M
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bo
	if bo != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
M:
	dQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dR = m.G23
	if dQ == dR {
		goto aw
	}
	bt = b + 116
	z = 0
	N = f
	bu = -2147483646
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = y
	dS = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dT
	A = Fn9963(m, N, bt, bu)
	a = m.M
	if z == 0 {
		goto p
	}
	bv = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bv {
		goto p
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bw
	if bw != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
p:
	bx = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bx {
		goto N
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = by
	if by != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
N:
	bz = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bz {
		goto O
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bA
	if bA != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
O:
	if A == 0 {
		goto m
	}
	bB = 0
	bC = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[110])))
	dV = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[120])))
	dW = m.Env.PyDict_SetItem(m, dU, dV, A)
	a = m.M
	if bB <= dW {
		goto ay
	}
	q = bB
	r = A
	s = 1319
	goto e
P:
	if 1073741823 < aE {
		goto Q
	}
	a8 = aE + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a8
	if a8 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	dw = m.G5
	if J == dw {
		goto o
	}
	goto c
az:
	a7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a7 == 0 {
		goto aA
	}
	ds = m.G18
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = m.Env.PyErr_GivenExceptionMatches(m, a7, dt)
	a = m.M
	if du == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aA:
	aD = Fn9980(m, aC)
	a = m.M
	if aD == 0 {
		goto x
	}
	dv = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = dv
	J = aD
	goto P
aB:
	a6 = a3 + 1
	*(*int32)(unsafe.Add(a, uint32(I))) = a6
	aE = a6
	J = I
	goto P
aC:
	if p == 0 {
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a4 {
		goto b
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a5
	if a5 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto b
q:
	a1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a1 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = a1 + 1
aD:
	a2 = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[110])))
	aC = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[120])))
	dn = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, dm, aC, dn)
	a = m.M
	if I == 0 {
		goto az
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(I)))
	if a3 < 1073741824 {
		goto aB
	}
	do = m.G5
	if I == do {
		goto o
	}
	goto c
s:
	if l2 != 1 {
		goto ai
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	a0 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < a0 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = a0 + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ad
	h = ad
	goto q
t:
	aB = 0
	dh = m.G1
	di = Fn10103(m, l3, l1+l2<<2, b+112, aB, b+108, l2, az, dh+5565, aB)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if di < aB {
		goto aC
	}
	if l2 != 0 {
		h = p
		goto q
	}
	if p != 0 {
		h = p
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ac + 5565
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ac + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ac + 100125
	dj = m.G15
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = m.Env.PyErr_Format(m, dk, ac+99579, b+80)
	a = m.M
	goto b
ah:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < aZ {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = aZ + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aA
	goto t
Q:
	dx = m.G5
	if J != dx {
		goto c
	}
	goto o
aq:
	bb = m.Env.PyErr_Occurred(m)
	a = m.M
	if bb == 0 {
		goto aG
	}
	dA = m.G18
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = m.Env.PyErr_GivenExceptionMatches(m, bb, dB)
	a = m.M
	if dC == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aG:
	bc = Fn9980(m, aF)
	a = m.M
	if bc == 0 {
		goto m
	}
	j = bc
	goto J
ar:
	dG = m.Env.PyObject_GetAttr(m, j, bd)
	a = m.M
	f = dG
	goto as
at:
	bj = m.Env.PyErr_Occurred(m)
	a = m.M
	if bj == 0 {
		goto aH
	}
	dJ = m.G18
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = m.Env.PyErr_GivenExceptionMatches(m, bj, dK)
	a = m.M
	if dL == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aH:
	bk = Fn9980(m, aG)
	a = m.M
	if bk == 0 {
		goto C
	}
	k = bk
	goto L
au:
	dP = m.Env.PyObject_GetAttr(m, k, bl)
	a = m.M
	y = dP
	goto av
aw:
	aH = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bp {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bp + 1
aI:
	bq = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bq {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bq + 1
aJ:
	br = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < br {
		goto R
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bs
	if bs != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
R:
	bt = b + 112
	z = aI
	N = aH
	bu = 3
	goto ax
ay:
	bD = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bD {
		goto c
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bE
	if bE != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto c
am:
	bH = m.Env.PyErr_Occurred(m)
	a = m.M
	if bH == 0 {
		goto aK
	}
	dZ = m.G18
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = m.Env.PyErr_GivenExceptionMatches(m, bH, d0)
	a = m.M
	if d1 == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aK:
	bI = Fn9980(m, aJ)
	a = m.M
	if bI == 0 {
		goto n
	}
	l = bI
	goto I
an:
	d5 = m.Env.PyObject_GetAttr(m, l, bJ)
	a = m.M
	n = d5
	goto ao
ap:
	bL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bL {
		goto S
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bM
	if bM != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
S:
	d6 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	d7 = m.G23
	if d6 == d7 {
		goto aL
	}
	bR = b + 116
	B = 0
	P = n
	bS = -2147483647
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = B
	c = Fn9963(m, P, bR, bS)
	a = m.M
	if B == 0 {
		goto r
	}
	bT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bT {
		goto r
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bU
	if bU != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
r:
	bV = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bV {
		goto T
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bW
	if bW != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
T:
	if c == 0 {
		goto n
	}
	d8 = m.G9
	if c == d8 {
		goto U
	}
	d9 = m.G10
	if c == d9 {
		goto U
	}
	ea = m.G5
	if c != ea {
		goto aN
	}
U:
	eb = m.G9
	b3 = base.B2i32(c == eb)
	goto G
aL:
	aK = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bN {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bN + 1
aO:
	bO = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bO {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bO + 1
aP:
	bP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bP {
		goto V
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bQ
	if bQ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
V:
	bR = b + 112
	B = aL
	P = aK
	bS = 2
	goto aM
aN:
	bX = 0
	bY = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if bX <= bY {
		b3 = bY
		goto G
	}
	t = c
	u = bX
	v = 1322
	goto a
al:
	b1 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = b1
	b2 = 1319
	ag = 0
	if b1 != 0 {
		C = ag
		D = f
		E = b2
		F = ag
		goto f
	}
	cI = ag
	cJ = af
	cK = f
	cL = b2
	cM = ag
	goto F
ak:
	b4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b4 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b4 + 1
aQ:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aM
	ec = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	d = m.Env.PyObject_VectorcallMethod(m, ed, b+112, int32(-2147483647), aM)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b5 {
		goto W
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b6
	if b6 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
W:
	if d == 0 {
		cQ = aM
		goto E
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ee = m.G32
	if b7 == ee {
		goto aR
	}
	ef = m.G31
	if b7 != ef {
		goto aS
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if b8 != 2 {
		Q = b8
		goto X
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ca {
		cb = b9
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = ca + 1
	eg = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cb = eg
aT:
	aN = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(aN)))
	if cc <= 1073741823 {
		cj = ah
		aP = aN
		ck = cc
		goto Y
	}
	R = ah
	S = aN
Z:
	cl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cl {
		i = R
		e = S
		goto j
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cm
	if cm == 0 {
		cr = d
		cs = R
		ct = S
		goto aa
	}
	i = R
	e = S
j:
	cu = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cu {
		goto ab
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cv
	if cv != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ab:
	er = m.G9
	if e == er {
		goto ac
	}
	es = m.G10
	if e == es {
		goto ac
	}
	et = m.G5
	if e != et {
		goto aU
	}
ac:
	eu = m.G9
	cx = base.B2i32(e == eu)
aV:
	if cx == 0 {
		G = i
		aS = e
		goto D
	}
	aj = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aj != 0 {
		goto aW
	}
	X = c
	Y = i
	Z = e
	aa = 1325
	goto d
ad:
	cF = *(*int32)(unsafe.Add(a, uint32(o)))
	if cF <= 1073741823 {
		goto aX
	}
	C = c
	D = ak
	E = 1323
	F = al
	goto f
ae:
	cB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cB {
		goto af
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cC
	if cC != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
af:
	ev = Fn10135(m)
	a = m.M
	if ev != 0 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cA
	cD = m.G1
	if o != 0 {
		goto aZ
	}
	cE = 20997
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cD + cE
	ew = m.G26
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = m.Env.PyErr_Format(m, ex, cD+42843, b+32)
	a = m.M
aY:
	aR = 0
	if o == aR {
		cQ = aR
		goto E
	}
	ak = aR
	al = 0
	goto ad
aa:
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
	i = cs
	e = ct
	goto j
aS:
	g = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if g != 0 {
		goto a1
	}
	q = c
	r = d
	s = 1323
	goto e
Y:
	*(*int32)(unsafe.Add(a, uint32(aP))) = ck + 1
	R = cj
	S = aP
	goto Z
a2:
	ai = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ch = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ch {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = ch + 1
a3:
	aO = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ci = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741824 <= ci {
		R = ai
		S = aO
		goto Z
	}
	cj = ai
	aP = aO
	ck = ci
	goto Y
X:
	if Q < 3 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	eh = m.G1
	ei = m.G26
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = m.Env.PyErr_Format(m, ej, eh+99663, b)
	a = m.M
	q = c
	r = d
	s = 1323
	goto e
aR:
	cd = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cd == 2 {
		goto a2
	}
	Q = cd
	goto X
a4:
	ce = 1323
	if Q < 0 {
		q = c
		r = d
		s = ce
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Q
	cf = m.G1
	if Q == 1 {
		goto a5
	}
	cg = 20997
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cf + cg
	el = m.G26
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = m.Env.PyErr_Format(m, em, cf+42843, b+16)
	a = m.M
	q = c
	r = d
	s = ce
	goto e
a5:
	cg = 100125
	goto a6
a1:
	cn = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cn {
		goto ag
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = co
	if co != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ag:
	eo = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(eo)+112))
	o = m.T0[aQ].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if o == 0 {
		cA = 0
		goto ae
	}
	T = m.T0[aQ].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if T == 0 {
		cA = 1
		goto ae
	}
	ep = m.T0[aQ].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	eq = Fn10133(m, ep, 2)
	a = m.M
	if eq < 0 {
		ak = T
		al = g
		goto ad
	}
	cp = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cp {
		i = o
		e = T
		goto j
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cq
	if cq != 0 {
		i = o
		e = T
		goto j
	}
	cr = g
	cs = o
	ct = T
	goto aa
aU:
	cw = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= cw {
		cx = cw
		goto aV
	}
	X = c
	Y = i
	Z = e
	aa = 1324
	goto d
aW:
	cy = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cy {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cy + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(aj)+16)) = i
	cz = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cz {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cz + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(aj)+20)) = e
	au = c
	av = aj
	aw = i
	ax = e
	goto v
aZ:
	cE = 100125
	goto a0
aX:
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cG
	cH = 1323
	if cG != 0 {
		C = c
		D = ak
		E = cH
		F = al
		goto f
	}
	cI = c
	cJ = o
	cK = ak
	cL = cH
	cM = al
	goto F
aj:
	cR = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cR {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = cR + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(am)+16)) = G
	ez = m.G5
	cS = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < cS {
		goto ba
	}
	eA = m.G5
	*(*int32)(unsafe.Add(a, uint32(eA))) = cS + 1
ba:
	eB = m.G5
	*(*int32)(unsafe.Add(a, uint32(am)+20)) = eB
	aU = c
	aV = am
	aW = G
	aX = aS
	goto w
}
func Fn10496(m *base.Module, l0 int32, l1 int32) int32 {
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
	cT = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[123])))
	ao = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[124])))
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
	aX = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[123])))
	if H != cV {
		aq = aX
		goto h
	}
	at = aX
v:
	da = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[125])))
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
	df = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[123])))
	aw = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[126])))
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
	dl = m.G31
	if bk == dl {
		goto ag
	}
	dm = m.G32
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
	dq = m.G31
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
	dO = m.G23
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
	s = Fn10268(m, ag, af, ae)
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
	dP = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[123])))
	dQ = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[124])))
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
	dS = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[123])))
	aM = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[124])))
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
	d1 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[123])))
	aQ = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[124])))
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
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[127])))
	cB = Fn10388(m, d7, t)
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
	ea = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[123])))
	aS = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[124])))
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
	Fn10253(m, i)
	a = m.M
	ef = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn10253(m, ef)
	a = m.M
	Fn10253(m, k)
	a = m.M
	eg = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn10253(m, eg)
	a = m.M
	cP = m.G1
	Fn10278(m, cP+59624, j, cP+2424)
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
	ar = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[124])))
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
	a2 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[123])))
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
	cX = m.G18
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
	V = Fn10284(m, ao)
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
	a3 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[123])))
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
	c7 = m.G18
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
	as = Fn10284(m, ar)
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
	dc = m.G18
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
	av = Fn10284(m, au)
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
	dh = m.G18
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
	ax = Fn10284(m, aw)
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
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[128])))
	if dw == 0 {
		goto aM
	}
	dx = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	bB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bB {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bB + 1
aN:
	dy = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[124])))
	z = Fn10266(m, dz)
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
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[130])))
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
	dC = m.G14
	if bG == dC {
		goto S
	}
	dD = m.G5
	if r == dD {
		goto S
	}
	bH = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = bH + 21140
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dE
	dF = m.G15
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = m.Env.PyErr_Format(m, dG, bH+20768, b)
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
	ds = m.G27
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = Fn10305(m, by, dt)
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
	dI = m.G37
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	Fn10315(m, dJ, r, ad)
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
	dV = m.G18
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = m.Env.PyErr_GivenExceptionMatches(m, cw, dW)
	a = m.M
	if dX == 0 {
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aR:
	ak = Fn10284(m, aM)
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
	Fn10278(m, cf+59624, 716, cf+2424)
	a = m.M
	Fn10279(m, aE, b+24, b+20, b+28)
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
	d3 = m.G18
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = m.Env.PyErr_GivenExceptionMatches(m, cA, d4)
	a = m.M
	if d5 == 0 {
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aS:
	aR = Fn10284(m, aQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aR
	if aR == 0 {
		goto H
	}
	t = aR
	goto ay
az:
	d8 = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[131])))
	cC = Fn10389(m, t, d9)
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
	ec = m.G18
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
	aT = Fn10284(m, aS)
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
func Fn10510(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var V, cN, b, aI, aq, ar, aJ, as, aK, at, aL, cO, cP, C, cQ, aM int32
	var cR, aN, W, aO, cS, aP, cT, aQ, X, aR, cU, aS, cV, Y, aT, aU int32
	var Z, aV, au, av, I, aW, cW, aX, cX, aY, aZ, a0, cY, a1, cZ, a2 int32
	var aa, ab, aw, c0, a3, c1, J, c2, a4, a5, c3, c4, c5, a6, a7, ac int32
	var a8, a9, ad, ba, bb, bc, ae, af, bd, D, u, n, be, bf, bg, c6 int32
	var c7, c8, ax, c9, p, bh, bi, da, db, bj, bk, bl, bm, dc, dd, bn int32
	var de, bo, df, d, w, dg, dh, di, ay, dj, q, bp, bq, br, bs, dk int32
	var dl, bt, bu, bv, bw, dm, dn, bx, do, by, dp, c, x, dq, dr, ds int32
	var az, dt, r, bz, bA, bB, bC, du, dv, bD, bE, bF, bG, dw, dx, bH int32
	var dy, bI, dz, k, l, bJ, dA, dB, E, dC, dD, v, bK, bL, dE, dF int32
	var bM, bN, bO, bP, dG, dH, dI, dJ, aA, y, dK, dL, F, bQ, bR, z int32
	var bS, bT, bU, bV, dM, dN, G, A, bW, bX, bY, bZ, b0, dO, aB, dP int32
	var K, b1, b2, dQ, dR, dS, b3, B, s, b4, b5, b6, b7, b8, dT, aC int32
	var dU, L, b9, ca, dV, dW, dX, cb, o, dY, cc, dZ, cd, d0, d1, t int32
	var ag, ce, d2, d3, aD, aE, cf, cg, ch, ci, cj, ck, N, H, cl, cm int32
	var cn, co, cp, cq, cr, ah, ai, aj, cs, ct, O, P, Q, cu, cv, aF int32
	var aG, aH, e, f, g, h, i, j, cw, ak, R, al, am, S, T, cx int32
	var cy, cz, cA, cB, cC, cD, cE, cF, cG, an, cH, cI, ao, cJ, cK, ap int32
	var cL, cM, U int32
	var d4, d5 int64
	_, _ = c2, c5
	V = 0
	cN = m.G0
	b = cN - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	aI = m.G1
	d4 = *(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d5
	if l3 == V {
		goto o
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aq <= -1 {
		goto b
	}
	if aq == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto aa
	default:
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 92031
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J + 20997
	c2 = base.B2i32(l2 < 0)
	if l2 < 0 {
		goto ac
	}
	a4 = J + 4790
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a4
	if l2 < 0 {
		goto ae
	}
	a5 = 3
af:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a5
	c3 = m.G15
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = m.Env.PyErr_Format(m, c4, J+99579, b)
	a = m.M
b:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ac == 0 {
		goto e
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < a8 {
		goto e
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = a9
	if a9 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
e:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ad == 0 {
		goto f
	}
	ba = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ba {
		goto f
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bb
	if bb != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
f:
	bc = m.G1
	Fn10278(m, bc+92026, 909, bc+2424)
	a = m.M
	U = 0
c:
	m.G0 = b + 64
	return U
g:
	be = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < be {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = be + 1
ag:
	bf = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bf {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bf + 1
ah:
	bg = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bg {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bg + 1
ai:
	c6 = m.G5
	if D != c6 {
		d = D
		w = 0
		goto s
	}
	c7 = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[134])))
	ax = 0
	c9 = m.G5
	p = Fn10264(m, c8, ax, ax)
	a = m.M
	if p != 0 {
		goto aj
	}
	e = c9
	f = u
	g = n
	h = 0
	i = ax
	j = 919
a:
	cw = m.G1
	Fn10278(m, cw+92026, j, cw+2424)
	a = m.M
	ak = e
	R = 0
	al = f
	am = g
	S = h
	T = i
ak:
	if T == 0 {
		goto h
	}
	cx = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cx {
		goto h
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cy
	if cy != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
h:
	if S == 0 {
		goto i
	}
	cz = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cz {
		goto i
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cA
	if cA != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
i:
	cB = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cB {
		goto t
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cC
	if cC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
t:
	cD = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cD {
		goto u
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cE
	if cE != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
u:
	cF = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cF {
		goto v
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cG
	if cG != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
v:
	an = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if an == 0 {
		goto j
	}
	cH = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cH {
		goto j
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cI
	if cI != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
j:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ao == 0 {
		goto k
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cJ {
		goto k
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cK
	if cK != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
k:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ap == 0 {
		U = R
		goto c
	}
	cL = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cL {
		U = R
		goto c
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cM
	if cM != 0 {
		U = R
		goto c
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	U = R
	goto c
d:
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bd
	D = ae
	u = af
	n = bd
	goto g
al:
	if C == 0 {
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a6 {
		goto b
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a7
	if a7 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto b
o:
	switch l2 {
	case 0:
		goto am
	case 1:
		au = 0
		av = V
		goto w
	case 2:
		aU = V
		goto x
	case 3:
		goto an
	default:
		goto ab
	}
p:
	cO = m.G1
	cP = Fn10378(m, l3, l1+l2<<2, b+32, b+48, l2, aq, cO+92031)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if cP < 0 {
		goto al
	}
	if C != 0 {
		W = C
		goto ao
	}
	cQ = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < aM {
		goto ap
	}
	cR = m.G5
	*(*int32)(unsafe.Add(a, uint32(cR))) = aM + 1
ap:
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aN
	W = aN
ao:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aO != 0 {
		X = aO
		goto aq
	}
	cS = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < aP {
		goto ar
	}
	cT = m.G5
	*(*int32)(unsafe.Add(a, uint32(cT))) = aP + 1
ar:
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aQ
	X = aQ
aq:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aR != 0 {
		D = W
		u = X
		n = aR
		goto g
	}
	cU = m.G5
	aS = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < aS {
		ae = W
		af = X
		goto d
	}
	cV = m.G5
	*(*int32)(unsafe.Add(a, uint32(cV))) = aS + 1
	ae = W
	af = X
	goto d
q:
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	aL = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aL {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aL + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = at
	goto p
r:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aK {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aK + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = as
	goto q
aa:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aJ {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aJ + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ar
	goto r
y:
	if aw != 0 {
		D = aa
		u = ab
		n = aw
		goto g
	}
	c0 = m.G5
	a3 = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < a3 {
		ae = aa
		af = ab
		goto d
	}
	c1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c1))) = a3 + 1
	ae = aa
	af = ab
	goto d
z:
	cY = m.G5
	a1 = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < a1 {
		goto av
	}
	cZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cZ))) = a1 + 1
av:
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a2
	aa = aZ
	ab = a2
	aw = a0
	goto y
am:
	cW = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < aX {
		goto aw
	}
	cX = m.G5
	*(*int32)(unsafe.Add(a, uint32(cX))) = aX + 1
aw:
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aY
	aZ = aY
	a0 = 0
	goto z
w:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	aW = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aW {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aW + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = I
	if au == 0 {
		aZ = I
		a0 = av
		goto z
	}
	aa = I
	ab = au
	aw = av
	goto y
x:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aV {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aV + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Z
	au = Z
	av = aU
	goto w
an:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aT {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aT + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Y
	aU = Y
	goto x
ac:
	a4 = J + 5543
	goto ad
ae:
	a5 = 0
	goto af
s:
	dg = m.G5
	if u == dg {
		goto aA
	}
	c = u
	x = w
aB:
	dq = m.G5
	if n != dq {
		k = n
		l = x
		goto A
	}
	dr = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[134])))
	az = 0
	dt = m.G5
	r = Fn10264(m, ds, az, az)
	a = m.M
	if r != 0 {
		goto aC
	}
	e = d
	f = c
	g = dt
	h = az
	i = x
	j = 925
	goto a
aj:
	bh = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bh {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bh + 1
aD:
	bi = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = da
	db = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p
	bj = 0
	bk = m.Env.PyObject_VectorcallMethod(m, db, b+32, int32(-2147483646), bj)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bl {
		goto B
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bm
	if bm != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
B:
	dc = m.G5
	if bk == 0 {
		e = dc
		f = u
		g = n
		h = bj
		i = p
		j = 920
		goto a
	}
	dd = m.G5
	bn = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < bn {
		goto C
	}
	de = m.G5
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = bo
	if bo != 0 {
		goto C
	}
	df = m.G5
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
C:
	d = bk
	w = p
	goto s
aA:
	dh = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[134])))
	ay = 0
	dj = m.G5
	q = Fn10264(m, di, ay, ay)
	a = m.M
	if q == 0 {
		e = d
		f = dj
		g = n
		h = ay
		i = w
		j = 922
		goto a
	}
	if w == 0 {
		goto l
	}
	bp = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bp {
		goto l
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bq
	if bq != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
l:
	br = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < br {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = br + 1
aE:
	bs = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	bt = 0
	bu = m.Env.PyObject_VectorcallMethod(m, dl, b+32, int32(-2147483646), bt)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bv {
		goto D
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bw
	if bw != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
D:
	dm = m.G5
	if bu == 0 {
		e = d
		f = dm
		g = n
		h = bt
		i = q
		j = 923
		goto a
	}
	dn = m.G5
	bx = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < bx {
		goto E
	}
	do = m.G5
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = by
	if by != 0 {
		goto E
	}
	dp = m.G5
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
E:
	c = bu
	x = q
	goto aB
A:
	bJ = 0
	dA = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[137])))
	E = Fn10464(m, d, dB, bJ)
	a = m.M
	if E != 0 {
		goto aF
	}
	e = d
	f = c
	g = k
	h = bJ
	i = l
	j = 927
	goto a
aC:
	if x == 0 {
		goto m
	}
	bz = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bz {
		goto m
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bA
	if bA != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
m:
	bB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bB {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bB + 1
aG:
	bC = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r
	bD = 0
	bE = m.Env.PyObject_VectorcallMethod(m, dv, b+32, int32(-2147483646), bD)
	a = m.M
	bF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bF {
		goto F
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bG
	if bG != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
F:
	dw = m.G5
	if bE == 0 {
		e = d
		f = c
		g = dw
		h = bD
		i = r
		j = 926
		goto a
	}
	dx = m.G5
	bH = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < bH {
		goto G
	}
	dy = m.G5
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = bI
	if bI != 0 {
		goto G
	}
	dz = m.G5
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
G:
	k = bE
	l = r
	goto A
aF:
	dC = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[138])))
	v = m.Env.PyNumber_Lshift(m, E, dD)
	a = m.M
	if v != 0 {
		goto aH
	}
	O = E
	P = 0
	Q = 927
H:
	cu = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cu {
		e = d
		f = c
		g = k
		h = P
		i = l
		j = Q
		goto a
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cv
	if cv != 0 {
		e = d
		f = c
		g = k
		h = P
		i = l
		j = Q
		goto a
	}
	aF = O
	aG = P
	aH = Q
I:
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	e = d
	f = c
	g = k
	h = aG
	i = l
	j = aH
	goto a
aH:
	bK = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bK {
		goto J
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bL
	if bL != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
J:
	dE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dF = m.G12
	if dE != dF {
		goto aI
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bM&1 == 0 {
		goto aJ
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bN {
		y = c
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bN + 1
	y = c
K:
	dK = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[140])))
	F = m.Env.PyNumber_Lshift(m, y, dL)
	a = m.M
	if F != 0 {
		goto aK
	}
	ah = y
	ai = v
	aj = 928
aL:
	cs = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cs {
		e = d
		f = c
		g = k
		h = ai
		i = l
		j = aj
		goto a
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ct
	if ct == 0 {
		aF = ah
		aG = ai
		aH = aj
		goto I
	}
	e = d
	f = c
	g = k
	h = ai
	i = l
	j = aj
	goto a
L:
	if aA != 0 {
		y = aA
		goto K
	}
	e = d
	f = c
	g = k
	h = v
	i = l
	j = 928
	goto a
aI:
	dH = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[139])))
	dJ = m.Env.PyNumber_And(m, c, dI)
	a = m.M
	aA = dJ
	goto L
aJ:
	bO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bM&2 == 0 {
		bP = bO
		goto aM
	}
	bP = 1073741824 - bO
aM:
	dG = m.Env.PyLong_FromLong(m, bP&4095)
	a = m.M
	aA = dG
	goto L
aK:
	bQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bQ {
		goto M
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bR
	if bR != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
M:
	z = Fn10392(m, v, F, 1)
	a = m.M
	if z == 0 {
		O = F
		P = v
		Q = 928
		goto H
	}
	bS = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bS {
		goto N
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bT
	if bT != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
N:
	bU = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bU {
		goto O
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bV
	if bV != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
O:
	dM = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[141])))
	G = Fn10464(m, k, dN, 0)
	a = m.M
	if G == 0 {
		e = d
		f = c
		g = k
		h = z
		i = l
		j = 929
		goto a
	}
	A = Fn10392(m, z, G, 1)
	a = m.M
	if A == 0 {
		ah = G
		ai = z
		aj = 929
		goto aL
	}
	bW = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bW {
		goto P
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bX
	if bX != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
P:
	bY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bY {
		goto Q
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bZ
	if bZ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
Q:
	b0 = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[123])))
	aB = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[142])))
	dP = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, dO, aB, dP)
	a = m.M
	if K == 0 {
		goto aN
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < b1 {
		B = K
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = b1 + 1
	B = K
R:
	s = Fn10392(m, A, B, 1)
	a = m.M
	if s != 0 {
		goto aO
	}
	O = B
	P = A
	Q = 931
	goto H
S:
	e = d
	f = c
	g = k
	h = A
	i = l
	j = 931
	goto a
aN:
	b2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b2 == 0 {
		goto aP
	}
	dQ = m.G18
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = m.Env.PyErr_GivenExceptionMatches(m, b2, dR)
	a = m.M
	if dS == 0 {
		goto S
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aP:
	b3 = Fn10284(m, aB)
	a = m.M
	if b3 == 0 {
		goto S
	}
	B = b3
	goto R
aO:
	b4 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b4 {
		goto T
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = b5
	if b5 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
T:
	b6 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b6 {
		goto U
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b7
	if b7 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
U:
	b8 = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[123])))
	aC = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[143])))
	dU = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, dT, aC, dU)
	a = m.M
	if L == 0 {
		goto aQ
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b9 {
		o = L
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = b9 + 1
	o = L
V:
	dY = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[144])))
	dZ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(dZ)+72))
	if cd == 0 {
		goto aR
	}
	d0 = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, o, cc)
	a = m.M
	t = d0
aS:
	ag = *(*int32)(unsafe.Add(a, uint32(o)))
	if t == 0 {
		goto aT
	}
	if 1073741823 < ag {
		goto W
	}
	ce = ag + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ce
	if ce != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
W:
	d2 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	d3 = m.G23
	if d2 == d3 {
		goto aU
	}
	cj = b + 36
	ck = -2147483647
	N = t
	H = 0
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H
	cl = Fn10268(m, N, cj, ck)
	a = m.M
	if H == 0 {
		goto n
	}
	cm = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cm {
		goto n
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cn
	if cn != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
n:
	co = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < co {
		goto X
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cp
	if cp != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
X:
	if cl != 0 {
		ak = d
		R = cl
		al = c
		am = k
		S = s
		T = l
		goto ak
	}
	e = d
	f = c
	g = k
	h = s
	i = l
	j = 932
	goto a
aQ:
	ca = m.Env.PyErr_Occurred(m)
	a = m.M
	if ca == 0 {
		goto Y
	}
	dV = m.G18
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = m.Env.PyErr_GivenExceptionMatches(m, ca, dW)
	a = m.M
	if dX != 0 {
		goto aW
	}
	e = d
	f = c
	g = k
	h = s
	i = l
	j = 932
	goto a
Y:
	cb = Fn10284(m, aC)
	a = m.M
	if cb != 0 {
		o = cb
		goto V
	}
	e = d
	f = c
	g = k
	h = s
	i = l
	j = 932
	goto a
aW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Y
aR:
	d1 = m.Env.PyObject_GetAttr(m, o, cc)
	a = m.M
	t = d1
	goto aS
aT:
	if ag <= 1073741823 {
		goto aX
	}
	e = d
	f = c
	g = k
	h = s
	i = l
	j = 932
	goto a
aU:
	aD = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cf {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = cf + 1
aY:
	cg = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cg {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = cg + 1
aZ:
	ch = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ch {
		goto Z
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ci
	if ci != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
Z:
	cj = b + 32
	ck = 2
	N = aD
	H = aE
	goto aV
aX:
	cq = ag + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cq
	cr = 932
	if cq != 0 {
		e = d
		f = c
		g = k
		h = s
		i = l
		j = cr
		goto a
	}
	aF = o
	aG = s
	aH = cr
	goto I
}
func Fn11234(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cU = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cU
	d0 = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[149])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 41151
	dh = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aa
	}
	bj = v + 4790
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
	bl = v + 20997
af:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bl
	di = m.G15
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = m.Env.PyErr_Format(m, dj, v+99579, b)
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
	Fn10885(m, bs+41135, 1885, bs+2805)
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
	Fn10885(m, cD+41135, l, cD+2805)
	a = m.M
	z = 0
	A = n
	G = o
	H = p
	goto l
F:
	do = m.G5
	bv = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[150])))
	T = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[151])))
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
	bz = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[152])))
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
	dB = m.G23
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
	V = Fn10894(m, B, bG, bH)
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
	df = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[153])))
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
	cW = Fn11038(m, l3, l1+l2<<2, b+64, b+96, l2, ah, cV+41151)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 41151
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 100125
	c4 = m.G15
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = m.Env.PyErr_Format(m, c5, J+99579, b+32)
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
	bj = v + 5543
	goto ab
ac:
	bk = 1
	goto ad
ae:
	bl = v + 100125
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
	dT = m.G31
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
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[154])))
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
	dO = m.G31
	if b8 == dO {
		goto aS
	}
	dP = m.G32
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
	bS = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[155])))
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
	dN = m.G23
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
	X = Fn10894(m, C, bZ, b0)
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
	dr = m.G18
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
	by = Fn10904(m, T)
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
	dF = m.G18
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = m.Env.PyErr_GivenExceptionMatches(m, bQ, dG)
	a = m.M
	if dH == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a2:
	bR = Fn10904(m, T)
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
	dV = m.G27
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = Fn10925(m, co, dW)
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
