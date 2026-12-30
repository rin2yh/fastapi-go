//go:build !arm64 && !amd64

package p71

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p70"
	"unsafe"
)

func Fn664(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aG, dS, b, a5, aH, aI, a6, aJ, a7, aK, a8, aL, dT, dU, a9, dV int32
	var ba, dW, bb, al, dX, aM, dY, am, bc, aN, aO, bd, aP, be, dZ, bf int32
	var d0, bg, S, d1, bh, bi, d2, d3, d4, l, w, bj, f, bk, bl, d5 int32
	var aQ, d6, T, bm, bn, d7, d8, d9, bo, s, ea, eb, aR, aS, bp, bq int32
	var br, bs, bt, U, G, bu, c, bv, bw, bx, by, an, bz, bA, ec, ed int32
	var bB, bC, ee, bD, ef, aT, eg, V, bE, bF, eh, ei, ej, ek, el, bG int32
	var t, em, en, aU, aV, bH, bI, bJ, bK, bL, W, H, bM, bN, bO, bP int32
	var bQ, bR, bS, eo, ep, bT, eq, bU, er, d, bV, es, et, e, bW, bX int32
	var eu, ev, ew, ex, bY, bZ, b0, b1, b2, b3, ey, ez, q, b4, b5, eA int32
	var eB, eC, eD, b6, b7, b8, b9, ca, cb, cc, eE, eF, r, cd, ce, eG int32
	var eH, eI, eJ, cf, cg, eK, eL, eM, eN, ch, ci, eO, eP, eQ, eR, cj int32
	var ck, eS, eT, I, cl, cm, aW, ao, cn, co, cp, cq, ap, eU, eV, x int32
	var eW, cr, eX, cs, eY, eZ, u, ct, cu, e0, cv, e1, cw, e2, e3, y int32
	var cx, X, cy, cz, cA, cB, cC, e4, e5, cD, cE, cF, cG, cH, cI, cJ int32
	var e6, e7, Y, cK, e8, e9, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU int32
	var cV, cW, fa, fb, Z, aX, cX, fc, fd, cY, cZ, c0, c1, c2, fe, ff int32
	var z, fg, c3, fh, c4, fi, fj, v, c5, c6, c7, fk, c8, fl, c9, fm int32
	var fn, A, J, da, db, dc, dd, aq, de, df, dg, dh, di, aY, aZ, dj int32
	var dk, dl, a0, K, B, L, N, O, P, dm, dn, aa, ab, ac, ad, ae int32
	var do, dp, C, af, ag, ah, dq, dr, ar, as, at, ds, dt, D, E, du int32
	var dv, dw, dx, dy, g, h, i, j, dz, n, k, o, p, fo, au, a1 int32
	var av, aw, a2, dA, Q, ai, aj, fp, a3, a4, ax, ay, dB, F, R, dC int32
	var dD, az, dE, dF, aA, dG, dH, aB, dI, dJ, dK, aC, fq, fr, fs, aD int32
	var dL, dM, aE, dN, dO, aF, dP, dQ, dR, ak int32
	var ft, fu int64
	_, _, _ = d1, d4, fs
	aG = 0
	dS = m.G0
	b = dS - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	a5 = m.G1
	ft = *(*int64)(unsafe.Add(a, uint32(a5)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(a5)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fu
	if l3 == aG {
		goto t
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aH < 0 {
		goto j
	}
	if aH == 0 {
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
		goto ar
	default:
	}
as:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = S + 76818
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = S + 24710
	d1 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto at
	}
	bh = S + 5792
au:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bh
	if l2 < 2 {
		goto av
	}
	bi = 3
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bi
	d2 = m.G10
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = m.Env.PyErr_Format(m, d3, S+98279, b)
	a = m.M
f:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aE == 0 {
		goto k
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dN {
		goto k
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dO
	if dO != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
k:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aF == 0 {
		goto l
	}
	dP = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dP {
		goto l
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dQ
	if dQ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
l:
	dR = m.G1
	Fn393(m, dR+76799, 1627, dR+1936)
	a = m.M
	ak = 0
g:
	m.G0 = b + 96
	return ak
j:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aD == 0 {
		goto f
	}
	dL = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dL {
		goto f
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dM
	if dM != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	goto f
x:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = dK
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aC + 76818
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aC + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aC + 24710
	fq = m.G10
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	fs = m.Env.PyErr_Format(m, fr, aC+98279, b+32)
	a = m.M
	goto j
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bj {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bj + 1
ax:
	f = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bk = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bk {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bk + 1
ay:
	bl = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[2])))
	aQ = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[3])))
	d6 = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, d5, aQ, d6)
	a = m.M
	if T == 0 {
		goto az
	}
	bm = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bm {
		s = T
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bm + 1
	s = T
y:
	ea = *(*int32)(unsafe.Add(a, uint32(s)+4))
	eb = m.G43
	if ea == eb {
		goto aA
	}
	bt = b + 84
	U = s
	G = 0
	bu = -2147483647
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	c = Fn404(m, U, bt, bu)
	a = m.M
	if G == 0 {
		goto m
	}
	bv = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bv {
		goto m
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bw
	if bw != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
m:
	bx = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bx {
		goto z
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = by
	if by != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
z:
	an = 0
	if c == an {
		dy = an
		goto A
	}
	bz = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bz {
		goto B
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bA
	if bA != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
B:
	ec = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[4])))
	if c != ed {
		goto aC
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	if bB <= 1073741823 {
		goto aD
	}
	F = c
	R = l
n:
	dC = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dC {
		goto C
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dD
	if dD != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
C:
	az = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if az == 0 {
		goto o
	}
	dE = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dE {
		goto o
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dF
	if dF != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
o:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aA == 0 {
		goto p
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dG {
		goto p
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dH
	if dH != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
p:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aB == 0 {
		ak = F
		goto g
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dI {
		ak = F
		goto g
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dJ
	if dJ != 0 {
		ak = F
		goto g
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	ak = F
	goto g
t:
	switch l2 + -2 {
	case 0:
		aN = aG
		goto D
	case 1:
		goto aE
	default:
		goto as
	}
u:
	aL = 0
	dT = m.G1
	dU = Fn529(m, l3, l1+l2<<2, b+80, aL, b+64, l2, aH, dT+76818, aL)
	a = m.M
	if dU < aL {
		goto j
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a9 != 0 {
		al = a9
		goto aF
	}
	dV = m.G5
	ba = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < ba {
		goto aG
	}
	dW = m.G5
	*(*int32)(unsafe.Add(a, uint32(dW))) = ba + 1
aG:
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bb
	al = bb
aF:
	if 1 < uint32(l2) {
		l = al
		goto c
	}
	dX = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if dX == 0 {
		dK = l2
		goto x
	}
	aM = l2 + 1
	if aM == 2 {
		l = al
		goto c
	}
	dY = *(*int32)(unsafe.Add(a, uint32(b+64+aM<<2)))
	if dY == 0 {
		dK = aM
		goto x
	}
	l = al
	goto c
v:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < a8 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = a8 + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aK
	goto u
w:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < a7 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = a7 + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aJ
	goto v
ar:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < a6 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = a6 + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aI
	goto w
D:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bd {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bd + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	be = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < be {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = be + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aP
	if aN != 0 {
		l = aN
		goto c
	}
	dZ = m.G5
	bf = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < bf {
		goto aM
	}
	d0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d0))) = bf + 1
aM:
	bg = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bg
	l = bg
	goto c
aE:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bc {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bc + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = am
	aN = am
	goto D
at:
	bh = S + 6863
	goto au
av:
	bi = 2
	goto aw
E:
	if 1073741823 < a4 {
		F = ax
		R = ay
		goto n
	}
	dB = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = dB
	if dB != 0 {
		F = ax
		R = ay
		goto n
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	F = ax
	R = ay
	goto n
d:
	fp = *(*int32)(unsafe.Add(a, uint32(Q)))
	a3 = Q
	a4 = fp
	ax = ai
	ay = aj
	goto E
F:
	if 1073741823 < a2 {
		Q = au
		ai = av
		aj = aw
		goto d
	}
	dA = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = dA
	if dA != 0 {
		Q = au
		ai = av
		aj = aw
		goto d
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	Q = au
	ai = av
	aj = aw
	goto d
b:
	if k == 0 {
		Q = n
		ai = o
		aj = p
		goto d
	}
	fo = *(*int32)(unsafe.Add(a, uint32(k)))
	au = n
	a1 = k
	av = o
	aw = p
	a2 = fo
	goto F
a:
	dz = m.G1
	Fn393(m, dz+76799, j, dz+1936)
	a = m.M
	n = g
	k = h
	o = 0
	p = i
	goto b
A:
	g = w
	h = dy
	i = l
	j = 1629
	goto a
G:
	dy = 0
	goto A
az:
	bn = m.Env.PyErr_Occurred(m)
	a = m.M
	if bn == 0 {
		goto aO
	}
	d7 = m.G11
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = m.Env.PyErr_GivenExceptionMatches(m, bn, d8)
	a = m.M
	if d9 == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aO:
	bo = Fn415(m, aQ)
	a = m.M
	if bo == 0 {
		goto G
	}
	s = bo
	goto y
aA:
	aR = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bp {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bp + 1
aP:
	bq = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bq {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bq + 1
aQ:
	br = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < br {
		goto H
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bs
	if bs != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
H:
	bt = b + 80
	U = aR
	G = aS
	bu = 2
	goto aB
aC:
	ee = m.G5
	if l != ee {
		d = l
		goto I
	}
	bD = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[2])))
	aT = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[5])))
	eg = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, ef, aT, eg)
	a = m.M
	if V == 0 {
		goto aR
	}
	bE = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bE {
		t = V
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bE + 1
	t = V
J:
	em = *(*int32)(unsafe.Add(a, uint32(t)+4))
	en = m.G43
	if em == en {
		goto aS
	}
	bL = b + 84
	W = t
	H = 0
	bM = -2147483648
aT:
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H
	bO = Fn404(m, W, bL, bM)
	a = m.M
	if H == bN {
		goto q
	}
	bP = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bP {
		goto q
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bQ
	if bQ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
q:
	bR = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bR {
		goto K
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bS
	if bS != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
K:
	eo = m.G5
	if bO != 0 {
		goto aU
	}
	g = c
	h = 0
	i = eo
	j = 1634
	goto a
aD:
	bC = bB + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bC
	a3 = c
	a4 = bC
	ax = c
	ay = l
	goto E
I:
	bV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bV {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bV + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	es = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	e = m.Env.PyObject_VectorcallMethod(m, et, b+80, int32(-2147483645), int32(0))
	a = m.M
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
	if e != 0 {
		goto aW
	}
	g = c
	h = 0
	i = d
	j = 1636
	goto a
aR:
	bF = m.Env.PyErr_Occurred(m)
	a = m.M
	if bF == 0 {
		goto M
	}
	eh = m.G11
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = m.G5
	ek = m.Env.PyErr_GivenExceptionMatches(m, bF, ei)
	a = m.M
	if ek != 0 {
		goto aX
	}
	g = c
	h = an
	i = ej
	j = 1634
	goto a
M:
	el = m.G5
	bG = Fn415(m, aT)
	a = m.M
	if bG != 0 {
		t = bG
		goto J
	}
	g = c
	h = an
	i = el
	j = 1634
	goto a
aX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto M
aS:
	aU = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bH {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bH + 1
aY:
	bI = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bI {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bI + 1
aZ:
	bJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bJ {
		goto N
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bK
	if bK != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
N:
	bL = b + 80
	W = aU
	H = aV
	bM = 1
	goto aT
aU:
	ep = m.G5
	bT = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < bT {
		goto O
	}
	eq = m.G5
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(eq))) = bU
	if bU != 0 {
		goto O
	}
	er = m.G5
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
O:
	d = bO
	goto I
aW:
	eu = m.G31
	if e == eu {
		goto P
	}
	ev = m.G30
	if e == ev {
		goto P
	}
	ew = m.G5
	if e != ew {
		goto a0
	}
P:
	ex = m.G31
	bZ = base.B2i32(e == ex)
a1:
	if bZ == 0 {
		goto a2
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if b0 <= 1073741823 {
		goto a3
	}
	Q = c
	ai = e
	aj = d
	goto d
a0:
	bY = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= bY {
		bZ = bY
		goto a1
	}
	g = c
	h = e
	i = d
	j = 1637
	goto a
a2:
	b2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b2 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = b2 + 1
a4:
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b3
	ey = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	q = m.Env.PyObject_VectorcallMethod(m, ez, b+80, int32(-2147483647), b3)
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b4 {
		goto Q
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b5
	if b5 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Q:
	if q != 0 {
		goto a5
	}
	g = c
	h = e
	i = d
	j = 1640
	goto a
a3:
	b1 = b0 + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = b1
	au = c
	a1 = e
	av = e
	aw = d
	a2 = b1
	goto F
a5:
	eA = m.G31
	if q == eA {
		goto R
	}
	eB = m.G30
	if q == eB {
		goto R
	}
	eC = m.G5
	if q != eC {
		goto a6
	}
R:
	eD = m.G31
	b8 = base.B2i32(q == eD)
a7:
	b9 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b9 {
		goto S
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ca
	if ca != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
S:
	if b8 == 0 {
		goto a8
	}
	cb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cb {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cb + 1
a9:
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cc
	eE = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	r = m.Env.PyObject_VectorcallMethod(m, eF, b+80, int32(-2147483647), cc)
	a = m.M
	cd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cd {
		goto T
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ce
	if ce != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
T:
	if r != 0 {
		goto ba
	}
	g = c
	h = e
	i = d
	j = 1641
	goto a
U:
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
	g = c
	h = e
	i = d
	j = dw
	goto a
h:
	if E == 0 {
		g = c
		h = e
		i = d
		j = D
		goto a
	}
	du = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < du {
		g = c
		h = e
		i = d
		j = D
		goto a
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dv
	if dv != 0 {
		g = c
		h = e
		i = d
		j = D
		goto a
	}
	dw = D
	dx = E
	goto U
V:
	ds = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ds {
		D = ar
		E = as
		goto h
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dt
	if dt != 0 {
		D = ar
		E = as
		goto h
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	D = ar
	E = as
	goto h
i:
	if C == 0 {
		goto r
	}
	dq = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dq {
		goto r
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dr
	if dr != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
r:
	if ah == 0 {
		D = af
		E = ag
		goto h
	}
	ar = af
	as = ag
	at = ah
	goto V
s:
	do = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < do {
		C = aa
		af = ab
		ag = ad
		ah = ae
		goto i
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dp
	if dp != 0 {
		C = aa
		af = ab
		ag = ad
		ah = ae
		goto i
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	C = aa
	af = ab
	ag = ad
	ah = ae
	goto i
e:
	dm = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dm {
		goto W
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dn
	if dn != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
W:
	if N == 0 {
		C = K
		af = L
		ag = O
		ah = P
		goto i
	}
	aa = K
	ab = L
	ac = N
	ad = O
	ae = P
	goto s
X:
	a0 = 0
	K = a0
	B = dj
	L = dk
	N = dl
	O = a0
	P = a0
	goto e
a6:
	b6 = 0
	b7 = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if b6 <= b7 {
		b8 = b7
		goto a7
	}
	dj = q
	dk = 1640
	dl = b6
	goto X
Y:
	cU = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cU {
		goto Z
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cV
	if cV != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Z:
	if cT == 0 {
		goto bb
	}
	cW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cW {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cW + 1
bc:
	fa = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[8])))
	Z = Fn387(m, fb)
	a = m.M
	if Z != 0 {
		goto bd
	}
	aX = 0
	aa = aX
	ab = 1642
	ac = d
	ad = aX
	ae = aX
	goto s
a8:
	eK = m.G31
	if c == eK {
		goto aa
	}
	eL = m.G30
	if c == eL {
		goto aa
	}
	eM = m.G5
	if c != eM {
		goto be
	}
aa:
	eN = m.G31
	ci = base.B2i32(c == eN)
bf:
	if ci != 0 {
		goto bg
	}
	eO = m.G31
	if f == eO {
		goto ab
	}
	eP = m.G30
	if f == eP {
		goto ab
	}
	eQ = m.G5
	if f != eQ {
		goto bh
	}
ab:
	eR = m.G31
	cq = base.B2i32(f == eR)
bi:
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if cq == 0 {
		goto bj
	}
	if 1073741823 < ap {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ap + 1
bk:
	eU = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[9])))
	x = Fn387(m, eV)
	a = m.M
	if x != 0 {
		goto bl
	}
	ar = 1648
	as = 0
	at = d
	goto V
ba:
	eG = m.G31
	if r == eG {
		goto ac
	}
	eH = m.G30
	if r == eH {
		goto ac
	}
	eI = m.G5
	if r != eI {
		goto bm
	}
ac:
	eJ = m.G31
	cT = base.B2i32(r == eJ)
	goto Y
bm:
	cf = 0
	cg = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if cf <= cg {
		cT = cg
		goto Y
	}
	dj = r
	dk = 1641
	dl = cf
	goto X
be:
	ch = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= ch {
		ci = ch
		goto bf
	}
	g = c
	h = e
	i = d
	j = 1646
	goto a
bg:
	ck = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ck {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ck + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	eS = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	I = m.Env.PyObject_VectorcallMethod(m, eT, b+80, int32(-2147483645), int32(0))
	a = m.M
	cl = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cl {
		goto ad
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cm
	if cm != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ad:
	if I != 0 {
		goto bo
	}
	g = c
	h = e
	i = d
	j = 1653
	goto a
bh:
	cj = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= cj {
		cq = cj
		goto bi
	}
	g = c
	h = e
	i = d
	j = 1647
	goto a
bo:
	aW = 0
	ao = Fn543(m, I, aW, aW)
	a = m.M
	if ao == 0 {
		cn = 0
		aa = cn
		ab = 1653
		ac = I
		ad = aW
		ae = cn
		goto s
	}
	co = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < co {
		n = c
		k = e
		o = ao
		p = d
		goto b
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cp
	if cp != 0 {
		n = c
		k = e
		o = ao
		p = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	n = c
	k = e
	o = ao
	p = d
	goto b
bj:
	if 1073741823 < ap {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ap + 1
bp:
	e6 = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[11])))
	Y = Fn387(m, e7)
	a = m.M
	if Y == 0 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Y
	cK = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	cL = m.Env.PyObject_VectorcallMethod(m, e9, b+80, int32(-2147483645), int32(0))
	a = m.M
	cM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cM {
		goto ae
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cN
	if cN != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ae:
	cO = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cO {
		goto af
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cP
	if cP != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
af:
	if cL != 0 {
		n = c
		k = e
		o = cL
		p = d
		goto b
	}
	g = c
	h = e
	i = d
	j = 1651
	goto a
bl:
	eW = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[14])))
	eX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(eX)+72))
	if cs == 0 {
		goto br
	}
	eY = m.T0[cs].(func(*base.Module, int32, int32) int32)(m, f, cr)
	a = m.M
	u = eY
bs:
	ct = 1649
	cu = 0
	if u != 0 {
		goto bt
	}
	cx = 0
bu:
	K = cx
	B = x
	L = ct
	N = cu
	O = 0
	P = d
	goto e
br:
	eZ = m.Env.PyObject_GetAttr(m, f, cr)
	a = m.M
	u = eZ
	goto bs
bv:
	X = Fn647(m, u, y)
	a = m.M
	if X != 0 {
		goto bw
	}
	K = u
	B = x
	L = ct
	N = cu
	O = y
	P = d
	goto e
bt:
	e0 = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[14])))
	e1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(e1)+72))
	if cw == 0 {
		goto bx
	}
	e2 = m.T0[cw].(func(*base.Module, int32, int32) int32)(m, c, cv)
	a = m.M
	y = e2
by:
	if y != 0 {
		goto bv
	}
	cx = u
	goto bu
bx:
	e3 = m.Env.PyObject_GetAttr(m, c, cv)
	a = m.M
	y = e3
	goto by
bw:
	cy = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cy {
		goto ag
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cz
	if cz != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ag:
	cA = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cA {
		goto ah
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cB
	if cB != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = X
	cC = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	cD = m.Env.PyObject_VectorcallMethod(m, e5, b+80, int32(-2147483644), int32(0))
	a = m.M
	cE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cE {
		goto ai
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cF
	if cF != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ai:
	cG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cG {
		goto aj
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cH
	if cH != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aj:
	cI = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cI {
		goto ak
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cJ
	if cJ != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ak:
	if cD != 0 {
		n = c
		k = e
		o = cD
		p = d
		goto b
	}
	g = c
	h = e
	i = d
	j = 1648
	goto a
bq:
	cQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if !(cQ <= 1073741823) {
		g = c
		h = e
		i = d
		j = 1651
		goto a
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cR
	cS = 1651
	if cR != 0 {
		g = c
		h = e
		i = d
		j = cS
		goto a
	}
	dw = cS
	dx = d
	goto U
bb:
	fe = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[16])))
	z = Fn387(m, ff)
	a = m.M
	if z != 0 {
		goto bz
	}
	g = c
	h = e
	i = d
	j = 1644
	goto a
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Z
	cX = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fc
	fd = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	cY = m.Env.PyObject_VectorcallMethod(m, fd, b+80, int32(-2147483645), int32(0))
	a = m.M
	cZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cZ {
		goto al
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c0
	if c0 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
al:
	c1 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < c1 {
		goto am
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = c2
	if c2 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
am:
	if cY != 0 {
		n = c
		k = e
		o = cY
		p = d
		goto b
	}
	g = c
	h = e
	i = d
	j = 1642
	goto a
bz:
	fg = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[14])))
	fh = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(fh)+72))
	if c4 == 0 {
		goto bA
	}
	fi = m.T0[c4].(func(*base.Module, int32, int32) int32)(m, f, c3)
	a = m.M
	v = fi
bB:
	c5 = 1644
	c6 = 0
	if v != 0 {
		goto bC
	}
	c7 = 0
	aY = c7
	aZ = c7
an:
	K = aY
	B = z
	L = c5
	N = aZ
	O = c6
	P = 0
	goto e
bA:
	fj = m.Env.PyObject_GetAttr(m, f, c3)
	a = m.M
	v = fj
	goto bB
bC:
	fk = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[14])))
	fl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(fl)+72))
	if c9 == 0 {
		goto bD
	}
	fm = m.T0[c9].(func(*base.Module, int32, int32) int32)(m, c, c8)
	a = m.M
	A = fm
bE:
	if A != 0 {
		goto bF
	}
	aY = v
	aZ = 0
	goto an
bD:
	fn = m.Env.PyObject_GetAttr(m, c, c8)
	a = m.M
	A = fn
	goto bE
bF:
	J = Fn647(m, v, A)
	a = m.M
	if J == 0 {
		aY = v
		aZ = A
		goto an
	}
	da = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < da {
		goto ao
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = db
	if db != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ao:
	dc = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dc {
		goto ap
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dd
	if dd != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ap:
	aq = Fn541(m, z, J)
	a = m.M
	if aq == 0 {
		de = 0
		K = de
		B = z
		L = c5
		N = de
		O = c6
		P = J
		goto e
	}
	df = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < df {
		goto aq
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dg
	if dg != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aq:
	dh = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dh {
		n = c
		k = e
		o = aq
		p = d
		goto b
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = di
	if di != 0 {
		n = c
		k = e
		o = aq
		p = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	n = c
	k = e
	o = aq
	p = d
	goto b
}
func Fn774(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dL, b, a0, dM, ay, az, a1, aA, a2, aB, dN, dO, a3, dP, a4, dQ int32
	var a5, aC, dR, aj, dS, dT, dU, ak, a6, a7, al, a8, aD, aE, a9, dV int32
	var ba, dW, bb, w, d, bc, dX, bd, dY, aF, dZ, J, be, E, d0, bf int32
	var bg, bh, d1, d2, d3, am, bi, bj, bk, bl, d4, d5, d6, bm, p, d7 int32
	var d8, aG, aH, bn, bo, bp, bq, K, br, F, bs, bt, an, bu, bv, bw int32
	var bx, d9, by, ea, bz, eb, c, bA, ec, x, bB, ed, ee, f, bC, bD int32
	var bE, bF, bG, ef, eg, eh, ei, bH, bI, bJ, bK, ej, bL, bM, bN, bO int32
	var y, ek, el, k, bP, bQ, em, bR, bS, en, eo, ep, eq, bT, er, L int32
	var bU, bV, bW, es, aI, et, N, bX, bY, bZ, eu, ev, ew, b0, b1, b2 int32
	var b3, ex, ey, G, b4, b5, ez, eA, b6, ao, ap, b7, b8, b9, ca, eB int32
	var eC, l, eD, cb, eE, cc, eF, eG, z, aJ, cd, eH, eI, H, ce, cf int32
	var cg, aK, eJ, eK, O, ch, ci, eL, eM, aL, aM, cj, ck, cl, cm, aN int32
	var cn, P, co, eN, eO, cp, cq, cr, cs, ct, cu, cv, cw, cx, aO, eP int32
	var eQ, e, cy, cz, cA, cB, cC, eR, eS, Q, eT, eU, aq, cD, cE, cF int32
	var cG, cH, cI, cJ, aP, eV, eW, ar, cK, cL, cM, cN, cO, eX, eY, cP int32
	var j, cQ, cR, cS, cT, cU, as, eZ, e0, n, cV, cW, e1, e2, s, cX int32
	var cY, e3, e4, cZ, R, c0, c1, e5, e6, aQ, aR, c2, c3, c4, c5, S int32
	var c6, aS, c7, c8, e7, e8, T, c9, da, db, dc, e9, fa, dd, de, df int32
	var dg, dh, aT, di, dj, dk, dl, dm, dn, do, U, V, W, I, X, Y int32
	var dp, dq, Z, dr, A, aa, ab, ac, ad, ae, af, ds, dt, aU, aV, aW int32
	var ag, du, ah, dv, dw, dx, dy, dz, aX, dA, g, h, i, dB, q, t int32
	var u, v, fb, aY, aZ, at, au, av, dC, B, C, D, dD, dE, r, o int32
	var dF, dG, aw, dH, dI, ax, dJ, dK, ai int32
	var fc int64
	var fd float64
	_, _, _ = dU, d0, d3
	dL = m.G0
	b = dL - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	a0 = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dM
	fc = *(*int64)(unsafe.Add(a, uint32(a0)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fc
	if l3 == 0 {
		goto t
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ay < 0 {
		goto l
	}
	if ay == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		goto ao
	default:
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 16477
	d0 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aq
	}
	bf = E + 5792
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bf
	if l2 < 1 {
		goto as
	}
	bg = 2
at:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bg
	if l2 < 1 {
		goto au
	}
	bh = E + 24710
av:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bh
	d1 = m.G10
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = m.Env.PyErr_Format(m, d2, E+98279, b)
	a = m.M
e:
	am = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if am == 0 {
		goto m
	}
	bi = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bi {
		goto m
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = bj
	if bj != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
m:
	bk = m.G1
	Fn393(m, bk+16458, 3598, bk+1936)
	a = m.M
	ai = 0
f:
	m.G0 = b + 80
	return ai
c:
	dF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dF {
		goto w
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dG
	if dG != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
w:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aw == 0 {
		goto n
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dH {
		goto n
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dI
	if dI != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
n:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ax == 0 {
		ai = o
		goto f
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dJ {
		ai = o
		goto f
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dK
	if dK != 0 {
		ai = o
		goto f
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	ai = o
	goto f
g:
	if D == 0 {
		r = B
		o = C
		goto c
	}
	dD = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dD {
		r = B
		o = C
		goto c
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dE
	if dE != 0 {
		r = B
		o = C
		goto c
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	r = B
	o = C
	goto c
x:
	if 1073741823 < aY {
		B = at
		C = au
		D = av
		goto g
	}
	dC = aY + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = dC
	if dC != 0 {
		B = at
		C = au
		D = av
		goto g
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	B = at
	C = au
	D = av
	goto g
b:
	fb = *(*int32)(unsafe.Add(a, uint32(q)))
	aY = fb
	aZ = q
	at = t
	au = u
	av = v
	goto x
a:
	dB = m.G1
	Fn393(m, dB+16458, g, dB+1936)
	a = m.M
	q = f
	t = h
	u = 0
	v = i
	goto b
y:
	g = dA
	h = e
	i = j
	goto a
z:
	q = f
	t = e
	u = j
	v = j
	goto b
A:
	if ah == 0 {
		goto o
	}
	dv = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dv {
		goto o
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dw
	if dw != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
o:
	if ag == 0 {
		goto p
	}
	dx = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dx {
		goto p
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dy
	if dy != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
p:
	dz = m.G1
	Fn393(m, dz+16458, du, dz+1936)
	a = m.M
	aX = 0
	if aU == aX {
		B = aV
		C = aX
		D = aW
		goto g
	}
	q = aU
	t = aV
	u = aX
	v = aW
	goto b
d:
	ds = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ds {
		goto B
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dt
	if dt != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
B:
	aU = aa
	aV = ab
	aW = ac
	ag = ad
	du = ae
	ah = af
	goto A
C:
	dr = 0
	A = d
	aa = f
	ab = e
	ac = j
	ad = dr
	ae = as
	af = dr
	goto d
h:
	dp = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dp {
		goto D
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dq
	if dq != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
D:
	Z = 0
	if U == Z {
		aU = V
		aV = W
		aW = Z
		ag = Z
		du = X
		ah = Y
		goto A
	}
	A = U
	aa = V
	ab = W
	ac = Z
	ad = Z
	ae = X
	af = Y
	goto d
E:
	U = dk
	V = dl
	W = dm
	I = dn
	X = do
	Y = 0
	goto h
F:
	if bL == 0 {
		goto aw
	}
	bM = *(*int32)(unsafe.Add(a, uint32(f)))
	if bM <= 1073741823 {
		goto ax
	}
	r = c
	o = f
	goto c
q:
	bK = m.G1
	Fn393(m, bK+16458, 3601, bK+1936)
	a = m.M
	ej = m.G5
	r = ej
	o = 0
	goto c
i:
	bA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bA {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bA + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	ec = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[20])))
	if x == 0 {
		goto az
	}
	bB = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bB {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bB + 1
aA:
	ed = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[6])))
	f = m.Env.PyObject_VectorcallMethod(m, ee, b+64, int32(-2147483647), x)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bC {
		goto G
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bD
	if bD != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
G:
	bE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bE {
		goto H
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bF
	if bF != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
H:
	if f != 0 {
		goto aB
	}
	bG = m.G1
	Fn393(m, bG+16458, 3603, bG+1936)
	a = m.M
	r = c
	o = 0
	goto c
r:
	d7 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	d8 = m.G43
	if d7 == d8 {
		goto aC
	}
	K = p
	br = b + 68
	F = 0
	bs = -2147483648
aD:
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	an = Fn404(m, K, br, bs)
	a = m.M
	if F == bt {
		goto s
	}
	bu = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bu {
		goto s
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bv
	if bv != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
s:
	bw = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bw {
		goto I
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bx
	if bx != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
I:
	if an == 0 {
		goto q
	}
	d9 = m.G5
	by = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < by {
		c = an
		goto i
	}
	ea = m.G5
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = bz
	if bz != 0 {
		c = an
		goto i
	}
	eb = m.G5
	m.Env.X_Py_Dealloc(m, eb)
	a = m.M
	c = an
	goto i
aE:
	bl = m.Env.PyErr_Occurred(m)
	a = m.M
	if bl == 0 {
		goto aF
	}
	d4 = m.G11
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = m.Env.PyErr_GivenExceptionMatches(m, bl, d5)
	a = m.M
	if d6 == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aF:
	bm = Fn415(m, aF)
	a = m.M
	if bm == 0 {
		goto q
	}
	p = bm
	goto r
j:
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bc = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bc {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bc + 1
aG:
	dX = m.G5
	if w != dX {
		c = w
		goto i
	}
	bd = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[2])))
	aF = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[5])))
	dZ = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, dY, aF, dZ)
	a = m.M
	if J == 0 {
		goto aE
	}
	be = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < be {
		p = J
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = be + 1
	p = J
	goto r
t:
	switch l2 + -1 {
	case 0:
		aD = 0
		goto J
	case 1:
		goto aH
	default:
		goto ap
	}
l:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ak == 0 {
		goto e
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < a6 {
		goto e
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = a7
	if a7 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	goto e
u:
	aB = 0
	dN = m.G1
	dO = Fn529(m, l3, l1+l2<<2, b+64, aB, b+56, l2, ay, dN+16477, aB)
	a = m.M
	if dO < aB {
		goto l
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if a3 != 0 {
		aC = a3
		goto aI
	}
	dP = m.G5
	a4 = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < a4 {
		goto aJ
	}
	dQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(dQ))) = a4 + 1
aJ:
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a5
	aC = a5
aI:
	if l2 != 0 {
		w = aC
		goto j
	}
	dR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if dR != 0 {
		w = aC
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aj + 16477
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aj + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aj + 98896
	dS = m.G10
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = m.Env.PyErr_Format(m, dT, aj+98279, b+32)
	a = m.M
	goto l
v:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < a2 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = a2 + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aA
	goto u
ao:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < a1 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = a1 + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = az
	goto v
J:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	a9 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < a9 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = a9 + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aE
	if aD != 0 {
		w = aD
		goto j
	}
	dV = m.G5
	ba = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < ba {
		goto aN
	}
	dW = m.G5
	*(*int32)(unsafe.Add(a, uint32(dW))) = ba + 1
aN:
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bb
	w = bb
	goto j
aH:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < a8 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = a8 + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = al
	aD = al
	goto J
aq:
	bf = E + 6863
	goto ar
as:
	bg = 1
	goto at
au:
	bh = E + 98896
	goto av
aC:
	aG = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bn {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bn + 1
aP:
	bo = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bo {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bo + 1
aQ:
	bp = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bp {
		goto K
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bq
	if bq != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
K:
	K = aG
	br = b + 64
	F = aH
	bs = 1
	goto aD
az:
	bJ = 0
	dk = bJ
	dl = bJ
	dm = c
	dn = d
	do = 3603
	goto E
aB:
	ef = m.G31
	if f == ef {
		goto L
	}
	eg = m.G30
	if f == eg {
		goto L
	}
	eh = m.G5
	if f != eh {
		goto aR
	}
L:
	ei = m.G31
	bL = base.B2i32(f == ei)
	goto F
aR:
	bH = 0
	bI = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if bH <= bI {
		bL = bI
		goto F
	}
	g = 3604
	h = c
	i = bH
	goto a
aw:
	bO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bO {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bO + 1
aS:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	ek = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	k = m.Env.PyObject_VectorcallMethod(m, el, b+64, int32(-2147483647), y)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bP {
		goto M
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bQ
	if bQ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
M:
	if k != 0 {
		goto aT
	}
	g = 3607
	h = c
	i = y
	goto a
ax:
	bN = bM + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bN
	aY = bN
	aZ = f
	at = c
	au = f
	av = 0
	goto x
aT:
	em = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[21])))
	if k != bR {
		goto aU
	}
	L = 1
k:
	bU = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bU {
		goto N
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bV
	if bV != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
N:
	if L == 0 {
		goto aV
	}
	bW = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[2])))
	aI = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[29])))
	et = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, es, aI, et)
	a = m.M
	if N == 0 {
		goto aW
	}
	bX = 0
	bY = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bY {
		q = f
		t = c
		u = N
		v = bX
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bY + 1
	q = f
	t = c
	u = N
	v = bX
	goto b
aX:
	b9 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b9 {
		goto O
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ca
	if ca != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
O:
	if b6 == 0 {
		goto aY
	}
	eB = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[28])))
	l = Fn387(m, eC)
	a = m.M
	if l != 0 {
		goto aZ
	}
	g = 3610
	h = c
	i = 0
	goto a
P:
	b7 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < b7 {
		g = ao
		h = c
		i = y
		goto a
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = b8
	if b8 != 0 {
		g = ao
		h = c
		i = y
		goto a
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	g = ao
	h = c
	i = y
	goto a
aU:
	bS = *(*int32)(unsafe.Add(a, uint32(k)+4))
	en = m.G36
	if bS != en {
		goto a0
	}
	eo = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if eo&-6 != 8 {
		L = 0
		goto k
	}
	er = *(*int32)(unsafe.Add(a, uint32(k)+12))
	L = base.B2i32(er == 1)
	goto k
a0:
	ep = m.G35
	if bS == ep {
		fd = *(*float64)(unsafe.Add(a, uint32(k)+8))
		L = base.F64_eq(fd, float64(1))
		goto k
	}
	eq = m.Env.PyObject_RichCompare(m, k, bR, int32(2))
	a = m.M
	bT = Fn428(m, eq)
	a = m.M
	if 0 <= bT {
		L = bT
		goto k
	}
	ao = 3607
	ap = k
	goto P
aV:
	b2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b2 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b2 + 1
a1:
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b3
	ex = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	G = m.Env.PyObject_VectorcallMethod(m, ey, b+64, int32(-2147483647), b3)
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b4 {
		goto Q
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b5
	if b5 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Q:
	if G != 0 {
		goto a2
	}
	g = 3609
	h = c
	i = 0
	goto a
aW:
	bZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bZ == 0 {
		goto R
	}
	eu = m.G11
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = m.Env.PyErr_GivenExceptionMatches(m, bZ, ev)
	a = m.M
	if ew != 0 {
		goto a3
	}
	g = 3608
	h = c
	i = y
	goto a
R:
	b0 = 0
	b1 = Fn415(m, aI)
	a = m.M
	if b1 != 0 {
		q = f
		t = c
		u = b1
		v = b0
		goto b
	}
	g = 3608
	h = c
	i = b0
	goto a
a3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto R
a2:
	ez = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[22])))
	b6 = Fn551(m, G, eA, -1)
	a = m.M
	if 0 <= b6 {
		goto aX
	}
	ao = 3609
	ap = G
	goto P
aY:
	cx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cx {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cx + 1
a4:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aO
	eP = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	e = m.Env.PyObject_VectorcallMethod(m, eQ, b+64, int32(-2147483647), aO)
	a = m.M
	cy = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cy {
		goto S
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cz
	if cz != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
S:
	if e != 0 {
		goto a5
	}
	g = 3612
	h = c
	i = aO
	goto a
aZ:
	eD = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[30])))
	eE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(eE)+72))
	if cc == 0 {
		goto a6
	}
	eF = m.T0[cc].(func(*base.Module, int32, int32) int32)(m, c, cb)
	a = m.M
	z = eF
a7:
	aJ = 3610
	cd = 0
	if z != 0 {
		goto a8
	}
	U = 0
	V = f
	W = c
	I = l
	X = aJ
	Y = cd
	goto h
a6:
	eG = m.Env.PyObject_GetAttr(m, c, cb)
	a = m.M
	z = eG
	goto a7
a8:
	eH = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[31])))
	H = m.Env.PyNumber_Multiply(m, eI, z)
	a = m.M
	if H == 0 {
		U = z
		V = f
		W = c
		I = l
		X = aJ
		Y = cd
		goto h
	}
	ce = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ce {
		goto T
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cf
	if cf != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
T:
	cg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cg {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cg + 1
a9:
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aK
	eJ = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	O = m.Env.PyObject_VectorcallMethod(m, eK, b+64, int32(-2147483647), aK)
	a = m.M
	ch = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ch {
		goto U
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ci
	if ci != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
U:
	if O == 0 {
		U = aK
		V = f
		W = c
		I = l
		X = aJ
		Y = H
		goto h
	}
	eL = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eM = m.G43
	if eL == eM {
		goto ba
	}
	aN = 0
	cn = b + 64 | 4
	P = l
	co = -2147483645
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	eN = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eO
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	cp = Fn404(m, P, cn, co)
	a = m.M
	Fn373(m, aN)
	a = m.M
	cq = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cq {
		goto V
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cr
	if cr != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
V:
	cs = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cs {
		goto W
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ct
	if ct != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
W:
	cu = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cu {
		goto X
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cv
	if cv != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
X:
	cw = 0
	if cp != 0 {
		q = f
		t = c
		u = cp
		v = cw
		goto b
	}
	g = 3610
	h = c
	i = cw
	goto a
ba:
	aL = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < cj {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = cj + 1
bc:
	ck = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ck {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = ck + 1
bd:
	cl = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cl {
		goto Y
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cm
	if cm != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Y:
	aN = aM
	cn = b + 64
	P = aL
	co = 4
	goto bb
a5:
	cA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cA {
		goto Z
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cB
	if cB != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Z:
	cC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cC {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cC + 1
be:
	eR = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[24])))
	Q = Fn387(m, eS)
	a = m.M
	if Q == 0 {
		dk = 0
		dl = f
		dm = e
		dn = e
		do = 3613
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	eT = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	aq = m.Env.PyObject_VectorcallMethod(m, eU, b+64, int32(-2147483646), int32(0))
	a = m.M
	cD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cD {
		goto aa
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cE
	if cE != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aa:
	cF = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cF {
		goto ab
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cG
	if cG != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ab:
	if aq == 0 {
		g = 3613
		h = e
		i = 0
		goto a
	}
	cH = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cH {
		goto ac
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cI
	if cI != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
ac:
	cJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cJ {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cJ + 1
bf:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aP
	eV = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	ar = m.Env.PyObject_VectorcallMethod(m, eW, b+64, int32(-2147483647), aP)
	a = m.M
	cK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cK {
		goto ad
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cL
	if cL != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ad:
	if ar == 0 {
		g = 3614
		h = e
		i = aP
		goto a
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cM {
		goto ae
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cN
	if cN != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ae:
	cO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cO {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cO + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	eX = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	cP = 0
	j = m.Env.PyObject_VectorcallMethod(m, eY, b+64, int32(-2147483646), cP)
	a = m.M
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
	if j == 0 {
		g = 3615
		h = e
		i = cP
		goto a
	}
	cS = Fn635(m, j, d)
	a = m.M
	if !(0 <= cS) {
		dA = 3616
		goto y
	}
	if cS == 0 {
		goto bh
	}
	cT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cT {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cT + 1
	goto z
bh:
	cU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cU {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cU + 1
bi:
	as = 3618
	eZ = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[28])))
	n = Fn387(m, e0)
	a = m.M
	if n == 0 {
		goto C
	}
	cV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cV {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cV + 1
bj:
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cW
	e1 = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	s = m.Env.PyObject_VectorcallMethod(m, e2, b+64, int32(-2147483647), cW)
	a = m.M
	cX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cX {
		goto ag
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cY
	if cY != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ag:
	if s == 0 {
		goto ah
	}
	e3 = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[21])))
	cZ = 0
	R = Fn398(m, s, e4, 1, cZ)
	a = m.M
	if R == cZ {
		goto ah
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c0 {
		goto ai
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = c1
	if c1 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ai:
	e5 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	e6 = m.G43
	if e5 == e6 {
		goto bk
	}
	S = n
	c6 = b + 64 | 4
	aS = 0
	c7 = -2147483645
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aS
	c8 = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e8
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = R
	T = Fn404(m, S, c6, c7)
	a = m.M
	Fn373(m, aS)
	a = m.M
	c9 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < c9 {
		goto aj
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = da
	if da != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aj:
	db = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < db {
		goto ak
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dc
	if dc != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ak:
	if T == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = T
	e9 = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	dd = m.Env.PyObject_VectorcallMethod(m, fa, b+64, int32(-2147483645), int32(0))
	a = m.M
	de = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < de {
		goto al
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = df
	if df != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
al:
	dg = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dg {
		goto am
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dh
	if dh != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
am:
	if dd == 0 {
		goto bm
	}
	q = f
	t = e
	u = dd
	v = j
	goto b
ah:
	aT = 0
	di = *(*int32)(unsafe.Add(a, uint32(n)))
	if di <= 1073741823 {
		goto bn
	}
	A = d
	aa = f
	ab = e
	ac = j
	ad = s
	ae = as
	af = aT
	goto d
bk:
	aQ = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(n)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < c2 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = c2 + 1
bo:
	c3 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < c3 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = c3 + 1
bp:
	c4 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c4 {
		goto an
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c5
	if c5 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
an:
	S = aQ
	c6 = b + 64
	aS = aR
	c7 = 4
	goto bl
bm:
	dA = 3618
	goto y
bn:
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dj
	if dj != 0 {
		A = d
		aa = f
		ab = e
		ac = j
		ad = s
		ae = as
		af = aT
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	A = d
	aa = f
	ab = e
	ac = j
	ad = s
	ae = as
	af = aT
	goto d
}
func Fn1756(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, eq, b, ae, aY, aZ, bx, a0, by, a1, bz, a2, er, es, bA, et int32
	var af, bB, a3, bC, eu, ag, bD, a4, bE, ev, bF, ew, bG, a5, bH, ex int32
	var bI, ey, bJ, a6, bK, ez, ah, bL, a7, bM, eA, bN, eB, bO, a8, eC int32
	var ai, eD, eE, eF, aj, bP, bQ, ak, bR, bS, al, bT, a9, ba, bb, bU int32
	var eG, am, bV, bW, eH, an, bX, bY, eI, bZ, eJ, eK, eL, b0, eM, eN int32
	var eO, ao, b1, eP, b2, eQ, bc, eR, bd, c, k, be, o, bf, eS, b3 int32
	var b4, eT, bg, eU, H, b5, E, eV, b6, b7, b8, eW, eX, eY, ap, b9 int32
	var ca, aq, cb, cc, ar, cd, ce, as, cf, cg, at, ch, ci, au, cj, ck int32
	var cl, cm, eZ, e0, e1, cn, g, e2, p, e3, co, e4, e5, e6, I, bh int32
	var cp, bi, cq, cr, cs, ct, J, cu, bj, bk, bl, e7, e8, bm, cv, e9 int32
	var fa, bn, cw, cx, fb, fc, K, cy, av, cz, cA, fd, bo, fe, L, cB int32
	var cC, ff, fg, fh, cD, q, aw, cE, cF, cG, cH, cI, h, fi, fj, fk int32
	var fl, cJ, cK, cL, cM, fm, bp, fn, N, cN, cO, fo, fp, fq, cP, r int32
	var ax, cQ, cR, cS, cT, i, fr, fs, bq, cU, ft, fu, ay, fv, cV, cW int32
	var fw, cX, O, br, fx, cY, fy, fz, cZ, c0, az, c1, fA, c2, aA, c3 int32
	var c4, P, fB, fC, fD, fE, c5, c6, c7, c8, fF, fG, fH, aB, c9, aC int32
	var da, j, fI, bs, l, Q, fJ, fK, db, dc, d, e, fL, dd, de, fM int32
	var fN, fO, fP, fQ, df, bt, dg, dh, bu, fR, di, fS, fT, fU, fV, fW int32
	var fX, fY, fZ, f0, f1, f2, aD, dj, dk, dl, dm, s, t, n, dn, f3 int32
	var u, do, f4, f5, dp, dq, dr, v, f6, f7, R, ds, dt, du, f8, f9 int32
	var S, dv, dw, aE, dx, dy, dz, F, dA, dB, dC, ga, dD, dE, gb, gc int32
	var gd, dF, T, aF, aG, aH, aI, dG, dH, aJ, aK, aL, aM, dI, dJ, U int32
	var V, W, X, dK, dL, dM, dN, dO, dP, aN, dQ, dR, dS, dT, dU, dV int32
	var dW, dX, dY, dZ, bv, d0, d1, d2, w, x, y, z, A, d3, Y, B int32
	var G, Z, aa, C, d4, d5, d6, d7, d8, d9, aO, aP, aQ, ea, eb, D int32
	var f, aR, ec, ed, aS, ee, ef, aT, eg, eh, aU, ei, ej, aV, ek, el int32
	var aW, em, en, aX, eo, ep, ab, ac int32
	var bw, ge, gf, gg, gh int64
	var gi float64
	_, _, _, _, _, _ = eF, eV, eY, fE, fH, gd
	ad = 0
	eq = m.G0
	b = eq - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ad
	bw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bw
	ae = m.G1
	ge = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gh
	if l3 == ad {
		goto H
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aY < 0 {
		goto l
	}
	if aY == 0 {
		goto H
	}
	switch l2 {
	case 0:
		goto I
	case 1:
		goto J
	case 2:
		goto K
	case 3:
		goto aq
	default:
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 60525
	eV = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto as
	}
	b6 = E + 5792
at:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b6
	if l2 < 1 {
		goto au
	}
	b7 = 3
av:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b7
	if l2 < 1 {
		goto aw
	}
	b8 = E + 24710
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b8
	eW = m.G10
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = m.Env.PyErr_Format(m, eX, E+98279, b)
	a = m.M
f:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ap == 0 {
		goto m
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < b9 {
		goto m
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ca
	if ca != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
m:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aq == 0 {
		goto n
	}
	cb = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cb {
		goto n
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cc
	if cc != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
n:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ar == 0 {
		goto o
	}
	cd = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cd {
		goto o
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ce
	if ce != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
o:
	as = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if as == 0 {
		goto p
	}
	cf = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cf {
		goto p
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cg
	if cg != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
p:
	at = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if at == 0 {
		goto q
	}
	ch = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ch {
		goto q
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = ci
	if ci != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
q:
	au = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if au == 0 {
		goto r
	}
	cj = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cj {
		goto r
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = ck
	if ck != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
r:
	cl = m.G1
	Fn1639(m, cl+60156, 26, cl+787)
	a = m.M
	ab = 0
	ac = b
g:
	m.G0 = ac + 176
	return ab
h:
	aR = *(*int32)(unsafe.Add(a, uint32(f)+112))
	if aR == 0 {
		goto s
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ec {
		goto s
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = ed
	if ed != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
s:
	aS = *(*int32)(unsafe.Add(a, uint32(f)+116))
	if aS == 0 {
		goto t
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ee {
		goto t
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ef
	if ef != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
t:
	aT = *(*int32)(unsafe.Add(a, uint32(f)+120))
	if aT == 0 {
		goto u
	}
	eg = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eg {
		goto u
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eh
	if eh != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
u:
	aU = *(*int32)(unsafe.Add(a, uint32(f)+124))
	if aU == 0 {
		goto v
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ei {
		goto v
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = ej
	if ej != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
v:
	aV = *(*int32)(unsafe.Add(a, uint32(f)+128))
	if aV == 0 {
		goto w
	}
	ek = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ek {
		goto w
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = el
	if el != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
w:
	aW = *(*int32)(unsafe.Add(a, uint32(f)+132))
	if aW == 0 {
		goto x
	}
	em = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < em {
		goto x
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = en
	if en != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
x:
	aX = *(*int32)(unsafe.Add(a, uint32(f)+136))
	if aX == 0 {
		ab = D
		ac = f
		goto g
	}
	eo = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eo {
		ab = D
		ac = f
		goto g
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = ep
	if ep != 0 {
		ab = D
		ac = f
		goto g
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	ab = D
	ac = f
	goto g
L:
	ea = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ea {
		D = aO
		f = aP
		goto h
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eb
	if eb != 0 {
		D = aO
		f = aP
		goto h
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	D = aO
	f = aP
	goto h
i:
	d4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < d4 {
		goto M
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = d5
	if d5 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
M:
	if C == 0 {
		goto y
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < d6 {
		goto y
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = d7
	if d7 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
y:
	if B == 0 {
		goto z
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < d8 {
		goto z
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = d9
	if d9 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
z:
	if aa == 0 {
		D = Y
		f = Z
		goto h
	}
	aO = Y
	aP = Z
	aQ = aa
	goto L
a:
	d3 = m.G1
	Fn1639(m, d3+60156, A, d3+787)
	a = m.M
	Y = 0
	B = w
	G = x
	Z = b
	aa = y
	C = z
	goto i
N:
	d2 = 0
	w = d2
	x = g
	y = c
	z = d2
	A = 35
	goto a
O:
	w = d0
	x = h
	y = c
	z = 0
	A = d1
	goto a
P:
	d0 = 0
	d1 = 37
	goto O
Q:
	dZ = m.G1
	Fn1639(m, dZ+60156, 41, dZ+787)
	a = m.M
	bv = 0
	Y = bv
	B = bv
	G = i
	Z = b
	aa = c
	C = bv
	goto i
R:
	dY = m.G1
	Fn1639(m, dY+60156, dX, dY+787)
	a = m.M
	Y = 0
	B = dS
	G = dT
	Z = dU
	aa = dV
	C = dW
	goto i
S:
	dQ = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dQ {
		goto T
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dR
	if dR != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
T:
	dS = dK
	dT = dL
	dU = dM
	dV = dN
	dW = dO
	dX = dP
	goto R
j:
	X = 0
	if W == X {
		dS = X
		dT = U
		dU = b
		dV = c
		dW = X
		dX = V
		goto R
	}
	dK = X
	dL = U
	dM = b
	dN = c
	dO = X
	dP = V
	aN = W
	goto S
U:
	dI = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dI {
		U = aK
		V = aL
		W = aM
		goto j
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dJ
	if dJ != 0 {
		U = aK
		V = aL
		W = aM
		goto j
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	U = aK
	V = aL
	W = aM
	goto j
A:
	dG = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dG {
		goto V
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dH
	if dH != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
V:
	if aF == 0 {
		U = aG
		V = aH
		W = aI
		goto j
	}
	aJ = aF
	aK = aG
	aL = aH
	aM = aI
	goto U
b:
	fi = m.G31
	if o == fi {
		goto W
	}
	fj = m.G30
	if o == fj {
		goto W
	}
	fk = m.G5
	if o != fk {
		goto ay
	}
W:
	fl = m.G31
	cL = base.B2i32(o == fl)
az:
	if cL != 0 {
		goto aA
	}
	i = h
B:
	fr = m.G5
	if c != fr {
		goto aB
	}
	fs = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[41])))
	cU = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < cU {
		ay = bq
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = cU + 1
	ft = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[41])))
	ay = fu
aC:
	fv = m.G5
	cV = *(*int32)(unsafe.Add(a, uint32(fv)))
	if cV <= 1073741823 {
		goto aD
	}
	cW = 0
	s = cW
	t = cW
	n = ay
e:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eS
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dn
	f3 = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[42])))
	if u == dn {
		goto aE
	}
	do = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < do {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = do + 1
aF:
	f4 = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[43])))
	dp = m.Env.PyObject_Vectorcall(m, f5, b+144|4, int32(-2147483644), u)
	a = m.M
	dq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dq {
		goto X
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dr
	if dr != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
X:
	if dp != 0 {
		goto aG
	}
aE:
	w = s
	x = i
	y = n
	z = t
	A = 46
	goto a
Y:
	if cz != 0 {
		goto aH
	}
	h = g
	goto b
k:
	cz = base.B2i32(0 < av)
	goto Y
C:
	if K != 0 {
		goto aI
	}
	h = g
	goto b
aJ:
	fb = *(*int32)(unsafe.Add(a, uint32(k)+12))
	fc = *(*int32)(unsafe.Add(a, uint32(p)+12))
	K = fb - fc
	goto C
Z:
	cx = m.G1
	Fn1639(m, cx+60156, 33, cx+787)
	a = m.M
	aO = 0
	aP = b
	aQ = c
	goto L
D:
	e2 = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[44])))
	e3 = m.G5
	if p == e3 {
		goto aa
	}
	if k != p {
		goto aK
	}
	h = g
	goto b
aL:
	cm = m.Env.PyErr_Occurred(m)
	a = m.M
	if cm == 0 {
		goto aM
	}
	eZ = m.G11
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = m.Env.PyErr_GivenExceptionMatches(m, cm, e0)
	a = m.M
	if e1 == 0 {
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aM:
	cn = Fn1646(m, bg)
	a = m.M
	if cn == 0 {
		goto Z
	}
	g = cn
	goto D
E:
	eS = *(*int32)(unsafe.Add(a, uint32(b)+112))
	b3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b3 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b3 + 1
aN:
	b4 = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[45])))
	bg = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[46])))
	eU = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, eT, bg, eU)
	a = m.M
	if H == 0 {
		goto aL
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b5 {
		g = H
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = b5 + 1
	g = H
	goto D
H:
	switch l2 + -1 {
	case 0:
		a9 = ad
		ba = 0
		goto ab
	case 1:
		bS = ad
		goto ac
	case 2:
		goto aO
	default:
		goto ar
	}
l:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aj == 0 {
		goto f
	}
	bP = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bP {
		goto f
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = bQ
	if bQ != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	goto f
I:
	a2 = 0
	er = m.G1
	es = Fn1757(m, l3, l1+l2<<2, b+144, a2, b+112, l2, aY, er+60525, a2)
	a = m.M
	if es < a2 {
		goto l
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bA != 0 {
		a3 = bA
		goto aP
	}
	et = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[47])))
	bB = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bB {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bB + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = af
	a3 = af
aP:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bC != 0 {
		a4 = bC
		goto aR
	}
	eu = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[48])))
	bD = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bD {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bD + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ag
	a4 = ag
aR:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bE != 0 {
		a5 = bE
		goto aT
	}
	ev = m.G30
	bF = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < bF {
		goto aU
	}
	ew = m.G30
	*(*int32)(unsafe.Add(a, uint32(ew))) = bF + 1
aU:
	bG = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bG
	a5 = bG
aT:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bH != 0 {
		a6 = bH
		goto aV
	}
	ex = m.G5
	bI = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < bI {
		goto aW
	}
	ey = m.G5
	*(*int32)(unsafe.Add(a, uint32(ey))) = bI + 1
aW:
	bJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bJ
	a6 = bJ
aV:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bK != 0 {
		a7 = bK
		goto aX
	}
	ez = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[41])))
	bL = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bL {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bL + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ah
	a7 = ah
aX:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bM != 0 {
		a8 = bM
		goto aZ
	}
	eA = m.G5
	bN = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < bN {
		goto a0
	}
	eB = m.G5
	*(*int32)(unsafe.Add(a, uint32(eB))) = bN + 1
a0:
	bO = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bO
	a8 = bO
aZ:
	if l2 != 0 {
		bd = a4
		c = a6
		k = a7
		be = a3
		o = a5
		bf = a8
		goto E
	}
	eC = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if eC != 0 {
		bd = a4
		c = a6
		k = a7
		be = a3
		o = a5
		bf = a8
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	ai = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ai + 60525
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ai + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ai + 98896
	eD = m.G10
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = m.Env.PyErr_Format(m, eE, ai+98279, b+80)
	a = m.M
	goto l
J:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bz = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bz {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bz + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a1
	goto I
K:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	by = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < by {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = by + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a0
	goto J
aq:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bx {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bx + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aZ
	goto K
ab:
	bb = *(*int32)(unsafe.Add(a, uint32(l1)))
	bU = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < bU {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = bU + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bb
	if ba != 0 {
		bW = ba
		goto a5
	}
	eG = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[47])))
	bV = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bV {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bV + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = am
	bW = am
a5:
	if a9 != 0 {
		bY = a9
		goto a7
	}
	eH = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[48])))
	bX = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bX {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bX + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = an
	bY = an
a7:
	eI = m.G30
	bZ = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < bZ {
		goto a9
	}
	eJ = m.G30
	*(*int32)(unsafe.Add(a, uint32(eJ))) = bZ + 1
a9:
	eK = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eK
	eL = m.G5
	b0 = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < b0 {
		goto ba
	}
	eM = m.G5
	*(*int32)(unsafe.Add(a, uint32(eM))) = b0 + 1
ba:
	eN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = eN
	eO = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[41])))
	b1 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < b1 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = b1 + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ao
	eP = m.G5
	b2 = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < b2 {
		goto bc
	}
	eQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(eQ))) = b2 + 1
bc:
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bc
	eR = m.G30
	bd = bY
	c = bc
	k = ao
	be = bW
	o = eR
	bf = bc
	goto E
ac:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bT {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bT + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = al
	a9 = bS
	ba = al
	goto ab
aO:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bR {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bR + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ak
	bS = ak
	goto ac
as:
	b6 = E + 6863
	goto at
au:
	b7 = 1
	goto av
aw:
	b8 = E + 98896
	goto ax
ad:
	cw = 0
	if cw <= bn {
		cz = bn
		goto Y
	}
	w = cw
	x = g
	y = c
	z = 0
	A = 34
	goto a
aa:
	e9 = m.Env.PyObject_RichCompare(m, k, p, int32(4))
	a = m.M
	fa = Fn1759(m, e9)
	a = m.M
	bn = fa
	goto ad
aK:
	co = *(*int32)(unsafe.Add(a, uint32(k)+4))
	e4 = m.G35
	if co == e4 {
		e5 = Fn1758(m, k, p)
		a = m.M
		bn = e5
		goto ad
	}
	e6 = m.G36
	if co != e6 {
		goto aa
	}
	I = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if I != bh {
		goto bf
	}
	J = int32(uint32(I) >> 3)
bg:
	if J != 0 {
		goto bh
	}
	h = g
	goto b
bf:
	cp = 3
	bi = I & cp
	cq = bh & cp
	if !(uint32(bi) <= uint32(cq)) {
		av = -1
		goto k
	}
	if !(uint32(cq) <= uint32(bi)) {
		av = 1
		goto k
	}
	cr = 3
	cs = int32(uint32(I) >> (uint(cr) % 32))
	ct = (cs - int32(uint32(bh)>>(uint(cr)%32))) * (1 - bi)
	if ct != 0 {
		av = ct
		goto k
	}
	J = cs
	goto bg
bh:
	if J == 1 {
		goto aJ
	}
	cu = J<<2 + 8
	bj = k + cu
	bk = J
	bl = p + cu
bi:
	e7 = *(*int32)(unsafe.Add(a, uint32(bj)))
	e8 = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = e7 - e8
	if uint32(bk) < 2 {
		K = bm
		goto C
	}
	cv = -4
	if bm == 0 {
		bj = bj + cv
		bk = bk + -1
		bl = bl + cv
		goto bi
	}
	K = bm
	goto C
aI:
	if I&2 != 0 {
		goto bj
	}
	cy = K
bk:
	av = cy
	goto k
bj:
	cy = 0 - K
	goto bk
aH:
	cA = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[45])))
	bo = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[49])))
	fe = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, fd, bo, fe)
	a = m.M
	if L == 0 {
		goto bl
	}
	cB = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cB {
		q = L
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = cB + 1
	q = L
ae:
	aw = Fn1760(m, g, q)
	a = m.M
	if aw != 0 {
		goto bm
	}
	cE = 0
	T = q
	aF = cE
	aG = g
	aH = 35
	aI = cE
	goto A
bl:
	cC = m.Env.PyErr_Occurred(m)
	a = m.M
	if cC == 0 {
		goto bn
	}
	ff = m.G11
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	fh = m.Env.PyErr_GivenExceptionMatches(m, cC, fg)
	a = m.M
	if fh == 0 {
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bn:
	cD = Fn1646(m, bo)
	a = m.M
	if cD == 0 {
		goto N
	}
	q = cD
	goto ae
bm:
	cF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cF {
		goto af
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cG
	if cG != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
af:
	cH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cH {
		h = aw
		goto b
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cI
	if cI != 0 {
		h = aw
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = aw
	goto b
ay:
	cJ = 0
	cK = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if cJ <= cK {
		cL = cK
		goto az
	}
	d0 = cJ
	d1 = 36
	goto O
aA:
	cM = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[45])))
	bp = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[50])))
	fn = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, fm, bp, fn)
	a = m.M
	if N == 0 {
		goto bo
	}
	cN = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cN {
		r = N
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = cN + 1
	r = N
ag:
	ax = Fn1760(m, h, r)
	a = m.M
	if ax != 0 {
		goto bp
	}
	aJ = r
	aK = h
	aL = 37
	aM = 0
	goto U
bo:
	cO = m.Env.PyErr_Occurred(m)
	a = m.M
	if cO == 0 {
		goto bq
	}
	fo = m.G11
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	fq = m.Env.PyErr_GivenExceptionMatches(m, cO, fp)
	a = m.M
	if fq == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bq:
	cP = Fn1646(m, bp)
	a = m.M
	if cP == 0 {
		goto P
	}
	r = cP
	goto ag
bp:
	cQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cQ {
		goto ah
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cR
	if cR != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ah:
	cS = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cS {
		i = ax
		goto B
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cT
	if cT != 0 {
		i = ax
		goto B
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	i = ax
	goto B
ai:
	dB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dB {
		goto aj
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dC
	if dC != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aj:
	ga = Fn1762(m)
	a = m.M
	if ga != 0 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dA
	dD = m.G1
	if l != 0 {
		goto bs
	}
	dE = 24710
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dD + dE
	gb = m.G25
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	gd = m.Env.PyErr_Format(m, gc, dD+49421, b+64)
	a = m.M
br:
	if l == 0 {
		goto Q
	}
	dF = 0
	T = l
	aF = dF
	aG = i
	aH = 41
	aI = dF
	goto A
c:
	w = e
	x = i
	y = c
	z = d
	A = F
	goto a
F:
	f6 = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[51])))
	R = m.Env.PyUnicode_Concat(m, f7, v)
	a = m.M
	if R != 0 {
		goto bu
	}
	dK = e
	dL = i
	dM = b
	dN = c
	dO = d
	dP = 43
	aN = v
	goto S
ak:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	s = dl
	t = dk
	n = dm
	goto e
aB:
	br = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(br)+87)))
	if fx&4 != 0 {
		goto bv
	}
	cY = 0
	s = cY
	t = cY
	n = c
	goto e
aD:
	fw = m.G5
	cX = cV + -1
	*(*int32)(unsafe.Add(a, uint32(fw))) = cX
	O = 0
	if cX == O {
		dk = O
		dl = O
		dm = ay
		goto ak
	}
	s = O
	t = O
	n = ay
	goto e
bv:
	fy = m.G21
	if br == fy {
		goto bw
	}
	fz = m.G20
	if br != fz {
		goto bx
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cZ != 2 {
		P = cZ
		goto al
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	az = *(*int32)(unsafe.Add(a, uint32(c0)))
	c1 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < c1 {
		c2 = c0
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = c1 + 1
	fA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	c2 = fA
by:
	aA = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < c3 {
		d = az
		e = aA
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = c3 + 1
	d = az
	e = aA
d:
	fL = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[52])))
	if d == dd {
		goto bz
	}
	de = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fM = m.G36
	if de != fM {
		goto bA
	}
	fN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if fN&-6 != 8 {
		goto am
	}
	fO = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bt = base.B2i32(fO != 3)
an:
	if bt != 0 {
		goto bB
	}
bz:
	dg = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dg {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dg + 1
bC:
	dh = *(*int32)(unsafe.Add(a, uint32(c)))
	if dh <= 1073741823 {
		goto bD
	}
	s = e
	t = d
	n = e
	goto e
bx:
	j = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if j == 0 {
		goto Q
	}
	fI = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(fI)+112))
	l = m.T0[bs].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if l != 0 {
		goto bE
	}
	dA = 0
	goto ai
bF:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	c9 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < c9 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = c9 + 1
bG:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+20))
	da = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < da {
		d = aB
		e = aC
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = da + 1
	d = aB
	e = aC
	goto d
al:
	if P < 3 {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	fB = m.G1
	fC = m.G25
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = m.Env.PyErr_Format(m, fD, fB+98363, b+32)
	a = m.M
	c5 = 0
	w = c5
	x = i
	y = c
	z = c5
	A = 41
	goto a
bw:
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if c4 == 2 {
		goto bF
	}
	P = c4
	goto al
bH:
	c6 = 0
	if P < c6 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = P
	c7 = m.G1
	if P != 0 {
		goto bJ
	}
	c8 = 24710
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c7 + c8
	fF = m.G25
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	fH = m.Env.PyErr_Format(m, fG, c7+49421, b+48)
	a = m.M
bI:
	w = c6
	x = i
	y = c
	z = 0
	A = 41
	goto a
bJ:
	c8 = 98896
	goto bK
bE:
	Q = m.T0[bs].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if Q == 0 {
		dA = 1
		goto ai
	}
	fJ = m.T0[bs].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	fK = Fn1761(m, fJ)
	a = m.M
	if !(0 <= fK) {
		T = l
		aF = Q
		aG = i
		aH = 41
		aI = j
		goto A
	}
	db = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < db {
		d = l
		e = Q
		goto d
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dc
	if dc != 0 {
		d = l
		e = Q
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	d = l
	e = Q
	goto d
bD:
	dj = dh + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dj
	if dj != 0 {
		s = e
		t = d
		n = e
		goto e
	}
	dk = d
	dl = e
	dm = e
	goto ak
G:
	if aD != 0 {
		v = aD
		goto F
	}
	F = 43
	goto c
bL:
	fW = m.G35
	if bu != fW {
		goto bM
	}
	fX = m.G35
	fY = *(*int32)(unsafe.Add(a, uint32(fX)+44))
	fZ = m.T0[fY].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	aD = fZ
	goto G
am:
	fT = m.G36
	fU = *(*int32)(unsafe.Add(a, uint32(fT)+44))
	fV = m.T0[fU].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	aD = fV
	goto G
bB:
	bu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fR = m.G17
	if bu != fR {
		goto bN
	}
	di = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < di {
		v = d
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = di + 1
	v = d
	goto F
bA:
	fP = m.G35
	if de == fP {
		gi = *(*float64)(unsafe.Add(a, uint32(d)+8))
		bt = base.F64_ne(gi, float64(3))
		goto an
	}
	fQ = m.Env.PyObject_RichCompare(m, d, dd, int32(3))
	a = m.M
	df = Fn1759(m, fQ)
	a = m.M
	if 0 <= df {
		bt = df
		goto an
	}
	F = 42
	goto c
bN:
	fS = m.G36
	if bu != fS {
		goto bL
	}
	goto am
bM:
	f0 = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[53])))
	f2 = m.Env.PyObject_Format(m, d, f1)
	a = m.M
	aD = f2
	goto G
aG:
	Y = dp
	B = s
	G = i
	Z = b
	aa = n
	C = t
	goto i
bu:
	ds = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ds {
		goto ao
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dt
	if dt != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ao:
	du = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = du
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = R
	f8 = m.G25
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	S = Fn1637(m, f9, b+148, -2147483647, du)
	a = m.M
	dv = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dv {
		goto ap
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dw
	if dw != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ap:
	aE = 43
	if S == 0 {
		F = aE
		goto c
	}
	dx = 0
	Fn1672(m, S, dx, dx)
	a = m.M
	dy = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dy {
		F = aE
		goto c
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dz
	if dz != 0 {
		F = aE
		goto c
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	F = aE
	goto c
bs:
	dE = 98896
	goto bt
}
func Fn2365(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dB, b, aQ, dC, S, aR, as, aS, at, aT, au, dD, dE, av, aU, aw int32
	var aV, T, dF, dG, dH, ax, dI, dJ, aW, ay, az, aX, dK, aY, aZ, aA int32
	var C, D, dL, dM, dN, dO, a0, i, c, U, H, dP, aB, w, dQ, a1 int32
	var aC, a2, aD, a3, dR, x, e, f, dS, a4, dT, a5, dU, dV, d, a6 int32
	var dW, dX, y, a7, dY, dZ, I, a8, a9, ba, bb, bc, bd, aE, be, bf int32
	var bg, bh, d0, d1, g, bi, bj, bk, V, d2, d3, d4, d5, bl, bm, bn int32
	var bo, bp, bq, d6, aF, d7, J, br, bs, d8, d9, ea, bt, bu, bv, z int32
	var bw, W, aG, bx, by, l, eb, bz, ec, bA, ed, ee, A, bB, bC, ef int32
	var eg, eh, K, bD, bE, bF, bG, aH, bH, bI, bJ, bK, bL, bM, bN, bO int32
	var bP, p, q, bQ, X, bR, bS, bT, bU, bV, n, bW, ei, B, r, ej int32
	var bX, ek, el, em, en, eo, aI, bY, bZ, aJ, ep, b0, aK, b1, eq, er int32
	var aL, b2, h, b3, b4, aM, es, et, j, b5, b6, Y, eu, ev, ew, ex int32
	var b7, b8, b9, ca, cb, cc, Z, ey, ez, k, cd, ce, eA, eB, eC, eD int32
	var cf, cg, ch, ci, cj, ck, eE, cl, eF, cm, eG, eH, E, cn, eI, eJ int32
	var aa, co, cp, cq, cr, cs, ct, s, t, u, L, ab, cu, cv, cw, cx int32
	var cy, o, aN, eK, cz, cA, cB, cC, ac, cD, cE, cF, cG, ad, cH, cI int32
	var cJ, ae, cK, cL, cM, cN, cO, cP, cQ, cR, aO, cS, N, cT, aP, cU int32
	var O, P, cV, cW, cX, cY, af, cZ, c0, c1, c2, c3, c4, F, ag, ah int32
	var eL, eM, ai, c5, c6, c7, c8, c9, da, v, db, aj, dc, dd, de, df int32
	var dg, dh, ak, di, dj, al, dk, dl, am, dm, dn, do, dp, dq, dr, G int32
	var an, ds, dt, ao, du, dv, Q, ap, eN, eO, eP, aq, dw, dx, ar, dy int32
	var dz, dA, R int32
	var eQ int64
	_, _, _ = dH, eM, eP
	dB = m.G0
	b = dB - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aQ = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dC
	eQ = *(*int64)(unsafe.Add(a, uint32(aQ)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eQ
	if l3 == 0 {
		goto N
	}
	S = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if S < 0 {
		goto f
	}
	if S == 0 {
		goto N
	}
	aR = l1 + l2<<2
	switch l2 {
	case 0:
		goto at
	case 1:
		goto O
	case 2:
		goto au
	default:
	}
av:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = T + 40172
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T + 24710
	dF = m.G10
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = m.Env.PyErr_Format(m, dG, T+98279, b)
	a = m.M
g:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ar == 0 {
		goto o
	}
	dy = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dy {
		goto o
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dz
	if dz != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
o:
	dA = m.G1
	Fn1958(m, dA+40096, 624, dA+1003)
	a = m.M
	R = 0
h:
	m.G0 = b + 112
	return R
f:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aq == 0 {
		goto g
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dw {
		goto g
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dx
	if dx != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ap + 40172
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ap + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ap + 24710
	eN = m.G10
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	eP = m.Env.PyErr_Format(m, eO, ap+98279, b+32)
	a = m.M
	goto f
aw:
	Q = C + 2
	goto d
ax:
	Q = C + 3
	goto d
i:
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = U
	H = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dP = *(*int32)(unsafe.Add(a, uint32(H)+92))
	aB = dP
ay:
	w = *(*int32)(unsafe.Add(a, uint32(aB)))
	if w == 0 {
		goto az
	}
	dQ = m.G5
	if w != dQ {
		goto aA
	}
az:
	a1 = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	if a1 != 0 {
		aB = a1
		goto ay
	}
	aC = 0
	x = aC
	e = aC
	f = aC
aB:
	dS = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[56])))
	dT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(dT)+72))
	if a5 == 0 {
		goto aC
	}
	dU = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, c, a4)
	a = m.M
	d = dU
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	if d != 0 {
		goto aE
	}
	z = 626
c:
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bw
	p = bw
	q = z
j:
	bQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bQ
	X = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if X == bQ {
		goto p
	}
	bR = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bR {
		goto p
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bS
	if bS != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
p:
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bT
	if p == bT {
		n = q
		goto k
	}
	bU = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bU {
		n = q
		goto k
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bV
	if bV != 0 {
		n = q
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	n = q
k:
	bW = *(*int32)(unsafe.Add(a, uint32(H)+88))
	ei = m.G11
	if bW == 0 {
		v = n
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	r = *(*int32)(unsafe.Add(a, uint32(ei)))
	if B == r {
		goto q
	}
	ej = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(ej)+84))
	if bX&67108864 == 0 {
		goto aF
	}
	ek = Fn1976(m, B, r)
	a = m.M
	aL = ek
P:
	if aL == 0 {
		v = n
		goto a
	}
q:
	b2 = m.G1
	Fn1958(m, b2+40096, n, b2+1003)
	a = m.M
	Fn1959(m, H, b+108, b+104, b+100)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+104))
	b3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b3 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = b3 + 1
aG:
	b4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b4 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b4 + 1
aH:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aM
	es = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	j = m.Env.PyObject_VectorcallMethod(m, et, b+64, int32(-2147483647), aM)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b5 {
		goto Q
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b6
	if b6 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Q:
	Y = 631
	if j != 0 {
		goto aI
	}
	s = 0
	t = aM
	u = Y
l:
	L = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ab
	if t == ab {
		goto r
	}
	cu = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cu {
		goto r
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cv
	if cv != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
r:
	if s == 0 {
		goto s
	}
	cw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cw {
		goto s
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cx
	if cx != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	cy = *(*int32)(unsafe.Add(a, uint32(L)+92))
	o = *(*int32)(unsafe.Add(a, uint32(cy)))
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(cy))) = aN
	if o == aN {
		goto aJ
	}
	eK = m.G5
	if o != eK {
		goto aK
	}
aJ:
	if o != 0 {
		goto aL
	}
t:
	cU = 0
	O = cU
	P = cU
	cV = aN
aM:
	Fn1959(m, L, b+96, b+92, b+88)
	a = m.M
	cW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cW {
		goto R
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cX
	if cX != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
R:
	cY = *(*int32)(unsafe.Add(a, uint32(L)+92))
	af = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = cV
	if af == 0 {
		goto u
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cZ {
		goto u
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = c0
	if c0 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
u:
	if P == 0 {
		goto v
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < c1 {
		goto v
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = c2
	if c2 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
v:
	if O == 0 {
		goto w
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < c3 {
		goto w
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = c4
	if c4 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
w:
	F = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ah == 0 {
		goto S
	}
	eL = *(*int32)(unsafe.Add(a, uint32(ah)+20))
	if eL == F {
		goto S
	}
	eM = m.Env.PyException_SetTraceback(m, ah, F)
	a = m.M
S:
	ai = *(*int32)(unsafe.Add(a, uint32(L)+88))
	*(*int32)(unsafe.Add(a, uint32(L)+88)) = ah
	if ai == 0 {
		goto x
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < c5 {
		goto x
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = c6
	if c6 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
x:
	if ag == 0 {
		goto y
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < c7 {
		goto y
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = c8
	if c8 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
y:
	if F == 0 {
		v = u
		goto a
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < c9 {
		v = u
		goto a
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = da
	if da != 0 {
		v = u
		goto a
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	v = u
a:
	db = *(*int32)(unsafe.Add(a, uint32(H)+92))
	aj = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(db))) = x
	if aj == 0 {
		goto z
	}
	dc = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dc {
		goto z
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dd
	if dd != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
z:
	if e == 0 {
		goto A
	}
	de = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < de {
		goto A
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = df
	if df != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	if f == 0 {
		goto B
	}
	dg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dg {
		goto B
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dh
	if dh != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ak == 0 {
		goto C
	}
	di = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < di {
		goto C
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dj
	if dj != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
C:
	al = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if al == 0 {
		goto D
	}
	dk = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dk {
		goto D
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dl
	if dl != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
D:
	am = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if am == 0 {
		goto E
	}
	dm = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dm {
		goto E
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dn
	if dn != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
E:
	do = m.G1
	Fn1958(m, do+40096, v, do+1003)
	a = m.M
	G = 0
T:
	an = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if an == 0 {
		goto F
	}
	ds = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ds {
		goto F
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dt
	if dt != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
F:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ao == 0 {
		R = G
		goto h
	}
	du = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < du {
		R = G
		goto h
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dv
	if dv != 0 {
		R = G
		goto h
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	R = G
	goto h
U:
	aW = (2 - l2) & 3
	if aW == 0 {
		aA = l2
		goto aN
	}
	ay = l2
	az = b + 56 + l2<<2
	aX = aW
aO:
	dK = *(*int32)(unsafe.Add(a, uint32(az)))
	if dK == 0 {
		Q = ay
		goto d
	}
	aY = ay + 1
	aZ = aX + -1
	if aZ != 0 {
		ay = aY
		az = az + 4
		aX = aZ
		goto aO
	}
	aA = aY
aN:
	if uint32(l2+1) < 3 {
		goto i
	}
	C = aA
	D = b + 56 + aA<<2
aP:
	dL = *(*int32)(unsafe.Add(a, uint32(D)))
	if dL == 0 {
		Q = C
		goto d
	}
	dM = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if dM != 0 {
		goto aQ
	}
	Q = C + 1
	goto d
at:
	ax = 0
	dI = m.G1
	dJ = Fn2256(m, l3, aR, b+64, ax, b+56, l2, S, dI+40172, ax)
	a = m.M
	if dJ < ax {
		goto f
	}
	goto U
N:
	if l2 != 2 {
		goto av
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	aU = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aU {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aU + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < aV {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = aV + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aw
	goto i
O:
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aT {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aT + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = at
	au = 0
	dD = m.G1
	dE = Fn2256(m, l3, aR, b+64, au, b+56, l2, S, dD+40172, au)
	a = m.M
	if dE < au {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto U
au:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aS {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aS + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = as
	goto O
aQ:
	dN = *(*int32)(unsafe.Add(a, uint32(D+8)))
	if dN == 0 {
		goto aw
	}
	dO = *(*int32)(unsafe.Add(a, uint32(D+12)))
	if dO == 0 {
		goto ax
	}
	a0 = C + 4
	if a0 != 2 {
		C = a0
		D = D + 16
		goto aP
	}
	goto i
aA:
	a2 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a2 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = a2 + 1
aV:
	aD = *(*int32)(unsafe.Add(a, uint32(w)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < a3 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = a3 + 1
aW:
	dR = m.Env.PyException_GetTraceback(m, w)
	a = m.M
	x = w
	e = aD
	f = dR
	goto aB
aC:
	dV = m.Env.PyObject_GetAttr(m, c, a4)
	a = m.M
	d = dV
	goto aD
b:
	dp = m.G5
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < dq {
		G = dp
		goto T
	}
	dr = m.G5
	*(*int32)(unsafe.Add(a, uint32(dr))) = dq + 1
	G = dr
	goto T
V:
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
W:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	p = bP
	q = 628
	goto j
m:
	if e == 0 {
		goto G
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bJ {
		goto G
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bK
	if bK != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
G:
	if x == 0 {
		goto H
	}
	bL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bL {
		goto H
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bM
	if bM != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
H:
	if f == 0 {
		goto b
	}
	bN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bN {
		goto b
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bO
	if bO != 0 {
		goto b
	}
	goto V
I:
	eb = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[58])))
	ec = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(ec)+72))
	if bA == 0 {
		goto aX
	}
	ed = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, l, bz)
	a = m.M
	A = ed
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = A
	if A == 0 {
		bP = l
		goto W
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bB {
		goto X
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bC
	if bC != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
X:
	ef = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ef
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	eg = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	K = m.Env.PyObject_VectorcallMethod(m, eh, b+64, int32(-2147483644), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = K
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bD {
		goto Y
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bE
	if bE != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	bF = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bF {
		goto Z
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bG
	if bG != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
Z:
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aH
	if K == aH {
		bP = aH
		goto W
	}
	bH = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bH {
		goto m
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bI
	if bI != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto m
aZ:
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = W
	aG = 626
	bx = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bx {
		p = W
		q = aG
		goto j
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = by
	if by != 0 {
		p = W
		q = aG
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	p = W
	q = aG
	goto j
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a6 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a6 + 1
a0:
	dW = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dW
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	dX = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[60])))
	if y == 0 {
		goto aZ
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a7 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = a7 + 1
a1:
	dY = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[61])))
	I = m.Env.PyObject_VectorcallMethod(m, dZ, b+64, int32(-2147483647), y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a8 {
		goto aa
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a9
	if a9 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aa:
	ba = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ba {
		goto ab
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bb
	if bb != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ab:
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bc {
		goto ac
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bd
	if bd != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ac:
	if I == 0 {
		aE = 0
		*(*int32)(unsafe.Add(a, uint32(b)+104)) = aE
		*(*int32)(unsafe.Add(a, uint32(b)+108)) = aE
		*(*int32)(unsafe.Add(a, uint32(b)+100)) = aE
		n = 626
		goto k
	}
	be = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < be {
		goto ad
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bf
	if bf != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bg {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bg + 1
a2:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bh
	d0 = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	g = m.Env.PyObject_VectorcallMethod(m, d1, b+64, int32(-2147483647), bh)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bi {
		goto ae
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bj
	if bj != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ae:
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bk
	V = 627
	if g == bk {
		z = V
		goto c
	}
	d2 = m.G31
	if g == d2 {
		goto af
	}
	d3 = m.G30
	if g == d3 {
		goto af
	}
	d4 = m.G5
	if g != d4 {
		goto a3
	}
af:
	d5 = m.G31
	bm = base.B2i32(g == d5)
a4:
	bn = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bn {
		goto ag
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bo
	if bo != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	if bm != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bp {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bp + 1
a5:
	bq = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[62])))
	aF = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[63])))
	d7 = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, d6, aF, d7)
	a = m.M
	if J == 0 {
		goto a6
	}
	br = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < br {
		l = J
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = br + 1
	l = J
	goto I
a7:
	bu = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bu {
		z = V
		goto c
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bv
	if bv != 0 {
		z = V
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	z = V
	goto c
a3:
	bl = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if bl < 0 {
		goto a7
	}
	bm = bl
	goto a4
a6:
	bs = m.Env.PyErr_Occurred(m)
	a = m.M
	if bs == 0 {
		goto ah
	}
	d8 = m.G11
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = m.Env.PyErr_GivenExceptionMatches(m, bs, d9)
	a = m.M
	if ea != 0 {
		goto a8
	}
	z = 628
	goto c
ah:
	bt = Fn1978(m, aF)
	a = m.M
	if bt != 0 {
		l = bt
		goto I
	}
	z = 628
	goto c
a8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ah
aX:
	ee = m.Env.PyObject_GetAttr(m, l, bz)
	a = m.M
	A = ee
	goto aY
aF:
	el = *(*int32)(unsafe.Add(a, uint32(B)+4))
	em = *(*int32)(unsafe.Add(a, uint32(el)+84))
	if -1 < em {
		goto n
	}
	if -1 < bX {
		goto n
	}
	en = *(*int32)(unsafe.Add(a, uint32(B)+84))
	if en&1073741824 == 0 {
		goto n
	}
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if eo&64 == 0 {
		goto n
	}
	aI = *(*int32)(unsafe.Add(a, uint32(B)+172))
	if aI == 0 {
		goto a9
	}
	bY = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	if bY < 1 {
		v = n
		goto a
	}
	bZ = bY
	aJ = aI + 16
ba:
	ep = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if ep == r {
		goto q
	}
	b0 = bZ + -1
	if b0 == 0 {
		v = n
		goto a
	}
	bZ = b0
	aJ = aJ + 4
	goto ba
n:
	er = m.Env.PyErr_GivenExceptionMatches(m, B, r)
	a = m.M
	aL = er
	goto P
a9:
	aK = B
bb:
	if aK == 0 {
		goto bc
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(aK)+128))
	if b1 != r {
		aK = b1
		goto bb
	}
	goto q
bc:
	eq = m.G14
	aL = base.B2i32(r == eq)
	goto P
aK:
	aO = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cS {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = cS + 1
bd:
	N = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if N != 0 {
		goto be
	}
	aP = 0
ai:
	O = aP
	P = aO
	cV = o
	goto aM
aL:
	cQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cQ {
		goto t
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cR
	if cR != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto t
e:
	cB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cB {
		goto aj
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cC
	if cC != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aj:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ac == 0 {
		goto J
	}
	cD = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cD {
		goto J
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cE
	if cE != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
J:
	cF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cF {
		goto ak
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cG
	if cG != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ak:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ad == 0 {
		goto K
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cH {
		goto K
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cI
	if cI != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
K:
	cJ = *(*int32)(unsafe.Add(a, uint32(H)+92))
	ae = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = x
	if ae == 0 {
		goto L
	}
	cK = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cK {
		goto L
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cL
	if cL != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
L:
	if e == 0 {
		goto M
	}
	cM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cM {
		goto M
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cN
	if cN != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
M:
	if f == 0 {
		goto b
	}
	cO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cO {
		goto b
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cP
	if cP == 0 {
		goto V
	}
	goto b
bf:
	cz = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cz {
		goto e
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cA
	if cA != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	goto e
aI:
	eu = m.G31
	if j == eu {
		goto al
	}
	ev = m.G30
	if j == ev {
		goto al
	}
	ew = m.G5
	if j != ew {
		goto bg
	}
al:
	ex = m.G31
	b9 = base.B2i32(j == ex)
bh:
	ca = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ca {
		goto am
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cb
	if cb != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
am:
	if b9 != 0 {
		goto e
	}
	cc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cc {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cc + 1
bi:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Z
	ey = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	k = m.Env.PyObject_VectorcallMethod(m, ez, b+64, int32(-2147483647), Z)
	a = m.M
	cd = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cd {
		goto an
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ce
	if ce != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
an:
	if k == 0 {
		cs = Z
		ct = Y
		goto ao
	}
	eA = m.G31
	if k == eA {
		goto ap
	}
	eB = m.G30
	if k == eB {
		goto ap
	}
	eC = m.G5
	if k != eC {
		goto bj
	}
ap:
	eD = m.G31
	ch = base.B2i32(k == eD)
bk:
	ci = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ci {
		goto aq
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cj
	if cj != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aq:
	if ch != 0 {
		goto e
	}
	ck = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ck {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ck + 1
bl:
	eE = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[65])))
	eF = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(eF)+72))
	if cm == 0 {
		goto bm
	}
	eG = m.T0[cm].(func(*base.Module, int32, int32) int32)(m, i, cl)
	a = m.M
	E = eG
bn:
	cn = 632
	if E != 0 {
		goto bo
	}
	s = Z
	t = c
	u = cn
	goto l
bg:
	b7 = 0
	b8 = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if b8 < b7 {
		s = j
		t = b7
		u = Y
		goto l
	}
	b9 = b8
	goto bh
ao:
	s = cs
	t = 0
	u = ct
	goto l
bj:
	cf = 0
	cg = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if cf <= cg {
		ch = cg
		goto bk
	}
	s = k
	t = cf
	u = Y
	goto l
bm:
	eH = m.Env.PyObject_GetAttr(m, i, cl)
	a = m.M
	E = eH
	goto bn
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	eI = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aa = m.Env.PyObject_VectorcallMethod(m, eJ, b+64, int32(-2147483645), int32(0))
	a = m.M
	co = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < co {
		goto ar
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cp
	if cp != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ar:
	cq = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cq {
		goto as
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cr
	if cr != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
as:
	if aa != 0 {
		goto bf
	}
	cs = 0
	ct = cn
	goto ao
be:
	cT = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cT {
		aP = N
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = cT + 1
	aP = N
	goto ai
}
func Fn4266(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dr, b, aH, ds, af, aI, an, aJ, ao, aK, dt, du, ap, aL, aq, aM int32
	var ag, dv, dw, dx, dy, dz, aN, ar, as, aO, dA, aP, aQ, at, I, J int32
	var dB, dC, dD, dE, aR, aS, w, d, dF, au, dG, P, aT, aU, dH, dI int32
	var dJ, aV, i, dK, aW, dL, aX, dM, dN, y, aY, aZ, ah, a0, a1, a2 int32
	var dO, a3, dP, a4, dQ, dR, h, a5, dS, av, dT, Q, a6, a7, dU, dV int32
	var dW, a8, j, dX, a9, dY, ba, dZ, d0, z, bb, bc, bd, be, bf, bg int32
	var bh, bi, d1, aw, d2, R, bj, bk, d3, d4, d5, bl, k, d6, bm, d7 int32
	var bn, d8, d9, A, bo, bp, bq, br, bs, bt, ea, bu, eb, bv, ec, ed int32
	var l, bw, ee, ax, ef, S, bx, by, eg, eh, ei, bz, n, ej, bA, ek int32
	var bB, el, em, B, bC, bD, bE, bF, bG, bH, bI, bJ, en, ay, eo, T int32
	var bK, bL, ep, eq, er, bM, o, es, bN, et, bO, eu, ev, C, bP, bQ int32
	var bR, bS, bT, bU, ew, bV, ex, bW, ey, ez, p, bX, eA, az, eB, U int32
	var bY, bZ, eC, eD, eE, b0, q, eF, b1, eG, b2, eH, eI, D, b3, b4 int32
	var b5, b6, b7, b8, b9, ca, eJ, aA, eK, V, cb, cc, eL, eM, eN, cd int32
	var r, eO, ce, eP, cf, eQ, eR, E, cg, ch, ci, cj, ck, cl, eS, cm int32
	var eT, cn, eU, eV, s, co, eW, aB, eX, W, cp, cq, eY, eZ, e0, cr int32
	var t, e1, cs, e2, ct, e3, e4, F, cu, cv, cw, cx, cy, cz, cA, cB int32
	var e5, aC, e6, X, cC, cD, e7, e8, e9, cE, u, fa, cF, fb, cG, fc int32
	var fd, G, cH, cI, cJ, cK, cL, cM, fe, cN, ff, cO, fg, fh, cP, fi int32
	var v, cQ, fj, cR, fk, cS, fl, fm, K, fn, fo, x, cT, cU, cV, cW int32
	var cX, fp, fq, cY, fr, fs, ft, fu, fv, fw, Y, cZ, c0, c1, c2, c3 int32
	var c4, c5, c6, c7, c8, c9, da, aD, aE, L, N, H, db, dc, e, f int32
	var g, dd, de, Z, aa, ab, ac, df, dg, aF, aG, c, dh, O, ai, di int32
	var dj, aj, dk, dl, ad, ak, fx, fy, fz, al, dm, dn, am, do, dp, dq int32
	var ae int32
	var fA int64
	_, _, _ = dx, fu, fz
	dr = m.G0
	b = dr - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aH = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ds
	fA = *(*int64)(unsafe.Add(a, uint32(aH)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fA
	if l3 == 0 {
		goto m
	}
	af = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if af < 0 {
		goto e
	}
	if af == 0 {
		goto m
	}
	aI = l1 + l2<<2
	switch l2 {
	case 0:
		goto ap
	case 1:
		goto n
	case 2:
		goto aq
	default:
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ag + 59132
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ag + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ag + 24710
	dv = m.G10
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = m.Env.PyErr_Format(m, dw, ag+98279, b+16)
	a = m.M
f:
	am = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if am == 0 {
		goto j
	}
	do = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < do {
		goto j
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dp
	if dp != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
j:
	dq = m.G1
	Fn4117(m, dq+59103, 496, dq+1880)
	a = m.M
	ae = 0
g:
	m.G0 = b + 96
	return ae
e:
	al = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if al == 0 {
		goto f
	}
	dm = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dm {
		goto f
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dn
	if dn != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ak + 59132
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ak + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ak + 24710
	fx = m.G10
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	fz = m.Env.PyErr_Format(m, fy, ak+98279, b+48)
	a = m.M
	goto e
as:
	ad = I + 2
	goto c
at:
	ad = I + 3
	goto c
h:
	aS = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	dF = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[68])))
	au = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[69])))
	dG = *(*int32)(unsafe.Add(a, uint32(au)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, dF, au, dG)
	a = m.M
	if P == 0 {
		goto au
	}
	aT = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aT {
		i = P
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aT + 1
	i = P
o:
	dK = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[70])))
	dL = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(dL)+72))
	if aX == 0 {
		goto av
	}
	dM = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, i, aW)
	a = m.M
	y = dM
aw:
	if y != 0 {
		goto ax
	}
	aD = 499
	aE = i
p:
	L = 0
	N = aD
	H = aE
i:
	db = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < db {
		goto q
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dc
	if dc != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
q:
	if L == 0 {
		c = N
		goto a
	}
	e = L
	f = N
	g = 0
b:
	dd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dd {
		Z = f
		aa = g
		goto k
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = de
	if de != 0 {
		Z = f
		aa = g
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	Z = f
	aa = g
k:
	if aa == 0 {
		c = Z
		goto a
	}
	ab = Z
	ac = aa
r:
	df = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < df {
		c = ab
		goto a
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dg
	if dg != 0 {
		c = ab
		goto a
	}
	aF = ab
	aG = ac
s:
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	c = aF
a:
	dh = m.G1
	Fn4117(m, dh+59103, c, dh+1880)
	a = m.M
	O = 0
t:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ai == 0 {
		goto l
	}
	di = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < di {
		goto l
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dj
	if dj != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
l:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aj == 0 {
		ae = O
		goto g
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dk {
		ae = O
		goto g
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dl
	if dl != 0 {
		ae = O
		goto g
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	ae = O
	goto g
u:
	aN = (2 - l2) & 3
	if aN == 0 {
		at = l2
		goto ay
	}
	ar = l2
	as = b + 72 + l2<<2
	aO = aN
az:
	dA = *(*int32)(unsafe.Add(a, uint32(as)))
	if dA == 0 {
		ad = ar
		goto c
	}
	aP = ar + 1
	aQ = aO + -1
	if aQ != 0 {
		ar = aP
		as = as + 4
		aO = aQ
		goto az
	}
	at = aP
ay:
	if uint32(l2+1) < 3 {
		goto h
	}
	I = at
	J = b + 72 + at<<2
aA:
	dB = *(*int32)(unsafe.Add(a, uint32(J)))
	if dB == 0 {
		ad = I
		goto c
	}
	dC = *(*int32)(unsafe.Add(a, uint32(J+4)))
	if dC != 0 {
		goto aB
	}
	ad = I + 1
	goto c
ap:
	dy = m.G1
	dz = Fn4188(m, l3, aI, b+80, b+72, l2, af, dy+59132)
	a = m.M
	if dz < 0 {
		goto e
	}
	goto u
m:
	if l2 != 2 {
		goto ar
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aL = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aL {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aL + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aM {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aM + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aq
	goto h
n:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aK {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aK + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ao
	dt = m.G1
	du = Fn4188(m, l3, aI, b+80, b+72, l2, af, dt+59132)
	a = m.M
	if du < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto u
aq:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aJ {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aJ + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = an
	goto n
aB:
	dD = *(*int32)(unsafe.Add(a, uint32(J+8)))
	if dD == 0 {
		goto as
	}
	dE = *(*int32)(unsafe.Add(a, uint32(J+12)))
	if dE == 0 {
		goto at
	}
	aR = I + 4
	if aR != 2 {
		I = aR
		J = J + 16
		goto aA
	}
	goto h
au:
	aU = m.Env.PyErr_Occurred(m)
	a = m.M
	if aU == 0 {
		goto v
	}
	dH = m.G11
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = m.Env.PyErr_GivenExceptionMatches(m, aU, dI)
	a = m.M
	if dJ != 0 {
		goto aG
	}
	c = 499
	goto a
v:
	aV = Fn4133(m, au)
	a = m.M
	if aV != 0 {
		i = aV
		goto o
	}
	c = 499
	goto a
aG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
av:
	dN = m.Env.PyObject_GetAttr(m, i, aW)
	a = m.M
	y = dN
	goto aw
ax:
	aY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aY {
		goto w
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aZ
	if aZ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	ah = 0
	a0 = Fn4240(m, w, y)
	a = m.M
	if !(ah <= a0) {
		e = y
		f = 499
		g = ah
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a1 {
		goto x
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a2
	if a2 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
x:
	if a0 != 0 {
		goto d
	}
	dO = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[71])))
	dP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(dP)+72))
	if a4 == 0 {
		goto aH
	}
	dQ = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, d, a3)
	a = m.M
	h = dQ
aI:
	if h != 0 {
		goto aJ
	}
	c = 503
	goto a
y:
	e = l
	f = 509
	g = 0
	goto b
z:
	e = p
	f = 515
	g = 0
	goto b
A:
	e = s
	f = 521
	g = 0
	goto b
aK:
	c8 = *(*int32)(unsafe.Add(a, uint32(v)))
	if c8 <= 1073741823 {
		goto aL
	}
	c = 532
	goto a
aM:
	c5 = m.G5
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < c6 {
		O = c5
		goto t
	}
	c7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c7))) = c6 + 1
	O = c7
	goto t
B:
	fi = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[72])))
	cQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cQ {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = cQ + 1
aN:
	fj = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[71])))
	fk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(fk)+72))
	if cS == 0 {
		goto aO
	}
	fl = m.T0[cS].(func(*base.Module, int32, int32) int32)(m, d, cR)
	a = m.M
	K = fl
aP:
	if K == 0 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K
	fn = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = v
	x = m.Env.PyObject_VectorcallMethod(m, fo, b+80, int32(-2147483645), int32(0))
	a = m.M
	cT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cT {
		goto C
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cU
	if cU != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
C:
	cV = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cV {
		goto D
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cW
	if cW != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
D:
	if x != 0 {
		goto aQ
	}
	c = 531
	goto a
d:
	fe = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[71])))
	ff = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(ff)+76))
	if cO == 0 {
		goto aR
	}
	fg = m.T0[cO].(func(*base.Module, int32, int32, int32) int32)(m, d, cN, w)
	a = m.M
	cP = fg
aS:
	if 0 <= cP {
		goto aM
	}
	c = 527
	goto a
aH:
	dR = m.Env.PyObject_GetAttr(m, d, a3)
	a = m.M
	h = dR
	goto aI
aJ:
	a5 = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[68])))
	av = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[69])))
	dT = *(*int32)(unsafe.Add(a, uint32(av)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, dS, av, dT)
	a = m.M
	if Q == 0 {
		goto aT
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < a6 {
		j = Q
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = a6 + 1
	j = Q
E:
	dX = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[70])))
	dY = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(dY)+72))
	if ba == 0 {
		goto aU
	}
	dZ = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, j, a9)
	a = m.M
	z = dZ
aV:
	if z != 0 {
		goto aW
	}
	L = h
	N = 503
	H = j
	goto i
aT:
	a7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a7 == 0 {
		goto F
	}
	dU = m.G11
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = m.Env.PyErr_GivenExceptionMatches(m, a7, dV)
	a = m.M
	if dW != 0 {
		goto aX
	}
	e = h
	f = 503
	g = ah
	goto b
F:
	a8 = Fn4133(m, av)
	a = m.M
	if a8 != 0 {
		j = a8
		goto E
	}
	e = h
	f = 503
	g = ah
	goto b
aX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto F
aU:
	d0 = m.Env.PyObject_GetAttr(m, j, a9)
	a = m.M
	z = d0
	goto aV
aW:
	bb = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bb {
		goto G
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bc
	if bc != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
G:
	bd = Fn4240(m, h, z)
	a = m.M
	if !(0 <= bd) {
		e = h
		f = 503
		g = z
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < be {
		goto H
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bf
	if bf != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
H:
	bg = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bg {
		goto I
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bh
	if bh != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
I:
	if bd == 0 {
		goto J
	}
	bi = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[68])))
	aw = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[69])))
	d2 = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, d1, aw, d2)
	a = m.M
	if R == 0 {
		goto aY
	}
	bj = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bj {
		k = R
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bj + 1
	k = R
K:
	d6 = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[74])))
	d7 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(d7)+72))
	if bn == 0 {
		goto aZ
	}
	d8 = m.T0[bn].(func(*base.Module, int32, int32) int32)(m, k, bm)
	a = m.M
	A = d8
a0:
	if A != 0 {
		goto a1
	}
	ab = 504
	ac = k
	goto r
J:
	ea = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[71])))
	eb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(eb)+72))
	if bv == 0 {
		goto a2
	}
	ec = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, d, bu)
	a = m.M
	l = ec
a3:
	if l != 0 {
		goto a4
	}
	c = 509
	goto a
aY:
	bk = m.Env.PyErr_Occurred(m)
	a = m.M
	if bk == 0 {
		goto L
	}
	d3 = m.G11
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = m.Env.PyErr_GivenExceptionMatches(m, bk, d4)
	a = m.M
	if d5 != 0 {
		goto a5
	}
	c = 504
	goto a
L:
	bl = Fn4133(m, aw)
	a = m.M
	if bl != 0 {
		k = bl
		goto K
	}
	c = 504
	goto a
a5:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto L
aZ:
	d9 = m.Env.PyObject_GetAttr(m, k, bm)
	a = m.M
	A = d9
	goto a0
a1:
	bo = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bo {
		goto M
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bp
	if bp != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
M:
	bq = 0
	br = Fn4240(m, w, A)
	a = m.M
	if !(bq <= br) {
		e = A
		f = 504
		g = bq
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bs {
		goto N
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bt
	if bt != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
N:
	if br != 0 {
		goto d
	}
	goto J
a2:
	ed = m.Env.PyObject_GetAttr(m, d, bu)
	a = m.M
	l = ed
	goto a3
a4:
	bw = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[68])))
	ax = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[69])))
	ef = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, ee, ax, ef)
	a = m.M
	if S == 0 {
		goto a6
	}
	bx = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bx {
		n = S
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bx + 1
	n = S
O:
	ej = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[74])))
	ek = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(ek)+72))
	if bB == 0 {
		goto a7
	}
	el = m.T0[bB].(func(*base.Module, int32, int32) int32)(m, n, bA)
	a = m.M
	B = el
a8:
	if B != 0 {
		goto a9
	}
	e = l
	f = 509
	g = n
	goto b
a6:
	by = m.Env.PyErr_Occurred(m)
	a = m.M
	if by == 0 {
		goto ba
	}
	eg = m.G11
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = m.Env.PyErr_GivenExceptionMatches(m, by, eh)
	a = m.M
	if ei == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ba:
	bz = Fn4133(m, ax)
	a = m.M
	if bz == 0 {
		goto y
	}
	n = bz
	goto O
a7:
	em = m.Env.PyObject_GetAttr(m, n, bA)
	a = m.M
	B = em
	goto a8
a9:
	bC = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bC {
		goto P
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bD
	if bD != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
P:
	bE = Fn4240(m, l, B)
	a = m.M
	if !(0 <= bE) {
		L = l
		N = 509
		H = B
		goto i
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bF {
		goto Q
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bG
	if bG != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Q:
	bH = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bH {
		goto R
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bI
	if bI != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
R:
	if bE == 0 {
		goto S
	}
	bJ = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[68])))
	ay = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[69])))
	eo = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, en, ay, eo)
	a = m.M
	if T == 0 {
		goto bb
	}
	bK = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bK {
		o = T
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bK + 1
	o = T
T:
	es = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[75])))
	et = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(et)+72))
	if bO == 0 {
		goto bc
	}
	eu = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, o, bN)
	a = m.M
	C = eu
bd:
	if C != 0 {
		goto be
	}
	aD = 510
	aE = o
	goto p
S:
	ew = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[71])))
	ex = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(ex)+72))
	if bW == 0 {
		goto bf
	}
	ey = m.T0[bW].(func(*base.Module, int32, int32) int32)(m, d, bV)
	a = m.M
	p = ey
bg:
	if p != 0 {
		goto bh
	}
	c = 515
	goto a
bb:
	bL = m.Env.PyErr_Occurred(m)
	a = m.M
	if bL == 0 {
		goto U
	}
	ep = m.G11
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = m.Env.PyErr_GivenExceptionMatches(m, bL, eq)
	a = m.M
	if er != 0 {
		goto bi
	}
	c = 510
	goto a
U:
	bM = Fn4133(m, ay)
	a = m.M
	if bM != 0 {
		o = bM
		goto T
	}
	c = 510
	goto a
bi:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto U
bc:
	ev = m.Env.PyObject_GetAttr(m, o, bN)
	a = m.M
	C = ev
	goto bd
be:
	bP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bP {
		goto V
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bQ
	if bQ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
V:
	bR = 0
	bS = Fn4240(m, w, C)
	a = m.M
	if !(bR <= bS) {
		e = C
		f = 510
		g = bR
		goto b
	}
	bT = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bT {
		goto W
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bU
	if bU != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
W:
	if bS != 0 {
		goto d
	}
	goto S
bf:
	ez = m.Env.PyObject_GetAttr(m, d, bV)
	a = m.M
	p = ez
	goto bg
bh:
	bX = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[68])))
	az = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[69])))
	eB = *(*int32)(unsafe.Add(a, uint32(az)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, eA, az, eB)
	a = m.M
	if U == 0 {
		goto bj
	}
	bY = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bY {
		q = U
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bY + 1
	q = U
X:
	eF = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[75])))
	eG = *(*int32)(unsafe.Add(a, uint32(q)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(eG)+72))
	if b2 == 0 {
		goto bk
	}
	eH = m.T0[b2].(func(*base.Module, int32, int32) int32)(m, q, b1)
	a = m.M
	D = eH
bl:
	if D != 0 {
		goto bm
	}
	L = p
	N = 515
	H = q
	goto i
bj:
	bZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bZ == 0 {
		goto bn
	}
	eC = m.G11
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = m.Env.PyErr_GivenExceptionMatches(m, bZ, eD)
	a = m.M
	if eE == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bn:
	b0 = Fn4133(m, az)
	a = m.M
	if b0 == 0 {
		goto z
	}
	q = b0
	goto X
bk:
	eI = m.Env.PyObject_GetAttr(m, q, b1)
	a = m.M
	D = eI
	goto bl
bm:
	b3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b3 {
		goto Y
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b4
	if b4 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Y:
	b5 = Fn4240(m, p, D)
	a = m.M
	if !(0 <= b5) {
		e = p
		f = 515
		g = D
		goto b
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b6 {
		goto Z
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b7
	if b7 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Z:
	b8 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b8 {
		goto aa
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = b9
	if b9 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aa:
	if b5 == 0 {
		goto ab
	}
	ca = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[68])))
	aA = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[69])))
	eK = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, eJ, aA, eK)
	a = m.M
	if V == 0 {
		goto bo
	}
	cb = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cb {
		r = V
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = cb + 1
	r = V
ac:
	eO = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[76])))
	eP = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(eP)+72))
	if cf == 0 {
		goto bp
	}
	eQ = m.T0[cf].(func(*base.Module, int32, int32) int32)(m, r, ce)
	a = m.M
	E = eQ
bq:
	if E != 0 {
		goto br
	}
	ab = 516
	ac = r
	goto r
ab:
	eS = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[71])))
	eT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(eT)+72))
	if cn == 0 {
		goto bs
	}
	eU = m.T0[cn].(func(*base.Module, int32, int32) int32)(m, d, cm)
	a = m.M
	s = eU
bt:
	if s != 0 {
		goto bu
	}
	c = 521
	goto a
bo:
	cc = m.Env.PyErr_Occurred(m)
	a = m.M
	if cc == 0 {
		goto ad
	}
	eL = m.G11
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = m.Env.PyErr_GivenExceptionMatches(m, cc, eM)
	a = m.M
	if eN != 0 {
		goto bv
	}
	c = 516
	goto a
ad:
	cd = Fn4133(m, aA)
	a = m.M
	if cd != 0 {
		r = cd
		goto ac
	}
	c = 516
	goto a
bv:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ad
bp:
	eR = m.Env.PyObject_GetAttr(m, r, ce)
	a = m.M
	E = eR
	goto bq
br:
	cg = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cg {
		goto ae
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ch
	if ch != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ae:
	ci = 0
	cj = Fn4240(m, w, E)
	a = m.M
	if !(ci <= cj) {
		e = E
		f = 516
		g = ci
		goto b
	}
	ck = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ck {
		goto af
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cl
	if cl != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
af:
	if cj != 0 {
		goto d
	}
	goto ab
bs:
	eV = m.Env.PyObject_GetAttr(m, d, cm)
	a = m.M
	s = eV
	goto bt
bu:
	co = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[68])))
	aB = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[69])))
	eX = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, eW, aB, eX)
	a = m.M
	if W == 0 {
		goto bw
	}
	cp = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cp {
		t = W
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = cp + 1
	t = W
ag:
	e1 = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[76])))
	e2 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(e2)+72))
	if ct == 0 {
		goto bx
	}
	e3 = m.T0[ct].(func(*base.Module, int32, int32) int32)(m, t, cs)
	a = m.M
	F = e3
by:
	if F != 0 {
		goto bz
	}
	e = s
	f = 521
	g = t
	goto b
bw:
	cq = m.Env.PyErr_Occurred(m)
	a = m.M
	if cq == 0 {
		goto bA
	}
	eY = m.G11
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = m.Env.PyErr_GivenExceptionMatches(m, cq, eZ)
	a = m.M
	if e0 == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bA:
	cr = Fn4133(m, aB)
	a = m.M
	if cr == 0 {
		goto A
	}
	t = cr
	goto ag
bx:
	e4 = m.Env.PyObject_GetAttr(m, t, cs)
	a = m.M
	F = e4
	goto by
bz:
	cu = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cu {
		goto ah
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cv
	if cv != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ah:
	cw = Fn4240(m, s, F)
	a = m.M
	if !(0 <= cw) {
		L = s
		N = 521
		H = F
		goto i
	}
	cx = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cx {
		goto ai
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cy
	if cy != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ai:
	cz = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cz {
		goto aj
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cA
	if cA != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aj:
	if cw == 0 {
		goto B
	}
	cB = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[68])))
	aC = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[69])))
	e6 = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, e5, aC, e6)
	a = m.M
	if X == 0 {
		goto bB
	}
	cC = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cC {
		u = X
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cC + 1
	u = X
ak:
	fa = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[77])))
	fb = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(fb)+72))
	if cG == 0 {
		goto bC
	}
	fc = m.T0[cG].(func(*base.Module, int32, int32) int32)(m, u, cF)
	a = m.M
	G = fc
bD:
	if G != 0 {
		goto bE
	}
	aD = 522
	aE = u
	goto p
bB:
	cD = m.Env.PyErr_Occurred(m)
	a = m.M
	if cD == 0 {
		goto al
	}
	e7 = m.G11
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	e9 = m.Env.PyErr_GivenExceptionMatches(m, cD, e8)
	a = m.M
	if e9 != 0 {
		goto bF
	}
	c = 522
	goto a
al:
	cE = Fn4133(m, aC)
	a = m.M
	if cE != 0 {
		u = cE
		goto ak
	}
	c = 522
	goto a
bF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto al
bC:
	fd = m.Env.PyObject_GetAttr(m, u, cF)
	a = m.M
	G = fd
	goto bD
bE:
	cH = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cH {
		goto am
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cI
	if cI != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
am:
	cJ = 0
	cK = Fn4240(m, w, G)
	a = m.M
	if !(cJ <= cK) {
		e = G
		f = 522
		g = cJ
		goto b
	}
	cL = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cL {
		goto an
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cM
	if cM != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
an:
	if cK == 0 {
		goto B
	}
	goto d
aR:
	fh = m.Env.PyObject_SetAttr(m, d, cN, w)
	a = m.M
	cP = fh
	goto aS
aO:
	fm = m.Env.PyObject_GetAttr(m, d, cR)
	a = m.M
	K = fm
	goto aP
aQ:
	cX = *(*int32)(unsafe.Add(a, uint32(x)+4))
	fp = m.G17
	if cX == fp {
		goto bG
	}
	fq = m.G5
	if x != fq {
		cY = m.G1
		fr = *(*int32)(unsafe.Add(a, uint32(cX)+12))
		*(*int32)(unsafe.Add(a, uint32(b))) = cY + 24846
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = fr
		fs = m.G10
		ft = *(*int32)(unsafe.Add(a, uint32(fs)))
		fu = m.Env.PyErr_Format(m, ft, cY+24481, b)
		a = m.M
		Z = 531
		aa = x
		goto k
	}
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	fv = m.G6
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	Y = Fn4128(m, fw, b+84, -2147483647)
	a = m.M
	cZ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cZ {
		goto ao
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c0
	if c0 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ao:
	c1 = 530
	if Y == 0 {
		c = c1
		goto a
	}
	Fn4189(m, Y)
	a = m.M
	c2 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < c2 {
		c = c1
		goto a
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = c3
	c4 = 530
	if c3 == 0 {
		aF = c4
		aG = Y
		goto s
	}
	c = c4
	goto a
aL:
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c9
	da = 532
	if c9 != 0 {
		c = da
		goto a
	}
	aF = da
	aG = v
	goto s
}
func Fn4290(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aI, dw, b, dx, aq, ar, aJ, dy, dz, w, T, dA, dB, dC, U, aK int32
	var c, E, dD, aL, dE, aM, dF, V, dG, dH, dI, aN, aO, dJ, l, aP int32
	var dK, as, dL, F, aQ, aR, dM, dN, dO, aS, at, q, dP, aT, dQ, aU int32
	var dR, dS, x, aV, aW, au, aX, aY, aZ, a0, a1, a2, dT, av, dU, G int32
	var a3, a4, dV, dW, dX, a5, aw, a6, a7, y, dY, a8, dZ, a9, d0, d1 int32
	var r, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, H, d2, ax, z int32
	var d3, bl, ay, bm, az, bn, d4, A, f, h, d5, bo, d6, bp, d7, d8 int32
	var i, d9, ea, eb, ec, bq, br, bs, bt, ed, bu, ee, bv, ef, eg, j int32
	var eh, ei, ej, ek, bw, bx, by, bz, W, bA, el, em, I, bB, bC, bD int32
	var bE, bF, en, eo, X, bG, bH, bI, bJ, bK, ep, bL, eq, bM, er, es int32
	var k, et, eu, ev, ew, bN, bO, bP, bQ, bR, Y, bS, ex, ey, Z, bT int32
	var bU, bV, bW, bX, ez, eA, aa, bY, bZ, b0, b1, b2, b3, b4, eB, eC int32
	var ab, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, J, K, L, cf, cg int32
	var n, ch, ac, ci, cj, o, C, ad, ck, cl, cm, cn, eD, B, s, eE int32
	var co, eF, eG, eH, eI, eJ, aA, cp, aB, cq, eK, cr, aC, cs, eL, eM int32
	var aD, ct, g, cu, cv, cw, eN, eO, ae, cx, cy, cz, cA, cB, cC, af int32
	var cD, cE, cF, cG, ag, cH, cI, cJ, ah, cK, cL, cM, cN, cO, cP, N int32
	var cQ, p, aE, eP, cR, cS, aF, cT, O, cU, aG, cV, P, Q, cW, cX int32
	var cY, cZ, ai, c0, c1, c2, c3, c4, c5, D, aj, ak, eQ, eR, al, c6 int32
	var c7, c8, c9, da, db, aH, t, u, dc, am, dd, de, df, dg, dh, di int32
	var dj, dk, dl, d, e, an, dm, dn, do, dp, R, ao, dq, dr, ds, v int32
	var ap, dt, du, dv, S int32
	var eS int64
	_, _, _ = dC, dI, eR
	aI = 0
	dw = m.G0
	b = dw - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aI
	dx = m.G1
	eS = *(*int64)(unsafe.Add(a, uint32(dx)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eS
	if l3 == aI {
		goto J
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aq < 0 {
		goto b
	}
	if aq == 0 {
		goto J
	}
	switch l2 {
	case 0:
		goto K
	case 1:
		goto as
	default:
	}
at:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = V + 74376
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = V + 98896
	dG = m.G10
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = m.Env.PyErr_Format(m, dH, V+98279, b)
	a = m.M
b:
	dv = m.G1
	Fn4117(m, dv+74347, 735, dv+1880)
	a = m.M
	S = 0
i:
	m.G0 = b + 96
	return S
L:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l
	if l != 0 {
		goto au
	}
	R = 737
j:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ao == 0 {
		goto o
	}
	dq = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dq {
		goto o
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dr
	if dr != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
o:
	ds = m.G1
	Fn4117(m, ds+74347, R, ds+1880)
	a = m.M
	v = 0
k:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ap == 0 {
		S = v
		goto i
	}
	dt = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dt {
		S = v
		goto i
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = du
	if du != 0 {
		S = v
		goto i
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	S = v
	goto i
av:
	dJ = m.Env.PyObject_GetAttr(m, c, aL)
	a = m.M
	l = dJ
	goto L
aw:
	if w == 0 {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aN {
		goto b
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aO
	if aO != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto b
p:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	dD = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[71])))
	dE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(dE)+72))
	if aM == E {
		goto av
	}
	dF = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, c, aL)
	a = m.M
	l = dF
	goto L
J:
	if l2 != 1 {
		goto at
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aK {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aK + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = U
	c = U
	goto p
K:
	dy = m.G1
	dz = Fn4188(m, l3, l1+l2<<2, b+56, b+52, l2, aq, dy+74376)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if dz < 0 {
		goto aw
	}
	if l2 != 0 {
		c = w
		goto p
	}
	if w != 0 {
		c = w
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T + 74376
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = T + 98896
	dA = m.G10
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = m.Env.PyErr_Format(m, dB, T+98279, b+32)
	a = m.M
	goto b
as:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aJ {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aJ + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ar
	goto K
au:
	aP = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[68])))
	as = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[69])))
	dL = *(*int32)(unsafe.Add(a, uint32(as)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, dK, as, dL)
	a = m.M
	if F == 0 {
		goto az
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aQ {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aQ + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	q = F
aB:
	dP = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[75])))
	dQ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(dQ)+72))
	if aU == 0 {
		goto aC
	}
	dR = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, q, aT)
	a = m.M
	x = dR
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	if x != 0 {
		goto aE
	}
	d = q
	e = 738
a:
	an = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if an == 0 {
		goto q
	}
	dm = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dm {
		goto q
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dn
	if dn != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
q:
	if d == 0 {
		R = e
		goto j
	}
	do = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < do {
		R = e
		goto j
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dp
	if dp != 0 {
		R = e
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	R = e
	goto j
az:
	aR = m.Env.PyErr_Occurred(m)
	a = m.M
	if aR == 0 {
		goto M
	}
	dM = m.G11
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = m.Env.PyErr_GivenExceptionMatches(m, aR, dN)
	a = m.M
	if dO != 0 {
		goto aF
	}
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aS
	d = aS
	e = 738
	goto a
M:
	at = Fn4133(m, as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = at
	if at != 0 {
		q = at
		goto aB
	}
	d = 0
	e = 738
	goto a
aF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto M
aC:
	dS = m.Env.PyObject_GetAttr(m, q, aT)
	a = m.M
	x = dS
	goto aD
aE:
	aV = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aV {
		goto N
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aW
	if aW != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
N:
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = au
	aX = 737
	aY = Fn4239(m, l, x)
	a = m.M
	if aY < au {
		d = au
		e = aX
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aZ {
		goto O
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a0
	if a0 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
O:
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a1
	if aY == a1 {
		goto aG
	}
	a2 = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[68])))
	av = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[69])))
	dU = *(*int32)(unsafe.Add(a, uint32(av)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, dT, av, dU)
	a = m.M
	if G == 0 {
		goto aH
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a3 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = a3 + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G
	y = G
aJ:
	dY = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[76])))
	dZ = *(*int32)(unsafe.Add(a, uint32(y)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(dZ)+72))
	if a9 == 0 {
		goto aK
	}
	d0 = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, y, a8)
	a = m.M
	r = d0
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	if r == 0 {
		goto P
	}
	ba = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ba {
		goto Q
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bb
	if bb != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
Q:
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bc
	bd = Fn4239(m, l, r)
	a = m.M
	if bd < bc {
		d = r
		e = aX
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < be {
		goto R
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bf
	if bf != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	bg = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bg {
		goto S
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bh
	if bh != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
S:
	if bd == 0 {
		goto l
	}
	bi = m.G5
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < bj {
		v = bi
		goto k
	}
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(bk))) = bj + 1
	v = bk
	goto k
P:
	d = 0
	e = 739
	goto a
l:
	H = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	d2 = *(*int32)(unsafe.Add(a, uint32(H)+92))
	ax = d2
aM:
	z = *(*int32)(unsafe.Add(a, uint32(ax)))
	if z == 0 {
		goto aN
	}
	d3 = m.G5
	if z != d3 {
		goto aO
	}
aN:
	bl = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	if bl != 0 {
		ax = bl
		goto aM
	}
	ay = 0
	A = ay
	f = ay
	h = ay
aP:
	d5 = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[79])))
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(d6)+72))
	if bp == 0 {
		goto aQ
	}
	d7 = m.T0[bp].(func(*base.Module, int32, int32) int32)(m, c, bo)
	a = m.M
	i = d7
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = i
	if i != 0 {
		goto aS
	}
	n = 744
d:
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ch
	ac = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ac == ch {
		o = n
		goto m
	}
	ci = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ci {
		o = n
		goto m
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cj
	if cj != 0 {
		o = n
		goto m
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	o = n
m:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	ad = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ad == C {
		goto r
	}
	ck = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ck {
		goto r
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cl
	if cl != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
r:
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(H)+88))
	eD = m.G11
	if cn == cm {
		t = C
		u = o
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	s = *(*int32)(unsafe.Add(a, uint32(eD)))
	if B == s {
		goto s
	}
	eE = *(*int32)(unsafe.Add(a, uint32(s)+4))
	co = *(*int32)(unsafe.Add(a, uint32(eE)+84))
	if co&67108864 == 0 {
		goto aT
	}
	eF = Fn4131(m, B, s)
	a = m.M
	aD = eF
T:
	if aD == 0 {
		t = C
		u = o
		goto e
	}
s:
	ct = m.G1
	Fn4117(m, ct+74347, o, ct+1880)
	a = m.M
	Fn4118(m, H, b+92, b+88, b+84)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+88))
	cu = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cu {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cu + 1
aU:
	cv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cv {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cv + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	cw = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	ae = m.Env.PyObject_VectorcallMethod(m, eO, b+56, int32(-2147483645), int32(0))
	a = m.M
	cx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cx {
		goto U
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cy
	if cy != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
U:
	if ae == 0 {
		goto aW
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cz {
		goto V
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cA
	if cA != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
V:
	cB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cB {
		goto W
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cC
	if cC != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
W:
	af = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if af == 0 {
		goto t
	}
	cD = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cD {
		goto t
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cE
	if cE != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
t:
	cF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cF {
		goto X
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cG
	if cG != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
X:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ag == 0 {
		goto u
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cH {
		goto u
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cI
	if cI != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
u:
	cJ = *(*int32)(unsafe.Add(a, uint32(H)+92))
	ah = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = A
	if ah == 0 {
		goto v
	}
	cK = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cK {
		goto v
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cL
	if cL != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
v:
	if f == 0 {
		goto w
	}
	cM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cM {
		goto w
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cN
	if cN != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	if h == 0 {
		goto c
	}
	cO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cO {
		goto c
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cP
	if cP == 0 {
		goto Y
	}
c:
	dj = m.G5
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < dk {
		v = dj
		goto k
	}
	dl = m.G5
	*(*int32)(unsafe.Add(a, uint32(dl))) = dk + 1
	v = dl
	goto k
aG:
	a6 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a6 {
		goto l
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a7
	if a7 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto l
aH:
	a4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a4 == 0 {
		goto Z
	}
	dV = m.G11
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = m.Env.PyErr_GivenExceptionMatches(m, a4, dW)
	a = m.M
	if dX != 0 {
		goto aX
	}
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a5
	d = a5
	e = 739
	goto a
Z:
	aw = Fn4133(m, av)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aw
	if aw != 0 {
		y = aw
		goto aJ
	}
	goto P
aX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Z
aK:
	d1 = m.Env.PyObject_GetAttr(m, y, a8)
	a = m.M
	r = d1
	goto aL
aO:
	bm = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bm {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bm + 1
aY:
	az = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bn {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bn + 1
aZ:
	d4 = m.Env.PyException_GetTraceback(m, z)
	a = m.M
	A = z
	f = az
	h = d4
	goto aP
aQ:
	d8 = m.Env.PyObject_GetAttr(m, c, bo)
	a = m.M
	i = d8
	goto aR
Y:
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto c
aS:
	d9 = m.G31
	if i == d9 {
		goto aa
	}
	ea = m.G30
	if i == ea {
		goto aa
	}
	eb = m.G5
	if i != eb {
		goto a0
	}
aa:
	ec = m.G31
	br = base.B2i32(i == ec)
a1:
	bs = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bs {
		goto ab
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bt
	if bt != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ab:
	if br != 0 {
		goto ac
	}
	ed = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[82])))
	ee = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(ee)+72))
	if bv == 0 {
		goto a2
	}
	ef = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, c, bu)
	a = m.M
	j = ef
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = j
	if j != 0 {
		goto a4
	}
	n = 745
	goto d
x:
	cf = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cf {
		n = L
		goto d
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cg
	if cg != 0 {
		n = L
		goto d
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	n = L
	goto d
a0:
	bq = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= bq {
		br = bq
		goto a1
	}
	K = i
	L = 744
	goto x
f:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	o = J
	goto m
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	b3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b3 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b3 + 1
a5:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b4
	eB = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	ab = m.Env.PyObject_VectorcallMethod(m, eC, b+56, int32(-2147483647), b4)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b5 {
		goto ad
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b6
	if b6 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	if ab != 0 {
		goto a6
	}
	J = 753
	goto f
a2:
	eg = m.Env.PyObject_GetAttr(m, c, bu)
	a = m.M
	j = eg
	goto a3
a4:
	eh = m.G31
	if j == eh {
		goto ae
	}
	ei = m.G30
	if j == ei {
		goto ae
	}
	ej = m.G5
	if j != ej {
		goto a7
	}
ae:
	ek = m.G31
	bx = base.B2i32(j == ek)
a8:
	by = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < by {
		goto af
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bz
	if bz != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if bx == 0 {
		goto a9
	}
	if 1073741823 < W {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = W + 1
ba:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bA
	el = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	I = m.Env.PyObject_VectorcallMethod(m, em, b+56, int32(-2147483647), bA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = I
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bB {
		goto ag
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bC
	if bC != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	if I != 0 {
		goto bb
	}
	J = 746
	goto f
a7:
	bw = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if 0 <= bw {
		bx = bw
		goto a8
	}
	K = j
	L = 745
	goto x
g:
	ep = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[85])))
	eq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(eq)+72))
	if bM == 0 {
		goto bc
	}
	er = m.T0[bM].(func(*base.Module, int32, int32) int32)(m, c, bL)
	a = m.M
	k = er
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = k
	if k != 0 {
		goto be
	}
	n = 749
	goto d
ah:
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
	goto g
a9:
	if 1073741823 < W {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = W + 1
bf:
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bF
	en = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	X = m.Env.PyObject_VectorcallMethod(m, eo, b+56, int32(-2147483647), bF)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bG {
		goto ai
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bH
	if bH != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	if X != 0 {
		goto bg
	}
	J = 748
	goto f
bb:
	bD = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bD {
		goto g
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bE
	if bE == 0 {
		bK = I
		goto ah
	}
	goto g
bg:
	bI = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bI {
		goto g
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bJ
	if bJ != 0 {
		goto g
	}
	bK = X
	goto ah
bc:
	es = m.Env.PyObject_GetAttr(m, c, bL)
	a = m.M
	k = es
	goto bd
be:
	et = m.G31
	if k == et {
		goto aj
	}
	eu = m.G30
	if k == eu {
		goto aj
	}
	ev = m.G5
	if k != ev {
		goto bh
	}
aj:
	ew = m.G31
	bO = base.B2i32(k == ew)
bi:
	bP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bP {
		goto ak
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bQ
	if bQ != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ak:
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if bO == bR {
		goto bj
	}
	if 1073741823 < Y {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Y + 1
bk:
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bS
	ex = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	Z = m.Env.PyObject_VectorcallMethod(m, ey, b+56, int32(-2147483647), bS)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bT {
		goto al
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bU
	if bU != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	if Z != 0 {
		goto bl
	}
	J = 750
	goto f
bh:
	bN = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if 0 <= bN {
		bO = bN
		goto bi
	}
	K = k
	L = 749
	goto x
h:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	goto ac
am:
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
	goto h
bj:
	if 1073741823 < Y {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Y + 1
bm:
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bX
	ez = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	aa = m.Env.PyObject_VectorcallMethod(m, eA, b+56, int32(-2147483647), bX)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bY {
		goto an
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bZ
	if bZ != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
an:
	if aa != 0 {
		goto bn
	}
	J = 752
	goto f
bl:
	bV = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bV {
		goto h
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bW
	if bW == 0 {
		b2 = Z
		goto am
	}
	goto h
bn:
	b0 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b0 {
		goto h
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = b1
	if b1 != 0 {
		goto h
	}
	b2 = aa
	goto am
a6:
	b7 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b7 {
		goto ao
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = b8
	if b8 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ao:
	if f == 0 {
		goto y
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b9 {
		goto y
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ca
	if ca != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	if A == 0 {
		goto z
	}
	cb = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cb {
		goto z
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cc
	if cc != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
z:
	if h == 0 {
		goto c
	}
	cd = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cd {
		goto c
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ce
	if ce != 0 {
		goto c
	}
	goto Y
e:
	dc = *(*int32)(unsafe.Add(a, uint32(H)+92))
	am = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = A
	if am == 0 {
		goto A
	}
	dd = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dd {
		goto A
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = de
	if de != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
A:
	if f == 0 {
		goto B
	}
	df = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < df {
		goto B
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dg
	if dg != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	if h == 0 {
		d = t
		e = u
		goto a
	}
	dh = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dh {
		d = t
		e = u
		goto a
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = di
	if di != 0 {
		d = t
		e = u
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	d = t
	e = u
	goto a
aT:
	eG = *(*int32)(unsafe.Add(a, uint32(B)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(eG)+84))
	if -1 < eH {
		goto n
	}
	if -1 < co {
		goto n
	}
	eI = *(*int32)(unsafe.Add(a, uint32(B)+84))
	if eI&1073741824 == 0 {
		goto n
	}
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(s)+87)))
	if eJ&64 == 0 {
		goto n
	}
	aA = *(*int32)(unsafe.Add(a, uint32(B)+172))
	if aA == 0 {
		goto bo
	}
	cp = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	if cp < 1 {
		t = C
		u = o
		goto e
	}
	aB = aA + 16
	cq = cp
bp:
	eK = *(*int32)(unsafe.Add(a, uint32(aB)))
	if eK == s {
		goto s
	}
	cr = cq + -1
	if cr == 0 {
		t = C
		u = o
		goto e
	}
	aB = aB + 4
	cq = cr
	goto bp
n:
	eM = m.Env.PyErr_GivenExceptionMatches(m, B, s)
	a = m.M
	aD = eM
	goto T
bo:
	aC = B
bq:
	if aC == 0 {
		goto br
	}
	cs = *(*int32)(unsafe.Add(a, uint32(aC)+128))
	if cs != s {
		aC = cs
		goto bq
	}
	goto s
br:
	eL = m.G14
	aD = base.B2i32(s == eL)
	goto T
aW:
	N = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cQ = *(*int32)(unsafe.Add(a, uint32(N)+92))
	p = *(*int32)(unsafe.Add(a, uint32(cQ)))
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(cQ))) = aE
	if p == aE {
		goto bs
	}
	eP = m.G5
	if p != eP {
		goto bt
	}
bs:
	if p == 0 {
		goto C
	}
	cR = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cR {
		goto C
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cS
	if cS != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
C:
	cV = 0
	P = cV
	Q = cV
	cW = aE
bu:
	Fn4118(m, N, b+80, b+76, b+72)
	a = m.M
	cX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cX {
		goto ap
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cY
	if cY != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ap:
	cZ = *(*int32)(unsafe.Add(a, uint32(N)+92))
	ai = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = cW
	if ai == 0 {
		goto D
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < c0 {
		goto D
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = c1
	if c1 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
D:
	if Q == 0 {
		goto E
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < c2 {
		goto E
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = c3
	if c3 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
E:
	if P == 0 {
		goto F
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < c4 {
		goto F
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = c5
	if c5 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
F:
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ak == 0 {
		goto aq
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(ak)+20))
	if eQ == D {
		goto aq
	}
	eR = m.Env.PyException_SetTraceback(m, ak, D)
	a = m.M
aq:
	al = *(*int32)(unsafe.Add(a, uint32(N)+88))
	*(*int32)(unsafe.Add(a, uint32(N)+88)) = ak
	if al == 0 {
		goto G
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < c6 {
		goto G
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = c7
	if c7 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
G:
	if aj == 0 {
		goto H
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < c8 {
		goto H
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = c9
	if c9 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
H:
	if D == 0 {
		goto I
	}
	da = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < da {
		goto I
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = db
	if db != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
I:
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aH
	t = g
	u = 755
	goto e
bt:
	aF = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cT {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = cT + 1
bv:
	O = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if O != 0 {
		goto bw
	}
	aG = 0
ar:
	P = aG
	Q = aF
	cW = p
	goto bu
bw:
	cU = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cU {
		aG = O
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = cU + 1
	aG = O
	goto ar
}
func Fn5693(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, bT, b, ak, al, h, am, O, P, an, Q, ao, R, ap, aq, ar int32
	var bU, as, bV, at, au, S, T, bW, U, V, q, r, bX, bY, bZ, b0 int32
	var av, W, aw, X, ax, Y, ay, B, b1, b2, b3, az, b4, aA, Z, b5 int32
	var aa, b6, v, aB, aC, b7, b8, b9, aD, e, ca, aE, cb, aF, cc, cd int32
	var f, aG, aH, aI, ce, cf, ab, ac, aJ, aK, aL, aM, w, s, aN, aO int32
	var ad, c, aP, aQ, aR, aS, aT, cg, ae, ch, x, aU, aV, ci, cj, ck int32
	var aW, d, cl, aX, cm, aY, cn, co, g, C, aZ, cp, cq, af, ag, a0 int32
	var a1, a2, a3, y, t, a4, a5, a6, i, a7, a8, a9, ba, bb, cr, bc int32
	var cs, bd, ct, cu, u, cv, cw, D, be, bf, bg, bh, bi, bj, bk, bl int32
	var bm, bn, bo, bp, bq, br, bs, bt, bu, E, ah, ai, bv, bw, bx, aj int32
	var j, k, l, by, bz, n, o, bA, bB, p, F, bC, bD, G, bE, bF int32
	var H, bG, bH, bI, bJ, z, I, cx, cy, cz, J, bK, bL, K, bM, bN int32
	var L, bO, bP, bQ, bR, bS, A int32
	var cA, cB int64
	_, _ = b3, cz
	N = 0
	bT = m.G0
	b = bT - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	ak = 3
	if ak < l2 {
		goto H
	}
	al = ak
I:
	h = m.Env.PyTuple_FromArray(m, l1+12, al+-3)
	a = m.M
	if h == 0 {
		A = N
		goto a
	}
	am = m.G1
	cA = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cB
	if l3 == 0 {
		goto q
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto r
	}
	if O == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto J
	case 1:
		goto K
	case 2:
		goto L
	default:
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	an = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < an {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = an + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
L:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ao {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ao + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
K:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ap {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ap + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
J:
	aq = 3
	if l2 < aq {
		goto P
	}
	ar = aq
Q:
	bU = m.G1
	as = 0
	bV = Fn5575(m, l3, l1+l2<<2, b+80, 0, b+64, ar, O, bU+34323, as)
	a = m.M
	if bV < as {
		goto r
	}
	if 2 < l2 {
		goto b
	}
	at = 3
	au = l2 & at
	if au == at {
		V = l2
		goto R
	}
	S = b + 64 + l2<<2
	T = 0
S:
	bW = *(*int32)(unsafe.Add(a, uint32(S)))
	if bW == 0 {
		goto T
	}
	U = T + 1
	if au^U != 3 {
		S = S + 4
		T = U
		goto S
	}
	V = l2 + U
R:
	if uint32(l2) < 3 {
		goto b
	}
	q = V
	r = b + 64 + V<<2
U:
	bX = *(*int32)(unsafe.Add(a, uint32(r)))
	if bX == 0 {
		z = q
		goto c
	}
	bY = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if bY != 0 {
		goto V
	}
	z = q + 1
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + 34323
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I + 24710
	cx = m.G10
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = m.Env.PyErr_Format(m, cy, I+98279, b+32)
	a = m.M
r:
	J = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if J == 0 {
		goto d
	}
	bK = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bK {
		goto d
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bL
	if bL != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
d:
	K = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if K == 0 {
		goto g
	}
	bM = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bM {
		goto g
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bN
	if bN != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
g:
	L = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if L == 0 {
		goto h
	}
	bO = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bO {
		goto h
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bP
	if bP != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
h:
	bQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741824 <= bQ {
		goto s
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bR
	if bR != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	bS = m.G1
	Fn5456(m, bS+34224, 883, bS+939)
	a = m.M
	A = N
a:
	m.G0 = b + 112
	return A
H:
	al = l2
	goto I
W:
	z = q + 2
	goto c
X:
	z = q + 3
	goto c
T:
	z = l2 + T
	goto c
b:
	az = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+64))
	b5 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[91])))
	aa = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[92])))
	b6 = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, b5, aa, b6)
	a = m.M
	if v == 0 {
		goto Y
	}
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aB {
		e = v
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aB + 1
	e = v
t:
	ca = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[93])))
	cb = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(cb)+72))
	if aF == 0 {
		goto Z
	}
	cc = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, e, aE)
	a = m.M
	f = cc
aa:
	if f != 0 {
		goto ab
	}
	aG = 0
	bu = 884
	E = e
	ah = aG
	ai = aG
ac:
	bv = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bv {
		goto u
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bw
	if bw != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
u:
	bx = m.G1
	Fn5456(m, bx+34224, bu, bx+939)
	a = m.M
	aj = 0
	if ah == aj {
		n = aj
		o = ai
		goto i
	}
	j = ah
	k = aj
	l = ai
e:
	by = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < by {
		n = k
		o = l
		goto i
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bz
	if bz != 0 {
		n = k
		o = l
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	n = k
	o = l
i:
	if o == 0 {
		p = n
		goto f
	}
	bA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bA {
		p = n
		goto f
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bB
	if bB != 0 {
		p = n
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	p = n
f:
	F = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if F == 0 {
		goto j
	}
	bC = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bC {
		goto j
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bD
	if bD != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
j:
	G = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if G == 0 {
		goto k
	}
	bE = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bE {
		goto k
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bF
	if bF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
k:
	H = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if H == 0 {
		goto l
	}
	bG = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bG {
		goto l
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bH
	if bH != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
l:
	bI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741824 <= bI {
		A = p
		goto a
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bJ
	if bJ != 0 {
		A = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	A = p
	goto a
q:
	if l2 < 3 {
		goto ad
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aw {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aw + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = W
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ax {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ax + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ay {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ay + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Y
	goto b
P:
	ar = l2
	goto Q
V:
	bZ = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if bZ == 0 {
		goto W
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if b0 == 0 {
		goto X
	}
	av = q + 4
	if av != 3 {
		q = av
		r = r + 16
		goto U
	}
	goto b
ad:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 34323
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 24710
	b1 = m.G10
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_Format(m, b2, B+98279, b)
	a = m.M
	goto d
v:
	bt = m.G1
	Fn5456(m, bt+34224, br, bt+939)
	a = m.M
	j = c
	k = 0
	l = bs
	goto e
m:
	br = 885
	bs = 0
	goto v
n:
	bq = m.G1
	Fn5456(m, bq+34224, 884, bq+939)
	a = m.M
	p = 0
	goto f
Y:
	aC = m.Env.PyErr_Occurred(m)
	a = m.M
	if aC == 0 {
		goto ah
	}
	b7 = m.G11
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_GivenExceptionMatches(m, aC, b8)
	a = m.M
	if b9 == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ah:
	aD = Fn5459(m, aa)
	a = m.M
	if aD == 0 {
		goto n
	}
	e = aD
	goto t
Z:
	cd = m.Env.PyObject_GetAttr(m, e, aE)
	a = m.M
	f = cd
	goto aa
ab:
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aH {
		goto w
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aI
	if aI != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	ce = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cf = m.G43
	if ce == cf {
		goto ai
	}
	w = f
	s = 0
	aN = b + 84
	aO = -2147483648
aj:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	c = Fn5445(m, w, aN, aO, ad)
	a = m.M
	if s == ad {
		goto o
	}
	aP = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aP {
		goto o
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aQ
	if aQ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
o:
	aR = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aR {
		goto x
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aS
	if aS != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
x:
	if c == 0 {
		goto n
	}
	aT = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[91])))
	ae = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[94])))
	ch = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, cg, ae, ch)
	a = m.M
	if x == 0 {
		goto ak
	}
	aU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aU {
		d = x
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aU + 1
	d = x
y:
	cl = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[95])))
	cm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(cm)+72))
	if aY == 0 {
		goto al
	}
	cn = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, d, aX)
	a = m.M
	g = cn
am:
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if g == 0 {
		goto an
	}
	if 1073741823 < C {
		goto z
	}
	aZ = C + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aZ
	if aZ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	cp = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cq = m.G43
	if cp == cq {
		goto ao
	}
	y = g
	t = 0
	a4 = b + 84
	a5 = -2147483647
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	a6 = 0
	i = Fn5445(m, y, a4, a5, a6)
	a = m.M
	if t == a6 {
		goto p
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a7 {
		goto p
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a8
	if a8 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
p:
	a9 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a9 {
		goto A
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ba
	if ba != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
A:
	if i == 0 {
		goto m
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bb {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bb + 1
aq:
	cr = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[96])))
	cs = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(cs)+72))
	if bd == 0 {
		goto ar
	}
	ct = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, Z, bc)
	a = m.M
	u = ct
as:
	if u != 0 {
		goto at
	}
	bu = 886
	E = c
	ah = c
	ai = i
	goto ac
ai:
	ab = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aJ {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aJ + 1
au:
	aK = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aK {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aK + 1
av:
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aL {
		goto B
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aM
	if aM != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	w = ab
	s = ac
	aN = b + 80
	aO = 1
	goto aj
ak:
	aV = m.Env.PyErr_Occurred(m)
	a = m.M
	if aV == 0 {
		goto aw
	}
	ci = m.G11
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_GivenExceptionMatches(m, aV, cj)
	a = m.M
	if ck == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aw:
	aW = Fn5459(m, ae)
	a = m.M
	if aW == 0 {
		goto m
	}
	d = aW
	goto y
al:
	co = m.Env.PyObject_GetAttr(m, d, aX)
	a = m.M
	g = co
	goto am
an:
	if 1073741823 < C {
		goto C
	}
	bn = C + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bn
	if bn != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	bo = m.G1
	Fn5456(m, bo+34224, 885, bo+939)
	a = m.M
	bp = 0
	j = c
	k = bp
	l = bp
	goto e
ao:
	af = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < a0 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = a0 + 1
ax:
	a1 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < a1 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = a1 + 1
ay:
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
	y = af
	t = ag
	a4 = b + 80
	a5 = 2
	goto ap
ar:
	cu = m.Env.PyObject_GetAttr(m, Z, bc)
	a = m.M
	u = cu
	goto as
at:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	cv = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	D = m.Env.PyObject_VectorcallMethod(m, cw, b+80, int32(-2147483641), int32(0))
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < be {
		goto E
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bf
	if bf != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
E:
	bg = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bg {
		goto F
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bh
	if bh != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
F:
	if D == 0 {
		br = 886
		bs = i
		goto v
	}
	bi = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bi {
		goto G
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bj
	if bj != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
G:
	bk = m.G5
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < bl {
		j = c
		k = bk
		l = i
		goto e
	}
	bm = m.G5
	*(*int32)(unsafe.Add(a, uint32(bm))) = bl + 1
	j = c
	k = bm
	l = i
	goto e
}
func Fn5814(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a9, dB, b, dC, aJ, aK, ba, dD, dE, u, ao, dF, dG, dH, ap, bb int32
	var g, j, V, dI, aL, v, dJ, bc, aM, aq, dK, dL, dM, bd, be, bf int32
	var aN, bg, dN, w, x, y, f, dO, dP, dQ, bh, bi, bj, bk, bl, bm int32
	var dR, bn, dS, bo, dT, bp, H, bq, dU, br, dV, bs, dW, dX, k, aO int32
	var bt, dY, bu, dZ, bv, d0, d1, l, bw, bx, d2, aP, d3, by, d4, d5 int32
	var d6, d7, z, bz, bA, bB, I, ar, d8, d9, W, bC, bD, J, K, L int32
	var aQ, bE, aR, bF, as, N, bG, bH, ea, eb, ec, ed, ee, ef, O, bI int32
	var eg, c, bJ, at, eh, bK, ei, ej, ek, el, X, aS, bL, bM, em, bN int32
	var en, eo, ep, eq, er, bO, es, bP, et, Y, bQ, eu, bR, ev, bS, ew int32
	var ex, ey, Z, aT, bT, bU, ez, bV, eA, eB, eC, eD, eE, bW, eF, bX int32
	var eG, aa, bY, eH, bZ, b0, eI, b1, eJ, eK, eL, ab, aU, b2, b3, eM int32
	var b4, eN, eO, eP, eQ, eR, b5, eS, b6, eT, ac, b7, eU, b8, eV, eW int32
	var eX, b9, ca, eY, eZ, e0, ad, cb, cc, cd, e1, ce, e2, cf, e3, e4 int32
	var A, au, aV, e5, ae, cg, e6, e7, e8, aW, ch, e9, ci, fa, av, af int32
	var aw, fb, cj, ck, cl, cm, ax, fc, cn, co, fd, aX, cp, aY, fe, ay int32
	var i, aZ, az, P, aA, cq, cr, ff, aB, cs, aC, aD, aE, fg, ct, fh int32
	var cu, fi, cv, fj, a0, a1, a2, a3, cw, fk, cx, cy, fl, a4, h, fm int32
	var cz, fn, cA, fo, fp, n, ag, cB, fq, cC, fr, cD, fs, ft, B, cE int32
	var cF, fu, ah, fv, fw, fx, a5, cG, cH, cI, cJ, C, cK, cL, cM, fy int32
	var fz, cN, fA, fB, ai, cO, cP, cQ, cR, cS, fC, fD, Q, cT, cU, cV int32
	var D, cW, cX, fE, cY, fF, cZ, fG, fH, o, fI, c0, fJ, c1, fK, fL int32
	var p, c2, c3, fM, aj, c4, c5, c6, fN, fO, fP, a6, E, c7, c8, c9 int32
	var fQ, fR, da, fS, fT, db, dc, dd, de, df, ak, dg, dh, di, dj, a7 int32
	var fU, fV, R, dk, dl, dm, q, r, s, dn, do, d, e, aF, dp, dq int32
	var al, aG, aH, dr, ds, dt, a8, S, T, U, du, dv, F, G, t, dw int32
	var dx, aI, dy, dz, dA, am, an int32
	var fW int64
	_, _, _ = dH, dM, fd
	a9 = 0
	dB = m.G0
	b = dB - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a9
	dC = m.G1
	fW = *(*int64)(unsafe.Add(a, uint32(dC)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fW
	if l3 == a9 {
		goto w
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aJ < 0 {
		goto c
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
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aq + 49236
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aq + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aq + 98896
	dK = m.G10
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = m.Env.PyErr_Format(m, dL, aq+98279, b)
	a = m.M
c:
	dA = m.G1
	Fn5725(m, dA+49229, 430, dA+2436)
	a = m.M
	am = 0
	an = b
g:
	m.G0 = an + 128
	return am
y:
	f = m.Env.PyMemoryView_FromObject(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	if f != 0 {
		goto ab
	}
	dO = m.G10
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = Fn5780(m, V, dP)
	a = m.M
	if dQ != 0 {
		goto ac
	}
	Fn5782(m, V, y, x, w)
	a = m.M
	d = 432
	e = 0
a:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aF == 0 {
		goto k
	}
	dp = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dp {
		goto k
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dq
	if dq != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
k:
	al = e
	aG = d
l:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aH == 0 {
		goto m
	}
	dr = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dr {
		goto m
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ds
	if ds != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
m:
	dt = m.G1
	Fn5725(m, dt+49229, aG, dt+2436)
	a = m.M
	a8 = 0
	if f == a8 {
		F = a8
		G = al
		t = b
		goto n
	}
	S = a8
	T = al
	U = b
o:
	du = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < du {
		F = S
		G = T
		t = U
		goto n
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dv
	if dv != 0 {
		F = S
		G = T
		t = U
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	F = S
	G = T
	t = U
n:
	if G == 0 {
		goto p
	}
	dw = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dw {
		goto p
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dx
	if dx != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
p:
	aI = *(*int32)(unsafe.Add(a, uint32(t)+52))
	if aI == 0 {
		am = F
		an = t
		goto g
	}
	dy = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dy {
		am = F
		an = t
		goto g
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dz
	if dz != 0 {
		am = F
		an = t
		goto g
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	am = F
	an = t
	goto g
ad:
	bf = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bf {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bf + 1
ae:
	aN = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bg {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bg + 1
af:
	dN = m.Env.PyException_GetTraceback(m, v)
	a = m.M
	w = dN
	x = v
	y = aN
	goto y
ag:
	if u == 0 {
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bd {
		goto c
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = be
	if be != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
q:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = j
	V = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dI = *(*int32)(unsafe.Add(a, uint32(V)+92))
	aL = dI
ah:
	v = *(*int32)(unsafe.Add(a, uint32(aL)))
	if v == 0 {
		goto ai
	}
	dJ = m.G5
	if v != dJ {
		goto ad
	}
ai:
	bc = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	if bc != 0 {
		aL = bc
		goto ah
	}
	aM = 0
	w = aM
	x = aM
	y = aM
	goto y
w:
	if l2 != 1 {
		goto aa
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	bb = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bb {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bb + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ap
	g = ap
	goto q
x:
	dD = m.G1
	dE = Fn5771(m, l3, l1+l2<<2, b+64, b+52, l2, aJ, dD+49236)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if dE < 0 {
		goto ag
	}
	if l2 != 0 {
		g = u
		goto q
	}
	if u != 0 {
		g = u
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ao = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ao + 49236
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ao + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ao + 98896
	dF = m.G10
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = m.Env.PyErr_Format(m, dG, ao+98279, b+32)
	a = m.M
	goto c
Z:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	ba = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ba {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = ba + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aK
	goto x
b:
	dn = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dn {
		d = q
		e = r
		goto a
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = do
	if do != 0 {
		d = q
		e = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	d = q
	e = r
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	bJ = 0
	at = 436
	if c == bJ {
		d = at
		e = bJ
		goto a
	}
	eh = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[99])))
	if c == bK {
		goto d
	}
	ei = m.G5
	if c == ei {
		goto al
	}
	ej = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ek = m.G17
	if ej != ek {
		goto am
	}
	el = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if el != 1 {
		goto r
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aS = X & 32
	bL = int32(uint32(X)>>2) & 7
	if bL == 1 {
		goto an
	}
	if bL != 2 {
		goto ao
	}
	if aS == 0 {
		goto ap
	}
	if X&64 != 0 {
		goto aq
	}
	bM = 28
ar:
	em = int32(*(*uint16)(unsafe.Add(a, uint32(c+bM))))
	Y = em
h:
	if Y != 99 {
		goto r
	}
d:
	b9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b9 {
		goto A
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ca
	if ca != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
as:
	ch = *(*int32)(unsafe.Add(a, uint32(f)+48))
	switch ch + 1 {
	case 0:
		goto at
	default:
		av = ch
	case 2:
		goto au
	}
B:
	af = b + 79
	aw = av
av:
	fb = m.G1
	cj = 100
	ck = base.I32_div_s(aw, cj)
	cl = aw - ck*cj
	cm = cl >> 31
	ax = cl ^ cm - cm
	fc = int32(*(*uint16)(unsafe.Add(a, uint32(fb+412352+ax<<1))))
	*(*uint16)(unsafe.Add(a, uint32(af+-3))) = uint16(fc)
	cn = af + -2
	if 198 < uint32(aw+99) {
		af = cn
		aw = ck
		goto av
	}
	co = af + -3
	fd = base.B2i32(uint32(ax) < 10)
	if uint32(ax) < 10 {
		goto aw
	}
	aX = co
ax:
	cp = b + 78 - aX
	if -1 < av {
		ay = aX
		i = cp
		goto ay
	}
	if uint32(ax) < 10 {
		goto az
	}
	aY = af + -4
aA:
	fe = 45
	*(*uint8)(unsafe.Add(a, uint32(aY))) = uint8(fe)
	ay = aY
	i = cp + 1
ay:
	if i == 1 {
		goto aB
	}
	aZ = 0
	if aZ < i {
		goto aC
	}
	az = aZ
aD:
	P = m.Env.PyUnicode_New(m, az, int32(127))
	a = m.M
	if P != 0 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	d = 442
	e = aZ
	goto a
aF:
	eg = m.Env.PyObject_GetAttr(m, f, bn)
	a = m.M
	c = eg
	goto z
ac:
	bp = m.G1
	Fn5725(m, bp+49229, 432, bp+2436)
	a = m.M
	Fn5773(m, V, b+124, b+120, b+116)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)+120))
	bq = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bq {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bq + 1
aG:
	dU = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[100])))
	dV = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(dV)+72))
	if bs == 0 {
		goto aH
	}
	dW = m.T0[bs].(func(*base.Module, int32, int32) int32)(m, g, br)
	a = m.M
	k = dW
aI:
	aO = 434
	if k != 0 {
		goto aJ
	}
	bt = 0
	J = aO
	K = bt
	L = bt
e:
	aQ = J
	bE = K
	aR = L
	bF = 0
aK:
	as = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = N
	Fn5707(m, bE)
	a = m.M
	Fn5707(m, bF)
	a = m.M
	Fn5815(m, as, b+100, b+96, b+92)
	a = m.M
	Fn5773(m, as, b+112, b+108, b+104)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bG {
		goto C
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bH
	if bH != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
C:
	ea = *(*int32)(unsafe.Add(a, uint32(b)+100))
	eb = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ec = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn5782(m, as, ea, eb, ec)
	a = m.M
	ed = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ee = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ef = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn5816(m, as, ed, ee, ef)
	a = m.M
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = O
	bI = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn5782(m, V, y, x, w)
	a = m.M
	if bI != 0 {
		q = aQ
		r = aR
		s = bI
		goto b
	}
	d = aQ
	e = aR
	goto a
ab:
	if y == 0 {
		goto s
	}
	bh = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bh {
		goto s
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bi
	if bi != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
s:
	if x == 0 {
		goto t
	}
	bj = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bj {
		goto t
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bk
	if bk != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
t:
	if w == 0 {
		goto u
	}
	bl = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bl {
		goto u
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bm
	if bm != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
u:
	dR = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[101])))
	dS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(dS)+72))
	if bo == 0 {
		goto aF
	}
	dT = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, f, bn)
	a = m.M
	c = dT
	goto z
aH:
	dX = m.Env.PyObject_GetAttr(m, g, br)
	a = m.M
	k = dX
	goto aI
aJ:
	dY = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[102])))
	dZ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(dZ)+72))
	if bv == 0 {
		goto aL
	}
	d0 = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, k, bu)
	a = m.M
	l = d0
aM:
	if l != 0 {
		goto aN
	}
	J = aO
	K = k
	L = 0
	goto e
aL:
	d1 = m.Env.PyObject_GetAttr(m, k, bu)
	a = m.M
	l = d1
	goto aM
aN:
	bw = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bw {
		goto D
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bx
	if bx != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
D:
	d2 = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[103])))
	d3 = m.G5
	if aP == d3 {
		goto aO
	}
	by = *(*int32)(unsafe.Add(a, uint32(l)+4))
	d4 = *(*int32)(unsafe.Add(a, uint32(by)+84))
	d5 = m.G17
	if by == d5 {
		goto E
	}
	if d4&268435456 == 0 {
		goto E
	}
aO:
	d6 = m.Env.PyNumber_Remainder(m, aP, l)
	a = m.M
	z = d6
aP:
	if z != 0 {
		goto aQ
	}
	bz = 0
	aQ = aO
	bE = bz
	aR = bz
	bF = l
	goto aK
E:
	d7 = m.Env.PyUnicode_Format(m, aP, l)
	a = m.M
	z = d7
	goto aP
aQ:
	bA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bA {
		goto F
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bB
	if bB != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = z
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I
	ar = 435
	d8 = m.G10
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	W = Fn5724(m, d9, b+68, -2147483647)
	a = m.M
	if W == I {
		J = ar
		K = I
		L = z
		goto e
	}
	Fn5774(m, W, H)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bC {
		J = ar
		K = I
		L = z
		goto e
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bD
	if bD != 0 {
		J = ar
		K = I
		L = z
		goto e
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	J = ar
	K = I
	L = z
	goto e
aR:
	fN = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[104])))
	fO = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	fP = m.G17
	if fO != fP {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aj
	E = aj
aT:
	c7 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c7 {
		goto G
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c8
	if c8 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
G:
	c9 = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fR
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = D
	da = *(*int32)(unsafe.Add(a, uint32(D)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	fS = *(*int32)(unsafe.Add(a, uint32(D)+8))
	fT = *(*int32)(unsafe.Add(a, uint32(E)+8))
	db = *(*int32)(unsafe.Add(a, uint32(E)+16))
	dc = 25
	dd = 31
	de = 2
	df = 7
	ak = Fn5791(m, b+64, 4, fS+fT+41, db<<(uint(dc)%32)>>(uint(dd)%32)+int32(uint32(db)>>(uint(de)%32))&df|(da<<(uint(dc)%32)>>(uint(dd)%32)+int32(uint32(da)>>(uint(de)%32))&df))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ak
	if ak != 0 {
		goto aU
	}
	d = 437
	e = 0
	goto a
H:
	c6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c6
	q = c4
	r = c6
	s = c5
	goto b
I:
	cW = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cW {
		goto J
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cX
	if cX != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
J:
	fE = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[100])))
	fF = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(fF)+72))
	if cZ == 0 {
		goto aV
	}
	fG = m.T0[cZ].(func(*base.Module, int32, int32) int32)(m, g, cY)
	a = m.M
	o = fG
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = o
	if o == 0 {
		d = aV
		e = au
		goto a
	}
	fI = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[102])))
	fJ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(fJ)+72))
	if c1 == 0 {
		goto aX
	}
	fK = m.T0[c1].(func(*base.Module, int32, int32) int32)(m, o, c0)
	a = m.M
	p = fK
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = p
	if p == 0 {
		d = aV
		e = au
		goto a
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c2 {
		goto K
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c3
	if c3 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
K:
	fM = m.G1
	aj = m.Env.PyObject_Str(m, p)
	a = m.M
	if aj != 0 {
		goto aR
	}
	c4 = 438
	c5 = p
	goto H
f:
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
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cd
	if ad == cd {
		goto as
	}
	e1 = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[101])))
	e2 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(e2)+72))
	if cf == 0 {
		goto aZ
	}
	e3 = m.T0[cf].(func(*base.Module, int32, int32) int32)(m, f, ce)
	a = m.M
	A = e3
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = A
	au = 0
	aV = 438
	if A == au {
		d = aV
		e = au
		goto a
	}
	e5 = m.G1
	ae = m.Env.PyObject_Repr(m, A)
	a = m.M
	if ae != 0 {
		goto a1
	}
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cg
	al = cg
	aG = 438
	goto l
a2:
	eY = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[107])))
	e0 = m.G5
	ad = base.B2i32(eZ != e0)
	goto f
al:
	eV = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[108])))
	eX = m.G5
	if eW != eX {
		goto a2
	}
	goto d
r:
	ev = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[108])))
	if c == bS {
		goto d
	}
	ew = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ex = m.G17
	if ew != ex {
		goto a3
	}
	ey = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ey != 1 {
		goto v
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aT = Z & 32
	bT = int32(uint32(Z)>>2) & 7
	if bT == 1 {
		goto a4
	}
	if bT != 2 {
		goto a5
	}
	if aT == 0 {
		goto a6
	}
	if Z&64 != 0 {
		goto a7
	}
	bU = 28
a8:
	ez = int32(*(*uint16)(unsafe.Add(a, uint32(c+bU))))
	aa = ez
i:
	if aa != 98 {
		goto v
	}
	goto d
am:
	bQ = 0
	eu = m.Env.PyObject_RichCompare(m, c, bK, int32(3))
	a = m.M
	bR = Fn5803(m, eu)
	a = m.M
	if bR < bQ {
		d = at
		e = bQ
		goto a
	}
	if bR == 0 {
		goto d
	}
	goto r
ao:
	if aS == 0 {
		goto a9
	}
	if X&64 != 0 {
		goto ba
	}
	bO = 28
bb:
	bP = c + bO
bc:
	et = *(*int32)(unsafe.Add(a, uint32(bP)))
	Y = et
	goto h
ap:
	eq = *(*int32)(unsafe.Add(a, uint32(c)+28))
	er = int32(*(*uint16)(unsafe.Add(a, uint32(eq))))
	Y = er
	goto h
an:
	if aS == 0 {
		goto bd
	}
	if X&64 != 0 {
		goto be
	}
	bN = 28
bf:
	en = int32(*(*uint8)(unsafe.Add(a, uint32(c+bN))))
	Y = en
	goto h
aq:
	bM = 20
	goto ar
bd:
	eo = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(eo))))
	Y = ep
	goto h
be:
	bN = 20
	goto bf
a9:
	es = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bP = es
	goto bc
ba:
	bO = 20
	goto bb
v:
	b0 = 0
	eI = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[107])))
	if c == b1 {
		ad = b0
		goto f
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eK = m.G17
	if eJ != eK {
		goto bg
	}
	eL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if eL != 1 {
		goto bh
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aU = ab & 32
	b2 = int32(uint32(ab)>>2) & 7
	if b2 == 1 {
		goto bi
	}
	if b2 != 2 {
		goto bj
	}
	if aU == 0 {
		goto bk
	}
	if ab&64 != 0 {
		goto bl
	}
	b3 = 28
bm:
	eM = int32(*(*uint16)(unsafe.Add(a, uint32(c+b3))))
	ac = eM
j:
	if ac == 66 {
		ad = b0
		goto f
	}
bh:
	ad = 1
	goto f
a3:
	bY = 0
	eH = m.Env.PyObject_RichCompare(m, c, bS, int32(3))
	a = m.M
	bZ = Fn5803(m, eH)
	a = m.M
	if bZ < bY {
		d = at
		e = bY
		goto a
	}
	if bZ == 0 {
		goto d
	}
	goto v
a5:
	if aT == 0 {
		goto bn
	}
	if Z&64 != 0 {
		goto bo
	}
	bW = 28
bp:
	bX = c + bW
bq:
	eG = *(*int32)(unsafe.Add(a, uint32(bX)))
	aa = eG
	goto i
a6:
	eD = *(*int32)(unsafe.Add(a, uint32(c)+28))
	eE = int32(*(*uint16)(unsafe.Add(a, uint32(eD))))
	aa = eE
	goto i
a4:
	if aT == 0 {
		goto br
	}
	if Z&64 != 0 {
		goto bs
	}
	bV = 28
bt:
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(c+bV))))
	aa = eA
	goto i
a7:
	bU = 20
	goto a8
br:
	eB = *(*int32)(unsafe.Add(a, uint32(c)+28))
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(eB))))
	aa = eC
	goto i
bs:
	bV = 20
	goto bt
bn:
	eF = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bX = eF
	goto bq
bo:
	bW = 20
	goto bp
bg:
	b7 = 0
	eU = m.Env.PyObject_RichCompare(m, c, b1, int32(3))
	a = m.M
	b8 = Fn5803(m, eU)
	a = m.M
	if b8 < b7 {
		d = at
		e = b7
		goto a
	}
	ad = b8
	goto f
bj:
	if aU == 0 {
		goto bu
	}
	if ab&64 != 0 {
		goto bv
	}
	b5 = 28
bw:
	b6 = c + b5
bx:
	eT = *(*int32)(unsafe.Add(a, uint32(b6)))
	ac = eT
	goto j
bk:
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	eR = int32(*(*uint16)(unsafe.Add(a, uint32(eQ))))
	ac = eR
	goto j
bi:
	if aU == 0 {
		goto by
	}
	if ab&64 != 0 {
		goto bz
	}
	b4 = 28
bA:
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(c+b4))))
	ac = eN
	goto j
bl:
	b3 = 20
	goto bm
by:
	eO = *(*int32)(unsafe.Add(a, uint32(c)+28))
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(eO))))
	ac = eP
	goto j
bz:
	b4 = 20
	goto bA
bu:
	eS = *(*int32)(unsafe.Add(a, uint32(c)+28))
	b6 = eS
	goto bx
bv:
	b5 = 20
	goto bw
aZ:
	e4 = m.Env.PyObject_GetAttr(m, f, ce)
	a = m.M
	A = e4
	goto a0
a1:
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[104])))
	e7 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	e8 = m.G17
	if e7 == e8 {
		*(*int32)(unsafe.Add(a, uint32(b)+120)) = ae
		D = ae
		goto I
	}
	aW = Fn5786(m, ae, e6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aW
	if aW != 0 {
		D = aW
		goto I
	}
	al = 0
	aG = 438
	goto l
M:
	d = 442
	e = 0
	goto a
N:
	cK = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cK {
		goto O
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cL
	if cL != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
O:
	cM = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fz
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	cN = *(*int32)(unsafe.Add(a, uint32(C)+16))
	fA = *(*int32)(unsafe.Add(a, uint32(C)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	fB = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ai = Fn5791(m, b+64, 4, fA+fB+36, cN<<25>>31+int32(uint32(cN)>>2)&7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ai
	if ai != 0 {
		goto bB
	}
	q = 441
	r = ag
	s = h
	goto b
au:
	cG = 0
	cH = m.G5
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < cI {
		S = cH
		T = cG
		U = b
		goto o
	}
	cJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cI + 1
	S = cJ
	T = cG
	U = b
	goto o
at:
	e9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e9 != 0 {
		d = 440
		e = 0
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, uint32(f)+48))
	if ci != -1 {
		av = ci
		goto B
	}
	fa = m.Env.PyErr_Occurred(m)
	a = m.M
	if fa != 0 {
		goto M
	}
	av = -1
	goto B
aw:
	aX = cn
	goto ax
az:
	aY = co
	goto aA
P:
	fm = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[100])))
	fn = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(fn)+72))
	if cA == 0 {
		goto bC
	}
	fo = m.T0[cA].(func(*base.Module, int32, int32) int32)(m, g, cz)
	a = m.M
	n = fo
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = n
	ag = 0
	cB = 442
	if n == ag {
		q = cB
		r = ag
		s = h
		goto b
	}
	fq = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[102])))
	fr = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(fr)+72))
	if cD == 0 {
		goto bE
	}
	fs = m.T0[cD].(func(*base.Module, int32, int32) int32)(m, n, cC)
	a = m.M
	B = fs
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = B
	if B == 0 {
		q = cB
		r = ag
		s = h
		goto b
	}
	cE = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cE {
		goto Q
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cF
	if cF != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Q:
	fu = m.G1
	ah = m.Env.PyObject_Str(m, B)
	a = m.M
	if ah != 0 {
		goto bG
	}
	c4 = 442
	c5 = h
	goto H
aB:
	fl = int32(*(*int8)(unsafe.Add(a, uint32(ay))))
	a4 = m.Env.PyUnicode_FromOrdinal(m, fl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a4
	if a4 == 0 {
		goto M
	}
	h = a4
	goto P
aE:
	aA = az - i
	cq = *(*int32)(unsafe.Add(a, uint32(P)+16))
	if cq&32 == 0 {
		goto bH
	}
	if cq&64 != 0 {
		goto bI
	}
	cr = 28
bJ:
	aB = P + cr
bK:
	if aA < 1 {
		goto R
	}
	if aA == 0 {
		goto R
	}
	base.MemoryFill(m, aB, int32(32), aA)
R:
	if i < 1 {
		goto S
	}
	cs = i & 3
	if uint32(i) < 4 {
		a1 = 0
		goto bL
	}
	aC = 0
bM:
	aD = aB + aA + aC
	aE = ay + aC
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	*(*uint8)(unsafe.Add(a, uint32(aD))) = uint8(fg)
	ct = 1
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(aE+ct))))
	*(*uint8)(unsafe.Add(a, uint32(aD+ct))) = uint8(fh)
	cu = 2
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(aE+cu))))
	*(*uint8)(unsafe.Add(a, uint32(aD+cu))) = uint8(fi)
	cv = 3
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(aE+cv))))
	*(*uint8)(unsafe.Add(a, uint32(aD+cv))) = uint8(fj)
	a0 = aC + 4
	if i&2147483644 != a0 {
		aC = a0
		goto bM
	}
	if cs == 0 {
		goto S
	}
	a1 = a0
bL:
	a2 = aB + (a1 + az - i)
	a3 = ay + a1
	cw = cs
bN:
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	*(*uint8)(unsafe.Add(a, uint32(a2))) = uint8(fk)
	cx = 1
	cy = cw + -1
	if cy != 0 {
		a2 = a2 + cx
		a3 = a3 + cx
		cw = cy
		goto bN
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = P
	h = P
	goto P
aC:
	az = i
	goto aD
bH:
	ff = *(*int32)(unsafe.Add(a, uint32(P)+28))
	aB = ff
	goto bK
bI:
	cr = 20
	goto bJ
bC:
	fp = m.Env.PyObject_GetAttr(m, g, cz)
	a = m.M
	n = fp
	goto bD
bE:
	ft = m.Env.PyObject_GetAttr(m, n, cC)
	a = m.M
	B = ft
	goto bF
bG:
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[104])))
	fw = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	fx = m.G17
	if fw == fx {
		*(*int32)(unsafe.Add(a, uint32(b)+116)) = ah
		C = ah
		goto N
	}
	a5 = Fn5786(m, ah, fv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a5
	if a5 != 0 {
		C = a5
		goto N
	}
	q = 442
	r = ag
	s = h
	goto b
bB:
	cO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cO {
		goto T
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cP
	if cP != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	cQ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cQ {
		goto U
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cR
	if cR != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ai
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cS
	fC = m.G10
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	Q = Fn5724(m, fD, b+60, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cS
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = Q
	if Q == 0 {
		cT = m.G1
		Fn5725(m, cT+49229, 443, cT+2436)
		a = m.M
		S = 0
		T = ai
		U = b
		goto o
	}
	Fn5774(m, Q, 0)
	a = m.M
	cU = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cU {
		goto V
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cV
	if cV != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	al = ai
	aG = 443
	goto l
aV:
	fH = m.Env.PyObject_GetAttr(m, g, cY)
	a = m.M
	o = fH
	goto aW
aX:
	fL = m.Env.PyObject_GetAttr(m, o, c0)
	a = m.M
	p = fL
	goto aY
aS:
	a6 = Fn5786(m, aj, fN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a6
	if a6 != 0 {
		E = a6
		goto aT
	}
	q = 438
	r = 0
	s = p
	goto b
aU:
	dg = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dg {
		goto W
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dh
	if dh != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	di = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < di {
		goto X
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dj
	if dj != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ak
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a7
	fU = m.G10
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	R = Fn5724(m, fV, b+60, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = R
	dk = 439
	if R == a7 {
		d = dk
		e = ak
		goto a
	}
	Fn5774(m, R, 0)
	a = m.M
	dl = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dl {
		goto Y
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dm
	if dm != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	d = dk
	e = ak
	goto a
}
func Fn7090(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eb, b, bk, ec, al, bl, aG, bm, aH, bn, aI, ed, ee, aJ, bo, aK int32
	var bp, am, ef, eg, eh, aL, ei, ej, bq, aM, aN, br, ek, bs, bt, aO int32
	var D, E, el, em, en, eo, bu, bv, an, aP, aQ, bw, ep, bx, by, J int32
	var eq, er, bz, bA, bB, bC, bD, d, bE, bF, bG, es, aR, et, K, bH int32
	var bI, eu, ev, ew, bJ, l, ex, ey, aS, aT, bK, bL, bM, bN, L, F int32
	var bO, bP, ez, c, bQ, bR, bS, bT, bU, eA, aU, eB, N, bV, bW, eC int32
	var eD, eE, bX, n, eF, eG, aV, aW, bY, bZ, b0, b1, b2, O, G, b3 int32
	var eH, i, b4, b5, b6, b7, P, b8, eI, eJ, eK, eL, b9, ca, cb, cc int32
	var Q, eM, eN, eO, eP, ao, cd, ce, eQ, eR, R, S, cf, cg, aX, aY int32
	var ch, ci, ap, q, t, aq, cj, ck, cl, cm, cn, aZ, co, eS, a0, eT int32
	var T, cp, cq, eU, eV, eW, cr, o, eX, eY, a1, a2, cs, ct, cu, cv int32
	var cw, U, H, cx, eZ, j, cy, cz, cA, cB, e0, e1, e2, e3, cC, cD int32
	var cE, cF, V, e4, e5, e6, e7, ar, cG, e8, e9, W, X, cH, cI, a3 int32
	var a4, cJ, cK, as, r, u, at, cL, cM, cN, cO, cP, a5, cQ, fa, a6 int32
	var fb, Y, cR, cS, fc, fd, fe, cT, p, ff, fg, a7, a8, cU, cV, cW int32
	var cX, cY, I, Z, cZ, fh, k, c0, c1, c2, c3, a9, fi, fj, fk, fl int32
	var c4, c5, c6, c7, c8, c9, da, db, ba, fm, fn, au, dc, dd, fo, fp int32
	var aa, ab, de, df, bb, bc, dg, dh, av, v, ac, aw, di, dj, dk, bd int32
	var dl, dm, be, fq, fr, ax, dn, do, fs, ft, ad, ae, dp, dq, bf, bg int32
	var dr, ds, ay, w, af, az, dt, du, dv, bh, dw, dx, bi, dy, dz, dA int32
	var dB, dC, dD, ag, aA, dE, dF, dG, dH, bj, e, f, g, h, dI, dJ int32
	var dK, dL, dM, dN, x, y, z, A, B, dO, dP, dQ, dR, dS, dT, dU int32
	var dV, dW, dX, ah, ai, dY, s, C, dZ, d0, aB, d1, d2, aC, d3, d4 int32
	var aj, aD, fu, fv, fw, aE, d5, d6, aF, d7, d8, d9, ak int32
	var fx, ea int64
	_, _, _ = eh, eq, fw
	eb = m.G0
	b = eb - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	bk = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ec
	fx = *(*int64)(unsafe.Add(a, uint32(bk)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fx
	if l3 == 0 {
		goto z
	}
	al = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if al < 0 {
		goto c
	}
	if al == 0 {
		goto z
	}
	bl = l1 + l2<<2
	switch l2 {
	case 0:
		goto ai
	case 1:
		goto A
	case 2:
		goto aj
	default:
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = am + 88623
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = am + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = am + 24710
	ef = m.G10
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = m.Env.PyErr_Format(m, eg, am+98279, b)
	a = m.M
d:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aF == 0 {
		goto i
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < d7 {
		goto i
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = d8
	if d8 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
i:
	d9 = m.G1
	Fn6817(m, d9+88503, 87, d9+2180)
	a = m.M
	ak = 0
e:
	m.G0 = b + 80
	return ak
c:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aE == 0 {
		goto d
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < d5 {
		goto d
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = d6
	if d6 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aD + 88623
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aD + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aD + 24710
	fu = m.G10
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	fw = m.Env.PyErr_Format(m, fv, aD+98279, b+32)
	a = m.M
	goto c
al:
	aj = D + 2
	goto b
am:
	aj = D + 3
	goto b
f:
	bv = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[113])))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[114])))
	if bw < 1 {
		goto B
	}
	ep = *(*int32)(unsafe.Add(a, uint32(an)+16))
	if ep != 16 {
		goto B
	}
	bx = m.G1
	by = bw + -1
	*(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[114]))) = by
	J = *(*int32)(unsafe.Add(a, uint32(bx+825892+by<<2)+1996))
	ea = 0
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = ea
	*(*int64)(unsafe.Add(a, uint32(J))) = ea
	eq = m.Env.PyObject_Init(m, J, an)
	a = m.M
	m.Env.PyObject_GC_Track(m, J)
	a = m.M
	d = J
an:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aQ
	bE = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bE {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bE + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aP
	bF = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bF {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bF + 1
ap:
	bG = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[115])))
	aR = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[116])))
	et = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, es, aR, et)
	a = m.M
	if K == 0 {
		goto aq
	}
	bH = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bH {
		l = K
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bH + 1
	l = K
C:
	ex = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ey = m.G43
	if ex == ey {
		goto ar
	}
	L = l
	F = 0
	bO = b + 60
	bP = -2147483647
as:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	ez = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ez
	c = Fn6815(m, L, bO, bP)
	a = m.M
	if F == 0 {
		goto j
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bQ {
		goto j
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bR
	if bR != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
j:
	bS = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bS {
		goto D
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bT
	if bT != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
D:
	if c != 0 {
		goto at
	}
	ah = 88
	ai = d
g:
	dY = m.G1
	Fn6817(m, dY+88503, ah, dY+2180)
	a = m.M
	s = 0
	C = ai
h:
	dZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dZ {
		goto E
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = d0
	if d0 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
E:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aB == 0 {
		goto k
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < d1 {
		goto k
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = d2
	if d2 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
k:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aC == 0 {
		ak = s
		goto e
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < d3 {
		ak = s
		goto e
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = d4
	if d4 != 0 {
		ak = s
		goto e
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	ak = s
	goto e
F:
	bq = (2 - l2) & 3
	if bq == 0 {
		aO = l2
		goto au
	}
	aM = l2
	aN = b + 72 + l2<<2
	br = bq
av:
	ek = *(*int32)(unsafe.Add(a, uint32(aN)))
	if ek == 0 {
		aj = aM
		goto b
	}
	bs = aM + 1
	bt = br + -1
	if bt != 0 {
		aM = bs
		aN = aN + 4
		br = bt
		goto av
	}
	aO = bs
au:
	if uint32(l2+1) < 3 {
		goto f
	}
	D = aO
	E = b + 72 + aO<<2
aw:
	el = *(*int32)(unsafe.Add(a, uint32(E)))
	if el == 0 {
		aj = D
		goto b
	}
	em = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if em != 0 {
		goto ax
	}
	aj = D + 1
	goto b
ai:
	aL = 0
	ei = m.G1
	ej = Fn7073(m, l3, bl, b+56, aL, b+72, l2, al, ei+88623, aL)
	a = m.M
	if ej < aL {
		goto c
	}
	goto F
z:
	if l2 != 2 {
		goto ak
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bo = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bo {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bo + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bp {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bp + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aK
	goto f
A:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)))
	bn = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bn {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bn + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aH
	aI = 0
	ed = m.G1
	ee = Fn7073(m, l3, bl, b+56, aI, b+72, l2, al, ed+88623, aI)
	a = m.M
	if ee < aI {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto F
aj:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bm {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bm + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aG
	goto A
ax:
	en = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if en == 0 {
		goto al
	}
	eo = *(*int32)(unsafe.Add(a, uint32(E+12)))
	if eo == 0 {
		goto am
	}
	bu = D + 4
	if bu != 2 {
		D = bu
		E = E + 16
		goto aw
	}
	goto f
B:
	er = *(*int32)(unsafe.Add(a, uint32(an)+152))
	bz = m.T0[er].(func(*base.Module, int32, int32) int32)(m, an, 0)
	a = m.M
	if bz != 0 {
		d = bz
		goto an
	}
	bA = 87
	bB = m.G5
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < bC {
		ah = bA
		ai = bB
		goto g
	}
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(bD))) = bC + 1
	ah = bA
	ai = bD
	goto g
aq:
	bI = m.Env.PyErr_Occurred(m)
	a = m.M
	if bI == 0 {
		goto G
	}
	eu = m.G11
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = m.Env.PyErr_GivenExceptionMatches(m, bI, ev)
	a = m.M
	if ew != 0 {
		goto aC
	}
	ah = 88
	ai = d
	goto g
G:
	bJ = Fn6820(m, aR)
	a = m.M
	if bJ != 0 {
		l = bJ
		goto C
	}
	ah = 88
	ai = d
	goto g
aC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto G
ar:
	aS = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bK {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bK + 1
aD:
	bL = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bL {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bL + 1
aE:
	bM = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bM {
		goto H
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bN
	if bN != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
H:
	L = aS
	F = aT
	bO = b + 56
	bP = 2
	goto as
at:
	bU = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[115])))
	aU = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[117])))
	eB = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, eA, aU, eB)
	a = m.M
	if N == 0 {
		goto aF
	}
	bV = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bV {
		n = N
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bV + 1
	n = N
I:
	eF = *(*int32)(unsafe.Add(a, uint32(n)+4))
	eG = m.G43
	if eF == eG {
		goto aG
	}
	b2 = b + 60
	O = n
	G = 0
	b3 = -2147483647
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	eH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eH
	i = Fn6815(m, O, b2, b3)
	a = m.M
	if G == 0 {
		goto l
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b4 {
		goto l
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = b5
	if b5 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
l:
	b6 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b6 {
		goto J
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b7
	if b7 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
J:
	P = 0
	if i != 0 {
		goto aI
	}
	b8 = 0
	e = P
	f = b8
	g = b8
	h = 89
a:
	dI = e
	dJ = f
	dK = g
	dL = 0
	dM = h
aJ:
	dN = m.G1
	Fn6817(m, dN+88503, dM, dN+2180)
	a = m.M
	x = 0
	y = dI
	z = dJ
	A = dK
	B = dL
m:
	dO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dO {
		goto K
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dP
	if dP != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
K:
	if y == 0 {
		goto n
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dQ {
		goto n
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dR
	if dR != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
n:
	if z == 0 {
		goto o
	}
	dS = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dS {
		goto o
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dT
	if dT != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
o:
	if A == 0 {
		goto p
	}
	dU = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dU {
		goto p
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dV
	if dV != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
p:
	if B == 0 {
		s = x
		C = d
		goto h
	}
	dW = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dW {
		s = x
		C = d
		goto h
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dX
	if dX != 0 {
		s = x
		C = d
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	s = x
	C = d
	goto h
L:
	bj = 0
	e = bj
	f = bj
	g = bj
	h = 89
	goto a
aF:
	bW = m.Env.PyErr_Occurred(m)
	a = m.M
	if bW == 0 {
		goto aK
	}
	eC = m.G11
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = m.Env.PyErr_GivenExceptionMatches(m, bW, eD)
	a = m.M
	if eE == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aK:
	bX = Fn6820(m, aU)
	a = m.M
	if bX == 0 {
		goto L
	}
	n = bX
	goto I
aG:
	aV = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bY {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bY + 1
aL:
	bZ = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bZ {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bZ + 1
aM:
	b0 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b0 {
		goto M
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b1
	if b1 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
M:
	b2 = b + 56
	O = aV
	G = aW
	b3 = 2
	goto aH
aI:
	eI = m.G31
	if i == eI {
		goto N
	}
	eJ = m.G30
	if i == eJ {
		goto N
	}
	eK = m.G5
	if i != eK {
		goto aN
	}
N:
	eL = m.G31
	ca = base.B2i32(i == eL)
aO:
	cb = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cb {
		goto O
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cc
	if cc != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
O:
	if ca == 0 {
		goto aP
	}
	Q = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[118])))
	eN = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[119])))
	eO = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[115])))
	eP = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[120])))
	ao = Fn6814(m, Q+727312, 8, eM, d, eN, eO, eP)
	a = m.M
	if ao != 0 {
		goto aQ
	}
	cd = 0
	e = P
	f = cd
	g = cd
	h = 91
	goto a
q:
	dE = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dE {
		goto P
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dF
	if dF != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	dG = 0
	e = P
	f = dG
	g = dG
	h = aA
	goto a
aN:
	b9 = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= b9 {
		ca = b9
		goto aO
	}
	ag = i
	aA = 89
	goto q
Q:
	dD = 0
	x = dA
	y = dB
	z = dC
	A = dD
	B = dD
	goto m
aP:
	co = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[115])))
	a0 = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[121])))
	eT = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, eS, a0, eT)
	a = m.M
	if T == 0 {
		goto aR
	}
	cp = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cp {
		o = T
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = cp + 1
	o = T
R:
	eX = *(*int32)(unsafe.Add(a, uint32(o)+4))
	eY = m.G43
	if eX == eY {
		goto aS
	}
	cw = b + 60
	U = o
	H = 0
	cx = -2147483647
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = H
	eZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eZ
	j = Fn6815(m, U, cw, cx)
	a = m.M
	if H == 0 {
		goto r
	}
	cy = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cy {
		goto r
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cz
	if cz != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
r:
	cA = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cA {
		goto S
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cB
	if cB != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
S:
	if j != 0 {
		goto aU
	}
	bi = 98
T:
	dy = 0
	e = dy
	f = 0
	g = dy
	h = bi
	goto a
aQ:
	ce = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ce {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ce + 1
aV:
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eR = m.G43
	if eQ == eR {
		goto aW
	}
	ap = b + 60
	q = 0
	t = c
	aq = -2147483647
s:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	cj = Fn6815(m, t, ap, aq)
	a = m.M
	if q == 0 {
		goto t
	}
	ck = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ck {
		goto t
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cl
	if cl != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
t:
	cm = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cm {
		goto U
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cn
	if cn != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
U:
	aZ = 0
	if cj == aZ {
		goto aX
	}
	dA = cj
	dB = ao
	dC = aZ
	goto Q
aW:
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cf {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = cf + 1
aY:
	cg = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cg {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = cg + 1
aZ:
	aX = 2
	aY = b + 56
	ch = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ch {
		ap = aY
		q = S
		t = R
		aq = aX
		goto s
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ci
	if ci != 0 {
		ap = aY
		q = S
		t = R
		aq = aX
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ap = aY
	q = S
	t = R
	aq = aX
	goto s
aX:
	e = ao
	f = aZ
	g = 0
	h = 97
	goto a
V:
	dz = 0
	e = P
	f = dz
	g = dz
	h = 98
	goto a
aR:
	cq = m.Env.PyErr_Occurred(m)
	a = m.M
	if cq == 0 {
		goto a0
	}
	eU = m.G11
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = m.Env.PyErr_GivenExceptionMatches(m, cq, eV)
	a = m.M
	if eW == 0 {
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a0:
	cr = Fn6820(m, a0)
	a = m.M
	if cr == 0 {
		goto V
	}
	o = cr
	goto R
aS:
	a1 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < cs {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = cs + 1
a1:
	ct = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < ct {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = ct + 1
a2:
	cu = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cu {
		goto W
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cv
	if cv != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
W:
	cw = b + 56
	U = a1
	H = a2
	cx = 2
	goto aT
aU:
	e0 = m.G31
	if j == e0 {
		goto X
	}
	e1 = m.G30
	if j == e1 {
		goto X
	}
	e2 = m.G5
	if j != e2 {
		goto a3
	}
X:
	e3 = m.G31
	cD = base.B2i32(j == e3)
a4:
	cE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cE {
		goto Y
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cF
	if cF != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
Y:
	if cD == 0 {
		goto a5
	}
	V = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[122])))
	e5 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[119])))
	e6 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[115])))
	e7 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[123])))
	ar = Fn6814(m, V+727328, 8, e4, d, e5, e6, e7)
	a = m.M
	if ar != 0 {
		goto a6
	}
	bi = 100
	goto T
a3:
	cC = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if 0 <= cC {
		cD = cC
		goto a4
	}
	ag = j
	aA = 98
	goto q
a5:
	cQ = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[115])))
	a6 = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[124])))
	fb = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, fa, a6, fb)
	a = m.M
	if Y == 0 {
		goto a7
	}
	cR = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cR {
		p = Y
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cR + 1
	p = Y
Z:
	ff = *(*int32)(unsafe.Add(a, uint32(p)+4))
	fg = m.G43
	if ff == fg {
		goto a8
	}
	cY = b + 60
	I = 0
	Z = p
	cZ = -2147483647
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	fh = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fh
	k = Fn6815(m, Z, cY, cZ)
	a = m.M
	if I == 0 {
		goto u
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < c0 {
		goto u
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = c1
	if c1 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
u:
	c2 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < c2 {
		goto aa
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = c3
	if c3 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aa:
	if k != 0 {
		goto ba
	}
	a9 = 0
	e = a9
	f = a9
	g = a9
	h = 105
	goto a
a6:
	cG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cG {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cG + 1
bb:
	e8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e9 = m.G43
	if e8 == e9 {
		goto bc
	}
	as = b + 60
	r = 0
	u = c
	at = -2147483647
v:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	cL = Fn6815(m, u, as, at)
	a = m.M
	if r == 0 {
		goto w
	}
	cM = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cM {
		goto w
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cN
	if cN != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
w:
	cO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cO {
		goto ab
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cP
	if cP != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ab:
	a5 = 0
	if cL == a5 {
		goto bd
	}
	dA = cL
	dB = a5
	dC = ar
	goto Q
bc:
	W = *(*int32)(unsafe.Add(a, uint32(c)+8))
	X = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cH = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cH {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cH + 1
be:
	cI = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cI {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = cI + 1
bf:
	a3 = 2
	a4 = b + 56
	cJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cJ {
		as = a4
		r = X
		u = W
		at = a3
		goto v
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cK
	if cK != 0 {
		as = a4
		r = X
		u = W
		at = a3
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	as = a4
	r = X
	u = W
	at = a3
	goto v
bd:
	e = a5
	f = ar
	g = 0
	h = 104
	goto a
ac:
	bi = 105
	goto T
a7:
	cS = m.Env.PyErr_Occurred(m)
	a = m.M
	if cS == 0 {
		goto bg
	}
	fc = m.G11
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = m.Env.PyErr_GivenExceptionMatches(m, cS, fd)
	a = m.M
	if fe == 0 {
		goto ac
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bg:
	cT = Fn6820(m, a6)
	a = m.M
	if cT == 0 {
		goto ac
	}
	p = cT
	goto Z
a8:
	a7 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cU = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < cU {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = cU + 1
bh:
	cV = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < cV {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = cV + 1
bi:
	cW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cW {
		goto ad
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cX
	if cX != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ad:
	cY = b + 56
	I = a8
	Z = a7
	cZ = 2
	goto a9
ba:
	fi = m.G31
	if k == fi {
		goto ae
	}
	fj = m.G30
	if k == fj {
		goto ae
	}
	fk = m.G5
	if k != fk {
		goto bj
	}
ae:
	fl = m.G31
	c5 = base.B2i32(k == fl)
bk:
	c6 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c6 {
		goto af
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c7
	if c7 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
af:
	c8 = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[115])))
	da = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[119])))
	if c5 == 0 {
		goto bl
	}
	db = 0
	ba = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[125])))
	fn = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[126])))
	au = Fn6814(m, ba+727344, db, fm, d, da, c9, fn)
	a = m.M
	if au != 0 {
		goto bm
	}
	dc = 0
	e = db
	f = dc
	g = dc
	h = 107
	goto a
bj:
	c4 = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if 0 <= c4 {
		c5 = c4
		goto bk
	}
	ag = k
	aA = 105
	goto q
bn:
	e = bd
	f = 0
	g = au
	h = 111
	goto a
bl:
	dm = 0
	be = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[127])))
	fr = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[128])))
	ax = Fn6814(m, be+727360, dm, fq, d, da, c9, fr)
	a = m.M
	if ax != 0 {
		goto bo
	}
	dn = 0
	e = dm
	f = dn
	g = dn
	h = 114
	goto a
bm:
	dd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dd {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dd + 1
bp:
	fo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fp = m.G43
	if fo == fp {
		goto bq
	}
	av = b + 60
	v = c
	ac = 0
	aw = -2147483647
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ac
	di = Fn6815(m, v, av, aw)
	a = m.M
	Fn6772(m, ac)
	a = m.M
	dj = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dj {
		goto ag
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dk
	if dk != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ag:
	bd = 0
	if di == bd {
		goto bn
	}
	dl = 0
	x = di
	y = bd
	z = dl
	A = au
	B = dl
	goto m
bq:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+12))
	de = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < de {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = de + 1
br:
	df = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < df {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = df + 1
bs:
	bb = 2
	bc = b + 56
	dg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dg {
		av = bc
		v = aa
		ac = ab
		aw = bb
		goto x
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dh
	if dh != 0 {
		av = bc
		v = aa
		ac = ab
		aw = bb
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	av = bc
	v = aa
	ac = ab
	aw = bb
	goto x
bo:
	do = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < do {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = do + 1
bt:
	fs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ft = m.G43
	if fs == ft {
		goto bu
	}
	ay = b + 60
	w = c
	af = 0
	az = -2147483647
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = af
	dt = Fn6815(m, w, ay, az)
	a = m.M
	Fn6772(m, af)
	a = m.M
	du = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < du {
		goto ah
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dv
	if dv != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ah:
	bh = 0
	if dt == bh {
		goto bv
	}
	dw = 0
	x = dt
	y = bh
	z = dw
	A = dw
	B = ax
	goto m
bu:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dp = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dp {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = dp + 1
bw:
	dq = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dq {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = dq + 1
bx:
	bf = 2
	bg = b + 56
	dr = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dr {
		ay = bg
		w = ad
		af = ae
		az = bf
		goto y
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ds
	if ds != 0 {
		ay = bg
		w = ad
		af = ae
		az = bf
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ay = bg
	w = ad
	af = ae
	az = bf
	goto y
bv:
	dx = 0
	dI = bh
	dJ = dx
	dK = dx
	dL = ax
	dM = 118
	goto aJ
P:
	dH = 0
	e = P
	f = dH
	g = dH
	h = aA
	goto a
}
func Fn7105(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ea, b, bn, eb, an, bo, aK, bp, aL, bq, aM, ec, ed, aN, br, aO int32
	var bs, ao, ee, ef, eg, aP, eh, ei, bt, aQ, aR, bu, ej, bv, bw, aS int32
	var D, E, ek, el, em, en, bx, by, ap, aT, aU, bz, eo, bA, bB, J int32
	var ep, eq, bC, bD, bE, bF, bG, d, bH, bI, bJ, er, aV, es, K, bK int32
	var bL, et, eu, ev, bM, l, ew, ex, aW, aX, bN, bO, bP, bQ, L, F int32
	var bR, bS, ey, c, bT, bU, bV, bW, bX, ez, aY, eA, N, bY, bZ, eB int32
	var eC, eD, b0, n, eE, eF, aZ, a0, b1, b2, b3, b4, b5, O, G, b6 int32
	var eG, e, b7, b8, b9, ca, P, cb, eH, eI, eJ, eK, cc, cd, ce, cf int32
	var Q, eL, eM, eN, eO, aq, cg, ch, eP, eQ, R, S, ci, cj, a1, a2 int32
	var ck, cl, ar, q, t, as, cm, cn, co, cp, cq, a3, cr, eR, a4, eS int32
	var T, cs, ct, eT, eU, eV, cu, o, eW, eX, a5, a6, cv, cw, cx, cy int32
	var cz, U, H, cA, eY, f, cB, cC, cD, cE, at, eZ, e0, e1, e2, cF int32
	var cG, cH, cI, V, e3, e4, e5, e6, au, cJ, e7, e8, W, X, cK, cL int32
	var a7, a8, cM, cN, av, r, u, aw, cO, cP, cQ, cR, cS, a9, cT, e9 int32
	var ba, fa, Y, cU, cV, fb, fc, fd, cW, p, fe, ff, bb, bc, cX, cY int32
	var cZ, c0, c1, I, Z, c2, fg, g, c3, c4, c5, c6, ax, fh, fi, fj int32
	var fk, c7, c8, c9, da, db, dc, dd, bd, fl, fm, ay, de, fn, fo, aa int32
	var ab, df, dg, be, bf, dh, di, az, v, ac, aA, dj, dk, dl, bg, dm int32
	var bh, fp, fq, aB, dn, fr, fs, ad, ae, do, dp, bi, bj, dq, dr, aC int32
	var w, af, aD, ds, dt, du, bk, dv, dw, bl, ag, ah, dx, dy, dz, dA int32
	var dB, dC, ai, aE, dD, dE, dF, dG, bm, h, i, j, k, dH, dI, dJ int32
	var dK, dL, dM, x, y, z, A, B, dN, dO, dP, dQ, dR, dS, dT, dU int32
	var dV, dW, aj, ak, dX, s, C, dY, dZ, aF, d0, d1, aG, d2, d3, al int32
	var aH, ft, fu, fv, aI, d4, d5, aJ, d6, d7, d8, am int32
	var fw, d9 int64
	_, _, _ = eg, ep, fv
	ea = m.G0
	b = ea - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	bn = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eb
	fw = *(*int64)(unsafe.Add(a, uint32(bn)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fw
	if l3 == 0 {
		goto B
	}
	an = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if an < 0 {
		goto c
	}
	if an == 0 {
		goto B
	}
	bo = l1 + l2<<2
	switch l2 {
	case 0:
		goto ai
	case 1:
		goto C
	case 2:
		goto aj
	default:
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	ao = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ao + 88623
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ao + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ao + 24710
	ee = m.G10
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = m.Env.PyErr_Format(m, ef, ao+98279, b)
	a = m.M
d:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aJ == 0 {
		goto j
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < d6 {
		goto j
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = d7
	if d7 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
j:
	d8 = m.G1
	Fn6817(m, d8+88461, 129, d8+2180)
	a = m.M
	am = 0
e:
	m.G0 = b + 80
	return am
c:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aI == 0 {
		goto d
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < d4 {
		goto d
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = d5
	if d5 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aH = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aH + 88623
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aH + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aH + 24710
	ft = m.G10
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = m.Env.PyErr_Format(m, fu, aH+98279, b+32)
	a = m.M
	goto c
al:
	al = D + 2
	goto b
am:
	al = D + 3
	goto b
f:
	by = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[129])))
	aT = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aU = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[130])))
	if bz < 1 {
		goto D
	}
	eo = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	if eo != 16 {
		goto D
	}
	bA = m.G1
	bB = bz + -1
	*(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[130]))) = bB
	J = *(*int32)(unsafe.Add(a, uint32(bA+825892+bB<<2)+2140))
	d9 = 0
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = d9
	*(*int64)(unsafe.Add(a, uint32(J))) = d9
	ep = m.Env.PyObject_Init(m, J, ap)
	a = m.M
	m.Env.PyObject_GC_Track(m, J)
	a = m.M
	d = J
an:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aU
	bH = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bH {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bH + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aT
	bI = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bI {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bI + 1
ap:
	bJ = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[115])))
	aV = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[116])))
	es = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, er, aV, es)
	a = m.M
	if K == 0 {
		goto aq
	}
	bK = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bK {
		l = K
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bK + 1
	l = K
E:
	ew = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ex = m.G43
	if ew == ex {
		goto ar
	}
	L = l
	F = 0
	bR = b + 60
	bS = -2147483647
as:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	ey = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ey
	c = Fn6815(m, L, bR, bS)
	a = m.M
	if F == 0 {
		goto k
	}
	bT = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bT {
		goto k
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bU
	if bU != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
k:
	bV = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bV {
		goto F
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bW
	if bW != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
F:
	if c != 0 {
		goto at
	}
	aj = 130
	ak = d
g:
	dX = m.G1
	Fn6817(m, dX+88461, aj, dX+2180)
	a = m.M
	s = 0
	C = ak
h:
	dY = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dY {
		goto G
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dZ
	if dZ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
G:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aF == 0 {
		goto l
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < d0 {
		goto l
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = d1
	if d1 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
l:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aG == 0 {
		am = s
		goto e
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < d2 {
		am = s
		goto e
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = d3
	if d3 != 0 {
		am = s
		goto e
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	am = s
	goto e
H:
	bt = (2 - l2) & 3
	if bt == 0 {
		aS = l2
		goto au
	}
	aQ = l2
	aR = b + 72 + l2<<2
	bu = bt
av:
	ej = *(*int32)(unsafe.Add(a, uint32(aR)))
	if ej == 0 {
		al = aQ
		goto b
	}
	bv = aQ + 1
	bw = bu + -1
	if bw != 0 {
		aQ = bv
		aR = aR + 4
		bu = bw
		goto av
	}
	aS = bv
au:
	if uint32(l2+1) < 3 {
		goto f
	}
	D = aS
	E = b + 72 + aS<<2
aw:
	ek = *(*int32)(unsafe.Add(a, uint32(E)))
	if ek == 0 {
		al = D
		goto b
	}
	el = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if el != 0 {
		goto ax
	}
	al = D + 1
	goto b
ai:
	aP = 0
	eh = m.G1
	ei = Fn7073(m, l3, bo, b+56, aP, b+72, l2, an, eh+88623, aP)
	a = m.M
	if ei < aP {
		goto c
	}
	goto H
B:
	if l2 != 2 {
		goto ak
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	br = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < br {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = br + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bs {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bs + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aO
	goto f
C:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	bq = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bq {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bq + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aL
	aM = 0
	ec = m.G1
	ed = Fn7073(m, l3, bo, b+56, aM, b+72, l2, an, ec+88623, aM)
	a = m.M
	if ed < aM {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto H
aj:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bp {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bp + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aK
	goto C
ax:
	em = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if em == 0 {
		goto al
	}
	en = *(*int32)(unsafe.Add(a, uint32(E+12)))
	if en == 0 {
		goto am
	}
	bx = D + 4
	if bx != 2 {
		D = bx
		E = E + 16
		goto aw
	}
	goto f
D:
	eq = *(*int32)(unsafe.Add(a, uint32(ap)+152))
	bC = m.T0[eq].(func(*base.Module, int32, int32) int32)(m, ap, 0)
	a = m.M
	if bC != 0 {
		d = bC
		goto an
	}
	bD = 129
	bE = m.G5
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < bF {
		aj = bD
		ak = bE
		goto g
	}
	bG = m.G5
	*(*int32)(unsafe.Add(a, uint32(bG))) = bF + 1
	aj = bD
	ak = bG
	goto g
aq:
	bL = m.Env.PyErr_Occurred(m)
	a = m.M
	if bL == 0 {
		goto I
	}
	et = m.G11
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = m.Env.PyErr_GivenExceptionMatches(m, bL, eu)
	a = m.M
	if ev != 0 {
		goto aC
	}
	aj = 130
	ak = d
	goto g
I:
	bM = Fn6820(m, aV)
	a = m.M
	if bM != 0 {
		l = bM
		goto E
	}
	aj = 130
	ak = d
	goto g
aC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
ar:
	aW = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bN {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bN + 1
aD:
	bO = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bO {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bO + 1
aE:
	bP = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bP {
		goto J
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bQ
	if bQ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
J:
	L = aW
	F = aX
	bR = b + 56
	bS = 2
	goto as
at:
	bX = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[115])))
	aY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[117])))
	eA = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, ez, aY, eA)
	a = m.M
	if N == 0 {
		goto aF
	}
	bY = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bY {
		n = N
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bY + 1
	n = N
K:
	eE = *(*int32)(unsafe.Add(a, uint32(n)+4))
	eF = m.G43
	if eE == eF {
		goto aG
	}
	b5 = b + 60
	O = n
	G = 0
	b6 = -2147483647
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	eG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eG
	e = Fn6815(m, O, b5, b6)
	a = m.M
	if G == 0 {
		goto m
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b7 {
		goto m
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = b8
	if b8 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
m:
	b9 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b9 {
		goto L
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ca
	if ca != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
L:
	P = 0
	if e != 0 {
		goto aI
	}
	cb = 0
	h = P
	i = cb
	j = cb
	k = 131
a:
	dH = h
	dI = i
	dJ = j
	dK = 0
	dL = k
aJ:
	dM = m.G1
	Fn6817(m, dM+88461, dL, dM+2180)
	a = m.M
	x = 0
	y = dH
	z = dI
	A = dJ
	B = dK
n:
	dN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dN {
		goto M
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dO
	if dO != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
M:
	if y == 0 {
		goto o
	}
	dP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dP {
		goto o
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dQ
	if dQ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
o:
	if z == 0 {
		goto p
	}
	dR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dR {
		goto p
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dS
	if dS != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
p:
	if A == 0 {
		goto q
	}
	dT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dT {
		goto q
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dU
	if dU != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
q:
	if B == 0 {
		s = x
		C = d
		goto h
	}
	dV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dV {
		s = x
		C = d
		goto h
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dW
	if dW != 0 {
		s = x
		C = d
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	s = x
	C = d
	goto h
N:
	bm = 0
	h = bm
	i = bm
	j = bm
	k = 131
	goto a
aF:
	bZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bZ == 0 {
		goto aK
	}
	eB = m.G11
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = m.Env.PyErr_GivenExceptionMatches(m, bZ, eC)
	a = m.M
	if eD == 0 {
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aK:
	b0 = Fn6820(m, aY)
	a = m.M
	if b0 == 0 {
		goto N
	}
	n = b0
	goto K
aG:
	aZ = *(*int32)(unsafe.Add(a, uint32(n)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < b1 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = b1 + 1
aL:
	b2 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < b2 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = b2 + 1
aM:
	b3 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b3 {
		goto O
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b4
	if b4 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
O:
	b5 = b + 56
	O = aZ
	G = a0
	b6 = 2
	goto aH
aI:
	eH = m.G31
	if e == eH {
		goto P
	}
	eI = m.G30
	if e == eI {
		goto P
	}
	eJ = m.G5
	if e != eJ {
		goto aN
	}
P:
	eK = m.G31
	cd = base.B2i32(e == eK)
aO:
	ce = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ce {
		goto Q
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cf
	if cf != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Q:
	if cd == 0 {
		goto aP
	}
	Q = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[131])))
	eM = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[119])))
	eN = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[115])))
	eO = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[132])))
	aq = Fn6814(m, Q+727388, 8, eL, d, eM, eN, eO)
	a = m.M
	if aq != 0 {
		goto aQ
	}
	cg = 0
	h = P
	i = cg
	j = cg
	k = 133
	goto a
r:
	dD = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dD {
		goto R
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dE
	if dE != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	dF = 0
	h = P
	i = dF
	j = dF
	k = aE
	goto a
aN:
	cc = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= cc {
		cd = cc
		goto aO
	}
	ai = e
	aE = 131
	goto r
S:
	dC = 0
	x = dz
	y = dA
	z = dB
	A = dC
	B = dC
	goto n
aP:
	cr = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[115])))
	a4 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[121])))
	eS = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, eR, a4, eS)
	a = m.M
	if T == 0 {
		goto aR
	}
	cs = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cs {
		o = T
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = cs + 1
	o = T
T:
	eW = *(*int32)(unsafe.Add(a, uint32(o)+4))
	eX = m.G43
	if eW == eX {
		goto aS
	}
	cz = b + 60
	U = o
	H = 0
	cA = -2147483647
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = H
	eY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eY
	f = Fn6815(m, U, cz, cA)
	a = m.M
	if H == 0 {
		goto s
	}
	cB = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cB {
		goto s
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cC
	if cC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
s:
	cD = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cD {
		goto U
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cE
	if cE != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
U:
	at = 0
	if f != 0 {
		goto aU
	}
	ag = at
	ah = 142
i:
	dx = 0
	h = dx
	i = ag
	j = dx
	k = ah
	goto a
aQ:
	ch = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ch {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ch + 1
aV:
	eP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eQ = m.G43
	if eP == eQ {
		goto aW
	}
	ar = b + 60
	q = 0
	t = c
	as = -2147483647
t:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	cm = Fn6815(m, t, ar, as)
	a = m.M
	if q == 0 {
		goto u
	}
	cn = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cn {
		goto u
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = co
	if co != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
u:
	cp = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cp {
		goto V
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cq
	if cq != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
V:
	a3 = 0
	if cm == a3 {
		goto aX
	}
	dz = cm
	dA = aq
	dB = a3
	goto S
aW:
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ci {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ci + 1
aY:
	cj = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cj {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = cj + 1
aZ:
	a1 = 2
	a2 = b + 56
	ck = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ck {
		ar = a2
		q = S
		t = R
		as = a1
		goto t
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cl
	if cl != 0 {
		ar = a2
		q = S
		t = R
		as = a1
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ar = a2
	q = S
	t = R
	as = a1
	goto t
aX:
	h = aq
	i = a3
	j = 0
	k = 141
	goto a
W:
	dy = 0
	h = P
	i = dy
	j = dy
	k = 142
	goto a
aR:
	ct = m.Env.PyErr_Occurred(m)
	a = m.M
	if ct == 0 {
		goto a0
	}
	eT = m.G11
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = m.Env.PyErr_GivenExceptionMatches(m, ct, eU)
	a = m.M
	if eV == 0 {
		goto W
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a0:
	cu = Fn6820(m, a4)
	a = m.M
	if cu == 0 {
		goto W
	}
	o = cu
	goto T
aS:
	a5 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < cv {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = cv + 1
a1:
	cw = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < cw {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = cw + 1
a2:
	cx = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cx {
		goto X
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cy
	if cy != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
X:
	cz = b + 56
	U = a5
	H = a6
	cA = 2
	goto aT
aU:
	eZ = m.G31
	if f == eZ {
		goto Y
	}
	e0 = m.G30
	if f == e0 {
		goto Y
	}
	e1 = m.G5
	if f != e1 {
		goto a3
	}
Y:
	e2 = m.G31
	cG = base.B2i32(f == e2)
a4:
	cH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cH {
		goto Z
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cI
	if cI != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Z:
	if cG == 0 {
		goto a5
	}
	V = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[133])))
	e4 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[119])))
	e5 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[115])))
	e6 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[134])))
	au = Fn6814(m, V+727404, 8, e3, d, e4, e5, e6)
	a = m.M
	if au != 0 {
		goto a6
	}
	ag = at
	ah = 144
	goto i
a3:
	cF = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= cF {
		cG = cF
		goto a4
	}
	ai = f
	aE = 142
	goto r
a5:
	cT = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[115])))
	ba = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[124])))
	fa = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, e9, ba, fa)
	a = m.M
	if Y == 0 {
		goto a7
	}
	cU = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cU {
		p = Y
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cU + 1
	p = Y
aa:
	fe = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ff = m.G43
	if fe == ff {
		goto a8
	}
	c1 = b + 60
	I = 0
	Z = p
	c2 = -2147483647
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	fg = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fg
	g = Fn6815(m, Z, c1, c2)
	a = m.M
	if I == 0 {
		goto v
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < c3 {
		goto v
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = c4
	if c4 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
v:
	c5 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < c5 {
		goto ab
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = c6
	if c6 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ab:
	ax = 0
	if g == ax {
		bl = ax
		goto w
	}
	fh = m.G31
	if g == fh {
		goto ac
	}
	fi = m.G30
	if g == fi {
		goto ac
	}
	fj = m.G5
	if g != fj {
		goto ba
	}
ac:
	fk = m.G31
	c8 = base.B2i32(g == fk)
bb:
	c9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c9 {
		goto ad
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = da
	if da != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ad:
	db = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[115])))
	dd = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[119])))
	if c8 == 0 {
		goto bc
	}
	bd = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[135])))
	fm = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[136])))
	ay = Fn6814(m, bd+727420, 8, fl, d, dd, dc, fm)
	a = m.M
	if ay != 0 {
		goto bd
	}
	ag = ax
	ah = 151
	goto i
a6:
	cJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cJ {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cJ + 1
be:
	e7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e8 = m.G43
	if e7 == e8 {
		goto bf
	}
	av = b + 60
	r = 0
	u = c
	aw = -2147483647
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	cO = Fn6815(m, u, av, aw)
	a = m.M
	if r == 0 {
		goto y
	}
	cP = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cP {
		goto y
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cQ
	if cQ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
y:
	cR = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cR {
		goto ae
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cS
	if cS != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ae:
	a9 = 0
	if cO == a9 {
		goto bg
	}
	dz = cO
	dA = a9
	dB = au
	goto S
bf:
	W = *(*int32)(unsafe.Add(a, uint32(c)+8))
	X = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cK {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cK + 1
bh:
	cL = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cL {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = cL + 1
bi:
	a7 = 2
	a8 = b + 56
	cM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cM {
		av = a8
		r = X
		u = W
		aw = a7
		goto x
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cN
	if cN != 0 {
		av = a8
		r = X
		u = W
		aw = a7
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	av = a8
	r = X
	u = W
	aw = a7
	goto x
bg:
	h = a9
	i = au
	j = 0
	k = 148
	goto a
w:
	ag = bl
	ah = 149
	goto i
a7:
	cV = m.Env.PyErr_Occurred(m)
	a = m.M
	if cV == 0 {
		goto bj
	}
	fb = m.G11
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	fd = m.Env.PyErr_GivenExceptionMatches(m, cV, fc)
	a = m.M
	if fd == 0 {
		bl = at
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bj:
	cW = Fn6820(m, ba)
	a = m.M
	if cW == 0 {
		bl = at
		goto w
	}
	p = cW
	goto aa
a8:
	bb = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cX = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < cX {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = cX + 1
bk:
	cY = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < cY {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = cY + 1
bl:
	cZ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cZ {
		goto af
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c0
	if c0 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
af:
	c1 = b + 56
	I = bc
	Z = bb
	c2 = 2
	goto a9
ba:
	c7 = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= c7 {
		c8 = c7
		goto bb
	}
	ai = g
	aE = 149
	goto r
bm:
	h = bg
	i = 0
	j = ay
	k = 157
	goto a
bc:
	bh = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[137])))
	fq = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[138])))
	aB = Fn6814(m, bh+727436, 8, fp, d, dd, dc, fq)
	a = m.M
	if aB != 0 {
		goto bn
	}
	ag = ax
	ah = 160
	goto i
bd:
	de = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < de {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = de + 1
bo:
	fn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fo = m.G43
	if fn == fo {
		goto bp
	}
	az = b + 60
	v = c
	ac = 0
	aA = -2147483647
z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ac
	dj = Fn6815(m, v, az, aA)
	a = m.M
	Fn6772(m, ac)
	a = m.M
	dk = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dk {
		goto ag
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dl
	if dl != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ag:
	bg = 0
	if dj == bg {
		goto bm
	}
	dm = 0
	x = dj
	y = bg
	z = dm
	A = ay
	B = dm
	goto n
bp:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+12))
	df = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < df {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = df + 1
bq:
	dg = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dg {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = dg + 1
br:
	be = 2
	bf = b + 56
	dh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dh {
		az = bf
		v = aa
		ac = ab
		aA = be
		goto z
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = di
	if di != 0 {
		az = bf
		v = aa
		ac = ab
		aA = be
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	az = bf
	v = aa
	ac = ab
	aA = be
	goto z
bn:
	dn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dn {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dn + 1
bs:
	fr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fs = m.G43
	if fr == fs {
		goto bt
	}
	aC = b + 60
	w = c
	af = 0
	aD = -2147483647
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = af
	ds = Fn6815(m, w, aC, aD)
	a = m.M
	Fn6772(m, af)
	a = m.M
	dt = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dt {
		goto ah
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = du
	if du != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ah:
	bk = 0
	if ds == bk {
		goto bu
	}
	dv = 0
	x = ds
	y = bk
	z = dv
	A = dv
	B = aB
	goto n
bt:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+12))
	do = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < do {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = do + 1
bv:
	dp = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dp {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = dp + 1
bw:
	bi = 2
	bj = b + 56
	dq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dq {
		aC = bj
		w = ad
		af = ae
		aD = bi
		goto A
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dr
	if dr != 0 {
		aC = bj
		w = ad
		af = ae
		aD = bi
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aC = bj
	w = ad
	af = ae
	aD = bi
	goto A
bu:
	dw = 0
	dH = bk
	dI = dw
	dJ = dw
	dK = aB
	dL = 164
	goto aJ
R:
	dG = 0
	h = P
	i = dG
	j = dG
	k = aE
	goto a
}
func Fn7665(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bc, ek, el, em, en, bd, be int64
	var eo, b, aF, ep, am, bf, aG, bg, aH, bh, aI, bi, aJ, bj, aK, eq int32
	var er, aL, bk, aM, bl, aN, bm, aO, bn, an, es, et, eu, aP, ev, ew int32
	var bo, bp, aQ, bq, aR, ex, br, bs, aS, I, J, ey, ez, eA, eB, bt int32
	var bu, bv, n, e, eC, eD, aT, eE, X, bw, bx, eF, eG, eH, by, k int32
	var eI, eJ, aU, aV, bz, bA, bB, bC, Y, K, bD, bE, bF, h, bG, bH int32
	var bI, bJ, bK, eK, aW, eL, Z, bL, bM, eM, eN, eO, bN, u, bO, bP int32
	var bQ, bR, bS, eP, eQ, bT, aX, bU, bV, bW, bX, eR, eS, eT, eU, eV int32
	var eW, eX, eY, aa, aY, bY, bZ, eZ, aZ, e0, ab, b0, b1, e1, e2, e3 int32
	var b2, v, b3, b4, b5, b6, b7, e4, a0, e5, ac, b8, b9, e6, e7, e8 int32
	var ca, l, e9, fa, a1, a2, cb, cc, cd, ce, ad, cf, L, cg, ch, i int32
	var ci, cj, ck, cl, ao, cm, fb, fc, fd, fe, cn, co, cp, cq, cr, cs int32
	var ct, ap, aq, cu, cv, cw, cx, cy, cz, c, cA, ff, fg, N, a3, cB int32
	var cC, cD, fh, fi, fj, fk, fl, fm, fn, fo, cE, cF, fp, O, w, cG int32
	var fq, fr, cH, a4, cI, cJ, cK, fs, ft, fu, fv, fw, fx, fy, fz, ae int32
	var cL, x, cM, f, cN, cO, cP, cQ, cR, cS, cT, cU, fA, a5, fB, af int32
	var cV, cW, fC, fD, fE, cX, g, cY, fF, a6, fG, ag, cZ, c0, fH, fI int32
	var fJ, c1, j, c2, c3, c4, c5, fK, fL, fM, fN, y, c6, c7, fO, fP int32
	var a7, a8, c8, c9, da, db, ah, P, dc, dd, de, d, df, dg, dh, di int32
	var dj, dk, dl, fQ, fR, dm, a9, dn, do, dp, fS, fT, fU, fV, fW, fX int32
	var fY, fZ, ai, o, aj, ar, dq, dr, ds, dt, du, dv, dw, dx, dy, dz int32
	var ba, Q, z, A, B, C, D, dA, dB, dC, dD, p, q, r, s, bb int32
	var dE, dF, dG, dH, dI, dJ, dK, dL, R, S, T, U, dM, V, W, dN int32
	var as, at, au, av, dO, dP, dQ, dR, E, F, G, H, dS, dT, dU, dV int32
	var dW, dX, dY, dZ, t, aw, d0, d1, ax, d2, d3, ay, d4, d5, az, d6 int32
	var d7, ak, aA, f0, f1, f2, aB, d8, d9, aC, ea, eb, aD, ec, ed, aE int32
	var ee, ef, eg, al int32
	var eh, f3, ei, ej float64
	_, _ = eu, f2
	bc = 0
	eo = m.G0
	b = eo - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bc
	aF = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ep
	ek = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = el
	if l3 == 0 {
		goto E
	}
	am = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if am < 0 {
		goto e
	}
	if am == 0 {
		goto E
	}
	bf = l1 + l2<<2
	switch l2 {
	case 0:
		goto ar
	case 1:
		goto F
	case 2:
		goto G
	case 3:
		goto H
	case 4:
		goto as
	default:
	}
at:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = an + 51158
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = an + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = an + 24710
	es = m.G10
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = m.Env.PyErr_Format(m, et, an+98279, b)
	a = m.M
f:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aC == 0 {
		goto p
	}
	ea = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ea {
		goto p
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = eb
	if eb != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
p:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aD == 0 {
		goto q
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ec {
		goto q
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ed
	if ed != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
q:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aE == 0 {
		goto r
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ee {
		goto r
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ef
	if ef != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
r:
	eg = m.G1
	Fn7465(m, eg+51142, 563, eg+1473)
	a = m.M
	al = 0
g:
	m.G0 = b + 112
	return al
e:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aB == 0 {
		goto f
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < d8 {
		goto f
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = d9
	if d9 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	aA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aA + 51158
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aA + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aA + 24710
	f0 = m.G10
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	f2 = m.Env.PyErr_Format(m, f1, aA+98279, b+32)
	a = m.M
	goto e
au:
	ak = J + 2
	goto b
av:
	ak = J + 3
	goto b
h:
	bv = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(b)+108))
	e = *(*int32)(unsafe.Add(a, uint32(b)+104))
	eC = *(*int32)(unsafe.Add(a, uint32(b)+100))
	eD = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[142])))
	aT = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[143])))
	eE = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, eD, aT, eE)
	a = m.M
	if X == 0 {
		goto aw
	}
	bw = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bw {
		k = X
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bw + 1
	k = X
I:
	eI = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eJ = m.G43
	if eI == eJ {
		goto ax
	}
	Y = k
	K = 0
	bD = b + 68
	bE = -2147483647
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eC
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = K
	bF = 0
	h = Fn7449(m, Y, bD, bE, bF)
	a = m.M
	if K == bF {
		goto s
	}
	bG = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bG {
		goto s
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bH
	if bH != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
s:
	bI = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bI {
		goto J
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bJ
	if bJ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
J:
	if h == 0 {
		goto t
	}
	bK = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[142])))
	aW = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[144])))
	eL = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, eK, aW, eL)
	a = m.M
	if Z == 0 {
		goto az
	}
	bL = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bL {
		u = Z
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bL + 1
	u = Z
K:
	bO = 0
	bP = m.Env.PySequence_Contains(m, u, h)
	a = m.M
	if bO <= bP {
		goto aA
	}
	dx = u
	dy = bO
	dz = 565
aB:
	ba = 0
	Q = dx
	z = dy
	A = ba
	B = ba
	C = ba
	D = dz
u:
	dA = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dA {
		goto L
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dB
	if dB != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
L:
	if A == 0 {
		p = z
		q = B
		r = C
		s = D
		goto i
	}
	dC = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dC {
		p = z
		q = B
		r = C
		s = D
		goto i
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dD
	if dD != 0 {
		p = z
		q = B
		r = C
		s = D
		goto i
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	p = z
	q = B
	r = C
	s = D
i:
	bb = 0
	if p == bb {
		R = bb
		S = q
		T = r
		U = s
		goto c
	}
	dE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dE {
		R = bb
		S = q
		T = r
		U = s
		goto c
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dF
	dG = 0
	if dF != 0 {
		R = dG
		S = q
		T = r
		U = s
		goto c
	}
	dH = p
	dI = dG
	dJ = q
	dK = r
	dL = s
aC:
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
	R = dI
	S = dJ
	T = dK
	U = dL
c:
	dM = m.G1
	Fn7465(m, dM+51142, U, dM+1473)
	a = m.M
	dP = R
	dQ = S
	dR = T
aD:
	E = 0
	F = dP
	G = dQ
	H = dR
v:
	dS = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dS {
		goto M
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dT
	if dT != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
M:
	if G == 0 {
		goto w
	}
	dU = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dU {
		goto w
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dV
	if dV != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
w:
	if H == 0 {
		goto x
	}
	dW = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dW {
		goto x
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dX
	if dX != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
x:
	if F == 0 {
		t = E
		goto j
	}
	dY = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dY {
		t = E
		goto j
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dZ
	if dZ != 0 {
		t = E
		goto j
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	t = E
j:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aw == 0 {
		goto y
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < d0 {
		goto y
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = d1
	if d1 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
y:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ax == 0 {
		goto z
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < d2 {
		goto z
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = d3
	if d3 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
z:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ay == 0 {
		goto A
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < d4 {
		goto A
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = d5
	if d5 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
A:
	az = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if az == 0 {
		al = t
		goto g
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < d6 {
		al = t
		goto g
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = d7
	if d7 != 0 {
		al = t
		goto g
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	al = t
	goto g
N:
	bo = 0
	bp = (bo - l2) & 3
	if bp == bo {
		aS = l2
		goto aE
	}
	aQ = b + 96 + l2<<2
	bq = bp
	aR = l2
aF:
	ex = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if ex == 0 {
		ak = aR
		goto b
	}
	br = aR + 1
	bs = bq + -1
	if bs != 0 {
		aQ = aQ + 4
		bq = bs
		aR = br
		goto aF
	}
	aS = br
aE:
	if uint32(l2+-1) < 3 {
		goto h
	}
	I = b + 96 + aS<<2
	J = aS
aG:
	ey = *(*int32)(unsafe.Add(a, uint32(I)))
	if ey == 0 {
		ak = J
		goto b
	}
	ez = *(*int32)(unsafe.Add(a, uint32(I+4)))
	if ez != 0 {
		goto aH
	}
	ak = J + 1
	goto b
ar:
	aP = 0
	ev = m.G1
	ew = Fn7598(m, l3, bf, b+64, aP, b+96, l2, am, ev+51158, aP)
	a = m.M
	if ew < aP {
		goto e
	}
	goto N
E:
	if l2 != 4 {
		goto at
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	bk = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bk {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bk + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bl {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bl + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bm {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bm + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bn {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bn + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aO
	goto h
F:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bj = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bj {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bj + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aJ
	aK = 0
	eq = m.G1
	er = Fn7598(m, l3, bf, b+64, aK, b+96, l2, am, eq+51158, aK)
	a = m.M
	if er < aK {
		goto e
	}
	if 3 < uint32(l2) {
		goto h
	}
	goto N
G:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bi {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bi + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aI
	goto F
H:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bh {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bh + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aH
	goto G
as:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bg {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bg + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aG
	goto H
aH:
	eA = *(*int32)(unsafe.Add(a, uint32(I+8)))
	if eA == 0 {
		goto au
	}
	eB = *(*int32)(unsafe.Add(a, uint32(I+12)))
	if eB == 0 {
		goto av
	}
	bt = 4
	bu = J + bt
	if bu != bt {
		I = I + 16
		J = bu
		goto aG
	}
	goto h
k:
	dO = m.G1
	Fn7465(m, dO+51142, as, dO+1473)
	a = m.M
	dP = at
	dQ = au
	dR = av
	goto aD
a:
	dN = 0
	as = V
	at = W
	au = dN
	av = dN
	goto k
O:
	V = 565
	W = 0
	goto a
P:
	V = 567
	W = 0
	goto a
Q:
	V = 568
	W = 0
	goto a
R:
	cw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cw {
		goto S
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cx
	if cx != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
S:
	if cv == 0 {
		goto aQ
	}
	cy = m.Env.PyNumber_Negative(m, e)
	a = m.M
	if cy == 0 {
		V = cm
		W = ao
		goto a
	}
	c = cy
aR:
	cA = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ff = m.G36
	fg = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[145])))
	if cA != ff {
		goto aS
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if a3&1 == 0 {
		goto aT
	}
	cB = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cB {
		w = N
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = cB + 1
	w = N
T:
	cG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fq = m.G36
	fr = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[145])))
	if cG != fq {
		goto aU
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a4&1 == 0 {
		goto aV
	}
	cI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cI {
		x = c
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cI + 1
	x = c
U:
	cM = 0
	f = Fn7637(m, w, x, cM)
	a = m.M
	if f != 0 {
		goto aW
	}
	cN = x
	cO = cM
	cP = 569
aX:
	Q = w
	z = cN
	A = cO
	B = c
	C = 0
	D = cP
	goto u
l:
	cu = 0
	E = ap
	F = cu
	G = aq
	H = cu
	goto v
t:
	ct = m.G1
	Fn7465(m, ct+51142, 564, ct+1473)
	a = m.M
	t = 0
	goto j
aw:
	bx = m.Env.PyErr_Occurred(m)
	a = m.M
	if bx == 0 {
		goto aY
	}
	eF = m.G11
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = m.Env.PyErr_GivenExceptionMatches(m, bx, eG)
	a = m.M
	if eH == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aY:
	by = Fn7466(m, aT)
	a = m.M
	if by == 0 {
		goto t
	}
	k = by
	goto I
ax:
	aU = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bz {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bz + 1
aZ:
	bA = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bA {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bA + 1
a0:
	bB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bB {
		goto V
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bC
	if bC != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
V:
	Y = aU
	K = aV
	bD = b + 64
	bE = 2
	goto ay
az:
	bM = m.Env.PyErr_Occurred(m)
	a = m.M
	if bM == 0 {
		goto a1
	}
	eM = m.G11
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = m.Env.PyErr_GivenExceptionMatches(m, bM, eN)
	a = m.M
	if eO == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a1:
	bN = Fn7466(m, aW)
	a = m.M
	if bN == 0 {
		goto O
	}
	u = bN
	goto K
aA:
	bQ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bQ {
		goto W
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bR
	if bR != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
W:
	if bP != 1 {
		goto a2
	}
	bS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eP = m.G36
	eQ = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[145])))
	if bS != eP {
		goto a3
	}
	aX = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aX&1 == 0 {
		goto a4
	}
	bU = 0
	bV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bV {
		ap = e
		aq = bU
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bV + 1
	ap = e
	aq = bU
	goto l
a2:
	bZ = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[142])))
	aZ = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[146])))
	e0 = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, eZ, aZ, e0)
	a = m.M
	if ab == 0 {
		goto a5
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b0 {
		v = ab
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = b0 + 1
	v = ab
X:
	b3 = 0
	b4 = m.Env.PySequence_Contains(m, v, h)
	a = m.M
	if b3 <= b4 {
		goto a6
	}
	dx = v
	dy = b3
	dz = 567
	goto aB
m:
	aY = 0
	if aa == aY {
		goto a7
	}
	bY = 0
	E = aa
	F = aY
	G = bY
	H = bY
	goto v
a3:
	eW = m.G35
	if bS != eW {
		goto a8
	}
	eh = *(*float64)(unsafe.Add(a, uint32(e)+8))
	eX = m.Env.PyFloat_FromDouble(m, base.F64_add(eh, eh))
	a = m.M
	aa = eX
	goto m
a4:
	if aX&-8 != 8 {
		goto a9
	}
	bW = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aX&2 != 0 {
		goto ba
	}
	bX = bW
bb:
	eR = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(bX)<<1)
	a = m.M
	aa = eR
	goto m
a9:
	eS = m.G36
	eT = *(*int32)(unsafe.Add(a, uint32(eS)+48))
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+8))
	eV = m.T0[eU].(func(*base.Module, int32, int32) int32)(m, e, bT)
	a = m.M
	aa = eV
	goto m
ba:
	bX = 0 - bW
	goto bb
a8:
	eY = m.Env.PyNumber_Multiply(m, e, bT)
	a = m.M
	aa = eY
	goto m
a7:
	V = 566
	W = aY
	goto a
a5:
	b1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b1 == 0 {
		goto bc
	}
	e1 = m.G11
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	e3 = m.Env.PyErr_GivenExceptionMatches(m, b1, e2)
	a = m.M
	if e3 == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bc:
	b2 = Fn7466(m, aZ)
	a = m.M
	if b2 == 0 {
		goto P
	}
	v = b2
	goto X
a6:
	b5 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b5 {
		goto Y
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b6
	if b6 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Y:
	if b4 != 1 {
		goto bd
	}
	b7 = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[142])))
	a0 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[147])))
	e5 = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, e4, a0, e5)
	a = m.M
	if ac == 0 {
		goto be
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < b8 {
		l = ac
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = b8 + 1
	l = ac
Z:
	e9 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	fa = m.G43
	if e9 == fa {
		goto bf
	}
	ad = l
	cf = b + 68
	L = 0
	cg = -2147483647
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	ch = 0
	i = Fn7449(m, ad, cf, cg, ch)
	a = m.M
	if L == ch {
		goto B
	}
	ci = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ci {
		goto B
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cj
	if cj != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
B:
	ck = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ck {
		goto aa
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cl
	if cl != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aa:
	ao = 0
	cm = 568
	if i == ao {
		V = cm
		W = ao
		goto a
	}
	fb = m.G31
	if i == fb {
		goto ab
	}
	fc = m.G30
	if i == fc {
		goto ab
	}
	fd = m.G5
	if i != fd {
		goto bh
	}
ab:
	fe = m.G31
	cv = base.B2i32(i == fe)
	goto R
bd:
	cp = 0
	cq = m.G5
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < cr {
		ap = cq
		aq = cp
		goto l
	}
	cs = m.G5
	*(*int32)(unsafe.Add(a, uint32(cs))) = cr + 1
	ap = cs
	aq = cp
	goto l
be:
	b9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b9 == 0 {
		goto bi
	}
	e6 = m.G11
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	e8 = m.Env.PyErr_GivenExceptionMatches(m, b9, e7)
	a = m.M
	if e8 == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bi:
	ca = Fn7466(m, a0)
	a = m.M
	if ca == 0 {
		goto Q
	}
	l = ca
	goto Z
bf:
	a1 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < cb {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = cb + 1
bj:
	cc = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < cc {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = cc + 1
bk:
	cd = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cd {
		goto ac
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ce
	if ce != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ac:
	ad = a1
	cf = b + 64
	L = a2
	cg = 2
	goto bg
bh:
	cn = 0
	co = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if cn <= co {
		cv = co
		goto R
	}
	p = i
	q = 0
	r = cn
	s = 568
	goto i
aQ:
	cz = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cz {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cz + 1
bl:
	c = e
	goto aR
d:
	if O != 0 {
		w = O
		goto T
	}
	as = 569
	at = ao
	au = c
	av = 0
	goto k
bm:
	cE = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if cC != 0 {
		goto bn
	}
	cF = cE
bo:
	fp = m.Env.PyLong_FromLong(m, cF+2)
	a = m.M
	O = fp
	goto d
aS:
	fm = m.G35
	if cA != fm {
		goto bp
	}
	f3 = *(*float64)(unsafe.Add(a, uint32(n)+8))
	fn = m.Env.PyFloat_FromDouble(m, base.F64_add(f3, float64(2)))
	a = m.M
	O = fn
	goto d
aT:
	cC = a3 & 2
	cD = int32(uint32(a3) >> 3)
	if cD == 1 {
		goto bm
	}
	if cD != 2 {
		goto bq
	}
	em = int64(*(*uint32)(unsafe.Add(a, uint32(n)+16)))
	en = int64(*(*uint32)(unsafe.Add(a, uint32(n)+12)))
	bd = em<<30 | en
	if cC != 0 {
		goto br
	}
	be = bd
bs:
	fh = m.Env.PyLong_FromLongLong(m, be+2)
	a = m.M
	O = fh
	goto d
bq:
	fi = m.G36
	fj = *(*int32)(unsafe.Add(a, uint32(fi)+48))
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = m.T0[fk].(func(*base.Module, int32, int32) int32)(m, n, N)
	a = m.M
	O = fl
	goto d
br:
	be = 0 - bd
	goto bs
bp:
	fo = m.Env.PyNumber_Add(m, n, N)
	a = m.M
	O = fo
	goto d
bn:
	cF = 0 - cE
	goto bo
aW:
	cQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cQ {
		goto ad
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cR
	if cR != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ad:
	cS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cS {
		goto ae
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cT
	if cT != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ae:
	cU = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[142])))
	a5 = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[148])))
	fB = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, fA, a5, fB)
	a = m.M
	if af == 0 {
		goto bt
	}
	cV = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cV {
		g = af
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = cV + 1
	g = af
af:
	cY = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[142])))
	a6 = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[149])))
	fG = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, fF, a6, fG)
	a = m.M
	if ag == 0 {
		goto bu
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cZ {
		j = ag
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = cZ + 1
	j = ag
ag:
	c2 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+52))
	c4 = *(*int32)(unsafe.Add(a, uint32(c2)+56))
	if c4 == 0 {
		goto ah
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+4))
	if c5 == 0 {
		goto ah
	}
	fK = m.T0[c5].(func(*base.Module, int32, int32) int32)(m, j, h)
	a = m.M
	y = fK
ai:
	if y != 0 {
		goto bv
	}
	Q = g
	z = 0
	A = j
	B = c
	C = f
	D = 570
	goto u
n:
	if ae != 0 {
		x = ae
		goto U
	}
	cL = 0
	cN = cL
	cO = cL
	cP = 569
	goto aX
aU:
	fx = m.G35
	if cG != fx {
		goto bw
	}
	ei = *(*float64)(unsafe.Add(a, uint32(c)+8))
	fy = m.Env.PyFloat_FromDouble(m, base.F64_add(ei, ei))
	a = m.M
	ae = fy
	goto n
aV:
	if a4&-8 != 8 {
		goto bx
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if a4&2 != 0 {
		goto by
	}
	cK = cJ
bz:
	fs = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(cK)<<1)
	a = m.M
	ae = fs
	goto n
bx:
	ft = m.G36
	fu = *(*int32)(unsafe.Add(a, uint32(ft)+48))
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+8))
	fw = m.T0[fv].(func(*base.Module, int32, int32) int32)(m, c, cH)
	a = m.M
	ae = fw
	goto n
by:
	cK = 0 - cJ
	goto bz
bw:
	fz = m.Env.PyNumber_Multiply(m, c, cH)
	a = m.M
	ae = fz
	goto n
C:
	as = 570
	at = 0
	au = c
	av = f
	goto k
bt:
	cW = m.Env.PyErr_Occurred(m)
	a = m.M
	if cW == 0 {
		goto bA
	}
	fC = m.G11
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = m.Env.PyErr_GivenExceptionMatches(m, cW, fD)
	a = m.M
	if fE == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bA:
	cX = Fn7466(m, a5)
	a = m.M
	if cX == 0 {
		goto C
	}
	g = cX
	goto af
aj:
	dw = 0
	Q = g
	z = dw
	A = dw
	B = c
	C = f
	D = 570
	goto u
bu:
	c0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c0 == 0 {
		goto bB
	}
	fH = m.G11
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	fJ = m.Env.PyErr_GivenExceptionMatches(m, c0, fI)
	a = m.M
	if fJ == 0 {
		goto aj
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bB:
	c1 = Fn7466(m, a6)
	a = m.M
	if c1 == 0 {
		goto aj
	}
	j = c1
	goto ag
ah:
	if c3 == 0 {
		goto bC
	}
	fL = *(*int32)(unsafe.Add(a, uint32(c3)+12))
	if fL != 0 {
		fM = Fn7617(m, j, h)
		a = m.M
		y = fM
		goto ai
	}
bC:
	fN = Fn7618(m, j, h)
	a = m.M
	y = fN
	goto ai
bv:
	c6 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c6 {
		goto ak
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c7
	if c7 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ak:
	fO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fP = m.G43
	if fO == fP {
		goto bD
	}
	ah = g
	P = 0
	dc = b + 68
	dd = -2147483647
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	de = 0
	d = Fn7449(m, ah, dc, dd, de)
	a = m.M
	if P == de {
		goto D
	}
	df = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < df {
		goto D
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dg
	if dg != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
D:
	dh = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dh {
		goto al
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = di
	if di != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
al:
	dj = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dj {
		goto am
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dk
	if dk != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
am:
	if d == 0 {
		goto C
	}
	dl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fQ = m.G36
	fR = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[145])))
	if dl != fQ {
		goto bF
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if a9&1 == 0 {
		goto bG
	}
	dn = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dn {
		o = d
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dn + 1
	o = d
an:
	aj = Fn7637(m, f, o, 1)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(o)))
	if aj == 0 {
		goto bH
	}
	if 1073741823 < ar {
		goto ao
	}
	dq = ar + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dq
	if dq != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ao:
	dr = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dr {
		goto ap
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ds
	if ds != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ap:
	dt = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dt {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = dt + 1
bI:
	E = aj
	F = d
	G = c
	H = aj
	goto v
bD:
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	c8 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < c8 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = c8 + 1
bJ:
	c9 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < c9 {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = c9 + 1
bK:
	da = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < da {
		goto aq
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = db
	if db != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aq:
	ah = a7
	P = a8
	dc = b + 64
	dd = 2
	goto bE
o:
	if ai != 0 {
		o = ai
		goto an
	}
	as = 571
	at = d
	au = c
	av = f
	goto k
bF:
	fX = m.G35
	if dl != fX {
		goto bL
	}
	ej = *(*float64)(unsafe.Add(a, uint32(d)+8))
	fY = m.Env.PyFloat_FromDouble(m, base.F64_add(ej, ej))
	a = m.M
	ai = fY
	goto o
bG:
	if a9&-8 != 8 {
		goto bM
	}
	do = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if a9&2 != 0 {
		goto bN
	}
	dp = do
bO:
	fS = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(dp)<<1)
	a = m.M
	ai = fS
	goto o
bM:
	fT = m.G36
	fU = *(*int32)(unsafe.Add(a, uint32(fT)+48))
	fV = *(*int32)(unsafe.Add(a, uint32(fU)+8))
	fW = m.T0[fV].(func(*base.Module, int32, int32) int32)(m, dm, d)
	a = m.M
	ai = fW
	goto o
bN:
	dp = 0 - do
	goto bO
bL:
	fZ = m.Env.PyNumber_Multiply(m, dm, d)
	a = m.M
	ai = fZ
	goto o
bH:
	if 1073741823 < ar {
		R = d
		S = c
		T = f
		U = 571
		goto c
	}
	du = ar + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = du
	dv = 571
	if du != 0 {
		R = d
		S = c
		T = f
		U = dv
		goto c
	}
	dH = o
	dI = d
	dJ = c
	dK = f
	dL = dv
	goto aC
}
func Fn9409(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eQ, b, bd, eR, aN, bN, be, bO, bf, bP, bg, bQ, bh, bR, eS, eT int32
	var bi, bS, bj, bT, bk, bU, bl, bV, aO, eU, eV, eW, eX, eY, bW, bX int32
	var bm, bY, bn, eZ, bZ, b0, bo, E, F, e0, e1, e2, e3, b1, b2, c int32
	var b3, e4, G, b4, e5, bp, e6, Z, b5, b6, e7, e8, e9, b7, p, fa int32
	var b8, fb, b9, fc, fd, i, ca, cb, bq, cc, cd, ce, fe, br, ff, aa int32
	var cf, cg, fg, fh, fi, ch, A, fj, fk, H, ci, cj, fl, fm, I, ck int32
	var cl, cm, cn, ab, fn, fo, bs, bt, co, cp, cq, cr, ac, J, cs, ct int32
	var f, cu, cv, cw, cx, cy, cz, cA, cB, K, n, fp, fq, fr, fs, cC int32
	var cD, cE, cF, cG, u, ft, bu, cH, fu, fv, cI, fw, cJ, cK, cL, fx int32
	var fy, fz, fA, fB, cM, fC, fD, fE, cN, cO, fF, fG, fH, bv, fI, fJ int32
	var fK, fL, fM, fN, fO, L, cP, cQ, cR, l, v, cS, cT, cU, fP, cV int32
	var cW, cX, cY, o, cZ, c0, fQ, bw, fR, c1, bx, fS, fT, by, c2, fU int32
	var fV, fW, fX, bz, c3, j, c4, c5, c6, fY, fZ, c7, c8, c9, aP, f0 int32
	var da, db, f1, aQ, bA, aR, aS, dc, d, aT, ad, q, g, h, f2, f3 int32
	var dd, f4, bB, de, bC, df, bD, dg, bE, dh, di, f5, f6, f7, dj, dk int32
	var dl, dm, dn, do, e, aU, dp, f8, f9, dq, dr, aV, ds, ga, dt, bF int32
	var du, dv, ae, gb, gc, gd, ge, bG, dw, dx, dy, gf, gg, gh, aW, dz int32
	var bH, dA, dB, bI, dC, af, ag, dD, dE, bJ, k, dF, dG, gi, bK, B int32
	var ah, dH, gj, gk, dI, dJ, dK, dL, dM, r, s, dN, dO, dP, dQ, dR int32
	var gl, gm, aX, dS, dT, dU, dV, dW, dX, dY, gn, dZ, d0, gp, gq, gr int32
	var d1, ai, aj, ak, al, am, an, d2, d3, d4, d5, w, x, y, z, d6 int32
	var d7, d8, d9, ea, bL, ao, ap, N, aq, ar, as, at, C, eb, ec, ed int32
	var ee, ef, eg, eh, ei, ej, au, av, aw, ax, ay, az, aA, ek, el, aB int32
	var aC, aD, aE, aF, aG, bM, O, P, Q, R, S, T, em, en, D, aY int32
	var aZ, a0, a1, a2, eo, ep, eq, U, V, W, X, Y, er, aH, t, aI int32
	var a3, aJ, es, et, eu, ev, ew, ex, a4, ey, ez, a5, eA, eB, a6, eC int32
	var eD, a7, eE, eF, aK, a8, gs, gt, gu, a9, eG, eH, ba, eI, eJ, bb int32
	var eK, eL, bc, eM, eN, eO, aL, aM int32
	var eP, gv, gw int64
	_, _, _, _, _, _ = eW, fB, ge, gh, gr, gu
	eQ = m.G0
	b = eQ - 176
	m.G0 = b
	eP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eP
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eP
	bd = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = eR
	gv = *(*int64)(unsafe.Add(a, uint32(bd)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(bd)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gw
	if l3 == 0 {
		goto E
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aN < 0 {
		goto f
	}
	if aN == 0 {
		goto E
	}
	bN = l1 + l2<<2
	switch l2 {
	case 0:
		goto av
	case 1:
		goto F
	case 2:
		goto G
	case 3:
		goto H
	case 4:
		goto aw
	default:
	}
ax:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 4
	aO = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aO + 12606
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aO + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aO + 24710
	eU = m.G10
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = m.Env.PyErr_Format(m, eV, aO+98279, b+64)
	a = m.M
g:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if ba == 0 {
		goto m
	}
	eI = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < eI {
		goto m
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = eJ
	if eJ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
m:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bb == 0 {
		goto n
	}
	eK = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < eK {
		goto n
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = eL
	if eL != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
n:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bc == 0 {
		goto o
	}
	eM = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < eM {
		goto o
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = eN
	if eN != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
o:
	eO = m.G1
	Fn9254(m, eO+12577, 490, eO+1766)
	a = m.M
	aL = b
	aM = 0
h:
	m.G0 = aL + 176
	return aM
f:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if a9 == 0 {
		goto g
	}
	eG = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < eG {
		goto g
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = eH
	if eH != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
	goto g
b:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 4
	a8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a8 + 12606
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a8 + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a8 + 24710
	gs = m.G10
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	gu = m.Env.PyErr_Format(m, gt, a8+98279, b+96)
	a = m.M
	goto f
ay:
	aK = F + 2
	goto b
az:
	aK = F + 3
	goto b
i:
	c = *(*int32)(unsafe.Add(a, uint32(b)+164))
	b3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b3 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b3 + 1
aA:
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	G = *(*int32)(unsafe.Add(a, uint32(b)+160))
	b4 = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[153])))
	bp = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[154])))
	e6 = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, e5, bp, e6)
	a = m.M
	if Z == 0 {
		goto aB
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b5 {
		p = Z
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = b5 + 1
	p = Z
I:
	fa = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[155])))
	fb = *(*int32)(unsafe.Add(a, uint32(p)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(fb)+72))
	if b9 == 0 {
		goto aC
	}
	fc = m.T0[b9].(func(*base.Module, int32, int32) int32)(m, p, b8)
	a = m.M
	i = fc
aD:
	ca = 504
	cb = 0
	if i != 0 {
		goto aE
	}
	bq = 0
	au = bq
	av = bq
	aw = p
	ax = bq
	ay = c
	az = ca
	aA = cb
J:
	ek = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ek {
		aB = au
		aC = av
		aD = ax
		aE = ay
		aF = az
		aG = aA
		goto p
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = el
	if el != 0 {
		aB = au
		aC = av
		aD = ax
		aE = ay
		aF = az
		aG = aA
		goto p
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	aB = au
	aC = av
	aD = ax
	aE = ay
	aF = az
	aG = aA
p:
	if aB == 0 {
		D = aC
		aY = b
		aZ = aD
		a0 = aE
		a1 = aF
		a2 = aG
		goto q
	}
	O = aB
	P = aC
	Q = aD
	R = aE
	S = aF
	T = aG
r:
	em = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < em {
		D = P
		aY = b
		aZ = Q
		a0 = R
		a1 = S
		a2 = T
		goto q
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = en
	if en != 0 {
		D = P
		aY = b
		aZ = Q
		a0 = R
		a1 = S
		a2 = T
		goto q
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	D = P
	aY = b
	aZ = Q
	a0 = R
	a1 = S
	a2 = T
q:
	if D == 0 {
		goto s
	}
	eo = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eo {
		goto s
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ep
	if ep != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
s:
	U = aZ
	V = aY
	W = a0
	X = a1
	Y = a2
c:
	er = m.G1
	Fn9254(m, er+12577, X, er+1766)
	a = m.M
	aH = U
	t = V
	aI = 0
	a3 = W
	aJ = Y
aF:
	if aJ == 0 {
		goto t
	}
	es = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < es {
		goto t
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = et
	if et != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
t:
	if aH == 0 {
		goto u
	}
	eu = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eu {
		goto u
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ev
	if ev != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
u:
	ew = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ew {
		goto K
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = ex
	if ex != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
K:
	a4 = *(*int32)(unsafe.Add(a, uint32(t)+160))
	if a4 == 0 {
		goto v
	}
	ey = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < ey {
		goto v
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = ez
	if ez != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
v:
	a5 = *(*int32)(unsafe.Add(a, uint32(t)+164))
	if a5 == 0 {
		goto w
	}
	eA = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < eA {
		goto w
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = eB
	if eB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
w:
	a6 = *(*int32)(unsafe.Add(a, uint32(t)+168))
	if a6 == 0 {
		goto x
	}
	eC = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < eC {
		goto x
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = eD
	if eD != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
x:
	a7 = *(*int32)(unsafe.Add(a, uint32(t)+172))
	if a7 == 0 {
		aL = t
		aM = aI
		goto h
	}
	eE = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < eE {
		aL = t
		aM = aI
		goto h
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = eF
	if eF != 0 {
		aL = t
		aM = aI
		goto h
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	aL = t
	aM = aI
	goto h
L:
	bW = 0
	bX = (bW - l2) & 3
	if bX == bW {
		bo = l2
		goto aG
	}
	bm = b + 160 + l2<<2
	bY = bX
	bn = l2
aH:
	eZ = *(*int32)(unsafe.Add(a, uint32(bm)))
	if eZ == 0 {
		aK = bn
		goto b
	}
	bZ = bn + 1
	b0 = bY + -1
	if b0 != 0 {
		bm = bm + 4
		bY = b0
		bn = bZ
		goto aH
	}
	bo = bZ
aG:
	if uint32(l2+-1) < 3 {
		goto i
	}
	E = b + 160 + bo<<2
	F = bo
aI:
	e0 = *(*int32)(unsafe.Add(a, uint32(E)))
	if e0 == 0 {
		aK = F
		goto b
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if e1 != 0 {
		goto aJ
	}
	aK = F + 1
	goto b
av:
	eX = m.G1
	eY = Fn9343(m, l3, bN, b+128, b+160, l2, aN, eX+12606)
	a = m.M
	if eY < 0 {
		goto f
	}
	goto L
E:
	if l2 != 4 {
		goto ax
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l1)))
	bS = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < bS {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = bS + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < bT {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = bT + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < bU {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = bU + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < bV {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = bV + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bl
	goto i
F:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)))
	bR = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < bR {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = bR + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bh
	eS = m.G1
	eT = Fn9343(m, l3, bN, b+128, b+160, l2, aN, eS+12606)
	a = m.M
	if eT < 0 {
		goto f
	}
	if 3 < uint32(l2) {
		goto i
	}
	goto L
G:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < bQ {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = bQ + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bg
	goto F
H:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < bP {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = bP + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bf
	goto G
aw:
	be = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < bO {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = bO + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = be
	goto H
aJ:
	e2 = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if e2 == 0 {
		goto ay
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(E+12)))
	if e3 == 0 {
		goto az
	}
	b1 = 4
	b2 = F + b1
	if b2 != b1 {
		E = E + 16
		F = b2
		goto aI
	}
	goto i
y:
	eq = 0
	U = eq
	V = b
	W = c
	X = 504
	Y = eq
	goto c
aB:
	b6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b6 == 0 {
		goto aS
	}
	e7 = m.G11
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	e9 = m.Env.PyErr_GivenExceptionMatches(m, b6, e8)
	a = m.M
	if e9 == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aS:
	b7 = Fn9257(m, bp)
	a = m.M
	if b7 == 0 {
		goto y
	}
	p = b7
	goto I
aC:
	fd = m.Env.PyObject_GetAttr(m, p, b8)
	a = m.M
	i = fd
	goto aD
M:
	bM = 0
	O = i
	P = bM
	Q = bM
	R = c
	S = 504
	T = bM
	goto r
aE:
	cc = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cc {
		goto N
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cd
	if cd != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
N:
	ce = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[153])))
	br = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[156])))
	ff = *(*int32)(unsafe.Add(a, uint32(br)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, fe, br, ff)
	a = m.M
	if aa == 0 {
		goto aT
	}
	cf = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cf {
		A = aa
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = cf + 1
	A = aa
O:
	fj = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[157])))
	H = m.Env.PyNumber_Add(m, fk, A)
	a = m.M
	if H == 0 {
		eg = A
		eh = ca
		ei = cb
		goto P
	}
	ci = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ci {
		goto Q
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cj
	if cj != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
Q:
	fl = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[158])))
	I = m.Env.PyNumber_Add(m, H, fm)
	a = m.M
	if I != 0 {
		goto aU
	}
	ck = 0
	O = i
	P = H
	Q = ck
	R = c
	S = 504
	T = ck
	goto r
aT:
	cg = m.Env.PyErr_Occurred(m)
	a = m.M
	if cg == 0 {
		goto aV
	}
	fg = m.G11
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	fi = m.Env.PyErr_GivenExceptionMatches(m, cg, fh)
	a = m.M
	if fi == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aV:
	ch = Fn9257(m, br)
	a = m.M
	if ch == 0 {
		goto M
	}
	A = ch
	goto O
P:
	ej = 0
	au = i
	av = ej
	aw = eg
	ax = ej
	ay = c
	az = eh
	aA = ei
	goto J
aU:
	cl = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cl {
		goto R
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cm
	if cm != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
R:
	cn = 0
	ab = Fn9364(m, c, e4, cn)
	a = m.M
	if ab == 0 {
		eg = I
		eh = 504
		ei = cn
		goto P
	}
	fn = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fo = m.G43
	if fn == fo {
		goto aW
	}
	ac = i
	J = 0
	cs = b + 132
	ct = -2147483646
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = J
	f = Fn9246(m, ac, cs, ct)
	a = m.M
	if J == 0 {
		goto z
	}
	cu = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cu {
		goto z
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cv
	if cv != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
z:
	cw = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cw {
		goto S
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cx
	if cx != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
S:
	cy = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cy {
		goto T
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cz
	if cz != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
T:
	cA = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cA {
		goto U
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cB
	if cB != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
U:
	if f == 0 {
		goto y
	}
	K = 0
	n = Fn9350(m, f, K, K)
	a = m.M
	if n != 0 {
		goto aY
	}
	U = K
	V = b
	W = c
	X = 505
	Y = f
	goto c
aW:
	bs = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(i)+12))
	co = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < co {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = co + 1
aZ:
	cp = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < cp {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = cp + 1
a0:
	cq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cq {
		goto V
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cr
	if cr != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
V:
	ac = bs
	J = bt
	cs = b + 128
	ct = 3
	goto aX
aY:
	fp = m.G31
	if n == fp {
		goto W
	}
	fq = m.G30
	if n == fq {
		goto W
	}
	fr = m.G5
	if n != fr {
		goto a1
	}
W:
	fs = m.G31
	cE = base.B2i32(n == fs)
a2:
	cF = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cF {
		goto X
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cG
	if cG != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
X:
	if cE == 0 {
		goto a3
	}
	u = m.Env.PyList_New(m, int32(1))
	a = m.M
	if u != 0 {
		goto a4
	}
	U = K
	V = b
	W = c
	X = 506
	Y = f
	goto c
Y:
	O = ef
	P = cY
	Q = 0
	R = c
	S = 509
	T = f
	goto r
j:
	eb = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eb {
		goto Z
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ec
	if ec != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
Z:
	if C == 0 {
		goto A
	}
	ed = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ed {
		goto A
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ee
	if ee != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
A:
	if aq == 0 {
		aB = ao
		aC = ap
		aD = ar
		aE = as
		aF = at
		aG = f
		goto p
	}
	au = ao
	av = ap
	aw = aq
	ax = ar
	ay = as
	az = at
	aA = f
	goto J
aa:
	bL = 0
	ao = bL
	ap = bL
	N = d6
	aq = bL
	ar = d7
	as = d8
	at = d9
	C = ea
	goto j
a:
	d6 = w
	d7 = x
	d8 = y
	d9 = z
	ea = 0
	goto aa
a1:
	cC = 0
	cD = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if cC <= cD {
		cE = cD
		goto a2
	}
	w = n
	x = cC
	y = c
	z = 505
	goto a
d:
	l = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if l != 0 {
		goto a5
	}
	U = K
	V = b
	W = c
	X = 509
	Y = f
	goto c
ab:
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
	goto d
a3:
	fF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fG = m.G20
	fH = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[159])))
	if fF != fG {
		goto a6
	}
	fI = Fn9365(m, f, bv)
	a = m.M
	L = fI
ac:
	if L != 0 {
		goto a7
	}
	U = K
	V = b
	W = c
	X = 508
	Y = f
	goto c
a4:
	ft = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[160])))
	cH = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < cH {
		cI = bu
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = cH + 1
	fu = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[160])))
	cI = fv
a8:
	fw = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(fw))) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+56))
	if cK == 0 {
		goto a9
	}
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+8))
	if cL != 0 {
		goto ba
	}
a9:
	fx = *(*int32)(unsafe.Add(a, uint32(cJ)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fx
	fy = m.G1
	fz = m.G10
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	fB = m.Env.PyErr_Format(m, fA, fy+11081, b+48)
	a = m.M
	w = u
	x = 0
	y = c
	z = 506
	goto a
ba:
	cM = 0
	fC = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[161])))
	fE = m.T0[cL].(func(*base.Module, int32, int32, int32) int32)(m, f, fD, u)
	a = m.M
	if !(cM <= fE) {
		w = u
		x = cM
		y = c
		z = 506
		goto a
	}
	cN = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cN {
		goto d
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cO
	if cO == 0 {
		cR = u
		goto ab
	}
	goto d
a6:
	fJ = m.G5
	if bv == fJ {
		fK = m.Env.PyLong_FromSsize_t(m, int32(0))
		a = m.M
		fL = Fn9366(m, f, fK)
		a = m.M
		L = fL
		goto ac
	}
	fM = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = f
	fO = m.Env.PyObject_VectorcallMethod(m, fN, b+128, int32(-2147483646), int32(0))
	a = m.M
	L = fO
	goto ac
a7:
	cP = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cP {
		goto d
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cQ
	if cQ != 0 {
		goto d
	}
	cR = L
	goto ab
a5:
	v = m.Env.PyList_New(m, int32(2))
	a = m.M
	if v == 0 {
		w = l
		x = 0
		y = c
		z = 509
		goto a
	}
	cS = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cS {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = cS + 1
bb:
	cT = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(cT))) = l
	cU = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cU {
		cV = cT
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = cU + 1
	fP = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cV = fP
bc:
	*(*int32)(unsafe.Add(a, uint32(cV)+4)) = l
	cW = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cW {
		goto ad
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cX
	if cX != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ad:
	cY = 0
	o = m.Env.PySequence_Tuple(m, v)
	a = m.M
	if o == cY {
		ef = v
		goto Y
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cZ {
		goto ae
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c0
	if c0 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ae:
	fQ = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[163])))
	fR = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(fR)+64))
	if c1 == 0 {
		goto bd
	}
	bx = 509
	fS = m.G1
	fT = m.Env.Py_EnterRecursiveCall(m, fS+15237)
	a = m.M
	if fT == 0 {
		goto be
	}
	w = o
	x = 0
	y = c
	z = bx
	goto a
af:
	w = d3
	x = d4
	y = d5
	z = 509
	goto a
ag:
	c4 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c4 {
		goto ah
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c5
	if c5 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ah:
	c6 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fY = m.G20
	if c6 == fY {
		goto bf
	}
	fZ = m.G21
	if c6 != fZ {
		goto bg
	}
bf:
	c7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if c7 <= 1073741823 {
		goto bh
	}
	d = j
	aT = 0
	ad = 0
B:
	q = aT
	g = 0
	h = c
C:
	if ad != 0 {
		goto bi
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f3 = m.G20
	dd = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f2 != f3 {
		goto bj
	}
	if dd <= q {
		goto k
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(f4+q<<2)))
	de = *(*int32)(unsafe.Add(a, uint32(bB)))
	if de < 1073741824 {
		bD = bB
		dg = de
		goto ai
	}
	bE = bB
aj:
	e = bE
	aU = q + 1
bk:
	dp = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f8 = m.G21
	if dp == f8 {
		goto bl
	}
	f9 = m.G20
	if dp != f9 {
		goto bm
	}
	dq = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dq != 2 {
		ae = dq
		goto ak
	}
	dr = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(dr)))
	ds = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ds {
		dt = dr
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = ds + 1
	ga = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dt = ga
bn:
	bF = *(*int32)(unsafe.Add(a, uint32(dt)+4))
	du = *(*int32)(unsafe.Add(a, uint32(bF)))
	if du <= 1073741823 {
		dB = aV
		bI = bF
		dC = du
		goto al
	}
	af = aV
	ag = bF
am:
	dD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dD {
		r = af
		s = ag
		goto l
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dE
	if dE == 0 {
		dK = e
		dL = af
		dM = ag
		goto an
	}
	r = af
	s = ag
l:
	dN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dN {
		goto ao
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dO
	if dO != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ao:
	if g == 0 {
		goto D
	}
	dP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dP {
		goto D
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dQ
	if dQ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
D:
	dR = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dR {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = dR + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = r
	gl = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = G
	aX = m.Env.PyObject_VectorcallMethod(m, gm, b+128, int32(-2147483645), int32(0))
	a = m.M
	dS = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dS {
		goto ap
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dT
	if dT != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ap:
	if aX != 0 {
		goto bp
	}
	d6 = d
	d7 = s
	d8 = r
	d9 = 510
	ea = 0
	goto aa
bd:
	bz = 0
	c3 = m.Env.PyObject_Call(m, bw, o, bz)
	a = m.M
	if c3 == bz {
		d3 = o
		d4 = bz
		d5 = c
		goto af
	}
	j = c3
	goto ag
be:
	by = 0
	c2 = m.T0[c1].(func(*base.Module, int32, int32, int32) int32)(m, bw, o, by)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if c2 != 0 {
		j = c2
		goto ag
	}
	fU = m.Env.PyErr_Occurred(m)
	a = m.M
	if fU != 0 {
		w = o
		x = by
		y = c
		z = bx
		goto a
	}
	fV = m.G1
	fW = m.G12
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	m.Env.PyErr_SetString(m, fX, fV+46857)
	a = m.M
	w = o
	x = by
	y = c
	z = bx
	goto a
e:
	d2 = 0
	ao = ai
	ap = d2
	N = aj
	aq = d2
	ar = ak
	as = al
	at = am
	C = an
	goto j
aq:
	if 1073741823 < bA {
		d = aQ
		aT = aR
		ad = aS
		goto B
	}
	dc = bA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dc
	if dc != 0 {
		d = aQ
		aT = aR
		ad = aS
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	d = aQ
	aT = aR
	ad = aS
	goto B
bg:
	aP = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if aP == 0 {
		ef = j
		goto Y
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	da = *(*int32)(unsafe.Add(a, uint32(f0)+112))
	if da != 0 {
		goto bq
	}
	db = 0
	ai = j
	aj = aP
	ak = db
	al = c
	am = 509
	an = db
	goto e
bh:
	c8 = c7 + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = c8
	c9 = 0
	aQ = j
	bA = c8
	aR = c9
	aS = c9
	goto aq
bq:
	f1 = *(*int32)(unsafe.Add(a, uint32(j)))
	aQ = aP
	bA = f1
	aR = -1
	aS = da
	goto aq
br:
	dX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dX {
		goto ar
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dY
	if dY != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ar:
	gn = Fn9347(m)
	a = m.M
	if gn != 0 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dW
	dZ = m.G1
	if B != 0 {
		goto bt
	}
	d0 = 24710
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dZ + d0
	gp = m.G25
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	gr = m.Env.PyErr_Format(m, gq, dZ+49421, b+32)
	a = m.M
bs:
	d1 = 0
	ao = d1
	ap = B
	N = d
	aq = d1
	ar = g
	as = h
	at = bJ
	C = 0
	goto j
k:
	dj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dj {
		goto as
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dk
	if dk != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
as:
	dl = m.G5
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < dm {
		do = dl
		goto bv
	}
	dn = m.G5
	*(*int32)(unsafe.Add(a, uint32(dn))) = dm + 1
	do = dn
bv:
	aH = g
	t = b
	aI = do
	a3 = h
	aJ = f
	goto aF
bi:
	dh = m.T0[ad].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if dh != 0 {
		e = dh
		aU = q
		goto bk
	}
	di = m.Env.PyErr_Occurred(m)
	a = m.M
	if di == 0 {
		goto k
	}
	f5 = m.G22
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	f7 = Fn9276(m, di, f6)
	a = m.M
	if f7 == 0 {
		d3 = d
		d4 = g
		d5 = h
		goto af
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
ai:
	*(*int32)(unsafe.Add(a, uint32(bD))) = dg + 1
	bE = bD
	goto aj
bj:
	if dd <= q {
		goto k
	}
	bC = *(*int32)(unsafe.Add(a, uint32(d+16+q<<2)))
	df = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < df {
		bE = bC
		goto aj
	}
	bD = bC
	dg = df
	goto ai
at:
	goto br
an:
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
	r = dL
	s = dM
	goto l
bm:
	bJ = 509
	k = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if k != 0 {
		goto bw
	}
	ai = e
	aj = d
	ak = g
	al = h
	am = bJ
	an = 0
	goto e
al:
	*(*int32)(unsafe.Add(a, uint32(bI))) = dC + 1
	af = dB
	ag = bI
	goto am
bx:
	aW = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dz = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < dz {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = dz + 1
by:
	bH = *(*int32)(unsafe.Add(a, uint32(e)+20))
	dA = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741824 <= dA {
		af = aW
		ag = bH
		goto am
	}
	dB = aW
	bI = bH
	dC = dA
	goto al
ak:
	if ae < 3 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	gb = m.G1
	gc = m.G25
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	ge = m.Env.PyErr_Format(m, gd, gb+98363, b)
	a = m.M
	ai = e
	aj = d
	ak = g
	al = h
	am = 509
	an = 0
	goto e
bl:
	dv = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dv == 2 {
		goto bx
	}
	ae = dv
	goto ak
bz:
	bG = 0
	dw = 509
	if ae < bG {
		ai = e
		aj = d
		ak = g
		al = h
		am = dw
		an = bG
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ae
	dx = m.G1
	if ae == 1 {
		goto bA
	}
	dy = 24710
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dx + dy
	gf = m.G25
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	gh = m.Env.PyErr_Format(m, gg, dx+49421, b+16)
	a = m.M
	ai = e
	aj = d
	ak = g
	al = h
	am = dw
	an = bG
	goto e
bA:
	dy = 98896
	goto bB
bw:
	dF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dF {
		goto au
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dG
	if dG != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
au:
	gi = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(gi)+112))
	B = m.T0[bK].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if B == 0 {
		dW = 0
		goto at
	}
	ah = m.T0[bK].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if ah == 0 {
		dW = 1
		goto at
	}
	dH = 0
	gj = m.T0[bK].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	gk = Fn9348(m, gj, 2)
	a = m.M
	if gk < dH {
		ao = dH
		ap = B
		N = d
		aq = ah
		ar = g
		as = h
		at = bJ
		C = k
		goto j
	}
	dI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dI {
		r = B
		s = ah
		goto l
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dJ
	if dJ != 0 {
		r = B
		s = ah
		goto l
	}
	dK = k
	dL = B
	dM = ah
	goto an
bp:
	dU = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < dU {
		q = aU
		g = s
		h = r
		goto C
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = dV
	if dV != 0 {
		q = aU
		g = s
		h = r
		goto C
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	q = aU
	g = s
	h = r
	goto C
bt:
	d0 = 98896
	goto bu
}
