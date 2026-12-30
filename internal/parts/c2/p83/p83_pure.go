//go:build !arm64 && !amd64

package p83

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p82"
	"unsafe"
)

func Fn450(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bb, dk, b, dl, aG, aH, bc, aI, dm, dn, p, ao, do, dp, dq, ap int32
	var bd, c, aq, dr, ds, i, dt, aJ, be, du, dv, E, bf, aK, dw, dx int32
	var q, bg, dy, dz, ar, bh, bi, bj, bk, as, at, dA, dB, dC, bl, bm int32
	var bn, bo, bp, r, dD, dE, j, bq, br, dF, dG, dH, dI, bs, bt, N int32
	var bu, bv, bw, bx, au, dJ, dK, av, dL, dM, O, F, by, bz, dN, bA int32
	var dO, bB, dP, dQ, d, bC, bD, dR, aw, f, dS, bE, aL, dT, dU, dV int32
	var dW, P, aM, bF, bG, dX, bH, dY, dZ, d0, d1, d2, bI, d3, bJ, d4 int32
	var Q, bK, d5, bL, R, bM, bN, d6, d7, G, bO, aN, d8, d9, s, bP int32
	var bQ, bR, bS, bT, ea, eb, ec, ed, ee, ef, eg, ax, bU, bV, eh, ei int32
	var ej, ek, bW, bX, bY, el, aO, bZ, em, en, aP, b0, aQ, eo, ep, b1 int32
	var b2, b3, eq, aR, b4, er, es, ay, et, eu, b5, b6, b7, b8, b9, g int32
	var h, ca, ev, ew, H, ex, ey, e, S, cb, cc, cd, ce, ez, aS, eA int32
	var T, cf, cg, eB, eC, eD, ch, k, eE, ci, eF, cj, eG, eH, l, ck int32
	var cl, cm, eI, eJ, aT, aU, cn, co, cp, cq, I, U, cr, cs, ct, V int32
	var cu, cv, cw, cx, eK, eL, W, X, cy, cz, aV, aW, cA, cB, n, az int32
	var aA, t, cC, J, cD, cE, cF, cG, cH, cI, aB, cJ, cK, aX, aY, Y int32
	var aC, Z, aa, ab, ac, ad, cL, cM, cN, cO, cP, aD, cQ, cR, cS, ae int32
	var af, ag, ah, cT, cU, cV, aE, cW, cX, cY, cZ, c0, c1, aZ, a0, a1 int32
	var a2, a3, ai, aj, ak, al, am, c2, a4, a5, c3, K, L, a6, u, v int32
	var w, x, y, c4, a7, a8, a9, ba, z, A, B, C, D, c5, c6, c7 int32
	var c8, c9, da, db, dc, dd, de, df, dg, o, aF, dh, di, dj, an int32
	var eM int64
	_, _, _ = dq, dC, ee
	bb = 0
	dk = m.G0
	b = dk - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bb
	dl = m.G1
	eM = *(*int64)(unsafe.Add(a, uint32(dl)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eM
	if l3 == bb {
		goto x
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aG < 0 {
		goto b
	}
	if aG == 0 {
		goto x
	}
	switch l2 {
	case 0:
		goto y
	case 1:
		goto ac
	default:
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = at + 41868
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = at + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = at + 104795
	dA = m.G13
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = m.Env.PyErr_Format(m, dB, at+104387, b+16)
	a = m.M
b:
	dj = m.G1
	Fn225(m, dj+41831, 522, dj+2828)
	a = m.M
	an = 0
g:
	m.G0 = b + 96
	return an
d:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aF == 0 {
		an = o
		goto g
	}
	dh = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dh {
		an = o
		goto g
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = di
	if di != 0 {
		an = o
		goto g
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	an = o
	goto g
h:
	c5 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c5 {
		goto z
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c6
	if c6 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	if E == 0 {
		goto k
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < c7 {
		goto k
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = c8
	if c8 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
k:
	if A == 0 {
		goto l
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < c9 {
		goto l
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = da
	if da != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
l:
	if D == 0 {
		goto m
	}
	db = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < db {
		goto m
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dc
	if dc != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
m:
	if B == 0 {
		goto n
	}
	dd = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dd {
		goto n
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = de
	if de != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
n:
	if C == 0 {
		o = z
		goto d
	}
	df = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < df {
		o = z
		goto d
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dg
	if dg != 0 {
		o = z
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	o = z
	goto d
o:
	z = 0
	A = a7
	B = a8
	C = a9
	D = ba
	goto h
a:
	c4 = m.G1
	Fn225(m, c4+41831, y, c4+2828)
	a = m.M
	a7 = u
	a8 = v
	a9 = w
	ba = x
	goto o
c:
	a6 = 0
	u = a6
	v = a6
	w = K
	x = a6
	y = L
	goto a
p:
	c3 = 0
	u = d
	v = a4
	w = c3
	x = c3
	y = a5
	goto a
e:
	c2 = m.G1
	Fn225(m, c2+41831, ak, c2+2828)
	a = m.M
	a7 = ai
	a8 = aj
	a9 = al
	ba = am
	goto o
q:
	ai = aZ
	aj = a3
	ak = a0
	al = a1
	am = a2
	goto e
A:
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
	aZ = cX
	a0 = cY
	a1 = cZ
	a2 = c0
	a3 = c1
	goto q
r:
	cT = *(*int32)(unsafe.Add(a, uint32(ae)))
	if cT <= 1073741823 {
		goto ae
	}
	cU = 0
	ai = af
	aj = cU
	ak = ag
	al = cU
	am = ah
	goto e
B:
	ae = s
	af = d
	ag = 535
	ah = G
	goto r
C:
	cQ = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cQ {
		goto D
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = cR
	if cR != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
D:
	cS = m.G1
	Fn225(m, cS+41831, cP, cS+2828)
	a = m.M
	a7 = d
	a8 = g
	a9 = e
	ba = h
	goto o
E:
	cL = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cL {
		goto F
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = cM
	if cM != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
F:
	if Y == 0 {
		aZ = Z
		a0 = aa
		a1 = ab
		a2 = ac
		a3 = ad
		goto q
	}
	cN = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cN {
		aZ = Z
		a0 = aa
		a1 = ab
		a2 = ac
		a3 = ad
		goto q
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cO
	if cO != 0 {
		ai = Z
		aj = ad
		ak = aa
		al = ab
		am = ac
		goto e
	}
	cW = Y
	cX = Z
	cY = aa
	cZ = ab
	c0 = ac
	c1 = ad
	goto A
G:
	bw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bw {
		goto H
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bx
	if bx != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
H:
	if bv != 0 {
		goto af
	}
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = au
	dJ = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dK
	av = 529
	dL = m.G26
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	O = Fn236(m, dM, b+84, -2147483647, au)
	a = m.M
	if O == au {
		K = au
		L = av
		goto c
	}
	F = 0
	Fn273(m, O, F, F, F)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < by {
		K = F
		L = av
		goto c
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bz
	if bz != 0 {
		K = F
		L = av
		goto c
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	K = F
	L = av
	goto c
ag:
	bu = m.G1
	Fn225(m, bu+41831, 524, bu+2828)
	a = m.M
	o = aq
	goto d
ah:
	N = 0
	Y = N
	aC = i
	Z = N
	aa = 527
	ab = N
	ac = N
	ad = N
	goto E
ai:
	bn = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bn {
		goto I
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = bo
	if bo != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
I:
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bp {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bp + 1
aj:
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	dD = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	j = m.Env.PyObject_VectorcallMethod(m, dE, b+80, int32(-2147483647), r)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bq {
		goto J
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = br
	if br != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
J:
	if j != 0 {
		goto ak
	}
	K = r
	L = 528
	goto c
al:
	if p == 0 {
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bl {
		goto b
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bm
	if bm != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto b
s:
	aq = 0
	dr = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[1])))
	i = Fn220(m, ds, aq, aq)
	a = m.M
	if i == aq {
		goto ag
	}
	dt = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[2])))
	be = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < be {
		E = aJ
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = be + 1
	du = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[2])))
	E = dv
am:
	bf = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bf {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bf + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	aK = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dx
	q = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[5])))
	if q == 0 {
		goto ah
	}
	bg = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bg {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bg + 1
ao:
	dy = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[8])))
	ar = m.Env.PyObject_VectorcallMethod(m, dz, b+80, int32(-2147483645), q)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bh {
		goto K
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bi
	if bi != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
K:
	bj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bj {
		goto L
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bk
	if bk != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
L:
	if ar != 0 {
		goto ai
	}
	as = 0
	ai = as
	aj = as
	ak = 527
	al = as
	am = as
	goto e
x:
	if l2 != 1 {
		goto ad
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	bd = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bd {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bd + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ap
	c = ap
	goto s
y:
	aI = 0
	dm = m.G1
	dn = Fn351(m, l3, l1+l2<<2, b+80, aI, b+76, l2, aG, dm+41868, aI)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if dn < aI {
		goto al
	}
	if l2 != 0 {
		c = p
		goto s
	}
	if p != 0 {
		c = p
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	ao = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ao + 41868
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ao + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ao + 104795
	do = m.G13
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = m.Env.PyErr_Format(m, dp, ao+104387, b+48)
	a = m.M
	goto b
ac:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)))
	bc = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bc {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bc + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aH
	goto y
ak:
	dF = m.G12
	if j == dF {
		goto M
	}
	dG = m.G11
	if j == dG {
		goto M
	}
	dH = m.G5
	if j != dH {
		goto ar
	}
M:
	dI = m.G12
	bv = base.B2i32(j == dI)
	goto G
ar:
	bs = 0
	bt = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if bs <= bt {
		bv = bt
		goto G
	}
	ae = j
	af = bs
	ag = 528
	ah = 0
	goto r
af:
	dN = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[9])))
	dO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(dO)+72))
	if bB == 0 {
		goto as
	}
	dP = m.T0[bB].(func(*base.Module, int32, int32) int32)(m, c, bA)
	a = m.M
	d = dP
at:
	if d != 0 {
		goto au
	}
	K = r
	L = 531
	goto c
as:
	dQ = m.Env.PyObject_GetAttr(m, c, bA)
	a = m.M
	d = dQ
	goto at
au:
	bC = 532
	bD = 0
	dR = m.Env.PyObject_Size(m, d)
	a = m.M
	switch dR + 1 {
	case 0:
		u = d
		v = bD
		w = r
		x = bD
		y = bC
		goto a
	default:
	case 3:
		goto av
	}
aw:
	eh = m.G12
	if d == eh {
		goto N
	}
	ei = m.G11
	if d == ei {
		goto N
	}
	ej = m.G5
	if d != ej {
		goto ax
	}
N:
	ek = m.G12
	bY = base.B2i32(d == ek)
ay:
	if bY == 0 {
		goto az
	}
	el = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[10])))
	bZ = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bZ {
		aP = aO
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bZ + 1
	em = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[10])))
	aP = en
aA:
	b0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b0 + 1
aB:
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aQ
	eo = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	b1 = m.Env.PyObject_VectorcallMethod(m, ep, b+80, int32(-2147483647), aQ)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b2 {
		goto O
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b3
	if b3 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
O:
	if b1 == 0 {
		goto aC
	}
	g = b1
	h = aP
f:
	ca = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[13])))
	H = Fn220(m, ew, b+80, 1)
	a = m.M
	if H != 0 {
		goto aD
	}
	u = d
	v = g
	w = r
	x = h
	y = 544
	goto a
P:
	u = d
	v = b7
	w = 0
	x = b8
	y = b9
	goto a
av:
	aw = 0
	f = Fn368(m, d, 1, aw)
	a = m.M
	if f == aw {
		a4 = aw
		a5 = bC
		goto p
	}
	dS = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[14])))
	if f == bE {
		goto Q
	}
	aL = 0
	dT = m.G5
	if f == dT {
		R = aL
		goto i
	}
	dU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dV = m.G25
	if dU != dV {
		goto aE
	}
	dW = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if dW != 1 {
		R = aL
		goto i
	}
	P = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aM = P & 32
	bF = int32(uint32(P)>>2) & 7
	if bF == 1 {
		goto aF
	}
	if bF != 2 {
		goto aG
	}
	if aM == 0 {
		goto aH
	}
	if P&64 != 0 {
		goto aI
	}
	bG = 28
aJ:
	dX = int32(*(*uint16)(unsafe.Add(a, uint32(f+bG))))
	Q = dX
j:
	if Q == 58 {
		goto Q
	}
	R = aL
i:
	bM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bM {
		goto R
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bN
	if bN != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
R:
	if R == 0 {
		goto aw
	}
	d6 = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[15])))
	G = m.Env.PyNumber_Add(m, d7, d)
	a = m.M
	if G != 0 {
		goto aK
	}
	a4 = aw
	a5 = 534
	goto p
Q:
	R = 1
	goto i
aE:
	bK = 0
	d5 = m.Env.PyObject_RichCompare(m, f, bE, int32(2))
	a = m.M
	bL = Fn359(m, d5)
	a = m.M
	if bK <= bL {
		R = bL
		goto i
	}
	ae = f
	af = d
	ag = 532
	ah = bK
	goto r
aG:
	if aM == 0 {
		goto aL
	}
	if P&64 != 0 {
		goto aM
	}
	bI = 28
aN:
	bJ = f + bI
aO:
	d4 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	Q = d4
	goto j
aH:
	d1 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	d2 = int32(*(*uint16)(unsafe.Add(a, uint32(d1))))
	Q = d2
	goto j
aF:
	if aM == 0 {
		goto aP
	}
	if P&64 != 0 {
		goto aQ
	}
	bH = 28
aR:
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(f+bH))))
	Q = dY
	goto j
aI:
	bG = 20
	goto aJ
aP:
	dZ = *(*int32)(unsafe.Add(a, uint32(f)+28))
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(dZ))))
	Q = d0
	goto j
aQ:
	bH = 20
	goto aR
aL:
	d3 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bJ = d3
	goto aO
aM:
	bI = 20
	goto aN
aK:
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bO {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bO + 1
aS:
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aN
	d8 = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	s = m.Env.PyObject_VectorcallMethod(m, d9, b+80, int32(-2147483647), aN)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bP {
		goto S
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bQ
	if bQ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
S:
	if s == 0 {
		b7 = aN
		b8 = G
		b9 = 535
		goto P
	}
	bR = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+56))
	if bS == 0 {
		goto aT
	}
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	if bT != 0 {
		goto aU
	}
aT:
	ea = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = ea
	eb = m.G1
	ec = m.G13
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = m.Env.PyErr_Format(m, ed, eb+52717, b)
	a = m.M
	goto B
aU:
	ef = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[16])))
	ax = m.T0[bT].(func(*base.Module, int32, int32) int32)(m, s, eg)
	a = m.M
	if ax == 0 {
		goto B
	}
	bU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bU {
		g = ax
		h = G
		goto f
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bV
	if bV != 0 {
		g = ax
		h = G
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	g = ax
	h = G
	goto f
ax:
	bW = 0
	bX = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if bW <= bX {
		bY = bX
		goto ay
	}
	a4 = bW
	a5 = 536
	goto p
aC:
	b7 = aQ
	b8 = aP
	b9 = 539
	goto P
az:
	eq = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[17])))
	b4 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < b4 {
		ay = aR
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = b4 + 1
	er = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[17])))
	ay = es
aV:
	et = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eu = m.G25
	if et != eu {
		goto aW
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b5 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b5 + 1
aX:
	g = c
	h = ay
	goto f
aW:
	b6 = m.Env.PyObject_Str(m, c)
	a = m.M
	if b6 != 0 {
		g = b6
		h = ay
		goto f
	}
	u = d
	v = 0
	w = r
	x = ay
	y = 543
	goto a
aD:
	ex = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[12])))
	e = Fn222(m, H, ey)
	a = m.M
	if e == 0 {
		cP = 544
		aD = H
		goto C
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < S {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = S + 1
	if S == 1073741823 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	if S != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	cb = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cb {
		goto T
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cc
	if cc != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
T:
	cd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cd {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cd + 1
aY:
	ce = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[18])))
	aS = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[19])))
	eA = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, ez, aS, eA)
	a = m.M
	if T == 0 {
		goto aZ
	}
	cf = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cf {
		k = T
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = cf + 1
	k = T
U:
	eE = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[20])))
	eF = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(eF)+72))
	if cj == 0 {
		goto a0
	}
	eG = m.T0[cj].(func(*base.Module, int32, int32) int32)(m, k, ci)
	a = m.M
	l = eG
a1:
	ck = 545
	if l == 0 {
		aX = k
		aY = ck
		goto V
	}
	cl = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cl {
		goto W
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cm
	if cm != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
W:
	eI = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eJ = m.G22
	if eI == eJ {
		goto a2
	}
	I = 0
	U = l
	cr = b + 84
	cs = -2147483647
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	ct = 0
	V = Fn236(m, U, cr, cs, ct)
	a = m.M
	if I == ct {
		goto u
	}
	cu = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cu {
		goto u
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cv
	if cv != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
u:
	cw = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cw {
		goto X
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cx
	if cx != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
X:
	if V != 0 {
		goto a4
	}
	aX = 0
	aY = ck
V:
	Y = aX
	aC = e
	Z = d
	aa = aY
	ab = e
	ac = h
	ad = g
	goto E
Y:
	aX = 0
	aY = 545
	goto V
aZ:
	cg = m.Env.PyErr_Occurred(m)
	a = m.M
	if cg == 0 {
		goto a5
	}
	eB = m.G17
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = m.Env.PyErr_GivenExceptionMatches(m, cg, eC)
	a = m.M
	if eD == 0 {
		goto Y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a5:
	ch = Fn244(m, aS)
	a = m.M
	if ch == 0 {
		goto Y
	}
	k = ch
	goto U
a0:
	eH = m.Env.PyObject_GetAttr(m, k, ci)
	a = m.M
	l = eH
	goto a1
a2:
	aT = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cn = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < cn {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = cn + 1
a6:
	co = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < co {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = co + 1
a7:
	cp = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cp {
		goto Z
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cq
	if cq != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Z:
	I = aU
	U = aT
	cr = b + 80
	cs = 2
	goto a3
a4:
	eK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eL = m.G22
	if eK == eL {
		goto a8
	}
	n = 0
	az = b + 84
	aA = -2147483647
	t = e
v:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = n
	cC = 0
	J = Fn236(m, t, az, aA, cC)
	a = m.M
	if n == cC {
		goto w
	}
	cD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cD {
		goto w
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cE
	if cE != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
w:
	cF = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cF {
		goto aa
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cG
	if cG != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aa:
	cH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cH {
		goto ab
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cI
	if cI != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ab:
	if J != 0 {
		goto a9
	}
	u = d
	v = g
	w = e
	x = h
	y = 545
	goto a
a8:
	W = *(*int32)(unsafe.Add(a, uint32(e)+8))
	X = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cy {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cy + 1
ba:
	cz = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cz {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = cz + 1
bb:
	aV = 2
	aW = b + 80
	cA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cA {
		n = X
		az = aW
		aA = aV
		t = W
		goto v
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cB
	if cB != 0 {
		n = X
		az = aW
		aA = aV
		t = W
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	n = X
	az = aW
	aA = aV
	t = W
	goto v
a9:
	aB = Fn415(m, h, J)
	a = m.M
	if aB == 0 {
		cP = 545
		aD = J
		goto C
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cJ {
		z = aB
		A = d
		B = g
		C = e
		D = h
		goto h
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cK
	if cK != 0 {
		z = aB
		A = d
		B = g
		C = e
		D = h
		goto h
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	z = aB
	A = d
	B = g
	C = e
	D = h
	goto h
ae:
	cV = cT + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cV
	aE = 0
	if cV != 0 {
		ai = af
		aj = aE
		ak = ag
		al = aE
		am = ah
		goto e
	}
	cW = ae
	cX = af
	cY = ag
	cZ = aE
	c0 = ah
	c1 = aE
	goto A
}
func Fn503(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn252(m, l0)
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
	Fn366(m)
	a = m.M
	Fn225(m, dH+41617, e, dH+2828)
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
	fi = Fn420(m)
	a = m.M
	if fi != 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = a4
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = a3
	fj = m.G1
	fk = m.G26
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	fm = m.Env.PyErr_Format(m, fl, fj+41674, c+48)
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
	eD = m.G32
	if cv == eD {
		goto ai
	}
	eE = m.G37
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
	eV = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[25])))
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
	e8 = m.G13
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	fa = m.Env.PyErr_Format(m, e9, e7+52717, c)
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
	eA = m.G27
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = Fn263(m, cm, eB)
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
	ey = m.G37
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
	bo = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[22])))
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
	dM = m.G13
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	m.Env.PyErr_SetString(m, dN, dL+29677)
	a = m.M
	e = bh
	goto a
aA:
	bi = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[18])))
	aC = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[21])))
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
	dQ = m.G17
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = m.Env.PyErr_GivenExceptionMatches(m, bk, dR)
	a = m.M
	if dS != 0 {
		goto aC
	}
	e = 1083
	goto a
M:
	bl = Fn244(m, aC)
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
	dZ = m.G22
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
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = d2
	fo = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+76)) = base.I64_rotl(fo, int64(32))
	by = 0
	ae = Fn236(m, K, bx, bw, by)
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
	d4 = m.G25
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
	d5 = m.G12
	if L == d5 {
		goto S
	}
	d6 = m.G11
	if L == d6 {
		goto S
	}
	d7 = m.G5
	if L != d7 {
		goto aJ
	}
S:
	d8 = m.G12
	bI = base.B2i32(L == d8)
aK:
	if bI != 0 {
		goto j
	}
	bJ = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[18])))
	aH = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[19])))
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
	bN = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[26])))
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
	ei = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[18])))
	aK = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[19])))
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
	bX = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[24])))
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
	eb = m.G17
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = m.Env.PyErr_GivenExceptionMatches(m, bL, ec)
	a = m.M
	if ed != 0 {
		goto aT
	}
	e = 1086
	goto a
V:
	bM = Fn244(m, aH)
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
	ek = m.G17
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = m.Env.PyErr_GivenExceptionMatches(m, bV, el)
	a = m.M
	if em != 0 {
		goto aU
	}
	e = 1087
	goto a
X:
	bW = Fn244(m, aK)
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
	es = m.G22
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
	s = Fn236(m, P, b6, b5, b7)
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
	ev = m.G37
	if ag == ev {
		goto a0
	}
	ew = m.G32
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
	eI = m.G26
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = m.Env.PyErr_Format(m, eJ, eH+104471, c+16)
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
	cF = 21106
a8:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = cE + cF
	eL = m.G26
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = m.Env.PyErr_Format(m, eM, cE+41674, c+32)
	a = m.M
	u = d
	H = cD
	I = g
	goto c
a7:
	cF = 104795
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
		a3 = eO + 21106
		a4 = 0
		goto m
	}
	eQ = m.G1
	F = m.T0[am].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if F == 0 {
		ar = cQ
		a3 = eQ + 104795
		a4 = 1
		goto m
	}
	eR = m.G1
	U = m.T0[am].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if U == 0 {
		ar = F
		a3 = eR + 21106
		a4 = 2
		goto m
	}
	eS = m.T0[am].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	eT = Fn419(m, eS, 3)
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
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[27])))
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
	fc = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[16])))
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
func Fn1676(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 0
		c = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = d
			if d != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	return
}
func Fn2685(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cW, b, Z, cX, aa, ab, aB, ac, aC, ad, aD, ae, aE, cY, cZ, aF int32
	var c0, aG, c1, aH, L, aI, c2, aJ, c3, aK, N, c4, af, c5, ag, O int32
	var aL, aM, P, aN, ah, ai, aj, aO, ak, aP, c6, aQ, c7, aR, al, c8 int32
	var aS, c9, aT, z, da, aU, aV, db, dc, dd, e, t, aW, de, d, df int32
	var am, dg, A, aX, aY, dh, di, dj, aZ, g, dk, dl, an, ao, a0, a1 int32
	var a2, a3, a4, B, u, a5, n, a6, a7, a8, a9, dm, ba, dn, bb, do int32
	var dp, bc, bd, be, dq, dr, ds, dt, bf, bg, bh, bi, du, ap, dv, C int32
	var bj, bk, dw, dx, dy, bl, h, dz, dA, aq, ar, bm, bn, bo, bp, v int32
	var D, bq, br, bs, i, bt, bu, bv, bw, E, f, dB, bx, dC, by, dD int32
	var dE, bz, bA, bB, dF, bC, dG, bD, dH, dI, bE, bF, dJ, as, dK, F int32
	var bG, bH, dL, dM, dN, bI, j, dO, dP, at, au, bJ, bK, bL, bM, bN int32
	var w, bO, G, bP, o, bQ, bR, bS, bT, dQ, bU, dR, bV, dS, dT, bW int32
	var bX, bY, bZ, dU, av, dV, H, b0, b1, dW, dX, dY, b2, k, dZ, d0 int32
	var aw, ax, b3, b4, b5, b6, b7, x, b8, I, b9, p, ca, cb, cc, cd int32
	var d1, ce, d2, cf, d3, d4, cg, ch, ci, cj, d5, d6, l, d7, d8, ay int32
	var az, ck, cl, cm, cn, co, aA, J, cp, q, cq, cr, d9, cs, ea, ct int32
	var eb, ec, cu, cv, cw, cx, cy, cz, r, s, cA, cB, c, cC, y, Q int32
	var cD, cE, R, cF, cG, S, cH, cI, T, cJ, cK, cL, U, ed, ee, ef int32
	var V, cM, cN, W, cO, cP, X, cQ, cR, Y, cS, cT, cU, K int32
	var cV, eg, eh int64
	_, _, _ = da, dd, ef
	cW = m.G0
	b = cW - 112
	m.G0 = b
	cV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cV
	Z = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cX
	eg = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eh
	if l3 == 0 {
		goto r
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aa < 0 {
		goto g
	}
	if aa == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto v
	case 4:
		goto Y
	default:
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 21106
	da = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aa
	}
	aU = z + 4536
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aU
	if l2 < 2 {
		goto ac
	}
	aV = 4
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aV
	db = m.G13
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = m.Env.PyErr_Format(m, dc, z+104387, b)
	a = m.M
d:
	W = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if W == 0 {
		goto h
	}
	cO = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cO {
		goto h
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cP
	if cP != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
h:
	X = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if X == 0 {
		goto i
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cQ {
		goto i
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cR
	if cR != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
i:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if Y == 0 {
		goto j
	}
	cS = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cS {
		goto j
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cT
	if cT != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
j:
	cU = m.G1
	Fn2460(m, cU+76850, 408, cU+2690)
	a = m.M
	K = 0
e:
	m.G0 = b + 112
	return K
g:
	V = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if V == 0 {
		goto d
	}
	cM = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cM {
		goto d
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cN
	if cN != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto d
w:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = cL
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U + 5039
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U + 21106
	ed = m.G13
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = m.Env.PyErr_Format(m, ee, U+104387, b+32)
	a = m.M
	goto g
b:
	aW = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(b)+100))
	d = *(*int32)(unsafe.Add(a, uint32(b)+96))
	df = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[31])))
	am = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[32])))
	dg = *(*int32)(unsafe.Add(a, uint32(am)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, df, am, dg)
	a = m.M
	if A == 0 {
		goto ae
	}
	aX = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aX {
		g = A
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aX + 1
	g = A
x:
	dk = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dl = m.G22
	if dk == dl {
		goto af
	}
	a4 = b + 68
	B = g
	u = 0
	a5 = -2147483647
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = de
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	n = Fn2447(m, B, a4, a5)
	a = m.M
	if u == 0 {
		goto k
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a6 {
		goto k
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a7
	if a7 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
k:
	a8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a8 {
		goto y
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a9
	if a9 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
y:
	if n != 0 {
		goto ah
	}
	c = 415
a:
	cC = m.G1
	Fn2460(m, cC+76850, c, cC+2690)
	a = m.M
	y = 0
z:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if Q == 0 {
		goto l
	}
	cD = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cD {
		goto l
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cE
	if cE != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
l:
	R = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if R == 0 {
		goto m
	}
	cF = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cF {
		goto m
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cG
	if cG != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
m:
	S = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if S == 0 {
		goto n
	}
	cH = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cH {
		goto n
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cI
	if cI != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
n:
	T = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if T == 0 {
		K = y
		goto e
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cJ {
		K = y
		goto e
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cK
	if cK != 0 {
		K = y
		goto e
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	K = y
	goto e
r:
	ag = 0
	switch l2 + -2 {
	case 0:
		ah = ag
		ai = ag
		goto A
	case 1:
		aM = ag
		goto B
	case 2:
		goto ai
	default:
		goto Z
	}
s:
	cY = m.G1
	cZ = Fn2662(m, l3, l1+l2<<2, b+64, b+96, l2, aa, cY+77019)
	a = m.M
	if cZ < 0 {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aF != 0 {
		L = aF
		goto aj
	}
	c0 = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < aG {
		goto ak
	}
	c1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c1))) = aG + 1
ak:
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aH
	L = aH
aj:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aI != 0 {
		N = aI
		goto al
	}
	c2 = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < aJ {
		goto am
	}
	c3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c3))) = aJ + 1
am:
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aK
	N = aK
al:
	if 1 < uint32(l2) {
		e = L
		t = N
		goto b
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if c4 == 0 {
		cL = l2
		goto w
	}
	af = l2 + 1
	if af == 2 {
		e = L
		t = N
		goto b
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(b+96+af<<2)))
	if c5 == 0 {
		cL = af
		goto w
	}
	e = L
	t = N
	goto b
t:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aE {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aE + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ae
	goto s
u:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aD {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aD + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ad
	goto t
v:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aC {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aC + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ac
	goto u
Y:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aB {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aB + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ab
	goto v
A:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aO {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aO + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aP {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aP + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ak
	if ah != 0 {
		al = ah
		goto at
	}
	c6 = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < aQ {
		goto au
	}
	c7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c7))) = aQ + 1
au:
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aR
	al = aR
at:
	if ai != 0 {
		e = al
		t = ai
		goto b
	}
	c8 = m.G5
	aS = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < aS {
		goto av
	}
	c9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c9))) = aS + 1
av:
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aT
	e = al
	t = aT
	goto b
B:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aN {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aN + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = P
	ah = P
	ai = aM
	goto A
ai:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aL {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aL + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
	aM = O
	goto B
aa:
	aU = z + 5039
	goto ab
ac:
	aV = 2
	goto ad
ae:
	aY = m.Env.PyErr_Occurred(m)
	a = m.M
	if aY == 0 {
		goto C
	}
	dh = m.G17
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_GivenExceptionMatches(m, aY, di)
	a = m.M
	if dj != 0 {
		goto ay
	}
	c = 415
	goto a
C:
	aZ = Fn2463(m, am)
	a = m.M
	if aZ != 0 {
		g = aZ
		goto x
	}
	c = 415
	goto a
ay:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto C
af:
	an = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < a0 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = a0 + 1
az:
	a1 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < a1 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = a1 + 1
aA:
	a2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a2 {
		goto D
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a3
	if a3 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
D:
	a4 = b + 64
	B = an
	u = ao
	a5 = 2
	goto ag
ah:
	dm = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[33])))
	dn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(dn)+76))
	if bb == 0 {
		goto aB
	}
	do = m.T0[bb].(func(*base.Module, int32, int32, int32) int32)(m, d, ba, n)
	a = m.M
	bc = do
aC:
	if 0 <= bc {
		goto aD
	}
	r = n
	s = 415
f:
	cA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cA {
		c = s
		goto a
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cB
	if cB != 0 {
		c = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	c = s
	goto a
aB:
	dp = m.Env.PyObject_SetAttr(m, d, ba, n)
	a = m.M
	bc = dp
	goto aC
aD:
	bd = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bd {
		goto E
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = be
	if be != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
E:
	dq = m.G12
	if e == dq {
		goto F
	}
	dr = m.G11
	if e == dr {
		goto F
	}
	ds = m.G5
	if e != ds {
		goto aE
	}
F:
	dt = m.G12
	bg = base.B2i32(e == dt)
aF:
	if bg == 0 {
		goto aG
	}
	bh = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bh {
		f = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bh + 1
	f = e
c:
	dB = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[35])))
	dC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	by = *(*int32)(unsafe.Add(a, uint32(dC)+76))
	if by == 0 {
		goto aH
	}
	dD = m.T0[by].(func(*base.Module, int32, int32, int32) int32)(m, d, bx, f)
	a = m.M
	bz = dD
aI:
	if 0 <= bz {
		goto aJ
	}
	r = f
	s = 416
	goto f
aE:
	bf = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= bf {
		bg = bf
		goto aF
	}
	c = 416
	goto a
aG:
	bi = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[31])))
	ap = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[34])))
	dv = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, du, ap, dv)
	a = m.M
	if C == 0 {
		goto aK
	}
	bj = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bj {
		h = C
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bj + 1
	h = C
G:
	dz = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dA = m.G22
	if dz == dA {
		goto aL
	}
	v = 0
	D = h
	bq = -2147483648
	br = b + 68
aM:
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	i = Fn2447(m, D, br, bq)
	a = m.M
	if v == bs {
		goto o
	}
	bt = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bt {
		goto o
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bu
	if bu != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
o:
	bv = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bv {
		goto H
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bw
	if bw != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
H:
	if i != 0 {
		goto aN
	}
	c = 416
	goto a
aK:
	bk = m.Env.PyErr_Occurred(m)
	a = m.M
	if bk == 0 {
		goto I
	}
	dw = m.G17
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = m.Env.PyErr_GivenExceptionMatches(m, bk, dx)
	a = m.M
	if dy != 0 {
		goto aO
	}
	c = 416
	goto a
I:
	bl = Fn2463(m, ap)
	a = m.M
	if bl != 0 {
		h = bl
		goto G
	}
	c = 416
	goto a
aO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
aL:
	aq = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bm {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bm + 1
aP:
	bn = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bn {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bn + 1
aQ:
	bo = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bo {
		goto J
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bp
	if bp != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
J:
	v = ar
	D = aq
	bq = 1
	br = b + 64
	goto aM
aN:
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < E {
		f = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = E + 1
	if E == 1073741823 {
		f = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = E
	if E != 0 {
		f = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	f = i
	goto c
aH:
	dE = m.Env.PyObject_SetAttr(m, d, bx, f)
	a = m.M
	bz = dE
	goto aI
aJ:
	bA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bA {
		goto K
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bB
	if bB != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
K:
	dF = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[36])))
	dG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(dG)+76))
	if bD == 0 {
		goto aR
	}
	dH = m.T0[bD].(func(*base.Module, int32, int32, int32) int32)(m, d, bC, t)
	a = m.M
	bE = dH
aS:
	if 0 <= bE {
		goto aT
	}
	c = 417
	goto a
aR:
	dI = m.Env.PyObject_SetAttr(m, d, bC, t)
	a = m.M
	bE = dI
	goto aS
aT:
	bF = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[31])))
	as = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[37])))
	dK = *(*int32)(unsafe.Add(a, uint32(as)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, dJ, as, dK)
	a = m.M
	if F == 0 {
		goto aU
	}
	bG = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bG {
		j = F
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bG + 1
	j = F
L:
	dO = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dP = m.G22
	if dO == dP {
		goto aV
	}
	bN = b + 68
	w = 0
	bO = -2147483648
	G = j
aW:
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	o = Fn2447(m, G, bN, bO)
	a = m.M
	if w == bP {
		goto p
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bQ {
		goto p
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bR
	if bR != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
p:
	bS = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bS {
		goto M
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bT
	if bT != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
M:
	if o != 0 {
		goto aX
	}
	c = 418
	goto a
aU:
	bH = m.Env.PyErr_Occurred(m)
	a = m.M
	if bH == 0 {
		goto N
	}
	dL = m.G17
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = m.Env.PyErr_GivenExceptionMatches(m, bH, dM)
	a = m.M
	if dN != 0 {
		goto aY
	}
	c = 418
	goto a
N:
	bI = Fn2463(m, as)
	a = m.M
	if bI != 0 {
		j = bI
		goto L
	}
	c = 418
	goto a
aY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto N
aV:
	at = *(*int32)(unsafe.Add(a, uint32(j)+8))
	au = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bJ {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bJ + 1
aZ:
	bK = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bK {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bK + 1
a0:
	bL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bL {
		goto O
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bM
	if bM != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
O:
	bN = b + 64
	w = au
	bO = 1
	G = at
	goto aW
aX:
	dQ = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[38])))
	dR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(dR)+76))
	if bV == 0 {
		goto a1
	}
	dS = m.T0[bV].(func(*base.Module, int32, int32, int32) int32)(m, d, bU, o)
	a = m.M
	bW = dS
a2:
	if 0 <= bW {
		goto a3
	}
	r = o
	s = 418
	goto f
a1:
	dT = m.Env.PyObject_SetAttr(m, d, bU, o)
	a = m.M
	bW = dT
	goto a2
a3:
	bX = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bX {
		goto P
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bY
	if bY != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
P:
	bZ = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[31])))
	av = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[39])))
	dV = *(*int32)(unsafe.Add(a, uint32(av)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, dU, av, dV)
	a = m.M
	if H == 0 {
		goto a4
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b0 {
		k = H
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = b0 + 1
	k = H
Q:
	dZ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	d0 = m.G22
	if dZ == d0 {
		goto a5
	}
	b7 = b + 68
	x = 0
	b8 = -2147483648
	I = k
a6:
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	p = Fn2447(m, I, b7, b8)
	a = m.M
	if x == b9 {
		goto q
	}
	ca = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ca {
		goto q
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cb
	if cb != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
q:
	cc = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cc {
		goto R
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cd
	if cd != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
R:
	if p != 0 {
		goto a7
	}
	c = 419
	goto a
a4:
	b1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b1 == 0 {
		goto S
	}
	dW = m.G17
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = m.Env.PyErr_GivenExceptionMatches(m, b1, dX)
	a = m.M
	if dY != 0 {
		goto a8
	}
	c = 419
	goto a
S:
	b2 = Fn2463(m, av)
	a = m.M
	if b2 != 0 {
		k = b2
		goto Q
	}
	c = 419
	goto a
a8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto S
a5:
	aw = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(k)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < b3 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = b3 + 1
a9:
	b4 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < b4 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = b4 + 1
ba:
	b5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b5 {
		goto T
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b6
	if b6 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
T:
	b7 = b + 64
	x = ax
	b8 = 1
	I = aw
	goto a6
a7:
	d1 = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[40])))
	d2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(d2)+76))
	if cf == 0 {
		goto bb
	}
	d3 = m.T0[cf].(func(*base.Module, int32, int32, int32) int32)(m, d, ce, p)
	a = m.M
	cg = d3
bc:
	if 0 <= cg {
		goto bd
	}
	r = p
	s = 419
	goto f
bb:
	d4 = m.Env.PyObject_SetAttr(m, d, ce, p)
	a = m.M
	cg = d4
	goto bc
bd:
	ch = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ch {
		goto U
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ci
	if ci != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
U:
	cj = 420
	d5 = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[41])))
	l = Fn2441(m, d6)
	a = m.M
	if l == 0 {
		c = cj
		goto a
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	d8 = m.G22
	if d7 == d8 {
		goto be
	}
	co = b + 68
	aA = 0
	J = l
	cp = -2147483648
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aA
	q = Fn2447(m, J, co, cp)
	a = m.M
	Fn2410(m, aA)
	a = m.M
	cq = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cq {
		goto V
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cr
	if cr != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
V:
	if q == 0 {
		c = cj
		goto a
	}
	d9 = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[42])))
	ea = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(ea)+76))
	if ct == 0 {
		goto bg
	}
	eb = m.T0[ct].(func(*base.Module, int32, int32, int32) int32)(m, d, cs, q)
	a = m.M
	cu = eb
bh:
	if 0 <= cu {
		goto bi
	}
	r = q
	s = 420
	goto f
be:
	ay = *(*int32)(unsafe.Add(a, uint32(l)+8))
	az = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ck {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = ck + 1
bj:
	cl = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cl {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = cl + 1
bk:
	cm = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cm {
		goto W
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cn
	if cn != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
W:
	co = b + 64
	aA = az
	J = ay
	cp = 1
	goto bf
bg:
	ec = m.Env.PyObject_SetAttr(m, d, cs, q)
	a = m.M
	cu = ec
	goto bh
bi:
	cv = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cv {
		goto X
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cw
	if cw != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
X:
	cx = m.G5
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < cy {
		y = cx
		goto z
	}
	cz = m.G5
	*(*int32)(unsafe.Add(a, uint32(cz))) = cy + 1
	y = cz
	goto z
}
func Fn2898(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dz = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dz
	eK = *(*int64)(unsafe.Add(a, uint32(aZ)+uint32(_consts[44])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aj + 12252
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aj + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aj + 21106
	dC = m.G13
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = m.Env.PyErr_Format(m, dD, aj+104387, b)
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
	Fn2460(m, dx+12216, 2671, dx+2690)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = at + 12252
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = at + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = at + 21106
	eH = m.G13
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = m.Env.PyErr_Format(m, eI, at+104387, b+32)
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
	dM = m.G37
	if bb == dM {
		goto aj
	}
	dN = m.G32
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
	dQ = m.G37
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
	dV = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[31])))
	aM = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[45])))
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
	bv = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[46])))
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
	Fn2460(m, dg+12216, de, dg+2690)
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
	dG = Fn2662(m, l3, a0, b+64, b+56, l2, ai, dF+12252)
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
	dB = Fn2662(m, l3, a0, b+64, b+56, l2, ai, dA+12252)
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
	dS = m.G27
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = Fn2484(m, bl, dT)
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
	dX = m.G17
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = m.Env.PyErr_GivenExceptionMatches(m, bt, dY)
	a = m.M
	if dZ == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aH:
	bu = Fn2463(m, aM)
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
	bx = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[47])))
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
	bz = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[48])))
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
	ed = m.G22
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
	ee = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ee
	B = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[50])))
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
	ef = m.G12
	if g == ef {
		goto R
	}
	eg = m.G11
	if g == eg {
		goto R
	}
	eh = m.G5
	if g != eh {
		goto aU
	}
R:
	ei = m.G12
	b4 = base.B2i32(g == ei)
aV:
	if b4 == 0 {
		goto aW
	}
	b5 = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[51])))
	b6 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741824 <= b6 {
		i = aQ
		goto S
	}
	b9 = b5 + 808272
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
	ek = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[31])))
	aS = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[52])))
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
	ci = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[47])))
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
	aR = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[53])))
	b8 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < b8 {
		i = aR
		goto S
	}
	b9 = b7 + 808032
	ca = b8
	cb = aR
	goto aX
aY:
	cg = m.Env.PyErr_Occurred(m)
	a = m.M
	if cg == 0 {
		goto a2
	}
	em = m.G17
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = m.Env.PyErr_GivenExceptionMatches(m, cg, en)
	a = m.M
	if eo == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a2:
	ch = Fn2463(m, aS)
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
	ck = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[48])))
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
	cy = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[46])))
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
		ez = Fn2464(m, k, n)
		a = m.M
		l = ez
		goto X
	}
ba:
	eA = Fn2465(m, k, n)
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
	eG = m.G22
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
	ap = Fn2447(m, ab, cG, cF)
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
func Fn5247(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dj, b, as, dk, at, au, aT, av, aU, aw, aV, ax, aW, ay, dl, dm int32
	var aX, dn, aY, do, aZ, Y, a0, dp, a1, dq, a2, Z, dr, az, ds, aA int32
	var aa, a3, a4, ab, a5, aB, aC, aD, a6, aE, a7, dt, a8, du, a9, aF int32
	var dv, ba, dw, bb, C, dx, bc, bd, dy, dz, dA, D, E, be, dB, e int32
	var dC, aG, dD, F, bf, bg, dE, dF, dG, bh, j, dH, bi, dI, bj, dJ int32
	var dK, i, bk, bl, bm, dL, bn, dM, bo, dN, dO, u, dP, dQ, aH, aI int32
	var bp, bq, br, bs, G, v, bt, bu, bv, f, bw, bx, by, bz, bA, bB int32
	var bC, dR, aJ, dS, H, bD, bE, dT, dU, dV, bF, k, dW, bG, dX, bH int32
	var dY, dZ, l, bI, bJ, d0, d1, aK, aL, bK, bL, bM, bN, w, I, bO int32
	var bP, bQ, c, bR, bS, bT, bU, bV, d2, d3, bW, bX, ac, bY, d4, bZ int32
	var aM, b0, b1, J, d5, d6, d7, d8, aN, b2, b3, b4, d9, ea, eb, ad int32
	var b5, aO, b6, b7, aP, b8, K, L, b9, ca, h, cb, cc, ec, aQ, n int32
	var N, ed, ee, cd, ce, cf, cg, ch, d, g, ci, cj, ef, ck, eg, cl int32
	var eh, ei, cm, ej, ek, el, em, cn, co, cp, en, cq, eo, cr, ep, eq int32
	var er, es, cs, et, ct, eu, cu, ev, ew, o, ex, cv, ey, cw, ez, eA int32
	var cx, cy, cz, cA, cB, cC, cD, cE, cF, eB, cG, cH, eC, eD, eE, cI int32
	var cJ, cK, aR, aS, cL, cM, cN, O, P, Q, R, cO, cP, S, T, U int32
	var ae, af, ag, cQ, cR, ah, V, cS, ai, x, y, z, A, cT, cU, p int32
	var q, r, cV, W, s, t, cW, cX, cY, cZ, B, aj, c0, c1, ak, c2 int32
	var c3, al, c4, c5, am, c6, c7, c8, an, eF, eG, eH, ao, c9, da, ap int32
	var db, dc, aq, dd, de, ar, df, dg, dh, X int32
	var di, eI, eJ int64
	_, _, _, _, _, _ = dx, dA, d8, eb, eE, eH
	dj = m.G0
	b = dj - 160
	m.G0 = b
	di = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = di
	as = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dk
	eI = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eJ
	if l3 == 0 {
		goto w
	}
	at = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if at < 0 {
		goto i
	}
	if at == 0 {
		goto w
	}
	switch l2 {
	case 0:
		goto x
	case 1:
		goto y
	case 2:
		goto z
	case 3:
		goto A
	case 4:
		goto ad
	default:
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 35435
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 21106
	dx = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto af
	}
	bc = C + 4536
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bc
	if l2 < 2 {
		goto ah
	}
	bd = 4
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bd
	dy = m.G13
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = m.Env.PyErr_Format(m, dz, C+104387, b)
	a = m.M
c:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if ap == 0 {
		goto j
	}
	db = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < db {
		goto j
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dc
	if dc != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
j:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aq == 0 {
		goto k
	}
	dd = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dd {
		goto k
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = de
	if de != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
k:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if ar == 0 {
		goto l
	}
	df = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < df {
		goto l
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dg
	if dg != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
l:
	dh = m.G1
	Fn5078(m, dh+35409, 950, dh+1639)
	a = m.M
	X = 0
d:
	m.G0 = b + 160
	return X
i:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if ao == 0 {
		goto c
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < c9 {
		goto c
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = da
	if da != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	goto c
B:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = c8
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = an + 35435
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = an + 5039
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = an + 21106
	eF = m.G13
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = m.Env.PyErr_Format(m, eG, an+104387, b+80)
	a = m.M
	goto i
b:
	be = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(b)+148))
	e = *(*int32)(unsafe.Add(a, uint32(b)+144))
	dC = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[57])))
	aG = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[58])))
	dD = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, dC, aG, dD)
	a = m.M
	if F == 0 {
		goto aj
	}
	bf = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bf {
		j = F
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bf + 1
	j = F
C:
	dH = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[59])))
	dI = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(dI)+72))
	if bj == 0 {
		goto ak
	}
	dJ = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, j, bi)
	a = m.M
	i = dJ
al:
	if i != 0 {
		goto am
	}
	bk = 0
	O = j
	P = bk
	Q = 971
	R = bk
D:
	cO = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cO {
		S = P
		T = Q
		U = R
		goto m
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cP
	if cP != 0 {
		S = P
		T = Q
		U = R
		goto m
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	S = P
	T = Q
	U = R
m:
	if S == 0 {
		ah = T
		V = U
		goto n
	}
	ae = S
	af = T
	ag = U
an:
	cQ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cQ {
		ah = af
		V = ag
		goto n
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cR
	if cR != 0 {
		ah = af
		V = ag
		goto n
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	ah = af
	V = ag
n:
	cS = m.G1
	Fn5078(m, cS+35409, ah, cS+1639)
	a = m.M
	ai = 0
	if V == ai {
		B = ai
		goto E
	}
	W = ai
	s = ai
	t = V
e:
	cW = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cW {
		goto F
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cX
	if cX != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
F:
	if s == 0 {
		goto o
	}
	cY = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cY {
		goto o
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cZ
	if cZ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
o:
	B = W
E:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aj == 0 {
		goto p
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < c0 {
		goto p
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = c1
	if c1 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
p:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if ak == 0 {
		goto q
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < c2 {
		goto q
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = c3
	if c3 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
q:
	al = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if al == 0 {
		goto r
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < c4 {
		goto r
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = c5
	if c5 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
r:
	am = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if am == 0 {
		X = B
		goto d
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < c6 {
		X = B
		goto d
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = c7
	if c7 != 0 {
		X = B
		goto d
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	X = B
	goto d
w:
	aA = 0
	switch l2 + -2 {
	case 0:
		aB = aA
		aC = aA
		goto G
	case 1:
		a4 = aA
		goto H
	case 2:
		goto ao
	default:
		goto ae
	}
x:
	ay = 0
	dl = m.G1
	dm = Fn5203(m, l3, l1+l2<<2, b+112, ay, b+144, l2, at, dl+35435, ay)
	a = m.M
	if dm < ay {
		goto i
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aX != 0 {
		Y = aX
		goto ap
	}
	dn = m.G5
	aY = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < aY {
		goto aq
	}
	do = m.G5
	*(*int32)(unsafe.Add(a, uint32(do))) = aY + 1
aq:
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aZ
	Y = aZ
ap:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if a0 != 0 {
		Z = a0
		goto ar
	}
	dp = m.G5
	a1 = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < a1 {
		goto as
	}
	dq = m.G5
	*(*int32)(unsafe.Add(a, uint32(dq))) = a1 + 1
as:
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a2
	Z = a2
ar:
	if 1 < uint32(l2) {
		D = Y
		E = Z
		goto b
	}
	dr = *(*int32)(unsafe.Add(a, uint32(b+144+l2<<2)))
	if dr == 0 {
		c8 = l2
		goto B
	}
	az = l2 + 1
	if az == 2 {
		D = Y
		E = Z
		goto b
	}
	ds = *(*int32)(unsafe.Add(a, uint32(b+144+az<<2)))
	if ds == 0 {
		c8 = az
		goto B
	}
	D = Y
	E = Z
	goto b
y:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	aW = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < aW {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = aW + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ax
	goto x
z:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < aV {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = aV + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aw
	goto y
A:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aU {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aU + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = av
	goto z
ad:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < aT {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = aT + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = au
	goto A
G:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < a6 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = a6 + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	a7 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < a7 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = a7 + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aE
	if aB != 0 {
		aF = aB
		goto az
	}
	dt = m.G5
	a8 = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < a8 {
		goto aA
	}
	du = m.G5
	*(*int32)(unsafe.Add(a, uint32(du))) = a8 + 1
aA:
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a9
	aF = a9
az:
	if aC != 0 {
		D = aF
		E = aC
		goto b
	}
	dv = m.G5
	ba = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < ba {
		goto aB
	}
	dw = m.G5
	*(*int32)(unsafe.Add(a, uint32(dw))) = ba + 1
aB:
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bb
	D = aF
	E = bb
	goto b
H:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < a5 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = a5 + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ab
	aB = ab
	aC = a4
	goto G
ao:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < a3 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = a3 + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aa
	a4 = aa
	goto H
af:
	bc = C + 5039
	goto ag
ah:
	bd = 2
	goto ai
a:
	cV = m.G1
	Fn5078(m, cV+35409, p, cV+1639)
	a = m.M
	W = 0
	s = q
	t = r
	goto e
s:
	p = 972
	q = 0
	r = f
	goto a
f:
	cT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cT {
		p = x
		q = y
		r = z
		goto a
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cU
	if cU != 0 {
		p = x
		q = y
		r = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	p = x
	q = y
	r = z
	goto a
I:
	cL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cL {
		goto J
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cM
	if cM != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
J:
	cN = 972
	if aR == 0 {
		S = aS
		T = cN
		U = f
		goto m
	}
	O = aR
	P = aS
	Q = cN
	R = f
	goto D
K:
	cE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cE {
		goto L
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cF
	if cF != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
L:
	eB = Fn5213(m)
	a = m.M
	if eB != 0 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cD
	cG = m.G1
	if n != 0 {
		goto aF
	}
	cH = 21106
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cG + cH
	eC = m.G26
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = m.Env.PyErr_Format(m, eD, cG+41674, b+64)
	a = m.M
aE:
	cI = 0
	if n != 0 {
		aR = cI
		aS = cI
		goto I
	}
	cJ = m.G1
	Fn5078(m, cJ+35409, 972, cJ+1639)
	a = m.M
	cK = 0
	W = cK
	s = cK
	t = f
	goto e
M:
	if cp != 0 {
		goto g
	}
	en = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[61])))
	eo = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(eo)+76))
	if cr == 0 {
		goto aH
	}
	ep = m.G11
	eq = m.T0[cr].(func(*base.Module, int32, int32, int32) int32)(m, e, cq, ep)
	a = m.M
	cs = eq
aI:
	if 0 <= cs {
		goto aJ
	}
	p = 975
	q = d
	r = g
	goto a
t:
	co = m.G1
	Fn5078(m, co+35409, 971, co+1639)
	a = m.M
	B = 0
	goto E
aj:
	bg = m.Env.PyErr_Occurred(m)
	a = m.M
	if bg == 0 {
		goto aK
	}
	dE = m.G17
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = m.Env.PyErr_GivenExceptionMatches(m, bg, dF)
	a = m.M
	if dG == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aK:
	bh = Fn5081(m, aG)
	a = m.M
	if bh == 0 {
		goto t
	}
	j = bh
	goto C
ak:
	dK = m.Env.PyObject_GetAttr(m, j, bi)
	a = m.M
	i = dK
	goto al
am:
	bl = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bl {
		goto N
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bm
	if bm != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
N:
	dL = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[60])))
	dM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(dM)+72))
	if bo == 0 {
		goto aL
	}
	dN = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, e, bn)
	a = m.M
	u = dN
aM:
	if u != 0 {
		goto aN
	}
	ae = i
	af = 971
	ag = 0
	goto an
aL:
	dO = m.Env.PyObject_GetAttr(m, e, bn)
	a = m.M
	u = dO
	goto aM
aN:
	dP = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dQ = m.G22
	if dP == dQ {
		goto aO
	}
	G = i
	v = 0
	bt = b + 116
	bu = -2147483646
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dB
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = v
	bv = 0
	f = Fn5063(m, G, bt, bu, bv)
	a = m.M
	if v == bv {
		goto u
	}
	bw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bw {
		goto u
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bx
	if bx != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
u:
	by = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < by {
		goto O
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bz
	if bz != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
O:
	bA = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bA {
		goto P
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bB
	if bB != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
P:
	if f == 0 {
		goto t
	}
	bC = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[57])))
	aJ = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[62])))
	dS = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, dR, aJ, dS)
	a = m.M
	if H == 0 {
		goto aQ
	}
	bD = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bD {
		k = H
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bD + 1
	k = H
Q:
	dW = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[63])))
	dX = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(dX)+72))
	if bH == 0 {
		goto aR
	}
	dY = m.T0[bH].(func(*base.Module, int32, int32) int32)(m, k, bG)
	a = m.M
	l = dY
aS:
	if l != 0 {
		goto aT
	}
	O = k
	P = 0
	Q = 972
	R = f
	goto D
aO:
	aH = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bp {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bp + 1
aU:
	bq = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bq {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bq + 1
aV:
	br = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < br {
		goto R
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bs
	if bs != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
R:
	G = aH
	v = aI
	bt = b + 112
	bu = 3
	goto aP
aQ:
	bE = m.Env.PyErr_Occurred(m)
	a = m.M
	if bE == 0 {
		goto aW
	}
	dT = m.G17
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = m.Env.PyErr_GivenExceptionMatches(m, bE, dU)
	a = m.M
	if dV == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aW:
	bF = Fn5081(m, aJ)
	a = m.M
	if bF == 0 {
		goto s
	}
	k = bF
	goto Q
aR:
	dZ = m.Env.PyObject_GetAttr(m, k, bG)
	a = m.M
	l = dZ
	goto aS
aT:
	bI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bI {
		goto S
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bJ
	if bJ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
S:
	d0 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	d1 = m.G22
	if d0 == d1 {
		goto aX
	}
	w = 0
	I = l
	bO = b + 112 | 4
	bP = -2147483645
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = w
	bQ = 0
	c = Fn5063(m, I, bO, bP, bQ)
	a = m.M
	if w == bQ {
		goto v
	}
	bR = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bR {
		goto v
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bS
	if bS != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
v:
	bT = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bT {
		goto T
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bU
	if bU != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
T:
	if c == 0 {
		goto s
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d2 = m.G32
	if bV == d2 {
		goto aZ
	}
	d3 = m.G37
	if bV != d3 {
		goto a0
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bW != 2 {
		J = bW
		goto U
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bY {
		bZ = bX
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bY + 1
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bZ = d4
a1:
	aM = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if b0 <= 1073741823 {
		b7 = b0
		aP = aM
		b8 = ac
		goto V
	}
	K = aM
	L = ac
W:
	b9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b9 {
		d = K
		g = L
		goto h
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ca
	if ca == 0 {
		cf = K
		cg = c
		ch = L
		goto X
	}
	d = K
	g = L
h:
	ci = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ci {
		goto Y
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cj
	if cj != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Y:
	ef = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[60])))
	eg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(eg)+76))
	if cl == 0 {
		goto a2
	}
	eh = m.T0[cl].(func(*base.Module, int32, int32, int32) int32)(m, e, ck, g)
	a = m.M
	cm = eh
a3:
	if 0 <= cm {
		goto a4
	}
	p = 973
	q = d
	r = g
	goto a
aX:
	aK = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bK {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bK + 1
a5:
	bL = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bL {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bL + 1
a6:
	bM = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bM {
		goto Z
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bN
	if bN != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Z:
	w = aL
	I = aK
	bO = b + 112
	bP = 4
	goto aY
X:
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
	d = cf
	g = ch
	goto h
a7:
	cb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cb {
		goto aa
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cc
	if cc != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aa:
	ec = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(ec)+112))
	n = m.T0[aQ].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if n != 0 {
		goto a8
	}
	cD = 0
	goto K
ab:
	x = 972
	y = 0
	z = f
	A = c
	goto f
a0:
	h = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if h != 0 {
		goto a7
	}
	goto ab
V:
	*(*int32)(unsafe.Add(a, uint32(aP))) = b7 + 1
	K = aP
	L = b8
	goto W
a9:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b5 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < b5 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = b5 + 1
ba:
	aO = *(*int32)(unsafe.Add(a, uint32(c)+20))
	b6 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741824 <= b6 {
		K = aO
		L = ad
		goto W
	}
	b7 = b6
	aP = aO
	b8 = ad
	goto V
U:
	if J < 3 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	d5 = m.G1
	d6 = m.G26
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = m.Env.PyErr_Format(m, d7, d5+104471, b+32)
	a = m.M
	goto ab
aZ:
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if b1 == 2 {
		goto a9
	}
	J = b1
	goto U
bb:
	aN = 0
	b2 = 972
	if J < aN {
		x = b2
		y = aN
		z = f
		A = c
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = J
	b3 = m.G1
	if J == 1 {
		goto bc
	}
	b4 = 21106
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b3 + b4
	d9 = m.G26
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = m.Env.PyErr_Format(m, ea, b3+41674, b+48)
	a = m.M
	x = b2
	y = aN
	z = f
	A = c
	goto f
bc:
	b4 = 104795
	goto bd
a8:
	N = m.T0[aQ].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if N == 0 {
		cD = 1
		goto K
	}
	ed = m.T0[aQ].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	ee = Fn5217(m, ed, 2)
	a = m.M
	if ee < 0 {
		aR = h
		aS = N
		goto I
	}
	cd = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cd {
		d = N
		g = n
		goto h
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ce
	if ce != 0 {
		d = N
		g = n
		goto h
	}
	cf = N
	cg = h
	ch = n
	goto X
a2:
	ei = m.Env.PyObject_SetAttr(m, e, ck, g)
	a = m.M
	cm = ei
	goto a3
a4:
	ej = m.G12
	if d == ej {
		goto ac
	}
	ek = m.G11
	if d == ek {
		goto ac
	}
	el = m.G5
	if d != el {
		goto be
	}
ac:
	em = m.G12
	cp = base.B2i32(d == em)
	goto M
be:
	cn = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= cn {
		cp = cn
		goto M
	}
	p = 974
	q = d
	r = g
	goto a
g:
	cA = m.G5
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	if cB <= 1073741823 {
		goto bf
	}
	W = cA
	s = d
	t = g
	goto e
aH:
	er = m.G11
	es = m.Env.PyObject_SetAttr(m, e, cq, er)
	a = m.M
	cs = es
	goto aI
aJ:
	et = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[60])))
	eu = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(eu)+72))
	if cu == 0 {
		goto bg
	}
	ev = m.T0[cu].(func(*base.Module, int32, int32) int32)(m, e, ct)
	a = m.M
	o = ev
bh:
	if o != 0 {
		goto bi
	}
	p = 976
	q = d
	r = g
	goto a
bg:
	ew = m.Env.PyObject_GetAttr(m, e, ct)
	a = m.M
	o = ew
	goto bh
bi:
	ex = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[64])))
	ey = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(ey)+76))
	if cw == 0 {
		goto bj
	}
	ez = m.T0[cw].(func(*base.Module, int32, int32, int32) int32)(m, e, cv, o)
	a = m.M
	cx = ez
bk:
	if 0 <= cx {
		goto bl
	}
	x = 976
	y = d
	z = g
	A = o
	goto f
bj:
	eA = m.Env.PyObject_SetAttr(m, e, cv, o)
	a = m.M
	cx = eA
	goto bk
bl:
	cy = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cy {
		goto g
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cz
	if cz != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto g
bf:
	cC = m.G5
	*(*int32)(unsafe.Add(a, uint32(cC))) = cB + 1
	W = cC
	s = d
	t = g
	goto e
aF:
	cH = 104795
	goto aG
}
func Fn5266(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, cj, b, d, ck, c, n, o, p, aR, cl, cm, cn, q, aS, co int32
	var r, aT, cp, s, aU, cq, t, aV, cr, u, aW, cs, v, aX, ct, w int32
	var aY, cu, x, aZ, cv, y, a0, cw, z, a1, cx, A, a2, cy, B, a3 int32
	var cz, C, a4, cA, D, a5, cB, E, a6, cC, F, a7, cD, G, a8, cE int32
	var H, a9, cF, I, ba, cG, J, bb, cH, K, bc, cI, L, bd, cJ, N int32
	var be, cK, O, bf, cL, P, bg, cM, Q, bh, cN, R, bi, cO, S, bj int32
	var cP, T, bk, cQ, U, bl, cR, V, bm, cS, W, bn, cT, X, bo, cU int32
	var Y, bp, cV, Z, bq, br, i, bs, aa, bt, ab, bu, ac, bv, ad, cW int32
	var ae, bw, cX, af, bx, cY, ag, by, cZ, ah, bz, c0, ai, bA, c1, aj int32
	var bB, c2, ak, bC, c3, al, bD, c4, am, bE, c5, an, bF, c6, ao, bG int32
	var c7, ap, bH, c8, aq, bI, c9, ar, bJ, da, as, bK, db, at, bL, dc int32
	var au, bM, dd, av, bN, de, aw, bO, df, ax, bP, dg, ay, bQ, dh, az int32
	var bR, di, aA, bS, dj, aB, bT, dk, aC, bU, dl, aD, bV, dm, aE, bW int32
	var dn, aF, bX, do, aG, bY, dp, aH, bZ, dq, aI, b0, dr, aJ, b1, ds int32
	var aK, b2, dt, aL, b3, b4, j, b5, e, du, b6, b7, dv, dw, dx, aM int32
	var aN, k, b8, b9, ca, cb, cc, cd, f, aO, dy, dz, dA, dB, dC, dD int32
	var dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT int32
	var dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, aP, aQ, l int32
	var ce, cf, cg, ch, ci, g int32
	_ = dx
	h = 0
	cj = m.G0
	b = cj - 336
	m.G0 = b
	base.MemoryFill(m, b+192, h, int32(144))
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == h {
		g = h
		goto a
	}
	ck = m.G1
	base.MemoryCopy(m, b+32, ck+718160, int32(148))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto g
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < n {
		aM = n
		goto h
	}
	if o == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 56344
	du = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = du
	if -1 < l2 {
		goto n
	}
	b6 = e + 5039
o:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b6
	if -1 < l2 {
		goto p
	}
	b7 = e + 21106
q:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b7
	dv = m.G13
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = m.Env.PyErr_Format(m, dw, e+104387, b)
	a = m.M
	aM = 0
h:
	aN = aM
r:
	k = *(*int32)(unsafe.Add(a, uint32(b+192+aN)))
	if k == 0 {
		goto c
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b8 {
		goto c
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b9
	if b9 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
c:
	ca = aN + 4
	if ca != 144 {
		aN = ca
		goto r
	}
	cb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cb {
		goto j
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cc
	if cc != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	cd = m.G1
	Fn5078(m, cd+56303, 1327, cd+1639)
	a = m.M
	g = h
a:
	m.G0 = b + 336
	return g
d:
	dy = *(*int32)(unsafe.Add(a, uint32(b)+192))
	dz = *(*int32)(unsafe.Add(a, uint32(b)+196))
	dA = *(*int32)(unsafe.Add(a, uint32(b)+200))
	dB = *(*int32)(unsafe.Add(a, uint32(b)+204))
	dC = *(*int32)(unsafe.Add(a, uint32(b)+208))
	dD = *(*int32)(unsafe.Add(a, uint32(b)+212))
	dE = *(*int32)(unsafe.Add(a, uint32(b)+216))
	dF = *(*int32)(unsafe.Add(a, uint32(b)+220))
	dG = *(*int32)(unsafe.Add(a, uint32(b)+224))
	dH = *(*int32)(unsafe.Add(a, uint32(b)+228))
	dI = *(*int32)(unsafe.Add(a, uint32(b)+232))
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+236))
	dK = *(*int32)(unsafe.Add(a, uint32(b)+240))
	dL = *(*int32)(unsafe.Add(a, uint32(b)+244))
	dM = *(*int32)(unsafe.Add(a, uint32(b)+248))
	dN = *(*int32)(unsafe.Add(a, uint32(b)+252))
	dO = *(*int32)(unsafe.Add(a, uint32(b)+256))
	dP = *(*int32)(unsafe.Add(a, uint32(b)+260))
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+264))
	dR = *(*int32)(unsafe.Add(a, uint32(b)+268))
	dS = *(*int32)(unsafe.Add(a, uint32(b)+272))
	dT = *(*int32)(unsafe.Add(a, uint32(b)+276))
	dU = *(*int32)(unsafe.Add(a, uint32(b)+280))
	dV = *(*int32)(unsafe.Add(a, uint32(b)+284))
	dW = *(*int32)(unsafe.Add(a, uint32(b)+288))
	dX = *(*int32)(unsafe.Add(a, uint32(b)+292))
	dY = *(*int32)(unsafe.Add(a, uint32(b)+296))
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+300))
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+304))
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+308))
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+312))
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+316))
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+320))
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+324))
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	aP = Fn5267(m, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, aO, d)
	a = m.M
	aQ = 0
s:
	l = *(*int32)(unsafe.Add(a, uint32(b+192+aQ)))
	if l == 0 {
		goto e
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ce {
		goto e
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cf
	if cf != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
e:
	cg = aQ + 4
	if cg != 144 {
		aQ = cg
		goto s
	}
	ch = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ch {
		g = aP
		goto a
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ci
	if ci != 0 {
		g = aP
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = aP
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = f
	aO = f
	goto d
g:
	switch l2 {
	case 0:
		goto t
	case 1:
		goto u
	default:
		goto m
	}
i:
	cl = m.G1
	cm = Fn5203(m, l3, l1+l2<<2, b+32, d, b+192, l2, o, cl+56344, 1)
	a = m.M
	if cm < 0 {
		aM = n
		goto h
	}
	cn = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if cn != 0 {
		goto v
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aS {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aS + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = q
v:
	co = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if co != 0 {
		goto x
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aT {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aT + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = r
x:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if cp != 0 {
		goto z
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aU {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aU + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = s
z:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if cq != 0 {
		goto B
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aV = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aV {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aV + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = t
B:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if cr != 0 {
		goto D
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aW = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aW {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aW + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = u
D:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if cs != 0 {
		goto F
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aX = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aX {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aX + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = v
F:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if ct != 0 {
		goto H
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aY = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aY {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aY + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = w
H:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if cu != 0 {
		goto J
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aZ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aZ {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aZ + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = x
J:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if cv != 0 {
		goto L
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+40))
	a0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = a0 + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = y
L:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if cw != 0 {
		goto N
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+44))
	a1 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a1 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = a1 + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = z
N:
	cx = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if cx != 0 {
		goto P
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+48))
	a2 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a2 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = a2 + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = A
P:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if cy != 0 {
		goto R
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+52))
	a3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a3 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = a3 + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = B
R:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if cz != 0 {
		goto T
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+56))
	a4 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a4 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = a4 + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = C
T:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if cA != 0 {
		goto V
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+60))
	a5 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a5 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = a5 + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = D
V:
	cB = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if cB != 0 {
		goto X
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+64))
	a6 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a6 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = a6 + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = E
X:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if cC != 0 {
		goto Z
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+68))
	a7 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a7 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = a7 + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = F
Z:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if cD != 0 {
		goto ab
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+72))
	a8 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a8 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = a8 + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = G
ab:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if cE != 0 {
		goto ad
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+76))
	a9 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a9 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = a9 + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = H
ad:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if cF != 0 {
		goto af
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+80))
	ba = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ba {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ba + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = I
af:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if cG != 0 {
		goto ah
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+84))
	bb = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bb {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bb + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = J
ah:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if cH != 0 {
		goto aj
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+88))
	bc = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bc {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bc + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = K
aj:
	cI = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if cI != 0 {
		goto al
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+92))
	bd = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bd {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bd + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = L
al:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if cJ != 0 {
		goto an
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+96))
	be = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < be {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = be + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = N
an:
	cK = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if cK != 0 {
		goto ap
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+100))
	bf = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bf {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bf + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = O
ap:
	cL = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if cL != 0 {
		goto ar
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+104))
	bg = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bg {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bg + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = P
ar:
	cM = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if cM != 0 {
		goto at
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+108))
	bh = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bh {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bh + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = Q
at:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if cN != 0 {
		goto av
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+112))
	bi = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bi {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bi + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = R
av:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if cO != 0 {
		goto ax
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+116))
	bj = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bj {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bj + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = S
ax:
	cP = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if cP != 0 {
		goto az
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+120))
	bk = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bk {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bk + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = T
az:
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if cQ != 0 {
		goto aB
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+124))
	bl = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bl {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bl + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = U
aB:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if cR != 0 {
		goto aD
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+128))
	bm = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bm {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bm + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = V
aD:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+316))
	if cS != 0 {
		goto aF
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+132))
	bn = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bn {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bn + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = W
aF:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if cT != 0 {
		goto aH
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+136))
	bo = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bo {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bo + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = X
aH:
	cU = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if cU != 0 {
		goto aJ
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+140))
	bp = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bp {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bp + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = Y
aJ:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if cV != 0 {
		goto aL
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+144))
	bq = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bq {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bq + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = Z
aL:
	br = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if br != 0 {
		aO = br
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+148))
	bs = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bs {
		f = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bs + 1
	f = i
	goto b
l:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aR {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aR + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = p
	goto i
f:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ad
	cW = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if cW != 0 {
		goto aO
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bw {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bw + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ae
aO:
	cX = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if cX != 0 {
		goto aQ
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bx = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bx {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bx + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = af
aQ:
	cY = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if cY != 0 {
		goto aS
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+20))
	by = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < by {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = by + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ag
aS:
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if cZ != 0 {
		goto aU
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bz = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bz {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bz + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ah
aU:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if c0 != 0 {
		goto aW
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bA = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bA {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bA + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ai
aW:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if c1 != 0 {
		goto aY
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bB = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bB {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bB + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = aj
aY:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if c2 != 0 {
		goto a0
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bC = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bC {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bC + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ak
a0:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if c3 != 0 {
		goto a2
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bD = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bD {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bD + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = al
a2:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if c4 != 0 {
		goto a4
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bE = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bE {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bE + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = am
a4:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if c5 != 0 {
		goto a6
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bF = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bF {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bF + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = an
a6:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if c6 != 0 {
		goto a8
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bG = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bG {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bG + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = ao
a8:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if c7 != 0 {
		goto ba
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bH = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bH {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bH + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ap
ba:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if c8 != 0 {
		goto bc
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bI = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bI {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bI + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aq
bc:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if c9 != 0 {
		goto be
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bJ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bJ {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bJ + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ar
be:
	da = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if da != 0 {
		goto bg
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+68))
	bK = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bK {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bK + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = as
bg:
	db = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if db != 0 {
		goto bi
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+72))
	bL = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bL {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bL + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = at
bi:
	dc = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if dc != 0 {
		goto bk
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+76))
	bM = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bM {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bM + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = au
bk:
	dd = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if dd != 0 {
		goto bm
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+80))
	bN = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bN {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bN + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = av
bm:
	de = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if de != 0 {
		goto bo
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+84))
	bO = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bO {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bO + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = aw
bo:
	df = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if df != 0 {
		goto bq
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+88))
	bP = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bP {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bP + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = ax
bq:
	dg = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if dg != 0 {
		goto bs
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+92))
	bQ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bQ {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bQ + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = ay
bs:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if dh != 0 {
		goto bu
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+96))
	bR = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bR {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bR + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = az
bu:
	di = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if di != 0 {
		goto bw
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+100))
	bS = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bS {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bS + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = aA
bw:
	dj = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if dj != 0 {
		goto by
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+104))
	bT = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bT {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bT + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = aB
by:
	dk = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if dk != 0 {
		goto bA
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+108))
	bU = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bU {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bU + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = aC
bA:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if dl != 0 {
		goto bC
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+112))
	bV = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bV {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bV + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = aD
bC:
	dm = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if dm != 0 {
		goto bE
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+116))
	bW = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bW {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bW + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = aE
bE:
	dn = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if dn != 0 {
		goto bG
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)+120))
	bX = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bX {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bX + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = aF
bG:
	do = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if do != 0 {
		goto bI
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+124))
	bY = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bY {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bY + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = aG
bI:
	dp = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if dp != 0 {
		goto bK
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+128))
	bZ = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bZ {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bZ + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = aH
bK:
	dq = *(*int32)(unsafe.Add(a, uint32(b)+316))
	if dq != 0 {
		goto bM
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+132))
	b0 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < b0 {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = b0 + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = aI
bM:
	dr = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if dr != 0 {
		goto bO
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+136))
	b1 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < b1 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = b1 + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = aJ
bO:
	ds = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if ds != 0 {
		goto bQ
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+140))
	b2 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < b2 {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = b2 + 1
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = aK
bQ:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if dt != 0 {
		goto bS
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+144))
	b3 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < b3 {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = b3 + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = aL
bS:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if b4 != 0 {
		aO = b4
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+148))
	b5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b5 {
		f = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = b5 + 1
	f = j
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(ac))) = bv + 1
	ad = ac
	goto f
t:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bu {
		ad = ab
		goto f
	}
	ac = ab
	bv = bu
	goto k
u:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	bt = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bt < 1073741824 {
		ac = aa
		bv = bt
		goto k
	}
	ad = aa
	goto f
n:
	b6 = e + 4536
	goto o
p:
	b7 = e + 104795
	goto q
}
func Fn5825(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dP, b, bv, dQ, ab, bw, aV, bx, aW, by, dR, dS, aX, bz, aY, bA int32
	var ac, dT, dU, dV, dW, dX, bB, aZ, a0, bC, dY, bD, bE, a1, D, E int32
	var dZ, d0, d1, d2, bF, f, bG, s, bH, d3, d4, bI, bJ, bK, bL, a2 int32
	var d5, d6, c, bM, bN, bO, bP, bQ, bR, d7, a3, d8, K, bS, bT, d9 int32
	var ea, eb, bU, k, bV, ec, ed, bW, ee, ef, eg, F, bX, eh, ei, a4 int32
	var a5, bY, bZ, b0, b1, L, G, b2, b3, N, b4, b5, b6, b7, b8, b9 int32
	var ej, ek, h, ca, cb, cc, cd, ce, el, ad, em, en, a6, eo, ep, i int32
	var cf, cg, ae, af, ag, ah, eq, er, es, ch, ci, cj, ai, et, a7, l int32
	var ck, O, g, eu, cl, aj, t, u, a8, cm, ev, d, cn, co, ew, ex int32
	var cp, cq, ak, cr, ey, cs, a9, ct, cu, P, ez, eA, eB, eC, ba, cv int32
	var cw, cx, eD, eE, eF, al, cy, bb, cz, cA, bc, cB, Q, R, cC, cD int32
	var am, j, cE, cF, eG, bd, q, S, cG, eH, eI, cH, cI, cJ, cK, cL int32
	var e, n, cM, cN, cO, cP, eJ, T, eK, eL, be, eM, eN, eO, eP, cQ int32
	var o, eQ, eR, eS, eT, eU, bf, cR, cS, cT, cU, bg, bh, cV, cW, cX int32
	var cY, cZ, eV, eW, eX, eY, r, c0, c1, c2, c3, c4, c5, eZ, U, V int32
	var c6, e0, an, ao, c7, c8, v, ap, aq, ar, c9, da, db, dc, dd, e1 int32
	var de, df, e2, e3, e4, H, I, J, bi, bj, bk, bl, bm, bn, dg, as int32
	var at, au, av, aw, ax, W, ay, dh, di, dj, bo, bp, X, az, aA, aB int32
	var aC, aD, aE, aF, aG, dk, dl, w, x, aH, aI, aJ, aK, y, dm, dn int32
	var do, dp, dq, dr, ds, dt, du, dv, dw, dx, bq, br, bs, bt, bu, aL int32
	var aM, aN, aO, aP, dy, dz, z, A, p, B, C, dA, dB, dC, dD, dE int32
	var dF, aQ, dG, dH, aR, dI, dJ, Y, aS, e5, e6, e7, aT, dK, dL, aU int32
	var dM, dN, dO, Z, aa int32
	var e8 int64
	_, _, _, _, _ = dV, eC, eF, e4, e7
	dP = m.G0
	b = dP - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 0
	bv = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dQ
	e8 = *(*int64)(unsafe.Add(a, uint32(bv)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e8
	if l3 == 0 {
		goto D
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ab < 0 {
		goto e
	}
	if ab == 0 {
		goto D
	}
	bw = l1 + l2<<2
	switch l2 {
	case 0:
		goto aj
	case 1:
		goto E
	case 2:
		goto ak
	default:
	}
al:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ac + 19514
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ac + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac + 21106
	dT = m.G13
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = m.Env.PyErr_Format(m, dU, ac+104387, b+48)
	a = m.M
f:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aU == 0 {
		goto n
	}
	dM = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < dM {
		goto n
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = dN
	if dN != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
n:
	dO = m.G1
	Fn5516(m, dO+19474, 2502, dO+2659)
	a = m.M
	Z = b
	aa = 0
g:
	m.G0 = Z + 128
	return aa
e:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aT == 0 {
		goto f
	}
	dK = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dK {
		goto f
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = dL
	if dL != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	aS = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aS + 19514
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aS + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aS + 21106
	e5 = m.G13
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = m.Env.PyErr_Format(m, e6, aS+104387, b+80)
	a = m.M
	goto e
am:
	Y = D + 2
	goto c
an:
	Y = D + 3
	goto c
h:
	f = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bG {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bG + 1
ao:
	s = *(*int32)(unsafe.Add(a, uint32(b)+120))
	bH = 0
	d3 = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[67])))
	bI = m.Env.PySequence_Contains(m, f, d4)
	a = m.M
	if bH <= bI {
		goto ap
	}
	bJ = 0
	ae = f
	af = bJ
	ag = bJ
	ah = 2511
o:
	ds = ae
	dt = af
	du = 0
	dv = ag
	dw = ah
aq:
	dx = m.G1
	Fn5516(m, dx+19474, dw, dx+2659)
	a = m.M
	bq = ds
	br = dt
	bs = du
	bt = dv
	bu = bH
ar:
	if bt == 0 {
		z = bq
		A = br
		p = b
		B = bs
		C = bu
		goto p
	}
	aL = bq
	aM = br
	aN = bs
	aO = bt
	aP = bu
as:
	dy = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dy {
		z = aL
		A = aM
		p = b
		B = aN
		C = aP
		goto p
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dz
	if dz != 0 {
		z = aL
		A = aM
		p = b
		B = aN
		C = aP
		goto p
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	z = aL
	A = aM
	p = b
	B = aN
	C = aP
p:
	if A == 0 {
		goto q
	}
	dA = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dA {
		goto q
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dB
	if dB != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
q:
	if B == 0 {
		goto r
	}
	dC = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dC {
		goto r
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dD
	if dD != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
r:
	if z == 0 {
		goto s
	}
	dE = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dE {
		goto s
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dF
	if dF != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
s:
	aQ = *(*int32)(unsafe.Add(a, uint32(p)+120))
	if aQ == 0 {
		goto t
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dG {
		goto t
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dH
	if dH != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
t:
	aR = *(*int32)(unsafe.Add(a, uint32(p)+124))
	if aR == 0 {
		Z = p
		aa = C
		goto g
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dI {
		Z = p
		aa = C
		goto g
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = dJ
	if dJ != 0 {
		Z = p
		aa = C
		goto g
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	Z = p
	aa = C
	goto g
F:
	bB = (2 - l2) & 3
	if bB == 0 {
		a1 = l2
		goto at
	}
	aZ = l2
	a0 = b + 120 + l2<<2
	bC = bB
au:
	dY = *(*int32)(unsafe.Add(a, uint32(a0)))
	if dY == 0 {
		Y = aZ
		goto c
	}
	bD = aZ + 1
	bE = bC + -1
	if bE != 0 {
		aZ = bD
		a0 = a0 + 4
		bC = bE
		goto au
	}
	a1 = bD
at:
	if uint32(l2+1) < 3 {
		goto h
	}
	D = a1
	E = b + 120 + a1<<2
av:
	dZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if dZ == 0 {
		Y = D
		goto c
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if d0 != 0 {
		goto aw
	}
	Y = D + 1
	goto c
aj:
	dW = m.G1
	dX = Fn5653(m, l3, bw, b+104, b+120, l2, ab, dW+19514)
	a = m.M
	if dX < 0 {
		goto e
	}
	goto F
D:
	if l2 != 2 {
		goto al
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	bz = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bz {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bz + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bA {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bA + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aY
	goto h
E:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)))
	by = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < by {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = by + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aW
	dR = m.G1
	dS = Fn5653(m, l3, bw, b+104, b+120, l2, ab, dR+19514)
	a = m.M
	if dS < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto F
ak:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bx {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bx + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aV
	goto E
aw:
	d1 = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if d1 == 0 {
		goto am
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(E+12)))
	if d2 == 0 {
		goto an
	}
	bF = D + 4
	if bF != 2 {
		D = bF
		E = E + 16
		goto av
	}
	goto h
i:
	if w == 0 {
		goto u
	}
	dm = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dm {
		goto u
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dn
	if dn != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
u:
	if x == 0 {
		goto v
	}
	do = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < do {
		goto v
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dp
	if dp != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
v:
	if y == 0 {
		goto w
	}
	dq = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dq {
		goto w
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dr
	if dr != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
w:
	ds = c
	dt = aK
	du = aI
	dv = aH
	dw = aJ
	goto aq
G:
	dk = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dk {
		w = az
		x = aB
		aH = aC
		aI = aD
		aJ = aE
		aK = aF
		y = aG
		goto i
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dl
	if dl != 0 {
		w = az
		x = aB
		aH = aC
		aI = aD
		aJ = aE
		aK = aF
		y = aG
		goto i
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	w = az
	x = aB
	aH = aC
	aI = aD
	aJ = aE
	aK = aF
	y = aG
	goto i
x:
	X = 0
	az = X
	aA = s
	aB = bo
	aC = X
	aD = X
	aE = bp
	aF = X
	aG = X
	goto G
H:
	bo = 0
	bp = 2515
	goto x
I:
	aL = c
	aM = 0
	aN = 0
	aO = dj
	aP = c
	goto as
y:
	dh = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dh {
		goto J
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = di
	if di != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
J:
	if at == 0 {
		w = as
		x = au
		aH = h
		aI = av
		aJ = aw
		aK = ax
		y = ay
		goto i
	}
	az = as
	aA = at
	aB = au
	aC = h
	aD = av
	aE = aw
	aF = ax
	aG = ay
	goto G
z:
	dg = 0
	as = bi
	at = bj
	au = dg
	av = bk
	aw = bl
	ax = bm
	W = bn
	ay = dg
	goto y
a:
	bi = H
	bj = I
	bk = u
	bl = J
	bm = t
	bn = g
	goto z
K:
	db = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < db {
		goto L
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dc
	if dc != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
L:
	dd = 0
	e1 = Fn5676(m)
	a = m.M
	if e1 != 0 {
		H = dd
		I = q
		J = am
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = da
	de = m.G1
	if q != 0 {
		goto aB
	}
	df = 21106
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = de + df
	e2 = m.G26
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = m.Env.PyErr_Format(m, e3, de+41674, b+32)
	a = m.M
	H = dd
	I = q
	J = am
	goto a
j:
	c9 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c9 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = c9 + 1
aD:
	bq = v
	br = ap
	bs = aq
	bt = ar
	bu = v
	goto ar
aE:
	eq = *(*int32)(unsafe.Add(a, uint32(i)+4))
	er = m.G37
	if eq != er {
		goto M
	}
	es = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, i)
	a = m.M
	if es == 0 {
		goto M
	}
	ch = *(*int32)(unsafe.Add(a, uint32(i)))
	if ch <= 1073741823 {
		goto aF
	}
	g = i
k:
	eu = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 1 <= eu {
		goto aG
	}
	cl = 0
	an = cl
	ao = cl
aH:
	c7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c7 {
		v = c
		ap = an
		aq = ao
		ar = h
		goto j
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c8
	if c8 != 0 {
		v = c
		ap = an
		aq = ao
		ar = h
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	v = c
	ap = an
	aq = ao
	ar = h
	goto j
ap:
	if bI != 1 {
		bK = 0
		v = f
		ap = bK
		aq = 0
		ar = bK
		goto j
	}
	bL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bL {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bL + 1
aI:
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a2
	d5 = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f
	c = m.Env.PyObject_VectorcallMethod(m, d6, b+104, int32(-2147483647), a2)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bM {
		goto N
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bN
	if bN != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
N:
	if c == 0 {
		ae = f
		af = 0
		ag = a2
		ah = 2513
		goto o
	}
	bO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bO {
		goto O
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bP
	if bP != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
O:
	bQ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bQ {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bQ + 1
aJ:
	bR = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[69])))
	a3 = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[70])))
	d8 = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, d7, a3, d8)
	a = m.M
	if K == 0 {
		goto aK
	}
	bS = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bS {
		k = K
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bS + 1
	k = K
P:
	bV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ec = m.G10
	ed = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[67])))
	if bV == ec {
		goto aL
	}
	ee = m.G38
	if bV != ee {
		goto aM
	}
aL:
	ef = Fn5674(m, c, bW)
	a = m.M
	F = ef
aN:
	bX = 2515
	if F == 0 {
		bo = k
		bp = bX
		goto x
	}
	eh = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ei = m.G22
	if eh == ei {
		goto aO
	}
	L = k
	G = 0
	b2 = b + 108
	b3 = -2147483647
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = G
	N = Fn5509(m, L, b2, b3)
	a = m.M
	if G == 0 {
		goto A
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b4 {
		goto A
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = b5
	if b5 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
A:
	b6 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b6 {
		goto Q
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = b7
	if b7 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
Q:
	b8 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b8 {
		goto R
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = b9
	if b9 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
R:
	if N != 0 {
		goto aQ
	}
	bo = 0
	bp = bX
	goto x
aK:
	bT = m.Env.PyErr_Occurred(m)
	a = m.M
	if bT == 0 {
		goto aR
	}
	d9 = m.G17
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = m.Env.PyErr_GivenExceptionMatches(m, bT, ea)
	a = m.M
	if eb == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aR:
	bU = Fn5519(m, a3)
	a = m.M
	if bU == 0 {
		goto H
	}
	k = bU
	goto P
aM:
	eg = m.Env.PyObject_GetItem(m, c, bW)
	a = m.M
	F = eg
	goto aN
aO:
	a4 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bY {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bY + 1
aS:
	bZ = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < bZ {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = bZ + 1
aT:
	b0 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b0 {
		goto S
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b1
	if b1 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
S:
	L = a4
	G = a5
	b2 = b + 104
	b3 = 2
	goto aP
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = N
	ej = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = s
	h = m.Env.PyObject_VectorcallMethod(m, ek, b+104, int32(-2147483646), int32(0))
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ca {
		goto T
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cb
	if cb != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
T:
	cc = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cc {
		goto U
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cd
	if cd != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
U:
	if h == 0 {
		ce = 0
		ae = c
		af = ce
		ag = ce
		ah = 2515
		goto o
	}
	el = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if h != el {
		goto aU
	}
	em = m.G5
	if 1073741823 < ad {
		dj = em
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ad + 1
	en = m.G5
	dj = en
	goto I
aU:
	if 1073741823 < ad {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ad + 1
aV:
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a6
	eo = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	i = m.Env.PyObject_VectorcallMethod(m, ep, b+104, int32(-2147483647), a6)
	a = m.M
	cf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cf {
		goto V
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cg
	if cg != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
V:
	if i != 0 {
		goto aE
	}
	ae = c
	af = a6
	ag = h
	ah = 2521
	goto o
W:
	if 1073741823 < a7 {
		goto X
	}
	ck = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ck
	if ck != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
X:
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < O {
		g = l
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = O + 1
	if O == 1073741823 {
		g = l
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = O
	if O != 0 {
		g = l
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	g = l
	goto k
M:
	cj = m.Env.PySequence_List(m, i)
	a = m.M
	if cj != 0 {
		goto aW
	}
	ai = 0
	bi = ai
	bj = ai
	bk = ai
	bl = 2521
	bm = ai
	bn = i
	goto z
aF:
	ci = ch + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = ci
	a7 = ci
	l = i
	goto W
aW:
	et = *(*int32)(unsafe.Add(a, uint32(i)))
	a7 = et
	l = cj
	goto W
aG:
	aj = 0
	t = aj
	u = aj
	a8 = aj
	cm = aj
aX:
	ev = *(*int32)(unsafe.Add(a, uint32(g)+12))
	d = *(*int32)(unsafe.Add(a, uint32(ev+a8)))
	cn = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cn {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cn + 1
aY:
	co = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ew = m.G32
	if co == ew {
		goto aZ
	}
	ex = m.G37
	if co != ex {
		goto a0
	}
	cp = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cp != 2 {
		P = cp
		goto Y
	}
	cq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(cq)))
	cr = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cr {
		cs = cq
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = cr + 1
	ey = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cs = ey
a1:
	a9 = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(a9)))
	if ct <= 1073741823 {
		cA = ak
		bc = a9
		cB = ct
		goto Z
	}
	Q = ak
	R = a9
aa:
	cC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cC {
		e = Q
		n = R
		goto l
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cD
	if cD == 0 {
		cJ = d
		cK = Q
		cL = R
		goto ab
	}
	e = Q
	n = R
l:
	if t == 0 {
		goto B
	}
	cM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cM {
		goto B
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cN
	if cN != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
B:
	if u == 0 {
		goto C
	}
	cO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cO {
		goto C
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cP
	if cP != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
C:
	eJ = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[67])))
	eK = m.G5
	if T != eK {
		goto a2
	}
	eL = m.G5
	if e != eL {
		goto m
	}
b:
	c6 = cm + 1
	e0 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if c6 < e0 {
		t = e
		u = n
		a8 = a8 + 4
		cm = c6
		goto aX
	}
	an = e
	ao = n
	goto aH
ab:
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
	e = cK
	n = cL
	goto l
a0:
	am = 2521
	j = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if j != 0 {
		goto a3
	}
	H = d
	I = 0
	J = am
	goto a
Z:
	*(*int32)(unsafe.Add(a, uint32(bc))) = cB + 1
	Q = cA
	R = bc
	goto aa
a4:
	al = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cy = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cy {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = cy + 1
a5:
	bb = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cz = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741824 <= cz {
		Q = al
		R = bb
		goto aa
	}
	cA = al
	bc = bb
	cB = cz
	goto Z
Y:
	if P < 3 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	ez = m.G1
	eA = m.G26
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = m.Env.PyErr_Format(m, eB, ez+104471, b)
	a = m.M
	H = d
	I = 0
	J = 2521
	goto a
aZ:
	cu = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cu == 2 {
		goto a4
	}
	P = cu
	goto Y
a6:
	ba = 0
	cv = 2521
	if P < ba {
		H = d
		I = ba
		J = cv
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = P
	cw = m.G1
	if P == 1 {
		goto a7
	}
	cx = 21106
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cw + cx
	eD = m.G26
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = m.Env.PyErr_Format(m, eE, cw+41674, b+16)
	a = m.M
	H = d
	I = ba
	J = cv
	goto a
a7:
	cx = 104795
	goto a8
a3:
	cE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cE {
		goto ac
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cF
	if cF != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ac:
	eG = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(eG)+112))
	q = m.T0[bd].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if q == 0 {
		da = 0
		goto K
	}
	S = m.T0[bd].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if S == 0 {
		da = 1
		goto K
	}
	cG = 0
	eH = m.T0[bd].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	eI = Fn5680(m, eH, 2)
	a = m.M
	if !(cG <= eI) {
		as = cG
		at = q
		au = S
		av = u
		aw = am
		ax = t
		W = g
		ay = j
		goto y
	}
	cH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cH {
		e = q
		n = S
		goto l
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cI
	if cI != 0 {
		e = q
		n = S
		goto l
	}
	cJ = j
	cK = q
	cL = S
	goto ab
d:
	bi = U
	bj = 0
	bk = n
	bl = V
	bm = e
	bn = g
	goto z
ad:
	if cU != 0 {
		goto b
	}
	bg = 0
	bh = 2524
	cV = m.Env.PySequence_Contains(m, h, e)
	a = m.M
	if cV < bg {
		U = bg
		V = bh
		goto d
	}
	if cV != 1 {
		goto b
	}
	cW = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+52))
	cY = *(*int32)(unsafe.Add(a, uint32(cW)+56))
	if cY == 0 {
		goto ae
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	if cZ == 0 {
		goto ae
	}
	eV = m.T0[cZ].(func(*base.Module, int32, int32) int32)(m, h, e)
	a = m.M
	r = eV
af:
	if r == 0 {
		U = bg
		V = bh
		goto d
	}
	c0 = 0
	c1 = Fn5654(m, r, n)
	a = m.M
	if c0 <= c1 {
		goto a9
	}
	c2 = 0
	as = r
	at = c2
	au = c2
	av = n
	aw = bh
	ax = e
	W = g
	ay = c0
	goto y
m:
	cQ = 2522
	o = m.Env.PyObject_RichCompare(m, e, T, int32(2))
	a = m.M
	if o != 0 {
		goto ba
	}
	U = 0
	V = cQ
	goto d
a2:
	be = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eM = m.G23
	if be == eM {
		goto m
	}
	eN = m.G24
	if be != eN {
		goto bb
	}
	if e == T {
		goto b
	}
	goto m
bb:
	eO = m.G25
	if be != eO {
		goto m
	}
	if e == T {
		goto b
	}
	eP = m.Env.PyUnicode_Equal(m, e, T)
	a = m.M
	cU = base.B2i32(eP != 0)
	goto ad
ba:
	eQ = m.G12
	if o == eQ {
		goto ag
	}
	eR = m.G11
	if o == eR {
		goto ag
	}
	eS = m.G5
	if o != eS {
		goto bc
	}
ag:
	eT = m.G12
	bf = base.B2i32(o == eT)
bd:
	cR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cR {
		goto ah
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cS
	if cS != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ah:
	cT = 0
	if bf < cT {
		U = cT
		V = cQ
		goto d
	}
	cU = bf
	goto ad
bc:
	eU = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	bf = eU
	goto bd
ae:
	if cX == 0 {
		goto be
	}
	eW = *(*int32)(unsafe.Add(a, uint32(cX)+12))
	if eW != 0 {
		eX = Fn5520(m, h, e)
		a = m.M
		r = eX
		goto af
	}
be:
	eY = Fn5521(m, h, e)
	a = m.M
	r = eY
	goto af
a9:
	c3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < c3 {
		goto ai
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = c4
	if c4 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ai:
	if c1 == 0 {
		goto b
	}
	c5 = 0
	eZ = m.Env.PyObject_DelItem(m, c, e)
	a = m.M
	if c5 <= eZ {
		goto b
	}
	U = c5
	V = 2525
	goto d
aB:
	df = 104795
	goto aC
}
func Fn6073(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dd, b, aX, de, O, aY, ar, aZ, as, a0, df, dg, at, a1, au, a2 int32
	var P, dh, di, dj, dk, dl, a3, av, aw, a4, dm, a5, a6, ax, x, y int32
	var dn, do, dp, dq, a7, a8, a9, n, dr, ay, s, ds, ba, az, bb, aA int32
	var bc, dt, Q, e, f, bd, be, du, aB, dv, D, bf, bg, dw, dx, dy int32
	var aC, o, dz, dA, R, S, bh, bi, bj, bk, z, E, bl, bm, A, bn int32
	var bo, bp, bq, br, T, bs, bt, bu, bv, bw, bx, U, by, bz, bA, V int32
	var bB, bC, aD, F, dB, t, p, dC, bD, dD, dE, dF, dG, dH, aE, bE int32
	var aF, bF, dI, bG, aG, bH, dJ, dK, aH, dL, W, bI, X, bJ, bK, bL int32
	var Y, bM, bN, bO, bP, bQ, bR, G, dM, aI, u, dN, bS, aJ, bT, Z int32
	var bU, bV, bW, bX, aK, bY, bZ, b0, aL, b1, b2, aM, b3, dO, aN, j int32
	var k, b4, b5, dP, aO, dQ, H, b6, b7, dR, dS, dT, aP, q, dU, dV int32
	var aa, ab, b8, b9, ca, cb, B, I, cc, cd, C, ce, cf, cg, ch, ci int32
	var ac, cj, ck, cl, cm, cn, co, ad, cp, cq, l, ae, cr, cs, ct, cu int32
	var dW, af, v, r, dX, cv, dY, dZ, d0, d1, d2, aQ, cw, aR, cx, d3 int32
	var cy, aS, cz, d4, d5, aT, ag, d6, aU, d7, J, cA, cB, d8, d9, ea int32
	var cC, g, eb, cD, ec, cE, aV, ed, ee, cF, ef, eg, eh, ei, cG, K int32
	var cH, cI, ah, aW, cJ, cK, c, d, cL, ai, cM, cN, cO, cP, cQ, cR int32
	var cS, cT, cU, i, w, aj, cV, cW, ak, cX, cY, al, cZ, c0, c1, c2 int32
	var c3, h, am, c4, c5, an, c6, c7, L, ao, ej, ek, el, ap, c8, c9 int32
	var aq, da, db, dc, N int32
	var em int64
	_, _ = dj, el
	dd = m.G0
	b = dd - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aX = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = de
	em = *(*int64)(unsafe.Add(a, uint32(aX)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = em
	if l3 == 0 {
		goto K
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto g
	}
	if O == 0 {
		goto K
	}
	aY = l1 + l2<<2
	switch l2 {
	case 0:
		goto Z
	case 1:
		goto L
	case 2:
		goto aa
	default:
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = P + 72120
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P + 21106
	dh = m.G13
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_Format(m, di, P+104387, b)
	a = m.M
h:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aq == 0 {
		goto n
	}
	da = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < da {
		goto n
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = db
	if db != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
n:
	dc = m.G1
	Fn5905(m, dc+71768, 1227, dc+1278)
	a = m.M
	N = 0
i:
	m.G0 = b + 96
	return N
g:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ap == 0 {
		goto h
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c8 {
		goto h
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = c9
	if c9 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	goto h
f:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ao = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ao + 72120
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ao + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ao + 21106
	ej = m.G13
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = m.Env.PyErr_Format(m, ek, ao+104387, b+32)
	a = m.M
	goto g
ac:
	L = x + 2
	goto f
ad:
	L = x + 3
	goto f
j:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	a9 = b + 60
	n = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dr = *(*int32)(unsafe.Add(a, uint32(n)+92))
	ay = dr
ae:
	s = *(*int32)(unsafe.Add(a, uint32(ay)))
	if s == 0 {
		goto af
	}
	ds = m.G5
	if s != ds {
		goto ag
	}
af:
	ba = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	if ba != 0 {
		ay = ba
		goto ae
	}
	az = 0
	Q = az
	e = az
	f = az
ah:
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bd
	be = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[75])))
	aB = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[76])))
	dv = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, du, aB, dv)
	a = m.M
	if D == bd {
		goto ai
	}
	bf = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bf {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bf + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
	o = D
ak:
	dz = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dA = m.G22
	if dz == dA {
		goto al
	}
	z = 0
	E = o
	bl = -2147483647
	bm = a9
am:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	A = Fn5898(m, E, bm, bl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = A
	if z == 0 {
		goto o
	}
	bn = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bn {
		goto o
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bo
	if bo != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	bp = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bp {
		goto M
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bq
	if bq != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
M:
	if A == 0 {
		goto an
	}
	br = *(*int32)(unsafe.Add(a, uint32(n)+92))
	T = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(br))) = Q
	if T == 0 {
		goto p
	}
	bs = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bs {
		goto p
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bt
	if bt != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
p:
	if f == 0 {
		goto q
	}
	bu = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bu {
		goto q
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bv
	if bv != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	if e == 0 {
		h = A
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bw {
		h = A
		goto b
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bx
	if bx != 0 {
		h = A
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = A
b:
	am = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if am == 0 {
		goto r
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < c4 {
		goto r
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = c5
	if c5 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
r:
	an = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if an == 0 {
		N = h
		goto i
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c6 {
		N = h
		goto i
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c7
	if c7 != 0 {
		N = h
		goto i
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	N = h
	goto i
N:
	a3 = (2 - l2) & 3
	if a3 == 0 {
		ax = l2
		goto ao
	}
	av = l2
	aw = b + 72 + l2<<2
	a4 = a3
ap:
	dm = *(*int32)(unsafe.Add(a, uint32(aw)))
	if dm == 0 {
		L = av
		goto f
	}
	a5 = av + 1
	a6 = a4 + -1
	if a6 != 0 {
		av = a5
		aw = aw + 4
		a4 = a6
		goto ap
	}
	ax = a5
ao:
	if uint32(l2+1) < 3 {
		goto j
	}
	x = ax
	y = b + 72 + ax<<2
aq:
	dn = *(*int32)(unsafe.Add(a, uint32(y)))
	if dn == 0 {
		L = x
		goto f
	}
	do = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if do != 0 {
		goto ar
	}
	L = x + 1
	goto f
Z:
	dk = m.G1
	dl = Fn5962(m, l3, aY, b+56, b+72, l2, O, dk+72120)
	a = m.M
	if dl < 0 {
		goto g
	}
	goto N
K:
	if l2 != 2 {
		goto ab
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	a1 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < a1 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = a1 + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = at
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < a2 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = a2 + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = au
	goto j
L:
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	a0 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < a0 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = a0 + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = as
	df = m.G1
	dg = Fn5962(m, l3, aY, b+56, b+72, l2, O, df+72120)
	a = m.M
	if dg < 0 {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto N
aa:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aZ {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aZ + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ar
	goto L
ar:
	dp = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if dp == 0 {
		goto ac
	}
	dq = *(*int32)(unsafe.Add(a, uint32(y+12)))
	if dq == 0 {
		goto ad
	}
	a7 = x + 4
	if a7 != 2 {
		x = a7
		y = y + 16
		goto aq
	}
	goto j
ag:
	bb = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bb {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bb + 1
aw:
	aA = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bc {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bc + 1
ax:
	dt = m.Env.PyException_GetTraceback(m, s)
	a = m.M
	Q = s
	e = dt
	f = aA
	goto ah
d:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bA
	V = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if V == bA {
		goto s
	}
	bB = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bB {
		goto s
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bC
	if bC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
s:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aD
	F = *(*int32)(unsafe.Add(a, uint32(n)+88))
	dB = m.G26
	if F == aD {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(F)+4))
	p = *(*int32)(unsafe.Add(a, uint32(dB)))
	if t != p {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(n)+88)) = 0
	X = F
az:
	bJ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bJ {
		goto t
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bK
	if bK != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
t:
	bL = *(*int32)(unsafe.Add(a, uint32(n)+92))
	Y = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = Q
	if Y == 0 {
		goto u
	}
	bM = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bM {
		goto u
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bN
	if bN != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
u:
	if f == 0 {
		goto v
	}
	bO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bO {
		goto v
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bP
	if bP != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	if e == 0 {
		goto w
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bQ {
		goto w
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bR
	if bR != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	G = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dM = *(*int32)(unsafe.Add(a, uint32(G)+92))
	aI = dM
aA:
	u = *(*int32)(unsafe.Add(a, uint32(aI)))
	if u == 0 {
		goto aB
	}
	dN = m.G5
	if u != dN {
		goto aC
	}
aB:
	bS = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	if bS != 0 {
		aI = bS
		goto aA
	}
	aJ = 0
	aN = aJ
	j = aJ
	k = aJ
aD:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b4
	b5 = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[75])))
	aO = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[77])))
	dQ = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, dP, aO, dQ)
	a = m.M
	if H == b4 {
		goto aE
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b6 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = b6 + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	q = H
aG:
	dU = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dV = m.G22
	if dU == dV {
		goto aH
	}
	B = 0
	I = q
	cc = -2147483647
	cd = a9
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	C = Fn5898(m, I, cd, cc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	if B == 0 {
		goto x
	}
	ce = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ce {
		goto x
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cf
	if cf != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	cg = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cg {
		goto O
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ch
	if ch != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
O:
	if C == 0 {
		goto aJ
	}
	ci = *(*int32)(unsafe.Add(a, uint32(G)+92))
	ac = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = aN
	if ac == 0 {
		goto y
	}
	cj = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cj {
		goto y
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ck
	if ck != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
y:
	if k == 0 {
		goto z
	}
	cl = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cl {
		goto z
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cm
	if cm != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
z:
	if j == 0 {
		h = C
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cn {
		h = C
		goto b
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = co
	if co != 0 {
		h = C
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	h = C
	goto b
ai:
	bg = m.Env.PyErr_Occurred(m)
	a = m.M
	if bg == 0 {
		goto aK
	}
	dw = m.G17
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = m.Env.PyErr_GivenExceptionMatches(m, bg, dx)
	a = m.M
	if dy == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aK:
	aC = Fn5908(m, aB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aC
	if aC == 0 {
		goto d
	}
	o = aC
	goto ak
al:
	R = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = R
	S = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bh {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bh + 1
aL:
	bi = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bi {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bi + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = S
	bj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bj {
		goto P
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bk
	if bk != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
P:
	z = R
	E = S
	bl = 2
	bm = b + 56
	goto am
an:
	U = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if U == 0 {
		goto d
	}
	by = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < by {
		goto d
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bz
	if bz != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto d
c:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aj == 0 {
		goto A
	}
	cV = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cV {
		goto A
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cW
	if cW != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
A:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ak == 0 {
		goto B
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cX {
		goto B
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cY
	if cY != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
B:
	al = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if al == 0 {
		goto C
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cZ {
		goto C
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = c0
	if c0 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
C:
	if i == 0 {
		goto D
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c1 {
		goto D
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c2
	if c2 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	c3 = m.G1
	Fn5905(m, c3+71768, w, c3+1278)
	a = m.M
	h = 0
	goto b
Q:
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
	i = cS
	w = cU
	goto c
aC:
	b2 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b2 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = b2 + 1
aN:
	aM = *(*int32)(unsafe.Add(a, uint32(u)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < b3 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = b3 + 1
aO:
	dO = m.Env.PyException_GetTraceback(m, u)
	a = m.M
	aN = u
	j = dO
	k = aM
	goto aD
k:
	bT = *(*int32)(unsafe.Add(a, uint32(n)+92))
	Z = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = Q
	if Z == 0 {
		goto E
	}
	bU = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bU {
		goto E
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bV
	if bV != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
E:
	if f == 0 {
		goto F
	}
	bW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bW {
		goto F
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bX
	if bX != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	aK = 0
	bY = 1230
	if e == aK {
		i = aK
		w = bY
		goto c
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bZ {
		i = aK
		w = bY
		goto c
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b0
	aL = 0
	b1 = 1230
	if b0 == aL {
		cS = aL
		cT = e
		cU = b1
		goto Q
	}
	i = aL
	w = b1
	goto c
ay:
	dC = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(dC)+84))
	if bD&67108864 == 0 {
		goto aP
	}
	dD = Fn6056(m, t, p)
	a = m.M
	aH = dD
R:
	if aH == 0 {
		goto k
	}
	dL = *(*int32)(unsafe.Add(a, uint32(n)+88))
	W = dL
S:
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(n)+88)) = bI
	if W == bI {
		goto t
	}
	X = W
	goto az
aP:
	dE = *(*int32)(unsafe.Add(a, uint32(t)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+84))
	if -1 < dF {
		goto l
	}
	if -1 < bD {
		goto l
	}
	dG = *(*int32)(unsafe.Add(a, uint32(t)+84))
	if dG&1073741824 == 0 {
		goto l
	}
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(p)+87)))
	if dH&64 == 0 {
		goto l
	}
	aE = *(*int32)(unsafe.Add(a, uint32(t)+172))
	if aE == 0 {
		goto aQ
	}
	bE = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	if bE < 1 {
		goto k
	}
	aF = aE + 16
	bF = bE
aR:
	dI = *(*int32)(unsafe.Add(a, uint32(aF)))
	if dI == p {
		W = F
		goto S
	}
	bG = bF + -1
	if bG == 0 {
		goto k
	}
	aF = aF + 4
	bF = bG
	goto aR
l:
	dK = m.Env.PyErr_GivenExceptionMatches(m, t, p)
	a = m.M
	aH = dK
	goto R
aQ:
	aG = t
aS:
	if aG == 0 {
		goto aT
	}
	bH = *(*int32)(unsafe.Add(a, uint32(aG)+128))
	if bH != p {
		aG = bH
		goto aS
	}
	W = F
	goto S
aT:
	dJ = m.G19
	aH = base.B2i32(p == dJ)
	goto R
e:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l
	ae = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ae == l {
		goto G
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cr {
		goto G
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cs
	if cs != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
G:
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(G)+88))
	dW = m.G26
	af = 1235
	if cu == ct {
		c = l
		d = af
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	r = *(*int32)(unsafe.Add(a, uint32(dW)))
	if v == r {
		goto H
	}
	dX = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(dX)+84))
	if cv&67108864 == 0 {
		goto aU
	}
	dY = Fn6056(m, v, r)
	a = m.M
	aT = dY
T:
	if aT == 0 {
		c = l
		d = af
		goto a
	}
H:
	ag = m.G1
	Fn5905(m, ag+71768, 1235, ag+1278)
	a = m.M
	Fn6057(m, G, b+92, b+88, b+84)
	a = m.M
	d6 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[75])))
	aU = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[78])))
	d7 = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, d6, aU, d7)
	a = m.M
	if J == 0 {
		goto aV
	}
	cA = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cA {
		g = J
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cA + 1
	g = J
U:
	eb = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[79])))
	ec = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(ec)+64))
	if cE == 0 {
		goto aW
	}
	aV = 1237
	ed = m.G1
	ee = m.Env.Py_EnterRecursiveCall(m, ed+8445)
	a = m.M
	if ee == 0 {
		goto aX
	}
	c = g
	d = aV
a:
	cL = *(*int32)(unsafe.Add(a, uint32(G)+92))
	ai = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = aN
	if ai == 0 {
		goto I
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cM {
		goto I
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cN
	if cN != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
I:
	if k == 0 {
		goto J
	}
	cO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cO {
		goto J
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cP
	if cP != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
J:
	if j == 0 {
		i = c
		w = d
		goto c
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cQ {
		i = c
		w = d
		goto c
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cR
	if cR != 0 {
		i = c
		w = d
		goto c
	}
	cS = c
	cT = j
	cU = d
	goto Q
aE:
	b7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b7 == 0 {
		goto aY
	}
	dR = m.G17
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = m.Env.PyErr_GivenExceptionMatches(m, b7, dS)
	a = m.M
	if dT == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aY:
	aP = Fn5908(m, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aP
	if aP == 0 {
		goto e
	}
	q = aP
	goto aG
aH:
	aa = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(q)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b8 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = b8 + 1
aZ:
	b9 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b9 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = b9 + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ab
	ca = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ca {
		goto V
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cb
	if cb != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
V:
	B = aa
	I = ab
	cc = 2
	cd = b + 56
	goto aI
aJ:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ad == 0 {
		goto e
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cp {
		goto e
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cq
	if cq != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	goto e
aU:
	dZ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+84))
	if -1 < d0 {
		goto m
	}
	if -1 < cv {
		goto m
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(v)+84))
	if d1&1073741824 == 0 {
		goto m
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if d2&64 == 0 {
		goto m
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(v)+172))
	if aQ == 0 {
		goto a1
	}
	cw = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	if cw < 1 {
		c = l
		d = af
		goto a
	}
	aR = aQ + 16
	cx = cw
a2:
	d3 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if d3 == r {
		goto H
	}
	cy = cx + -1
	if cy == 0 {
		c = l
		d = af
		goto a
	}
	aR = aR + 4
	cx = cy
	goto a2
m:
	d5 = m.Env.PyErr_GivenExceptionMatches(m, v, r)
	a = m.M
	aT = d5
	goto T
a1:
	aS = v
a3:
	if aS == 0 {
		goto a4
	}
	cz = *(*int32)(unsafe.Add(a, uint32(aS)+128))
	if cz != r {
		aS = cz
		goto a3
	}
	goto H
a4:
	d4 = m.G19
	aT = base.B2i32(r == d4)
	goto T
aV:
	cB = m.Env.PyErr_Occurred(m)
	a = m.M
	if cB == 0 {
		goto W
	}
	d8 = m.G17
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = m.Env.PyErr_GivenExceptionMatches(m, cB, d9)
	a = m.M
	if ea != 0 {
		goto a5
	}
	c = l
	d = 1237
	goto a
W:
	cC = Fn5908(m, aU)
	a = m.M
	if cC != 0 {
		g = cC
		goto U
	}
	c = l
	d = 1237
	goto a
a5:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto W
X:
	cH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cH {
		goto Y
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cI
	if cI != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Y:
	ah = 0
	Fn5974(m, K, ah)
	a = m.M
	aW = 1237
	cJ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cJ {
		c = ah
		d = aW
		goto a
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cK
	if cK != 0 {
		c = ah
		d = aW
		goto a
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	c = ah
	d = aW
	goto a
aW:
	cG = m.Env.PyObject_Call(m, g, cD, int32(0))
	a = m.M
	if cG != 0 {
		K = cG
		goto X
	}
	c = g
	d = 1237
	goto a
aX:
	cF = m.T0[cE].(func(*base.Module, int32, int32, int32) int32)(m, g, cD, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cF != 0 {
		K = cF
		goto X
	}
	ef = m.Env.PyErr_Occurred(m)
	a = m.M
	if ef != 0 {
		c = g
		d = aV
		goto a
	}
	eg = m.G1
	eh = m.G18
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	m.Env.PyErr_SetString(m, ei, eg+40250)
	a = m.M
	c = g
	d = aV
	goto a
}
func Fn6077(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dd, b, aX, de, O, aY, ar, aZ, as, a0, df, dg, at, a1, au, a2 int32
	var P, dh, di, dj, dk, dl, a3, av, aw, a4, dm, a5, a6, ax, x, y int32
	var dn, do, dp, dq, a7, a8, a9, n, dr, ay, s, ds, ba, az, bb, aA int32
	var bc, dt, Q, e, f, bd, be, du, aB, dv, D, bf, bg, dw, dx, dy int32
	var aC, o, dz, dA, R, S, bh, bi, bj, bk, z, E, bl, bm, A, bn int32
	var bo, bp, bq, br, T, bs, bt, bu, bv, bw, bx, U, by, bz, bA, V int32
	var bB, bC, aD, F, dB, t, p, dC, bD, dD, dE, dF, dG, dH, aE, bE int32
	var aF, bF, dI, bG, aG, bH, dJ, dK, aH, dL, W, bI, X, bJ, bK, bL int32
	var Y, bM, bN, bO, bP, bQ, bR, G, dM, aI, u, dN, bS, aJ, bT, Z int32
	var bU, bV, bW, bX, aK, bY, bZ, b0, aL, b1, b2, aM, b3, dO, aN, j int32
	var k, b4, b5, dP, aO, dQ, H, b6, b7, dR, dS, dT, aP, q, dU, dV int32
	var aa, ab, b8, b9, ca, cb, B, I, cc, cd, C, ce, cf, cg, ch, ci int32
	var ac, cj, ck, cl, cm, cn, co, ad, cp, cq, l, ae, cr, cs, ct, cu int32
	var dW, af, v, r, dX, cv, dY, dZ, d0, d1, d2, aQ, cw, aR, cx, d3 int32
	var cy, aS, cz, d4, d5, aT, ag, d6, aU, d7, J, cA, cB, d8, d9, ea int32
	var cC, g, eb, cD, ec, cE, aV, ed, ee, cF, ef, eg, eh, ei, cG, K int32
	var cH, cI, ah, aW, cJ, cK, c, d, cL, ai, cM, cN, cO, cP, cQ, cR int32
	var cS, cT, cU, i, w, aj, cV, cW, ak, cX, cY, al, cZ, c0, c1, c2 int32
	var c3, h, am, c4, c5, an, c6, c7, L, ao, ej, ek, el, ap, c8, c9 int32
	var aq, da, db, dc, N int32
	var em int64
	_, _ = dj, el
	dd = m.G0
	b = dd - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aX = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = de
	em = *(*int64)(unsafe.Add(a, uint32(aX)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = em
	if l3 == 0 {
		goto K
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto g
	}
	if O == 0 {
		goto K
	}
	aY = l1 + l2<<2
	switch l2 {
	case 0:
		goto Z
	case 1:
		goto L
	case 2:
		goto aa
	default:
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = P + 72120
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P + 21106
	dh = m.G13
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_Format(m, di, P+104387, b)
	a = m.M
h:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aq == 0 {
		goto n
	}
	da = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < da {
		goto n
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = db
	if db != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
n:
	dc = m.G1
	Fn5905(m, dc+72086, 1266, dc+1278)
	a = m.M
	N = 0
i:
	m.G0 = b + 96
	return N
g:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ap == 0 {
		goto h
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c8 {
		goto h
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = c9
	if c9 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	goto h
f:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ao = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ao + 72120
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ao + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ao + 21106
	ej = m.G13
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = m.Env.PyErr_Format(m, ek, ao+104387, b+32)
	a = m.M
	goto g
ac:
	L = x + 2
	goto f
ad:
	L = x + 3
	goto f
j:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	a9 = b + 60
	n = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dr = *(*int32)(unsafe.Add(a, uint32(n)+92))
	ay = dr
ae:
	s = *(*int32)(unsafe.Add(a, uint32(ay)))
	if s == 0 {
		goto af
	}
	ds = m.G5
	if s != ds {
		goto ag
	}
af:
	ba = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	if ba != 0 {
		ay = ba
		goto ae
	}
	az = 0
	Q = az
	e = az
	f = az
ah:
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bd
	be = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[75])))
	aB = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[80])))
	dv = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, du, aB, dv)
	a = m.M
	if D == bd {
		goto ai
	}
	bf = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bf {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bf + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
	o = D
ak:
	dz = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dA = m.G22
	if dz == dA {
		goto al
	}
	z = 0
	E = o
	bl = -2147483647
	bm = a9
am:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	A = Fn5898(m, E, bm, bl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = A
	if z == 0 {
		goto o
	}
	bn = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bn {
		goto o
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bo
	if bo != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	bp = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bp {
		goto M
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bq
	if bq != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
M:
	if A == 0 {
		goto an
	}
	br = *(*int32)(unsafe.Add(a, uint32(n)+92))
	T = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(br))) = Q
	if T == 0 {
		goto p
	}
	bs = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bs {
		goto p
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bt
	if bt != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
p:
	if f == 0 {
		goto q
	}
	bu = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bu {
		goto q
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bv
	if bv != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	if e == 0 {
		h = A
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bw {
		h = A
		goto b
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bx
	if bx != 0 {
		h = A
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = A
b:
	am = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if am == 0 {
		goto r
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < c4 {
		goto r
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = c5
	if c5 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
r:
	an = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if an == 0 {
		N = h
		goto i
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c6 {
		N = h
		goto i
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c7
	if c7 != 0 {
		N = h
		goto i
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	N = h
	goto i
N:
	a3 = (2 - l2) & 3
	if a3 == 0 {
		ax = l2
		goto ao
	}
	av = l2
	aw = b + 72 + l2<<2
	a4 = a3
ap:
	dm = *(*int32)(unsafe.Add(a, uint32(aw)))
	if dm == 0 {
		L = av
		goto f
	}
	a5 = av + 1
	a6 = a4 + -1
	if a6 != 0 {
		av = a5
		aw = aw + 4
		a4 = a6
		goto ap
	}
	ax = a5
ao:
	if uint32(l2+1) < 3 {
		goto j
	}
	x = ax
	y = b + 72 + ax<<2
aq:
	dn = *(*int32)(unsafe.Add(a, uint32(y)))
	if dn == 0 {
		L = x
		goto f
	}
	do = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if do != 0 {
		goto ar
	}
	L = x + 1
	goto f
Z:
	dk = m.G1
	dl = Fn5962(m, l3, aY, b+56, b+72, l2, O, dk+72120)
	a = m.M
	if dl < 0 {
		goto g
	}
	goto N
K:
	if l2 != 2 {
		goto ab
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	a1 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < a1 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = a1 + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = at
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < a2 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = a2 + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = au
	goto j
L:
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	a0 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < a0 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = a0 + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = as
	df = m.G1
	dg = Fn5962(m, l3, aY, b+56, b+72, l2, O, df+72120)
	a = m.M
	if dg < 0 {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto N
aa:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aZ {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aZ + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ar
	goto L
ar:
	dp = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if dp == 0 {
		goto ac
	}
	dq = *(*int32)(unsafe.Add(a, uint32(y+12)))
	if dq == 0 {
		goto ad
	}
	a7 = x + 4
	if a7 != 2 {
		x = a7
		y = y + 16
		goto aq
	}
	goto j
ag:
	bb = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bb {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bb + 1
aw:
	aA = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bc {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bc + 1
ax:
	dt = m.Env.PyException_GetTraceback(m, s)
	a = m.M
	Q = s
	e = dt
	f = aA
	goto ah
d:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bA
	V = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if V == bA {
		goto s
	}
	bB = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bB {
		goto s
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bC
	if bC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
s:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aD
	F = *(*int32)(unsafe.Add(a, uint32(n)+88))
	dB = m.G26
	if F == aD {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(F)+4))
	p = *(*int32)(unsafe.Add(a, uint32(dB)))
	if t != p {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(n)+88)) = 0
	X = F
az:
	bJ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bJ {
		goto t
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bK
	if bK != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
t:
	bL = *(*int32)(unsafe.Add(a, uint32(n)+92))
	Y = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = Q
	if Y == 0 {
		goto u
	}
	bM = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bM {
		goto u
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bN
	if bN != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
u:
	if f == 0 {
		goto v
	}
	bO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bO {
		goto v
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bP
	if bP != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	if e == 0 {
		goto w
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bQ {
		goto w
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bR
	if bR != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	G = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dM = *(*int32)(unsafe.Add(a, uint32(G)+92))
	aI = dM
aA:
	u = *(*int32)(unsafe.Add(a, uint32(aI)))
	if u == 0 {
		goto aB
	}
	dN = m.G5
	if u != dN {
		goto aC
	}
aB:
	bS = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	if bS != 0 {
		aI = bS
		goto aA
	}
	aJ = 0
	aN = aJ
	j = aJ
	k = aJ
aD:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b4
	b5 = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[75])))
	aO = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[81])))
	dQ = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, dP, aO, dQ)
	a = m.M
	if H == b4 {
		goto aE
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b6 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = b6 + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	q = H
aG:
	dU = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dV = m.G22
	if dU == dV {
		goto aH
	}
	B = 0
	I = q
	cc = -2147483647
	cd = a9
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	C = Fn5898(m, I, cd, cc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	if B == 0 {
		goto x
	}
	ce = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ce {
		goto x
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cf
	if cf != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	cg = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cg {
		goto O
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ch
	if ch != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
O:
	if C == 0 {
		goto aJ
	}
	ci = *(*int32)(unsafe.Add(a, uint32(G)+92))
	ac = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = aN
	if ac == 0 {
		goto y
	}
	cj = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cj {
		goto y
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ck
	if ck != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
y:
	if k == 0 {
		goto z
	}
	cl = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cl {
		goto z
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cm
	if cm != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
z:
	if j == 0 {
		h = C
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cn {
		h = C
		goto b
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = co
	if co != 0 {
		h = C
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	h = C
	goto b
ai:
	bg = m.Env.PyErr_Occurred(m)
	a = m.M
	if bg == 0 {
		goto aK
	}
	dw = m.G17
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = m.Env.PyErr_GivenExceptionMatches(m, bg, dx)
	a = m.M
	if dy == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aK:
	aC = Fn5908(m, aB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aC
	if aC == 0 {
		goto d
	}
	o = aC
	goto ak
al:
	R = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = R
	S = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bh {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bh + 1
aL:
	bi = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bi {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bi + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = S
	bj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bj {
		goto P
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bk
	if bk != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
P:
	z = R
	E = S
	bl = 2
	bm = b + 56
	goto am
an:
	U = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if U == 0 {
		goto d
	}
	by = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < by {
		goto d
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bz
	if bz != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto d
c:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aj == 0 {
		goto A
	}
	cV = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cV {
		goto A
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cW
	if cW != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
A:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ak == 0 {
		goto B
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cX {
		goto B
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cY
	if cY != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
B:
	al = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if al == 0 {
		goto C
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cZ {
		goto C
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = c0
	if c0 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
C:
	if i == 0 {
		goto D
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c1 {
		goto D
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c2
	if c2 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	c3 = m.G1
	Fn5905(m, c3+72086, w, c3+1278)
	a = m.M
	h = 0
	goto b
Q:
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
	i = cS
	w = cU
	goto c
aC:
	b2 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b2 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = b2 + 1
aN:
	aM = *(*int32)(unsafe.Add(a, uint32(u)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < b3 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = b3 + 1
aO:
	dO = m.Env.PyException_GetTraceback(m, u)
	a = m.M
	aN = u
	j = dO
	k = aM
	goto aD
k:
	bT = *(*int32)(unsafe.Add(a, uint32(n)+92))
	Z = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = Q
	if Z == 0 {
		goto E
	}
	bU = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bU {
		goto E
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bV
	if bV != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
E:
	if f == 0 {
		goto F
	}
	bW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bW {
		goto F
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bX
	if bX != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	aK = 0
	bY = 1269
	if e == aK {
		i = aK
		w = bY
		goto c
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bZ {
		i = aK
		w = bY
		goto c
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b0
	aL = 0
	b1 = 1269
	if b0 == aL {
		cS = aL
		cT = e
		cU = b1
		goto Q
	}
	i = aL
	w = b1
	goto c
ay:
	dC = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(dC)+84))
	if bD&67108864 == 0 {
		goto aP
	}
	dD = Fn6056(m, t, p)
	a = m.M
	aH = dD
R:
	if aH == 0 {
		goto k
	}
	dL = *(*int32)(unsafe.Add(a, uint32(n)+88))
	W = dL
S:
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(n)+88)) = bI
	if W == bI {
		goto t
	}
	X = W
	goto az
aP:
	dE = *(*int32)(unsafe.Add(a, uint32(t)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+84))
	if -1 < dF {
		goto l
	}
	if -1 < bD {
		goto l
	}
	dG = *(*int32)(unsafe.Add(a, uint32(t)+84))
	if dG&1073741824 == 0 {
		goto l
	}
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(p)+87)))
	if dH&64 == 0 {
		goto l
	}
	aE = *(*int32)(unsafe.Add(a, uint32(t)+172))
	if aE == 0 {
		goto aQ
	}
	bE = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	if bE < 1 {
		goto k
	}
	aF = aE + 16
	bF = bE
aR:
	dI = *(*int32)(unsafe.Add(a, uint32(aF)))
	if dI == p {
		W = F
		goto S
	}
	bG = bF + -1
	if bG == 0 {
		goto k
	}
	aF = aF + 4
	bF = bG
	goto aR
l:
	dK = m.Env.PyErr_GivenExceptionMatches(m, t, p)
	a = m.M
	aH = dK
	goto R
aQ:
	aG = t
aS:
	if aG == 0 {
		goto aT
	}
	bH = *(*int32)(unsafe.Add(a, uint32(aG)+128))
	if bH != p {
		aG = bH
		goto aS
	}
	W = F
	goto S
aT:
	dJ = m.G19
	aH = base.B2i32(p == dJ)
	goto R
e:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l
	ae = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ae == l {
		goto G
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cr {
		goto G
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cs
	if cs != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
G:
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(G)+88))
	dW = m.G26
	af = 1274
	if cu == ct {
		c = l
		d = af
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	r = *(*int32)(unsafe.Add(a, uint32(dW)))
	if v == r {
		goto H
	}
	dX = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(dX)+84))
	if cv&67108864 == 0 {
		goto aU
	}
	dY = Fn6056(m, v, r)
	a = m.M
	aT = dY
T:
	if aT == 0 {
		c = l
		d = af
		goto a
	}
H:
	ag = m.G1
	Fn5905(m, ag+72086, 1274, ag+1278)
	a = m.M
	Fn6057(m, G, b+92, b+88, b+84)
	a = m.M
	d6 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[75])))
	aU = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[78])))
	d7 = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, d6, aU, d7)
	a = m.M
	if J == 0 {
		goto aV
	}
	cA = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cA {
		g = J
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cA + 1
	g = J
U:
	eb = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[82])))
	ec = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(ec)+64))
	if cE == 0 {
		goto aW
	}
	aV = 1276
	ed = m.G1
	ee = m.Env.Py_EnterRecursiveCall(m, ed+8445)
	a = m.M
	if ee == 0 {
		goto aX
	}
	c = g
	d = aV
a:
	cL = *(*int32)(unsafe.Add(a, uint32(G)+92))
	ai = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = aN
	if ai == 0 {
		goto I
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cM {
		goto I
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cN
	if cN != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
I:
	if k == 0 {
		goto J
	}
	cO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cO {
		goto J
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cP
	if cP != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
J:
	if j == 0 {
		i = c
		w = d
		goto c
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cQ {
		i = c
		w = d
		goto c
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cR
	if cR != 0 {
		i = c
		w = d
		goto c
	}
	cS = c
	cT = j
	cU = d
	goto Q
aE:
	b7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b7 == 0 {
		goto aY
	}
	dR = m.G17
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = m.Env.PyErr_GivenExceptionMatches(m, b7, dS)
	a = m.M
	if dT == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aY:
	aP = Fn5908(m, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aP
	if aP == 0 {
		goto e
	}
	q = aP
	goto aG
aH:
	aa = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(q)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b8 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = b8 + 1
aZ:
	b9 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b9 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = b9 + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ab
	ca = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ca {
		goto V
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cb
	if cb != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
V:
	B = aa
	I = ab
	cc = 2
	cd = b + 56
	goto aI
aJ:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ad == 0 {
		goto e
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cp {
		goto e
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cq
	if cq != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	goto e
aU:
	dZ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+84))
	if -1 < d0 {
		goto m
	}
	if -1 < cv {
		goto m
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(v)+84))
	if d1&1073741824 == 0 {
		goto m
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if d2&64 == 0 {
		goto m
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(v)+172))
	if aQ == 0 {
		goto a1
	}
	cw = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	if cw < 1 {
		c = l
		d = af
		goto a
	}
	aR = aQ + 16
	cx = cw
a2:
	d3 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if d3 == r {
		goto H
	}
	cy = cx + -1
	if cy == 0 {
		c = l
		d = af
		goto a
	}
	aR = aR + 4
	cx = cy
	goto a2
m:
	d5 = m.Env.PyErr_GivenExceptionMatches(m, v, r)
	a = m.M
	aT = d5
	goto T
a1:
	aS = v
a3:
	if aS == 0 {
		goto a4
	}
	cz = *(*int32)(unsafe.Add(a, uint32(aS)+128))
	if cz != r {
		aS = cz
		goto a3
	}
	goto H
a4:
	d4 = m.G19
	aT = base.B2i32(r == d4)
	goto T
aV:
	cB = m.Env.PyErr_Occurred(m)
	a = m.M
	if cB == 0 {
		goto W
	}
	d8 = m.G17
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = m.Env.PyErr_GivenExceptionMatches(m, cB, d9)
	a = m.M
	if ea != 0 {
		goto a5
	}
	c = l
	d = 1276
	goto a
W:
	cC = Fn5908(m, aU)
	a = m.M
	if cC != 0 {
		g = cC
		goto U
	}
	c = l
	d = 1276
	goto a
a5:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto W
X:
	cH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cH {
		goto Y
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cI
	if cI != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Y:
	ah = 0
	Fn5974(m, K, ah)
	a = m.M
	aW = 1276
	cJ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cJ {
		c = ah
		d = aW
		goto a
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cK
	if cK != 0 {
		c = ah
		d = aW
		goto a
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	c = ah
	d = aW
	goto a
aW:
	cG = m.Env.PyObject_Call(m, g, cD, int32(0))
	a = m.M
	if cG != 0 {
		K = cG
		goto X
	}
	c = g
	d = 1276
	goto a
aX:
	cF = m.T0[cE].(func(*base.Module, int32, int32, int32) int32)(m, g, cD, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cF != 0 {
		K = cF
		goto X
	}
	ef = m.Env.PyErr_Occurred(m)
	a = m.M
	if ef != 0 {
		c = g
		d = aV
		goto a
	}
	eg = m.G1
	eh = m.G18
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	m.Env.PyErr_SetString(m, ei, eg+40250)
	a = m.M
	c = g
	d = aV
	goto a
}
func Fn6081(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dd, b, aX, de, O, aY, ar, aZ, as, a0, df, dg, at, a1, au, a2 int32
	var P, dh, di, dj, dk, dl, a3, av, aw, a4, dm, a5, a6, ax, x, y int32
	var dn, do, dp, dq, a7, a8, a9, n, dr, ay, s, ds, ba, az, bb, aA int32
	var bc, dt, Q, e, f, bd, be, du, aB, dv, D, bf, bg, dw, dx, dy int32
	var aC, o, dz, dA, R, S, bh, bi, bj, bk, z, E, bl, bm, A, bn int32
	var bo, bp, bq, br, T, bs, bt, bu, bv, bw, bx, U, by, bz, bA, V int32
	var bB, bC, aD, F, dB, t, p, dC, bD, dD, dE, dF, dG, dH, aE, bE int32
	var aF, bF, dI, bG, aG, bH, dJ, dK, aH, dL, W, bI, X, bJ, bK, bL int32
	var Y, bM, bN, bO, bP, bQ, bR, G, dM, aI, u, dN, bS, aJ, bT, Z int32
	var bU, bV, bW, bX, aK, bY, bZ, b0, aL, b1, b2, aM, b3, dO, aN, j int32
	var k, b4, b5, dP, aO, dQ, H, b6, b7, dR, dS, dT, aP, q, dU, dV int32
	var aa, ab, b8, b9, ca, cb, B, I, cc, cd, C, ce, cf, cg, ch, ci int32
	var ac, cj, ck, cl, cm, cn, co, ad, cp, cq, l, ae, cr, cs, ct, cu int32
	var dW, af, v, r, dX, cv, dY, dZ, d0, d1, d2, aQ, cw, aR, cx, d3 int32
	var cy, aS, cz, d4, d5, aT, ag, d6, aU, d7, J, cA, cB, d8, d9, ea int32
	var cC, g, eb, cD, ec, cE, aV, ed, ee, cF, ef, eg, eh, ei, cG, K int32
	var cH, cI, ah, aW, cJ, cK, c, d, cL, ai, cM, cN, cO, cP, cQ, cR int32
	var cS, cT, cU, i, w, aj, cV, cW, ak, cX, cY, al, cZ, c0, c1, c2 int32
	var c3, h, am, c4, c5, an, c6, c7, L, ao, ej, ek, el, ap, c8, c9 int32
	var aq, da, db, dc, N int32
	var em int64
	_, _ = dj, el
	dd = m.G0
	b = dd - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aX = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = de
	em = *(*int64)(unsafe.Add(a, uint32(aX)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = em
	if l3 == 0 {
		goto K
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto g
	}
	if O == 0 {
		goto K
	}
	aY = l1 + l2<<2
	switch l2 {
	case 0:
		goto Z
	case 1:
		goto L
	case 2:
		goto aa
	default:
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = P + 72120
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P + 21106
	dh = m.G13
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_Format(m, di, P+104387, b)
	a = m.M
h:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aq == 0 {
		goto n
	}
	da = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < da {
		goto n
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = db
	if db != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
n:
	dc = m.G1
	Fn5905(m, dc+71946, 1305, dc+1278)
	a = m.M
	N = 0
i:
	m.G0 = b + 96
	return N
g:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ap == 0 {
		goto h
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c8 {
		goto h
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = c9
	if c9 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	goto h
f:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ao = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ao + 72120
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ao + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ao + 21106
	ej = m.G13
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = m.Env.PyErr_Format(m, ek, ao+104387, b+32)
	a = m.M
	goto g
ac:
	L = x + 2
	goto f
ad:
	L = x + 3
	goto f
j:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	a9 = b + 60
	n = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dr = *(*int32)(unsafe.Add(a, uint32(n)+92))
	ay = dr
ae:
	s = *(*int32)(unsafe.Add(a, uint32(ay)))
	if s == 0 {
		goto af
	}
	ds = m.G5
	if s != ds {
		goto ag
	}
af:
	ba = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	if ba != 0 {
		ay = ba
		goto ae
	}
	az = 0
	Q = az
	e = az
	f = az
ah:
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bd
	be = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[75])))
	aB = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[83])))
	dv = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, du, aB, dv)
	a = m.M
	if D == bd {
		goto ai
	}
	bf = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bf {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bf + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
	o = D
ak:
	dz = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dA = m.G22
	if dz == dA {
		goto al
	}
	z = 0
	E = o
	bl = -2147483647
	bm = a9
am:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	A = Fn5898(m, E, bm, bl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = A
	if z == 0 {
		goto o
	}
	bn = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bn {
		goto o
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bo
	if bo != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	bp = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bp {
		goto M
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bq
	if bq != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
M:
	if A == 0 {
		goto an
	}
	br = *(*int32)(unsafe.Add(a, uint32(n)+92))
	T = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(br))) = Q
	if T == 0 {
		goto p
	}
	bs = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bs {
		goto p
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bt
	if bt != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
p:
	if f == 0 {
		goto q
	}
	bu = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bu {
		goto q
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bv
	if bv != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	if e == 0 {
		h = A
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bw {
		h = A
		goto b
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bx
	if bx != 0 {
		h = A
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = A
b:
	am = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if am == 0 {
		goto r
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < c4 {
		goto r
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = c5
	if c5 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
r:
	an = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if an == 0 {
		N = h
		goto i
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c6 {
		N = h
		goto i
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c7
	if c7 != 0 {
		N = h
		goto i
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	N = h
	goto i
N:
	a3 = (2 - l2) & 3
	if a3 == 0 {
		ax = l2
		goto ao
	}
	av = l2
	aw = b + 72 + l2<<2
	a4 = a3
ap:
	dm = *(*int32)(unsafe.Add(a, uint32(aw)))
	if dm == 0 {
		L = av
		goto f
	}
	a5 = av + 1
	a6 = a4 + -1
	if a6 != 0 {
		av = a5
		aw = aw + 4
		a4 = a6
		goto ap
	}
	ax = a5
ao:
	if uint32(l2+1) < 3 {
		goto j
	}
	x = ax
	y = b + 72 + ax<<2
aq:
	dn = *(*int32)(unsafe.Add(a, uint32(y)))
	if dn == 0 {
		L = x
		goto f
	}
	do = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if do != 0 {
		goto ar
	}
	L = x + 1
	goto f
Z:
	dk = m.G1
	dl = Fn5962(m, l3, aY, b+56, b+72, l2, O, dk+72120)
	a = m.M
	if dl < 0 {
		goto g
	}
	goto N
K:
	if l2 != 2 {
		goto ab
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	a1 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < a1 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = a1 + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = at
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < a2 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = a2 + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = au
	goto j
L:
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	a0 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < a0 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = a0 + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = as
	df = m.G1
	dg = Fn5962(m, l3, aY, b+56, b+72, l2, O, df+72120)
	a = m.M
	if dg < 0 {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto N
aa:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aZ {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aZ + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ar
	goto L
ar:
	dp = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if dp == 0 {
		goto ac
	}
	dq = *(*int32)(unsafe.Add(a, uint32(y+12)))
	if dq == 0 {
		goto ad
	}
	a7 = x + 4
	if a7 != 2 {
		x = a7
		y = y + 16
		goto aq
	}
	goto j
ag:
	bb = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bb {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bb + 1
aw:
	aA = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bc {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bc + 1
ax:
	dt = m.Env.PyException_GetTraceback(m, s)
	a = m.M
	Q = s
	e = dt
	f = aA
	goto ah
d:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bA
	V = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if V == bA {
		goto s
	}
	bB = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bB {
		goto s
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bC
	if bC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
s:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aD
	F = *(*int32)(unsafe.Add(a, uint32(n)+88))
	dB = m.G26
	if F == aD {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(F)+4))
	p = *(*int32)(unsafe.Add(a, uint32(dB)))
	if t != p {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(n)+88)) = 0
	X = F
az:
	bJ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bJ {
		goto t
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bK
	if bK != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
t:
	bL = *(*int32)(unsafe.Add(a, uint32(n)+92))
	Y = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = Q
	if Y == 0 {
		goto u
	}
	bM = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bM {
		goto u
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bN
	if bN != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
u:
	if f == 0 {
		goto v
	}
	bO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bO {
		goto v
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bP
	if bP != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	if e == 0 {
		goto w
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bQ {
		goto w
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bR
	if bR != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	G = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dM = *(*int32)(unsafe.Add(a, uint32(G)+92))
	aI = dM
aA:
	u = *(*int32)(unsafe.Add(a, uint32(aI)))
	if u == 0 {
		goto aB
	}
	dN = m.G5
	if u != dN {
		goto aC
	}
aB:
	bS = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	if bS != 0 {
		aI = bS
		goto aA
	}
	aJ = 0
	aN = aJ
	j = aJ
	k = aJ
aD:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b4
	b5 = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[75])))
	aO = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[84])))
	dQ = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, dP, aO, dQ)
	a = m.M
	if H == b4 {
		goto aE
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b6 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = b6 + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	q = H
aG:
	dU = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dV = m.G22
	if dU == dV {
		goto aH
	}
	B = 0
	I = q
	cc = -2147483647
	cd = a9
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	C = Fn5898(m, I, cd, cc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	if B == 0 {
		goto x
	}
	ce = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ce {
		goto x
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cf
	if cf != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	cg = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cg {
		goto O
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ch
	if ch != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
O:
	if C == 0 {
		goto aJ
	}
	ci = *(*int32)(unsafe.Add(a, uint32(G)+92))
	ac = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = aN
	if ac == 0 {
		goto y
	}
	cj = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cj {
		goto y
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ck
	if ck != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
y:
	if k == 0 {
		goto z
	}
	cl = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cl {
		goto z
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cm
	if cm != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
z:
	if j == 0 {
		h = C
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cn {
		h = C
		goto b
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = co
	if co != 0 {
		h = C
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	h = C
	goto b
ai:
	bg = m.Env.PyErr_Occurred(m)
	a = m.M
	if bg == 0 {
		goto aK
	}
	dw = m.G17
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = m.Env.PyErr_GivenExceptionMatches(m, bg, dx)
	a = m.M
	if dy == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aK:
	aC = Fn5908(m, aB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aC
	if aC == 0 {
		goto d
	}
	o = aC
	goto ak
al:
	R = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = R
	S = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bh {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bh + 1
aL:
	bi = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bi {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bi + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = S
	bj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bj {
		goto P
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bk
	if bk != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
P:
	z = R
	E = S
	bl = 2
	bm = b + 56
	goto am
an:
	U = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if U == 0 {
		goto d
	}
	by = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < by {
		goto d
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bz
	if bz != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto d
c:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aj == 0 {
		goto A
	}
	cV = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cV {
		goto A
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cW
	if cW != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
A:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ak == 0 {
		goto B
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cX {
		goto B
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cY
	if cY != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
B:
	al = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if al == 0 {
		goto C
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cZ {
		goto C
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = c0
	if c0 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
C:
	if i == 0 {
		goto D
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c1 {
		goto D
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c2
	if c2 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	c3 = m.G1
	Fn5905(m, c3+71946, w, c3+1278)
	a = m.M
	h = 0
	goto b
Q:
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
	i = cS
	w = cU
	goto c
aC:
	b2 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b2 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = b2 + 1
aN:
	aM = *(*int32)(unsafe.Add(a, uint32(u)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < b3 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = b3 + 1
aO:
	dO = m.Env.PyException_GetTraceback(m, u)
	a = m.M
	aN = u
	j = dO
	k = aM
	goto aD
k:
	bT = *(*int32)(unsafe.Add(a, uint32(n)+92))
	Z = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = Q
	if Z == 0 {
		goto E
	}
	bU = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bU {
		goto E
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bV
	if bV != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
E:
	if f == 0 {
		goto F
	}
	bW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bW {
		goto F
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bX
	if bX != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	aK = 0
	bY = 1310
	if e == aK {
		i = aK
		w = bY
		goto c
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bZ {
		i = aK
		w = bY
		goto c
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b0
	aL = 0
	b1 = 1310
	if b0 == aL {
		cS = aL
		cT = e
		cU = b1
		goto Q
	}
	i = aL
	w = b1
	goto c
ay:
	dC = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(dC)+84))
	if bD&67108864 == 0 {
		goto aP
	}
	dD = Fn6056(m, t, p)
	a = m.M
	aH = dD
R:
	if aH == 0 {
		goto k
	}
	dL = *(*int32)(unsafe.Add(a, uint32(n)+88))
	W = dL
S:
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(n)+88)) = bI
	if W == bI {
		goto t
	}
	X = W
	goto az
aP:
	dE = *(*int32)(unsafe.Add(a, uint32(t)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+84))
	if -1 < dF {
		goto l
	}
	if -1 < bD {
		goto l
	}
	dG = *(*int32)(unsafe.Add(a, uint32(t)+84))
	if dG&1073741824 == 0 {
		goto l
	}
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(p)+87)))
	if dH&64 == 0 {
		goto l
	}
	aE = *(*int32)(unsafe.Add(a, uint32(t)+172))
	if aE == 0 {
		goto aQ
	}
	bE = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	if bE < 1 {
		goto k
	}
	aF = aE + 16
	bF = bE
aR:
	dI = *(*int32)(unsafe.Add(a, uint32(aF)))
	if dI == p {
		W = F
		goto S
	}
	bG = bF + -1
	if bG == 0 {
		goto k
	}
	aF = aF + 4
	bF = bG
	goto aR
l:
	dK = m.Env.PyErr_GivenExceptionMatches(m, t, p)
	a = m.M
	aH = dK
	goto R
aQ:
	aG = t
aS:
	if aG == 0 {
		goto aT
	}
	bH = *(*int32)(unsafe.Add(a, uint32(aG)+128))
	if bH != p {
		aG = bH
		goto aS
	}
	W = F
	goto S
aT:
	dJ = m.G19
	aH = base.B2i32(p == dJ)
	goto R
e:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l
	ae = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ae == l {
		goto G
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cr {
		goto G
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cs
	if cs != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
G:
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(G)+88))
	dW = m.G26
	af = 1315
	if cu == ct {
		c = l
		d = af
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	r = *(*int32)(unsafe.Add(a, uint32(dW)))
	if v == r {
		goto H
	}
	dX = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(dX)+84))
	if cv&67108864 == 0 {
		goto aU
	}
	dY = Fn6056(m, v, r)
	a = m.M
	aT = dY
T:
	if aT == 0 {
		c = l
		d = af
		goto a
	}
H:
	ag = m.G1
	Fn5905(m, ag+71946, 1315, ag+1278)
	a = m.M
	Fn6057(m, G, b+92, b+88, b+84)
	a = m.M
	d6 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[75])))
	aU = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[78])))
	d7 = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, d6, aU, d7)
	a = m.M
	if J == 0 {
		goto aV
	}
	cA = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cA {
		g = J
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cA + 1
	g = J
U:
	eb = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[85])))
	ec = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(ec)+64))
	if cE == 0 {
		goto aW
	}
	aV = 1317
	ed = m.G1
	ee = m.Env.Py_EnterRecursiveCall(m, ed+8445)
	a = m.M
	if ee == 0 {
		goto aX
	}
	c = g
	d = aV
a:
	cL = *(*int32)(unsafe.Add(a, uint32(G)+92))
	ai = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = aN
	if ai == 0 {
		goto I
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cM {
		goto I
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cN
	if cN != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
I:
	if k == 0 {
		goto J
	}
	cO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cO {
		goto J
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cP
	if cP != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
J:
	if j == 0 {
		i = c
		w = d
		goto c
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cQ {
		i = c
		w = d
		goto c
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cR
	if cR != 0 {
		i = c
		w = d
		goto c
	}
	cS = c
	cT = j
	cU = d
	goto Q
aE:
	b7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b7 == 0 {
		goto aY
	}
	dR = m.G17
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = m.Env.PyErr_GivenExceptionMatches(m, b7, dS)
	a = m.M
	if dT == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aY:
	aP = Fn5908(m, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aP
	if aP == 0 {
		goto e
	}
	q = aP
	goto aG
aH:
	aa = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(q)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b8 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = b8 + 1
aZ:
	b9 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b9 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = b9 + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ab
	ca = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ca {
		goto V
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cb
	if cb != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
V:
	B = aa
	I = ab
	cc = 2
	cd = b + 56
	goto aI
aJ:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ad == 0 {
		goto e
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cp {
		goto e
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cq
	if cq != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	goto e
aU:
	dZ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+84))
	if -1 < d0 {
		goto m
	}
	if -1 < cv {
		goto m
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(v)+84))
	if d1&1073741824 == 0 {
		goto m
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if d2&64 == 0 {
		goto m
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(v)+172))
	if aQ == 0 {
		goto a1
	}
	cw = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	if cw < 1 {
		c = l
		d = af
		goto a
	}
	aR = aQ + 16
	cx = cw
a2:
	d3 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if d3 == r {
		goto H
	}
	cy = cx + -1
	if cy == 0 {
		c = l
		d = af
		goto a
	}
	aR = aR + 4
	cx = cy
	goto a2
m:
	d5 = m.Env.PyErr_GivenExceptionMatches(m, v, r)
	a = m.M
	aT = d5
	goto T
a1:
	aS = v
a3:
	if aS == 0 {
		goto a4
	}
	cz = *(*int32)(unsafe.Add(a, uint32(aS)+128))
	if cz != r {
		aS = cz
		goto a3
	}
	goto H
a4:
	d4 = m.G19
	aT = base.B2i32(r == d4)
	goto T
aV:
	cB = m.Env.PyErr_Occurred(m)
	a = m.M
	if cB == 0 {
		goto W
	}
	d8 = m.G17
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = m.Env.PyErr_GivenExceptionMatches(m, cB, d9)
	a = m.M
	if ea != 0 {
		goto a5
	}
	c = l
	d = 1317
	goto a
W:
	cC = Fn5908(m, aU)
	a = m.M
	if cC != 0 {
		g = cC
		goto U
	}
	c = l
	d = 1317
	goto a
a5:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto W
X:
	cH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cH {
		goto Y
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cI
	if cI != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Y:
	ah = 0
	Fn5974(m, K, ah)
	a = m.M
	aW = 1317
	cJ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cJ {
		c = ah
		d = aW
		goto a
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cK
	if cK != 0 {
		c = ah
		d = aW
		goto a
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	c = ah
	d = aW
	goto a
aW:
	cG = m.Env.PyObject_Call(m, g, cD, int32(0))
	a = m.M
	if cG != 0 {
		K = cG
		goto X
	}
	c = g
	d = 1317
	goto a
aX:
	cF = m.T0[cE].(func(*base.Module, int32, int32, int32) int32)(m, g, cD, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cF != 0 {
		K = cF
		goto X
	}
	ef = m.Env.PyErr_Occurred(m)
	a = m.M
	if ef != 0 {
		c = g
		d = aV
		goto a
	}
	eg = m.G1
	eh = m.G18
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	m.Env.PyErr_SetString(m, ei, eg+40250)
	a = m.M
	c = g
	d = aV
	goto a
}
func Fn7170(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cV = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cV
	ee = *(*int64)(unsafe.Add(a, uint32(aP)+uint32(_consts[87])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = W + 56987
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = W + 104795
	c9 = m.G13
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = m.Env.PyErr_Format(m, da, W+104387, b)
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
	Fn7028(m, a3+56963, 92, a3+1830)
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
	a5 = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[88])))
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
	di = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[89])))
	as = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[90])))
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
	dp = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[89])))
	ax = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[91])))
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
	Fn7028(m, cN+56963, J, cN+1830)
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
	aZ = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[92])))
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
	c4 = m.G11
	aX = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < aX {
		goto an
	}
	c5 = m.G11
	*(*int32)(unsafe.Add(a, uint32(c5))) = aX + 1
an:
	aY = m.G11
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
	cX = Fn7161(m, l3, l1+l2<<2, b+64, b+56, l2, an, cW+56987)
	a = m.M
	if cX < 0 {
		goto i
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aR != 0 {
		ap = aR
		goto ao
	}
	cY = m.G11
	aS = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < aS {
		goto ap
	}
	cZ = m.G11
	*(*int32)(unsafe.Add(a, uint32(cZ))) = aS + 1
ap:
	aT = m.G11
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U + 56987
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U + 104795
	c1 = m.G13
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = m.Env.PyErr_Format(m, c2, U+104387, b+32)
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
	do = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[93])))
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
	dk = m.G17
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
	au = Fn7031(m, as)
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
	dr = m.G17
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = m.Env.PyErr_GivenExceptionMatches(m, bl, ds)
	a = m.M
	if dt == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
at:
	bm = Fn7031(m, ax)
	a = m.M
	if bm == 0 {
		goto z
	}
	g = bm
	goto y
aj:
	du = m.G24
	C = *(*int32)(unsafe.Add(a, uint32(du)))
	if C < 1073741824 {
		goto au
	}
	dv = m.G24
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = dv
av:
	dw = m.G24
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = dw
D:
	dy = m.G24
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
	bp = m.G24
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bp
	*(*int32)(unsafe.Add(a, uint32(bp))) = C + 2
	if 1073741821 < C {
		goto D
	}
	dx = m.G24
	*(*int32)(unsafe.Add(a, uint32(dx))) = C + 3
	goto D
au:
	bo = m.G24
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
		dB = Fn7032(m, g, e)
		a = m.M
		s = dB
		goto F
	}
ay:
	dC = Fn7033(m, g, e)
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
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[94])))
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
	dG = m.G22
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
	d = Fn7021(m, N, bF, bG)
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
	dL = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[89])))
	aE = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[95])))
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
	Fn6994(m, aH)
	a = m.M
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ad
	dU = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn6994(m, dU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ad
	dV = m.G51
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = Fn7171(m, F, dW)
	a = m.M
	if dX != 0 {
		goto aO
	}
	cx = ad
	cy = 96
aP:
	Fn7173(m, F, y, ab, z)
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
	dN = m.G17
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
	aF = Fn7031(m, aE)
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
		dS = Fn7032(m, p, d)
		a = m.M
		t = dS
		goto O
	}
aT:
	dT = Fn7033(m, p, d)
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
	Fn7028(m, ca+56963, 96, ca+1830)
	a = m.M
	Fn7172(m, F, b+104, b+108, b+100)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cb = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cb {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cb + 1
aU:
	dY = m.G12
	if v == dY {
		goto S
	}
	dZ = m.G11
	if v == dZ {
		goto S
	}
	d0 = m.G5
	if v != d0 {
		goto aV
	}
S:
	d1 = m.G12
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
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[93])))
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
	Fn7174(m, af, b+84, b+80, b+76)
	a = m.M
	Fn7172(m, af, b+96, b+92, b+88)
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
	Fn7173(m, af, d8, d9, ea)
	a = m.M
	eb = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ec = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ed = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn7056(m, af, eb, ec, ed)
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
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d5
	ae = 101
	d6 = m.G26
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	P = Fn7021(m, d7, b+68, -2147483647)
	a = m.M
	if P == cr {
		G = ae
		goto c
	}
	cs = 0
	Fn7066(m, P, cs, cs, f)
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
	Fn7173(m, F, y, ab, z)
	a = m.M
	aN = cg
	aO = d
	goto ak
}
func Fn7217(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aQ, cU, b, cV, as, at, aR, cW, cX, A, X, cY, cZ, c0, Y, aS int32
	var c, c1, aT, aU, aV, Z, c2, c3, c4, aW, aX, au, aa, c5, av, B int32
	var c6, aY, aw, aZ, ax, a0, c7, F, g, h, a1, c8, a2, a3, c9, da int32
	var d, a4, a5, db, dc, dd, de, a6, a7, a8, a9, ay, ba, bb, df, dg int32
	var dh, di, dj, dk, dl, i, bc, dm, dn, do, bd, be, az, dp, dq, dr int32
	var bf, bg, bh, bi, bj, bk, bl, bm, ds, aA, dt, P, bn, bo, du, dv int32
	var dw, bp, aB, q, Q, dx, dy, ab, ac, bq, br, bs, bt, G, bu, R int32
	var bv, dz, dA, f, bw, bx, by, bz, bA, bB, bC, bD, dB, dC, dD, dE int32
	var bE, bF, bG, bH, bI, bJ, bK, bL, bM, aC, bN, dF, dG, r, dH, dI int32
	var ad, aD, bO, bP, bQ, bR, bS, H, aE, bT, bU, dJ, s, bV, I, bW int32
	var bX, bY, bZ, b0, b1, ae, b2, b3, af, ag, b4, aF, aG, b5, ah, ai int32
	var b6, b7, e, t, b8, dK, C, u, dL, b9, dM, dN, dO, dP, dQ, aH int32
	var ca, cb, aI, dR, cc, aJ, cd, dS, dT, aK, aj, dU, aL, dV, S, ce int32
	var cf, dW, dX, dY, cg, j, dZ, d0, aM, aN, ch, ci, cj, ck, J, D int32
	var cl, cm, cn, d1, E, co, T, cp, cq, cr, cs, ct, cu, ak, aO, aP int32
	var cv, cw, v, w, K, L, N, cx, al, cy, cz, cA, cB, U, cC, cD int32
	var k, l, n, o, am, cE, cF, x, y, z, V, an, cG, cH, ao, cI int32
	var cJ, cK, cL, cM, cN, cO, cP, cQ, p, ap, cR, cS, cT, W int32
	var d2 int64
	var d3, d4, d5, aq, d6, d7, d8, ar, O float64
	_, _, _ = c0, c4, dj
	aQ = 0
	cU = m.G0
	b = cU - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aQ
	cV = m.G1
	d2 = *(*int64)(unsafe.Add(a, uint32(cV)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d2
	if l3 == aQ {
		goto z
	}
	as = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if as < 0 {
		goto b
	}
	if as == 0 {
		goto z
	}
	switch l2 {
	case 0:
		goto A
	case 1:
		goto ad
	default:
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Z + 70835
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Z + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Z + 104795
	c2 = m.G13
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = m.Env.PyErr_Format(m, c3, Z+104387, b+16)
	a = m.M
b:
	cT = m.G1
	Fn7028(m, cT+70817, 299, cT+1830)
	a = m.M
	W = 0
f:
	m.G0 = b + 96
	return W
c:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ap == 0 {
		W = p
		goto f
	}
	cR = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cR {
		W = p
		goto f
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cS
	if cS != 0 {
		W = p
		goto f
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	W = p
	goto f
af:
	au = b + 76
	aa = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	c5 = *(*int32)(unsafe.Add(a, uint32(aa)+92))
	av = c5
ag:
	B = *(*int32)(unsafe.Add(a, uint32(av)))
	if B == 0 {
		goto ah
	}
	c6 = m.G5
	if B != c6 {
		goto ai
	}
ah:
	aY = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if aY != 0 {
		av = aY
		goto ag
	}
	aw = 0
	F = aw
	g = aw
	h = aw
aj:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+87)))
	if c8&16 == 0 {
		az = a1
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a2 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a2 + 1
ak:
	a3 = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	d = m.Env.PyObject_VectorcallMethod(m, da, b+72, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a4 {
		goto C
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	if a5 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	if d != 0 {
		goto al
	}
	e = 306
d:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = t
	b8 = *(*int32)(unsafe.Add(a, uint32(aa)+88))
	dK = m.G26
	if b8 == t {
		v = t
		w = e
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	u = *(*int32)(unsafe.Add(a, uint32(dK)))
	if C == u {
		goto i
	}
	dL = *(*int32)(unsafe.Add(a, uint32(u)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(dL)+84))
	if b9&67108864 == 0 {
		goto am
	}
	dM = Fn7175(m, C, u)
	a = m.M
	aK = dM
D:
	if aK == 0 {
		v = t
		w = e
		goto a
	}
i:
	aj = m.G1
	Fn7028(m, aj+70817, e, aj+1830)
	a = m.M
	Fn7172(m, aa, b+92, b+88, b+84)
	a = m.M
	dU = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[89])))
	aL = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[100])))
	dV = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, dU, aL, dV)
	a = m.M
	if S == 0 {
		goto an
	}
	ce = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ce {
		j = S
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ce + 1
	j = S
E:
	dZ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	d0 = m.G22
	if dZ == d0 {
		goto ao
	}
	J = j
	D = 0
	cl = au
	cm = -2147483648
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	cn = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d1
	E = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[102])))
	if E != 0 {
		goto aq
	}
	K = D
	L = J
	N = 311
F:
	cx = *(*int32)(unsafe.Add(a, uint32(aa)+92))
	al = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = F
	if al == 0 {
		goto j
	}
	cy = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cy {
		goto j
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cz
	if cz != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
j:
	if g == 0 {
		goto k
	}
	cA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cA {
		goto k
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cB
	if cB != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	U = 0
	if h == U {
		k = U
		l = K
		n = L
		o = N
		goto e
	}
	cC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cC {
		k = U
		l = K
		n = L
		o = N
		goto e
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cD
	if cD != 0 {
		k = U
		l = K
		n = L
		o = N
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	k = U
	l = K
	n = L
	o = N
e:
	am = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if am == 0 {
		x = k
		y = l
		z = n
		V = o
		goto g
	}
	cE = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cE {
		x = k
		y = l
		z = n
		V = o
		goto g
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cF
	if cF != 0 {
		x = k
		y = l
		z = n
		V = o
		goto g
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	x = k
	y = l
	z = n
	V = o
g:
	an = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if an == 0 {
		goto l
	}
	cG = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cG {
		goto l
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cH
	if cH != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
l:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ao == 0 {
		goto m
	}
	cI = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cI {
		goto m
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cJ
	if cJ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
m:
	if x == 0 {
		goto n
	}
	cK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cK {
		goto n
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cL
	if cL != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
n:
	if y == 0 {
		goto o
	}
	cM = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cM {
		goto o
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cN
	if cN != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
o:
	if z == 0 {
		goto p
	}
	cO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cO {
		goto p
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cP
	if cP != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
p:
	cQ = m.G1
	Fn7028(m, cQ+70817, V, cQ+1830)
	a = m.M
	p = 0
	goto c
ar:
	if A == 0 {
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aW {
		goto b
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aX
	if aX != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	c1 = m.G5
	if c != c1 {
		goto af
	}
	aT = m.G5
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < aU {
		p = aT
		goto c
	}
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(aV))) = aU + 1
	p = aV
	goto c
z:
	if l2 != 1 {
		goto ae
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aS {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aS + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Y
	c = Y
	goto q
A:
	cW = m.G1
	cX = Fn7161(m, l3, l1+l2<<2, b+72, b+68, l2, as, cW+70835)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if cX < 0 {
		goto ar
	}
	if l2 != 0 {
		c = A
		goto q
	}
	if A != 0 {
		c = A
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = X + 70835
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = X + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X + 104795
	cY = m.G13
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = m.Env.PyErr_Format(m, cZ, X+104387, b+48)
	a = m.M
	goto b
ad:
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aR {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aR + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = at
	goto A
ai:
	aZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aZ {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aZ + 1
au:
	ax = *(*int32)(unsafe.Add(a, uint32(B)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < a0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = a0 + 1
av:
	c7 = m.Env.PyException_GetTraceback(m, B)
	a = m.M
	F = B
	g = ax
	h = c7
	goto aj
G:
	b6 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < b6 {
		e = ai
		goto d
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = b7
	if b7 != 0 {
		e = ai
		goto d
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	e = ai
	goto d
r:
	if g == 0 {
		goto s
	}
	bf = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bf {
		goto s
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bg
	if bg != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	if F == 0 {
		goto t
	}
	bh = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bh {
		goto t
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bi
	if bi != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
t:
	if h == 0 {
		goto u
	}
	bj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bj {
		goto u
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bk
	if bk != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bl
	bm = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[89])))
	aA = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[103])))
	dt = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, ds, aA, dt)
	a = m.M
	if P == bl {
		goto aw
	}
	bn = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bn {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bn + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = P
	q = P
ay:
	Q = m.Env.PyFloat_FromDouble(m, O)
	a = m.M
	if Q != 0 {
		goto az
	}
	af = 0
	ag = 313
v:
	b4 = 0
	k = b4
	l = af
	n = b4
	o = ag
	goto e
B:
	dp = m.G23
	if az != dp {
		goto aA
	}
	d6 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	ar = d6
H:
	if base.F64_ne(ar, float64(-1)) != 0 {
		O = ar
		goto r
	}
	dr = m.Env.PyErr_Occurred(m)
	a = m.M
	if dr == 0 {
		O = float64(-1)
		goto r
	}
	e = 309
	goto d
al:
	db = m.G12
	if d == db {
		goto I
	}
	dc = m.G11
	if d == dc {
		goto I
	}
	dd = m.G5
	if d != dd {
		goto aB
	}
I:
	de = m.G12
	a7 = base.B2i32(d == de)
aC:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a8 {
		goto J
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a9
	if a9 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
J:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if a7 == 0 {
		az = ay
		goto B
	}
	ba = *(*int32)(unsafe.Add(a, uint32(ay)+56))
	if ba == 0 {
		goto aD
	}
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	if bb != 0 {
		goto aE
	}
aD:
	df = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = df
	dg = m.G1
	dh = m.G13
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_Format(m, di, dg+52717, b)
	a = m.M
	e = 307
	goto d
aB:
	a6 = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= a6 {
		a7 = a6
		goto aC
	}
	ah = d
	ai = 306
	goto G
aE:
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[104])))
	i = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, c, dl)
	a = m.M
	if i == 0 {
		e = 307
		goto d
	}
	bc = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dm = m.G23
	if bc != dm {
		goto aF
	}
	d3 = *(*float64)(unsafe.Add(a, uint32(i)+8))
	aq = d3
K:
	if base.F64_ne(aq, float64(-1)) != 0 {
		goto L
	}
	do = m.Env.PyErr_Occurred(m)
	a = m.M
	if do == 0 {
		goto L
	}
	ah = i
	ai = 307
	goto G
aF:
	dn = m.G24
	if bc == dn {
		d4 = m.Env.PyLong_AsDouble(m, i)
		a = m.M
		aq = d4
		goto K
	}
	d5 = Fn7210(m, i)
	a = m.M
	aq = d5
	goto K
L:
	bd = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bd {
		goto M
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = be
	if be != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	O = base.F64_div(aq, float64(100))
	goto r
aA:
	dq = m.G24
	if az == dq {
		d7 = m.Env.PyLong_AsDouble(m, c)
		a = m.M
		ar = d7
		goto H
	}
	d8 = Fn7210(m, c)
	a = m.M
	ar = d8
	goto H
w:
	b5 = 0
	x = aF
	y = b5
	z = b5
	V = aG
	goto g
aG:
	dB = m.G12
	if f == dB {
		goto N
	}
	dC = m.G11
	if f == dC {
		goto N
	}
	dD = m.G5
	if f != dD {
		goto aH
	}
N:
	dE = m.G12
	bG = base.B2i32(f == dE)
aI:
	bH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bH {
		goto O
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bI
	if bI != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
O:
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bJ
	if bG == bJ {
		goto aJ
	}
	bK = m.G5
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < bL {
		p = bK
		goto c
	}
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(bM))) = bL + 1
	p = bM
	goto c
P:
	aF = bD
	aG = 313
	goto w
aw:
	bo = m.Env.PyErr_Occurred(m)
	a = m.M
	if bo == 0 {
		goto Q
	}
	du = m.G17
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = m.Env.PyErr_GivenExceptionMatches(m, bo, dv)
	a = m.M
	if dw != 0 {
		goto aK
	}
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bp
	bD = bp
	goto P
Q:
	aB = Fn7031(m, aA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aB
	if aB != 0 {
		q = aB
		goto ay
	}
	aF = 0
	aG = 313
	goto w
aK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Q
az:
	dx = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dy = m.G22
	if dx == dy {
		goto aL
	}
	G = 0
	bu = -2147483646
	R = q
	bv = au
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	dz = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dA
	f = Fn7021(m, R, bv, bu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	if G == 0 {
		goto x
	}
	bw = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bw {
		goto x
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bx
	if bx != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	by = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < by {
		goto R
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bz
	if bz != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
R:
	bA = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bA {
		goto S
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bB
	if bB != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
S:
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bC
	if f != 0 {
		goto aG
	}
	bD = bC
	goto P
aL:
	ab = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bq {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bq + 1
aN:
	br = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < br {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = br + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ac
	bs = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bs {
		goto T
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bt
	if bt != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
T:
	G = ab
	bu = 3
	R = ac
	bv = b + 72
	goto aM
aH:
	bE = 0
	bF = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if bE <= bF {
		bG = bF
		goto aI
	}
	af = bE
	ag = 313
	goto v
aJ:
	if base.F64_ge(O, float64(0)) == 0 {
		goto U
	}
	if base.F64_le(O, float64(1)) == 0 {
		goto U
	}
	aC = m.Env.PyFloat_FromDouble(m, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aC
	if aC != 0 {
		p = aC
		goto c
	}
	af = 0
	ag = 316
	goto v
U:
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bN
	dF = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[100])))
	r = Fn7014(m, dG)
	a = m.M
	if r == 0 {
		aF = bN
		aG = 318
		goto w
	}
	dH = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dI = m.G22
	if dH == dI {
		goto aP
	}
	bS = -2147483648
	H = r
	aE = 0
	bT = au
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aE
	bU = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dJ
	s = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	if s != 0 {
		goto aR
	}
	b0 = H
aS:
	b1 = 0
	k = b0
	l = b1
	n = b1
	o = 318
	goto e
aP:
	ad = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ad
	aD = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bO {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bO + 1
aT:
	bP = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bP {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bP + 1
aU:
	bQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bQ {
		goto V
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bR
	if bR != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
V:
	bS = 1
	H = aD
	aE = ad
	bT = b + 72
	goto aQ
aV:
	ae = 0
	Fn7066(m, I, ae, ae, ae)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b2 {
		goto W
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = b3
	if b3 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	af = ae
	ag = 318
	goto v
aR:
	bV = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bV {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bV + 1
aW:
	I = m.Env.PyObject_Vectorcall(m, H, bT, bS, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I
	Fn6994(m, aE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	bW = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bW {
		goto X
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bX
	if bX != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	bY = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bY {
		goto Y
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bZ
	if bZ != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
Y:
	if I != 0 {
		goto aV
	}
	b0 = 0
	goto aS
a:
	K = 0
	L = v
	N = w
	goto F
am:
	dN = *(*int32)(unsafe.Add(a, uint32(C)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+84))
	if -1 < dO {
		goto h
	}
	if -1 < b9 {
		goto h
	}
	dP = *(*int32)(unsafe.Add(a, uint32(C)+84))
	if dP&1073741824 == 0 {
		goto h
	}
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(u)+87)))
	if dQ&64 == 0 {
		goto h
	}
	aH = *(*int32)(unsafe.Add(a, uint32(C)+172))
	if aH == 0 {
		goto aX
	}
	ca = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	if ca < 1 {
		v = t
		w = e
		goto a
	}
	cb = ca
	aI = aH + 16
aY:
	dR = *(*int32)(unsafe.Add(a, uint32(aI)))
	if dR == u {
		goto i
	}
	cc = cb + -1
	if cc == 0 {
		v = t
		w = e
		goto a
	}
	cb = cc
	aI = aI + 4
	goto aY
h:
	dT = m.Env.PyErr_GivenExceptionMatches(m, C, u)
	a = m.M
	aK = dT
	goto D
aX:
	aJ = C
aZ:
	if aJ == 0 {
		goto a0
	}
	cd = *(*int32)(unsafe.Add(a, uint32(aJ)+128))
	if cd != u {
		aJ = cd
		goto aZ
	}
	goto i
a0:
	dS = m.G19
	aK = base.B2i32(u == dS)
	goto D
Z:
	v = t
	w = 311
	goto a
an:
	cf = m.Env.PyErr_Occurred(m)
	a = m.M
	if cf == 0 {
		goto a1
	}
	dW = m.G17
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = m.Env.PyErr_GivenExceptionMatches(m, cf, dX)
	a = m.M
	if dY == 0 {
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a1:
	cg = Fn7031(m, aL)
	a = m.M
	if cg == 0 {
		goto Z
	}
	j = cg
	goto E
ao:
	aM = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ch {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = ch + 1
a2:
	ci = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ci {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = ci + 1
a3:
	cj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cj {
		goto aa
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ck
	if ck != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aa:
	J = aM
	D = aN
	cl = b + 72
	cm = 1
	goto ap
aq:
	co = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < co {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = co + 1
a4:
	T = m.Env.PyObject_Vectorcall(m, J, cl, cm, E)
	a = m.M
	if D == 0 {
		goto y
	}
	cp = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cp {
		goto y
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cq
	if cq != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
y:
	cr = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cr {
		goto ab
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cs
	if cs != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ab:
	ct = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ct {
		goto ac
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cu
	if cu != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ac:
	ak = 0
	if T == 0 {
		K = 0
		L = ak
		N = 311
		goto F
	}
	aO = 0
	Fn7066(m, T, aO, aO, aO)
	a = m.M
	aP = 311
	cv = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cv {
		v = ak
		w = aP
		goto a
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cw
	if cw != 0 {
		v = ak
		w = aP
		goto a
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	v = ak
	w = aP
	goto a
}
func Fn7299(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cR
	eu = *(*int64)(unsafe.Add(a, uint32(aQ)+uint32(_consts[108])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = X + 36390
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = X + 21106
	cU = m.G13
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = m.Env.PyErr_Format(m, cV, X+104387, b)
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
	Fn7247(m, cP+36360, 117, cP+2271)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ap + 36390
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ap + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ap + 21106
	er = m.G13
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = m.Env.PyErr_Format(m, es, ap+104387, b+32)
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
	a1 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[109])))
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
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[110])))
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
	Fn7247(m, cy+36360, o, cy+2271)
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
	cY = Fn7289(m, l3, aR, b+64, ax, b+56, l2, W, cX+36390, ax)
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
	cT = Fn7289(m, l3, aR, b+64, au, b+56, l2, W, cS+36390, au)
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
	Fn7247(m, cv+36360, t, cv+2271)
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
	df = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[111])))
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
	Fn7247(m, bd+36360, 123, bd+2271)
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
	dc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[111])))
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
	bf = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[112])))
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
	bp = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[110])))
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
	bs = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[113])))
	dx = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(dx)+64))
	if bt == 0 {
		goto aH
	}
	dy = m.G1
	dz = m.Env.Py_EnterRecursiveCall(m, dy+8445)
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
	dC = m.G18
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	m.Env.PyErr_SetString(m, dD, dB+40250)
	a = m.M
	goto m
aC:
	dj = m.Env.PyObject_GetAttr(m, c, bf)
	a = m.M
	h = dj
	goto aD
aE:
	dk = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[114])))
	dl = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(dl)+64))
	if bi == 0 {
		goto aI
	}
	aC = 133
	dm = m.G1
	dn = m.Env.Py_EnterRecursiveCall(m, dm+8445)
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
	dq = m.G18
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	m.Env.PyErr_SetString(m, dr, dp+40250)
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
	v = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[115])))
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
	dG = m.G23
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
	dR = Fn7300(m, dQ)
	a = m.M
	I = dR
	goto q
aJ:
	dN = m.G24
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
	dI = m.G12
	if w == dI {
		goto N
	}
	dJ = m.G11
	if w == dJ {
		goto N
	}
	dK = m.G5
	if w != dK {
		goto aU
	}
N:
	dL = m.G12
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
	bP = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[116])))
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
	dY = m.G12
	if k == dY {
		goto O
	}
	dZ = m.G11
	if k == dZ {
		goto O
	}
	d0 = m.G5
	if k != d0 {
		goto a1
	}
O:
	d1 = m.G12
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
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[116])))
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
	b1 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[117])))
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
	d8 = m.G25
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
	el = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[118])))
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
	em = m.G13
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	N = Fn7242(m, en, b+68, -2147483647, b8)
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
	Fn7301(m, N)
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
	eo = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eo
	C = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[119])))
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
	eq = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[120])))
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
	d9 = m.G24
	if aL != d9 {
		goto bb
	}
	ea = m.G24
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
	ed = m.G23
	if aL == ed {
		ee = m.G23
		ef = *(*int32)(unsafe.Add(a, uint32(ee)+44))
		eg = m.T0[ef].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		ae = eg
		goto V
	}
	eh = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[121])))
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
func Fn9079(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aj, c0, b, aM, ak, al, aN, am, aO, an, aP, ao, c1, c2, aQ, c3 int32
	var aR, c4, aS, W, c5, ap, c6, X, aT, aq, ar, aU, as, aV, c7, aW int32
	var c8, aX, F, c9, aY, aZ, da, db, dc, k, e, f, a0, dd, de, a1 int32
	var df, dg, dh, g, di, dj, dk, o, dl, a2, dm, a3, dn, do, l, a4 int32
	var a5, dp, dq, at, au, a6, a7, a8, a9, G, av, ba, bb, bc, H, bd int32
	var be, bf, aw, ax, bg, bh, ay, bi, dr, bj, ds, bk, dt, du, i, bl int32
	var dv, dw, dx, dy, bm, bn, bo, bp, bq, br, az, dz, dA, r, bs, bt int32
	var dB, bu, dC, bv, dD, dE, s, bw, bx, by, bz, bA, dF, dG, p, dH int32
	var bB, dI, bC, dJ, dK, h, bD, bE, dL, bF, dM, bG, dN, dO, t, I int32
	var bH, bI, dP, dQ, J, K, bJ, bK, aA, aB, bL, bM, u, L, Y, Z int32
	var N, bN, bO, bP, bQ, bR, aC, aD, bS, bT, aE, bU, dR, dS, dT, dU int32
	var bV, bW, aa, bX, bY, aF, bZ, b0, b1, b2, dV, dW, b3, dX, dY, dZ int32
	var C, d0, d1, ab, b4, b5, b6, b7, b8, b9, ca, d2, d3, cb, d4, d5 int32
	var d6, v, d7, cc, d8, cd, d9, ea, j, eb, ec, ed, ee, ce, cf, cg int32
	var ch, ef, eg, eh, ei, q, ej, ci, ek, cj, el, em, n, en, ck, cl int32
	var eo, ep, aG, aH, cm, cn, co, cp, O, aI, cq, cr, cs, P, ct, cu int32
	var eq, cv, aJ, cw, er, cx, cy, cz, cA, w, x, y, cB, cC, Q, R int32
	var aK, aL, cD, cE, z, A, B, cF, cG, S, T, U, c, d, cH, D int32
	var E, cI, cJ, cK, cL, ac, cM, cN, ad, cO, cP, ae, cQ, cR, cS, af int32
	var es, et, eu, ag, cT, cU, ah, cV, cW, ai, cX, cY, cZ, V int32
	var ev, ew int64
	_, _, _ = c9, dc, eu
	aj = 0
	c0 = m.G0
	b = c0 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	aM = m.G1
	ev = *(*int64)(unsafe.Add(a, uint32(aM)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(aM)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ew
	if l3 == aj {
		goto r
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ak < 0 {
		goto i
	}
	if ak == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto X
	default:
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = F + 9772
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F + 21106
	c9 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto Z
	}
	aY = F + 4536
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aY
	if l2 < 2 {
		goto ab
	}
	aZ = 3
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aZ
	da = m.G13
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = m.Env.PyErr_Format(m, db, F+104387, b)
	a = m.M
e:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ah == 0 {
		goto j
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cV {
		goto j
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cW
	if cW != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
j:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ai == 0 {
		goto k
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cX {
		goto k
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cY
	if cY != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
k:
	cZ = m.G1
	Fn8910(m, cZ+9744, 319, cZ+1306)
	a = m.M
	V = 0
f:
	m.G0 = b + 96
	return V
i:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ag == 0 {
		goto e
	}
	cT = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cT {
		goto e
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cU
	if cU != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	goto e
v:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = cS
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = af + 9772
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = af + 5039
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = af + 21106
	es = m.G13
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = m.Env.PyErr_Format(m, et, af+104387, b+32)
	a = m.M
	goto i
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+80))
	f = *(*int32)(unsafe.Add(a, uint32(b)+84))
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dd = m.G10
	de = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[124])))
	if a0 == dd {
		goto ad
	}
	df = m.G38
	if a0 != df {
		goto ae
	}
ad:
	dg = Fn9076(m, f, a1)
	a = m.M
	g = dg
af:
	if g != 0 {
		goto ag
	}
	c = 325
	d = 0
a:
	cH = m.G1
	Fn8910(m, cH+9744, c, cH+1306)
	a = m.M
	D = 0
	E = d
w:
	if g == 0 {
		goto l
	}
	cI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cI {
		goto l
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cJ
	if cJ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	if E == 0 {
		goto m
	}
	cK = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cK {
		goto m
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cL
	if cL != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
m:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ac == 0 {
		goto n
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cM {
		goto n
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cN
	if cN != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
n:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ad == 0 {
		goto o
	}
	cO = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cO {
		goto o
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cP
	if cP != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
o:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ae == 0 {
		V = D
		goto f
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cQ {
		V = D
		goto f
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cR
	if cR != 0 {
		V = D
		goto f
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	V = D
	goto f
r:
	switch l2 + -2 {
	case 0:
		aq = aj
		goto x
	case 1:
		goto ah
	default:
		goto Y
	}
s:
	ao = 0
	c1 = m.G1
	c2 = Fn9038(m, l3, l1+l2<<2, b+64, ao, b+80, l2, ak, c1+9772, ao)
	a = m.M
	if c2 < ao {
		goto i
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aQ != 0 {
		W = aQ
		goto ai
	}
	c3 = m.G12
	aR = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < aR {
		goto aj
	}
	c4 = m.G12
	*(*int32)(unsafe.Add(a, uint32(c4))) = aR + 1
aj:
	aS = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aS
	W = aS
ai:
	if 1 < uint32(l2) {
		k = W
		goto b
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if c5 == 0 {
		cS = l2
		goto v
	}
	ap = l2 + 1
	if ap == 2 {
		k = W
		goto b
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(b+80+ap<<2)))
	if c6 == 0 {
		cS = ap
		goto v
	}
	k = W
	goto b
t:
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aP {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aP + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = an
	goto s
u:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aO {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aO + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = am
	goto t
X:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aN {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aN + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = al
	goto u
x:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aU {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aU + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	aV = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aV {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aV + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = as
	if aq != 0 {
		k = aq
		goto b
	}
	c7 = m.G12
	aW = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < aW {
		goto ap
	}
	c8 = m.G12
	*(*int32)(unsafe.Add(a, uint32(c8))) = aW + 1
ap:
	aX = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aX
	k = aX
	goto b
ah:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aT {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aT + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = X
	aq = X
	goto x
Z:
	aY = F + 5039
	goto aa
ab:
	aZ = 2
	goto ac
ae:
	dh = m.Env.PyObject_GetItem(m, f, a1)
	a = m.M
	g = dh
	goto af
ag:
	di = m.G5
	if g != di {
		goto ar
	}
	dj = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[125])))
	o = Fn8897(m, dk)
	a = m.M
	if o != 0 {
		goto as
	}
	c = 327
	d = 0
	goto a
c:
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	c = T
	d = U
	goto a
g:
	if z == 0 {
		c = A
		d = B
		goto a
	}
	cF = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cF {
		c = A
		d = B
		goto a
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cG
	if cG != 0 {
		c = A
		d = B
		goto a
	}
	S = z
	T = A
	U = B
	goto c
p:
	aK = 329
	aL = 0
	cD = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cD {
		z = R
		A = aK
		B = aL
		goto g
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cE
	if cE != 0 {
		z = R
		A = aK
		B = aL
		goto g
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	z = R
	A = aK
	B = aL
	goto g
d:
	cB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cB {
		c = x
		d = y
		goto a
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cC
	if cC != 0 {
		c = x
		d = y
		goto a
	}
	S = w
	T = x
	U = y
	goto c
ar:
	dr = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[126])))
	ds = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(ds)+72))
	if bk == 0 {
		goto at
	}
	dt = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, e, bj)
	a = m.M
	i = dt
au:
	bl = 329
	if i != 0 {
		goto av
	}
	c = bl
	d = 0
	goto a
as:
	dl = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[127])))
	dm = *(*int32)(unsafe.Add(a, uint32(o)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(dm)+72))
	if a3 == 0 {
		goto aw
	}
	dn = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, o, a2)
	a = m.M
	l = dn
ax:
	if l != 0 {
		goto ay
	}
	w = o
	x = 327
	y = 0
	goto d
aw:
	do = m.Env.PyObject_GetAttr(m, o, a2)
	a = m.M
	l = do
	goto ax
ay:
	a4 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a4 {
		goto y
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a5
	if a5 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
y:
	dp = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dq = m.G22
	if dp == dq {
		goto az
	}
	G = l
	av = 0
	ba = -2147483648
	bb = b + 68
aA:
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	H = Fn8906(m, G, bb, ba, bc)
	a = m.M
	Fn8880(m, av)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bd {
		goto z
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = be
	if be != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
z:
	bf = 327
	aw = 0
	if H == aw {
		c = bf
		d = aw
		goto a
	}
	ax = 0
	Fn8945(m, H, ax, ax, ax)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bg {
		c = bf
		d = aw
		goto a
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bh
	ay = 0
	bi = 327
	if bh == ay {
		S = H
		T = bi
		U = ay
		goto c
	}
	c = bi
	d = ay
	goto a
az:
	at = *(*int32)(unsafe.Add(a, uint32(l)+8))
	au = *(*int32)(unsafe.Add(a, uint32(l)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < a6 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = a6 + 1
aB:
	a7 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < a7 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = a7 + 1
aC:
	a8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a8 {
		goto A
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a9
	if a9 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
A:
	G = at
	av = au
	ba = 1
	bb = b + 64
	goto aA
at:
	du = m.Env.PyObject_GetAttr(m, e, bj)
	a = m.M
	i = du
	goto au
av:
	dv = m.G12
	if i == dv {
		goto B
	}
	dw = m.G11
	if i == dw {
		goto B
	}
	dx = m.G5
	if i != dx {
		goto aD
	}
B:
	dy = m.G12
	bo = base.B2i32(i == dy)
aE:
	bp = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bp {
		goto C
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bq
	if bq != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	if bo == 0 {
		goto D
	}
	br = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < br {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = br + 1
aF:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = az
	dz = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	r = m.Env.PyObject_VectorcallMethod(m, dA, b+64, int32(-2147483647), az)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bs {
		goto E
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bt
	if bt != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
E:
	if r == 0 {
		c = bl
		d = az
		goto a
	}
	dB = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[126])))
	dC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(dC)+72))
	if bv == 0 {
		goto aG
	}
	dD = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, e, bu)
	a = m.M
	s = dD
aH:
	if s != 0 {
		goto aI
	}
	Q = r
	R = 0
	goto p
aD:
	bm = 0
	bn = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if bn < bm {
		Q = i
		R = bm
		goto p
	}
	bo = bn
	goto aE
F:
	if b0 == 0 {
		goto h
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b1 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = b1 + 1
aJ:
	b2 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dV = m.G10
	dW = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[129])))
	if b2 == dV {
		goto aK
	}
	dX = m.G38
	if b2 != dX {
		goto aL
	}
aK:
	dY = Fn9076(m, f, b3)
	a = m.M
	C = dY
aM:
	if C != 0 {
		goto aN
	}
	w = e
	x = 333
	y = 0
	goto d
G:
	bX = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bX {
		goto H
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bY
	if bY != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
H:
	aF = 0
	bZ = 330
	if h == aF {
		c = bZ
		d = aF
		goto a
	}
	w = h
	x = bZ
	y = aF
	goto d
D:
	dR = m.G12
	if k == dR {
		goto I
	}
	dS = m.G11
	if k == dS {
		goto I
	}
	dT = m.G5
	if k != dT {
		goto aO
	}
I:
	dU = m.G12
	b0 = base.B2i32(k == dU)
	goto F
aG:
	dE = m.Env.PyObject_GetAttr(m, e, bu)
	a = m.M
	s = dE
	goto aH
aI:
	bw = m.Env.PySequence_Contains(m, s, r)
	a = m.M
	if bw < 0 {
		Q = r
		R = s
		goto p
	}
	bx = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bx {
		goto J
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = by
	if by != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
J:
	bz = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bz {
		goto K
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bA
	if bA != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
K:
	if bw != 0 {
		goto D
	}
	dF = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[125])))
	p = Fn8897(m, dG)
	a = m.M
	if p == 0 {
		c = 330
		d = 0
		goto a
	}
	dH = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[130])))
	dI = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(dI)+72))
	if bC == 0 {
		goto aP
	}
	dJ = m.T0[bC].(func(*base.Module, int32, int32) int32)(m, p, bB)
	a = m.M
	h = dJ
aQ:
	if h == 0 {
		aa = p
		goto G
	}
	bD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bD {
		goto L
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bE
	if bE != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
L:
	dL = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[126])))
	dM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(dM)+72))
	if bG == 0 {
		goto aR
	}
	dN = m.T0[bG].(func(*base.Module, int32, int32) int32)(m, e, bF)
	a = m.M
	t = dN
aS:
	if t != 0 {
		goto aT
	}
	w = h
	x = 330
	y = 0
	goto d
aP:
	dK = m.Env.PyObject_GetAttr(m, p, bB)
	a = m.M
	h = dK
	goto aQ
aR:
	dO = m.Env.PyObject_GetAttr(m, e, bF)
	a = m.M
	t = dO
	goto aS
aT:
	I = m.Env.PySet_New(m, t)
	a = m.M
	if I == 0 {
		aa = t
		goto G
	}
	bH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bH {
		goto M
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bI
	if bI != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
M:
	dP = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dQ = m.G22
	if dP == dQ {
		goto aU
	}
	u = h
	L = 0
	Y = b + 68
	Z = -2147483647
q:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = I
	N = Fn8906(m, u, Y, Z, 0)
	a = m.M
	Fn8880(m, L)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bN {
		goto N
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bO
	if bO != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
N:
	bP = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bP {
		goto O
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bQ
	if bQ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
O:
	bR = 330
	aC = 0
	if N == aC {
		c = bR
		d = aC
		goto a
	}
	aD = 0
	Fn8945(m, N, aD, aD, aD)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bS {
		c = bR
		d = aC
		goto a
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bT
	aE = 0
	bU = 330
	if bT == aE {
		S = N
		T = bU
		U = aE
		goto c
	}
	c = bU
	d = aE
	goto a
aU:
	J = *(*int32)(unsafe.Add(a, uint32(h)+8))
	K = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bJ {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bJ + 1
aV:
	bK = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bK {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bK + 1
aW:
	aA = 2
	aB = b + 64
	bL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bL {
		u = J
		L = K
		Y = aB
		Z = aA
		goto q
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bM
	if bM != 0 {
		u = J
		L = K
		Y = aB
		Z = aA
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	u = J
	L = K
	Y = aB
	Z = aA
	goto q
aO:
	bV = 0
	bW = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if bV <= bW {
		b0 = bW
		goto F
	}
	c = 332
	d = bV
	goto a
h:
	ca = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d2 = m.G10
	d3 = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[131])))
	if ca == d2 {
		goto aX
	}
	d4 = m.G38
	if ca != d4 {
		goto aY
	}
aX:
	d5 = Fn9076(m, f, cb)
	a = m.M
	v = d5
aZ:
	if v != 0 {
		goto a0
	}
	c = 335
	d = 0
	goto a
aL:
	dZ = m.Env.PyObject_GetItem(m, f, b3)
	a = m.M
	C = dZ
	goto aM
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	d0 = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	ab = m.Env.PyObject_VectorcallMethod(m, d1, b+64, int32(-2147483646), int32(0))
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b4 {
		goto P
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b5
	if b5 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
P:
	b6 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b6 {
		goto Q
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = b7
	if b7 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
Q:
	if ab == 0 {
		c = 333
		d = 0
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b8 {
		goto h
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = b9
	if b9 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	goto h
aY:
	d6 = m.Env.PyObject_GetItem(m, f, cb)
	a = m.M
	v = d6
	goto aZ
a0:
	d7 = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[133])))
	d8 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(d8)+72))
	if cd == 0 {
		goto a1
	}
	d9 = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, e, cc)
	a = m.M
	j = d9
a2:
	if j != 0 {
		goto a3
	}
	c = 336
	d = v
	goto a
a1:
	ea = m.Env.PyObject_GetAttr(m, e, cc)
	a = m.M
	j = ea
	goto a2
a3:
	eb = m.G12
	if j == eb {
		goto R
	}
	ec = m.G11
	if j == ec {
		goto R
	}
	ed = m.G5
	if j != ed {
		goto a4
	}
R:
	ee = m.G12
	cf = base.B2i32(j == ee)
a5:
	cg = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cg {
		goto S
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ch
	if ch != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
S:
	ef = m.G5
	if v != ef {
		goto T
	}
	if cf == 0 {
		goto T
	}
	eg = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[125])))
	ei = m.G5
	q = Fn8897(m, eh)
	a = m.M
	if q != 0 {
		goto a6
	}
	c = 337
	d = ei
	goto a
a4:
	ce = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if 0 <= ce {
		cf = ce
		goto a5
	}
	z = j
	A = 336
	B = v
	goto g
T:
	cA = *(*int32)(unsafe.Add(a, uint32(f)))
	if cA <= 1073741823 {
		goto a7
	}
	D = f
	E = v
	goto w
a6:
	ej = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[134])))
	ek = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(ek)+72))
	if cj == 0 {
		goto a8
	}
	el = m.T0[cj].(func(*base.Module, int32, int32) int32)(m, q, ci)
	a = m.M
	n = el
a9:
	en = m.G5
	if n != 0 {
		goto ba
	}
	w = q
	x = 337
	y = en
	goto d
a8:
	em = m.Env.PyObject_GetAttr(m, q, ci)
	a = m.M
	n = em
	goto a9
ba:
	ck = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ck {
		goto U
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cl
	if cl != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
U:
	eo = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ep = m.G22
	if eo == ep {
		goto bb
	}
	O = n
	aI = 0
	cq = -2147483648
	cr = b + 68
bc:
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cs
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aI
	P = Fn8906(m, O, cr, cq, cs)
	a = m.M
	Fn8880(m, aI)
	a = m.M
	ct = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ct {
		goto V
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cu
	if cu != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
V:
	eq = m.G5
	cv = 337
	if P == 0 {
		c = cv
		d = eq
		goto a
	}
	aJ = 0
	Fn8945(m, P, aJ, aJ, aJ)
	a = m.M
	cw = *(*int32)(unsafe.Add(a, uint32(P)))
	er = m.G5
	if 1073741823 < cw {
		c = cv
		d = er
		goto a
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cx
	cy = m.G5
	cz = 337
	if cx == 0 {
		S = P
		T = cz
		U = cy
		goto c
	}
	c = cz
	d = cy
	goto a
bb:
	aG = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < cm {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = cm + 1
bd:
	cn = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cn {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = cn + 1
be:
	co = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < co {
		goto W
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cp
	if cp != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
W:
	O = aG
	aI = aH
	cq = 1
	cr = b + 64
	goto bc
a7:
	*(*int32)(unsafe.Add(a, uint32(f))) = cA + 1
	D = f
	E = v
	goto w
}
