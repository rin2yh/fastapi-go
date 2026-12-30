//go:build !arm64 && !amd64

package p84

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p83"
	"unsafe"
)

func Fn1329(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ba, dB, b, dC, ar, as, bb, at, dD, dE, r, aa, dF, dG, dH, ab int32
	var bc, h, bd, be, dI, au, dJ, B, bf, ac, dK, dL, dM, bg, bh, bi int32
	var dN, dO, dP, bj, k, dQ, dR, av, aw, bk, bl, bm, bn, C, bo, v int32
	var bp, dS, dT, c, bq, br, bs, bt, bu, dU, dV, bv, bw, ad, bx, dW int32
	var ax, ae, by, dX, bz, ay, bA, bB, D, dY, dZ, d0, d1, az, bC, bD int32
	var bE, d2, d3, d4, af, bF, ag, bG, aA, bH, bI, bJ, aB, bK, E, F int32
	var G, bL, bM, f, bN, bO, d5, bP, d6, ah, w, d7, x, d8, H, bQ int32
	var d9, ea, bR, bS, bT, bU, bV, bW, l, g, i, bX, bY, bZ, eb, aC int32
	var ec, I, b0, b1, ed, ee, ef, b2, n, eg, eh, aD, aE, b3, b4, b5 int32
	var b6, y, J, b7, b8, ei, ej, d, b9, ca, cb, cc, cd, ce, ek, el int32
	var em, en, cf, cg, ch, eo, ci, ep, cj, eq, er, e, ck, es, aF, et int32
	var K, cl, cm, eu, ev, ew, cn, o, ex, co, ey, cp, ez, eA, p, cq int32
	var cr, cs, eB, eC, aG, aH, ct, cu, cv, cw, z, L, cx, cy, eD, eE int32
	var j, cz, cA, cB, cC, eF, eG, cD, ai, cE, eH, cF, eI, eJ, eK, aI int32
	var aj, cG, cH, cI, cJ, cK, cL, cM, eL, aJ, eM, N, cN, cO, eN, eO int32
	var eP, cP, q, eQ, eR, aK, aL, cQ, cR, cS, cT, cU, A, O, cV, ak int32
	var cW, cX, cY, cZ, c0, c1, al, c2, c3, aM, aN, c4, c5, s, t, c6 int32
	var aO, aP, aQ, c7, c8, eS, eT, eU, eV, eW, aR, aS, aT, aU, P, aV int32
	var aW, aX, aY, aZ, c9, da, a0, a1, a2, a3, a4, a5, Q, db, dc, dd int32
	var de, df, am, dg, dh, di, dj, R, S, a6, a7, a8, dk, T, dl, dm int32
	var dn, do, dp, dq, dr, a9, U, V, W, X, ds, dt, an, u, ao, du int32
	var dv, Y, ap, dw, dx, aq, dy, dz, dA, Z int32
	var eX int64
	_, _, _, _, _ = dH, dM, d1, d4, eW
	ba = 0
	dB = m.G0
	b = dB - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ba
	dC = m.G1
	eX = *(*int64)(unsafe.Add(a, uint32(dC)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eX
	if l3 == ba {
		goto y
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ar < 0 {
		goto b
	}
	if ar == 0 {
		goto y
	}
	switch l2 {
	case 0:
		goto z
	case 1:
		goto ak
	default:
	}
al:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ac + 6103
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ac + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac + 99017
	dK = m.G26
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = m.Env.PyErr_Format(m, dL, ac+98397, b+48)
	a = m.M
b:
	dA = m.G1
	Fn1009(m, dA+6076, 1581, dA+2354)
	a = m.M
	Z = 0
c:
	m.G0 = b + 128
	return Z
A:
	dw = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dw {
		goto B
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dx
	if dx != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
B:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aq == 0 {
		Z = Y
		goto c
	}
	dy = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dy {
		Z = Y
		goto c
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dz
	if dz != 0 {
		Z = Y
		goto c
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	Z = Y
	goto c
d:
	if u == 0 {
		goto h
	}
	du = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < du {
		goto h
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dv
	if dv != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
h:
	Y = an
	ap = ao
	goto A
i:
	ds = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ds {
		an = U
		u = W
		ao = X
		goto d
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dt
	if dt != 0 {
		an = U
		u = W
		ao = X
		goto d
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	an = U
	u = W
	ao = X
	goto d
C:
	if R == 0 {
		goto j
	}
	dl = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dl {
		goto j
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dm
	if dm != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
j:
	if S == 0 {
		goto k
	}
	dn = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dn {
		goto k
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = do
	if do != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
k:
	if T == 0 {
		goto l
	}
	dp = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dp {
		goto l
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dq
	if dq != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
l:
	dr = m.G1
	Fn1009(m, dr+6076, dk, dr+2354)
	a = m.M
	a9 = 0
	if a6 == a9 {
		an = a9
		u = a7
		ao = a8
		goto d
	}
	U = a9
	V = a6
	W = a7
	X = a8
	goto i
D:
	di = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < di {
		goto E
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dj
	if dj != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
E:
	R = db
	S = dc
	a6 = dd
	a7 = de
	a8 = df
	dk = dg
	T = dh
	goto C
F:
	Q = 0
	if a4 == Q {
		R = a0
		S = Q
		a6 = a1
		a7 = a2
		a8 = a3
		dk = a5
		T = Q
		goto C
	}
	db = a0
	dc = Q
	dd = a1
	de = a2
	df = a3
	am = a4
	dg = a5
	dh = Q
	goto D
m:
	c9 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < c9 {
		goto G
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = da
	if da != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
G:
	a0 = aU
	a1 = aW
	a2 = aX
	a3 = aV
	a4 = aY
	a5 = aZ
	goto F
n:
	aT = 0
	aU = aT
	P = c
	aV = h
	aW = aR
	aX = aT
	aY = aT
	aZ = aS
	goto m
o:
	c7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c7 {
		goto H
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c8
	if c8 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
H:
	eS = Fn1263(m)
	a = m.M
	if eS != 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aO
	eT = m.G1
	eU = m.G39
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = m.Env.PyErr_Format(m, eV, eT+49410, b+32)
	a = m.M
am:
	a0 = w
	a1 = 0
	a2 = 0
	a3 = h
	a4 = aP
	a5 = 1593
	goto F
a:
	c6 = m.G1
	Fn1009(m, c6+6076, s, c6+2354)
	a = m.M
	U = 0
	V = t
	W = g
	X = i
	goto i
p:
	s = 1594
	t = l
	goto a
I:
	if ch == 0 {
		goto e
	}
	eo = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[4])))
	ep = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(ep)+72))
	if cj == 0 {
		goto an
	}
	eq = m.T0[cj].(func(*base.Module, int32, int32) int32)(m, d, ci)
	a = m.M
	e = eq
ao:
	if e != 0 {
		goto ap
	}
	s = 1596
	t = d
	goto a
q:
	cg = m.G1
	Fn1009(m, cg+6076, 1593, cg+2354)
	a = m.M
	Y = 0
	ap = h
	goto A
r:
	dQ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dR = m.G32
	if dQ == dR {
		goto aq
	}
	C = k
	bo = b + 116
	v = 0
	bp = -2147483646
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = v
	dS = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dT
	c = Fn1001(m, C, bo, bp)
	a = m.M
	if v == 0 {
		goto s
	}
	bq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bq {
		goto s
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = br
	if br != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
s:
	bs = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bs {
		goto J
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bt
	if bt != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
J:
	if c == 0 {
		goto q
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dU = m.G16
	if bu == dU {
		goto as
	}
	dV = m.G22
	if bu != dV {
		goto at
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bv != 3 {
		D = bv
		goto K
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bx {
		ax = bw
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bx + 1
	dW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ax = dW
au:
	ae = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	by = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < by {
		bz = ax
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = by + 1
	dX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bz = dX
av:
	ay = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(ay)))
	if bA <= 1073741823 {
		bI = ad
		bJ = bA
		aB = ay
		bK = ae
		goto L
	}
	E = ad
	F = ay
	G = ae
M:
	bL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bL {
		l = E
		g = F
		i = G
		goto f
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bM
	if bM == 0 {
		bT = E
		bU = c
		bV = F
		bW = G
		goto N
	}
	l = E
	g = F
	i = G
f:
	bX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bX {
		goto O
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bY
	if bY != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
O:
	bZ = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[1])))
	aC = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[5])))
	ec = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, eb, aC, ec)
	a = m.M
	if I == 0 {
		goto aw
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b0 {
		n = I
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = b0 + 1
	n = I
P:
	eg = *(*int32)(unsafe.Add(a, uint32(n)+4))
	eh = m.G32
	if eg == eh {
		goto ax
	}
	y = 0
	J = n
	b7 = b + 116
	b8 = -2147483646
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = y
	ei = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ej
	d = Fn1001(m, J, b7, b8)
	a = m.M
	if y == 0 {
		goto t
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b9 {
		goto t
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ca
	if ca != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
t:
	cb = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cb {
		goto Q
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cc
	if cc != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
Q:
	if d == 0 {
		goto p
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cd {
		goto R
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ce
	if ce != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
R:
	ek = m.G33
	if g == ek {
		goto S
	}
	el = m.G34
	if g == el {
		goto S
	}
	em = m.G5
	if g != em {
		goto az
	}
S:
	en = m.G33
	ch = base.B2i32(g == en)
	goto I
aA:
	bi = m.Env.PyErr_Occurred(m)
	a = m.M
	if bi == 0 {
		goto aB
	}
	dN = m.G8
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = m.Env.PyErr_GivenExceptionMatches(m, bi, dO)
	a = m.M
	if dP == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aB:
	bj = Fn1012(m, au)
	a = m.M
	if bj == 0 {
		goto q
	}
	k = bj
	goto r
aC:
	if r == 0 {
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bg {
		goto b
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bh
	if bh != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto b
u:
	bd = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bd {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bd + 1
aD:
	be = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[1])))
	au = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[2])))
	dJ = *(*int32)(unsafe.Add(a, uint32(au)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, dI, au, dJ)
	a = m.M
	if B == 0 {
		goto aA
	}
	bf = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bf {
		k = B
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bf + 1
	k = B
	goto r
y:
	if l2 != 1 {
		goto al
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	bc = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bc {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bc + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ab
	h = ab
	goto u
z:
	at = 0
	dD = m.G1
	dE = Fn1155(m, l3, l1+l2<<2, b+112, at, b+108, l2, ar, dD+6103, at)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if dE < at {
		goto aC
	}
	if l2 != 0 {
		h = r
		goto u
	}
	if r != 0 {
		h = r
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aa + 6103
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aa + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aa + 99017
	dF = m.G26
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = m.Env.PyErr_Format(m, dG, aa+98397, b+80)
	a = m.M
	goto b
ak:
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	bb = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bb {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bb + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = as
	goto z
aq:
	av = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bk {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bk + 1
aG:
	bl = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bl {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bl + 1
aH:
	bm = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bm {
		goto T
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bn
	if bn != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
T:
	C = av
	bo = b + 112
	v = aw
	bp = 3
	goto ar
N:
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
	l = bT
	g = bV
	i = bW
	goto f
aI:
	bN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bN {
		goto U
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bO
	if bO != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
U:
	d5 = m.G1
	bP = 0
	d6 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(d6)+112))
	w = m.T0[ah].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if w != 0 {
		goto aJ
	}
	aO = d5 + 26280
	aP = bP
	aQ = 0
	goto o
V:
	aR = 0
	aS = 1593
	goto n
at:
	f = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if f != 0 {
		goto aI
	}
	goto V
L:
	*(*int32)(unsafe.Add(a, uint32(aB))) = bJ + 1
	E = bI
	F = aB
	G = bK
	goto M
aK:
	af = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bF = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bF {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bF + 1
aL:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bG = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bG {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bG + 1
aM:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bH = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741824 <= bH {
		E = af
		F = aA
		G = ag
		goto M
	}
	bI = af
	bJ = bH
	aB = aA
	bK = ag
	goto L
K:
	if D < 4 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	dY = m.G1
	dZ = m.G39
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = m.Env.PyErr_Format(m, d0, dY+98481, b)
	a = m.M
	goto V
as:
	bB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bB == 3 {
		goto aK
	}
	D = bB
	goto K
aN:
	az = 0
	bC = 1593
	if D < az {
		aR = az
		aS = bC
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = D
	bD = m.G1
	if D == 1 {
		goto aO
	}
	bE = 26280
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bD + bE
	d2 = m.G39
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = m.Env.PyErr_Format(m, d3, bD+49410, b+16)
	a = m.M
	aR = az
	aS = bC
	goto n
aO:
	bE = 99017
	goto aP
aJ:
	d7 = m.G1
	x = m.T0[ah].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if x == 0 {
		aO = d7 + 99017
		aP = bP
		aQ = 1
		goto o
	}
	d8 = m.G1
	H = m.T0[ah].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if H == 0 {
		aO = d8 + 26280
		aP = x
		aQ = 2
		goto o
	}
	bQ = 0
	d9 = m.T0[ah].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	ea = Fn1266(m, d9, 3)
	a = m.M
	if !(bQ <= ea) {
		db = w
		dc = H
		dd = bQ
		de = 0
		df = h
		am = x
		dg = 1593
		dh = f
		goto D
	}
	bR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bR {
		l = w
		g = H
		i = x
		goto f
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bS
	if bS != 0 {
		l = w
		g = H
		i = x
		goto f
	}
	bT = w
	bU = f
	bV = H
	bW = x
	goto N
aw:
	b1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b1 == 0 {
		goto aQ
	}
	ed = m.G8
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = m.Env.PyErr_GivenExceptionMatches(m, b1, ee)
	a = m.M
	if ef == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aQ:
	b2 = Fn1012(m, aC)
	a = m.M
	if b2 == 0 {
		goto p
	}
	n = b2
	goto P
ax:
	aD = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(n)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < b3 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = b3 + 1
aR:
	b4 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < b4 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = b4 + 1
aS:
	b5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b5 {
		goto W
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b6
	if b6 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
W:
	y = aE
	J = aD
	b7 = b + 112
	b8 = 3
	goto ay
az:
	cf = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= cf {
		ch = cf
		goto I
	}
	s = 1595
	t = d
	goto a
X:
	c5 = 0
	aU = c5
	P = e
	aV = i
	aW = d
	aX = g
	aY = c5
	aZ = c4
	goto m
Y:
	c4 = 1596
	goto X
v:
	aU = aM
	P = e
	aV = i
	aW = d
	aX = g
	aY = aN
	aZ = cq
	goto m
e:
	cM = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[1])))
	aJ = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[7])))
	eM = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, eL, aJ, eM)
	a = m.M
	if N == 0 {
		goto aT
	}
	cN = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cN {
		q = N
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = cN + 1
	q = N
Z:
	eQ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	eR = m.G32
	if eQ == eR {
		goto aU
	}
	cU = b + 116
	A = 0
	O = q
	cV = -2147483647
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = A
	ak = Fn1001(m, O, cU, cV)
	a = m.M
	if A == 0 {
		goto w
	}
	cW = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cW {
		goto w
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cX
	if cX != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
w:
	cY = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cY {
		goto aa
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cZ
	if cZ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aa:
	if ak != 0 {
		goto aW
	}
	s = 1598
	t = d
	goto a
an:
	er = m.Env.PyObject_GetAttr(m, d, ci)
	a = m.M
	e = er
	goto ao
ap:
	ck = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[1])))
	aF = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[8])))
	et = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, es, aF, et)
	a = m.M
	if K == 0 {
		goto aX
	}
	cl = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cl {
		o = K
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = cl + 1
	o = K
ab:
	ex = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[9])))
	ey = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(ey)+72))
	if cp == 0 {
		goto aY
	}
	ez = m.T0[cp].(func(*base.Module, int32, int32) int32)(m, o, co)
	a = m.M
	p = ez
aZ:
	cq = 1596
	if p != 0 {
		goto a0
	}
	aM = o
	aN = 0
	goto v
aX:
	cm = m.Env.PyErr_Occurred(m)
	a = m.M
	if cm == 0 {
		goto a1
	}
	eu = m.G8
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = m.Env.PyErr_GivenExceptionMatches(m, cm, ev)
	a = m.M
	if ew == 0 {
		goto Y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a1:
	cn = Fn1012(m, aF)
	a = m.M
	if cn == 0 {
		goto Y
	}
	o = cn
	goto ab
aY:
	eA = m.Env.PyObject_GetAttr(m, o, co)
	a = m.M
	p = eA
	goto aZ
a0:
	cr = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cr {
		goto ac
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cs
	if cs != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ac:
	eB = *(*int32)(unsafe.Add(a, uint32(p)+4))
	eC = m.G32
	if eB == eC {
		goto a2
	}
	z = 0
	L = p
	cx = b + 116
	cy = -2147483647
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = z
	eD = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eE
	j = Fn1001(m, L, cx, cy)
	a = m.M
	if z == 0 {
		goto x
	}
	cz = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cz {
		goto x
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cA
	if cA != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
x:
	cB = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cB {
		goto ad
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cC
	if cC != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ad:
	if j == 0 {
		c4 = cq
		goto X
	}
	eF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eG = m.G22
	if eF != eG {
		goto a4
	}
	cD = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cD <= ai {
		goto ae
	}
	if ai <= cD>>1 {
		goto ae
	}
	cE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cE {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cE + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ai + 1
	eH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(eH+ai<<2))) = j
g:
	cI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cI {
		goto af
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cJ
	if cJ != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
af:
	cK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cK {
		goto e
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cL
	if cL != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto e
a2:
	aG = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ct {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = ct + 1
a6:
	cu = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cu {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = cu + 1
a7:
	cv = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cv {
		goto ag
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cw
	if cw != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ag:
	z = aH
	L = aG
	cx = b + 112
	cy = 2
	goto a3
a4:
	eJ = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e
	aI = 0
	aj = m.Env.PyObject_VectorcallMethod(m, eK, b+112, int32(-2147483646), aI)
	a = m.M
	if aj == aI {
		aM = aI
		aN = j
		goto v
	}
	cG = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cG {
		goto g
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cH
	if cH != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	goto g
ae:
	cF = 0
	eI = m.Env.PyList_Append(m, e, j)
	a = m.M
	if eI < cF {
		aM = cF
		aN = j
		goto v
	}
	goto g
aT:
	cO = m.Env.PyErr_Occurred(m)
	a = m.M
	if cO == 0 {
		goto ah
	}
	eN = m.G8
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	eP = m.Env.PyErr_GivenExceptionMatches(m, cO, eO)
	a = m.M
	if eP != 0 {
		goto a8
	}
	s = 1598
	t = d
	goto a
ah:
	cP = Fn1012(m, aJ)
	a = m.M
	if cP != 0 {
		q = cP
		goto Z
	}
	s = 1598
	t = d
	goto a
a8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ah
aU:
	aK = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cQ = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cQ {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = cQ + 1
a9:
	cR = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < cR {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = cR + 1
ba:
	cS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cS {
		goto ai
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cT
	if cT != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ai:
	cU = b + 112
	A = aL
	O = aK
	cV = 2
	goto aV
aW:
	c0 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < c0 {
		goto aj
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = c1
	if c1 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aj:
	al = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if al == 0 {
		s = 1599
		t = d
		goto a
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c2 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c2 + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(al)+16)) = d
	c3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c3 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = c3 + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(al)+20)) = i
	U = al
	V = d
	W = g
	X = i
	goto i
}
func Fn1939(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var S, dt, b, h, a3, a4, k, a5, a6, a7, du, aI, aJ, a8, aK, a9 int32
	var ba, bb, dv, dw, bc, aL, aM, bd, dx, be, bf, aN, T, U, dy, dz int32
	var dA, dB, bg, aO, bh, aP, bi, an, dC, dD, dE, d, bj, e, bk, dF int32
	var dG, s, bl, bm, dH, bn, dI, bo, dJ, dK, D, bp, bq, br, bs, dL int32
	var bt, dM, bu, dN, dO, l, bv, bw, bx, by, dP, dQ, dR, dS, g, bz int32
	var bA, E, bB, n, bC, bD, t, bE, bF, bG, dT, bH, dU, dV, bI, bJ int32
	var Y, dW, bK, ao, bL, bM, bN, bO, aQ, bP, bQ, bR, aR, dX, dY, c int32
	var bS, bT, dZ, bU, d0, bV, d1, d2, F, bW, bX, bY, d3, ap, d4, aq int32
	var d5, d6, o, bZ, b0, b1, b2, d7, d8, d9, ea, f, b3, b4, Z, aa int32
	var G, b5, b6, j, b7, b8, p, eb, b9, ec, ed, ca, cb, cc, ee, cd int32
	var ce, cf, cg, ch, ci, ef, eg, eh, cj, ar, ck, cl, cm, cn, co, cp int32
	var ei, ej, H, aS, ek, el, cq, cr, cs, em, ct, en, cu, eo, ep, u int32
	var cv, eq, er, ab, es, et, eu, ev, ac, ew, ex, cw, cx, ey, ez, eA int32
	var eB, eC, i, cy, cz, I, cA, w, cB, cC, J, eD, cD, aT, eE, eF int32
	var cE, eG, eH, eI, eJ, cF, as, cG, cH, cI, cJ, cK, cL, cM, at, eK int32
	var eL, ad, cN, cO, x, au, av, cP, cQ, aw, cR, cS, ae, aU, aV, aW int32
	var aX, aY, aZ, a0, a1, a2, cT, cU, cV, cW, cX, v, y, z, A, B int32
	var C, cY, cZ, K, L, N, O, P, c0, c1, af, ag, ah, ai, ax, ay int32
	var az, aA, c2, c3, aj, ak, al, V, W, X, c4, c5, aB, aC, c6, q int32
	var r, c7, c8, c9, da, Q, aD, db, dc, aE, dd, de, df, dg, dh, di int32
	var dj, am, aF, eM, eN, eO, aG, dk, dl, aH, dm, dn, do, dp, dq, dr int32
	var ds, R int32
	var eP int64
	_, _ = dE, eO
	S = 0
	dt = m.G0
	b = dt - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	h = m.Env.PyDict_New(m)
	a = m.M
	if h == S {
		R = S
		goto c
	}
	a3 = 2
	if a3 < l2 {
		goto ai
	}
	a4 = a3
aj:
	k = m.Env.PyTuple_FromArray(m, l1+8, a4+-2)
	a = m.M
	if k != 0 {
		goto ak
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a5 {
		R = S
		goto c
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a6
	if a6 == 0 {
		dj = S
		goto x
	}
	R = S
c:
	m.G0 = b + 96
	return R
e:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aH == 0 {
		goto q
	}
	dm = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dm {
		goto q
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dn
	if dn != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
q:
	do = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741824 <= do {
		goto y
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dp
	if dp != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
y:
	dq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dq {
		goto z
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dr
	if dr != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	ds = m.G1
	Fn1886(m, ds+9029, 17, ds+2462)
	a = m.M
	R = S
	goto c
r:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aG == 0 {
		goto e
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dk {
		goto e
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dl
	if dl != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	aF = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aF + 9065
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aF + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aF + 26280
	eM = m.G26
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = m.Env.PyErr_Format(m, eN, aF+98397, b+48)
	a = m.M
	goto r
al:
	am = U + 2
	goto f
am:
	am = U + 3
	goto f
x:
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	R = dj
	goto c
ak:
	a7 = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = du
	eP = *(*int64)(unsafe.Add(a, uint32(a7)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eP
	if l3 == 0 {
		goto A
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aI < 0 {
		goto r
	}
	if aI == 0 {
		goto A
	}
	switch l2 {
	case 0:
		goto an
	case 1:
		goto ao
	default:
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < a8 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = a8 + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aJ
ao:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	a9 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < a9 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = a9 + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aK
an:
	ba = 2
	if l2 < ba {
		goto ar
	}
	bb = ba
as:
	dv = m.G1
	dw = Fn1932(m, l3, l1+l2<<2, b+72, h, b+88, bb, aI, dv+9065, 1)
	a = m.M
	if dw < 0 {
		goto r
	}
	if 1 < l2 {
		goto j
	}
	bc = (2 - l2) & 3
	if bc == 0 {
		aN = l2
		goto at
	}
	aL = b + 88 + l2<<2
	aM = l2
	bd = bc
au:
	dx = *(*int32)(unsafe.Add(a, uint32(aL)))
	if dx == 0 {
		am = aM
		goto f
	}
	be = aM + 1
	bf = bd + -1
	if bf != 0 {
		aL = aL + 4
		aM = be
		bd = bf
		goto au
	}
	aN = be
at:
	if uint32(l2+1) < 3 {
		goto j
	}
	T = b + 88 + aN<<2
	U = aN
av:
	dy = *(*int32)(unsafe.Add(a, uint32(T)))
	if dy == 0 {
		am = U
		goto f
	}
	dz = *(*int32)(unsafe.Add(a, uint32(T+4)))
	if dz != 0 {
		goto aw
	}
	am = U + 1
	goto f
ai:
	a4 = l2
	goto aj
j:
	d = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bj {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bj + 1
ax:
	e = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bk
	dF = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	s = m.Env.PyObject_VectorcallMethod(m, dG, b+72, int32(-2147483647), bk)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bl {
		goto B
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bm
	if bm != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	if s == 0 {
		goto ay
	}
	dH = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[15])))
	dI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(dI)+72))
	if bo == 0 {
		goto az
	}
	dJ = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, e, bn)
	a = m.M
	D = dJ
aA:
	if D != 0 {
		goto aB
	}
	au = 19
	av = 0
s:
	cP = m.G1
	Fn1886(m, cP+9029, au, cP+2462)
	a = m.M
	q = 0
	r = av
d:
	c7 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c7 {
		goto C
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = c8
	if c8 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
C:
	if r == 0 {
		Q = q
		goto k
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < c9 {
		Q = q
		goto k
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = da
	if da != 0 {
		Q = q
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	Q = q
k:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aD == 0 {
		goto t
	}
	db = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < db {
		goto t
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dc
	if dc != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
t:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aE == 0 {
		goto u
	}
	dd = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dd {
		goto u
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = de
	if de != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
u:
	df = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741824 <= df {
		goto D
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dg
	if dg != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
D:
	dh = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dh {
		R = Q
		goto c
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = di
	if di != 0 {
		R = Q
		goto c
	}
	dj = Q
	goto x
A:
	if l2 < 2 {
		goto aC
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l1)))
	bh = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bh {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bh + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bi {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bi + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aP
	goto j
ar:
	bb = l2
	goto as
aw:
	dA = *(*int32)(unsafe.Add(a, uint32(T+8)))
	if dA == 0 {
		goto al
	}
	dB = *(*int32)(unsafe.Add(a, uint32(T+12)))
	if dB == 0 {
		goto am
	}
	bg = U + 4
	if bg != 2 {
		T = T + 16
		U = bg
		goto av
	}
	goto j
aC:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = an + 9065
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = an + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = an + 26280
	dC = m.G26
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = m.Env.PyErr_Format(m, dD, an+98397, b)
	a = m.M
	goto e
l:
	c6 = m.G1
	Fn1886(m, c6+9029, aB, c6+2462)
	a = m.M
	q = 0
	r = aC
	goto d
m:
	c4 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < c4 {
		aB = V
		aC = X
		goto l
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = c5
	if c5 != 0 {
		aB = V
		aC = X
		goto l
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	aB = V
	aC = X
	goto l
n:
	if ak == 0 {
		aB = aj
		aC = al
		goto l
	}
	V = aj
	W = ak
	X = al
	goto m
E:
	c2 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < c2 {
		aj = ax
		ak = ay
		al = az
		goto n
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = c3
	if c3 != 0 {
		aj = ax
		ak = ay
		al = az
		goto n
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	aj = ax
	ak = ay
	al = az
	goto n
o:
	if ai == 0 {
		aj = af
		ak = ag
		al = ah
		goto n
	}
	ax = af
	ay = ag
	az = ah
	aA = ai
	goto E
g:
	c0 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < c0 {
		af = K
		ag = N
		ah = O
		ai = P
		goto o
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = c1
	if c1 != 0 {
		af = K
		ag = N
		ah = O
		ai = P
		goto o
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	af = K
	ag = N
	ah = O
	ai = P
	goto o
b:
	cY = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cY {
		goto F
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cZ
	if cZ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
F:
	if z == 0 {
		af = y
		ag = A
		ah = B
		ai = C
		goto o
	}
	K = y
	L = z
	N = A
	O = B
	P = C
	goto g
G:
	cX = 0
	v = cT
	y = cU
	z = cV
	A = cX
	B = cX
	C = cW
	goto b
v:
	cT = a0
	cU = a1
	cV = a2
	cW = 0
	goto G
H:
	cT = t
	cU = 20
	cV = g
	cW = n
	goto G
w:
	v = aU
	y = aV
	z = aW
	A = aX
	B = aZ
	C = aY
	goto b
h:
	q = ae
	r = c
	goto d
I:
	K = cR
	L = cS
	N = 0
	O = c
	P = aS
	goto g
p:
	K = aw
	L = J
	N = i
	O = c
	P = w
	goto g
ay:
	cQ = m.G1
	Fn1886(m, cQ+9029, 18, cQ+2462)
	a = m.M
	Q = 0
	goto k
az:
	dK = m.Env.PyObject_GetAttr(m, e, bn)
	a = m.M
	D = dK
	goto aA
aB:
	bp = 0
	bq = m.Env.PySequence_Contains(m, D, s)
	a = m.M
	if !(bp <= bq) {
		a0 = D
		a1 = 19
		a2 = bp
		goto v
	}
	br = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < br {
		goto J
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bs
	if bs != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
J:
	if bq != 1 {
		goto aF
	}
	dL = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[15])))
	dM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(dM)+72))
	if bu == 0 {
		goto aG
	}
	dN = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, e, bt)
	a = m.M
	l = dN
aH:
	if l != 0 {
		goto aI
	}
	au = 20
	av = 0
	goto s
a:
	au = x
	av = c
	goto s
aJ:
	if aq == 0 {
		goto aK
	}
	ei = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, e, ap)
	a = m.M
	H = ei
aL:
	if H != 0 {
		goto aM
	}
	x = 24
	goto a
K:
	ck = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ck {
		goto L
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cl
	if cl != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
L:
	cm = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cm {
		goto M
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cn
	if cn != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
M:
	co = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < co {
		ae = ar
		goto h
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cp
	if cp != 0 {
		ae = ar
		goto h
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	ae = ar
	goto h
aN:
	cj = m.Env.PyObject_Call(m, f, j, p)
	a = m.M
	if cj == 0 {
		aU = f
		aV = Z
		aW = aa
		aX = p
		aY = j
		aZ = c
		goto w
	}
	ar = cj
	goto K
N:
	ef = m.G1
	eg = m.G28
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	m.Env.PyErr_SetString(m, eh, ef+47128)
	a = m.M
	aU = cd
	aV = ce
	aW = cf
	aX = cg
	aY = ch
	aZ = ci
	goto w
aF:
	bR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bR {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bR + 1
aO:
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aR
	dX = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	c = m.Env.PyObject_VectorcallMethod(m, dY, b+72, int32(-2147483647), aR)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bS {
		goto O
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bT
	if bT != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
O:
	if c != 0 {
		goto aP
	}
	au = 21
	av = aR
	goto s
aG:
	dO = m.Env.PyObject_GetAttr(m, e, bt)
	a = m.M
	l = dO
	goto aH
aI:
	bv = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+52))
	bx = *(*int32)(unsafe.Add(a, uint32(bv)+56))
	if bx == 0 {
		goto P
	}
	by = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	if by == 0 {
		goto P
	}
	dP = m.T0[by].(func(*base.Module, int32, int32) int32)(m, l, s)
	a = m.M
	g = dP
Q:
	if g != 0 {
		goto aQ
	}
	a0 = l
	a1 = 20
	a2 = 0
	goto v
P:
	if bw == 0 {
		goto aR
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	if dQ != 0 {
		dR = Fn1940(m, l, s)
		a = m.M
		g = dR
		goto Q
	}
aR:
	dS = Fn1941(m, l, s)
	a = m.M
	g = dS
	goto Q
aQ:
	bz = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bz {
		goto R
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bA
	if bA != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
R:
	E = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if E != 0 {
		goto aS
	}
	bE = 20
	bF = 0
aT:
	bG = 0
	K = bE
	L = g
	N = bG
	O = bG
	P = bF
	goto g
aU:
	dT = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(dT)+64))
	if bH == 0 {
		goto aV
	}
	dU = m.G1
	dV = m.Env.Py_EnterRecursiveCall(m, dU+12836)
	a = m.M
	if dV != 0 {
		goto H
	}
	bI = m.T0[bH].(func(*base.Module, int32, int32, int32) int32)(m, g, n, t)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bI != 0 {
		ao = bI
		goto S
	}
	bJ = 20
	Y = 0
	dW = m.Env.PyErr_Occurred(m)
	a = m.M
	if dW == Y {
		cd = t
		ce = bJ
		cf = g
		cg = Y
		ch = n
		ci = Y
		goto N
	}
	v = t
	y = bJ
	z = g
	A = Y
	B = Y
	C = n
	goto b
aS:
	bB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bB {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bB + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = d
	n = m.Env.PyNumber_Add(m, E, k)
	a = m.M
	if n == 0 {
		a0 = E
		a1 = 20
		a2 = g
		goto v
	}
	bC = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bC {
		goto T
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bD
	if bD != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
T:
	t = m.Env.PyDict_Copy(m, h)
	a = m.M
	if t != 0 {
		goto aU
	}
	bE = 20
	bF = n
	goto aT
S:
	bL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bL {
		goto U
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bM
	if bM != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
U:
	bN = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bN {
		goto V
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bO
	if bO != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
V:
	aQ = 0
	bP = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bP {
		q = ao
		r = aQ
		goto d
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bQ
	if bQ != 0 {
		q = ao
		r = aQ
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	q = ao
	r = aQ
	goto d
aV:
	bK = m.Env.PyObject_Call(m, g, n, t)
	a = m.M
	if bK == 0 {
		goto H
	}
	ao = bK
	goto S
aP:
	dZ = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[15])))
	d0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(d0)+72))
	if bV == 0 {
		goto aX
	}
	d1 = m.T0[bV].(func(*base.Module, int32, int32) int32)(m, e, bU)
	a = m.M
	F = d1
aY:
	if F != 0 {
		goto aZ
	}
	x = 22
	goto a
aX:
	d2 = m.Env.PyObject_GetAttr(m, e, bU)
	a = m.M
	F = d2
	goto aY
aZ:
	bW = m.Env.PySequence_Contains(m, F, c)
	a = m.M
	if !(0 <= bW) {
		V = 22
		W = F
		X = c
		goto m
	}
	bX = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bX {
		goto W
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bY
	if bY != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
W:
	d3 = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[15])))
	d4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(d4)+72))
	if bW != 1 {
		goto aJ
	}
	if aq == 0 {
		goto a0
	}
	d5 = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, e, ap)
	a = m.M
	o = d5
a1:
	if o != 0 {
		goto a2
	}
	x = 23
	goto a
a0:
	d6 = m.Env.PyObject_GetAttr(m, e, ap)
	a = m.M
	o = d6
	goto a1
a2:
	bZ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+52))
	b1 = *(*int32)(unsafe.Add(a, uint32(bZ)+56))
	if b1 == 0 {
		goto X
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	if b2 == 0 {
		goto X
	}
	d7 = m.T0[b2].(func(*base.Module, int32, int32) int32)(m, o, c)
	a = m.M
	f = d7
Y:
	if f != 0 {
		goto a3
	}
	V = 23
	W = o
	X = c
	goto m
X:
	if b0 == 0 {
		goto a4
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	if d8 != 0 {
		d9 = Fn1940(m, o, c)
		a = m.M
		f = d9
		goto Y
	}
a4:
	ea = Fn1941(m, o, c)
	a = m.M
	f = ea
	goto Y
a3:
	b3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b3 {
		goto Z
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b4
	if b4 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Z:
	Z = 23
	aa = 0
	G = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if G == 0 {
		b5 = 0
		v = f
		y = Z
		z = aa
		A = b5
		B = c
		C = b5
		goto b
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b6 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b6 + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = d
	j = m.Env.PyNumber_Add(m, G, k)
	a = m.M
	if j == 0 {
		v = f
		y = Z
		z = aa
		A = G
		B = c
		C = 0
		goto b
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b7 {
		goto aa
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = b8
	if b8 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aa:
	p = m.Env.PyDict_Copy(m, h)
	a = m.M
	if p == 0 {
		v = f
		y = Z
		z = aa
		A = 0
		B = c
		C = j
		goto b
	}
	eb = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(eb)+64))
	if b9 == 0 {
		goto aN
	}
	ec = m.G1
	ed = m.Env.Py_EnterRecursiveCall(m, ec+12836)
	a = m.M
	if ed != 0 {
		aU = f
		aV = Z
		aW = aa
		aX = p
		aY = j
		aZ = c
		goto w
	}
	ca = m.T0[b9].(func(*base.Module, int32, int32, int32) int32)(m, f, j, p)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ca != 0 {
		ar = ca
		goto K
	}
	cb = 23
	cc = 0
	ee = m.Env.PyErr_Occurred(m)
	a = m.M
	if ee != 0 {
		v = f
		y = cb
		z = cc
		A = p
		B = c
		C = j
		goto b
	}
	cd = f
	ce = cb
	cf = cc
	cg = p
	ch = j
	ci = c
	goto N
aK:
	ej = m.Env.PyObject_GetAttr(m, e, ap)
	a = m.M
	H = ej
	goto aL
aM:
	aS = 0
	ek = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[17])))
	cq = m.Env.PySequence_Contains(m, H, el)
	a = m.M
	if !(aS <= cq) {
		cR = 24
		cS = H
		goto I
	}
	cr = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cr {
		goto ab
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cs
	if cs != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ab:
	if cq != 1 {
		goto a6
	}
	em = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[15])))
	en = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(en)+72))
	if cu == 0 {
		goto a7
	}
	eo = m.T0[cu].(func(*base.Module, int32, int32) int32)(m, e, ct)
	a = m.M
	u = eo
a8:
	if u != 0 {
		goto a9
	}
	x = 25
	goto a
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cM
	at = 26
	eK = m.G38
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	ad = Fn1885(m, eL, b+76, -2147483647)
	a = m.M
	if ad == cM {
		x = at
		goto a
	}
	Fn1942(m, ad, 0)
	a = m.M
	cN = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cN {
		x = at
		goto a
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cO
	if cO != 0 {
		x = at
		goto a
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	x = at
	goto a
a7:
	ep = m.Env.PyObject_GetAttr(m, e, ct)
	a = m.M
	u = ep
	goto a8
a9:
	cv = *(*int32)(unsafe.Add(a, uint32(u)+4))
	eq = m.G23
	er = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[17])))
	if cv == eq {
		goto ba
	}
	es = m.G18
	if cv != es {
		goto bb
	}
ba:
	et = m.Env.PyDict_GetItemRef(m, u, ab, b+72)
	a = m.M
	if et != 0 {
		goto i
	}
	eu = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(eu)+87)))
	if ev&4 == 0 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ab
	ac = m.Env.PyTuple_Pack(m, int32(1), b+32)
	a = m.M
	if ac == 0 {
		goto i
	}
	ew = m.G38
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	m.Env.PyErr_SetObject(m, ex, ac)
	a = m.M
	cw = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cw {
		goto i
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cx
	if cx != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	ey = *(*int32)(unsafe.Add(a, uint32(b)+72))
	i = ey
ac:
	if i != 0 {
		goto bd
	}
	cR = 25
	cS = u
	goto I
bb:
	eC = m.Env.PyObject_GetItem(m, u, ab)
	a = m.M
	i = eC
	goto ac
i:
	eB = *(*int32)(unsafe.Add(a, uint32(b)+72))
	i = eB
	goto ac
bc:
	ez = m.G38
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	m.Env.PyErr_SetObject(m, eA, ab)
	a = m.M
	goto i
bd:
	cy = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cy {
		goto ad
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cz
	if cz != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ad:
	I = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if I == 0 {
		V = 25
		W = i
		X = c
		goto m
	}
	cA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cA {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cA + 1
be:
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = d
	w = m.Env.PyNumber_Add(m, I, k)
	a = m.M
	if w == 0 {
		K = 25
		L = I
		N = i
		O = c
		P = aS
		goto g
	}
	cB = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cB {
		goto ae
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cC
	if cC != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ae:
	J = m.Env.PyDict_Copy(m, h)
	a = m.M
	if J == 0 {
		ax = 25
		ay = i
		az = c
		aA = w
		goto E
	}
	eD = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(eD)+64))
	if cD == 0 {
		goto bf
	}
	aT = 25
	eE = m.G1
	eF = m.Env.Py_EnterRecursiveCall(m, eE+12836)
	a = m.M
	if eF != 0 {
		aw = aT
		goto p
	}
	cE = m.T0[cD].(func(*base.Module, int32, int32, int32) int32)(m, i, w, J)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cE != 0 {
		as = cE
		goto af
	}
	eG = m.Env.PyErr_Occurred(m)
	a = m.M
	if eG != 0 {
		aw = aT
		goto p
	}
	eH = m.G1
	eI = m.G28
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	m.Env.PyErr_SetString(m, eJ, eH+47128)
	a = m.M
	aw = aT
	goto p
af:
	cG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cG {
		goto ag
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cH
	if cH != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ag:
	cI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cI {
		goto ah
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cJ
	if cJ != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ah:
	cK = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cK {
		ae = as
		goto h
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cL
	if cL != 0 {
		ae = as
		goto h
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	q = as
	r = c
	goto d
bf:
	cF = m.Env.PyObject_Call(m, i, w, J)
	a = m.M
	if cF != 0 {
		as = cF
		goto af
	}
	aw = 25
	goto p
}
func Fn2438(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aA, cY, c, cZ, ak, al, aB, c0, c1, I, Y, c2, c3, c4, Z, aC int32
	var b, c5, aD, c6, aE, c7, aa, c8, c9, da, aF, aG, db, h, aH, dc int32
	var dd, aI, de, aJ, df, dg, dh, di, g, am, aK, aL, aM, dj, dk, v int32
	var dl, dm, dn, do, dp, an, aN, aO, dq, aP, dr, aQ, ds, dt, w, du int32
	var aR, dv, aS, dw, dx, i, aT, aU, aV, dy, dz, aW, aX, ao, s, dA int32
	var aY, aZ, dB, dC, a0, a1, a2, dD, dE, dF, dG, a3, a4, ab, a5, a6 int32
	var a7, a8, a9, ba, dH, bb, dI, bc, dJ, dK, J, bd, be, bf, dL, bg int32
	var dM, bh, dN, dO, n, ap, bi, bj, dP, dQ, t, bk, aq, bl, bm, bn int32
	var dR, dS, dT, dU, bo, bp, bq, br, bs, dV, bt, dW, bu, dX, dY, o int32
	var dZ, d0, d1, d2, bv, bw, bx, by, bz, d3, bA, d4, bB, d5, d6, d int32
	var B, d7, bC, d8, bD, d9, ea, j, ar, bE, eb, ec, bF, bG, bH, ed int32
	var as, ac, bI, C, e, bJ, bK, bL, bM, S, ee, bN, bO, ef, bP, at int32
	var bQ, bR, eg, eh, ei, ej, U, au, bS, bT, ek, bU, bV, bW, V, av int32
	var bX, bY, ad, el, bZ, b0, b1, b2, em, en, eo, aw, ep, eq, b3, b4 int32
	var er, W, ax, b5, b6, p, b7, es, b8, et, b9, eu, ev, f, ew, ca int32
	var ex, cb, ey, ez, k, cc, eA, eB, cd, ce, cf, eC, ae, ay, cg, l int32
	var eD, eE, ch, af, ci, eF, eG, eH, eI, ag, cj, ck, cl, cm, cn, co int32
	var cp, cq, cr, cs, ct, eJ, cu, eK, cv, eL, eM, q, cw, cx, cy, eN int32
	var eO, ah, cz, az, cA, cB, cC, cD, cE, cF, cG, cH, x, u, y, z int32
	var A, cI, cJ, D, E, F, G, cK, cL, K, L, N, O, P, Q, cM int32
	var cN, R, ai, cO, cP, cQ, cR, r, cS, T, cT, cU, H, aj, cV, cW int32
	var cX, X int32
	var eP int64
	_, _ = c4, da
	aA = 0
	cY = m.G0
	c = cY - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aA
	cZ = m.G1
	eP = *(*int64)(unsafe.Add(a, uint32(cZ)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = eP
	if l3 == aA {
		goto y
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ak < 0 {
		goto d
	}
	if ak == 0 {
		goto y
	}
	switch l2 {
	case 0:
		goto z
	case 1:
		goto ad
	default:
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa + 60195
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aa + 3762
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aa + 99017
	c8 = m.G26
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = m.Env.PyErr_Format(m, c9, aa+98397, c)
	a = m.M
d:
	cX = m.G1
	Fn2297(m, cX+60166, 433, cX+2516)
	a = m.M
	X = 0
h:
	m.G0 = c + 64
	return X
A:
	if h != 0 {
		goto af
	}
	aH = m.G1
	Fn2297(m, aH+60166, 434, aH+2516)
	a = m.M
	H = 0
i:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if aj == 0 {
		X = H
		goto h
	}
	cV = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cV {
		X = H
		goto h
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cW
	if cW != 0 {
		X = H
		goto h
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	X = H
	goto h
ag:
	db = m.Env.PyObject_GetAttr(m, b, aD)
	a = m.M
	h = db
	goto A
ah:
	if I == 0 {
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aF {
		goto d
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aG
	if aG != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto d
p:
	c5 = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[19])))
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(c6)+72))
	if aE == 0 {
		goto ag
	}
	c7 = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, b, aD)
	a = m.M
	h = c7
	goto A
y:
	if l2 != 1 {
		goto ae
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aC {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aC + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = Z
	b = Z
	goto p
z:
	c0 = m.G1
	c1 = Fn2386(m, l3, l1+l2<<2, c+56, c+52, l2, ak, c0+60195)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if c1 < 0 {
		goto ah
	}
	if l2 != 0 {
		b = I
		goto p
	}
	if I != 0 {
		b = I
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = Y + 60195
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = Y + 3762
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = Y + 99017
	c2 = m.G26
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = m.Env.PyErr_Format(m, c3, Y+98397, c+32)
	a = m.M
	goto d
ad:
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aB {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aB + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = al
	goto z
af:
	dc = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dd = m.G22
	if dc != dd {
		goto ak
	}
	aI = *(*int32)(unsafe.Add(a, uint32(h)+8))
	de = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if aI <= de>>1 {
		goto al
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aJ
	df = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dg = *(*int32)(unsafe.Add(a, uint32(df+aJ<<2)))
	g = dg
B:
	if g != 0 {
		goto am
	}
	am = 0
	x = am
	u = h
	y = am
	z = am
	A = 434
c:
	cI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cI {
		goto C
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cJ
	if cJ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
C:
	if y == 0 {
		K = x
		L = z
		N = A
		goto f
	}
	D = x
	E = y
	F = z
	G = A
g:
	cK = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cK {
		K = D
		L = F
		N = G
		goto f
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cL
	if cL != 0 {
		K = D
		L = F
		N = G
		goto f
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	K = D
	L = F
	N = G
f:
	if K == 0 {
		R = L
		ai = N
		goto q
	}
	O = K
	P = L
	Q = N
j:
	cM = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cM {
		R = P
		ai = Q
		goto q
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cN
	if cN != 0 {
		R = P
		ai = Q
		goto q
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	R = P
	ai = Q
q:
	if R == 0 {
		goto r
	}
	cO = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cO {
		goto r
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cP
	if cP != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
r:
	cQ = m.G1
	Fn2297(m, cQ+60166, ai, cQ+2516)
	a = m.M
	cR = 0
	if g != 0 {
		T = cR
		goto k
	}
	H = cR
	goto i
ak:
	di = Fn2440(m, h)
	a = m.M
	g = di
	goto B
al:
	dh = Fn2439(m, h)
	a = m.M
	g = dh
	goto B
k:
	cT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cT {
		H = T
		goto i
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cU
	if cU != 0 {
		H = T
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	H = T
	goto i
a:
	cS = m.G1
	Fn2297(m, cS+60166, r, cS+2516)
	a = m.M
	T = 0
	goto k
am:
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aK {
		goto D
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aL
	if aL != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	aM = 435
	dj = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[20])))
	v = m.Env.PyObject_RichCompare(m, g, dk, int32(3))
	a = m.M
	if v == 0 {
		r = aM
		goto a
	}
	dl = m.G33
	if v == dl {
		goto E
	}
	dm = m.G34
	if v == dm {
		goto E
	}
	dn = m.G5
	if v != dn {
		goto an
	}
E:
	do = m.G33
	an = base.B2i32(v == do)
ao:
	aN = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aN {
		goto F
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aO
	if aO != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
F:
	if an < 0 {
		r = aM
		goto a
	}
	if an == 0 {
		goto l
	}
	dq = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[19])))
	dr = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(dr)+72))
	if aQ == 0 {
		goto ap
	}
	ds = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, b, aP)
	a = m.M
	w = ds
aq:
	if w != 0 {
		goto ar
	}
	r = 436
	goto a
an:
	dp = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	an = dp
	goto ao
l:
	dH = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[19])))
	dI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(dI)+72))
	if bc == 0 {
		goto as
	}
	dJ = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, b, bb)
	a = m.M
	J = dJ
at:
	if J != 0 {
		goto au
	}
	r = 437
	goto a
ap:
	dt = m.Env.PyObject_GetAttr(m, b, aP)
	a = m.M
	w = dt
	goto aq
ar:
	du = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[21])))
	dv = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(dv)+72))
	if aS == 0 {
		goto av
	}
	dw = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, w, aR)
	a = m.M
	i = dw
aw:
	if i != 0 {
		goto ax
	}
	aT = 0
	D = aT
	E = w
	F = aT
	G = 436
	goto g
av:
	dx = m.Env.PyObject_GetAttr(m, w, aR)
	a = m.M
	i = dx
	goto aw
ax:
	aU = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aU {
		goto G
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aV
	if aV != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
G:
	dy = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dz = m.G16
	if dy != dz {
		goto ay
	}
	aW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aW {
		s = g
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aW + 1
	s = g
H:
	dA = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(dA)+64))
	if aY == 0 {
		goto az
	}
	aZ = 436
	dB = m.G1
	dC = m.Env.Py_EnterRecursiveCall(m, dB+12836)
	a = m.M
	if dC == 0 {
		goto aA
	}
	a0 = 0
	x = a0
	u = i
	y = s
	z = a0
	A = aZ
	goto c
ay:
	aX = m.Env.PySequence_Tuple(m, g)
	a = m.M
	if aX != 0 {
		s = aX
		goto H
	}
	ao = 0
	x = ao
	u = i
	y = ao
	z = ao
	A = 436
	goto c
I:
	a5 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a5 {
		goto J
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a6
	if a6 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
J:
	a7 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a7 {
		goto K
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a8
	if a8 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
K:
	a9 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < a9 {
		goto l
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ba
	if ba != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	goto l
az:
	a3 = 0
	a4 = m.Env.PyObject_Call(m, i, s, a3)
	a = m.M
	if a4 != 0 {
		ab = a4
		goto I
	}
	x = a3
	u = i
	y = s
	z = 0
	A = 436
	goto c
aA:
	a1 = 0
	a2 = m.T0[aY].(func(*base.Module, int32, int32, int32) int32)(m, i, s, a1)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if a2 != 0 {
		ab = a2
		goto I
	}
	dD = m.Env.PyErr_Occurred(m)
	a = m.M
	if dD != 0 {
		goto aB
	}
	dE = m.G1
	dF = m.G28
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	m.Env.PyErr_SetString(m, dG, dE+47128)
	a = m.M
aB:
	x = a1
	u = i
	y = s
	z = 0
	A = aZ
	goto c
as:
	dK = m.Env.PyObject_GetAttr(m, b, bb)
	a = m.M
	J = dK
	goto at
au:
	bd = m.Env.PyObject_Size(m, J)
	a = m.M
	if bd == -1 {
		O = J
		P = 0
		Q = 437
		goto j
	}
	be = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < be {
		goto L
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bf
	if bf != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
L:
	if bd < 1 {
		goto e
	}
	dL = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[19])))
	dM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(dM)+72))
	if bh == 0 {
		goto aC
	}
	dN = m.T0[bh].(func(*base.Module, int32, int32) int32)(m, b, bg)
	a = m.M
	n = dN
aD:
	ap = 438
	if n == 0 {
		r = ap
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bi {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bi + 1
aE:
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bj
	dP = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = n
	t = m.Env.PyObject_VectorcallMethod(m, dQ, c+56, int32(-2147483647), bj)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bk {
		goto s
	}
	aq = bk + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aq
	if aq != 0 {
		bm = aq
		goto aF
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bl {
		goto s
	}
	bm = bl
aF:
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bn
	if bn != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
s:
	if t == 0 {
		r = ap
		goto a
	}
	dR = m.G33
	if t == dR {
		goto M
	}
	dS = m.G34
	if t == dS {
		goto M
	}
	dT = m.G5
	if t != dT {
		goto aG
	}
M:
	dU = m.G33
	bq = base.B2i32(t == dU)
aH:
	br = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < br {
		goto N
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bs
	if bs != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
N:
	if bq == 0 {
		goto O
	}
	dV = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[23])))
	dW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(dW)+72))
	if bu == 0 {
		goto aI
	}
	dX = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, b, bt)
	a = m.M
	o = dX
aJ:
	if o == 0 {
		r = ap
		goto a
	}
	dZ = m.G33
	if o == dZ {
		goto P
	}
	d0 = m.G34
	if o == d0 {
		goto P
	}
	d1 = m.G5
	if o != d1 {
		goto aK
	}
P:
	d2 = m.G33
	bx = base.B2i32(o == d2)
aL:
	by = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < by {
		goto Q
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bz
	if bz != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Q:
	if bx == 0 {
		goto O
	}
	d3 = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[23])))
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(d4)+72))
	if bB == 0 {
		goto aM
	}
	d5 = m.T0[bB].(func(*base.Module, int32, int32) int32)(m, b, bA)
	a = m.M
	d = d5
aN:
	if d != 0 {
		goto aO
	}
	r = 439
	goto a
e:
	eJ = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[19])))
	eK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(eK)+72))
	if cv == 0 {
		goto aP
	}
	eL = m.T0[cv].(func(*base.Module, int32, int32) int32)(m, b, cu)
	a = m.M
	q = eL
aQ:
	cw = 442
	if q == 0 {
		r = cw
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cx {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = cx + 1
aR:
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = cy
	eN = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = q
	ah = m.Env.PyObject_VectorcallMethod(m, eO, c+56, int32(-2147483647), cy)
	a = m.M
	cz = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cz {
		goto t
	}
	az = cz + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = az
	if az != 0 {
		cB = az
		goto aS
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	cA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cA {
		goto t
	}
	cB = cA
aS:
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cC
	if cC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
t:
	if ah == 0 {
		r = cw
		goto a
	}
	cD = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cD {
		goto R
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cE
	if cE != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
R:
	cF = m.G5
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < cG {
		T = cF
		goto k
	}
	cH = m.G5
	*(*int32)(unsafe.Add(a, uint32(cH))) = cG + 1
	T = cH
	goto k
aC:
	dO = m.Env.PyObject_GetAttr(m, b, bg)
	a = m.M
	n = dO
	goto aD
aG:
	bo = 0
	bp = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if bo <= bp {
		bq = bp
		goto aH
	}
	K = t
	L = bo
	N = 438
	goto f
S:
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
	goto e
m:
	cp = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cp {
		goto T
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cq
	if cq != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
T:
	cr = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cr {
		goto e
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cs
	if cs != 0 {
		goto e
	}
	ct = d
	goto S
u:
	D = d
	E = e
	F = 0
	G = 439
	goto g
O:
	es = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[23])))
	et = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(et)+72))
	if b9 == 0 {
		goto aT
	}
	eu = m.T0[b9].(func(*base.Module, int32, int32) int32)(m, b, b8)
	a = m.M
	f = eu
aU:
	if f != 0 {
		goto aV
	}
	r = 441
	goto a
aI:
	dY = m.Env.PyObject_GetAttr(m, b, bt)
	a = m.M
	o = dY
	goto aJ
aK:
	bv = 0
	bw = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if bv <= bw {
		bx = bw
		goto aL
	}
	K = o
	L = bv
	N = 438
	goto f
aM:
	d6 = m.Env.PyObject_GetAttr(m, b, bA)
	a = m.M
	d = d6
	goto aN
aO:
	B = Fn2393(m, d, -1, 1)
	a = m.M
	if B == 0 {
		O = d
		P = 0
		Q = 439
		goto j
	}
	d7 = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[19])))
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(d8)+72))
	if bD == 0 {
		goto aW
	}
	d9 = m.T0[bD].(func(*base.Module, int32, int32) int32)(m, b, bC)
	a = m.M
	j = d9
aX:
	ar = 439
	bE = 0
	if j != 0 {
		goto aY
	}
	x = d
	u = B
	y = 0
	z = bE
	A = ar
	goto c
aW:
	ea = m.Env.PyObject_GetAttr(m, b, bC)
	a = m.M
	j = ea
	goto aX
aY:
	eb = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ec = m.G15
	if eb != ec {
		goto aZ
	}
	bF = *(*int32)(unsafe.Add(a, uint32(j)))
	if bF <= 1073741823 {
		goto a0
	}
	C = j
v:
	e = m.Env.PyNumber_InPlaceAdd(m, B, C)
	a = m.M
	if e != 0 {
		goto a1
	}
	x = d
	u = B
	y = 0
	z = C
	A = ar
	goto c
U:
	if 1073741823 < as {
		C = ac
		goto v
	}
	bI = as + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bI
	if bI != 0 {
		C = ac
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	C = ac
	goto v
aZ:
	bH = m.Env.PyObject_Str(m, j)
	a = m.M
	if bH == 0 {
		x = d
		u = B
		y = j
		z = bE
		A = ar
		goto c
	}
	ed = *(*int32)(unsafe.Add(a, uint32(j)))
	as = ed
	ac = bH
	goto U
a0:
	bG = bF + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = bG
	as = bG
	ac = j
	goto U
a1:
	bJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bJ {
		goto V
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bK
	if bK != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
V:
	bL = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bL {
		goto W
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bM
	if bM != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
W:
	S = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ee = m.G22
	if S != ee {
		goto a2
	}
	bN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bN == 0 {
		goto n
	}
	bO = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bO {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bO + 1
a3:
	ef = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bP = ef + bN<<2 + -4
	at = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = e
	bQ = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bQ {
		goto m
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = bR
	if bR != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	goto m
b:
	b7 = 0
	if b7 <= p {
		goto m
	}
	D = d
	E = e
	F = b7
	G = 439
	goto g
n:
	W = m.Env.PyLong_FromSsize_t(m, int32(-1))
	a = m.M
	if W == 0 {
		goto u
	}
	ax = m.Env.PyObject_SetItem(m, d, W, e)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b5 {
		p = ax
		goto b
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = b6
	if b6 != 0 {
		p = ax
		goto b
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	p = ax
	goto b
a2:
	eg = m.G23
	if S != eg {
		goto a4
	}
	eh = m.G23
	ei = *(*int32)(unsafe.Add(a, uint32(eh)+56))
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+8))
	U = m.Env.PyLong_FromSsize_t(m, int32(-1))
	a = m.M
	if U == 0 {
		goto u
	}
	au = m.T0[ej].(func(*base.Module, int32, int32, int32) int32)(m, d, U, e)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bS {
		p = au
		goto b
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bT
	if bT != 0 {
		p = au
		goto b
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	p = au
	goto b
a4:
	ek = *(*int32)(unsafe.Add(a, uint32(S)+84))
	bU = ek & 96
	if bU == 32 {
		goto w
	}
	bV = *(*int32)(unsafe.Add(a, uint32(S)+56))
	if bV == 0 {
		goto w
	}
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+8))
	if bW == 0 {
		goto w
	}
	V = m.Env.PyLong_FromSsize_t(m, int32(-1))
	a = m.M
	if V == 0 {
		goto u
	}
	av = m.T0[bW].(func(*base.Module, int32, int32, int32) int32)(m, d, V, e)
	a = m.M
	bX = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bX {
		p = av
		goto b
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bY
	if bY != 0 {
		p = av
		goto b
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	p = av
	goto b
w:
	ad = *(*int32)(unsafe.Add(a, uint32(S)+52))
	if ad == 0 {
		goto X
	}
	el = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	if el == 0 {
		goto X
	}
	bZ = -1
	b0 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if b0 == 0 {
		aw = bZ
		goto Y
	}
	b1 = 0
	b2 = m.T0[b0].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if b2 < b1 {
		goto a5
	}
	aw = b2 + -1
Y:
	ep = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	eq = m.T0[ep].(func(*base.Module, int32, int32, int32) int32)(m, d, aw, e)
	a = m.M
	p = eq
	goto b
X:
	if bU != 32 {
		goto n
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(S)+56))
	if b3 == 0 {
		goto n
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	if b4 == 0 {
		goto n
	}
	er = Fn2441(m, d, b4, -1, e)
	a = m.M
	p = er
	goto b
a5:
	em = m.G35
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = m.Env.PyErr_ExceptionMatches(m, en)
	a = m.M
	if eo == 0 {
		D = d
		E = e
		F = b1
		G = 439
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	aw = bZ
	goto Y
aT:
	ev = m.Env.PyObject_GetAttr(m, b, b8)
	a = m.M
	f = ev
	goto aU
aV:
	ew = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[19])))
	ex = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(ex)+72))
	if cb == 0 {
		goto a6
	}
	ey = m.T0[cb].(func(*base.Module, int32, int32) int32)(m, b, ca)
	a = m.M
	k = ey
a7:
	cc = 441
	if k != 0 {
		goto a8
	}
	O = f
	P = 0
	Q = cc
	goto j
a6:
	ez = m.Env.PyObject_GetAttr(m, b, ca)
	a = m.M
	k = ez
	goto a7
a8:
	eA = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eB = m.G15
	if eA != eB {
		goto a9
	}
	cd = *(*int32)(unsafe.Add(a, uint32(k)))
	if cd <= 1073741823 {
		goto ba
	}
	l = k
x:
	eD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eE = m.G22
	if eD != eE {
		goto bb
	}
	ch = *(*int32)(unsafe.Add(a, uint32(f)+16))
	af = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ch <= af {
		goto Z
	}
	if af <= ch>>1 {
		goto Z
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ci {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ci + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = af + 1
	eF = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(eF+af<<2))) = l
o:
	cl = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cl {
		goto aa
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cm
	if cm != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aa:
	cn = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cn {
		goto e
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = co
	if co != 0 {
		goto e
	}
	ct = l
	goto S
ab:
	if 1073741823 < ay {
		l = ae
		goto x
	}
	cg = ay + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cg
	if cg != 0 {
		l = ae
		goto x
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	l = ae
	goto x
a9:
	cf = m.Env.PyObject_Str(m, k)
	a = m.M
	if cf != 0 {
		goto bd
	}
	D = f
	E = k
	F = 0
	G = 441
	goto g
ba:
	ce = cd + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = ce
	ae = k
	ay = ce
	goto ab
bd:
	eC = *(*int32)(unsafe.Add(a, uint32(k)))
	ae = cf
	ay = eC
	goto ab
be:
	cj = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cj {
		goto o
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ck
	if ck != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	goto o
ac:
	O = f
	P = l
	Q = cc
	goto j
bb:
	eH = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = f
	ag = m.Env.PyObject_VectorcallMethod(m, eI, c+56, int32(-2147483646), int32(0))
	a = m.M
	if ag != 0 {
		goto be
	}
	goto ac
Z:
	eG = m.Env.PyList_Append(m, f, l)
	a = m.M
	if eG < 0 {
		goto ac
	}
	goto o
aP:
	eM = m.Env.PyObject_GetAttr(m, b, cu)
	a = m.M
	q = eM
	goto aQ
}
func Fn3914(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a9, dD, b, dE, aL, aM, ba, dF, dG, G, ag, dH, dI, dJ, ah, bb int32
	var o, ai, e, aj, dK, dL, dM, bc, bd, be, dN, bf, dO, bg, dP, dQ int32
	var d, ak, al, dR, bh, dS, dT, dU, bi, dV, dW, bj, dX, bk, bl, bm int32
	var bn, H, bo, bp, dY, dZ, aN, aO, bq, br, d0, am, an, aP, aQ, V int32
	var I, bs, bt, p, bu, bv, bw, f, q, r, h, c, bx, d1, aR, by int32
	var bz, bA, N, bB, bC, d2, bD, d3, bE, d4, d5, J, bF, bG, bH, aS int32
	var bI, d6, aT, d7, W, bJ, bK, d8, d9, ea, bL, g, bM, eb, aU, ec int32
	var X, bN, bO, ed, ee, ef, bP, ao, Y, K, eg, bQ, eh, ei, ej, ek int32
	var ap, aV, bR, bS, bT, bU, Z, bV, bW, bX, bY, el, aq, bZ, b0, b1 int32
	var b2, b3, b4, aW, i, em, en, eo, ep, b5, b6, b7, b8, b9, ca, cb int32
	var cc, cd, ce, eq, aX, er, aa, cf, cg, es, et, eu, ch, j, ev, ew int32
	var aY, aZ, ci, cj, ck, cl, ab, O, cm, cn, co, ex, cp, cq, cr, cs int32
	var a0, k, ey, ez, eA, eB, ct, cu, cv, cw, eC, cx, eD, cy, eE, eF int32
	var ar, cz, cA, a1, a2, cB, eG, cC, eH, eI, cD, eJ, cE, eK, eL, l int32
	var cF, eM, a3, eN, ac, cG, cH, eO, eP, eQ, cI, n, eR, eS, a4, a5 int32
	var cJ, cK, cL, cM, P, L, cN, cO, eT, ad, cP, eU, cQ, cR, a6, cS int32
	var cT, cU, cV, s, cW, cX, cY, cZ, as, c0, eV, eW, a7, c1, c2, c3 int32
	var c4, c5, c6, c7, t, u, v, w, x, c8, c9, da, db, dc, dd, at int32
	var au, av, aw, ax, ay, az, aA, de, df, aB, aC, Q, R, y, z, S int32
	var T, ae, U, A, aD, dg, dh, aE, di, dj, dk, dl, dm, dn, do, dp int32
	var dq, eX, aF, a8, aG, aH, aI, aJ, dr, B, C, D, E, F, ds, dt int32
	var du, dv, dw, dx, dy, dz, aK, dA, dB, dC, af int32
	var eY int64
	_, _, _ = dJ, dM, dU
	a9 = 0
	dD = m.G0
	b = dD - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a9
	dE = m.G1
	eY = *(*int64)(unsafe.Add(a, uint32(dE)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eY
	if l3 == a9 {
		goto B
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aL < 0 {
		goto b
	}
	if aL == 0 {
		goto B
	}
	switch l2 {
	case 0:
		goto C
	case 1:
		goto ag
	default:
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aj + 25206
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aj + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aj + 99017
	dK = m.G26
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = m.Env.PyErr_Format(m, dL, aj+98397, b+16)
	a = m.M
b:
	dC = m.G1
	Fn3770(m, dC+25187, 458, dC+3699)
	a = m.M
	af = 0
f:
	m.G0 = b + 112
	return af
c:
	if B == 0 {
		goto i
	}
	ds = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ds {
		goto i
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dt
	if dt != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
i:
	if D == 0 {
		goto j
	}
	du = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < du {
		goto j
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dv
	if dv != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
j:
	if E == 0 {
		goto k
	}
	dw = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dw {
		goto k
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dx
	if dx != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
k:
	if F == 0 {
		goto l
	}
	dy = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dy {
		goto l
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dz
	if dz != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
l:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aK == 0 {
		af = C
		goto f
	}
	dA = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dA {
		af = C
		goto f
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dB
	if dB != 0 {
		af = C
		goto f
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	af = C
	goto f
D:
	if 1073741823 < a8 {
		B = aF
		C = aG
		D = aH
		E = aI
		F = aJ
		goto c
	}
	dr = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dr
	if dr != 0 {
		B = aF
		C = aG
		D = aH
		E = aI
		F = aJ
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	B = aF
	C = aG
	D = aH
	E = aI
	F = aJ
	goto c
d:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aD == 0 {
		goto m
	}
	dg = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dg {
		goto m
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dh
	if dh != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
m:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aE == 0 {
		goto n
	}
	di = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < di {
		goto n
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dj
	if dj != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
n:
	if y == 0 {
		goto o
	}
	dk = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dk {
		goto o
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dl
	if dl != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
o:
	if z == 0 {
		goto p
	}
	dm = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dm {
		goto p
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dn
	if dn != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
p:
	if A == 0 {
		goto q
	}
	do = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < do {
		goto q
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dp
	if dp != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
q:
	dq = m.G1
	Fn3770(m, dq+25187, ae, dq+3699)
	a = m.M
	if e != 0 {
		goto ai
	}
	B = R
	C = 0
	D = S
	E = T
	F = U
	goto c
g:
	Q = 0
	R = aB
	y = Q
	z = Q
	S = Q
	T = Q
	ae = aC
	U = Q
	A = Q
	goto d
aj:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = be
	dN = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[27])))
	dO = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(dO)+72))
	if bg == be {
		goto ak
	}
	dP = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, o, bf)
	a = m.M
	d = dP
al:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	ak = 460
	al = 0
	if d == al {
		aB = al
		aC = ak
		goto g
	}
	dR = m.G5
	if d != dR {
		goto am
	}
	bh = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bh + 19215
	dS = m.G4
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = m.Env.PyErr_Format(m, dT, bh+98657, b)
	a = m.M
	aB = al
	aC = ak
	goto g
an:
	if G == 0 {
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bc {
		goto b
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bd
	if bd != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto b
r:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ai
	e = m.Env.PyList_New(m, ai)
	a = m.M
	if e != 0 {
		goto aj
	}
	aB = ai
	aC = 459
	goto g
B:
	if l2 != 1 {
		goto ah
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	bb = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bb {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bb + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ah
	o = ah
	goto r
C:
	dF = m.G1
	dG = Fn3867(m, l3, l1+l2<<2, b+80, b+76, l2, aL, dF+25206)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if dG < 0 {
		goto an
	}
	if l2 != 0 {
		o = G
		goto r
	}
	if G != 0 {
		o = G
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ag + 25206
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ag + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ag + 99017
	dH = m.G26
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = m.Env.PyErr_Format(m, dI, ag+98397, b+48)
	a = m.M
	goto b
ag:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)))
	ba = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ba {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = ba + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aM
	goto C
ak:
	dQ = m.Env.PyObject_GetAttr(m, o, bf)
	a = m.M
	d = dQ
	goto al
am:
	bi = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dV = m.G23
	dW = m.G1
	if bi == dV {
		goto aq
	}
	bj = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[28])))
	dX = m.G18
	if bi != dX {
		goto ar
	}
aq:
	bk = m.Env.PyDict_Size(m, d)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(d)))
	if bl <= 1073741823 {
		goto as
	}
	aP = bk
	aQ = 1
	V = d
E:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = V
	I = 0
	if V == I {
		R = al
		y = I
		z = I
		S = I
		T = I
		ae = ak
		U = I
		A = I
		goto d
	}
	bs = aP
	bt = aQ
	p = V
at:
	bu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bu {
		goto F
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bv
	if bv != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
F:
	bw = b + 84
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f
	q = f
	r = f
	h = f
	c = f
au:
	bx = 0
	d1 = Fn3894(m, p, bs, b+108, b+100, b+104, bt)
	a = m.M
	switch d1 + 1 {
	case 0:
		at = q
		au = bx
		av = bx
		aw = r
		ax = h
		ay = 460
		az = c
		aA = f
		goto av
	case 1:
		goto aw
	default:
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if q == 0 {
		goto s
	}
	by = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < by {
		goto s
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bz
	if bz != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
s:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bA
	N = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if r == bA {
		goto t
	}
	bB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bB {
		goto t
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bC
	if bC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
t:
	d2 = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[29])))
	d3 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(d3)+72))
	if bE == 0 {
		goto ax
	}
	d4 = m.T0[bE].(func(*base.Module, int32, int32) int32)(m, N, bD)
	a = m.M
	J = d4
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = J
	if J != 0 {
		goto az
	}
	bF = 0
	c8 = bF
	c9 = bF
	da = h
	db = 461
	dc = c
	dd = f
aA:
	at = aR
	au = c8
	av = c9
	aw = N
	ax = da
	ay = db
	az = dc
	aA = dd
av:
	de = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < de {
		R = at
		y = au
		z = av
		S = aw
		T = ax
		ae = ay
		U = az
		A = aA
		goto d
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = df
	if df != 0 {
		R = at
		y = au
		z = av
		S = aw
		T = ax
		ae = ay
		U = az
		A = aA
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	R = at
	y = au
	z = av
	S = aw
	T = ax
	ae = ay
	U = az
	A = aA
	goto d
G:
	bs = 0
	bt = bn
	p = H
	goto at
ar:
	if bj == 0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	bn = 0
	H = m.Env.PyObject_VectorcallMethod(m, bj, b+80, int32(-2147483647), bn)
	a = m.M
	if H != 0 {
		goto aC
	}
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bo
	aB = bo
	aC = ak
	goto g
as:
	bm = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bl + bm
	aP = bk
	aQ = bm
	V = d
	goto E
h:
	aP = am
	aQ = 0
	V = an
	goto E
aB:
	d0 = m.Env.PyObject_GetIter(m, d)
	a = m.M
	am = 0
	an = d0
	goto h
aC:
	bp = *(*int32)(unsafe.Add(a, uint32(H)+4))
	dY = m.G16
	if bp == dY {
		goto G
	}
	dZ = m.G22
	if bp == dZ {
		goto G
	}
	aN = m.Env.PyObject_GetIter(m, H)
	a = m.M
	aO = 0
	bq = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bq {
		am = aO
		an = aN
		goto h
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = br
	if br != 0 {
		am = aO
		an = aN
		goto h
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	am = aO
	an = aN
	goto h
a:
	c8 = t
	c9 = u
	da = J
	db = v
	dc = w
	dd = x
	goto aA
H:
	c7 = 0
	t = c7
	u = c7
	v = c5
	w = c
	x = c6
	goto a
I:
	c5 = 462
	c6 = f
	goto H
J:
	t = g
	u = 0
	v = 462
	w = c
	x = f
	goto a
u:
	c4 = 0
	t = aW
	u = c4
	v = Y
	w = c
	x = c4
	goto a
aD:
	c3 = 0
	t = aW
	u = c3
	v = 467
	w = l
	x = c3
	goto a
e:
	cF = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[30])))
	a3 = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[31])))
	eN = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, eM, a3, eN)
	a = m.M
	if ac == 0 {
		goto aE
	}
	cG = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cG {
		n = ac
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = cG + 1
	n = ac
K:
	eR = *(*int32)(unsafe.Add(a, uint32(n)+4))
	eS = m.G32
	if eR == eS {
		goto aF
	}
	P = n
	L = 0
	cN = -2147483648
	cO = b + 80 | 4
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	eT = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ad
	if ad != 0 {
		goto aH
	}
	cX = P
	cY = L
aI:
	t = cX
	u = 0
	v = 467
	w = l
	x = cY
	goto a
L:
	eG = m.G5
	cC = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < cC {
		goto aJ
	}
	eH = m.G5
	*(*int32)(unsafe.Add(a, uint32(eH))) = cC + 1
aJ:
	eI = m.G5
	if c == 0 {
		l = eI
		goto e
	}
	cD = *(*int32)(unsafe.Add(a, uint32(c)))
	eJ = m.G5
	if 1073741823 < cD {
		l = eJ
		goto e
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cE
	eK = m.G5
	if cE != 0 {
		l = eK
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	eL = m.G5
	l = eL
	goto e
v:
	cB = 0
	t = cB
	u = a1
	v = a2
	w = c
	x = cB
	goto a
M:
	cc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cc {
		goto N
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cd
	if cd != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if cb != 0 {
		goto L
	}
	ce = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[30])))
	aX = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[33])))
	er = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, eq, aX, er)
	a = m.M
	if aa == 0 {
		goto aK
	}
	cf = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cf {
		j = aa
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = cf + 1
	j = aa
O:
	ev = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ew = m.G32
	if ev == ew {
		goto aL
	}
	ab = j
	O = 0
	cm = -2147483647
	cn = bw
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = O
	co = 0
	ex = Fn3766(m, ab, cn, cm, co)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ex
	if O == co {
		goto w
	}
	cp = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cp {
		goto w
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cq
	if cq != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
w:
	cr = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cr {
		goto P
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cs
	if cs != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
P:
	a0 = 0
	k = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if k == a0 {
		a1 = a0
		a2 = Y
		goto v
	}
	ey = m.G33
	if k == ey {
		goto Q
	}
	ez = m.G34
	if k == ez {
		goto Q
	}
	eA = m.G5
	if k != eA {
		goto aN
	}
Q:
	eB = m.G33
	cu = base.B2i32(k == eB)
aO:
	cv = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cv {
		goto R
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cw
	if cw != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if cu != 0 {
		goto L
	}
	eC = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[34])))
	eD = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(eD)+72))
	if cy == 0 {
		goto aP
	}
	eE = m.T0[cy].(func(*base.Module, int32, int32) int32)(m, o, cx)
	a = m.M
	ar = eE
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ar
	if ar != 0 {
		goto aR
	}
	a1 = a0
	a2 = 465
	goto v
aw:
	b7 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b7 {
		goto S
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b8
	if b8 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
S:
	b9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if b9 <= 1073741823 {
		goto aS
	}
	B = q
	C = e
	D = r
	E = h
	F = c
	goto c
ax:
	d5 = m.Env.PyObject_GetAttr(m, N, bD)
	a = m.M
	J = d5
	goto ay
az:
	if h == 0 {
		goto x
	}
	bG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bG {
		goto x
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bH
	if bH != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aS
	bI = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[30])))
	aT = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[35])))
	d7 = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, d6, aT, d7)
	a = m.M
	if W == aS {
		goto aT
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bJ {
		g = W
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bJ + 1
	g = W
T:
	bM = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[30])))
	aU = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[36])))
	ec = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, eb, aU, ec)
	a = m.M
	if X == 0 {
		goto aU
	}
	bN = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bN {
		ao = X
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bN + 1
	ao = X
U:
	Y = 462
	K = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if K == 0 {
		t = g
		u = ao
		v = Y
		w = c
		x = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = ao
	eg = m.G23
	bQ = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < bQ {
		goto aV
	}
	eh = m.G23
	*(*int32)(unsafe.Add(a, uint32(eh))) = bQ + 1
aV:
	ei = m.G23
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ek = m.G32
	if ej == ek {
		goto aW
	}
	Z = g
	bV = 0
	bW = -2147483646
	bX = bw
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bV
	bY = 0
	el = Fn3766(m, Z, bX, bW, bY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = el
	aq = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aq == bY {
		goto y
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bZ {
		goto y
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = b0
	if b0 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	b1 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < b1 {
		goto V
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = b2
	if b2 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
V:
	b3 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b3 {
		goto W
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = b4
	if b4 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
W:
	aW = 0
	i = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if i == aW {
		goto u
	}
	em = m.G33
	if i == em {
		goto X
	}
	en = m.G34
	if i == en {
		goto X
	}
	eo = m.G5
	if i != eo {
		goto aY
	}
X:
	ep = m.G33
	cb = base.B2i32(i == ep)
	goto M
aT:
	bK = m.Env.PyErr_Occurred(m)
	a = m.M
	if bK == 0 {
		goto aZ
	}
	d8 = m.G8
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = m.Env.PyErr_GivenExceptionMatches(m, bK, d9)
	a = m.M
	if ea == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aZ:
	bL = Fn3773(m, aT)
	a = m.M
	if bL == 0 {
		goto I
	}
	g = bL
	goto T
aU:
	bO = m.Env.PyErr_Occurred(m)
	a = m.M
	if bO == 0 {
		goto a0
	}
	ed = m.G8
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = m.Env.PyErr_GivenExceptionMatches(m, bO, ee)
	a = m.M
	if ef == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a0:
	bP = Fn3773(m, aU)
	a = m.M
	if bP == 0 {
		goto J
	}
	ao = bP
	goto U
aW:
	ap = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ap
	aV = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bR {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bR + 1
a1:
	bS = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bS {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bS + 1
a2:
	bT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bT {
		goto Y
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bU
	if bU != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Y:
	Z = aV
	bV = ap
	bW = 3
	bX = b + 80
	goto aX
aY:
	b5 = 0
	b6 = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if b5 <= b6 {
		cb = b6
		goto M
	}
	a1 = b5
	a2 = Y
	goto v
aS:
	ca = b9 + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ca
	aF = q
	a8 = ca
	aG = e
	aH = r
	aI = h
	aJ = c
	goto D
aK:
	cg = m.Env.PyErr_Occurred(m)
	a = m.M
	if cg == 0 {
		goto a3
	}
	es = m.G8
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = m.Env.PyErr_GivenExceptionMatches(m, cg, et)
	a = m.M
	if eu == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a3:
	ch = Fn3773(m, aX)
	a = m.M
	if ch == 0 {
		goto u
	}
	j = ch
	goto O
aL:
	aY = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < ci {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ci + 1
a4:
	cj = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cj {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = cj + 1
a5:
	ck = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ck {
		goto Z
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cl
	if cl != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
Z:
	ab = aY
	O = aZ
	cm = 2
	cn = b + 80
	goto aM
aN:
	ct = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if 0 <= ct {
		cu = ct
		goto aO
	}
	c5 = Y
	c6 = 0
	goto H
aP:
	eF = m.Env.PyObject_GetAttr(m, o, cx)
	a = m.M
	ar = eF
	goto aQ
aR:
	if c == 0 {
		goto z
	}
	cz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cz {
		goto z
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cA
	if cA != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	l = ar
	goto e
aa:
	goto aD
aE:
	cH = m.Env.PyErr_Occurred(m)
	a = m.M
	if cH == 0 {
		goto a6
	}
	eO = m.G8
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = m.Env.PyErr_GivenExceptionMatches(m, cH, eP)
	a = m.M
	if eQ == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a6:
	cI = Fn3773(m, a3)
	a = m.M
	if cI == 0 {
		goto aa
	}
	n = cI
	goto K
aF:
	a4 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cJ = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < cJ {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = cJ + 1
a7:
	cK = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < cK {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = cK + 1
a8:
	cL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cL {
		goto ab
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cM
	if cM != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ab:
	P = a4
	L = a5
	cN = 1
	cO = b + 80
	goto aG
a9:
	cZ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	as = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cZ <= as {
		goto ac
	}
	if as <= cZ>>1 {
		goto ac
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c0 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = c0 + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = as + 1
	eV = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(eV+as<<2))) = s
bb:
	c1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c1 {
		goto ad
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = c2
	if c2 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	q = aR
	r = N
	h = J
	c = l
	goto au
aH:
	cP = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cP {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = cP + 1
bc:
	eU = m.Env.PyObject_Vectorcall(m, P, cO, cN, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eU
	if L == 0 {
		goto A
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cQ {
		goto A
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cR
	if cR != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
A:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	cS = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < cS {
		goto ae
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = cT
	if cT != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	cU = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cU {
		goto af
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cV
	if cV != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
af:
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if s != 0 {
		goto a9
	}
	cW = 0
	cX = cW
	cY = cW
	goto aI
ac:
	eW = m.Env.PyList_Append(m, e, s)
	a = m.M
	if eW != -1 {
		goto bb
	}
	a7 = 0
	t = a7
	u = a7
	v = 466
	w = l
	x = a7
	goto a
ai:
	eX = *(*int32)(unsafe.Add(a, uint32(e)))
	aF = R
	a8 = eX
	aG = 0
	aH = S
	aI = T
	aJ = U
	goto D
}
func Fn4949(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dk, b, aF, dl, aG, aY, dm, dn, d, c, aZ, aH, am, a0, do, dp int32
	var dq, dr, ds, a1, a2, aI, dt, du, dv, dw, a3, a4, dx, dy, dz, a5 int32
	var dA, a6, dB, dC, g, a7, dD, aJ, dE, V, a8, a9, dF, dG, dH, ba int32
	var n, dI, bb, dJ, bc, dK, dL, o, an, bd, be, bf, dM, aK, dN, W int32
	var bg, bh, dO, dP, dQ, bi, ao, dR, dS, dT, p, dU, bj, dV, bk, dW int32
	var dX, A, bl, bm, bn, dY, ap, bo, bp, bq, br, bs, bt, aq, bu, dZ int32
	var aL, d0, X, bv, bw, bx, d1, d2, d3, aM, d4, aN, Y, by, d5, bz int32
	var d6, bA, d7, d8, h, bB, bC, bD, d9, ea, k, bE, aO, bF, bG, bH int32
	var eb, ec, ed, ee, bI, bJ, bK, bL, bM, ef, bN, eg, aP, eh, Z, bO int32
	var bP, ei, ej, ek, bQ, el, aQ, em, aa, bR, bS, en, eo, ep, bT, l int32
	var eq, bU, er, bV, es, et, B, bW, eu, ev, aR, aS, bX, bY, bZ, b0 int32
	var ab, b1, C, b2, b3, i, b4, b5, b6, b7, b8, b9, ca, cb, ew, cc int32
	var ex, cd, ey, ez, q, eA, ce, eB, cf, eC, eD, j, cg, ch, eE, eF int32
	var eG, eH, ci, cj, ck, cl, cm, D, cn, eI, eJ, s, co, eK, t, cp int32
	var aT, ar, cq, cr, eL, eM, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB int32
	var r, eN, eO, aU, aV, cC, cD, cE, cF, cG, cH, u, E, eP, v, cI int32
	var aW, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, as, eQ, at, eR, cS, eS int32
	var eT, ac, ad, ae, af, F, G, H, I, J, aX, cT, cU, K, L, N int32
	var O, P, ag, ah, ai, aj, ak, cV, cW, Q, R, S, T, au, av, aw int32
	var ax, cX, cY, w, x, y, cZ, c0, e, f, c1, U, z, c2, c3, ay int32
	var c4, c5, az, c6, c7, aA, c8, c9, aB, da, db, aC, dc, dd, aD, de int32
	var df, aE, dg, dh, di, al int32
	var dj, eU, eV int64
	_, _, _ = ds, dw, dT
	dk = m.G0
	b = dk - 112
	m.G0 = b
	dj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dj
	aF = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dl
	eU = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eV
	if l3 == 0 {
		goto z
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aG < 0 {
		goto b
	}
	if aG == 0 {
		goto z
	}
	if l2 != 0 {
		goto A
	}
	aY = 0
	dm = m.G1
	dn = Fn4873(m, l3, l1+l2<<2, b+80, b+64, aY, aG, dm+67515)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if dn < aY {
		goto af
	}
	if d != 0 {
		goto ag
	}
	am = b + 80
k:
	a0 = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(am)))
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a0 + 67515
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dp
	dq = m.G26
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = m.Env.PyErr_Format(m, dr, a0+88246, b+48)
	a = m.M
af:
	if d == 0 {
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a1 {
		goto b
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a2
	if a2 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
b:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aC == 0 {
		goto l
	}
	dc = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dc {
		goto l
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dd
	if dd != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
l:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aD == 0 {
		goto m
	}
	de = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < de {
		goto m
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = df
	if df != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
m:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aE == 0 {
		goto n
	}
	dg = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dg {
		goto n
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dh
	if dh != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
n:
	di = m.G1
	Fn4607(m, di+67488, 925, di+1913)
	a = m.M
	al = 0
f:
	m.G0 = b + 112
	return al
g:
	c2 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < c2 {
		goto B
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = c3
	if c3 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
B:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ay == 0 {
		goto o
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < c4 {
		goto o
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = c5
	if c5 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
o:
	az = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if az == 0 {
		goto p
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < c6 {
		goto p
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = c7
	if c7 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
p:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aA == 0 {
		goto q
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < c8 {
		goto q
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = c9
	if c9 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
q:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aB == 0 {
		al = z
		goto f
	}
	da = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < da {
		al = z
		goto f
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = db
	if db != 0 {
		al = z
		goto f
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	al = z
	goto f
a:
	c1 = m.G1
	Fn4607(m, c1+67488, f, c1+1913)
	a = m.M
	U = e
	z = 0
	goto g
h:
	if x == 0 {
		e = w
		f = y
		goto a
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cZ {
		e = w
		f = y
		goto a
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c0
	if c0 != 0 {
		e = w
		f = y
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	e = w
	f = y
	goto a
C:
	cX = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cX {
		w = au
		x = av
		y = aw
		goto h
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = cY
	if cY != 0 {
		w = au
		x = av
		y = aw
		goto h
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	w = au
	x = av
	y = aw
	goto h
c:
	if T == 0 {
		w = Q
		x = R
		y = S
		goto h
	}
	au = Q
	av = R
	aw = S
	ax = T
	goto C
r:
	cV = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cV {
		Q = ag
		R = ai
		S = aj
		T = ak
		goto c
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cW
	if cW != 0 {
		Q = ag
		R = ai
		S = aj
		T = ak
		goto c
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	Q = ag
	R = ai
	S = aj
	T = ak
	goto c
d:
	if L == 0 {
		Q = K
		R = N
		S = O
		T = P
		goto c
	}
	ag = K
	ah = L
	ai = N
	aj = O
	ak = P
	goto r
i:
	aX = 0
	cT = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cT {
		K = F
		L = G
		N = aX
		O = I
		P = J
		goto d
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cU
	if cU != 0 {
		K = F
		L = G
		N = aX
		O = I
		P = J
		goto d
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	K = F
	L = G
	N = aX
	O = I
	P = J
	goto d
e:
	F = ac
	G = ad
	H = ae
	I = af
	J = 0
	goto i
D:
	ac = c
	ad = 0
	ae = g
	af = 929
	goto e
j:
	bu = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[41])))
	aL = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[42])))
	d0 = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, dZ, aL, d0)
	a = m.M
	if X == 0 {
		goto ah
	}
	bv = *(*int32)(unsafe.Add(a, uint32(X)))
	if bv < 1073741824 {
		goto ai
	}
	if c == X {
		goto s
	}
	D = c
t:
	cn = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cn {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cn + 1
aj:
	eI = m.G34
	eJ = m.G33
	if aq != 0 {
		goto ak
	}
	s = eI
al:
	co = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < co {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = co + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	eK = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[43])))
	if t != 0 {
		goto an
	}
	cA = d
	cB = s
ao:
	K = D
	L = cA
	N = cB
	O = 937
	P = 0
	goto d
u:
	dU = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[44])))
	dV = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(dV)+72))
	if bk == 0 {
		goto ap
	}
	dW = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, p, bj)
	a = m.M
	A = dW
aq:
	if A == 0 {
		F = c
		G = p
		H = g
		I = an
		J = o
		goto i
	}
	bl = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bl {
		goto E
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bm
	if bm != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
E:
	bn = m.Env.PyObject_IsInstance(m, g, o)
	a = m.M
	if bn != 0 {
		ap = bn
		goto ar
	}
	dY = m.Env.PyObject_IsInstance(m, g, A)
	a = m.M
	ap = dY
ar:
	bo = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bo {
		goto F
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bp
	if bp != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
F:
	bq = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bq {
		goto G
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = br
	if br != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
G:
	bs = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bs {
		aq = ap
		goto j
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bt
	if bt != 0 {
		aq = ap
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aq = ap
	goto j
A:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	ao = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ao + 67515
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ao + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ao + 26280
	dR = m.G26
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = m.Env.PyErr_Format(m, dS, ao+98397, b+16)
	a = m.M
	goto b
as:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= a3 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a3 + 1
at:
	a4 = 0
	dx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(dx)+87)))
	if dy&16 == a4 {
		aq = a4
		goto j
	}
	dz = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[45])))
	dA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(dA)+72))
	if a6 == 0 {
		goto au
	}
	dB = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, d, a5)
	a = m.M
	g = dB
av:
	if g != 0 {
		goto aw
	}
	e = c
	f = 929
	goto a
z:
	if l2 != 0 {
		goto A
	}
	aI = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aI + 67515
	dt = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dt
	du = m.G26
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = m.Env.PyErr_Format(m, dv, aI+88246, b)
	a = m.M
	goto b
ag:
	c = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if c == 0 {
		am = b + 80 | 4
		goto k
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aZ == 0 {
		am = b + 80 | 8
		goto k
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aH != 0 {
		goto as
	}
	am = b + 80 | 12
	goto k
au:
	dC = m.Env.PyObject_GetAttr(m, d, a5)
	a = m.M
	g = dC
	goto av
aw:
	a7 = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[41])))
	aJ = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[46])))
	dE = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, dD, aJ, dE)
	a = m.M
	if V == 0 {
		goto ax
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < a8 {
		n = V
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = a8 + 1
	n = V
H:
	dI = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[47])))
	dJ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(dJ)+72))
	if bc == 0 {
		goto ay
	}
	dK = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, n, bb)
	a = m.M
	o = dK
az:
	an = 929
	if o == 0 {
		ac = c
		ad = n
		ae = g
		af = an
		goto e
	}
	bd = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bd {
		goto I
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = be
	if be != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
I:
	bf = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[41])))
	aK = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[46])))
	dN = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, dM, aK, dN)
	a = m.M
	if W == 0 {
		goto aA
	}
	bg = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bg {
		p = W
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bg + 1
	p = W
	goto u
ax:
	a9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a9 == 0 {
		goto aB
	}
	dF = m.G8
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = m.Env.PyErr_GivenExceptionMatches(m, a9, dG)
	a = m.M
	if dH == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aB:
	ba = Fn4614(m, aJ)
	a = m.M
	if ba == 0 {
		goto D
	}
	n = ba
	goto H
ay:
	dL = m.Env.PyObject_GetAttr(m, n, bb)
	a = m.M
	o = dL
	goto az
aA:
	bh = m.Env.PyErr_Occurred(m)
	a = m.M
	if bh == 0 {
		goto J
	}
	dO = m.G8
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = m.Env.PyErr_GivenExceptionMatches(m, bh, dP)
	a = m.M
	if dQ != 0 {
		goto aC
	}
	F = c
	G = 0
	H = g
	I = an
	J = o
	goto i
J:
	bi = Fn4614(m, aK)
	a = m.M
	if bi != 0 {
		p = bi
		goto u
	}
	F = c
	G = 0
	H = g
	I = an
	J = o
	goto i
aC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto J
ap:
	dX = m.Env.PyObject_GetAttr(m, p, bj)
	a = m.M
	A = dX
	goto aq
v:
	eN = *(*int32)(unsafe.Add(a, uint32(r)+4))
	eO = m.G32
	if eN == eO {
		goto aD
	}
	cG = -2147483648
	cH = b + 84
	u = 0
	E = r
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	eP = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[48])))
	if v == 0 {
		cQ = u
		cR = E
		goto aF
	}
	cI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cI {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = cI + 1
aG:
	aW = m.Env.PyObject_Vectorcall(m, E, cH, cG, v)
	a = m.M
	if u == 0 {
		goto w
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cJ {
		goto w
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cK
	if cK != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
w:
	cL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cL {
		goto K
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cM
	if cM != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
K:
	cN = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cN {
		goto L
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cO
	if cO != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
L:
	if aW != 0 {
		goto aH
	}
	cP = 0
	cQ = cP
	cR = cP
aF:
	Q = c
	R = cQ
	S = 933
	T = cR
	goto c
an:
	cr = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cr {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = cr + 1
aI:
	eL = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[49])))
	cs = m.Env.PyObject_VectorcallMethod(m, eM, b+80, int32(-2147483645), t)
	a = m.M
	ct = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ct {
		goto M
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cu
	if cu != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
M:
	cv = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cv {
		goto N
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cw
	if cw != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
N:
	cx = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cx {
		goto O
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cy
	if cy != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
O:
	if cs != 0 {
		U = D
		z = cs
		goto g
	}
	cz = 0
	cA = cz
	cB = cz
	goto ao
aJ:
	cp = 0
	aT = m.Env.PyList_New(m, cp)
	a = m.M
	if aT != 0 {
		goto aK
	}
	e = i
	f = 936
	goto a
s:
	d5 = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[45])))
	d6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(d6)+72))
	if bA == 0 {
		goto aL
	}
	d7 = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, d, bz)
	a = m.M
	h = d7
aM:
	bB = 932
	if h == 0 {
		e = c
		f = bB
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bC {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bC + 1
aN:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bD
	d9 = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	k = m.Env.PyObject_VectorcallMethod(m, ea, b+80, int32(-2147483647), bD)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bE {
		goto x
	}
	aO = bE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aO
	if aO != 0 {
		bG = aO
		goto aO
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	bF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bF {
		goto x
	}
	bG = bF
aO:
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bH
	if bH != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	if k == 0 {
		e = c
		f = bB
		goto a
	}
	eb = m.G33
	if k == eb {
		goto P
	}
	ec = m.G34
	if k == ec {
		goto P
	}
	ed = m.G5
	if k != ed {
		goto aP
	}
P:
	ee = m.G33
	bK = base.B2i32(k == ee)
aQ:
	bL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bL {
		goto Q
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bM
	if bM != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Q:
	ef = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[41])))
	if bK == 0 {
		goto aR
	}
	eg = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[51])))
	eh = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, bN, aP, eh)
	a = m.M
	if Z == 0 {
		goto aS
	}
	bO = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bO {
		r = Z
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bO + 1
	r = Z
	goto v
R:
	if 1073741823 < aN {
		goto S
	}
	by = aN + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = by
	if by != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	if c == Y {
		goto s
	}
	D = c
	goto t
ah:
	bx = m.Env.PyErr_Occurred(m)
	a = m.M
	if bx == 0 {
		goto T
	}
	d1 = m.G8
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = m.Env.PyErr_GivenExceptionMatches(m, bx, d2)
	a = m.M
	if d3 != 0 {
		goto aT
	}
	e = c
	f = 931
	goto a
ai:
	bw = bv + 1
	*(*int32)(unsafe.Add(a, uint32(X))) = bw
	aN = bw
	Y = X
	goto R
T:
	aM = Fn4614(m, aL)
	a = m.M
	if aM != 0 {
		goto aU
	}
	e = c
	f = 931
	goto a
aT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto T
aU:
	d4 = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = d4
	Y = aM
	goto R
S:
	if c != Y {
		D = c
		goto t
	}
	goto s
aL:
	d8 = m.Env.PyObject_GetAttr(m, d, bz)
	a = m.M
	h = d8
	goto aM
aP:
	bI = 0
	bJ = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if bI <= bJ {
		bK = bJ
		goto aQ
	}
	ac = c
	ad = bI
	ae = k
	af = 932
	goto e
aR:
	el = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[52])))
	em = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, bN, aQ, em)
	a = m.M
	if aa == 0 {
		goto aV
	}
	bR = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bR {
		l = aa
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bR + 1
	l = aa
U:
	eq = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[53])))
	er = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(er)+72))
	if bV == 0 {
		goto aW
	}
	es = m.T0[bV].(func(*base.Module, int32, int32) int32)(m, d, bU)
	a = m.M
	B = es
aX:
	if B != 0 {
		goto aY
	}
	bW = 0
	ag = c
	ah = l
	ai = bW
	aj = 934
	ak = bW
	goto r
aS:
	bP = m.Env.PyErr_Occurred(m)
	a = m.M
	if bP == 0 {
		goto V
	}
	ei = m.G8
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = m.Env.PyErr_GivenExceptionMatches(m, bP, ej)
	a = m.M
	if ek != 0 {
		goto aZ
	}
	e = c
	f = 933
	goto a
V:
	bQ = Fn4614(m, aP)
	a = m.M
	if bQ != 0 {
		r = bQ
		goto v
	}
	e = c
	f = 933
	goto a
aZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto V
aV:
	bS = m.Env.PyErr_Occurred(m)
	a = m.M
	if bS == 0 {
		goto W
	}
	en = m.G8
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = m.Env.PyErr_GivenExceptionMatches(m, bS, eo)
	a = m.M
	if ep != 0 {
		goto a0
	}
	e = c
	f = 934
	goto a
W:
	bT = Fn4614(m, aQ)
	a = m.M
	if bT != 0 {
		l = bT
		goto U
	}
	e = c
	f = 934
	goto a
a0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto W
aW:
	et = m.Env.PyObject_GetAttr(m, d, bU)
	a = m.M
	B = et
	goto aX
aY:
	eu = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ev = m.G32
	if eu == ev {
		goto a1
	}
	ab = l
	b1 = -2147483647
	C = 0
	b2 = b + 84
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	b3 = 0
	i = Fn4603(m, ab, b2, b1, b3)
	a = m.M
	if C == b3 {
		goto y
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b4 {
		goto y
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = b5
	if b5 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
y:
	b6 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b6 {
		goto X
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = b7
	if b7 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
X:
	b8 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b8 {
		goto Y
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = b9
	if b9 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
Y:
	if i != 0 {
		goto a3
	}
	e = c
	f = 934
	goto a
a1:
	aR = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bX {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bX + 1
a4:
	bY = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bY {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bY + 1
a5:
	bZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bZ {
		goto Z
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b0
	if b0 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Z:
	ab = aR
	b1 = 2
	C = aS
	b2 = b + 80
	goto a2
a3:
	ca = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ca {
		goto aa
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cb
	if cb != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aa:
	ew = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[45])))
	ex = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(ex)+72))
	if cd == 0 {
		goto a6
	}
	ey = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, d, cc)
	a = m.M
	q = ey
a7:
	if q != 0 {
		goto a8
	}
	e = i
	f = 935
	goto a
a6:
	ez = m.Env.PyObject_GetAttr(m, d, cc)
	a = m.M
	q = ez
	goto a7
a8:
	eA = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[54])))
	eB = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(eB)+72))
	if cf == 0 {
		goto a9
	}
	eC = m.T0[cf].(func(*base.Module, int32, int32) int32)(m, q, ce)
	a = m.M
	j = eC
ba:
	if j != 0 {
		goto bb
	}
	ac = i
	ad = 0
	ae = q
	af = 935
	goto e
a9:
	eD = m.Env.PyObject_GetAttr(m, q, ce)
	a = m.M
	j = eD
	goto ba
bb:
	cg = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cg {
		goto ab
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ch
	if ch != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ab:
	eE = m.G33
	if j == eE {
		goto ac
	}
	eF = m.G34
	if j == eF {
		goto ac
	}
	eG = m.G5
	if j != eG {
		goto bc
	}
ac:
	eH = m.G33
	ck = base.B2i32(j == eH)
bd:
	cl = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cl {
		goto ad
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cm
	if cm != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ad:
	if ck == 0 {
		goto aJ
	}
	D = i
	goto t
bc:
	ci = 0
	cj = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if ci <= cj {
		ck = cj
		goto bd
	}
	K = i
	L = j
	N = 0
	O = 935
	P = ci
	goto d
ak:
	s = eJ
	goto al
aK:
	ar = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if ar == 0 {
		ag = i
		ah = aT
		ai = cp
		aj = 936
		ak = 0
		goto r
	}
	cq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cq {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cq + 1
be:
	*(*int32)(unsafe.Add(a, uint32(ar)+20)) = aT
	*(*int32)(unsafe.Add(a, uint32(ar)+16)) = i
	U = i
	z = ar
	goto g
aD:
	aU = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < cC {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = cC + 1
bf:
	cD = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < cD {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = cD + 1
bg:
	cE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cE {
		goto ae
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cF
	if cF != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ae:
	cG = 1
	cH = b + 80
	u = aV
	E = aU
	goto aE
aH:
	as = m.Env.PyList_New(m, int32(1))
	a = m.M
	if as == 0 {
		ac = c
		ad = 0
		ae = aW
		af = 933
		goto e
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(as)+12))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = aW
	at = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if at == 0 {
		au = c
		av = 0
		aw = 933
		ax = as
		goto C
	}
	eR = m.G5
	cS = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < cS {
		goto bh
	}
	eS = m.G5
	*(*int32)(unsafe.Add(a, uint32(eS))) = cS + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(at)+20)) = as
	eT = m.G5
	*(*int32)(unsafe.Add(a, uint32(at)+16)) = eT
	U = c
	z = at
	goto g
}
func Fn4955(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var at, dy, b, c, dz, dA, au, a0, dB, dC, dD, a1, dE, av, dF, F int32
	var a2, a3, dG, dH, dI, a4, s, a5, dJ, a6, a7, a8, C, a9, aw, dK int32
	var dL, ba, bb, bc, bd, dM, ax, dN, G, be, bf, dO, dP, dQ, bg, t int32
	var dR, bh, bi, bj, p, bk, ay, dS, dT, bl, bm, bn, bo, dU, dV, bp int32
	var bq, W, dW, br, bs, az, dX, dY, bt, bu, bv, H, bw, dZ, d0, bx int32
	var by, X, d1, bz, bA, aA, d2, d3, d4, i, aB, d5, d6, bB, Y, d7 int32
	var aC, bC, aD, bD, bE, aE, aF, d8, bF, Z, bG, d9, ea, eb, bH, bI int32
	var aa, ec, bJ, d, bK, ed, ee, bL, bM, ab, bN, ef, bO, aG, bP, bQ int32
	var I, ac, eg, eh, ei, ej, bR, bS, bT, ek, el, em, ad, bU, aH, bV int32
	var aI, bW, bX, J, K, bY, bZ, b0, n, b1, b2, en, aJ, r, L, b3 int32
	var b4, b5, b6, b7, b8, eo, b9, ca, ep, eq, er, cb, es, et, cc, cd int32
	var ce, cf, cg, N, O, ae, ch, ci, af, cj, ck, cl, eu, ev, cm, aK int32
	var aL, D, ew, ex, ey, o, cn, co, ez, eA, P, cp, ag, cq, eB, cr int32
	var eC, eD, eE, cs, ah, ct, cu, cv, cw, cx, aM, q, aN, cy, eF, ai int32
	var eG, cz, cA, aj, eH, ak, cB, cC, cD, aO, eI, eJ, aP, eK, aQ, aR int32
	var cE, eL, al, Q, aS, cF, eM, cG, eN, am, cH, cI, cJ, cK, cL, cM int32
	var cN, R, S, T, cO, cP, cQ, cR, cS, cT, cU, cV, cW, k, U, eO int32
	var eP, cX, an, eQ, aT, cY, aU, cZ, aV, c0, aW, eR, c1, c2, eS, eT int32
	var eU, c3, c4, c5, c6, c7, c8, c9, ao, da, db, dc, eV, eW, dd, u int32
	var de, eX, eY, eZ, aX, aY, df, dg, dh, V, aZ, di, e0, dj, e1, ap int32
	var dk, dl, e, f, g, h, v, w, x, y, dm, dn, z, A, B, do int32
	var dp, j, l, aq, dq, dr, ar, ds, dt, du, dv, e2, dw, dx, E, as int32
	_, _, _, _ = ej, em, er, ey
	at = 0
	dy = m.G0
	b = dy - 64
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = at
	dz = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch dz {
	case 0:
		goto ac
	case 1:
		goto ad
	case 2:
		goto ae
	default:
		as = at
	}
l:
	m.G0 = b + 64
	return as
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4618(m, l0)
	a = m.M
	as = E
	goto l
b:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aq == 0 {
		goto m
	}
	dq = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dq {
		goto m
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dr
	if dr != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
m:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ar == 0 {
		goto n
	}
	ds = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ds {
		goto n
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dt
	if dt != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
n:
	if j == 0 {
		goto o
	}
	du = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < du {
		goto o
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dv
	if dv != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	e2 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if e2 != 0 {
		goto af
	}
	E = 0
	goto c
x:
	j = 0
	l = 983
	goto b
y:
	j = 0
	l = 986
	goto b
g:
	if B == 0 {
		j = z
		l = A
		goto b
	}
	do = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < do {
		j = z
		l = A
		goto b
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dp
	if dp != 0 {
		j = z
		l = A
		goto b
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	j = z
	l = A
	goto b
e:
	dm = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dm {
		z = v
		A = w
		B = y
		goto g
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dn
	if dn != 0 {
		z = v
		A = w
		B = y
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	z = v
	A = w
	B = y
	goto g
a:
	if g == 0 {
		z = e
		A = f
		B = h
		goto g
	}
	v = e
	w = f
	x = g
	y = h
	goto e
h:
	if U != 0 {
		goto ag
	}
	eO = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eP = m.G22
	cX = *(*int32)(unsafe.Add(a, uint32(k)+8))
	an = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if eO != eP {
		goto ah
	}
	if cX <= an {
		goto i
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(eQ+an<<2)))
	cY = *(*int32)(unsafe.Add(a, uint32(aT)))
	if cY < 1073741824 {
		aV = aT
		c0 = cY
		goto z
	}
	aW = aT
A:
	eR = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eR + 1
	c9 = aW
ai:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c9
	if ao == 0 {
		goto p
	}
	da = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < da {
		goto p
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = db
	if db != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
p:
	dc = 0
	eV = *(*int32)(unsafe.Add(a, uint32(c)+20))
	eW = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dd = m.Env.PySequence_Contains(m, eV, eW)
	a = m.M
	if dc <= dd {
		goto aj
	}
	e = dc
	f = 991
	g = k
	h = 0
	goto a
B:
	cW = 0
	v = cW
	w = cU
	x = cV
	y = cW
	goto e
C:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cP
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cQ
	e = cR
	f = cS
	g = i
	h = cT
	goto a
f:
	cO = 0
	cP = R
	cQ = S
	cR = cO
	cS = T
	cT = cO
	goto C
D:
	cy = 0
	eF = Fn4904(m, q, aM, b+52, b+44, b+48, aN)
	a = m.M
	switch eF + 1 {
	case 0:
		e = cy
		f = 1000
		g = q
		h = cy
		goto a
	case 1:
		goto ak
	default:
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eG = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = eG
	if ai == 0 {
		goto q
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cz {
		goto q
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cA
	if cA != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
q:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+32))
	eH = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = eH
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ak
	if aj == ak {
		goto r
	}
	cB = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cB {
		goto r
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cC
	if cC != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
r:
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cD
	aO = 1001
	eI = *(*int32)(unsafe.Add(a, uint32(c)+32))
	eJ = m.Env.PyObject_Size(m, eI)
	a = m.M
	switch eJ + 1 {
	case 0:
		e = ak
		f = aO
		g = q
		h = cD
		goto a
	default:
	case 2:
		goto al
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cE = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < cE {
		al = aR
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = cE + 1
	eL = *(*int32)(unsafe.Add(a, uint32(c)+32))
	al = eL
E:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = al
	Q = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q
	if Q != 0 {
		goto am
	}
	e = ak
	f = aO
	g = q
	h = 0
	goto a
d:
	if aB != 0 {
		goto an
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d6 = m.G22
	bB = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if d5 != d6 {
		goto ao
	}
	if bB <= Y {
		goto F
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(d7+Y<<2)))
	bC = *(*int32)(unsafe.Add(a, uint32(aC)))
	if bC < 1073741824 {
		bE = bC
		aE = aC
		goto G
	}
	aF = aC
H:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d8 + 1
	d = aF
ap:
	bK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ed = m.G16
	if bK == ed {
		goto aq
	}
	ee = m.G22
	if bK != ee {
		goto ar
	}
	bL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bL != 2 {
		I = bL
		goto I
	}
	bM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bN {
		bO = bM
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bN + 1
	ef = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bO = ef
as:
	aG = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(aG)))
	if bP <= 1073741823 {
		aI = aG
		bW = bP
		bX = ab
		goto J
	}
	J = aG
	K = ab
K:
	bY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bY {
		N = J
		O = K
		goto j
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bZ
	if bZ == 0 {
		ce = J
		cf = d
		cg = K
		goto L
	}
	N = J
	O = K
j:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = O
	if ae == 0 {
		goto s
	}
	ch = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ch {
		goto s
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ci
	if ci != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
s:
	af = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = N
	if af == 0 {
		goto t
	}
	cj = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cj {
		goto t
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ck
	if ck != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
t:
	cl = 0
	eu = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ev = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cm = m.Env.PySequence_Contains(m, eu, ev)
	a = m.M
	if cl <= cm {
		goto at
	}
	R = cl
	S = 0
	T = 998
	goto f
ae:
	bA = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aA
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d2
	if l2 == aA {
		goto au
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aM = d4
	q = bA
	aN = d3
	goto D
M:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bt
	bu = 0
	bv = m.Env.PyDict_New(m)
	a = m.M
	if bv != 0 {
		goto av
	}
	j = bu
	l = 996
	goto b
ad:
	bs = *(*int32)(unsafe.Add(a, uint32(c)+36))
	az = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = az
	dX = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dX
	if l2 == az {
		goto aw
	}
	dY = *(*int32)(unsafe.Add(a, uint32(c)+44))
	k = bs
	U = dY
	goto h
ac:
	dA = m.G5
	if l2 == dA {
		goto ax
	}
	au = 0
	a0 = 980
	if l2 == au {
		j = au
		l = a0
		goto b
	}
	dB = m.G1
	dC = m.G26
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	m.Env.PyErr_SetString(m, dD, dB+35711)
	a = m.M
	j = au
	l = a0
	goto b
ax:
	a1 = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[41])))
	av = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[55])))
	dF = *(*int32)(unsafe.Add(a, uint32(av)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, dE, av, dF)
	a = m.M
	if F == 0 {
		goto ay
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a2 {
		s = F
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = a2 + 1
	s = F
N:
	a5 = 0
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a6 = m.Env.PyObject_IsInstance(m, dJ, s)
	a = m.M
	if a6 != -1 {
		goto az
	}
	v = 0
	w = 983
	x = s
	y = a5
	goto e
ay:
	a3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a3 == 0 {
		goto aA
	}
	dG = m.G8
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = m.Env.PyErr_GivenExceptionMatches(m, a3, dH)
	a = m.M
	if dI == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aA:
	a4 = Fn4614(m, av)
	a = m.M
	if a4 == 0 {
		goto x
	}
	s = a4
	goto N
az:
	a7 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a7 {
		goto O
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a8
	if a8 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
O:
	if a6 == 0 {
		goto aB
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a9 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a9 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = a9 + 1
aC:
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aw
	dK = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
	ba = m.Env.PyObject_VectorcallMethod(m, dL, b+56, int32(-2147483647), aw)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bb {
		goto P
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bc
	if bc != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
P:
	if ba != 0 {
		bt = ba
		goto M
	}
	j = aw
	l = 985
	goto b
aB:
	bd = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[41])))
	ax = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[57])))
	dN = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, dM, ax, dN)
	a = m.M
	if G == 0 {
		goto aD
	}
	be = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < be {
		t = G
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = be + 1
	t = G
Q:
	dR = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bh = m.Env.PyObject_IsInstance(m, dR, t)
	a = m.M
	if bh != -1 {
		goto aE
	}
	v = 0
	w = 986
	x = t
	y = a5
	goto e
aD:
	bf = m.Env.PyErr_Occurred(m)
	a = m.M
	if bf == 0 {
		goto aF
	}
	dO = m.G8
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = m.Env.PyErr_GivenExceptionMatches(m, bf, dP)
	a = m.M
	if dQ == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aF:
	bg = Fn4614(m, ax)
	a = m.M
	if bg == 0 {
		goto y
	}
	t = bg
	goto Q
aE:
	bi = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bi {
		goto R
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bj
	if bj != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
R:
	p = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if bh == 0 {
		goto aG
	}
	bk = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bk {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bk + 1
aH:
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ay
	dS = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	bl = m.Env.PyObject_VectorcallMethod(m, dT, b+56, int32(-2147483647), ay)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bm {
		goto S
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bn
	if bn != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
S:
	if bl != 0 {
		bt = bl
		goto M
	}
	j = ay
	l = 988
	goto b
aG:
	bo = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dU = m.G22
	if bo == dU {
		goto aI
	}
	dV = m.G16
	if bo != dV {
		goto aJ
	}
aI:
	bp = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bp {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bp + 1
aK:
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bq
	k = p
	U = bq
	goto h
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = -1
	W = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if W == 0 {
		j = 0
		l = 990
		goto b
	}
	dW = *(*int32)(unsafe.Add(a, uint32(W)+4))
	br = *(*int32)(unsafe.Add(a, uint32(dW)+112))
	if br != 0 {
		k = W
		U = br
		goto h
	}
	cU = 990
	cV = W
	goto B
aw:
	e = az
	f = 992
	g = bs
	h = 0
	goto a
av:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bv
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(H)+4))
	dZ = m.G22
	if bw == dZ {
		goto aL
	}
	d0 = m.G16
	if bw != d0 {
		goto aM
	}
aL:
	bx = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bx {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bx + 1
aN:
	by = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = by
	i = H
	aB = by
	goto d
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = -1
	X = m.Env.PyObject_GetIter(m, H)
	a = m.M
	if X == 0 {
		j = bu
		l = 997
		goto b
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(d1)+112))
	if bz != 0 {
		i = X
		aB = bz
		goto d
	}
	cU = 997
	cV = X
	goto B
au:
	e = aA
	f = 1001
	g = bA
	h = 0
	goto a
u:
	bH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bH {
		goto T
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bI
	if bI != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ec = m.Env.PyDict_Size(m, aa)
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bJ {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bJ + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	aM = ec
	q = aa
	aN = 1
	goto D
F:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	goto u
an:
	bF = m.T0[aB].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if bF != 0 {
		d = bF
		goto ap
	}
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Z
	bG = m.Env.PyErr_Occurred(m)
	a = m.M
	if bG == Z {
		goto u
	}
	d9 = m.G37
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = Fn4642(m, bG, ea)
	a = m.M
	if eb != 0 {
		goto aP
	}
	v = 0
	w = 997
	x = i
	y = Z
	goto e
G:
	*(*int32)(unsafe.Add(a, uint32(aE))) = bE + 1
	aF = aE
	goto H
ao:
	if bB <= Y {
		goto F
	}
	aD = *(*int32)(unsafe.Add(a, uint32(i+16+Y<<2)))
	bD = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bD {
		aF = aD
		goto H
	}
	bE = bD
	aE = aD
	goto G
aP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
L:
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
	N = ce
	O = cg
	goto j
ar:
	b0 = 997
	n = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if n != 0 {
		goto aQ
	}
	R = 0
	S = d
	T = b0
	goto f
J:
	*(*int32)(unsafe.Add(a, uint32(aI))) = bW + 1
	J = aI
	K = bX
	goto K
aR:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bU {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bU + 1
aS:
	aH = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bV = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741824 <= bV {
		J = aH
		K = ad
		goto K
	}
	aI = aH
	bW = bV
	bX = ad
	goto J
I:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
	if I < 3 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	eg = m.G1
	eh = m.G39
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = m.Env.PyErr_Format(m, ei, eg+98481, b)
	a = m.M
	e = ac
	f = 997
	g = i
	h = 0
	goto a
aq:
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bQ == 2 {
		goto aR
	}
	I = bQ
	goto I
aT:
	bR = 997
	if !(0 <= I) {
		e = ac
		f = bR
		g = i
		h = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = I
	bS = m.G1
	if I == 1 {
		goto aU
	}
	bT = 26280
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bS + bT
	ek = m.G39
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = m.Env.PyErr_Format(m, el, bS+49410, b+16)
	a = m.M
	e = ac
	f = bR
	g = i
	h = 0
	goto a
aU:
	bT = 99017
	goto aV
aQ:
	b1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b1 {
		goto U
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b2
	if b2 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
U:
	en = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(en)+112))
	r = m.T0[aJ].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if r != 0 {
		goto aW
	}
	b3 = 0
aX:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b5 {
		goto V
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b6
	if b6 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
V:
	b7 = 0
	b8 = 997
	eo = Fn4878(m)
	a = m.M
	if eo != 0 {
		e = b7
		f = b8
		g = i
		h = r
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b3
	b9 = m.G1
	if r != 0 {
		goto aY
	}
	ca = 26280
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b9 + ca
	ep = m.G39
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = m.Env.PyErr_Format(m, eq, b9+49410, b+32)
	a = m.M
	e = b7
	f = b8
	g = i
	h = r
	goto a
a0:
	cb = 0
	es = m.T0[aJ].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	et = Fn4881(m, es, 2)
	a = m.M
	if et < cb {
		cP = L
		cQ = cb
		cR = n
		cS = b0
		cT = r
		goto C
	}
	cc = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cc {
		N = L
		O = r
		goto j
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cd
	if cd != 0 {
		N = L
		O = r
		goto j
	}
	ce = L
	cf = n
	cg = r
	goto L
aW:
	L = m.T0[aJ].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if L != 0 {
		goto a0
	}
	b3 = 1
	goto aX
aY:
	ca = 99017
	goto aZ
at:
	if cm != 0 {
		goto d
	}
	aK = 999
	aL = 0
	D = m.Env.PyList_New(m, aL)
	a = m.M
	if D == 0 {
		R = aL
		S = 0
		T = aK
		goto f
	}
	ew = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ex = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ey = m.Env.PyDict_SetDefaultRef(m, ew, ex, D, b+56)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if o == 0 {
		R = aL
		S = D
		T = aK
		goto f
	}
	cn = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cn {
		goto W
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = co
	if co != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
W:
	ez = *(*int32)(unsafe.Add(a, uint32(o)+4))
	eA = m.G22
	P = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if ez != eA {
		goto a1
	}
	cp = *(*int32)(unsafe.Add(a, uint32(o)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if cp <= ag {
		goto X
	}
	if ag <= cp>>1 {
		goto X
	}
	cq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cq {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = cq + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ag + 1
	eB = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(eB+ag<<2))) = P
k:
	cw = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cw {
		goto d
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cx
	if cx != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto d
a3:
	cu = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cu {
		goto k
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cv
	if cv != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	goto k
Y:
	R = o
	S = ct
	T = aK
	goto f
a1:
	eD = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	cs = 0
	ah = m.Env.PyObject_VectorcallMethod(m, eE, b+56, int32(-2147483646), cs)
	a = m.M
	if ah != 0 {
		goto a3
	}
	ct = cs
	goto Y
X:
	cr = 0
	eC = m.Env.PyList_Append(m, o, P)
	a = m.M
	if eC < cr {
		ct = cr
		goto Y
	}
	goto k
ak:
	cJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cJ {
		goto Z
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cK
	if cK != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Z:
	cL = m.G5
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < cM {
		E = cL
		goto c
	}
	cN = m.G5
	*(*int32)(unsafe.Add(a, uint32(cN))) = cM + 1
	E = cN
	goto c
al:
	aP = 0
	eK = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aQ = Fn4912(m, eK, aP, aP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aQ
	if aQ != 0 {
		al = aQ
		goto E
	}
	e = 0
	f = aO
	g = q
	h = aP
	goto a
am:
	aS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cF = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < cF {
		cG = aS
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = cF + 1
	eM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cG = eM
a4:
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = al
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = cG
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aN
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aM
	eN = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = eN
	am = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if am == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cH = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cH {
		goto v
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cI
	if cI != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	as = Q
	goto l
a5:
	u = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u
	de = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < de {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = de + 1
a6:
	eX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eX
	eY = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	aX = 0
	aY = m.Env.PyObject_VectorcallMethod(m, eZ, b+56, int32(-2147483646), aX)
	a = m.M
	df = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < df {
		goto aa
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dg
	if dg != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	dh = 992
	if aY != 0 {
		goto a7
	}
	e = aX
	f = dh
	g = k
	h = 0
	goto a
i:
	c4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c4 {
		goto ab
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c5
	if c5 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ab:
	c6 = m.G5
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < c7 {
		E = c6
		goto c
	}
	c8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c8))) = c7 + 1
	E = c8
	goto c
ag:
	c1 = m.T0[U].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if c1 != 0 {
		c9 = c1
		goto ai
	}
	c2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c2 == 0 {
		goto i
	}
	eS = m.G37
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	eU = Fn4642(m, c2, eT)
	a = m.M
	if eU != 0 {
		goto a8
	}
	c3 = 0
	e = c3
	f = 990
	g = k
	h = c3
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(aV))) = c0 + 1
	aW = aV
	goto A
ah:
	if cX <= an {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(k+16+an<<2)))
	cZ = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < cZ {
		aW = aU
		goto A
	}
	aV = aU
	c0 = cZ
	goto z
a8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
aj:
	if dd != 0 {
		goto h
	}
	goto a5
a7:
	V = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = V
	if V == 0 {
		e = aX
		f = dh
		g = k
		h = aY
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	di = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < di {
		dj = aZ
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = di + 1
	e0 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dj = e0
a9:
	*(*int32)(unsafe.Add(a, uint32(V)+20)) = aY
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = dj
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = U
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = e1
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ap == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	dk = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dk {
		goto w
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dl
	if dl != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	as = V
	goto l
af:
	dw = 0
	Fn4896(m, dw)
	a = m.M
	dx = m.G1
	Fn4607(m, dx+25660, l, dx+1913)
	a = m.M
	E = dw
	goto c
}
func Fn6901(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aW, dq, b, dr, aq, ar, aX, ds, dt, x, af, du, dv, dw, ag, aY int32
	var d, aZ, dx, as, dy, W, a0, ah, dz, dA, dB, a1, a2, a3, dC, dD int32
	var dE, a4, j, dF, dG, at, au, a5, a6, a7, a8, X, a9, O, ba, av int32
	var c, bb, bc, bd, be, P, dH, bf, bg, aw, bh, dI, bi, dJ, bj, dK int32
	var dL, Q, bk, bl, dM, bm, dN, ax, dO, Y, bn, bo, dP, dQ, dR, bp int32
	var y, bq, br, bs, dS, bt, dT, bu, dU, dV, k, dW, bv, dX, bw, dY int32
	var dZ, l, bx, by, bz, bA, d0, bB, d1, bC, d2, d3, bD, bE, bF, bG int32
	var bH, bI, bJ, bK, d4, d5, r, bL, bM, d6, bN, d7, bO, d8, d9, n int32
	var ay, ea, bP, eb, bQ, ec, ed, bR, bS, bT, bU, bV, bW, ee, bX, ef int32
	var bY, eg, eh, R, bZ, b0, ei, e, b1, ai, ej, ek, S, b2, b3, az int32
	var b4, b5, b6, T, b7, el, em, en, b8, b9, eo, ca, ep, cb, eq, er int32
	var U, cc, cd, es, et, ce, eu, cf, ev, ew, z, cg, ex, ey, ez, ch int32
	var ci, eA, cj, eB, ck, eC, eD, i, cl, cm, cn, eE, aA, eF, Z, co int32
	var cp, eG, eH, eI, cq, o, eJ, eK, aB, aC, cr, cs, ct, cu, aa, cv int32
	var V, cw, aD, s, cx, cy, cz, cA, aE, cB, cC, eL, aF, eM, ab, cD int32
	var cE, eN, eO, eP, cF, p, eQ, cG, eR, cH, eS, eT, A, cI, cJ, aj int32
	var eU, eV, eW, B, cK, eX, eY, ak, cL, cM, cN, cO, cP, cQ, cR, cS int32
	var cT, cU, cV, cW, ac, cX, cY, cZ, aG, C, D, E, F, c0, aH, q int32
	var t, u, v, c1, c2, c3, c4, c5, c6, c7, c8, aI, aJ, aK, aL, aM int32
	var aN, c9, aO, aP, aQ, aR, aS, da, aT, db, G, H, I, J, K, dc int32
	var dd, de, df, dg, dh, di, f, g, h, dj, al, am, ad, eZ, an, ao int32
	var aU, aV, dk, L, N, dl, dm, w, ap, dn, do, dp, ae int32
	var e0 int64
	_, _ = dw, dB
	aW = 0
	dq = m.G0
	b = dq - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aW
	dr = m.G1
	e0 = *(*int64)(unsafe.Add(a, uint32(dr)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e0
	if l3 == aW {
		goto t
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aq < 0 {
		goto b
	}
	if aq == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto ad
	default:
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ah + 68993
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ah + 99017
	dz = m.G26
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = m.Env.PyErr_Format(m, dA, ah+98397, b)
	a = m.M
b:
	dp = m.G1
	Fn6819(m, dp+68970, 158, dp+2739)
	a = m.M
	ae = 0
f:
	m.G0 = b + 96
	return ae
d:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ap == 0 {
		ae = w
		goto f
	}
	dn = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dn {
		ae = w
		goto f
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = do
	if do != 0 {
		ae = w
		goto f
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	ae = w
	goto f
g:
	if N == 0 {
		w = L
		goto d
	}
	dl = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dl {
		w = L
		goto d
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dm
	if dm != 0 {
		w = L
		goto d
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	w = L
	goto d
v:
	if 1073741823 < aV {
		L = an
		N = ao
		goto g
	}
	dk = aV + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = dk
	if dk != 0 {
		L = an
		N = ao
		goto g
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	L = an
	N = ao
	goto g
l:
	if ad == 0 {
		L = al
		N = am
		goto g
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(ad)))
	an = al
	ao = am
	aU = ad
	aV = eZ
	goto v
a:
	dj = m.G1
	Fn6819(m, dj+68970, h, dj+2739)
	a = m.M
	al = 0
	am = f
	ad = g
	goto l
w:
	f = di
	g = 0
	h = 161
	goto a
x:
	di = 0
	goto w
m:
	dF = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dG = m.G32
	if dF == dG {
		goto af
	}
	X = j
	a9 = b + 68
	O = 0
	ba = -2147483648
ag:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = O
	c = Fn6813(m, X, a9, ba, av)
	a = m.M
	if O == av {
		goto n
	}
	bb = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bb {
		goto n
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bc
	if bc != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
n:
	bd = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bd {
		goto y
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = be
	if be != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
y:
	P = 0
	if c == P {
		di = P
		goto w
	}
	dH = m.G5
	if c != dH {
		goto ah
	}
	bf = m.G5
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < bg {
		w = bf
		goto d
	}
	aw = m.G5
	bh = bg + 1
	*(*int32)(unsafe.Add(a, uint32(aw))) = bh
	an = aw
	ao = 0
	aU = aw
	aV = bh
	goto v
ai:
	a3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a3 == 0 {
		goto aj
	}
	dC = m.G8
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = m.Env.PyErr_GivenExceptionMatches(m, a3, dD)
	a = m.M
	if dE == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aj:
	a4 = Fn6821(m, as)
	a = m.M
	if a4 == 0 {
		goto x
	}
	j = a4
	goto m
ak:
	if x == 0 {
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a1 {
		goto b
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a2
	if a2 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto b
o:
	aZ = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[62])))
	as = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[63])))
	dy = *(*int32)(unsafe.Add(a, uint32(as)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, dx, as, dy)
	a = m.M
	if W == 0 {
		goto ai
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < a0 {
		j = W
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = a0 + 1
	j = W
	goto m
t:
	if l2 != 1 {
		goto ae
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	aY = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aY {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aY + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ag
	d = ag
	goto o
u:
	ds = m.G1
	dt = Fn6895(m, l3, l1+l2<<2, b+64, b+60, l2, aq, ds+68993)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if dt < 0 {
		goto ak
	}
	if l2 != 0 {
		d = x
		goto o
	}
	if x != 0 {
		d = x
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = af + 68993
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = af + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = af + 99017
	du = m.G26
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = m.Env.PyErr_Format(m, dv, af+98397, b+32)
	a = m.M
	goto b
ad:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	aX = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aX {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aX + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ar
	goto u
af:
	at = *(*int32)(unsafe.Add(a, uint32(j)+8))
	au = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < a5 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = a5 + 1
an:
	a6 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < a6 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = a6 + 1
ao:
	a7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a7 {
		goto z
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a8
	if a8 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	X = at
	a9 = b + 64
	O = au
	ba = 1
	goto ag
ah:
	dI = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[64])))
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(dJ)+72))
	if bj == 0 {
		goto ap
	}
	dK = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, c, bi)
	a = m.M
	Q = dK
aq:
	if Q != 0 {
		goto ar
	}
	f = P
	g = c
	h = 164
	goto a
ap:
	dL = m.Env.PyObject_GetAttr(m, c, bi)
	a = m.M
	Q = dL
	goto aq
ar:
	bk = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bk {
		goto A
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bl
	if bl != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
A:
	dM = m.G5
	if Q == dM {
		goto h
	}
	bm = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[62])))
	ax = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[65])))
	dO = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, dN, ax, dO)
	a = m.M
	if Y == 0 {
		goto as
	}
	bn = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bn {
		y = Y
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bn + 1
	y = Y
B:
	bq = m.Env.PyObject_IsInstance(m, d, y)
	a = m.M
	if bq != -1 {
		goto at
	}
	by = y
	bz = 165
au:
	bA = 0
	q = by
	t = bA
	u = bz
	v = bA
c:
	c1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c1 {
		goto C
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c2
	if c2 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
C:
	if t != 0 {
		goto av
	}
	f = v
	g = c
	h = u
	goto a
i:
	if I == 0 {
		goto p
	}
	dc = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dc {
		goto p
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dd
	if dd != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
p:
	if K == 0 {
		goto q
	}
	de = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < de {
		goto q
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = df
	if df != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
q:
	if G == 0 {
		f = H
		g = c
		h = J
		goto a
	}
	dg = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dg {
		f = H
		g = c
		h = J
		goto a
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dh
	if dh != 0 {
		f = H
		g = c
		h = J
		goto a
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	f = H
	g = c
	h = J
	goto a
D:
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = db
	if db != 0 {
		G = aO
		H = aP
		I = aQ
		J = aS
		K = aT
		goto i
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	G = aO
	H = aP
	I = aQ
	J = aS
	K = aT
	goto i
E:
	c9 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < c9 {
		G = aI
		H = aJ
		I = aK
		J = aM
		K = aN
		goto i
	}
	aO = aI
	aP = aJ
	aQ = aK
	aR = aL
	aS = aM
	da = c9
	aT = aN
	goto D
F:
	aI = c4
	aJ = c5
	aK = 0
	aL = c6
	aM = c7
	aN = c8
	goto E
h:
	ee = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[66])))
	ef = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(ef)+72))
	if bY == 0 {
		goto aw
	}
	eg = m.T0[bY].(func(*base.Module, int32, int32) int32)(m, c, bX)
	a = m.M
	R = eg
ax:
	if R != 0 {
		goto ay
	}
	f = P
	g = c
	h = 168
	goto a
as:
	bo = m.Env.PyErr_Occurred(m)
	a = m.M
	if bo == 0 {
		goto G
	}
	dP = m.G8
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = m.Env.PyErr_GivenExceptionMatches(m, bo, dQ)
	a = m.M
	if dR != 0 {
		goto az
	}
	f = P
	g = c
	h = 165
	goto a
G:
	bp = Fn6821(m, ax)
	a = m.M
	if bp != 0 {
		y = bp
		goto B
	}
	f = P
	g = c
	h = 165
	goto a
az:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto G
j:
	bJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bJ {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bJ + 1
aA:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bK
	d4 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	r = m.Env.PyObject_VectorcallMethod(m, d5, b+64, int32(-2147483647), bK)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bL {
		goto H
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bM
	if bM != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
H:
	if r != 0 {
		goto aB
	}
	f = 0
	g = c
	h = 167
	goto a
aC:
	d0 = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[68])))
	d1 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(d1)+76))
	if bC == 0 {
		goto aD
	}
	d2 = m.T0[bC].(func(*base.Module, int32, int32, int32) int32)(m, l, bB, k)
	a = m.M
	bD = d2
aE:
	bE = 0
	if bD < bE {
		q = k
		t = l
		u = bx
		v = bE
		goto c
	}
	bF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bF {
		goto I
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bG
	if bG != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
I:
	bH = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bH {
		goto j
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bI
	if bI != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto j
at:
	br = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < br {
		goto J
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bs
	if bs != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
J:
	if bq == 0 {
		goto j
	}
	dS = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[68])))
	dT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(dT)+72))
	if bu == 0 {
		goto aF
	}
	dU = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, d, bt)
	a = m.M
	k = dU
aG:
	if k != 0 {
		goto aH
	}
	f = 0
	g = c
	h = 166
	goto a
aF:
	dV = m.Env.PyObject_GetAttr(m, d, bt)
	a = m.M
	k = dV
	goto aG
aH:
	dW = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[64])))
	dX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(dX)+72))
	if bw == 0 {
		goto aI
	}
	dY = m.T0[bw].(func(*base.Module, int32, int32) int32)(m, c, bv)
	a = m.M
	l = dY
aJ:
	bx = 166
	if l != 0 {
		goto aC
	}
	by = k
	bz = bx
	goto au
aI:
	dZ = m.Env.PyObject_GetAttr(m, c, bv)
	a = m.M
	l = dZ
	goto aJ
aD:
	d3 = m.Env.PyObject_SetAttr(m, l, bB, k)
	a = m.M
	bD = d3
	goto aE
aB:
	d6 = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[64])))
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(d7)+72))
	if bO == 0 {
		goto aK
	}
	d8 = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, c, bN)
	a = m.M
	n = d8
aL:
	if n != 0 {
		goto aM
	}
	ay = 0
	c4 = ay
	c5 = ay
	c6 = r
	c7 = 167
	c8 = ay
	goto F
aK:
	d9 = m.Env.PyObject_GetAttr(m, c, bN)
	a = m.M
	n = d9
	goto aL
aM:
	ea = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[67])))
	eb = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(eb)+76))
	if bQ == 0 {
		goto aN
	}
	ec = m.T0[bQ].(func(*base.Module, int32, int32, int32) int32)(m, n, bP, r)
	a = m.M
	bR = ec
aO:
	bS = 0
	if bS <= bR {
		goto aP
	}
	q = n
	t = r
	u = 167
	v = bS
	goto c
aN:
	ed = m.Env.PyObject_SetAttr(m, n, bP, r)
	a = m.M
	bR = ed
	goto aO
aP:
	bT = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bT {
		goto K
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bU
	if bU != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
K:
	bV = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bV {
		goto h
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bW
	if bW != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto h
aw:
	eh = m.Env.PyObject_GetAttr(m, c, bX)
	a = m.M
	R = eh
	goto ax
ay:
	bZ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bZ {
		goto L
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = b0
	if b0 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
L:
	ei = m.G5
	if R != ei {
		goto aQ
	}
	ac = 0
r:
	cX = m.G5
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < cY {
		al = cX
		am = ac
		ad = c
		goto l
	}
	cZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cZ))) = cY + 1
	al = cZ
	am = ac
	ad = c
	goto l
M:
	q = e
	t = 0
	u = az
	v = ai
	goto c
e:
	c0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c0 {
		G = C
		H = e
		I = D
		J = E
		K = F
		goto i
	}
	aH = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aH
	if aH != 0 {
		aO = C
		aP = e
		aQ = D
		aR = i
		aS = E
		da = aH
		aT = F
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	aI = C
	aJ = e
	aK = D
	aL = i
	aM = E
	aN = F
	goto E
N:
	aG = 0
	C = aG
	D = aG
	E = 176
	F = aG
	goto e
O:
	C = 0
	D = s
	E = 177
	F = aE
	goto e
aR:
	C = 0
	D = s
	E = 174
	F = A
	goto e
aQ:
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == 0 {
		f = 0
		g = c
		h = 170
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b1 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b1 + 1
aS:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ai
	ej = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	S = m.Env.PyObject_VectorcallMethod(m, ek, b+64, int32(-2147483647), ai)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b2 {
		goto P
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b3
	if b3 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
P:
	az = 170
	if S == 0 {
		goto M
	}
	b4 = m.Env.PyObject_Size(m, S)
	a = m.M
	if b4 == -1 {
		q = e
		t = S
		u = az
		v = ai
		goto c
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b5 {
		goto Q
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b6
	if b6 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
Q:
	T = m.Env.PyLong_FromSsize_t(m, b4)
	a = m.M
	if T == 0 {
		goto M
	}
	b7 = 0
	el = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[69])))
	en = m.Env.PyDict_SetItem(m, e, em, T)
	a = m.M
	if !(b7 <= en) {
		q = e
		t = T
		u = az
		v = b7
		goto c
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b8 {
		goto R
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b9
	if b9 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
R:
	eo = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[70])))
	ep = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(ep)+72))
	if cb == 0 {
		goto aT
	}
	eq = m.T0[cb].(func(*base.Module, int32, int32) int32)(m, c, ca)
	a = m.M
	U = eq
aU:
	if U != 0 {
		goto aV
	}
	f = e
	g = c
	h = 172
	goto a
aT:
	er = m.Env.PyObject_GetAttr(m, c, ca)
	a = m.M
	U = er
	goto aU
aV:
	cc = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cc {
		goto S
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cd
	if cd != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
S:
	es = m.G5
	if U == es {
		goto k
	}
	et = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[70])))
	eu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(eu)+72))
	if cf == 0 {
		goto aW
	}
	ev = m.T0[cf].(func(*base.Module, int32, int32) int32)(m, c, ce)
	a = m.M
	z = ev
aX:
	if z != 0 {
		goto aY
	}
	f = e
	g = c
	h = 173
	goto a
k:
	eA = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[66])))
	eB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(eB)+72))
	if ck == 0 {
		goto aZ
	}
	eC = m.T0[ck].(func(*base.Module, int32, int32) int32)(m, c, cj)
	a = m.M
	i = eC
a0:
	cl = 174
	if i == 0 {
		f = e
		g = c
		h = cl
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cm {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cm + 1
a1:
	cn = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[62])))
	aA = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[71])))
	eF = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, eE, aA, eF)
	a = m.M
	if Z == 0 {
		goto a2
	}
	co = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < co {
		o = Z
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = co + 1
	o = Z
T:
	eJ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	eK = m.G32
	if eJ == eK {
		goto a3
	}
	aa = o
	cv = b + 68
	V = 0
	cw = -2147483648
a4:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	s = Fn6813(m, aa, cv, cw, aD)
	a = m.M
	if V == aD {
		goto s
	}
	cx = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cx {
		goto s
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cy
	if cy != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
s:
	cz = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cz {
		goto U
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cA
	if cA != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
U:
	aE = 0
	if s != 0 {
		goto a5
	}
	cB = 0
	C = cB
	D = cB
	E = 176
	F = aE
	goto e
aW:
	ew = m.Env.PyObject_GetAttr(m, c, ce)
	a = m.M
	z = ew
	goto aX
aY:
	cg = 0
	ex = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[72])))
	ez = m.Env.PyDict_SetItem(m, e, ey, z)
	a = m.M
	if !(cg <= ez) {
		q = z
		t = cg
		u = 173
		v = e
		goto c
	}
	ch = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ch {
		goto k
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ci
	if ci != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto k
aZ:
	eD = m.Env.PyObject_GetAttr(m, c, cj)
	a = m.M
	i = eD
	goto a0
a2:
	cp = m.Env.PyErr_Occurred(m)
	a = m.M
	if cp == 0 {
		goto a6
	}
	eG = m.G8
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = m.Env.PyErr_GivenExceptionMatches(m, cp, eH)
	a = m.M
	if eI == 0 {
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a6:
	cq = Fn6821(m, aA)
	a = m.M
	if cq == 0 {
		goto N
	}
	o = cq
	goto T
a3:
	aB = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cr = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cr {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = cr + 1
a7:
	cs = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cs {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = cs + 1
a8:
	ct = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ct {
		goto V
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cu
	if cu != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
V:
	aa = aB
	cv = b + 64
	V = aC
	cw = 1
	goto a4
a5:
	cC = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[62])))
	aF = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[73])))
	eM = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, eL, aF, eM)
	a = m.M
	if ab == 0 {
		goto a9
	}
	cD = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cD {
		p = ab
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cD + 1
	p = ab
W:
	eQ = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[74])))
	eR = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(eR)+72))
	if cH == 0 {
		goto ba
	}
	eS = m.T0[cH].(func(*base.Module, int32, int32) int32)(m, p, cG)
	a = m.M
	A = eS
bb:
	if A != 0 {
		goto bc
	}
	C = p
	D = s
	E = 177
	F = aE
	goto e
a9:
	cE = m.Env.PyErr_Occurred(m)
	a = m.M
	if cE == 0 {
		goto bd
	}
	eN = m.G8
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	eP = m.Env.PyErr_GivenExceptionMatches(m, cE, eO)
	a = m.M
	if eP == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bd:
	cF = Fn6821(m, aF)
	a = m.M
	if cF == 0 {
		goto O
	}
	p = cF
	goto W
ba:
	eT = m.Env.PyObject_GetAttr(m, p, cG)
	a = m.M
	A = eT
	goto bb
bc:
	cI = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cI {
		goto X
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cJ
	if cJ != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	aj = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eW
	B = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[77])))
	if B == 0 {
		goto aR
	}
	cK = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cK {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = cK + 1
be:
	eX = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[78])))
	ak = m.Env.PyObject_VectorcallMethod(m, eY, b+64, int32(-2147483647), B)
	a = m.M
	cL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cL {
		goto Y
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cM
	if cM != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Y:
	cN = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cN {
		goto Z
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cO
	if cO != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Z:
	cP = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cP {
		goto aa
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cQ
	if cQ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aa:
	cR = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cR {
		goto ab
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cS
	if cS != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ab:
	cT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cT {
		goto ac
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cU
	if cU != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ac:
	if ak == 0 {
		f = e
		g = c
		h = cl
		goto a
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cV {
		ac = e
		goto r
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cW
	if cW != 0 {
		ac = e
		goto r
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	ac = e
	goto r
av:
	c3 = 0
	c4 = c3
	c5 = v
	c6 = t
	c7 = u
	c8 = c3
	goto F
}
func Fn8737(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dc, b, aS, dd, an, aT, aE, aU, aF, aV, de, df, aG, aW, aH, aX int32
	var ao, dg, dh, di, dj, dk, aY, aI, aJ, aZ, dl, a0, a1, aK, x, y int32
	var dm, dn, do, dp, a2, f, c, a3, ap, aq, a4, a5, a6, a7, a8, dq int32
	var dr, ds, dt, o, aL, a9, du, dv, ba, ar, bb, dw, dx, bc, bd, dy int32
	var dz, dA, dB, dC, dD, dE, dF, i, be, bf, dG, dH, bg, dI, as, z int32
	var k, bh, bi, bj, dJ, dK, dL, dM, dN, dO, dP, dQ, bk, bl, dR, A int32
	var B, aM, at, S, bm, bn, bo, C, e, h, l, bp, bq, br, bs, dS int32
	var dT, D, aN, bt, bu, bv, dU, dV, dW, dX, dY, dZ, d0, d1, d2, bw int32
	var d3, aO, d4, T, bx, by, d5, d6, d7, bz, p, d8, d9, aP, aQ, bA int32
	var bB, bC, bD, E, U, bE, bF, au, bG, bH, bI, bJ, bK, bL, bM, bN int32
	var bO, bP, bQ, ea, bR, F, g, bS, bT, G, bU, bV, bW, bX, bY, bZ int32
	var b0, eb, ec, ed, ee, q, b1, b2, b3, b4, ef, eg, eh, ei, v, b5 int32
	var b6, b7, b8, b9, ca, cb, cc, d, cd, ce, cf, cg, ej, ek, el, em int32
	var w, aR, en, ch, ci, cj, ck, cl, cm, eo, ep, cn, av, co, eq, er int32
	var cp, cq, es, et, eu, ev, ew, ex, ey, ez, j, cr, eA, eB, cs, eC int32
	var H, n, aw, ct, cu, cv, eD, eE, eF, eG, eH, eI, eJ, eK, cw, cx int32
	var eL, I, J, ax, V, cy, cz, cA, cB, cC, cD, cE, cF, W, X, K int32
	var Y, Z, aa, cG, cH, ab, ac, ad, ae, af, cI, cJ, r, s, t, u int32
	var L, N, O, P, Q, R, cK, ag, ah, ay, ai, aj, ak, cL, cM, cN int32
	var cO, cP, cQ, cR, cS, cT, cU, az, cV, cW, aA, cX, cY, al, aB, eM int32
	var eN, eO, aC, cZ, c0, aD, c1, c2, c3, am int32
	var eP, eQ, eR, c4, c5, eS, eT, c6, c7, eU, eV, c8, c9 int64
	var da, eW, eX, db, eY float64
	_, _ = di, eO
	dc = m.G0
	b = dc - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aS = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dd
	eP = *(*int64)(unsafe.Add(a, uint32(aS)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eP
	if l3 == 0 {
		goto y
	}
	an = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if an < 0 {
		goto g
	}
	if an == 0 {
		goto y
	}
	aT = l1 + l2<<2
	switch l2 {
	case 0:
		goto af
	case 1:
		goto z
	case 2:
		goto ag
	default:
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	ao = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ao + 40836
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ao + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ao + 26280
	dg = m.G26
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = m.Env.PyErr_Format(m, dh, ao+98397, b)
	a = m.M
h:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aD == 0 {
		goto o
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < c1 {
		goto o
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = c2
	if c2 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
o:
	c3 = m.G1
	Fn8617(m, c3+40830, 274, c3+2566)
	a = m.M
	am = 0
i:
	m.G0 = b + 80
	return am
g:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aC == 0 {
		goto h
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cZ {
		goto h
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = c0
	if c0 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	goto h
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aB + 40836
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aB + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aB + 26280
	eM = m.G26
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = m.Env.PyErr_Format(m, eN, aB+98397, b+32)
	a = m.M
	goto g
ai:
	al = x + 2
	goto b
aj:
	al = x + 3
	goto b
j:
	f = *(*int32)(unsafe.Add(a, uint32(b)+56))
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a3 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a3 + 1
ak:
	ap = m.Env.PyObject_Size(m, f)
	a = m.M
	if ap != -1 {
		goto al
	}
	aq = 0
	L = aq
	N = aq
	O = 275
	P = c
	Q = aq
	R = aq
c:
	cK = m.G1
	Fn8617(m, cK+40830, O, cK+2566)
	a = m.M
	ag = L
	ah = N
	ay = P
	ai = 0
	aj = Q
	ak = R
am:
	if ah == 0 {
		goto p
	}
	cL = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cL {
		goto p
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cM
	if cM != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
p:
	if ak == 0 {
		goto q
	}
	cN = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cN {
		goto q
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cO
	if cO != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
q:
	if ag == 0 {
		goto r
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cP {
		goto r
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cQ
	if cQ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
r:
	if aj == 0 {
		goto s
	}
	cR = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cR {
		goto s
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cS
	if cS != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
s:
	cT = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cT {
		goto A
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = cU
	if cU != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
A:
	az = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if az == 0 {
		goto t
	}
	cV = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cV {
		goto t
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = cW
	if cW != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
t:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aA == 0 {
		am = ai
		goto i
	}
	cX = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cX {
		am = ai
		goto i
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = cY
	if cY != 0 {
		am = ai
		goto i
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	am = ai
	goto i
B:
	aY = (2 - l2) & 3
	if aY == 0 {
		aK = l2
		goto an
	}
	aI = l2
	aJ = b + 56 + l2<<2
	aZ = aY
ao:
	dl = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if dl == 0 {
		al = aI
		goto b
	}
	a0 = aI + 1
	a1 = aZ + -1
	if a1 != 0 {
		aI = a0
		aJ = aJ + 4
		aZ = a1
		goto ao
	}
	aK = a0
an:
	if uint32(l2+1) < 3 {
		goto j
	}
	x = aK
	y = b + 56 + aK<<2
ap:
	dm = *(*int32)(unsafe.Add(a, uint32(y)))
	if dm == 0 {
		al = x
		goto b
	}
	dn = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if dn != 0 {
		goto aq
	}
	al = x + 1
	goto b
af:
	dj = m.G1
	dk = Fn8695(m, l3, aT, b+64, b+56, l2, an, dj+40836)
	a = m.M
	if dk < 0 {
		goto g
	}
	goto B
y:
	if l2 != 2 {
		goto ah
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	aW = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < aW {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = aW + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < aX {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = aX + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aH
	goto j
z:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	aV = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < aV {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = aV + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aF
	de = m.G1
	df = Fn8695(m, l3, aT, b+64, b+56, l2, an, de+40836)
	a = m.M
	if df < 0 {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto B
ag:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < aU {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = aU + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aE
	goto z
aq:
	do = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if do == 0 {
		goto ai
	}
	dp = *(*int32)(unsafe.Add(a, uint32(y+12)))
	if dp == 0 {
		goto aj
	}
	a2 = x + 4
	if a2 != 2 {
		x = a2
		y = y + 16
		goto ap
	}
	goto j
al:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a4 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a4 + 1
av:
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+52))
	a7 = *(*int32)(unsafe.Add(a, uint32(a5)+56))
	if a7 == 0 {
		goto C
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	if a8 == 0 {
		goto C
	}
	dq = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, f, c)
	a = m.M
	o = dq
D:
	if o != 0 {
		goto aw
	}
	aL = 0
	L = aL
	N = c
	O = 277
	P = c
	Q = aL
	R = aL
	goto c
C:
	if a6 == 0 {
		goto ax
	}
	dr = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	if dr != 0 {
		ds = Fn8729(m, f, c)
		a = m.M
		o = ds
		goto D
	}
ax:
	dt = Fn8730(m, f, c)
	a = m.M
	o = dt
	goto D
aw:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	du = m.G11
	dv = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[81])))
	if a9 != du {
		goto ay
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ar&1 == 0 {
		goto az
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bb {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bb + 1
aA:
	dw = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[82])))
	as = ar
	z = dx
	k = c
aB:
	if as&1 == 0 {
		goto aC
	}
	bh = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bh {
		at = z
		S = k
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bh + 1
	at = z
	S = k
E:
	bm = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bm {
		goto F
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bn
	if bn != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
F:
	bo = m.Env.PyLong_FromSsize_t(m, ap)
	a = m.M
	if bo != 0 {
		goto aD
	}
	L = at
	N = c
	O = 280
	P = c
	Q = 0
	R = o
	goto c
a:
	L = r
	N = c
	O = t
	P = s
	Q = u
	R = o
	goto c
u:
	cI = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cI {
		r = ac
		s = ad
		t = ae
		u = af
		goto a
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cJ
	if cJ != 0 {
		r = ac
		s = ad
		t = ae
		u = af
		goto a
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	r = ac
	s = ad
	t = ae
	u = af
	goto a
k:
	cG = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cG {
		goto G
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cH
	if cH != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
G:
	if W == 0 {
		r = X
		s = Y
		t = Z
		u = aa
		goto a
	}
	ab = W
	ac = X
	ad = Y
	ae = Z
	af = aa
	goto u
d:
	if A != 0 {
		at = A
		S = B
		goto E
	}
	aM = 0
	W = aM
	X = aM
	K = B
	Y = c
	Z = 279
	aa = aM
	goto k
aE:
	bk = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if bi != 0 {
		goto aF
	}
	bl = bk
aG:
	dR = m.Env.PyLong_FromLong(m, bl+1)
	a = m.M
	A = dR
	B = k
	goto d
aH:
	dO = m.G12
	if bf != dO {
		goto aI
	}
	eW = *(*float64)(unsafe.Add(a, uint32(i)+8))
	dP = m.Env.PyFloat_FromDouble(m, base.F64_add(eW, float64(1)))
	a = m.M
	A = dP
	B = i
	goto d
l:
	if i != 0 {
		goto aJ
	}
	be = 0
	L = be
	N = c
	O = 279
	P = c
	Q = be
	R = o
	goto c
ay:
	dD = m.G12
	if a9 != dD {
		goto aK
	}
	da = *(*float64)(unsafe.Add(a, uint32(c)+8))
	dE = m.Env.PyFloat_FromDouble(m, base.F64_add(da, da))
	a = m.M
	i = dE
	goto l
az:
	if ar&-8 != 8 {
		goto aL
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ar&2 != 0 {
		goto aM
	}
	bd = bc
aN:
	dy = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(bd)<<1)
	a = m.M
	i = dy
	goto l
aL:
	dz = m.G11
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+48))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+8))
	dC = m.T0[dB].(func(*base.Module, int32, int32) int32)(m, ba, c)
	a = m.M
	i = dC
	goto l
aM:
	bd = 0 - bc
	goto aN
aK:
	dF = m.Env.PyNumber_Multiply(m, ba, c)
	a = m.M
	i = dF
	goto l
aJ:
	bf = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dG = m.G11
	dH = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[82])))
	if bf != dG {
		goto aH
	}
	dI = *(*int32)(unsafe.Add(a, uint32(i)+8))
	as = dI
	z = bg
	k = i
	goto aB
aC:
	bi = as & 2
	bj = int32(uint32(as) >> 3)
	if bj == 1 {
		goto aE
	}
	if bj != 2 {
		goto aO
	}
	eQ = int64(*(*uint32)(unsafe.Add(a, uint32(k)+16)))
	eR = int64(*(*uint32)(unsafe.Add(a, uint32(k)+12)))
	c4 = eQ<<30 | eR
	if bi != 0 {
		goto aP
	}
	c5 = c4
aQ:
	dJ = m.Env.PyLong_FromLongLong(m, c5+1)
	a = m.M
	A = dJ
	B = k
	goto d
aO:
	dK = m.G11
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+48))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = m.T0[dM].(func(*base.Module, int32, int32) int32)(m, k, z)
	a = m.M
	A = dN
	B = k
	goto d
aP:
	c5 = 0 - c4
	goto aQ
aI:
	dQ = m.Env.PyNumber_Add(m, i, bg)
	a = m.M
	A = dQ
	B = i
	goto d
aF:
	bl = 0 - bk
	goto aG
aD:
	C = bo
	e = at
	h = c
	l = 0
aR:
	bp = Fn8738(m, e, C)
	a = m.M
	if 0 <= bp {
		goto aS
	}
	ab = C
	ac = e
	ad = h
	ae = 280
	af = l
	goto u
H:
	r = e
	s = h
	t = 283
	u = g
	goto a
I:
	ab = cF
	ac = e
	ad = h
	ae = 283
	af = g
	goto u
J:
	L = cD
	N = c
	O = cE
	P = d
	Q = g
	R = o
	goto c
aT:
	cD = ax
	cE = 280
	goto J
aS:
	bq = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bq {
		goto K
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = br
	if br != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
K:
	if bp == 0 {
		goto aU
	}
	bs = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dS = m.G11
	dT = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[82])))
	if bs != dS {
		goto aV
	}
	aN = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aN&1 == 0 {
		goto aW
	}
	bt = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bt {
		g = D
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bt + 1
	g = D
L:
	if l == 0 {
		goto v
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bS {
		goto v
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bT
	if bT != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	G = m.Env.PyLong_FromSsize_t(m, ap)
	a = m.M
	if G == 0 {
		goto H
	}
	bU = Fn8738(m, g, G)
	a = m.M
	if bU < 0 {
		cF = G
		goto I
	}
	bV = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bV {
		goto M
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bW
	if bW != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
M:
	if bU != 0 {
		goto aX
	}
	d = e
m:
	cd = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+52))
	cf = *(*int32)(unsafe.Add(a, uint32(cd)+56))
	if cf == 0 {
		goto N
	}
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	if cg == 0 {
		goto N
	}
	ej = m.T0[cg].(func(*base.Module, int32, int32) int32)(m, f, d)
	a = m.M
	w = ej
O:
	if w != 0 {
		goto aY
	}
	r = d
	s = h
	t = 286
	u = g
	goto a
e:
	if F != 0 {
		g = F
		goto L
	}
	r = e
	s = h
	t = 282
	u = l
	goto a
w:
	r = e
	s = h
	t = 292
	u = l
	goto a
P:
	ag = e
	ah = c
	ay = h
	ai = bR
	aj = l
	ak = o
	goto am
aZ:
	bP = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bu != 0 {
		goto a0
	}
	bQ = bP
a1:
	ea = m.Env.PyLong_FromLong(m, bQ+1)
	a = m.M
	F = ea
	goto e
aU:
	d2 = m.Env.PyObject_SetItem(m, f, h, o)
	a = m.M
	if 0 <= d2 {
		goto a2
	}
	r = e
	s = h
	t = 291
	u = l
	goto a
aV:
	dZ = m.G12
	if bs != dZ {
		goto a3
	}
	eX = *(*float64)(unsafe.Add(a, uint32(e)+8))
	d0 = m.Env.PyFloat_FromDouble(m, base.F64_add(eX, float64(1)))
	a = m.M
	F = d0
	goto e
aW:
	bu = aN & 2
	bv = int32(uint32(aN) >> 3)
	if bv == 1 {
		goto aZ
	}
	if bv != 2 {
		goto a4
	}
	eS = int64(*(*uint32)(unsafe.Add(a, uint32(e)+16)))
	eT = int64(*(*uint32)(unsafe.Add(a, uint32(e)+12)))
	c6 = eS<<30 | eT
	if bu != 0 {
		goto a5
	}
	c7 = c6
a6:
	dU = m.Env.PyLong_FromLongLong(m, c7+1)
	a = m.M
	F = dU
	goto e
a4:
	dV = m.G11
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+48))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = m.T0[dX].(func(*base.Module, int32, int32) int32)(m, e, D)
	a = m.M
	F = dY
	goto e
a5:
	c7 = 0 - c6
	goto a6
a3:
	d1 = m.Env.PyNumber_Add(m, e, D)
	a = m.M
	F = d1
	goto e
a2:
	bw = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[83])))
	aO = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[84])))
	d4 = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, d3, aO, d4)
	a = m.M
	if T == 0 {
		goto a7
	}
	bx = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bx {
		p = T
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bx + 1
	p = T
Q:
	d8 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	d9 = m.G32
	if d8 == d9 {
		goto a8
	}
	E = 0
	U = p
	bE = -2147483645
	bF = b + 64 | 4
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	au = Fn8616(m, U, bF, bE)
	a = m.M
	if E == 0 {
		goto x
	}
	bG = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bG {
		goto x
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bH
	if bH != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
x:
	bI = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bI {
		goto R
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bJ
	if bJ != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
R:
	if au == 0 {
		goto w
	}
	bK = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bK {
		goto S
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = bL
	if bL != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
S:
	bM = m.G5
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < bN {
		bR = bM
		goto P
	}
	bO = m.G5
	*(*int32)(unsafe.Add(a, uint32(bO))) = bN + 1
	bR = bO
	goto P
a7:
	by = m.Env.PyErr_Occurred(m)
	a = m.M
	if by == 0 {
		goto ba
	}
	d5 = m.G8
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = m.Env.PyErr_GivenExceptionMatches(m, by, d6)
	a = m.M
	if d7 == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ba:
	bz = Fn8626(m, aO)
	a = m.M
	if bz == 0 {
		goto w
	}
	p = bz
	goto Q
a8:
	aP = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bA {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bA + 1
bb:
	bB = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bB {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bB + 1
bc:
	bC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bC {
		goto T
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bD
	if bD != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
T:
	E = aQ
	U = aP
	bE = 4
	bF = b + 64
	goto a9
a0:
	bQ = 0 - bP
	goto a1
aX:
	bX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+52))
	bZ = *(*int32)(unsafe.Add(a, uint32(bX)+56))
	if bZ == 0 {
		goto U
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	if b0 == 0 {
		goto U
	}
	eb = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, f, e)
	a = m.M
	q = eb
V:
	if q == 0 {
		goto H
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+52))
	b3 = *(*int32)(unsafe.Add(a, uint32(b1)+56))
	if b3 == 0 {
		goto W
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	if b4 == 0 {
		goto W
	}
	ef = m.T0[b4].(func(*base.Module, int32, int32) int32)(m, f, g)
	a = m.M
	v = ef
X:
	if v == 0 {
		cF = q
		goto I
	}
	b5 = Fn8714(m, q, v)
	a = m.M
	if 0 <= b5 {
		goto bd
	}
	W = q
	X = e
	K = v
	Y = h
	Z = 283
	aa = g
	goto k
U:
	if bY == 0 {
		goto be
	}
	ec = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	if ec != 0 {
		ed = Fn8729(m, f, e)
		a = m.M
		q = ed
		goto V
	}
be:
	ee = Fn8730(m, f, e)
	a = m.M
	q = ee
	goto V
W:
	if b2 == 0 {
		goto bf
	}
	eg = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	if eg != 0 {
		eh = Fn8729(m, f, g)
		a = m.M
		v = eh
		goto X
	}
bf:
	ei = Fn8730(m, f, g)
	a = m.M
	v = ei
	goto X
bd:
	b6 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b6 {
		goto Y
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b7
	if b7 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Y:
	b8 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b8 {
		goto Z
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b9
	if b9 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Z:
	if b5 != 0 {
		d = e
		goto m
	}
	ca = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ca {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ca + 1
bg:
	cb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cb {
		d = g
		goto m
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cc
	if cc != 0 {
		d = g
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	d = g
	goto m
N:
	if ce == 0 {
		goto bh
	}
	ek = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	if ek != 0 {
		el = Fn8729(m, f, d)
		a = m.M
		w = el
		goto O
	}
bh:
	em = Fn8730(m, f, d)
	a = m.M
	w = em
	goto O
aY:
	aR = 0
	en = m.Env.PyObject_SetItem(m, f, h, w)
	a = m.M
	if !(aR <= en) {
		W = aR
		X = d
		K = w
		Y = h
		Z = 286
		aa = g
		goto k
	}
	ch = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ch {
		goto aa
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ci
	if ci != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aa:
	cj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cj {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cj + 1
bi:
	ck = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ck {
		goto ab
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cl
	if cl != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ab:
	cm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eo = m.G11
	ep = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[81])))
	if cm != eo {
		goto bj
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if av&1 == 0 {
		goto bk
	}
	co = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < co {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = co + 1
bl:
	eq = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[82])))
	H = er
	n = d
	aw = av
bm:
	if aw&1 == 0 {
		goto bn
	}
	ct = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ct {
		ax = H
		V = n
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ct + 1
	ax = H
	V = n
ac:
	cy = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cy {
		goto ad
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cz
	if cz != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ad:
	cA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cA {
		goto ae
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cB
	if cB != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ae:
	cC = m.Env.PyLong_FromSsize_t(m, ap)
	a = m.M
	if cC != 0 {
		C = cC
		e = ax
		h = d
		l = g
		goto aR
	}
	goto aT
f:
	if I != 0 {
		ax = I
		V = J
		goto ac
	}
	W = aR
	X = d
	K = J
	Y = d
	Z = 288
	aa = g
	goto k
bo:
	cw = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if cu != 0 {
		goto bp
	}
	cx = cw
bq:
	eL = m.Env.PyLong_FromLong(m, cx+1)
	a = m.M
	I = eL
	J = n
	goto f
br:
	eI = m.G12
	if cr != eI {
		goto bs
	}
	eY = *(*float64)(unsafe.Add(a, uint32(j)+8))
	eJ = m.Env.PyFloat_FromDouble(m, base.F64_add(eY, float64(1)))
	a = m.M
	I = eJ
	J = j
	goto f
n:
	if j != 0 {
		goto bt
	}
	cD = d
	cE = 288
	goto J
bj:
	ex = m.G12
	if cm != ex {
		goto bu
	}
	db = *(*float64)(unsafe.Add(a, uint32(d)+8))
	ey = m.Env.PyFloat_FromDouble(m, base.F64_add(db, db))
	a = m.M
	j = ey
	goto n
bk:
	if av&-8 != 8 {
		goto bv
	}
	cp = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if av&2 != 0 {
		goto bw
	}
	cq = cp
bx:
	es = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(cq)<<1)
	a = m.M
	j = es
	goto n
bv:
	et = m.G11
	eu = *(*int32)(unsafe.Add(a, uint32(et)+48))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+8))
	ew = m.T0[ev].(func(*base.Module, int32, int32) int32)(m, cn, d)
	a = m.M
	j = ew
	goto n
bw:
	cq = 0 - cp
	goto bx
bu:
	ez = m.Env.PyNumber_Multiply(m, cn, d)
	a = m.M
	j = ez
	goto n
bt:
	cr = *(*int32)(unsafe.Add(a, uint32(j)+4))
	eA = m.G11
	eB = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[82])))
	if cr != eA {
		goto br
	}
	eC = *(*int32)(unsafe.Add(a, uint32(j)+8))
	H = cs
	n = j
	aw = eC
	goto bm
bn:
	cu = aw & 2
	cv = int32(uint32(aw) >> 3)
	if cv == 1 {
		goto bo
	}
	if cv != 2 {
		goto by
	}
	eU = int64(*(*uint32)(unsafe.Add(a, uint32(n)+16)))
	eV = int64(*(*uint32)(unsafe.Add(a, uint32(n)+12)))
	c8 = eU<<30 | eV
	if cu != 0 {
		goto bz
	}
	c9 = c8
bA:
	eD = m.Env.PyLong_FromLongLong(m, c9+1)
	a = m.M
	I = eD
	J = n
	goto f
by:
	eE = m.G11
	eF = *(*int32)(unsafe.Add(a, uint32(eE)+48))
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = m.T0[eG].(func(*base.Module, int32, int32) int32)(m, n, H)
	a = m.M
	I = eH
	J = n
	goto f
bz:
	c9 = 0 - c8
	goto bA
bs:
	eK = m.Env.PyNumber_Add(m, j, cs)
	a = m.M
	I = eK
	J = j
	goto f
bp:
	cx = 0 - cw
	goto bq
}
func Fn8740(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dc, b, aS, dd, an, aT, aE, aU, aF, aV, de, df, aG, aW, aH, aX int32
	var ao, dg, dh, di, dj, dk, aY, aI, aJ, aZ, dl, a0, a1, aK, x, y int32
	var dm, dn, do, dp, a2, f, c, a3, ap, aq, a4, a5, a6, a7, a8, dq int32
	var dr, ds, dt, o, aL, a9, du, dv, ba, ar, bb, dw, dx, bc, bd, dy int32
	var dz, dA, dB, dC, dD, dE, dF, i, be, bf, dG, dH, bg, dI, as, z int32
	var k, bh, bi, bj, dJ, dK, dL, dM, dN, dO, dP, dQ, bk, bl, dR, A int32
	var B, aM, at, S, bm, bn, bo, C, e, h, l, bp, bq, br, bs, dS int32
	var dT, D, aN, bt, bu, bv, dU, dV, dW, dX, dY, dZ, d0, d1, d2, bw int32
	var d3, aO, d4, T, bx, by, d5, d6, d7, bz, p, d8, d9, aP, aQ, bA int32
	var bB, bC, bD, E, U, bE, bF, au, bG, bH, bI, bJ, bK, bL, bM, bN int32
	var bO, bP, bQ, ea, bR, F, g, bS, bT, G, bU, bV, bW, bX, bY, bZ int32
	var b0, eb, ec, ed, ee, q, b1, b2, b3, b4, ef, eg, eh, ei, v, b5 int32
	var b6, b7, b8, b9, ca, cb, cc, d, cd, ce, cf, cg, ej, ek, el, em int32
	var w, aR, en, ch, ci, cj, ck, cl, cm, eo, ep, cn, av, co, eq, er int32
	var cp, cq, es, et, eu, ev, ew, ex, ey, ez, j, cr, eA, eB, cs, eC int32
	var H, n, aw, ct, cu, cv, eD, eE, eF, eG, eH, eI, eJ, eK, cw, cx int32
	var eL, I, J, ax, V, cy, cz, cA, cB, cC, cD, cE, cF, W, X, K int32
	var Y, Z, aa, cG, cH, ab, ac, ad, ae, af, cI, cJ, r, s, t, u int32
	var L, N, O, P, Q, R, cK, ag, ah, ay, ai, aj, ak, cL, cM, cN int32
	var cO, cP, cQ, cR, cS, cT, cU, az, cV, cW, aA, cX, cY, al, aB, eM int32
	var eN, eO, aC, cZ, c0, aD, c1, c2, c3, am int32
	var eP, eQ, eR, c4, c5, eS, eT, c6, c7, eU, eV, c8, c9 int64
	var da, eW, eX, db, eY float64
	_, _ = di, eO
	dc = m.G0
	b = dc - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aS = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dd
	eP = *(*int64)(unsafe.Add(a, uint32(aS)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eP
	if l3 == 0 {
		goto y
	}
	an = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if an < 0 {
		goto g
	}
	if an == 0 {
		goto y
	}
	aT = l1 + l2<<2
	switch l2 {
	case 0:
		goto af
	case 1:
		goto z
	case 2:
		goto ag
	default:
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	ao = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ao + 5304
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ao + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ao + 26280
	dg = m.G26
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = m.Env.PyErr_Format(m, dh, ao+98397, b)
	a = m.M
h:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aD == 0 {
		goto o
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < c1 {
		goto o
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = c2
	if c2 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
o:
	c3 = m.G1
	Fn8617(m, c3+5298, 309, c3+2566)
	a = m.M
	am = 0
i:
	m.G0 = b + 80
	return am
g:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aC == 0 {
		goto h
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cZ {
		goto h
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = c0
	if c0 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	goto h
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aB + 5304
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aB + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aB + 26280
	eM = m.G26
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = m.Env.PyErr_Format(m, eN, aB+98397, b+32)
	a = m.M
	goto g
ai:
	al = x + 2
	goto b
aj:
	al = x + 3
	goto b
j:
	f = *(*int32)(unsafe.Add(a, uint32(b)+56))
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a3 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a3 + 1
ak:
	ap = m.Env.PyObject_Size(m, f)
	a = m.M
	if ap != -1 {
		goto al
	}
	aq = 0
	L = aq
	N = aq
	O = 311
	P = c
	Q = aq
	R = aq
c:
	cK = m.G1
	Fn8617(m, cK+5298, O, cK+2566)
	a = m.M
	ag = L
	ah = N
	ay = P
	ai = 0
	aj = Q
	ak = R
am:
	if ah == 0 {
		goto p
	}
	cL = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cL {
		goto p
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cM
	if cM != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
p:
	if ak == 0 {
		goto q
	}
	cN = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cN {
		goto q
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cO
	if cO != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
q:
	if ag == 0 {
		goto r
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cP {
		goto r
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cQ
	if cQ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
r:
	if aj == 0 {
		goto s
	}
	cR = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cR {
		goto s
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cS
	if cS != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
s:
	cT = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cT {
		goto A
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = cU
	if cU != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
A:
	az = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if az == 0 {
		goto t
	}
	cV = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cV {
		goto t
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = cW
	if cW != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
t:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aA == 0 {
		am = ai
		goto i
	}
	cX = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cX {
		am = ai
		goto i
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = cY
	if cY != 0 {
		am = ai
		goto i
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	am = ai
	goto i
B:
	aY = (2 - l2) & 3
	if aY == 0 {
		aK = l2
		goto an
	}
	aI = l2
	aJ = b + 56 + l2<<2
	aZ = aY
ao:
	dl = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if dl == 0 {
		al = aI
		goto b
	}
	a0 = aI + 1
	a1 = aZ + -1
	if a1 != 0 {
		aI = a0
		aJ = aJ + 4
		aZ = a1
		goto ao
	}
	aK = a0
an:
	if uint32(l2+1) < 3 {
		goto j
	}
	x = aK
	y = b + 56 + aK<<2
ap:
	dm = *(*int32)(unsafe.Add(a, uint32(y)))
	if dm == 0 {
		al = x
		goto b
	}
	dn = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if dn != 0 {
		goto aq
	}
	al = x + 1
	goto b
af:
	dj = m.G1
	dk = Fn8695(m, l3, aT, b+64, b+56, l2, an, dj+5304)
	a = m.M
	if dk < 0 {
		goto g
	}
	goto B
y:
	if l2 != 2 {
		goto ah
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	aW = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < aW {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = aW + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < aX {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = aX + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aH
	goto j
z:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	aV = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < aV {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = aV + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aF
	de = m.G1
	df = Fn8695(m, l3, aT, b+64, b+56, l2, an, de+5304)
	a = m.M
	if df < 0 {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto B
ag:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < aU {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = aU + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aE
	goto z
aq:
	do = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if do == 0 {
		goto ai
	}
	dp = *(*int32)(unsafe.Add(a, uint32(y+12)))
	if dp == 0 {
		goto aj
	}
	a2 = x + 4
	if a2 != 2 {
		x = a2
		y = y + 16
		goto ap
	}
	goto j
al:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a4 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a4 + 1
av:
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+52))
	a7 = *(*int32)(unsafe.Add(a, uint32(a5)+56))
	if a7 == 0 {
		goto C
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	if a8 == 0 {
		goto C
	}
	dq = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, f, c)
	a = m.M
	o = dq
D:
	if o != 0 {
		goto aw
	}
	aL = 0
	L = aL
	N = c
	O = 313
	P = c
	Q = aL
	R = aL
	goto c
C:
	if a6 == 0 {
		goto ax
	}
	dr = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	if dr != 0 {
		ds = Fn8729(m, f, c)
		a = m.M
		o = ds
		goto D
	}
ax:
	dt = Fn8730(m, f, c)
	a = m.M
	o = dt
	goto D
aw:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	du = m.G11
	dv = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[81])))
	if a9 != du {
		goto ay
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ar&1 == 0 {
		goto az
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bb {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bb + 1
aA:
	dw = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[82])))
	as = ar
	z = dx
	k = c
aB:
	if as&1 == 0 {
		goto aC
	}
	bh = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bh {
		at = z
		S = k
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bh + 1
	at = z
	S = k
E:
	bm = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bm {
		goto F
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bn
	if bn != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
F:
	bo = m.Env.PyLong_FromSsize_t(m, ap)
	a = m.M
	if bo != 0 {
		goto aD
	}
	L = at
	N = c
	O = 316
	P = c
	Q = 0
	R = o
	goto c
a:
	L = r
	N = c
	O = t
	P = s
	Q = u
	R = o
	goto c
u:
	cI = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cI {
		r = ac
		s = ad
		t = ae
		u = af
		goto a
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cJ
	if cJ != 0 {
		r = ac
		s = ad
		t = ae
		u = af
		goto a
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	r = ac
	s = ad
	t = ae
	u = af
	goto a
k:
	cG = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cG {
		goto G
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cH
	if cH != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
G:
	if W == 0 {
		r = X
		s = Y
		t = Z
		u = aa
		goto a
	}
	ab = W
	ac = X
	ad = Y
	ae = Z
	af = aa
	goto u
d:
	if A != 0 {
		at = A
		S = B
		goto E
	}
	aM = 0
	W = aM
	X = aM
	K = B
	Y = c
	Z = 315
	aa = aM
	goto k
aE:
	bk = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if bi != 0 {
		goto aF
	}
	bl = bk
aG:
	dR = m.Env.PyLong_FromLong(m, bl+1)
	a = m.M
	A = dR
	B = k
	goto d
aH:
	dO = m.G12
	if bf != dO {
		goto aI
	}
	eW = *(*float64)(unsafe.Add(a, uint32(i)+8))
	dP = m.Env.PyFloat_FromDouble(m, base.F64_add(eW, float64(1)))
	a = m.M
	A = dP
	B = i
	goto d
l:
	if i != 0 {
		goto aJ
	}
	be = 0
	L = be
	N = c
	O = 315
	P = c
	Q = be
	R = o
	goto c
ay:
	dD = m.G12
	if a9 != dD {
		goto aK
	}
	da = *(*float64)(unsafe.Add(a, uint32(c)+8))
	dE = m.Env.PyFloat_FromDouble(m, base.F64_add(da, da))
	a = m.M
	i = dE
	goto l
az:
	if ar&-8 != 8 {
		goto aL
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ar&2 != 0 {
		goto aM
	}
	bd = bc
aN:
	dy = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(bd)<<1)
	a = m.M
	i = dy
	goto l
aL:
	dz = m.G11
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+48))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+8))
	dC = m.T0[dB].(func(*base.Module, int32, int32) int32)(m, ba, c)
	a = m.M
	i = dC
	goto l
aM:
	bd = 0 - bc
	goto aN
aK:
	dF = m.Env.PyNumber_Multiply(m, ba, c)
	a = m.M
	i = dF
	goto l
aJ:
	bf = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dG = m.G11
	dH = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[82])))
	if bf != dG {
		goto aH
	}
	dI = *(*int32)(unsafe.Add(a, uint32(i)+8))
	as = dI
	z = bg
	k = i
	goto aB
aC:
	bi = as & 2
	bj = int32(uint32(as) >> 3)
	if bj == 1 {
		goto aE
	}
	if bj != 2 {
		goto aO
	}
	eQ = int64(*(*uint32)(unsafe.Add(a, uint32(k)+16)))
	eR = int64(*(*uint32)(unsafe.Add(a, uint32(k)+12)))
	c4 = eQ<<30 | eR
	if bi != 0 {
		goto aP
	}
	c5 = c4
aQ:
	dJ = m.Env.PyLong_FromLongLong(m, c5+1)
	a = m.M
	A = dJ
	B = k
	goto d
aO:
	dK = m.G11
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+48))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = m.T0[dM].(func(*base.Module, int32, int32) int32)(m, k, z)
	a = m.M
	A = dN
	B = k
	goto d
aP:
	c5 = 0 - c4
	goto aQ
aI:
	dQ = m.Env.PyNumber_Add(m, i, bg)
	a = m.M
	A = dQ
	B = i
	goto d
aF:
	bl = 0 - bk
	goto aG
aD:
	C = bo
	e = at
	h = c
	l = 0
aR:
	bp = Fn8738(m, e, C)
	a = m.M
	if 0 <= bp {
		goto aS
	}
	ab = C
	ac = e
	ad = h
	ae = 316
	af = l
	goto u
H:
	r = e
	s = h
	t = 319
	u = g
	goto a
I:
	ab = cF
	ac = e
	ad = h
	ae = 319
	af = g
	goto u
J:
	L = cD
	N = c
	O = cE
	P = d
	Q = g
	R = o
	goto c
aT:
	cD = ax
	cE = 316
	goto J
aS:
	bq = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bq {
		goto K
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = br
	if br != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
K:
	if bp == 0 {
		goto aU
	}
	bs = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dS = m.G11
	dT = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[82])))
	if bs != dS {
		goto aV
	}
	aN = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aN&1 == 0 {
		goto aW
	}
	bt = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bt {
		g = D
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bt + 1
	g = D
L:
	if l == 0 {
		goto v
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bS {
		goto v
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bT
	if bT != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	G = m.Env.PyLong_FromSsize_t(m, ap)
	a = m.M
	if G == 0 {
		goto H
	}
	bU = Fn8738(m, g, G)
	a = m.M
	if bU < 0 {
		cF = G
		goto I
	}
	bV = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bV {
		goto M
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bW
	if bW != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
M:
	if bU != 0 {
		goto aX
	}
	d = e
m:
	cd = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+52))
	cf = *(*int32)(unsafe.Add(a, uint32(cd)+56))
	if cf == 0 {
		goto N
	}
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	if cg == 0 {
		goto N
	}
	ej = m.T0[cg].(func(*base.Module, int32, int32) int32)(m, f, d)
	a = m.M
	w = ej
O:
	if w != 0 {
		goto aY
	}
	r = d
	s = h
	t = 322
	u = g
	goto a
e:
	if F != 0 {
		g = F
		goto L
	}
	r = e
	s = h
	t = 318
	u = l
	goto a
w:
	r = e
	s = h
	t = 328
	u = l
	goto a
P:
	ag = e
	ah = c
	ay = h
	ai = bR
	aj = l
	ak = o
	goto am
aZ:
	bP = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bu != 0 {
		goto a0
	}
	bQ = bP
a1:
	ea = m.Env.PyLong_FromLong(m, bQ+1)
	a = m.M
	F = ea
	goto e
aU:
	d2 = m.Env.PyObject_SetItem(m, f, h, o)
	a = m.M
	if 0 <= d2 {
		goto a2
	}
	r = e
	s = h
	t = 327
	u = l
	goto a
aV:
	dZ = m.G12
	if bs != dZ {
		goto a3
	}
	eX = *(*float64)(unsafe.Add(a, uint32(e)+8))
	d0 = m.Env.PyFloat_FromDouble(m, base.F64_add(eX, float64(1)))
	a = m.M
	F = d0
	goto e
aW:
	bu = aN & 2
	bv = int32(uint32(aN) >> 3)
	if bv == 1 {
		goto aZ
	}
	if bv != 2 {
		goto a4
	}
	eS = int64(*(*uint32)(unsafe.Add(a, uint32(e)+16)))
	eT = int64(*(*uint32)(unsafe.Add(a, uint32(e)+12)))
	c6 = eS<<30 | eT
	if bu != 0 {
		goto a5
	}
	c7 = c6
a6:
	dU = m.Env.PyLong_FromLongLong(m, c7+1)
	a = m.M
	F = dU
	goto e
a4:
	dV = m.G11
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+48))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = m.T0[dX].(func(*base.Module, int32, int32) int32)(m, e, D)
	a = m.M
	F = dY
	goto e
a5:
	c7 = 0 - c6
	goto a6
a3:
	d1 = m.Env.PyNumber_Add(m, e, D)
	a = m.M
	F = d1
	goto e
a2:
	bw = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[83])))
	aO = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[85])))
	d4 = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, d3, aO, d4)
	a = m.M
	if T == 0 {
		goto a7
	}
	bx = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bx {
		p = T
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bx + 1
	p = T
Q:
	d8 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	d9 = m.G32
	if d8 == d9 {
		goto a8
	}
	E = 0
	U = p
	bE = -2147483645
	bF = b + 64 | 4
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	au = Fn8616(m, U, bF, bE)
	a = m.M
	if E == 0 {
		goto x
	}
	bG = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bG {
		goto x
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bH
	if bH != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
x:
	bI = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bI {
		goto R
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bJ
	if bJ != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
R:
	if au == 0 {
		goto w
	}
	bK = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bK {
		goto S
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = bL
	if bL != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
S:
	bM = m.G5
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < bN {
		bR = bM
		goto P
	}
	bO = m.G5
	*(*int32)(unsafe.Add(a, uint32(bO))) = bN + 1
	bR = bO
	goto P
a7:
	by = m.Env.PyErr_Occurred(m)
	a = m.M
	if by == 0 {
		goto ba
	}
	d5 = m.G8
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = m.Env.PyErr_GivenExceptionMatches(m, by, d6)
	a = m.M
	if d7 == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ba:
	bz = Fn8626(m, aO)
	a = m.M
	if bz == 0 {
		goto w
	}
	p = bz
	goto Q
a8:
	aP = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bA {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bA + 1
bb:
	bB = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bB {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bB + 1
bc:
	bC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bC {
		goto T
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bD
	if bD != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
T:
	E = aQ
	U = aP
	bE = 4
	bF = b + 64
	goto a9
a0:
	bQ = 0 - bP
	goto a1
aX:
	bX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+52))
	bZ = *(*int32)(unsafe.Add(a, uint32(bX)+56))
	if bZ == 0 {
		goto U
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	if b0 == 0 {
		goto U
	}
	eb = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, f, g)
	a = m.M
	q = eb
V:
	if q == 0 {
		goto H
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+52))
	b3 = *(*int32)(unsafe.Add(a, uint32(b1)+56))
	if b3 == 0 {
		goto W
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	if b4 == 0 {
		goto W
	}
	ef = m.T0[b4].(func(*base.Module, int32, int32) int32)(m, f, e)
	a = m.M
	v = ef
X:
	if v == 0 {
		cF = q
		goto I
	}
	b5 = Fn8714(m, q, v)
	a = m.M
	if 0 <= b5 {
		goto bd
	}
	W = q
	X = e
	K = v
	Y = h
	Z = 319
	aa = g
	goto k
U:
	if bY == 0 {
		goto be
	}
	ec = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	if ec != 0 {
		ed = Fn8729(m, f, g)
		a = m.M
		q = ed
		goto V
	}
be:
	ee = Fn8730(m, f, g)
	a = m.M
	q = ee
	goto V
W:
	if b2 == 0 {
		goto bf
	}
	eg = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	if eg != 0 {
		eh = Fn8729(m, f, e)
		a = m.M
		v = eh
		goto X
	}
bf:
	ei = Fn8730(m, f, e)
	a = m.M
	v = ei
	goto X
bd:
	b6 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b6 {
		goto Y
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b7
	if b7 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Y:
	b8 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b8 {
		goto Z
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b9
	if b9 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Z:
	if b5 != 0 {
		d = e
		goto m
	}
	ca = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ca {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ca + 1
bg:
	cb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cb {
		d = g
		goto m
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cc
	if cc != 0 {
		d = g
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	d = g
	goto m
N:
	if ce == 0 {
		goto bh
	}
	ek = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	if ek != 0 {
		el = Fn8729(m, f, d)
		a = m.M
		w = el
		goto O
	}
bh:
	em = Fn8730(m, f, d)
	a = m.M
	w = em
	goto O
aY:
	aR = 0
	en = m.Env.PyObject_SetItem(m, f, h, w)
	a = m.M
	if !(aR <= en) {
		W = aR
		X = d
		K = w
		Y = h
		Z = 322
		aa = g
		goto k
	}
	ch = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ch {
		goto aa
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ci
	if ci != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aa:
	cj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cj {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cj + 1
bi:
	ck = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ck {
		goto ab
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cl
	if cl != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ab:
	cm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eo = m.G11
	ep = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[81])))
	if cm != eo {
		goto bj
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if av&1 == 0 {
		goto bk
	}
	co = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < co {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = co + 1
bl:
	eq = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[82])))
	H = er
	n = d
	aw = av
bm:
	if aw&1 == 0 {
		goto bn
	}
	ct = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ct {
		ax = H
		V = n
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ct + 1
	ax = H
	V = n
ac:
	cy = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cy {
		goto ad
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cz
	if cz != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ad:
	cA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cA {
		goto ae
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cB
	if cB != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ae:
	cC = m.Env.PyLong_FromSsize_t(m, ap)
	a = m.M
	if cC != 0 {
		C = cC
		e = ax
		h = d
		l = g
		goto aR
	}
	goto aT
f:
	if I != 0 {
		ax = I
		V = J
		goto ac
	}
	W = aR
	X = d
	K = J
	Y = d
	Z = 324
	aa = g
	goto k
bo:
	cw = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if cu != 0 {
		goto bp
	}
	cx = cw
bq:
	eL = m.Env.PyLong_FromLong(m, cx+1)
	a = m.M
	I = eL
	J = n
	goto f
br:
	eI = m.G12
	if cr != eI {
		goto bs
	}
	eY = *(*float64)(unsafe.Add(a, uint32(j)+8))
	eJ = m.Env.PyFloat_FromDouble(m, base.F64_add(eY, float64(1)))
	a = m.M
	I = eJ
	J = j
	goto f
n:
	if j != 0 {
		goto bt
	}
	cD = d
	cE = 324
	goto J
bj:
	ex = m.G12
	if cm != ex {
		goto bu
	}
	db = *(*float64)(unsafe.Add(a, uint32(d)+8))
	ey = m.Env.PyFloat_FromDouble(m, base.F64_add(db, db))
	a = m.M
	j = ey
	goto n
bk:
	if av&-8 != 8 {
		goto bv
	}
	cp = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if av&2 != 0 {
		goto bw
	}
	cq = cp
bx:
	es = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(cq)<<1)
	a = m.M
	j = es
	goto n
bv:
	et = m.G11
	eu = *(*int32)(unsafe.Add(a, uint32(et)+48))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+8))
	ew = m.T0[ev].(func(*base.Module, int32, int32) int32)(m, cn, d)
	a = m.M
	j = ew
	goto n
bw:
	cq = 0 - cp
	goto bx
bu:
	ez = m.Env.PyNumber_Multiply(m, cn, d)
	a = m.M
	j = ez
	goto n
bt:
	cr = *(*int32)(unsafe.Add(a, uint32(j)+4))
	eA = m.G11
	eB = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[82])))
	if cr != eA {
		goto br
	}
	eC = *(*int32)(unsafe.Add(a, uint32(j)+8))
	H = cs
	n = j
	aw = eC
	goto bm
bn:
	cu = aw & 2
	cv = int32(uint32(aw) >> 3)
	if cv == 1 {
		goto bo
	}
	if cv != 2 {
		goto by
	}
	eU = int64(*(*uint32)(unsafe.Add(a, uint32(n)+16)))
	eV = int64(*(*uint32)(unsafe.Add(a, uint32(n)+12)))
	c8 = eU<<30 | eV
	if cu != 0 {
		goto bz
	}
	c9 = c8
bA:
	eD = m.Env.PyLong_FromLongLong(m, c9+1)
	a = m.M
	I = eD
	J = n
	goto f
by:
	eE = m.G11
	eF = *(*int32)(unsafe.Add(a, uint32(eE)+48))
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = m.T0[eG].(func(*base.Module, int32, int32) int32)(m, n, H)
	a = m.M
	I = eH
	J = n
	goto f
bz:
	c9 = 0 - c8
	goto bA
bs:
	eK = m.Env.PyNumber_Add(m, j, cs)
	a = m.M
	I = eK
	J = j
	goto f
bp:
	cx = 0 - cw
	goto bq
}
func Fn9358(m *base.Module) int32 {
	a := m.M
	var aL, b, T, c, F, aM, aN, aO, aP, aQ, U, w, aR, V, aS, aT int32
	var aU, aV, W, G, aW, aX, aY, aZ, a0, X, H, a1, a2, a3, a4, a5 int32
	var Y, I, a6, a7, a8, a9, ba, Z, d, bb, bc, bd, be, bf, bg, bh int32
	var bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, aa, J, bu, bv int32
	var bw, bx, by, ab, K, bz, bA, bB, bC, bD, ac, L, bE, bF, bG, bH int32
	var bI, ad, N, bJ, bK, bL, bM, bN, ae, r, bO, bP, bQ, bR, bS, bT int32
	var bU, af, s, bV, bW, bX, bY, bZ, b0, b1, ag, x, b2, b3, b4, b5 int32
	var b6, b7, ah, y, b8, b9, ca, cb, cc, cd, ai, i, ce, cf, cg, ch int32
	var ci, cj, ck, cl, cm, aj, z, cn, co, cp, cq, cr, cs, ak, A, ct int32
	var cu, cv, cw, cx, cy, al, o, cz, cA, cB, cC, cD, cE, cF, cG, am int32
	var O, cH, cI, cJ, cK, cL, an, j, cM, cN, cO, cP, cQ, cR, cS, cT int32
	var cU, ao, t, cV, cW, cX, cY, cZ, c0, c1, ap, P, c2, c3, c4, c5 int32
	var c6, aq, p, c7, c8, c9, da, db, dc, dd, ar, B, de, df, dg, dh int32
	var di, dj, as, g, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, at int32
	var C, dv, dw, dx, dy, dz, dA, au, u, dB, dC, dD, dE, dF, dG, dH int32
	var av, D, dI, dJ, dK, dL, dM, dN, aw, k, dO, dP, dQ, dR, dS, dT int32
	var dU, dV, dW, ax, l, dX, dY, dZ, d0, d1, d2, d3, d4, d5, ay, f int32
	var d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, az, n, ej int32
	var ek, el, em, en, eo, ep, eq, er, aA, h, es, et, eu, ev, ew, ex int32
	var ey, ez, eA, eB, aB, q, eC, eD, eE, eF, eG, eH, eI, eJ, aC, e int32
	var eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ int32
	var e0, e1, aD, E, e2, e3, e4, e5, e6, e7, aE, v, e8, e9, fa, fb int32
	var fc, fd, fe, aF, aG, aH, R, aI, S, aJ, aK, Q int32
	var ff, fg int64
	aL = m.G0
	b = aL - 224
	m.G0 = b
	T = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		Q = T
		goto b
	}
	F = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[88])))
	aP = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[89])))
	aQ = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[90])))
	U = Fn9380(m, b+156, b+160, aO, aP, aQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[91]))) = U
	if U == 0 {
		goto a
	}
	w = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aR
	V = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = V
	aS = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[88])))
	aU = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[94])))
	aV = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[95])))
	W = Fn9380(m, b+152, b+160, aT, aU, aV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[96]))) = W
	if W == 0 {
		goto a
	}
	G = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[88])))
	aZ = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[99])))
	a0 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[100])))
	X = Fn9380(m, b+148, b+160, aY, aZ, a0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[101]))) = X
	if X == 0 {
		goto a
	}
	H = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[88])))
	a4 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[104])))
	a5 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[105])))
	Y = Fn9380(m, b+144, b+160, a3, a4, a5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[106]))) = Y
	if Y == 0 {
		goto a
	}
	I = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[88])))
	a9 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[108])))
	ba = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[109])))
	Z = Fn9380(m, b+140, b+160, a8, a9, ba, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[110]))) = Z
	if Z == 0 {
		goto a
	}
	d = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[88])))
	bs = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[127])))
	bt = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[128])))
	aa = Fn9380(m, b+136, b+160, br, bs, bt, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[129]))) = aa
	if aa == 0 {
		goto a
	}
	J = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[88])))
	bx = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[132])))
	by = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[133])))
	ab = Fn9380(m, b+132, b+160, bw, bx, by, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[134]))) = ab
	if ab == 0 {
		goto a
	}
	K = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[88])))
	bC = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[136])))
	bD = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[137])))
	ac = Fn9380(m, b+128, b+160, bB, bC, bD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[138]))) = ac
	if ac == 0 {
		goto a
	}
	L = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[88])))
	bH = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[140])))
	bI = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[137])))
	ad = Fn9380(m, b+124, b+160, bG, bH, bI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[141]))) = ad
	if ad == 0 {
		goto a
	}
	N = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[88])))
	bM = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[143])))
	bN = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[137])))
	ae = Fn9380(m, b+120, b+160, bL, bM, bN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[144]))) = ae
	if ae == 0 {
		goto a
	}
	r = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[88])))
	bT = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[148])))
	bU = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[149])))
	af = Fn9380(m, b+116, b+160, bS, bT, bU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[150]))) = af
	if af == 0 {
		goto a
	}
	s = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[88])))
	b0 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[152])))
	b1 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[153])))
	ag = Fn9380(m, b+112, b+160, bZ, b0, b1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[154]))) = ag
	if ag == 0 {
		goto a
	}
	x = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[88])))
	b6 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[157])))
	b7 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[158])))
	ah = Fn9380(m, b+108, b+160, b5, b6, b7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[159]))) = ah
	if ah == 0 {
		goto a
	}
	y = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[88])))
	cc = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[161])))
	cd = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[162])))
	ai = Fn9380(m, b+104, b+160, cb, cc, cd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[163]))) = ai
	if ai == 0 {
		goto a
	}
	i = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[88])))
	cl = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[167])))
	cm = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[168])))
	aj = Fn9380(m, b+100, b+160, ck, cl, cm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[169]))) = aj
	if aj == 0 {
		goto a
	}
	z = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[88])))
	cr = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[171])))
	cs = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[172])))
	ak = Fn9380(m, b+96, b+160, cq, cr, cs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[173]))) = ak
	if ak == 0 {
		goto a
	}
	A = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[88])))
	cx = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[175])))
	cy = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[176])))
	al = Fn9380(m, b+92, b+160, cw, cx, cy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[177]))) = al
	if al == 0 {
		goto a
	}
	o = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[88])))
	cF = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[180])))
	cG = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[181])))
	am = Fn9380(m, b+88, b+160, cE, cF, cG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[182]))) = am
	if am == 0 {
		goto a
	}
	O = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[88])))
	cK = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[184])))
	cL = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[185])))
	an = Fn9380(m, b+84, b+160, cJ, cK, cL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[186]))) = an
	if an == 0 {
		goto a
	}
	j = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[88])))
	cT = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[189])))
	cU = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[190])))
	ao = Fn9380(m, b+80, b+160, cS, cT, cU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[191]))) = ao
	if ao == 0 {
		goto a
	}
	t = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[88])))
	c0 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[195])))
	c1 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[196])))
	ap = Fn9380(m, b+76, b+160, cZ, c0, c1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[197]))) = ap
	if ap == 0 {
		goto a
	}
	P = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[88])))
	c5 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[199])))
	c6 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[200])))
	aq = Fn9380(m, b+72, b+160, c4, c5, c6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[201]))) = aq
	if aq == 0 {
		goto a
	}
	p = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = da
	ff = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[204])))
	*(*int64)(unsafe.Add(a, uint32(b)+172)) = base.I64_rotl(ff, int64(32))
	db = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[88])))
	dc = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[205])))
	dd = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[206])))
	ar = Fn9380(m, b+68, b+160, db, dc, dd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[207]))) = ar
	if ar == 0 {
		goto a
	}
	B = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = de
	df = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[88])))
	di = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[209])))
	dj = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[210])))
	as = Fn9380(m, b+64, b+160, dh, di, dj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[211]))) = as
	if as == 0 {
		goto a
	}
	g = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[88])))
	ds = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[215])))
	dt = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[216])))
	du = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = du
	at = Fn9380(m, b+60, b+160, dr, ds, dt, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[218]))) = at
	if at == 0 {
		goto a
	}
	C = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[88])))
	dz = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[220])))
	dA = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[221])))
	au = Fn9380(m, b+56, b+160, dy, dz, dA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[222]))) = au
	if au == 0 {
		goto a
	}
	u = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[88])))
	dG = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[225])))
	dH = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[226])))
	av = Fn9380(m, b+52, b+160, dF, dG, dH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[227]))) = av
	if av == 0 {
		goto a
	}
	D = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[88])))
	dM = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[132])))
	dN = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[230])))
	aw = Fn9380(m, b+48, b+160, dL, dM, dN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[231]))) = aw
	if aw == 0 {
		goto a
	}
	k = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[88])))
	dV = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[235])))
	dW = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[236])))
	ax = Fn9380(m, b+44, b+160, dU, dV, dW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[237]))) = ax
	if ax == 0 {
		goto a
	}
	l = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = d1
	d2 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[88])))
	d4 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[148])))
	d5 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[241])))
	ay = Fn9380(m, b+40, b+160, d3, d4, d5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[242]))) = ay
	if ay == 0 {
		goto a
	}
	f = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[88])))
	eh = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[195])))
	ei = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[246])))
	az = Fn9380(m, b+36, b+160, eg, eh, ei, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[247]))) = az
	if az == 0 {
		goto a
	}
	n = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ek
	el = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = el
	em = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = em
	en = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[88])))
	eq = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[199])))
	er = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[250])))
	aA = Fn9380(m, b+32, b+160, ep, eq, er, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[251]))) = aA
	if aA == 0 {
		goto a
	}
	h = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = es
	et = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[88])))
	eA = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[209])))
	eB = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[253])))
	aB = Fn9380(m, b+28, b+160, ez, eA, eB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[254]))) = aB
	if aB == 0 {
		goto a
	}
	q = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eF
	eG = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[88])))
	eI = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[257])))
	eJ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[258])))
	aC = Fn9380(m, b+24, b+160, eH, eI, eJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[259]))) = aC
	if aC == 0 {
		goto a
	}
	e = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eQ
	fg = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[265])))
	*(*int64)(unsafe.Add(a, uint32(b)+188)) = fg
	eR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[88])))
	e0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[269])))
	e1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[270])))
	aD = Fn9380(m, b+20, b+160, eZ, e0, e1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[271]))) = aD
	if aD == 0 {
		goto a
	}
	E = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[88])))
	e6 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[220])))
	e7 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[273])))
	aE = Fn9380(m, b+16, b+160, e5, e6, e7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[274]))) = aE
	if aE == 0 {
		goto a
	}
	v = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[88])))
	fd = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[225])))
	fe = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[276])))
	aF = Fn9380(m, b+12, b+160, fc, fd, fe, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[277]))) = aF
	if aF == 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		Q = 0
		goto b
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	R = 0
	if aH == R {
		aK = R
		goto c
	}
	Q = R
b:
	m.G0 = b + 224
	return Q
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	Q = aK
	goto b
a:
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		Q = T
		goto b
	}
	S = -1
	aJ = aI + S
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	if aJ != 0 {
		Q = S
		goto b
	}
	aK = S
	goto c
}
func Fn10043(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bt, b, ah, bu, x, ai, N, aj, O, ak, P, bv, bw, Q, al, R int32
	var am, y, bx, by, bz, S, bA, bB, an, T, U, ao, bC, ap, aq, V int32
	var q, r, bD, bE, bF, bG, ar, as, c, s, bH, W, i, bI, at, X int32
	var au, Y, av, bJ, Z, d, e, aw, bK, f, ax, bL, bM, j, ay, az int32
	var aA, aB, aC, k, z, aD, aE, aF, t, aG, aH, aI, A, aJ, aK, aL int32
	var aM, aN, aO, aP, aQ, aR, bN, bO, bP, bQ, bR, aS, B, aT, aU, aV int32
	var aW, bS, C, l, g, bT, aX, bU, bV, bW, bX, bY, aa, aY, ab, aZ int32
	var bZ, a0, ac, a1, b0, b1, ad, a2, ae, D, b2, b3, u, af, a3, a4 int32
	var h, a5, E, a6, a7, a8, a9, ba, bb, F, bc, bd, G, be, bf, H int32
	var bg, bh, bi, ag, bj, n, o, bk, bl, p, I, bm, bn, v, J, b4 int32
	var b5, b6, K, bo, bp, L, bq, br, bs, w int32
	var b7 int64
	_, _, _ = bz, bR, b6
	bt = m.G0
	b = bt - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	ah = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bu
	b7 = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[279])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b7
	if l3 == 0 {
		goto w
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto d
	}
	if x == 0 {
		goto w
	}
	ai = l1 + l2<<2
	switch l2 {
	case 0:
		goto E
	case 1:
		goto x
	case 2:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y + 83647
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y + 26280
	bx = m.G26
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_Format(m, by, y+98397, b+16)
	a = m.M
e:
	L = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if L == 0 {
		goto l
	}
	bq = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bq {
		goto l
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = br
	if br != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
l:
	bs = m.G1
	Fn9809(m, bs+83390, 324, bs+3661)
	a = m.M
	w = 0
f:
	m.G0 = b + 112
	return w
d:
	K = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if K == 0 {
		goto e
	}
	bo = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bo {
		goto e
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bp
	if bp != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = J + 83647
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J + 26280
	b4 = m.G26
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_Format(m, b5, J+98397, b+48)
	a = m.M
	goto d
H:
	v = q + 2
	goto b
I:
	v = q + 3
	goto b
g:
	as = *(*int32)(unsafe.Add(a, uint32(b)+92))
	c = *(*int32)(unsafe.Add(a, uint32(b)+88))
	s = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(s)+92))
	W = bH
J:
	i = *(*int32)(unsafe.Add(a, uint32(W)))
	if i == 0 {
		goto K
	}
	bI = m.G5
	if i != bI {
		goto L
	}
K:
	at = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if at != 0 {
		W = at
		goto J
	}
	X = 0
	Z = X
	d = X
	e = X
M:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aw + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	bK = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	if f == 0 {
		goto O
	}
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ax {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ax + 1
P:
	bL = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[281])))
	j = m.Env.PyObject_VectorcallMethod(m, bM, b+72, int32(-2147483647), f)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto y
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aA {
		goto z
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aB
	if aB != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	if j != 0 {
		goto Q
	}
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aC
h:
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(s)+88))
	bS = m.G37
	C = 329
	if aW == aV {
		h = C
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	g = *(*int32)(unsafe.Add(a, uint32(bS)))
	if l == g {
		goto m
	}
	bT = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(bT)+84))
	if aX&67108864 == 0 {
		goto R
	}
	bU = Fn10045(m, l, g)
	a = m.M
	ad = bU
A:
	if ad == 0 {
		h = C
		goto a
	}
m:
	a2 = m.G1
	Fn9809(m, a2+83390, 329, a2+3661)
	a = m.M
	Fn10010(m, s, b+108, b+100, b+104)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = as
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ae
	D = 331
	b2 = m.G38
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	u = Fn9801(m, b3, b+76, -2147483647, ae)
	a = m.M
	if u == ae {
		h = D
		goto a
	}
	af = 0
	Fn9843(m, u, af, af, af)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a3 {
		h = D
		goto a
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a4
	if a4 != 0 {
		h = D
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	h = D
a:
	a5 = *(*int32)(unsafe.Add(a, uint32(s)+92))
	E = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = Z
	if E == 0 {
		goto n
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a6 {
		goto n
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a7
	if a7 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
n:
	if d == 0 {
		goto o
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a8 {
		goto o
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a9
	if a9 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	if e == 0 {
		goto p
	}
	ba = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ba {
		goto p
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bb
	if bb != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	F = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if F == 0 {
		goto q
	}
	bc = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bc {
		goto q
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bd
	if bd != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
q:
	G = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if G == 0 {
		goto r
	}
	be = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < be {
		goto r
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bf
	if bf != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
r:
	H = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if H == 0 {
		goto s
	}
	bg = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bg {
		goto s
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bh
	if bh != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
s:
	bi = m.G1
	Fn9809(m, bi+83390, h, bi+3661)
	a = m.M
	ag = 0
	bj = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bj == ag {
		p = ag
		goto t
	}
	n = ag
	o = bj
i:
	bk = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bk {
		p = n
		goto t
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bl
	if bl != 0 {
		p = n
		goto t
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	p = n
t:
	I = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if I == 0 {
		w = p
		goto f
	}
	bm = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bm {
		w = p
		goto f
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bn
	if bn != 0 {
		w = p
		goto f
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	w = p
	goto f
B:
	an = (2 - l2) & 3
	if an == 0 {
		V = l2
		goto S
	}
	T = l2
	U = b + 88 + l2<<2
	ao = an
T:
	bC = *(*int32)(unsafe.Add(a, uint32(U)))
	if bC == 0 {
		v = T
		goto b
	}
	ap = T + 1
	aq = ao + -1
	if aq != 0 {
		T = ap
		U = U + 4
		ao = aq
		goto T
	}
	V = ap
S:
	if uint32(l2+1) < 3 {
		goto g
	}
	q = V
	r = b + 88 + V<<2
U:
	bD = *(*int32)(unsafe.Add(a, uint32(r)))
	if bD == 0 {
		v = q
		goto b
	}
	bE = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if bE != 0 {
		goto V
	}
	v = q + 1
	goto b
E:
	S = 0
	bA = m.G1
	bB = Fn9997(m, l3, ai, b+72, S, b+88, l2, x, bA+83647, S)
	a = m.M
	if bB < S {
		goto d
	}
	goto B
w:
	if l2 != 2 {
		goto G
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < al {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = al + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < am {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = am + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = R
	goto g
x:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ak {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ak + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	P = 0
	bv = m.G1
	bw = Fn9997(m, l3, ai, b+72, P, b+88, l2, x, bv+83647, P)
	a = m.M
	if bw < P {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto B
F:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aj {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aj + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = N
	goto x
V:
	bF = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if bF == 0 {
		goto H
	}
	bG = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if bG == 0 {
		goto I
	}
	ar = q + 4
	if ar != 2 {
		q = ar
		r = r + 16
		goto U
	}
	goto g
L:
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < au {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = au + 1
aa:
	Y = *(*int32)(unsafe.Add(a, uint32(i)+4))
	av = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < av {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = av + 1
ab:
	bJ = m.Env.PyException_GetTraceback(m, i)
	a = m.M
	Z = i
	d = Y
	e = bJ
	goto M
j:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aS
	B = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if B == aS {
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aT {
		goto h
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aU
	if aU != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto h
c:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	goto j
ac:
	bN = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = bN
	bO = m.G1
	bP = m.G26
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_Format(m, bQ, bO+35421, b)
	a = m.M
	goto c
O:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aQ {
		goto j
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aR
	if aR != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto j
Q:
	k = m.Env.PyObject_GetIter(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = k
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		goto ad
	}
	if 1073741823 < z {
		goto C
	}
	aD = z + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aD
	if aD != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
C:
	aE = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+112))
	if aF == 0 {
		goto ac
	}
	t = m.T0[aF].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if t != 0 {
		goto ae
	}
	Fn10044(m)
	a = m.M
	goto c
ad:
	if 1073741823 < z {
		goto c
	}
	aP = z + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aP
	if aP != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto c
ae:
	aG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aG {
		goto D
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aH
	if aH != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
D:
	aI = *(*int32)(unsafe.Add(a, uint32(s)+92))
	A = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = Z
	if A == 0 {
		goto u
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aJ {
		goto u
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aK
	if aK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
u:
	if d == 0 {
		goto v
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aL {
		goto v
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aM
	if aM != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	if e == 0 {
		n = t
		o = c
		goto i
	}
	aN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aN {
		n = t
		o = c
		goto i
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aO
	if aO != 0 {
		n = t
		o = c
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	n = t
	o = c
	goto i
R:
	bV = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+84))
	if -1 < bW {
		goto k
	}
	if -1 < aX {
		goto k
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l)+84))
	if bX&1073741824 == 0 {
		goto k
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if bY&64 == 0 {
		goto k
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l)+172))
	if aa == 0 {
		goto af
	}
	aY = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if aY < 1 {
		h = C
		goto a
	}
	ab = aa + 16
	aZ = aY
ag:
	bZ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if bZ == g {
		goto m
	}
	a0 = aZ + -1
	if a0 == 0 {
		h = C
		goto a
	}
	ab = ab + 4
	aZ = a0
	goto ag
k:
	b1 = m.Env.PyErr_GivenExceptionMatches(m, l, g)
	a = m.M
	ad = b1
	goto A
af:
	ac = l
ah:
	if ac == 0 {
		goto ai
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(ac)+128))
	if a1 != g {
		ac = a1
		goto ah
	}
	goto m
ai:
	b0 = m.G30
	ad = base.B2i32(g == b0)
	goto A
}
func Fn11520(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var at, dl, b, a2, a3, au, av, a4, aw, a5, ax, a6, dm, dn, a7, X int32
	var a8, Y, do, ay, dp, Z, a9, az, aA, ba, aB, bb, aa, bc, E, dq int32
	var bd, be, dr, ds, dt, c, r, bf, F, bg, du, dv, G, H, bh, bi int32
	var aC, aD, bj, bk, ab, s, y, ac, dw, dx, j, bl, bm, bn, bo, bp int32
	var ad, dy, dz, A, bq, aE, br, bs, bt, dA, z, bu, dB, dC, e, bv int32
	var bw, bx, by, bz, bA, bB, dD, dE, bC, bD, ae, bE, dF, bF, aF, bG int32
	var bH, I, dG, dH, dI, dJ, bI, bJ, bK, dK, dL, dM, af, bL, aG, bM int32
	var bN, aH, bO, J, K, bP, bQ, h, bR, bS, bT, dN, aI, t, L, dO int32
	var dP, bU, bV, bW, bX, bY, k, i, bZ, dQ, dR, aJ, aK, b0, b1, b2 int32
	var b3, B, b4, N, b5, l, b6, b7, b8, b9, ca, cb, cc, dS, dT, d int32
	var cd, aL, ce, cf, cg, ch, ci, cj, ck, f, dU, dV, cl, dW, aM, cm int32
	var dX, aN, cn, aO, n, dY, dZ, d0, d1, d2, ag, co, cp, d3, ah, aP int32
	var cq, cr, cs, ct, cu, O, cv, cw, aQ, aR, aS, d4, d5, aT, cx, d6 int32
	var d7, P, d8, d9, aU, g, cy, cz, Q, ea, eb, u, ec, ed, aV, aW int32
	var cA, cB, cC, cD, cE, R, aX, cF, ee, ef, S, cG, cH, cI, cJ, o int32
	var p, cK, cL, cM, ai, T, aj, aY, cN, cO, cP, cQ, aZ, eg, ak, a0 int32
	var a1, al, cR, v, w, cS, cT, cU, cV, cW, eh, cX, cY, ei, ej, ek int32
	var cZ, U, C, D, c0, c1, c2, c3, q, c4, c5, c6, x, am, c7, c8 int32
	var an, c9, da, ao, db, dc, dd, ap, el, em, en, aq, de, df, ar, dg int32
	var dh, as, di, dj, dk, V int32
	var eo, ep int64
	var W float64
	_, _, _, _, _, _ = dq, dt, dJ, dM, ek, en
	at = 0
	dl = m.G0
	b = dl - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
	a2 = m.G1
	eo = *(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[282])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[283])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ep
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == at {
		goto x
	}
	au = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if au < 0 {
		goto l
	}
	if au == 0 {
		goto x
	}
	switch l2 {
	case 0:
		goto y
	case 1:
		goto z
	case 2:
		goto A
	case 3:
		goto ab
	default:
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 64987
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 26280
	dq = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto ad
	}
	bd = E + 7019
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bd
	if l2 < 2 {
		goto af
	}
	be = 3
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = be
	dr = m.G26
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = m.Env.PyErr_Format(m, ds, E+98397, b)
	a = m.M
e:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ar == 0 {
		goto m
	}
	dg = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dg {
		goto m
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dh
	if dh != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
m:
	as = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if as == 0 {
		goto n
	}
	di = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < di {
		goto n
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dj
	if dj != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
n:
	dk = m.G1
	Fn11411(m, dk+64938, 353, dk+2493)
	a = m.M
	V = 0
f:
	m.G0 = b + 144
	return V
l:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aq == 0 {
		goto e
	}
	de = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < de {
		goto e
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = df
	if df != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	goto e
B:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = dd
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ap + 64987
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ap + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ap + 26280
	el = m.G26
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = m.Env.PyErr_Format(m, em, ap+98397, b+80)
	a = m.M
	goto l
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bf = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bf {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bf + 1
ah:
	F = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bg {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bg + 1
ai:
	du = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dv = m.G32
	if du == dv {
		goto aj
	}
	ab = b + 132
	s = 0
	y = c
	ac = -2147483646
o:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = s
	dw = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dx
	j = Fn11423(m, y, ab, ac)
	a = m.M
	if s == 0 {
		goto p
	}
	bl = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bl {
		goto p
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bm
	if bm != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	bn = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bn {
		goto C
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bo
	if bo != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
C:
	if j != 0 {
		goto ak
	}
	cZ = 0
al:
	U = r
	C = 0
	D = cZ
D:
	c0 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < c0 {
		goto E
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = c1
	if c1 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
E:
	if C == 0 {
		q = D
		goto d
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < c2 {
		q = D
		goto d
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = c3
	if c3 != 0 {
		q = D
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	q = D
d:
	if q == 0 {
		goto g
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c4 {
		goto g
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c5
	if c5 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	c6 = m.G1
	Fn11411(m, c6+64938, 358, c6+2493)
	a = m.M
	x = 0
h:
	am = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if am == 0 {
		goto q
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < c7 {
		goto q
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = c8
	if c8 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
q:
	an = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if an == 0 {
		goto r
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c9 {
		goto r
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = da
	if da != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
r:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ao == 0 {
		V = x
		goto f
	}
	db = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < db {
		V = x
		goto f
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dc
	if dc != 0 {
		V = x
		goto f
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	V = x
	goto f
x:
	switch l2 + -2 {
	case 0:
		az = at
		goto F
	case 1:
		goto am
	default:
		goto ac
	}
y:
	dm = m.G1
	dn = Fn11489(m, l3, l1+l2<<2, b+128, b+112, l2, au, dm+64987)
	a = m.M
	if dn < 0 {
		goto l
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if a7 != 0 {
		Y = a7
		goto an
	}
	X = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < a8 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = a8 + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = X
	Y = X
an:
	if 1 < uint32(l2) {
		c = Y
		goto c
	}
	do = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if do == 0 {
		dd = l2
		goto B
	}
	ay = l2 + 1
	if ay == 2 {
		c = Y
		goto c
	}
	dp = *(*int32)(unsafe.Add(a, uint32(b+112+ay<<2)))
	if dp == 0 {
		dd = ay
		goto B
	}
	c = Y
	goto c
z:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	a6 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < a6 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = a6 + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ax
	goto y
A:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < a5 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = a5 + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aw
	goto z
ab:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < a4 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = a4 + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = av
	goto A
F:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ba {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = ba + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	bb = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bb {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bb + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aB
	if az != 0 {
		c = az
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bc {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bc + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aa
	c = aa
	goto c
am:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < a9 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = a9 + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = Z
	az = Z
	goto F
ad:
	bd = E + 7679
	goto ae
af:
	be = 2
	goto ag
aj:
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bh {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bh + 1
aw:
	bi = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bi {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bi + 1
ax:
	aC = 3
	aD = b + 128
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bj {
		ab = aD
		s = H
		y = G
		ac = aC
		goto o
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bk
	if bk != 0 {
		ab = aD
		s = H
		y = G
		ac = aC
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ab = aD
	s = H
	y = G
	ac = aC
	goto o
ak:
	bp = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bp {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bp + 1
ay:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ad
	dy = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = j
	A = m.Env.PyObject_VectorcallMethod(m, dz, b+128, int32(-2147483647), ad)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bq {
		goto s
	}
	aE = bq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aE
	if aE != 0 {
		bs = aE
		goto az
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < br {
		goto s
	}
	bs = br
az:
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bt
	if bt != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	if A == 0 {
		cZ = ad
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = r
	dA = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[286])))
	if z == 0 {
		U = r
		C = A
		D = ad
		goto D
	}
	bu = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bu {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bu + 1
aA:
	dB = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[287])))
	e = m.Env.PyObject_VectorcallMethod(m, dC, b+128, int32(-2147483646), z)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bv {
		goto G
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bw
	if bw != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
G:
	bx = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bx {
		goto H
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = by
	if by != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
H:
	bz = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bz {
		goto I
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bA
	if bA != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
I:
	if e == 0 {
		goto g
	}
	bB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dD = m.G16
	if bB == dD {
		goto aB
	}
	dE = m.G22
	if bB != dE {
		goto aC
	}
	bC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bC != 2 {
		I = bC
		goto J
	}
	bD = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bE {
		bF = bD
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bE + 1
	dF = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bF = dF
aD:
	aF = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if bG <= 1073741823 {
		bN = bG
		aH = aF
		bO = ae
		goto K
	}
	J = aF
	K = ae
L:
	bP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bP {
		k = J
		i = K
		goto i
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bQ
	if bQ == 0 {
		bW = e
		bX = J
		bY = K
		goto M
	}
	k = J
	i = K
i:
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bZ {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bZ + 1
aE:
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dR = m.G32
	if dQ == dR {
		goto aF
	}
	B = 0
	b4 = b + 132
	N = c
	b5 = -2147483646
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = B
	l = Fn11423(m, N, b4, b5)
	a = m.M
	if B == 0 {
		goto t
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b6 {
		goto t
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = b7
	if b7 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
t:
	b8 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b8 {
		goto N
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b9
	if b9 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
N:
	ca = 359
	if l != 0 {
		goto aH
	}
	o = k
	p = ca
b:
	cK = m.G1
	Fn11411(m, cK+64938, p, cK+2493)
	a = m.M
	cQ = o
	aZ = i
aI:
	eg = *(*int32)(unsafe.Add(a, uint32(aZ)))
	ak = cQ
	a0 = eg
	a1 = aZ
	al = 0
aJ:
	if 1073741823 < a0 {
		v = ak
		w = al
		goto j
	}
	cR = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = cR
	if cR != 0 {
		v = ak
		w = al
		goto j
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	v = ak
	w = al
j:
	if v == 0 {
		x = w
		goto h
	}
	cS = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cS {
		x = w
		goto h
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cT
	if cT != 0 {
		x = w
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	x = w
	goto h
O:
	cV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cV {
		goto P
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cW
	if cW != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
P:
	eh = Fn11501(m)
	a = m.M
	if eh != 0 {
		q = t
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cU
	cX = m.G1
	if t != 0 {
		goto aK
	}
	cY = 26280
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cX + cY
	ei = m.G39
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = m.Env.PyErr_Format(m, ej, cX+49410, b+64)
	a = m.M
	q = t
	goto d
u:
	cN = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cN {
		goto Q
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cO
	if cO != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
Q:
	cP = m.G1
	Fn11411(m, cP+64938, aY, cP+2493)
	a = m.M
	if aj != 0 {
		cQ = ai
		aZ = aj
		goto aI
	}
	v = ai
	w = 0
	goto j
M:
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
	k = bX
	i = bY
	goto i
aM:
	bS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bS {
		goto R
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bT
	if bT != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
R:
	dN = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(dN)+112))
	t = m.T0[aI].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if t != 0 {
		goto aN
	}
	cU = 0
	goto O
S:
	bR = 0
	ai = bR
	T = e
	aj = bR
	aY = 358
	goto u
aC:
	h = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if h != 0 {
		goto aM
	}
	goto S
K:
	*(*int32)(unsafe.Add(a, uint32(aH))) = bN + 1
	J = aH
	K = bO
	goto L
aO:
	af = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bL = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bL {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bL + 1
aP:
	aG = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bM = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741824 <= bM {
		J = aG
		K = af
		goto L
	}
	bN = bM
	aH = aG
	bO = af
	goto K
J:
	if I < 3 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	dG = m.G1
	dH = m.G39
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = m.Env.PyErr_Format(m, dI, dG+98481, b+32)
	a = m.M
	goto S
aB:
	bH = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bH == 2 {
		goto aO
	}
	I = bH
	goto J
aQ:
	bI = 0
	if I < bI {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = I
	bJ = m.G1
	if I != 0 {
		goto aS
	}
	bK = 26280
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bJ + bK
	dK = m.G39
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = m.Env.PyErr_Format(m, dL, bJ+49410, b+48)
	a = m.M
aR:
	ai = 0
	T = e
	aj = bI
	aY = 358
	goto u
aS:
	bK = 99017
	goto aT
aN:
	L = m.T0[aI].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if L == 0 {
		cU = 1
		goto O
	}
	dO = m.T0[aI].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	dP = Fn11502(m, dO)
	a = m.M
	if dP < 0 {
		U = h
		C = L
		D = t
		goto D
	}
	bU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bU {
		k = L
		i = t
		goto i
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bV
	if bV != 0 {
		k = L
		i = t
		goto i
	}
	bW = h
	bX = L
	bY = t
	goto M
aF:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < b0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = b0 + 1
aU:
	b1 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < b1 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = b1 + 1
aV:
	b2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b2 {
		goto T
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b3
	if b3 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
T:
	B = aK
	b4 = b + 128
	N = aJ
	b5 = 3
	goto aG
U:
	ai = d
	T = f
	aj = i
	aY = 360
	goto u
aW:
	cL = *(*int32)(unsafe.Add(a, uint32(i)))
	if cL <= 1073741823 {
		goto aX
	}
	v = d
	w = i
	goto j
aH:
	cb = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cb {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = cb + 1
aY:
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cc
	dS = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = l
	d = m.Env.PyObject_VectorcallMethod(m, dT, b+128, int32(-2147483647), cc)
	a = m.M
	cd = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cd {
		goto v
	}
	aL = cd + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aL
	if aL != 0 {
		cf = aL
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ce {
		goto v
	}
	cf = ce
aZ:
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cg
	if cg != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	if d == 0 {
		o = k
		p = ca
		goto b
	}
	ch = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ch {
		goto V
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ci
	if ci != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
V:
	cj = 360
	ck = m.Env.PyObject_Size(m, F)
	a = m.M
	if ck == -1 {
		o = d
		p = cj
		goto b
	}
	f = m.Env.PyLong_FromSsize_t(m, ck)
	a = m.M
	if f == 0 {
		o = d
		p = cj
		goto b
	}
	dU = m.G5
	if f != dU {
		goto a0
	}
	dV = m.G5
	if d != dV {
		goto W
	}
	g = 0
a:
	cy = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cy {
		goto X
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cz
	if cz != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
X:
	if g == 0 {
		goto aW
	}
	Q = 361
	ea = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[288])))
	u = Fn11415(m, eb)
	a = m.M
	if u == 0 {
		o = d
		p = Q
		goto b
	}
	ec = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ed = m.G32
	if ec == ed {
		goto a1
	}
	cE = b + 128 | 4
	R = u
	aX = 0
	cF = -2147483645
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = F
	ee = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ef
	S = Fn11423(m, R, cE, cF)
	a = m.M
	Fn11398(m, aX)
	a = m.M
	cG = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cG {
		goto Y
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cH
	if cH != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
Y:
	if S == 0 {
		o = d
		p = Q
		goto b
	}
	Fn11498(m, S, 0)
	a = m.M
	cI = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cI {
		o = d
		p = Q
		goto b
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cJ
	if cJ != 0 {
		o = d
		p = Q
		goto b
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	o = d
	p = Q
	goto b
w:
	g = base.B2i32(aU != 0)
	goto a
a3:
	d8 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	d9 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aU = d8 - d9
	goto w
k:
	if P < 0 {
		goto U
	}
	g = P
	goto a
W:
	d6 = m.Env.PyObject_RichCompare(m, d, f, int32(3))
	a = m.M
	d7 = Fn11503(m, d6)
	a = m.M
	P = d7
	goto k
a0:
	if d == f {
		g = 0
		goto a
	}
	cl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dW = m.G12
	if cl != dW {
		goto a4
	}
	W = *(*float64)(unsafe.Add(a, uint32(d)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(aM) {
		goto a5
	}
	cm = 1
	dX = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if base.F64_ne(W, base.F64_convert_i32_s(dX*(cm-aM&3))) != 0 {
		g = cm
		goto a
	}
	g = 0
	goto a
a4:
	d3 = m.G11
	if cl != d3 {
		goto W
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ah != aP {
		goto a6
	}
	O = int32(uint32(ah) >> 3)
a7:
	cv = 0
	if O == cv {
		g = cv
		goto a
	}
	if O == 1 {
		goto a3
	}
	cw = O<<2 + 8
	aQ = d + cw
	aR = O
	aS = f + cw
a8:
	d4 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	d5 = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = d4 - d5
	if uint32(aR) < 2 {
		aU = aT
		goto w
	}
	cx = -4
	if aT == 0 {
		aQ = aQ + cx
		aR = aR + -1
		aS = aS + cx
		goto a8
	}
	aU = aT
	goto w
a5:
	aN = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(W)<<1) {
		g = aN
		goto a
	}
	cn = aM & 3
	if base.F64_ge(W, float64(0)) == 0 {
		goto a9
	}
	aO = 1
	if uint32(aO) < uint32(cn) {
		g = aO
		goto a
	}
	if base.F64_lt(W, float64(1.073741824e+09)) != 0 {
		g = aO
		goto a
	}
ba:
	n = m.Env.PyObject_RichCompare(m, d, f, int32(3))
	a = m.M
	if n == 0 {
		goto U
	}
	dY = m.G33
	if n == dY {
		goto Z
	}
	dZ = m.G34
	if n == dZ {
		goto Z
	}
	d0 = m.G5
	if n != d0 {
		goto bb
	}
Z:
	d1 = m.G33
	ag = base.B2i32(n == d1)
bc:
	co = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < co {
		P = ag
		goto k
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cp
	if cp != 0 {
		P = ag
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	P = ag
	goto k
a9:
	if cn == 0 {
		g = aN
		goto a
	}
	if base.F64_gt(W, float64(-1.073741824e+09)) != 0 {
		g = aN
		goto a
	}
	goto ba
bb:
	d2 = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	ag = d2
	goto bc
a6:
	cq = 3
	cr = ah & cq
	if cr != aP&cq {
		g = 1
		goto a
	}
	cs = 1
	ct = 3
	cu = int32(uint32(ah) >> (uint(ct) % 32))
	if base.B2i32(cu-int32(uint32(aP)>>(uint(ct)%32)) != 0)&base.B2i32(cr != cs) != 0 {
		g = cs
		goto a
	}
	O = cu
	goto a7
a1:
	aV = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cA = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cA {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = cA + 1
bd:
	cB = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < cB {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = cB + 1
be:
	cC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cC {
		goto aa
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cD
	if cD != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aa:
	cE = b + 128
	R = aV
	aX = aW
	cF = 4
	goto a2
aX:
	cM = cL + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = cM
	ak = d
	a0 = cM
	a1 = i
	al = i
	goto aJ
aK:
	cY = 99017
	goto aL
}
func Fn11794(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bl, dQ, b, dR, aE, aF, bm, dS, dT, D, ad, dU, dV, dW, ae, bn int32
	var o, bo, S, dX, aG, E, dY, bp, aH, af, dZ, d0, d1, bq, br, bs int32
	var aI, bt, d2, aJ, q, r, bu, d3, d4, bv, bw, ag, bx, d5, by, ah int32
	var bz, bA, T, d6, d7, d8, d9, aK, bB, bC, bD, ea, eb, ec, ai, bE int32
	var aj, bF, h, ed, aL, F, aM, bG, ee, ef, bH, bI, bJ, J, d, bK int32
	var eg, eh, aN, bL, ei, ej, ak, ek, bM, el, bN, em, c, en, al, bO int32
	var aO, eo, ep, bP, eq, bQ, er, bR, es, et, s, U, eu, bS, ev, bT int32
	var ew, ex, am, aP, ey, ez, eA, eB, aQ, aR, e, bU, bV, bW, eC, eD int32
	var bX, bY, an, bZ, eE, b0, aS, b1, b2, V, eF, eG, eH, eI, aT, b3 int32
	var b4, b5, eJ, eK, eL, W, b6, aU, b7, aV, b8, b9, i, ca, cb, aW int32
	var eM, aX, K, cc, cd, ce, cf, cg, ch, eN, ci, cj, eO, eP, eQ, ck int32
	var eR, eS, cl, cm, ao, cn, co, cp, eT, eU, aY, cq, eV, eW, cr, g int32
	var t, eX, eY, G, l, cs, ct, cu, eZ, e0, e1, e2, cv, cw, cx, e3 int32
	var e4, L, cy, aZ, a0, cz, cA, cB, cC, ap, a1, cD, cE, a2, cF, cG int32
	var cH, a3, a4, X, Y, a5, cI, N, O, P, Q, cJ, aq, cK, cL, cM int32
	var cN, cO, cP, cQ, cR, cS, a6, e5, cT, cU, e6, e7, e8, cV, H, R int32
	var ar, as, at, au, cW, cX, a7, a8, cY, cZ, c0, c1, c2, c3, u, v int32
	var w, x, p, j, c4, av, c5, c6, c7, aw, c8, c9, a9, da, db, dc int32
	var e9, f, fa, I, fb, n, fc, fd, fe, Z, ba, bb, dd, de, bc, bd int32
	var df, be, ff, bf, dg, fg, dh, bg, di, bh, bi, dj, dk, bj, dl, fh int32
	var k, ax, fi, fj, dm, bk, dn, fk, ay, fl, fm, aa, do, fn, dp, dq int32
	var ab, dr, az, ds, dt, du, dv, dw, dx, aA, dy, dz, aB, dA, dB, aC int32
	var dC, dD, dE, y, z, A, B, C, dF, dG, dH, dI, dJ, dK, dL, dM int32
	var aD, dN, dO, dP, ac int32
	var fo int64
	_, _, _, _, _, _, _, _ = dW, d1, d9, ec, eI, eL, eQ, e8
	bl = 0
	dQ = m.G0
	b = dQ - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bl
	dR = m.G1
	fo = *(*int64)(unsafe.Add(a, uint32(dR)+uint32(_consts[290])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fo
	if l3 == bl {
		goto G
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aE < 0 {
		goto c
	}
	if aE == 0 {
		goto G
	}
	switch l2 {
	case 0:
		goto H
	case 1:
		goto af
	default:
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = af + 60998
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = af + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = af + 99017
	dZ = m.G26
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = m.Env.PyErr_Format(m, d0, af+98397, b+96)
	a = m.M
c:
	dP = m.G1
	Fn11639(m, dP+60991, 510, dP+3007)
	a = m.M
	ac = 0
e:
	m.G0 = b + 176
	return ac
I:
	bu = *(*int32)(unsafe.Add(a, uint32(o)+4))
	d3 = m.G16
	if bu == d3 {
		goto ah
	}
	d4 = m.G22
	if bu != d4 {
		goto ai
	}
	bv = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if bv != 2 {
		T = bv
		goto J
	}
	bw = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bx {
		by = bw
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bx + 1
	d5 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	by = d5
aj:
	ah = *(*int32)(unsafe.Add(a, uint32(by)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bz {
		J = ag
		d = ah
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bz + 1
	J = ag
	d = ah
f:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bK
	eg = m.G5
	if J != eg {
		c = J
		goto j
	}
	eh = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[291])))
	bL = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bL {
		ak = aN
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bL + 1
	ei = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[291])))
	ak = ej
ak:
	ek = m.G5
	bM = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < bM {
		c = ak
		goto j
	}
	el = m.G5
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(el))) = bN
	if bN != 0 {
		c = ak
		goto j
	}
	em = m.G5
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
	c = ak
j:
	en = m.G5
	if d != en {
		goto al
	}
	al = 0
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	if bO < 1073741824 {
		cE = al
		a2 = c
		cF = al
		cG = c
		cH = bO
		goto K
	}
	N = al
	O = c
	P = al
	Q = c
L:
	cJ = *(*int32)(unsafe.Add(a, uint32(S)+92))
	aq = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = aJ
	if aq == 0 {
		goto k
	}
	cK = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cK {
		goto k
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cL
	if cL != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
k:
	if q == 0 {
		goto l
	}
	cM = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cM {
		goto l
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cN
	if cN != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	if r == 0 {
		y = N
		z = O
		A = P
		B = d
		C = Q
		goto g
	}
	cO = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cO {
		y = N
		z = O
		A = P
		B = d
		C = Q
		goto g
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cP
	if cP != 0 {
		y = N
		z = O
		A = P
		B = d
		C = Q
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	y = N
	z = O
	A = P
	B = d
	C = Q
g:
	if C == 0 {
		goto m
	}
	dF = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dF {
		goto m
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dG
	if dG != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
m:
	if B == 0 {
		goto n
	}
	dH = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dH {
		goto n
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dI
	if dI != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
n:
	if y == 0 {
		goto o
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dJ {
		goto o
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dK
	if dK != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
o:
	if A == 0 {
		goto p
	}
	dL = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dL {
		goto p
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dM
	if dM != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
p:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aD == 0 {
		ac = z
		goto e
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dN {
		ac = z
		goto e
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dO
	if dO != 0 {
		ac = z
		goto e
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	ac = z
	goto e
am:
	bs = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bs {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bs + 1
an:
	aI = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bt {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bt + 1
ao:
	d2 = m.Env.PyException_GetTraceback(m, E)
	a = m.M
	aJ = E
	q = aI
	r = d2
	goto I
ap:
	if D == 0 {
		goto c
	}
	bq = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bq {
		goto c
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = br
	if br != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto c
q:
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bo
	S = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dX = *(*int32)(unsafe.Add(a, uint32(S)+92))
	aG = dX
aq:
	E = *(*int32)(unsafe.Add(a, uint32(aG)))
	if E == 0 {
		goto ar
	}
	dY = m.G5
	if E != dY {
		goto am
	}
ar:
	bp = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	if bp != 0 {
		aG = bp
		goto aq
	}
	aH = 0
	aJ = aH
	q = aH
	r = aH
	goto I
G:
	if l2 != 1 {
		goto ag
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	bn = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bn {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bn + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ae
	o = ae
	goto q
H:
	dS = m.G1
	dT = Fn11735(m, l3, l1+l2<<2, b+152, b+148, l2, aE, dS+60998)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if dT < 0 {
		goto ap
	}
	if l2 != 0 {
		o = D
		goto q
	}
	if D != 0 {
		o = D
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b+144))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 1
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ad + 60998
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ad + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ad + 99017
	dU = m.G26
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = m.Env.PyErr_Format(m, dV, ad+98397, b+128)
	a = m.M
	goto c
af:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	bm = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bm {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bm + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aF
	goto H
b:
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c4
	av = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if av == c4 {
		goto r
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < c5 {
		goto r
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = c6
	if c6 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
r:
	c7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c7
	aw = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if aw == c7 {
		goto s
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < c8 {
		goto s
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = c9
	if c9 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
s:
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = a9
	if j == a9 {
		goto t
	}
	da = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < da {
		goto t
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = db
	if db != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
t:
	dc = *(*int32)(unsafe.Add(a, uint32(S)+88))
	if dc == 0 {
		f = a9
		goto au
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(dc)+4))
	f = e9
au:
	fa = m.G26
	I = *(*int32)(unsafe.Add(a, uint32(fa)))
	fb = m.G39
	if f == I {
		goto u
	}
	n = *(*int32)(unsafe.Add(a, uint32(fb)))
	if f == n {
		goto u
	}
	fc = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fd = *(*int32)(unsafe.Add(a, uint32(fc)+84))
	if -1 < fd {
		goto M
	}
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if fe&64 == 0 {
		goto M
	}
	if I == 0 {
		goto av
	}
	Z = 1
	if f == I {
		k = Z
		goto a
	}
	if f == n {
		k = Z
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if ba != 0 {
		goto aw
	}
	bb = f
ax:
	if bb == 0 {
		goto ay
	}
	dd = *(*int32)(unsafe.Add(a, uint32(bb)+128))
	if dd != I {
		bb = dd
		goto ax
	}
	k = Z
a:
	ax = k
v:
	dm = ax
az:
	if dm == 0 {
		ab = p
		goto h
	}
u:
	bk = m.G1
	Fn11639(m, bk+60991, p, bk+3007)
	a = m.M
	Fn11640(m, S, b+172, b+164, b+168)
	a = m.M
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dn
	fk = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fk
	ay = 535
	fl = m.G26
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	aa = Fn11643(m, fm, b+156, -2147483647)
	a = m.M
	if aa == dn {
		ab = ay
		goto h
	}
	do = 0
	fn = m.G5
	Fn11684(m, aa, do, do, fn)
	a = m.M
	dp = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dp {
		ab = ay
		goto h
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dq
	if dq != 0 {
		ab = ay
		goto h
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	ab = ay
h:
	dr = *(*int32)(unsafe.Add(a, uint32(S)+92))
	az = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = aJ
	if az == 0 {
		goto w
	}
	ds = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ds {
		goto w
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dt
	if dt != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
w:
	if q == 0 {
		goto x
	}
	du = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < du {
		goto x
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dv
	if dv != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
x:
	if r == 0 {
		goto y
	}
	dw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dw {
		goto y
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dx
	if dx != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
y:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if aA == 0 {
		goto z
	}
	dy = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dy {
		goto z
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dz
	if dz != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
z:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if aB == 0 {
		goto A
	}
	dA = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dA {
		goto A
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dB
	if dB != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
A:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if aC == 0 {
		goto B
	}
	dC = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dC {
		goto B
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dD
	if dD != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
B:
	dE = m.G1
	Fn11639(m, dE+60991, ab, dE+3007)
	a = m.M
	y = u
	z = 0
	A = v
	B = w
	C = x
	goto g
N:
	c3 = 0
	u = cZ
	v = c3
	w = c0
	x = c1
	p = c2
	j = c3
	goto b
C:
	cY = 0
	cZ = cY
	c0 = cY
	c1 = a7
	c2 = a8
	goto N
i:
	cW = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cW {
		goto O
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cX
	if cX != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
O:
	u = au
	v = 0
	w = at
	x = ar
	p = as
	j = 0
	goto b
P:
	cR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cR {
		goto Q
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cS
	if cS != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Q:
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = a6
	e5 = Fn11646(m)
	a = m.M
	if e5 != 0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cQ
	cT = m.G1
	if F != 0 {
		goto aB
	}
	cU = 26280
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cT + cU
	e6 = m.G39
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	e8 = m.Env.PyErr_Format(m, e7, cT+49410, b+80)
	a = m.M
aA:
	cV = 519
	H = 0
	if F == H {
		u = H
		v = H
		w = H
		x = a6
		p = cV
		j = H
		goto b
	}
	R = F
	ar = a6
	as = cV
	at = H
	au = H
	goto i
aD:
	ed = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(ed)+112))
	F = m.T0[aL].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = F
	if F != 0 {
		goto aE
	}
	cQ = 0
	goto P
R:
	a7 = 0
	a8 = 519
	goto C
ai:
	h = m.Env.PyObject_GetIter(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = h
	if h != 0 {
		goto aD
	}
	goto R
aF:
	ai = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bE = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bE {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bE + 1
aG:
	aj = *(*int32)(unsafe.Add(a, uint32(o)+20))
	bF = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bF {
		J = ai
		d = aj
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bF + 1
	J = ai
	d = aj
	goto f
J:
	if T < 3 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	d6 = m.G1
	d7 = m.G39
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = m.Env.PyErr_Format(m, d8, d6+98481, b+48)
	a = m.M
	goto R
ah:
	bA = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if bA == 2 {
		goto aF
	}
	T = bA
	goto J
aH:
	aK = 0
	bB = 519
	if T < aK {
		a7 = aK
		a8 = bB
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	bC = m.G1
	if T == 1 {
		goto aI
	}
	bD = 26280
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bC + bD
	ea = m.G39
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = m.Env.PyErr_Format(m, eb, bC+49410, b+64)
	a = m.M
	a7 = aK
	a8 = bB
	goto C
aI:
	bD = 99017
	goto aJ
aE:
	aM = m.T0[aL].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aM
	if aM == 0 {
		cQ = 1
		goto P
	}
	bG = 0
	ee = m.T0[aL].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	ef = Fn11647(m, ee, 2)
	a = m.M
	if !(bG <= ef) {
		bH = 0
		R = F
		ar = bG
		as = 519
		at = bH
		au = bH
		goto i
	}
	bI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bI {
		goto S
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bJ
	if bJ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	J = F
	d = aM
	goto f
D:
	cI = 0
	u = cI
	v = aO
	w = d
	x = c
	p = a5
	j = cI
	goto b
d:
	cZ = X
	c0 = d
	c1 = c
	c2 = Y
	goto N
E:
	R = e
	ar = c
	as = a3
	at = d
	au = a4
	goto i
K:
	*(*int32)(unsafe.Add(a, uint32(a2))) = cH + 1
	N = cE
	O = a2
	P = cF
	Q = cG
	goto L
al:
	aO = 0
	eo = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[293])))
	bP = m.Env.PySequence_Contains(m, c, ep)
	a = m.M
	if !(aO <= bP) {
		a5 = 526
		goto D
	}
	if bP != 1 {
		goto aK
	}
	eq = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[294])))
	er = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(er)+72))
	if bR == 0 {
		goto aL
	}
	es = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, c, bQ)
	a = m.M
	s = es
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = s
	U = 527
	if s == 0 {
		a5 = U
		goto D
	}
	eu = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[295])))
	ev = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(ev)+64))
	if bT == 0 {
		goto aN
	}
	ew = m.G1
	ex = m.Env.Py_EnterRecursiveCall(m, ew+12836)
	a = m.M
	if ex != 0 {
		a5 = U
		goto D
	}
	am = 0
	aP = m.T0[bT].(func(*base.Module, int32, int32, int32) int32)(m, s, bS, am)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aP == am {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aP
	e = aP
aP:
	bU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bU {
		goto T
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bV
	if bV != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	bW = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eC = m.G16
	if bW == eC {
		goto aQ
	}
	eD = m.G22
	if bW != eD {
		goto aR
	}
	bX = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bX != 2 {
		V = bX
		goto U
	}
	bY = *(*int32)(unsafe.Add(a, uint32(e)+12))
	an = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bZ {
		b0 = bY
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bZ + 1
	eE = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b0 = eE
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = an
	aS = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < b1 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = b1 + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aS
	aV = an
V:
	b8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b8 {
		goto W
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b9
	if b9 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	ao = aV
F:
	cn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cn {
		goto X
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = co
	if co != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
X:
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cp
	eT = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cp
	g = eT
	t = ao
aU:
	eX = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[296])))
	G = m.Env.PyNumber_Add(m, t, eY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = G
	if G != 0 {
		goto aV
	}
	u = g
	v = aO
	w = d
	x = t
	p = 530
	j = 0
	goto b
aK:
	eU = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[297])))
	cq = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cq {
		cr = aY
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = cq + 1
	eV = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[297])))
	cr = eW
aW:
	g = cr
	t = c
	goto aU
aL:
	et = m.Env.PyObject_GetAttr(m, c, bQ)
	a = m.M
	s = et
	goto aM
aN:
	aQ = 0
	aR = m.Env.PyObject_Call(m, s, bS, aQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aR
	if aR == aQ {
		X = aQ
		Y = U
		goto d
	}
	e = aR
	goto aP
aO:
	ey = m.Env.PyErr_Occurred(m)
	a = m.M
	if ey != 0 {
		X = am
		Y = U
		goto d
	}
	ez = m.G1
	eA = m.G28
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	m.Env.PyErr_SetString(m, eB, ez+47128)
	a = m.M
	X = am
	Y = U
	goto d
aX:
	ca = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ca {
		goto Y
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cb
	if cb != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Y:
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aW
	eM = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(eM)+112))
	K = m.T0[aX].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = K
	if K == aW {
		cd = aW
		goto aY
	}
	cc = m.T0[aX].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cc
	if cc != 0 {
		goto aZ
	}
	cd = 1
aY:
	ce = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ce {
		goto Z
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cf
	if cf != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Z:
	cg = 527
	ch = 0
	eN = Fn11646(m)
	a = m.M
	if eN != 0 {
		X = ch
		Y = cg
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cd
	ci = m.G1
	if K != 0 {
		goto a0
	}
	cj = 26280
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ci + cj
	eO = m.G39
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = m.Env.PyErr_Format(m, eP, ci+49410, b+32)
	a = m.M
	X = ch
	Y = cg
	goto d
aa:
	a3 = 527
	a4 = 0
	goto E
aR:
	i = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if i != 0 {
		goto aX
	}
	goto aa
a2:
	W = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = W
	b6 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b6 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = b6 + 1
a3:
	aU = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aU
	b7 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < b7 {
		aV = W
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = b7 + 1
	aV = W
	goto V
U:
	if V < 3 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	eF = m.G1
	eG = m.G39
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = m.Env.PyErr_Format(m, eH, eF+98481, b)
	a = m.M
	goto aa
aQ:
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if b2 == 2 {
		goto a2
	}
	V = b2
	goto U
a4:
	aT = 0
	b3 = 527
	if V < aT {
		a3 = b3
		a4 = aT
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = V
	b4 = m.G1
	if V == 1 {
		goto a5
	}
	b5 = 26280
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b4 + b5
	eJ = m.G39
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = m.Env.PyErr_Format(m, eK, b4+49410, b+16)
	a = m.M
	a3 = b3
	a4 = aT
	goto E
a5:
	b5 = 99017
	goto a6
aZ:
	ck = 0
	eR = m.T0[aX].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	eS = Fn11647(m, eR, 2)
	a = m.M
	if ck <= eS {
		goto a7
	}
	u = ck
	v = 0
	w = d
	x = c
	p = 527
	j = i
	goto b
a0:
	cj = 99017
	goto a1
a7:
	cl = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cl {
		ao = K
		goto F
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cm
	if cm != 0 {
		ao = K
		goto F
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	ao = K
	goto F
aV:
	l = Fn11768(m, G, d, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = l
	if l == 0 {
		R = G
		ar = t
		as = 530
		at = d
		au = g
		goto i
	}
	cs = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cs {
		goto ab
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ct
	if ct != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ab:
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cu
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cu
	eZ = m.G33
	if g == eZ {
		goto ac
	}
	e0 = m.G34
	if g == e0 {
		goto ac
	}
	e1 = m.G5
	if g != e1 {
		goto a8
	}
ac:
	e2 = m.G33
	cx = base.B2i32(g == e2)
a9:
	if cx != 0 {
		goto ba
	}
	ap = l
	a1 = l
bb:
	cD = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741824 <= cD {
		N = g
		O = ap
		P = a1
		Q = t
		goto L
	}
	cE = g
	a2 = ap
	cF = a1
	cG = t
	cH = cD
	goto K
a8:
	cv = 0
	cw = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if cv <= cw {
		cx = cw
		goto a9
	}
	u = g
	v = l
	w = d
	x = t
	p = 531
	j = cv
	goto b
ba:
	e3 = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[293])))
	L = m.Env.PyNumber_Add(m, e4, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = L
	cy = 532
	aZ = 0
	if L == aZ {
		u = g
		v = l
		w = d
		x = t
		p = cy
		j = aZ
		goto b
	}
	a0 = Fn11768(m, l, L, 1)
	a = m.M
	if a0 == 0 {
		u = g
		v = l
		w = d
		x = t
		p = cy
		j = aZ
		goto b
	}
	cz = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cz {
		goto ad
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cA
	if cA != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	cB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cB {
		goto ae
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cC
	if cC != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	ap = a0
	a1 = a0
	goto bb
aB:
	cU = 99017
	goto aC
M:
	fi = m.Env.PyErr_GivenExceptionMatches(m, f, I)
	a = m.M
	if fi != 0 {
		goto u
	}
	fj = m.Env.PyErr_GivenExceptionMatches(m, f, n)
	a = m.M
	dm = fj
	goto az
av:
	dh = 1
	if f == n {
		k = dh
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if bg == 0 {
		goto bc
	}
	di = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	if 1 <= di {
		goto bd
	}
	ax = 0
	goto v
ay:
	ff = m.G30
	if I == ff {
		k = Z
		goto a
	}
	bf = f
be:
	if bf == 0 {
		goto bf
	}
	dg = *(*int32)(unsafe.Add(a, uint32(bf)+128))
	if dg != n {
		bf = dg
		goto be
	}
	k = Z
	goto a
aw:
	de = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	if !(1 <= de) {
		ax = 0
		goto v
	}
	bc = ba + 16
	bd = de + -1
bg:
	df = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = base.B2i32(df == I) | base.B2i32(df == n)
	if be != 0 {
		k = be
		goto a
	}
	if bd != 0 {
		bc = bc + 4
		bd = bd + -1
		goto bg
	}
	k = be
	goto a
bf:
	fg = m.G30
	ax = base.B2i32(n == fg)
	goto v
bc:
	bj = f
bh:
	if bj == 0 {
		goto bi
	}
	dl = *(*int32)(unsafe.Add(a, uint32(bj)+128))
	if dl != n {
		bj = dl
		goto bh
	}
	k = dh
	goto a
bd:
	bh = bg + 16
	bi = di + -1
bj:
	dj = *(*int32)(unsafe.Add(a, uint32(bh)))
	dk = base.B2i32(dj == n)
	if dj == n {
		k = dk
		goto a
	}
	if bi != 0 {
		bh = bh + 4
		bi = bi + -1
		goto bj
	}
	k = dk
	goto a
bi:
	fh = m.G30
	k = base.B2i32(n == fh)
	goto a
}
func Fn11974(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a4, dF, c, dG, aF, aG, a5, dH, dI, J, aH, a6, aI, a7, K, dJ int32
	var a8, a9, dK, dL, dM, ba, bb, aJ, bc, aK, aq, U, f, bd, be, bf int32
	var dN, dO, dP, dQ, dR, bg, dS, aL, dT, V, bh, dU, bi, bj, dV, dW int32
	var dX, aM, dY, aN, W, bk, dZ, d0, bl, d1, aO, d2, X, bm, bn, d3 int32
	var d4, d5, bo, t, d6, d7, aP, aQ, bp, bq, br, bs, L, Y, bt, bu int32
	var bv, h, bw, bx, by, bz, bA, aR, d8, d9, ar, bB, bC, bD, bE, ea int32
	var bF, eb, as, ec, q, bG, bH, ed, ee, ef, eg, eh, bI, aS, ei, bJ int32
	var ej, bK, ek, bL, bM, el, em, en, bN, u, w, at, bO, bP, bQ, bR int32
	var bS, bT, bU, bV, bW, au, bX, bY, aT, aU, bZ, eo, aV, ep, Z, b0 int32
	var b1, eq, er, es, b2, b, d, av, et, eu, g, b3, ev, ew, b4, b5 int32
	var b6, aw, ex, b7, b8, aW, i, ax, e, r, ey, ez, b9, eA, aX, ca int32
	var aY, cb, aZ, cc, a0, cd, ce, eB, eC, eD, cf, cg, eE, ch, eF, ci int32
	var eG, eH, E, cj, ck, eI, eJ, eK, cl, cm, eL, cn, eM, co, eN, eO int32
	var F, cp, cq, eP, eQ, eR, cr, cs, eS, ct, eT, cu, eU, eV, G, cv int32
	var N, cw, cx, cy, eW, eX, eY, cz, cA, eZ, cB, e0, cC, e1, e2, H int32
	var cD, O, cE, cF, cG, cH, e3, e4, e5, cI, cJ, cK, e6, e7, e8, cL int32
	var cM, cN, o, aa, cO, cP, e9, cQ, fa, cR, fb, fc, p, a1, a2, cS int32
	var fd, fe, s, cT, a3, cU, cV, cW, ff, fg, fh, fi, cX, cY, cZ, c0 int32
	var c1, fj, fk, ay, c2, c3, c4, c5, j, k, l, n, c6, c7, c8, c9 int32
	var da, db, dc, dd, de, df, dg, dh, di, dj, dk, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, al, am, dl, dm, az, aA, aB, aC, aD, dn, x int32
	var y, z, A, B, do, dp, dq, dr, ds, P, Q, R, S, an, T, dt int32
	var du, dv, dw, dx, dy, C, dz, D, v, I, dA, dB, aE, dC, dD, dE int32
	var ao, ap int32
	var fl int64
	_ = dM
	a4 = 0
	dF = m.G0
	c = dF - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = a4
	dG = m.G1
	fl = *(*int64)(unsafe.Add(a, uint32(dG)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = fl
	if l3 == a4 {
		goto t
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aF <= -1 {
		goto e
	}
	if aF == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto ai
	default:
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = K + 10947
	dJ = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dJ
	if -1 < l2 {
		goto ak
	}
	a8 = K + 7679
al:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = a8
	if -1 < l2 {
		goto am
	}
	a9 = K + 26280
an:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a9
	dK = m.G26
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = m.Env.PyErr_Format(m, dL, K+98397, c)
	a = m.M
e:
	dE = m.G1
	Fn11824(m, dE+10578, 413, dE+2174)
	a = m.M
	ao = 0
	ap = c
f:
	m.G0 = ap + 32
	return ao
v:
	bd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bd {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bd + 1
ao:
	be = 0
	bf = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[299])))
	dO = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[300])))
	dP = m.G33
	dQ = m.Env.PyDict_SetItem(m, dN, dO, dP)
	a = m.M
	if be <= dQ {
		goto ap
	}
	C = 416
b:
	dz = m.G1
	Fn11824(m, dz+10578, C, dz+2174)
	a = m.M
	D = be
	v = c
	I = f
g:
	dA = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dA {
		goto w
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dB
	if dB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
w:
	aE = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if aE == 0 {
		ao = D
		ap = v
		goto f
	}
	dC = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dC {
		ao = D
		ap = v
		goto f
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dD
	if dD != 0 {
		ao = D
		ap = v
		goto f
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	ao = D
	ap = v
	goto f
h:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = U
	f = U
	goto v
n:
	*(*int32)(unsafe.Add(a, uint32(aq))) = aK + 1
	U = aq
	goto h
aq:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bc = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741824 <= bc {
		U = aJ
		goto h
	}
	aK = bc
	aq = aJ
	goto n
ar:
	if J == 0 {
		goto e
	}
	ba = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ba {
		goto e
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bb
	if bb != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto e
t:
	switch l2 {
	case 0:
		goto as
	case 1:
		goto aq
	default:
		goto aj
	}
u:
	dH = m.G1
	dI = Fn11928(m, l3, l1+l2<<2, c+24, c+20, l2, aF, dH+10947)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if dI < 0 {
		goto ar
	}
	if J != 0 {
		f = J
		goto v
	}
	aH = m.G5
	a6 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if a6 < 1073741824 {
		aK = a6
		aq = aH
		goto n
	}
	U = aH
	goto h
ai:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	a5 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < a5 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = a5 + 1
at:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aG
	goto u
as:
	aI = m.G5
	a7 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if a7 < 1073741824 {
		aK = a7
		aq = aI
		goto n
	}
	U = aI
	goto h
ak:
	a8 = K + 7019
	goto al
am:
	a9 = K + 99017
	goto an
ap:
	dR = m.G5
	if f == dR {
		goto i
	}
	bg = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[299])))
	aL = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[301])))
	dT = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, dS, aL, dT)
	a = m.M
	if V == 0 {
		goto au
	}
	bh = *(*int32)(unsafe.Add(a, uint32(V)))
	if bh < 1073741824 {
		goto av
	}
	dU = m.G5
	if V == dU {
		goto i
	}
x:
	bZ = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[299])))
	aV = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[301])))
	ep = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, eo, aV, ep)
	a = m.M
	if Z == 0 {
		goto aw
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b0 {
		b = Z
		d = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = b0 + 1
	b = Z
	d = f
d:
	av = 0
	et = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[302])))
	g = Fn11820(m, eu, av, av)
	a = m.M
	if g != 0 {
		goto ax
	}
	x = 0
	y = av
	z = 431
	A = b
	B = d
c:
	do = m.G1
	Fn11824(m, do+10578, z, do+2174)
	a = m.M
	dp = x
	dq = y
	dr = A
	ds = B
ay:
	P = dp
	Q = dq
	R = 0
	S = c
	an = dr
	T = ds
y:
	dt = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dt {
		goto z
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = du
	if du != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
z:
	if P == 0 {
		goto o
	}
	dv = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dv {
		goto o
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dw
	if dw != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
o:
	if Q == 0 {
		D = R
		v = S
		I = T
		goto g
	}
	dx = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dx {
		D = R
		v = S
		I = T
		goto g
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dy
	if dy != 0 {
		D = R
		v = S
		I = T
		goto g
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	D = R
	v = S
	I = T
	goto g
j:
	dn = m.G1
	Fn11824(m, dn+10578, aD, dn+2174)
	a = m.M
	dp = az
	dq = aA
	dr = aB
	ds = aC
	goto ay
p:
	dl = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dl {
		az = ah
		aA = ai
		aB = aj
		aC = ak
		aD = am
		goto j
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dm
	if dm != 0 {
		az = ah
		aA = ai
		aB = aj
		aC = ak
		aD = am
		goto j
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	az = ah
	aA = ai
	aB = aj
	aC = ak
	aD = am
	goto j
k:
	if af == 0 {
		az = ab
		aA = ac
		aB = ad
		aC = ae
		aD = ag
		goto j
	}
	ah = ab
	ai = ac
	aj = ad
	ak = ae
	al = af
	am = ag
	goto p
A:
	ab = di
	ac = df
	ad = dg
	ae = dh
	af = dj
	ag = dk
	goto k
B:
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
	df = c8
	dg = da
	dh = db
	di = dc
	dj = dd
	dk = de
	goto A
i:
	bl = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[299])))
	aO = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[303])))
	d2 = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, d1, aO, d2)
	a = m.M
	if X == 0 {
		goto az
	}
	bm = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bm {
		t = X
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bm + 1
	t = X
C:
	d6 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	d7 = m.G32
	if d6 == d7 {
		goto aA
	}
	L = 0
	Y = t
	bt = c + 28
	bu = -2147483648
aB:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bv
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = L
	h = Fn11834(m, Y, bt, bu)
	a = m.M
	if L == bv {
		goto q
	}
	bw = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bw {
		goto q
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bx
	if bx != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
q:
	by = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < by {
		goto D
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bz
	if bz != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
D:
	if h != 0 {
		goto aC
	}
	C = 419
	goto b
E:
	if 1073741823 < aN {
		goto F
	}
	bk = aN + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bk
	if bk != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	dZ = m.G5
	if W != dZ {
		goto x
	}
	goto i
au:
	bj = m.Env.PyErr_Occurred(m)
	a = m.M
	if bj == 0 {
		goto G
	}
	dV = m.G8
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = m.Env.PyErr_GivenExceptionMatches(m, bj, dW)
	a = m.M
	if dX != 0 {
		goto aD
	}
	C = 418
	goto b
av:
	bi = bh + 1
	*(*int32)(unsafe.Add(a, uint32(V))) = bi
	aN = bi
	W = V
	goto E
G:
	aM = Fn11841(m, aL)
	a = m.M
	if aM != 0 {
		goto aE
	}
	C = 418
	goto b
aD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto G
aE:
	dY = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = dY
	W = aM
	goto E
F:
	d0 = m.G5
	if W != d0 {
		goto x
	}
	goto i
az:
	bn = m.Env.PyErr_Occurred(m)
	a = m.M
	if bn == 0 {
		goto H
	}
	d3 = m.G8
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = m.Env.PyErr_GivenExceptionMatches(m, bn, d4)
	a = m.M
	if d5 != 0 {
		goto aF
	}
	C = 419
	goto b
H:
	bo = Fn11841(m, aO)
	a = m.M
	if bo != 0 {
		t = bo
		goto C
	}
	C = 419
	goto b
aF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto H
aA:
	aP = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bp {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bp + 1
aG:
	bq = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bq {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bq + 1
aH:
	br = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < br {
		goto I
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bs
	if bs != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
I:
	L = aQ
	Y = aP
	bt = c + 24
	bu = 1
	goto aB
aC:
	bA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bA {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bA + 1
aI:
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aR
	d8 = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = h
	ar = m.Env.PyObject_VectorcallMethod(m, d9, c+24, int32(-2147483647), aR)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bB {
		goto J
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bC
	if bC != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
J:
	if ar != 0 {
		goto aJ
	}
	aT = 421
	aU = f
K:
	x = aR
	y = 0
	z = aT
	A = h
	B = aU
	goto c
aJ:
	bD = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bD {
		goto L
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = bE
	if bE != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
L:
	ea = m.G5
	bF = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[299])))
	as = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[305])))
	ec = *(*int32)(unsafe.Add(a, uint32(as)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, eb, as, ec)
	a = m.M
	if f != ea {
		goto aK
	}
	if q == 0 {
		goto aL
	}
	bG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bG {
		aS = q
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bG + 1
	aS = q
M:
	ei = m.G5
	bJ = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < bJ {
		goto N
	}
	ej = m.G5
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(ej))) = bK
	if bK != 0 {
		goto N
	}
	ek = m.G5
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
N:
	b = h
	d = aS
	goto d
O:
	aT = 424
	aU = bY
	goto K
aK:
	if q == 0 {
		goto aM
	}
	bL = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bL {
		u = q
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bL + 1
	u = q
P:
	w = m.Env.PySequence_List(m, f)
	a = m.M
	if w == 0 {
		goto Q
	}
	at = m.Env.PyNumber_Add(m, u, w)
	a = m.M
	if at == 0 {
		goto Q
	}
	bO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bO {
		goto R
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bP
	if bP != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
R:
	bQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bQ {
		goto S
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bR
	if bR != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
S:
	bS = *(*int32)(unsafe.Add(a, uint32(f)))
	if bS <= 1073741823 {
		goto aN
	}
	b = h
	d = at
	goto d
aL:
	bH = m.Env.PyErr_Occurred(m)
	a = m.M
	if bH == 0 {
		goto aO
	}
	ed = m.G8
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = m.G5
	eg = m.Env.PyErr_GivenExceptionMatches(m, bH, ee)
	a = m.M
	if eg == 0 {
		bY = ef
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aO:
	eh = m.G5
	bI = Fn11841(m, as)
	a = m.M
	if bI == 0 {
		bY = eh
		goto O
	}
	aS = bI
	goto M
T:
	aT = 426
	aU = f
	goto K
aM:
	bM = m.Env.PyErr_Occurred(m)
	a = m.M
	if bM == 0 {
		goto aP
	}
	el = m.G8
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = m.Env.PyErr_GivenExceptionMatches(m, bM, em)
	a = m.M
	if en == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aP:
	bN = Fn11841(m, as)
	a = m.M
	if bN == 0 {
		goto T
	}
	u = bN
	goto P
Q:
	bU = *(*int32)(unsafe.Add(a, uint32(u)))
	if bU <= 1073741823 {
		goto aQ
	}
	bV = 0
	ab = bV
	ac = bV
	ad = h
	ae = f
	af = w
	ag = 426
	goto k
aN:
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bT
	if bT != 0 {
		b = h
		d = at
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	b = h
	d = at
	goto d
aQ:
	bW = bU + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bW
	au = 0
	bX = 426
	if bW != 0 {
		ab = au
		ac = au
		ad = h
		ae = f
		af = w
		ag = bX
		goto k
	}
	c8 = au
	c9 = u
	da = h
	db = f
	dc = au
	dd = w
	de = bX
	goto B
aw:
	b1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b1 == 0 {
		goto U
	}
	eq = m.G8
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = m.Env.PyErr_GivenExceptionMatches(m, b1, er)
	a = m.M
	if es != 0 {
		goto aR
	}
	C = 428
	goto b
U:
	b2 = Fn11841(m, aV)
	a = m.M
	if b2 != 0 {
		b = b2
		d = f
		goto d
	}
	C = 428
	goto b
aR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto U
ax:
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ev = m.G22
	if b3 == ev {
		goto aS
	}
	ew = m.G16
	if b3 != ew {
		goto aT
	}
aS:
	b4 = 0
	b5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b5 {
		aW = b4
		i = d
		ax = b4
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b5 + 1
	b6 = 0
	aW = b6
	i = d
	ax = b6
V:
	e = 0
	r = aW
l:
	if ax != 0 {
		goto aU
	}
	ey = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ez = m.G22
	b9 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ey != ez {
		goto aV
	}
	if b9 <= r {
		goto m
	}
	eA = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(eA+r<<2)))
	ca = *(*int32)(unsafe.Add(a, uint32(aX)))
	if ca < 1073741824 {
		aZ = aX
		cc = ca
		goto W
	}
	a0 = aX
X:
	o = a0
	aa = r + 1
aW:
	if e == 0 {
		goto r
	}
	cO = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cO {
		goto r
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cP
	if cP != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	e9 = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[306])))
	fa = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(fa)+72))
	if cR == 0 {
		goto aX
	}
	fb = m.T0[cR].(func(*base.Module, int32, int32) int32)(m, g, cQ)
	a = m.M
	p = fb
aY:
	a1 = 0
	a2 = 434
	if p != 0 {
		goto aZ
	}
	j = o
	k = i
	l = a1
	n = a2
a:
	c6 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c6 {
		df = j
		dg = b
		dh = d
		di = g
		dj = l
		dk = n
		goto A
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c7
	if c7 != 0 {
		ab = g
		ac = j
		ad = b
		ae = d
		af = l
		ag = n
		goto k
	}
	c8 = j
	c9 = k
	da = b
	db = d
	dc = g
	dd = l
	de = n
	goto B
aT:
	aw = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if aw == 0 {
		x = g
		y = av
		z = 433
		A = b
		B = d
		goto c
	}
	ex = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(ex)+112))
	if b7 != 0 {
		aW = -1
		i = aw
		ax = b7
		goto V
	}
	b8 = 0
	j = b8
	k = aw
	l = b8
	n = 433
	goto a
m:
	cf = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cf {
		goto Y
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cg
	if cg != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Y:
	eE = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[307])))
	eF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(eF)+72))
	if ci == 0 {
		goto a0
	}
	eG = m.T0[ci].(func(*base.Module, int32, int32) int32)(m, b, ch)
	a = m.M
	E = eG
a1:
	if E != 0 {
		goto a2
	}
	x = g
	y = e
	z = 436
	A = b
	B = d
	goto c
aU:
	cd = m.T0[ax].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if cd != 0 {
		o = cd
		aa = r
		goto aW
	}
	ce = m.Env.PyErr_Occurred(m)
	a = m.M
	if ce == 0 {
		goto m
	}
	eB = m.G37
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = Fn11862(m, ce, eC)
	a = m.M
	if eD != 0 {
		goto a3
	}
	j = e
	k = i
	l = 0
	n = 433
	goto a
W:
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cc + 1
	a0 = aZ
	goto X
aV:
	if b9 <= r {
		goto m
	}
	aY = *(*int32)(unsafe.Add(a, uint32(i+16+r<<2)))
	cb = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cb {
		a0 = aY
		goto X
	}
	aZ = aY
	cc = cb
	goto W
a3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
a0:
	eH = m.Env.PyObject_GetAttr(m, b, ch)
	a = m.M
	E = eH
	goto a1
a2:
	cj = 0
	ck = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[299])))
	eJ = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[307])))
	eK = m.Env.PyDict_SetItem(m, eI, eJ, E)
	a = m.M
	if !(cj <= eK) {
		j = e
		k = E
		l = cj
		n = 436
		goto a
	}
	cl = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cl {
		goto Z
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cm
	if cm != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
Z:
	eL = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[308])))
	eM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	co = *(*int32)(unsafe.Add(a, uint32(eM)+72))
	if co == 0 {
		goto a4
	}
	eN = m.T0[co].(func(*base.Module, int32, int32) int32)(m, b, cn)
	a = m.M
	F = eN
a5:
	if F != 0 {
		goto a6
	}
	x = g
	y = e
	z = 437
	A = b
	B = d
	goto c
a4:
	eO = m.Env.PyObject_GetAttr(m, b, cn)
	a = m.M
	F = eO
	goto a5
a6:
	cp = 0
	cq = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[299])))
	eQ = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[308])))
	eR = m.Env.PyDict_SetItem(m, eP, eQ, F)
	a = m.M
	if !(cp <= eR) {
		j = e
		k = F
		l = cp
		n = 437
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cr {
		goto aa
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cs
	if cs != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aa:
	eS = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[309])))
	eT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(eT)+72))
	if cu == 0 {
		goto a7
	}
	eU = m.T0[cu].(func(*base.Module, int32, int32) int32)(m, b, ct)
	a = m.M
	G = eU
a8:
	if G != 0 {
		goto a9
	}
	x = g
	y = e
	z = 438
	A = b
	B = d
	goto c
a7:
	eV = m.Env.PyObject_GetAttr(m, b, ct)
	a = m.M
	G = eV
	goto a8
a9:
	cv = 0
	N = Fn11944(m, G, 1, cv)
	a = m.M
	if N == 0 {
		j = e
		k = G
		l = cv
		n = 438
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cw {
		goto ab
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cx
	if cx != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ab:
	cy = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[299])))
	eX = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[309])))
	eY = m.Env.PyDict_SetItem(m, eW, eX, N)
	a = m.M
	if !(0 <= eY) {
		ah = g
		ai = e
		aj = b
		ak = d
		al = N
		am = 438
		goto p
	}
	cz = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cz {
		goto ac
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cA
	if cA != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ac:
	eZ = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[309])))
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(e0)+72))
	if cC == 0 {
		goto ba
	}
	e1 = m.T0[cC].(func(*base.Module, int32, int32) int32)(m, b, cB)
	a = m.M
	H = e1
bb:
	if H != 0 {
		goto bc
	}
	x = g
	y = e
	z = 439
	A = b
	B = d
	goto c
ba:
	e2 = m.Env.PyObject_GetAttr(m, b, cB)
	a = m.M
	H = e2
	goto bb
bc:
	cD = 0
	O = Fn11944(m, H, cD, cD)
	a = m.M
	if O == 0 {
		ah = g
		ai = e
		aj = b
		ak = d
		al = H
		am = 439
		goto p
	}
	cE = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cE {
		goto ad
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cF
	if cF != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ad:
	cG = 0
	cH = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[299])))
	e4 = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[310])))
	e5 = m.Env.PyDict_SetItem(m, e3, e4, O)
	a = m.M
	if !(cG <= e5) {
		j = e
		k = O
		l = cG
		n = 439
		goto a
	}
	cI = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cI {
		goto ae
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cJ
	if cJ != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ae:
	cK = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[299])))
	e7 = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[301])))
	e8 = m.Env.PyDict_SetItem(m, e6, e7, b)
	a = m.M
	if !(0 <= e8) {
		x = g
		y = e
		z = 441
		A = b
		B = d
		goto c
	}
	cL = m.G5
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	if !(cM <= 1073741823) {
		P = g
		Q = e
		R = cL
		S = c
		an = b
		T = d
		goto y
	}
	cN = m.G5
	*(*int32)(unsafe.Add(a, uint32(cN))) = cM + 1
	P = g
	Q = e
	R = cN
	S = c
	an = b
	T = d
	goto y
aX:
	fc = m.Env.PyObject_GetAttr(m, g, cQ)
	a = m.M
	p = fc
	goto aY
aZ:
	cS = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cS {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = cS + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = o
	fd = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = p
	s = m.Env.PyObject_VectorcallMethod(m, fe, c+24, int32(-2147483646), int32(0))
	a = m.M
	cT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cT {
		goto s
	}
	a3 = cT + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a3
	if a3 != 0 {
		cV = a3
		goto be
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	cU = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cU {
		goto s
	}
	cV = cU
be:
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cW
	if cW != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
s:
	if s == 0 {
		j = o
		k = i
		l = a1
		n = a2
		goto a
	}
	ff = m.G33
	if s == ff {
		goto af
	}
	fg = m.G34
	if s == fg {
		goto af
	}
	fh = m.G5
	if s != fh {
		goto bf
	}
af:
	fi = m.G33
	cY = base.B2i32(s == fi)
bg:
	cZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cZ {
		goto ag
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = c0
	if c0 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ag:
	if cY == 0 {
		e = o
		r = aa
		goto l
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c1 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c1 + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = o
	fj = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = b
	ay = m.Env.PyObject_VectorcallMethod(m, fk, c+24, int32(-2147483646), int32(0))
	a = m.M
	c2 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c2 {
		goto ah
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = c3
	if c3 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
ah:
	if ay != 0 {
		goto bi
	}
	j = o
	k = i
	l = a1
	n = 435
	goto a
bf:
	cX = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if 0 <= cX {
		cY = cX
		goto bg
	}
	j = o
	k = i
	l = s
	n = a2
	goto a
bi:
	c4 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < c4 {
		e = o
		r = aa
		goto l
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = c5
	if c5 != 0 {
		e = o
		r = aa
		goto l
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	e = o
	r = aa
	goto l
}
