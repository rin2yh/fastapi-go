//go:build !arm64 && !amd64

package p76

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p75"
	"unsafe"
)

func Fn1023(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bl, d1, c, d2, aR, aS, bm, aT, d3, d4, R, aA, d5, d6, d7, aB int32
	var bn, e, d8, bo, d9, bp, ea, aC, eb, ec, ed, bq, br, ee, y, ef int32
	var eg, eh, ei, bs, bt, bu, bv, bw, aD, bx, ej, ek, by, bz, bA, aE int32
	var el, bB, s, aU, aF, bC, S, T, aV, em, en, bD, eo, aW, bE, aX int32
	var bF, aY, bG, aZ, bH, bI, ep, eq, er, bJ, bK, U, bL, bM, bN, es int32
	var bO, et, bP, eu, ev, w, bQ, bR, bS, ew, ak, ex, ey, a0, ez, eA int32
	var eB, F, eC, eD, eE, eF, eG, a1, bT, bU, bV, eH, al, bW, bX, bY int32
	var bZ, b, eI, eJ, aG, b0, eK, am, b1, eL, eM, f, d, b2, L, eN int32
	var b3, eO, b4, eP, eQ, t, aH, b5, b6, eR, an, eS, eT, a2, eU, eV int32
	var eW, b7, G, eX, eY, eZ, e0, e1, a3, b8, b9, e2, ao, ca, cb, cc int32
	var V, cd, e3, a4, e4, ap, ce, cf, e5, e6, e7, cg, W, ch, ci, cj int32
	var ck, cl, cm, aa, cn, N, co, cp, e8, cq, e9, cr, fa, fb, u, cs int32
	var ct, fc, aq, fd, fe, a5, ff, fg, fh, cu, H, fi, fj, fk, fl, fm int32
	var a6, cv, cw, fn, ar, cx, cy, fo, a7, cz, fp, fq, aI, cA, cB, g int32
	var O, fr, cC, fs, cD, ft, fu, x, cE, cF, fv, as, fw, fx, a8, fy int32
	var fz, fA, I, fB, fC, fD, fE, fF, a9, cG, cH, fG, at, cI, cJ, X int32
	var cK, fH, ba, fI, au, cL, cM, fJ, fK, fL, cN, Y, cO, cP, cQ, cR int32
	var cS, ab, P, cT, cU, fM, cV, fN, cW, fO, fP, v, cX, cY, fQ, av int32
	var fR, fS, bb, fT, fU, fV, cZ, J, fW, fX, fY, fZ, f0, bc, c0, c1 int32
	var c2, f1, aw, c3, c4, f2, bd, c5, f3, f4, aJ, c6, c7, Q, c8, f5 int32
	var be, f6, ax, c9, da, f7, f8, f9, db, z, ga, dc, gb, dd, gc, gd int32
	var ac, ge, gf, bf, bg, de, df, dg, dh, di, ay, ad, dj, ae, dk, dl int32
	var dm, dn, do, dp, af, dq, dr, ds, dt, du, Z, gg, gh, gi, dv, dw int32
	var dx, aK, bh, gj, gk, gl, dy, dz, gm, gn, K, dA, dB, gp, dC, gq int32
	var dD, gr, gs, bi, dE, dF, aL, bj, dG, dH, aM, dI, aN, aO, aP, bk int32
	var h, i, j, k, l, n, dJ, dK, A, B, C, D, E, dL, dM, dN int32
	var dO, dP, dQ, o, p, q, r, dR, ag, ah, ai, aj, dS, dT, dU, dV int32
	var dW, dX, aQ, dY, dZ, d0, az int32
	var gt int64
	_, _ = d7, ed
	bl = 0
	d1 = m.G0
	c = d1 - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bl
	d2 = m.G1
	gt = *(*int64)(unsafe.Add(a, uint32(d2)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = gt
	if l3 == bl {
		goto D
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aR < 0 {
		goto d
	}
	if aR == 0 {
		goto D
	}
	switch l2 {
	case 0:
		goto E
	case 1:
		goto aG
	default:
	}
aH:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	aC = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = aC + 62099
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aC + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aC + 107899
	eb = m.G16
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = m.Env.PyErr_Format(m, ec, aC+107279, c)
	a = m.M
d:
	d0 = m.G1
	Fn780(m, d0+61969, 603, d0+2244)
	a = m.M
	az = 0
g:
	m.G0 = c + 80
	return az
F:
	if y != 0 {
		goto aI
	}
	dN = 606
aJ:
	dO = 0
	dP = dN
aK:
	dQ = 0
	o = dO
	p = dP
	q = dQ
	r = dQ
a:
	dR = m.G1
	Fn780(m, dR+61969, p, dR+2244)
	a = m.M
	ag = o
	ah = 0
	ai = q
	aj = r
G:
	if ag == 0 {
		goto u
	}
	dS = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dS {
		goto u
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dT
	if dT != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
u:
	if ai == 0 {
		goto v
	}
	dU = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dU {
		goto v
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dV
	if dV != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
v:
	if aj == 0 {
		goto w
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dW {
		goto w
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dX
	if dX != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
w:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if aQ == 0 {
		az = ah
		goto g
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dY {
		az = ah
		goto g
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dZ
	if dZ != 0 {
		az = ah
		goto g
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	az = ah
	goto g
aL:
	ee = m.Env.PyObject_GetAttr(m, e, bo)
	a = m.M
	y = ee
	goto F
aM:
	if R == 0 {
		goto d
	}
	bq = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bq {
		goto d
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = br
	if br != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto d
x:
	d8 = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[1])))
	d9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(d9)+72))
	if bp == 0 {
		goto aL
	}
	ea = m.T0[bp].(func(*base.Module, int32, int32) int32)(m, e, bo)
	a = m.M
	y = ea
	goto F
D:
	if l2 != 1 {
		goto aH
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	bn = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bn {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bn + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aB
	e = aB
	goto x
E:
	aT = 0
	d3 = m.G1
	d4 = Fn927(m, l3, l1+l2<<2, c+64, aT, c+60, l2, aR, d3+62099, aT)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if d4 < aT {
		goto aM
	}
	if l2 != 0 {
		e = R
		goto x
	}
	if R != 0 {
		e = R
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	aA = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aA + 62099
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aA + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aA + 107899
	d5 = m.G16
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = m.Env.PyErr_Format(m, d6, aA+107279, c+32)
	a = m.M
	goto d
aG:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)))
	bm = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bm {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bm + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aS
	goto E
aI:
	ef = m.G26
	if y == ef {
		goto H
	}
	eg = m.G14
	if y == eg {
		goto H
	}
	eh = m.G5
	if y != eh {
		goto aP
	}
H:
	ei = m.G26
	bu = base.B2i32(y == ei)
aQ:
	bv = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bv {
		goto I
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bw
	if bw != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
I:
	aD = 0
	if bu != 0 {
		bZ = aD
		b = aD
		goto J
	}
	bx = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ej = m.G11
	if bx == ej {
		goto aR
	}
	ek = m.G13
	if bx != ek {
		goto aS
	}
aR:
	by = 0
	bz = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bz {
		s = e
		aU = by
		aF = by
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bz + 1
	bA = 0
	s = e
	aU = bA
	aF = bA
K:
	bC = 0
	S = aU
	T = bC
	aV = bC
aT:
	if aF != 0 {
		goto aU
	}
	em = *(*int32)(unsafe.Add(a, uint32(s)+4))
	en = m.G11
	bD = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if em != en {
		goto aV
	}
	if bD <= S {
		goto h
	}
	eo = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(eo+S<<2)))
	bE = *(*int32)(unsafe.Add(a, uint32(aW)))
	if bE < 1073741824 {
		aY = aW
		bG = bE
		goto L
	}
	aZ = aW
M:
	U = aZ
	bL = S + 1
aW:
	if T == 0 {
		goto y
	}
	bM = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bM {
		goto y
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bN
	if bN != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
y:
	es = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[2])))
	et = *(*int32)(unsafe.Add(a, uint32(U)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(et)+72))
	if bP == 0 {
		goto aX
	}
	eu = m.T0[bP].(func(*base.Module, int32, int32) int32)(m, U, bO)
	a = m.M
	w = eu
aY:
	bQ = 610
	bR = 0
	if w != 0 {
		goto aZ
	}
	bS = 0
	h = s
	i = bS
	j = U
	k = bQ
	l = bS
	n = bR
b:
	dJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dJ {
		goto N
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dK
	if dK != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
N:
	if i == 0 {
		o = j
		p = k
		q = l
		r = n
		goto a
	}
	A = i
	B = j
	C = k
	D = l
	E = n
c:
	dL = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dL {
		o = B
		p = C
		q = D
		r = E
		goto a
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dM
	if dM != 0 {
		o = B
		p = C
		q = D
		r = E
		goto a
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	o = B
	p = C
	q = D
	r = E
	goto a
i:
	bk = 0
	h = aN
	i = bk
	j = aO
	k = aP
	l = bk
	n = bk
	goto b
aP:
	bs = 0
	bt = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	if bs <= bt {
		bu = bt
		goto aQ
	}
	aN = y
	aO = bs
	aP = 606
	goto i
O:
	h = s
	i = w
	j = U
	k = bQ
	l = 0
	n = dI
	goto b
J:
	eI = m.Env.PyObject_Size(m, e)
	a = m.M
	switch eI + 1 {
	case 0:
		o = b
		p = 612
		q = aD
		r = 0
		goto a
	case 1:
		goto P
	default:
	}
	if bZ != 0 {
		goto P
	}
	eJ = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[3])))
	b0 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if b0 <= 1073741823 {
		goto a0
	}
	f = aG
	d = aG
Q:
	b2 = 0
	L = Fn948(m, e, b2, b2)
	a = m.M
	if L != 0 {
		goto a1
	}
	o = b
	p = 614
	q = f
	r = d
	goto a
aS:
	aE = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if aE == 0 {
		dN = 609
		goto aJ
	}
	el = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(el)+112))
	if bB != 0 {
		s = aE
		aU = -1
		aF = bB
		goto K
	}
	aN = aE
	aO = 0
	aP = 609
	goto i
h:
	bJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bJ {
		goto R
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bK
	if bK != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
R:
	bZ = base.B2i32(aV == 0)
	b = T
	goto J
aU:
	bH = m.T0[aF].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if bH != 0 {
		U = bH
		bL = S
		goto aW
	}
	bI = m.Env.PyErr_Occurred(m)
	a = m.M
	if bI == 0 {
		goto h
	}
	ep = m.G15
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = Fn804(m, bI, eq)
	a = m.M
	if er != 0 {
		goto a2
	}
	aN = s
	aO = T
	aP = 609
	goto i
L:
	*(*int32)(unsafe.Add(a, uint32(aY))) = bG + 1
	aZ = aY
	goto M
aV:
	if bD <= S {
		goto h
	}
	aX = *(*int32)(unsafe.Add(a, uint32(s+16+S<<2)))
	bF = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bF {
		aZ = aX
		goto M
	}
	aY = aX
	bG = bF
	goto L
a2:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
aX:
	ev = m.Env.PyObject_GetAttr(m, U, bO)
	a = m.M
	w = ev
	goto aY
aZ:
	ew = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[4])))
	ex = m.G5
	if ak != ex {
		goto a3
	}
	ey = m.G5
	if w != ey {
		goto j
	}
	al = 1
k:
	bW = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bW {
		goto S
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bX
	if bX != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
S:
	if al != 0 {
		goto a4
	}
	bY = aV
a5:
	S = bL
	T = U
	aV = bY
	goto aT
a6:
	eH = m.Env.PyUnicode_Equal(m, w, ak)
	a = m.M
	al = base.B2i32(eH != 0)
	goto k
j:
	F = m.Env.PyObject_RichCompare(m, w, ak, int32(2))
	a = m.M
	if F == 0 {
		dI = bR
		goto O
	}
	eC = m.G26
	if F == eC {
		goto T
	}
	eD = m.G14
	if F == eD {
		goto T
	}
	eE = m.G5
	if F != eE {
		goto a7
	}
T:
	eF = m.G26
	a1 = base.B2i32(F == eF)
a8:
	bT = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bT {
		goto U
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bU
	if bU != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
U:
	bV = 0
	if a1 < bV {
		dI = bV
		goto O
	}
	al = a1
	goto k
a3:
	a0 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ez = m.G25
	if a0 == ez {
		goto j
	}
	eA = m.G27
	if a0 != eA {
		goto a9
	}
	if w != ak {
		goto j
	}
	al = 1
	goto k
a9:
	eB = m.G33
	if a0 != eB {
		goto j
	}
	if w != ak {
		goto a6
	}
	al = 1
	goto k
a7:
	eG = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	a1 = eG
	goto a8
a4:
	bY = 1
	goto a5
V:
	A = V
	B = b
	C = 615
	D = f
	E = d
	goto c
W:
	A = x
	B = b
	C = 618
	D = g
	E = d
	goto c
X:
	A = X
	B = b
	C = 619
	D = g
	E = d
	goto c
l:
	o = b
	p = aM
	q = g
	r = Q
	goto a
z:
	aM = 622
	goto l
A:
	ag = b
	ah = ds
	ai = g
	aj = Q
	goto G
B:
	ag = b
	ah = bi
	ai = 0
	aj = 0
	goto G
Y:
	bj = 622
	dG = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dG {
		aM = bj
		goto l
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dH
	if dH != 0 {
		aM = bj
		goto l
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	aM = bj
	goto l
P:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if Z != 0 {
		goto ba
	}
	gg = m.G1
	gh = m.G6
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	m.Env.PyErr_SetString(m, gi, gg+53379)
	a = m.M
	o = b
	p = 624
	q = aD
	r = 0
	goto a
a0:
	*(*int32)(unsafe.Add(a, uint32(aG))) = b0 + 1
	eK = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[3])))
	b1 = *(*int32)(unsafe.Add(a, uint32(am)))
	if !(b1 <= 1073741823) {
		f = am
		d = am
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = b1 + 1
	eL = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[3])))
	f = am
	d = eM
	goto Q
a1:
	eN = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[2])))
	eO = *(*int32)(unsafe.Add(a, uint32(L)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(eO)+72))
	if b4 == 0 {
		goto bb
	}
	eP = m.T0[b4].(func(*base.Module, int32, int32) int32)(m, L, b3)
	a = m.M
	t = eP
bc:
	aH = 0
	if t != 0 {
		goto bd
	}
	h = L
	i = aH
	j = b
	k = 614
	l = f
	n = d
	goto b
bb:
	eQ = m.Env.PyObject_GetAttr(m, L, b3)
	a = m.M
	t = eQ
	goto bc
bd:
	b5 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b5 {
		goto Z
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = b6
	if b6 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
Z:
	eR = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[5])))
	eS = m.G5
	if an != eS {
		goto be
	}
	eT = m.G5
	if t != eT {
		goto m
	}
	ao = 1
n:
	ca = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ca {
		goto aa
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cb
	if cb != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aa:
	if ao != 0 {
		goto ab
	}
	cc = 0
	V = Fn948(m, e, cc, cc)
	a = m.M
	if V != 0 {
		goto bf
	}
	o = b
	p = 615
	q = f
	r = d
	goto a
bg:
	e2 = m.Env.PyUnicode_Equal(m, t, an)
	a = m.M
	ao = base.B2i32(e2 != 0)
	goto n
m:
	b7 = 614
	G = m.Env.PyObject_RichCompare(m, t, an, int32(2))
	a = m.M
	if G != 0 {
		goto bh
	}
	A = t
	B = b
	C = b7
	D = f
	E = d
	goto c
be:
	a2 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	eU = m.G25
	if a2 == eU {
		goto m
	}
	eV = m.G27
	if a2 != eV {
		goto bi
	}
	if t != an {
		goto m
	}
	ao = 1
	goto n
bi:
	eW = m.G33
	if a2 != eW {
		goto m
	}
	if t != an {
		goto bg
	}
	ao = 1
	goto n
bh:
	eX = m.G26
	if G == eX {
		goto ac
	}
	eY = m.G14
	if G == eY {
		goto ac
	}
	eZ = m.G5
	if G != eZ {
		goto bj
	}
ac:
	e0 = m.G26
	a3 = base.B2i32(G == e0)
bk:
	b8 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b8 {
		goto ad
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = b9
	if b9 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ad:
	if 0 <= a3 {
		ao = a3
		goto n
	}
	A = t
	B = b
	C = b7
	D = f
	E = d
	goto c
bj:
	e1 = m.Env.PyObject_IsTrue(m, G)
	a = m.M
	a3 = e1
	goto bk
e:
	O = Fn948(m, e, -1, 1)
	a = m.M
	if O != 0 {
		goto bl
	}
	o = b
	p = 618
	q = g
	r = d
	goto a
ab:
	fo = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[6])))
	cz = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < cz {
		aI = a7
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = cz + 1
	fp = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[6])))
	aI = fq
bm:
	cA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cA {
		g = aI
		goto e
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cB
	if cB != 0 {
		g = aI
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = aI
	goto e
bf:
	cd = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[7])))
	a4 = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[8])))
	e4 = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	ap = m.Env.X_PyDict_GetItem_KnownHash(m, e3, a4, e4)
	a = m.M
	if ap == 0 {
		goto bn
	}
	ce = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ce {
		W = ap
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = ce + 1
	W = ap
ae:
	ch = m.Env.PyObject_IsInstance(m, V, W)
	a = m.M
	if ch != -1 {
		goto bo
	}
	h = W
	i = V
	j = b
	k = 615
	l = f
	n = d
	goto b
bn:
	cf = m.Env.PyErr_Occurred(m)
	a = m.M
	if cf == 0 {
		goto bp
	}
	e5 = m.G20
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = m.Env.PyErr_GivenExceptionMatches(m, cf, e6)
	a = m.M
	if e7 == 0 {
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bp:
	cg = Fn783(m, a4)
	a = m.M
	if cg == 0 {
		goto V
	}
	W = cg
	goto ae
bo:
	ci = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ci {
		goto af
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cj
	if cj != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
af:
	ck = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ck {
		goto ag
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cl
	if cl != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ag:
	if ch == 0 {
		g = f
		goto e
	}
	cm = 0
	aa = Fn948(m, e, cm, cm)
	a = m.M
	if aa == 0 {
		o = b
		p = 616
		q = f
		r = d
		goto a
	}
	cn = 0
	N = Fn948(m, aa, cn, cn)
	a = m.M
	if N == 0 {
		h = aa
		i = 0
		j = b
		k = 616
		l = f
		n = d
		goto b
	}
	co = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < co {
		goto ah
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cp
	if cp != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ah:
	e8 = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[2])))
	e9 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(e9)+72))
	if cr == 0 {
		goto bq
	}
	fa = m.T0[cr].(func(*base.Module, int32, int32) int32)(m, N, cq)
	a = m.M
	u = fa
br:
	if u != 0 {
		goto bs
	}
	A = N
	B = b
	C = 616
	D = f
	E = d
	goto c
bq:
	fb = m.Env.PyObject_GetAttr(m, N, cq)
	a = m.M
	u = fb
	goto br
bs:
	cs = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cs {
		goto ai
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ct
	if ct != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ai:
	fc = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[5])))
	fd = m.G5
	if aq != fd {
		goto bt
	}
	fe = m.G5
	if u != fe {
		goto o
	}
	ar = 1
p:
	cx = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cx {
		goto aj
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cy
	if cy != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aj:
	if ar != 0 {
		goto ab
	}
	g = f
	goto e
bu:
	fn = m.Env.PyUnicode_Equal(m, u, aq)
	a = m.M
	ar = base.B2i32(fn != 0)
	goto p
o:
	cu = 616
	H = m.Env.PyObject_RichCompare(m, u, aq, int32(2))
	a = m.M
	if H != 0 {
		goto bv
	}
	h = u
	i = 0
	j = b
	k = cu
	l = f
	n = d
	goto b
bt:
	a5 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ff = m.G25
	if a5 == ff {
		goto o
	}
	fg = m.G27
	if a5 != fg {
		goto bw
	}
	if u != aq {
		goto o
	}
	ar = 1
	goto p
bw:
	fh = m.G33
	if a5 != fh {
		goto o
	}
	if u != aq {
		goto bu
	}
	ar = 1
	goto p
bv:
	fi = m.G26
	if H == fi {
		goto ak
	}
	fj = m.G14
	if H == fj {
		goto ak
	}
	fk = m.G5
	if H != fk {
		goto bx
	}
ak:
	fl = m.G26
	a6 = base.B2i32(H == fl)
by:
	cv = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cv {
		goto al
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cw
	if cw != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
al:
	if 0 <= a6 {
		ar = a6
		goto p
	}
	h = u
	i = 0
	j = b
	k = cu
	l = f
	n = d
	goto b
bx:
	fm = m.Env.PyObject_IsTrue(m, H)
	a = m.M
	a6 = fm
	goto by
bl:
	fr = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[2])))
	fs = *(*int32)(unsafe.Add(a, uint32(O)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(fs)+72))
	if cD == 0 {
		goto bz
	}
	ft = m.T0[cD].(func(*base.Module, int32, int32) int32)(m, O, cC)
	a = m.M
	x = ft
bA:
	if x != 0 {
		goto bB
	}
	h = O
	i = aH
	j = b
	k = 618
	l = g
	n = d
	goto b
bz:
	fu = m.Env.PyObject_GetAttr(m, O, cC)
	a = m.M
	x = fu
	goto bA
bB:
	cE = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cE {
		goto am
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cF
	if cF != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
am:
	fv = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[5])))
	fw = m.G5
	if as != fw {
		goto bC
	}
	fx = m.G5
	if x != fx {
		goto q
	}
	at = 1
r:
	cI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cI {
		goto an
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cJ
	if cJ != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
an:
	if at != 0 {
		goto ao
	}
	X = Fn948(m, e, -1, 1)
	a = m.M
	if X != 0 {
		goto bD
	}
	o = b
	p = 619
	q = g
	r = d
	goto a
bE:
	fG = m.Env.PyUnicode_Equal(m, x, as)
	a = m.M
	at = base.B2i32(fG != 0)
	goto r
q:
	I = m.Env.PyObject_RichCompare(m, x, as, int32(2))
	a = m.M
	if I == 0 {
		goto W
	}
	fB = m.G26
	if I == fB {
		goto ap
	}
	fC = m.G14
	if I == fC {
		goto ap
	}
	fD = m.G5
	if I != fD {
		goto bF
	}
ap:
	fE = m.G26
	a9 = base.B2i32(I == fE)
bG:
	cG = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cG {
		goto aq
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cH
	if cH != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aq:
	if a9 < 0 {
		goto W
	}
	at = a9
	goto r
bC:
	a8 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	fy = m.G25
	if a8 == fy {
		goto q
	}
	fz = m.G27
	if a8 != fz {
		goto bH
	}
	if x != as {
		goto q
	}
	at = 1
	goto r
bH:
	fA = m.G33
	if a8 != fA {
		goto q
	}
	if x != as {
		goto bE
	}
	at = 1
	goto r
bF:
	fF = m.Env.PyObject_IsTrue(m, I)
	a = m.M
	a9 = fF
	goto bG
f:
	c8 = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[7])))
	be = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[9])))
	f6 = *(*int32)(unsafe.Add(a, uint32(be)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, f5, be, f6)
	a = m.M
	if ax == 0 {
		goto bI
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < c9 {
		z = ax
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = c9 + 1
	z = ax
ar:
	ga = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[10])))
	gb = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(gb)+72))
	if dd == 0 {
		goto bJ
	}
	gc = m.T0[dd].(func(*base.Module, int32, int32) int32)(m, e, dc)
	a = m.M
	ac = gc
bK:
	if ac == 0 {
		aL = z
		goto Y
	}
	ge = *(*int32)(unsafe.Add(a, uint32(z)+4))
	gf = m.G32
	if ge == gf {
		goto bL
	}
	di = c + 68
	ay = z
	ad = 0
	dj = -2147483647
bM:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = ac
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ad
	ae = Fn772(m, ay, di, dj)
	a = m.M
	if ad == 0 {
		goto C
	}
	dk = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dk {
		goto C
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dl
	if dl != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
C:
	dm = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dm {
		goto as
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dn
	if dn != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
as:
	do = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < do {
		goto at
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dp
	if dp != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
at:
	if ae == 0 {
		goto z
	}
	af = m.Env.PyNumber_Add(m, g, ae)
	a = m.M
	if af != 0 {
		goto bN
	}
	h = ae
	i = 0
	j = b
	k = 622
	l = g
	n = Q
	goto b
ao:
	f2 = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[6])))
	c5 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < c5 {
		aJ = bd
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = c5 + 1
	f3 = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[6])))
	aJ = f4
bO:
	c6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c6 {
		Q = aJ
		goto f
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c7
	if c7 != 0 {
		Q = aJ
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	Q = aJ
	goto f
bD:
	cK = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[7])))
	ba = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[8])))
	fI = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	au = m.Env.X_PyDict_GetItem_KnownHash(m, fH, ba, fI)
	a = m.M
	if au == 0 {
		goto bP
	}
	cL = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cL {
		Y = au
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = cL + 1
	Y = au
au:
	cO = m.Env.PyObject_IsInstance(m, X, Y)
	a = m.M
	if cO != -1 {
		goto bQ
	}
	h = Y
	i = X
	j = b
	k = 619
	l = g
	n = d
	goto b
bP:
	cM = m.Env.PyErr_Occurred(m)
	a = m.M
	if cM == 0 {
		goto bR
	}
	fJ = m.G20
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fL = m.Env.PyErr_GivenExceptionMatches(m, cM, fK)
	a = m.M
	if fL == 0 {
		goto X
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bR:
	cN = Fn783(m, ba)
	a = m.M
	if cN == 0 {
		goto X
	}
	Y = cN
	goto au
bQ:
	cP = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cP {
		goto av
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cQ
	if cQ != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
av:
	cR = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cR {
		goto aw
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cS
	if cS != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aw:
	if cO == 0 {
		Q = d
		goto f
	}
	ab = Fn948(m, e, -1, 1)
	a = m.M
	if ab == 0 {
		o = b
		p = 620
		q = g
		r = d
		goto a
	}
	P = Fn948(m, ab, -1, 1)
	a = m.M
	if P == 0 {
		h = ab
		i = aH
		j = b
		k = 620
		l = g
		n = d
		goto b
	}
	cT = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cT {
		goto ax
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cU
	if cU != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ax:
	fM = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[2])))
	fN = *(*int32)(unsafe.Add(a, uint32(P)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(fN)+72))
	if cW == 0 {
		goto bS
	}
	fO = m.T0[cW].(func(*base.Module, int32, int32) int32)(m, P, cV)
	a = m.M
	v = fO
bT:
	if v != 0 {
		goto bU
	}
	A = P
	B = b
	C = 620
	D = g
	E = d
	goto c
bS:
	fP = m.Env.PyObject_GetAttr(m, P, cV)
	a = m.M
	v = fP
	goto bT
bU:
	cX = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cX {
		goto ay
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cY
	if cY != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ay:
	fQ = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[5])))
	fR = m.G5
	if av != fR {
		goto bV
	}
	fS = m.G5
	if v != fS {
		goto s
	}
	aw = 1
t:
	c3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c3 {
		goto az
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c4
	if c4 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
az:
	if aw != 0 {
		goto ao
	}
	Q = d
	goto f
bW:
	f1 = m.Env.PyUnicode_Equal(m, v, av)
	a = m.M
	aw = base.B2i32(f1 != 0)
	goto t
s:
	cZ = 620
	J = m.Env.PyObject_RichCompare(m, v, av, int32(2))
	a = m.M
	if J != 0 {
		goto bX
	}
	h = v
	i = aH
	j = b
	k = cZ
	l = g
	n = d
	goto b
bV:
	bb = *(*int32)(unsafe.Add(a, uint32(v)+4))
	fT = m.G25
	if bb == fT {
		goto s
	}
	fU = m.G27
	if bb != fU {
		goto bY
	}
	if v != av {
		goto s
	}
	aw = 1
	goto t
bY:
	fV = m.G33
	if bb != fV {
		goto s
	}
	if v != av {
		goto bW
	}
	aw = 1
	goto t
bX:
	fW = m.G26
	if J == fW {
		goto aA
	}
	fX = m.G14
	if J == fX {
		goto aA
	}
	fY = m.G5
	if J != fY {
		goto bZ
	}
aA:
	fZ = m.G26
	bc = base.B2i32(J == fZ)
b0:
	c0 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < c0 {
		goto aB
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = c1
	if c1 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aB:
	c2 = 0
	if c2 <= bc {
		aw = bc
		goto t
	}
	h = v
	i = c2
	j = b
	k = cZ
	l = g
	n = d
	goto b
bZ:
	f0 = m.Env.PyObject_IsTrue(m, J)
	a = m.M
	bc = f0
	goto b0
bI:
	da = m.Env.PyErr_Occurred(m)
	a = m.M
	if da == 0 {
		goto b1
	}
	f7 = m.G20
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	f9 = m.Env.PyErr_GivenExceptionMatches(m, da, f8)
	a = m.M
	if f9 == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b1:
	db = Fn783(m, be)
	a = m.M
	if db == 0 {
		goto z
	}
	z = db
	goto ar
bJ:
	gd = m.Env.PyObject_GetAttr(m, e, dc)
	a = m.M
	ac = gd
	goto bK
bL:
	bf = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(z)+12))
	de = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < de {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = de + 1
b2:
	df = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < df {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = df + 1
b3:
	dg = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dg {
		goto aC
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dh
	if dh != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aC:
	di = c + 64
	ay = bf
	ad = bg
	dj = 2
	goto bM
bN:
	dq = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dq {
		goto aD
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dr
	if dr != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aD:
	ds = m.Env.PyNumber_Add(m, af, Q)
	a = m.M
	if ds == 0 {
		aL = af
		goto Y
	}
	dt = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dt {
		goto A
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = du
	if du != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	goto A
ba:
	dv = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dv {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = dv + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	dw = c + 68
	dx = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[11])))
	bh = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	gj = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[12])))
	if bh != gj {
		goto b5
	}
	dy = 24
b6:
	dz = *(*int32)(unsafe.Add(a, uint32(aK+dy)))
	if dz == 0 {
		goto aE
	}
	gm = m.T0[dz].(func(*base.Module, int32, int32, int32, int32) int32)(m, aK, dw, -2147483646, 0)
	a = m.M
	K = gm
b7:
	dA = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dA {
		goto aF
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dB
	if dB != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aF:
	if K != 0 {
		goto b8
	}
	dO = b
	dP = 624
	goto aK
aE:
	gn = m.Env.PyObject_VectorcallDict(m, aK, dw, int32(-2147483646), int32(0))
	a = m.M
	K = gn
	goto b7
b5:
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+85)))
	if gk&8 == 0 {
		goto aE
	}
	gl = *(*int32)(unsafe.Add(a, uint32(bh)+28))
	dy = gl
	goto b6
b8:
	gp = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[13])))
	gq = *(*int32)(unsafe.Add(a, uint32(K)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(gq)+72))
	if dD == 0 {
		goto b9
	}
	gr = m.T0[dD].(func(*base.Module, int32, int32) int32)(m, K, dC)
	a = m.M
	bi = gr
ca:
	if bi != 0 {
		goto cb
	}
	aN = K
	aO = b
	aP = 624
	goto i
b9:
	gs = m.Env.PyObject_GetAttr(m, K, dC)
	a = m.M
	bi = gs
	goto ca
cb:
	dE = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dE {
		goto B
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dF
	if dF != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto B
}
func Fn2398(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var es, b, bq, et, ao, br, aU, bs, aV, eu, ev, aW, ew, ex, ey, ez int32
	var ap, eA, eB, eC, aX, eD, eE, eF, aq, eG, eH, eI, bt, bu, eJ, eK int32
	var eL, eM, eN, ar, bv, bw, as, bx, by, bz, bA, p, eO, aY, eP, Y int32
	var bB, bC, eQ, eR, eS, bD, q, eT, bE, eU, bF, eV, eW, d, bG, aZ int32
	var bH, bI, bJ, eX, a0, eY, Z, bK, bL, eZ, e0, e1, bM, r, e2, bN int32
	var e3, bO, e4, e5, e, at, bP, bQ, bR, e6, a1, e7, aa, bS, bT, e8 int32
	var e9, fa, bU, s, fb, bV, fc, bW, fd, fe, n, bX, bY, ff, bZ, fg int32
	var b0, fh, fi, O, fj, fk, a2, a3, b1, b2, b3, b4, ab, b5, P, b6 int32
	var fl, fm, b7, E, b8, b9, ca, cb, cc, cd, ac, a4, ce, fn, a5, fo int32
	var ad, cf, cg, fp, fq, fr, ch, t, fs, ci, ft, cj, fu, fv, o, ck int32
	var cl, fw, cm, fx, cn, fy, fz, a6, co, fA, fB, fC, fD, a7, cp, a8 int32
	var cq, cr, Q, cs, fE, fF, a9, ba, ct, cu, cv, cw, ae, cx, R, cy int32
	var cz, bb, cA, cB, cC, cD, cE, cF, cG, S, cH, fG, fH, fI, bc, bd int32
	var cI, cJ, cK, cL, cM, T, cN, af, cO, c, cP, cQ, cR, cS, cT, cU int32
	var fJ, cV, fK, cW, fL, fM, j, fN, fO, fP, fQ, cX, cY, cZ, c0, c1 int32
	var c2, fR, be, fS, ag, c3, c4, fT, fU, fV, c5, u, fW, c6, fX, c7 int32
	var fY, fZ, f, c8, c9, da, db, f0, bf, f1, ah, dc, dd, f2, f3, f4 int32
	var de, v, f5, df, f6, dg, f7, f8, g, U, dh, di, f9, dj, ga, dk int32
	var gb, gc, bg, dl, gd, ge, gf, gg, bh, dm, bi, dn, do, V, gh, gi int32
	var gj, bj, bk, dp, dq, dr, ds, W, dt, ai, du, dv, k, dw, dx, dy int32
	var dz, dA, dB, gk, gl, dC, au, dD, gm, gn, gp, gq, av, dE, dF, dG int32
	var dH, gr, dI, gs, dJ, gt, gu, h, gv, gw, dK, aw, dL, gx, gy, gz int32
	var gA, ax, dM, dN, dO, dP, dQ, gB, F, dR, gC, gD, dS, dT, dU, dV int32
	var dW, bl, bm, bn, G, H, C, I, dX, dY, ay, az, aj, aA, aB, aC int32
	var dZ, d0, X, J, K, d1, d2, w, d3, bo, d4, d5, d6, d7, d8, d9 int32
	var aD, aE, aF, aG, ea, x, y, z, i, A, l, B, eb, ec, ed, ee int32
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, ef, eg, L, ak, N, aR int32
	var eh, ei, ej, ek, el, bp, al, am, em, en, D, aS, eo, ep, aT, eq int32
	var er, an int32
	var gE int64
	_, _, _, _ = ez, eC, eI, eN
	es = m.G0
	b = es - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	bq = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = et
	gE = *(*int64)(unsafe.Add(a, uint32(bq)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gE
	if l3 == 0 {
		goto z
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ao < 0 {
		goto c
	}
	if ao == 0 {
		goto z
	}
	br = l1 + l2<<2
	switch l2 {
	case 0:
		goto ax
	case 1:
		goto ay
	default:
	}
az:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ap + 76562
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ap + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ap + 107899
	eA = m.G16
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = m.Env.PyErr_Format(m, eB, ap+107279, b+16)
	a = m.M
f:
	as = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if as == 0 {
		goto m
	}
	bx = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bx {
		goto m
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = by
	if by != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
m:
	bz = m.G1
	Fn2266(m, bz+76460, 225, bz+777)
	a = m.M
	an = 0
g:
	m.G0 = b + 112
	return an
aA:
	bA = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(b)+88))
	eO = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[17])))
	aY = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[18])))
	eP = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, eO, aY, eP)
	a = m.M
	if Y == 0 {
		goto aB
	}
	bB = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bB {
		q = Y
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bB + 1
	q = Y
A:
	eT = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[19])))
	eU = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(eU)+72))
	if bF == 0 {
		goto aC
	}
	eV = m.T0[bF].(func(*base.Module, int32, int32) int32)(m, q, bE)
	a = m.M
	d = eV
aD:
	bG = 242
	if d != 0 {
		goto aE
	}
	aZ = 0
	az = aZ
	aj = q
	aA = aZ
	aB = aZ
	aC = bG
B:
	dZ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dZ {
		goto C
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = d0
	if d0 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
C:
	X = 0
	if aB == X {
		aH = az
		aI = X
		aJ = aA
		aK = X
		aL = aC
		goto D
	}
	x = az
	y = X
	z = X
	i = X
	A = aA
	l = aB
	B = aC
b:
	eb = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eb {
		goto E
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ec
	if ec != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
E:
	if i == 0 {
		goto n
	}
	ed = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ed {
		goto n
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ee
	if ee != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	aH = x
	aI = y
	aJ = A
	aK = z
	aL = B
D:
	if aH == 0 {
		L = aI
		ak = aJ
		N = aK
		aR = aL
		goto o
	}
	aM = aH
	aN = aI
	aO = aJ
	aP = aK
	aQ = aL
aF:
	ef = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ef {
		L = aN
		ak = aO
		N = aP
		aR = aQ
		goto o
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eg
	if eg != 0 {
		L = aN
		ak = aO
		N = aP
		aR = aQ
		goto o
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	L = aN
	ak = aO
	N = aP
	aR = aQ
o:
	if L == 0 {
		goto p
	}
	eh = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eh {
		goto p
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ei
	if ei != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
p:
	if N == 0 {
		goto q
	}
	ej = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ej {
		goto q
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ek
	if ek != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
q:
	el = m.G1
	Fn2266(m, el+76460, aR, el+777)
	a = m.M
	bp = 0
	if ak == bp {
		D = bp
		goto h
	}
	al = bp
	am = ak
F:
	em = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < em {
		D = al
		goto h
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = en
	if en != 0 {
		D = al
		goto h
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	D = al
h:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aS == 0 {
		goto r
	}
	eo = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eo {
		goto r
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ep
	if ep != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
r:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aT == 0 {
		an = D
		goto g
	}
	eq = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eq {
		an = D
		goto g
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = er
	if er != 0 {
		an = D
		goto g
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	an = D
	goto g
c:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ar == 0 {
		goto f
	}
	bv = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bv {
		goto f
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = bw
	if bw != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	goto f
G:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bt != 0 {
		goto aA
	}
	bu = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bu + 76562
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eK
	eL = m.G16
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = m.Env.PyErr_Format(m, eM, bu+97391, b+48)
	a = m.M
	goto c
ax:
	aX = 0
	eD = m.G1
	eE = Fn2356(m, l3, br, b+96, aX, b+88, l2, ao, eD+76562, aX)
	a = m.M
	if eE < aX {
		goto c
	}
	eF = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if eF != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aq + 76562
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aq + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aq + 107899
	eG = m.G16
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = m.Env.PyErr_Format(m, eH, aq+107279, b+64)
	a = m.M
	goto c
z:
	if l2 != 1 {
		goto az
	}
	aW = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aW + 76562
	ew = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ew
	ex = m.G16
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = m.Env.PyErr_Format(m, ey, aW+97391, b)
	a = m.M
	goto c
ay:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	bs = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bs {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bs + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aU
	aV = 0
	eu = m.G1
	ev = Fn2356(m, l3, br, b+96, aV, b+88, l2, ao, eu+76562, aV)
	a = m.M
	if ev < aV {
		goto c
	}
	goto G
i:
	ea = 0
	x = aD
	y = aE
	z = aF
	i = ea
	A = ea
	l = d
	B = aG
	goto b
H:
	aD = 0
	aE = d7
	aF = d8
	aG = d9
	goto i
I:
	d6 = 0
	d7 = d6
	d8 = d6
	d9 = 243
	goto H
J:
	d5 = 0
	aD = e
	aE = d5
	aF = d5
	aG = 244
	goto i
K:
	d4 = 0
	x = e
	y = d4
	z = d4
	i = E
	A = ac
	l = d
	B = 245
	goto b
s:
	x = e
	y = o
	z = bo
	i = E
	A = 0
	l = d
	B = 245
	goto b
a:
	d3 = m.G1
	Fn2266(m, d3+76460, w, d3+777)
	a = m.M
	al = 0
	am = c
	goto F
e:
	d1 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < d1 {
		w = K
		goto a
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = d2
	if d2 != 0 {
		w = K
		goto a
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	w = K
	goto a
L:
	c0 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c0 {
		goto M
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c1
	if c1 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
M:
	if cZ == 0 {
		goto j
	}
	c2 = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[17])))
	be = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[18])))
	fS = *(*int32)(unsafe.Add(a, uint32(be)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, fR, be, fS)
	a = m.M
	if ag == 0 {
		goto aH
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < c3 {
		u = ag
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = c3 + 1
	u = ag
N:
	fW = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[20])))
	fX = *(*int32)(unsafe.Add(a, uint32(u)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(fX)+72))
	if c7 == 0 {
		goto aI
	}
	fY = m.T0[c7].(func(*base.Module, int32, int32) int32)(m, u, c6)
	a = m.M
	f = fY
aJ:
	if f != 0 {
		goto aK
	}
	c8 = 0
	aM = u
	aN = c8
	aO = c
	aP = c8
	aQ = 249
	goto aF
t:
	cY = m.G1
	Fn2266(m, cY+76460, 242, cY+777)
	a = m.M
	D = 0
	goto h
aB:
	bC = m.Env.PyErr_Occurred(m)
	a = m.M
	if bC == 0 {
		goto aL
	}
	eQ = m.G20
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = m.Env.PyErr_GivenExceptionMatches(m, bC, eR)
	a = m.M
	if eS == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aL:
	bD = Fn2273(m, aY)
	a = m.M
	if bD == 0 {
		goto t
	}
	q = bD
	goto A
aC:
	eW = m.Env.PyObject_GetAttr(m, q, bE)
	a = m.M
	d = eW
	goto aD
aE:
	bH = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bH {
		goto O
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bI
	if bI != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
O:
	bJ = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[17])))
	a0 = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[18])))
	eY = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, eX, a0, eY)
	a = m.M
	if Z == 0 {
		goto aM
	}
	bK = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bK {
		r = Z
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bK + 1
	r = Z
P:
	e2 = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[21])))
	e3 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(e3)+72))
	if bO == 0 {
		goto aN
	}
	e4 = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, r, bN)
	a = m.M
	e = e4
aO:
	if e != 0 {
		goto aP
	}
	at = 0
	x = at
	y = at
	z = at
	i = r
	A = at
	l = d
	B = 243
	goto b
aM:
	bL = m.Env.PyErr_Occurred(m)
	a = m.M
	if bL == 0 {
		goto aQ
	}
	eZ = m.G20
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = m.Env.PyErr_GivenExceptionMatches(m, bL, e0)
	a = m.M
	if e1 == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aQ:
	bM = Fn2273(m, a0)
	a = m.M
	if bM == 0 {
		goto I
	}
	r = bM
	goto P
aN:
	e5 = m.Env.PyObject_GetAttr(m, r, bN)
	a = m.M
	e = e5
	goto aO
aP:
	bP = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bP {
		goto Q
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bQ
	if bQ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Q:
	bR = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[17])))
	a1 = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[18])))
	e7 = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, e6, a1, e7)
	a = m.M
	if aa == 0 {
		goto aR
	}
	bS = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bS {
		s = aa
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bS + 1
	s = aa
R:
	fb = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[22])))
	fc = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(fc)+72))
	if bW == 0 {
		goto aS
	}
	fd = m.T0[bW].(func(*base.Module, int32, int32) int32)(m, s, bV)
	a = m.M
	n = fd
aT:
	if n != 0 {
		goto aU
	}
	aD = e
	aE = s
	aF = 0
	aG = 244
	goto i
aR:
	bT = m.Env.PyErr_Occurred(m)
	a = m.M
	if bT == 0 {
		goto aV
	}
	e8 = m.G20
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	fa = m.Env.PyErr_GivenExceptionMatches(m, bT, e9)
	a = m.M
	if fa == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aV:
	bU = Fn2273(m, a1)
	a = m.M
	if bU == 0 {
		goto J
	}
	s = bU
	goto R
aS:
	fe = m.Env.PyObject_GetAttr(m, s, bV)
	a = m.M
	n = fe
	goto aT
aU:
	bX = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bX {
		goto S
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bY
	if bY != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
S:
	ff = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[23])))
	fg = *(*int32)(unsafe.Add(a, uint32(p)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(fg)+72))
	if b0 == 0 {
		goto aW
	}
	fh = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, p, bZ)
	a = m.M
	O = fh
aX:
	if O != 0 {
		goto aY
	}
	aD = e
	aE = 0
	aF = n
	aG = 244
	goto i
aW:
	fi = m.Env.PyObject_GetAttr(m, p, bZ)
	a = m.M
	O = fi
	goto aX
aY:
	fj = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fk = m.G32
	if fj == fk {
		goto aZ
	}
	ab = n
	b5 = b + 100
	P = 0
	b6 = -2147483646
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = P
	fl = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fm
	b7 = 0
	E = Fn2257(m, ab, b5, b6, b7)
	a = m.M
	if P == b7 {
		goto u
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b8 {
		goto u
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = b9
	if b9 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
u:
	ca = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ca {
		goto T
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cb
	if cb != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
T:
	cc = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cc {
		goto U
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cd
	if cd != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
U:
	ac = 0
	if E != 0 {
		goto a1
	}
	a4 = 0
	x = e
	y = a4
	z = a4
	i = a4
	A = ac
	l = d
	B = 244
	goto b
aZ:
	a2 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < b1 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = b1 + 1
a2:
	b2 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < b2 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = b2 + 1
a3:
	b3 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b3 {
		goto V
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b4
	if b4 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
V:
	ab = a2
	b5 = b + 96
	P = a3
	b6 = 3
	goto a0
a1:
	ce = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[17])))
	a5 = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[18])))
	fo = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, fn, a5, fo)
	a = m.M
	if ad == 0 {
		goto a4
	}
	cf = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cf {
		t = ad
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = cf + 1
	t = ad
W:
	fs = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[22])))
	ft = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(ft)+72))
	if cj == 0 {
		goto a5
	}
	fu = m.T0[cj].(func(*base.Module, int32, int32) int32)(m, t, ci)
	a = m.M
	o = fu
a6:
	if o != 0 {
		goto a7
	}
	x = e
	y = 0
	z = t
	i = E
	A = ac
	l = d
	B = 245
	goto b
a4:
	cg = m.Env.PyErr_Occurred(m)
	a = m.M
	if cg == 0 {
		goto a8
	}
	fp = m.G20
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = m.Env.PyErr_GivenExceptionMatches(m, cg, fq)
	a = m.M
	if fr == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a8:
	ch = Fn2273(m, a5)
	a = m.M
	if ch == 0 {
		goto K
	}
	t = ch
	goto W
a5:
	fv = m.Env.PyObject_GetAttr(m, t, ci)
	a = m.M
	o = fv
	goto a6
a7:
	ck = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ck {
		goto X
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cl
	if cl != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
X:
	fw = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[25])))
	fx = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(fx)+64))
	if cn == 0 {
		goto a9
	}
	fy = m.G1
	fz = m.Env.Py_EnterRecursiveCall(m, fy+14230)
	a = m.M
	if fz == 0 {
		goto ba
	}
	x = e
	y = o
	z = 0
	i = E
	A = ac
	l = d
	B = 245
	goto b
Y:
	cq = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cq {
		goto Z
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cr
	if cr != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Z:
	Q = m.Env.PyList_New(m, int32(2))
	a = m.M
	if Q != 0 {
		goto bb
	}
	x = e
	y = 0
	z = a8
	i = E
	A = ac
	l = d
	B = 243
	goto b
a9:
	a7 = 0
	cp = m.Env.PyObject_Call(m, o, cm, a7)
	a = m.M
	if cp == a7 {
		bo = a7
		goto s
	}
	a8 = cp
	goto Y
ba:
	a6 = 0
	co = m.T0[cn].(func(*base.Module, int32, int32, int32) int32)(m, o, cm, a6)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if co != 0 {
		a8 = co
		goto Y
	}
	fA = m.Env.PyErr_Occurred(m)
	a = m.M
	if fA != 0 {
		bo = a6
		goto s
	}
	fB = m.G1
	fC = m.G24
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	m.Env.PyErr_SetString(m, fD, fB+53532)
	a = m.M
	bo = a6
	goto s
bb:
	cs = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	*(*int32)(unsafe.Add(a, uint32(cs)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(cs))) = E
	fE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fF = m.G32
	if fE == fF {
		goto bc
	}
	ae = e
	cx = b + 100
	R = 0
	cy = -2147483647
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = R
	cz = 0
	bb = Fn2257(m, ae, cx, cy, cz)
	a = m.M
	if R == cz {
		goto v
	}
	cA = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cA {
		goto v
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cB
	if cB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
v:
	cC = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cC {
		goto aa
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cD
	if cD != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aa:
	cE = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cE {
		goto ab
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cF
	if cF != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ab:
	if bb != 0 {
		goto be
	}
	cG = 0
	d7 = cG
	d8 = cG
	d9 = 243
	goto H
bc:
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < ct {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = ct + 1
bf:
	cu = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cu {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = cu + 1
bg:
	cv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cv {
		goto ac
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cw
	if cw != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ac:
	ae = a9
	cx = b + 96
	R = ba
	cy = 2
	goto bd
be:
	S = m.Env.PyList_New(m, int32(1))
	a = m.M
	if S == 0 {
		cH = 0
		az = cH
		aj = bb
		aA = cH
		aB = d
		aC = bG
		goto B
	}
	fG = *(*int32)(unsafe.Add(a, uint32(S)+12))
	*(*int32)(unsafe.Add(a, uint32(fG))) = bb
	fH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fI = m.G32
	if fH == fI {
		goto bh
	}
	cM = -2147483647
	T = 0
	cN = b + 100
	af = d
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = T
	cO = 0
	c = Fn2257(m, af, cN, cM, cO)
	a = m.M
	if T == cO {
		goto w
	}
	cP = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cP {
		goto w
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cQ
	if cQ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
w:
	cR = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cR {
		goto ad
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cS
	if cS != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ad:
	cT = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cT {
		goto ae
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cU
	if cU != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ae:
	if c == 0 {
		goto t
	}
	fJ = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[26])))
	fK = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(fK)+72))
	if cW == 0 {
		goto bj
	}
	fL = m.T0[cW].(func(*base.Module, int32, int32) int32)(m, p, cV)
	a = m.M
	j = fL
bk:
	if j != 0 {
		goto bl
	}
	w = 247
	goto a
bh:
	bc = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < cI {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = cI + 1
bm:
	cJ = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < cJ {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = cJ + 1
bn:
	cK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cK {
		goto af
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cL
	if cL != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
af:
	cM = 2
	T = bd
	cN = b + 96
	af = bc
	goto bi
bj:
	fM = m.Env.PyObject_GetAttr(m, p, cV)
	a = m.M
	j = fM
	goto bk
bl:
	fN = m.G26
	if j == fN {
		goto ag
	}
	fO = m.G14
	if j == fO {
		goto ag
	}
	fP = m.G5
	if j != fP {
		goto bo
	}
ag:
	fQ = m.G26
	cZ = base.B2i32(j == fQ)
	goto L
bo:
	cX = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if 0 <= cX {
		cZ = cX
		goto L
	}
	J = j
	K = 247
	goto e
d:
	dX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dX {
		goto ah
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dY
	if dY != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ah:
	ay = 0
	if H == ay {
		aH = G
		aI = ay
		aJ = c
		aK = ay
		aL = I
		goto D
	}
	az = G
	aj = H
	aA = c
	aB = ay
	aC = I
	goto B
x:
	G = 0
	H = bl
	C = bm
	I = bn
	goto d
ai:
	bl = 0
	bm = f
	bn = 249
	goto x
j:
	gr = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[26])))
	gs = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(gs)+72))
	if dJ == 0 {
		goto bp
	}
	gt = m.T0[dJ].(func(*base.Module, int32, int32) int32)(m, p, dI)
	a = m.M
	h = gt
bq:
	if h != 0 {
		goto br
	}
	w = 250
	goto a
aH:
	c4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c4 == 0 {
		goto aj
	}
	fT = m.G20
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	fV = m.Env.PyErr_GivenExceptionMatches(m, c4, fU)
	a = m.M
	if fV != 0 {
		goto bs
	}
	w = 249
	goto a
aj:
	c5 = Fn2273(m, be)
	a = m.M
	if c5 != 0 {
		u = c5
		goto N
	}
	w = 249
	goto a
bs:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aj
aI:
	fZ = m.Env.PyObject_GetAttr(m, u, c6)
	a = m.M
	f = fZ
	goto aJ
aK:
	c9 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c9 {
		goto ak
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = da
	if da != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ak:
	db = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[17])))
	bf = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[18])))
	f1 = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, f0, bf, f1)
	a = m.M
	if ah == 0 {
		goto bt
	}
	dc = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dc {
		v = ah
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = dc + 1
	v = ah
al:
	f5 = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[27])))
	f6 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(f6)+72))
	if dg == 0 {
		goto bu
	}
	f7 = m.T0[dg].(func(*base.Module, int32, int32) int32)(m, v, df)
	a = m.M
	g = f7
bv:
	U = 249
	if g != 0 {
		goto bw
	}
	G = v
	H = 0
	C = f
	I = U
	goto d
bt:
	dd = m.Env.PyErr_Occurred(m)
	a = m.M
	if dd == 0 {
		goto bx
	}
	f2 = m.G20
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	f4 = m.Env.PyErr_GivenExceptionMatches(m, dd, f3)
	a = m.M
	if f4 == 0 {
		goto ai
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bx:
	de = Fn2273(m, bf)
	a = m.M
	if de == 0 {
		goto ai
	}
	v = de
	goto al
bu:
	f8 = m.Env.PyObject_GetAttr(m, v, df)
	a = m.M
	g = f8
	goto bv
bw:
	dh = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dh {
		goto am
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = di
	if di != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
am:
	f9 = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[28])))
	ga = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(ga)+64))
	if dk == 0 {
		goto by
	}
	gb = m.G1
	gc = m.Env.Py_EnterRecursiveCall(m, gb+14230)
	a = m.M
	if gc != 0 {
		bl = g
		bm = f
		bn = U
		goto x
	}
	bg = 0
	dl = m.T0[dk].(func(*base.Module, int32, int32, int32) int32)(m, g, dj, bg)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dl != 0 {
		bi = dl
		goto an
	}
	gd = m.Env.PyErr_Occurred(m)
	a = m.M
	if gd != 0 {
		G = bg
		H = g
		C = f
		I = U
		goto d
	}
	ge = m.G1
	gf = m.G24
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	m.Env.PyErr_SetString(m, gg, ge+53532)
	a = m.M
	G = bg
	H = g
	C = f
	I = U
	goto d
an:
	dn = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dn {
		goto ao
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = do
	if do != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ao:
	V = m.Env.PyList_New(m, int32(1))
	a = m.M
	if V != 0 {
		goto bz
	}
	G = bi
	H = 0
	C = f
	I = U
	goto d
by:
	bh = 0
	dm = m.Env.PyObject_Call(m, g, dj, bh)
	a = m.M
	if dm == bh {
		G = bh
		H = g
		C = f
		I = U
		goto d
	}
	bi = dm
	goto an
bz:
	gh = *(*int32)(unsafe.Add(a, uint32(V)+12))
	*(*int32)(unsafe.Add(a, uint32(gh))) = bi
	gi = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gj = m.G32
	if gi == gj {
		goto bA
	}
	W = 0
	dt = b + 100
	ai = f
	du = -2147483647
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = W
	dv = 0
	k = Fn2257(m, ai, dt, du, dv)
	a = m.M
	if W == dv {
		goto y
	}
	dw = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dw {
		goto y
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dx
	if dx != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
y:
	dy = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dy {
		goto ap
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dz
	if dz != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ap:
	dA = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dA {
		goto aq
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dB
	if dB != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aq:
	if k != 0 {
		goto bC
	}
	w = 249
	goto a
bA:
	bj = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dp = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < dp {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = dp + 1
bD:
	dq = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < dq {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = dq + 1
bE:
	dr = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dr {
		goto ar
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ds
	if ds != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ar:
	W = bk
	dt = b + 96
	ai = bj
	du = 2
	goto bB
bC:
	gk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gl = m.G11
	if gk != gl {
		goto bF
	}
	dC = *(*int32)(unsafe.Add(a, uint32(c)+16))
	au = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dC <= au {
		goto as
	}
	if au <= dC>>1 {
		goto as
	}
	dD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dD {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = dD + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = au + 1
	gm = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(gm+au<<2))) = k
k:
	dG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dG {
		goto j
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dH
	if dH != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto j
bF:
	gp = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	av = m.Env.PyObject_VectorcallMethod(m, gq, b+96, int32(-2147483646), int32(0))
	a = m.M
	if av != 0 {
		goto bH
	}
	J = k
	K = 248
	goto e
as:
	gn = m.Env.PyList_Append(m, c, k)
	a = m.M
	if 0 <= gn {
		goto k
	}
	J = k
	K = 248
	goto e
bH:
	dE = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dE {
		goto k
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dF
	if dF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	goto k
bp:
	gu = m.Env.PyObject_GetAttr(m, p, dI)
	a = m.M
	h = gu
	goto bq
br:
	gv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gw = m.G11
	if gv != gw {
		goto bI
	}
	dK = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dK <= aw {
		goto at
	}
	if aw <= dK>>1 {
		goto at
	}
	dL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dL {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = dL + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aw + 1
	gx = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(gx+aw<<2))) = h
l:
	dO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dO {
		goto au
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dP
	if dP != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
au:
	dQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dQ {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dQ + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	gB = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[30])))
	if F == 0 {
		goto bL
	}
	dR = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dR {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = dR + 1
bM:
	gC = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[31])))
	dS = m.Env.PyObject_VectorcallMethod(m, gD, b+96, int32(-2147483647), F)
	a = m.M
	dT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dT {
		goto av
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dU
	if dU != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
av:
	dV = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dV {
		goto aw
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dW
	if dW != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aw:
	if dS != 0 {
		al = dS
		am = c
		goto F
	}
	w = 251
	goto a
bI:
	gz = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	ax = m.Env.PyObject_VectorcallMethod(m, gA, b+96, int32(-2147483646), int32(0))
	a = m.M
	if ax != 0 {
		goto bN
	}
	J = h
	K = 250
	goto e
at:
	gy = m.Env.PyList_Append(m, c, h)
	a = m.M
	if 0 <= gy {
		goto l
	}
	J = h
	K = 250
	goto e
bN:
	dM = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dM {
		goto l
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dN
	if dN != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	goto l
bL:
	bl = 0
	bm = c
	bn = 251
	goto x
}
func Fn2417(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bP, fu, b, bQ, aq, bR, a4, bS, a5, bT, a6, bU, a7, fv, fw, a8 int32
	var bV, a9, bW, ba, bX, ar, fx, fy, fz, bb, fA, fB, bY, bZ, bc, bd int32
	var fC, be, bf, K, L, fD, fE, fF, fG, b0, fH, N, b1, z, fI, fJ int32
	var b2, c, b3, b4, b5, fK, fL, fM, T, fN, fO, b6, b7, A, b8, fP int32
	var fQ, fR, b9, ca, cb, fS, fT, cc, fU, fV, fW, f, cd, fX, ce, fY int32
	var cf, fZ, f0, O, U, f1, f2, as, cg, ch, ci, cj, ck, cl, cm, cn int32
	var f3, co, f4, cp, f5, f6, P, cq, cr, f7, e, cs, f8, f9, ga, ct int32
	var cu, gb, cv, gc, cw, gd, ge, g, bg, at, cx, gf, gg, cy, cz, cA int32
	var au, gh, cB, gi, bh, av, aw, ax, cC, ay, j, V, cD, cE, h, q int32
	var i, gj, gk, cF, gl, bi, cG, bj, cH, bk, cI, bl, cJ, cK, gm, gn int32
	var gp, bm, cL, cM, cN, cO, cP, cQ, cR, gq, gr, gs, cS, cT, d, az int32
	var cU, gt, gu, cV, cW, aA, cX, gv, cY, bn, cZ, c0, W, gw, gx, gy int32
	var gz, bo, c1, c2, gA, gB, gC, aB, c3, bp, c4, c5, c6, bq, X, Y int32
	var c7, c8, k, c9, da, db, gD, br, B, Z, dc, gE, gF, dd, de, df int32
	var dg, dh, r, s, di, dj, dk, dl, dm, gG, bs, gH, aa, dn, do, gI int32
	var gJ, gK, dp, t, gL, dq, gM, dr, gN, gO, u, bt, ds, dt, gP, gQ int32
	var bu, bv, du, dv, dw, dx, ab, dy, Q, dz, dA, l, dB, dC, dD, dE int32
	var aC, dF, dG, gR, gS, v, dH, bw, dI, dJ, dK, dL, gT, bx, gU, ac int32
	var dM, dN, gV, gW, gX, dO, w, gY, dP, gZ, dQ, g0, g1, x, dR, dS int32
	var g2, g3, by, bz, dT, dU, dV, dW, R, dX, ad, dY, dZ, S, d0, d1 int32
	var d2, d3, d4, d5, g4, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg int32
	var eh, ei, ej, ek, el, aD, ae, af, ag, ah, ai, em, en, eo, ep, g5 int32
	var eq, er, g6, g7, g8, es, aE, aF, aG, aH, aI, aJ, aK, aj, et, eu int32
	var ev, ew, ex, ey, ez, eA, eB, aL, eC, eD, eE, eF, ak, eG, eH, eI int32
	var eJ, eK, eL, eM, bA, bB, bC, bD, bE, bF, eN, eO, eP, eQ, eR, eS int32
	var eT, eU, eV, eW, eX, aM, bG, bH, bI, aN, bJ, bK, bL, bM, bN, bO int32
	var eY, eZ, aO, aP, aQ, aR, aS, aT, aU, aV, aW, e0, e1, C, D, E int32
	var F, G, H, I, J, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc int32
	var fd, n, o, p, fe, al, am, y, ff, fg, aX, fh, fi, aY, fj, fk int32
	var aZ, fl, fm, an, a0, g9, ha, hb, a1, fn, fo, a2, fp, fq, a3, fr int32
	var fs, ft, ao, ap int32
	var hc, hd int64
	_, _, _, _, _ = fz, gz, gC, g8, hb
	bP = 0
	fu = m.G0
	b = fu - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 0
	bQ = m.G1
	hc = *(*int64)(unsafe.Add(a, uint32(bQ)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(bQ)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = hd
	if l3 == bP {
		goto J
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aq < 0 {
		goto e
	}
	if aq == 0 {
		goto J
	}
	bR = l1 + l2<<2
	switch l2 {
	case 0:
		goto aC
	case 1:
		goto K
	case 2:
		goto L
	case 3:
		goto aD
	default:
	}
aE:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 3
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ar + 65493
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ar + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ar + 29282
	fx = m.G16
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	fz = m.Env.PyErr_Format(m, fy, ar+107279, b+48)
	a = m.M
f:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if a2 == 0 {
		goto l
	}
	fp = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fp {
		goto l
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fq
	if fq != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
l:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if a3 == 0 {
		goto m
	}
	fr = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fr {
		goto m
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fs
	if fs != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
m:
	ft = m.G1
	Fn2266(m, ft+65405, 444, ft+777)
	a = m.M
	ao = 0
	ap = b
g:
	m.G0 = ap + 144
	return ao
e:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if a1 == 0 {
		goto f
	}
	fn = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fn {
		goto f
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fo
	if fo != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 3
	a0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a0 + 65493
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a0 + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a0 + 29282
	g9 = m.G16
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	hb = m.Env.PyErr_Format(m, ha, a0+107279, b+80)
	a = m.M
	goto e
aF:
	an = L + 2
	goto b
aG:
	an = L + 3
	goto b
aH:
	an = l2 + bd
	goto b
h:
	fH = *(*int32)(unsafe.Add(a, uint32(b)+132))
	N = *(*int32)(unsafe.Add(a, uint32(b)+128))
	b1 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b1 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = b1 + 1
aI:
	z = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fH
	fI = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = N
	b2 = 0
	c = m.Env.PyObject_VectorcallMethod(m, fJ, b+112, int32(-2147483646), b2)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b3 {
		goto M
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b4
	if b4 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
M:
	if c != 0 {
		goto aJ
	}
	n = b2
	o = b
	p = 446
a:
	fe = m.G1
	Fn2266(m, fe+65405, p, fe+777)
	a = m.M
	al = 0
	am = n
	y = o
aK:
	if am == 0 {
		goto n
	}
	ff = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ff {
		goto n
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = fg
	if fg != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
n:
	aX = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if aX == 0 {
		goto o
	}
	fh = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fh {
		goto o
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fi
	if fi != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
o:
	aY = *(*int32)(unsafe.Add(a, uint32(y)+132))
	if aY == 0 {
		goto p
	}
	fj = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fj {
		goto p
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fk
	if fk != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
p:
	aZ = *(*int32)(unsafe.Add(a, uint32(y)+136))
	if aZ == 0 {
		ao = al
		ap = y
		goto g
	}
	fl = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fl {
		ao = al
		ap = y
		goto g
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fm
	if fm != 0 {
		ao = al
		ap = y
		goto g
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	ao = al
	ap = y
	goto g
N:
	bY = 3
	bZ = l2 & bY
	if bZ == bY {
		bf = l2
		goto aL
	}
	bc = b + 128 + l2<<2
	bd = 0
aM:
	fC = *(*int32)(unsafe.Add(a, uint32(bc)))
	if fC == 0 {
		goto aH
	}
	be = bd + 1
	if bZ^be != 3 {
		bc = bc + 4
		bd = be
		goto aM
	}
	bf = l2 + be
aL:
	if uint32(l2) < 3 {
		goto h
	}
	K = b + 128 + bf<<2
	L = bf
aN:
	fD = *(*int32)(unsafe.Add(a, uint32(K)))
	if fD == 0 {
		an = L
		goto b
	}
	fE = *(*int32)(unsafe.Add(a, uint32(K+4)))
	if fE != 0 {
		goto aO
	}
	an = L + 1
	goto b
aC:
	bb = 0
	fA = m.G1
	fB = Fn2356(m, l3, bR, b+112, bb, b+128, l2, aq, fA+65493, bb)
	a = m.M
	if fB < bb {
		goto e
	}
	goto N
J:
	if l2 != 3 {
		goto aE
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bV = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < bV {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = bV + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < bW {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = bW + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < bX {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = bX + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ba
	goto h
K:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bU = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < bU {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = bU + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a6
	a7 = 0
	fv = m.G1
	fw = Fn2356(m, l3, bR, b+112, a7, b+128, l2, aq, fv+65493, a7)
	a = m.M
	if fw < a7 {
		goto e
	}
	if 2 < uint32(l2) {
		goto h
	}
	goto N
L:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bT {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bT + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a5
	goto K
aD:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < bS {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = bS + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a4
	goto L
aO:
	fF = *(*int32)(unsafe.Add(a, uint32(K+8)))
	if fF == 0 {
		goto aF
	}
	fG = *(*int32)(unsafe.Add(a, uint32(K+12)))
	if fG == 0 {
		goto aG
	}
	b0 = L + 4
	if b0 != 3 {
		K = K + 16
		L = b0
		goto aN
	}
	goto h
aJ:
	b5 = 0
	fK = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[35])))
	fM = m.Env.PyObject_SetItem(m, z, fL, c)
	a = m.M
	if b5 <= fM {
		goto aV
	}
	bC = b5
	bD = c
	bE = 0
	bF = 446
O:
	eN = 0
	eO = bC
	eP = bD
	eQ = bE
	eR = bF
aW:
	eS = eN
	eT = eO
	eU = eP
	eV = eQ
	eW = eR
	eX = 0
aX:
	aM = 0
	bG = eS
	bH = aM
	bI = eT
	aN = eU
	bJ = eV
	bK = aM
	bL = eW
	bM = aM
	bN = aM
	bO = eX
aY:
	eY = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eY {
		goto P
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eZ
	if eZ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
P:
	if bJ == 0 {
		C = bG
		D = bH
		E = bI
		F = bK
		G = bL
		H = bM
		I = bN
		J = bO
		goto q
	}
	aO = bG
	aP = bH
	aQ = bI
	aR = bJ
	aS = bK
	aT = bL
	aU = bM
	aV = bN
	aW = bO
aZ:
	e0 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < e0 {
		C = aO
		D = aP
		E = aQ
		F = aS
		G = aT
		H = aU
		I = aV
		J = aW
		goto q
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = e1
	if e1 != 0 {
		C = aO
		D = aP
		E = aQ
		F = aS
		G = aT
		H = aU
		I = aV
		J = aW
		goto q
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	C = aO
	D = aP
	E = aQ
	F = aS
	G = aT
	H = aU
	I = aV
	J = aW
q:
	if C == 0 {
		goto r
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < e2 {
		goto r
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = e3
	if e3 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
r:
	if J == 0 {
		goto s
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < e4 {
		goto s
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = e5
	if e5 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
s:
	if F == 0 {
		goto t
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < e6 {
		goto t
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = e7
	if e7 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
t:
	if H == 0 {
		goto u
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < e8 {
		goto u
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = e9
	if e9 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
u:
	if I == 0 {
		goto v
	}
	fa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fa {
		goto v
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fb
	if fb != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
v:
	if D == 0 {
		n = E
		o = b
		p = G
		goto a
	}
	fc = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fc {
		n = E
		o = b
		p = G
		goto a
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fd
	if fd != 0 {
		n = E
		o = b
		p = G
		goto a
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	n = E
	o = b
	p = G
	goto a
aV:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = T + 1
	if T == 1073741823 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	fN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fO = m.G33
	if fN != fO {
		goto a0
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b6 {
		A = c
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b6 + 1
	A = c
Q:
	b8 = 0
	fP = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[36])))
	fR = m.Env.PyObject_SetItem(m, z, fQ, A)
	a = m.M
	if b8 <= fR {
		goto a1
	}
	bC = c
	bD = A
	bE = b8
	bF = 447
	goto O
a0:
	b7 = m.Env.PyObject_Str(m, c)
	a = m.M
	if b7 != 0 {
		A = b7
		goto Q
	}
	n = c
	o = b
	p = 447
	goto a
a1:
	b9 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b9 {
		goto R
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ca
	if ca != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
R:
	cb = *(*int32)(unsafe.Add(a, uint32(z)+4))
	fS = m.G9
	fT = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[37])))
	if cb == fS {
		goto a2
	}
	fU = m.G10
	if cb != fU {
		goto a3
	}
a2:
	fV = Fn2392(m, z, cc)
	a = m.M
	f = fV
a4:
	if f == 0 {
		goto S
	}
	cd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cd {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cd + 1
a5:
	fX = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[38])))
	fY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(fY)+72))
	if cf == 0 {
		goto a6
	}
	fZ = m.T0[cf].(func(*base.Module, int32, int32) int32)(m, c, ce)
	a = m.M
	O = fZ
a7:
	if O != 0 {
		goto a8
	}
	U = 0
	aO = f
	aP = U
	aQ = c
	aR = f
	aS = U
	aT = 448
	aU = U
	aV = U
	aW = U
	goto aZ
a3:
	fW = m.Env.PyObject_GetItem(m, z, cc)
	a = m.M
	f = fW
	goto a4
S:
	n = c
	o = b
	p = 448
	goto a
a6:
	f0 = m.Env.PyObject_GetAttr(m, c, ce)
	a = m.M
	O = f0
	goto a7
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = O
	f1 = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f
	as = m.Env.PyObject_VectorcallMethod(m, f2, b+112, int32(-2147483646), int32(0))
	a = m.M
	cg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cg {
		goto T
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ch
	if ch != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
T:
	ci = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ci {
		goto U
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cj
	if cj != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
U:
	ck = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ck {
		goto V
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cl
	if cl != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
V:
	if as == 0 {
		goto S
	}
	cm = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cm {
		goto W
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cn
	if cn != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
W:
	f3 = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[40])))
	f4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(f4)+72))
	if cp == 0 {
		goto a9
	}
	f5 = m.T0[cp].(func(*base.Module, int32, int32) int32)(m, c, co)
	a = m.M
	P = f5
ba:
	if P != 0 {
		goto bb
	}
	n = c
	o = b
	p = 449
	goto a
a9:
	f6 = m.Env.PyObject_GetAttr(m, c, co)
	a = m.M
	P = f6
	goto ba
bb:
	cq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cq {
		goto X
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cr
	if cr != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
X:
	f7 = m.G5
	e = m.Env.PyDict_New(m)
	a = m.M
	if P != f7 {
		goto bc
	}
	if e != 0 {
		goto bd
	}
	n = c
	o = b
	p = 450
	goto a
x:
	bC = c
	bD = e
	bE = bA
	bF = bB
	goto O
Y:
	if ak == 0 {
		goto y
	}
	eL = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < eL {
		goto y
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = eM
	if eM != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
y:
	bG = eE
	bH = eF
	bI = c
	aN = e
	bJ = eG
	bK = eH
	bL = eI
	bM = eJ
	bN = eK
	bO = j
	goto aY
Z:
	eC = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eC {
		goto aa
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eD
	if eD != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aa:
	eE = eu
	eF = ev
	ak = ex
	eG = ey
	eH = ez
	eI = eA
	eJ = eB
	eK = ew
	goto Y
z:
	aj = 0
	et = 455
	if i == aj {
		eE = aH
		eF = aj
		ak = h
		eG = aI
		eH = aJ
		eI = et
		eJ = aK
		eK = aj
		goto Y
	}
	eu = aH
	ev = aj
	ew = aj
	ex = h
	ey = aI
	ez = aJ
	eA = et
	eB = aK
	aL = i
	goto Z
i:
	aH = aE
	aI = 0
	aJ = aF
	aK = aG
	goto z
ab:
	eo = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eo {
		goto ac
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ep
	if ep != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ac:
	g5 = Fn2359(m)
	a = m.M
	if g5 != 0 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = en
	eq = m.G1
	if B != 0 {
		goto bf
	}
	er = 29282
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = eq + er
	g6 = m.G34
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	g8 = m.Env.PyErr_Format(m, g7, eq+56102, b+32)
	a = m.M
be:
	es = 0
	aH = es
	aI = B
	aJ = 0
	aK = es
	goto z
c:
	em = 0
	eu = ae
	ev = af
	ew = ag
	ex = s
	ey = ah
	ez = em
	eA = ai
	eB = em
	aL = r
	goto Z
ad:
	aD = 0
	ae = aD
	af = aD
	ag = aD
	ah = aD
	ai = 453
	goto c
ae:
	ae = ei
	af = 0
	ag = ej
	ah = ek
	ai = el
	goto c
af:
	ei = ef
	ej = eg
	ek = 0
	el = eh
	goto ae
ag:
	ee = 0
	ei = ee
	ej = aC
	ek = ee
	el = bt
	goto ae
ah:
	ef = v
	eg = aC
	eh = 454
	goto af
d:
	ea = m.G5
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < eb {
		ed = ea
		goto bh
	}
	ec = m.G5
	*(*int32)(unsafe.Add(a, uint32(ec))) = eb + 1
	ed = ec
bh:
	al = ed
	am = c
	y = b
	goto aK
ai:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto d
bc:
	if e != 0 {
		goto bi
	}
	n = c
	o = b
	p = 453
	goto a
bd:
	cs = 0
	f8 = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[40])))
	ga = m.Env.PyObject_SetItem(m, z, f9, e)
	a = m.M
	if !(cs <= ga) {
		bA = cs
		bB = 450
		goto x
	}
	ct = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ct {
		goto d
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cu
	if cu == 0 {
		goto ai
	}
	goto d
bi:
	gb = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[40])))
	gc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(gc)+72))
	if cw == 0 {
		goto bj
	}
	gd = m.T0[cw].(func(*base.Module, int32, int32) int32)(m, c, cv)
	a = m.M
	g = gd
bk:
	bg = 455
	at = 0
	if g == at {
		bA = at
		bB = bg
		goto x
	}
	cx = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gf = m.G11
	if cx == gf {
		goto bl
	}
	gg = m.G13
	if cx != gg {
		goto bm
	}
bl:
	cy = *(*int32)(unsafe.Add(a, uint32(g)))
	if cy <= 1073741823 {
		goto bn
	}
	ay = 0
	j = g
	V = 0
A:
	cD = b + 116
	cE = 0
	h = cE
	q = ay
	i = cE
B:
	if V != 0 {
		goto bo
	}
	gj = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gk = m.G11
	cF = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if gj != gk {
		goto bp
	}
	if cF <= q {
		goto j
	}
	gl = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(gl+q<<2)))
	cG = *(*int32)(unsafe.Add(a, uint32(bi)))
	if cG < 1073741824 {
		bk = bi
		cI = cG
		goto aj
	}
	bl = bi
ak:
	d = bl
	az = q + 1
bq:
	cU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gt = m.G13
	if cU == gt {
		goto br
	}
	gu = m.G11
	if cU != gu {
		goto bs
	}
	cV = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cV != 2 {
		W = cV
		goto al
	}
	cW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(cW)))
	cX = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cX {
		cY = cW
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = cX + 1
	gv = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cY = gv
bt:
	bn = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(bn)))
	if cZ <= 1073741823 {
		c5 = cZ
		c6 = aA
		bq = bn
		goto am
	}
	X = aA
	Y = bn
an:
	c7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c7 {
		r = X
		s = Y
		goto k
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c8
	if c8 == 0 {
		df = d
		dg = X
		dh = Y
		goto ao
	}
	r = X
	s = Y
k:
	if i == 0 {
		goto C
	}
	di = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < di {
		goto C
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dj
	if dj != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	if h == 0 {
		goto D
	}
	dk = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dk {
		goto D
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dl
	if dl != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	dm = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[17])))
	bs = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[41])))
	gH = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, gG, bs, gH)
	a = m.M
	if aa == 0 {
		goto bu
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dn {
		t = aa
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = dn + 1
	t = aa
ap:
	gL = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[42])))
	gM = *(*int32)(unsafe.Add(a, uint32(t)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(gM)+72))
	if dr == 0 {
		goto bv
	}
	gN = m.T0[dr].(func(*base.Module, int32, int32) int32)(m, t, dq)
	a = m.M
	u = gN
bw:
	bt = 453
	if u != 0 {
		goto bx
	}
	ef = 0
	eg = t
	eh = bt
	goto af
bj:
	ge = m.Env.PyObject_GetAttr(m, c, cv)
	a = m.M
	g = ge
	goto bk
aq:
	if 1073741823 < bh {
		ay = av
		j = aw
		V = ax
		goto A
	}
	cC = bh + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cC
	if cC != 0 {
		ay = av
		j = aw
		V = ax
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	ay = av
	j = aw
	V = ax
	goto A
bm:
	au = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if au != 0 {
		goto by
	}
	eN = g
	eO = c
	eP = e
	eQ = at
	eR = bg
	goto aW
bn:
	cz = cy + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = cz
	cA = 0
	bh = cz
	av = cA
	aw = g
	ax = cA
	goto aq
by:
	gh = *(*int32)(unsafe.Add(a, uint32(au)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(gh)+112))
	if cB == 0 {
		eS = g
		eT = c
		eU = e
		eV = at
		eW = bg
		eX = au
		goto aX
	}
	gi = *(*int32)(unsafe.Add(a, uint32(g)))
	bh = gi
	av = -1
	aw = au
	ax = cB
	goto aq
j:
	cL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cL {
		goto ar
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cM
	if cM != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ar:
	if i == 0 {
		goto E
	}
	cN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cN {
		goto E
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cO
	if cO != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	if h == 0 {
		goto F
	}
	cP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cP {
		goto F
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cQ
	if cQ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	cR = 0
	gq = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[40])))
	gs = m.Env.PyObject_SetItem(m, z, gr, e)
	a = m.M
	if cR <= gs {
		goto bz
	}
	bA = cR
	bB = 453
	goto x
bo:
	cJ = m.T0[V].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if cJ != 0 {
		d = cJ
		az = q
		goto bq
	}
	cK = m.Env.PyErr_Occurred(m)
	a = m.M
	if cK == 0 {
		goto j
	}
	gm = m.G15
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	gp = Fn2288(m, cK, gn)
	a = m.M
	if gp != 0 {
		goto bA
	}
	bm = 0
	aE = bm
	aF = bm
	aG = bm
	goto i
aj:
	*(*int32)(unsafe.Add(a, uint32(bk))) = cI + 1
	bl = bk
	goto ak
bp:
	if cF <= q {
		goto j
	}
	bj = *(*int32)(unsafe.Add(a, uint32(j+16+q<<2)))
	cH = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < cH {
		bl = bj
		goto ak
	}
	bk = bj
	cI = cH
	goto aj
bA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
bz:
	cS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cS {
		goto d
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cT
	if cT != 0 {
		goto d
	}
	goto ai
ao:
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
	r = dg
	s = dh
	goto k
bB:
	da = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < da {
		goto as
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = db
	if db != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
as:
	gD = *(*int32)(unsafe.Add(a, uint32(k)+4))
	br = *(*int32)(unsafe.Add(a, uint32(gD)+112))
	B = m.T0[br].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if B != 0 {
		goto bC
	}
	en = 0
	goto ab
at:
	c9 = 0
	aE = d
	aF = c9
	aG = c9
	goto i
bs:
	k = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if k != 0 {
		goto bB
	}
	goto at
am:
	*(*int32)(unsafe.Add(a, uint32(bq))) = c5 + 1
	X = c6
	Y = bq
	goto an
bD:
	aB = *(*int32)(unsafe.Add(a, uint32(d)+16))
	c3 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < c3 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = c3 + 1
bE:
	bp = *(*int32)(unsafe.Add(a, uint32(d)+20))
	c4 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741824 <= c4 {
		X = aB
		Y = bp
		goto an
	}
	c5 = c4
	c6 = aB
	bq = bp
	goto am
al:
	if W < 3 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	gw = m.G1
	gx = m.G34
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	gz = m.Env.PyErr_Format(m, gy, gw+107363, b)
	a = m.M
	goto at
br:
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if c0 == 2 {
		goto bD
	}
	W = c0
	goto al
bF:
	bo = 0
	if !(bo <= W) {
		aE = d
		aF = bo
		aG = 0
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = W
	c1 = m.G1
	if W != 0 {
		goto bG
	}
	c2 = 29282
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c1 + c2
	gA = m.G34
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	gC = m.Env.PyErr_Format(m, gB, c1+56102, b+16)
	a = m.M
	aE = d
	aF = bo
	aG = 0
	goto i
bG:
	c2 = 107899
	goto bH
bC:
	Z = m.T0[br].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if Z == 0 {
		en = 1
		goto ab
	}
	dc = 0
	gE = m.T0[br].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	gF = Fn2357(m, gE)
	a = m.M
	if gF < dc {
		aH = dc
		aI = B
		aJ = Z
		aK = k
		goto z
	}
	dd = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dd {
		r = B
		s = Z
		goto k
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = de
	if de != 0 {
		r = B
		s = Z
		goto k
	}
	df = k
	dg = B
	dh = Z
	goto ao
bu:
	do = m.Env.PyErr_Occurred(m)
	a = m.M
	if do == 0 {
		goto bI
	}
	gI = m.G20
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	gK = m.Env.PyErr_GivenExceptionMatches(m, do, gJ)
	a = m.M
	if gK == 0 {
		goto ad
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bI:
	dp = Fn2273(m, bs)
	a = m.M
	if dp == 0 {
		goto ad
	}
	t = dp
	goto ap
bv:
	gO = m.Env.PyObject_GetAttr(m, t, dq)
	a = m.M
	u = gO
	goto bw
bx:
	ds = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ds {
		goto au
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dt
	if dt != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
au:
	gP = *(*int32)(unsafe.Add(a, uint32(u)+4))
	gQ = m.G32
	if gP == gQ {
		goto bJ
	}
	ab = u
	dy = -2147483647
	Q = 0
	dz = cD
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Q
	dA = 0
	l = Fn2257(m, ab, dz, dy, dA)
	a = m.M
	if Q == dA {
		goto G
	}
	dB = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dB {
		goto G
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dC
	if dC != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
G:
	dD = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dD {
		goto av
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dE
	if dE != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
av:
	aC = 0
	if l == aC {
		goto ag
	}
	dF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dF {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = dF + 1
bL:
	dG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dG
	gR = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l
	v = m.Env.PyObject_VectorcallMethod(m, gS, b+112, int32(-2147483647), dG)
	a = m.M
	dH = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dH {
		goto H
	}
	bw = dH + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bw
	if bw != 0 {
		dJ = bw
		goto bM
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	dI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dI {
		goto H
	}
	dJ = dI
bM:
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dK
	if dK != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
H:
	if v == 0 {
		goto ag
	}
	dL = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[17])))
	bx = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[41])))
	gU = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, gT, bx, gU)
	a = m.M
	if ac == 0 {
		goto bN
	}
	dM = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dM {
		w = ac
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = dM + 1
	w = ac
aw:
	gY = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[42])))
	gZ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(gZ)+72))
	if dQ == 0 {
		goto bO
	}
	g0 = m.T0[dQ].(func(*base.Module, int32, int32) int32)(m, w, dP)
	a = m.M
	x = g0
bP:
	if x != 0 {
		goto bQ
	}
	ae = v
	af = w
	ag = aC
	ah = 0
	ai = 454
	goto c
bJ:
	bu = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(u)+12))
	du = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < du {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = du + 1
bR:
	dv = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < dv {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = dv + 1
bS:
	dw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dw {
		goto ax
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dx
	if dx != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ax:
	ab = bu
	dy = 2
	Q = bv
	dz = b + 112
	goto bK
bN:
	dN = m.Env.PyErr_Occurred(m)
	a = m.M
	if dN == 0 {
		goto bT
	}
	gV = m.G20
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	gX = m.Env.PyErr_GivenExceptionMatches(m, dN, gW)
	a = m.M
	if gX == 0 {
		goto ah
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bT:
	dO = Fn2273(m, bx)
	a = m.M
	if dO == 0 {
		goto ah
	}
	w = dO
	goto aw
bO:
	g1 = m.Env.PyObject_GetAttr(m, w, dP)
	a = m.M
	x = g1
	goto bP
bQ:
	dR = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dR {
		goto ay
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dS
	if dS != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ay:
	g2 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	g3 = m.G32
	if g2 == g3 {
		goto bU
	}
	R = 0
	dX = -2147483647
	ad = x
	dY = cD
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = R
	dZ = 0
	S = Fn2257(m, ad, dY, dX, dZ)
	a = m.M
	if R == dZ {
		goto I
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < d0 {
		goto I
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = d1
	if d1 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
I:
	d2 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < d2 {
		goto az
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = d3
	if d3 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
az:
	d4 = 0
	if S != 0 {
		goto bW
	}
	d5 = 0
	ae = v
	af = d4
	ag = d5
	ah = d5
	ai = 454
	goto c
bU:
	by = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(x)+12))
	dT = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < dT {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = dT + 1
bX:
	dU = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < dU {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = dU + 1
bY:
	dV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dV {
		goto aA
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dW
	if dW != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aA:
	R = bz
	dX = 2
	ad = by
	dY = b + 112
	goto bV
bW:
	g4 = m.Env.PyDict_SetItem(m, e, v, S)
	a = m.M
	if g4 != 0 {
		ae = v
		af = d4
		ag = 0
		ah = S
		ai = bt
		goto c
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < d6 {
		goto aB
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = d7
	if d7 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aB:
	d8 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < d8 {
		h = s
		q = az
		i = r
		goto B
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = d9
	if d9 != 0 {
		h = s
		q = az
		i = r
		goto B
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	h = s
	q = az
	i = r
	goto B
bf:
	er = 107899
	goto bg
}
func Fn2783(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fF, b, bj, fG, bk, bl, b6, bm, b7, bn, b8, bo, b9, bp, fH, fI int32
	var ca, fJ, aO, cb, aP, cc, fK, cd, fL, ce, aQ, fM, bq, fN, br, aR int32
	var cf, cg, aS, ch, bs, bt, bu, ci, bv, cj, fO, aT, ck, bw, fP, cl int32
	var fQ, cm, az, fR, cn, co, fS, fT, fU, p, B, ac, q, g, cp, bx int32
	var cq, cr, cs, fV, by, ct, fW, fX, aA, cu, fY, C, cv, fZ, f0, l int32
	var cw, cx, cy, cz, cA, bz, cB, f1, f2, cC, cD, cE, cF, cG, aU, cH int32
	var f3, cI, f4, bA, aV, aW, aX, cJ, aY, e, aB, cK, cL, ad, ae, c int32
	var af, h, D, i, f5, f6, cM, f7, bB, cN, bC, cO, cP, bD, bE, cQ int32
	var cR, f8, f9, ga, cS, cT, cU, cV, gb, gc, ag, cW, cX, cY, cZ, c0 int32
	var c1, gd, ge, c2, c3, c4, f, E, c5, gf, gg, c6, c7, aZ, c8, gh int32
	var c9, bF, da, db, aC, gi, gj, gk, gl, dc, dd, de, gm, gn, gp, a0 int32
	var df, bG, dg, dh, di, bH, aD, aE, dj, dk, n, dl, dm, gq, bI, F int32
	var aF, gr, gs, dn, do, dp, dq, dr, d, j, ds, dt, du, dv, dw, dx int32
	var gt, gu, G, dy, dz, dA, dB, gv, gw, ah, dC, dD, dE, dF, dG, dH int32
	var dI, dJ, dK, gx, gy, gz, gA, dL, dM, dN, gB, dO, gC, bJ, gD, aG int32
	var dP, dQ, gE, gF, gG, dR, r, gH, gI, bK, bL, dS, dT, dU, dV, aH int32
	var ai, dW, dX, a1, dY, dZ, d0, d1, d2, d3, gJ, bM, gK, aI, d4, d5 int32
	var gL, gM, gN, d6, s, gO, d7, gP, d8, gQ, gR, o, d9, ea, eb, ec int32
	var gS, bN, gT, aJ, ed, ee, gU, gV, gW, ef, t, gX, gY, bO, bP, eg int32
	var eh, ei, ej, ek, aK, aj, el, bQ, em, en, eo, ep, ak, eq, er, gZ int32
	var g0, bR, bS, es, et, eu, ev, al, ew, ex, aL, a2, ey, ez, eA, eB int32
	var eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, bT, eO, eP, eQ int32
	var eR, eS, g1, eT, eU, g2, g3, g4, bU, bV, bW, bX, bY, bZ, eV, am int32
	var an, ao, ap, aq, ar, as, at, eW, eX, b0, b1, b2, b3, b4, b5, a3 int32
	var a4, a5, a6, a7, a8, a9, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7 int32
	var e8, H, I, J, K, L, N, O, P, Q, R, S, T, U, V, e9 int32
	var fa, W, X, Y, Z, aa, ab, fb, fc, fd, fe, v, w, x, y, z int32
	var A, ff, au, av, aw, ax, ay, fg, fh, fi, fj, fk, fl, k, u, ba int32
	var fm, fn, bb, fo, fp, bc, fq, fr, bd, fs, ft, fu, be, g5, g6, g7 int32
	var bf, fv, fw, bg, fx, fy, bh, fz, fA, bi, fB, fC, fD, aM, aN int32
	var fE, g8, g9 int64
	_, _, _, _, _, _ = fR, fU, gl, gp, g4, g7
	fF = m.G0
	b = fF - 160
	m.G0 = b
	fE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fE
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fE
	bj = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = fG
	g8 = *(*int64)(unsafe.Add(a, uint32(bj)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(bj)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = g9
	if l3 == 0 {
		goto G
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bk < 0 {
		goto l
	}
	if bk == 0 {
		goto G
	}
	switch l2 {
	case 0:
		goto H
	case 1:
		goto I
	case 2:
		goto J
	case 3:
		goto K
	case 4:
		goto aA
	default:
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	az = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = az + 52385
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = az + 29282
	fR = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aC
	}
	cn = az + 7868
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cn
	if l2 < 2 {
		goto aE
	}
	co = 4
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = co
	fS = m.G16
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = m.Env.PyErr_Format(m, fT, az+107279, b)
	a = m.M
f:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bg == 0 {
		goto m
	}
	fx = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fx {
		goto m
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fy
	if fy != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
m:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bh == 0 {
		goto n
	}
	fz = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fz {
		goto n
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = fA
	if fA != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
n:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bi == 0 {
		goto o
	}
	fB = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fB {
		goto o
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = fC
	if fC != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
o:
	fD = m.G1
	Fn2591(m, fD+52363, 796, fD+2886)
	a = m.M
	aM = b
	aN = 0
g:
	m.G0 = aM + 160
	return aN
l:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bf == 0 {
		goto f
	}
	fv = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fv {
		goto f
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = fw
	if fw != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	goto f
L:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = fu
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	be = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = be + 52385
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = be + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = be + 29282
	g5 = m.G16
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	g7 = m.Env.PyErr_Format(m, g6, be+107279, b+80)
	a = m.M
	goto l
b:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+148))
	q = 0
	g = *(*int32)(unsafe.Add(a, uint32(b)+144))
	cp = m.Env.PySequence_Contains(m, g, p)
	a = m.M
	if q <= cp {
		goto aG
	}
	bx = 0
	v = b
	w = q
	x = 804
	y = bx
	z = bx
	A = bx
a:
	ff = m.G1
	Fn2591(m, ff+52363, x, ff+2886)
	a = m.M
	au = v
	av = w
	aw = y
	ax = z
	ay = A
M:
	if aw == 0 {
		goto p
	}
	fg = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fg {
		goto p
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fh
	if fh != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
p:
	if ax == 0 {
		goto q
	}
	fi = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fi {
		goto q
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = fj
	if fj != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
q:
	if ay == 0 {
		k = au
		u = av
		goto c
	}
	fk = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < fk {
		k = au
		u = av
		goto c
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = fl
	if fl != 0 {
		k = au
		u = av
		goto c
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	k = au
	u = av
c:
	ba = *(*int32)(unsafe.Add(a, uint32(k)+144))
	if ba == 0 {
		goto r
	}
	fm = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fm {
		goto r
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = fn
	if fn != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
r:
	bb = *(*int32)(unsafe.Add(a, uint32(k)+148))
	if bb == 0 {
		goto s
	}
	fo = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fo {
		goto s
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fp
	if fp != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
s:
	bc = *(*int32)(unsafe.Add(a, uint32(k)+152))
	if bc == 0 {
		goto t
	}
	fq = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fq {
		goto t
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fr
	if fr != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
t:
	bd = *(*int32)(unsafe.Add(a, uint32(k)+156))
	if bd == 0 {
		aM = k
		aN = u
		goto g
	}
	fs = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fs {
		aM = k
		aN = u
		goto g
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = ft
	if ft != 0 {
		aM = k
		aN = u
		goto g
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	aM = k
	aN = u
	goto g
G:
	br = 0
	switch l2 + -2 {
	case 0:
		bs = br
		bt = br
		goto N
	case 1:
		cg = br
		goto O
	case 2:
		goto aH
	default:
		goto aB
	}
H:
	bp = 0
	fH = m.G1
	fI = Fn2694(m, l3, l1+l2<<2, b+112, bp, b+144, l2, bk, fH+52385, bp)
	a = m.M
	if fI < bp {
		goto l
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if ca != 0 {
		aP = ca
		goto aI
	}
	fJ = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[47])))
	cb = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cb {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = cb + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aO
	aP = aO
aI:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if cc != 0 {
		aQ = cc
		goto aK
	}
	fK = m.G26
	cd = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < cd {
		goto aL
	}
	fL = m.G26
	*(*int32)(unsafe.Add(a, uint32(fL))) = cd + 1
aL:
	ce = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ce
	aQ = ce
aK:
	if 1 < uint32(l2) {
		p = aP
		B = aQ
		goto b
	}
	fM = *(*int32)(unsafe.Add(a, uint32(b+144+l2<<2)))
	if fM == 0 {
		fu = l2
		goto L
	}
	bq = l2 + 1
	if bq == 2 {
		p = aP
		B = aQ
		goto b
	}
	fN = *(*int32)(unsafe.Add(a, uint32(b+144+bq<<2)))
	if fN == 0 {
		fu = bq
		goto L
	}
	p = aP
	B = aQ
	goto b
I:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)))
	b9 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < b9 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = b9 + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bo
	goto H
J:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < b8 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = b8 + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bn
	goto I
K:
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < b7 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = b7 + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bm
	goto J
aA:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < b6 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = b6 + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bl
	goto K
N:
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ci {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = ci + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(l1)))
	cj = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < cj {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = cj + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bv
	if bs != 0 {
		bw = bs
		goto aS
	}
	fO = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[47])))
	ck = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ck {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = ck + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aT
	bw = aT
aS:
	if bt != 0 {
		p = bw
		B = bt
		goto b
	}
	fP = m.G26
	cl = *(*int32)(unsafe.Add(a, uint32(fP)))
	if 1073741823 < cl {
		goto aU
	}
	fQ = m.G26
	*(*int32)(unsafe.Add(a, uint32(fQ))) = cl + 1
aU:
	cm = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cm
	p = bw
	B = cm
	goto b
O:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ch {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = ch + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aS
	bs = aS
	bt = cg
	goto N
aH:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < cf {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = cf + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aR
	cg = aR
	goto O
aC:
	cn = az + 8549
	goto aD
aE:
	co = 2
	goto aF
aG:
	if cp != 0 {
		goto aX
	}
	cq = m.G5
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < cr {
		k = b
		u = cq
		goto c
	}
	cs = m.G5
	*(*int32)(unsafe.Add(a, uint32(cs))) = cr + 1
	k = b
	u = cs
	goto c
aX:
	fV = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[48])))
	ct = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ct {
		aA = by
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = ct + 1
	fW = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[48])))
	aA = fX
aY:
	cu = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cu {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cu + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = g
	fY = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[49])))
	if C != 0 {
		goto a0
	}
	cA = g
a1:
	bz = 0
	b0 = cA
	b1 = bz
	b2 = bz
	b3 = bz
	b4 = aA
a2:
	b5 = 0
	if b0 == b5 {
		goto a3
	}
	a3 = b0
	a4 = 0
	a5 = b1
	a6 = b4
	a7 = b2
	a8 = b3
	a9 = b5
a4:
	eY = *(*int32)(unsafe.Add(a, uint32(a3)))
	if eY <= 1073741823 {
		goto a5
	}
	H = a4
	I = a5
	J = 807
	K = a6
	L = a7
	N = a8
	O = a9
d:
	if I == 0 {
		W = H
		X = J
		Y = K
		Z = L
		aa = N
		ab = O
		goto u
	}
	P = H
	Q = I
	R = J
	S = K
	T = L
	U = N
	V = O
h:
	e9 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < e9 {
		W = P
		X = R
		Y = S
		Z = T
		aa = U
		ab = V
		goto u
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fa
	if fa != 0 {
		W = P
		X = R
		Y = S
		Z = T
		aa = U
		ab = V
		goto u
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	W = P
	X = R
	Y = S
	Z = T
	aa = U
	ab = V
u:
	if W == 0 {
		goto v
	}
	fb = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fb {
		goto v
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fc
	if fc != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
v:
	if ab == 0 {
		v = b
		w = q
		x = X
		y = Y
		z = Z
		A = aa
		goto a
	}
	fd = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fd {
		v = b
		w = q
		x = X
		y = Y
		z = Z
		A = aa
		goto a
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fe
	if fe != 0 {
		v = b
		w = q
		x = X
		y = Y
		z = Z
		A = aa
		goto a
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	v = b
	w = q
	x = X
	y = Y
	z = Z
	A = aa
	goto a
a3:
	H = 0
	I = b1
	J = 807
	K = b4
	L = b2
	N = b3
	O = b5
	goto d
P:
	m.Env.X_Py_Dealloc(m, e1)
	a = m.M
	H = e2
	I = e3
	J = e4
	K = e5
	L = e6
	N = e7
	O = e8
	goto d
a6:
	cB = *(*int32)(unsafe.Add(a, uint32(l)+4))
	f1 = m.G11
	if cB == f1 {
		goto a7
	}
	f2 = m.G13
	if cB != f2 {
		goto a8
	}
a7:
	cC = *(*int32)(unsafe.Add(a, uint32(l)))
	if cC <= 1073741823 {
		goto a9
	}
	aY = 0
	e = l
	aB = 0
w:
	cK = b + 112 | 4
	cL = 0
	ad = cL
	ae = aY
	c = aA
	af = cL
e:
	h = ad
	D = ae
	i = af
ba:
	if aB != 0 {
		goto bb
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f6 = m.G11
	cM = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if f5 != f6 {
		goto bc
	}
	if cM <= D {
		goto i
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(f7+D<<2)))
	cN = *(*int32)(unsafe.Add(a, uint32(bB)))
	if cN < 1073741824 {
		cP = cN
		bD = bB
		goto Q
	}
	bE = bB
R:
	f = bE
	E = D + 1
bd:
	c5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gf = m.G13
	if c5 == gf {
		goto be
	}
	gg = m.G11
	if c5 != gg {
		goto bf
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if c6 != 2 {
		aC = c6
		goto S
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(c7)))
	c8 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < c8 {
		c9 = c7
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = c8 + 1
	gh = *(*int32)(unsafe.Add(a, uint32(f)+12))
	c9 = gh
bg:
	bF = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	da = *(*int32)(unsafe.Add(a, uint32(bF)))
	if da <= 1073741823 {
		dh = aZ
		di = da
		bH = bF
		goto T
	}
	aD = aZ
	aE = bF
U:
	dj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dj {
		d = aD
		j = aE
		goto j
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dk
	if dk == 0 {
		dp = aD
		dq = f
		dr = aE
		goto V
	}
	d = aD
	j = aE
j:
	if h == 0 {
		goto x
	}
	ds = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ds {
		goto x
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dt
	if dt != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	if i == 0 {
		goto y
	}
	du = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < du {
		goto y
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dv
	if dv != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	dw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dw {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dw + 1
bh:
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dx
	gt = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	G = m.Env.PyObject_VectorcallMethod(m, gu, b+112, int32(-2147483647), dx)
	a = m.M
	dy = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dy {
		goto W
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dz
	if dz != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
W:
	if G != 0 {
		goto bi
	}
	bT = 808
X:
	eO = 0
	eP = bT
bj:
	P = eO
	Q = e
	R = eP
	S = c
	T = d
	U = j
	V = 0
	goto h
a0:
	cv = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cv {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = cv + 1
bk:
	fZ = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[51])))
	l = m.Env.PyObject_VectorcallMethod(m, f0, b+112, int32(-2147483647), C)
	a = m.M
	cw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cw {
		goto Y
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cx
	if cx != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Y:
	cy = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cy {
		goto Z
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cz
	if cz != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
Z:
	if l != 0 {
		goto a6
	}
	cA = 0
	goto a1
k:
	eW = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eW {
		H = an
		I = ao
		J = ap
		K = aq
		L = ar
		N = as
		O = at
		goto d
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eX
	if eX == 0 {
		e1 = am
		e2 = an
		e3 = ao
		e4 = ap
		e5 = aq
		e6 = ar
		e7 = as
		e8 = at
		goto P
	}
	H = an
	I = ao
	J = ap
	K = aq
	L = ar
	N = as
	O = at
	goto d
z:
	eV = 0
	am = bU
	an = eV
	ao = bV
	ap = bW
	aq = bX
	ar = bY
	as = bZ
	at = eV
	goto k
aa:
	if 1073741823 < bA {
		aY = aV
		e = aW
		aB = aX
		goto w
	}
	cJ = bA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cJ
	if cJ != 0 {
		aY = aV
		e = aW
		aB = aX
		goto w
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	aY = aV
	e = aW
	aB = aX
	goto w
a8:
	cF = 807
	cG = 0
	aU = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if aU != 0 {
		goto bl
	}
	cH = 0
	bU = l
	bV = cH
	bW = cF
	bX = aA
	bY = cG
	bZ = cH
	goto z
a9:
	cD = cC + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = cD
	cE = 0
	bA = cD
	aV = cE
	aW = l
	aX = cE
	goto aa
bl:
	f3 = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(f3)+112))
	if cI == 0 {
		bU = l
		bV = aU
		bW = cF
		bX = aA
		bY = cG
		bZ = 0
		goto z
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(l)))
	bA = f4
	aV = -1
	aW = aU
	aX = cI
	goto aa
ab:
	eR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eR {
		goto ac
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eS
	if eS != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ac:
	g1 = Fn2729(m)
	a = m.M
	if g1 != 0 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eQ
	eT = m.G1
	if F != 0 {
		goto bn
	}
	eU = 29282
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eT + eU
	g2 = m.G34
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	g4 = m.Env.PyErr_Format(m, g3, eT+56102, b+64)
	a = m.M
bm:
	b0 = F
	b1 = e
	b2 = h
	b3 = i
	b4 = c
	goto a2
ad:
	eN = 0
	am = eL
	an = eN
	ao = e
	ap = eM
	aq = c
	ar = d
	as = j
	at = eN
	goto k
ae:
	am = eH
	an = eI
	ao = e
	ap = eJ
	aq = c
	ar = d
	as = j
	at = eK
	goto k
A:
	bT = 810
	goto X
B:
	bT = 812
	goto X
bp:
	P = 0
	Q = e
	R = 813
	S = c
	T = d
	U = j
	V = o
	goto h
bq:
	gx = m.G26
	if c == gx {
		goto af
	}
	gy = m.G14
	if c == gy {
		goto af
	}
	gz = m.G5
	if c != gz {
		goto br
	}
af:
	gA = m.G26
	dN = base.B2i32(c == gA)
bs:
	gB = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[52])))
	if dN != 0 {
		goto bt
	}
	gC = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[53])))
	gD = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	aG = m.Env.X_PyDict_GetItem_KnownHash(m, dO, bJ, gD)
	a = m.M
	if aG == 0 {
		goto bu
	}
	dP = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dP {
		r = aG
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = dP + 1
	r = aG
ag:
	gH = *(*int32)(unsafe.Add(a, uint32(r)+4))
	gI = m.G32
	if gH == gI {
		goto bv
	}
	aH = r
	ai = 0
	dW = -2147483645
	dX = cK
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ai
	a1 = Fn2583(m, aH, dX, dW)
	a = m.M
	if ai == 0 {
		goto C
	}
	dY = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dY {
		goto C
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dZ
	if dZ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
C:
	d0 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < d0 {
		goto ah
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = d1
	if d1 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
ah:
	if a1 == 0 {
		goto A
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d2 {
		ad = d
		ae = E
		c = a1
		af = j
		goto e
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = d3
	if d3 != 0 {
		ad = d
		ae = E
		c = a1
		af = j
		goto e
	}
	eG = a1
bx:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ad = d
	ae = E
	c = eG
	af = j
	goto e
i:
	cT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cT {
		goto ai
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cU
	if cU != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ai:
	cV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cV {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cV + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = p
	gb = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = g
	ag = m.Env.PyObject_VectorcallMethod(m, gc, b+112, int32(-2147483646), int32(0))
	a = m.M
	cW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cW {
		goto aj
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cX
	if cX != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aj:
	if ag != 0 {
		goto bz
	}
	v = b
	w = q
	x = 814
	y = c
	z = h
	A = i
	goto a
bb:
	cQ = m.T0[aB].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if cQ != 0 {
		f = cQ
		E = D
		goto bd
	}
	cR = m.Env.PyErr_Occurred(m)
	a = m.M
	if cR == 0 {
		goto i
	}
	f8 = m.G15
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	ga = Fn2615(m, cR, f9)
	a = m.M
	if ga != 0 {
		goto bA
	}
	cS = 0
	P = cS
	Q = e
	R = 807
	S = c
	T = h
	U = i
	V = cS
	goto h
Q:
	*(*int32)(unsafe.Add(a, uint32(bD))) = cP + 1
	bE = bD
	goto R
bc:
	if cM <= D {
		goto i
	}
	bC = *(*int32)(unsafe.Add(a, uint32(e+16+D<<2)))
	cO = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < cO {
		bE = bC
		goto R
	}
	cP = cO
	bD = bC
	goto Q
bA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
bz:
	cY = 0
	cZ = Fn2746(m, c, ag)
	a = m.M
	if !(cY <= cZ) {
		P = cY
		Q = ag
		R = 814
		S = c
		T = h
		U = i
		V = 0
		goto h
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < c0 {
		goto ak
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = c1
	if c1 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ak:
	if cZ == 0 {
		goto al
	}
	gd = m.Env.PyObject_DelItem(m, g, p)
	a = m.M
	if 0 <= gd {
		goto bB
	}
	v = b
	w = q
	x = 815
	y = c
	z = h
	A = i
	goto a
al:
	c2 = m.G5
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < c3 {
		au = b
		av = c2
		aw = c
		ax = h
		ay = i
		goto M
	}
	c4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c4))) = c3 + 1
	au = b
	av = c4
	aw = c
	ax = h
	ay = i
	goto M
bB:
	ge = m.Env.PyObject_SetItem(m, g, p, c)
	a = m.M
	if 0 <= ge {
		goto al
	}
	v = b
	w = q
	x = 816
	y = c
	z = h
	A = i
	goto a
V:
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
	d = dp
	j = dr
	goto j
bC:
	dl = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dl {
		goto am
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dm
	if dm != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
am:
	gq = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(gq)+112))
	F = m.T0[bI].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if F != 0 {
		goto bD
	}
	eQ = 0
	goto ab
an:
	bU = f
	bV = e
	bW = 807
	bX = c
	bY = h
	bZ = i
	goto z
bf:
	n = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if n != 0 {
		goto bC
	}
	goto an
T:
	*(*int32)(unsafe.Add(a, uint32(bH))) = di + 1
	aD = dh
	aE = bH
	goto U
bE:
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	df = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < df {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = df + 1
bF:
	bG = *(*int32)(unsafe.Add(a, uint32(f)+20))
	dg = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741824 <= dg {
		aD = a0
		aE = bG
		goto U
	}
	dh = a0
	di = dg
	bH = bG
	goto T
S:
	if aC < 3 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	gi = m.G1
	gj = m.G34
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	gl = m.Env.PyErr_Format(m, gk, gi+107363, b+32)
	a = m.M
	goto an
be:
	db = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if db == 2 {
		goto bE
	}
	aC = db
	goto S
bG:
	dc = 0
	if aC < dc {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aC
	dd = m.G1
	if aC == 1 {
		goto bI
	}
	de = 29282
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dd + de
	gm = m.G34
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	gp = m.Env.PyErr_Format(m, gn, dd+56102, b+48)
	a = m.M
bH:
	am = f
	an = dc
	ao = e
	ap = 807
	aq = c
	ar = h
	as = i
	at = 0
	goto k
bI:
	de = 107899
	goto bJ
bD:
	aF = m.T0[bI].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if aF == 0 {
		eQ = 1
		goto ab
	}
	gr = m.T0[bI].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	gs = Fn2728(m, gr, 2)
	a = m.M
	if !(0 <= gs) {
		a3 = F
		a4 = aF
		a5 = e
		a6 = c
		a7 = h
		a8 = i
		a9 = n
		goto a4
	}
	dn = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dn {
		d = F
		j = aF
		goto j
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = do
	if do != 0 {
		d = F
		j = aF
		goto j
	}
	dp = F
	dq = n
	dr = aF
	goto V
bi:
	dA = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dA {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = dA + 1
bK:
	dB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dB
	gv = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ac
	ah = m.Env.PyObject_VectorcallMethod(m, gw, b+112, int32(-2147483647), dB)
	a = m.M
	dC = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dC {
		goto ao
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dD
	if dD != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ao:
	dE = 808
	if ah == 0 {
		eL = G
		eM = dE
		goto ad
	}
	dF = 0
	dG = Fn2746(m, G, ah)
	a = m.M
	if dG < dF {
		eH = G
		eI = ah
		eJ = dE
		eK = dF
		goto ae
	}
	dH = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dH {
		goto ap
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dI
	if dI != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ap:
	dJ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dJ {
		goto aq
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dK
	if dK != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aq:
	if dG == 0 {
		h = d
		D = E
		i = j
		goto ba
	}
	goto bq
br:
	dL = 0
	dM = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if dL <= dM {
		dN = dM
		goto bs
	}
	eO = dL
	eP = 809
	goto bj
D:
	goto bp
bt:
	gJ = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[55])))
	gK = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	aI = m.Env.X_PyDict_GetItem_KnownHash(m, dO, bM, gK)
	a = m.M
	if aI == 0 {
		goto bL
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < d4 {
		s = aI
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = d4 + 1
	s = aI
ar:
	gO = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[56])))
	gP = *(*int32)(unsafe.Add(a, uint32(s)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(gP)+72))
	if d8 == 0 {
		goto bM
	}
	gQ = m.T0[d8].(func(*base.Module, int32, int32) int32)(m, s, d7)
	a = m.M
	o = gQ
bN:
	d9 = 812
	if o == 0 {
		eL = s
		eM = d9
		goto ad
	}
	ea = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ea {
		goto as
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eb
	if eb != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
as:
	ec = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[52])))
	bN = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[53])))
	gT = *(*int32)(unsafe.Add(a, uint32(bN)+12))
	aJ = m.Env.X_PyDict_GetItem_KnownHash(m, gS, bN, gT)
	a = m.M
	if aJ == 0 {
		goto bO
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ed {
		t = aJ
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ed + 1
	t = aJ
at:
	gX = *(*int32)(unsafe.Add(a, uint32(t)+4))
	gY = m.G32
	if gX == gY {
		goto bP
	}
	ek = -2147483645
	aK = t
	aj = 0
	el = cK
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aj
	bQ = Fn2583(m, aK, el, ek)
	a = m.M
	if aj == 0 {
		goto E
	}
	em = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < em {
		goto E
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = en
	if en != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
E:
	eo = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eo {
		goto au
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ep
	if ep != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
au:
	if bQ == 0 {
		goto D
	}
	ak = m.Env.PyList_New(m, int32(2))
	a = m.M
	if ak != 0 {
		goto bR
	}
	eH = bQ
	eI = 0
	eJ = d9
	eK = o
	goto ae
bu:
	dQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dQ == 0 {
		goto bS
	}
	gE = m.G20
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	gG = m.Env.PyErr_GivenExceptionMatches(m, dQ, gF)
	a = m.M
	if gG == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bS:
	dR = Fn2594(m, bJ)
	a = m.M
	if dR == 0 {
		goto A
	}
	r = dR
	goto ag
bv:
	bK = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(r)+12))
	dS = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < dS {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = dS + 1
bT:
	dT = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < dT {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = dT + 1
bU:
	dU = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dU {
		goto av
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dV
	if dV != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
av:
	aH = bK
	ai = bL
	dW = 4
	dX = b + 112
	goto bw
bL:
	d5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d5 == 0 {
		goto bV
	}
	gL = m.G20
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	gN = m.Env.PyErr_GivenExceptionMatches(m, d5, gM)
	a = m.M
	if gN == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bV:
	d6 = Fn2594(m, bM)
	a = m.M
	if d6 == 0 {
		goto B
	}
	s = d6
	goto ar
bM:
	gR = m.Env.PyObject_GetAttr(m, s, d7)
	a = m.M
	o = gR
	goto bN
bO:
	ee = m.Env.PyErr_Occurred(m)
	a = m.M
	if ee == 0 {
		goto bW
	}
	gU = m.G20
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	gW = m.Env.PyErr_GivenExceptionMatches(m, ee, gV)
	a = m.M
	if gW == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bW:
	ef = Fn2594(m, bN)
	a = m.M
	if ef == 0 {
		goto D
	}
	t = ef
	goto at
bP:
	bO = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(t)+12))
	eg = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < eg {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = eg + 1
bX:
	eh = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < eh {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = eh + 1
bY:
	ei = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ei {
		goto aw
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ej
	if ej != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aw:
	ek = 4
	aK = bO
	aj = bP
	el = b + 112
	goto bQ
bR:
	eq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eq {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eq + 1
bZ:
	er = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	*(*int32)(unsafe.Add(a, uint32(er)+4)) = bQ
	*(*int32)(unsafe.Add(a, uint32(er))) = c
	gZ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	g0 = m.G32
	if gZ == g0 {
		goto b0
	}
	al = 0
	ew = -2147483647
	ex = b + 116
	aL = o
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = al
	a2 = Fn2583(m, aL, ex, ew)
	a = m.M
	if al == 0 {
		goto F
	}
	ey = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ey {
		goto F
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ez
	if ez != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
F:
	eA = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < eA {
		goto ax
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = eB
	if eB != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ax:
	eC = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eC {
		goto ay
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eD
	if eD != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
ay:
	if a2 == 0 {
		goto B
	}
	eE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eE {
		ad = d
		ae = E
		c = a2
		af = j
		goto e
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eF
	if eF != 0 {
		ad = d
		ae = E
		c = a2
		af = j
		goto e
	}
	eG = a2
	goto bx
b0:
	bR = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(o)+12))
	es = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < es {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = es + 1
b2:
	et = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < et {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = et + 1
b3:
	eu = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eu {
		goto az
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ev
	if ev != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
az:
	al = bS
	ew = 2
	ex = b + 112
	aL = bR
	goto b1
bn:
	eU = 107899
	goto bo
a5:
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = eZ
	e0 = 807
	if eZ != 0 {
		H = a4
		I = a5
		J = e0
		K = a6
		L = a7
		N = a8
		O = a9
		goto d
	}
	e1 = a3
	e2 = a4
	e3 = a5
	e4 = e0
	e5 = a6
	e6 = a7
	e7 = a8
	e8 = a9
	goto P
}
func Fn3524(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bh, eA, b, eB, aO, aP, bi, eC, eD, x, ai, eE, eF, eG, aj, bj int32
	var aQ, bk, aR, y, eH, aS, z, eI, bl, aT, ak, eJ, eK, eL, bm, bn int32
	var bo, aU, bp, eM, A, d, e, bq, br, eN, aV, eO, W, bs, bt, eP int32
	var eQ, eR, bu, q, eS, bv, eT, bw, eU, eV, k, bx, by, eW, eX, J int32
	var K, bz, bA, aW, aX, bB, bC, r, B, al, am, bD, L, bE, bF, an int32
	var bG, bH, bI, eY, bJ, bK, C, eZ, bL, bM, bN, bO, c, bP, e0, bQ int32
	var bR, D, aY, bS, bT, aZ, e1, s, a0, e2, ao, a1, bU, bV, bW, bX int32
	var bY, X, bZ, b0, b1, e3, ap, b2, b3, b4, b5, aq, b6, b7, a2, b8 int32
	var b9, ar, e4, a3, E, e5, ca, a4, cb, a5, cc, e6, F, f, g, cd int32
	var ce, e7, a6, e8, Y, cf, cg, e9, fa, fb, ch, fc, fd, a7, ci, cj int32
	var fe, ff, l, fg, ck, fh, cl, fi, fj, n, as, cm, fk, fl, at, au int32
	var cn, co, cp, cq, N, Z, cr, cs, fm, fn, fo, fp, aa, ct, cu, cv int32
	var cw, cx, cy, cz, cA, fq, fr, O, fs, ft, o, ab, cB, cC, cD, cE int32
	var cF, cG, cH, cI, cJ, fu, cK, fv, cL, fw, cM, cN, av, aw, cO, cP int32
	var p, cQ, ax, cR, cS, cT, cU, cV, cW, P, ay, cX, cY, cZ, Q, R int32
	var S, T, fx, c0, fy, fz, fA, c1, fB, fC, fD, fE, i, c2, c3, c4 int32
	var c5, fF, fG, fH, fI, fJ, a8, c6, c7, fK, a9, c8, az, c9, da, db int32
	var dc, ac, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, aA, do, dp int32
	var dq, dr, ds, ba, dt, du, bb, fL, fM, dv, fN, fO, fP, fQ, U, dw int32
	var dx, dy, dz, dA, dB, h, dC, dD, dE, dF, dG, dH, dI, fR, fS, fT int32
	var fU, dJ, fV, dK, fW, fX, G, dL, dM, dN, dO, fY, fZ, aB, dP, j int32
	var V, t, aC, dQ, dR, dS, aD, dT, dU, dV, dW, dX, aE, dY, dZ, d0 int32
	var ad, f0, H, u, f1, d1, f2, f3, f4, f5, f6, bc, d2, d3, bd, f7 int32
	var d4, be, d5, f8, f9, bf, ga, aF, d6, aG, d7, d8, gb, d9, gc, ea int32
	var aH, eb, ec, ed, ee, gd, ef, ge, eg, gf, gg, ae, eh, aI, ei, ej int32
	var ek, el, aJ, em, en, I, v, aK, eo, ep, aL, eq, er, aM, es, et int32
	var eu, bg, af, ag, ev, ew, w, aN, ex, ey, ez, ah int32
	var gh int64
	_, _, _ = eG, eL, fT
	bh = 0
	eA = m.G0
	b = eA - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bh
	eB = m.G1
	gh = *(*int64)(unsafe.Add(a, uint32(eB)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gh
	if l3 == bh {
		goto V
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aO < 0 {
		goto c
	}
	if aO == 0 {
		goto V
	}
	switch l2 {
	case 0:
		goto W
	case 1:
		goto aE
	default:
	}
aF:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ak + 74829
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ak + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ak + 107899
	eJ = m.G16
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = m.Env.PyErr_Format(m, eK, ak+107279, b+16)
	a = m.M
c:
	ez = m.G1
	Fn3396(m, ez+74806, 186, ez+2957)
	a = m.M
	ah = 0
g:
	m.G0 = b + 96
	return ah
X:
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bq
	br = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[58])))
	aV = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[59])))
	eO = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, eN, aV, eO)
	a = m.M
	if W == bq {
		goto aG
	}
	bs = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bs {
		q = W
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bs + 1
	q = W
Y:
	eS = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[60])))
	eT = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(eT)+72))
	if bw == 0 {
		goto aH
	}
	eU = m.T0[bw].(func(*base.Module, int32, int32) int32)(m, q, bv)
	a = m.M
	k = eU
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	if k == 0 {
		j = q
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bx {
		goto Z
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = by
	if by != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Z:
	eW = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eX = m.G32
	if eW == eX {
		goto aJ
	}
	r = 0
	B = k
	al = aR
	am = -2147483648
k:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	L = Fn3393(m, B, al, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = L
	if r == bD {
		goto l
	}
	bE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bE {
		goto l
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bF
	if bF != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = an
	bG = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bG {
		goto aa
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bH
	if bH != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aa:
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bI
	if L == bI {
		j = an
		goto a
	}
	eY = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(L)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[61])))
	C = m.Env.X_PyType_Lookup(m, bJ, bK)
	a = m.M
	if C == 0 {
		goto aK
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(eZ)+136))
	if bL != 0 {
		goto aL
	}
	bM = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bM {
		c = C
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bM + 1
	c = C
ab:
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bP
	e0 = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(L)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[62])))
	D = m.Env.X_PyType_Lookup(m, bQ, bR)
	a = m.M
	if D == bP {
		goto aM
	}
	aY = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(aY)+136))
	if bS != 0 {
		goto aN
	}
	bT = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bT {
		s = D
		a0 = aY
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bT + 1
	s = D
	a0 = aY
ac:
	e2 = m.G32
	if a0 == e2 {
		goto aO
	}
	bY = 0
	X = s
	bZ = aR
	b0 = -2147483648
aP:
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bY
	e3 = Fn3393(m, X, bZ, b0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e3
	ap = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ap == b1 {
		goto m
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < b2 {
		goto m
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = b3
	if b3 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	b4 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b4 {
		goto ad
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = b5
	if b5 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ad:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aq == 0 {
		goto n
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < b6 {
		goto ae
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = b7
	if b7 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
ae:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	b8 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < b8 {
		goto af
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = b9
	if b9 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	ar = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	e4 = *(*int32)(unsafe.Add(a, uint32(ar)+92))
	a3 = e4
aQ:
	E = *(*int32)(unsafe.Add(a, uint32(a3)))
	if E == 0 {
		goto aR
	}
	e5 = m.G5
	if E != e5 {
		goto aS
	}
aR:
	ca = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	if ca != 0 {
		a3 = ca
		goto aQ
	}
	a4 = 0
	F = a4
	f = a4
	g = a4
aT:
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cd
	ce = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[58])))
	a6 = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[59])))
	e8 = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, e7, a6, e8)
	a = m.M
	if Y == cd {
		goto aU
	}
	cf = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cf {
		l = Y
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cf + 1
	l = Y
ag:
	fg = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[63])))
	fh = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(fh)+72))
	if cl == 0 {
		goto aV
	}
	fi = m.T0[cl].(func(*base.Module, int32, int32) int32)(m, l, ck)
	a = m.M
	n = fi
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	as = *(*int32)(unsafe.Add(a, uint32(l)))
	if n == 0 {
		goto aX
	}
	if 1073741823 < as {
		goto ah
	}
	cm = as + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cm
	if cm != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ah:
	fk = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fl = m.G32
	if fk == fl {
		goto aY
	}
	N = 0
	Z = n
	cr = aR
	cs = -2147483646
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	fm = m.G61
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fn
	fo = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fp
	aa = Fn3393(m, Z, cr, cs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aa
	if N == 0 {
		goto o
	}
	ct = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ct {
		goto o
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cu
	if cu != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	cv = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cv {
		goto ai
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cw
	if cw != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ai:
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cx
	if aa == cx {
		goto a0
	}
	cy = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cy {
		goto aj
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cz
	if cz != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aj:
	cA = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fq
	fr = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[66])))
	O = Fn3390(m, fr, b+72, 1)
	a = m.M
	if O != 0 {
		goto a1
	}
	p = 192
d:
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cQ
	ax = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ax == cQ {
		P = p
		goto f
	}
	cR = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cR {
		P = p
		goto f
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = cS
	if cS == 0 {
		cV = ax
		cW = p
		goto ak
	}
	P = p
f:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ay == 0 {
		goto p
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cX {
		goto p
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = cY
	if cY != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
p:
	cZ = m.G1
	Fn3396(m, cZ+74806, P, cZ+2957)
	a = m.M
	Fn3496(m, ar, b+92, b+88, b+84)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = R
	S = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = S
	T = m.Env.PyTuple_FromArray(m, b+72, int32(3))
	a = m.M
	if T == 0 {
		goto q
	}
	fx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(fx)+64))
	if c0 != 0 {
		goto a2
	}
	fy = m.Env.PyObject_Call(m, c, T, int32(0))
	a = m.M
	i = fy
al:
	c2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c2 {
		goto am
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c3
	if c3 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
am:
	c4 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < c4 {
		goto an
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = c5
	if c5 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
an:
	if i == 0 {
		goto q
	}
	fF = m.G26
	if i == fF {
		goto ao
	}
	fG = m.G14
	if i == fG {
		goto ao
	}
	fH = m.G5
	if i != fH {
		goto a3
	}
ao:
	fI = m.G26
	a8 = base.B2i32(i == fI)
a4:
	c6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c6 {
		goto ap
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c7
	if c7 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ap:
	if a8 < 0 {
		goto q
	}
	if a8 != 0 {
		goto a5
	}
	fK = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn3421(m, fK, Q, R, S)
	a = m.M
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a9
q:
	c8 = *(*int32)(unsafe.Add(a, uint32(ar)+92))
	az = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = F
	if az == 0 {
		goto r
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < c9 {
		goto r
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = da
	if da != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
r:
	if g == 0 {
		goto s
	}
	db = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < db {
		goto s
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dc
	if dc != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	ac = 0
	if f == ac {
		j = ac
		goto a
	}
	dd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dd {
		j = ac
		goto a
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = de
	if de != 0 {
		j = ac
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = ac
a:
	V = j
	t = 0
aq:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aC == 0 {
		goto t
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dQ {
		goto t
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dR
	if dR != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
t:
	dS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dS
	aD = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aD == dS {
		goto u
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dT {
		goto u
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dU
	if dU != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
u:
	dV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dV
	if V == dV {
		goto v
	}
	dW = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dW {
		goto v
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dX
	if dX != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
v:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aE == 0 {
		goto w
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dY {
		goto w
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dZ
	if dZ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
w:
	d0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d0
	ad = *(*int32)(unsafe.Add(a, uint32(y)+88))
	f0 = m.G3
	if ad == d0 {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	u = *(*int32)(unsafe.Add(a, uint32(f0)))
	if H != u {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(y)+88)) = 0
	aG = ad
a7:
	d7 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < d7 {
		goto x
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = d8
	if d8 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
x:
	gb = m.G14
	d9 = *(*int32)(unsafe.Add(a, uint32(gb)))
	if 1073741823 < d9 {
		goto a8
	}
	gc = m.G14
	*(*int32)(unsafe.Add(a, uint32(gc))) = d9 + 1
a8:
	ea = *(*int32)(unsafe.Add(a, uint32(y)+92))
	aH = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = A
	if aH == 0 {
		goto y
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eb {
		goto y
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ec
	if ec != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
y:
	if d == 0 {
		goto z
	}
	ed = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ed {
		goto z
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ee
	if ee != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	gd = m.G14
	if e == 0 {
		ae = gd
		goto A
	}
	ef = *(*int32)(unsafe.Add(a, uint32(e)))
	ge = m.G14
	if 1073741823 < ef {
		ae = ge
		goto A
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eg
	gf = m.G14
	if eg != 0 {
		ae = gf
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	gg = m.G14
	ae = gg
A:
	if t != 0 {
		af = ae
		ag = t
		goto B
	}
	w = ae
i:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aN == 0 {
		ah = w
		goto g
	}
	ex = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ex {
		ah = w
		goto g
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ey
	if ey != 0 {
		ah = w
		goto g
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	ah = w
	goto g
a9:
	bo = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bo {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bo + 1
ba:
	aU = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bp {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bp + 1
bb:
	eM = m.Env.PyException_GetTraceback(m, z)
	a = m.M
	A = z
	d = aU
	e = eM
	goto X
bc:
	if x == 0 {
		goto c
	}
	bm = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bm {
		goto c
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bn
	if bn != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto c
C:
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bk
	aR = b + 76
	y = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eH = *(*int32)(unsafe.Add(a, uint32(y)+92))
	aS = eH
bd:
	z = *(*int32)(unsafe.Add(a, uint32(aS)))
	if z == 0 {
		goto be
	}
	eI = m.G5
	if z != eI {
		goto a9
	}
be:
	bl = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	if bl != 0 {
		aS = bl
		goto bd
	}
	aT = 0
	A = aT
	d = aT
	e = aT
	goto X
V:
	if l2 != 1 {
		goto aF
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	bj = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bj {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bj + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aj
	aQ = aj
	goto C
W:
	eC = m.G1
	eD = Fn3498(m, l3, l1+l2<<2, b+72, b+68, l2, aO, eC+74829)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if eD < 0 {
		goto bc
	}
	if l2 != 0 {
		aQ = x
		goto C
	}
	if x != 0 {
		aQ = x
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	ai = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ai + 74829
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ai + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ai + 107899
	eE = m.G16
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = m.Env.PyErr_Format(m, eF, ai+107279, b+48)
	a = m.M
	goto c
aE:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	bi = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bi {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bi + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aP
	goto W
B:
	ev = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ev {
		w = af
		goto i
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ew
	if ew != 0 {
		w = af
		goto i
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	w = af
	goto i
b:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aK == 0 {
		goto D
	}
	eo = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eo {
		goto D
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ep
	if ep != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
D:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aL == 0 {
		goto E
	}
	eq = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eq {
		goto E
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = er
	if er != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
E:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aM == 0 {
		goto F
	}
	es = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < es {
		goto F
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = et
	if et != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
F:
	eu = m.G1
	Fn3396(m, eu+74806, I, eu+2957)
	a = m.M
	bg = 0
	if v == bg {
		w = bg
		goto i
	}
	af = bg
	ag = v
	goto B
ar:
	j = 0
	goto a
aG:
	bt = m.Env.PyErr_Occurred(m)
	a = m.M
	if bt == 0 {
		goto bh
	}
	eP = m.G20
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	eR = m.Env.PyErr_GivenExceptionMatches(m, bt, eQ)
	a = m.M
	if eR == 0 {
		goto ar
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bh:
	bu = Fn3399(m, aV)
	a = m.M
	if bu == 0 {
		goto ar
	}
	q = bu
	goto Y
aH:
	eV = m.Env.PyObject_GetAttr(m, q, bv)
	a = m.M
	k = eV
	goto aI
aJ:
	J = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = J
	K = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bz {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bz + 1
bi:
	bA = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bA {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bA + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K
	aW = 1
	aX = b + 72
	bB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bB {
		r = J
		B = K
		al = aX
		am = aW
		goto k
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bC
	if bC != 0 {
		r = J
		B = K
		al = aX
		am = aW
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	r = J
	B = K
	al = aX
	am = aW
	goto k
e:
	if d == 0 {
		goto G
	}
	dC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dC {
		goto G
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dD
	if dD != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
G:
	if A == 0 {
		goto H
	}
	dE = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dE {
		goto H
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dF
	if dF != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
H:
	if e == 0 {
		goto I
	}
	dG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dG {
		goto I
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dH
	if dH != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
I:
	if h != 0 {
		goto bk
	}
	dI = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = dI + 98597
	fR = m.G43
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = m.Env.PyErr_Format(m, fS, dI+10711, b)
	a = m.M
	I = 195
	v = 0
	goto b
as:
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
	h = dA
	goto e
J:
	dw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dw {
		goto at
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dx
	if dx != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
at:
	if U != 0 {
		goto bl
	}
	V = 0
	t = o
	goto aq
bm:
	fL = m.G1
	fM = m.Env.Py_EnterRecursiveCall(m, fL+14230)
	a = m.M
	if fM != 0 {
		goto au
	}
	dv = m.T0[cL].(func(*base.Module, int32, int32, int32) int32)(m, c, cK, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dv != 0 {
		U = dv
		goto J
	}
	fN = m.Env.PyErr_Occurred(m)
	a = m.M
	if fN != 0 {
		goto au
	}
	fO = m.G1
	fP = m.G24
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	m.Env.PyErr_SetString(m, fQ, fO+53532)
	a = m.M
au:
	U = 0
	goto J
ak:
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
	P = cW
	goto f
aX:
	if 1073741823 < as {
		P = 191
		goto f
	}
	cT = as + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cT
	cU = 191
	if cT != 0 {
		P = cU
		goto f
	}
	cV = l
	cW = cU
	goto ak
aK:
	fe = m.G4
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	m.Env.PyErr_SetObject(m, ff, bK)
	a = m.M
	j = an
	goto a
aL:
	bN = 0
	bO = m.T0[bL].(func(*base.Module, int32, int32, int32) int32)(m, C, L, bJ)
	a = m.M
	if bO == bN {
		V = an
		t = bN
		goto aq
	}
	c = bO
	goto ab
n:
	a7 = 0
	ci = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ci {
		j = a7
		goto a
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cj
	if cj != 0 {
		j = a7
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = a7
	goto a
aM:
	fc = m.G4
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	m.Env.PyErr_SetObject(m, fd, bR)
	a = m.M
	goto n
aN:
	aZ = m.T0[bS].(func(*base.Module, int32, int32, int32) int32)(m, D, L, bQ)
	a = m.M
	if aZ == 0 {
		goto n
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	s = aZ
	a0 = e1
	goto ac
aO:
	ao = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ao
	a1 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bU {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bU + 1
bn:
	bV = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bV {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bV + 1
bo:
	bW = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bW {
		goto av
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bX
	if bX != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
av:
	bY = ao
	X = a1
	bZ = b + 72
	b0 = 1
	goto aP
aS:
	cb = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cb {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = cb + 1
bp:
	a5 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < cc {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = cc + 1
bq:
	e6 = m.Env.PyException_GetTraceback(m, E)
	a = m.M
	F = E
	f = e6
	g = a5
	goto aT
aU:
	cg = m.Env.PyErr_Occurred(m)
	a = m.M
	if cg == 0 {
		goto aw
	}
	e9 = m.G20
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = m.Env.PyErr_GivenExceptionMatches(m, cg, fa)
	a = m.M
	if fb != 0 {
		goto br
	}
	p = 191
	goto d
aw:
	ch = Fn3399(m, a6)
	a = m.M
	if ch != 0 {
		l = ch
		goto ag
	}
	p = 191
	goto d
br:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aw
aV:
	fj = m.Env.PyObject_GetAttr(m, l, ck)
	a = m.M
	n = fj
	goto aW
aY:
	at = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = at
	au = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cn {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = cn + 1
bs:
	co = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < co {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = co + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = au
	cp = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cp {
		goto ax
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cq
	if cq != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ax:
	N = at
	Z = au
	cr = b + 72
	cs = 3
	goto aZ
ay:
	cO = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cO {
		p = aw
		goto d
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = cP
	if cP != 0 {
		p = aw
		goto d
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	p = aw
	goto d
a0:
	cM = 191
	cN = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if cN == 0 {
		p = cM
		goto d
	}
	av = cN
	aw = cM
	goto ay
a1:
	fs = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[65])))
	o = Fn3391(m, O, ft)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = o
	if o == 0 {
		av = O
		aw = 192
		goto ay
	}
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ab {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ab + 1
	if ab == 1073741823 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ab
	if ab != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	cB = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cB {
		goto az
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cC
	if cC != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
az:
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cD
	if g == cD {
		goto L
	}
	cE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cE {
		goto L
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cF
	if cF != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
L:
	if F == 0 {
		goto M
	}
	cG = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cG {
		goto M
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cH
	if cH != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
M:
	if f == 0 {
		goto N
	}
	cI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cI {
		goto N
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cJ
	if cJ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
N:
	fu = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[67])))
	fv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(fv)+64))
	if cL != 0 {
		goto bm
	}
	fw = m.Env.PyObject_Call(m, c, cK, int32(0))
	a = m.M
	U = fw
	goto J
a5:
	if Q == 0 {
		goto O
	}
	df = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < df {
		goto O
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dg
	if dg != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
O:
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dh
	if R == dh {
		goto P
	}
	di = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < di {
		goto P
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dj
	if dj != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
P:
	dk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dk
	if S == dk {
		goto Q
	}
	dl = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dl {
		goto Q
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dm
	if dm != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
Q:
	dn = *(*int32)(unsafe.Add(a, uint32(ar)+92))
	aA = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = F
	do = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = do
	if aA == do {
		goto R
	}
	dp = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dp {
		goto R
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dq
	if dq != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
R:
	if g == 0 {
		goto S
	}
	dr = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dr {
		goto S
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ds
	if ds != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
S:
	ba = 0
	if f == ba {
		h = ba
		goto e
	}
	dt = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dt {
		h = ba
		goto e
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = du
	bb = 0
	if du == bb {
		dA = bb
		dB = f
		goto as
	}
	h = bb
	goto e
a2:
	fz = m.G1
	fA = m.Env.Py_EnterRecursiveCall(m, fz+14230)
	a = m.M
	if fA != 0 {
		goto aA
	}
	c1 = m.T0[c0].(func(*base.Module, int32, int32, int32) int32)(m, c, T, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if c1 != 0 {
		i = c1
		goto al
	}
	fB = m.Env.PyErr_Occurred(m)
	a = m.M
	if fB != 0 {
		goto aA
	}
	fC = m.G1
	fD = m.G24
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	m.Env.PyErr_SetString(m, fE, fC+53532)
	a = m.M
aA:
	i = 0
	goto al
a3:
	fJ = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	a8 = fJ
	goto a4
bl:
	dy = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dy {
		h = o
		goto e
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dz
	if dz != 0 {
		h = o
		goto e
	}
	dA = o
	dB = U
	goto as
bk:
	fU = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[68])))
	fV = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(fV)+72))
	if dK == 0 {
		goto bu
	}
	fW = m.T0[dK].(func(*base.Module, int32, int32) int32)(m, h, dJ)
	a = m.M
	G = fW
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G
	dL = 195
	if G == 0 {
		I = dL
		v = h
		goto b
	}
	dM = m.Env.PyObject_IsInstance(m, aQ, G)
	a = m.M
	if dM == -1 {
		I = dL
		v = h
		goto b
	}
	dN = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dN {
		goto aB
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dO
	if dO != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aB:
	fY = m.G14
	fZ = m.G26
	if dM != 0 {
		goto bw
	}
	aB = fY
bx:
	dP = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dP {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = dP + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	af = aB
	ag = h
	goto B
bu:
	fX = m.Env.PyObject_GetAttr(m, h, dJ)
	a = m.M
	G = fX
	goto bv
bw:
	aB = fZ
	goto bx
h:
	eh = *(*int32)(unsafe.Add(a, uint32(y)+92))
	aI = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = A
	if aI == 0 {
		goto T
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ei {
		goto T
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = ej
	if ej != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
T:
	if d == 0 {
		goto U
	}
	ek = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ek {
		goto U
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = el
	if el != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
U:
	aJ = 190
	if e == 0 {
		I = aJ
		v = t
		goto b
	}
	em = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < em {
		I = aJ
		v = t
		goto b
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = en
	if en != 0 {
		I = aJ
		v = t
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	I = aJ
	v = t
	goto b
a6:
	f1 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(f1)+84))
	if d1&67108864 == 0 {
		goto bz
	}
	f2 = Fn3505(m, H, u)
	a = m.M
	bf = f2
aC:
	if bf == 0 {
		goto h
	}
	ga = *(*int32)(unsafe.Add(a, uint32(y)+88))
	aF = ga
aD:
	d6 = 0
	*(*int32)(unsafe.Add(a, uint32(y)+88)) = d6
	if aF == d6 {
		goto x
	}
	aG = aF
	goto a7
bz:
	f3 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+84))
	if -1 < f4 {
		goto j
	}
	if -1 < d1 {
		goto j
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(H)+84))
	if f5&1073741824 == 0 {
		goto j
	}
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+87)))
	if f6&64 == 0 {
		goto j
	}
	bc = *(*int32)(unsafe.Add(a, uint32(H)+172))
	if bc == 0 {
		goto bA
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	if d2 < 1 {
		goto h
	}
	d3 = d2
	bd = bc + 16
bB:
	f7 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if f7 == u {
		aF = ad
		goto aD
	}
	d4 = d3 + -1
	if d4 == 0 {
		goto h
	}
	d3 = d4
	bd = bd + 4
	goto bB
j:
	f9 = m.Env.PyErr_GivenExceptionMatches(m, H, u)
	a = m.M
	bf = f9
	goto aC
bA:
	be = H
bC:
	if be == 0 {
		goto bD
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(be)+128))
	if d5 != u {
		be = d5
		goto bC
	}
	aF = ad
	goto aD
bD:
	f8 = m.G23
	bf = base.B2i32(u == f8)
	goto aC
}
func Fn3526(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bD, eW, b, eX, aQ, aR, bE, eY, eZ, H, aA, e0, e1, e2, aB, bF int32
	var I, bG, e3, aS, e4, af, bH, aC, e5, e6, e7, bI, bJ, bK, e8, e9 int32
	var fa, bL, v, fb, fc, aT, aU, bM, bN, bO, bP, ag, bQ, O, bR, r int32
	var bS, bT, bU, bV, aD, fd, fe, ff, fg, bW, bX, bY, bZ, b0, b1, b2 int32
	var b3, b4, fh, aV, fi, ah, b5, b6, fj, fk, fl, b7, w, fm, fn, aW int32
	var aX, b8, b9, ca, cb, P, ai, cc, cd, c, ce, cf, cg, ch, J, ci int32
	var fo, aY, fp, aj, cj, ck, cl, fq, fr, fs, aZ, ft, a0, ak, cm, cn int32
	var fu, a1, fv, al, co, cp, cq, fw, fx, fy, a2, fz, a3, am, cr, cs int32
	var fA, a4, fB, an, ct, cu, fC, fD, fE, cv, x, fF, fG, a5, a6, cw int32
	var cx, cy, cz, ao, cA, Q, cB, g, cC, cD, cE, cF, cG, fH, fI, cH int32
	var cI, cJ, cK, cL, aE, cM, cN, cO, cP, cQ, fJ, cR, fK, aF, a7, aG int32
	var aH, cS, e, aI, ap, K, y, fL, fM, cT, fN, a8, cU, a9, cV, cW int32
	var ba, bb, cX, cY, fO, fP, fQ, cZ, c0, c1, F, c2, c3, c4, fR, bc int32
	var fS, aq, c5, c6, fT, fU, fV, c7, z, fW, fX, bd, be, c8, c9, da int32
	var db, dc, ar, R, dd, s, de, df, dg, dh, fY, fZ, f0, f1, di, dj int32
	var dk, dl, dm, f2, dn, f3, do, bf, f4, dp, f5, f6, d, dq, f7, bg int32
	var f8, as, dr, ds, f9, ga, gb, dt, A, gc, gd, bh, bi, du, dv, dw int32
	var dx, dy, at, S, dz, t, dA, dB, dC, dD, ge, gf, gg, gh, dE, dF int32
	var dG, dH, dI, dJ, gi, bj, gj, au, dK, dL, gk, gl, gm, dM, B, gn int32
	var gp, bk, bl, dN, dO, dP, dQ, dR, av, T, dS, h, dT, dU, dV, dW int32
	var dX, gq, gr, dY, dZ, d0, aJ, gs, d1, gt, bm, aK, aL, aM, d2, f int32
	var aN, aw, C, L, gu, gv, d3, gw, bn, d4, bo, d5, d6, bp, bq, d7 int32
	var d8, gx, gy, gz, d9, ea, N, eb, ec, ed, ee, gA, br, gB, ax, ef int32
	var eg, gC, gD, gE, eh, D, gF, gG, bs, bt, ei, ej, ek, el, ay, em int32
	var U, en, u, eo, ep, eq, er, es, gH, gI, gJ, gK, et, eu, ev, ew int32
	var gL, ex, gM, ey, gN, ez, gO, gP, aO, eA, eB, eC, eD, bu, bv, V int32
	var G, W, X, Y, Z, eE, eF, bw, bx, by, bz, bA, aa, ab, ac, ad int32
	var ae, eG, eH, bB, bC, eI, eJ, eK, eL, i, j, k, l, eM, n, o int32
	var p, q, eN, eO, eP, eQ, eR, eS, E, aP, eT, eU, eV, az int32
	var gQ int64
	_, _ = e2, e7
	bD = 0
	eW = m.G0
	b = eW - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bD
	eX = m.G1
	gQ = *(*int64)(unsafe.Add(a, uint32(eX)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gQ
	if l3 == bD {
		goto I
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aQ < 0 {
		goto c
	}
	if aQ == 0 {
		goto I
	}
	switch l2 {
	case 0:
		goto J
	case 1:
		goto aE
	default:
	}
aF:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	aC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aC + 98574
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aC + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aC + 107899
	e5 = m.G16
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = m.Env.PyErr_Format(m, e6, aC+107279, b)
	a = m.M
c:
	eV = m.G1
	Fn3396(m, eV+98551, 210, eV+2957)
	a = m.M
	az = 0
h:
	m.G0 = b + 64
	return az
d:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aP == 0 {
		az = E
		goto h
	}
	eT = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eT {
		az = E
		goto h
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eU
	if eU != 0 {
		az = E
		goto h
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	az = E
	goto h
b:
	if q == 0 {
		goto n
	}
	eN = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eN {
		goto n
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eO
	if eO != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
n:
	if o == 0 {
		goto o
	}
	eP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eP {
		goto o
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eQ
	if eQ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
o:
	if p == 0 {
		E = n
		goto d
	}
	eR = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eR {
		E = n
		goto d
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eS
	if eS != 0 {
		E = n
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	E = n
	goto d
a:
	eM = m.G1
	Fn3396(m, eM+98551, l, eM+2957)
	a = m.M
	n = 0
	o = i
	p = j
	q = k
	goto b
K:
	eL = 0
	i = eL
	j = eJ
	k = eL
	l = eK
	goto a
L:
	eJ = eI
	eK = 211
	goto K
M:
	eI = 0
	goto L
p:
	fb = *(*int32)(unsafe.Add(a, uint32(v)+4))
	fc = m.G32
	if fb == fc {
		goto aG
	}
	ag = v
	bQ = b + 60
	O = 0
	bR = -2147483647
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = O
	r = Fn3393(m, ag, bQ, bR)
	a = m.M
	if O == 0 {
		goto q
	}
	bS = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bS {
		goto q
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bT
	if bT != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
q:
	bU = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bU {
		goto N
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = bV
	if bV != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
N:
	aD = 0
	if r == aD {
		eI = aD
		goto L
	}
	fd = m.G26
	if r == fd {
		goto O
	}
	fe = m.G14
	if r == fe {
		goto O
	}
	ff = m.G5
	if r != ff {
		goto aI
	}
O:
	fg = m.G26
	bY = base.B2i32(r == fg)
aJ:
	bZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bZ {
		goto P
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b0
	if b0 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
P:
	if bY == 0 {
		goto aK
	}
	b1 = m.G26
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < b2 {
		E = b1
		goto d
	}
	b3 = m.G26
	*(*int32)(unsafe.Add(a, uint32(b3))) = b2 + 1
	E = b3
	goto d
aL:
	bK = m.Env.PyErr_Occurred(m)
	a = m.M
	if bK == 0 {
		goto aM
	}
	e8 = m.G20
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	fa = m.Env.PyErr_GivenExceptionMatches(m, bK, e9)
	a = m.M
	if fa == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aM:
	bL = Fn3399(m, aS)
	a = m.M
	if bL == 0 {
		goto M
	}
	v = bL
	goto p
aN:
	if H == 0 {
		goto c
	}
	bI = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bI {
		goto c
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bJ
	if bJ != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto c
r:
	bG = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[58])))
	aS = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[70])))
	e4 = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, e3, aS, e4)
	a = m.M
	if af == 0 {
		goto aL
	}
	bH = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bH {
		v = af
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bH + 1
	v = af
	goto p
I:
	if l2 != 1 {
		goto aF
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	bF = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bF {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bF + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aB
	I = aB
	goto r
J:
	eY = m.G1
	eZ = Fn3498(m, l3, l1+l2<<2, b+56, b+52, l2, aQ, eY+98574)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if eZ < 0 {
		goto aN
	}
	if l2 != 0 {
		I = H
		goto r
	}
	if H != 0 {
		I = H
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aA + 98574
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aA + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aA + 107899
	e0 = m.G16
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = m.Env.PyErr_Format(m, e1, aA+107279, b+32)
	a = m.M
	goto c
aE:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)))
	bE = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bE {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bE + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aR
	goto J
aG:
	aT = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bM {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bM + 1
aQ:
	bN = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bN {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bN + 1
aR:
	bO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bO {
		goto Q
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bP
	if bP != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Q:
	ag = aT
	bQ = b + 56
	O = aU
	bR = 2
	goto aH
s:
	eJ = bC
	eK = 213
	goto K
t:
	i = 0
	j = bB
	k = c
	l = 215
	goto a
i:
	eG = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < eG {
		i = ab
		j = ac
		k = ad
		l = ae
		goto a
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eH
	if eH != 0 {
		i = ab
		j = ac
		k = ad
		l = ae
		goto a
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	i = ab
	j = ac
	k = ad
	l = ae
	goto a
u:
	aa = e
	ab = F
	ac = 0
	ad = c
	ae = 216
	goto i
R:
	if bw == 0 {
		i = bx
		j = by
		k = bz
		l = bA
		goto a
	}
	aa = bw
	ab = bx
	ac = by
	ad = bz
	ae = bA
	goto i
e:
	eE = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eE {
		goto S
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eF
	if eF != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
S:
	bw = V
	bx = Y
	by = Z
	bz = W
	bA = X
	goto R
f:
	dq = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[58])))
	bg = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[71])))
	f8 = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	as = m.Env.X_PyDict_GetItem_KnownHash(m, f7, bg, f8)
	a = m.M
	if as == 0 {
		goto aS
	}
	dr = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dr {
		A = as
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = dr + 1
	A = as
T:
	gc = *(*int32)(unsafe.Add(a, uint32(A)+4))
	gd = m.G32
	if gc == gd {
		goto aT
	}
	dy = b + 60
	at = A
	S = 0
	dz = -2147483647
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = S
	t = Fn3393(m, at, dy, dz)
	a = m.M
	if S == 0 {
		goto v
	}
	dA = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dA {
		goto v
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dB
	if dB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
v:
	dC = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dC {
		goto U
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dD
	if dD != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
U:
	if t != 0 {
		goto aV
	}
	i = d
	j = 0
	k = c
	l = 218
	goto a
j:
	K = aI
	y = 0
aW:
	if ap != 0 {
		goto aX
	}
	fL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fM = m.G11
	cT = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if fL != fM {
		goto aY
	}
	if cT <= K {
		goto k
	}
	fN = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(fN+K<<2)))
	cU = *(*int32)(unsafe.Add(a, uint32(a8)))
	if cU < 1073741824 {
		cW = cU
		ba = a8
		goto V
	}
	bb = a8
W:
	c1 = K + 1
	F = bb
aZ:
	if y == 0 {
		goto w
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < c2 {
		goto w
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = c3
	if c3 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
w:
	c4 = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[58])))
	bc = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[70])))
	fS = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, fR, bc, fS)
	a = m.M
	if aq == 0 {
		goto a0
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < c5 {
		z = aq
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = c5 + 1
	z = aq
X:
	fW = *(*int32)(unsafe.Add(a, uint32(z)+4))
	fX = m.G32
	if fW == fX {
		goto a1
	}
	dc = -2147483647
	ar = z
	R = 0
	dd = b + 60
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = R
	s = Fn3393(m, ar, dd, dc)
	a = m.M
	if R == 0 {
		goto x
	}
	de = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < de {
		goto x
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = df
	if df != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
x:
	dg = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dg {
		goto Y
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dh
	if dh != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
Y:
	if s == 0 {
		goto u
	}
	fY = m.G26
	if s == fY {
		goto Z
	}
	fZ = m.G14
	if s == fZ {
		goto Z
	}
	f0 = m.G5
	if s != f0 {
		goto a3
	}
Z:
	f1 = m.G26
	dk = base.B2i32(s == f1)
a4:
	dl = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dl {
		goto aa
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dm
	if dm != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aa:
	if dk == 0 {
		K = c1
		y = F
		goto aW
	}
	f2 = m.G26
	dn = *(*int32)(unsafe.Add(a, uint32(f2)))
	if 1073741823 < dn {
		goto a5
	}
	f3 = m.G26
	*(*int32)(unsafe.Add(a, uint32(f3))) = dn + 1
a5:
	do = *(*int32)(unsafe.Add(a, uint32(e)))
	bf = 0
	f4 = m.G26
	if do <= 1073741823 {
		goto a6
	}
	n = f4
	o = F
	p = bf
	q = c
	goto b
ab:
	if 1073741823 < a7 {
		e = aF
		aI = aG
		ap = aH
		goto j
	}
	cS = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cS
	if cS != 0 {
		e = aF
		aI = aG
		ap = aH
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	e = aF
	aI = aG
	ap = aH
	goto j
a7:
	fJ = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(fJ)+112))
	if cR != 0 {
		goto a8
	}
	V = aE
	G = g
	W = c
	X = cK
	Y = cL
	Z = 0
	goto e
ac:
	cQ = 0
	V = cQ
	G = cM
	W = cN
	X = cO
	Y = cP
	Z = cQ
	goto e
aI:
	bW = 0
	bX = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if bW <= bX {
		bY = bX
		goto aJ
	}
	cM = r
	cN = bW
	cO = 211
	cP = 0
	goto ac
aK:
	b4 = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[58])))
	aV = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[72])))
	fi = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, fh, aV, fi)
	a = m.M
	if ah == 0 {
		goto a9
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < b5 {
		w = ah
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = b5 + 1
	w = ah
ad:
	fm = *(*int32)(unsafe.Add(a, uint32(w)+4))
	fn = m.G32
	if fm == fn {
		goto ba
	}
	P = 0
	ai = w
	cc = b + 60
	cd = -2147483647
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = P
	c = Fn3393(m, ai, cc, cd)
	a = m.M
	if P == 0 {
		goto y
	}
	ce = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ce {
		goto y
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cf
	if cf != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
y:
	cg = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cg {
		goto ae
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ch
	if ch != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ae:
	J = 0
	if c == J {
		bC = J
		goto s
	}
	ci = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[58])))
	aY = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[73])))
	fp = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, fo, aY, fp)
	a = m.M
	if aj == 0 {
		goto bc
	}
	cj = *(*int32)(unsafe.Add(a, uint32(aj)))
	if cj < 1073741824 {
		goto bd
	}
	if c != aj {
		goto z
	}
g:
	cs = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[58])))
	a4 = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[74])))
	fB = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	an = m.Env.X_PyDict_GetItem_KnownHash(m, fA, a4, fB)
	a = m.M
	if an == 0 {
		goto be
	}
	ct = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ct {
		x = an
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = ct + 1
	x = an
af:
	fF = *(*int32)(unsafe.Add(a, uint32(x)+4))
	fG = m.G32
	if fF == fG {
		goto bf
	}
	ao = x
	cA = b + 60
	Q = 0
	cB = -2147483647
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Q
	g = Fn3393(m, ao, cA, cB)
	a = m.M
	if Q == 0 {
		goto A
	}
	cC = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cC {
		goto A
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cD
	if cD != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
A:
	cE = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cE {
		goto ag
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cF
	if cF != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ag:
	if g != 0 {
		goto bh
	}
	bB = 0
	goto t
a9:
	b6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b6 == 0 {
		goto bi
	}
	fj = m.G20
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = m.Env.PyErr_GivenExceptionMatches(m, b6, fk)
	a = m.M
	if fl == 0 {
		bC = aD
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bi:
	b7 = Fn3399(m, aV)
	a = m.M
	if b7 == 0 {
		bC = aD
		goto s
	}
	w = b7
	goto ad
ba:
	aW = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(w)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < b8 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = b8 + 1
bj:
	b9 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < b9 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = b9 + 1
bk:
	ca = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ca {
		goto ah
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cb
	if cb != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ah:
	P = aX
	ai = aW
	cc = b + 56
	cd = 2
	goto bb
l:
	i = 0
	j = J
	k = c
	l = 214
	goto a
z:
	cn = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[58])))
	a1 = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[75])))
	fv = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	al = m.Env.X_PyDict_GetItem_KnownHash(m, fu, a1, fv)
	a = m.M
	if al == 0 {
		goto bl
	}
	co = *(*int32)(unsafe.Add(a, uint32(al)))
	if co < 1073741824 {
		goto bm
	}
	if c == al {
		goto g
	}
	d = 0
	goto f
ai:
	if 1073741823 < a0 {
		goto aj
	}
	cm = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cm
	if cm != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	if c == ak {
		goto g
	}
	goto z
bc:
	cl = m.Env.PyErr_Occurred(m)
	a = m.M
	if cl == 0 {
		goto bn
	}
	fq = m.G20
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	fs = m.Env.PyErr_GivenExceptionMatches(m, cl, fr)
	a = m.M
	if fs == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bn:
	aZ = Fn3399(m, aY)
	a = m.M
	if aZ == 0 {
		goto l
	}
	ft = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = ft
	ak = aZ
	goto ai
bd:
	ck = cj + 1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ck
	a0 = ck
	ak = aj
	goto ai
aj:
	if c == ak {
		goto g
	}
	goto z
ak:
	if 1073741823 < a3 {
		goto al
	}
	cr = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cr
	if cr != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	if c == am {
		goto g
	}
	d = 0
	goto f
bl:
	cq = m.Env.PyErr_Occurred(m)
	a = m.M
	if cq == 0 {
		goto bo
	}
	fw = m.G20
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	fy = m.Env.PyErr_GivenExceptionMatches(m, cq, fx)
	a = m.M
	if fy == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bo:
	a2 = Fn3399(m, a1)
	a = m.M
	if a2 == 0 {
		goto l
	}
	fz = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = fz
	am = a2
	goto ak
bm:
	cp = co + 1
	*(*int32)(unsafe.Add(a, uint32(al))) = cp
	a3 = cp
	am = al
	goto ak
al:
	if c == am {
		goto g
	}
	d = 0
	goto f
be:
	cu = m.Env.PyErr_Occurred(m)
	a = m.M
	if cu == 0 {
		goto bp
	}
	fC = m.G20
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = m.Env.PyErr_GivenExceptionMatches(m, cu, fD)
	a = m.M
	if fE == 0 {
		bB = J
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bp:
	cv = Fn3399(m, a4)
	a = m.M
	if cv == 0 {
		bB = J
		goto t
	}
	x = cv
	goto af
bf:
	a5 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cw = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < cw {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = cw + 1
bq:
	cx = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < cx {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = cx + 1
br:
	cy = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cy {
		goto am
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cz
	if cz != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
am:
	ao = a5
	cA = b + 56
	Q = a6
	cB = 2
	goto bg
bh:
	cG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fH = m.G11
	if cG == fH {
		goto bs
	}
	fI = m.G13
	if cG != fI {
		goto bt
	}
bs:
	cH = *(*int32)(unsafe.Add(a, uint32(g)))
	if cH <= 1073741823 {
		goto bu
	}
	e = g
	aI = 0
	ap = 0
	goto j
bt:
	cK = 215
	cL = 0
	aE = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if aE != 0 {
		goto a7
	}
	cM = g
	cN = c
	cO = cK
	cP = cL
	goto ac
bu:
	cI = cH + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = cI
	cJ = 0
	aF = g
	a7 = cI
	aG = cJ
	aH = cJ
	goto ab
a8:
	fK = *(*int32)(unsafe.Add(a, uint32(g)))
	aF = aE
	a7 = fK
	aG = -1
	aH = cR
	goto ab
k:
	cZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cZ {
		d = y
		goto f
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c0
	if c0 != 0 {
		d = y
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	d = y
	goto f
aX:
	cX = m.T0[ap].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if cX != 0 {
		c1 = K
		F = cX
		goto aZ
	}
	cY = m.Env.PyErr_Occurred(m)
	a = m.M
	if cY == 0 {
		goto k
	}
	fO = m.G15
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	fQ = Fn3420(m, cY, fP)
	a = m.M
	if fQ != 0 {
		goto bv
	}
	aa = e
	ab = y
	ac = 0
	ad = c
	ae = 215
	goto i
V:
	*(*int32)(unsafe.Add(a, uint32(ba))) = cW + 1
	bb = ba
	goto W
aY:
	if cT <= K {
		goto k
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(e+16+K<<2)))
	cV = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cV {
		bb = a9
		goto W
	}
	cW = cV
	ba = a9
	goto V
bv:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
a0:
	c6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c6 == 0 {
		goto bw
	}
	fT = m.G20
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	fV = m.Env.PyErr_GivenExceptionMatches(m, c6, fU)
	a = m.M
	if fV == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bw:
	c7 = Fn3399(m, bc)
	a = m.M
	if c7 == 0 {
		goto u
	}
	z = c7
	goto X
a1:
	bd = *(*int32)(unsafe.Add(a, uint32(z)+8))
	be = *(*int32)(unsafe.Add(a, uint32(z)+12))
	c8 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < c8 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = c8 + 1
bx:
	c9 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < c9 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = c9 + 1
by:
	da = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < da {
		goto an
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = db
	if db != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
an:
	dc = 2
	ar = bd
	R = be
	dd = b + 56
	goto a2
a3:
	di = 0
	dj = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if di <= dj {
		dk = dj
		goto a4
	}
	V = e
	G = s
	W = c
	X = 216
	Y = F
	Z = di
	goto e
a6:
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dp
	f5 = m.G26
	if dp != 0 {
		n = f5
		o = F
		p = bf
		q = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f6 = m.G26
	n = f6
	o = F
	p = bf
	q = c
	goto b
aS:
	ds = m.Env.PyErr_Occurred(m)
	a = m.M
	if ds == 0 {
		goto ao
	}
	f9 = m.G20
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	gb = m.Env.PyErr_GivenExceptionMatches(m, ds, ga)
	a = m.M
	if gb != 0 {
		goto bz
	}
	i = d
	j = J
	k = c
	l = 218
	goto a
ao:
	dt = Fn3399(m, bg)
	a = m.M
	if dt != 0 {
		A = dt
		goto T
	}
	i = d
	j = J
	k = c
	l = 218
	goto a
bz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ao
aT:
	bh = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(A)+12))
	du = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < du {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = du + 1
bA:
	dv = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < dv {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = dv + 1
bB:
	dw = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dw {
		goto ap
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dx
	if dx != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ap:
	dy = b + 56
	at = bh
	S = bi
	dz = 2
	goto aU
aV:
	ge = m.G26
	if t == ge {
		goto aq
	}
	gf = m.G14
	if t == gf {
		goto aq
	}
	gg = m.G5
	if t != gg {
		goto bC
	}
aq:
	gh = m.G26
	dG = base.B2i32(t == gh)
bD:
	dH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dH {
		goto ar
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dI
	if dI != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ar:
	if dG != 0 {
		goto bE
	}
	aO = 0
B:
	eA = m.G14
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < eB {
		eD = eA
		goto bF
	}
	eC = m.G14
	*(*int32)(unsafe.Add(a, uint32(eC))) = eB + 1
	eD = eC
bF:
	n = eD
	o = d
	p = aO
	q = c
	goto b
bC:
	dE = 0
	dF = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if dE <= dF {
		dG = dF
		goto bD
	}
	bw = t
	bx = d
	by = dE
	bz = c
	bA = 218
	goto R
C:
	i = d
	j = 0
	k = c
	l = 219
	goto a
D:
	V = bu
	G = f
	W = c
	X = bv
	Y = d
	Z = N
	goto e
as:
	bu = 0
	bv = 220
	goto D
bE:
	dJ = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[58])))
	bj = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[74])))
	gj = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	au = m.Env.X_PyDict_GetItem_KnownHash(m, gi, bj, gj)
	a = m.M
	if au == 0 {
		goto bG
	}
	dK = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dK {
		B = au
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = dK + 1
	B = au
at:
	gn = *(*int32)(unsafe.Add(a, uint32(B)+4))
	gp = m.G32
	if gn == gp {
		goto bH
	}
	dR = b + 60
	av = B
	T = 0
	dS = -2147483647
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = T
	h = Fn3393(m, av, dR, dS)
	a = m.M
	if T == 0 {
		goto E
	}
	dT = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dT {
		goto E
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dU
	if dU != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
E:
	dV = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dV {
		goto au
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dW
	if dW != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
au:
	if h == 0 {
		goto C
	}
	dX = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gq = m.G11
	if dX == gq {
		goto bJ
	}
	gr = m.G13
	if dX != gr {
		goto bK
	}
bJ:
	dY = *(*int32)(unsafe.Add(a, uint32(h)))
	if dY <= 1073741823 {
		goto bL
	}
	f = h
	aN = 0
	aw = 0
F:
	C = 0
	L = aN
bM:
	if aw != 0 {
		goto bN
	}
	gu = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gv = m.G11
	d3 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if gu != gv {
		goto bO
	}
	if d3 <= L {
		goto m
	}
	gw = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(gw+L<<2)))
	d4 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if d4 < 1073741824 {
		d6 = d4
		bp = bn
		goto av
	}
	bq = bn
aw:
	N = bq
	eb = L + 1
bP:
	if C == 0 {
		goto G
	}
	ec = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ec {
		goto G
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ed
	if ed != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
G:
	ee = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[58])))
	br = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[76])))
	gB = *(*int32)(unsafe.Add(a, uint32(br)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, gA, br, gB)
	a = m.M
	if ax == 0 {
		goto bQ
	}
	ef = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ef {
		D = ax
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = ef + 1
	D = ax
ax:
	gF = *(*int32)(unsafe.Add(a, uint32(D)+4))
	gG = m.G32
	if gF == gG {
		goto bR
	}
	ay = D
	em = -2147483647
	U = 0
	en = b + 60
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = U
	u = Fn3393(m, ay, en, em)
	a = m.M
	if U == 0 {
		goto H
	}
	eo = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eo {
		goto H
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ep
	if ep != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
H:
	eq = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < eq {
		goto ay
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = er
	if er != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
ay:
	es = 220
	if u != 0 {
		goto bT
	}
	bu = 0
	bv = es
	goto D
bG:
	dL = m.Env.PyErr_Occurred(m)
	a = m.M
	if dL == 0 {
		goto bU
	}
	gk = m.G20
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	gm = m.Env.PyErr_GivenExceptionMatches(m, dL, gl)
	a = m.M
	if gm == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bU:
	dM = Fn3399(m, bj)
	a = m.M
	if dM == 0 {
		goto C
	}
	B = dM
	goto at
bH:
	bk = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(B)+12))
	dN = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < dN {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = dN + 1
bV:
	dO = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < dO {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = dO + 1
bW:
	dP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dP {
		goto az
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dQ
	if dQ != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
az:
	dR = b + 56
	av = bk
	T = bl
	dS = 2
	goto bI
aA:
	if 1073741823 < bm {
		f = aK
		aN = aL
		aw = aM
		goto F
	}
	d2 = bm + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = d2
	if d2 != 0 {
		f = aK
		aN = aL
		aw = aM
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	f = aK
	aN = aL
	aw = aM
	goto F
bK:
	aJ = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if aJ != 0 {
		goto bX
	}
	aa = h
	ab = d
	ac = 0
	ad = c
	ae = 219
	goto i
bL:
	dZ = dY + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = dZ
	d0 = 0
	bm = dZ
	aK = h
	aL = d0
	aM = d0
	goto aA
bX:
	gs = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(gs)+112))
	if d1 == 0 {
		V = h
		G = aJ
		W = c
		X = 219
		Y = d
		Z = 0
		goto e
	}
	gt = *(*int32)(unsafe.Add(a, uint32(h)))
	bm = gt
	aK = aJ
	aL = -1
	aM = d1
	goto aA
bY:
	gL = m.G26
	ex = *(*int32)(unsafe.Add(a, uint32(gL)))
	if 1073741823 < ex {
		goto bZ
	}
	gM = m.G26
	*(*int32)(unsafe.Add(a, uint32(gM))) = ex + 1
bZ:
	ey = *(*int32)(unsafe.Add(a, uint32(f)))
	gN = m.G26
	if 1073741823 < ey {
		n = gN
		o = d
		p = N
		q = c
		goto b
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ez
	gO = m.G26
	if ez != 0 {
		n = gO
		o = d
		p = N
		q = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	gP = m.G26
	n = gP
	o = d
	p = N
	q = c
	goto b
m:
	d9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < d9 {
		aO = C
		goto B
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ea
	if ea != 0 {
		aO = C
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	aO = C
	goto B
bN:
	d7 = m.T0[aw].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if d7 != 0 {
		N = d7
		eb = L
		goto bP
	}
	d8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d8 == 0 {
		goto m
	}
	gx = m.G15
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	gz = Fn3420(m, d8, gy)
	a = m.M
	if gz != 0 {
		goto b0
	}
	V = 0
	G = f
	W = c
	X = 219
	Y = d
	Z = C
	goto e
av:
	*(*int32)(unsafe.Add(a, uint32(bp))) = d6 + 1
	bq = bp
	goto aw
bO:
	if d3 <= L {
		goto m
	}
	bo = *(*int32)(unsafe.Add(a, uint32(f+16+L<<2)))
	d5 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < d5 {
		bq = bo
		goto aw
	}
	d6 = d5
	bp = bo
	goto av
b0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
bQ:
	eg = m.Env.PyErr_Occurred(m)
	a = m.M
	if eg == 0 {
		goto b1
	}
	gC = m.G20
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = m.Env.PyErr_GivenExceptionMatches(m, eg, gD)
	a = m.M
	if gE == 0 {
		goto as
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b1:
	eh = Fn3399(m, br)
	a = m.M
	if eh == 0 {
		goto as
	}
	D = eh
	goto ax
bR:
	bs = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(D)+12))
	ei = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < ei {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = ei + 1
b2:
	ej = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < ej {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = ej + 1
b3:
	ek = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ek {
		goto aB
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = el
	if el != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aB:
	ay = bs
	em = 2
	U = bt
	en = b + 56
	goto bS
bT:
	gH = m.G26
	if u == gH {
		goto aC
	}
	gI = m.G14
	if u == gI {
		goto aC
	}
	gJ = m.G5
	if u != gJ {
		goto b4
	}
aC:
	gK = m.G26
	eu = base.B2i32(u == gK)
b5:
	ev = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ev {
		goto aD
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ew
	if ew != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aD:
	if eu == 0 {
		C = N
		L = eb
		goto bM
	}
	goto bY
b4:
	et = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if et < 0 {
		bu = u
		bv = es
		goto D
	}
	eu = et
	goto b5
}
func Fn3797(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, q, r, s, t, u, v, w, x, y, z, A, B, d, C, D int32
	var E, F, G, H, I, e, J, K, L, f, N, O, P, g, Q, R int32
	var S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah int32
	var ai, aj, ak, al, am, an, h, ao, ap, aq, i, ar, as, at, j, au int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK int32
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int32
	var a1, a2, a3, a4, a5, a6, k, a7, a8, a9, ba, bb, bc, bd, be, bf int32
	var bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv int32
	var bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL int32
	var bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, c int32
	var b1, l, b2, b3, n, o, p int32
	b = m.Env.X_PyDict_NewPresized(m, int32(39))
	a = m.M
	if b == 0 {
		goto b
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[77])))
	s = m.G5
	t = m.Env.PyDict_SetItem(m, b, r, s)
	a = m.M
	if t < 0 {
		goto a
	}
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[78])))
	w = m.G14
	x = m.Env.PyDict_SetItem(m, b, v, w)
	a = m.M
	if x < 0 {
		goto a
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[79])))
	A = m.G5
	B = m.Env.PyDict_SetItem(m, b, z, A)
	a = m.M
	if B < 0 {
		goto a
	}
	d = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[80])))
	D = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[81])))
	E = m.Env.PyDict_SetItem(m, b, C, D)
	a = m.M
	if E < 0 {
		goto a
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[82])))
	H = m.G5
	I = m.Env.PyDict_SetItem(m, b, G, H)
	a = m.M
	if I < 0 {
		goto a
	}
	e = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[83])))
	K = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[84])))
	L = m.Env.PyDict_SetItem(m, b, J, K)
	a = m.M
	if L < 0 {
		goto a
	}
	f = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[85])))
	O = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[86])))
	P = m.Env.PyDict_SetItem(m, b, N, O)
	a = m.M
	if P < 0 {
		goto a
	}
	g = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[87])))
	R = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[88])))
	S = m.Env.PyDict_SetItem(m, b, Q, R)
	a = m.M
	if S < 0 {
		goto a
	}
	T = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[89])))
	V = m.G5
	W = m.Env.PyDict_SetItem(m, b, U, V)
	a = m.M
	if W < 0 {
		goto a
	}
	X = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[90])))
	Z = m.G5
	aa = m.Env.PyDict_SetItem(m, b, Y, Z)
	a = m.M
	if aa < 0 {
		goto a
	}
	ab = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[91])))
	ad = m.G5
	ae = m.Env.PyDict_SetItem(m, b, ac, ad)
	a = m.M
	if ae < 0 {
		goto a
	}
	af = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[92])))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	aj = m.Env.PyDict_SetItem(m, b, ag, ai)
	a = m.M
	if aj < 0 {
		goto a
	}
	ak = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[93])))
	am = m.G26
	an = m.Env.PyDict_SetItem(m, b, al, am)
	a = m.M
	if an < 0 {
		goto a
	}
	h = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[94])))
	ap = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[95])))
	aq = m.Env.PyDict_SetItem(m, b, ao, ap)
	a = m.M
	if aq < 0 {
		goto a
	}
	i = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[96])))
	as = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[97])))
	at = m.Env.PyDict_SetItem(m, b, ar, as)
	a = m.M
	if at < 0 {
		goto a
	}
	j = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[98])))
	av = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[99])))
	aw = m.Env.PyDict_SetItem(m, b, au, av)
	a = m.M
	if aw < 0 {
		goto a
	}
	ax = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[100])))
	az = m.G5
	aA = m.Env.PyDict_SetItem(m, b, ay, az)
	a = m.M
	if aA < 0 {
		goto a
	}
	aB = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[101])))
	aD = m.G5
	aE = m.Env.PyDict_SetItem(m, b, aC, aD)
	a = m.M
	if aE < 0 {
		goto a
	}
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[102])))
	aH = m.G5
	aI = m.Env.PyDict_SetItem(m, b, aG, aH)
	a = m.M
	if aI < 0 {
		goto a
	}
	aJ = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[103])))
	aL = m.G5
	aM = m.Env.PyDict_SetItem(m, b, aK, aL)
	a = m.M
	if aM < 0 {
		goto a
	}
	aN = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[104])))
	aP = m.G5
	aQ = m.Env.PyDict_SetItem(m, b, aO, aP)
	a = m.M
	if aQ < 0 {
		goto a
	}
	aR = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[105])))
	aT = m.G5
	aU = m.Env.PyDict_SetItem(m, b, aS, aT)
	a = m.M
	if aU < 0 {
		goto a
	}
	aV = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[106])))
	aX = m.G5
	aY = m.Env.PyDict_SetItem(m, b, aW, aX)
	a = m.M
	if aY < 0 {
		goto a
	}
	aZ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[107])))
	a1 = m.G5
	a2 = m.Env.PyDict_SetItem(m, b, a0, a1)
	a = m.M
	if a2 < 0 {
		goto a
	}
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[108])))
	a5 = m.G5
	a6 = m.Env.PyDict_SetItem(m, b, a4, a5)
	a = m.M
	if a6 < 0 {
		goto a
	}
	k = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[109])))
	a8 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[84])))
	a9 = m.Env.PyDict_SetItem(m, b, a7, a8)
	a = m.M
	if a9 < 0 {
		goto a
	}
	ba = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[110])))
	bc = m.G26
	bd = m.Env.PyDict_SetItem(m, b, bb, bc)
	a = m.M
	if bd < 0 {
		goto a
	}
	be = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[111])))
	bg = m.G5
	bh = m.Env.PyDict_SetItem(m, b, bf, bg)
	a = m.M
	if bh < 0 {
		goto a
	}
	bi = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[112])))
	bk = m.G5
	bl = m.Env.PyDict_SetItem(m, b, bj, bk)
	a = m.M
	if bl < 0 {
		goto a
	}
	bm = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[113])))
	bo = m.G5
	bp = m.Env.PyDict_SetItem(m, b, bn, bo)
	a = m.M
	if bp < 0 {
		goto a
	}
	bq = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[114])))
	bs = m.G5
	bt = m.Env.PyDict_SetItem(m, b, br, bs)
	a = m.M
	if bt < 0 {
		goto a
	}
	bu = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[115])))
	bw = m.G26
	bx = m.Env.PyDict_SetItem(m, b, bv, bw)
	a = m.M
	if bx < 0 {
		goto a
	}
	by = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[116])))
	bA = m.G5
	bB = m.Env.PyDict_SetItem(m, b, bz, bA)
	a = m.M
	if bB < 0 {
		goto a
	}
	bC = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[117])))
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	bG = m.Env.PyDict_SetItem(m, b, bD, bF)
	a = m.M
	if bG < 0 {
		goto a
	}
	bH = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[118])))
	bJ = m.G26
	bK = m.Env.PyDict_SetItem(m, b, bI, bJ)
	a = m.M
	if bK < 0 {
		goto a
	}
	bL = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[119])))
	bN = m.G5
	bO = m.Env.PyDict_SetItem(m, b, bM, bN)
	a = m.M
	if bO < 0 {
		goto a
	}
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[120])))
	bR = m.G26
	bS = m.Env.PyDict_SetItem(m, b, bQ, bR)
	a = m.M
	if bS < 0 {
		goto a
	}
	bT = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[121])))
	bV = m.G5
	bW = m.Env.PyDict_SetItem(m, b, bU, bV)
	a = m.M
	if bW < 0 {
		goto a
	}
	bX = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[122])))
	bZ = m.G5
	b0 = m.Env.PyDict_SetItem(m, b, bY, bZ)
	a = m.M
	if b0 < 0 {
		goto a
	}
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto a
	}
	b1 = m.G5
	l = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < l {
		goto c
	}
	b2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b2))) = l + 1
c:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	b3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b3
	return c
b:
	p = m.G1
	Fn3811(m, p+88356, 74, p+1634)
	a = m.M
	return 0
a:
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto b
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
}
func Fn4953(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bz, eW, b, eX, a8, a9, bA, eY, eZ, K, aM, e0, e1, e2, aN, bB int32
	var ap, bC, d, bD, aO, e3, e4, e5, bE, bF, e, L, bG, f, V, bH int32
	var g, aq, aP, i, aQ, k, ba, j, bI, bJ, e6, bK, bL, bM, bN, n int32
	var W, bb, e7, bO, e8, e9, fa, c, bP, bQ, bR, fb, bc, fc, ar, bS int32
	var bT, fd, fe, ff, bU, l, fg, fh, aR, N, bV, bW, bX, bY, fi, bZ int32
	var bd, fj, b0, b1, O, as, b2, at, b3, h, b4, b5, b6, b7, b8, b9 int32
	var ca, cb, cc, cd, aS, ce, fk, fl, cf, cg, ch, fm, ci, fn, cj, fo int32
	var fp, X, fq, fr, aT, ck, cl, cm, cn, co, cp, cq, fs, cr, ft, cs int32
	var fu, fv, Y, fw, fx, aU, ct, cu, cv, cw, cx, cy, cz, fy, cA, fz int32
	var cB, fA, fB, Z, fC, fD, aV, cC, cD, cE, cF, cG, cH, cI, fE, cJ int32
	var fF, cK, fG, fH, aa, fI, fJ, aW, cL, cM, cN, cO, cP, cQ, fK, cR int32
	var fL, cS, fM, fN, ab, cT, cU, fO, fP, ac, cV, cW, fQ, cX, cY, cZ int32
	var P, Q, c0, fR, be, fS, au, c1, c2, fT, fU, fV, c3, o, fW, fX int32
	var bf, bg, c4, c5, c6, c7, av, ad, c8, c9, da, R, db, dc, dd, de int32
	var df, dg, dh, fY, bh, fZ, aw, di, dj, f0, f1, f2, dk, p, f3, f4 int32
	var bi, bj, dl, dm, dn, do, ax, ae, dp, dq, dr, af, ds, dt, du, dv int32
	var dw, dx, dy, f5, bk, f6, ay, dz, dA, f7, f8, f9, dB, q, ga, gb int32
	var bl, bm, dC, dD, dE, dF, az, ag, dG, dH, dI, ah, dJ, dK, dL, dM int32
	var dN, dO, dP, gc, bn, gd, aA, dQ, dR, ge, gf, gg, dS, r, gh, gi int32
	var bo, bp, dT, dU, dV, dW, aB, ai, dX, dY, dZ, aj, d0, d1, d2, d3 int32
	var d4, d5, ak, al, d6, d7, d8, d9, ea, am, an, ao, eb, ec, ed, ee int32
	var ef, eg, eh, aX, aY, aZ, a0, a1, a2, a3, a4, ei, ej, s, t, u int32
	var v, w, x, y, ek, el, em, en, eo, ep, eq, er, es, a5, et, eu int32
	var ev, S, T, U, ew, ex, ey, ez, z, A, B, C, D, E, F, G int32
	var H, I, eA, bq, br, bs, bt, bu, bv, bw, bx, by, aC, aD, aE, aF int32
	var a6, aG, aH, aI, aJ, aK, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK int32
	var eL, eM, eN, eO, eP, eQ, eR, eS, J, a7, eT, eU, eV, aL int32
	var gj int64
	_, _ = e2, e5
	bz = 0
	eW = m.G0
	b = eW - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bz
	eX = m.G1
	gj = *(*int64)(unsafe.Add(a, uint32(eX)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gj
	if l3 == bz {
		goto D
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a8 < 0 {
		goto d
	}
	if a8 == 0 {
		goto D
	}
	switch l2 {
	case 0:
		goto E
	case 1:
		goto ax
	default:
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	aO = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aO + 21479
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aO + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aO + 107899
	e3 = m.G16
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	e5 = m.Env.PyErr_Format(m, e4, aO+107279, b)
	a = m.M
d:
	eV = m.G1
	Fn4659(m, eV+21452, 237, eV+1823)
	a = m.M
	aL = 0
f:
	m.G0 = b + 80
	return aL
e:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if a7 == 0 {
		aL = J
		goto f
	}
	eT = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < eT {
		aL = J
		goto f
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = eU
	if eU != 0 {
		aL = J
		goto f
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	aL = J
	goto f
az:
	e = m.Env.PyList_New(m, int32(0))
	a = m.M
	if e != 0 {
		goto aA
	}
	L = 0
	z = L
	A = L
	B = bC
	C = 239
	D = d
	E = L
	F = L
	G = L
	H = L
	I = L
b:
	eA = m.G1
	Fn4659(m, eA+21452, C, eA+1823)
	a = m.M
	bq = z
	br = A
	bs = B
	bt = D
	bu = E
	bv = F
	bw = G
	bx = H
	by = I
F:
	aC = bq
	aD = br
	aE = bs
	aF = 0
	a6 = bt
	aG = bu
	aH = bv
	aI = bw
	aJ = bx
	aK = by
aB:
	eB = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < eB {
		goto G
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = eC
	if eC != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
G:
	if aG == 0 {
		goto i
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eD {
		goto i
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eE
	if eE != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
i:
	if aK == 0 {
		goto j
	}
	eF = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eF {
		goto j
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eG
	if eG != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
j:
	if aJ == 0 {
		goto k
	}
	eH = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eH {
		goto k
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eI
	if eI != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
k:
	if aI == 0 {
		goto l
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eJ {
		goto l
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eK
	if eK != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
l:
	if aH == 0 {
		goto m
	}
	eL = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eL {
		goto m
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eM
	if eM != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
m:
	if aC == 0 {
		goto n
	}
	eN = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < eN {
		goto n
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = eO
	if eO != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
n:
	if aD == 0 {
		goto o
	}
	eP = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eP {
		goto o
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = eQ
	if eQ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
o:
	if aE == 0 {
		J = aF
		goto e
	}
	eR = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < eR {
		J = aF
		goto e
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = eS
	if eS != 0 {
		J = aF
		goto e
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	J = aF
	goto e
aC:
	if K == 0 {
		goto d
	}
	bE = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bE {
		goto d
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bF
	if bF != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto d
p:
	bC = 0
	d = m.Env.PyList_New(m, bC)
	a = m.M
	if d != 0 {
		goto az
	}
	bD = m.G1
	Fn4659(m, bD+21452, 238, bD+1823)
	a = m.M
	J = 0
	goto e
D:
	if l2 != 1 {
		goto ay
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	bB = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bB {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bB + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aN
	ap = aN
	goto p
E:
	eY = m.G1
	eZ = Fn4926(m, l3, l1+l2<<2, b+64, b+60, l2, a8, eY+21479)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if eZ < 0 {
		goto aC
	}
	if l2 != 0 {
		ap = K
		goto p
	}
	if K != 0 {
		ap = K
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aM = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aM + 21479
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aM + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aM + 107899
	e0 = m.G16
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = m.Env.PyErr_Format(m, e1, aM+107279, b+32)
	a = m.M
	goto d
ax:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bA = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < bA {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = bA + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a9
	goto E
aA:
	bG = 0
	f = m.Env.PyList_New(m, bG)
	a = m.M
	if f == 0 {
		V = 0
		z = V
		A = V
		B = bG
		C = 240
		D = d
		E = e
		F = V
		G = V
		H = V
		I = V
		goto b
	}
	bH = 0
	g = m.Env.PyList_New(m, bH)
	a = m.M
	if g == 0 {
		aq = 0
		z = aq
		A = aq
		B = bH
		C = 241
		D = d
		E = e
		F = aq
		G = aq
		H = aq
		I = f
		goto b
	}
	aP = 0
	i = m.Env.PyList_New(m, aP)
	a = m.M
	if i == 0 {
		aQ = 0
		z = aQ
		A = aQ
		B = aP
		C = 242
		D = d
		E = e
		F = aQ
		G = aQ
		H = g
		I = f
		goto b
	}
	k = m.Env.PyDict_New(m)
	a = m.M
	if k == 0 {
		ba = 0
		z = ba
		A = ba
		B = aP
		C = 243
		D = d
		E = e
		F = ba
		G = i
		H = g
		I = f
		goto b
	}
	j = m.Env.PyList_New(m, int32(1))
	a = m.M
	if j == 0 {
		bI = 0
		z = bI
		A = bI
		B = aP
		C = 244
		D = d
		E = e
		F = k
		G = i
		H = g
		I = f
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bJ {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bJ + 1
aF:
	e6 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(e6))) = ap
	bK = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if bK != 0 {
		goto aG
	}
	bL = 0
	P = bL
	Q = bL
aH:
	c0 = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[124])))
	be = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[125])))
	fS = *(*int32)(unsafe.Add(a, uint32(be)+12))
	au = m.Env.X_PyDict_GetItem_KnownHash(m, fR, be, fS)
	a = m.M
	if au == 0 {
		goto aI
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < c1 {
		o = au
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = c1 + 1
	o = au
H:
	fW = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fX = m.G32
	if fW == fX {
		goto aJ
	}
	av = o
	ad = 0
	c8 = b + 68
	c9 = -2147483647
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	da = 0
	R = Fn4655(m, av, c8, c9, da)
	a = m.M
	if ad == da {
		goto q
	}
	db = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < db {
		goto q
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dc
	if dc != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
q:
	dd = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dd {
		goto I
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = de
	if de != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
I:
	if R == 0 {
		goto r
	}
	df = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < df {
		goto J
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dg
	if dg != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
J:
	dh = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[124])))
	bh = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[125])))
	fZ = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, fY, bh, fZ)
	a = m.M
	if aw == 0 {
		goto aL
	}
	di = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < di {
		p = aw
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = di + 1
	p = aw
K:
	f3 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	f4 = m.G32
	if f3 == f4 {
		goto aM
	}
	ax = p
	ae = 0
	dp = b + 68
	dq = -2147483647
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	dr = 0
	af = Fn4655(m, ax, dp, dq, dr)
	a = m.M
	if ae == dr {
		goto s
	}
	ds = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ds {
		goto s
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dt
	if dt != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
s:
	du = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < du {
		goto L
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dv
	if dv != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
L:
	if af == 0 {
		goto t
	}
	dw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dw {
		goto M
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dx
	if dx != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
M:
	dy = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[124])))
	bk = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[125])))
	f6 = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	ay = m.Env.X_PyDict_GetItem_KnownHash(m, f5, bk, f6)
	a = m.M
	if ay == 0 {
		goto aO
	}
	dz = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dz {
		q = ay
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = dz + 1
	q = ay
N:
	ga = *(*int32)(unsafe.Add(a, uint32(q)+4))
	gb = m.G32
	if ga == gb {
		goto aP
	}
	az = q
	ag = 0
	dG = b + 68
	dH = -2147483647
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ag
	dI = 0
	ah = Fn4655(m, az, dG, dH, dI)
	a = m.M
	if ag == dI {
		goto u
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dJ {
		goto u
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dK
	if dK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
u:
	dL = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dL {
		goto O
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dM
	if dM != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
O:
	if ah == 0 {
		goto v
	}
	dN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dN {
		goto P
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dO
	if dO != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
P:
	dP = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[124])))
	bn = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[125])))
	gd = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, gc, bn, gd)
	a = m.M
	if aA == 0 {
		goto aR
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dQ {
		r = aA
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = dQ + 1
	r = aA
Q:
	gh = *(*int32)(unsafe.Add(a, uint32(r)+4))
	gi = m.G32
	if gh == gi {
		goto aS
	}
	aB = r
	ai = 0
	dX = b + 68
	dY = -2147483647
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	dZ = 0
	aj = Fn4655(m, aB, dX, dY, dZ)
	a = m.M
	if ai == dZ {
		goto w
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < d0 {
		goto w
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = d1
	if d1 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
w:
	d2 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < d2 {
		goto R
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = d3
	if d3 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
R:
	if aj == 0 {
		goto x
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < d4 {
		goto S
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = d5
	if d5 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
S:
	ak = Fn4954(m, R, af)
	a = m.M
	if ak != 0 {
		goto aU
	}
	ed = 263
	ee = aj
aV:
	ef = ed
	eg = ee
	eh = ah
aW:
	z = j
	A = Q
	B = P
	C = ef
	D = R
	E = af
	F = k
	G = i
	H = eg
	I = eh
	goto b
T:
	ez = m.G1
	Fn4659(m, ez+21452, ey, ez+1823)
	a = m.M
	bq = j
	br = ew
	bs = ex
	bt = d
	bu = e
	bv = k
	bw = i
	bx = g
	by = f
	goto F
c:
	ew = S
	ex = T
	ey = U
	goto T
y:
	S = c
	T = n
	U = 247
	goto c
U:
	et = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < et {
		goto V
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = eu
	if eu != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
V:
	ev = m.G1
	Fn4659(m, ev+21452, eo, ev+1823)
	a = m.M
	bq = j
	br = em
	bs = en
	bt = ep
	bu = eq
	bv = k
	bw = i
	bx = er
	by = es
	goto F
W:
	em = c
	en = h
	eo = ek
	ep = d
	eq = e
	er = g
	es = f
	a5 = el
	goto U
a:
	z = j
	A = t
	B = s
	C = u
	D = v
	E = w
	F = k
	G = i
	H = x
	I = y
	goto b
X:
	ei = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < ei {
		s = aX
		t = aY
		u = a0
		v = a1
		w = a2
		x = a3
		y = a4
		goto a
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ej
	if ej != 0 {
		s = aX
		t = aY
		u = a0
		v = a1
		w = a2
		x = a3
		y = a4
		goto a
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	s = aX
	t = aY
	u = a0
	v = a1
	w = a2
	x = a3
	y = a4
	goto a
r:
	S = Q
	T = P
	U = 259
	goto c
t:
	z = j
	A = Q
	B = P
	C = 260
	D = R
	E = e
	F = k
	G = i
	H = g
	I = f
	goto b
v:
	ef = 261
	eg = g
	eh = f
	goto aW
x:
	ed = 262
	ee = g
	goto aV
z:
	aC = j
	aD = Q
	aE = P
	aF = d8
	a6 = R
	aG = af
	aH = k
	aI = i
	aJ = aj
	aK = ah
	goto aB
g:
	eb = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eb {
		S = c
		T = an
		U = ao
		goto c
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ec
	if ec != 0 {
		S = c
		T = an
		U = ao
		goto c
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	S = c
	T = an
	U = ao
	goto c
aG:
	bM = b + 68
	bN = 0
	n = bN
	W = bN
	bb = bK
aX:
	e7 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if bb <= e7>>1 {
		goto aY
	}
	bO = bb + -1
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bO
	e8 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	e9 = *(*int32)(unsafe.Add(a, uint32(e8+bO<<2)))
	c = e9
aZ:
	if c != 0 {
		goto a0
	}
	ew = W
	ex = n
	ey = 246
	goto T
a1:
	P = h
	Q = c
	goto aH
aY:
	fa = Fn4936(m, j)
	a = m.M
	c = fa
	goto aZ
a0:
	if W == 0 {
		goto A
	}
	bP = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bP {
		goto A
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bQ
	if bQ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
A:
	bR = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[124])))
	bc = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[126])))
	fc = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	ar = m.Env.X_PyDict_GetItem_KnownHash(m, fb, bc, fc)
	a = m.M
	if ar == 0 {
		goto a2
	}
	bS = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bS {
		l = ar
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bS + 1
	l = ar
Y:
	fg = *(*int32)(unsafe.Add(a, uint32(l)+4))
	fh = m.G32
	if fg != fh {
		goto a3
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l)+8))
	N = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bV {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bV + 1
a4:
	bW = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bW {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bW + 1
a5:
	bX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bX {
		goto Z
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bY
	if bY != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	fi = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[127])))
	if bZ == 0 {
		goto a6
	}
	b1 = b + 64
	O = bZ
	as = aR
	b2 = 1
	at = N
a7:
	b3 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b3 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = b3 + 1
a8:
	h = m.Env.PyObject_Vectorcall(m, as, b1, b2, O)
	a = m.M
	if at == 0 {
		goto B
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < b4 {
		goto B
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = b5
	if b5 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
B:
	b6 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b6 {
		goto aa
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b7
	if b7 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aa:
	b8 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < b8 {
		goto ab
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = b9
	if b9 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
ab:
	if h == 0 {
		goto y
	}
	if n == 0 {
		goto C
	}
	ca = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ca {
		goto C
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cb
	if cb != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
C:
	cc = m.Env.PySequence_Contains(m, i, h)
	a = m.M
	if 0 <= cc {
		goto a9
	}
	S = c
	T = h
	U = 251
	goto c
a2:
	bT = m.Env.PyErr_Occurred(m)
	a = m.M
	if bT == 0 {
		goto ba
	}
	fd = m.G20
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = m.Env.PyErr_GivenExceptionMatches(m, bT, fe)
	a = m.M
	if ff == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ba:
	bU = Fn4666(m, bc)
	a = m.M
	if bU == 0 {
		goto y
	}
	l = bU
	goto Y
h:
	cZ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if cZ != 0 {
		n = h
		W = c
		bb = cZ
		goto aX
	}
	goto a1
ac:
	ch = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ch {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ch + 1
bb:
	fm = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[128])))
	fn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(fn)+72))
	if cj == 0 {
		goto bc
	}
	fo = m.T0[cj].(func(*base.Module, int32, int32) int32)(m, c, ci)
	a = m.M
	X = fo
bd:
	if X != 0 {
		goto be
	}
	am = d
	an = h
	ao = 254
	goto g
bf:
	am = l
	an = n
	ao = 247
	goto g
a6:
	cf = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cf {
		goto ad
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cg
	if cg != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ad:
	am = aR
	an = n
	ao = 247
	goto g
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bd
	fj = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[127])))
	if b0 == bd {
		goto bf
	}
	b1 = bM
	O = b0
	as = l
	b2 = -2147483648
	at = bd
	goto a7
a9:
	if cc == 1 {
		goto h
	}
	cd = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if cd <= aS {
		goto ae
	}
	if aS <= cd>>1 {
		goto ae
	}
	ce = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ce {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ce + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aS + 1
	fk = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(fk+aS<<2))) = h
	goto ac
ae:
	fl = m.Env.PyList_Append(m, i, h)
	a = m.M
	if fl != -1 {
		goto ac
	}
	S = c
	T = h
	U = 253
	goto c
bc:
	fp = m.Env.PyObject_GetAttr(m, c, ci)
	a = m.M
	X = fp
	goto bd
be:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	fq = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	aT = m.Env.PyObject_VectorcallMethod(m, fr, b+64, int32(-2147483646), int32(0))
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ck {
		goto af
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cl
	if cl != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
af:
	cm = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cm {
		goto ag
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cn
	if cn != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ag:
	if aT == 0 {
		s = h
		t = c
		u = 254
		v = d
		w = e
		x = g
		y = f
		goto a
	}
	co = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < co {
		goto ah
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = cp
	if cp != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
ah:
	cq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cq {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cq + 1
bh:
	fs = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[130])))
	ft = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(ft)+72))
	if cs == 0 {
		goto bi
	}
	fu = m.T0[cs].(func(*base.Module, int32, int32) int32)(m, c, cr)
	a = m.M
	Y = fu
bj:
	if Y != 0 {
		goto bk
	}
	ek = 255
	el = e
	goto W
bi:
	fv = m.Env.PyObject_GetAttr(m, c, cr)
	a = m.M
	Y = fv
	goto bj
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Y
	fw = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	aU = m.Env.PyObject_VectorcallMethod(m, fx, b+64, int32(-2147483646), int32(0))
	a = m.M
	ct = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ct {
		goto ai
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cu
	if cu != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ai:
	cv = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cv {
		goto aj
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cw
	if cw != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aj:
	if aU == 0 {
		s = h
		t = c
		u = 255
		v = d
		w = e
		x = g
		y = f
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < cx {
		goto ak
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = cy
	if cy != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
ak:
	cz = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cz {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cz + 1
bl:
	fy = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[131])))
	fz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(fz)+72))
	if cB == 0 {
		goto bm
	}
	fA = m.T0[cB].(func(*base.Module, int32, int32) int32)(m, c, cA)
	a = m.M
	Z = fA
bn:
	if Z != 0 {
		goto bo
	}
	am = f
	an = h
	ao = 256
	goto g
bm:
	fB = m.Env.PyObject_GetAttr(m, c, cA)
	a = m.M
	Z = fB
	goto bn
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Z
	fC = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	aV = m.Env.PyObject_VectorcallMethod(m, fD, b+64, int32(-2147483646), int32(0))
	a = m.M
	cC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cC {
		goto al
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cD
	if cD != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
al:
	cE = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cE {
		goto am
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cF
	if cF != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
am:
	if aV == 0 {
		s = h
		t = c
		u = 256
		v = d
		w = e
		x = g
		y = f
		goto a
	}
	cG = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < cG {
		goto an
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = cH
	if cH != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
an:
	cI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cI {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cI + 1
bp:
	fE = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[132])))
	fF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(fF)+72))
	if cK == 0 {
		goto bq
	}
	fG = m.T0[cK].(func(*base.Module, int32, int32) int32)(m, c, cJ)
	a = m.M
	aa = fG
br:
	if aa != 0 {
		goto bs
	}
	ek = 257
	el = g
	goto W
bq:
	fH = m.Env.PyObject_GetAttr(m, c, cJ)
	a = m.M
	aa = fH
	goto br
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	fI = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	aW = m.Env.PyObject_VectorcallMethod(m, fJ, b+64, int32(-2147483646), int32(0))
	a = m.M
	cL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cL {
		goto ao
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cM
	if cM != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ao:
	cN = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cN {
		goto ap
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cO
	if cO != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ap:
	if aW == 0 {
		s = h
		t = c
		u = 257
		v = d
		w = e
		x = g
		y = f
		goto a
	}
	cP = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cP {
		goto aq
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = cQ
	if cQ != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aq:
	fK = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[133])))
	fL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(fL)+72))
	if cS == 0 {
		goto bt
	}
	fM = m.T0[cS].(func(*base.Module, int32, int32) int32)(m, c, cR)
	a = m.M
	ab = fM
bu:
	cT = 258
	if ab == 0 {
		s = h
		t = c
		u = cT
		v = d
		w = e
		x = g
		y = f
		goto a
	}
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cU
	fO = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ab
	ac = Fn4655(m, fP, bM, -2147483647, cU)
	a = m.M
	cV = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cV {
		goto ar
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cW
	if cW != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ar:
	if ac == 0 {
		s = h
		t = c
		u = cT
		v = d
		w = e
		x = g
		y = f
		goto a
	}
	fQ = m.Env.PyList_Extend(m, j, ac)
	a = m.M
	if fQ != -1 {
		goto bv
	}
	aX = h
	aY = c
	aZ = ac
	a0 = 258
	a1 = d
	a2 = e
	a3 = g
	a4 = f
	goto X
bt:
	fN = m.Env.PyObject_GetAttr(m, c, cR)
	a = m.M
	ab = fN
	goto bu
bv:
	cX = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cX {
		goto h
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cY
	if cY != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	goto h
aI:
	c2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c2 == 0 {
		goto bw
	}
	fT = m.G20
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	fV = m.Env.PyErr_GivenExceptionMatches(m, c2, fU)
	a = m.M
	if fV == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bw:
	c3 = Fn4666(m, be)
	a = m.M
	if c3 == 0 {
		goto r
	}
	o = c3
	goto H
aJ:
	bf = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(o)+12))
	c4 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < c4 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = c4 + 1
bx:
	c5 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < c5 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = c5 + 1
by:
	c6 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c6 {
		goto as
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c7
	if c7 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
as:
	av = bf
	ad = bg
	c8 = b + 64
	c9 = 2
	goto aK
aL:
	dj = m.Env.PyErr_Occurred(m)
	a = m.M
	if dj == 0 {
		goto bz
	}
	f0 = m.G20
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	f2 = m.Env.PyErr_GivenExceptionMatches(m, dj, f1)
	a = m.M
	if f2 == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bz:
	dk = Fn4666(m, bh)
	a = m.M
	if dk == 0 {
		goto t
	}
	p = dk
	goto K
aM:
	bi = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dl = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < dl {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = dl + 1
bA:
	dm = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < dm {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = dm + 1
bB:
	dn = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dn {
		goto at
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = do
	if do != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
at:
	ax = bi
	ae = bj
	dp = b + 64
	dq = 2
	goto aN
aO:
	dA = m.Env.PyErr_Occurred(m)
	a = m.M
	if dA == 0 {
		goto bC
	}
	f7 = m.G20
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	f9 = m.Env.PyErr_GivenExceptionMatches(m, dA, f8)
	a = m.M
	if f9 == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bC:
	dB = Fn4666(m, bk)
	a = m.M
	if dB == 0 {
		goto v
	}
	q = dB
	goto N
aP:
	bl = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(q)+12))
	dC = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < dC {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = dC + 1
bD:
	dD = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < dD {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = dD + 1
bE:
	dE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dE {
		goto au
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dF
	if dF != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
au:
	az = bl
	ag = bm
	dG = b + 64
	dH = 2
	goto aQ
aR:
	dR = m.Env.PyErr_Occurred(m)
	a = m.M
	if dR == 0 {
		goto bF
	}
	ge = m.G20
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	gg = m.Env.PyErr_GivenExceptionMatches(m, dR, gf)
	a = m.M
	if gg == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bF:
	dS = Fn4666(m, bn)
	a = m.M
	if dS == 0 {
		goto x
	}
	r = dS
	goto Q
aS:
	bo = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(r)+12))
	dT = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < dT {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = dT + 1
bG:
	dU = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < dU {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = dU + 1
bH:
	dV = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dV {
		goto av
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dW
	if dW != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
av:
	aB = bo
	ai = bp
	dX = b + 64
	dY = 2
	goto aT
aU:
	al = Fn4954(m, ak, ah)
	a = m.M
	if al == 0 {
		aX = P
		aY = Q
		aZ = ak
		a0 = 263
		a1 = R
		a2 = af
		a3 = aj
		a4 = ah
		goto X
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < d6 {
		goto aw
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = d7
	if d7 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aw:
	d8 = Fn4954(m, al, aj)
	a = m.M
	if d8 == 0 {
		em = Q
		en = P
		eo = 263
		ep = R
		eq = af
		er = aj
		es = ah
		a5 = al
		goto U
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < d9 {
		goto z
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ea
	if ea != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	goto z
}
func Fn5516(m *base.Module, l0 int32) int32 {
	a := m.M
	var d8, g, d9, a2, ea, eb, ec, a3, a4, ai, aw, a5, a6, a7, a8, a9 int32
	var ba, ax, ed, ee, ef, eg, ay, bb, az, bc, eh, bd, aA, ei, be, ej int32
	var bf, bg, bh, bi, bj, bk, bl, aB, r, W, bm, bn, aC, ek, el, O int32
	var aj, G, em, en, bo, bp, eo, bq, br, aD, X, ep, eq, aE, ak, aF int32
	var aG, al, am, aH, an, aI, aJ, er, es, bs, bt, ao, et, ap, bu, bv int32
	var eu, bw, bx, ev, aq, by, ew, bz, ex, bA, ey, bB, bC, bD, aK, ez int32
	var eA, eB, bE, eC, eD, bF, Y, bG, bH, bI, bJ, eE, eF, bK, eG, eH int32
	var eI, eJ, aL, eK, eL, eM, eN, aM, eO, eP, bL, eQ, eR, v, aN, eS int32
	var eT, eU, eV, eW, aO, P, aP, bM, eX, eY, eZ, bN, bO, bP, bQ, e0 int32
	var t, bR, bS, ar, bT, Q, bU, e1, e2, e3, bV, bW, R, bX, e4, e5 int32
	var e6, bY, bZ, b0, b1, b2, e7, b3, e8, H, b4, e9, b5, S, b6, fa int32
	var fb, fc, b7, b8, b9, ca, cb, fd, cc, fe, I, cd, ff, ce, T, cf int32
	var fg, fh, fi, cg, ch, ci, cj, ck, fj, J, fk, K, cl, fl, cm, U int32
	var cn, fm, fn, fo, co, cp, cq, cr, s, cs, aQ, ct, fp, fq, fr, aR int32
	var cu, fs, ft, fu, Z, fv, fw, fx, fy, C, fz, aa, cv, cw, fA, fB int32
	var fC, cx, cy, q, cz, ab, cA, fD, fE, fF, cB, cC, fG, fH, fI, cD int32
	var fJ, fK, fL, fM, cE, fN, fO, fP, fQ, cF, fR, fS, fT, fU, cG, cH int32
	var fV, fW, fX, cI, cJ, b, cK, L, cL, fY, fZ, f0, cM, cN, f1, f2 int32
	var f3, cO, cP, f4, f5, f6, cQ, f7, f8, f9, ga, cR, gb, gc, gd, ge int32
	var aS, gf, gg, gh, gi, e, cS, u, cT, gj, gk, gl, cU, cV, gm, gn int32
	var gp, cW, cX, gq, gr, gs, cY, cZ, gt, gu, gv, c0, c1, gw, gx, gy int32
	var c2, c3, gz, gA, gB, c4, c5, gC, gD, gE, c6, c7, gF, gG, gH, aT int32
	var c8, gI, gJ, gK, ac, gL, gM, gN, gO, w, gP, c9, da, db, dc, dd int32
	var de, df, gQ, gR, gS, dg, dh, k, as, di, gT, gU, gV, dj, gW, gX int32
	var gY, gZ, g0, g1, g2, l, dk, N, dl, g3, g4, g5, dm, dn, g6, g7 int32
	var g8, do, dp, g9, ha, hb, dq, dr, hc, hd, he, ds, dt, hf, hg, hh int32
	var du, hi, hj, hk, ad, hl, hm, hn, ho, x, hp, dv, dw, dx, dy, dz int32
	var dA, dB, dC, hq, hr, hs, dD, dE, y, aU, dF, dG, ht, hu, hv, ae int32
	var hw, hx, hy, hz, D, hA, af, dH, dI, hB, hC, hD, dJ, dK, V, dL int32
	var dM, hE, hF, hG, dN, dO, at, au, dP, dQ, z, A, B, f, h, i int32
	var j, dR, dS, n, o, p, dT, dU, ag, ah, E, F, aV, dV, dW, dX int32
	var dY, aW, aX, dZ, d0, hH, hI, hJ, aY, aZ, d1, d2, c, d, hK, d3 int32
	var hL, hM, a0, d4, av, hN, d5, d6, hO, hP, hQ, hR, hS, hT, d7, a1 int32
	var hU int64
	_, _, _, _, _ = eh, fz, gP, hp, hA
	d8 = m.G0
	g = d8 - 256
	m.G0 = g
	d9 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[135])))
	if a2 == 0 {
		goto O
	}
	if a2 != l0 {
		goto P
	}
	a1 = 0
n:
	m.G0 = g + 256
	return a1
O:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < a3 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = a3 + 1
Q:
	a4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[135]))) = l0
	ai = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[136]))) = ai
	aw = 0
	if ai != 0 {
		goto R
	}
	c = aw
	d = 1
a:
	hK = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[135])))
	if d3 == 0 {
		goto S
	}
	hL = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[136])))
	if c^1|base.B2i32(hM == 0) != 0 {
		av = d3
		goto T
	}
	a0 = m.G1
	Fn5524(m, a0+28509, d, a0+2186)
	a = m.M
	d4 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[135])))
	if d4 == 0 {
		goto f
	}
	av = d4
T:
	hN = m.G1
	*(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[135]))) = 0
	d5 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < d5 {
		goto f
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = d6
	if d6 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
f:
	hS = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[135])))
	if hT != 0 {
		goto U
	}
	d7 = -1
V:
	a1 = d7
	goto n
P:
	ea = m.G1
	eb = m.G6
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	m.Env.PyErr_SetString(m, ec, ea+103746)
	a = m.M
	a1 = -1
	goto n
R:
	a5 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < a5 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = a5 + 1
W:
	a6 = m.G1
	a7 = m.Env.PyImport_AddModuleRef(m, a6+21141)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[137]))) = a7
	if a7 == 0 {
		c = aw
		d = 1
		goto a
	}
	a8 = m.G1
	a9 = m.Env.PyImport_AddModuleRef(m, a8+69297)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[138]))) = a9
	if a9 == 0 {
		c = aw
		d = 1
		goto a
	}
	ba = 0
	ax = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[135])))
	ee = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[137])))
	ef = m.Env.PyObject_SetAttrString(m, ed, ax+89047, ee)
	a = m.M
	if !(ba <= ef) {
		c = ba
		d = 1
		goto a
	}
	eg = m.G7
	ay = *(*int32)(unsafe.Add(a, uint32(eg)))
	if ay&-65536 == 51314688 {
		goto X
	}
	bb = 16
	*(*int32)(unsafe.Add(a, uint32(g+32))) = int32(uint32(ay) >> 24)
	*(*int32)(unsafe.Add(a, uint32(g+36))) = int32(uint32(ay)>>(uint(bb)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 64424509443
	az = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = az + 28514
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = az + 58501
	bc = g + 48
	eh = m.Env.PyOS_snprintf(m, bc, int32(200), az+80033, g+bb)
	a = m.M
	bd = 1
	aA = 0
	ei = m.Env.PyErr_WarnEx(m, aA, bc, bd)
	a = m.M
	if ei < aA {
		c = aA
		d = bd
		goto a
	}
X:
	be = 0
	ej = m.G1
	bf = m.Env.PyTuple_New(m, be)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[139]))) = bf
	if bf == 0 {
		c = be
		d = 1
		goto a
	}
	bg = 0
	bh = m.G1
	bi = m.Env.PyBytes_FromStringAndSize(m, bh+107899, bg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[140]))) = bi
	if bi == 0 {
		c = bg
		d = 1
		goto a
	}
	bj = 0
	bk = m.G1
	bl = m.Env.PyUnicode_FromStringAndSize(m, bk+107899, bj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[141]))) = bl
	if bl == 0 {
		c = bj
		d = 1
		goto a
	}
	aB = 0
	r = m.Env.PyBytes_FromStringAndSize(m, aB, int32(9057))
	a = m.M
	if r == aB {
		c = aB
		d = 1
		goto a
	}
	W = r + 16
	bm = 0
	bn = bm
	aC = bm
Y:
	ek = m.G1
	el = int32(*(*uint8)(unsafe.Add(a, uint32(ek+349040+aC))))
	O = bn
	aj = el | 65280
	G = aC + 1
Z:
	if aj&1 == 0 {
		goto aa
	}
	em = m.G1
	en = int32(*(*uint8)(unsafe.Add(a, uint32(em+349040+G))))
	*(*uint8)(unsafe.Add(a, uint32(W+O))) = uint8(en)
	bo = 1
	al = O + bo
	am = G + bo
ab:
	if 9057 <= uint32(al) {
		goto ac
	}
	if aj&512 == 0 {
		bn = al
		aC = am
		goto Y
	}
	O = al
	aj = int32(uint32(aj) >> 1)
	G = am
	goto Z
ac:
	if am != 3747 {
		goto ad
	}
	aH = 0
	an = aH
	aI = aH
	aJ = aH
ae:
	er = m.G1
	es = int32(*(*uint16)(unsafe.Add(a, uint32(er+348608+an))))
	bs = es & 4095
	bt = 0
	ao = m.Env.PyUnicode_DecodeUTF8(m, W+aI, bs, bt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = ao
	if ao == bt {
		ap = ao
		goto o
	}
	if uint32(aJ) < 47 {
		ap = ao
		goto o
	}
	m.Env.PyUnicode_InternInPlace(m, g+48)
	a = m.M
	et = *(*int32)(unsafe.Add(a, uint32(g)+48))
	ap = et
o:
	if ap != 0 {
		goto af
	}
	bu = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bu {
		goto k
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bv
	if bv != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
k:
	c = 0
	d = 1
	goto a
aa:
	bp = G + 2
	eo = m.G1
	bq = eo + 349040 + G
	br = int32(*(*int8)(unsafe.Add(a, uint32(bq))))
	aD = br & 255
	X = int32(*(*uint8)(unsafe.Add(a, uint32(bq+1))))
	if br <= -1 {
		goto ag
	}
	aE = bp
	ak = X
	aF = aD
p:
	aG = ak + 3
	if aG == 0 {
		goto ah
	}
	base.MemoryCopy(m, W+O, W+(O-(aF+ak))+-3, aG)
ah:
	al = aG + O
	am = aE
	goto ab
ag:
	if !(base.I32_extend8_s(X) < 0) {
		aE = bp
		ak = X & 31
		aF = X<<2&384 + aD
		goto p
	}
	ep = m.G1
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(ep+349040+G+2))))
	aE = G + 3
	ak = eq
	aF = X<<7&16256 + aD
	goto p
ad:
	hH = m.G1
	hI = m.G6
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	m.Env.PyErr_SetString(m, hJ, hH+78537)
	a = m.M
	aY = 1
	aZ = 0
	d1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < d1 {
		c = aZ
		d = aY
		goto a
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = d2
	if d2 != 0 {
		c = aZ
		d = aY
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	c = aZ
	d = aY
	goto a
ai:
	ev = m.G1
	aq = W + bw
	by = m.Env.PyBytes_FromStringAndSize(m, aq, int32(97))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[142]))) = by
	if by == 0 {
		goto h
	}
	ew = m.G1
	bz = m.Env.PyBytes_FromStringAndSize(m, aq+97, int32(225))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[143]))) = bz
	if bz == 0 {
		goto h
	}
	ex = m.G1
	bA = m.Env.PyBytes_FromStringAndSize(m, aq+322, int32(48))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[144]))) = bA
	if bA == 0 {
		goto h
	}
	ey = m.G1
	bB = m.Env.PyBytes_FromStringAndSize(m, aq+370, int32(26))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[145]))) = bB
	if bB == 0 {
		goto h
	}
	bC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bC {
		goto q
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bD
	if bD != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	aK = 116
aj:
	ez = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(ez+959044+aK)))
	eB = m.Env.PyObject_Hash(m, eA)
	a = m.M
	if eB == -1 {
		goto k
	}
	bE = aK + 4
	if bE != 556 {
		aK = bE
		goto aj
	}
	eC = m.Env.PyErr_Occurred(m)
	a = m.M
	if eC != 0 {
		goto d
	}
	eD = m.G8
	*(*int32)(unsafe.Add(a, uint32(g))) = eD
	bF = 1
	Y = m.Env.PyTuple_Pack(m, bF, g)
	a = m.M
	if Y == 0 {
		goto ak
	}
	bG = m.G1
	bH = Fn5517(m, 0, bG+793072, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[146]))) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bI {
		bK = bH
		goto al
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bJ
	if bJ != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
am:
	eE = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[146])))
	bK = eF
al:
	if bK != 0 {
		goto r
	}
ak:
	eG = m.Env.PyErr_Occurred(m)
	a = m.M
	if eG == 0 {
		goto r
	}
	c = bF
	d = 1
	goto a
af:
	eu = m.G1
	*(*int32)(unsafe.Add(a, uint32(eu+959044+an+116))) = ap
	bw = aI + bs
	bx = aJ + 1
	if bx != 106 {
		an = an + 4
		aI = bw
		aJ = bx
		goto ae
	}
	goto ai
h:
	aW = 1
	aX = 0
	dZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dZ {
		c = aX
		d = aW
		goto a
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = d0
	if d0 != 0 {
		c = aX
		d = aW
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	c = aX
	d = aW
	goto a
d:
	dY = 1
	c = dY
	d = dY
	goto a
r:
	eH = m.Env.PyErr_Occurred(m)
	a = m.M
	if eH != 0 {
		goto d
	}
	eI = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[147])))
	if eJ == 0 {
		goto an
	}
	aL = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[135])))
	eL = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[148])))
	eM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[149])))
	eN = m.Env.PyObject_SetAttr(m, eK, eL, eM)
	a = m.M
	if eN < 0 {
		goto d
	}
an:
	aM = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if aM == 0 {
		goto d
	}
	eO = m.G1
	eP = m.Env.PyDict_GetItemString(m, aM, eO+28514)
	a = m.M
	if eP != 0 {
		goto ao
	}
	bL = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[135])))
	eR = m.Env.PyDict_SetItemString(m, aM, bL+28514, eQ)
	a = m.M
	if eR < 0 {
		goto d
	}
ao:
	v = m.G1
	aN = m.G9
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[150]))) = aN
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[151]))) = aN
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[152]))) = aN
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[153]))) = v + 959576
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[154]))) = v + 959500
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[155]))) = v + 959472
	eS = Fn5518(m)
	a = m.M
	if eS < 0 {
		goto d
	}
	eT = Fn5519(m)
	a = m.M
	if eT < 0 {
		goto d
	}
	eU = Fn5520(m)
	a = m.M
	if eU < 0 {
		goto d
	}
	eV = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[156])))
	aO = 0
	P = Fn5521(m, eW, aO, aO)
	a = m.M
	if P == aO {
		goto d
	}
	aP = 0
	bM = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[136])))
	eY = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[156])))
	eZ = m.Env.PyDict_SetItem(m, eX, eY, P)
	a = m.M
	if eZ < aP {
		dP = P
		dQ = aP
		goto s
	}
	bN = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bN {
		goto t
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bO
	if bO != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
t:
	bP = m.G1
	hU = *(*int64)(unsafe.Add(a, uint32(bP)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = hU
	bQ = 2
	e0 = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[158])))
	t = Fn5521(m, e0, g+48, bQ)
	a = m.M
	if t == 0 {
		dX = bQ
		goto u
	}
	bR = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[159])))
	ar = 2
	bT = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[157])))
	Q = Fn5522(m, t, bT)
	a = m.M
	if Q == 0 {
		z = t
		A = ar
		B = aP
		goto e
	}
	bU = 0
	e1 = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[136])))
	e3 = m.Env.PyDict_SetItem(m, e2, bT, Q)
	a = m.M
	if e3 < bU {
		f = t
		h = ar
		i = bU
		j = Q
		goto b
	}
	bV = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bV {
		goto v
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bW
	if bW != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
v:
	R = Fn5522(m, t, bS)
	a = m.M
	if R == 0 {
		at = t
		au = ar
		goto i
	}
	bX = 0
	e4 = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[136])))
	e6 = m.Env.PyDict_SetItem(m, e5, bS, R)
	a = m.M
	if e6 < bX {
		f = t
		h = ar
		i = bX
		j = R
		goto b
	}
	bY = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bY {
		goto w
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bZ
	if bZ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
w:
	b0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b0 {
		goto x
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b1
	if b1 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
x:
	b2 = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = e7
	b3 = 1
	e8 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[161])))
	H = Fn5521(m, e8, g+48, b3)
	a = m.M
	if H != 0 {
		goto ap
	}
	c = b3
	d = 4
	goto a
u:
	c = 1
	d = dX
	goto a
g:
	aV = 1
	dV = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dV {
		c = aV
		d = E
		goto a
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dW
	if dW != 0 {
		c = aV
		d = E
		goto a
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	c = aV
	d = E
	goto a
j:
	if ah == 0 {
		dX = ag
		goto u
	}
	E = ag
	F = ah
	goto g
c:
	dT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dT {
		ag = n
		ah = o
		goto j
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dU
	if dU != 0 {
		ag = n
		ah = o
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	ag = n
	ah = o
	goto j
b:
	dR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dR {
		goto y
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dS
	if dS != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	if j == 0 {
		ag = h
		ah = i
		goto j
	}
	n = h
	o = i
	p = j
	goto c
e:
	f = z
	h = A
	i = B
	j = 0
	goto b
s:
	z = dP
	A = 1
	B = dQ
	goto e
i:
	z = at
	A = au
	B = 0
	goto e
ap:
	b4 = 4
	e9 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[160])))
	S = Fn5522(m, H, b5)
	a = m.M
	if S == 0 {
		at = H
		au = b4
		goto i
	}
	b6 = 0
	fa = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[136])))
	fc = m.Env.PyDict_SetItem(m, fb, b5, S)
	a = m.M
	if fc < b6 {
		f = H
		h = b4
		i = b6
		j = S
		goto b
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b7 {
		goto z
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b8
	if b8 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
z:
	b9 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b9 {
		goto A
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ca
	if ca != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
A:
	cb = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = fd
	cc = 1
	fe = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[163])))
	I = Fn5521(m, fe, g+48, cc)
	a = m.M
	if I == 0 {
		c = cc
		d = 5
		goto a
	}
	cd = 5
	ff = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[162])))
	T = Fn5522(m, I, ce)
	a = m.M
	if T == 0 {
		at = I
		au = cd
		goto i
	}
	cf = 0
	fg = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[136])))
	fi = m.Env.PyDict_SetItem(m, fh, ce, T)
	a = m.M
	if fi < cf {
		f = I
		h = cd
		i = cf
		j = T
		goto b
	}
	cg = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cg {
		goto B
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ch
	if ch != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
B:
	ci = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ci {
		goto C
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cj
	if cj != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
C:
	ck = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = fj
	J = 1
	fk = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[165])))
	K = Fn5521(m, fk, g+48, J)
	a = m.M
	if K == 0 {
		c = J
		d = 6
		goto a
	}
	cl = 6
	fl = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[164])))
	U = Fn5522(m, K, cm)
	a = m.M
	if U == 0 {
		at = K
		au = cl
		goto i
	}
	cn = 0
	fm = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[136])))
	fo = m.Env.PyDict_SetItem(m, fn, cm, U)
	a = m.M
	if fo < cn {
		f = K
		h = cl
		i = cn
		j = U
		goto b
	}
	co = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < co {
		goto D
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cp
	if cp != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
D:
	cq = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cq {
		goto E
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cr
	if cr != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
E:
	s = m.Env.PyDict_New(m)
	a = m.M
	if s == 0 {
		c = J
		d = 9
		goto a
	}
	cs = 0
	aQ = 9
	ct = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[166])))
	fq = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[159])))
	fr = m.Env.PyDict_SetItem(m, s, fp, fq)
	a = m.M
	if fr < cs {
		z = s
		A = aQ
		B = cs
		goto e
	}
	aR = 0
	cu = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[167])))
	ft = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[168])))
	fu = m.Env.PyDict_SetItem(m, s, fs, ft)
	a = m.M
	if fu < aR {
		z = s
		A = aQ
		B = aR
		goto e
	}
	Z = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[169])))
	fw = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[170])))
	fx = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[136])))
	fy = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[171])))
	C = Fn5523(m, Z+793008, fv, fw, fx, fy)
	a = m.M
	if C == 0 {
		z = s
		A = aQ
		B = aR
		goto e
	}
	fz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+76)) = s
	aa = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aa {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aa + 1
	if aa == 1073741823 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aa
	if aa != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
l:
	cv = 0
	cw = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[136])))
	fB = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[169])))
	fC = m.Env.PyDict_SetItem(m, fA, fB, C)
	a = m.M
	if !(cv <= fC) {
		n = 9
		o = cv
		p = C
		goto c
	}
	cx = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cx {
		goto F
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cy
	if cy != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
F:
	q = m.Env.PyDict_New(m)
	a = m.M
	if q == 0 {
		c = J
		d = 32
		goto a
	}
	cz = 0
	ab = 32
	cA = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[172])))
	fE = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[173])))
	fF = m.Env.PyDict_SetItem(m, q, fD, fE)
	a = m.M
	if fF < cz {
		n = ab
		o = cz
		p = q
		goto c
	}
	cB = 0
	cC = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[174])))
	fH = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[175])))
	fI = m.Env.PyDict_SetItem(m, q, fG, fH)
	a = m.M
	if fI < cB {
		n = ab
		o = cB
		p = q
		goto c
	}
	cD = 0
	fJ = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[176])))
	fL = m.G26
	fM = m.Env.PyDict_SetItem(m, q, fK, fL)
	a = m.M
	if fM < cD {
		n = ab
		o = cD
		p = q
		goto c
	}
	cE = 0
	fN = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[177])))
	fP = m.G26
	fQ = m.Env.PyDict_SetItem(m, q, fO, fP)
	a = m.M
	if fQ < cE {
		n = ab
		o = cE
		p = q
		goto c
	}
	cF = 0
	fR = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[178])))
	fT = m.G26
	fU = m.Env.PyDict_SetItem(m, q, fS, fT)
	a = m.M
	if fU < cF {
		n = ab
		o = cF
		p = q
		goto c
	}
	cG = 0
	cH = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[136])))
	fW = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[179])))
	fX = m.Env.PyDict_SetItem(m, fV, fW, q)
	a = m.M
	if !(cG <= fX) {
		n = 22
		o = cG
		p = q
		goto c
	}
	cI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cI {
		goto G
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cJ
	if cJ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
G:
	b = m.Env.PyDict_New(m)
	a = m.M
	if b == 0 {
		c = J
		d = 40
		goto a
	}
	cK = 0
	L = 40
	cL = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[180])))
	fZ = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[181])))
	f0 = m.Env.PyDict_SetItem(m, b, fY, fZ)
	a = m.M
	if f0 < cK {
		n = L
		o = cK
		p = b
		goto c
	}
	cM = 0
	cN = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[182])))
	f2 = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[183])))
	f3 = m.Env.PyDict_SetItem(m, b, f1, f2)
	a = m.M
	if f3 < cM {
		n = L
		o = cM
		p = b
		goto c
	}
	cO = 0
	cP = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[184])))
	f5 = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[185])))
	f6 = m.Env.PyDict_SetItem(m, b, f4, f5)
	a = m.M
	if f6 < cO {
		n = L
		o = cO
		p = b
		goto c
	}
	cQ = 0
	f7 = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[186])))
	f9 = m.G5
	ga = m.Env.PyDict_SetItem(m, b, f8, f9)
	a = m.M
	if ga < cQ {
		n = L
		o = cQ
		p = b
		goto c
	}
	cR = 0
	gb = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[187])))
	gd = m.G5
	ge = m.Env.PyDict_SetItem(m, b, gc, gd)
	a = m.M
	if ge < cR {
		n = L
		o = cR
		p = b
		goto c
	}
	aS = 0
	gf = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[188])))
	gh = m.G5
	gi = m.Env.PyDict_SetItem(m, b, gg, gh)
	a = m.M
	if gi < aS {
		n = L
		o = aS
		p = b
		goto c
	}
	e = m.Env.X_PyDict_NewPresized(m, int32(9))
	a = m.M
	if e == 0 {
		n = L
		o = aS
		p = b
		goto c
	}
	cS = 0
	u = 40
	cT = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[189])))
	gk = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[190])))
	gl = m.Env.PyDict_SetItem(m, e, gj, gk)
	a = m.M
	if gl < cS {
		f = e
		h = u
		i = cS
		j = b
		goto b
	}
	cU = 0
	cV = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[191])))
	gn = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[192])))
	gp = m.Env.PyDict_SetItem(m, e, gm, gn)
	a = m.M
	if gp < cU {
		f = e
		h = u
		i = cU
		j = b
		goto b
	}
	cW = 0
	cX = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[180])))
	gr = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[193])))
	gs = m.Env.PyDict_SetItem(m, e, gq, gr)
	a = m.M
	if gs < cW {
		f = e
		h = u
		i = cW
		j = b
		goto b
	}
	cY = 0
	cZ = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[182])))
	gu = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[194])))
	gv = m.Env.PyDict_SetItem(m, e, gt, gu)
	a = m.M
	if gv < cY {
		f = e
		h = u
		i = cY
		j = b
		goto b
	}
	c0 = 0
	c1 = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[184])))
	gx = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[195])))
	gy = m.Env.PyDict_SetItem(m, e, gw, gx)
	a = m.M
	if gy < c0 {
		f = e
		h = u
		i = c0
		j = b
		goto b
	}
	c2 = 0
	c3 = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[186])))
	gA = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[196])))
	gB = m.Env.PyDict_SetItem(m, e, gz, gA)
	a = m.M
	if gB < c2 {
		f = e
		h = u
		i = c2
		j = b
		goto b
	}
	c4 = 0
	c5 = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[187])))
	gD = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[197])))
	gE = m.Env.PyDict_SetItem(m, e, gC, gD)
	a = m.M
	if gE < c4 {
		f = e
		h = u
		i = c4
		j = b
		goto b
	}
	c6 = 0
	c7 = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[188])))
	gG = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[198])))
	gH = m.Env.PyDict_SetItem(m, e, gF, gG)
	a = m.M
	if gH < c6 {
		f = e
		h = u
		i = c6
		j = b
		goto b
	}
	aT = 0
	c8 = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[167])))
	gJ = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[164])))
	gK = m.Env.PyDict_SetItem(m, e, gI, gJ)
	a = m.M
	if gK < aT {
		f = e
		h = u
		i = aT
		j = b
		goto b
	}
	ac = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[199])))
	gM = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[170])))
	gN = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[136])))
	gO = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[200])))
	w = Fn5523(m, ac+793024, gL, gM, gN, gO)
	a = m.M
	if w == 0 {
		f = e
		h = u
		i = aT
		j = b
		goto b
	}
	gP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+68)) = b
	c9 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c9 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c9 + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(w)+76)) = e
	da = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < da {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = da + 1
ar:
	db = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < db {
		goto H
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = dc
	if dc != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
H:
	dd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dd {
		goto I
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = de
	if de != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
I:
	df = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[136])))
	gR = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[199])))
	gS = m.Env.PyDict_SetItem(m, gQ, gR, w)
	a = m.M
	if !(0 <= gS) {
		E = 40
		F = w
		goto g
	}
	dg = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dg {
		goto J
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dh
	if dh != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
J:
	k = m.Env.PyDict_New(m)
	a = m.M
	if k == 0 {
		c = J
		d = 197
		goto a
	}
	as = 197
	di = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[201])))
	gU = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[202])))
	gV = m.Env.PyDict_SetItem(m, k, gT, gU)
	a = m.M
	if !(0 <= gV) {
		E = as
		F = k
		goto g
	}
	dj = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[203])))
	gX = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[185])))
	gY = m.Env.PyDict_SetItem(m, k, gW, gX)
	a = m.M
	if !(0 <= gY) {
		E = as
		F = k
		goto g
	}
	gZ = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[204])))
	g1 = m.G26
	g2 = m.Env.PyDict_SetItem(m, k, g0, g1)
	a = m.M
	if !(0 <= g2) {
		E = as
		F = k
		goto g
	}
	l = m.Env.PyDict_New(m)
	a = m.M
	if l == 0 {
		E = as
		F = k
		goto g
	}
	dk = 0
	N = 197
	dl = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[189])))
	g4 = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[205])))
	g5 = m.Env.PyDict_SetItem(m, l, g3, g4)
	a = m.M
	if g5 < dk {
		f = l
		h = N
		i = k
		j = dk
		goto b
	}
	dm = 0
	dn = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[191])))
	g7 = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[192])))
	g8 = m.Env.PyDict_SetItem(m, l, g6, g7)
	a = m.M
	if g8 < dm {
		f = l
		h = N
		i = k
		j = dm
		goto b
	}
	do = 0
	dp = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[201])))
	ha = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[206])))
	hb = m.Env.PyDict_SetItem(m, l, g9, ha)
	a = m.M
	if hb < do {
		f = l
		h = N
		i = k
		j = do
		goto b
	}
	dq = 0
	dr = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[203])))
	hd = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[195])))
	he = m.Env.PyDict_SetItem(m, l, hc, hd)
	a = m.M
	if he < dq {
		f = l
		h = N
		i = k
		j = dq
		goto b
	}
	ds = 0
	dt = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[204])))
	hg = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[207])))
	hh = m.Env.PyDict_SetItem(m, l, hf, hg)
	a = m.M
	if hh < ds {
		f = l
		h = N
		i = k
		j = ds
		goto b
	}
	du = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[167])))
	hj = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[164])))
	hk = m.Env.PyDict_SetItem(m, l, hi, hj)
	a = m.M
	if hk < 0 {
		z = l
		A = N
		B = k
		goto e
	}
	ad = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[208])))
	hm = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[170])))
	hn = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[136])))
	ho = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[209])))
	x = Fn5523(m, ad+793040, hl, hm, hn, ho)
	a = m.M
	if x == 0 {
		z = l
		A = N
		B = k
		goto e
	}
	hp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+68)) = k
	dv = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dv {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = dv + 1
as:
	*(*int32)(unsafe.Add(a, uint32(x)+76)) = l
	dw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dw {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = dw + 1
at:
	dx = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dx {
		goto K
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dy
	if dy != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
K:
	dz = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dz {
		goto L
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dA
	if dA != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
L:
	dB = 0
	dC = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[136])))
	hr = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[208])))
	hs = m.Env.PyDict_SetItem(m, hq, hr, x)
	a = m.M
	if !(dB <= hs) {
		n = 197
		o = dB
		p = x
		goto c
	}
	dD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dD {
		goto M
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dE
	if dE != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
M:
	y = m.Env.PyDict_New(m)
	a = m.M
	if y == 0 {
		c = J
		d = 301
		goto a
	}
	aU = 0
	dF = 301
	dG = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[167])))
	hu = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[164])))
	hv = m.Env.PyDict_SetItem(m, y, ht, hu)
	a = m.M
	if hv < aU {
		n = dF
		o = aU
		p = y
		goto c
	}
	ae = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[210])))
	hx = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[170])))
	hy = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[136])))
	hz = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[211])))
	D = Fn5523(m, ae+793056, hw, hx, hy, hz)
	a = m.M
	if D == 0 {
		n = dF
		o = aU
		p = y
		goto c
	}
	hA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+76)) = y
	af = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < af {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = af + 1
	if af == 1073741823 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = af
	if af != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
m:
	dH = 0
	dI = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[136])))
	hC = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[210])))
	hD = m.Env.PyDict_SetItem(m, hB, hC, D)
	a = m.M
	if !(dH <= hD) {
		z = D
		A = 301
		B = dH
		goto e
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dJ {
		goto N
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dK
	if dK != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
N:
	V = m.Env.PyDict_New(m)
	a = m.M
	if V == 0 {
		goto d
	}
	dL = 0
	dM = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[136])))
	hF = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[212])))
	hG = m.Env.PyDict_SetItem(m, hE, hF, V)
	a = m.M
	if hG < dL {
		dP = V
		dQ = dL
		goto s
	}
	dN = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dN {
		goto f
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dO
	if dO != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto f
S:
	hO = m.Env.PyErr_Occurred(m)
	a = m.M
	if hO != 0 {
		goto f
	}
	hP = m.G1
	hQ = m.G3
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	m.Env.PyErr_SetString(m, hR, hP+28509)
	a = m.M
	goto f
U:
	d7 = 0
	goto V
}
func Fn6829(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fF, b, f, cd, bq, br, ce, bs, cf, cg, fG, fH, ae, fI, aT, ch int32
	var aU, ci, e, aV, fJ, cj, fK, ck, fL, aW, fM, fN, fO, cl, cm, aX int32
	var cn, co, cp, fP, B, cq, fQ, bt, fR, af, cr, cs, fS, fT, fU, ct int32
	var C, cu, bu, cv, cw, cx, cy, fV, fW, fX, cz, fY, cA, fZ, f0, N int32
	var cB, cC, cD, f1, f2, f3, bv, f4, cE, f5, cF, f6, f7, p, f8, cG int32
	var f9, cH, ga, gb, l, bw, cI, cJ, ag, ah, gc, gd, bx, by, cK, cL int32
	var cM, cN, ai, O, cO, cP, cQ, cR, cS, cT, cU, cV, cW, ge, P, gf int32
	var bz, gg, cX, gh, bA, gi, gj, gk, gl, gm, gn, gp, gq, aj, gr, cY int32
	var cZ, gs, gt, gu, gv, c0, c1, gw, c2, k, h, ak, c3, c4, gx, c5 int32
	var gy, c6, gz, gA, c, c7, bB, gB, gC, Q, c8, c9, da, db, dc, d int32
	var bC, dd, de, gD, df, gE, dg, gF, gG, D, dh, di, dj, dk, dl, dm int32
	var q, gH, gI, gJ, gK, gL, bD, dn, do, aY, dp, gM, bE, gN, al, dq int32
	var dr, gO, gP, gQ, ds, r, gR, dt, gS, du, gT, gU, s, dv, dw, gV int32
	var gW, bF, bG, dx, dy, dz, dA, R, dB, am, dC, dD, an, dE, dF, dG int32
	var dH, aZ, S, dI, dJ, a0, a1, dK, gX, bH, gY, ao, dL, dM, gZ, g0 int32
	var g1, dN, t, g2, dO, g3, dP, g4, g5, n, dQ, dR, dS, g6, dT, g7 int32
	var dU, g8, g9, T, ha, hb, bI, bJ, dV, dW, dX, dY, U, dZ, ap, d0 int32
	var d1, g, d2, d3, d4, d5, d6, d7, d8, hc, hd, d9, ea, a2, eb, he int32
	var ec, bK, ed, ee, aq, hf, hg, hh, hi, ef, eg, eh, hj, hk, hl, a3 int32
	var ei, bL, ej, ek, el, bM, ar, as, em, en, j, eo, ep, eq, hm, bN int32
	var z, at, er, hn, ho, es, et, eu, ev, ew, o, i, hp, hq, hr, hs int32
	var ht, hu, ex, ey, hv, hw, bO, ez, hx, bP, hy, au, eA, eB, hz, hA int32
	var hB, eC, u, hC, hD, bQ, bR, eD, eE, eF, eG, E, V, eH, eI, eJ int32
	var hE, F, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX int32
	var eY, eZ, hF, e0, e1, hG, hH, hI, bS, bT, bU, bV, bW, bX, bY, e2 int32
	var e3, e4, v, w, x, y, e5, W, e6, a4, e7, e8, e9, fa, fb, fc int32
	var a5, bZ, b0, b1, b2, b3, b4, b5, fd, fe, b6, b7, b8, b9, ca, cb int32
	var ff, av, G, aw, ax, ay, az, aA, fg, fh, a6, a7, a8, a9, ba, bb int32
	var bc, bd, be, bf, bg, bh, bi, bj, bk, bl, fi, fj, aB, aC, aD, aE int32
	var aF, aG, aH, X, Y, Z, aa, ab, ac, ad, fk, fl, aI, aJ, bm, aK int32
	var aL, aM, fm, cc, aN, aO, aP, aQ, aR, aS, fn, fo, H, I, J, K int32
	var L, fp, fq, fr, fs, ft, fu, fv, fw, A, bn, fx, fy, bo, fz, fA int32
	var fB, fC, fD, fE, bp int32
	_, _, _, _ = fO, hi, hl, hI
	fF = m.G0
	b = fF - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	f = m.Env.PyDict_New(m)
	a = m.M
	if f == 0 {
		goto D
	}
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cd
	if l3 == cd {
		goto E
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bq <= -1 {
		goto b
	}
	if bq == 0 {
		goto E
	}
	if l2 != 2 {
		goto F
	}
	br = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ce {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = ce + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(l1)))
	cf = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < cf {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = cf + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bs
	cg = 0
	fG = m.G1
	fH = Fn6687(m, l3, l1+l2<<2, b+80, f, b+72, cg, bq, fG+39984, 1)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if fH < cg {
		goto aE
	}
	fI = *(*int32)(unsafe.Add(a, uint32(b)+76))
	e = ae
	aV = fI
aF:
	fJ = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[213])))
	fK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(fK)+72))
	if ck == 0 {
		goto aG
	}
	fL = m.T0[ck].(func(*base.Module, int32, int32) int32)(m, e, cj)
	a = m.M
	B = fL
aH:
	if B != 0 {
		goto aI
	}
	W = 1703
c:
	e6 = m.G1
	Fn6255(m, e6+39807, W, e6+2714)
	a = m.M
	A = 0
d:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bn == 0 {
		goto m
	}
	fx = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < fx {
		goto m
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = fy
	if fy != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
m:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bo == 0 {
		goto n
	}
	fz = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < fz {
		goto n
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = fA
	if fA != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
n:
	fB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741824 <= fB {
		bp = A
		goto o
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fC
	if fC != 0 {
		bp = A
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	bp = A
o:
	m.G0 = b + 96
	return bp
D:
	bp = 0
	goto o
p:
	fE = m.G1
	Fn6255(m, fE+39807, 1702, fE+2714)
	a = m.M
	goto D
aJ:
	fD = cp + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fD
	if fD != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto p
aG:
	fP = m.Env.PyObject_GetAttr(m, e, cj)
	a = m.M
	B = fP
	goto aH
b:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aX == 0 {
		goto q
	}
	cn = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cn {
		goto q
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = co
	if co != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
q:
	cp = *(*int32)(unsafe.Add(a, uint32(f)))
	if cp < 1073741824 {
		goto aJ
	}
	goto p
aE:
	if ae == 0 {
		goto b
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cl {
		goto b
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cm
	if cm != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	goto b
F:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	aW = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aW + 39984
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aW + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aW + 29282
	fM = m.G16
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	fO = m.Env.PyErr_Format(m, fN, aW+107279, b+48)
	a = m.M
	goto b
E:
	if l2 != 2 {
		goto F
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l1)))
	ch = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ch {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = ch + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ci {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = ci + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aU
	e = aT
	aV = aU
	goto aF
g:
	if I == 0 {
		goto r
	}
	fp = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fp {
		goto r
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fq
	if fq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
r:
	if K == 0 {
		goto s
	}
	fr = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fr {
		goto s
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fs
	if fs != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
s:
	if H == 0 {
		goto t
	}
	ft = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ft {
		goto t
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fu
	if fu != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
t:
	if L == 0 {
		A = J
		goto d
	}
	fv = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fv {
		A = J
		goto d
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fw
	if fw != 0 {
		A = J
		goto d
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	A = J
	goto d
u:
	fn = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fn {
		H = aN
		I = aO
		J = aP
		K = aR
		L = aS
		goto g
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fo
	if fo != 0 {
		H = aN
		I = aO
		J = aP
		K = aR
		L = aS
		goto g
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	H = aN
	I = aO
	J = aP
	K = aR
	L = aS
	goto g
h:
	fm = m.G1
	Fn6255(m, fm+39807, bm, fm+2714)
	a = m.M
	cc = 0
	if aK == cc {
		H = aI
		I = aJ
		J = cc
		K = aL
		L = aM
		goto g
	}
	aN = aI
	aO = aJ
	aP = cc
	aQ = aK
	aR = aL
	aS = aM
	goto u
i:
	fk = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fk {
		aI = Y
		aJ = Z
		bm = aa
		aK = ab
		aL = ac
		aM = ad
		goto h
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fl
	if fl != 0 {
		aI = Y
		aJ = Z
		bm = aa
		aK = ab
		aL = ac
		aM = ad
		goto h
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	aI = Y
	aJ = Z
	bm = aa
	aK = ab
	aL = ac
	aM = ad
	goto h
j:
	if aB == 0 {
		aI = aC
		aJ = aD
		bm = aE
		aK = aF
		aL = aG
		aM = aH
		goto h
	}
	X = aB
	Y = aC
	Z = aD
	aa = aE
	ab = aF
	ac = aG
	ad = aH
	goto i
G:
	fi = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fi {
		aB = be
		aC = bf
		aD = bg
		aE = bi
		aF = bj
		aG = bk
		aH = bl
		goto j
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = fj
	if fj != 0 {
		aB = be
		aC = bf
		aD = bg
		aE = bi
		aF = bj
		aG = bk
		aH = bl
		goto j
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	aB = be
	aC = bf
	aD = bg
	aE = bi
	aF = bj
	aG = bk
	aH = bl
	goto j
v:
	if a9 == 0 {
		aB = a6
		aC = a7
		aD = a8
		aE = ba
		aF = bb
		aG = bc
		aH = bd
		goto j
	}
	be = a6
	bf = a7
	bg = a8
	bh = a9
	bi = ba
	bj = bb
	bk = bc
	bl = bd
	goto G
e:
	fg = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fg {
		goto H
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fh
	if fh != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
H:
	a6 = av
	a7 = 0
	a8 = aw
	a9 = ax
	ba = ay
	bb = az
	bc = aA
	bd = 0
	goto v
w:
	ff = 0
	a6 = b6
	a7 = ff
	a8 = b8
	a9 = b7
	ba = b9
	bb = ca
	bc = cb
	bd = ff
	goto v
I:
	fd = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fd {
		goto J
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fe
	if fe != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
J:
	if b0 == 0 {
		goto aM
	}
	av = b5
	G = b0
	aw = b1
	ax = bZ
	ay = b2
	az = b3
	aA = b4
	goto e
K:
	fc = 0
	a5 = B
	bZ = fc
	b0 = e7
	b1 = e8
	b2 = e9
	b3 = fa
	b4 = fb
	b5 = fc
	goto I
L:
	a4 = 0
	e7 = a4
	e8 = a4
	e9 = 1703
	fa = a4
	fb = a4
	goto K
aI:
	cq = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[214])))
	bt = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[215])))
	fR = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, fQ, bt, fR)
	a = m.M
	if af == 0 {
		goto aN
	}
	cr = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cr {
		C = af
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = cr + 1
	C = af
M:
	cu = m.Env.PyObject_IsInstance(m, B, C)
	a = m.M
	if cu != -1 {
		goto aO
	}
	bu = 0
	e7 = C
	e8 = bu
	e9 = 1703
	fa = bu
	fb = bu
	goto K
aN:
	cs = m.Env.PyErr_Occurred(m)
	a = m.M
	if cs == 0 {
		goto aP
	}
	fS = m.G20
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = m.Env.PyErr_GivenExceptionMatches(m, cs, fT)
	a = m.M
	if fU == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aP:
	ct = Fn6258(m, bt)
	a = m.M
	if ct == 0 {
		goto L
	}
	C = ct
	goto M
aO:
	cv = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cv {
		goto N
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cw
	if cw != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
N:
	cx = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cx {
		goto O
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cy
	if cy != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
O:
	if cu != 0 {
		goto aQ
	}
	fV = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[216])))
	if fW == 0 {
		goto P
	}
	fX = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[217])))
	fY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(fY)+72))
	if cA == 0 {
		goto aR
	}
	fZ = m.T0[cA].(func(*base.Module, int32, int32) int32)(m, e, cz)
	a = m.M
	N = fZ
aS:
	cB = 1704
	if N == 0 {
		W = cB
		goto c
	}
	cC = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cC {
		goto Q
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cD
	if cD != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
Q:
	f1 = m.G5
	if N != f1 {
		goto P
	}
	f2 = m.G12
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	bv = 0
	Fn6291(m, f3, bv, bv, bv)
	a = m.M
	W = cB
	goto c
a:
	e5 = m.G1
	Fn6255(m, e5+39807, w, e5+2714)
	a = m.M
	aN = v
	aO = c
	aP = 0
	aQ = h
	aR = x
	aS = y
	goto u
R:
	e4 = 0
	v = e4
	w = e3
	x = d
	y = e4
	goto a
S:
	e2 = 0
	v = e2
	w = 1710
	x = d
	y = e2
	goto a
x:
	bY = 0
	be = bY
	bf = bY
	bg = bT
	bh = bU
	bi = bV
	bj = bW
	bk = bX
	bl = bY
	goto G
aQ:
	ge = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[218])))
	if P == 0 {
		goto T
	}
	gf = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[219])))
	if bz == 4 {
		goto aT
	}
	switch bz + -128 {
	case 0:
		goto aU
	case 1:
		goto T
	case 2:
		goto aV
	default:
	}
	switch bz + -1 {
	case 0:
		goto aW
	default:
	case 2:
		goto aX
	}
T:
	gq = m.G0
	aj = gq - 16
	m.G0 = aj
	gr = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[220])))
	if cY != 0 {
		c0 = cY
		goto aY
	}
	cZ = 0
	gs = m.G1
	gt = Fn6831(m, gs+966440)
	a = m.M
	if gt < cZ {
		c2 = cZ
		goto aZ
	}
	gu = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[220])))
	c0 = gv
aY:
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = f
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = c1
	gw = Fn6235(m, c0, aj+12, -2147483647, c1)
	a = m.M
	c2 = gw
aZ:
	m.G0 = aj + 16
	k = c2
f:
	if k != 0 {
		goto a0
	}
	W = 1706
	goto c
P:
	f4 = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[217])))
	f5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(f5)+72))
	if cF == 0 {
		goto a1
	}
	f6 = m.T0[cF].(func(*base.Module, int32, int32) int32)(m, e, cE)
	a = m.M
	p = f6
a2:
	if p != 0 {
		goto a3
	}
	W = 1705
	goto c
aR:
	f0 = m.Env.PyObject_GetAttr(m, e, cz)
	a = m.M
	N = f0
	goto aS
a1:
	f7 = m.Env.PyObject_GetAttr(m, e, cE)
	a = m.M
	p = f7
	goto a2
a3:
	f8 = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[221])))
	f9 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(f9)+72))
	if cH == 0 {
		goto a4
	}
	ga = m.T0[cH].(func(*base.Module, int32, int32) int32)(m, p, cG)
	a = m.M
	l = ga
a5:
	if l != 0 {
		goto a6
	}
	bw = 0
	bT = bw
	bU = p
	bV = 1705
	bW = bw
	bX = bw
	goto x
a4:
	gb = m.Env.PyObject_GetAttr(m, p, cG)
	a = m.M
	l = gb
	goto a5
a6:
	cI = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cI {
		goto U
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cJ
	if cJ != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
U:
	ag = m.Env.PyDict_Copy(m, f)
	a = m.M
	if ag == 0 {
		ah = 0
		X = l
		Y = ah
		Z = ah
		aa = 1705
		ab = ah
		ac = ah
		ad = ah
		goto i
	}
	gc = *(*int32)(unsafe.Add(a, uint32(l)+4))
	gd = m.G32
	if gc == gd {
		goto a7
	}
	ai = l
	O = 0
	cO = b + 84
	cP = -2147483647
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = O
	cQ = m.Env.PyObject_VectorcallDict(m, ai, cO, cP, ag)
	a = m.M
	if O == 0 {
		goto y
	}
	cR = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cR {
		goto y
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cS
	if cS != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
y:
	cT = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cT {
		goto V
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cU
	if cU != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
V:
	cV = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cV {
		goto W
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cW
	if cW != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
W:
	if cQ != 0 {
		A = cQ
		goto d
	}
	W = 1705
	goto c
a7:
	bx = *(*int32)(unsafe.Add(a, uint32(l)+8))
	by = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < cK {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = cK + 1
a9:
	cL = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < cL {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = cL + 1
ba:
	cM = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cM {
		goto X
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cN
	if cN != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
X:
	ai = bx
	O = by
	cO = b + 80
	cP = 2
	goto a8
aW:
	gm = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[222])))
	gp = m.T0[P].(func(*base.Module, int32, int32) int32)(m, f, gn)
	a = m.M
	k = gp
	goto f
aX:
	gj = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[222])))
	gl = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, f, gk, 0)
	a = m.M
	k = gl
	goto f
aV:
	bA = 0
	gi = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, bA, bA, bA)
	a = m.M
	k = gi
	goto f
aU:
	cX = 0
	gh = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, f, cX, cX)
	a = m.M
	k = gh
	goto f
aT:
	gg = m.T0[P].(func(*base.Module, int32, int32) int32)(m, f, 0)
	a = m.M
	k = gg
	goto f
a0:
	h = m.Env.PySet_New(m, k)
	a = m.M
	if h == 0 {
		ak = 0
		av = ak
		G = k
		aw = ak
		ax = ak
		ay = 1706
		az = ak
		aA = ak
		goto e
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c3 {
		goto Y
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c4
	if c4 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Y:
	gx = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[223])))
	gy = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(gy)+72))
	if c6 == 0 {
		goto bb
	}
	gz = m.T0[c6].(func(*base.Module, int32, int32) int32)(m, e, c5)
	a = m.M
	c = gz
bc:
	if c != 0 {
		goto bd
	}
	da = 1707
	db = 0
be:
	dc = 0
	v = dc
	w = da
	x = dc
	y = db
	goto a
bb:
	gA = m.Env.PyObject_GetAttr(m, e, c5)
	a = m.M
	c = gA
	goto bc
bf:
	d = m.Env.PySet_New(m, Q)
	a = m.M
	if d != 0 {
		goto bg
	}
	bC = 0
	X = Q
	Y = bC
	Z = c
	aa = 1708
	ab = h
	ac = bC
	ad = bC
	goto i
bd:
	c7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c7 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c7 + 1
bh:
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bB
	gB = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	Q = m.Env.PyObject_VectorcallMethod(m, gC, b+80, int32(-2147483647), bB)
	a = m.M
	c8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c8 {
		goto Z
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c9
	if c9 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Z:
	if Q != 0 {
		goto bf
	}
	da = 1708
	db = bB
	goto be
bg:
	dd = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dd {
		goto aa
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = de
	if de != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aa:
	gD = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[225])))
	gE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(gE)+72))
	if dg == 0 {
		goto bi
	}
	gF = m.T0[dg].(func(*base.Module, int32, int32) int32)(m, e, df)
	a = m.M
	D = gF
bj:
	if D != 0 {
		goto bk
	}
	dh = 0
	v = dh
	w = 1709
	x = d
	y = dh
	goto a
bi:
	gG = m.Env.PyObject_GetAttr(m, e, df)
	a = m.M
	D = gG
	goto bj
bk:
	di = 0
	dj = Fn6788(m, aV, D)
	a = m.M
	if !(di <= dj) {
		av = di
		G = D
		aw = c
		ax = 0
		ay = 1709
		az = h
		aA = d
		goto e
	}
	dk = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dk {
		goto ab
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dl
	if dl != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ab:
	if dj != 0 {
		goto bl
	}
	dm = 1709
	q = m.Env.PyObject_RichCompare(m, h, d, int32(3))
	a = m.M
	if q == 0 {
		e3 = dm
		goto R
	}
	gH = m.G26
	if q == gH {
		goto ac
	}
	gI = m.G14
	if q == gI {
		goto ac
	}
	gJ = m.G5
	if q != gJ {
		goto bm
	}
ac:
	gK = m.G26
	bD = base.B2i32(q == gK)
bn:
	dn = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dn {
		goto ad
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = do
	if do != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ad:
	aY = 0
	if bD < aY {
		a0 = dm
		a1 = aY
		goto k
	}
	if bD == 0 {
		goto bo
	}
bl:
	dp = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[214])))
	bE = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[226])))
	gN = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	al = m.Env.X_PyDict_GetItem_KnownHash(m, gM, bE, gN)
	a = m.M
	if al == 0 {
		goto bp
	}
	dq = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dq {
		r = al
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = dq + 1
	r = al
ae:
	gR = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[227])))
	gS = *(*int32)(unsafe.Add(a, uint32(r)+4))
	du = *(*int32)(unsafe.Add(a, uint32(gS)+72))
	if du == 0 {
		goto bq
	}
	gT = m.T0[du].(func(*base.Module, int32, int32) int32)(m, r, dt)
	a = m.M
	s = gT
br:
	if s != 0 {
		goto bs
	}
	bT = c
	bU = r
	bV = 1710
	bW = h
	bX = d
	goto x
bo:
	dK = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[214])))
	bH = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[226])))
	gY = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, gX, bH, gY)
	a = m.M
	if ao == 0 {
		goto bt
	}
	dL = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dL {
		t = ao
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = dL + 1
	t = ao
af:
	g2 = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[228])))
	g3 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(g3)+72))
	if dP == 0 {
		goto bu
	}
	g4 = m.T0[dP].(func(*base.Module, int32, int32) int32)(m, t, dO)
	a = m.M
	n = g4
bv:
	if n != 0 {
		goto bw
	}
	dQ = 0
	X = t
	Y = dQ
	Z = c
	aa = 1711
	ab = h
	ac = d
	ad = dQ
	goto i
k:
	v = 0
	w = a0
	x = d
	y = a1
	goto a
bm:
	gL = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	bD = gL
	goto bn
bp:
	dr = m.Env.PyErr_Occurred(m)
	a = m.M
	if dr == 0 {
		goto bx
	}
	gO = m.G20
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	gQ = m.Env.PyErr_GivenExceptionMatches(m, dr, gP)
	a = m.M
	if gQ == 0 {
		goto S
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bx:
	ds = Fn6258(m, bE)
	a = m.M
	if ds == 0 {
		goto S
	}
	r = ds
	goto ae
bq:
	gU = m.Env.PyObject_GetAttr(m, r, dt)
	a = m.M
	s = gU
	goto br
bs:
	dv = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dv {
		goto ag
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dw
	if dw != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ag:
	gV = *(*int32)(unsafe.Add(a, uint32(s)+4))
	gW = m.G32
	if gV == gW {
		goto by
	}
	R = 0
	dB = b + 84
	am = s
	dC = -2147483646
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = R
	dD = 0
	an = Fn6235(m, am, dB, dC, dD)
	a = m.M
	if R == dD {
		goto z
	}
	dE = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dE {
		goto z
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dF
	if dF != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
z:
	dG = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dG {
		goto ah
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dH
	if dH != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ah:
	aZ = 1710
	if an == 0 {
		e3 = aZ
		goto R
	}
	S = 0
	Fn6291(m, an, S, S, S)
	a = m.M
	dI = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dI {
		a0 = aZ
		a1 = S
		goto k
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dJ
	if dJ != 0 {
		a0 = aZ
		a1 = S
		goto k
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	a0 = aZ
	a1 = S
	goto k
by:
	bF = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(s)+12))
	dx = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < dx {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = dx + 1
bA:
	dy = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < dy {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = dy + 1
bB:
	dz = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dz {
		goto ai
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dA
	if dA != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ai:
	R = bG
	dB = b + 80
	am = bF
	dC = 3
	goto bz
A:
	v = 0
	w = 1711
	x = d
	y = bS
	goto a
bt:
	dM = m.Env.PyErr_Occurred(m)
	a = m.M
	if dM == 0 {
		goto bC
	}
	gZ = m.G20
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = m.Env.PyErr_GivenExceptionMatches(m, dM, g0)
	a = m.M
	if g1 == 0 {
		bS = aY
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bC:
	dN = Fn6258(m, bH)
	a = m.M
	if dN == 0 {
		bS = aY
		goto A
	}
	t = dN
	goto af
bu:
	g5 = m.Env.PyObject_GetAttr(m, t, dO)
	a = m.M
	n = g5
	goto bv
bw:
	dR = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dR {
		goto aj
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dS
	if dS != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aj:
	g6 = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[229])))
	g7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(g7)+72))
	if dU == 0 {
		goto bD
	}
	g8 = m.T0[dU].(func(*base.Module, int32, int32) int32)(m, e, dT)
	a = m.M
	T = g8
bE:
	if T != 0 {
		goto bF
	}
	bT = c
	bU = n
	bV = 1712
	bW = h
	bX = d
	goto x
bD:
	g9 = m.Env.PyObject_GetAttr(m, e, dT)
	a = m.M
	T = g9
	goto bE
bF:
	ha = *(*int32)(unsafe.Add(a, uint32(n)+4))
	hb = m.G32
	if ha == hb {
		goto bG
	}
	U = 0
	dZ = b + 80 | 4
	ap = n
	d0 = -2147483645
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = U
	d1 = 0
	g = Fn6235(m, ap, dZ, d0, d1)
	a = m.M
	if U == d1 {
		goto B
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < d2 {
		goto B
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = d3
	if d3 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
B:
	d4 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < d4 {
		goto ak
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = d5
	if d5 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ak:
	d6 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < d6 {
		goto al
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = d7
	if d7 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
al:
	if g != 0 {
		goto bI
	}
	bS = 0
	goto A
bG:
	bI = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(n)+12))
	dV = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < dV {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = dV + 1
bJ:
	dW = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < dW {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = dW + 1
bK:
	dX = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dX {
		goto am
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dY
	if dY != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
am:
	U = bJ
	dZ = b + 80
	ap = bI
	d0 = 4
	goto bH
bI:
	d8 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hc = m.G13
	if d8 == hc {
		goto bL
	}
	hd = m.G11
	if d8 != hd {
		goto bM
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if d9 != 2 {
		aq = d9
		goto an
	}
	ea = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(ea)))
	eb = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < eb {
		ec = ea
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = eb + 1
	he = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ec = he
bN:
	bK = *(*int32)(unsafe.Add(a, uint32(ec)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(bK)))
	if ed <= 1073741823 {
		ek = ed
		el = a2
		bM = bK
		goto ao
	}
	ar = a2
	as = bK
ap:
	em = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < em {
		o = ar
		i = as
		goto l
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = en
	if en == 0 {
		eu = ar
		ev = g
		ew = as
		goto aq
	}
	o = ar
	i = as
l:
	hp = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[216])))
	if hq == 0 {
		goto ar
	}
	hr = m.G26
	if i == hr {
		goto as
	}
	hs = m.G14
	if i == hs {
		goto as
	}
	ht = m.G5
	if i != ht {
		goto bO
	}
as:
	hu = m.G26
	ey = base.B2i32(i == hu)
bP:
	if ey == 0 {
		goto ar
	}
	hv = m.G12
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	bO = 0
	Fn6291(m, hw, bO, bO, bO)
	a = m.M
bQ:
	v = o
	w = 1714
	x = d
	y = i
	goto a
at:
	eW = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eW {
		goto au
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eX
	if eX != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
au:
	eY = 0
	eZ = 1711
	hF = Fn6738(m)
	a = m.M
	if hF != 0 {
		b6 = eY
		b7 = z
		b8 = c
		b9 = eZ
		ca = h
		cb = d
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eV
	e0 = m.G1
	if z != 0 {
		goto bR
	}
	e1 = 29282
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e0 + e1
	hG = m.G34
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	hI = m.Env.PyErr_Format(m, hH, e0+56102, b+32)
	a = m.M
	b6 = eY
	b7 = z
	b8 = c
	b9 = eZ
	ca = h
	cb = d
	goto w
aq:
	m.Env.X_Py_Dealloc(m, ev)
	a = m.M
	o = eu
	i = ew
	goto l
bT:
	ep = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ep {
		goto av
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eq
	if eq != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
av:
	hm = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(hm)+112))
	z = m.T0[bN].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if z != 0 {
		goto bU
	}
	eV = 0
	goto at
aw:
	eo = 0
	av = eo
	G = g
	aw = c
	ax = eo
	ay = 1711
	az = h
	aA = d
	goto e
bM:
	j = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if j != 0 {
		goto bT
	}
	goto aw
ao:
	*(*int32)(unsafe.Add(a, uint32(bM))) = ek + 1
	ar = el
	as = bM
	goto ap
bV:
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ei = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ei {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = ei + 1
bW:
	bL = *(*int32)(unsafe.Add(a, uint32(g)+20))
	ej = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741824 <= ej {
		ar = a3
		as = bL
		goto ap
	}
	ek = ej
	el = a3
	bM = bL
	goto ao
an:
	if aq < 3 {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	hf = m.G1
	hg = m.G34
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	hi = m.Env.PyErr_Format(m, hh, hf+107363, b)
	a = m.M
	goto aw
bL:
	ee = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ee == 2 {
		goto bV
	}
	aq = ee
	goto an
bX:
	ef = 0
	if aq < ef {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aq
	eg = m.G1
	if aq == 1 {
		goto bZ
	}
	eh = 29282
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eg + eh
	hj = m.G34
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	hl = m.Env.PyErr_Format(m, hk, eg+56102, b+16)
	a = m.M
bY:
	av = ef
	G = g
	aw = c
	ax = 0
	ay = 1711
	az = h
	aA = d
	goto e
bZ:
	eh = 107899
	goto b0
bU:
	at = m.T0[bN].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if at == 0 {
		eV = 1
		goto at
	}
	er = 0
	hn = m.T0[bN].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	ho = Fn6741(m, hn, 2)
	a = m.M
	if !(er <= ho) {
		a5 = j
		bZ = z
		b0 = er
		b1 = c
		b2 = 1711
		b3 = h
		b4 = d
		b5 = at
		goto I
	}
	es = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < es {
		o = z
		i = at
		goto l
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = et
	if et != 0 {
		o = z
		i = at
		goto l
	}
	eu = z
	ev = j
	ew = at
	goto aq
ar:
	ez = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[214])))
	bP = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[230])))
	hy = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	au = m.Env.X_PyDict_GetItem_KnownHash(m, hx, bP, hy)
	a = m.M
	if au == 0 {
		goto b1
	}
	eA = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < eA {
		u = au
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = eA + 1
	u = au
ax:
	hC = *(*int32)(unsafe.Add(a, uint32(u)+4))
	hD = m.G32
	if hC == hD {
		goto b2
	}
	E = 0
	V = u
	eH = b + 84
	eI = -2147483648
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	eJ = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hE
	F = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[232])))
	if F == 0 {
		eT = E
		eU = V
		goto b4
	}
	eK = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eK {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = eK + 1
b5:
	eL = m.Env.PyObject_Vectorcall(m, V, eH, eI, F)
	a = m.M
	if E == 0 {
		goto C
	}
	eM = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eM {
		goto C
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eN
	if eN != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
C:
	eO = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eO {
		goto ay
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eP
	if eP != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ay:
	eQ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eQ {
		goto az
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eR
	if eR != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
az:
	if eL != 0 {
		aN = o
		aO = c
		aP = eL
		aQ = h
		aR = d
		aS = i
		goto u
	}
	eS = 0
	eT = eS
	eU = eS
b4:
	a6 = eT
	a7 = o
	a8 = c
	a9 = eU
	ba = 1715
	bb = h
	bc = d
	bd = i
	goto v
bO:
	ex = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if ex < 0 {
		goto bQ
	}
	ey = ex
	goto bP
b1:
	eB = m.Env.PyErr_Occurred(m)
	a = m.M
	if eB == 0 {
		goto aA
	}
	hz = m.G20
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	hB = m.Env.PyErr_GivenExceptionMatches(m, eB, hA)
	a = m.M
	if hB != 0 {
		goto b6
	}
	v = o
	w = 1715
	x = d
	y = i
	goto a
aA:
	eC = Fn6258(m, bP)
	a = m.M
	if eC != 0 {
		u = eC
		goto ax
	}
	v = o
	w = 1715
	x = d
	y = i
	goto a
b6:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aA
b2:
	bQ = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(u)+12))
	eD = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < eD {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = eD + 1
b7:
	eE = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < eE {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = eE + 1
b8:
	eF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eF {
		goto aB
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eG
	if eG != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aB:
	E = bR
	V = bQ
	eH = b + 80
	eI = 1
	goto b3
bR:
	e1 = 107899
	goto bS
aM:
	b6 = b5
	b7 = bZ
	b8 = b1
	b9 = b2
	ca = b3
	cb = b4
	goto w
}
func Fn9221(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cf, fh, d, fi, bf, bg, cg, bh, fj, fk, ac, aE, fl, fm, fn, aF int32
	var ch, ad, ci, bi, p, cj, bj, aG, fo, fp, fq, ck, cl, cm, aH, b int32
	var bk, Q, bl, t, bm, R, bn, S, bo, g, bp, cn, fr, fs, co, cp int32
	var cq, cr, cs, aI, ft, ct, bq, k, aJ, T, u, fu, fv, cu, fw, br int32
	var cv, bs, cw, bt, cx, bu, cy, cz, fx, fy, fz, cA, cB, cC, cD, cE int32
	var cF, fA, fB, fC, fD, cG, cH, cI, cJ, cK, fE, fF, cL, cM, cN, aK int32
	var fG, cO, h, aL, bv, K, L, C, U, fH, fI, cP, fJ, bw, cQ, bx int32
	var cR, cS, by, bz, cT, cU, fK, fL, fM, cV, cW, cX, fN, fO, fP, D int32
	var aM, cY, cZ, al, N, c0, c1, c2, fQ, fR, c3, c4, c5, c6, aN, fS int32
	var c7, bA, i, aO, ae, af, fT, fU, c8, fV, bB, c9, bC, da, bD, db int32
	var bE, dc, dd, fW, fX, fY, de, df, dg, dh, di, O, dj, dk, dl, dm int32
	var dn, fZ, f0, f1, f2, f3, do, f4, f5, am, dp, dq, dr, f6, ds, f7 int32
	var dt, du, dv, f8, dw, f9, ga, q, r, c, gb, dx, gc, gd, ge, gf int32
	var ao, aP, gg, bF, dy, gh, dz, gi, gj, dA, aQ, dB, gk, gl, dC, gm int32
	var gn, dD, dE, dF, aR, gp, dG, bG, l, aS, dH, aT, Z, V, gq, gr int32
	var dI, gs, bH, dJ, bI, dK, bJ, dL, bK, dM, dN, gt, gu, gv, dO, dP int32
	var dQ, bL, v, dR, dS, dT, an, e, ap, gw, dU, gx, gy, bM, dV, gz int32
	var dW, W, gA, gB, gC, gD, gE, aU, dX, dY, gF, dZ, gG, aV, bN, d0 int32
	var d1, d2, d3, d4, aq, d5, bO, bP, bQ, gH, gI, d6, d7, gJ, bR, d8 int32
	var gK, d9, X, gL, gM, gN, gO, gP, aW, ea, eb, gQ, gR, gS, gT, gU int32
	var ec, gV, bS, gW, gX, gY, bT, gZ, g0, bU, g1, g2, ed, g3, bV, g4 int32
	var g5, bW, ee, g6, aX, g7, ef, g8, eg, g9, bX, ha, hb, aY, hc, eh int32
	var hd, he, bY, hf, Y, hg, hh, hi, hj, hk, aZ, ei, ej, bZ, b0, aa int32
	var ek, hl, hm, f, el, em, a0, hn, en, eo, ep, b1, ar, b2, eq, er int32
	var es, et, eu, ho, ev, ew, b3, as, b4, ex, ey, b5, at, b6, ez, eA int32
	var P, eB, a1, a2, eC, eD, b7, b8, b9, eE, eF, eG, eH, eI, eJ, eK int32
	var eL, eM, eN, eO, a3, j, eP, eQ, hp, hq, hr, hs, eR, eS, ht, ca int32
	var eT, hu, hv, cb, a4, cc, cd, eU, eV, au, av, aw, n, E, s, F int32
	var G, H, I, o, J, eW, eX, eY, eZ, e0, e1, w, x, y, z, A int32
	var B, e2, hw, ce, a5, a6, a7, a8, a9, ba, e3, ax, ay, ag, az, ah int32
	var ai, aj, e4, e5, e6, e7, e8, e9, fa, fb, bb, bc, bd, fc, fd, ak int32
	var ab, be, fe, ff, fg, aA, aB int32
	var hx int64
	var hy, hz, aC, aD float64
	_, _, _, _ = fn, fq, fP, f3
	cf = 0
	fh = m.G0
	d = fh - 96
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = cf
	fi = m.G1
	hx = *(*int64)(unsafe.Add(a, uint32(fi)+uint32(_consts[233])))
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = hx
	if l3 == cf {
		goto L
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bf < 0 {
		goto g
	}
	if bf == 0 {
		goto L
	}
	switch l2 {
	case 0:
		goto M
	case 1:
		goto ay
	default:
	}
az:
	*(*int32)(unsafe.Add(a, uint32(d+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 1
	aG = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aG + 72751
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aG + 3522
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = aG + 107899
	fo = m.G16
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	fq = m.Env.PyErr_Format(m, fp, aG+107279, d+32)
	a = m.M
g:
	fg = m.G1
	Fn8953(m, fg+72741, 756, fg+1770)
	a = m.M
	aA = 0
	aB = d
j:
	m.G0 = aB + 96
	return aA
k:
	be = *(*int32)(unsafe.Add(a, uint32(ab)+84))
	if be == 0 {
		aA = ak
		aB = ab
		goto j
	}
	fe = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fe {
		aA = ak
		aB = ab
		goto j
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = ff
	if ff != 0 {
		aA = ak
		aB = ab
		goto j
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	aA = ak
	aB = ab
	goto j
N:
	fc = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fc {
		ak = bb
		ab = bc
		goto k
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fd
	if fd != 0 {
		ak = bb
		ab = bc
		goto k
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	ak = bb
	ab = bc
	goto k
l:
	if ah == 0 {
		goto r
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < e4 {
		goto r
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = e5
	if e5 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
r:
	if ai == 0 {
		goto s
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < e6 {
		goto s
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = e7
	if e7 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
s:
	if ag == 0 {
		goto t
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < e8 {
		goto t
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = e9
	if e9 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
t:
	if aj == 0 {
		goto u
	}
	fa = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fa {
		goto u
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fb
	if fb != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
u:
	if az == 0 {
		ak = ax
		ab = ay
		goto k
	}
	bb = ax
	bc = ay
	bd = az
	goto N
O:
	if 1073741823 < ce {
		ax = a5
		ay = d
		ag = a6
		az = a7
		ah = a8
		ai = a9
		aj = ba
		goto l
	}
	e3 = ce + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = e3
	if e3 != 0 {
		ax = a5
		ay = d
		ag = a6
		az = a7
		ah = a8
		ai = a9
		aj = ba
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	ax = a5
	ay = d
	ag = a6
	az = a7
	ah = a8
	ai = a9
	aj = ba
	goto l
c:
	e2 = m.G1
	Fn8953(m, e2+72741, B, e2+1770)
	a = m.M
	hw = *(*int32)(unsafe.Add(a, uint32(p)))
	ce = hw
	a5 = 0
	a6 = w
	a7 = x
	a8 = y
	a9 = z
	ba = A
	goto O
aA:
	aH = 0
	bk = cj
	bl = aH
	bm = ad
	bn = aH
	bo = aH
	bp = aH
	b = bk
	Q = bl
	t = bm
	R = bn
	S = bo
	g = bp
aB:
	cn = *(*int32)(unsafe.Add(a, uint32(t)+4))
	fr = m.G11
	if cn == fr {
		goto aC
	}
	fs = m.G13
	if cn != fs {
		goto aD
	}
aC:
	co = 0
	cp = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cp {
		bq = co
		k = t
		aJ = co
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = cp + 1
	cq = 0
	bq = cq
	k = t
	aJ = cq
P:
	T = bq
	u = 0
v:
	if aJ != 0 {
		goto aE
	}
	fu = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fv = m.G11
	cu = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if fu != fv {
		goto aF
	}
	if cu <= T {
		goto m
	}
	fw = *(*int32)(unsafe.Add(a, uint32(k)+12))
	br = *(*int32)(unsafe.Add(a, uint32(fw+T<<2)))
	cv = *(*int32)(unsafe.Add(a, uint32(br)))
	if cv < 1073741824 {
		bt = br
		cx = cv
		goto Q
	}
	bu = br
R:
	a3 = T + 1
	j = bu
aG:
	if u == 0 {
		goto w
	}
	eP = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eP {
		goto w
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eQ
	if eQ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
w:
	hp = m.G26
	if j == hp {
		goto S
	}
	hq = m.G14
	if j == hq {
		goto S
	}
	hr = m.G5
	if j != hr {
		goto aH
	}
S:
	hs = m.G26
	eS = base.B2i32(j == hs)
aI:
	if eS == 0 {
		T = a3
		u = j
		goto v
	}
	ht = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ca = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ht <= ca {
		goto aJ
	}
	eT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eT {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = eT + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ca + 1
	hu = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(hu+ca<<2))) = j
	T = a3
	u = j
	goto v
aL:
	cm = m.G1
	Fn8953(m, cm+72741, 762, cm+1770)
	a = m.M
	bb = 0
	bc = d
	bd = ad
	goto N
aM:
	if ac == 0 {
		goto g
	}
	ck = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ck {
		goto g
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cl
	if cl != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	goto g
x:
	ci = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ci {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = ci + 1
aN:
	bi = 0
	p = m.Env.PyList_New(m, bi)
	a = m.M
	if p == bi {
		goto aL
	}
	cj = m.Env.PyList_New(m, int32(0))
	a = m.M
	if cj != 0 {
		goto aA
	}
	bj = 0
	w = bj
	x = ad
	y = bi
	z = bj
	A = bj
	B = 764
	goto c
L:
	if l2 != 1 {
		goto az
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	ch = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ch {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = ch + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = aF
	ad = aF
	goto x
M:
	bh = 0
	fj = m.G1
	fk = Fn9114(m, l3, l1+l2<<2, d+88, bh, d+84, l2, bf, fj+72751, bh)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(d)+84))
	if fk < bh {
		goto aM
	}
	if l2 != 0 {
		ad = ac
		goto x
	}
	if ac != 0 {
		ad = ac
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(d+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = 1
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = aE + 72751
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = aE + 3522
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = aE + 107899
	fl = m.G16
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	fn = m.Env.PyErr_Format(m, fm, aE+107279, d+64)
	a = m.M
	goto g
ay:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)))
	cg = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < cg {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = cg + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = bg
	goto M
d:
	eW = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eW {
		goto T
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eX
	if eX != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
T:
	if n == 0 {
		goto y
	}
	eY = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eY {
		goto y
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eZ
	if eZ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
y:
	if o == 0 {
		goto z
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < e0 {
		goto z
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = e1
	if e1 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
z:
	w = E
	x = H
	y = J
	z = I
	A = F
	B = G
	goto c
i:
	n = au
	E = Q
	s = b
	F = g
	G = av
	H = t
	I = S
	o = aw
	J = R
	goto d
U:
	cc = 764
	cd = 0
	eU = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < eU {
		au = k
		av = cc
		aw = cd
		goto i
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = eV
	if eV != 0 {
		au = k
		av = cc
		aw = cd
		goto i
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	au = k
	av = cc
	aw = cd
	goto i
aQ:
	if cb != 0 {
		a4 = cb
		goto U
	}
	au = k
	av = 764
	aw = 0
	goto i
aD:
	cr = 764
	cs = 0
	aI = m.Env.PyObject_GetIter(m, t)
	a = m.M
	if aI == 0 {
		n = 0
		E = Q
		s = b
		F = g
		G = cr
		H = t
		I = S
		o = cs
		J = R
		goto d
	}
	ft = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(ft)+112))
	if ct == 0 {
		au = aI
		av = cr
		aw = cs
		goto i
	}
	bq = -1
	k = aI
	aJ = ct
	goto P
V:
	goto aQ
m:
	cA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cA {
		goto W
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cB
	if cB != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
W:
	if u == 0 {
		goto A
	}
	cC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cC {
		goto A
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cD
	if cD != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
A:
	cE = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cE {
		goto X
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cF
	if cF != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
X:
	fA = m.G26
	if b == fA {
		goto Y
	}
	fB = m.G14
	if b == fB {
		goto Y
	}
	fC = m.G5
	if b != fC {
		goto aR
	}
Y:
	fD = m.G26
	cH = base.B2i32(b == fD)
aS:
	if cH != 0 {
		goto aT
	}
	cI = *(*int32)(unsafe.Add(a, uint32(p)))
	if cI <= 1073741823 {
		goto aU
	}
	ax = p
	ay = d
	ag = Q
	az = b
	ah = R
	ai = S
	aj = g
	goto l
aE:
	cy = m.T0[aJ].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if cy != 0 {
		a3 = T
		j = cy
		goto aG
	}
	cz = m.Env.PyErr_Occurred(m)
	a = m.M
	if cz == 0 {
		goto m
	}
	fx = m.G15
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	fz = Fn8977(m, cz, fy)
	a = m.M
	if fz != 0 {
		goto aV
	}
	cb = u
	goto V
Q:
	*(*int32)(unsafe.Add(a, uint32(bt))) = cx + 1
	bu = bt
	goto R
aF:
	if cu <= T {
		goto m
	}
	bs = *(*int32)(unsafe.Add(a, uint32(k+16+T<<2)))
	cw = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < cw {
		bu = bs
		goto R
	}
	bt = bs
	cx = cw
	goto Q
aV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
aR:
	cG = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	if 0 <= cG {
		cH = cG
		goto aS
	}
	w = Q
	x = b
	y = R
	z = S
	A = g
	B = 765
	goto c
aT:
	cK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fE = m.G11
	if cK == fE {
		goto aW
	}
	fF = m.G13
	if cK != fF {
		goto aX
	}
aW:
	cL = 0
	cM = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cM {
		h = b
		aL = cL
		bv = cL
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = cM + 1
	cN = 0
	h = b
	aL = cN
	bv = cN
Z:
	K = Q
	L = R
	C = S
	U = bv
B:
	if aL != 0 {
		goto aY
	}
	fH = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fI = m.G11
	cP = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if fH != fI {
		goto aZ
	}
	if cP <= U {
		goto n
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(fJ+U<<2)))
	cQ = *(*int32)(unsafe.Add(a, uint32(bw)))
	if cQ < 1073741824 {
		cS = cQ
		by = bw
		goto aa
	}
	bz = bw
ab:
	D = bz
	aM = U + 1
a0:
	if L == 0 {
		goto C
	}
	cY = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cY {
		goto C
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cZ
	if cZ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
C:
	al = 0
	N = Fn9151(m, D, al, al)
	a = m.M
	if N != 0 {
		goto a1
	}
	n = 0
	E = K
	s = h
	F = g
	G = 768
	H = b
	I = C
	o = al
	J = D
	goto d
aU:
	cJ = cI + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = cJ
	ce = cJ
	a5 = p
	a6 = Q
	a7 = b
	a8 = R
	a9 = S
	ba = g
	goto O
ac:
	eO = 0
	n = eO
	E = eI
	s = eJ
	F = eM
	G = eN
	H = b
	I = eL
	o = eO
	J = eK
	goto d
ad:
	eI = eE
	eJ = eF
	eK = eG
	eL = eH
	eM = g
	eN = 767
	goto ac
aX:
	aK = m.Env.PyObject_GetIter(m, b)
	a = m.M
	if aK == 0 {
		w = Q
		x = b
		y = R
		z = S
		A = g
		B = 767
		goto c
	}
	fG = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(fG)+112))
	if cO == 0 {
		eE = Q
		eF = aK
		eG = R
		eH = S
		goto ad
	}
	h = aK
	aL = cO
	bv = -1
	goto Z
D:
	n = b7
	E = b8
	s = h
	F = g
	G = b9
	H = b
	I = N
	o = al
	J = D
	goto d
ae:
	gb = m.G5
	if c != gb {
		goto a2
	}
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = dx
	gc = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = gd
	ge = m.G6
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	ao = Fn8941(m, gf, d+92, -2147483647)
	a = m.M
	aP = 776
	gg = m.G5
	if ao == dx {
		w = q
		x = b
		y = r
		z = gg
		A = g
		B = aP
		goto c
	}
	bF = 0
	Fn8986(m, ao, bF, bF, bF)
	a = m.M
	dy = *(*int32)(unsafe.Add(a, uint32(ao)))
	gh = m.G5
	if 1073741823 < dy {
		w = q
		x = b
		y = r
		z = gh
		A = g
		B = aP
		goto c
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dz
	gi = m.G5
	if dz != 0 {
		w = q
		x = b
		y = r
		z = gi
		A = g
		B = aP
		goto c
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	gj = m.G5
	w = q
	x = b
	y = r
	z = gj
	A = g
	B = aP
	goto c
n:
	cV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cV {
		goto af
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cW
	if cW != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
af:
	if C != 0 {
		q = K
		r = L
		c = C
		goto ae
	}
	cX = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = cX + 64381
	fN = m.G43
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	fP = m.Env.PyErr_Format(m, fO, cX+10711, d+16)
	a = m.M
	w = K
	x = b
	y = L
	z = 0
	A = g
	B = 775
	goto c
aY:
	cT = m.T0[aL].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if cT != 0 {
		D = cT
		aM = U
		goto a0
	}
	cU = m.Env.PyErr_Occurred(m)
	a = m.M
	if cU == 0 {
		goto n
	}
	fK = m.G15
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = Fn8977(m, cU, fL)
	a = m.M
	if fM == 0 {
		eE = K
		eF = h
		eG = L
		eH = C
		goto ad
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
aa:
	*(*int32)(unsafe.Add(a, uint32(by))) = cS + 1
	bz = by
	goto ab
aZ:
	if cP <= U {
		goto n
	}
	bx = *(*int32)(unsafe.Add(a, uint32(h+16+U<<2)))
	cR = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < cR {
		bz = bx
		goto ab
	}
	cS = cR
	by = bx
	goto aa
a1:
	if C == 0 {
		goto E
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < c0 {
		goto E
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = c1
	if c1 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
E:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fQ = m.G11
	if c2 == fQ {
		goto a3
	}
	fR = m.G13
	if c2 != fR {
		goto a4
	}
a3:
	c3 = 0
	c4 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c4 {
		bA = c3
		i = b
		aO = c3
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c4 + 1
	c5 = 0
	bA = c5
	i = b
	aO = c5
ag:
	ae = bA
	af = K
a5:
	if aO != 0 {
		goto a6
	}
	fT = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fU = m.G11
	c8 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if fT != fU {
		goto a7
	}
	if c8 <= ae {
		goto o
	}
	fV = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(fV+ae<<2)))
	c9 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if c9 < 1073741824 {
		bD = bB
		db = c9
		goto ah
	}
	bE = bB
ai:
	di = ae + 1
	O = bE
a8:
	if af == 0 {
		goto F
	}
	dj = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dj {
		goto F
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dk
	if dk != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
F:
	dl = *(*int32)(unsafe.Add(a, uint32(O)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+56))
	if dm == 0 {
		goto a9
	}
	dn = *(*int32)(unsafe.Add(a, uint32(dm)+4))
	if dn != 0 {
		goto ba
	}
a9:
	fZ = *(*int32)(unsafe.Add(a, uint32(dl)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = fZ
	f0 = m.G1
	f1 = m.G16
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	f3 = m.Env.PyErr_Format(m, f2, f0+72199, d)
	a = m.M
	b7 = i
	b8 = O
	b9 = 770
	goto D
a4:
	c6 = 769
	aN = m.Env.PyObject_GetIter(m, b)
	a = m.M
	if aN == 0 {
		n = 0
		E = K
		s = h
		F = g
		G = c6
		H = b
		I = N
		o = al
		J = D
		goto d
	}
	fS = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(fS)+112))
	if c7 == 0 {
		b7 = aN
		b8 = K
		b9 = c6
		goto D
	}
	bA = -1
	i = aN
	aO = c7
	goto ag
bb:
	f6 = m.G5
	ds = *(*int32)(unsafe.Add(a, uint32(f6)))
	if 1073741823 < ds {
		goto bc
	}
	f7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(f7))) = ds + 1
bc:
	dt = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dt {
		goto aj
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = du
	if du != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aj:
	dv = *(*int32)(unsafe.Add(a, uint32(i)))
	f8 = m.G5
	if 1073741823 < dv {
		K = O
		L = D
		C = f8
		U = aM
		goto B
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dw
	f9 = m.G5
	if dw != 0 {
		K = O
		L = D
		C = f9
		U = aM
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	ga = m.G5
	K = O
	L = D
	C = ga
	U = aM
	goto B
o:
	de = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < de {
		goto ak
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = df
	if df != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ak:
	dg = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dg {
		goto al
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dh
	if dh != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
al:
	q = af
	r = D
	c = N
	goto ae
a6:
	dc = m.T0[aO].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if dc != 0 {
		di = ae
		O = dc
		goto a8
	}
	dd = m.Env.PyErr_Occurred(m)
	a = m.M
	if dd == 0 {
		goto o
	}
	fW = m.G15
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	fY = Fn8977(m, dd, fX)
	a = m.M
	if fY != 0 {
		goto bd
	}
	n = i
	E = af
	s = h
	F = g
	G = 769
	H = b
	I = N
	o = al
	J = D
	goto d
ah:
	*(*int32)(unsafe.Add(a, uint32(bD))) = db + 1
	bE = bD
	goto ai
a7:
	if c8 <= ae {
		goto o
	}
	bC = *(*int32)(unsafe.Add(a, uint32(i+16+ae<<2)))
	da = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < da {
		bE = bC
		goto ai
	}
	bD = bC
	db = da
	goto ah
bd:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
ba:
	do = 770
	f4 = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[235])))
	am = m.T0[dn].(func(*base.Module, int32, int32) int32)(m, O, f5)
	a = m.M
	if am == 0 {
		b7 = i
		b8 = O
		b9 = do
		goto D
	}
	dp = m.Env.PySequence_Contains(m, am, N)
	a = m.M
	if !(0 <= dp) {
		n = i
		E = O
		s = h
		F = g
		G = do
		H = b
		I = N
		o = am
		J = D
		goto d
	}
	dq = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dq {
		goto am
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dr
	if dr != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
am:
	if dp != 1 {
		ae = di
		af = O
		goto a5
	}
	goto bb
a2:
	dA = *(*int32)(unsafe.Add(a, uint32(p)+16))
	aQ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if dA <= aQ {
		goto an
	}
	if aQ <= dA>>1 {
		goto an
	}
	dB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dB {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dB + 1
be:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = aQ + 1
	gk = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(gk+aQ<<2))) = c
bf:
	dC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gm = m.G11
	if dC == gm {
		goto bg
	}
	gn = m.G13
	if dC != gn {
		goto bh
	}
bg:
	dD = 0
	dE = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dE {
		bG = dD
		l = b
		aS = dD
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = dE + 1
	dF = 0
	bG = dF
	l = b
	aS = dF
ao:
	dH = 16
	aT = c + dH
	Z = bG
	V = g
ap:
	if aS != 0 {
		goto bi
	}
	gq = *(*int32)(unsafe.Add(a, uint32(l)+4))
	gr = m.G11
	dI = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if gq != gr {
		goto bj
	}
	if dI <= Z {
		goto p
	}
	gs = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(gs+Z<<2)))
	dJ = *(*int32)(unsafe.Add(a, uint32(bH)))
	if dJ < 1073741824 {
		bJ = bH
		dL = dJ
		goto aq
	}
	bK = bH
ar:
	bL = Z + 1
	v = bK
bk:
	if V == 0 {
		goto G
	}
	dR = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dR {
		goto G
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dS
	if dS != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
G:
	dT = 780
	an = 0
	e = Fn9151(m, v, an, an)
	a = m.M
	if e != 0 {
		goto bl
	}
	n = 0
	E = q
	s = l
	F = v
	G = dT
	H = b
	I = c
	o = an
	J = r
	goto d
an:
	gl = m.Env.PyList_Append(m, p, c)
	a = m.M
	if gl != -1 {
		goto bf
	}
	w = q
	x = b
	y = r
	z = c
	A = g
	B = 777
	goto c
as:
	eI = q
	eJ = eC
	eK = r
	eL = c
	eM = eD
	eN = 779
	goto ac
bh:
	aR = m.Env.PyObject_GetIter(m, b)
	a = m.M
	if aR == 0 {
		w = q
		x = b
		y = r
		z = c
		A = g
		B = 779
		goto c
	}
	gp = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(gp)+112))
	if dG == 0 {
		eC = aR
		eD = g
		goto as
	}
	bG = -1
	l = aR
	aS = dG
	goto ao
q:
	n = e
	E = q
	s = l
	F = v
	G = dT
	H = b
	I = c
	o = a2
	J = r
	goto d
bm:
	n = a1
	E = q
	s = l
	F = v
	G = 781
	H = b
	I = c
	o = 0
	J = r
	goto d
p:
	dO = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dO {
		goto at
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dP
	if dP != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
at:
	dQ = m.Env.PyList_New(m, int32(0))
	a = m.M
	if dQ != 0 {
		bk = dQ
		bl = q
		bm = b
		bn = r
		bo = c
		bp = V
		b = bk
		Q = bl
		t = bm
		R = bn
		S = bo
		g = bp
		goto aB
	}
	w = q
	x = b
	y = r
	z = c
	A = V
	B = 764
	goto c
bi:
	dM = m.T0[aS].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if dM != 0 {
		bL = Z
		v = dM
		goto bk
	}
	dN = m.Env.PyErr_Occurred(m)
	a = m.M
	if dN == 0 {
		goto p
	}
	gt = m.G15
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	gv = Fn8977(m, dN, gu)
	a = m.M
	if gv == 0 {
		eC = l
		eD = V
		goto as
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
aq:
	*(*int32)(unsafe.Add(a, uint32(bJ))) = dL + 1
	bK = bJ
	goto ar
bj:
	if dI <= Z {
		goto p
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l+dH+Z<<2)))
	dK = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < dK {
		bK = bI
		goto ar
	}
	bJ = bI
	dL = dK
	goto aq
bl:
	ap = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gw = m.G25
	if ap != gw {
		goto bn
	}
	dU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gx = m.G25
	if dU != gx {
		goto bo
	}
	hy = *(*float64)(unsafe.Add(a, uint32(e)+8))
	hz = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if base.F64_ne(hy, hz) != 0 {
		goto a
	}
	f = 1
b:
	el = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < el {
		goto au
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = em
	if em != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
au:
	if f == 0 {
		Z = bL
		V = v
		goto ap
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	hn = *(*int32)(unsafe.Add(a, uint32(a0)+84))
	en = hn & 96
	if en == 32 {
		goto H
	}
	eo = *(*int32)(unsafe.Add(a, uint32(a0)+56))
	if eo == 0 {
		goto H
	}
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+8))
	if ep == 0 {
		goto H
	}
	b1 = 0
	ar = m.Env.PyLong_FromSsize_t(m, b1)
	a = m.M
	if ar == b1 {
		a1 = b1
		goto I
	}
	b2 = m.T0[ep].(func(*base.Module, int32, int32, int32) int32)(m, v, ar, 0)
	a = m.M
	eq = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eq {
		P = b2
		goto e
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = er
	if er != 0 {
		P = b2
		goto e
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	P = b2
e:
	eB = 0
	if eB <= P {
		Z = bL
		V = v
		goto ap
	}
	a1 = eB
I:
	goto bm
bp:
	hl = *(*int32)(unsafe.Add(a, uint32(e)+12))
	hm = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = base.B2i32(hl-hm == 0)
	goto b
f:
	ek = 0
	if aa < ek {
		a2 = ek
		goto q
	}
	f = aa
	goto b
J:
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
	aa = bZ
	goto f
h:
	Y = m.Env.PyObject_RichCompare(m, e, c, int32(2))
	a = m.M
	if Y == 0 {
		a2 = an
		goto q
	}
	hg = m.G26
	if Y == hg {
		goto av
	}
	hh = m.G14
	if Y == hh {
		goto av
	}
	hi = m.G5
	if Y != hi {
		goto bq
	}
av:
	hj = m.G26
	aZ = base.B2i32(Y == hj)
br:
	ei = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ei {
		aa = aZ
		goto f
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ej
	if ej != 0 {
		aa = aZ
		goto f
	}
	bZ = aZ
	b0 = Y
	goto J
a:
	f = 0
	goto b
bn:
	gF = m.G27
	if ap != gF {
		goto bs
	}
	if e == c {
		f = 1
		goto b
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gG = m.G27
	if dZ != gG {
		goto bt
	}
	aV = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aV != bN {
		goto bu
	}
	aq = int32(uint32(aV) >> 3)
bv:
	if aq == 0 {
		f = 1
		goto b
	}
	if aq == 1 {
		goto bp
	}
	d5 = aq << 2
	bO = c + 8 + d5
	bP = e + d5 + 8
	bQ = aq
bw:
	gH = *(*int32)(unsafe.Add(a, uint32(bP)))
	gI = *(*int32)(unsafe.Add(a, uint32(bO)))
	d6 = gH - gI
	if uint32(bQ) < 2 {
		goto bx
	}
	d7 = -4
	if d6 == 0 {
		bO = bO + d7
		bP = bP + d7
		bQ = bQ + -1
		goto bw
	}
bx:
	f = base.B2i32(d6 == 0)
	goto b
bo:
	gy = m.G27
	if dU != gy {
		goto h
	}
	aC = *(*float64)(unsafe.Add(a, uint32(e)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(bM) {
		goto by
	}
	dV = 1
	gz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.F64_ne(aC, base.F64_convert_i32_s(gz*(dV-bM&3))) != 0 {
		goto a
	}
	f = dV
	goto b
by:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(aC)<<1) {
		goto a
	}
	dW = bM & 3
	if base.F64_ge(aC, float64(0)) == 0 {
		goto bz
	}
	if 1 < uint32(dW) {
		goto a
	}
	if base.F64_lt(aC, float64(1.073741824e+09)) != 0 {
		goto a
	}
bA:
	W = m.Env.PyObject_RichCompare(m, e, c, int32(2))
	a = m.M
	if W == 0 {
		a2 = an
		goto q
	}
	gA = m.G26
	if W == gA {
		goto aw
	}
	gB = m.G14
	if W == gB {
		goto aw
	}
	gC = m.G5
	if W != gC {
		goto bB
	}
aw:
	gD = m.G26
	aU = base.B2i32(W == gD)
bC:
	dX = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dX {
		aa = aU
		goto f
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dY
	if dY == 0 {
		bZ = aU
		b0 = W
		goto J
	}
	aa = aU
	goto f
bz:
	if dW == 0 {
		goto a
	}
	if base.F64_gt(aC, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto bA
bB:
	gE = m.Env.PyObject_IsTrue(m, W)
	a = m.M
	aU = gE
	goto bC
bs:
	gQ = m.G33
	if ap != gQ {
		goto bD
	}
	if e != c {
		goto bE
	}
	f = 1
	goto b
bt:
	gJ = m.G25
	if dZ != gJ {
		goto h
	}
	aD = *(*float64)(unsafe.Add(a, uint32(c)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(bR) {
		goto bF
	}
	d8 = 1
	gK = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if base.F64_ne(aD, base.F64_convert_i32_s(gK*(d8-bR&3))) != 0 {
		goto a
	}
	f = d8
	goto b
bu:
	d0 = 3
	d1 = aV & d0
	if d1 != bN&d0 {
		f = 0
		goto b
	}
	d2 = 0
	d3 = 3
	d4 = int32(uint32(aV) >> (uint(d3) % 32))
	if base.B2i32(d4-int32(uint32(bN)>>(uint(d3)%32)) != d2)&base.B2i32(d1 != 1) != 0 {
		f = d2
		goto b
	}
	aq = d4
	goto bv
bF:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(aD)<<1) {
		goto a
	}
	d9 = bR & 3
	if base.F64_ge(aD, float64(0)) == 0 {
		goto bG
	}
	if 1 < uint32(d9) {
		goto a
	}
	if base.F64_lt(aD, float64(1.073741824e+09)) != 0 {
		goto a
	}
bH:
	X = m.Env.PyObject_RichCompare(m, e, c, int32(2))
	a = m.M
	if X == 0 {
		a2 = an
		goto q
	}
	gL = m.G26
	if X == gL {
		goto ax
	}
	gM = m.G14
	if X == gM {
		goto ax
	}
	gN = m.G5
	if X != gN {
		goto bI
	}
ax:
	gO = m.G26
	aW = base.B2i32(X == gO)
bJ:
	ea = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ea {
		aa = aW
		goto f
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eb
	if eb == 0 {
		bZ = aW
		b0 = X
		goto J
	}
	aa = aW
	goto f
bG:
	if d9 == 0 {
		goto a
	}
	if base.F64_gt(aD, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto bH
bI:
	gP = m.Env.PyObject_IsTrue(m, X)
	a = m.M
	aW = gP
	goto bJ
bD:
	gU = m.G42
	if ap != gU {
		goto bK
	}
	if e != c {
		goto bL
	}
	f = 1
	goto b
bE:
	gR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gS = m.G33
	if gR != gS {
		goto h
	}
	gT = m.Env.PyUnicode_Equal(m, e, c)
	a = m.M
	f = base.B2i32(gT != 0)
	goto b
bK:
	g5 = m.G38
	if ap != g5 {
		goto h
	}
	bW = 1
	if e == c {
		f = bW
		goto b
	}
	ee = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g6 = m.G38
	if ee != g6 {
		goto bM
	}
	aX = *(*int32)(unsafe.Add(a, uint32(e)+8))
	g7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aX != g7 {
		goto a
	}
	if aX == 0 {
		f = bW
		goto b
	}
	ef = *(*int32)(unsafe.Add(a, uint32(e)+20))
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(ef))))
	eg = *(*int32)(unsafe.Add(a, uint32(c)+20))
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(eg))))
	if g8 != g9 {
		goto a
	}
	bX = 1
	if aX == bX {
		f = bX
		goto b
	}
	ha = m.Env.Memcmp(m, ef, eg, aX)
	a = m.M
	if ha != 0 {
		goto a
	}
	f = bX
	goto b
bL:
	ec = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gV = m.G42
	if ec != gV {
		goto bN
	}
	bS = *(*int32)(unsafe.Add(a, uint32(e)+8))
	gW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bS != gW {
		goto a
	}
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	if gX != gY {
		goto a
	}
	bT = 1
	if bS == bT {
		f = bT
		goto b
	}
	gZ = m.Env.Memcmp(m, e+16, aT, bS)
	a = m.M
	if gZ != 0 {
		goto a
	}
	f = bT
	goto b
bN:
	g0 = m.G38
	if ec != g0 {
		goto h
	}
	bU = *(*int32)(unsafe.Add(a, uint32(e)+8))
	g1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bU != g1 {
		goto a
	}
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	ed = *(*int32)(unsafe.Add(a, uint32(c)+20))
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(ed))))
	if g2 != g3 {
		goto a
	}
	bV = 1
	if bU == bV {
		f = bV
		goto b
	}
	g4 = m.Env.Memcmp(m, e+16, ed, bU)
	a = m.M
	if g4 != 0 {
		goto a
	}
	f = bV
	goto b
bM:
	hb = m.G42
	if ee != hb {
		goto h
	}
	aY = *(*int32)(unsafe.Add(a, uint32(e)+8))
	hc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aY != hc {
		goto a
	}
	if aY == 0 {
		f = bW
		goto b
	}
	eh = *(*int32)(unsafe.Add(a, uint32(e)+20))
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(eh))))
	he = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	if hd != he {
		goto a
	}
	bY = 1
	if aY == bY {
		f = bY
		goto b
	}
	hf = m.Env.Memcmp(m, eh, aT, aY)
	a = m.M
	if hf == 0 {
		f = bY
		goto b
	}
	goto a
bq:
	hk = m.Env.PyObject_IsTrue(m, Y)
	a = m.M
	aZ = hk
	goto br
H:
	es = *(*int32)(unsafe.Add(a, uint32(a0)+52))
	if es == 0 {
		goto bO
	}
	et = *(*int32)(unsafe.Add(a, uint32(es)+20))
	if et != 0 {
		eu = 0
		ho = m.T0[et].(func(*base.Module, int32, int32, int32) int32)(m, v, eu, eu)
		a = m.M
		P = ho
		goto e
	}
bO:
	if en != 32 {
		goto K
	}
	ev = *(*int32)(unsafe.Add(a, uint32(a0)+56))
	if ev == 0 {
		goto K
	}
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+8))
	if ew == 0 {
		goto K
	}
	b3 = 0
	as = m.Env.PyLong_FromSsize_t(m, b3)
	a = m.M
	if as == b3 {
		a1 = b3
		goto I
	}
	b4 = m.T0[ew].(func(*base.Module, int32, int32, int32) int32)(m, v, as, 0)
	a = m.M
	ex = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ex {
		P = b4
		goto e
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = ey
	if ey != 0 {
		P = b4
		goto e
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	P = b4
	goto e
K:
	b5 = 0
	at = m.Env.PyLong_FromSsize_t(m, b5)
	a = m.M
	if at == b5 {
		a1 = b5
		goto I
	}
	b6 = m.Env.PyObject_DelItem(m, v, at)
	a = m.M
	ez = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ez {
		P = b6
		goto e
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = eA
	if eA != 0 {
		P = b6
		goto e
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	P = b6
	goto e
aH:
	eR = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if eR < 0 {
		cb = j
		goto V
	}
	eS = eR
	goto aI
aJ:
	hv = m.Env.PyList_Append(m, b, j)
	a = m.M
	if hv == 0 {
		T = a3
		u = j
		goto v
	}
	a4 = j
	goto U
}
