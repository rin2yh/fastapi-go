//go:build !arm64 && !amd64

package p81

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p80"
	"unsafe"
)

func Fn3364(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ek, b, bD, el, am, bE, aZ, bF, a0, bG, em, en, a1, bH, a2, bI int32
	var an, eo, ep, eq, er, es, bJ, a3, a4, bK, et, bL, bM, a5, y, z int32
	var eu, ev, ew, ex, bN, c, bO, N, bP, bQ, a6, ao, ap, ey, ez, bR int32
	var eA, bS, d, eB, bT, eC, bU, eD, eE, n, bV, bW, r, bX, bY, eF int32
	var bZ, eG, b0, eH, eI, o, aq, b1, b2, b3, b4, b5, b6, eJ, b7, eK int32
	var b8, eL, eM, h, b9, eN, ca, eO, cb, eP, eQ, s, cc, cd, ce, cf int32
	var cg, ch, g, ci, cj, ck, cl, cm, cn, co, cp, eR, eS, cq, cr, cs int32
	var a7, eT, a8, ar, ct, f, eU, cu, eV, cv, eW, eX, e, cw, cx, eY int32
	var cy, eZ, cz, e0, e1, t, cA, cB, e2, cC, e3, cD, e4, e5, A, cE int32
	var e6, e7, as, cF, cG, cH, cI, cJ, cK, cL, cM, a9, cN, cO, cP, cQ int32
	var cR, B, u, e8, ba, cS, e9, fa, C, cT, fb, fc, i, cU, cV, cW int32
	var cX, cY, fd, cZ, fe, c0, ff, fg, v, p, c1, c2, c3, fh, c4, fi int32
	var c5, fj, fk, c6, c7, c8, c9, da, D, db, j, bb, fl, dc, dd, bc int32
	var de, O, df, bd, be, dg, k, l, bf, fm, dh, fn, di, fo, fp, q int32
	var dj, w, dk, dl, dm, fq, dn, fr, do, fs, ft, dp, dq, dr, ds, dt int32
	var at, du, dv, dw, dx, dy, dz, E, au, av, fu, fv, aw, dA, dB, dC int32
	var dD, dE, dF, ax, F, G, dG, ay, dH, dI, dJ, dK, dL, dM, az, dN int32
	var dO, dP, aA, dQ, dR, dS, aB, aC, dT, dU, P, Q, R, bg, bh, bi int32
	var bj, bk, bl, S, bm, bn, bo, bp, bq, br, dV, aD, H, aE, aF, aG int32
	var aH, aI, aJ, dW, dX, bs, bt, bu, bv, bw, bx, by, T, U, V, W int32
	var X, Y, Z, dY, dZ, aa, ab, ac, ad, ae, af, aK, aL, aM, aN, aO int32
	var aP, d0, d1, x, aQ, aR, aS, aT, d2, d3, I, J, K, L, bz, bA int32
	var bB, bC, d4, ag, ah, ai, aj, d5, d6, d7, d8, d9, ea, aU, eb, ec int32
	var aV, ed, ee, ak, aW, fw, fx, fy, aX, ef, eg, aY, eh, ei, ej, al int32
	var fz int64
	_, _, _ = eq, fv, fy
	ek = m.G0
	b = ek - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	bD = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = el
	fz = *(*int64)(unsafe.Add(a, uint32(bD)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fz
	if l3 == 0 {
		goto F
	}
	am = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if am < 0 {
		goto c
	}
	if am == 0 {
		goto F
	}
	bE = l1 + l2<<2
	switch l2 {
	case 0:
		goto am
	case 1:
		goto G
	case 2:
		goto an
	default:
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = an + 50120
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = an + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = an + 21592
	eo = m.G15
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = m.Env.PyErr_Format(m, ep, an+102398, b)
	a = m.M
d:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aY == 0 {
		goto l
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < eh {
		goto l
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = ei
	if ei != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
l:
	ej = m.G1
	Fn3161(m, ej+49657, 845, ej+811)
	a = m.M
	al = 0
e:
	m.G0 = b + 112
	return al
c:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aX == 0 {
		goto d
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ef {
		goto d
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = eg
	if eg != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aW = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aW + 50120
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aW + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aW + 21592
	fw = m.G15
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	fy = m.Env.PyErr_Format(m, fx, aW+102398, b+32)
	a = m.M
	goto c
ap:
	ak = y + 2
	goto a
aq:
	ak = y + 3
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bO = *(*int32)(unsafe.Add(a, uint32(b)+60))
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = N
	bP = 860
	bQ = m.Env.PyObject_Size(m, bO)
	a = m.M
	if bQ != -1 {
		goto ar
	}
	a6 = 0
	bz = a6
	bA = a6
	bB = a6
	bC = bP
H:
	d4 = m.G1
	Fn3161(m, d4+49657, bC, d4+811)
	a = m.M
	ag = bz
	ah = bA
	ai = bB
	aj = N
as:
	if ag == 0 {
		goto m
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < d5 {
		goto m
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = d6
	if d6 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
m:
	if ah == 0 {
		goto n
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < d7 {
		goto n
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = d8
	if d8 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
n:
	if ai == 0 {
		goto o
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < d9 {
		goto o
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ea
	if ea != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
o:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aU == 0 {
		goto p
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eb {
		goto p
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = ec
	if ec != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
p:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aV == 0 {
		al = aj
		goto e
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ed {
		al = aj
		goto e
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = ee
	if ee != 0 {
		al = aj
		goto e
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	al = aj
	goto e
I:
	bJ = (2 - l2) & 3
	if bJ == 0 {
		a5 = l2
		goto at
	}
	a3 = l2
	a4 = b + 56 + l2<<2
	bK = bJ
au:
	et = *(*int32)(unsafe.Add(a, uint32(a4)))
	if et == 0 {
		ak = a3
		goto a
	}
	bL = a3 + 1
	bM = bK + -1
	if bM != 0 {
		a3 = bL
		a4 = a4 + 4
		bK = bM
		goto au
	}
	a5 = bL
at:
	if uint32(l2+1) < 3 {
		goto f
	}
	y = a5
	z = b + 56 + a5<<2
av:
	eu = *(*int32)(unsafe.Add(a, uint32(z)))
	if eu == 0 {
		ak = y
		goto a
	}
	ev = *(*int32)(unsafe.Add(a, uint32(z+4)))
	if ev != 0 {
		goto aw
	}
	ak = y + 1
	goto a
am:
	er = m.G1
	es = Fn3268(m, l3, bE, b+64, b+56, l2, am, er+50120)
	a = m.M
	if es < 0 {
		goto c
	}
	goto I
F:
	if l2 != 2 {
		goto ao
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bH = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bH {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bH + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bI {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bI + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a2
	goto f
G:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bG = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < bG {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = bG + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a0
	em = m.G1
	en = Fn3268(m, l3, bE, b+64, b+56, l2, am, em+50120)
	a = m.M
	if en < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto I
an:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bF {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bF + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aZ
	goto G
aw:
	ew = *(*int32)(unsafe.Add(a, uint32(z+8)))
	if ew == 0 {
		goto ap
	}
	ex = *(*int32)(unsafe.Add(a, uint32(z+12)))
	if ex == 0 {
		goto aq
	}
	bN = y + 4
	if bN != 2 {
		y = bN
		z = z + 16
		goto av
	}
	goto f
ar:
	ao = m.Env.PyLong_FromSsize_t(m, bQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ao
	ap = 0
	if ao == ap {
		bz = ap
		bA = ap
		bB = ap
		bC = bP
		goto H
	}
	ey = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	ez = m.G25
	if ey == ez {
		d = ao
		goto aB
	}
	bR = 0
	eA = Fn3358(m, b+108)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if eA < bR {
		goto aC
	}
	d = bS
aB:
	eB = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[2])))
	eC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(eC)+72))
	if bU == 0 {
		goto aD
	}
	eD = m.T0[bU].(func(*base.Module, int32, int32) int32)(m, c, bT)
	a = m.M
	n = eD
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = n
	if n != 0 {
		goto aF
	}
	bV = 0
	I = bV
	J = d
	K = bV
	L = 861
b:
	bz = J
	bA = I
	bB = K
	bC = L
	goto H
g:
	if x == 0 {
		goto q
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < d2 {
		goto q
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = d3
	if d3 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
q:
	I = aQ
	J = aR
	K = aT
	L = aS
	goto b
J:
	d0 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < d0 {
		x = aK
		aQ = aM
		aR = aN
		aS = aO
		aT = aP
		goto g
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = d1
	if d1 != 0 {
		x = aK
		aQ = aM
		aR = aN
		aS = aO
		aT = aP
		goto g
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	x = aK
	aQ = aM
	aR = aN
	aS = aO
	aT = aP
	goto g
h:
	if ab == 0 {
		x = aa
		aQ = ac
		aR = ad
		aS = ae
		aT = af
		goto g
	}
	aK = aa
	aL = ab
	aM = ac
	aN = ad
	aO = ae
	aP = af
	goto J
r:
	dY = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dY {
		aa = T
		ab = U
		ac = W
		ad = X
		ae = Y
		af = Z
		goto h
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dZ
	if dZ != 0 {
		aa = T
		ab = U
		ac = W
		ad = X
		ae = Y
		af = Z
		goto h
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	aa = T
	ab = U
	ac = W
	ad = X
	ae = Y
	af = Z
	goto h
K:
	if bu == 0 {
		aa = bs
		ab = bt
		ac = bv
		ad = bw
		ae = bx
		af = by
		goto h
	}
	T = bs
	U = bt
	V = bu
	W = bv
	X = bw
	Y = bx
	Z = by
	goto r
i:
	dW = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dW {
		goto L
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dX
	if dX != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
L:
	bs = aH
	bt = aD
	bu = aE
	bv = aF
	bw = aG
	bx = aI
	by = aJ
	goto K
s:
	dV = 0
	aD = dV
	H = bm
	aE = bn
	aF = bo
	aG = bp
	aH = dV
	aI = bq
	aJ = br
	goto i
M:
	ag = u
	ah = B
	ai = i
	aj = i
	goto as
N:
	S = 0
	if bg == S {
		bs = S
		bt = S
		bu = bh
		bv = bi
		bw = bj
		bx = bk
		by = bl
		goto K
	}
	aD = S
	H = bg
	aE = bh
	aF = bi
	aG = bj
	aH = S
	aI = bk
	aJ = bl
	goto i
O:
	Fn3324(m, D, b+104, b+100, b+96)
	a = m.M
	fm = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[2])))
	fn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	di = *(*int32)(unsafe.Add(a, uint32(fn)+72))
	if di == 0 {
		goto aG
	}
	fo = m.T0[di].(func(*base.Module, int32, int32) int32)(m, c, dh)
	a = m.M
	q = fo
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q
	dj = 0
	if q != 0 {
		goto aI
	}
	F = 0
	G = dj
P:
	dG = *(*int32)(unsafe.Add(a, uint32(D)+92))
	ay = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = bf
	if ay == 0 {
		goto t
	}
	dH = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dH {
		goto t
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dI
	if dI != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
t:
	if l == 0 {
		goto u
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dJ {
		goto u
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dK
	if dK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
u:
	if k == 0 {
		goto v
	}
	dL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dL {
		goto v
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dM
	if dM != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	az = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if az == 0 {
		goto w
	}
	dN = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dN {
		goto w
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dO
	if dO != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
w:
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dP
	aA = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aA == dP {
		goto x
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dQ {
		goto x
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dR
	if dR != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
x:
	dS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dS
	aB = 877
	aC = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aC == dS {
		P = F
		Q = G
		R = aB
		goto j
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dT {
		P = F
		Q = G
		R = aB
		goto j
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dU
	if dU != 0 {
		P = F
		Q = G
		R = aB
		goto j
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	P = F
	Q = G
	R = aB
j:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	bg = P
	bh = Q
	bi = B
	bj = u
	bk = R
	bl = C
	goto N
k:
	dg = 0
	k = dg
	l = dg
	bf = bb
	goto O
aC:
	be = 0
	bg = bS
	bh = bR
	bi = be
	bj = be
	bk = 860
	bl = be
	goto N
aD:
	eE = m.Env.PyObject_GetAttr(m, c, bT)
	a = m.M
	n = eE
	goto aE
aF:
	bW = 0
	r = Fn3359(m, n, d, bW)
	a = m.M
	if r != 0 {
		goto aJ
	}
	ce = n
	cf = bW
	cg = 861
aK:
	ch = 0
	bm = ce
	bn = ch
	bo = cf
	bp = d
	bq = cg
	br = ch
	goto s
Q:
	e8 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[3])))
	cS = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < cS {
		C = ba
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = cS + 1
	e9 = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[3])))
	C = fa
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	cT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cT {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cT + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bO
	fb = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	i = m.Env.PyObject_VectorcallMethod(m, fc, b+64, int32(-2147483645), int32(0))
	a = m.M
	cU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cU {
		goto R
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cV
	if cV != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
R:
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cW
	if i == cW {
		goto aN
	}
	cX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cX {
		goto S
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cY
	if cY != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
S:
	fd = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[2])))
	fe = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(fe)+72))
	if c0 == 0 {
		goto aO
	}
	ff = m.T0[c0].(func(*base.Module, int32, int32) int32)(m, c, cZ)
	a = m.M
	v = ff
aP:
	if v != 0 {
		goto aQ
	}
	I = B
	J = u
	K = i
	L = 877
	goto b
aR:
	cm = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cm {
		goto T
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cn
	if cn != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	co = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < co {
		goto U
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cp
	if cp != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
U:
	eR = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eS = m.G25
	if eR != eS {
		goto aS
	}
	cq = *(*int32)(unsafe.Add(a, uint32(g)))
	if cq <= 1073741823 {
		goto aT
	}
	f = g
y:
	eU = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[5])))
	eV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(eV)+72))
	if cv == 0 {
		goto aU
	}
	eW = m.T0[cv].(func(*base.Module, int32, int32) int32)(m, c, cu)
	a = m.M
	e = eW
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = e
	cw = 864
	if e != 0 {
		goto aW
	}
	I = f
	J = d
	K = 0
	L = cw
	goto b
V:
	bm = ci
	bn = cj
	bo = ck
	bp = d
	bq = cl
	br = 0
	goto s
aX:
	g = Fn3360(m, h, s)
	a = m.M
	if g != 0 {
		goto aR
	}
	ci = h
	cj = s
	ck = cd
	cl = cc
	goto V
aJ:
	bX = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bX {
		goto W
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bY
	if bY != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
W:
	eF = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[6])))
	eG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(eG)+72))
	if b0 == 0 {
		goto aY
	}
	eH = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, c, bZ)
	a = m.M
	o = eH
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = o
	if o != 0 {
		goto a0
	}
	aq = 0
	T = aq
	U = aq
	V = r
	W = aq
	X = d
	Y = 861
	Z = aq
	goto r
aY:
	eI = m.Env.PyObject_GetAttr(m, c, bZ)
	a = m.M
	o = eI
	goto aZ
a0:
	b1 = 0
	b2 = Fn3330(m, r, o)
	a = m.M
	if !(b1 <= b2) {
		ci = o
		cj = r
		ck = b1
		cl = 861
		goto V
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b3 {
		goto X
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b4
	if b4 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
X:
	b5 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b5 {
		goto Y
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b6
	if b6 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Y:
	if b2 == 0 {
		B = 0
		u = d
		goto Q
	}
	eJ = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[6])))
	eK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(eK)+72))
	if b8 == 0 {
		goto a1
	}
	eL = m.T0[b8].(func(*base.Module, int32, int32) int32)(m, c, b7)
	a = m.M
	h = eL
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = h
	if h != 0 {
		goto a3
	}
	b9 = 0
	I = b9
	J = d
	K = b9
	L = 863
	goto b
a1:
	eM = m.Env.PyObject_GetAttr(m, c, b7)
	a = m.M
	h = eM
	goto a2
a3:
	eN = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[2])))
	eO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(eO)+72))
	if cb == 0 {
		goto a4
	}
	eP = m.T0[cb].(func(*base.Module, int32, int32) int32)(m, c, ca)
	a = m.M
	s = eP
a5:
	cc = 863
	cd = 0
	if s != 0 {
		goto aX
	}
	ce = h
	cf = cd
	cg = cc
	goto aK
a4:
	eQ = m.Env.PyObject_GetAttr(m, c, ca)
	a = m.M
	s = eQ
	goto a5
Z:
	if 1073741823 < a8 {
		f = ar
		goto y
	}
	ct = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ct
	if ct != 0 {
		f = ar
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	f = ar
	goto y
aS:
	cs = m.Env.PyNumber_Long(m, g)
	a = m.M
	if cs != 0 {
		goto a6
	}
	a7 = 0
	aK = a7
	aL = g
	aM = a7
	aN = d
	aO = 863
	aP = a7
	goto J
aT:
	cr = cq + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = cr
	a8 = cr
	ar = g
	goto Z
a6:
	eT = *(*int32)(unsafe.Add(a, uint32(g)))
	a8 = eT
	ar = cs
	goto Z
aU:
	eX = m.Env.PyObject_GetAttr(m, c, cu)
	a = m.M
	e = eX
	goto aV
aW:
	cx = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cx {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cx + 1
a7:
	eY = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[2])))
	eZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(eZ)+72))
	if cz == 0 {
		goto a8
	}
	e0 = m.T0[cz].(func(*base.Module, int32, int32) int32)(m, c, cy)
	a = m.M
	t = e0
a9:
	cA = 0
	if t != 0 {
		goto ba
	}
	cB = 0
	aD = e
	H = e
	aE = cB
	aF = f
	aG = d
	aH = cB
	aI = 866
	aJ = cA
	goto i
a8:
	e1 = m.Env.PyObject_GetAttr(m, c, cy)
	a = m.M
	t = e1
	goto a9
ba:
	e2 = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[6])))
	e3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(e3)+72))
	if cD == 0 {
		goto bb
	}
	e4 = m.T0[cD].(func(*base.Module, int32, int32) int32)(m, c, cC)
	a = m.M
	A = e4
bc:
	if A != 0 {
		goto bd
	}
	aD = e
	H = e
	aE = 0
	aF = f
	aG = d
	aH = t
	aI = 867
	aJ = cA
	goto i
bb:
	e5 = m.Env.PyObject_GetAttr(m, c, cC)
	a = m.M
	A = e5
	goto bc
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	cE = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	as = m.Env.PyObject_VectorcallMethod(m, e7, b+64, int32(-2147483642), int32(0))
	a = m.M
	cF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cF {
		goto aa
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cG
	if cG != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, e)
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
	cJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cJ {
		goto ac
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cK
	if cK != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ac:
	cL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cL {
		goto ad
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cM
	if cM != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ad:
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a9
	if as == a9 {
		I = f
		J = d
		K = a9
		L = cw
		goto b
	}
	cN = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cN {
		goto ae
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cO
	if cO != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
ae:
	cP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cP {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cP + 1
be:
	cQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cQ {
		goto af
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cR
	if cR != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
af:
	B = f
	u = f
	goto Q
aN:
	D = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	db = *(*int32)(unsafe.Add(a, uint32(D)+92))
	j = *(*int32)(unsafe.Add(a, uint32(db)))
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(db))) = bb
	if j == bb {
		goto bf
	}
	fl = m.G5
	if j != fl {
		goto bg
	}
bf:
	if j == 0 {
		goto k
	}
	dc = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dc {
		goto k
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dd
	if dd != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto k
aO:
	fg = m.Env.PyObject_GetAttr(m, c, cZ)
	a = m.M
	v = fg
	goto aP
aQ:
	p = Fn3282(m, v, i, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = p
	if p == 0 {
		c1 = 0
		T = c1
		U = c1
		V = v
		W = B
		X = u
		Y = 877
		Z = i
		goto r
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c2 {
		goto ag
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c3
	if c3 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ag:
	fh = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[2])))
	fi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(fi)+76))
	if c5 == 0 {
		goto bh
	}
	fj = m.T0[c5].(func(*base.Module, int32, int32, int32) int32)(m, c, c4, p)
	a = m.M
	c6 = fj
bi:
	c7 = 0
	if c7 <= c6 {
		goto bj
	}
	bm = p
	bn = c7
	bo = B
	bp = u
	bq = 877
	br = i
	goto s
bh:
	fk = m.Env.PyObject_SetAttr(m, c, c4, p)
	a = m.M
	c6 = fk
	goto bi
bj:
	c8 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c8 {
		goto ah
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c9
	if c9 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	da = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < da {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = da + 1
	goto M
bg:
	bc = *(*int32)(unsafe.Add(a, uint32(j)+4))
	de = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < de {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = de + 1
bk:
	O = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if O != 0 {
		goto bl
	}
	bd = 0
ai:
	k = bd
	l = bc
	bf = j
	goto O
bl:
	df = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < df {
		bd = O
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = df + 1
	bd = O
	goto ai
aG:
	fp = m.Env.PyObject_GetAttr(m, c, dh)
	a = m.M
	q = fp
	goto aH
aI:
	w = Fn3282(m, q, C, 1)
	a = m.M
	if w == 0 {
		F = q
		G = dj
		goto P
	}
	dk = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dk {
		goto aj
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dl
	if dl != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aj:
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dm
	fq = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[2])))
	fr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	do = *(*int32)(unsafe.Add(a, uint32(fr)+76))
	if do == dm {
		goto bm
	}
	fs = m.T0[do].(func(*base.Module, int32, int32, int32) int32)(m, c, dn, w)
	a = m.M
	dp = fs
bn:
	dq = 0
	if dq <= dp {
		goto bo
	}
	F = dq
	G = w
	goto P
bm:
	ft = m.Env.PyObject_SetAttr(m, c, dn, w)
	a = m.M
	dp = ft
	goto bn
bo:
	dr = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dr {
		goto ak
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ds
	if ds != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ak:
	dt = *(*int32)(unsafe.Add(a, uint32(D)+92))
	at = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = bf
	if at == 0 {
		goto z
	}
	du = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < du {
		goto z
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dv
	if dv != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
z:
	if l == 0 {
		goto A
	}
	dw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dw {
		goto A
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dx
	if dx != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
A:
	if k == 0 {
		goto B
	}
	dy = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dy {
		goto B
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dz
	if dz != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
B:
	E = *(*int32)(unsafe.Add(a, uint32(b)+96))
	au = *(*int32)(unsafe.Add(a, uint32(b)+104))
	av = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if av == 0 {
		goto al
	}
	fu = *(*int32)(unsafe.Add(a, uint32(av)+20))
	if fu == E {
		goto al
	}
	fv = m.Env.PyException_SetTraceback(m, av, E)
	a = m.M
al:
	aw = *(*int32)(unsafe.Add(a, uint32(D)+88))
	*(*int32)(unsafe.Add(a, uint32(D)+88)) = av
	if aw == 0 {
		goto C
	}
	dA = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dA {
		goto C
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dB
	if dB != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
C:
	if au == 0 {
		goto D
	}
	dC = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dC {
		goto D
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dD
	if dD != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
D:
	if E == 0 {
		goto E
	}
	dE = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dE {
		goto E
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dF
	if dF != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
E:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ax
	P = ax
	Q = ax
	R = 875
	goto j
}
func Fn3386(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ek, b, bD, el, am, bE, aZ, bF, a0, bG, em, en, a1, bH, a2, bI int32
	var an, eo, ep, eq, er, es, bJ, a3, a4, bK, et, bL, bM, a5, y, z int32
	var eu, ev, ew, ex, bN, c, bO, N, bP, bQ, a6, ao, ap, ey, ez, bR int32
	var eA, bS, d, eB, bT, eC, bU, eD, eE, n, bV, bW, r, bX, bY, eF int32
	var bZ, eG, b0, eH, eI, o, aq, b1, b2, b3, b4, b5, b6, eJ, b7, eK int32
	var b8, eL, eM, h, b9, eN, ca, eO, cb, eP, eQ, s, cc, cd, ce, cf int32
	var cg, ch, g, ci, cj, ck, cl, cm, cn, co, cp, eR, eS, cq, cr, cs int32
	var a7, eT, a8, ar, ct, f, eU, cu, eV, cv, eW, eX, e, cw, cx, eY int32
	var cy, eZ, cz, e0, e1, t, cA, cB, e2, cC, e3, cD, e4, e5, A, cE int32
	var e6, e7, as, cF, cG, cH, cI, cJ, cK, cL, cM, a9, cN, cO, cP, cQ int32
	var cR, B, u, e8, ba, cS, e9, fa, C, cT, fb, fc, i, cU, cV, cW int32
	var cX, cY, fd, cZ, fe, c0, ff, fg, v, p, c1, c2, c3, fh, c4, fi int32
	var c5, fj, fk, c6, c7, c8, c9, da, D, db, j, bb, fl, dc, dd, bc int32
	var de, O, df, bd, be, dg, k, l, bf, fm, dh, fn, di, fo, fp, q int32
	var dj, w, dk, dl, dm, fq, dn, fr, do, fs, ft, dp, dq, dr, ds, dt int32
	var at, du, dv, dw, dx, dy, dz, E, au, av, fu, fv, aw, dA, dB, dC int32
	var dD, dE, dF, ax, F, G, dG, ay, dH, dI, dJ, dK, dL, dM, az, dN int32
	var dO, dP, aA, dQ, dR, dS, aB, aC, dT, dU, P, Q, R, bg, bh, bi int32
	var bj, bk, bl, S, bm, bn, bo, bp, bq, br, dV, aD, H, aE, aF, aG int32
	var aH, aI, aJ, dW, dX, bs, bt, bu, bv, bw, bx, by, T, U, V, W int32
	var X, Y, Z, dY, dZ, aa, ab, ac, ad, ae, af, aK, aL, aM, aN, aO int32
	var aP, d0, d1, x, aQ, aR, aS, aT, d2, d3, I, J, K, L, bz, bA int32
	var bB, bC, d4, ag, ah, ai, aj, d5, d6, d7, d8, d9, ea, aU, eb, ec int32
	var aV, ed, ee, ak, aW, fw, fx, fy, aX, ef, eg, aY, eh, ei, ej, al int32
	var fz int64
	_, _, _ = eq, fv, fy
	ek = m.G0
	b = ek - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	bD = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = el
	fz = *(*int64)(unsafe.Add(a, uint32(bD)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fz
	if l3 == 0 {
		goto F
	}
	am = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if am < 0 {
		goto c
	}
	if am == 0 {
		goto F
	}
	bE = l1 + l2<<2
	switch l2 {
	case 0:
		goto am
	case 1:
		goto G
	case 2:
		goto an
	default:
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = an + 50120
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = an + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = an + 21592
	eo = m.G15
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = m.Env.PyErr_Format(m, ep, an+102398, b)
	a = m.M
d:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aY == 0 {
		goto l
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < eh {
		goto l
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = ei
	if ei != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
l:
	ej = m.G1
	Fn3161(m, ej+49513, 1115, ej+811)
	a = m.M
	al = 0
e:
	m.G0 = b + 112
	return al
c:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aX == 0 {
		goto d
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ef {
		goto d
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = eg
	if eg != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aW = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aW + 50120
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aW + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aW + 21592
	fw = m.G15
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	fy = m.Env.PyErr_Format(m, fx, aW+102398, b+32)
	a = m.M
	goto c
ap:
	ak = y + 2
	goto a
aq:
	ak = y + 3
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bO = *(*int32)(unsafe.Add(a, uint32(b)+60))
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = N
	bP = 1130
	bQ = m.Env.PyObject_Size(m, bO)
	a = m.M
	if bQ != -1 {
		goto ar
	}
	a6 = 0
	bz = a6
	bA = a6
	bB = a6
	bC = bP
H:
	d4 = m.G1
	Fn3161(m, d4+49513, bC, d4+811)
	a = m.M
	ag = bz
	ah = bA
	ai = bB
	aj = N
as:
	if ag == 0 {
		goto m
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < d5 {
		goto m
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = d6
	if d6 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
m:
	if ah == 0 {
		goto n
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < d7 {
		goto n
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = d8
	if d8 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
n:
	if ai == 0 {
		goto o
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < d9 {
		goto o
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ea
	if ea != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
o:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aU == 0 {
		goto p
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eb {
		goto p
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = ec
	if ec != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
p:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aV == 0 {
		al = aj
		goto e
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ed {
		al = aj
		goto e
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = ee
	if ee != 0 {
		al = aj
		goto e
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	al = aj
	goto e
I:
	bJ = (2 - l2) & 3
	if bJ == 0 {
		a5 = l2
		goto at
	}
	a3 = l2
	a4 = b + 56 + l2<<2
	bK = bJ
au:
	et = *(*int32)(unsafe.Add(a, uint32(a4)))
	if et == 0 {
		ak = a3
		goto a
	}
	bL = a3 + 1
	bM = bK + -1
	if bM != 0 {
		a3 = bL
		a4 = a4 + 4
		bK = bM
		goto au
	}
	a5 = bL
at:
	if uint32(l2+1) < 3 {
		goto f
	}
	y = a5
	z = b + 56 + a5<<2
av:
	eu = *(*int32)(unsafe.Add(a, uint32(z)))
	if eu == 0 {
		ak = y
		goto a
	}
	ev = *(*int32)(unsafe.Add(a, uint32(z+4)))
	if ev != 0 {
		goto aw
	}
	ak = y + 1
	goto a
am:
	er = m.G1
	es = Fn3268(m, l3, bE, b+64, b+56, l2, am, er+50120)
	a = m.M
	if es < 0 {
		goto c
	}
	goto I
F:
	if l2 != 2 {
		goto ao
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bH = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bH {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bH + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bI {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bI + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a2
	goto f
G:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bG = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < bG {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = bG + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a0
	em = m.G1
	en = Fn3268(m, l3, bE, b+64, b+56, l2, am, em+50120)
	a = m.M
	if en < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto I
an:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bF {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bF + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aZ
	goto G
aw:
	ew = *(*int32)(unsafe.Add(a, uint32(z+8)))
	if ew == 0 {
		goto ap
	}
	ex = *(*int32)(unsafe.Add(a, uint32(z+12)))
	if ex == 0 {
		goto aq
	}
	bN = y + 4
	if bN != 2 {
		y = bN
		z = z + 16
		goto av
	}
	goto f
ar:
	ao = m.Env.PyLong_FromSsize_t(m, bQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ao
	ap = 0
	if ao == ap {
		bz = ap
		bA = ap
		bB = ap
		bC = bP
		goto H
	}
	ey = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	ez = m.G25
	if ey == ez {
		d = ao
		goto aB
	}
	bR = 0
	eA = Fn3358(m, b+108)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if eA < bR {
		goto aC
	}
	d = bS
aB:
	eB = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[2])))
	eC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(eC)+72))
	if bU == 0 {
		goto aD
	}
	eD = m.T0[bU].(func(*base.Module, int32, int32) int32)(m, c, bT)
	a = m.M
	n = eD
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = n
	if n != 0 {
		goto aF
	}
	bV = 0
	I = bV
	J = d
	K = bV
	L = 1131
b:
	bz = J
	bA = I
	bB = K
	bC = L
	goto H
g:
	if x == 0 {
		goto q
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < d2 {
		goto q
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = d3
	if d3 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
q:
	I = aQ
	J = aR
	K = aT
	L = aS
	goto b
J:
	d0 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < d0 {
		x = aK
		aQ = aM
		aR = aN
		aS = aO
		aT = aP
		goto g
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = d1
	if d1 != 0 {
		x = aK
		aQ = aM
		aR = aN
		aS = aO
		aT = aP
		goto g
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	x = aK
	aQ = aM
	aR = aN
	aS = aO
	aT = aP
	goto g
h:
	if ab == 0 {
		x = aa
		aQ = ac
		aR = ad
		aS = ae
		aT = af
		goto g
	}
	aK = aa
	aL = ab
	aM = ac
	aN = ad
	aO = ae
	aP = af
	goto J
r:
	dY = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dY {
		aa = T
		ab = U
		ac = W
		ad = X
		ae = Y
		af = Z
		goto h
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dZ
	if dZ != 0 {
		aa = T
		ab = U
		ac = W
		ad = X
		ae = Y
		af = Z
		goto h
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	aa = T
	ab = U
	ac = W
	ad = X
	ae = Y
	af = Z
	goto h
K:
	if bu == 0 {
		aa = bs
		ab = bt
		ac = bv
		ad = bw
		ae = bx
		af = by
		goto h
	}
	T = bs
	U = bt
	V = bu
	W = bv
	X = bw
	Y = bx
	Z = by
	goto r
i:
	dW = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dW {
		goto L
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dX
	if dX != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
L:
	bs = aH
	bt = aD
	bu = aE
	bv = aF
	bw = aG
	bx = aI
	by = aJ
	goto K
s:
	dV = 0
	aD = dV
	H = bm
	aE = bn
	aF = bo
	aG = bp
	aH = dV
	aI = bq
	aJ = br
	goto i
M:
	ag = u
	ah = B
	ai = i
	aj = i
	goto as
N:
	S = 0
	if bg == S {
		bs = S
		bt = S
		bu = bh
		bv = bi
		bw = bj
		bx = bk
		by = bl
		goto K
	}
	aD = S
	H = bg
	aE = bh
	aF = bi
	aG = bj
	aH = S
	aI = bk
	aJ = bl
	goto i
O:
	Fn3324(m, D, b+104, b+100, b+96)
	a = m.M
	fm = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[2])))
	fn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	di = *(*int32)(unsafe.Add(a, uint32(fn)+72))
	if di == 0 {
		goto aG
	}
	fo = m.T0[di].(func(*base.Module, int32, int32) int32)(m, c, dh)
	a = m.M
	q = fo
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q
	dj = 0
	if q != 0 {
		goto aI
	}
	F = 0
	G = dj
P:
	dG = *(*int32)(unsafe.Add(a, uint32(D)+92))
	ay = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = bf
	if ay == 0 {
		goto t
	}
	dH = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dH {
		goto t
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dI
	if dI != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
t:
	if l == 0 {
		goto u
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dJ {
		goto u
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dK
	if dK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
u:
	if k == 0 {
		goto v
	}
	dL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dL {
		goto v
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dM
	if dM != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	az = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if az == 0 {
		goto w
	}
	dN = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dN {
		goto w
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dO
	if dO != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
w:
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dP
	aA = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aA == dP {
		goto x
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dQ {
		goto x
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dR
	if dR != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
x:
	dS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dS
	aB = 1147
	aC = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aC == dS {
		P = F
		Q = G
		R = aB
		goto j
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dT {
		P = F
		Q = G
		R = aB
		goto j
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dU
	if dU != 0 {
		P = F
		Q = G
		R = aB
		goto j
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	P = F
	Q = G
	R = aB
j:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	bg = P
	bh = Q
	bi = B
	bj = u
	bk = R
	bl = C
	goto N
k:
	dg = 0
	k = dg
	l = dg
	bf = bb
	goto O
aC:
	be = 0
	bg = bS
	bh = bR
	bi = be
	bj = be
	bk = 1130
	bl = be
	goto N
aD:
	eE = m.Env.PyObject_GetAttr(m, c, bT)
	a = m.M
	n = eE
	goto aE
aF:
	bW = 0
	r = Fn3359(m, n, d, bW)
	a = m.M
	if r != 0 {
		goto aJ
	}
	ce = n
	cf = bW
	cg = 1131
aK:
	ch = 0
	bm = ce
	bn = ch
	bo = cf
	bp = d
	bq = cg
	br = ch
	goto s
Q:
	e8 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[3])))
	cS = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < cS {
		C = ba
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = cS + 1
	e9 = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[3])))
	C = fa
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	cT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cT {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cT + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bO
	fb = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	i = m.Env.PyObject_VectorcallMethod(m, fc, b+64, int32(-2147483645), int32(0))
	a = m.M
	cU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cU {
		goto R
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cV
	if cV != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
R:
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cW
	if i == cW {
		goto aN
	}
	cX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cX {
		goto S
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cY
	if cY != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
S:
	fd = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[2])))
	fe = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(fe)+72))
	if c0 == 0 {
		goto aO
	}
	ff = m.T0[c0].(func(*base.Module, int32, int32) int32)(m, c, cZ)
	a = m.M
	v = ff
aP:
	if v != 0 {
		goto aQ
	}
	I = B
	J = u
	K = i
	L = 1147
	goto b
aR:
	cm = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cm {
		goto T
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cn
	if cn != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	co = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < co {
		goto U
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cp
	if cp != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
U:
	eR = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eS = m.G25
	if eR != eS {
		goto aS
	}
	cq = *(*int32)(unsafe.Add(a, uint32(g)))
	if cq <= 1073741823 {
		goto aT
	}
	f = g
y:
	eU = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[5])))
	eV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(eV)+72))
	if cv == 0 {
		goto aU
	}
	eW = m.T0[cv].(func(*base.Module, int32, int32) int32)(m, c, cu)
	a = m.M
	e = eW
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = e
	cw = 1134
	if e != 0 {
		goto aW
	}
	I = f
	J = d
	K = 0
	L = cw
	goto b
V:
	bm = ci
	bn = cj
	bo = ck
	bp = d
	bq = cl
	br = 0
	goto s
aX:
	g = Fn3360(m, h, s)
	a = m.M
	if g != 0 {
		goto aR
	}
	ci = h
	cj = s
	ck = cd
	cl = cc
	goto V
aJ:
	bX = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bX {
		goto W
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bY
	if bY != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
W:
	eF = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[6])))
	eG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(eG)+72))
	if b0 == 0 {
		goto aY
	}
	eH = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, c, bZ)
	a = m.M
	o = eH
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = o
	if o != 0 {
		goto a0
	}
	aq = 0
	T = aq
	U = aq
	V = r
	W = aq
	X = d
	Y = 1131
	Z = aq
	goto r
aY:
	eI = m.Env.PyObject_GetAttr(m, c, bZ)
	a = m.M
	o = eI
	goto aZ
a0:
	b1 = 0
	b2 = Fn3330(m, r, o)
	a = m.M
	if !(b1 <= b2) {
		ci = o
		cj = r
		ck = b1
		cl = 1131
		goto V
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b3 {
		goto X
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b4
	if b4 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
X:
	b5 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b5 {
		goto Y
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b6
	if b6 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Y:
	if b2 == 0 {
		B = 0
		u = d
		goto Q
	}
	eJ = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[6])))
	eK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(eK)+72))
	if b8 == 0 {
		goto a1
	}
	eL = m.T0[b8].(func(*base.Module, int32, int32) int32)(m, c, b7)
	a = m.M
	h = eL
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = h
	if h != 0 {
		goto a3
	}
	b9 = 0
	I = b9
	J = d
	K = b9
	L = 1133
	goto b
a1:
	eM = m.Env.PyObject_GetAttr(m, c, b7)
	a = m.M
	h = eM
	goto a2
a3:
	eN = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[2])))
	eO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(eO)+72))
	if cb == 0 {
		goto a4
	}
	eP = m.T0[cb].(func(*base.Module, int32, int32) int32)(m, c, ca)
	a = m.M
	s = eP
a5:
	cc = 1133
	cd = 0
	if s != 0 {
		goto aX
	}
	ce = h
	cf = cd
	cg = cc
	goto aK
a4:
	eQ = m.Env.PyObject_GetAttr(m, c, ca)
	a = m.M
	s = eQ
	goto a5
Z:
	if 1073741823 < a8 {
		f = ar
		goto y
	}
	ct = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ct
	if ct != 0 {
		f = ar
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	f = ar
	goto y
aS:
	cs = m.Env.PyNumber_Long(m, g)
	a = m.M
	if cs != 0 {
		goto a6
	}
	a7 = 0
	aK = a7
	aL = g
	aM = a7
	aN = d
	aO = 1133
	aP = a7
	goto J
aT:
	cr = cq + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = cr
	a8 = cr
	ar = g
	goto Z
a6:
	eT = *(*int32)(unsafe.Add(a, uint32(g)))
	a8 = eT
	ar = cs
	goto Z
aU:
	eX = m.Env.PyObject_GetAttr(m, c, cu)
	a = m.M
	e = eX
	goto aV
aW:
	cx = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cx {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cx + 1
a7:
	eY = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[2])))
	eZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(eZ)+72))
	if cz == 0 {
		goto a8
	}
	e0 = m.T0[cz].(func(*base.Module, int32, int32) int32)(m, c, cy)
	a = m.M
	t = e0
a9:
	cA = 0
	if t != 0 {
		goto ba
	}
	cB = 0
	aD = e
	H = e
	aE = cB
	aF = f
	aG = d
	aH = cB
	aI = 1136
	aJ = cA
	goto i
a8:
	e1 = m.Env.PyObject_GetAttr(m, c, cy)
	a = m.M
	t = e1
	goto a9
ba:
	e2 = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[6])))
	e3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(e3)+72))
	if cD == 0 {
		goto bb
	}
	e4 = m.T0[cD].(func(*base.Module, int32, int32) int32)(m, c, cC)
	a = m.M
	A = e4
bc:
	if A != 0 {
		goto bd
	}
	aD = e
	H = e
	aE = 0
	aF = f
	aG = d
	aH = t
	aI = 1137
	aJ = cA
	goto i
bb:
	e5 = m.Env.PyObject_GetAttr(m, c, cC)
	a = m.M
	A = e5
	goto bc
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	cE = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	as = m.Env.PyObject_VectorcallMethod(m, e7, b+64, int32(-2147483642), int32(0))
	a = m.M
	cF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cF {
		goto aa
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cG
	if cG != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, e)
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
	cJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cJ {
		goto ac
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cK
	if cK != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ac:
	cL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cL {
		goto ad
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cM
	if cM != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ad:
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a9
	if as == a9 {
		I = f
		J = d
		K = a9
		L = cw
		goto b
	}
	cN = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cN {
		goto ae
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cO
	if cO != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
ae:
	cP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cP {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cP + 1
be:
	cQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cQ {
		goto af
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cR
	if cR != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
af:
	B = f
	u = f
	goto Q
aN:
	D = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	db = *(*int32)(unsafe.Add(a, uint32(D)+92))
	j = *(*int32)(unsafe.Add(a, uint32(db)))
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(db))) = bb
	if j == bb {
		goto bf
	}
	fl = m.G5
	if j != fl {
		goto bg
	}
bf:
	if j == 0 {
		goto k
	}
	dc = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dc {
		goto k
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dd
	if dd != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto k
aO:
	fg = m.Env.PyObject_GetAttr(m, c, cZ)
	a = m.M
	v = fg
	goto aP
aQ:
	p = Fn3282(m, v, i, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = p
	if p == 0 {
		c1 = 0
		T = c1
		U = c1
		V = v
		W = B
		X = u
		Y = 1147
		Z = i
		goto r
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c2 {
		goto ag
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c3
	if c3 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ag:
	fh = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[2])))
	fi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(fi)+76))
	if c5 == 0 {
		goto bh
	}
	fj = m.T0[c5].(func(*base.Module, int32, int32, int32) int32)(m, c, c4, p)
	a = m.M
	c6 = fj
bi:
	c7 = 0
	if c7 <= c6 {
		goto bj
	}
	bm = p
	bn = c7
	bo = B
	bp = u
	bq = 1147
	br = i
	goto s
bh:
	fk = m.Env.PyObject_SetAttr(m, c, c4, p)
	a = m.M
	c6 = fk
	goto bi
bj:
	c8 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c8 {
		goto ah
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c9
	if c9 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	da = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < da {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = da + 1
	goto M
bg:
	bc = *(*int32)(unsafe.Add(a, uint32(j)+4))
	de = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < de {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = de + 1
bk:
	O = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if O != 0 {
		goto bl
	}
	bd = 0
ai:
	k = bd
	l = bc
	bf = j
	goto O
bl:
	df = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < df {
		bd = O
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = df + 1
	bd = O
	goto ai
aG:
	fp = m.Env.PyObject_GetAttr(m, c, dh)
	a = m.M
	q = fp
	goto aH
aI:
	w = Fn3282(m, q, C, 1)
	a = m.M
	if w == 0 {
		F = q
		G = dj
		goto P
	}
	dk = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dk {
		goto aj
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dl
	if dl != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aj:
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dm
	fq = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[2])))
	fr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	do = *(*int32)(unsafe.Add(a, uint32(fr)+76))
	if do == dm {
		goto bm
	}
	fs = m.T0[do].(func(*base.Module, int32, int32, int32) int32)(m, c, dn, w)
	a = m.M
	dp = fs
bn:
	dq = 0
	if dq <= dp {
		goto bo
	}
	F = dq
	G = w
	goto P
bm:
	ft = m.Env.PyObject_SetAttr(m, c, dn, w)
	a = m.M
	dp = ft
	goto bn
bo:
	dr = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dr {
		goto ak
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ds
	if ds != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ak:
	dt = *(*int32)(unsafe.Add(a, uint32(D)+92))
	at = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = bf
	if at == 0 {
		goto z
	}
	du = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < du {
		goto z
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dv
	if dv != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
z:
	if l == 0 {
		goto A
	}
	dw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dw {
		goto A
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dx
	if dx != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
A:
	if k == 0 {
		goto B
	}
	dy = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dy {
		goto B
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dz
	if dz != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
B:
	E = *(*int32)(unsafe.Add(a, uint32(b)+96))
	au = *(*int32)(unsafe.Add(a, uint32(b)+104))
	av = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if av == 0 {
		goto al
	}
	fu = *(*int32)(unsafe.Add(a, uint32(av)+20))
	if fu == E {
		goto al
	}
	fv = m.Env.PyException_SetTraceback(m, av, E)
	a = m.M
al:
	aw = *(*int32)(unsafe.Add(a, uint32(D)+88))
	*(*int32)(unsafe.Add(a, uint32(D)+88)) = av
	if aw == 0 {
		goto C
	}
	dA = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dA {
		goto C
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dB
	if dB != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
C:
	if au == 0 {
		goto D
	}
	dC = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dC {
		goto D
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dD
	if dD != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
D:
	if E == 0 {
		goto E
	}
	dE = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dE {
		goto E
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dF
	if dF != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
E:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ax
	P = ax
	Q = ax
	R = 1145
	goto j
}
func Fn3665(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a0, dd, b, de, az, aA, a1, df, dg, x, ac, dh, di, dj, ad, a2 int32
	var y, dk, aB, a3, dl, dm, ae, a4, dn, do, a5, a6, af, dp, dq, dr int32
	var a7, a8, ag, ah, ds, a9, aC, ba, h, aD, bb, bc, u, i, d, z int32
	var dt, du, bd, dv, aE, be, aF, bf, bg, aG, aH, aI, bh, dw, dx, dy int32
	var bi, bj, bk, bl, v, bm, bn, bo, t, H, bp, dz, c, bq, br, bs int32
	var bt, dA, A, dB, bu, dC, ai, aJ, aj, dD, dE, aK, bv, dF, ak, bw int32
	var dG, dH, bx, dI, by, bz, bA, dJ, dK, bB, dL, aL, bC, dM, dN, V int32
	var bD, bE, bF, dO, B, dP, bG, dQ, al, aM, am, dR, dS, aN, bH, dT int32
	var an, bI, dU, dV, bJ, dW, bK, bL, aO, dX, dY, bM, ao, bN, dZ, d0 int32
	var bO, d1, d2, bP, bQ, bR, d3, C, d4, bS, bT, d5, ap, aP, aq, d6 int32
	var d7, aQ, bU, d8, ar, bV, d9, ea, bW, eb, bX, bY, aR, ec, ed, bZ int32
	var as, b0, ee, ef, b1, eg, eh, b2, b3, b4, ei, ej, b5, w, b6, ek int32
	var el, aS, em, en, eo, I, b7, b8, at, ep, eq, b9, ca, au, D, E int32
	var f, cb, er, es, cc, aT, cd, ce, cf, et, eu, ev, ew, ex, ey, ez int32
	var eA, W, e, eB, eC, aU, aV, cg, eD, eE, eF, eG, X, aW, ch, eH int32
	var ci, eI, eJ, eK, cj, eL, eM, eN, eO, av, eP, eQ, Y, j, J, ck int32
	var eR, eS, eT, cl, eU, eV, cm, cn, eW, co, cp, eX, eY, eZ, cq, e0 int32
	var cr, cs, e1, e2, ct, cu, e3, cv, e4, cw, e5, cx, e6, e7, e8, e9 int32
	var fa, fb, fc, fd, fe, ff, fg, g, aX, cy, cz, fh, fi, cA, fj, cB int32
	var cC, cD, fk, cE, cF, fl, fm, cG, fn, cH, cI, fo, fp, cJ, cK, fq int32
	var cL, fr, cM, fs, cN, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD int32
	var s, cO, cP, cQ, cR, fE, cS, cT, K, L, N, O, P, Q, k, l int32
	var n, o, p, q, r, cU, cV, Z, F, aa, R, aw, G, ax, cW, cX int32
	var cY, cZ, c0, c1, c2, fF, c3, c4, c5, aY, aZ, c6, S, T, U, c7 int32
	var c8, c9, da, ay, db, dc, ab int32
	var fG int64
	var fH float64
	_, _, _, _, _, _ = dj, dr, eG, eT, fe, fB
	a0 = 0
	dd = m.G0
	b = dd - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a0
	de = m.G1
	fG = *(*int64)(unsafe.Add(a, uint32(de)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fG
	if l3 == a0 {
		goto I
	}
	az = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if az < 0 {
		goto e
	}
	if az == 0 {
		goto I
	}
	switch l2 {
	case 0:
		goto J
	case 1:
		goto an
	default:
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = af + 3606
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = af + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = af + 102944
	dp = m.G15
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = m.Env.PyErr_Format(m, dq, af+102398, b+64)
	a = m.M
e:
	ba = m.G1
	Fn3575(m, ba+3599, 170, ba+2254)
	a = m.M
	ab = 0
i:
	m.G0 = b + 144
	return ab
s:
	if U == 0 {
		goto t
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < c7 {
		goto t
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = c8
	if c8 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
t:
	if S == 0 {
		goto u
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < c9 {
		goto u
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = da
	if da != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
u:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ay == 0 {
		ab = T
		goto i
	}
	db = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < db {
		ab = T
		goto i
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dc
	if dc != 0 {
		ab = T
		goto i
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	ab = T
	goto i
K:
	if 1073741823 < aZ {
		goto L
	}
	c6 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = c6
	if c6 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
L:
	S = c5
	T = c3
	U = c4
	goto s
j:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if ax == 0 {
		goto v
	}
	cW = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cW {
		goto v
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = cX
	if cX != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
v:
	if G == 0 {
		goto w
	}
	cY = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cY {
		goto w
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cZ
	if cZ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
w:
	if F == 0 {
		goto x
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < c0 {
		goto x
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = c1
	if c1 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
x:
	c2 = m.G1
	Fn3575(m, c2+3599, aw, c2+2254)
	a = m.M
	if R != 0 {
		goto ap
	}
	S = Z
	T = 0
	U = aa
	goto s
a:
	cU = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cU {
		Z = k
		F = l
		aa = n
		R = o
		aw = q
		G = r
		goto j
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cV
	if cV != 0 {
		Z = k
		F = l
		aa = n
		R = o
		aw = q
		G = r
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	Z = k
	F = l
	aa = n
	R = o
	aw = q
	G = r
	goto j
f:
	k = K
	l = 0
	n = L
	o = N
	p = O
	q = P
	r = Q
	goto a
M:
	bc = 0
	u = bc
	i = bc
	d = ae
	z = bb
aq:
	if aD != 0 {
		goto ar
	}
	dt = *(*int32)(unsafe.Add(a, uint32(h)+4))
	du = m.G12
	bd = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if dt != du {
		goto as
	}
	if bd <= z {
		goto k
	}
	dv = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(dv+z<<2)))
	be = *(*int32)(unsafe.Add(a, uint32(aE)))
	if be < 1073741824 {
		bg = be
		aG = aE
		goto N
	}
	aH = aE
O:
	v = aH
	bm = z + 1
at:
	if u == 0 {
		goto y
	}
	bn = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bn {
		goto y
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bo
	if bo != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
y:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = t
	H = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if H == t {
		goto P
	}
	bp = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bp {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bp + 1
au:
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	dz = m.G10
	c = Fn3581(m, dz, b+132, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c
	bq = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bq {
		goto Q
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = br
	if br != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
Q:
	if c == 0 {
		goto P
	}
	bs = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bs {
		goto R
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bt
	if bt != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	dA = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[10])))
	dB = m.G5
	if A == dB {
		goto S
	}
	if A == c {
		goto l
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dC = m.G10
	if bu != dC {
		goto av
	}
	ai = *(*int32)(unsafe.Add(a, uint32(A)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ai < aJ {
		goto aw
	}
	aj = aJ
ax:
	if aj != 0 {
		goto ay
	}
	if ai == 0 {
		goto l
	}
z:
	dO = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[11])))
	dP = m.G5
	if B == dP {
		goto T
	}
	if B == c {
		goto m
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dQ = m.G10
	if bG != dQ {
		goto az
	}
	al = *(*int32)(unsafe.Add(a, uint32(B)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if al < aM {
		goto aA
	}
	am = aM
aB:
	if am != 0 {
		goto aC
	}
	if al == 0 {
		goto m
	}
A:
	d3 = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[12])))
	d4 = m.G5
	if C == d4 {
		goto U
	}
	if C != c {
		goto aD
	}
B:
	aR = 0
	ec = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[13])))
	bZ = Fn3640(m, c, ed)
	a = m.M
	if bZ < aR {
		b5 = aR
		goto V
	}
	if bZ == 0 {
		goto n
	}
	as = m.Env.PyLong_FromLong(m, int32(55))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = as
	b0 = 180
	if as == 0 {
		D = aR
		E = b0
		goto c
	}
	ee = *(*int32)(unsafe.Add(a, uint32(as)+4))
	ef = m.G25
	if ee == ef {
		b2 = as
		goto aE
	}
	b1 = 0
	eg = Fn3661(m, b+140)
	a = m.M
	if eg < b1 {
		D = b1
		E = b0
		goto c
	}
	eh = *(*int32)(unsafe.Add(a, uint32(b)+140))
	b2 = eh
aE:
	if i == 0 {
		goto C
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b3 {
		goto C
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b4
	if b4 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	f = b2
g:
	cb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	er = m.G25
	es = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[14])))
	if cb != er {
		goto aF
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aT&1 == 0 {
		goto aG
	}
	cd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cd {
		e = d
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cd + 1
	e = d
W:
	eB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(eB)+87)))
	if eC&16 == 0 {
		goto aH
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aU == 1 {
		goto aI
	}
	aV = 0
	cg = 183
	if aU < aV {
		k = f
		l = e
		n = c
		o = d
		p = h
		q = cg
		r = aV
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aU
	eD = m.G1
	eE = m.G35
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = m.Env.PyErr_Format(m, eF, eD+62269, b+48)
	a = m.M
	k = f
	l = e
	n = c
	o = d
	p = h
	q = cg
	r = aV
	goto a
aJ:
	ag = m.Env.PyObject_GetIter(m, y)
	a = m.M
	if ag != 0 {
		goto aK
	}
	ah = 0
	Z = ah
	F = ah
	aa = ah
	R = ae
	aw = 173
	G = ah
	goto j
aL:
	if x == 0 {
		goto e
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a7 {
		goto e
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a8
	if a8 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto e
D:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	dk = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[15])))
	a3 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < a3 {
		ae = aB
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = a3 + 1
	dl = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[15])))
	ae = dm
aM:
	a4 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dn = m.G12
	if a4 == dn {
		goto aN
	}
	do = m.G29
	if a4 != do {
		goto aJ
	}
aN:
	a5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a5 {
		a6 = 0
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = a5 + 1
	a6 = 0
aO:
	h = y
	aD = a6
	bb = 0
	goto M
I:
	if l2 != 1 {
		goto ao
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < a2 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = a2 + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ad
	y = ad
	goto D
J:
	df = m.G1
	dg = Fn3631(m, l3, l1+l2<<2, b+128, b+124, l2, az, df+3606)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if dg < 0 {
		goto aL
	}
	if l2 != 0 {
		y = x
		goto D
	}
	if x != 0 {
		y = x
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b+112))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ac + 3606
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ac + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ac + 102944
	dh = m.G15
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_Format(m, di, ac+102398, b+96)
	a = m.M
	goto e
an:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	a1 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < a1 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = a1 + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aA
	goto J
aK:
	ds = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(ds)+112))
	if a9 != 0 {
		h = ag
		aD = a9
		bb = -1
		goto M
	}
	aC = 0
	K = aC
	L = aC
	N = ae
	O = ag
	P = 173
	Q = aC
	goto f
aR:
	K = i
	L = v
	N = d
	O = h
	P = 174
	Q = t
	goto f
k:
	bi = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bi {
		goto X
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bj
	if bj != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
X:
	bk = *(*int32)(unsafe.Add(a, uint32(d)))
	if bk <= 1073741823 {
		goto aS
	}
	S = i
	T = d
	U = u
	goto s
ar:
	aI = m.T0[aD].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aI
	if aI != 0 {
		v = aI
		bm = z
		goto at
	}
	bh = m.Env.PyErr_Occurred(m)
	a = m.M
	if bh == 0 {
		goto k
	}
	dw = m.G30
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = Fn3629(m, bh, dx)
	a = m.M
	if dy != 0 {
		goto aT
	}
	K = i
	L = u
	N = d
	O = h
	P = 173
	Q = 0
	goto f
N:
	*(*int32)(unsafe.Add(a, uint32(aG))) = bg + 1
	aH = aG
	goto O
as:
	if bd <= z {
		goto k
	}
	aF = *(*int32)(unsafe.Add(a, uint32(h+16+z<<2)))
	bf = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bf {
		aH = aF
		goto O
	}
	bg = bf
	aG = aF
	goto N
aT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
aS:
	bl = bk + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bl
	c3 = d
	c4 = u
	c5 = i
	aY = d
	aZ = bl
	goto K
P:
	goto aR
c:
	k = i
	l = D
	n = c
	o = d
	p = h
	q = E
	r = 0
	goto a
Y:
	D = bF
	E = 175
	goto c
l:
	bA = 0
	dJ = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[16])))
	bB = Fn3640(m, c, dK)
	a = m.M
	if bB < bA {
		bF = bA
		goto Y
	}
	if bB == 0 {
		goto z
	}
	dL = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[17])))
	bC = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bC {
		V = aL
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bC + 1
	dM = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[17])))
	V = dN
aU:
	if i == 0 {
		f = V
		goto g
	}
	bD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bD {
		f = V
		goto g
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bE
	if bE != 0 {
		f = V
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	f = V
	goto g
Z:
	if bz == 0 {
		goto z
	}
	goto l
S:
	bx = 0
	dI = m.Env.PyObject_RichCompare(m, A, c, int32(1))
	a = m.M
	by = Fn3639(m, dI)
	a = m.M
	if by < bx {
		bF = bx
		goto Y
	}
	bz = by
	goto Z
av:
	dG = m.G26
	if bu != dG {
		goto S
	}
	dH = Fn3638(m, A, c)
	a = m.M
	bz = dH
	goto Z
ay:
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(A)+16)))
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	aK = dD - dE
	if aj < 2 {
		ak = aK
		goto aa
	}
	if aK != 0 {
		ak = aK
		goto aa
	}
	bv = 16
	dF = m.Env.Memcmp(m, A+bv, c+bv, aj)
	a = m.M
	ak = dF
aa:
	if ak != 0 {
		goto aV
	}
	bw = ai - aJ
aW:
	if 1 <= bw {
		goto z
	}
	goto l
aw:
	aj = ai
	goto ax
aV:
	bw = ak
	goto aW
aX:
	w = m.Env.PyObject_Repr(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = w
	b6 = 182
	if w == 0 {
		au = t
		goto o
	}
	ek = m.G5
	el = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[18])))
	if w == ek {
		goto aY
	}
	em = m.G5
	if aS != em {
		goto aZ
	}
aY:
	en = m.Env.PyNumber_Add(m, aS, w)
	a = m.M
	I = en
a0:
	if I == 0 {
		au = t
		goto o
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b7 {
		goto ab
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = b8
	if b8 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ab:
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = at
	ep = m.G44
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	Fn3632(m, eq, I)
	a = m.M
	b9 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b9 {
		au = at
		goto o
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ca
	if ca != 0 {
		au = at
		goto o
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	K = i
	L = c
	N = d
	O = h
	P = b6
	Q = at
	goto f
V:
	D = b5
	E = 179
	goto c
n:
	ei = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[19])))
	if ej != 0 {
		goto aX
	}
	f = i
	goto g
ac:
	if bY == 0 {
		goto n
	}
	goto B
U:
	bW = 0
	eb = m.Env.PyObject_RichCompare(m, C, c, int32(1))
	a = m.M
	bX = Fn3639(m, eb)
	a = m.M
	if bX < bW {
		b5 = bW
		goto V
	}
	bY = bX
	goto ac
aD:
	bT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d5 = m.G10
	if bT != d5 {
		goto a1
	}
	ap = *(*int32)(unsafe.Add(a, uint32(C)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ap < aP {
		goto a2
	}
	aq = aP
a3:
	if aq != 0 {
		goto a4
	}
	if ap == 0 {
		goto B
	}
	goto n
ad:
	D = bS
	E = 177
	goto c
m:
	aO = 0
	dX = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[20])))
	bM = Fn3640(m, c, dY)
	a = m.M
	if bM < aO {
		bS = aO
		goto ad
	}
	if bM == 0 {
		goto A
	}
	ao = m.Env.PyLong_FromLong(m, int32(87))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ao
	bN = 178
	if ao == 0 {
		D = aO
		E = bN
		goto c
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	d0 = m.G25
	if dZ == d0 {
		bP = ao
		goto a5
	}
	bO = 0
	d1 = Fn3661(m, b+140)
	a = m.M
	if d1 < bO {
		D = bO
		E = bN
		goto c
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	bP = d2
a5:
	if i == 0 {
		goto E
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bQ {
		goto E
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bR
	if bR != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	f = bP
	goto g
ae:
	if bL == 0 {
		goto A
	}
	goto m
T:
	bJ = 0
	dW = m.Env.PyObject_RichCompare(m, B, c, int32(1))
	a = m.M
	bK = Fn3639(m, dW)
	a = m.M
	if bK < bJ {
		bS = bJ
		goto ad
	}
	bL = bK
	goto ae
az:
	dU = m.G26
	if bG != dU {
		goto T
	}
	dV = Fn3638(m, B, c)
	a = m.M
	bL = dV
	goto ae
aC:
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(B)+16)))
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	aN = dR - dS
	if am < 2 {
		an = aN
		goto af
	}
	if aN != 0 {
		an = aN
		goto af
	}
	bH = 16
	dT = m.Env.Memcmp(m, B+bH, c+bH, am)
	a = m.M
	an = dT
af:
	if an != 0 {
		goto a6
	}
	bI = al - aM
a7:
	if bI < 1 {
		goto m
	}
	goto A
aA:
	am = al
	goto aB
a6:
	bI = an
	goto a7
a1:
	d9 = m.G26
	if bT != d9 {
		goto U
	}
	ea = Fn3638(m, C, c)
	a = m.M
	bY = ea
	goto ac
a4:
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(C)+16)))
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	aQ = d6 - d7
	if aq < 2 {
		ar = aQ
		goto ag
	}
	if aQ != 0 {
		ar = aQ
		goto ag
	}
	bU = 16
	d8 = m.Env.Memcmp(m, C+bU, c+bU, aq)
	a = m.M
	ar = d8
ag:
	if ar != 0 {
		goto a8
	}
	bV = ap - aP
a9:
	if bV < 1 {
		goto B
	}
	goto n
a2:
	aq = ap
	goto a3
a8:
	bV = ar
	goto a9
o:
	K = i
	L = c
	N = d
	O = h
	P = b6
	Q = au
	goto f
aZ:
	eo = m.Env.PyUnicode_Concat(m, aS, w)
	a = m.M
	I = eo
	goto a0
p:
	if W != 0 {
		e = W
		goto W
	}
	K = f
	L = c
	N = d
	O = h
	P = 183
	Q = t
	goto f
aF:
	ey = m.G22
	if cb != ey {
		goto ba
	}
	fH = *(*float64)(unsafe.Add(a, uint32(d)+8))
	ez = m.Env.PyFloat_FromDouble(m, base.F64_mul(fH, float64(16)))
	a = m.M
	W = ez
	goto p
aG:
	if aT&-8 != 8 {
		goto bb
	}
	ce = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aT&2 != 0 {
		goto bc
	}
	cf = ce
bd:
	et = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(cf)<<4)
	a = m.M
	W = et
	goto p
bb:
	eu = m.G25
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+48))
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+8))
	ex = m.T0[ew].(func(*base.Module, int32, int32) int32)(m, d, cc)
	a = m.M
	W = ex
	goto p
bc:
	cf = 0 - ce
	goto bd
ba:
	eA = m.Env.PyNumber_Multiply(m, d, cc)
	a = m.M
	W = eA
	goto p
h:
	j = m.Env.PyLong_FromLong(m, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = j
	J = 183
	if j == 0 {
		k = f
		l = e
		n = c
		o = d
		p = h
		q = J
		r = t
		goto a
	}
	if f != 0 {
		goto be
	}
	ck = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ck + 44589
	eR = m.G43
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	eT = m.Env.PyErr_Format(m, eS, ck+7274, b)
	a = m.M
	cl = 0
	k = cl
	l = e
	n = c
	o = d
	p = h
	q = J
	r = cl
	goto a
bf:
	eP = *(*int32)(unsafe.Add(a, uint32(c)+28))
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(eP))))
	Y = eQ
	goto h
F:
	if av != -1 {
		Y = av
		goto h
	}
	k = f
	l = e
	n = c
	o = d
	p = h
	q = 183
	r = t
	goto a
aH:
	eO = Fn3646(m, c)
	a = m.M
	av = eO
	goto F
aI:
	X = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aW = X & 32
	switch int32(uint32(X)>>2)&7 + -1 {
	case 0:
		goto bg
	case 1:
		goto bh
	default:
	}
	if aW == 0 {
		goto bi
	}
	if X&64 != 0 {
		goto bj
	}
	cj = 28
bk:
	eL = *(*int32)(unsafe.Add(a, uint32(c+cj)))
	av = eL
	goto F
bh:
	if aW == 0 {
		goto bl
	}
	if X&64 != 0 {
		goto bm
	}
	ci = 28
bn:
	eI = int32(*(*uint16)(unsafe.Add(a, uint32(c+ci))))
	Y = eI
	goto h
bg:
	if aW == 0 {
		goto bf
	}
	if X&64 != 0 {
		goto bo
	}
	ch = 28
bp:
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(c+ch))))
	Y = eH
	goto h
bo:
	ch = 20
	goto bp
bl:
	eJ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	eK = int32(*(*uint16)(unsafe.Add(a, uint32(eJ))))
	Y = eK
	goto h
bm:
	ci = 20
	goto bn
bi:
	eM = *(*int32)(unsafe.Add(a, uint32(c)+28))
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	av = eN
	goto F
bj:
	cj = 20
	goto bk
be:
	eU = m.G5
	if j == eU {
		goto bq
	}
	eV = m.G5
	if f == eV {
		goto G
	}
	cm = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 15 < uint32(cm) {
		goto br
	}
	cn = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(cn) {
		goto ah
	}
	eW = *(*int32)(unsafe.Add(a, uint32(f)+12))
	co = eW * (1 - cn&3)
	if co != 0 {
		goto bs
	}
	cp = *(*int32)(unsafe.Add(a, uint32(j)))
	if cp <= 1073741823 {
		goto bt
	}
	g = j
d:
	if g == 0 {
		k = f
		l = e
		n = c
		o = d
		p = h
		q = J
		r = t
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+140))
	cy = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cy {
		goto ai
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = cz
	if cz != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	fh = m.G5
	if e == fh {
		goto bu
	}
	fi = m.G5
	if g == fi {
		goto H
	}
	cA = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(cA) {
		goto bv
	}
	fj = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cB = fj * (1 - cA&3)
	if cB != 0 {
		goto bw
	}
	cC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cC {
		s = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cC + 1
	s = g
b:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = s
	if s != 0 {
		goto bx
	}
	k = f
	l = e
	n = c
	o = d
	p = h
	q = J
	r = g
	goto a
bq:
	ff = m.G5
	fg = m.Env.PyNumber_Subtract(m, ff, f)
	a = m.M
	g = fg
	goto d
G:
	e2 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(e2)+48))
	if ct == 0 {
		goto q
	}
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	if cu == 0 {
		goto q
	}
	e3 = m.G42
	cv = m.T0[cu].(func(*base.Module, int32, int32) int32)(m, j, f)
	a = m.M
	if e3 != cv {
		g = cv
		goto d
	}
	e4 = m.G42
	cw = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < cw {
		goto q
	}
	e5 = m.G42
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(e5))) = cx
	if cx != 0 {
		goto q
	}
	e6 = m.G42
	m.Env.X_Py_Dealloc(m, e6)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 45
	e7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)+12))
	e9 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fa
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e8
	fb = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 128
	fc = m.G15
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = m.Env.PyErr_Format(m, fd, fb+102789, b+32)
	a = m.M
	k = f
	l = e
	n = c
	o = d
	p = h
	q = J
	r = t
	goto a
ah:
	e0 = m.G25
	cr = *(*int32)(unsafe.Add(a, uint32(e0)+48))
	if cr == 0 {
		goto G
	}
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	if cs == 0 {
		goto G
	}
	e1 = m.T0[cs].(func(*base.Module, int32, int32) int32)(m, j, f)
	a = m.M
	g = e1
	goto d
br:
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if eZ&1 == 0 {
		goto ah
	}
	cq = *(*int32)(unsafe.Add(a, uint32(j)))
	if cq <= 1073741823 {
		goto by
	}
	g = j
	goto d
bs:
	eX = *(*int32)(unsafe.Add(a, uint32(j)+12))
	eY = m.Env.PyLong_FromSsize_t(m, eX*(1-cm&3)-co)
	a = m.M
	g = eY
	goto d
bt:
	*(*int32)(unsafe.Add(a, uint32(j))) = cp + 1
	g = j
	goto d
by:
	*(*int32)(unsafe.Add(a, uint32(j))) = cq + 1
	g = j
	goto d
bu:
	fC = m.G5
	fD = m.Env.PyNumber_Add(m, fC, g)
	a = m.M
	s = fD
	goto b
H:
	fp = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(fp)+48))
	if cJ == 0 {
		goto r
	}
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if cK == 0 {
		goto r
	}
	fq = m.G42
	cL = m.T0[cK].(func(*base.Module, int32, int32) int32)(m, e, g)
	a = m.M
	if fq != cL {
		s = cL
		goto b
	}
	fr = m.G42
	cM = *(*int32)(unsafe.Add(a, uint32(fr)))
	if 1073741823 < cM {
		goto r
	}
	fs = m.G42
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(fs))) = cN
	if cN != 0 {
		goto r
	}
	ft = m.G42
	m.Env.X_Py_Dealloc(m, ft)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 43
	fu = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+12))
	fw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(fw)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fx
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fv
	fy = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 128
	fz = m.G15
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	fB = m.Env.PyErr_Format(m, fA, fy+102789, b+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	k = f
	l = e
	n = c
	o = d
	p = h
	q = J
	r = g
	goto a
aj:
	fn = m.G25
	cH = *(*int32)(unsafe.Add(a, uint32(fn)+48))
	if cH == 0 {
		goto H
	}
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	if cI == 0 {
		goto H
	}
	fo = m.T0[cI].(func(*base.Module, int32, int32) int32)(m, e, g)
	a = m.M
	s = fo
	goto b
bv:
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if fm&1 == 0 {
		goto aj
	}
	cG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cG {
		s = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cG + 1
	s = e
	goto b
bw:
	cD = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 15 < uint32(cD) {
		goto aj
	}
	fk = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cE = fk * (1 - cD&3)
	if cE != 0 {
		goto bz
	}
	cF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cF {
		s = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cF + 1
	s = e
	goto b
bz:
	fl = m.Env.PyLong_FromSsize_t(m, cE+cB)
	a = m.M
	s = fl
	goto b
bx:
	cO = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cO {
		goto ak
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cP
	if cP != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ak:
	cQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cQ {
		goto al
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cR
	if cR != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
al:
	fE = *(*int32)(unsafe.Add(a, uint32(b)+140))
	cS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cS {
		goto am
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cT
	if cT != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	u = c
	i = f
	d = fE
	z = bm
	goto aq
ap:
	fF = *(*int32)(unsafe.Add(a, uint32(R)))
	c3 = 0
	c4 = aa
	c5 = Z
	aY = R
	aZ = fF
	goto K
}
func Fn4225(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aL, dS, b, aM, aN, aO, bk, aP, bl, aQ, bm, aR, bn, aS, bo, dT int32
	var dU, bp, dV, bq, dW, br, v, dX, aT, dY, aU, dZ, aV, d0, ag, bs int32
	var aW, aX, bt, aY, bu, aZ, bv, a0, bw, d1, bx, d2, by, J, d3, bz int32
	var bA, d4, d5, d6, s, f, g, bB, bC, bD, d7, a1, d8, K, bE, bF int32
	var d9, ea, eb, bG, k, ec, bH, ed, bI, ee, ef, l, a2, bJ, bK, eg int32
	var eh, a3, a4, bL, bM, bN, bO, bP, w, L, bQ, bR, e, bS, bT, bU int32
	var bV, bW, ei, ej, bX, bY, ah, bZ, ek, a5, ai, b0, el, b1, a6, b2 int32
	var b3, N, em, en, eo, ep, a7, b4, b5, b6, eq, er, es, aj, b7, ak int32
	var b8, a8, b9, ca, cb, cc, a9, O, P, Q, cd, ce, h, cf, cg, et int32
	var eu, al, o, ch, ev, x, ew, R, ex, ey, ci, cj, ck, cl, cm, cn int32
	var i, c, d, co, cp, cq, cr, cs, ez, am, eA, eB, eC, ct, eD, cu int32
	var cv, eE, eF, eG, eH, cw, cx, eI, cy, cz, eJ, cA, eK, cB, eL, cC int32
	var eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, ba, eW, cD, eX, cE, cF int32
	var cG, eY, cH, cI, eZ, e0, cJ, e1, cK, cL, e2, e3, cM, e4, cN, cO int32
	var y, S, e5, e6, cP, cQ, e7, cR, e8, cS, e9, cT, fa, fb, fc, fd int32
	var fe, ff, fg, fh, fi, fj, j, n, cU, bb, bc, T, cV, cW, cX, bd int32
	var be, an, cY, cZ, fk, fl, fm, fn, fo, c0, c1, ao, ap, aq, c2, c3 int32
	var c4, c5, bf, bg, U, V, W, X, Y, Z, c6, c7, c8, ar, c9, da int32
	var db, dc, dd, de, df, dg, z, A, B, C, D, E, F, as, at, au int32
	var av, aw, ax, ay, dh, di, G, H, aa, I, p, q, dj, dk, dl, dm int32
	var dn, bh, ab, ac, ad, ae, do, dp, r, t, u, dq, dr, ds, dt, az int32
	var du, dv, aA, dw, dx, aB, dy, dz, aC, dA, dB, aD, dC, dD, aE, aF int32
	var fp, fq, fr, aG, dE, dF, aH, dG, dH, aI, dI, dJ, aJ, dK, dL, aK int32
	var dM, dN, dO, af int32
	var dP, fs, ft, fu int64
	var fv, fw, dQ, bi, fx, dR, bj, fy float64
	_, _, _, _, _, _, _, _ = d3, d6, ep, es, eU, fi, fo, fr
	aL = 0
	dS = m.G0
	b = dS - 208
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aL
	dP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dP
	aM = m.G1
	fs = *(*int64)(unsafe.Add(a, uint32(aM)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(aM)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(aM)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fu
	if l3 == aL {
		goto I
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aN < 0 {
		goto o
	}
	if aN == 0 {
		goto I
	}
	switch l2 {
	case 0:
		goto J
	case 1:
		goto K
	case 2:
		goto L
	case 3:
		goto M
	case 4:
		goto N
	case 5:
		goto ai
	default:
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 10344
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J + 21592
	d3 = base.B2i32(l2 < 4)
	if l2 < 4 {
		goto ak
	}
	bz = J + 4913
al:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bz
	if l2 < 4 {
		goto am
	}
	bA = 5
an:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bA
	d4 = m.G15
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = m.Env.PyErr_Format(m, d5, J+102398, b)
	a = m.M
g:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if aH == 0 {
		goto p
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dG {
		goto p
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dH
	if dH != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
p:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if aI == 0 {
		goto q
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dI {
		goto q
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dJ
	if dJ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
q:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if aJ == 0 {
		goto r
	}
	dK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dK {
		goto r
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dL
	if dL != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
r:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if aK == 0 {
		goto s
	}
	dM = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dM {
		goto s
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dN
	if dN != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
s:
	dO = m.G1
	Fn4131(m, dO+10319, 304, dO+1148)
	a = m.M
	af = 0
h:
	m.G0 = b + 208
	return af
o:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if aG == 0 {
		goto g
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dE {
		goto g
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dF
	if dF != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	goto g
i:
	*(*int32)(unsafe.Add(a, uint32(b+128))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 4
	aF = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aF + 10344
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aF + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aF + 21592
	fp = m.G15
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = m.Env.PyErr_Format(m, fq, aF+102398, b+112)
	a = m.M
	goto o
b:
	f = *(*int32)(unsafe.Add(a, uint32(b)+184))
	g = *(*int32)(unsafe.Add(a, uint32(b)+180))
	bB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bB {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bB + 1
ao:
	bC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bC {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bC + 1
ap:
	bD = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[24])))
	a1 = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[25])))
	d8 = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, d7, a1, d8)
	a = m.M
	if K == 0 {
		goto aq
	}
	bE = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bE {
		k = K
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bE + 1
	k = K
O:
	ec = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[25])))
	ed = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(ed)+72))
	if bI == 0 {
		goto ar
	}
	ee = m.T0[bI].(func(*base.Module, int32, int32) int32)(m, k, bH)
	a = m.M
	l = ee
as:
	if l != 0 {
		goto at
	}
	a2 = 0
	as = k
	at = g
	au = f
	av = 305
	aw = a2
	ax = a2
	ay = a2
au:
	dh = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dh {
		G = at
		H = au
		aa = av
		I = aw
		p = ax
		q = ay
		goto j
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = di
	if di != 0 {
		G = at
		H = au
		aa = av
		I = aw
		p = ax
		q = ay
		goto j
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	G = at
	H = au
	aa = av
	I = aw
	p = ax
	q = ay
j:
	if q == 0 {
		goto t
	}
	dj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dj {
		goto t
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dk
	if dk != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
t:
	if p == 0 {
		goto u
	}
	dl = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dl {
		goto u
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dm
	if dm != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
u:
	dn = m.G1
	Fn4131(m, dn+10319, aa, dn+1148)
	a = m.M
	bh = 0
	if I == bh {
		r = bh
		t = G
		u = H
		goto k
	}
	ab = bh
	ac = G
	ad = H
	ae = I
P:
	do = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < do {
		r = ab
		t = ac
		u = ad
		goto k
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dp
	if dp != 0 {
		r = ab
		t = ac
		u = ad
		goto k
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	r = ab
	t = ac
	u = ad
k:
	dq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dq {
		goto Q
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dr
	if dr != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
Q:
	ds = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ds {
		goto R
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dt
	if dt != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
R:
	az = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if az == 0 {
		goto v
	}
	du = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < du {
		goto v
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dv
	if dv != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
v:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if aA == 0 {
		goto w
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dw {
		goto w
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dx
	if dx != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
w:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if aB == 0 {
		goto x
	}
	dy = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dy {
		goto x
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dz
	if dz != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
x:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if aC == 0 {
		goto y
	}
	dA = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dA {
		goto y
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dB
	if dB != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
y:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if aD == 0 {
		af = r
		goto h
	}
	dC = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dC {
		af = r
		goto h
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dD
	if dD != 0 {
		af = r
		goto h
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	af = r
	goto h
I:
	switch l2 + -4 {
	case 0:
		aW = aL
		goto S
	case 1:
		goto av
	default:
		goto aj
	}
J:
	dT = m.G1
	dU = Fn4171(m, l3, l1+l2<<2, b+144, b+176, l2, aN, dT+10344)
	a = m.M
	if dU < 0 {
		goto o
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if bp != 0 {
		v = bp
		goto aw
	}
	dV = m.G5
	bq = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < bq {
		goto ax
	}
	dW = m.G5
	*(*int32)(unsafe.Add(a, uint32(dW))) = bq + 1
ax:
	br = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = br
	v = br
aw:
	if 3 < uint32(l2) {
		s = v
		goto b
	}
	dX = *(*int32)(unsafe.Add(a, uint32(b+176+l2<<2)))
	if dX != 0 {
		goto ay
	}
	aE = l2
	goto i
K:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)))
	bo = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bo {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bo + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aS
	goto J
L:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bn {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bn + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aR
	goto K
M:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bm {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bm + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aQ
	goto L
N:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bl {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bl + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aP
	goto M
ai:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bk {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bk + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aO
	goto N
ay:
	aT = l2 + 1
	if aT == 4 {
		s = v
		goto b
	}
	dY = *(*int32)(unsafe.Add(a, uint32(b+176+aT<<2)))
	if dY == 0 {
		aE = aT
		goto i
	}
	aU = l2 + 2
	if aU == 4 {
		s = v
		goto b
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(b+176+aU<<2)))
	if dZ == 0 {
		aE = aU
		goto i
	}
	aV = l2 + 3
	if aV == 4 {
		s = v
		goto b
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(b+176+aV<<2)))
	if d0 == 0 {
		aE = aV
		goto i
	}
	s = v
	goto b
S:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bt {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bt + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bu {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bu + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bv {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bv + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bw = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < bw {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = bw + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = a0
	if aW != 0 {
		s = aW
		goto b
	}
	d1 = m.G5
	bx = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < bx {
		goto aI
	}
	d2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d2))) = bx + 1
aI:
	by = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = by
	s = by
	goto b
av:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bs {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bs + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ag
	aW = ag
	goto S
ak:
	bz = J + 5666
	goto al
am:
	bA = 4
	goto an
d:
	if z == 0 {
		G = A
		H = B
		aa = C
		I = D
		p = E
		q = F
		goto j
	}
	as = z
	at = A
	au = B
	av = C
	aw = D
	ax = E
	ay = F
	goto au
T:
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
	z = da
	A = db
	B = dc
	C = dd
	D = de
	E = dg
	F = df
	goto d
z:
	c6 = *(*int32)(unsafe.Add(a, uint32(U)))
	if c6 <= 1073741823 {
		goto aK
	}
	c7 = 0
	z = V
	A = W
	B = X
	C = Y
	D = Z
	E = c7
	F = c7
	goto d
A:
	U = e
	V = 0
	W = g
	X = f
	Y = bf
	Z = bg
	goto z
aL:
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = c3
	c4 = 0
	c5 = 305
	if c3 != 0 {
		z = ap
		A = g
		B = f
		C = c5
		D = c4
		E = aq
		F = o
		goto d
	}
	c9 = ao
	da = ap
	db = g
	dc = f
	dd = c5
	de = c4
	df = o
	dg = aq
	goto T
aM:
	G = g
	H = f
	aa = 305
	I = c0
	p = 0
	q = o
	goto j
U:
	c2 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if c2 <= 1073741823 {
		goto aL
	}
	z = ap
	A = g
	B = f
	C = 305
	D = 0
	E = aq
	F = o
	goto d
B:
	cY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cY {
		goto V
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cZ
	if cZ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
V:
	fk = Fn4206(m)
	a = m.M
	if fk != 0 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bd
	fl = m.G1
	fm = m.G35
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	fo = m.Env.PyErr_Format(m, fn, fl+44210, b+96)
	a = m.M
aN:
	c0 = 0
	if an == c0 {
		goto aM
	}
	c1 = 0
	ao = an
	ap = c1
	aq = c1
	goto U
e:
	cX = m.G1
	Fn4131(m, cX+10319, 306, cX+1148)
	a = m.M
	ab = 0
	ac = i
	ad = c
	ae = d
	goto P
C:
	cW = m.G1
	Fn4131(m, cW+10319, 305, cW+1148)
	a = m.M
	r = 0
	t = g
	u = f
	goto k
aq:
	bF = m.Env.PyErr_Occurred(m)
	a = m.M
	if bF == 0 {
		goto aO
	}
	d9 = m.G17
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = m.Env.PyErr_GivenExceptionMatches(m, bF, ea)
	a = m.M
	if eb == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aO:
	bG = Fn4137(m, a1)
	a = m.M
	if bG == 0 {
		goto C
	}
	k = bG
	goto O
ar:
	ef = m.Env.PyObject_GetAttr(m, k, bH)
	a = m.M
	l = ef
	goto as
at:
	bJ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bJ {
		goto W
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bK
	if bK != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
W:
	eg = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eh = m.G28
	if eg == eh {
		goto aP
	}
	bP = b + 144 | 4
	w = 0
	L = l
	bQ = -2147483644
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = w
	bR = 0
	e = Fn4124(m, L, bP, bQ, bR)
	a = m.M
	if w == bR {
		goto D
	}
	bS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bS {
		goto D
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bT
	if bT != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
D:
	bU = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bU {
		goto X
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bV
	if bV != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
X:
	if e == 0 {
		goto C
	}
	bW = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ei = m.G29
	if bW == ei {
		goto aR
	}
	ej = m.G12
	if bW != ej {
		goto aS
	}
	bX = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bX != 3 {
		N = bX
		goto Y
	}
	bY = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bZ {
		a5 = bY
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bZ + 1
	ek = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a5 = ek
aT:
	ai = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < b0 {
		b1 = a5
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = b0 + 1
	el = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b1 = el
aU:
	a6 = *(*int32)(unsafe.Add(a, uint32(b1)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if b2 <= 1073741823 {
		ca = b2
		cb = ah
		cc = ai
		a9 = a6
		goto Z
	}
	O = ah
	P = ai
	Q = a6
aa:
	cd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cd {
		i = O
		c = P
		d = Q
		goto l
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ce
	if ce == 0 {
		ck = e
		cl = O
		cm = P
		cn = Q
		goto ab
	}
	i = O
	c = P
	d = Q
l:
	co = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < co {
		goto ac
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cp
	if cp != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ac:
	cq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cq {
		goto ad
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cr
	if cr != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ad:
	cs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ez = m.G22
	if cs != ez {
		goto aV
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eA = m.G22
	if am != eA {
		goto aW
	}
	fv = *(*float64)(unsafe.Add(a, uint32(d)+8))
	fw = *(*float64)(unsafe.Add(a, uint32(c)+8))
	eB = m.Env.PyFloat_FromDouble(m, base.F64_add(fv, fw))
	a = m.M
	j = eB
a:
	if j == 0 {
		goto e
	}
	n = j
c:
	cU = 306
	bb = 0
	bc = m.Env.PyList_New(m, bb)
	a = m.M
	if bc == bb {
		U = n
		V = bb
		W = i
		X = c
		Y = cU
		Z = d
		goto z
	}
	T = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if T != 0 {
		goto aX
	}
	U = n
	V = bc
	W = i
	X = c
	Y = cU
	Z = d
	goto z
aP:
	a3 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < bL {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = bL + 1
aY:
	bM = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < bM {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = bM + 1
aZ:
	bN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bN {
		goto ae
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bO
	if bO != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ae:
	bP = b + 144
	w = a4
	L = a3
	bQ = 5
	goto aQ
ab:
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
	i = cl
	c = cm
	d = cn
	goto l
a0:
	cf = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cf {
		goto af
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cg
	if cg != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
af:
	et = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(h)+4))
	al = *(*int32)(unsafe.Add(a, uint32(eu)+112))
	o = m.T0[al].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if o != 0 {
		goto a1
	}
	ch = 0
	bd = et + 21592
	be = ch
	an = ch
	goto B
ag:
	bf = 305
	bg = 0
	goto A
aS:
	h = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if h != 0 {
		goto a0
	}
	goto ag
Z:
	*(*int32)(unsafe.Add(a, uint32(a9))) = ca + 1
	O = cb
	P = cc
	Q = a9
	goto aa
a2:
	aj = *(*int32)(unsafe.Add(a, uint32(e)+16))
	b7 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < b7 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = b7 + 1
a3:
	ak = *(*int32)(unsafe.Add(a, uint32(e)+20))
	b8 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < b8 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = b8 + 1
a4:
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	b9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741824 <= b9 {
		O = aj
		P = ak
		Q = a8
		goto aa
	}
	ca = b9
	cb = aj
	cc = ak
	a9 = a8
	goto Z
Y:
	if N < 4 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 3
	em = m.G1
	en = m.G35
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = m.Env.PyErr_Format(m, eo, em+102482, b+64)
	a = m.M
	goto ag
aR:
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if b3 == 3 {
		goto a2
	}
	N = b3
	goto Y
a5:
	a7 = 0
	b4 = 305
	if N < a7 {
		bf = b4
		bg = a7
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = N
	b5 = m.G1
	if N == 1 {
		goto a6
	}
	b6 = 21592
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b5 + b6
	eq = m.G35
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = m.Env.PyErr_Format(m, er, b5+44210, b+80)
	a = m.M
	bf = b4
	bg = a7
	goto A
a6:
	b6 = 102944
	goto a7
a1:
	ev = m.G1
	x = m.T0[al].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if x == 0 {
		bd = ev + 102944
		be = 1
		an = 0
		goto B
	}
	ew = m.G1
	R = m.T0[al].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if R == 0 {
		bd = ew + 21592
		be = 2
		an = x
		goto B
	}
	ex = m.T0[al].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	ey = Fn4208(m, ex, 3)
	a = m.M
	if !(0 <= ey) {
		ao = x
		ap = R
		aq = h
		goto U
	}
	ci = *(*int32)(unsafe.Add(a, uint32(h)))
	if !(ci <= 1073741823) {
		i = o
		c = x
		d = R
		goto l
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cj
	if cj != 0 {
		i = o
		c = x
		d = R
		goto l
	}
	ck = h
	cl = o
	cm = x
	cn = R
	goto ab
a8:
	fj = m.Env.PyNumber_Add(m, c, d)
	a = m.M
	j = fj
	goto a
E:
	cP = *(*int32)(unsafe.Add(a, uint32(ba)+48))
	if cP == 0 {
		goto m
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	if cQ == 0 {
		goto m
	}
	e7 = m.G42
	cR = m.T0[cQ].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	if e7 != cR {
		j = cR
		goto a
	}
	e8 = m.G42
	cS = *(*int32)(unsafe.Add(a, uint32(e8)))
	if 1073741823 < cS {
		goto m
	}
	e9 = m.G42
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(e9))) = cT
	if cT != 0 {
		goto m
	}
	fa = m.G42
	m.Env.X_Py_Dealloc(m, fa)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 43
	fb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(fb)+12))
	fd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fe
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fc
	ff = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 144
	fg = m.G15
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	fi = m.Env.PyErr_Format(m, fh, ff+102789, b+48)
	a = m.M
	goto e
F:
	fy = *(*float64)(unsafe.Add(a, uint32(d)+8))
	e6 = m.Env.PyFloat_FromDouble(m, base.F64_add(bj, fy))
	a = m.M
	j = e6
	goto a
a9:
	dR = m.Env.PyLong_AsDouble(m, c)
	a = m.M
	if base.F64_ne(dR, float64(-1)) != 0 {
		bj = dR
		goto F
	}
	e5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e5 != 0 {
		goto e
	}
	bj = float64(-1)
	goto F
ba:
	bj = base.F64_convert_i32_s(cN)
	goto F
f:
	*(*int32)(unsafe.Add(a, uint32(y))) = S + 1
	n = y
	goto c
aV:
	eV = m.G25
	if cs != eV {
		goto a8
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eW = m.G25
	if ba != eW {
		goto bb
	}
	cD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(cD) {
		goto bc
	}
	eX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cE = eX * (1 - cD&3)
	if cE != 0 {
		goto bd
	}
	cF = *(*int32)(unsafe.Add(a, uint32(d)))
	if cF < 1073741824 {
		y = d
		S = cF
		goto f
	}
	n = d
	goto c
aW:
	eC = m.G25
	if am != eC {
		goto be
	}
	ct = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(ct) {
		goto bf
	}
	eD = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cu = eD * (1 - ct&3)
	if cu != 0 {
		goto bg
	}
	cv = *(*int32)(unsafe.Add(a, uint32(c)))
	if cv < 1073741824 {
		y = c
		S = cv
		goto f
	}
	n = c
	goto c
be:
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(am)+87)))
	if eG&1 == 0 {
		goto G
	}
	eH = m.G22
	cw = *(*int32)(unsafe.Add(a, uint32(eH)+48))
	if cw == 0 {
		goto G
	}
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	if cx == 0 {
		goto G
	}
	eI = m.T0[cx].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	j = eI
	goto a
H:
	fx = *(*float64)(unsafe.Add(a, uint32(c)+8))
	eF = m.Env.PyFloat_FromDouble(m, base.F64_add(bi, fx))
	a = m.M
	j = eF
	goto a
bf:
	dQ = m.Env.PyLong_AsDouble(m, d)
	a = m.M
	if base.F64_ne(dQ, float64(-1)) != 0 {
		bi = dQ
		goto H
	}
	eE = m.Env.PyErr_Occurred(m)
	a = m.M
	if eE != 0 {
		goto e
	}
	bi = float64(-1)
	goto H
bg:
	bi = base.F64_convert_i32_s(cu)
	goto H
G:
	cy = *(*int32)(unsafe.Add(a, uint32(am)+48))
	if cy == 0 {
		goto n
	}
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	if cz == 0 {
		goto n
	}
	eJ = m.G42
	cA = m.T0[cz].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	if eJ != cA {
		j = cA
		goto a
	}
	eK = m.G42
	cB = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < cB {
		goto n
	}
	eL = m.G42
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(eL))) = cC
	if cC != 0 {
		goto n
	}
	eM = m.G42
	m.Env.X_Py_Dealloc(m, eM)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 43
	eN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+12))
	eP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = eQ
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eO
	eR = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 144
	eS = m.G15
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	eU = m.Env.PyErr_Format(m, eT, eR+102789, b+32)
	a = m.M
	goto e
bb:
	e3 = m.G22
	if ba != e3 {
		goto E
	}
	cM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(cM) {
		goto a9
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cN = e4 * (1 - cM&3)
	if cN != 0 {
		goto ba
	}
	cO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= cO {
		n = d
		goto c
	}
	y = d
	S = cO
	goto f
ah:
	e1 = m.G25
	cK = *(*int32)(unsafe.Add(a, uint32(e1)+48))
	if cK == 0 {
		goto E
	}
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	if cL == 0 {
		goto E
	}
	e2 = m.T0[cL].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	j = e2
	goto a
bc:
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if e0&1 == 0 {
		goto ah
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if cJ < 1073741824 {
		y = c
		S = cJ
		goto f
	}
	n = c
	goto c
bd:
	cG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(cG) {
		goto ah
	}
	eY = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cH = eY * (1 - cG&3)
	if cH != 0 {
		goto bh
	}
	cI = *(*int32)(unsafe.Add(a, uint32(c)))
	if cI < 1073741824 {
		y = c
		S = cI
		goto f
	}
	n = c
	goto c
bh:
	eZ = m.Env.PyLong_FromSsize_t(m, cH+cE)
	a = m.M
	j = eZ
	goto a
aX:
	cV = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cV {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cV + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(T)+24)) = bc
	*(*int32)(unsafe.Add(a, uint32(T)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = i
	ab = T
	ac = i
	ad = c
	ae = d
	goto P
aK:
	c8 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = c8
	ar = 0
	if c8 != 0 {
		z = V
		A = W
		B = X
		C = Y
		D = Z
		E = ar
		F = ar
		goto d
	}
	c9 = U
	da = V
	db = W
	dc = X
	dd = Y
	de = Z
	df = ar
	dg = ar
	goto T
}
func Fn4659(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dq, b, aY, dr, am, aZ, ay, a0, az, a1, ds, a2, dt, aA, a3, aB int32
	var a4, an, du, dv, dw, dx, a5, dy, a6, aC, aD, a7, dz, a8, a9, aE int32
	var C, D, dA, dB, dC, dD, ba, f, n, bb, bc, bd, dE, aF, dF, L int32
	var be, bf, dG, dH, dI, bg, q, dJ, bh, dK, bi, dL, dM, j, bj, bk int32
	var bl, dN, dO, d, bm, aG, bn, bo, bp, bq, br, bs, dP, aH, dQ, N int32
	var bt, bu, dR, dS, dT, bv, r, dU, bw, dV, bx, dW, dX, k, by, bz int32
	var bA, dY, dZ, c, bB, aI, bC, bD, bE, bF, bG, bH, bI, d0, aJ, d1 int32
	var O, bJ, bK, d2, d3, d4, bL, s, d5, bM, d6, bN, d7, d8, t, bO int32
	var bP, d9, bQ, ea, bR, eb, ec, E, bS, bT, ed, ee, o, bU, bV, bW int32
	var bX, ef, eg, eh, ei, bY, bZ, b0, b1, b2, b3, ej, aK, ek, P, b4 int32
	var b5, el, em, en, b6, u, eo, b7, ep, b8, eq, er, v, b9, ca, cb int32
	var es, cc, et, cd, eu, ev, A, ce, cf, ao, cg, ch, ci, cj, e, ck int32
	var cl, ew, aL, ex, Q, cm, cn, ey, ez, eA, co, w, eB, cp, eC, cq int32
	var eD, eE, x, cr, cs, eF, ct, eG, cu, eH, eI, F, cv, cw, eJ, eK int32
	var p, cx, cy, cz, cA, eL, eM, eN, eO, cB, cC, cD, cE, cF, eP, aM int32
	var eQ, R, cG, cH, eR, eS, eT, cI, y, eU, cJ, eV, cK, eW, eX, z int32
	var cL, cM, eY, cN, eZ, cO, e0, e1, B, cP, cQ, ap, cR, cS, cT, cU int32
	var l, cV, e2, e3, cW, cX, cY, cZ, c0, c1, c2, aN, aO, aP, aQ, aR int32
	var aS, aq, aT, aU, c3, c4, S, T, U, V, W, c5, c6, X, Y, Z int32
	var aa, aV, aW, aX, c7, G, H, I, J, K, c8, c9, ab, ac, ad, ae int32
	var af, ag, ah, ai, da, db, g, h, i, dc, ar, aj, as, dd, de, df int32
	var dg, at, dh, di, au, dj, dk, ak, av, e4, e5, e6, aw, dl, dm, ax int32
	var dn, do, dp, al int32
	var e7 int64
	_, _ = dw, e6
	dq = m.G0
	b = dq - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aY = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dr
	e7 = *(*int64)(unsafe.Add(a, uint32(aY)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e7
	if l3 == 0 {
		goto r
	}
	am = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if am < 0 {
		goto c
	}
	if am == 0 {
		goto r
	}
	aZ = l1 + l2<<2
	switch l2 {
	case 0:
		goto al
	case 1:
		goto s
	case 2:
		goto am
	default:
	}
an:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = an + 67022
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = an + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = an + 21592
	du = m.G15
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = m.Env.PyErr_Format(m, dv, an+102398, b)
	a = m.M
d:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ax == 0 {
		goto g
	}
	dn = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dn {
		goto g
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = do
	if do != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
g:
	dp = m.G1
	Fn4423(m, dp+67015, 953, dp+2220)
	a = m.M
	al = 0
e:
	m.G0 = b + 80
	return al
c:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aw == 0 {
		goto d
	}
	dl = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dl {
		goto d
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dm
	if dm != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	av = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = av + 67022
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = av + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = av + 21592
	e4 = m.G15
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = m.Env.PyErr_Format(m, e5, av+102398, b+32)
	a = m.M
	goto c
ao:
	ak = C + 2
	goto b
ap:
	ak = C + 3
	goto b
f:
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bb = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bb {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bb + 1
aq:
	bc = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bc {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bc + 1
ar:
	bd = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[28])))
	aF = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[29])))
	dF = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, dE, aF, dF)
	a = m.M
	if L == 0 {
		goto as
	}
	be = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < be {
		q = L
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = be + 1
	q = L
t:
	dJ = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[30])))
	dK = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(dK)+72))
	if bi == 0 {
		goto at
	}
	dL = m.T0[bi].(func(*base.Module, int32, int32) int32)(m, q, bh)
	a = m.M
	j = dL
au:
	if j != 0 {
		goto av
	}
	G = n
	H = q
	I = f
	J = 0
	K = 954
h:
	c8 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < c8 {
		ab = G
		ac = I
		ad = J
		ae = K
		goto i
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = c9
	if c9 != 0 {
		ab = G
		ac = I
		ad = J
		ae = K
		goto i
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	ab = G
	ac = I
	ad = J
	ae = K
i:
	if ad == 0 {
		g = ab
		h = ac
		i = ae
		goto a
	}
	af = ab
	ag = ac
	ah = ad
	ai = ae
u:
	da = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < da {
		g = af
		h = ag
		i = ai
		goto a
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = db
	if db != 0 {
		g = af
		h = ag
		i = ai
		goto a
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	g = af
	h = ag
	i = ai
a:
	dc = m.G1
	Fn4423(m, dc+67015, i, dc+2220)
	a = m.M
	ar = g
	aj = 0
	as = h
aw:
	dd = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dd {
		goto v
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = de
	if de != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
v:
	df = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < df {
		goto w
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dg
	if dg != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
w:
	at = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if at == 0 {
		goto j
	}
	dh = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dh {
		goto j
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = di
	if di != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
j:
	au = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if au == 0 {
		al = aj
		goto e
	}
	dj = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dj {
		al = aj
		goto e
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dk
	if dk != 0 {
		al = aj
		goto e
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	al = aj
	goto e
x:
	a6 = (2 - l2) & 3
	if a6 == 0 {
		aE = l2
		goto ax
	}
	aC = l2
	aD = b + 72 + l2<<2
	a7 = a6
ay:
	dz = *(*int32)(unsafe.Add(a, uint32(aD)))
	if dz == 0 {
		ak = aC
		goto b
	}
	a8 = aC + 1
	a9 = a7 + -1
	if a9 != 0 {
		aC = a8
		aD = aD + 4
		a7 = a9
		goto ay
	}
	aE = a8
ax:
	if uint32(l2+1) < 3 {
		goto f
	}
	C = aE
	D = b + 72 + aE<<2
az:
	dA = *(*int32)(unsafe.Add(a, uint32(D)))
	if dA == 0 {
		ak = C
		goto b
	}
	dB = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if dB != 0 {
		goto aA
	}
	ak = C + 1
	goto b
al:
	dx = m.G1
	a5 = 0
	dy = Fn4566(m, l3, aZ, b+56, b+72, l2, am, dx+67022, a5)
	a = m.M
	if dy < a5 {
		goto c
	}
	goto x
r:
	if l2 != 2 {
		goto an
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < a3 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = a3 + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < a4 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = a4 + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aB
	goto f
s:
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	a1 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < a1 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = a1 + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = az
	ds = m.G1
	a2 = 0
	dt = Fn4566(m, l3, aZ, b+56, b+72, l2, am, ds+67022, a2)
	a = m.M
	if dt < a2 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto x
am:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < a0 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = a0 + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ay
	goto s
aA:
	dC = *(*int32)(unsafe.Add(a, uint32(D+8)))
	if dC == 0 {
		goto ao
	}
	dD = *(*int32)(unsafe.Add(a, uint32(D+12)))
	if dD == 0 {
		goto ap
	}
	ba = C + 4
	if ba != 2 {
		C = ba
		D = D + 16
		goto az
	}
	goto f
as:
	bf = m.Env.PyErr_Occurred(m)
	a = m.M
	if bf == 0 {
		goto y
	}
	dG = m.G17
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = m.Env.PyErr_GivenExceptionMatches(m, bf, dH)
	a = m.M
	if dI != 0 {
		goto aF
	}
	g = n
	h = f
	i = 954
	goto a
y:
	bg = Fn4447(m, aF)
	a = m.M
	if bg != 0 {
		q = bg
		goto t
	}
	g = n
	h = f
	i = 954
	goto a
aF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
at:
	dM = m.Env.PyObject_GetAttr(m, q, bh)
	a = m.M
	j = dM
	goto au
k:
	g = d
	h = f
	i = 955
	goto a
av:
	bj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bj {
		goto z
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bk
	if bk != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
z:
	bl = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bl {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bl + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	dN = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	d = m.Env.PyObject_VectorcallMethod(m, dO, b+56, int32(-2147483646), int32(0))
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bm {
		goto l
	}
	aG = bm + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aG
	if aG != 0 {
		bo = aG
		goto aH
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bn {
		goto l
	}
	bo = bn
aH:
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bp
	if bp != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	if d == 0 {
		g = n
		h = f
		i = 954
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bq {
		goto A
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = br
	if br != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
A:
	bs = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[28])))
	aH = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[29])))
	dQ = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, dP, aH, dQ)
	a = m.M
	if N == 0 {
		goto aI
	}
	bt = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bt {
		r = N
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bt + 1
	r = N
B:
	dU = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[30])))
	dV = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(dV)+72))
	if bx == 0 {
		goto aJ
	}
	dW = m.T0[bx].(func(*base.Module, int32, int32) int32)(m, r, bw)
	a = m.M
	k = dW
aK:
	if k != 0 {
		goto aL
	}
	S = r
	T = d
	U = f
	V = 955
	W = 0
C:
	c5 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < c5 {
		X = T
		Y = U
		Z = V
		aa = W
		goto m
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = c6
	if c6 != 0 {
		X = T
		Y = U
		Z = V
		aa = W
		goto m
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	X = T
	Y = U
	Z = V
	aa = W
m:
	if aa != 0 {
		goto aM
	}
	aV = X
	aW = Y
	aX = Z
D:
	g = aV
	h = aW
	i = aX
	goto a
aI:
	bu = m.Env.PyErr_Occurred(m)
	a = m.M
	if bu == 0 {
		goto aN
	}
	dR = m.G17
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = m.Env.PyErr_GivenExceptionMatches(m, bu, dS)
	a = m.M
	if dT == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aN:
	bv = Fn4447(m, aH)
	a = m.M
	if bv == 0 {
		goto k
	}
	r = bv
	goto B
aJ:
	dX = m.Env.PyObject_GetAttr(m, r, bw)
	a = m.M
	k = dX
	goto aK
E:
	G = d
	H = d
	I = c
	J = c7
	K = 956
	goto h
F:
	c7 = 0
	goto E
aM:
	G = X
	H = aa
	I = Y
	J = 0
	K = Z
	goto h
aL:
	by = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < by {
		goto G
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bz
	if bz != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
G:
	bA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bA {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bA + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	dY = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	c = m.Env.PyObject_VectorcallMethod(m, dZ, b+56, int32(-2147483646), int32(0))
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bB {
		goto n
	}
	aI = bB + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aI
	if aI != 0 {
		bD = aI
		goto aP
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bC {
		goto n
	}
	bD = bC
aP:
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bE
	if bE != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	if c == 0 {
		goto k
	}
	bF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bF {
		goto H
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bG
	if bG != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
H:
	bH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bH {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bH + 1
aQ:
	bI = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[28])))
	aJ = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[29])))
	d1 = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, d0, aJ, d1)
	a = m.M
	if O == 0 {
		goto aR
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bJ {
		s = O
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bJ + 1
	s = O
I:
	d5 = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[30])))
	d6 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(d6)+72))
	if bN == 0 {
		goto aS
	}
	d7 = m.T0[bN].(func(*base.Module, int32, int32) int32)(m, s, bM)
	a = m.M
	t = d7
aT:
	if t == 0 {
		c7 = s
		goto E
	}
	bO = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bO {
		goto J
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bP
	if bP != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
J:
	d9 = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[32])))
	ea = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(ea)+72))
	if bR == 0 {
		goto aU
	}
	eb = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, t, bQ)
	a = m.M
	E = eb
aV:
	if E != 0 {
		goto aW
	}
	S = t
	T = d
	U = c
	V = 956
	W = d
	goto C
aR:
	bK = m.Env.PyErr_Occurred(m)
	a = m.M
	if bK == 0 {
		goto aX
	}
	d2 = m.G17
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = m.Env.PyErr_GivenExceptionMatches(m, bK, d3)
	a = m.M
	if d4 == 0 {
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aX:
	bL = Fn4447(m, aJ)
	a = m.M
	if bL == 0 {
		goto F
	}
	s = bL
	goto I
aS:
	d8 = m.Env.PyObject_GetAttr(m, s, bM)
	a = m.M
	t = d8
	goto aT
aU:
	ec = m.Env.PyObject_GetAttr(m, t, bQ)
	a = m.M
	E = ec
	goto aV
aW:
	bS = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bS {
		goto K
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bT
	if bT != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	ed = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	o = m.Env.PyObject_VectorcallMethod(m, ee, b+56, int32(-2147483646), int32(0))
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bU {
		goto L
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bV
	if bV != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
L:
	bW = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bW {
		goto M
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bX
	if bX != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
M:
	if o == 0 {
		aV = d
		aW = c
		aX = 956
		goto D
	}
	ef = m.G23
	if o == ef {
		goto N
	}
	eg = m.G24
	if o == eg {
		goto N
	}
	eh = m.G5
	if o != eh {
		goto aY
	}
N:
	ei = m.G23
	b0 = base.B2i32(o == ei)
aZ:
	b1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b1 {
		goto O
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b2
	if b2 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
O:
	if b0 == 0 {
		goto a0
	}
	e = d
o:
	ck = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ck {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ck + 1
a1:
	cl = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[28])))
	aL = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[29])))
	ex = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, ew, aL, ex)
	a = m.M
	if Q == 0 {
		goto a2
	}
	cm = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cm {
		w = Q
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = cm + 1
	w = Q
P:
	eB = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[30])))
	eC = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(eC)+72))
	if cq == 0 {
		goto a3
	}
	eD = m.T0[cq].(func(*base.Module, int32, int32) int32)(m, w, cp)
	a = m.M
	x = eD
a4:
	if x != 0 {
		goto a5
	}
	c0 = 0
	c1 = w
a6:
	aR = c0
	aS = e
	aq = c
	aT = 958
	aU = c1
a7:
	c3 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < c3 {
		goto Q
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = c4
	if c4 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
Q:
	if aR == 0 {
		X = aS
		Y = c
		Z = aT
		aa = aU
		goto m
	}
	S = aR
	T = aS
	U = c
	V = aT
	W = aU
	goto C
p:
	aR = aN
	aS = aO
	aq = aP
	aT = aQ
	aU = 0
	goto a7
aY:
	bY = 0
	bZ = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if bY <= bZ {
		b0 = bZ
		goto aZ
	}
	aN = bY
	aO = d
	aP = o
	aQ = 956
	goto p
R:
	aV = d
	aW = c
	aX = 957
	goto D
S:
	aN = b9
	aO = d
	aP = c2
	aQ = 957
	goto p
a0:
	b3 = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[28])))
	aK = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[29])))
	ek = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, ej, aK, ek)
	a = m.M
	if P == 0 {
		goto a8
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b4 {
		u = P
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = b4 + 1
	u = P
T:
	eo = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[30])))
	ep = *(*int32)(unsafe.Add(a, uint32(u)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(ep)+72))
	if b8 == 0 {
		goto a9
	}
	eq = m.T0[b8].(func(*base.Module, int32, int32) int32)(m, u, b7)
	a = m.M
	v = eq
ba:
	b9 = 0
	if v == b9 {
		c2 = u
		goto S
	}
	ca = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ca {
		goto U
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cb
	if cb != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
U:
	es = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[32])))
	et = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(et)+72))
	if cd == 0 {
		goto bb
	}
	eu = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, v, cc)
	a = m.M
	A = eu
bc:
	if A != 0 {
		goto bd
	}
	af = d
	ag = c
	ah = v
	ai = 957
	goto u
a8:
	b5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b5 == 0 {
		goto be
	}
	el = m.G17
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = m.Env.PyErr_GivenExceptionMatches(m, b5, em)
	a = m.M
	if en == 0 {
		goto R
	}
	m.Env.PyErr_Clear(m)
	a = m.M
be:
	b6 = Fn4447(m, aK)
	a = m.M
	if b6 == 0 {
		goto R
	}
	u = b6
	goto T
a9:
	er = m.Env.PyObject_GetAttr(m, u, b7)
	a = m.M
	v = er
	goto ba
bb:
	ev = m.Env.PyObject_GetAttr(m, v, cc)
	a = m.M
	A = ev
	goto bc
bd:
	ce = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ce {
		goto V
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cf
	if cf != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
V:
	ao = Fn4586(m, d, A, 1)
	a = m.M
	if ao == 0 {
		c2 = A
		goto S
	}
	cg = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cg {
		goto W
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ch
	if ch != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
W:
	ci = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ci {
		e = ao
		goto o
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cj
	if cj != 0 {
		e = ao
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = ao
	goto o
X:
	aN = 0
	aO = e
	aP = c
	aQ = 958
	goto p
a2:
	cn = m.Env.PyErr_Occurred(m)
	a = m.M
	if cn == 0 {
		goto bf
	}
	ey = m.G17
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = m.Env.PyErr_GivenExceptionMatches(m, cn, ez)
	a = m.M
	if eA == 0 {
		goto X
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bf:
	co = Fn4447(m, aL)
	a = m.M
	if co == 0 {
		goto X
	}
	w = co
	goto P
a3:
	eE = m.Env.PyObject_GetAttr(m, w, cp)
	a = m.M
	x = eE
	goto a4
a5:
	cr = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cr {
		goto Y
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cs
	if cs != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
Y:
	eF = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[32])))
	eG = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(eG)+72))
	if cu == 0 {
		goto bg
	}
	eH = m.T0[cu].(func(*base.Module, int32, int32) int32)(m, x, ct)
	a = m.M
	F = eH
bh:
	if F != 0 {
		goto bi
	}
	c0 = x
	c1 = 0
	goto a6
bg:
	eI = m.Env.PyObject_GetAttr(m, x, ct)
	a = m.M
	F = eI
	goto bh
bi:
	cv = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cv {
		goto Z
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cw
	if cw != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	eJ = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	p = m.Env.PyObject_VectorcallMethod(m, eK, b+56, int32(-2147483646), int32(0))
	a = m.M
	cx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cx {
		goto aa
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cy
	if cy != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aa:
	cz = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cz {
		goto ab
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cA
	if cA != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ab:
	if p == 0 {
		g = e
		h = c
		i = 958
		goto a
	}
	eL = m.G23
	if p == eL {
		goto ac
	}
	eM = m.G24
	if p == eM {
		goto ac
	}
	eN = m.G5
	if p != eN {
		goto bj
	}
ac:
	eO = m.G23
	cC = base.B2i32(p == eO)
bk:
	cD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cD {
		goto ad
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cE
	if cE != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ad:
	if cC == 0 {
		goto bl
	}
	l = c
q:
	cV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cV {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = cV + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	e2 = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	cW = m.Env.PyObject_VectorcallMethod(m, e3, b+56, int32(-2147483646), int32(0))
	a = m.M
	cX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cX {
		goto ae
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cY
	if cY != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ae:
	if cW != 0 {
		ar = e
		aj = cW
		as = l
		goto aw
	}
	g = e
	h = l
	i = 960
	goto a
bj:
	cB = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if 0 <= cB {
		cC = cB
		goto bk
	}
	ab = e
	ac = c
	ad = p
	ae = 958
	goto i
af:
	g = e
	h = c
	i = 959
	goto a
ag:
	af = e
	ag = c
	ah = cZ
	ai = 959
	goto u
bl:
	cF = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[28])))
	aM = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[29])))
	eQ = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, eP, aM, eQ)
	a = m.M
	if R == 0 {
		goto bn
	}
	cG = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cG {
		y = R
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = cG + 1
	y = R
ah:
	eU = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[30])))
	eV = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(eV)+72))
	if cK == 0 {
		goto bo
	}
	eW = m.T0[cK].(func(*base.Module, int32, int32) int32)(m, y, cJ)
	a = m.M
	z = eW
bp:
	if z == 0 {
		cZ = y
		goto ag
	}
	cL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cL {
		goto ai
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cM
	if cM != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ai:
	eY = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[32])))
	eZ = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(eZ)+72))
	if cO == 0 {
		goto bq
	}
	e0 = m.T0[cO].(func(*base.Module, int32, int32) int32)(m, z, cN)
	a = m.M
	B = e0
br:
	if B != 0 {
		goto bs
	}
	G = e
	H = z
	I = c
	J = 0
	K = 959
	goto h
bn:
	cH = m.Env.PyErr_Occurred(m)
	a = m.M
	if cH == 0 {
		goto bt
	}
	eR = m.G17
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	eT = m.Env.PyErr_GivenExceptionMatches(m, cH, eS)
	a = m.M
	if eT == 0 {
		goto af
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bt:
	cI = Fn4447(m, aM)
	a = m.M
	if cI == 0 {
		goto af
	}
	y = cI
	goto ah
bo:
	eX = m.Env.PyObject_GetAttr(m, y, cJ)
	a = m.M
	z = eX
	goto bp
bq:
	e1 = m.Env.PyObject_GetAttr(m, z, cN)
	a = m.M
	B = e1
	goto br
bs:
	cP = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cP {
		goto aj
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cQ
	if cQ != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aj:
	ap = Fn4586(m, c, B, 1)
	a = m.M
	if ap == 0 {
		cZ = B
		goto ag
	}
	cR = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cR {
		goto ak
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cS
	if cS != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ak:
	cT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cT {
		l = ap
		goto q
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cU
	if cU != 0 {
		l = ap
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	l = ap
	goto q
}
func Fn4998(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aC, cC, c, aD, N, aE, aa, aF, ab, aG, ac, aH, cD, cE, ad, aI int32
	var ae, aJ, af, aK, O, cF, cG, cH, cI, cJ, aL, aM, ag, ah, cK, ai int32
	var aj, t, u, cL, cM, cN, cO, aN, b, P, aO, g, cP, aP, cQ, cR int32
	var cS, cT, y, ak, aQ, aR, cU, aS, cV, cW, cX, cY, cZ, aT, c0, aU int32
	var c1, z, c2, aV, c3, aW, aX, c4, al, aY, c5, c6, c7, c8, A, am int32
	var aZ, a0, c9, a1, da, db, dc, dd, de, a2, df, a3, dg, B, dh, a4 int32
	var di, a5, a6, v, an, dj, dk, dl, dm, ao, a7, l, dn, do, dp, dq int32
	var dr, ap, a8, a9, ba, ds, C, dt, du, aq, dv, dw, dx, bb, n, dy int32
	var dz, dA, dB, dC, ar, bc, bd, dD, be, dE, D, dF, dG, as, dH, dI int32
	var dJ, bf, o, dK, dL, dM, dN, dO, at, bg, bh, dP, bi, dQ, E, dR int32
	var dS, au, dT, dU, dV, bj, p, dW, dX, dY, dZ, d0, av, bk, bl, d1 int32
	var F, bm, bn, d2, aw, d3, bo, d4, d5, d6, d7, w, ax, d8, d9, G int32
	var bp, bq, br, bs, bt, d, bu, bv, h, bw, ea, ay, eb, H, bx, by int32
	var ec, ed, ee, bz, k, ef, bA, eg, bB, eh, ei, j, Q, bC, bD, ej int32
	var ek, R, bE, az, bF, bG, bH, bI, bJ, el, bK, em, bL, en, eo, bM int32
	var ep, eq, bN, er, es, S, bO, bP, i, et, bQ, eu, bR, ev, ew, bS int32
	var ex, ey, bT, ez, eA, q, bU, eB, bV, eC, bW, eD, eE, bX, bY, bZ int32
	var eF, eG, b0, eH, eI, r, b1, eJ, b2, eK, b3, eL, eM, b4, b5, b6 int32
	var eN, b7, eO, b8, eP, eQ, eR, eS, b9, ca, cb, cc, cd, ce, cf, cg int32
	var ch, e, f, ci, s, aA, I, aB, cj, ck, cl, cm, J, x, cn, co int32
	var T, cp, cq, U, cr, cs, V, ct, cu, K, W, eT, eU, eV, X, cv int32
	var cw, Y, cx, cy, Z, cz, cA, cB, L int32
	var eW, eX int64
	_, _ = cH, eV
	aC = 0
	cC = m.G0
	c = cC - 96
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = aC
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = 0
	aD = m.G1
	eW = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = eX
	if l3 == aC {
		goto y
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if N < 0 {
		goto e
	}
	if N == 0 {
		goto y
	}
	aE = l1 + l2<<2
	switch l2 {
	case 0:
		goto af
	case 1:
		goto z
	case 2:
		goto A
	case 3:
		goto ag
	default:
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 3
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = O + 78734
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = O + 2979
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = O + 21592
	cF = m.G15
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = m.Env.PyErr_Format(m, cG, O+102398, c)
	a = m.M
f:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if Y == 0 {
		goto o
	}
	cx = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cx {
		goto o
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cy
	if cy != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
o:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if Z == 0 {
		goto p
	}
	cz = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cz {
		goto p
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cA
	if cA != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
p:
	cB = m.G1
	Fn4841(m, cB+78286, 713, cB+890)
	a = m.M
	L = 0
g:
	m.G0 = c + 96
	return L
e:
	X = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if X == 0 {
		goto f
	}
	cv = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cv {
		goto f
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cw
	if cw != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(c+48))) = K
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 3
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = W + 78734
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = W + 2979
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = W + 21592
	eT = m.G15
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = m.Env.PyErr_Format(m, eU, W+102398, c+32)
	a = m.M
	goto e
ai:
	K = u + 2
	goto d
aj:
	K = u + 3
	goto d
ak:
	K = l2 + ah
	goto d
h:
	b = *(*int32)(unsafe.Add(a, uint32(c)+88))
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < P {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = P + 1
	if P == 1073741823 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = P + 2
B:
	aO = *(*int32)(unsafe.Add(a, uint32(c)+84))
	g = *(*int32)(unsafe.Add(a, uint32(c)+80))
	cP = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[37])))
	if b != aP {
		goto al
	}
	d = b
a:
	bu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bu {
		goto C
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bv
	if bv != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	h = d
am:
	bw = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[38])))
	ay = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[39])))
	eb = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, ea, ay, eb)
	a = m.M
	if H == 0 {
		goto an
	}
	bx = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bx {
		k = H
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bx + 1
	k = H
D:
	ef = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[40])))
	eg = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(eg)+72))
	if bB == 0 {
		goto ao
	}
	eh = m.T0[bB].(func(*base.Module, int32, int32) int32)(m, k, bA)
	a = m.M
	j = eh
ap:
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	if j == 0 {
		goto aq
	}
	if 1073741823 < Q {
		goto E
	}
	bC = Q + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bC
	if bC != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
E:
	bD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bD {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bD + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = g
	ej = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = j
	R = m.Env.PyObject_VectorcallMethod(m, ek, c+64, int32(-2147483646), int32(0))
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bE {
		goto q
	}
	az = bE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = az
	if az != 0 {
		bG = az
		goto as
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	bF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bF {
		goto q
	}
	bG = bF
as:
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bH
	if bH != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	if R != 0 {
		goto at
	}
	e = h
	f = 716
b:
	ci = m.G1
	Fn4841(m, ci+78286, f, ci+890)
	a = m.M
	cm = e
au:
	J = cm
	x = 0
F:
	cn = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cn {
		goto G
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = co
	if co != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
G:
	T = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if T == 0 {
		goto r
	}
	cp = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cp {
		goto r
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cq
	if cq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
r:
	U = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if U == 0 {
		goto s
	}
	cr = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cr {
		goto s
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cs
	if cs != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
s:
	V = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if V == 0 {
		L = x
		goto g
	}
	ct = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ct {
		L = x
		goto g
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cu
	if cu != 0 {
		L = x
		goto g
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	L = x
	goto g
H:
	aL = 3
	aM = l2 & aL
	if aM == aL {
		aj = l2
		goto av
	}
	ag = c + 80 + l2<<2
	ah = 0
aw:
	cK = *(*int32)(unsafe.Add(a, uint32(ag)))
	if cK == 0 {
		goto ak
	}
	ai = ah + 1
	if aM^ai != 3 {
		ag = ag + 4
		ah = ai
		goto aw
	}
	aj = l2 + ai
av:
	if uint32(l2) < 3 {
		goto h
	}
	t = c + 80 + aj<<2
	u = aj
ax:
	cL = *(*int32)(unsafe.Add(a, uint32(t)))
	if cL == 0 {
		K = u
		goto d
	}
	cM = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if cM != 0 {
		goto ay
	}
	K = u + 1
	goto d
af:
	cI = m.G1
	cJ = Fn4920(m, l3, aE, c+64, c+80, l2, N, cI+78734)
	a = m.M
	if cJ < 0 {
		goto e
	}
	goto H
y:
	if l2 != 3 {
		goto ah
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aI {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aI + 1
az:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aJ {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aJ + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aK {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aK + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = af
	goto h
z:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aH {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aH + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = ac
	cD = m.G1
	cE = Fn4920(m, l3, aE, c+64, c+80, l2, N, cD+78734)
	a = m.M
	if cE < 0 {
		goto e
	}
	if 2 < uint32(l2) {
		goto h
	}
	goto H
A:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aG {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aG + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = ab
	goto z
ag:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aF {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aF + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = aa
	goto A
ay:
	cN = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if cN == 0 {
		goto ai
	}
	cO = *(*int32)(unsafe.Add(a, uint32(t+12)))
	if cO == 0 {
		goto aj
	}
	aN = u + 4
	if aN != 3 {
		t = t + 16
		u = aN
		goto ax
	}
	goto h
t:
	cj = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cj {
		goto I
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ck
	if ck != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
I:
	cl = m.G1
	Fn4841(m, cl+78286, aB, cl+890)
	a = m.M
	cm = aA
	goto au
c:
	aA = b
	I = b
	aB = s
	goto t
J:
	s = 714
	goto c
K:
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
	e = cf
	f = ch
	goto b
al:
	cQ = m.G5
	if b == cQ {
		goto aF
	}
	cR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cS = m.G11
	if cR != cS {
		goto aG
	}
	cT = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if cT != 1 {
		goto u
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ak = y & 32
	aQ = int32(uint32(y)>>2) & 7
	if aQ == 1 {
		goto aH
	}
	if aQ != 2 {
		goto aI
	}
	if ak == 0 {
		goto aJ
	}
	if y&64 != 0 {
		goto aK
	}
	aR = 28
aL:
	cU = int32(*(*uint16)(unsafe.Add(a, uint32(b+aR))))
	z = cU
i:
	if z != 114 {
		goto u
	}
	d = b
	goto a
L:
	if ba != 0 {
		goto aM
	}
	d = b
	goto a
v:
	a7 = 714
	l = m.Env.PyObject_RichCompare(m, b, ao, int32(3))
	a = m.M
	if l == 0 {
		s = a7
		goto c
	}
	dn = m.G23
	if l == dn {
		goto M
	}
	do = m.G24
	if l == do {
		goto M
	}
	dp = m.G5
	if l != dp {
		goto aN
	}
M:
	dq = m.G23
	ap = base.B2i32(l == dq)
aO:
	a8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a8 {
		goto N
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a9
	if a9 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
N:
	if ap < 0 {
		s = a7
		goto c
	}
	ba = ap
	goto L
O:
	an = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dj = m.G22
	if an == dj {
		goto P
	}
	dk = m.G25
	if an != dk {
		goto aP
	}
	if b != v {
		ao = v
		goto v
	}
	d = b
	goto a
aQ:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c7 = m.G11
	if c6 != c7 {
		goto aR
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c8 != 1 {
		goto w
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+16))
	am = A & 32
	aZ = int32(uint32(A)>>2) & 7
	if aZ == 1 {
		goto aS
	}
	if aZ != 2 {
		goto aT
	}
	if am == 0 {
		goto aU
	}
	if A&64 != 0 {
		goto aV
	}
	a0 = 28
aW:
	c9 = int32(*(*uint16)(unsafe.Add(a, uint32(b+a0))))
	B = c9
j:
	if B != 119 {
		goto w
	}
	d = b
	goto a
aF:
	aX = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[42])))
	al = m.G5
	if c4 == al {
		d = al
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[43])))
	c5 = m.G5
	if aY != c5 {
		v = aY
		goto O
	}
	d = al
	goto a
u:
	c3 = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[42])))
	if b != aW {
		goto aQ
	}
	d = b
	goto a
aG:
	c2 = m.Env.PyObject_RichCompare(m, b, aP, int32(3))
	a = m.M
	aV = Fn4930(m, c2)
	a = m.M
	if aV < 0 {
		goto J
	}
	if aV != 0 {
		goto u
	}
	d = b
	goto a
aI:
	if ak == 0 {
		goto aX
	}
	if y&64 != 0 {
		goto aY
	}
	aT = 28
aZ:
	aU = b + aT
a0:
	c1 = *(*int32)(unsafe.Add(a, uint32(aU)))
	z = c1
	goto i
aJ:
	cY = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cZ = int32(*(*uint16)(unsafe.Add(a, uint32(cY))))
	z = cZ
	goto i
aH:
	if ak == 0 {
		goto a1
	}
	if y&64 != 0 {
		goto a2
	}
	aS = 28
a3:
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(b+aS))))
	z = cV
	goto i
aK:
	aR = 20
	goto aL
a1:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(cW))))
	z = cX
	goto i
a2:
	aS = 20
	goto a3
aX:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aU = c0
	goto a0
aY:
	aT = 20
	goto aZ
w:
	di = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[43])))
	a6 = m.G5
	if a5 == a6 {
		ao = a6
		goto v
	}
	v = a5
	goto O
aR:
	dh = m.Env.PyObject_RichCompare(m, b, aW, int32(3))
	a = m.M
	a4 = Fn4930(m, dh)
	a = m.M
	if a4 < 0 {
		goto J
	}
	if a4 != 0 {
		goto w
	}
	d = b
	goto a
aT:
	if am == 0 {
		goto a4
	}
	if A&64 != 0 {
		goto a5
	}
	a2 = 28
a6:
	a3 = b + a2
a7:
	dg = *(*int32)(unsafe.Add(a, uint32(a3)))
	B = dg
	goto j
aU:
	dd = *(*int32)(unsafe.Add(a, uint32(b)+28))
	de = int32(*(*uint16)(unsafe.Add(a, uint32(dd))))
	B = de
	goto j
aS:
	if am == 0 {
		goto a8
	}
	if A&64 != 0 {
		goto a9
	}
	a1 = 28
ba:
	da = int32(*(*uint8)(unsafe.Add(a, uint32(b+a1))))
	B = da
	goto j
aV:
	a0 = 20
	goto aW
a8:
	db = *(*int32)(unsafe.Add(a, uint32(b)+28))
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(db))))
	B = dc
	goto j
a9:
	a1 = 20
	goto ba
a4:
	df = *(*int32)(unsafe.Add(a, uint32(b)+28))
	a3 = df
	goto a7
a5:
	a2 = 20
	goto a6
P:
	ao = v
	goto v
aP:
	dl = m.G11
	if an != dl {
		goto P
	}
	if b == v {
		d = b
		goto a
	}
	dm = m.Env.PyUnicode_Equal(m, b, v)
	a = m.M
	ba = base.B2i32(dm == 0)
	goto L
aN:
	dr = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	ap = dr
	goto aO
aM:
	ds = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[44])))
	dt = m.G5
	if C != dt {
		goto bb
	}
	du = m.G5
	if b != du {
		goto k
	}
	d = b
	goto a
Q:
	if be != 0 {
		goto bc
	}
	d = b
	goto a
bd:
	dD = m.Env.PyUnicode_Equal(m, b, C)
	a = m.M
	be = base.B2i32(dD == 0)
	goto Q
k:
	bb = 714
	n = m.Env.PyObject_RichCompare(m, b, C, int32(3))
	a = m.M
	if n == 0 {
		s = bb
		goto c
	}
	dy = m.G23
	if n == dy {
		goto R
	}
	dz = m.G24
	if n == dz {
		goto R
	}
	dA = m.G5
	if n != dA {
		goto be
	}
R:
	dB = m.G23
	ar = base.B2i32(n == dB)
bf:
	bc = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bc {
		goto S
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bd
	if bd != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
S:
	if ar < 0 {
		s = bb
		goto c
	}
	be = ar
	goto Q
bb:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dv = m.G22
	if aq == dv {
		goto k
	}
	dw = m.G25
	if aq != dw {
		goto bg
	}
	if b != C {
		goto k
	}
	d = b
	goto a
bg:
	dx = m.G11
	if aq != dx {
		goto k
	}
	if b != C {
		goto bd
	}
	d = b
	goto a
be:
	dC = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	ar = dC
	goto bf
bc:
	dE = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[45])))
	dF = m.G5
	if D != dF {
		goto bh
	}
	dG = m.G5
	if b != dG {
		goto l
	}
	d = b
	goto a
T:
	if bi != 0 {
		goto bi
	}
	d = b
	goto a
bj:
	dP = m.Env.PyUnicode_Equal(m, b, D)
	a = m.M
	bi = base.B2i32(dP == 0)
	goto T
l:
	bf = 714
	o = m.Env.PyObject_RichCompare(m, b, D, int32(3))
	a = m.M
	if o == 0 {
		s = bf
		goto c
	}
	dK = m.G23
	if o == dK {
		goto U
	}
	dL = m.G24
	if o == dL {
		goto U
	}
	dM = m.G5
	if o != dM {
		goto bk
	}
U:
	dN = m.G23
	at = base.B2i32(o == dN)
bl:
	bg = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bg {
		goto V
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bh
	if bh != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
V:
	if at < 0 {
		s = bf
		goto c
	}
	bi = at
	goto T
bh:
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dH = m.G22
	if as == dH {
		goto l
	}
	dI = m.G25
	if as != dI {
		goto bm
	}
	if b != D {
		goto l
	}
	d = b
	goto a
bm:
	dJ = m.G11
	if as != dJ {
		goto l
	}
	if b != D {
		goto bj
	}
	d = b
	goto a
bk:
	dO = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	at = dO
	goto bl
bi:
	dQ = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[46])))
	dR = m.G5
	if E != dR {
		goto bn
	}
	dS = m.G5
	if b != dS {
		goto m
	}
	F = 0
n:
	bm = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bm {
		goto W
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bn
	if bn != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
W:
	if F == 0 {
		h = b
		goto am
	}
	d2 = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[47])))
	d3 = m.G5
	if aw == d3 {
		goto bo
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d4 = *(*int32)(unsafe.Add(a, uint32(bo)+84))
	d5 = m.G11
	if bo == d5 {
		goto X
	}
	if d4&268435456 == 0 {
		goto X
	}
bo:
	d6 = m.Env.PyNumber_Remainder(m, aw, b)
	a = m.M
	w = d6
bp:
	ax = 715
	if w == 0 {
		e = b
		f = ax
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = w
	d8 = m.G35
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	G = Fn4847(m, d9, c+68, -2147483647)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bp {
		goto Y
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bq
	if bq != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
Y:
	if G == 0 {
		e = b
		f = ax
		goto b
	}
	Fn4940(m, G, 0)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < br {
		e = b
		f = ax
		goto b
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bs
	bt = 715
	if bs == 0 {
		cf = b
		cg = G
		ch = bt
		goto K
	}
	e = b
	f = bt
	goto b
bq:
	d1 = m.Env.PyUnicode_Equal(m, b, E)
	a = m.M
	F = base.B2i32(d1 == 0)
	goto n
m:
	bj = 714
	p = m.Env.PyObject_RichCompare(m, b, E, int32(3))
	a = m.M
	if p == 0 {
		s = bj
		goto c
	}
	dW = m.G23
	if p == dW {
		goto Z
	}
	dX = m.G24
	if p == dX {
		goto Z
	}
	dY = m.G5
	if p != dY {
		goto br
	}
Z:
	dZ = m.G23
	av = base.B2i32(p == dZ)
bs:
	bk = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bk {
		goto aa
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bl
	if bl != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aa:
	if av < 0 {
		s = bj
		goto c
	}
	F = av
	goto n
bn:
	au = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dT = m.G22
	if au == dT {
		goto m
	}
	dU = m.G25
	if au != dU {
		goto bt
	}
	if b != E {
		goto m
	}
	F = 0
	goto n
bt:
	dV = m.G11
	if au != dV {
		goto m
	}
	if b != E {
		goto bq
	}
	F = 0
	goto n
br:
	d0 = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	av = d0
	goto bs
X:
	d7 = m.Env.PyUnicode_Format(m, aw, b)
	a = m.M
	w = d7
	goto bp
an:
	by = m.Env.PyErr_Occurred(m)
	a = m.M
	if by == 0 {
		goto ab
	}
	ec = m.G17
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = m.Env.PyErr_GivenExceptionMatches(m, by, ed)
	a = m.M
	if ee != 0 {
		goto bu
	}
	e = h
	f = 716
	goto b
ab:
	bz = Fn4865(m, ay)
	a = m.M
	if bz != 0 {
		k = bz
		goto D
	}
	e = h
	f = 716
	goto b
bu:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ab
ao:
	ei = m.Env.PyObject_GetAttr(m, k, bA)
	a = m.M
	j = ei
	goto ap
aq:
	if Q <= 1073741823 {
		goto bv
	}
	e = h
	f = 716
	goto b
at:
	bI = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bI {
		goto ac
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bJ
	if bJ != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ac:
	el = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[48])))
	em = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(em)+76))
	if bL == 0 {
		goto bw
	}
	en = m.T0[bL].(func(*base.Module, int32, int32, int32) int32)(m, g, bK, aO)
	a = m.M
	bM = en
bx:
	if 0 <= bM {
		goto by
	}
	e = h
	f = 717
	goto b
bw:
	eo = m.Env.PyObject_SetAttr(m, g, bK, aO)
	a = m.M
	bM = eo
	goto bx
by:
	ep = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[49])))
	bN = m.Env.PySequence_Contains(m, h, eq)
	a = m.M
	if !(0 <= bN) {
		e = h
		f = 718
		goto b
	}
	if bN == 0 {
		goto bz
	}
	i = h
x:
	et = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[50])))
	eu = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(eu)+76))
	if bR == 0 {
		goto bA
	}
	ev = m.T0[bR].(func(*base.Module, int32, int32, int32) int32)(m, g, bQ, i)
	a = m.M
	bS = ev
bB:
	if 0 <= bS {
		goto bC
	}
	e = i
	f = 720
	goto b
bz:
	er = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[49])))
	S = m.Env.PyNumber_InPlaceAdd(m, h, es)
	a = m.M
	if S == 0 {
		e = h
		f = 719
		goto b
	}
	bO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bO {
		i = S
		goto x
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bP
	if bP != 0 {
		i = S
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	i = S
	goto x
bA:
	ew = m.Env.PyObject_SetAttr(m, g, bQ, i)
	a = m.M
	bS = ew
	goto bB
bC:
	ex = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[37])))
	bT = m.Env.PySequence_Contains(m, i, ey)
	a = m.M
	if !(0 <= bT) {
		e = i
		f = 721
		goto b
	}
	ez = m.G24
	eA = m.G23
	if bT == 1 {
		goto bD
	}
	q = ez
bE:
	bU = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bU {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bU + 1
bF:
	eB = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[51])))
	eC = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(eC)+76))
	if bW == 0 {
		goto bG
	}
	eD = m.T0[bW].(func(*base.Module, int32, int32, int32) int32)(m, g, bV, q)
	a = m.M
	bX = eD
bH:
	if 0 <= bX {
		goto bI
	}
	aA = i
	I = q
	aB = 721
	goto t
bD:
	q = eA
	goto bE
bG:
	eE = m.Env.PyObject_SetAttr(m, g, bV, q)
	a = m.M
	bX = eE
	goto bH
bI:
	bY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bY {
		goto ad
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bZ
	if bZ != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ad:
	eF = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[42])))
	b0 = m.Env.PySequence_Contains(m, i, eG)
	a = m.M
	if !(0 <= b0) {
		e = i
		f = 722
		goto b
	}
	eH = m.G24
	eI = m.G23
	if b0 == 1 {
		goto bJ
	}
	r = eH
bK:
	b1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b1 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = b1 + 1
bL:
	eJ = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[52])))
	eK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(eK)+76))
	if b3 == 0 {
		goto bM
	}
	eL = m.T0[b3].(func(*base.Module, int32, int32, int32) int32)(m, g, b2, r)
	a = m.M
	b4 = eL
bN:
	if 0 <= b4 {
		goto bO
	}
	aA = i
	I = r
	aB = 722
	goto t
bJ:
	r = eI
	goto bK
bM:
	eM = m.Env.PyObject_SetAttr(m, g, b2, r)
	a = m.M
	b4 = eM
	goto bN
bO:
	b5 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b5 {
		goto ae
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b6
	if b6 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ae:
	eN = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[53])))
	eO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(eO)+76))
	if b8 == 0 {
		goto bP
	}
	eP = m.G24
	eQ = m.T0[b8].(func(*base.Module, int32, int32, int32) int32)(m, g, b7, eP)
	a = m.M
	b9 = eQ
bQ:
	if 0 <= b9 {
		goto bR
	}
	e = i
	f = 723
	goto b
bP:
	eR = m.G24
	eS = m.Env.PyObject_SetAttr(m, g, b7, eR)
	a = m.M
	b9 = eS
	goto bQ
bR:
	ca = m.G5
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	if !(cb <= 1073741823) {
		J = i
		x = ca
		goto F
	}
	cc = m.G5
	*(*int32)(unsafe.Add(a, uint32(cc))) = cb + 1
	J = i
	x = cc
	goto F
bv:
	cd = Q + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cd
	ce = 716
	if cd != 0 {
		e = h
		f = ce
		goto b
	}
	cf = h
	cg = k
	ch = ce
	goto K
}
func Fn8361(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d1, b, d, bb, aD, aE, bc, aF, bd, be, d2, d3, P, d4, ai, bf int32
	var aj, bg, e, aG, d5, D, ak, d6, d7, d8, bh, bi, al, bj, bk, bl int32
	var d9, aH, ea, bm, eb, aI, ec, ed, ee, ef, eg, eh, ei, bn, bo, ej int32
	var Q, ek, bp, bq, el, em, en, eo, br, bs, ep, bt, f, R, am, bu int32
	var eq, bv, er, bw, es, et, i, bx, aJ, by, aK, eu, ev, E, bz, aL int32
	var bA, bB, bC, aM, k, bD, bE, ew, bF, ex, bG, ey, ez, v, bH, bI int32
	var bJ, bK, bL, l, eA, eB, eC, eD, eE, aN, bM, bN, an, bO, eF, aO int32
	var eG, S, bP, bQ, eH, eI, eJ, bR, n, eK, eL, aP, aQ, bS, bT, bU int32
	var bV, bW, F, T, bX, bY, U, bZ, b0, b1, b2, ao, V, b3, b4, ap int32
	var aq, b5, eM, aR, eN, W, b6, b7, eO, eP, eQ, b8, j, eR, b9, eS int32
	var ca, eT, eU, w, cb, cc, cd, ce, cf, aS, eV, cg, eW, ch, eX, eY int32
	var G, ci, eZ, e0, aT, aU, cj, ck, cl, cm, X, cn, H, co, cp, c int32
	var cq, cr, cs, ct, cu, cv, cw, cx, cy, e1, e2, cz, cA, ar, cB, e3 int32
	var cC, aV, cD, cE, Y, e4, e5, e6, e7, cF, cG, cH, e8, e9, fa, as int32
	var cI, aW, cJ, cK, cL, aX, Z, aa, cM, cN, g, cO, cP, fb, aY, x int32
	var ab, cQ, fc, fd, cR, cS, cT, cU, cV, p, h, fe, ff, fg, fh, fi int32
	var fj, cW, cX, cY, cZ, c0, fk, fl, c1, c2, fm, aZ, fn, ac, c3, c4 int32
	var fo, fp, fq, c5, o, fr, fs, a0, a1, c6, c7, c8, c9, I, y, da int32
	var db, dc, ft, z, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do int32
	var dp, dq, dr, fu, ds, dt, fv, fw, fx, du, a2, a3, a4, a5, a6, J int32
	var at, au, A, av, aw, dv, dw, dx, dy, ad, ae, af, ag, dz, dA, B int32
	var C, dB, dC, dD, ax, dE, dF, dG, dH, a7, a8, a9, ay, az, aA, dI int32
	var ba, dJ, dK, dL, q, r, s, t, dM, K, L, N, O, dN, dO, dP int32
	var dQ, dR, dS, dT, dU, u, aB, dV, dW, aC, dX, dY, dZ, d0, ah int32
	_, _, _, _ = d8, e7, fa, fx
	d1 = m.G0
	b = d1 - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	d = m.Env.PyDict_New(m)
	a = m.M
	if d != 0 {
		goto an
	}
	ah = 0
f:
	m.G0 = b + 96
	return ah
an:
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bb
	if l3 == bb {
		goto x
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aD <= -1 {
		goto b
	}
	if aD == 0 {
		goto x
	}
	if l2 != 2 {
		goto y
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bc {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bc + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	bd = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bd {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bd + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aF
	be = 0
	d2 = m.G1
	d3 = Fn8310(m, l3, l1+l2<<2, b+80, d, b+72, be, aD, d2+30276, 1)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if d3 < be {
		goto aq
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	e = P
	aG = d4
ar:
	d5 = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[54])))
	if D != 0 {
		goto as
	}
z:
	ej = m.G0
	Q = ej - 16
	m.G0 = Q
	ek = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[56])))
	if bp != 0 {
		br = bp
		goto at
	}
	bq = 0
	el = m.G1
	em = Fn8368(m, el+931004)
	a = m.M
	if em < bq {
		bt = bq
		goto au
	}
	en = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[56])))
	br = eo
at:
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = d
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = bs
	ep = Fn8111(m, br, Q+12, -2147483647, bs)
	a = m.M
	bt = ep
au:
	m.G0 = Q + 16
	f = bt
c:
	if f == 0 {
		goto av
	}
	R = m.Env.PySet_New(m, f)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if R == 0 {
		goto aw
	}
	if 1073741823 < am {
		goto A
	}
	bu = am + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bu
	if bu != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	eq = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[57])))
	er = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(er)+72))
	if bw == 0 {
		goto ax
	}
	es = m.T0[bw].(func(*base.Module, int32, int32) int32)(m, e, bv)
	a = m.M
	i = es
ay:
	bx = 285
	if i != 0 {
		goto az
	}
	aJ = 0
	q = aJ
	r = aJ
	s = bx
	t = aJ
a:
	dM = m.G1
	Fn8113(m, dM+30206, s, dM+2298)
	a = m.M
	K = 0
	L = q
	N = r
	O = t
B:
	dN = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dN {
		goto C
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dO
	if dO != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
C:
	if N == 0 {
		goto j
	}
	dP = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dP {
		goto j
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dQ
	if dQ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
j:
	if O == 0 {
		goto k
	}
	dR = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dR {
		goto k
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dS
	if dS != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
k:
	if L == 0 {
		u = K
		goto d
	}
	dT = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dT {
		u = K
		goto d
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dU
	if dU != 0 {
		u = K
		goto d
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	u = K
d:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aB == 0 {
		goto l
	}
	dV = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dV {
		goto l
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dW
	if dW != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
l:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aC == 0 {
		goto m
	}
	dX = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dX {
		goto m
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dY
	if dY != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
m:
	dZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= dZ {
		ah = u
		goto f
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = d0
	if d0 != 0 {
		ah = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	ah = u
	goto f
n:
	bo = m.G1
	Fn8113(m, bo+30206, 283, bo+2298)
	a = m.M
	ah = 0
	goto f
aA:
	bn = bl + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bn
	if bn != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto n
as:
	d9 = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[55])))
	if aH == 4 {
		goto aB
	}
	switch aH + -128 {
	case 0:
		goto aC
	case 1:
		goto z
	case 2:
		goto aD
	default:
	}
	switch aH + -1 {
	case 0:
		goto aE
	default:
		goto z
	case 2:
		goto aF
	}
b:
	al = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if al == 0 {
		goto o
	}
	bj = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bj {
		goto o
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = bk
	if bk != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
o:
	bl = *(*int32)(unsafe.Add(a, uint32(d)))
	if bl < 1073741824 {
		goto aA
	}
	goto n
aq:
	if P == 0 {
		goto b
	}
	bh = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bh {
		goto b
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bi
	if bi != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ak + 30276
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ak + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ak + 21592
	d6 = m.G15
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = m.Env.PyErr_Format(m, d7, ak+102398, b+48)
	a = m.M
	goto b
x:
	if l2 != 2 {
		goto y
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	bf = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bf {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bf + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bg {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bg + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aj
	e = ai
	aG = aj
	goto ar
aE:
	eg = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[58])))
	ei = m.T0[D].(func(*base.Module, int32, int32) int32)(m, d, eh)
	a = m.M
	f = ei
	goto c
aF:
	ed = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[58])))
	ef = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, d, ee, 0)
	a = m.M
	f = ef
	goto c
aD:
	aI = 0
	ec = m.T0[D].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, aI, aI, aI)
	a = m.M
	f = ec
	goto c
aC:
	bm = 0
	eb = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, d, bm, bm)
	a = m.M
	f = eb
	goto c
aB:
	ea = m.T0[D].(func(*base.Module, int32, int32) int32)(m, d, 0)
	a = m.M
	f = ea
	goto c
D:
	dL = 0
	q = dL
	r = k
	s = dK
	t = dL
	goto a
E:
	dJ = 0
	q = dJ
	r = k
	s = 288
	t = dJ
	goto a
p:
	q = ba
	r = k
	s = 290
	t = 0
	goto a
g:
	dI = m.G1
	Fn8113(m, dI+30206, az, dI+2298)
	a = m.M
	K = 0
	L = ay
	N = k
	O = aA
	goto B
q:
	ay = a7
	az = a8
	aA = a9
	goto g
F:
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
	a7 = dF
	a8 = dG
	a9 = dH
	goto q
e:
	dB = *(*int32)(unsafe.Add(a, uint32(B)))
	if dB <= 1073741823 {
		goto aI
	}
	dC = 0
	ay = dC
	az = C
	aA = dC
	goto g
G:
	if ad == 0 {
		a7 = ae
		a8 = af
		a9 = ag
		goto q
	}
	dz = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dz {
		a7 = ae
		a8 = af
		a9 = ag
		goto q
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dA
	if dA != 0 {
		ay = ae
		az = af
		aA = ag
		goto g
	}
	dE = ad
	dF = ae
	dG = af
	dH = ag
	goto F
h:
	dv = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dv {
		goto H
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dw
	if dw != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
H:
	if A == 0 {
		goto r
	}
	dx = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dx {
		goto r
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dy
	if dy != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
r:
	ad = au
	ae = at
	af = av
	ag = aw
	goto G
I:
	if a3 != 0 {
		goto aJ
	}
	ad = a4
	ae = a5
	af = a6
	ag = a2
	goto G
J:
	dq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dq {
		goto K
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dr
	if dr != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
K:
	fu = Fn8344(m)
	a = m.M
	if fu != 0 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dp
	ds = m.G1
	if x != 0 {
		goto aL
	}
	dt = 21592
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ds + dt
	fv = m.G35
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	fx = m.Env.PyErr_Format(m, fw, ds+44210, b+32)
	a = m.M
aK:
	du = 0
	a2 = du
	a3 = x
	a4 = 0
	a5 = du
	a6 = 290
	goto I
L:
	q = h
	r = k
	s = do
	t = p
	goto a
M:
	c2 = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[59])))
	aZ = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[60])))
	fn = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, fm, aZ, fn)
	a = m.M
	if ac == 0 {
		goto aN
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < c3 {
		o = ac
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = c3 + 1
	o = ac
N:
	fr = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fs = m.G28
	if fr == fs {
		goto aO
	}
	I = o
	y = 0
	da = -2147483648
	db = b + 84
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	dc = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ft
	z = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[62])))
	if z == 0 {
		dm = I
		dn = y
		goto aQ
	}
	dd = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dd {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = dd + 1
aR:
	de = m.Env.PyObject_Vectorcall(m, I, db, da, z)
	a = m.M
	if y == 0 {
		goto s
	}
	df = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < df {
		goto s
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dg
	if dg != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
s:
	dh = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dh {
		goto O
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = di
	if di != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
O:
	dj = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dj {
		goto P
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dk
	if dk != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
P:
	if de != 0 {
		goto aS
	}
	dl = 0
	dm = dl
	dn = dl
aQ:
	a2 = p
	a3 = dm
	a4 = dn
	a5 = h
	a6 = 292
	goto I
Q:
	do = 291
	goto L
R:
	if c0 == 0 {
		goto M
	}
	fk = m.G44
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	c1 = 0
	Fn8148(m, fl, c1, c1)
	a = m.M
	goto Q
av:
	cZ = m.G1
	Fn8113(m, cZ+30206, 284, cZ+2298)
	a = m.M
	u = 0
	goto d
aw:
	if 1073741823 < am {
		goto S
	}
	cX = am + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cX
	if cX != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
S:
	cY = m.G1
	Fn8113(m, cY+30206, 284, cY+2298)
	a = m.M
	u = 0
	goto d
ax:
	et = m.Env.PyObject_GetAttr(m, e, bv)
	a = m.M
	i = et
	goto ay
az:
	by = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < by {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = by + 1
aT:
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aK
	eu = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	E = m.Env.PyObject_VectorcallMethod(m, ev, b+80, int32(-2147483647), aK)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bz {
		goto t
	}
	aL = bz + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aL
	if aL != 0 {
		bB = aL
		goto aU
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bA {
		goto t
	}
	bB = bA
aU:
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bC
	if bC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	aM = 0
	if E == aM {
		q = aK
		r = aM
		s = bx
		t = aM
		goto a
	}
	k = m.Env.PySet_New(m, E)
	a = m.M
	if k != 0 {
		goto aV
	}
	cd = E
	ce = 285
	cf = 0
aW:
	aS = 0
	J = cd
	at = aS
	au = aS
	A = aS
	av = ce
	aw = cf
	goto h
aX:
	eV = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[57])))
	eW = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(eW)+72))
	if ch == 0 {
		goto aY
	}
	eX = m.T0[ch].(func(*base.Module, int32, int32) int32)(m, e, cg)
	a = m.M
	G = eX
aZ:
	if G != 0 {
		goto a0
	}
	ci = 0
	J = j
	at = ci
	au = ci
	A = w
	av = cb
	aw = cc
	goto h
aV:
	bD = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bD {
		goto T
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bE
	if bE != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
T:
	ew = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[64])))
	ex = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(ex)+72))
	if bG == 0 {
		goto a1
	}
	ey = m.T0[bG].(func(*base.Module, int32, int32) int32)(m, e, bF)
	a = m.M
	v = ey
a2:
	if v != 0 {
		goto a3
	}
	bH = 0
	q = bH
	r = k
	s = 287
	t = bH
	goto a
a1:
	ez = m.Env.PyObject_GetAttr(m, e, bF)
	a = m.M
	v = ez
	goto a2
a3:
	bI = Fn8363(m, aG, v)
	a = m.M
	if !(0 <= bI) {
		B = v
		C = 287
		goto e
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bJ {
		goto U
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bK
	if bK != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
U:
	if bI != 0 {
		goto a4
	}
	bL = 287
	l = m.Env.PyObject_RichCompare(m, R, k, int32(3))
	a = m.M
	if l == 0 {
		dK = bL
		goto D
	}
	eA = m.G23
	if l == eA {
		goto V
	}
	eB = m.G24
	if l == eB {
		goto V
	}
	eC = m.G5
	if l != eC {
		goto a5
	}
V:
	eD = m.G23
	aN = base.B2i32(l == eD)
a6:
	bM = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bM {
		goto W
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bN
	if bN != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
W:
	an = 0
	if aN < an {
		ap = an
		aq = bL
		goto u
	}
	if aN == 0 {
		goto a7
	}
a4:
	bO = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[59])))
	aO = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[65])))
	eG = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, eF, aO, eG)
	a = m.M
	if S == 0 {
		goto a8
	}
	bP = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bP {
		n = S
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bP + 1
	n = S
X:
	eK = *(*int32)(unsafe.Add(a, uint32(n)+4))
	eL = m.G28
	if eK == eL {
		goto a9
	}
	bW = b + 84
	F = 0
	T = n
	bX = -2147483646
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	bY = 0
	U = Fn8111(m, T, bW, bX, bY)
	a = m.M
	if F == bY {
		goto v
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bZ {
		goto v
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = b0
	if b0 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
v:
	b1 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b1 {
		goto Y
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b2
	if b2 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
Y:
	ao = 288
	if U == 0 {
		dK = ao
		goto D
	}
	V = 0
	Fn8148(m, U, V, V)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b3 {
		ap = V
		aq = ao
		goto u
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = b4
	if b4 != 0 {
		ap = V
		aq = ao
		goto u
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	ap = V
	aq = ao
u:
	q = ap
	r = k
	s = aq
	t = 0
	goto a
a7:
	b5 = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[59])))
	aR = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[66])))
	eN = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, eM, aR, eN)
	a = m.M
	if W == 0 {
		goto bb
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b6 {
		j = W
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = b6 + 1
	j = W
Z:
	eR = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[67])))
	eS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(eS)+72))
	if ca == 0 {
		goto bc
	}
	eT = m.T0[ca].(func(*base.Module, int32, int32) int32)(m, e, b9)
	a = m.M
	w = eT
bd:
	cb = 290
	cc = 0
	if w != 0 {
		goto aX
	}
	cd = j
	ce = cb
	cf = cc
	goto aW
a5:
	eE = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	aN = eE
	goto a6
a8:
	bQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bQ == 0 {
		goto be
	}
	eH = m.G17
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = m.Env.PyErr_GivenExceptionMatches(m, bQ, eI)
	a = m.M
	if eJ == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
be:
	bR = Fn8120(m, aO)
	a = m.M
	if bR == 0 {
		goto E
	}
	n = bR
	goto X
a9:
	aP = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bS {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bS + 1
bf:
	bT = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bT {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bT + 1
bg:
	bU = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bU {
		goto aa
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bV
	if bV != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aa:
	bW = b + 80
	F = aQ
	T = aP
	bX = 3
	goto ba
bb:
	b7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b7 == 0 {
		goto bh
	}
	eO = m.G17
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = m.Env.PyErr_GivenExceptionMatches(m, b7, eP)
	a = m.M
	if eQ == 0 {
		ba = an
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bh:
	b8 = Fn8120(m, aR)
	a = m.M
	if b8 == 0 {
		ba = an
		goto p
	}
	j = b8
	goto Z
bc:
	eU = m.Env.PyObject_GetAttr(m, e, b9)
	a = m.M
	w = eU
	goto bd
aY:
	eY = m.Env.PyObject_GetAttr(m, e, cg)
	a = m.M
	G = eY
	goto aZ
a0:
	eZ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	e0 = m.G28
	if eZ == e0 {
		goto bi
	}
	X = j
	cn = b + 80 | 4
	H = 0
	co = -2147483645
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H
	cp = 0
	c = Fn8111(m, X, cn, co, cp)
	a = m.M
	if H == cp {
		goto w
	}
	cq = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cq {
		goto w
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cr
	if cr != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
w:
	cs = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cs {
		goto ab
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ct
	if ct != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ab:
	cu = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cu {
		goto ac
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cv
	if cv != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ac:
	cw = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cw {
		goto ad
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cx
	if cx != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ad:
	if c != 0 {
		goto bk
	}
	ba = 0
	goto p
bi:
	aT = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < cj {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = cj + 1
bl:
	ck = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ck {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = ck + 1
bm:
	cl = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cl {
		goto ae
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cm
	if cm != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ae:
	X = aT
	cn = b + 80
	H = aU
	co = 4
	goto bj
bk:
	cy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e1 = m.G29
	if cy == e1 {
		goto bn
	}
	e2 = m.G12
	if cy != e2 {
		goto bo
	}
	cz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cz != 2 {
		Y = cz
		goto af
	}
	cA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cB {
		cC = cA
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = cB + 1
	e3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cC = e3
bp:
	aV = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(aV)))
	if cD <= 1073741823 {
		cK = ar
		cL = cD
		aX = aV
		goto ag
	}
	Z = ar
	aa = aV
ah:
	cM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cM {
		p = Z
		h = aa
		goto i
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cN
	if cN == 0 {
		cT = Z
		cU = c
		cV = aa
		goto ai
	}
	p = Z
	h = aa
i:
	fe = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[68])))
	if ff == 0 {
		goto M
	}
	fg = m.G23
	if h == fg {
		goto aj
	}
	fh = m.G24
	if h == fh {
		goto aj
	}
	fi = m.G5
	if h != fi {
		goto bq
	}
aj:
	fj = m.G23
	c0 = base.B2i32(h == fj)
	goto R
ai:
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
	p = cT
	h = cV
	goto i
bo:
	g = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if g != 0 {
		goto br
	}
	B = c
	C = 290
	goto e
ag:
	*(*int32)(unsafe.Add(a, uint32(aX))) = cL + 1
	Z = cK
	aa = aX
	goto ah
bs:
	as = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cI = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cI {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = cI + 1
bt:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cJ = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741824 <= cJ {
		Z = as
		aa = aW
		goto ah
	}
	cK = as
	cL = cJ
	aX = aW
	goto ag
af:
	if Y < 3 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	e4 = m.G1
	e5 = m.G35
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = m.Env.PyErr_Format(m, e6, e4+102482, b)
	a = m.M
	B = c
	C = 290
	goto e
bn:
	cE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cE == 2 {
		goto bs
	}
	Y = cE
	goto af
bu:
	cF = 290
	if Y < 0 {
		B = c
		C = cF
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Y
	cG = m.G1
	if Y == 1 {
		goto bv
	}
	cH = 21592
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cG + cH
	e8 = m.G35
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	fa = m.Env.PyErr_Format(m, e9, cG+44210, b+16)
	a = m.M
	B = c
	C = cF
	goto e
bv:
	cH = 102944
	goto bw
br:
	cO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cO {
		goto ak
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cP
	if cP != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ak:
	fb = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(fb)+112))
	x = m.T0[aY].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if x == 0 {
		dp = 0
		goto J
	}
	ab = m.T0[aY].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if ab == 0 {
		dp = 1
		goto J
	}
	cQ = 0
	fc = m.T0[aY].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	fd = Fn8343(m, fc, 2)
	a = m.M
	if !(cQ <= fd) {
		J = x
		at = 0
		au = ab
		A = g
		av = 290
		aw = cQ
		goto h
	}
	cR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cR {
		p = x
		h = ab
		goto i
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cS
	if cS != 0 {
		p = x
		h = ab
		goto i
	}
	cT = x
	cU = g
	cV = ab
	goto ai
bq:
	cW = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= cW {
		c0 = cW
		goto R
	}
	goto Q
al:
	do = 292
	goto L
aN:
	c4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c4 == 0 {
		goto bx
	}
	fo = m.G17
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	fq = m.Env.PyErr_GivenExceptionMatches(m, c4, fp)
	a = m.M
	if fq == 0 {
		goto al
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bx:
	c5 = Fn8120(m, aZ)
	a = m.M
	if c5 == 0 {
		goto al
	}
	o = c5
	goto N
aO:
	a0 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	c6 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < c6 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = c6 + 1
by:
	c7 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < c7 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = c7 + 1
bz:
	c8 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c8 {
		goto am
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c9
	if c9 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
am:
	I = a0
	y = a1
	da = 1
	db = b + 80
	goto aP
aS:
	K = de
	L = h
	N = k
	O = p
	goto B
aL:
	dt = 102944
	goto aM
aJ:
	J = a3
	at = a5
	au = a4
	A = 0
	av = a6
	aw = a2
	goto h
aI:
	dD = dB + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dD
	ax = 0
	if dD != 0 {
		ay = ax
		az = C
		aA = ax
		goto g
	}
	dE = B
	dF = ax
	dG = C
	dH = ax
	goto F
}
func Fn8382(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d1, b, d, bb, aD, aE, bc, aF, bd, be, d2, d3, P, d4, ai, bf int32
	var aj, bg, e, aG, d5, D, ak, d6, d7, d8, bh, bi, al, bj, bk, bl int32
	var d9, aH, ea, bm, eb, aI, ec, ed, ee, ef, eg, eh, ei, bn, bo, ej int32
	var Q, ek, bp, bq, el, em, en, eo, br, bs, ep, bt, f, R, am, bu int32
	var eq, bv, er, bw, es, et, i, bx, aJ, by, aK, eu, ev, E, bz, aL int32
	var bA, bB, bC, aM, k, bD, bE, ew, bF, ex, bG, ey, ez, v, bH, bI int32
	var bJ, bK, bL, l, eA, eB, eC, eD, eE, aN, bM, bN, an, bO, eF, aO int32
	var eG, S, bP, bQ, eH, eI, eJ, bR, n, eK, eL, aP, aQ, bS, bT, bU int32
	var bV, bW, F, T, bX, bY, U, bZ, b0, b1, b2, ao, V, b3, b4, ap int32
	var aq, b5, eM, aR, eN, W, b6, b7, eO, eP, eQ, b8, j, eR, b9, eS int32
	var ca, eT, eU, w, cb, cc, cd, ce, cf, aS, eV, cg, eW, ch, eX, eY int32
	var G, ci, eZ, e0, aT, aU, cj, ck, cl, cm, X, cn, H, co, cp, c int32
	var cq, cr, cs, ct, cu, cv, cw, cx, cy, e1, e2, cz, cA, ar, cB, e3 int32
	var cC, aV, cD, cE, Y, e4, e5, e6, e7, cF, cG, cH, e8, e9, fa, as int32
	var cI, aW, cJ, cK, cL, aX, Z, aa, cM, cN, g, cO, cP, fb, aY, x int32
	var ab, cQ, fc, fd, cR, cS, cT, cU, cV, p, h, fe, ff, fg, fh, fi int32
	var fj, cW, cX, cY, cZ, c0, fk, fl, c1, c2, fm, aZ, fn, ac, c3, c4 int32
	var fo, fp, fq, c5, o, fr, fs, a0, a1, c6, c7, c8, c9, I, y, da int32
	var db, dc, ft, z, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do int32
	var dp, dq, dr, fu, ds, dt, fv, fw, fx, du, a2, a3, a4, a5, a6, J int32
	var at, au, A, av, aw, dv, dw, dx, dy, ad, ae, af, ag, dz, dA, B int32
	var C, dB, dC, dD, ax, dE, dF, dG, dH, a7, a8, a9, ay, az, aA, dI int32
	var ba, dJ, dK, dL, q, r, s, t, dM, K, L, N, O, dN, dO, dP int32
	var dQ, dR, dS, dT, dU, u, aB, dV, dW, aC, dX, dY, dZ, d0, ah int32
	_, _, _, _ = d8, e7, fa, fx
	d1 = m.G0
	b = d1 - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	d = m.Env.PyDict_New(m)
	a = m.M
	if d != 0 {
		goto an
	}
	ah = 0
f:
	m.G0 = b + 96
	return ah
an:
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bb
	if l3 == bb {
		goto x
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aD <= -1 {
		goto b
	}
	if aD == 0 {
		goto x
	}
	if l2 != 2 {
		goto y
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bc {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bc + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	bd = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bd {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bd + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aF
	be = 0
	d2 = m.G1
	d3 = Fn8310(m, l3, l1+l2<<2, b+80, d, b+72, be, aD, d2+30276, 1)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if d3 < be {
		goto aq
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	e = P
	aG = d4
ar:
	d5 = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[54])))
	if D != 0 {
		goto as
	}
z:
	ej = m.G0
	Q = ej - 16
	m.G0 = Q
	ek = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[56])))
	if bp != 0 {
		br = bp
		goto at
	}
	bq = 0
	el = m.G1
	em = Fn8368(m, el+931004)
	a = m.M
	if em < bq {
		bt = bq
		goto au
	}
	en = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[56])))
	br = eo
at:
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = d
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = bs
	ep = Fn8111(m, br, Q+12, -2147483647, bs)
	a = m.M
	bt = ep
au:
	m.G0 = Q + 16
	f = bt
c:
	if f == 0 {
		goto av
	}
	R = m.Env.PySet_New(m, f)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if R == 0 {
		goto aw
	}
	if 1073741823 < am {
		goto A
	}
	bu = am + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bu
	if bu != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	eq = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[57])))
	er = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(er)+72))
	if bw == 0 {
		goto ax
	}
	es = m.T0[bw].(func(*base.Module, int32, int32) int32)(m, e, bv)
	a = m.M
	i = es
ay:
	bx = 367
	if i != 0 {
		goto az
	}
	aJ = 0
	q = aJ
	r = aJ
	s = bx
	t = aJ
a:
	dM = m.G1
	Fn8113(m, dM+30119, s, dM+2298)
	a = m.M
	K = 0
	L = q
	N = r
	O = t
B:
	dN = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dN {
		goto C
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dO
	if dO != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
C:
	if N == 0 {
		goto j
	}
	dP = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dP {
		goto j
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dQ
	if dQ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
j:
	if O == 0 {
		goto k
	}
	dR = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dR {
		goto k
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dS
	if dS != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
k:
	if L == 0 {
		u = K
		goto d
	}
	dT = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dT {
		u = K
		goto d
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dU
	if dU != 0 {
		u = K
		goto d
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	u = K
d:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aB == 0 {
		goto l
	}
	dV = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dV {
		goto l
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dW
	if dW != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
l:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aC == 0 {
		goto m
	}
	dX = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dX {
		goto m
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dY
	if dY != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
m:
	dZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= dZ {
		ah = u
		goto f
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = d0
	if d0 != 0 {
		ah = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	ah = u
	goto f
n:
	bo = m.G1
	Fn8113(m, bo+30119, 365, bo+2298)
	a = m.M
	ah = 0
	goto f
aA:
	bn = bl + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bn
	if bn != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto n
as:
	d9 = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[55])))
	if aH == 4 {
		goto aB
	}
	switch aH + -128 {
	case 0:
		goto aC
	case 1:
		goto z
	case 2:
		goto aD
	default:
	}
	switch aH + -1 {
	case 0:
		goto aE
	default:
		goto z
	case 2:
		goto aF
	}
b:
	al = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if al == 0 {
		goto o
	}
	bj = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bj {
		goto o
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = bk
	if bk != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
o:
	bl = *(*int32)(unsafe.Add(a, uint32(d)))
	if bl < 1073741824 {
		goto aA
	}
	goto n
aq:
	if P == 0 {
		goto b
	}
	bh = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bh {
		goto b
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bi
	if bi != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ak + 30276
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ak + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ak + 21592
	d6 = m.G15
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = m.Env.PyErr_Format(m, d7, ak+102398, b+48)
	a = m.M
	goto b
x:
	if l2 != 2 {
		goto y
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	bf = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bf {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bf + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bg {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bg + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aj
	e = ai
	aG = aj
	goto ar
aE:
	eg = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[58])))
	ei = m.T0[D].(func(*base.Module, int32, int32) int32)(m, d, eh)
	a = m.M
	f = ei
	goto c
aF:
	ed = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[58])))
	ef = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, d, ee, 0)
	a = m.M
	f = ef
	goto c
aD:
	aI = 0
	ec = m.T0[D].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, aI, aI, aI)
	a = m.M
	f = ec
	goto c
aC:
	bm = 0
	eb = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, d, bm, bm)
	a = m.M
	f = eb
	goto c
aB:
	ea = m.T0[D].(func(*base.Module, int32, int32) int32)(m, d, 0)
	a = m.M
	f = ea
	goto c
D:
	dL = 0
	q = dL
	r = k
	s = dK
	t = dL
	goto a
E:
	dJ = 0
	q = dJ
	r = k
	s = 370
	t = dJ
	goto a
p:
	q = ba
	r = k
	s = 372
	t = 0
	goto a
g:
	dI = m.G1
	Fn8113(m, dI+30119, az, dI+2298)
	a = m.M
	K = 0
	L = ay
	N = k
	O = aA
	goto B
q:
	ay = a7
	az = a8
	aA = a9
	goto g
F:
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
	a7 = dF
	a8 = dG
	a9 = dH
	goto q
e:
	dB = *(*int32)(unsafe.Add(a, uint32(B)))
	if dB <= 1073741823 {
		goto aI
	}
	dC = 0
	ay = dC
	az = C
	aA = dC
	goto g
G:
	if ad == 0 {
		a7 = ae
		a8 = af
		a9 = ag
		goto q
	}
	dz = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dz {
		a7 = ae
		a8 = af
		a9 = ag
		goto q
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dA
	if dA != 0 {
		ay = ae
		az = af
		aA = ag
		goto g
	}
	dE = ad
	dF = ae
	dG = af
	dH = ag
	goto F
h:
	dv = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dv {
		goto H
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dw
	if dw != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
H:
	if A == 0 {
		goto r
	}
	dx = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dx {
		goto r
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dy
	if dy != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
r:
	ad = au
	ae = at
	af = av
	ag = aw
	goto G
I:
	if a3 != 0 {
		goto aJ
	}
	ad = a4
	ae = a5
	af = a6
	ag = a2
	goto G
J:
	dq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dq {
		goto K
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dr
	if dr != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
K:
	fu = Fn8344(m)
	a = m.M
	if fu != 0 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dp
	ds = m.G1
	if x != 0 {
		goto aL
	}
	dt = 21592
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ds + dt
	fv = m.G35
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	fx = m.Env.PyErr_Format(m, fw, ds+44210, b+32)
	a = m.M
aK:
	du = 0
	a2 = du
	a3 = x
	a4 = 0
	a5 = du
	a6 = 372
	goto I
L:
	q = h
	r = k
	s = do
	t = p
	goto a
M:
	c2 = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[59])))
	aZ = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[60])))
	fn = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, fm, aZ, fn)
	a = m.M
	if ac == 0 {
		goto aN
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < c3 {
		o = ac
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = c3 + 1
	o = ac
N:
	fr = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fs = m.G28
	if fr == fs {
		goto aO
	}
	I = o
	y = 0
	da = -2147483648
	db = b + 84
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	dc = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ft
	z = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[62])))
	if z == 0 {
		dm = I
		dn = y
		goto aQ
	}
	dd = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dd {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = dd + 1
aR:
	de = m.Env.PyObject_Vectorcall(m, I, db, da, z)
	a = m.M
	if y == 0 {
		goto s
	}
	df = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < df {
		goto s
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dg
	if dg != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
s:
	dh = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dh {
		goto O
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = di
	if di != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
O:
	dj = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dj {
		goto P
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dk
	if dk != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
P:
	if de != 0 {
		goto aS
	}
	dl = 0
	dm = dl
	dn = dl
aQ:
	a2 = p
	a3 = dm
	a4 = dn
	a5 = h
	a6 = 374
	goto I
Q:
	do = 373
	goto L
R:
	if c0 == 0 {
		goto M
	}
	fk = m.G44
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	c1 = 0
	Fn8148(m, fl, c1, c1)
	a = m.M
	goto Q
av:
	cZ = m.G1
	Fn8113(m, cZ+30119, 366, cZ+2298)
	a = m.M
	u = 0
	goto d
aw:
	if 1073741823 < am {
		goto S
	}
	cX = am + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cX
	if cX != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
S:
	cY = m.G1
	Fn8113(m, cY+30119, 366, cY+2298)
	a = m.M
	u = 0
	goto d
ax:
	et = m.Env.PyObject_GetAttr(m, e, bv)
	a = m.M
	i = et
	goto ay
az:
	by = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < by {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = by + 1
aT:
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aK
	eu = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	E = m.Env.PyObject_VectorcallMethod(m, ev, b+80, int32(-2147483647), aK)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bz {
		goto t
	}
	aL = bz + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aL
	if aL != 0 {
		bB = aL
		goto aU
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bA {
		goto t
	}
	bB = bA
aU:
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bC
	if bC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	aM = 0
	if E == aM {
		q = aK
		r = aM
		s = bx
		t = aM
		goto a
	}
	k = m.Env.PySet_New(m, E)
	a = m.M
	if k != 0 {
		goto aV
	}
	cd = E
	ce = 367
	cf = 0
aW:
	aS = 0
	J = cd
	at = aS
	au = aS
	A = aS
	av = ce
	aw = cf
	goto h
aX:
	eV = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[57])))
	eW = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(eW)+72))
	if ch == 0 {
		goto aY
	}
	eX = m.T0[ch].(func(*base.Module, int32, int32) int32)(m, e, cg)
	a = m.M
	G = eX
aZ:
	if G != 0 {
		goto a0
	}
	ci = 0
	J = j
	at = ci
	au = ci
	A = w
	av = cb
	aw = cc
	goto h
aV:
	bD = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bD {
		goto T
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bE
	if bE != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
T:
	ew = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[64])))
	ex = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(ex)+72))
	if bG == 0 {
		goto a1
	}
	ey = m.T0[bG].(func(*base.Module, int32, int32) int32)(m, e, bF)
	a = m.M
	v = ey
a2:
	if v != 0 {
		goto a3
	}
	bH = 0
	q = bH
	r = k
	s = 369
	t = bH
	goto a
a1:
	ez = m.Env.PyObject_GetAttr(m, e, bF)
	a = m.M
	v = ez
	goto a2
a3:
	bI = Fn8363(m, aG, v)
	a = m.M
	if !(0 <= bI) {
		B = v
		C = 369
		goto e
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bJ {
		goto U
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bK
	if bK != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
U:
	if bI != 0 {
		goto a4
	}
	bL = 369
	l = m.Env.PyObject_RichCompare(m, R, k, int32(3))
	a = m.M
	if l == 0 {
		dK = bL
		goto D
	}
	eA = m.G23
	if l == eA {
		goto V
	}
	eB = m.G24
	if l == eB {
		goto V
	}
	eC = m.G5
	if l != eC {
		goto a5
	}
V:
	eD = m.G23
	aN = base.B2i32(l == eD)
a6:
	bM = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bM {
		goto W
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bN
	if bN != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
W:
	an = 0
	if aN < an {
		ap = an
		aq = bL
		goto u
	}
	if aN == 0 {
		goto a7
	}
a4:
	bO = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[59])))
	aO = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[65])))
	eG = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, eF, aO, eG)
	a = m.M
	if S == 0 {
		goto a8
	}
	bP = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bP {
		n = S
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bP + 1
	n = S
X:
	eK = *(*int32)(unsafe.Add(a, uint32(n)+4))
	eL = m.G28
	if eK == eL {
		goto a9
	}
	bW = b + 84
	F = 0
	T = n
	bX = -2147483646
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	bY = 0
	U = Fn8111(m, T, bW, bX, bY)
	a = m.M
	if F == bY {
		goto v
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bZ {
		goto v
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = b0
	if b0 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
v:
	b1 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b1 {
		goto Y
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b2
	if b2 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
Y:
	ao = 370
	if U == 0 {
		dK = ao
		goto D
	}
	V = 0
	Fn8148(m, U, V, V)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b3 {
		ap = V
		aq = ao
		goto u
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = b4
	if b4 != 0 {
		ap = V
		aq = ao
		goto u
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	ap = V
	aq = ao
u:
	q = ap
	r = k
	s = aq
	t = 0
	goto a
a7:
	b5 = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[59])))
	aR = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[66])))
	eN = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, eM, aR, eN)
	a = m.M
	if W == 0 {
		goto bb
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b6 {
		j = W
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = b6 + 1
	j = W
Z:
	eR = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[67])))
	eS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(eS)+72))
	if ca == 0 {
		goto bc
	}
	eT = m.T0[ca].(func(*base.Module, int32, int32) int32)(m, e, b9)
	a = m.M
	w = eT
bd:
	cb = 372
	cc = 0
	if w != 0 {
		goto aX
	}
	cd = j
	ce = cb
	cf = cc
	goto aW
a5:
	eE = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	aN = eE
	goto a6
a8:
	bQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bQ == 0 {
		goto be
	}
	eH = m.G17
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = m.Env.PyErr_GivenExceptionMatches(m, bQ, eI)
	a = m.M
	if eJ == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
be:
	bR = Fn8120(m, aO)
	a = m.M
	if bR == 0 {
		goto E
	}
	n = bR
	goto X
a9:
	aP = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bS {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bS + 1
bf:
	bT = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bT {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bT + 1
bg:
	bU = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bU {
		goto aa
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bV
	if bV != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aa:
	bW = b + 80
	F = aQ
	T = aP
	bX = 3
	goto ba
bb:
	b7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b7 == 0 {
		goto bh
	}
	eO = m.G17
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = m.Env.PyErr_GivenExceptionMatches(m, b7, eP)
	a = m.M
	if eQ == 0 {
		ba = an
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bh:
	b8 = Fn8120(m, aR)
	a = m.M
	if b8 == 0 {
		ba = an
		goto p
	}
	j = b8
	goto Z
bc:
	eU = m.Env.PyObject_GetAttr(m, e, b9)
	a = m.M
	w = eU
	goto bd
aY:
	eY = m.Env.PyObject_GetAttr(m, e, cg)
	a = m.M
	G = eY
	goto aZ
a0:
	eZ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	e0 = m.G28
	if eZ == e0 {
		goto bi
	}
	X = j
	cn = b + 80 | 4
	H = 0
	co = -2147483645
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H
	cp = 0
	c = Fn8111(m, X, cn, co, cp)
	a = m.M
	if H == cp {
		goto w
	}
	cq = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cq {
		goto w
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cr
	if cr != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
w:
	cs = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cs {
		goto ab
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ct
	if ct != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ab:
	cu = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cu {
		goto ac
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cv
	if cv != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ac:
	cw = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cw {
		goto ad
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cx
	if cx != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ad:
	if c != 0 {
		goto bk
	}
	ba = 0
	goto p
bi:
	aT = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < cj {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = cj + 1
bl:
	ck = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ck {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = ck + 1
bm:
	cl = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cl {
		goto ae
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cm
	if cm != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ae:
	X = aT
	cn = b + 80
	H = aU
	co = 4
	goto bj
bk:
	cy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e1 = m.G29
	if cy == e1 {
		goto bn
	}
	e2 = m.G12
	if cy != e2 {
		goto bo
	}
	cz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cz != 2 {
		Y = cz
		goto af
	}
	cA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cB {
		cC = cA
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = cB + 1
	e3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cC = e3
bp:
	aV = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(aV)))
	if cD <= 1073741823 {
		cK = ar
		cL = cD
		aX = aV
		goto ag
	}
	Z = ar
	aa = aV
ah:
	cM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cM {
		p = Z
		h = aa
		goto i
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cN
	if cN == 0 {
		cT = Z
		cU = c
		cV = aa
		goto ai
	}
	p = Z
	h = aa
i:
	fe = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[68])))
	if ff == 0 {
		goto M
	}
	fg = m.G23
	if h == fg {
		goto aj
	}
	fh = m.G24
	if h == fh {
		goto aj
	}
	fi = m.G5
	if h != fi {
		goto bq
	}
aj:
	fj = m.G23
	c0 = base.B2i32(h == fj)
	goto R
ai:
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
	p = cT
	h = cV
	goto i
bo:
	g = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if g != 0 {
		goto br
	}
	B = c
	C = 372
	goto e
ag:
	*(*int32)(unsafe.Add(a, uint32(aX))) = cL + 1
	Z = cK
	aa = aX
	goto ah
bs:
	as = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cI = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cI {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = cI + 1
bt:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cJ = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741824 <= cJ {
		Z = as
		aa = aW
		goto ah
	}
	cK = as
	cL = cJ
	aX = aW
	goto ag
af:
	if Y < 3 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	e4 = m.G1
	e5 = m.G35
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = m.Env.PyErr_Format(m, e6, e4+102482, b)
	a = m.M
	B = c
	C = 372
	goto e
bn:
	cE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cE == 2 {
		goto bs
	}
	Y = cE
	goto af
bu:
	cF = 372
	if Y < 0 {
		B = c
		C = cF
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Y
	cG = m.G1
	if Y == 1 {
		goto bv
	}
	cH = 21592
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cG + cH
	e8 = m.G35
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	fa = m.Env.PyErr_Format(m, e9, cG+44210, b+16)
	a = m.M
	B = c
	C = cF
	goto e
bv:
	cH = 102944
	goto bw
br:
	cO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cO {
		goto ak
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cP
	if cP != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ak:
	fb = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(fb)+112))
	x = m.T0[aY].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if x == 0 {
		dp = 0
		goto J
	}
	ab = m.T0[aY].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if ab == 0 {
		dp = 1
		goto J
	}
	cQ = 0
	fc = m.T0[aY].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	fd = Fn8343(m, fc, 2)
	a = m.M
	if !(cQ <= fd) {
		J = x
		at = 0
		au = ab
		A = g
		av = 372
		aw = cQ
		goto h
	}
	cR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cR {
		p = x
		h = ab
		goto i
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cS
	if cS != 0 {
		p = x
		h = ab
		goto i
	}
	cT = x
	cU = g
	cV = ab
	goto ai
bq:
	cW = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= cW {
		c0 = cW
		goto R
	}
	goto Q
al:
	do = 374
	goto L
aN:
	c4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c4 == 0 {
		goto bx
	}
	fo = m.G17
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	fq = m.Env.PyErr_GivenExceptionMatches(m, c4, fp)
	a = m.M
	if fq == 0 {
		goto al
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bx:
	c5 = Fn8120(m, aZ)
	a = m.M
	if c5 == 0 {
		goto al
	}
	o = c5
	goto N
aO:
	a0 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	c6 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < c6 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = c6 + 1
by:
	c7 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < c7 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = c7 + 1
bz:
	c8 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c8 {
		goto am
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c9
	if c9 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
am:
	I = a0
	y = a1
	da = 1
	db = b + 80
	goto aP
aS:
	K = de
	L = h
	N = k
	O = p
	goto B
aL:
	dt = 102944
	goto aM
aJ:
	J = a3
	at = a5
	au = a4
	A = 0
	av = a6
	aw = a2
	goto h
aI:
	dD = dB + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dD
	ax = 0
	if dD != 0 {
		ay = ax
		az = C
		aA = ax
		goto g
	}
	dE = B
	dF = ax
	dG = C
	dH = ax
	goto F
}
func Fn9854(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bX, c, X, bY, J, K, Y, L, Z, N, bZ, b0, aa, b1, ab, b2 int32
	var ac, O, b3, D, b4, b5, b6, E, ad, ae, F, af, P, Q, ag, b7 int32
	var ah, b8, ai, r, d, aj, b9, ak, ca, R, cb, x, al, t, cc, am int32
	var an, ao, cd, ce, cf, G, ap, aq, ar, as, cg, ch, ci, cj, ck, at int32
	var g, cl, cm, S, T, au, av, aw, ax, y, u, ay, az, aA, aB, aC int32
	var aD, aE, aF, cn, co, aG, cp, aH, cq, b, cr, aI, cs, aJ, ct, cu int32
	var aK, cv, aL, cw, aM, cx, cy, k, cz, aN, cA, aO, cB, cC, aP, aQ int32
	var aR, cD, aS, cE, aT, cF, cG, l, cH, aU, cI, aV, cJ, cK, aW, aX int32
	var aY, cL, aZ, cM, a0, cN, cO, n, cP, a1, cQ, a2, cR, cS, a3, a4 int32
	var a5, cT, cU, cV, cW, a6, cX, a7, cY, cZ, o, c0, a8, c1, a9, c2 int32
	var c3, ba, bb, bc, c4, c5, c6, c7, bd, c8, be, c9, da, p, db, bf int32
	var dc, bg, dd, de, bh, bi, bj, df, dg, dh, di, bk, dj, bl, dk, dl int32
	var q, dm, bm, dn, bn, do, dp, bo, bp, bq, br, dq, U, dr, z, bs int32
	var bt, ds, dt, du, bu, h, dv, dw, V, W, bv, bw, bx, by, bz, A int32
	var v, bA, bB, s, bC, bD, bE, bF, dx, bG, dy, bH, dz, dA, bI, bJ int32
	var bK, bL, bM, bN, i, j, bO, bP, e, f, bQ, w, B, bR, bS, H int32
	var bT, bU, I, bV, bW, C int32
	var dB int64
	_, _, _ = b6, cc, cf
	bX = m.G0
	c = bX - 80
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 0
	X = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = bY
	dB = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = dB
	if l3 == 0 {
		goto p
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto i
	}
	if J == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = t + 78734
	cc = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto J
	}
	am = t + 4913
K:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = am
	if l2 < 1 {
		goto L
	}
	an = 2
M:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = an
	if l2 < 1 {
		goto N
	}
	ao = t + 21592
O:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ao
	cd = m.G15
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_Format(m, ce, t+102398, c)
	a = m.M
c:
	G = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if G == 0 {
		goto j
	}
	ap = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ap {
		goto j
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aq
	if aq != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
j:
	ar = m.G1
	Fn9710(m, ar+75738, 284, ar+2355)
	a = m.M
	C = 0
d:
	m.G0 = c + 80
	return C
k:
	bR = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bR {
		goto s
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bS
	if bS != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
s:
	H = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if H == 0 {
		goto l
	}
	bT = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bT {
		goto l
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bU
	if bU != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
l:
	I = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if I == 0 {
		C = w
		goto d
	}
	bV = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bV {
		C = w
		goto d
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bW
	if bW != 0 {
		C = w
		goto d
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	C = w
	goto d
a:
	bQ = m.G1
	Fn9710(m, bQ+75738, f, bQ+2355)
	a = m.M
	w = 0
	B = e
	goto k
t:
	cr = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[72])))
	cs = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(cs)+76))
	if aJ == 0 {
		goto P
	}
	ct = m.T0[aJ].(func(*base.Module, int32, int32, int32) int32)(m, d, aI, b)
	a = m.M
	aK = ct
Q:
	if 0 <= aK {
		goto R
	}
	e = b
	f = 287
	goto a
m:
	cl = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cm = m.G28
	if cl == cm {
		goto S
	}
	y = g
	u = 0
	ay = c + 60
	az = -2147483648
T:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aA
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = u
	aB = Fn9722(m, y, ay, az)
	a = m.M
	if u == aA {
		goto n
	}
	aC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aC {
		goto n
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aD
	if aD != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
n:
	aE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aE {
		goto u
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aF
	if aF != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
u:
	cn = m.G5
	if aB != 0 {
		goto U
	}
	e = cn
	f = 286
	goto a
V:
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as == 0 {
		goto v
	}
	cg = m.G17
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.G5
	cj = m.Env.PyErr_GivenExceptionMatches(m, as, ch)
	a = m.M
	if cj != 0 {
		goto W
	}
	e = ci
	f = 286
	goto a
e:
	d = *(*int32)(unsafe.Add(a, uint32(c)+72))
	aj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aj {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aj + 1
X:
	b9 = m.G5
	if r != b9 {
		b = r
		goto t
	}
	ak = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[78])))
	R = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[79])))
	cb = *(*int32)(unsafe.Add(a, uint32(R)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, ca, R, cb)
	a = m.M
	if x == 0 {
		goto V
	}
	al = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < al {
		g = x
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = al + 1
	g = x
	goto m
p:
	switch l2 + -1 {
	case 0:
		P = 0
		goto w
	case 1:
		goto Y
	default:
		goto I
	}
i:
	E = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if E == 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ad {
		goto c
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ae
	if ae != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto c
q:
	N = 0
	bZ = m.G1
	b0 = Fn9802(m, l3, l1+l2<<2, c+56, N, c+72, l2, J, bZ+78734, N)
	a = m.M
	if b0 < N {
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if aa != 0 {
		O = aa
		goto Z
	}
	b1 = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < ab {
		goto aa
	}
	b2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b2))) = ab + 1
aa:
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = ac
	O = ac
Z:
	if l2 != 0 {
		r = O
		goto e
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if b3 != 0 {
		r = O
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = D + 78734
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = D + 5666
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = D + 102944
	b4 = m.G15
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_Format(m, b5, D+102398, c+32)
	a = m.M
	goto i
r:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < Z {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = Z + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = L
	goto q
H:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < Y {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = Y + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = K
	goto r
w:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ag {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ag + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = Q
	if P != 0 {
		r = P
		goto e
	}
	b7 = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < ah {
		goto ae
	}
	b8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b8))) = ah + 1
ae:
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = ai
	r = ai
	goto e
Y:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < af {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = af + 1
af:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = F
	P = F
	goto w
J:
	am = t + 5666
	goto K
L:
	an = 1
	goto M
N:
	ao = t + 102944
	goto O
v:
	ck = m.G5
	at = Fn9729(m, R)
	a = m.M
	if at != 0 {
		g = at
		goto m
	}
	e = ck
	f = 286
	goto a
W:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
S:
	S = *(*int32)(unsafe.Add(a, uint32(g)+8))
	T = *(*int32)(unsafe.Add(a, uint32(g)+12))
	au = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < au {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = au + 1
ag:
	av = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < av {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = av + 1
ah:
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aw {
		goto x
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ax
	if ax != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	y = S
	u = T
	ay = c + 56
	az = 1
	goto T
U:
	co = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < aG {
		goto y
	}
	cp = m.G5
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = aH
	if aH != 0 {
		goto y
	}
	cq = m.G5
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
y:
	b = aB
	goto t
P:
	cu = m.Env.PyObject_SetAttr(m, d, aI, b)
	a = m.M
	aK = cu
	goto Q
R:
	cv = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[73])))
	cw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(cw)+72))
	if aM == 0 {
		goto ai
	}
	cx = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, b, aL)
	a = m.M
	k = cx
aj:
	if k != 0 {
		goto ak
	}
	e = b
	f = 289
	goto a
ai:
	cy = m.Env.PyObject_GetAttr(m, b, aL)
	a = m.M
	k = cy
	goto aj
ak:
	cz = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[73])))
	cA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(cA)+76))
	if aO == 0 {
		goto al
	}
	cB = m.T0[aO].(func(*base.Module, int32, int32, int32) int32)(m, d, aN, k)
	a = m.M
	aP = cB
am:
	if 0 <= aP {
		goto an
	}
	i = k
	j = 289
b:
	bO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bO {
		e = b
		f = j
		goto a
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bP
	if bP != 0 {
		e = b
		f = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	e = b
	f = j
	goto a
al:
	cC = m.Env.PyObject_SetAttr(m, d, aN, k)
	a = m.M
	aP = cC
	goto am
an:
	aQ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aQ {
		goto z
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aR
	if aR != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
z:
	cD = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[74])))
	cE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(cE)+72))
	if aT == 0 {
		goto ao
	}
	cF = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, b, aS)
	a = m.M
	l = cF
ap:
	if l != 0 {
		goto aq
	}
	e = b
	f = 290
	goto a
ao:
	cG = m.Env.PyObject_GetAttr(m, b, aS)
	a = m.M
	l = cG
	goto ap
aq:
	cH = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[74])))
	cI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(cI)+76))
	if aV == 0 {
		goto ar
	}
	cJ = m.T0[aV].(func(*base.Module, int32, int32, int32) int32)(m, d, aU, l)
	a = m.M
	aW = cJ
as:
	if 0 <= aW {
		goto at
	}
	i = l
	j = 290
	goto b
ar:
	cK = m.Env.PyObject_SetAttr(m, d, aU, l)
	a = m.M
	aW = cK
	goto as
at:
	aX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aX {
		goto A
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aY
	if aY != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
A:
	cL = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[75])))
	cM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(cM)+72))
	if a0 == 0 {
		goto au
	}
	cN = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, b, aZ)
	a = m.M
	n = cN
av:
	if n != 0 {
		goto aw
	}
	e = b
	f = 291
	goto a
au:
	cO = m.Env.PyObject_GetAttr(m, b, aZ)
	a = m.M
	n = cO
	goto av
aw:
	cP = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[75])))
	cQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(cQ)+76))
	if a2 == 0 {
		goto ax
	}
	cR = m.T0[a2].(func(*base.Module, int32, int32, int32) int32)(m, d, a1, n)
	a = m.M
	a3 = cR
ay:
	if 0 <= a3 {
		goto az
	}
	i = n
	j = 291
	goto b
ax:
	cS = m.Env.PyObject_SetAttr(m, d, a1, n)
	a = m.M
	a3 = cS
	goto ay
az:
	a4 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a4 {
		goto B
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a5
	if a5 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
B:
	cT = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[76])))
	cV = m.Env.PyObject_HasAttrWithError(m, b, cU)
	a = m.M
	switch cV + 1 {
	case 0:
		e = b
		f = 295
		goto a
	case 1:
		goto f
	default:
	}
	cW = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[76])))
	cX = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(cX)+72))
	if a7 == 0 {
		goto aA
	}
	cY = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, b, a6)
	a = m.M
	o = cY
aB:
	if o != 0 {
		goto aC
	}
	e = b
	f = 296
	goto a
f:
	c4 = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[77])))
	c6 = m.Env.PyObject_HasAttrWithError(m, b, c5)
	a = m.M
	switch c6 + 1 {
	case 0:
		e = b
		f = 297
		goto a
	case 1:
		goto g
	default:
	}
	c7 = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[77])))
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	be = *(*int32)(unsafe.Add(a, uint32(c8)+72))
	if be == 0 {
		goto aD
	}
	c9 = m.T0[be].(func(*base.Module, int32, int32) int32)(m, b, bd)
	a = m.M
	p = c9
aE:
	if p != 0 {
		goto aF
	}
	e = b
	f = 298
	goto a
aA:
	cZ = m.Env.PyObject_GetAttr(m, b, a6)
	a = m.M
	o = cZ
	goto aB
aC:
	c0 = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[76])))
	c1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(c1)+76))
	if a9 == 0 {
		goto aG
	}
	c2 = m.T0[a9].(func(*base.Module, int32, int32, int32) int32)(m, d, a8, o)
	a = m.M
	ba = c2
aH:
	if 0 <= ba {
		goto aI
	}
	i = o
	j = 296
	goto b
aG:
	c3 = m.Env.PyObject_SetAttr(m, d, a8, o)
	a = m.M
	ba = c3
	goto aH
aI:
	bb = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bb {
		goto f
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bc
	if bc != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto f
g:
	df = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[80])))
	dh = m.Env.PyObject_HasAttrWithError(m, b, dg)
	a = m.M
	switch dh + 1 {
	case 0:
		e = b
		f = 299
		goto a
	case 1:
		goto h
	default:
	}
	di = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[80])))
	dj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(dj)+72))
	if bl == 0 {
		goto aJ
	}
	dk = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, b, bk)
	a = m.M
	q = dk
aK:
	if q != 0 {
		goto aL
	}
	e = b
	f = 300
	goto a
aD:
	da = m.Env.PyObject_GetAttr(m, b, bd)
	a = m.M
	p = da
	goto aE
aF:
	db = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[77])))
	dc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(dc)+76))
	if bg == 0 {
		goto aM
	}
	dd = m.T0[bg].(func(*base.Module, int32, int32, int32) int32)(m, d, bf, p)
	a = m.M
	bh = dd
aN:
	if 0 <= bh {
		goto aO
	}
	i = p
	j = 298
	goto b
aM:
	de = m.Env.PyObject_SetAttr(m, d, bf, p)
	a = m.M
	bh = de
	goto aN
aO:
	bi = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bi {
		goto g
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bj
	if bj != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto g
h:
	br = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[78])))
	U = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[81])))
	dr = *(*int32)(unsafe.Add(a, uint32(U)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, dq, U, dr)
	a = m.M
	if z == 0 {
		goto aP
	}
	bs = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bs {
		h = z
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bs + 1
	h = z
C:
	dv = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dw = m.G28
	if dv == dw {
		goto aQ
	}
	bz = c + 60
	A = h
	v = 0
	bA = -2147483648
aR:
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bB
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = v
	s = Fn9722(m, A, bz, bA)
	a = m.M
	if v == bB {
		goto o
	}
	bC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bC {
		goto o
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bD
	if bD != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
o:
	bE = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bE {
		goto D
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bF
	if bF != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
D:
	if s != 0 {
		goto aS
	}
	e = b
	f = 301
	goto a
aJ:
	dl = m.Env.PyObject_GetAttr(m, b, bk)
	a = m.M
	q = dl
	goto aK
aL:
	dm = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[80])))
	dn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(dn)+76))
	if bn == 0 {
		goto aT
	}
	do = m.T0[bn].(func(*base.Module, int32, int32, int32) int32)(m, d, bm, q)
	a = m.M
	bo = do
aU:
	if 0 <= bo {
		goto aV
	}
	i = q
	j = 300
	goto b
aT:
	dp = m.Env.PyObject_SetAttr(m, d, bm, q)
	a = m.M
	bo = dp
	goto aU
aV:
	bp = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bp {
		goto h
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bq
	if bq != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto h
aP:
	bt = m.Env.PyErr_Occurred(m)
	a = m.M
	if bt == 0 {
		goto E
	}
	ds = m.G17
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = m.Env.PyErr_GivenExceptionMatches(m, bt, dt)
	a = m.M
	if du != 0 {
		goto aW
	}
	e = b
	f = 301
	goto a
E:
	bu = Fn9729(m, U)
	a = m.M
	if bu != 0 {
		h = bu
		goto C
	}
	e = b
	f = 301
	goto a
aW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
aQ:
	V = *(*int32)(unsafe.Add(a, uint32(h)+8))
	W = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bv {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bv + 1
aX:
	bw = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bw {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bw + 1
aY:
	bx = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bx {
		goto F
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = by
	if by != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	bz = c + 56
	A = V
	v = W
	bA = 1
	goto aR
aS:
	dx = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[82])))
	dy = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(dy)+76))
	if bH == 0 {
		goto aZ
	}
	dz = m.T0[bH].(func(*base.Module, int32, int32, int32) int32)(m, d, bG, s)
	a = m.M
	bI = dz
a0:
	if 0 <= bI {
		goto a1
	}
	i = s
	j = 301
	goto b
aZ:
	dA = m.Env.PyObject_SetAttr(m, d, bG, s)
	a = m.M
	bI = dA
	goto a0
a1:
	bJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bJ {
		goto G
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bK
	if bK != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
G:
	bL = m.G5
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < bM {
		w = bL
		B = b
		goto k
	}
	bN = m.G5
	*(*int32)(unsafe.Add(a, uint32(bN))) = bM + 1
	w = bN
	B = b
	goto k
}
func Fn11117(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aL, dK, b, bf, aM, aN, bg, aO, bh, aP, bi, aQ, dL, dM, bj, dN int32
	var bk, dO, bl, ad, dP, aR, dQ, ae, bm, aS, aT, bn, aU, bo, dR, bp int32
	var dS, bq, R, dT, br, bs, dU, dV, dW, v, r, dX, aV, bt, af, bu int32
	var dY, bv, bw, S, dZ, d0, bx, by, bz, bA, bB, ag, d, bC, bD, ah int32
	var d1, aW, w, d2, bE, aX, bF, aY, bG, d3, I, J, K, d4, bH, d5 int32
	var bI, d6, d7, e, d8, bJ, d9, bK, ea, eb, g, bL, bM, bN, bO, bP int32
	var bQ, bR, bS, T, ec, ed, ee, ef, h, bT, aZ, bU, eg, a0, eh, U int32
	var bV, bW, ei, ej, ek, bX, a1, x, el, bY, em, bZ, en, eo, p, b0 int32
	var b1, b2, ep, eq, L, V, b3, b4, a2, a3, b5, b6, ai, aj, y, ak int32
	var b7, er, al, b8, b9, ca, cb, cc, c, cd, ce, es, a4, et, W, cf int32
	var cg, eu, ev, ew, ch, a5, s, ex, ey, N, X, ci, cj, a6, a7, ck int32
	var cl, am, an, t, z, cm, A, cn, co, cp, cq, a8, cr, ez, cs, eA int32
	var ct, eB, eC, cu, cv, cw, cx, cy, eD, cz, cA, eE, cB, eF, eG, cC int32
	var cD, eH, cE, eI, cF, eJ, eK, eL, eM, cG, cH, cI, cJ, eN, a9, eO int32
	var Y, cK, cL, eP, eQ, eR, cM, q, eS, eT, O, Z, cN, cO, ba, bb int32
	var cP, cQ, B, ao, ap, aq, cR, eU, ar, cS, cT, cU, cV, cW, cX, cY int32
	var as, at, bc, cZ, eV, eW, eX, bd, P, c0, eY, eZ, e0, u, c1, c2 int32
	var c3, c4, e1, e2, c5, e3, e4, e5, e6, c6, e7, e8, aa, c7, c8, au int32
	var ab, e9, c9, da, C, D, db, i, j, k, f, l, o, n, av, dc int32
	var dd, aw, de, df, ax, dg, dh, di, dj, dk, be, ay, az, aA, aB, aC int32
	var aD, dl, dm, Q, E, F, G, H, dn, do, dp, dq, dr, ds, dt, du int32
	var aE, dv, dw, aF, dx, dy, aG, dz, dA, dB, aH, fa, fb, fc, aI, dC int32
	var dD, aJ, dE, dF, aK, dG, dH, dI, ac int32
	var fd, fe, dJ int64
	_, _, _, _, _ = dT, dW, dZ, e6, fc
	aL = 0
	dK = m.G0
	b = dK - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	bf = m.G1
	fd = *(*int64)(unsafe.Add(a, uint32(bf)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(bf)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fe
	if l3 == aL {
		goto C
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aM < 0 {
		goto f
	}
	if aM == 0 {
		goto C
	}
	switch l2 {
	case 0:
		goto D
	case 1:
		goto E
	case 2:
		goto F
	case 3:
		goto V
	default:
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 72361
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R + 21592
	dT = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto X
	}
	br = R + 4913
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = br
	if l2 < 2 {
		goto Z
	}
	bs = 3
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bs
	dU = m.G15
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = m.Env.PyErr_Format(m, dV, R+102398, b)
	a = m.M
d:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aJ == 0 {
		goto g
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dE {
		goto g
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dF
	if dF != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
g:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aK == 0 {
		goto h
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dG {
		goto h
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dH
	if dH != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
h:
	dI = m.G1
	Fn10991(m, dI+72271, 46, dI+2375)
	a = m.M
	ac = 0
e:
	m.G0 = b + 128
	return ac
f:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aI == 0 {
		goto d
	}
	dC = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dC {
		goto d
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dD
	if dD != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	goto d
G:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = dB
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	aH = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aH + 72361
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aH + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aH + 21592
	fa = m.G15
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = m.Env.PyErr_Format(m, fb, aH+102398, b+48)
	a = m.M
	goto f
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+84))
	dX = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aV
	bt = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[85])))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[86])))
	if bu < 1 {
		goto H
	}
	dY = *(*int32)(unsafe.Add(a, uint32(af)+16))
	if dY != 16 {
		goto H
	}
	bv = m.G1
	bw = bu + -1
	*(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[86]))) = bw
	S = *(*int32)(unsafe.Add(a, uint32(bv+958852+bw<<2)+1608))
	dJ = 0
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = dJ
	*(*int64)(unsafe.Add(a, uint32(S))) = dJ
	dZ = m.Env.PyObject_Init(m, S, af)
	a = m.M
	m.Env.PyObject_GC_Track(m, S)
	a = m.M
	d = S
ab:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = v
	bC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bC {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bC + 1
ac:
	bD = b + 100
	ah = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	d1 = *(*int32)(unsafe.Add(a, uint32(ah)+92))
	aW = d1
ad:
	w = *(*int32)(unsafe.Add(a, uint32(aW)))
	if w == 0 {
		goto ae
	}
	d2 = m.G5
	if w != d2 {
		goto af
	}
ae:
	bE = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	if bE != 0 {
		aW = bE
		goto ad
	}
	aX = 0
	I = aX
	J = aX
	K = aX
ag:
	d4 = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[87])))
	d5 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(d5)+72))
	if bI == 0 {
		goto ah
	}
	d6 = m.T0[bI].(func(*base.Module, int32, int32) int32)(m, r, bH)
	a = m.M
	e = d6
ai:
	if e != 0 {
		goto aj
	}
	bc = 48
ak:
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cZ
	eV = m.G4
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	eX = Fn11119(m, ah, eW)
	a = m.M
	if eX != 0 {
		goto al
	}
	C = 0
	D = bc
b:
	Fn11121(m, ah, J, I, K)
	a = m.M
	db = 0
	i = d
	j = db
	k = cZ
	f = C
	l = e
	o = D
	n = db
a:
	av = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if av == 0 {
		goto i
	}
	dc = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dc {
		goto i
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dd
	if dd != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
i:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aw == 0 {
		goto j
	}
	de = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < de {
		goto j
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = df
	if df != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
j:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ax == 0 {
		goto k
	}
	dg = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dg {
		goto k
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dh
	if dh != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
k:
	if f == 0 {
		goto l
	}
	di = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < di {
		goto l
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dj
	if dj != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	dk = m.G1
	Fn10991(m, dk+72271, o, dk+2375)
	a = m.M
	be = 0
	if l == be {
		Q = i
		E = j
		F = k
		G = be
		H = n
		goto m
	}
	ay = i
	az = j
	aA = k
	aB = be
	aC = l
	aD = n
am:
	dl = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dl {
		Q = ay
		E = az
		F = aA
		G = aB
		H = aD
		goto m
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dm
	if dm != 0 {
		Q = ay
		E = az
		F = aA
		G = aB
		H = aD
		goto m
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	Q = ay
	E = az
	F = aA
	G = aB
	H = aD
m:
	if H == 0 {
		goto n
	}
	dn = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dn {
		goto n
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = do
	if do != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
n:
	if E == 0 {
		goto o
	}
	dp = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dp {
		goto o
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dq
	if dq != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
o:
	if F == 0 {
		goto p
	}
	dr = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dr {
		goto p
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ds
	if ds != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
p:
	dt = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dt {
		goto I
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = du
	if du != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
I:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aE == 0 {
		goto q
	}
	dv = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dv {
		goto q
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dw
	if dw != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
q:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aF == 0 {
		goto r
	}
	dx = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dx {
		goto r
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dy
	if dy != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
r:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aG == 0 {
		ac = G
		goto e
	}
	dz = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dz {
		ac = G
		goto e
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dA
	if dA != 0 {
		ac = G
		goto e
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	ac = G
	goto e
C:
	switch l2 + -2 {
	case 0:
		aS = aL
		goto J
	case 1:
		goto an
	default:
		goto W
	}
D:
	aQ = 0
	dL = m.G1
	dM = Fn11118(m, l3, l1+l2<<2, b+96, aQ, b+80, l2, aM, dL+72361, aQ)
	a = m.M
	if dM < aQ {
		goto f
	}
	bj = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bj != 0 {
		ad = bj
		goto ao
	}
	dN = m.G5
	bk = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < bk {
		goto ap
	}
	dO = m.G5
	*(*int32)(unsafe.Add(a, uint32(dO))) = bk + 1
ap:
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bl
	ad = bl
ao:
	if 1 < uint32(l2) {
		v = ad
		goto c
	}
	dP = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if dP == 0 {
		dB = l2
		goto G
	}
	aR = l2 + 1
	if aR == 2 {
		v = ad
		goto c
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(b+80+aR<<2)))
	if dQ == 0 {
		dB = aR
		goto G
	}
	v = ad
	goto c
E:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	bi = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bi {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bi + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aP
	goto D
F:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bh {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bh + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aO
	goto E
V:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bg {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bg + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aN
	goto F
J:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bn {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bn + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	bo = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bo {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bo + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aU
	if aS != 0 {
		v = aS
		goto c
	}
	dR = m.G5
	bp = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < bp {
		goto av
	}
	dS = m.G5
	*(*int32)(unsafe.Add(a, uint32(dS))) = bp + 1
av:
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bq
	v = bq
	goto c
an:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bm {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bm + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ae
	aS = ae
	goto J
X:
	br = R + 5666
	goto Y
Z:
	bs = 2
	goto aa
H:
	d0 = *(*int32)(unsafe.Add(a, uint32(af)+152))
	bx = m.T0[d0].(func(*base.Module, int32, int32) int32)(m, af, 0)
	a = m.M
	if bx != 0 {
		d = bx
		goto ab
	}
	by = m.G5
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < bz {
		bB = by
		goto ax
	}
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(bA))) = bz + 1
	bB = bA
ax:
	ag = 0
	i = bB
	j = ag
	k = ag
	f = 0
	l = ag
	o = 46
	n = ag
	goto a
af:
	bF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bF {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bF + 1
ay:
	aY = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bG {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bG + 1
az:
	d3 = m.Env.PyException_GetTraceback(m, w)
	a = m.M
	I = w
	J = aY
	K = d3
	goto ag
ah:
	d7 = m.Env.PyObject_GetAttr(m, r, bH)
	a = m.M
	e = d7
	goto ai
aj:
	d8 = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[88])))
	d9 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(d9)+72))
	if bK == 0 {
		goto aA
	}
	ea = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, r, bJ)
	a = m.M
	g = ea
aB:
	if g != 0 {
		goto aC
	}
	bc = 49
	goto ak
aA:
	eb = m.Env.PyObject_GetAttr(m, r, bJ)
	a = m.M
	g = eb
	goto aB
aC:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bL
	if J == bL {
		goto s
	}
	bM = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bM {
		goto s
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bN
	if bN != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
s:
	if I == 0 {
		goto t
	}
	bO = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bO {
		goto t
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bP
	if bP != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
t:
	if K == 0 {
		goto u
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bQ {
		goto u
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bR
	if bR != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
u:
	bS = 0
	T = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[89])))
	ed = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[90])))
	ee = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[91])))
	ef = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[92])))
	h = Fn10985(m, T+843360, bS, ec, d, ed, ee, ef)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h
	if h == 0 {
		bT = 0
		i = d
		j = bT
		k = bT
		f = bS
		l = e
		o = 53
		n = g
		goto a
	}
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aZ
	bU = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[91])))
	a0 = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[93])))
	eh = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, eg, a0, eh)
	a = m.M
	if U == aZ {
		goto aD
	}
	bV = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bV {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bV + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = U
	x = U
aF:
	el = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[94])))
	em = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(em)+72))
	if bZ == 0 {
		goto aG
	}
	en = m.T0[bZ].(func(*base.Module, int32, int32) int32)(m, x, bY)
	a = m.M
	p = en
aH:
	b0 = 61
	if p != 0 {
		goto aI
	}
	as = 0
	at = b0
v:
	i = d
	j = h
	k = 0
	f = as
	l = e
	o = at
	n = g
	goto a
aD:
	bW = m.Env.PyErr_Occurred(m)
	a = m.M
	if bW == 0 {
		goto K
	}
	ei = m.G17
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = m.Env.PyErr_GivenExceptionMatches(m, bW, ej)
	a = m.M
	if ek != 0 {
		goto aJ
	}
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bX
	as = bX
	at = 61
	goto v
K:
	a1 = Fn10994(m, a0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a1
	if a1 != 0 {
		x = a1
		goto aF
	}
	as = 0
	at = 61
	goto v
aJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto K
aG:
	eo = m.Env.PyObject_GetAttr(m, x, bY)
	a = m.M
	p = eo
	goto aH
aI:
	b1 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b1 {
		goto L
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b2
	if b2 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	ep = *(*int32)(unsafe.Add(a, uint32(p)+4))
	eq = m.G28
	if ep == eq {
		goto aK
	}
	ai = 0
	aj = b + 96 | 4
	y = p
	ak = -2147483645
w:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dX
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ai
	b7 = 0
	er = Fn10989(m, y, aj, ak, b7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = er
	al = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if al == b7 {
		goto x
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < b8 {
		goto x
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = b9
	if b9 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
x:
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cb {
		goto M
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cc
	if cc != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
M:
	c = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if c == 0 {
		as = ca
		at = b0
		goto v
	}
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cd
	ce = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[91])))
	a4 = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[93])))
	et = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, es, a4, et)
	a = m.M
	if W == cd {
		goto aL
	}
	cf = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cf {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = cf + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = W
	s = W
aN:
	ex = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ey = m.G28
	if ex == ey {
		goto aO
	}
	am = -2147483646
	an = bD
	t = 0
	z = s
y:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = t
	cm = 0
	A = Fn10989(m, z, an, am, cm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = A
	if t == cm {
		goto z
	}
	cn = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cn {
		goto z
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = co
	if co != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
z:
	cp = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cp {
		goto N
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cq
	if cq != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
N:
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a8
	cr = 62
	if A == a8 {
		i = d
		j = h
		k = c
		f = a8
		l = e
		o = cr
		n = g
		goto a
	}
	ez = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[95])))
	eA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(eA)+76))
	if ct == 0 {
		goto aP
	}
	eB = m.T0[ct].(func(*base.Module, int32, int32, int32) int32)(m, c, cs, A)
	a = m.M
	cu = eB
aQ:
	cv = 0
	if cu < cv {
		i = d
		j = h
		k = c
		f = cv
		l = e
		o = cr
		n = g
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cw {
		goto O
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cx
	if cx != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
O:
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cy
	eD = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[96])))
	cA = *(*int32)(unsafe.Add(a, uint32(r)+4))
	eE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(eE)+76))
	if cB == cy {
		goto aR
	}
	eF = m.T0[cB].(func(*base.Module, int32, int32, int32) int32)(m, c, cz, cA)
	a = m.M
	cC = eF
aS:
	cD = 0
	if cD <= cC {
		goto aT
	}
	i = d
	j = h
	k = c
	f = cD
	l = e
	o = 63
	n = g
	goto a
aK:
	L = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = L
	V = *(*int32)(unsafe.Add(a, uint32(p)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b3 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = b3 + 1
aU:
	b4 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b4 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = b4 + 1
aV:
	a2 = 4
	a3 = b + 96
	b5 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b5 {
		ai = L
		aj = a3
		y = V
		ak = a2
		goto w
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b6
	if b6 != 0 {
		ai = L
		aj = a3
		y = V
		ak = a2
		goto w
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	ai = L
	aj = a3
	y = V
	ak = a2
	goto w
aL:
	cg = m.Env.PyErr_Occurred(m)
	a = m.M
	if cg == 0 {
		goto P
	}
	eu = m.G17
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = m.Env.PyErr_GivenExceptionMatches(m, cg, ev)
	a = m.M
	if ew != 0 {
		goto aW
	}
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ch
	i = d
	j = h
	k = c
	f = ch
	l = e
	o = 62
	n = g
	goto a
P:
	a5 = Fn10994(m, a4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a5
	if a5 != 0 {
		s = a5
		goto aN
	}
	i = d
	j = h
	k = c
	f = 0
	l = e
	o = 62
	n = g
	goto a
aW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto P
aO:
	N = *(*int32)(unsafe.Add(a, uint32(s)+8))
	X = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ci {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ci + 1
aX:
	cj = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cj {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = cj + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = N
	a6 = 3
	a7 = b + 96
	ck = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ck {
		am = a6
		an = a7
		t = X
		z = N
		goto y
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cl
	if cl != 0 {
		am = a6
		an = a7
		t = X
		z = N
		goto y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	am = a6
	an = a7
	t = X
	z = N
	goto y
aP:
	eC = m.Env.PyObject_SetAttr(m, c, cs, A)
	a = m.M
	cu = eC
	goto aQ
aR:
	eG = m.Env.PyObject_SetAttr(m, c, cz, cA)
	a = m.M
	cC = eG
	goto aS
aT:
	eH = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[97])))
	eI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(eI)+76))
	if cF == 0 {
		goto aZ
	}
	eJ = m.G23
	eK = m.T0[cF].(func(*base.Module, int32, int32, int32) int32)(m, c, cE, eJ)
	a = m.M
	cG = eK
a0:
	cH = 0
	if cH <= cG {
		goto a1
	}
	i = d
	j = h
	k = c
	f = cH
	l = e
	o = 64
	n = g
	goto a
aZ:
	eL = m.G23
	eM = m.Env.PyObject_SetAttr(m, c, cE, eL)
	a = m.M
	cG = eM
	goto a0
a1:
	cI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cI
	cJ = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[91])))
	a9 = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[93])))
	eO = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, eN, a9, eO)
	a = m.M
	if Y == cI {
		goto a2
	}
	cK = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cK {
		q = Y
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cK + 1
	q = Y
Q:
	eS = *(*int32)(unsafe.Add(a, uint32(q)+4))
	eT = m.G28
	if eS == eT {
		goto a3
	}
	B = q
	ao = bD
	ap = 0
	aq = -2147483647
A:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ap
	cR = 0
	eU = Fn10989(m, B, ao, aq, cR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eU
	ar = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ar == cR {
		goto B
	}
	cS = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cS {
		goto B
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cT
	if cT != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
B:
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cV {
		goto R
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cW
	if cW != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
R:
	cX = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cX != 0 {
		goto a4
	}
	i = d
	j = h
	k = c
	f = cU
	l = e
	o = 65
	n = g
	goto a
S:
	i = d
	j = h
	k = c
	f = 0
	l = e
	o = 65
	n = g
	goto a
a2:
	cL = m.Env.PyErr_Occurred(m)
	a = m.M
	if cL == 0 {
		goto a5
	}
	eP = m.G17
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	eR = m.Env.PyErr_GivenExceptionMatches(m, cL, eQ)
	a = m.M
	if eR == 0 {
		goto S
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a5:
	cM = Fn10994(m, a9)
	a = m.M
	if cM == 0 {
		goto S
	}
	q = cM
	goto Q
a3:
	O = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = O
	Z = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cN {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = cN + 1
a6:
	cO = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cO {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = cO + 1
a7:
	ba = 2
	bb = b + 96
	cP = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cP {
		B = Z
		ao = bb
		ap = O
		aq = ba
		goto A
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cQ
	if cQ != 0 {
		B = Z
		ao = bb
		ap = O
		aq = ba
		goto A
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	B = Z
	ao = bb
	ap = O
	aq = ba
	goto A
a4:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cX
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	cY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cY {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cY + 1
a8:
	ay = d
	az = h
	aA = c
	aB = c
	aC = e
	aD = g
	goto am
al:
	bd = m.G1
	Fn10991(m, bd+72271, bc, bd+2375)
	a = m.M
	Fn11120(m, ah, b+124, b+120, b+116)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[98])))
	c0 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < c0 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = c0 + 1
a9:
	eY = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eY
	eZ = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = P
	u = m.Env.PyObject_VectorcallMethod(m, e0, b+96, int32(-2147483646), int32(0))
	a = m.M
	c1 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < c1 {
		goto T
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = c2
	if c2 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
T:
	c3 = 52
	if u == 0 {
		C = 0
		D = c3
		goto b
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	e1 = m.G11
	if c4 == e1 {
		goto ba
	}
	e2 = m.G5
	if u != e2 {
		c5 = m.G1
		e3 = *(*int32)(unsafe.Add(a, uint32(c4)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = c5 + 21735
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = e3
		e4 = m.G15
		e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
		e6 = m.Env.PyErr_Format(m, e5, c5+21363, b+32)
		a = m.M
		C = u
		D = c3
		goto b
	}
ba:
	c6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c6
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = u
	e7 = m.G15
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	aa = Fn10989(m, e8, b+100, -2147483647, c6)
	a = m.M
	c7 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c7 {
		goto U
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c8
	if c8 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
U:
	au = 51
	if aa == 0 {
		C = 0
		D = au
		goto b
	}
	ab = 0
	e9 = m.G5
	Fn11025(m, aa, ab, ab, e9)
	a = m.M
	c9 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < c9 {
		C = ab
		D = au
		goto b
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = da
	if da != 0 {
		C = ab
		D = au
		goto b
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	C = ab
	D = au
	goto b
}
func Fn11482(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, c5, c, as, Y, Z, at, aa, au, ab, av, c6, c7, aw, c8, I int32
	var ax, ac, ay, c9, J, az, ad, da, K, db, dc, dd, L, aA, aB, N int32
	var aC, aD, O, aE, ae, af, ag, aF, de, P, aG, ah, df, Q, aH, g int32
	var p, b, aI, dg, aJ, dh, aK, di, q, dj, aL, aM, aN, dk, dl, dm int32
	var R, aO, aP, S, aQ, aR, aS, dn, aT, aU, aV, do, ai, dp, w, aW int32
	var aX, dq, dr, ds, aY, i, dt, du, aj, ak, aZ, a0, a1, a2, a3, x int32
	var a4, r, d, a5, a6, a7, a8, a9, ba, dv, bb, dw, bc, dx, dy, bd int32
	var dz, be, dA, bf, dB, dC, bg, bh, s, dD, dE, bi, bj, bk, bl, dF int32
	var dG, bm, dH, dI, y, al, bn, bo, bp, bq, dJ, am, dK, z, br, bs int32
	var dL, dM, dN, bt, l, dO, bu, dP, bv, dQ, dR, bw, bx, by, dS, bz int32
	var dT, bA, dU, dV, dW, dX, bB, bC, bD, bE, dY, bF, dZ, d0, bG, bH int32
	var bI, bJ, d1, bK, d2, d3, bL, bM, d4, an, d5, A, bN, bO, d6, d7 int32
	var d8, bP, j, d9, bQ, ea, bR, eb, ec, h, bS, bT, ed, B, ee, ef int32
	var ao, eg, eh, ei, bU, k, ej, ek, el, em, en, ap, bV, bW, eo, C int32
	var bX, bY, ep, T, eq, U, er, bZ, es, et, b0, eu, b1, ev, ew, b2 int32
	var ex, ey, n, ez, b3, eA, b4, eB, eC, b5, b6, b7, eD, eE, o, eF int32
	var b8, eG, b9, eH, eI, ca, cb, cc, cd, ce, cf, eJ, cg, eK, eL, ch int32
	var ci, cj, ck, eM, cl, eN, eO, cm, cn, co, cp, eP, cq, eQ, eR, cr int32
	var cs, ct, cu, eS, cv, eT, eU, cw, cx, cy, cz, eV, cA, eW, eX, cB int32
	var cC, cD, cE, eY, cF, eZ, e0, cG, cH, cI, cJ, e1, cK, e2, e3, cL int32
	var e4, cM, e5, cN, e6, e7, e8, e9, cO, cP, cQ, cR, t, u, cS, cT int32
	var D, E, cU, cV, aq, ar, e, f, cW, F, v, cX, cY, V, cZ, c0 int32
	var W, c1, c2, X, c3, c4, G int32
	var fa, fb int64
	_, _, _ = dd, dj, dm
	H = 0
	c5 = m.G0
	c = c5 - 96
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = H
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = 0
	as = m.G1
	fa = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = fb
	if l3 == H {
		goto o
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Y < 0 {
		goto h
	}
	if Y == 0 {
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
		goto Q
	default:
	}
R:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = q + 78734
	dj = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto S
	}
	aL = q + 4913
T:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aL
	if l2 < 1 {
		goto U
	}
	aM = 3
V:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aM
	if l2 < 1 {
		goto W
	}
	aN = q + 21592
X:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aN
	dk = m.G15
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = m.Env.PyErr_Format(m, dl, q+102398, c)
	a = m.M
b:
	R = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if R == 0 {
		goto i
	}
	aO = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aO {
		goto i
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = aP
	if aP != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
i:
	S = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if S == 0 {
		goto j
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aQ {
		goto j
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = aR
	if aR != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
j:
	aS = m.G1
	Fn11252(m, aS+75527, 450, aS+2891)
	a = m.M
	G = 0
c:
	m.G0 = c + 96
	return G
s:
	aU = 0
	if aU <= aT {
		goto Y
	}
	e = g
	f = 451
a:
	cW = m.G1
	Fn11252(m, cW+75527, f, cW+2891)
	a = m.M
	F = e
	v = aU
t:
	cX = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cX {
		goto u
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cY
	if cY != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
u:
	V = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if V == 0 {
		goto k
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cZ {
		goto k
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = c0
	if c0 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
k:
	W = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if W == 0 {
		goto l
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < c1 {
		goto l
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = c2
	if c2 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
l:
	X = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if X == 0 {
		G = v
		goto c
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < c3 {
		G = v
		goto c
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = c4
	if c4 != 0 {
		G = v
		goto c
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	G = v
	goto c
Z:
	dn = m.Env.PyObject_SetAttr(m, b, aJ, g)
	a = m.M
	aT = dn
	goto s
d:
	b = *(*int32)(unsafe.Add(a, uint32(c)+80))
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aI {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aI + 1
aa:
	dg = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[104])))
	dh = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(dh)+76))
	if aK == 0 {
		goto Z
	}
	di = m.T0[aK].(func(*base.Module, int32, int32, int32) int32)(m, b, aJ, g)
	a = m.M
	aT = di
	goto s
o:
	switch l2 + -1 {
	case 0:
		ae = 0
		af = H
		goto v
	case 1:
		aD = H
		goto w
	case 2:
		goto ab
	default:
		goto R
	}
h:
	L = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if L == 0 {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aA {
		goto b
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = aB
	if aB != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	goto b
p:
	c6 = m.G1
	c7 = Fn11405(m, l3, l1+l2<<2, c+64, c+80, l2, Y, c6+78734)
	a = m.M
	if c7 < 0 {
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if aw != 0 {
		ac = aw
		goto ac
	}
	c8 = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[102])))
	ax = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ax {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ax + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = I
	ac = I
ac:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if ay != 0 {
		ad = ay
		goto ae
	}
	c9 = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[103])))
	az = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < az {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = az + 1
af:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = J
	ad = J
ae:
	if l2 != 0 {
		g = ac
		p = ad
		goto d
	}
	da = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if da != 0 {
		g = ac
		p = ad
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = K + 78734
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = K + 5666
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = K + 102944
	db = m.G15
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = m.Env.PyErr_Format(m, dc, K+102398, c+32)
	a = m.M
	goto h
q:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < av {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = av + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = ab
	goto p
r:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < au {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = au + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = aa
	goto q
Q:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	at = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < at {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = at + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = Z
	goto r
v:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aF {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aF + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = ag
	if ae != 0 {
		ah = ae
		goto ak
	}
	de = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[102])))
	aG = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aG {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aG + 1
al:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = P
	ah = P
ak:
	if af != 0 {
		g = ah
		p = af
		goto d
	}
	df = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[103])))
	aH = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aH {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aH + 1
am:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = Q
	g = ah
	p = Q
	goto d
w:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aE {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aE + 1
an:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = O
	ae = O
	af = aD
	goto v
ab:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aC {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aC + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = N
	aD = N
	goto w
S:
	aL = q + 5666
	goto T
U:
	aM = 1
	goto V
W:
	aN = q + 102944
	goto X
Y:
	aV = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[105])))
	ai = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[106])))
	dp = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, do, ai, dp)
	a = m.M
	if w == 0 {
		goto ap
	}
	aW = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aW {
		i = w
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aW + 1
	i = w
x:
	dt = *(*int32)(unsafe.Add(a, uint32(i)+4))
	du = m.G28
	if dt == du {
		goto aq
	}
	a3 = c + 68
	x = i
	a4 = -2147483647
	r = 0
ar:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = r
	d = Fn11261(m, x, a3, a4)
	a = m.M
	if r == 0 {
		goto m
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a5 {
		goto m
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a6
	if a6 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	a7 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a7 {
		goto y
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a8
	if a8 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
y:
	if d == 0 {
		goto n
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a9 {
		goto z
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ba
	if ba != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	dv = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[107])))
	dw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(dw)+76))
	if bc == 0 {
		goto as
	}
	dx = m.T0[bc].(func(*base.Module, int32, int32, int32) int32)(m, b, bb, d)
	a = m.M
	bd = dx
at:
	if 0 <= bd {
		goto au
	}
	e = d
	f = 457
	goto a
n:
	e = g
	f = 455
	goto a
ap:
	aX = m.Env.PyErr_Occurred(m)
	a = m.M
	if aX == 0 {
		goto av
	}
	dq = m.G17
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = m.Env.PyErr_GivenExceptionMatches(m, aX, dr)
	a = m.M
	if ds == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
av:
	aY = Fn11271(m, ai)
	a = m.M
	if aY == 0 {
		goto n
	}
	i = aY
	goto x
aq:
	aj = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aZ {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aZ + 1
aw:
	a0 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < a0 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = a0 + 1
ax:
	a1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a1 {
		goto A
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a2
	if a2 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
A:
	a3 = c + 64
	x = aj
	a4 = 2
	r = ak
	goto ar
as:
	dy = m.Env.PyObject_SetAttr(m, b, bb, d)
	a = m.M
	bd = dy
	goto at
au:
	dz = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[108])))
	dA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(dA)+76))
	if bf == 0 {
		goto ay
	}
	dB = m.T0[bf].(func(*base.Module, int32, int32, int32) int32)(m, b, be, p)
	a = m.M
	bg = dB
az:
	if 0 <= bg {
		goto aA
	}
	e = d
	f = 458
	goto a
ay:
	dC = m.Env.PyObject_SetAttr(m, b, be, p)
	a = m.M
	bg = dC
	goto az
aA:
	bh = 0
	s = Fn11442(m, p, bh, bh)
	a = m.M
	if s == 0 {
		e = d
		f = 460
		goto a
	}
	dD = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[109])))
	bi = Fn11458(m, s, dE)
	a = m.M
	if 0 <= bi {
		goto aB
	}
	D = s
	E = 460
B:
	cU = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cU {
		e = d
		f = E
		goto a
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cV
	if cV != 0 {
		e = d
		f = E
		goto a
	}
	aq = D
	ar = E
C:
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	e = d
	f = ar
	goto a
aB:
	bj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bj {
		goto D
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bk
	if bk != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
D:
	if bi == 0 {
		goto aC
	}
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = bl
	dF = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = dG
	bm = 461
	dH = m.G35
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	y = Fn11261(m, dI, c+68, -2147483647)
	a = m.M
	if y == bl {
		e = d
		f = bm
		goto a
	}
	al = 0
	Fn11302(m, y, al, al, al)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bn {
		e = d
		f = bm
		goto a
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bo
	bp = 461
	if bo != 0 {
		e = d
		f = bp
		goto a
	}
	aq = y
	ar = bp
	goto C
aC:
	bq = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[105])))
	am = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[111])))
	dK = *(*int32)(unsafe.Add(a, uint32(am)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, dJ, am, dK)
	a = m.M
	if z == 0 {
		goto aD
	}
	br = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < br {
		l = z
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = br + 1
	l = z
E:
	dO = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[112])))
	dP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(dP)+76))
	if bv == 0 {
		goto aE
	}
	dQ = m.T0[bv].(func(*base.Module, int32, int32, int32) int32)(m, b, bu, l)
	a = m.M
	bw = dQ
aF:
	if 0 <= bw {
		goto aG
	}
	D = l
	E = 464
	goto B
aD:
	bs = m.Env.PyErr_Occurred(m)
	a = m.M
	if bs == 0 {
		goto F
	}
	dL = m.G17
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = m.Env.PyErr_GivenExceptionMatches(m, bs, dM)
	a = m.M
	if dN != 0 {
		goto aH
	}
	e = d
	f = 464
	goto a
F:
	bt = Fn11271(m, am)
	a = m.M
	if bt != 0 {
		l = bt
		goto E
	}
	e = d
	f = 464
	goto a
aH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto F
aE:
	dR = m.Env.PyObject_SetAttr(m, b, bu, l)
	a = m.M
	bw = dR
	goto aF
aG:
	bx = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bx {
		goto G
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = by
	if by != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
G:
	dS = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[113])))
	dT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(dT)+76))
	if bA == 0 {
		goto aI
	}
	dU = m.G5
	dV = m.T0[bA].(func(*base.Module, int32, int32, int32) int32)(m, b, bz, dU)
	a = m.M
	bB = dV
aJ:
	if 0 <= bB {
		goto aK
	}
	e = d
	f = 465
	goto a
aI:
	dW = m.G5
	dX = m.Env.PyObject_SetAttr(m, b, bz, dW)
	a = m.M
	bB = dX
	goto aJ
aK:
	bC = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[114])))
	bE = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[115])))
	dY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(dY)+76))
	if bF == 0 {
		goto aL
	}
	dZ = m.T0[bF].(func(*base.Module, int32, int32, int32) int32)(m, b, bE, bD)
	a = m.M
	bG = dZ
aM:
	if 0 <= bG {
		goto aN
	}
	e = d
	f = 466
	goto a
aL:
	d0 = m.Env.PyObject_SetAttr(m, b, bE, bD)
	a = m.M
	bG = d0
	goto aM
aN:
	bH = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[114])))
	bJ = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[116])))
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(d1)+76))
	if bK == 0 {
		goto aO
	}
	d2 = m.T0[bK].(func(*base.Module, int32, int32, int32) int32)(m, b, bJ, bI)
	a = m.M
	bL = d2
aP:
	if 0 <= bL {
		goto aQ
	}
	e = d
	f = 467
	goto a
aO:
	d3 = m.Env.PyObject_SetAttr(m, b, bJ, bI)
	a = m.M
	bL = d3
	goto aP
aQ:
	bM = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[105])))
	an = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[117])))
	d5 = *(*int32)(unsafe.Add(a, uint32(an)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, d4, an, d5)
	a = m.M
	if A == 0 {
		goto aR
	}
	bN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bN {
		j = A
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bN + 1
	j = A
H:
	d9 = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[118])))
	ea = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(ea)+72))
	if bR == 0 {
		goto aS
	}
	eb = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, j, bQ)
	a = m.M
	h = eb
aT:
	if h != 0 {
		goto aU
	}
	D = j
	E = 468
	goto B
aR:
	bO = m.Env.PyErr_Occurred(m)
	a = m.M
	if bO == 0 {
		goto I
	}
	d6 = m.G17
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = m.Env.PyErr_GivenExceptionMatches(m, bO, d7)
	a = m.M
	if d8 != 0 {
		goto aV
	}
	e = d
	f = 468
	goto a
I:
	bP = Fn11271(m, an)
	a = m.M
	if bP != 0 {
		j = bP
		goto H
	}
	e = d
	f = 468
	goto a
aV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
aS:
	ec = m.Env.PyObject_GetAttr(m, j, bQ)
	a = m.M
	h = ec
	goto aT
aU:
	bS = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bS {
		goto J
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bT
	if bT != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
J:
	ed = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[119])))
	ee = m.G5
	if B != ee {
		goto aW
	}
	ef = m.G5
	if h != ef {
		goto e
	}
	C = 1
f:
	bX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bX {
		goto K
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bY
	if bY != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
K:
	ep = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[120])))
	eq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	U = *(*int32)(unsafe.Add(a, uint32(eq)+76))
	if C == 0 {
		goto aX
	}
	er = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[121])))
	if U == 0 {
		goto aY
	}
	es = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, b, T, bZ)
	a = m.M
	b0 = es
aZ:
	if 0 <= b0 {
		goto L
	}
	e = d
	f = 469
	goto a
g:
	cS = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cS {
		e = d
		f = u
		goto a
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cT
	if cT == 0 {
		aq = t
		ar = u
		goto C
	}
	e = d
	f = u
	goto a
a0:
	eo = m.Env.PyUnicode_Equal(m, h, B)
	a = m.M
	C = base.B2i32(eo != 0)
	goto f
e:
	bU = 468
	k = m.Env.PyObject_RichCompare(m, h, B, int32(2))
	a = m.M
	if k != 0 {
		goto a1
	}
	t = h
	u = bU
	goto g
aW:
	ao = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eg = m.G22
	if ao == eg {
		goto e
	}
	eh = m.G25
	if ao != eh {
		goto a2
	}
	if h != B {
		goto e
	}
	C = 1
	goto f
a2:
	ei = m.G11
	if ao != ei {
		goto e
	}
	if h != B {
		goto a0
	}
	C = 1
	goto f
a1:
	ej = m.G23
	if k == ej {
		goto M
	}
	ek = m.G24
	if k == ek {
		goto M
	}
	el = m.G5
	if k != el {
		goto a3
	}
M:
	em = m.G23
	ap = base.B2i32(k == em)
a4:
	bV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bV {
		goto N
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bW
	if bW != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
N:
	if 0 <= ap {
		C = ap
		goto f
	}
	t = h
	u = bU
	goto g
a3:
	en = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	ap = en
	goto a4
L:
	ex = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[122])))
	n = Fn11250(m, ey)
	a = m.M
	if n != 0 {
		goto a5
	}
	e = d
	f = 473
	goto a
aX:
	eu = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[123])))
	if U == 0 {
		goto a6
	}
	ev = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, b, T, b1)
	a = m.M
	b2 = ev
a7:
	if 0 <= b2 {
		goto L
	}
	e = d
	f = 472
	goto a
aY:
	et = m.Env.PyObject_SetAttr(m, b, T, bZ)
	a = m.M
	b0 = et
	goto aZ
a6:
	ew = m.Env.PyObject_SetAttr(m, b, T, b1)
	a = m.M
	b2 = ew
	goto a7
a5:
	ez = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[124])))
	eA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(eA)+76))
	if b4 == 0 {
		goto a8
	}
	eB = m.T0[b4].(func(*base.Module, int32, int32, int32) int32)(m, b, b3, n)
	a = m.M
	b5 = eB
a9:
	if 0 <= b5 {
		goto ba
	}
	t = n
	u = 473
	goto g
a8:
	eC = m.Env.PyObject_SetAttr(m, b, b3, n)
	a = m.M
	b5 = eC
	goto a9
ba:
	b6 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b6 {
		goto O
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b7
	if b7 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
O:
	eD = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[122])))
	o = Fn11250(m, eE)
	a = m.M
	if o == 0 {
		e = d
		f = 474
		goto a
	}
	eF = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[125])))
	eG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(eG)+76))
	if b9 == 0 {
		goto bb
	}
	eH = m.T0[b9].(func(*base.Module, int32, int32, int32) int32)(m, b, b8, o)
	a = m.M
	ca = eH
bc:
	if 0 <= ca {
		goto bd
	}
	t = o
	u = 474
	goto g
bb:
	eI = m.Env.PyObject_SetAttr(m, b, b8, o)
	a = m.M
	ca = eI
	goto bc
bd:
	cb = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cb {
		goto P
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cc
	if cc != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
P:
	cd = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[121])))
	cf = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[126])))
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(eJ)+76))
	if cg == 0 {
		goto be
	}
	eK = m.T0[cg].(func(*base.Module, int32, int32, int32) int32)(m, b, cf, ce)
	a = m.M
	ch = eK
bf:
	if 0 <= ch {
		goto bg
	}
	e = d
	f = 475
	goto a
be:
	eL = m.Env.PyObject_SetAttr(m, b, cf, ce)
	a = m.M
	ch = eL
	goto bf
bg:
	ci = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[121])))
	ck = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[127])))
	eM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(eM)+76))
	if cl == 0 {
		goto bh
	}
	eN = m.T0[cl].(func(*base.Module, int32, int32, int32) int32)(m, b, ck, cj)
	a = m.M
	cm = eN
bi:
	if 0 <= cm {
		goto bj
	}
	e = d
	f = 476
	goto a
bh:
	eO = m.Env.PyObject_SetAttr(m, b, ck, cj)
	a = m.M
	cm = eO
	goto bi
bj:
	cn = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[121])))
	cp = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[128])))
	eP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(eP)+76))
	if cq == 0 {
		goto bk
	}
	eQ = m.T0[cq].(func(*base.Module, int32, int32, int32) int32)(m, b, cp, co)
	a = m.M
	cr = eQ
bl:
	if 0 <= cr {
		goto bm
	}
	e = d
	f = 477
	goto a
bk:
	eR = m.Env.PyObject_SetAttr(m, b, cp, co)
	a = m.M
	cr = eR
	goto bl
bm:
	cs = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[121])))
	cu = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[129])))
	eS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(eS)+76))
	if cv == 0 {
		goto bn
	}
	eT = m.T0[cv].(func(*base.Module, int32, int32, int32) int32)(m, b, cu, ct)
	a = m.M
	cw = eT
bo:
	if 0 <= cw {
		goto bp
	}
	e = d
	f = 478
	goto a
bn:
	eU = m.Env.PyObject_SetAttr(m, b, cu, ct)
	a = m.M
	cw = eU
	goto bo
bp:
	cx = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[121])))
	cz = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[130])))
	eV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(eV)+76))
	if cA == 0 {
		goto bq
	}
	eW = m.T0[cA].(func(*base.Module, int32, int32, int32) int32)(m, b, cz, cy)
	a = m.M
	cB = eW
br:
	if 0 <= cB {
		goto bs
	}
	e = d
	f = 479
	goto a
bq:
	eX = m.Env.PyObject_SetAttr(m, b, cz, cy)
	a = m.M
	cB = eX
	goto br
bs:
	cC = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[121])))
	cE = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[131])))
	eY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(eY)+76))
	if cF == 0 {
		goto bt
	}
	eZ = m.T0[cF].(func(*base.Module, int32, int32, int32) int32)(m, b, cE, cD)
	a = m.M
	cG = eZ
bu:
	if 0 <= cG {
		goto bv
	}
	e = d
	f = 480
	goto a
bt:
	e0 = m.Env.PyObject_SetAttr(m, b, cE, cD)
	a = m.M
	cG = e0
	goto bu
bv:
	cH = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[121])))
	cJ = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[132])))
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(e1)+76))
	if cK == 0 {
		goto bw
	}
	e2 = m.T0[cK].(func(*base.Module, int32, int32, int32) int32)(m, b, cJ, cI)
	a = m.M
	cL = e2
bx:
	if 0 <= cL {
		goto by
	}
	e = d
	f = 481
	goto a
bw:
	e3 = m.Env.PyObject_SetAttr(m, b, cJ, cI)
	a = m.M
	cL = e3
	goto bx
by:
	e4 = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[133])))
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(e5)+76))
	if cN == 0 {
		goto bz
	}
	e6 = m.G5
	e7 = m.T0[cN].(func(*base.Module, int32, int32, int32) int32)(m, b, cM, e6)
	a = m.M
	cO = e7
bA:
	if 0 <= cO {
		goto bB
	}
	e = d
	f = 482
	goto a
bz:
	e8 = m.G5
	e9 = m.Env.PyObject_SetAttr(m, b, cM, e8)
	a = m.M
	cO = e9
	goto bA
bB:
	cP = m.G5
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < cQ {
		F = d
		v = cP
		goto t
	}
	cR = m.G5
	*(*int32)(unsafe.Add(a, uint32(cR))) = cQ + 1
	F = d
	v = cR
	goto t
}
func Fn11521(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bs, ea, b, eb, aW, aX, bt, ec, ed, u, aB, ee, ef, eg, aC, bu int32
	var K, bv, eh, aY, ei, L, bw, aD, ej, ek, el, bx, by, bz, em, en int32
	var eo, bA, i, ep, bB, eq, bC, er, es, d, bD, bE, j, N, bF, et int32
	var aZ, eu, O, bG, bH, ev, ew, ex, bI, k, ey, bJ, ez, bK, eA, eB int32
	var v, bL, bM, bN, bO, eC, eD, eE, a0, bP, bQ, eF, eG, a1, a2, bR int32
	var bS, bT, bU, P, D, bV, bW, c, bX, bY, bZ, b0, b1, b2, b3, eH int32
	var a3, eI, Q, b4, b5, eJ, eK, eL, b6, l, eM, b7, eN, b8, eO, eP int32
	var e, b9, ca, cb, eQ, a4, eR, R, cc, cd, eS, eT, eU, ce, n, eV int32
	var cf, eW, cg, eX, eY, f, a5, ch, ci, cj, eZ, a6, e0, S, ck, cl int32
	var e1, e2, e3, cm, o, e4, cn, e5, co, e6, e7, g, cp, cq, cr, cs int32
	var ct, e8, a7, e9, T, cu, cv, fa, fb, fc, cw, p, fd, cx, fe, cy int32
	var ff, fg, E, cz, cA, fh, fi, a8, a9, cB, cC, cD, cE, cF, U, F int32
	var cG, ba, cH, cI, cJ, cK, cL, cM, cN, w, fj, fk, fl, bb, bc, cO int32
	var cP, cQ, cR, x, G, cS, cT, fm, y, cU, z, cV, cW, cX, cY, cZ int32
	var c0, c1, c2, c3, c4, fn, c5, fo, c6, fp, fq, c7, c8, c9, da, fr int32
	var bd, fs, V, db, dc, ft, fu, fv, dd, de, q, fw, df, fx, dg, fy int32
	var fz, h, dh, di, dj, dk, W, fA, fB, be, bf, dl, dm, dn, do, H int32
	var dp, X, dq, bg, fC, fD, fE, I, dr, ds, dt, du, dv, dw, aE, dx int32
	var dy, aF, aG, dz, dA, aH, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK int32
	var dL, aI, aJ, aK, aL, dM, Y, J, Z, aa, ab, ac, ad, dN, dO, bh int32
	var bi, bj, bk, dP, aM, dQ, dR, bl, bm, bn, bo, bp, bq, ae, af, ag int32
	var ah, ai, aj, ak, al, dS, dT, am, an, ao, ap, aq, ar, as, aN, aO int32
	var aP, aQ, aR, aS, aT, dU, dV, A, B, at, C, au, av, dW, dX, dY int32
	var dZ, d0, d1, aw, ax, ay, d2, d3, aU, az, d4, br, r, s, d5, d6 int32
	var t, aV, d7, d8, d9, aA int32
	var fF int64
	_, _ = eg, el
	bs = 0
	ea = m.G0
	b = ea - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bs
	eb = m.G1
	fF = *(*int64)(unsafe.Add(a, uint32(eb)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fF
	if l3 == bs {
		goto A
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aW < 0 {
		goto a
	}
	if aW == 0 {
		goto A
	}
	switch l2 {
	case 0:
		goto B
	case 1:
		goto ap
	default:
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	aD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aD + 8361
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aD + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aD + 102944
	ej = m.G15
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = m.Env.PyErr_Format(m, ek, aD+102398, b)
	a = m.M
a:
	d9 = m.G1
	Fn11252(m, d9+8272, 764, d9+2891)
	a = m.M
	aA = 0
d:
	m.G0 = b + 96
	return aA
c:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aV == 0 {
		aA = t
		goto d
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < d7 {
		aA = t
		goto d
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = d8
	if d8 != 0 {
		aA = t
		goto d
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	aA = t
	goto d
b:
	d5 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < d5 {
		t = r
		goto c
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = d6
	if d6 != 0 {
		t = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	t = r
	goto c
e:
	d4 = m.G1
	Fn11252(m, d4+8272, aU, d4+2891)
	a = m.M
	br = 0
	if az == br {
		t = br
		goto c
	}
	r = br
	s = az
	goto b
l:
	d2 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < d2 {
		aU = ax
		az = ay
		goto e
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = d3
	if d3 != 0 {
		aU = ax
		az = ay
		goto e
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	aU = ax
	az = ay
	goto e
f:
	if A == 0 {
		goto m
	}
	dW = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dW {
		goto m
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dX
	if dX != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
m:
	if B == 0 {
		goto n
	}
	dY = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dY {
		goto n
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dZ
	if dZ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
n:
	if C == 0 {
		goto o
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < d0 {
		goto o
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = d1
	if d1 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
o:
	if at == 0 {
		aU = au
		az = av
		goto e
	}
	aw = at
	ax = au
	ay = av
	goto l
C:
	dU = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dU {
		A = aO
		B = aP
		at = aQ
		C = aR
		au = aS
		av = aT
		goto f
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dV
	if dV != 0 {
		A = aO
		B = aP
		at = aQ
		C = aR
		au = aS
		av = aT
		goto f
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	A = aO
	B = aP
	at = aQ
	C = aR
	au = aS
	av = aT
	goto f
g:
	if am == 0 {
		A = an
		B = ao
		at = ap
		C = aq
		au = ar
		av = as
		goto f
	}
	aN = am
	aO = an
	aP = ao
	aQ = ap
	aR = aq
	aS = ar
	aT = as
	goto C
p:
	dS = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dS {
		am = ae
		an = af
		ao = ah
		ap = ai
		aq = aj
		ar = ak
		as = al
		goto g
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dT
	if dT != 0 {
		am = ae
		an = af
		ao = ah
		ap = ai
		aq = aj
		ar = ak
		as = al
		goto g
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	am = ae
	an = af
	ao = ah
	ap = ai
	aq = aj
	ar = ak
	as = al
	goto g
q:
	bq = 0
	ae = bl
	af = bm
	ag = bn
	ah = bq
	ai = bq
	aj = bq
	ak = bo
	al = bp
	goto p
D:
	dR = 0
	bl = d
	bm = dR
	bn = j
	bo = 765
	bp = dR
	goto q
h:
	dQ = m.G1
	Fn11252(m, dQ+8272, aM, dQ+2891)
	a = m.M
	r = 0
	s = c
	goto b
E:
	aM = 766
	goto h
r:
	dP = 0
	bl = dP
	bm = dP
	bn = bi
	bo = bj
	bp = bk
	goto q
i:
	dN = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dN {
		goto F
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dO
	if dO != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
F:
	bh = 0
	if Z == bh {
		am = Y
		an = bh
		ao = aa
		ap = ab
		aq = ac
		ar = ad
		as = c
		goto g
	}
	ae = Y
	af = bh
	ag = Z
	ah = aa
	ai = ab
	aj = ac
	ak = ad
	al = c
	goto p
j:
	dM = 0
	Y = aI
	J = e
	Z = aJ
	aa = aK
	ab = dM
	ac = dM
	ad = aL
	goto i
G:
	dL = 0
	aI = dL
	aJ = dJ
	aK = dL
	aL = dK
	goto j
H:
	dJ = 0
	dK = 766
	goto G
I:
	dI = 0
	aI = dI
	aJ = dI
	aK = f
	aL = 767
	goto j
J:
	Y = dD
	J = dE
	Z = dF
	aa = f
	ab = dG
	ac = 0
	ad = dH
	goto i
K:
	dC = 0
	dD = dC
	dE = e
	dF = dC
	dG = g
	dH = 767
	goto J
k:
	dB = m.G1
	Fn11252(m, dB+8272, aH, dB+2891)
	a = m.M
	r = 0
	s = c
	goto b
L:
	dz = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dz {
		aH = aF
		goto k
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dA
	if dA != 0 {
		aH = aF
		goto k
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	aH = aF
	goto k
s:
	fw = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[139])))
	fx = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(fx)+72))
	if dg == 0 {
		goto ar
	}
	fy = m.T0[dg].(func(*base.Module, int32, int32) int32)(m, q, df)
	a = m.M
	h = fy
as:
	if h != 0 {
		goto at
	}
	bi = q
	bj = 769
	bk = c
	goto r
t:
	de = m.G1
	Fn11252(m, de+8272, 765, de+2891)
	a = m.M
	t = 0
	goto c
u:
	ep = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[136])))
	eq = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(eq)+72))
	if bC == 0 {
		goto au
	}
	er = m.T0[bC].(func(*base.Module, int32, int32) int32)(m, i, bB)
	a = m.M
	d = er
av:
	if d != 0 {
		goto aw
	}
	bi = i
	bj = 765
	bk = 0
	goto r
ax:
	bz = m.Env.PyErr_Occurred(m)
	a = m.M
	if bz == 0 {
		goto ay
	}
	em = m.G17
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = m.Env.PyErr_GivenExceptionMatches(m, bz, en)
	a = m.M
	if eo == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ay:
	bA = Fn11271(m, aY)
	a = m.M
	if bA == 0 {
		goto t
	}
	i = bA
	goto u
az:
	if u == 0 {
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bx {
		goto a
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = by
	if by != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto a
v:
	bv = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[105])))
	aY = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[135])))
	ei = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, eh, aY, ei)
	a = m.M
	if L == 0 {
		goto ax
	}
	bw = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bw {
		i = L
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bw + 1
	i = L
	goto u
A:
	if l2 != 1 {
		goto aq
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	bu = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bu {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bu + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aC
	K = aC
	goto v
B:
	ec = m.G1
	ed = Fn11405(m, l3, l1+l2<<2, b+64, b+60, l2, aW, ec+8361)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ed < 0 {
		goto az
	}
	if l2 != 0 {
		K = u
		goto v
	}
	if u != 0 {
		K = u
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aB + 8361
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aB + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aB + 102944
	ee = m.G15
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = m.Env.PyErr_Format(m, ef, aB+102398, b+32)
	a = m.M
	goto a
ap:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	bt = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bt {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bt + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aX
	goto B
au:
	es = m.Env.PyObject_GetAttr(m, i, bB)
	a = m.M
	d = es
	goto av
aw:
	bD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bD {
		goto M
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bE
	if bE != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
M:
	j = m.Env.PyDict_New(m)
	a = m.M
	if j == 0 {
		N = 0
		aN = d
		aO = N
		aP = N
		aQ = N
		aR = N
		aS = 765
		aT = N
		goto C
	}
	bF = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[105])))
	aZ = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[135])))
	eu = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, et, aZ, eu)
	a = m.M
	if O == 0 {
		goto aC
	}
	bG = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bG {
		k = O
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bG + 1
	k = O
N:
	ey = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[137])))
	ez = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(ez)+72))
	if bK == 0 {
		goto aD
	}
	eA = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, k, bJ)
	a = m.M
	v = eA
aE:
	bL = 765
	if v != 0 {
		goto aF
	}
	bl = d
	bm = k
	bn = j
	bo = bL
	bp = 0
	goto q
aC:
	bH = m.Env.PyErr_Occurred(m)
	a = m.M
	if bH == 0 {
		goto aG
	}
	ev = m.G17
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = m.Env.PyErr_GivenExceptionMatches(m, bH, ew)
	a = m.M
	if ex == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aG:
	bI = Fn11271(m, aZ)
	a = m.M
	if bI == 0 {
		goto D
	}
	k = bI
	goto N
aD:
	eB = m.Env.PyObject_GetAttr(m, k, bJ)
	a = m.M
	v = eB
	goto aE
aF:
	bM = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bM {
		goto O
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bN
	if bN != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
O:
	bO = 0
	eC = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[138])))
	eE = m.Env.PyDict_SetItem(m, j, eD, v)
	a = m.M
	if !(bO <= eE) {
		a0 = 0
		ae = d
		af = a0
		ag = j
		ah = v
		ai = bO
		aj = a0
		ak = bL
		al = a0
		goto p
	}
	bP = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bP {
		goto P
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bQ
	if bQ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
P:
	eF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eG = m.G28
	if eF == eG {
		goto aH
	}
	P = d
	D = 0
	bV = b + 68
	bW = -2147483647
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	c = Fn11261(m, P, bV, bW)
	a = m.M
	if D == 0 {
		goto w
	}
	bX = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bX {
		goto w
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bY
	if bY != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
w:
	bZ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bZ {
		goto Q
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b0
	if b0 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
Q:
	b1 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b1 {
		goto R
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = b2
	if b2 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
R:
	if c == 0 {
		goto t
	}
	b3 = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[105])))
	a3 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[135])))
	eI = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, eH, a3, eI)
	a = m.M
	if Q == 0 {
		goto aJ
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b4 {
		l = Q
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = b4 + 1
	l = Q
S:
	eM = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[140])))
	eN = *(*int32)(unsafe.Add(a, uint32(l)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(eN)+72))
	if b8 == 0 {
		goto aK
	}
	eO = m.T0[b8].(func(*base.Module, int32, int32) int32)(m, l, b7)
	a = m.M
	e = eO
aL:
	if e != 0 {
		goto aM
	}
	bi = l
	bj = 766
	bk = c
	goto r
aH:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bR {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bR + 1
aN:
	bS = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bS {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bS + 1
aO:
	bT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bT {
		goto T
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bU
	if bU != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
T:
	P = a1
	D = a2
	bV = b + 64
	bW = 2
	goto aI
aJ:
	b5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b5 == 0 {
		goto aP
	}
	eJ = m.G17
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = m.Env.PyErr_GivenExceptionMatches(m, b5, eK)
	a = m.M
	if eL == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aP:
	b6 = Fn11271(m, a3)
	a = m.M
	if b6 == 0 {
		goto E
	}
	l = b6
	goto S
aK:
	eP = m.Env.PyObject_GetAttr(m, l, b7)
	a = m.M
	e = eP
	goto aL
aM:
	b9 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b9 {
		goto U
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ca
	if ca != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
U:
	cb = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[105])))
	a4 = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[135])))
	eR = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, eQ, a4, eR)
	a = m.M
	if R == 0 {
		goto aQ
	}
	cc = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cc {
		n = R
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = cc + 1
	n = R
V:
	eV = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[141])))
	eW = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(eW)+72))
	if cg == 0 {
		goto aR
	}
	eX = m.T0[cg].(func(*base.Module, int32, int32) int32)(m, n, cf)
	a = m.M
	f = eX
aS:
	a5 = 766
	if f == 0 {
		dJ = n
		dK = a5
		goto G
	}
	ch = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ch {
		goto W
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ci
	if ci != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
W:
	cj = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[105])))
	a6 = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[135])))
	e0 = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, eZ, a6, e0)
	a = m.M
	if S == 0 {
		goto aT
	}
	ck = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ck {
		o = S
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ck + 1
	o = S
X:
	e4 = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[142])))
	e5 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	co = *(*int32)(unsafe.Add(a, uint32(e5)+72))
	if co == 0 {
		goto aU
	}
	e6 = m.T0[co].(func(*base.Module, int32, int32) int32)(m, o, cn)
	a = m.M
	g = e6
aV:
	cp = 0
	if g != 0 {
		goto aW
	}
	cq = 0
	Y = cq
	J = e
	Z = cp
	aa = f
	ab = cq
	ac = o
	ad = 767
	goto i
aQ:
	cd = m.Env.PyErr_Occurred(m)
	a = m.M
	if cd == 0 {
		goto aX
	}
	eS = m.G17
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	eU = m.Env.PyErr_GivenExceptionMatches(m, cd, eT)
	a = m.M
	if eU == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aX:
	ce = Fn11271(m, a4)
	a = m.M
	if ce == 0 {
		goto H
	}
	n = ce
	goto V
aR:
	eY = m.Env.PyObject_GetAttr(m, n, cf)
	a = m.M
	f = eY
	goto aS
aT:
	cl = m.Env.PyErr_Occurred(m)
	a = m.M
	if cl == 0 {
		goto aY
	}
	e1 = m.G17
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	e3 = m.Env.PyErr_GivenExceptionMatches(m, cl, e2)
	a = m.M
	if e3 == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aY:
	cm = Fn11271(m, a6)
	a = m.M
	if cm == 0 {
		goto I
	}
	o = cm
	goto X
aU:
	e7 = m.Env.PyObject_GetAttr(m, o, cn)
	a = m.M
	g = e7
	goto aV
aW:
	cr = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cr {
		goto Y
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cs
	if cs != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Y:
	ct = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[105])))
	a7 = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[135])))
	e9 = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, e8, a7, e9)
	a = m.M
	if T == 0 {
		goto aZ
	}
	cu = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cu {
		p = T
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = cu + 1
	p = T
Z:
	fd = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[137])))
	fe = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(fe)+72))
	if cy == 0 {
		goto a0
	}
	ff = m.T0[cy].(func(*base.Module, int32, int32) int32)(m, p, cx)
	a = m.M
	E = ff
a1:
	if E != 0 {
		goto a2
	}
	Y = 0
	J = e
	Z = cp
	aa = f
	ab = g
	ac = p
	ad = 767
	goto i
aZ:
	cv = m.Env.PyErr_Occurred(m)
	a = m.M
	if cv == 0 {
		goto a3
	}
	fa = m.G17
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = m.Env.PyErr_GivenExceptionMatches(m, cv, fb)
	a = m.M
	if fc == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a3:
	cw = Fn11271(m, a7)
	a = m.M
	if cw == 0 {
		goto K
	}
	p = cw
	goto Z
a0:
	fg = m.Env.PyObject_GetAttr(m, p, cx)
	a = m.M
	E = fg
	goto a1
a2:
	cz = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cz {
		goto aa
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cA
	if cA != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aa:
	fh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fi = m.G28
	if fh == fi {
		goto a4
	}
	cF = b + 68
	U = g
	F = 0
	cG = -2147483646
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	ba = Fn11261(m, U, cF, cG)
	a = m.M
	if F == 0 {
		goto x
	}
	cH = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cH {
		goto x
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cI
	if cI != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
x:
	cJ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cJ {
		goto ab
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cK
	if cK != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ab:
	cL = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cL {
		goto ac
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cM
	if cM != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ac:
	cN = 0
	if ba != 0 {
		goto a6
	}
	aI = cN
	aJ = 0
	aK = f
	aL = 767
	goto j
a4:
	a8 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cB {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = cB + 1
a7:
	cC = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < cC {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = cC + 1
a8:
	cD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cD {
		goto ad
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cE
	if cE != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ad:
	cF = b + 64
	U = a8
	F = a9
	cG = 3
	goto a5
a6:
	w = m.Env.PyList_New(m, int32(1))
	a = m.M
	if w == 0 {
		aI = cN
		aJ = ba
		aK = f
		aL = a5
		goto j
	}
	fj = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(fj))) = ba
	fk = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fl = m.G28
	if fk == fl {
		goto a9
	}
	x = 0
	G = e
	cS = b + 68
	cT = -2147483647
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	fm = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[143])))
	if y == 0 {
		goto bb
	}
	cU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cU {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = cU + 1
bc:
	z = m.Env.PyObject_Vectorcall(m, G, cS, cT, y)
	a = m.M
	if x == 0 {
		goto y
	}
	cV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cV {
		goto y
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cW
	if cW != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
y:
	cX = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cX {
		goto ae
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cY
	if cY != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ae:
	cZ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cZ {
		goto af
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = c0
	if c0 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
af:
	c1 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < c1 {
		goto ag
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = c2
	if c2 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ag:
	c3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < c3 {
		goto ah
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = c4
	if c4 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ah:
	if z != 0 {
		goto bd
	}
	aH = 766
	goto k
a9:
	bb = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < cO {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = cO + 1
be:
	cP = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < cP {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = cP + 1
bf:
	cQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cQ {
		goto ai
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cR
	if cR != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ai:
	x = bc
	G = bb
	cS = b + 64
	cT = 2
	goto ba
bb:
	dD = x
	dE = G
	dF = 0
	dG = w
	dH = a5
	goto J
bd:
	fn = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[144])))
	fo = *(*int32)(unsafe.Add(a, uint32(K)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(fo)+76))
	if c6 == 0 {
		goto bg
	}
	fp = m.T0[c6].(func(*base.Module, int32, int32, int32) int32)(m, K, c5, z)
	a = m.M
	c7 = fp
bh:
	if 0 <= c7 {
		goto bi
	}
	aF = 766
	aG = z
	goto L
bg:
	fq = m.Env.PyObject_SetAttr(m, K, c5, z)
	a = m.M
	c7 = fq
	goto bh
bi:
	c8 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < c8 {
		goto aj
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = c9
	if c9 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aj:
	da = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[105])))
	bd = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[145])))
	fs = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, fr, bd, fs)
	a = m.M
	if V == 0 {
		goto bj
	}
	db = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < db {
		q = V
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = db + 1
	q = V
	goto s
bj:
	dc = m.Env.PyErr_Occurred(m)
	a = m.M
	if dc == 0 {
		goto ak
	}
	ft = m.G17
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = m.Env.PyErr_GivenExceptionMatches(m, dc, fu)
	a = m.M
	if fv != 0 {
		goto bk
	}
	aM = 769
	goto h
ak:
	dd = Fn11271(m, bd)
	a = m.M
	if dd != 0 {
		q = dd
		goto s
	}
	aM = 769
	goto h
bk:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ak
ar:
	fz = m.Env.PyObject_GetAttr(m, q, df)
	a = m.M
	h = fz
	goto as
at:
	dh = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dh {
		goto al
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = di
	if di != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
al:
	dj = 769
	dk = m.Env.PyObject_Size(m, c)
	a = m.M
	if dk == -1 {
		aw = h
		ax = dj
		ay = c
		goto l
	}
	W = m.Env.PyLong_FromSsize_t(m, dk)
	a = m.M
	if W == 0 {
		aw = h
		ax = dj
		ay = c
		goto l
	}
	fA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fB = m.G28
	if fA == fB {
		goto bl
	}
	H = 0
	dp = b + 64 | 4
	X = h
	dq = -2147483644
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = W
	bg = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fC
	fD = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fD
	fE = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fE
	I = Fn11261(m, X, dp, dq)
	a = m.M
	if H == 0 {
		goto z
	}
	dr = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dr {
		goto z
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ds
	if ds != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
z:
	dt = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dt {
		goto am
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = du
	if du != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
am:
	dv = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dv {
		goto an
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dw
	if dw != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
an:
	if I != 0 {
		goto bn
	}
	aM = 769
	goto h
bl:
	be = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dl = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < dl {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = dl + 1
bo:
	dm = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < dm {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = dm + 1
bp:
	dn = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dn {
		goto ao
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = do
	if do != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ao:
	H = bf
	dp = b + 64
	X = be
	dq = 5
	goto bm
bn:
	aE = Fn11452(m, I, c, 0)
	a = m.M
	if aE == 0 {
		aF = 769
		aG = I
		goto L
	}
	dx = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dx {
		r = aE
		s = c
		goto b
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dy
	if dy != 0 {
		r = aE
		s = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	r = aE
	s = c
	goto b
}
func Fn12329(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dm, b, aY, dn, aZ, aA, aB, a0, aC, a1, do, dp, a2, ag, a3, aD int32
	var dq, ah, dr, ds, dt, ai, a4, a5, aj, a6, aE, aF, a7, ak, a8, P int32
	var a9, c, du, aG, dv, Q, ba, G, dw, bb, bc, bd, dx, dy, dz, al int32
	var be, bf, bg, bh, dA, dB, dC, bi, p, dD, bj, dE, bk, dF, dG, i int32
	var aH, bl, bm, bn, dH, dI, n, bo, aI, bp, bq, br, dJ, dK, dL, dM int32
	var bs, bt, bu, bv, bw, aJ, dN, bx, dO, dP, dQ, dR, dS, dT, dU, dV int32
	var dW, dX, dY, am, by, dZ, aK, d0, R, bz, bA, d1, d2, d3, bB, q int32
	var d4, bC, d5, bD, d6, d7, j, bE, bF, bG, bH, d8, d9, h, bI, aL int32
	var bJ, bK, bL, bM, bN, bO, aM, ea, bP, eb, ec, ed, ee, ef, eg, eh int32
	var ei, ej, ek, el, an, bQ, em, aN, en, S, bR, bS, eo, ep, eq, bT int32
	var r, er, bU, es, bV, et, eu, d, bW, bX, bY, bZ, ev, aO, ew, T int32
	var b0, b1, ex, ey, ez, b2, s, eA, b3, eB, b4, eC, eD, k, b5, b6 int32
	var b7, b8, eE, eF, b9, U, ca, aP, cb, cc, cd, eG, eH, e, ce, cf int32
	var cg, ch, ci, cj, ck, eI, eJ, o, cl, cm, eK, eL, eM, eN, cn, co int32
	var cp, cq, aQ, eO, cr, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ int32
	var ao, cs, ct, cu, x, e0, e1, V, cv, cw, e2, e3, W, cx, cy, cz int32
	var cA, cB, cC, cD, y, e4, e5, X, cE, cF, cG, cH, e6, e7, Y, cI int32
	var cJ, cK, aR, cL, cM, cN, cO, cP, cQ, cR, f, g, cS, ap, aq, ar int32
	var as, cT, cU, z, e8, e9, Z, cV, aa, ab, ac, ad, cW, cX, cY, cZ int32
	var fa, fb, ae, c0, c1, at, c2, c3, c4, l, c5, H, I, A, J, K int32
	var c6, c7, au, av, aw, ax, c8, c9, B, C, D, aS, da, db, dc, aT int32
	var aU, aV, aW, t, u, v, dd, aX, L, N, O, de, df, E, F, dg int32
	var dh, w, ay, di, dj, az, dk, dl, af int32
	var fc int64
	_, _, _ = dt, dw, dz
	dm = m.G0
	b = dm - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aY = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dn
	fc = *(*int64)(unsafe.Add(a, uint32(aY)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fc
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto t
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aA < 0 {
		goto l
	}
	if aA == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		goto ah
	default:
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 45060
	dw = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aj
	}
	bb = G + 4913
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bb
	if l2 < 1 {
		goto al
	}
	bc = 2
am:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bc
	if l2 < 1 {
		goto an
	}
	bd = G + 21592
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bd
	dx = m.G15
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = m.Env.PyErr_Format(m, dy, G+102398, b)
	a = m.M
f:
	al = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if al == 0 {
		goto m
	}
	be = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < be {
		goto m
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = bf
	if bf != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
m:
	bg = m.G1
	Fn12224(m, bg+45043, 92, bg+2271)
	a = m.M
	af = 0
g:
	m.G0 = b + 80
	return af
d:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ay == 0 {
		goto n
	}
	di = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < di {
		goto n
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dj
	if dj != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
n:
	az = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if az == 0 {
		af = w
		goto g
	}
	dk = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dk {
		af = w
		goto g
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dl
	if dl != 0 {
		af = w
		goto g
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	af = w
	goto g
h:
	if F == 0 {
		w = E
		goto d
	}
	dg = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dg {
		w = E
		goto d
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dh
	if dh != 0 {
		w = E
		goto d
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	w = E
	goto d
i:
	de = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < de {
		E = L
		F = N
		goto h
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = df
	if df != 0 {
		E = L
		F = N
		goto h
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	E = L
	F = N
	goto h
c:
	dd = m.G1
	Fn12224(m, dd+45043, v, dd+2271)
	a = m.M
	aX = 0
	if u == aX {
		E = aX
		F = t
		goto h
	}
	L = aX
	N = t
	O = u
	goto i
o:
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	t = aU
	u = aV
	v = aW
	goto c
j:
	aS = 0
	if B == aS {
		t = aS
		u = C
		v = D
		goto c
	}
	da = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < da {
		t = aS
		u = C
		v = D
		goto c
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = db
	dc = 0
	if db != 0 {
		t = dc
		u = C
		v = D
		goto c
	}
	aT = B
	aU = dc
	aV = C
	aW = D
	goto o
w:
	c8 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < c8 {
		B = av
		C = aw
		D = ax
		goto j
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = c9
	if c9 != 0 {
		B = av
		C = aw
		D = ax
		goto j
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	B = av
	C = aw
	D = ax
	goto j
e:
	c6 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < c6 {
		goto x
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = c7
	if c7 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
x:
	if H == 0 {
		B = I
		C = J
		D = K
		goto j
	}
	au = H
	av = I
	aw = J
	ax = K
	goto w
b:
	c5 = m.G1
	Fn12224(m, c5+45043, l, c5+2271)
	a = m.M
	w = 0
	goto d
p:
	dD = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[153])))
	dE = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(dE)+72))
	if bk == 0 {
		goto ap
	}
	dF = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, p, bj)
	a = m.M
	i = dF
aq:
	if i != 0 {
		goto ar
	}
	aH = 0
	H = aH
	I = aH
	A = p
	J = aH
	K = 93
	goto e
as:
	bh = m.Env.PyErr_Occurred(m)
	a = m.M
	if bh == 0 {
		goto y
	}
	dA = m.G17
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = m.Env.PyErr_GivenExceptionMatches(m, bh, dB)
	a = m.M
	if dC != 0 {
		goto at
	}
	l = 93
	goto b
k:
	a9 = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	du = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[151])))
	aG = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[152])))
	dv = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, du, aG, dv)
	a = m.M
	if Q == 0 {
		goto as
	}
	ba = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ba {
		p = Q
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ba + 1
	p = Q
	goto p
t:
	switch l2 + -1 {
	case 0:
		aE = 0
		goto z
	case 1:
		goto au
	default:
		goto ai
	}
l:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ai == 0 {
		goto f
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < a4 {
		goto f
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = a5
	if a5 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	goto f
u:
	do = m.G1
	dp = Fn12314(m, l3, l1+l2<<2, b+64, b+56, l2, aA, do+45060)
	a = m.M
	if dp < 0 {
		goto l
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if a2 != 0 {
		aD = a2
		goto av
	}
	ag = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < a3 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = a3 + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ag
	aD = ag
av:
	if l2 != 0 {
		P = aD
		goto k
	}
	dq = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if dq != 0 {
		P = aD
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ah + 45060
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ah + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ah + 102944
	dr = m.G15
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = m.Env.PyErr_Format(m, ds, ah+102398, b+32)
	a = m.M
	goto l
v:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	a1 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < a1 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = a1 + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aC
	goto u
ah:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < a0 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = a0 + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aB
	goto v
z:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	a7 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < a7 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = a7 + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aF
	if aE != 0 {
		P = aE
		goto k
	}
	ak = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < a8 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = a8 + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ak
	P = ak
	goto k
au:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < a6 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = a6 + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj
	aE = aj
	goto z
aj:
	bb = G + 5666
	goto ak
al:
	bc = 1
	goto am
an:
	bd = G + 102944
	goto ao
y:
	bi = Fn12231(m, aG)
	a = m.M
	if bi != 0 {
		p = bi
		goto p
	}
	l = 93
	goto b
at:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
ap:
	dG = m.Env.PyObject_GetAttr(m, p, bj)
	a = m.M
	i = dG
	goto aq
ar:
	bl = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bl {
		goto A
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bm
	if bm != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
A:
	bn = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bn {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bn + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	dH = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	n = m.Env.PyObject_VectorcallMethod(m, dI, b+64, int32(-2147483646), int32(0))
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bo {
		goto q
	}
	aI = bo + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aI
	if aI != 0 {
		bq = aI
		goto aD
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bp {
		goto q
	}
	bq = bp
aD:
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = br
	if br != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	if n == 0 {
		l = 93
		goto b
	}
	dJ = m.G23
	if n == dJ {
		goto B
	}
	dK = m.G24
	if n == dK {
		goto B
	}
	dL = m.G5
	if n != dL {
		goto aE
	}
B:
	dM = m.G23
	bu = base.B2i32(n == dM)
aF:
	bv = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bv {
		goto C
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bw
	if bw != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
C:
	if bu == 0 {
		goto aG
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dN = m.G11
	if aJ != dN {
		goto aH
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bx {
		z = c
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bx + 1
	z = c
D:
	e8 = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[155])))
	Z = m.Env.PyUnicode_Concat(m, e9, z)
	a = m.M
	if Z != 0 {
		goto aI
	}
	cV = 0
	aa = z
	ab = cV
	ac = cV
	ad = 95
E:
	cW = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cW {
		t = ab
		u = ac
		v = ad
		goto c
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cX
	if cX == 0 {
		aT = aa
		aU = ab
		aV = ac
		aW = ad
		goto o
	}
	t = ab
	u = ac
	v = ad
	goto c
aI:
	cY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cY {
		goto F
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cZ
	if cZ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Z
	fa = m.G35
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	ae = Fn12232(m, fb, b+68, -2147483647)
	a = m.M
	c0 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < c0 {
		goto G
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = c1
	if c1 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
G:
	at = 94
	if ae == 0 {
		l = at
		goto b
	}
	c2 = 0
	Fn12258(m, ae, c2, c2)
	a = m.M
	c3 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < c3 {
		l = at
		goto b
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = c4
	if c4 != 0 {
		l = at
		goto b
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	l = at
	goto b
H:
	cT = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cT {
		t = aq
		u = ar
		v = as
		goto c
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cU
	if cU != 0 {
		t = aq
		u = ar
		v = as
		goto c
	}
	aT = ap
	aU = aq
	aV = ar
	aW = as
	goto o
aE:
	bs = 0
	bt = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if bs <= bt {
		bu = bt
		goto aF
	}
	ap = n
	aq = bs
	ar = 0
	as = 93
	goto H
aG:
	by = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[151])))
	aK = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[152])))
	d0 = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, dZ, aK, d0)
	a = m.M
	if R == 0 {
		goto aJ
	}
	bz = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bz {
		q = R
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bz + 1
	q = R
I:
	d4 = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[153])))
	d5 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(d5)+72))
	if bD == 0 {
		goto aK
	}
	d6 = m.T0[bD].(func(*base.Module, int32, int32) int32)(m, q, bC)
	a = m.M
	j = d6
aL:
	if j != 0 {
		goto aM
	}
	bE = 0
	au = q
	av = bE
	aw = bE
	ax = 102
	goto w
aH:
	dO = m.G25
	if aJ != dO {
		goto aN
	}
	dP = m.G25
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+44))
	dR = m.T0[dQ].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	am = dR
J:
	if am != 0 {
		z = am
		goto D
	}
	l = 95
	goto b
aN:
	dS = m.G22
	if aJ == dS {
		dT = m.G22
		dU = *(*int32)(unsafe.Add(a, uint32(dT)+44))
		dV = m.T0[dU].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		am = dV
		goto J
	}
	dW = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[156])))
	dY = m.Env.PyObject_Format(m, c, dX)
	a = m.M
	am = dY
	goto J
aJ:
	bA = m.Env.PyErr_Occurred(m)
	a = m.M
	if bA == 0 {
		goto K
	}
	d1 = m.G17
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = m.Env.PyErr_GivenExceptionMatches(m, bA, d2)
	a = m.M
	if d3 != 0 {
		goto aO
	}
	l = 102
	goto b
K:
	bB = Fn12231(m, aK)
	a = m.M
	if bB != 0 {
		q = bB
		goto I
	}
	l = 102
	goto b
aO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto K
aK:
	d7 = m.Env.PyObject_GetAttr(m, q, bC)
	a = m.M
	j = d7
	goto aL
aM:
	bF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bF {
		goto L
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bG
	if bG != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
L:
	bH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bH {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bH + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	d8 = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	h = m.Env.PyObject_VectorcallMethod(m, d9, b+64, int32(-2147483646), int32(0))
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bI {
		goto r
	}
	aL = bI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aL
	if aL != 0 {
		bK = aL
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bJ {
		goto r
	}
	bK = bJ
aQ:
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bL
	if bL != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
r:
	if h == 0 {
		l = 102
		goto b
	}
	bM = 103
	bN = m.Env.PyObject_Size(m, h)
	a = m.M
	if bN != -1 {
		goto aR
	}
	f = 0
	g = bM
a:
	cS = m.G1
	Fn12224(m, cS+45043, g, cS+2271)
	a = m.M
	L = 0
	N = f
	O = h
	goto i
aR:
	bO = m.Env.PyObject_Size(m, c)
	a = m.M
	if bO == -1 {
		f = 0
		g = bM
		goto a
	}
	if bN == bO {
		goto aS
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ea = m.G11
	if aM != ea {
		goto aT
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bP {
		y = c
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bP + 1
	y = c
M:
	e4 = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[158])))
	X = m.Env.PyUnicode_Concat(m, e5, y)
	a = m.M
	if X != 0 {
		goto aU
	}
	cE = 0
	H = cE
	I = cE
	A = y
	J = h
	K = 105
	goto e
N:
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
	f = cQ
	g = cR
	goto a
aS:
	bQ = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[151])))
	aN = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[152])))
	en = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, em, aN, en)
	a = m.M
	if S == 0 {
		goto aV
	}
	bR = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bR {
		r = S
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bR + 1
	r = S
O:
	er = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[153])))
	es = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(es)+72))
	if bV == 0 {
		goto aW
	}
	et = m.T0[bV].(func(*base.Module, int32, int32) int32)(m, r, bU)
	a = m.M
	d = et
aX:
	if d != 0 {
		goto aY
	}
	aa = r
	ab = 0
	ac = h
	ad = 108
	goto E
aT:
	eb = m.G25
	if aM != eb {
		goto aZ
	}
	ec = m.G25
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+44))
	ee = m.T0[ed].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	an = ee
P:
	if an != 0 {
		y = an
		goto M
	}
	f = 0
	g = 105
	goto a
aZ:
	ef = m.G22
	if aM == ef {
		eg = m.G22
		eh = *(*int32)(unsafe.Add(a, uint32(eg)+44))
		ei = m.T0[eh].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		an = ei
		goto P
	}
	ej = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[156])))
	el = m.Env.PyObject_Format(m, c, ek)
	a = m.M
	an = el
	goto P
Q:
	f = 0
	g = 108
	goto a
aV:
	bS = m.Env.PyErr_Occurred(m)
	a = m.M
	if bS == 0 {
		goto a0
	}
	eo = m.G17
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = m.Env.PyErr_GivenExceptionMatches(m, bS, ep)
	a = m.M
	if eq == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a0:
	bT = Fn12231(m, aN)
	a = m.M
	if bT == 0 {
		goto Q
	}
	r = bT
	goto O
aW:
	eu = m.Env.PyObject_GetAttr(m, r, bU)
	a = m.M
	d = eu
	goto aX
aY:
	bW = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bW {
		goto R
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bX
	if bX != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
R:
	bY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bY {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bY + 1
a1:
	bZ = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[151])))
	aO = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[152])))
	ew = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, ev, aO, ew)
	a = m.M
	if T == 0 {
		goto a2
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b0 {
		s = T
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = b0 + 1
	s = T
S:
	eA = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[153])))
	eB = *(*int32)(unsafe.Add(a, uint32(s)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(eB)+72))
	if b4 == 0 {
		goto a3
	}
	eC = m.T0[b4].(func(*base.Module, int32, int32) int32)(m, s, b3)
	a = m.M
	k = eC
a4:
	b5 = 108
	if k != 0 {
		goto a5
	}
	H = d
	I = s
	A = d
	J = h
	K = b5
	goto e
T:
	H = d
	I = 0
	A = d
	J = h
	K = 108
	goto e
a2:
	b1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b1 == 0 {
		goto a6
	}
	ex = m.G17
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = m.Env.PyErr_GivenExceptionMatches(m, b1, ey)
	a = m.M
	if ez == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a6:
	b2 = Fn12231(m, aO)
	a = m.M
	if b2 == 0 {
		goto T
	}
	s = b2
	goto S
a3:
	eD = m.Env.PyObject_GetAttr(m, s, b3)
	a = m.M
	k = eD
	goto a4
a5:
	b6 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b6 {
		goto U
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b7
	if b7 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
U:
	b8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b8 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = b8 + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	eE = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	b9 = 0
	U = m.Env.PyObject_VectorcallMethod(m, eF, b+64, int32(-2147483645), b9)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ca {
		goto s
	}
	aP = ca + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aP
	if aP != 0 {
		cc = aP
		goto a8
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	cb = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cb {
		goto s
	}
	cc = cb
a8:
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cd
	if cd != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	if U == 0 {
		H = d
		I = b9
		A = d
		J = h
		K = b5
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = U
	eG = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	e = m.Env.PyObject_VectorcallMethod(m, eH, b+64, int32(-2147483646), int32(0))
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ce {
		goto V
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cf
	if cf != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
V:
	cg = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cg {
		goto W
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ch
	if ch != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
W:
	ci = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ci {
		goto X
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cj
	if cj != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
X:
	if e == 0 {
		f = 0
		g = 108
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ck {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ck + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	eI = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	o = m.Env.PyObject_VectorcallMethod(m, eJ, b+64, int32(-2147483646), int32(0))
	a = m.M
	cl = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cl {
		goto Y
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cm
	if cm != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Y:
	if o == 0 {
		f = e
		g = 109
		goto a
	}
	eK = m.G23
	if o == eK {
		goto Z
	}
	eL = m.G24
	if o == eL {
		goto Z
	}
	eM = m.G5
	if o != eM {
		goto ba
	}
Z:
	eN = m.G23
	co = base.B2i32(o == eN)
bb:
	cp = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cp {
		goto aa
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cq
	if cq != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aa:
	if co != 0 {
		goto bc
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eO = m.G11
	if aQ != eO {
		goto bd
	}
	cr = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cr {
		x = c
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cr + 1
	x = c
ab:
	e0 = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[161])))
	V = m.Env.PyUnicode_Concat(m, e1, x)
	a = m.M
	if V != 0 {
		goto be
	}
	aa = x
	ab = e
	ac = h
	ad = 111
	goto E
ba:
	cn = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if 0 <= cn {
		co = cn
		goto bb
	}
	ap = o
	aq = e
	ar = h
	as = 109
	goto H
bc:
	cs = m.G5
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < ct {
		L = cs
		N = e
		O = h
		goto i
	}
	cu = m.G5
	*(*int32)(unsafe.Add(a, uint32(cu))) = ct + 1
	L = cu
	N = e
	O = h
	goto i
bd:
	eP = m.G25
	if aQ != eP {
		goto bf
	}
	eQ = m.G25
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+44))
	eS = m.T0[eR].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	ao = eS
ac:
	if ao != 0 {
		x = ao
		goto ab
	}
	f = e
	g = 111
	goto a
bf:
	eT = m.G22
	if aQ == eT {
		eU = m.G22
		eV = *(*int32)(unsafe.Add(a, uint32(eU)+44))
		eW = m.T0[eV].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		ao = eW
		goto ac
	}
	eX = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[156])))
	eZ = m.Env.PyObject_Format(m, c, eY)
	a = m.M
	ao = eZ
	goto ac
be:
	cv = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cv {
		goto ad
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cw
	if cw != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = V
	e2 = m.G35
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	W = Fn12232(m, e3, b+68, -2147483647)
	a = m.M
	cx = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cx {
		goto ae
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cy
	if cy != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ae:
	cz = 110
	if W == 0 {
		f = e
		g = cz
		goto a
	}
	cA = 0
	Fn12258(m, W, cA, cA)
	a = m.M
	cB = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cB {
		f = e
		g = cz
		goto a
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cC
	cD = 110
	if cC == 0 {
		cP = W
		cQ = e
		cR = cD
		goto N
	}
	f = e
	g = cD
	goto a
aU:
	cF = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cF {
		goto af
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cG
	if cG != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
af:
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cH
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	e6 = m.G35
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	Y = Fn12232(m, e7, b+68, -2147483647)
	a = m.M
	cI = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cI {
		goto ag
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cJ
	if cJ != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ag:
	cK = 104
	if Y == 0 {
		f = cH
		g = cK
		goto a
	}
	aR = 0
	Fn12258(m, Y, aR, aR)
	a = m.M
	cL = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cL {
		f = aR
		g = cK
		goto a
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cM
	cN = 0
	cO = 104
	if cM != 0 {
		f = cN
		g = cO
		goto a
	}
	cP = Y
	cQ = cN
	cR = cO
	goto N
}
