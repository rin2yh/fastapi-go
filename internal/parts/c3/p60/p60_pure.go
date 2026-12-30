//go:build !arm64 && !amd64

package p60

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p59"
	"unsafe"
)

func Fn886(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bL, eX, b, eY, bd, be, bM, eZ, e0, I, aQ, e1, e2, e3, aR, bN int32
	var aj, bf, bO, aS, bP, e4, bQ, bR, ak, e5, aT, e6, e7, e8, bS, bT int32
	var e9, bU, bV, bW, bX, bY, bZ, b0, c, b1, b2, fa, bg, fb, al, b3 int32
	var b4, fc, fd, fe, b5, w, ff, fg, bh, bi, b6, b7, b8, b9, ca, am int32
	var Z, cb, fh, e, cc, cd, ce, cf, fi, fj, fk, fl, cg, ch, ci, J int32
	var cj, fm, fn, ck, an, cl, cm, cn, bj, co, fo, cp, fp, bk, fq, ao int32
	var cq, cr, fr, fs, ft, cs, x, fu, fv, bl, bm, ct, cu, cv, cw, cx int32
	var ap, aa, cy, fw, d, cz, cA, cB, cC, y, cD, fx, bn, fy, aq, cE int32
	var cF, cG, fz, fA, fB, bo, fC, ar, bp, cH, cI, fD, bq, fE, as, cJ int32
	var cK, fF, fG, fH, cL, t, cM, fI, br, fJ, at, cN, cO, fK, fL, fM int32
	var cP, u, aU, ab, au, fN, fO, bs, bt, cQ, cR, cS, cT, ac, av, cU int32
	var cV, bu, cW, cX, cY, cZ, c0, c1, aV, z, fP, c2, c3, c4, fQ, fR int32
	var fS, fT, fU, fV, fW, ad, c5, c6, fX, c7, c8, ae, c9, da, bv, aW int32
	var db, dc, dd, bw, de, df, dg, dh, aX, aY, aZ, di, dj, a0, dk, fY int32
	var dl, dm, K, fZ, f0, dn, do, dp, dq, C, dr, ds, f1, aw, f2, f3 int32
	var f4, f5, f6, r, dt, du, f7, f8, dv, ax, a1, dw, dx, dy, dz, dA int32
	var f9, a2, bx, dB, f, dC, A, ga, gb, gc, gd, ge, by, dD, dE, v int32
	var a3, dF, gf, bz, gg, ay, dG, dH, gh, gi, gj, dI, L, dJ, dK, dL int32
	var dM, dN, dO, gk, bA, gl, az, dP, dQ, gm, gn, gp, dR, D, dS, gq int32
	var gr, af, dT, dU, dV, dW, dX, dY, gs, gt, E, gu, dZ, gv, d0, gw int32
	var gx, s, d1, d2, d3, gy, gz, F, gA, d4, gB, d5, gC, gD, ag, d6 int32
	var d7, gE, gF, bB, bC, d8, d9, ea, eb, ec, ed, bD, aA, ee, ef, eg int32
	var eh, ei, ah, G, ej, gG, gH, gI, a4, ek, gJ, gK, gL, a5, el, em int32
	var en, gM, gN, gO, eo, gP, bE, gQ, gR, bF, ep, gS, gT, gU, gV, B int32
	var gW, gX, bG, bH, eq, er, es, et, eu, aB, ev, ai, ew, ex, ey, ez int32
	var eA, eB, eC, N, O, P, H, Q, R, S, eD, eE, T, U, V, W int32
	var X, Y, eF, eG, aC, aD, aE, aF, aG, a6, a7, a8, a9, ba, eH, eI int32
	var aH, aI, aJ, aK, aL, aM, aN, aO, eJ, eK, bI, bJ, bK, eL, g, h int32
	var i, j, k, eM, l, n, q, o, p, eN, eO, eP, eQ, eR, eS, eT int32
	var eU, bb, eV, eW, aP int32
	var gY, bc int64
	_, _, _, _, _ = e3, e5, e8, fU, fZ
	bL = 0
	eX = m.G0
	b = eX - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bL
	eY = m.G1
	gY = *(*int64)(unsafe.Add(a, uint32(eY)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gY
	if l3 == bL {
		goto y
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bd < 0 {
		goto c
	}
	if bd == 0 {
		goto y
	}
	switch l2 {
	case 0:
		goto z
	case 1:
		goto aA
	default:
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	aT = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aT + 18026
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aT + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aT + 89434
	e6 = m.G13
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	e8 = m.Env.PyErr_Format(m, e7, aT+88888, b+16)
	a = m.M
c:
	b0 = m.G1
	Fn762(m, b0+18007, 218, b0+2085)
	a = m.M
	aP = 0
e:
	m.G0 = b + 96
	return aP
b:
	if l == 0 {
		goto h
	}
	eN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eN {
		goto h
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eO
	if eO != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
	if n == 0 {
		goto i
	}
	eP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eP {
		goto i
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eQ
	if eQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
i:
	if o == 0 {
		goto j
	}
	eR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eR {
		goto j
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eS
	if eS != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
j:
	eT = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eT {
		goto A
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eU
	if eU != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
A:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bb == 0 {
		aP = p
		goto e
	}
	eV = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < eV {
		aP = p
		goto e
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = eW
	if eW != 0 {
		aP = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
	aP = p
	goto e
a:
	eM = m.G1
	Fn762(m, eM+18007, k, eM+2085)
	a = m.M
	l = g
	n = h
	q = i
	o = j
	p = 0
	goto b
k:
	eL = 0
	g = eL
	h = eL
	i = bI
	j = bJ
	k = bK
	goto a
B:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aj
	b1 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < b1 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = b1 + 1
aC:
	b2 = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[3])))
	bg = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[4])))
	fb = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	al = m.Env.X_PyDict_GetItem_KnownHash(m, fa, bg, fb)
	a = m.M
	if al == 0 {
		goto aD
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < b3 {
		w = al
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = b3 + 1
	w = al
C:
	ff = *(*int32)(unsafe.Add(a, uint32(w)+4))
	fg = m.G28
	if ff == fg {
		goto aE
	}
	ca = b + 76
	am = w
	Z = 0
	cb = -2147483647
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Z
	fh = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fh
	e = Fn768(m, am, ca, cb)
	a = m.M
	if Z == 0 {
		goto l
	}
	cc = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cc {
		goto l
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cd
	if cd != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
l:
	ce = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ce {
		goto D
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cf
	if cf != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
D:
	if e == 0 {
		goto m
	}
	fi = m.G11
	if e == fi {
		goto E
	}
	fj = m.G12
	if e == fj {
		goto E
	}
	fk = m.G5
	if e != fk {
		goto aG
	}
E:
	fl = m.G11
	ci = base.B2i32(e == fl)
aH:
	if ci == 0 {
		goto F
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cj {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cj + 1
aI:
	fm = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[5])))
	ck = m.Env.PyObject_HasAttrWithError(m, J, fn)
	a = m.M
	if ck != -1 {
		goto aJ
	}
	an = 0
	N = an
	O = an
	P = an
	H = J
	Q = 229
	R = an
	S = an
d:
	eD = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eD {
		goto G
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eE
	if eE != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
G:
	if P == 0 {
		aC = N
		aD = O
		aE = Q
		aF = R
		aG = S
		goto n
	}
	T = N
	U = O
	V = P
	W = Q
	X = R
	Y = S
f:
	eF = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eF {
		aC = T
		aD = U
		aE = W
		aF = X
		aG = Y
		goto n
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eG
	if eG != 0 {
		aC = T
		aD = U
		aE = W
		aF = X
		aG = Y
		goto n
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	aC = T
	aD = U
	aE = W
	aF = X
	aG = Y
n:
	if aG == 0 {
		aH = aC
		aI = aD
		aJ = aE
		aK = aF
		goto o
	}
	a6 = aC
	a7 = aD
	a8 = aE
	a9 = aF
	ba = aG
aK:
	eH = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < eH {
		aH = a6
		aI = a7
		aJ = a8
		aK = a9
		goto o
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = eI
	if eI != 0 {
		aH = a6
		aI = a7
		aJ = a8
		aK = a9
		goto o
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
	aH = a6
	aI = a7
	aJ = a8
	aK = a9
o:
	if aK == 0 {
		g = e
		h = aH
		i = c
		j = aI
		k = aJ
		goto a
	}
	aL = aH
	aM = aI
	aN = aJ
	aO = aK
H:
	eJ = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eJ {
		g = e
		h = aL
		i = c
		j = aM
		k = aN
		goto a
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eK
	if eK != 0 {
		g = e
		h = aL
		i = c
		j = aM
		k = aN
		goto a
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	g = e
	h = aL
	i = c
	j = aM
	k = aN
	goto a
I:
	e9 = *(*int32)(unsafe.Add(a, uint32(aS)+152))
	bU = m.T0[e9].(func(*base.Module, int32, int32) int32)(m, aS, 0)
	a = m.M
	if bU != 0 {
		c = bU
		goto B
	}
	bV = 0
	bW = 218
	bX = m.G5
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < bY {
		bI = bX
		bJ = bV
		bK = bW
		goto k
	}
	bZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bZ))) = bY + 1
	bI = bZ
	bJ = bV
	bK = bW
	goto k
aL:
	if I == 0 {
		goto c
	}
	bS = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bS {
		goto c
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bT
	if bT != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto c
p:
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bf
	bO = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[1])))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[2])))
	if bP < 1 {
		goto I
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(aS)+16))
	if e4 != 12 {
		goto I
	}
	bQ = m.G1
	bR = bP + -1
	*(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[2]))) = bR
	ak = *(*int32)(unsafe.Add(a, uint32(bQ+757924+bR<<2)+1476))
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(ak))) = 0
	e5 = m.Env.PyObject_Init(m, ak, aS)
	a = m.M
	m.Env.PyObject_GC_Track(m, ak)
	a = m.M
	c = ak
	goto B
y:
	if l2 != 1 {
		goto aB
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l1)))
	bN = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bN {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bN + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aR
	aj = aR
	goto p
z:
	eZ = m.G1
	e0 = Fn860(m, l3, l1+l2<<2, b+72, b+68, l2, bd, eZ+18026)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if e0 < 0 {
		goto aL
	}
	if l2 != 0 {
		aj = I
		goto p
	}
	if I != 0 {
		aj = I
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	aQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aQ + 18026
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aQ + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aQ + 89434
	e1 = m.G13
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	e3 = m.Env.PyErr_Format(m, e2, aQ+88888, b+48)
	a = m.M
	goto c
aA:
	be = *(*int32)(unsafe.Add(a, uint32(l1)))
	bM = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < bM {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = bM + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = be
	goto z
m:
	bI = c
	bJ = 0
	bK = 228
	goto k
aD:
	b4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b4 == 0 {
		goto aO
	}
	fc = m.G15
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = m.Env.PyErr_GivenExceptionMatches(m, b4, fd)
	a = m.M
	if fe == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aO:
	b5 = Fn774(m, bg)
	a = m.M
	if b5 == 0 {
		goto m
	}
	w = b5
	goto C
aE:
	bh = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(w)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < b6 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = b6 + 1
aP:
	b7 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < b7 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = b7 + 1
aQ:
	b8 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b8 {
		goto J
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = b9
	if b9 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
J:
	ca = b + 72
	am = bh
	Z = bi
	cb = 2
	goto aF
aG:
	cg = 0
	ch = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if cg <= ch {
		ci = ch
		goto aH
	}
	g = e
	h = 0
	i = c
	j = cg
	k = 229
	goto a
aR:
	cp = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[3])))
	bk = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[6])))
	fq = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, fp, bk, fq)
	a = m.M
	if ao == 0 {
		goto aS
	}
	cq = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cq {
		x = ao
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = cq + 1
	x = ao
K:
	fu = *(*int32)(unsafe.Add(a, uint32(x)+4))
	fv = m.G28
	if fu == fv {
		goto aT
	}
	cx = b + 76
	ap = x
	aa = 0
	cy = -2147483647
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aa
	fw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fw
	d = Fn768(m, ap, cx, cy)
	a = m.M
	if aa == 0 {
		goto q
	}
	cz = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cz {
		goto q
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cA
	if cA != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
q:
	cB = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cB {
		goto L
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cC
	if cC != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
L:
	y = 0
	if d == y {
		eC = y
		goto M
	}
	cD = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[3])))
	bn = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[7])))
	fy = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, fx, bn, fy)
	a = m.M
	if aq == 0 {
		goto aV
	}
	cE = *(*int32)(unsafe.Add(a, uint32(aq)))
	if cE < 1073741824 {
		goto aW
	}
	if e == aq {
		goto r
	}
N:
	dj = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[8])))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[9])))
	if dk < 1 {
		goto O
	}
	fY = *(*int32)(unsafe.Add(a, uint32(a0)+16))
	if fY != 32 {
		goto O
	}
	dl = m.G1
	dm = dk + -1
	*(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[9]))) = dm
	K = *(*int32)(unsafe.Add(a, uint32(dl+757924+dm<<2)+1512))
	bc = 0
	*(*int64)(unsafe.Add(a, uint32(K)+24)) = bc
	*(*int64)(unsafe.Add(a, uint32(K)+16)) = bc
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = bc
	*(*int64)(unsafe.Add(a, uint32(K))) = bc
	fZ = m.Env.PyObject_Init(m, K, a0)
	a = m.M
	m.Env.PyObject_GC_Track(m, K)
	a = m.M
	C = K
aX:
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = c
	dr = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dr {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dr + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = d
	ds = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ds {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ds + 1
aZ:
	f1 = m.G2
	aw = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[10])))
	f3 = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[11])))
	f4 = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[12])))
	f5 = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[13])))
	f6 = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[14])))
	r = Fn888(m, f2, f1+345, f3, C, f4, f5, f6)
	a = m.M
	if r == 0 {
		ax = C
		goto s
	}
	dt = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dt {
		goto P
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = du
	if du != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
P:
	f7 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	f8 = m.G21
	if f7 != f8 {
		goto a0
	}
	dv = *(*int32)(unsafe.Add(a, uint32(r)))
	if dv <= 1073741823 {
		goto a1
	}
	f = r
t:
	dC = 244
	A = m.Env.PyObject_RichCompare(m, f, d, int32(2))
	a = m.M
	if A == 0 {
		g = e
		h = d
		i = c
		j = f
		k = dC
		goto a
	}
	ga = m.G11
	if A == ga {
		goto Q
	}
	gb = m.G12
	if A == gb {
		goto Q
	}
	gc = m.G5
	if A != gc {
		goto a2
	}
Q:
	gd = m.G11
	by = base.B2i32(A == gd)
a3:
	dD = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dD {
		goto R
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dE
	if dE != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
R:
	if by < 0 {
		g = e
		h = d
		i = c
		j = f
		k = dC
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if by == 0 {
		goto a4
	}
	if 1073741823 < a3 {
		l = e
		n = d
		q = c
		o = f
		p = v
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = a3 + 1
a5:
	gS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	l = e
	n = d
	q = c
	o = f
	p = gS
	goto b
F:
	cn = 0
	bj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	co = *(*int32)(unsafe.Add(a, uint32(bj)))
	if co <= 1073741823 {
		goto a6
	}
	l = e
	n = 0
	q = c
	o = cn
	p = bj
	goto b
aJ:
	cl = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cl {
		goto S
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cm
	if cm != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
S:
	if ck != 0 {
		goto aR
	}
	goto F
a6:
	*(*int32)(unsafe.Add(a, uint32(bj))) = co + 1
	fo = *(*int32)(unsafe.Add(a, uint32(c)+8))
	l = e
	n = 0
	q = c
	o = cn
	p = fo
	goto b
M:
	g = e
	h = 0
	i = c
	j = eC
	k = 232
	goto a
T:
	eC = 0
	goto M
aS:
	cr = m.Env.PyErr_Occurred(m)
	a = m.M
	if cr == 0 {
		goto a7
	}
	fr = m.G15
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = m.Env.PyErr_GivenExceptionMatches(m, cr, fs)
	a = m.M
	if ft == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a7:
	cs = Fn774(m, bk)
	a = m.M
	if cs == 0 {
		goto T
	}
	x = cs
	goto K
aT:
	bl = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(x)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < ct {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = ct + 1
a8:
	cu = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < cu {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = cu + 1
a9:
	cv = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cv {
		goto U
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cw
	if cw != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
U:
	cx = b + 72
	ap = bl
	aa = bm
	cy = 2
	goto aU
r:
	cI = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[3])))
	bq = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[7])))
	fE = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	as = m.Env.X_PyDict_GetItem_KnownHash(m, fD, bq, fE)
	a = m.M
	if as == 0 {
		goto ba
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cJ {
		t = as
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = cJ + 1
	t = as
V:
	cM = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[3])))
	br = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[15])))
	fJ = *(*int32)(unsafe.Add(a, uint32(br)+12))
	at = m.Env.X_PyDict_GetItem_KnownHash(m, fI, br, fJ)
	a = m.M
	if at == 0 {
		goto bb
	}
	cN = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cN {
		u = at
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = cN + 1
	u = at
W:
	aU = 0
	ab = 236
	au = Fn870(m, d, aU, aU)
	a = m.M
	if au == aU {
		aX = ab
		aY = u
		aZ = aU
		goto g
	}
	fN = *(*int32)(unsafe.Add(a, uint32(u)+4))
	fO = m.G28
	if fN == fO {
		goto bc
	}
	ac = 0
	av = u
	cU = b + 76
	cV = -2147483647
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ac
	bu = Fn768(m, av, cU, cV)
	a = m.M
	if ac == 0 {
		goto u
	}
	cW = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cW {
		goto u
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cX
	if cX != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
u:
	cY = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cY {
		goto X
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = cZ
	if cZ != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
X:
	c0 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < c0 {
		goto Y
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = c1
	if c1 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
Y:
	aV = 0
	if bu == aV {
		dg = aV
		goto Z
	}
	z = m.Env.PyList_New(m, int32(1))
	a = m.M
	if z == 0 {
		aX = ab
		aY = aV
		aZ = bu
		goto g
	}
	fP = *(*int32)(unsafe.Add(a, uint32(z)+12))
	*(*int32)(unsafe.Add(a, uint32(fP))) = bu
	c2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+56))
	if c3 == 0 {
		goto be
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+4))
	if c4 != 0 {
		goto bf
	}
be:
	fQ = *(*int32)(unsafe.Add(a, uint32(c2)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = fQ
	fR = m.G1
	fS = m.G13
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = m.Env.PyErr_Format(m, fT, fR+52105, b)
	a = m.M
bg:
	c5 = 0
	N = d
	O = c5
	P = z
	H = t
	Q = ab
	R = aV
	S = c5
	goto d
aa:
	if 1073741823 < bp {
		goto ab
	}
	cH = bp + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cH
	if cH != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	if e != ar {
		goto N
	}
	goto r
aV:
	cG = m.Env.PyErr_Occurred(m)
	a = m.M
	if cG == 0 {
		goto ac
	}
	fz = m.G15
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	fB = m.Env.PyErr_GivenExceptionMatches(m, cG, fA)
	a = m.M
	if fB != 0 {
		goto bh
	}
	g = e
	h = d
	i = c
	j = y
	k = 235
	goto a
aW:
	cF = cE + 1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cF
	ar = aq
	bp = cF
	goto aa
ac:
	bo = Fn774(m, bn)
	a = m.M
	if bo != 0 {
		goto bi
	}
	g = e
	h = d
	i = c
	j = y
	k = 235
	goto a
bh:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ac
bi:
	fC = *(*int32)(unsafe.Add(a, uint32(bo)))
	ar = bo
	bp = fC
	goto aa
ab:
	if e != ar {
		goto N
	}
	goto r
ba:
	cK = m.Env.PyErr_Occurred(m)
	a = m.M
	if cK == 0 {
		goto ad
	}
	fF = m.G15
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	fH = m.Env.PyErr_GivenExceptionMatches(m, cK, fG)
	a = m.M
	if fH != 0 {
		goto bj
	}
	g = e
	h = d
	i = c
	j = y
	k = 236
	goto a
ad:
	cL = Fn774(m, bq)
	a = m.M
	if cL != 0 {
		t = cL
		goto V
	}
	g = e
	h = d
	i = c
	j = y
	k = 236
	goto a
bj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ad
g:
	di = 0
	N = d
	O = di
	P = di
	H = t
	Q = aX
	R = aY
	S = aZ
	goto d
ae:
	dh = 0
	aX = 236
	aY = dh
	aZ = dh
	goto g
bb:
	cO = m.Env.PyErr_Occurred(m)
	a = m.M
	if cO == 0 {
		goto bk
	}
	fK = m.G15
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = m.Env.PyErr_GivenExceptionMatches(m, cO, fL)
	a = m.M
	if fM == 0 {
		goto ae
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bk:
	cP = Fn774(m, br)
	a = m.M
	if cP == 0 {
		goto ae
	}
	u = cP
	goto W
bc:
	bs = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cQ = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < cQ {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = cQ + 1
bl:
	cR = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < cR {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = cR + 1
bm:
	cS = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cS {
		goto af
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cT
	if cT != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
af:
	ac = bt
	av = bs
	cU = b + 72
	cV = 2
	goto bd
Z:
	aX = ab
	aY = dg
	aZ = 0
	goto g
bn:
	c6 = 0
	fX = m.Env.PyList_Extend(m, z, ad)
	a = m.M
	if c6 <= fX {
		goto bo
	}
	N = d
	O = 0
	P = z
	H = t
	Q = ab
	R = ad
	S = c6
	goto d
bf:
	fV = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[16])))
	ad = m.T0[c4].(func(*base.Module, int32, int32) int32)(m, d, fW)
	a = m.M
	if ad != 0 {
		goto bn
	}
	goto bg
bo:
	c7 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < c7 {
		goto ag
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = c8
	if c8 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ag:
	ae = m.Env.PyList_AsTuple(m, z)
	a = m.M
	c9 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < c9 {
		goto ah
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = da
	if da != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ah:
	bv = 0
	if ae == bv {
		dg = bv
		goto Z
	}
	aW = Fn769(m, t, ae)
	a = m.M
	if aW == 0 {
		db = 0
		N = d
		O = db
		P = ae
		H = t
		Q = ab
		R = bv
		S = db
		goto d
	}
	dc = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dc {
		goto ai
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dd
	if dd != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ai:
	bw = 0
	de = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < de {
		l = e
		n = d
		q = c
		o = bw
		p = aW
		goto b
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = df
	if df != 0 {
		l = e
		n = d
		q = c
		o = bw
		p = aW
		goto b
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	l = e
	n = d
	q = c
	o = bw
	p = aW
	goto b
aj:
	if 1073741823 < bx {
		f = a2
		goto t
	}
	dB = bx + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dB
	if dB != 0 {
		f = a2
		goto t
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	f = a2
	goto t
a0:
	dA = m.Env.PySequence_Tuple(m, r)
	a = m.M
	if dA != 0 {
		goto bp
	}
	aL = d
	aM = 0
	aN = 239
	aO = r
	goto H
a1:
	dz = dv + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = dz
	a2 = r
	bx = dz
	goto aj
s:
	a1 = 240
	dw = m.G1
	Fn762(m, dw+20884, a1, dw+2085)
	a = m.M
	dx = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dx {
		g = e
		h = d
		i = c
		j = y
		k = a1
		goto a
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dy
	if dy != 0 {
		g = e
		h = d
		i = c
		j = y
		k = a1
		goto a
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	g = e
	h = d
	i = c
	j = y
	k = a1
	goto a
O:
	f0 = *(*int32)(unsafe.Add(a, uint32(a0)+152))
	dn = m.T0[f0].(func(*base.Module, int32, int32) int32)(m, a0, 0)
	a = m.M
	if dn != 0 {
		C = dn
		goto aX
	}
	do = m.G5
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < dp {
		ax = do
		goto s
	}
	dq = m.G5
	*(*int32)(unsafe.Add(a, uint32(dq))) = dp + 1
	ax = dq
	goto s
bp:
	f9 = *(*int32)(unsafe.Add(a, uint32(r)))
	a2 = dA
	bx = f9
	goto aj
a2:
	ge = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	by = ge
	goto a3
ak:
	eB = 0
	T = d
	U = f
	V = v
	W = 246
	X = eB
	Y = eB
	goto f
v:
	gW = *(*int32)(unsafe.Add(a, uint32(B)+4))
	gX = m.G28
	if gW == gX {
		goto bq
	}
	eu = b + 76
	aB = B
	ev = -2147483646
	ai = 0
br:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	ew = Fn768(m, aB, eu, ev)
	a = m.M
	if ai == 0 {
		goto w
	}
	ex = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ex {
		goto w
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ey
	if ey != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
w:
	ez = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ez {
		goto al
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = eA
	if eA != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
al:
	if ew != 0 {
		l = e
		n = d
		q = c
		o = f
		p = ew
		goto b
	}
	g = e
	h = d
	i = c
	j = f
	k = 247
	goto a
bs:
	gT = *(*int32)(unsafe.Add(a, uint32(b)+92))
	gU = *(*int32)(unsafe.Add(a, uint32(b)+88))
	gV = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn764(m, ah, gT, gU, gV)
	a = m.M
	g = e
	h = d
	i = c
	j = f
	k = 253
	goto a
a4:
	if 1073741823 < a3 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = a3 + 1
bt:
	dF = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[3])))
	bz = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[17])))
	gg = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	ay = m.Env.X_PyDict_GetItem_KnownHash(m, gf, bz, gg)
	a = m.M
	if ay == 0 {
		goto bu
	}
	dG = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dG {
		L = ay
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = dG + 1
	L = ay
am:
	dJ = m.Env.PyObject_IsInstance(m, v, L)
	a = m.M
	if dJ != -1 {
		goto bv
	}
	T = d
	U = f
	V = v
	W = 246
	X = L
	Y = 0
	goto f
bu:
	dH = m.Env.PyErr_Occurred(m)
	a = m.M
	if dH == 0 {
		goto bw
	}
	gh = m.G15
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	gj = m.Env.PyErr_GivenExceptionMatches(m, dH, gi)
	a = m.M
	if gj == 0 {
		goto ak
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bw:
	dI = Fn774(m, bz)
	a = m.M
	if dI == 0 {
		goto ak
	}
	L = dI
	goto am
bv:
	dK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dK {
		goto an
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dL
	if dL != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
an:
	dM = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dM {
		goto ao
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dN
	if dN != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ao:
	if dJ == 0 {
		goto bx
	}
	dO = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[3])))
	bA = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[17])))
	gl = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	az = m.Env.X_PyDict_GetItem_KnownHash(m, gk, bA, gl)
	a = m.M
	if az == 0 {
		goto by
	}
	dP = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dP {
		B = az
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = dP + 1
	B = az
	goto v
bx:
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dS = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dS {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = dS + 1
bz:
	gq = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[18])))
	af = Fn765(m, gr)
	a = m.M
	if af != 0 {
		goto bA
	}
	aL = d
	aM = f
	aN = 248
	aO = D
	goto H
by:
	dQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dQ == 0 {
		goto ap
	}
	gm = m.G15
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	gp = m.Env.PyErr_GivenExceptionMatches(m, dQ, gn)
	a = m.M
	if gp != 0 {
		goto bB
	}
	g = e
	h = d
	i = c
	j = f
	k = 247
	goto a
ap:
	dR = Fn774(m, bA)
	a = m.M
	if dR != 0 {
		B = dR
		goto v
	}
	g = e
	h = d
	i = c
	j = f
	k = 247
	goto a
bB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ap
bA:
	dT = m.Env.PyObject_IsInstance(m, D, af)
	a = m.M
	if dT == -1 {
		dU = 0
		N = d
		O = f
		P = dU
		H = af
		Q = 248
		R = D
		S = dU
		goto d
	}
	dV = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dV {
		goto aq
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dW
	if dW != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aq:
	dX = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dX {
		goto ar
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dY
	if dY != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ar:
	if dT == 0 {
		goto bC
	}
	gs = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[19])))
	E = Fn765(m, gt)
	a = m.M
	if E != 0 {
		goto bD
	}
	g = e
	h = d
	i = c
	j = f
	k = 250
	goto a
bC:
	ah = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn760(m, ah, b+92, b+88, b+84)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ej = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ej {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ej + 1
bE:
	gG = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[5])))
	gI = m.Env.PyObject_SetAttr(m, G, gH, f)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if gI != -1 {
		goto bF
	}
	if 1073741823 < a4 {
		goto as
	}
	ek = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ek
	if ek != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
as:
	gJ = m.G4
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	gL = Fn761(m, ah, gK)
	a = m.M
	if gL == 0 {
		goto bs
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(ah)+88))
	el = 0
	*(*int32)(unsafe.Add(a, uint32(ah)+88)) = el
	if a5 == el {
		goto x
	}
	em = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < em {
		goto x
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = en
	if en != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
x:
	gM = *(*int32)(unsafe.Add(a, uint32(b)+92))
	gN = *(*int32)(unsafe.Add(a, uint32(b)+88))
	gO = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn764(m, ah, gM, gN, gO)
	a = m.M
bG:
	bF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ep = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < ep {
		l = e
		n = d
		q = c
		o = f
		p = bF
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = ep + 1
	goto a5
bD:
	gu = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[20])))
	gv = *(*int32)(unsafe.Add(a, uint32(E)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(gv)+72))
	if d0 == 0 {
		goto bH
	}
	gw = m.T0[d0].(func(*base.Module, int32, int32) int32)(m, E, dZ)
	a = m.M
	s = gw
bI:
	if s != 0 {
		goto bJ
	}
	d1 = 0
	T = d
	U = f
	V = E
	W = 250
	X = d1
	Y = d1
	goto f
bH:
	gx = m.Env.PyObject_GetAttr(m, E, dZ)
	a = m.M
	s = gx
	goto bI
bJ:
	d2 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < d2 {
		goto at
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = d3
	if d3 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
at:
	gy = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[21])))
	F = Fn765(m, gz)
	a = m.M
	if F == 0 {
		a6 = d
		a7 = f
		a8 = 250
		a9 = 0
		ba = s
		goto aK
	}
	gA = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[22])))
	gB = *(*int32)(unsafe.Add(a, uint32(F)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(gB)+72))
	if d5 == 0 {
		goto bK
	}
	gC = m.T0[d5].(func(*base.Module, int32, int32) int32)(m, F, d4)
	a = m.M
	ag = gC
bL:
	if ag != 0 {
		goto bM
	}
	T = d
	U = f
	V = F
	W = 250
	X = 0
	Y = s
	goto f
bK:
	gD = m.Env.PyObject_GetAttr(m, F, d4)
	a = m.M
	ag = gD
	goto bL
bM:
	d6 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < d6 {
		goto au
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = d7
	if d7 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
au:
	gE = *(*int32)(unsafe.Add(a, uint32(s)+4))
	gF = m.G28
	if gE == gF {
		goto bN
	}
	ec = b + 76
	ed = -2147483646
	bD = 0
	aA = s
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ag
	ee = Fn768(m, aA, ec, ed)
	a = m.M
	Fn748(m, bD)
	a = m.M
	ef = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ef {
		goto av
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = eg
	if eg != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
av:
	eh = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eh {
		goto aw
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ei
	if ei != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aw:
	if ee != 0 {
		l = e
		n = d
		q = c
		o = f
		p = ee
		goto b
	}
	g = e
	h = d
	i = c
	j = f
	k = 250
	goto a
bN:
	bB = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(s)+12))
	d8 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < d8 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = d8 + 1
bP:
	d9 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < d9 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = d9 + 1
bQ:
	ea = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ea {
		goto ax
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eb
	if eb != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ax:
	ec = b + 72
	ed = 3
	bD = bC
	aA = bB
	goto bO
bF:
	if 1073741823 < a4 {
		goto ay
	}
	eo = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eo
	if eo != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ay:
	gP = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn748(m, gP)
	a = m.M
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bE
	gQ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn748(m, gQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bE
	gR = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn748(m, gR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bE
	goto bG
bq:
	bG = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(B)+12))
	eq = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < eq {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = eq + 1
bR:
	er = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < er {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = er + 1
bS:
	es = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < es {
		goto az
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = et
	if et != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
az:
	eu = b + 72
	aB = bG
	ev = 3
	ai = bH
	goto br
}
func Fn1179(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f0, b, bF, f1, bG, bH, cA, bI, cB, bJ, cC, bK, cD, bL, f2, f3 int32
	var cE, f4, cF, f5, cG, ak, f6, bM, f7, bN, f8, aM, cH, bO, bP, cI int32
	var bQ, cJ, bR, cK, f9, cL, ga, cM, al, gb, cN, cO, gc, gd, ge, p int32
	var R, K, cP, e, cQ, cR, gf, gg, c, cS, cT, cU, cV, cW, gh, gi int32
	var d, cX, cY, cZ, c0, gj, c1, gk, c2, gl, c3, gm, gn, A, c4, c5 int32
	var gp, gq, gr, gs, c6, c7, c8, c9, da, gt, db, dc, gu, gv, B, dd int32
	var de, gw, gx, gy, gz, df, dg, dh, di, dj, gA, gB, gC, dk, gD, dl int32
	var gE, dm, dn, D, aN, g, do, gF, gG, dp, dq, dr, aO, gH, ds, u int32
	var af, aP, h, dt, du, dv, dw, dx, gI, gJ, dy, dz, dA, aQ, gK, dB int32
	var q, bS, aR, E, F, gL, gM, dC, gN, bT, dD, bU, dE, bV, dF, bW int32
	var dG, dH, gO, gP, gQ, dI, dJ, aS, ag, dK, dL, dM, dN, v, aT, dO int32
	var dP, dQ, gR, bX, dR, gS, gT, r, aU, bY, G, H, gU, gV, dS, gW int32
	var bZ, dT, b0, dU, b1, dV, b2, dW, dX, gX, gY, gZ, dY, dZ, am, i int32
	var d0, g0, g1, d1, d2, d3, aV, g2, d4, s, b3, aW, I, J, g3, g4 int32
	var d5, g5, b4, d6, b5, d7, b6, d8, b7, d9, ea, g6, g7, g8, eb, ec int32
	var aX, aY, ed, ee, ef, eg, w, aZ, eh, ei, ej, g9, b8, ek, ha, hb int32
	var x, a0, el, em, b9, en, hc, ca, eo, hd, he, ep, eq, f, C, er int32
	var a1, cb, es, et, hf, eu, a2, an, cc, L, ev, hg, y, ew, ex, ey int32
	var ez, eA, hh, hi, S, eB, eC, cd, ce, eD, hj, hk, ah, eE, eF, hl int32
	var T, eG, hm, hn, ai, eH, eI, eJ, eK, eL, eM, eN, eO, cf, eP, eQ int32
	var eR, eS, eT, ho, eU, hp, eV, hq, hr, eW, cg, eX, eY, eZ, e0, e1 int32
	var e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, ch, ci int32
	var fg, fh, j, k, l, n, o, a3, a4, a5, a6, t, a7, aj, a8, a9 int32
	var ba, bb, bc, bd, be, bf, fi, fj, cj, ck, cl, cm, cn, co, cp, cq int32
	var cr, bg, bh, bi, bj, bk, bl, bm, bn, bo, fk, fl, ao, ap, aq, ar int32
	var as, U, bp, at, au, V, W, fm, fn, fo, fp, fq, fr, fs, cs, av int32
	var aw, ax, ay, az, aA, aB, aC, ft, fu, X, Y, Z, aa, ab, ac, ad int32
	var fv, fw, fx, fy, fz, fA, fB, fC, fD, N, O, P, Q, hs, aD, ct int32
	var cu, cv, fE, cw, cx, bq, cy, ht, br, aE, aF, bs, aG, fF, aH, aI int32
	var aJ, bt, bu, bv, fG, fH, z, ae, bw, fI, fJ, bx, fK, fL, by, fM int32
	var fN, bz, fO, fP, cz, bA, hu, hv, hw, bB, fQ, fR, bC, fS, fT, bD int32
	var fU, fV, bE, fW, fX, fY, aK, aL int32
	var fZ, hx, hy int64
	_, _, _ = gb, ge, hw
	f0 = m.G0
	b = f0 - 112
	m.G0 = b
	fZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fZ
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fZ
	bF = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f1
	hx = *(*int64)(unsafe.Add(a, uint32(bF)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(bF)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hy
	if l3 == 0 {
		goto O
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bG < 0 {
		goto n
	}
	if bG == 0 {
		goto O
	}
	switch l2 {
	case 0:
		goto P
	case 1:
		goto Q
	case 2:
		goto R
	case 3:
		goto S
	case 4:
		goto aJ
	default:
	}
aK:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	al = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = al + 52407
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = al + 18628
	gb = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto aL
	}
	cN = al + 4318
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cN
	if l2 < 3 {
		goto aN
	}
	cO = 4
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cO
	gc = m.G13
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	ge = m.Env.PyErr_Format(m, gd, al+88888, b)
	a = m.M
e:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bC == 0 {
		goto o
	}
	fS = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < fS {
		goto o
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = fT
	if fT != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
o:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bD == 0 {
		goto p
	}
	fU = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < fU {
		goto p
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = fV
	if fV != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
p:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bE == 0 {
		goto q
	}
	fW = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < fW {
		goto q
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = fX
	if fX != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
q:
	fY = m.G1
	Fn956(m, fY+52378, 562, fY+1451)
	a = m.M
	aK = b
	aL = 0
f:
	m.G0 = aK + 112
	return aL
n:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bB == 0 {
		goto e
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < fQ {
		goto e
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = fR
	if fR != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
	goto e
r:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = cz
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	bA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bA + 52407
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bA + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bA + 18628
	hu = m.G13
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	hw = m.Env.PyErr_Format(m, hv, bA+88888, b+32)
	a = m.M
	goto n
c:
	R = *(*int32)(unsafe.Add(a, uint32(b)+104))
	K = *(*int32)(unsafe.Add(a, uint32(b)+100))
	cP = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cP {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = cP + 1
aP:
	e = *(*int32)(unsafe.Add(a, uint32(b)+96))
	cQ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cQ {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = cQ + 1
aQ:
	cR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cR {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cR + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = R
	gf = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	c = m.Env.PyObject_VectorcallMethod(m, gg, b+64, int32(-2147483646), int32(0))
	a = m.M
	cS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cS {
		goto T
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cT
	if cT != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
T:
	if c != 0 {
		goto aS
	}
	ct = 578
	cu = R
	cv = K
U:
	fE = m.G1
	Fn956(m, fE+52378, ct, fE+1451)
	a = m.M
	cw = cu
	cx = b
	bq = cv
	cy = 0
aT:
	if bq == 0 {
		aH = cw
		aI = cx
		aJ = cy
		goto s
	}
	ht = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = ht
	aE = cw
	aF = cx
	bs = bq
	aG = cy
V:
	if 1073741823 < br {
		aH = aE
		aI = aF
		aJ = aG
		goto s
	}
	fF = br + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = fF
	if fF != 0 {
		aH = aE
		aI = aF
		aJ = aG
		goto s
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
	aH = aE
	aI = aF
	aJ = aG
s:
	if aH == 0 {
		z = aI
		ae = aJ
		goto t
	}
	bt = aH
	bu = aI
	bv = aJ
aU:
	fG = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < fG {
		z = bu
		ae = bv
		goto t
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = fH
	if fH != 0 {
		z = bu
		ae = bv
		goto t
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
	z = bu
	ae = bv
t:
	bw = *(*int32)(unsafe.Add(a, uint32(z)+96))
	if bw == 0 {
		goto u
	}
	fI = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < fI {
		goto u
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = fJ
	if fJ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
u:
	bx = *(*int32)(unsafe.Add(a, uint32(z)+100))
	if bx == 0 {
		goto v
	}
	fK = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < fK {
		goto v
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = fL
	if fL != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
v:
	by = *(*int32)(unsafe.Add(a, uint32(z)+104))
	if by == 0 {
		goto w
	}
	fM = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < fM {
		goto w
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = fN
	if fN != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
w:
	bz = *(*int32)(unsafe.Add(a, uint32(z)+108))
	if bz == 0 {
		aK = z
		aL = ae
		goto f
	}
	fO = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < fO {
		aK = z
		aL = ae
		goto f
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = fP
	if fP != 0 {
		aK = z
		aL = ae
		goto f
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	aK = z
	aL = ae
	goto f
O:
	switch l2 + -3 {
	case 0:
		bO = 0
		goto W
	case 1:
		goto aV
	default:
		goto aK
	}
P:
	bL = 0
	f2 = m.G1
	f3 = Fn1094(m, l3, l1+l2<<2, b+64, bL, b+96, l2, bG, f2+52407, bL)
	a = m.M
	if f3 < bL {
		goto n
	}
	cE = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cE != 0 {
		ak = cE
		goto aW
	}
	f4 = m.G12
	cF = *(*int32)(unsafe.Add(a, uint32(f4)))
	if 1073741823 < cF {
		goto aX
	}
	f5 = m.G12
	*(*int32)(unsafe.Add(a, uint32(f5))) = cF + 1
aX:
	cG = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cG
	ak = cG
aW:
	if 2 < uint32(l2) {
		p = ak
		goto c
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if f6 != 0 {
		goto aY
	}
	cz = l2
	goto r
Q:
	bK = *(*int32)(unsafe.Add(a, uint32(l1)))
	cD = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < cD {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = cD + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bK
	goto P
R:
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < cC {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = cC + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bJ
	goto Q
S:
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < cB {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = cB + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bI
	goto R
aJ:
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cA = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < cA {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = cA + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bH
	goto S
aY:
	bM = l2 + 1
	if bM == 3 {
		p = ak
		goto c
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(b+96+bM<<2)))
	if f7 == 0 {
		cz = bM
		goto r
	}
	bN = l2 + 2
	if bN == 3 {
		p = ak
		goto c
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(b+96+bN<<2)))
	if f8 == 0 {
		cz = bN
		goto r
	}
	p = ak
	goto c
W:
	bP = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < cI {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = cI + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < cJ {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = cJ + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(l1)))
	cK = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < cK {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = cK + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bR
	if bO != 0 {
		p = bO
		goto c
	}
	f9 = m.G12
	cL = *(*int32)(unsafe.Add(a, uint32(f9)))
	if 1073741823 < cL {
		goto a6
	}
	ga = m.G12
	*(*int32)(unsafe.Add(a, uint32(ga))) = cL + 1
a6:
	cM = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cM
	p = cM
	goto c
aV:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cH = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < cH {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = cH + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aM
	bO = aM
	goto W
aL:
	cN = al + 5029
	goto aM
aN:
	cO = 3
	goto aO
aS:
	cU = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cU {
		goto X
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cV
	if cV != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
X:
	cW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cW {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cW + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	gh = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	d = m.Env.PyObject_VectorcallMethod(m, gi, b+64, int32(-2147483646), int32(0))
	a = m.M
	cX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cX {
		goto Y
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cY
	if cY != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Y:
	if d == 0 {
		ct = 579
		cu = c
		cv = K
		goto U
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cZ {
		goto Z
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = c0
	if c0 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
Z:
	gj = m.G5
	if c != gj {
		goto a9
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(d)))
	gk = m.G5
	if c1 <= 1073741823 {
		goto ba
	}
	bt = gk
	bu = b
	bv = d
	goto aU
a9:
	c3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c3 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = c3 + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	gm = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	A = m.Env.PyObject_VectorcallMethod(m, gn, b+64, int32(-2147483646), int32(0))
	a = m.M
	c4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c4 {
		goto aa
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c5
	if c5 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aa:
	if A != 0 {
		goto bc
	}
	aD = 582
g:
	ct = aD
	cu = c
	cv = d
	goto U
ba:
	c2 = c1 + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = c2
	gl = m.G5
	br = c2
	aE = gl
	aF = b
	bs = d
	aG = d
	goto V
bc:
	gp = m.G11
	if A == gp {
		goto ab
	}
	gq = m.G12
	if A == gq {
		goto ab
	}
	gr = m.G5
	if A != gr {
		goto bd
	}
ab:
	gs = m.G11
	c8 = base.B2i32(A == gs)
be:
	c9 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < c9 {
		goto ac
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = da
	if da != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ac:
	if c8 != 0 {
		goto bf
	}
	gt = m.G5
	if d != gt {
		goto bg
	}
bf:
	db = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < db {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = db + 1
bh:
	hs = *(*int32)(unsafe.Add(a, uint32(d)))
	br = hs
	aE = c
	aF = b
	bs = d
	aG = c
	goto V
b:
	cw = N
	cx = O
	bq = P
	cy = Q
	goto aT
ad:
	if fB == 0 {
		goto bi
	}
	fC = *(*int32)(unsafe.Add(a, uint32(d)))
	if fC <= 1073741823 {
		goto bj
	}
	N = c
	O = b
	P = d
	Q = d
	goto b
h:
	if X == 0 {
		goto x
	}
	fv = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fv {
		goto x
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fw
	if fw != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
x:
	if aa == 0 {
		goto y
	}
	fx = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fx {
		goto y
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fy
	if fy != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
y:
	if ad == 0 {
		N = Y
		O = Z
		P = ab
		Q = ac
		goto b
	}
	fz = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fz {
		N = Y
		O = Z
		P = ab
		Q = ac
		goto b
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fA
	if fA != 0 {
		N = Y
		O = Z
		P = ab
		Q = ac
		goto b
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	N = Y
	O = Z
	P = ab
	Q = ac
	goto b
z:
	ft = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ft {
		X = av
		Y = aw
		Z = ax
		aa = ay
		ab = az
		ac = aA
		ad = aB
		goto h
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fu
	if fu != 0 {
		X = av
		Y = aw
		Z = ax
		aa = ay
		ab = az
		ac = aA
		ad = aB
		goto h
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	X = av
	Y = aw
	Z = ax
	aa = ay
	ab = az
	ac = aA
	ad = aB
	goto h
i:
	if U == 0 {
		goto A
	}
	fm = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fm {
		goto A
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fn
	if fn != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
A:
	if W == 0 {
		goto B
	}
	fo = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fo {
		goto B
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fp
	if fp != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
B:
	if V == 0 {
		goto C
	}
	fq = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fq {
		goto C
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fr
	if fr != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
C:
	fs = m.G1
	Fn956(m, fs+52378, bp, fs+1451)
	a = m.M
	cs = 0
	if au == cs {
		X = ao
		Y = ap
		Z = aq
		aa = ar
		ab = as
		ac = cs
		ad = at
		goto h
	}
	av = ao
	aw = ap
	ax = aq
	ay = ar
	az = as
	aA = cs
	aB = at
	aC = au
	goto z
ae:
	fk = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < fk {
		ao = bg
		ap = c
		aq = b
		ar = bh
		as = d
		U = bi
		bp = bj
		at = bl
		au = bm
		V = bn
		W = bo
		goto i
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = fl
	if fl != 0 {
		ao = bg
		ap = c
		aq = b
		ar = bh
		as = d
		U = bi
		bp = bj
		at = bl
		au = bm
		V = bn
		W = bo
		goto i
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
	ao = bg
	ap = c
	aq = b
	ar = bh
	as = d
	U = bi
	bp = bj
	at = bl
	au = bm
	V = bn
	W = bo
	goto i
af:
	if cn == 0 {
		ao = cj
		ap = c
		aq = b
		ar = ck
		as = d
		U = cl
		bp = cm
		at = co
		au = cp
		V = cq
		W = cr
		goto i
	}
	bg = cj
	bh = ck
	bi = cl
	bj = cm
	bk = cn
	bl = co
	bm = cp
	bn = cq
	bo = cr
	goto ae
j:
	fi = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fi {
		goto ag
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fj
	if fj != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ag:
	cj = a8
	ck = a7
	cl = a9
	cm = ba
	cn = bb
	co = bd
	cp = be
	cq = bc
	cr = bf
	goto af
D:
	t = 0
	if a3 == t {
		cj = t
		ck = t
		cl = a4
		cm = a5
		cn = a6
		co = t
		cp = t
		cq = t
		cr = t
		goto af
	}
	a7 = t
	aj = a3
	a8 = t
	a9 = a4
	ba = a5
	bb = a6
	bc = t
	bd = t
	be = t
	bf = t
	goto j
bd:
	c6 = 0
	c7 = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	if c6 <= c7 {
		c8 = c7
		goto be
	}
	a3 = A
	a4 = c6
	a5 = 582
	a6 = 0
	goto D
bg:
	dc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dc {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dc + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	gu = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	B = m.Env.PyObject_VectorcallMethod(m, gv, b+64, int32(-2147483646), int32(0))
	a = m.M
	dd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dd {
		goto ah
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = de
	if de != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ah:
	if B == 0 {
		aD = 584
		goto g
	}
	gw = m.G11
	if B == gw {
		goto ai
	}
	gx = m.G12
	if B == gx {
		goto ai
	}
	gy = m.G5
	if B != gy {
		goto bl
	}
ai:
	gz = m.G11
	dh = base.B2i32(B == gz)
bm:
	di = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < di {
		goto aj
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dj
	if dj != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aj:
	gA = m.G5
	gB = m.G12
	gC = m.G11
	dk = base.B2i32(p == gC) | (base.B2i32(p == gB) | base.B2i32(p == gA))
	if dh == 0 {
		goto bn
	}
	if dk == 0 {
		goto bo
	}
	gD = m.G11
	fB = base.B2i32(p == gD)
	goto ad
bl:
	df = 0
	dg = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	if df <= dg {
		dh = dg
		goto bm
	}
	a3 = B
	a4 = df
	a5 = 584
	a6 = 0
	goto D
bn:
	if dk == 0 {
		goto bp
	}
	gE = m.G11
	dn = base.B2i32(p == gE)
bq:
	if dn == 0 {
		goto br
	}
	D = 589
	aN = 0
	g = m.Env.PyList_New(m, aN)
	a = m.M
	if g != 0 {
		goto bs
	}
	dt = aN
	du = 0
	dv = D
bt:
	dw = 0
	j = dt
	k = dw
	l = du
	n = dv
	o = dw
a:
	Fn926(m, j)
	a = m.M
	a3 = k
	a4 = l
	a5 = n
	a6 = o
	goto D
bo:
	dl = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if 0 <= dl {
		fB = dl
		goto ad
	}
	aD = 585
	goto g
bp:
	dm = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if 0 <= dm {
		dn = dm
		goto bq
	}
	aD = 588
	goto g
ak:
	fh = 0
	j = fg
	k = g
	l = fh
	n = D
	o = fh
	goto a
E:
	j = ch
	k = g
	l = 0
	n = D
	o = ci
	goto a
al:
	ff = 0
	a7 = e7
	aj = e8
	a8 = e9
	a9 = fa
	ba = fb
	bb = fc
	bc = ff
	bd = fd
	be = fe
	bf = ff
	goto j
am:
	e7 = e0
	e8 = e1
	e9 = e2
	fa = 0
	fb = e3
	fc = e4
	fd = e5
	fe = e6
	goto al
d:
	C = m.Env.PyDict_New(m)
	a = m.M
	if C != 0 {
		goto bu
	}
	er = m.G1
	Fn956(m, er+52378, 593, er+1451)
	a = m.M
	a1 = 0
	av = a1
	aw = c
	ax = b
	ay = a1
	az = d
	aA = a1
	aB = a1
	aC = f
	goto z
an:
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
	f = eq
	goto d
F:
	G = 0
	H = bY
G:
	if aU != 0 {
		goto bv
	}
	gU = *(*int32)(unsafe.Add(a, uint32(r)+4))
	gV = m.G20
	dS = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if gU != gV {
		goto bw
	}
	if dS <= H {
		goto k
	}
	gW = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(gW+H<<2)))
	dT = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if dT < 1073741824 {
		b1 = bZ
		dV = dT
		goto ao
	}
	b2 = bZ
ap:
	x = b2
	a0 = H + 1
bx:
	if G == 0 {
		goto H
	}
	el = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < el {
		goto H
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = em
	if em != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
H:
	b9 = 0
	en = m.Env.PySequence_Contains(m, c, x)
	a = m.M
	if b9 <= en {
		goto by
	}
	j = x
	k = g
	l = b9
	n = D
	o = r
	goto a
bz:
	dx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gI = m.G20
	if dx == gI {
		goto bA
	}
	gJ = m.G21
	if dx != gJ {
		goto bB
	}
bA:
	dy = 0
	dz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dz {
		q = c
		bS = dy
		aR = dy
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dz + 1
	dA = 0
	q = c
	bS = dA
	aR = dA
aq:
	E = 0
	F = bS
I:
	if aR != 0 {
		goto bC
	}
	gL = *(*int32)(unsafe.Add(a, uint32(q)+4))
	gM = m.G20
	dC = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if gL != gM {
		goto bD
	}
	if dC <= F {
		goto l
	}
	gN = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(gN+F<<2)))
	dD = *(*int32)(unsafe.Add(a, uint32(bT)))
	if dD < 1073741824 {
		bV = bT
		dF = dD
		goto ar
	}
	bW = bT
as:
	v = bW
	aT = F + 1
bE:
	if E == 0 {
		goto J
	}
	dO = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dO {
		goto J
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dP
	if dP != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
J:
	dQ = m.Env.PySequence_Contains(m, d, v)
	a = m.M
	if 0 <= dQ {
		goto bF
	}
	j = v
	k = q
	l = u
	n = af
	o = h
	goto a
br:
	u = m.Env.PySequence_List(m, d)
	a = m.M
	if u != 0 {
		goto bG
	}
	aD = 591
	goto g
bs:
	do = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gF = m.G20
	if do == gF {
		goto bH
	}
	gG = m.G21
	if do != gG {
		goto bI
	}
bH:
	dp = 0
	dq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dq {
		r = d
		aU = dp
		bY = dp
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dq + 1
	dr = 0
	r = d
	aU = dr
	bY = dr
	goto F
bI:
	aO = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if aO == 0 {
		fg = aN
		goto ak
	}
	gH = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(gH)+112))
	if ds != 0 {
		r = aO
		aU = ds
		bY = -1
		goto F
	}
	ch = aN
	ci = aO
	goto E
bG:
	af = 591
	aP = 0
	h = m.Env.PyList_New(m, aP)
	a = m.M
	if h != 0 {
		goto bz
	}
	dt = aP
	du = u
	dv = af
	goto bt
bB:
	aQ = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if aQ == 0 {
		j = aP
		k = 0
		l = u
		n = af
		o = h
		goto a
	}
	gK = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(gK)+112))
	if dB == 0 {
		j = aP
		k = aQ
		l = u
		n = af
		o = h
		goto a
	}
	q = aQ
	bS = -1
	aR = dB
	goto aq
bJ:
	j = v
	k = q
	l = u
	n = af
	o = h
	goto a
l:
	dI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dI {
		goto at
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dJ
	if dJ != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
at:
	Fn926(m, E)
	a = m.M
	aS = m.Env.PyNumber_Add(m, u, h)
	a = m.M
	if aS != 0 {
		goto bK
	}
	ag = 0
	bg = ag
	bh = ag
	bi = u
	bj = 591
	bk = h
	bl = ag
	bm = ag
	bn = ag
	bo = ag
	goto ae
bC:
	dG = m.T0[aR].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if dG != 0 {
		v = dG
		aT = F
		goto bE
	}
	dH = m.Env.PyErr_Occurred(m)
	a = m.M
	if dH == 0 {
		goto l
	}
	gO = m.G37
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	gQ = Fn981(m, dH, gP)
	a = m.M
	if gQ == 0 {
		j = E
		k = q
		l = u
		n = af
		o = h
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
ar:
	*(*int32)(unsafe.Add(a, uint32(bV))) = dF + 1
	bW = bV
	goto as
bD:
	if dC <= F {
		goto l
	}
	bU = *(*int32)(unsafe.Add(a, uint32(q+16+F<<2)))
	dE = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < dE {
		bW = bU
		goto as
	}
	bV = bU
	dF = dE
	goto ar
bK:
	dK = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dK {
		goto au
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dL
	if dL != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
au:
	dM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dM {
		f = aS
		goto d
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dN
	if dN != 0 {
		f = aS
		goto d
	}
	ep = h
	eq = aS
	goto an
bF:
	if dQ != 0 {
		E = v
		F = aT
		goto I
	}
	gR = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bX = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if gR <= bX {
		goto bL
	}
	dR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dR {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = dR + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bX + 1
	gS = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(gS+bX<<2))) = v
	E = v
	F = aT
	goto I
bL:
	gT = m.Env.PyList_Append(m, h, v)
	a = m.M
	if gT == 0 {
		E = v
		F = aT
		goto I
	}
	goto bJ
bN:
	j = x
	k = g
	l = b9
	n = D
	o = r
	goto a
k:
	dY = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dY {
		goto av
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dZ
	if dZ != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
av:
	Fn926(m, G)
	a = m.M
	am = 0
	i = m.Env.PyList_New(m, am)
	a = m.M
	if i == am {
		fg = am
		goto ak
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g0 = m.G20
	if d0 == g0 {
		goto bO
	}
	g1 = m.G21
	if d0 != g1 {
		goto bP
	}
bO:
	d1 = 0
	d2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d2 {
		s = c
		b3 = d1
		aW = d1
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d2 + 1
	d3 = 0
	s = c
	b3 = d3
	aW = d3
aw:
	I = 0
	J = b3
K:
	if aW != 0 {
		goto bQ
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	g4 = m.G20
	d5 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if g3 != g4 {
		goto bR
	}
	if d5 <= J {
		goto m
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(g5+J<<2)))
	d6 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if d6 < 1073741824 {
		b6 = b4
		d8 = d6
		goto ax
	}
	b7 = b4
ay:
	w = b7
	aZ = J + 1
bS:
	if I == 0 {
		goto L
	}
	eh = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eh {
		goto L
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ei
	if ei != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
L:
	ej = m.Env.PySequence_Contains(m, d, w)
	a = m.M
	if 0 <= ej {
		goto bT
	}
	j = w
	k = g
	l = s
	n = D
	o = i
	goto a
bv:
	dW = m.T0[aU].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if dW != 0 {
		x = dW
		a0 = H
		goto bx
	}
	dX = m.Env.PyErr_Occurred(m)
	a = m.M
	if dX == 0 {
		goto k
	}
	gX = m.G37
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = Fn981(m, dX, gY)
	a = m.M
	if gZ == 0 {
		ch = G
		ci = r
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
ao:
	*(*int32)(unsafe.Add(a, uint32(b1))) = dV + 1
	b2 = b1
	goto ap
bw:
	if dS <= H {
		goto k
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(r+16+H<<2)))
	dU = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < dU {
		b2 = b0
		goto ap
	}
	b1 = b0
	dV = dU
	goto ao
bP:
	aV = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if aV == 0 {
		ch = am
		ci = i
		goto E
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	d4 = *(*int32)(unsafe.Add(a, uint32(g2)+112))
	if d4 == 0 {
		j = am
		k = g
		l = aV
		n = D
		o = i
		goto a
	}
	s = aV
	b3 = -1
	aW = d4
	goto aw
bU:
	j = w
	k = g
	l = s
	n = D
	o = i
	goto a
m:
	eb = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eb {
		goto az
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ec
	if ec != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
az:
	Fn926(m, I)
	a = m.M
	aX = m.Env.PyNumber_Add(m, g, i)
	a = m.M
	if aX != 0 {
		goto bV
	}
	aY = 0
	e0 = aY
	e1 = g
	e2 = aY
	e3 = 589
	e4 = i
	e5 = aY
	e6 = aY
	goto am
bQ:
	d9 = m.T0[aW].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if d9 != 0 {
		w = d9
		aZ = J
		goto bS
	}
	ea = m.Env.PyErr_Occurred(m)
	a = m.M
	if ea == 0 {
		goto m
	}
	g6 = m.G37
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	g8 = Fn981(m, ea, g7)
	a = m.M
	if g8 == 0 {
		j = I
		k = g
		l = s
		n = D
		o = i
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
ax:
	*(*int32)(unsafe.Add(a, uint32(b6))) = d8 + 1
	b7 = b6
	goto ay
bR:
	if d5 <= J {
		goto m
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(s+16+J<<2)))
	d7 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < d7 {
		b7 = b5
		goto ay
	}
	b6 = b5
	d8 = d7
	goto ax
bV:
	ed = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ed {
		goto aA
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ee
	if ee != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aA:
	ef = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ef {
		f = aX
		goto d
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eg
	if eg == 0 {
		ep = i
		eq = aX
		goto an
	}
	f = aX
	goto d
bT:
	if ej != 1 {
		I = w
		J = aZ
		goto K
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	b8 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if g9 <= b8 {
		goto bW
	}
	ek = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ek {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ek + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = b8 + 1
	ha = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(ha+b8<<2))) = w
	I = w
	J = aZ
	goto K
bW:
	hb = m.Env.PyList_Append(m, i, w)
	a = m.M
	if hb == 0 {
		I = w
		J = aZ
		goto K
	}
	goto bU
by:
	if en != 1 {
		G = x
		H = a0
		goto G
	}
	hc = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ca = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if hc <= ca {
		goto bY
	}
	eo = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eo {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = eo + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ca + 1
	hd = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(hd+ca<<2))) = x
	G = x
	H = a0
	goto G
bY:
	he = m.Env.PyList_Append(m, g, x)
	a = m.M
	if he == 0 {
		G = x
		H = a0
		goto G
	}
	goto bN
bu:
	cb = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cb {
		et = cb
		goto b0
	}
	es = cb + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = es
	et = es
b0:
	hf = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= hf {
		goto b1
	}
	eu = 0
	eW = eu
	cg = et
	eX = eu
b2:
	if 1073741823 < cg {
		goto aB
	}
	eY = cg + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eY
	if eY != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aB:
	eZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eZ {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = eZ + 1
b3:
	av = C
	aw = c
	ax = b
	ay = eW
	az = d
	aA = C
	aB = eX
	aC = f
	goto z
b1:
	a2 = 0
	an = a2
	cc = a2
	L = a2
	ev = a2
b4:
	hg = *(*int32)(unsafe.Add(a, uint32(f)+12))
	y = *(*int32)(unsafe.Add(a, uint32(hg+cc)))
	ew = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ew {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ew + 1
b5:
	if an == 0 {
		goto M
	}
	ex = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ex {
		goto M
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ey
	if ey != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
M:
	ez = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ez {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ez + 1
b6:
	eA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eA {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eA + 1
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	hh = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	S = m.Env.PyObject_VectorcallMethod(m, hi, b+64, int32(-2147483646), int32(0))
	a = m.M
	eB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eB {
		goto aC
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eC
	if eC != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aC:
	cd = 595
	ce = 0
	if S != 0 {
		goto b8
	}
	e7 = y
	e8 = f
	e9 = C
	fa = e
	fb = cd
	fc = ce
	fd = L
	fe = f
	goto al
b9:
	hr = *(*int32)(unsafe.Add(a, uint32(f)))
	eW = y
	cg = hr
	eX = ai
	goto b2
b8:
	eD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eD {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eD + 1
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	hj = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ah = m.Env.PyObject_VectorcallMethod(m, hk, b+64, int32(-2147483646), int32(0))
	a = m.M
	eE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eE {
		goto aD
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eF
	if eF != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aD:
	if ah == 0 {
		a7 = y
		aj = f
		a8 = C
		a9 = e
		ba = cd
		bb = ce
		bc = 0
		bd = L
		be = f
		bf = S
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	hl = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[29])))
	if T != 0 {
		goto cb
	}
	eP = e
	eQ = ah
	eR = S
cc:
	a7 = y
	aj = f
	a8 = C
	a9 = eP
	ba = cd
	bb = ce
	bc = eQ
	bd = L
	be = f
	bf = eR
	goto j
cd:
	if L == 0 {
		goto N
	}
	eS = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eS {
		goto N
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eT
	if eT != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
N:
	ho = m.G5
	if ai == ho {
		goto aE
	}
	eU = 0
	hp = m.Env.PyDict_SetItem(m, C, y, ai)
	a = m.M
	if eU <= hp {
		goto aE
	}
	e0 = y
	e1 = f
	e2 = C
	e3 = 597
	e4 = eU
	e5 = ai
	e6 = f
	goto am
cb:
	eG = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eG {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = eG + 1
ce:
	hm = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[30])))
	ai = m.Env.PyObject_VectorcallMethod(m, hn, b+64, int32(-2147483645), T)
	a = m.M
	eH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eH {
		goto aF
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eI
	if eI != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aF:
	eJ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eJ {
		goto aG
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eK
	if eK != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aG:
	eL = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eL {
		goto aH
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = eM
	if eM != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aH:
	eN = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eN {
		goto aI
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eO
	if eO != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aI:
	if ai != 0 {
		goto cd
	}
	cf = 0
	eP = cf
	eQ = cf
	eR = cf
	goto cc
aE:
	eV = ev + 1
	hq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if eV < hq {
		an = y
		cc = cc + 4
		L = ai
		ev = eV
		goto b4
	}
	goto b9
bi:
	fD = *(*int32)(unsafe.Add(a, uint32(c)))
	if fD <= 1073741823 {
		goto cf
	}
	N = c
	O = b
	P = d
	Q = c
	goto b
bj:
	*(*int32)(unsafe.Add(a, uint32(d))) = fC + 1
	N = c
	O = b
	P = d
	Q = d
	goto b
cf:
	*(*int32)(unsafe.Add(a, uint32(c))) = fD + 1
	N = c
	O = b
	P = d
	Q = c
	goto b
}
func Fn1208(m *base.Module) int32 {
	a := m.M
	var bC, b, ar, c, A, bD, bE, bF, bG, bH, as, B, bI, bJ, bK, bL int32
	var bM, at, C, bN, bO, bP, bQ, bR, au, j, bS, bT, bU, bV, bW, bX int32
	var bY, bZ, av, D, b0, b1, b2, b3, b4, aw, E, b5, b6, b7, b8, b9 int32
	var ax, d, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, ay int32
	var F, cn, co, cp, cq, cr, az, G, cs, ct, cu, cv, cw, aA, H, cx int32
	var cy, cz, cA, cB, aB, I, cC, cD, cE, cF, cG, aC, J, cH, cI, cJ int32
	var cK, cL, aD, K, cM, cN, cO, cP, cQ, aE, L, cR, cS, cT, cU, cV int32
	var aF, N, cW, cX, cY, cZ, c0, aG, O, c1, c2, c3, c4, c5, aH, k int32
	var c6, c7, c8, c9, da, db, dc, dd, aI, r, de, df, dg, dh, di, dj int32
	var aJ, u, dk, dl, dm, dn, do, aK, v, dp, dq, dr, ds, dt, du, aL int32
	var f, dv, dw, dx, dy, dz, dA, dB, dC, dD, aM, P, dE, dF, dG, dH int32
	var dI, aN, Q, dJ, dK, dL, dM, dN, aO, R, dO, dP, dQ, dR, dS, aP int32
	var S, dT, dU, dV, dW, dX, aQ, T, dY, dZ, d0, d1, d2, aR, U, d3 int32
	var d4, d5, d6, d7, aS, V, d8, d9, ea, eb, ec, aT, W, ed, ee, ef int32
	var eg, eh, aU, X, ei, ej, ek, el, em, aV, Y, en, eo, ep, eq, er int32
	var aW, l, es, et, eu, ev, ew, ex, ey, ez, aX, s, eA, eB, eC, eD int32
	var eE, eF, eG, aY, Z, eH, eI, eJ, eK, eL, aZ, aa, eM, eN, eO, eP int32
	var eQ, a0, ab, eR, eS, eT, eU, eV, a1, ac, eW, eX, eY, eZ, e0, a2 int32
	var ad, e1, e2, e3, e4, e5, a3, ae, e6, e7, e8, e9, fa, a4, af, fb int32
	var fc, fd, fe, ff, a5, ag, fg, fh, fi, fj, fk, a6, ah, fl, fm, fn int32
	var fo, fp, a7, ai, fq, fr, fs, ft, fu, a8, aj, fv, fw, fx, fy, fz int32
	var a9, ak, fA, fB, fC, fD, fE, ba, al, fF, fG, fH, fI, fJ, bb, g int32
	var fK, fL, fM, bc, fN, fO, fP, fQ, fR, bd, e, fS, fT, fU, fV, fW int32
	var fX, fY, fZ, f0, f1, be, n, f2, f3, f4, f5, f6, f7, f8, f9, bf int32
	var o, ga, gb, gc, gd, ge, gf, gg, gh, bg, p, gi, gj, gk, gl, gm int32
	var gn, gp, gq, bh, w, gr, gs, gt, gu, gv, gw, bi, x, gx, bj, gy int32
	var gz, gA, gB, bk, y, gC, bl, gD, gE, gF, gG, bm, am, gH, gI, gJ int32
	var gK, gL, bn, an, gM, gN, gO, gP, gQ, bo, z, gR, gS, gT, gU, gV int32
	var gW, bp, h, gX, gY, gZ, g0, bq, g1, g2, g3, g4, br, i, g5, g6 int32
	var g7, g8, bs, g9, ha, hb, hc, bt, q, hd, he, hf, hg, hh, hi, hj int32
	var hk, bu, t, hl, hm, bv, hn, ho, hp, hq, bw, bx, by, ap, bz, aq int32
	var bA, bB, ao int32
	var hr, hs int64
	bC = m.G0
	b = bC - 304
	m.G0 = b
	ar = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		ao = ar
		goto b
	}
	A = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[33])))
	bG = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[34])))
	bH = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[35])))
	as = Fn1228(m, b+252, b+256, bF, bG, bH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[36]))) = as
	if as == 0 {
		goto a
	}
	B = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[33])))
	bL = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[38])))
	bM = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[39])))
	at = Fn1228(m, b+248, b+256, bK, bL, bM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[40]))) = at
	if at == 0 {
		goto a
	}
	C = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[33])))
	bQ = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[42])))
	bR = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[43])))
	au = Fn1228(m, b+244, b+256, bP, bQ, bR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[44]))) = au
	if au == 0 {
		goto a
	}
	j = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[33])))
	bY = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[50])))
	bZ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[51])))
	av = Fn1228(m, b+240, b+256, bX, bY, bZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[52]))) = av
	if av == 0 {
		goto a
	}
	D = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[33])))
	b3 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[54])))
	b4 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[55])))
	aw = Fn1228(m, b+236, b+256, b2, b3, b4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[56]))) = aw
	if aw == 0 {
		goto a
	}
	E = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[33])))
	b8 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[59])))
	b9 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[60])))
	ax = Fn1228(m, b+232, b+256, b7, b8, b9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[61]))) = ax
	if ax == 0 {
		goto a
	}
	d = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[33])))
	cl = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[71])))
	cm = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[72])))
	ay = Fn1228(m, b+228, b+256, ck, cl, cm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[73]))) = ay
	if ay == 0 {
		goto a
	}
	F = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[33])))
	cq = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[75])))
	cr = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[76])))
	az = Fn1228(m, b+224, b+256, cp, cq, cr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[77]))) = az
	if az == 0 {
		goto a
	}
	G = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[33])))
	cv = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[79])))
	cw = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[80])))
	aA = Fn1228(m, b+220, b+256, cu, cv, cw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[81]))) = aA
	if aA == 0 {
		goto a
	}
	H = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[33])))
	cA = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[83])))
	cB = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[84])))
	aB = Fn1228(m, b+216, b+256, cz, cA, cB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[85]))) = aB
	if aB == 0 {
		goto a
	}
	I = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[33])))
	cF = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[87])))
	cG = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[88])))
	aC = Fn1228(m, b+212, b+256, cE, cF, cG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[89]))) = aC
	if aC == 0 {
		goto a
	}
	J = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[33])))
	cK = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[91])))
	cL = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[92])))
	aD = Fn1228(m, b+208, b+256, cJ, cK, cL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[93]))) = aD
	if aD == 0 {
		goto a
	}
	K = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[33])))
	cP = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[95])))
	cQ = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[96])))
	aE = Fn1228(m, b+204, b+256, cO, cP, cQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[97]))) = aE
	if aE == 0 {
		goto a
	}
	L = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[33])))
	cU = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[99])))
	cV = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[100])))
	aF = Fn1228(m, b+200, b+256, cT, cU, cV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[101]))) = aF
	if aF == 0 {
		goto a
	}
	N = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[33])))
	cZ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[103])))
	c0 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[104])))
	aG = Fn1228(m, b+196, b+256, cY, cZ, c0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[105]))) = aG
	if aG == 0 {
		goto a
	}
	O = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[33])))
	c4 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[107])))
	c5 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[108])))
	aH = Fn1228(m, b+192, b+256, c3, c4, c5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[109]))) = aH
	if aH == 0 {
		goto a
	}
	k = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = da
	db = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[33])))
	dc = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[113])))
	dd = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[114])))
	aI = Fn1228(m, b+188, b+256, db, dc, dd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[115]))) = aI
	if aI == 0 {
		goto a
	}
	r = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = de
	hr = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+260)) = hr
	df = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[33])))
	di = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[118])))
	dj = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[119])))
	aJ = Fn1228(m, b+184, b+256, dh, di, dj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[120]))) = aJ
	if aJ == 0 {
		goto a
	}
	u = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dk
	hs = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+260)) = hs
	dl = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[33])))
	dn = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[122])))
	do = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[123])))
	aK = Fn1228(m, b+180, b+256, dm, dn, do, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[124]))) = aK
	if aK == 0 {
		goto a
	}
	v = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[33])))
	dt = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[126])))
	du = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[127])))
	aL = Fn1228(m, b+176, b+256, ds, dt, du, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[128]))) = aL
	if aL == 0 {
		goto a
	}
	f = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[33])))
	dC = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[133])))
	dD = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[134])))
	aM = Fn1228(m, b+172, b+256, dB, dC, dD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[135]))) = aM
	if aM == 0 {
		goto a
	}
	P = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[33])))
	dH = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[137])))
	dI = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[138])))
	aN = Fn1228(m, b+168, b+256, dG, dH, dI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[139]))) = aN
	if aN == 0 {
		goto a
	}
	Q = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[33])))
	dM = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[141])))
	dN = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[142])))
	aO = Fn1228(m, b+164, b+256, dL, dM, dN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[143]))) = aO
	if aO == 0 {
		goto a
	}
	R = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[33])))
	dR = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[145])))
	dS = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[142])))
	aP = Fn1228(m, b+160, b+256, dQ, dR, dS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[146]))) = aP
	if aP == 0 {
		goto a
	}
	S = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[33])))
	dW = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[148])))
	dX = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[149])))
	aQ = Fn1228(m, b+156, b+256, dV, dW, dX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[150]))) = aQ
	if aQ == 0 {
		goto a
	}
	T = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[33])))
	d1 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[152])))
	d2 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[153])))
	aR = Fn1228(m, b+152, b+256, d0, d1, d2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[154]))) = aR
	if aR == 0 {
		goto a
	}
	U = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[33])))
	d6 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[156])))
	d7 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[157])))
	aS = Fn1228(m, b+148, b+256, d5, d6, d7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[158]))) = aS
	if aS == 0 {
		goto a
	}
	V = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[33])))
	eb = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[160])))
	ec = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[161])))
	aT = Fn1228(m, b+144, b+256, ea, eb, ec, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[162]))) = aT
	if aT == 0 {
		goto a
	}
	W = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[33])))
	eg = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[164])))
	eh = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[165])))
	aU = Fn1228(m, b+140, b+256, ef, eg, eh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[166]))) = aU
	if aU == 0 {
		goto a
	}
	X = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[33])))
	el = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[168])))
	em = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[169])))
	aV = Fn1228(m, b+136, b+256, ek, el, em, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[170]))) = aV
	if aV == 0 {
		goto a
	}
	Y = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[33])))
	eq = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[172])))
	er = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[161])))
	aW = Fn1228(m, b+132, b+256, ep, eq, er, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[173]))) = aW
	if aW == 0 {
		goto a
	}
	l = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = es
	et = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[33])))
	ey = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[176])))
	ez = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[177])))
	aX = Fn1228(m, b+128, b+256, ex, ey, ez, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[178]))) = aX
	if aX == 0 {
		goto a
	}
	s = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[33])))
	eF = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[181])))
	eG = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[182])))
	aY = Fn1228(m, b+124, b+256, eE, eF, eG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[183]))) = aY
	if aY == 0 {
		goto a
	}
	Z = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[33])))
	eK = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[185])))
	eL = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[186])))
	aZ = Fn1228(m, b+120, b+256, eJ, eK, eL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[187]))) = aZ
	if aZ == 0 {
		goto a
	}
	aa = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[33])))
	eP = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[189])))
	eQ = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[190])))
	a0 = Fn1228(m, b+116, b+256, eO, eP, eQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[191]))) = a0
	if a0 == 0 {
		goto a
	}
	ab = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[33])))
	eU = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[193])))
	eV = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[194])))
	a1 = Fn1228(m, b+112, b+256, eT, eU, eV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[195]))) = a1
	if a1 == 0 {
		goto a
	}
	ac = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[33])))
	eZ = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[197])))
	e0 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[194])))
	a2 = Fn1228(m, b+108, b+256, eY, eZ, e0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[198]))) = a2
	if a2 == 0 {
		goto a
	}
	ad = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[33])))
	e4 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[200])))
	e5 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[201])))
	a3 = Fn1228(m, b+104, b+256, e3, e4, e5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[202]))) = a3
	if a3 == 0 {
		goto a
	}
	ae = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[33])))
	e9 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[204])))
	fa = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[201])))
	a4 = Fn1228(m, b+100, b+256, e8, e9, fa, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[205]))) = a4
	if a4 == 0 {
		goto a
	}
	af = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fc
	fd = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[33])))
	fe = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[207])))
	ff = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[208])))
	a5 = Fn1228(m, b+96, b+256, fd, fe, ff, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[209]))) = a5
	if a5 == 0 {
		goto a
	}
	ag = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[33])))
	fj = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[211])))
	fk = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[208])))
	a6 = Fn1228(m, b+92, b+256, fi, fj, fk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[212]))) = a6
	if a6 == 0 {
		goto a
	}
	ah = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[33])))
	fo = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[214])))
	fp = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[215])))
	a7 = Fn1228(m, b+88, b+256, fn, fo, fp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[216]))) = a7
	if a7 == 0 {
		goto a
	}
	ai = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fq
	fr = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[33])))
	ft = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[218])))
	fu = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[219])))
	a8 = Fn1228(m, b+84, b+256, fs, ft, fu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[220]))) = a8
	if a8 == 0 {
		goto a
	}
	aj = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fw
	fx = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[33])))
	fy = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[222])))
	fz = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[223])))
	a9 = Fn1228(m, b+80, b+256, fx, fy, fz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[224]))) = a9
	if a9 == 0 {
		goto a
	}
	ak = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fB
	fC = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[33])))
	fD = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[226])))
	fE = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[227])))
	ba = Fn1228(m, b+76, b+256, fC, fD, fE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[228]))) = ba
	if ba == 0 {
		goto a
	}
	al = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fG
	fH = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[33])))
	fI = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[230])))
	fJ = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[231])))
	bb = Fn1228(m, b+72, b+256, fH, fI, fJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[232]))) = bb
	if bb == 0 {
		goto a
	}
	g = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fK
	fL = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = fM
	bc = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = bc
	fN = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = fN
	fO = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fO
	fP = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[33])))
	fQ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[236])))
	fR = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[237])))
	bd = Fn1228(m, b+68, b+256, fP, fQ, fR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[238]))) = bd
	if bd == 0 {
		goto a
	}
	e = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = fT
	fU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[33])))
	f0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[240])))
	f1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[241])))
	be = Fn1228(m, b+64, b+256, fZ, f0, f1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[242]))) = be
	if be == 0 {
		goto a
	}
	n = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = f2
	f3 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = f3
	f4 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = f4
	f5 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[33])))
	f8 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[245])))
	f9 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[246])))
	bf = Fn1228(m, b+60, b+256, f7, f8, f9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[247]))) = bf
	if bf == 0 {
		goto a
	}
	o = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = gb
	gc = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = gc
	gd = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = gd
	ge = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ge
	gf = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[33])))
	gg = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[250])))
	gh = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[251])))
	bg = Fn1228(m, b+56, b+256, gf, gg, gh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[252]))) = bg
	if bg == 0 {
		goto a
	}
	p = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gi
	gj = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = gk
	gl = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = gl
	gm = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gm
	gn = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[33])))
	gp = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[255])))
	gq = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[256])))
	bh = Fn1228(m, b+52, b+256, gn, gp, gq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[257]))) = bh
	if bh == 0 {
		goto a
	}
	w = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = gs
	gt = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gt
	gu = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[33])))
	gv = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[259])))
	gw = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[260])))
	bi = Fn1228(m, b+48, b+256, gu, gv, gw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[261]))) = bi
	if bi == 0 {
		goto a
	}
	x = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gx
	bj = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bj
	gy = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gy
	gz = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[33])))
	gA = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[263])))
	gB = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[264])))
	bk = Fn1228(m, b+44, b+256, gz, gA, gB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[265]))) = bk
	if bk == 0 {
		goto a
	}
	y = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gC
	bl = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bl
	gD = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gD
	gE = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[33])))
	gF = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[267])))
	gG = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[268])))
	bm = Fn1228(m, b+40, b+256, gE, gF, gG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[269]))) = bm
	if bm == 0 {
		goto a
	}
	am = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gH
	gI = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gI
	gJ = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[33])))
	gK = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[271])))
	gL = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[272])))
	bn = Fn1228(m, b+36, b+256, gJ, gK, gL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[273]))) = bn
	if bn == 0 {
		goto a
	}
	an = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gM
	gN = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gN
	gO = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[33])))
	gP = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[275])))
	gQ = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[276])))
	bo = Fn1228(m, b+32, b+256, gO, gP, gQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[277]))) = bo
	if bo == 0 {
		goto a
	}
	z = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gR
	gS = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = gS
	gT = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = gT
	gU = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[33])))
	gV = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[280])))
	gW = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[281])))
	bp = Fn1228(m, b+28, b+256, gU, gV, gW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[282]))) = bp
	if bp == 0 {
		goto a
	}
	h = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gX
	gY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = gY
	gZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = gZ
	g0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = g0
	bq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = bq
	g1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[33])))
	g3 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[287])))
	g4 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[288])))
	br = Fn1228(m, b+24, b+256, g2, g3, g4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[289]))) = br
	if br == 0 {
		goto a
	}
	i = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = g5
	g6 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = g6
	g7 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = g7
	g8 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = g8
	bs = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = bs
	g9 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g9
	ha = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[33])))
	hb = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[294])))
	hc = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[295])))
	bt = Fn1228(m, b+20, b+256, ha, hb, hc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[296]))) = bt
	if bt == 0 {
		goto a
	}
	q = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = hd
	he = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = he
	hf = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = hf
	hg = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = hg
	hh = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = hh
	hi = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[33])))
	hj = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[302])))
	hk = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[303])))
	bu = Fn1228(m, b+16, b+256, hi, hj, hk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[304]))) = bu
	if bu == 0 {
		goto a
	}
	t = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = hl
	hm = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = hm
	bv = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bv
	hn = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = hn
	ho = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[33])))
	hp = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[306])))
	hq = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[307])))
	bw = Fn1228(m, b+12, b+256, ho, hp, hq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[308]))) = bw
	if bw == 0 {
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bx {
		ao = 0
		goto b
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = by
	ap = 0
	if by == ap {
		bB = ap
		goto c
	}
	ao = ap
b:
	m.G0 = b + 304
	return ao
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ao = bB
	goto b
a:
	bz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bz {
		ao = ar
		goto b
	}
	aq = -1
	bA = bz + aq
	*(*int32)(unsafe.Add(a, uint32(c))) = bA
	if bA != 0 {
		ao = aq
		goto b
	}
	bB = aq
	goto c
}
func Fn2452(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e5, b, j, ay, bT, e6, e7, e8, e9, bU, fa, bV, fb, fc, t, bW int32
	var bX, a9, bY, fd, fe, ba, c, bZ, bb, b0, b1, b2, b3, ff, b4, b5 int32
	var bc, b6, b7, ag, fg, b8, fh, fi, fj, fk, J, b9, fl, ah, bd, ca int32
	var be, cb, cc, cd, ce, ai, cf, bf, bg, bh, fm, fn, bi, cg, fo, bj int32
	var ch, fp, ci, cj, z, fq, fr, fs, ft, fu, az, ck, cl, fv, fw, fx int32
	var cm, fy, fz, cn, fA, fB, fC, fD, fE, co, fF, fG, fH, fI, A, fJ int32
	var fK, fL, fM, fN, aA, cp, cq, B, cr, fO, fP, bk, aj, cs, ct, aB int32
	var K, C, fQ, fR, cu, D, cv, fS, fT, fU, cw, fV, cx, fW, fX, cy int32
	var aC, cz, cA, cB, cC, cD, ak, d, E, cE, fY, fZ, f0, f1, cF, f2 int32
	var f3, f4, al, bl, cG, bm, cH, cI, cJ, cK, am, cL, bn, bo, bp, f5 int32
	var f6, bq, cM, f7, f8, br, f9, ga, an, cN, aD, cO, F, cP, gb, gc int32
	var gd, cQ, ge, cR, cS, gf, gg, cT, aE, cU, cV, cW, cX, bs, aF, cY int32
	var gh, gi, gj, gk, cZ, gl, c0, gm, gn, G, c1, gp, bt, gq, ao, c2 int32
	var c3, gr, gs, gt, c4, L, c5, x, c6, c7, c8, c9, gu, gv, gw, gx int32
	var da, db, dc, dd, de, df, dg, gy, gz, gA, gB, gC, N, O, dh, gD int32
	var gE, gF, di, dj, gG, gH, aG, dk, dl, dm, dn, aH, do, gI, gJ, gK int32
	var gL, dp, gM, dq, gN, gO, H, dr, gP, gQ, X, bu, y, ds, dt, du int32
	var dv, gR, gS, gT, gU, dw, dx, dy, dz, dA, dB, dC, gV, gW, gX, gY int32
	var gZ, P, Q, dD, g0, g1, g2, dE, dF, g3, g4, aI, dG, dH, dI, dJ int32
	var aJ, dK, g5, g6, g7, g8, dL, g9, dM, ha, hb, u, dN, dO, dP, hc int32
	var hd, dQ, aK, dR, bv, dS, dT, dU, dV, dW, dX, aL, aM, p, he, hf int32
	var dY, I, dZ, hg, hh, hi, d0, d1, d2, hj, hk, hl, d3, d4, d5, d6 int32
	var hm, hn, aN, d7, d8, d9, ea, eb, ec, ed, bw, bx, by, bz, bA, bB int32
	var bC, bD, ee, ef, eg, eh, ei, ej, ek, el, em, en, ho, hp, hq, hr int32
	var eo, l, s, v, q, k, r, n, o, hs, ht, hu, hv, ep, eq, er int32
	var es, hw, hx, hy, R, aO, et, hz, hA, hB, hC, eu, hD, ev, hE, hF int32
	var S, ew, bE, hG, ex, ey, ez, eA, aP, eB, hH, hI, hJ, hK, eC, hL int32
	var eD, hM, hN, w, eE, eF, hO, hP, hQ, aQ, eG, bF, eH, eI, eJ, eK int32
	var eL, eM, eN, eO, eP, eQ, eR, eS, aR, aS, aT, aU, aV, Y, aW, aX int32
	var eT, eU, bG, bH, bI, bJ, bK, bL, bM, Z, aa, ab, ac, ad, ap, ae int32
	var eV, eW, aY, aZ, a0, a1, a2, a3, aq, ar, as, at, au, av, eX, eY int32
	var e, f, g, h, i, eZ, bN, bO, bP, a4, bQ, hR, a5, a6, bR, a7 int32
	var bS, a8, e0, T, U, V, W, e1, e2, e3, e4, aw, ax int32
	var hS, hT, af float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = e8, fU, f0, gd, gj, gA, gF, gK, gX, g2, g7, hi, hl, hr, hy, hB
	_ = hJ
	e5 = m.G0
	b = e5 - 304
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	ay = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if ay != 0 {
		goto ah
	}
	bT = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bT + 40323
	e6 = m.G19
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	e8 = m.Env.PyErr_Format(m, e7, bT+48262, b)
	a = m.M
	bX = 1179
ai:
	a9 = 0
	e = a9
	f = b
	g = bX
	h = a9
	i = a9
a:
	eZ = m.G1
	Fn2215(m, eZ+38082, g, eZ+741)
	a = m.M
	bN = e
	bO = 0
	bP = f
	a4 = h
	bQ = i
aj:
	if a4 == 0 {
		T = bN
		U = bO
		V = bP
		W = bQ
		goto p
	}
	hR = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = bN
	a6 = bO
	bR = hR
	a7 = bP
	bS = a4
	a8 = bQ
ak:
	if 1073741823 < bR {
		T = a5
		U = a6
		V = a7
		W = a8
		goto p
	}
	e0 = bR + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = e0
	if e0 != 0 {
		T = a5
		U = a6
		V = a7
		W = a8
		goto p
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
	T = a5
	U = a6
	V = a7
	W = a8
p:
	if T == 0 {
		goto q
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < e1 {
		goto q
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = e2
	if e2 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
q:
	if W == 0 {
		aw = U
		ax = V
		goto j
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < e3 {
		aw = U
		ax = V
		goto j
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = e4
	if e4 != 0 {
		aw = U
		ax = V
		goto j
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	aw = U
	ax = V
j:
	m.G0 = ax + 304
	return aw
al:
	bY = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bY {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bY + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = l1
	fd = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = t
	ba = 0
	c = m.Env.PyObject_VectorcallMethod(m, fe, b+272, int32(-2147483646), ba)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bZ {
		goto r
	}
	bb = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bb
	if bb != 0 {
		b1 = bb
		goto an
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b0 {
		goto r
	}
	b1 = b0
an:
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b2
	if b2 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
r:
	if c != 0 {
		goto ao
	}
	b3 = 0
	e = b3
	f = b
	g = bW
	h = b3
	i = ba
	goto a
ah:
	e9 = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[310])))
	fa = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(fa)+72))
	if bV == 0 {
		goto ap
	}
	fb = m.T0[bV].(func(*base.Module, int32, int32) int32)(m, ay, bU)
	a = m.M
	t = fb
aq:
	bW = 1179
	if t != 0 {
		goto al
	}
	bX = bW
	goto ai
ap:
	fc = m.Env.PyObject_GetAttr(m, ay, bU)
	a = m.M
	t = fc
	goto aq
ao:
	ff = m.G5
	if c != ff {
		goto ar
	}
	b4 = m.G5
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < b5 {
		aw = b4
		ax = b
		goto j
	}
	bc = m.G5
	b6 = b5 + 1
	*(*int32)(unsafe.Add(a, uint32(bc))) = b6
	b7 = 0
	a5 = b7
	a6 = bc
	bR = b6
	a7 = b
	bS = bc
	a8 = b7
	goto ak
ar:
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	fg = m.G27
	if ag != fg {
		goto as
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fh = m.G27
	if b8 != fh {
		goto at
	}
	hS = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	hT = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if base.F64_le(hS, hT) == 0 {
		goto f
	}
h:
	eo = 0
	l = eo
	s = l1
	v = l2
	q = l3
	k = b
	r = j
	n = c
	o = eo
b:
	hs = m.G11
	if q == hs {
		goto B
	}
	ht = m.G12
	if q == ht {
		goto B
	}
	hu = m.G5
	if q != hu {
		goto au
	}
B:
	hv = m.G11
	eq = base.B2i32(q == hv)
av:
	if eq == 0 {
		goto aw
	}
	er = *(*int32)(unsafe.Add(a, uint32(r)+28))
	if er != 0 {
		goto ax
	}
	es = m.G1
	*(*int32)(unsafe.Add(a, uint32(k)+96)) = es + 38397
	hw = m.G19
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	hy = m.Env.PyErr_Format(m, hx, es+48262, k+96)
	a = m.M
ay:
	e = l
	f = k
	g = 1213
	h = n
	i = o
	goto a
s:
	eX = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eX {
		e = aq
		f = ar
		g = as
		h = at
		i = au
		goto a
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = eY
	if eY != 0 {
		e = aq
		f = ar
		g = as
		h = at
		i = au
		goto a
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	e = aq
	f = ar
	g = as
	h = at
	i = au
	goto a
t:
	if a3 == 0 {
		e = aY
		f = aZ
		g = a0
		h = a1
		i = a2
		goto a
	}
	aq = aY
	ar = aZ
	as = a0
	at = a1
	au = a2
	av = a3
	goto s
u:
	eV = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < eV {
		aY = Z
		aZ = aa
		a0 = ab
		a1 = ac
		a2 = ad
		a3 = ae
		goto t
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = eW
	if eW != 0 {
		aY = Z
		aZ = aa
		a0 = ab
		a1 = ac
		a2 = ad
		a3 = ae
		goto t
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	if ae != 0 {
		aq = Z
		ar = aa
		as = ab
		at = ac
		au = ad
		av = ae
		goto s
	}
	e = Z
	f = aa
	g = ab
	h = ac
	i = ad
	goto a
C:
	if bL == 0 {
		aY = bG
		aZ = bH
		a0 = bI
		a1 = bJ
		a2 = bK
		a3 = bM
		goto t
	}
	Z = bG
	aa = bH
	ab = bI
	ac = bJ
	ad = bK
	ap = bL
	ae = bM
	goto u
k:
	eT = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eT {
		goto D
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eU
	if eU != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
D:
	bG = aR
	bH = aS
	bI = aT
	bJ = aU
	bK = aW
	bL = aV
	bM = aX
	goto C
f:
	C = 0
	fQ = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[311])))
	cu = Fn2446(m, c, fR)
	a = m.M
	if C <= cu {
		goto az
	}
	e = 0
	f = b
	g = 1188
	h = c
	i = C
	goto a
d:
	if K != 0 {
		goto h
	}
	goto f
l:
	K = base.B2i32(aB < 1)
	goto d
v:
	cs = 0
	if aj == cs {
		l = J
		s = l1
		v = l2
		q = l3
		k = b
		r = j
		n = c
		o = cs
		goto b
	}
	if ah&2 != 0 {
		goto aA
	}
	ct = aj
aB:
	aB = ct
	goto l
w:
	e = 0
	f = b
	g = 1185
	h = c
	i = bk
	goto a
E:
	bk = 0
	goto w
aC:
	fO = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	fP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aj = fO - fP
	goto v
e:
	cr = 0
	if B < cr {
		bk = cr
		goto w
	}
	K = B
	goto d
g:
	A = m.Env.PyObject_RichCompare(m, l2, c, int32(1))
	a = m.M
	if A == 0 {
		bk = ba
		goto w
	}
	fJ = m.G11
	if A == fJ {
		goto F
	}
	fK = m.G12
	if A == fK {
		goto F
	}
	fL = m.G5
	if A != fL {
		goto aD
	}
F:
	fM = m.G11
	aA = base.B2i32(A == fM)
aE:
	cp = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cp {
		B = aA
		goto e
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cq
	if cq != 0 {
		B = aA
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	B = aA
	goto e
as:
	fk = m.G26
	if ag != fk {
		goto aF
	}
	J = 0
	if l2 != c {
		goto aG
	}
	l = J
	s = l1
	v = l2
	q = l3
	k = b
	r = j
	n = c
	o = 0
	goto b
at:
	fi = m.G26
	if b8 != fi {
		goto g
	}
	fj = Fn2455(m, l2, c)
	a = m.M
	B = fj
	goto e
aF:
	fv = m.G10
	if ag != fv {
		goto aH
	}
	if l2 == c {
		goto h
	}
	fw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fx = m.G10
	if fw != fx {
		goto g
	}
	cm = m.Env.PyUnicode_Compare(m, l2, c)
	a = m.M
	if cm != -1 {
		goto aI
	}
	fy = m.Env.PyErr_Occurred(m)
	a = m.M
	if fy != 0 {
		goto E
	}
aI:
	K = base.B2i32(cm < 1)
	goto d
aG:
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fl = m.G26
	if b9 != fl {
		goto aJ
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ah != bd {
		goto aK
	}
	ai = int32(uint32(ah) >> 3)
aL:
	if ai != 0 {
		goto aM
	}
	l = J
	s = l1
	v = l2
	q = l3
	k = b
	r = j
	n = c
	o = 0
	goto b
aJ:
	fo = m.G27
	if b9 != fo {
		goto g
	}
	af = *(*float64)(unsafe.Add(a, uint32(c)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if 15 < uint32(bj) {
		goto aN
	}
	ch = 0
	fp = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if base.F64_ge(af, base.F64_convert_i32_s(fp*(1-bj&3))) == ch {
		goto f
	}
	l = J
	s = l1
	v = l2
	q = l3
	k = b
	r = j
	n = c
	o = ch
	goto b
aK:
	ca = 3
	be = ah & ca
	cb = bd & ca
	if !(uint32(be) <= uint32(cb)) {
		aB = -1
		goto l
	}
	if !(uint32(cb) <= uint32(be)) {
		aB = 1
		goto l
	}
	cc = 3
	cd = int32(uint32(ah) >> (uint(cc) % 32))
	ce = (cd - int32(uint32(bd)>>(uint(cc)%32))) * (1 - be)
	if ce != 0 {
		aB = ce
		goto l
	}
	ai = cd
	goto aL
aM:
	if ai == 1 {
		goto aC
	}
	cf = ai<<2 + 8
	bf = l2 + cf
	bg = ai
	bh = c + cf
aO:
	fm = *(*int32)(unsafe.Add(a, uint32(bf)))
	fn = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = fm - fn
	if uint32(bg) < 2 {
		aj = bi
		goto v
	}
	cg = -4
	if bi == 0 {
		bf = bf + cg
		bg = bg + -1
		bh = bh + cg
		goto aO
	}
	aj = bi
	goto v
aN:
	if uint64(base.I64_reinterpret_f64(af)<<1) < 18437736874454810624 {
		goto aP
	}
	ci = 0
	if base.F64_ge(af, float64(0)) == ci {
		goto f
	}
	l = J
	s = l1
	v = l2
	q = l3
	k = b
	r = j
	n = c
	o = ci
	goto b
aP:
	cj = bj & 3
	if base.F64_ge(af, float64(0)) == 0 {
		goto aQ
	}
	if 1 < uint32(cj) {
		l = J
		s = l1
		v = l2
		q = l3
		k = b
		r = j
		n = c
		o = 0
		goto b
	}
	if base.F64_lt(af, float64(1.073741824e+09)) != 0 {
		goto f
	}
aR:
	z = m.Env.PyObject_RichCompare(m, l2, c, int32(1))
	a = m.M
	if z == 0 {
		goto E
	}
	fq = m.G11
	if z == fq {
		goto G
	}
	fr = m.G12
	if z == fr {
		goto G
	}
	fs = m.G5
	if z != fs {
		goto aS
	}
G:
	ft = m.G11
	az = base.B2i32(z == ft)
aT:
	ck = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ck {
		B = az
		goto e
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cl
	if cl != 0 {
		B = az
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	B = az
	goto e
aQ:
	if cj == 0 {
		goto f
	}
	if base.F64_gt(af, float64(-1.073741824e+09)) != 0 {
		l = J
		s = l1
		v = l2
		q = l3
		k = b
		r = j
		n = c
		o = 0
		goto b
	}
	goto aR
aS:
	fu = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	az = fu
	goto aT
aH:
	fz = m.G32
	if ag != fz {
		goto aU
	}
	if l2 == c {
		goto h
	}
	cn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fA = m.G32
	if cn != fA {
		goto aV
	}
	fB = Fn2456(m, l2, c)
	a = m.M
	K = fB
	goto d
aU:
	fE = m.G41
	if ag != fE {
		goto g
	}
	if l2 == c {
		goto h
	}
	co = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fF = m.G41
	if co != fF {
		goto aW
	}
	fG = Fn2458(m, l2, c)
	a = m.M
	K = fG
	goto d
aV:
	fC = m.G41
	if cn != fC {
		goto g
	}
	fD = Fn2457(m, l2, c)
	a = m.M
	K = fD
	goto d
aW:
	fH = m.G32
	if co != fH {
		goto g
	}
	fI = Fn2459(m, l2, c)
	a = m.M
	K = fI
	goto d
aD:
	fN = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	aA = fN
	goto aE
aA:
	ct = 0 - aj
	goto aB
az:
	if cu == 0 {
		goto aX
	}
	D = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if D != 0 {
		goto aY
	}
	cv = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cv + 40323
	fS = m.G19
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = m.Env.PyErr_Format(m, fT, cv+48262, b+256)
	a = m.M
	cB = C
aZ:
	e = 0
	f = b
	g = 1190
	h = c
	i = cB
	goto a
H:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = em
	ho = m.G1
	hp = m.G19
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	hr = m.Env.PyErr_Format(m, hq, ho+48262, b+240)
	a = m.M
	aq = ek
	ar = b
	as = el
	at = c
	au = 0
	av = en
	goto s
I:
	e = d
	f = b
	g = 1198
	h = c
	i = ej
	goto a
J:
	e = d
	f = b
	g = ei
	h = c
	i = 0
	goto a
K:
	eh = 0
	aR = d
	aS = b
	aT = ee
	aU = c
	aV = eh
	Y = ef
	aW = eh
	aX = eg
	goto k
L:
	ee = 1199
	ef = G
	eg = 0
	goto K
x:
	l = bw
	s = bx
	v = by
	q = bz
	k = bA
	r = bB
	n = bC
	o = bD
	goto b
M:
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
	bw = eb
	bx = l1
	by = l2
	bz = l3
	bA = b
	bB = j
	bC = c
	bD = ed
	goto x
aX:
	d = m.Env.PyNumber_Negative(m, c)
	a = m.M
	if d != 0 {
		goto a0
	}
	e = 0
	f = b
	g = 1196
	h = c
	i = C
	goto a
a1:
	cC = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cC {
		goto h
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = cD
	ak = 0
	if cD == ak {
		eb = ak
		ec = aC
		ed = ak
		goto M
	}
	l = ak
	s = l1
	v = l2
	q = l3
	k = b
	r = j
	n = c
	o = ak
	goto b
aY:
	cw = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cw {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = cw + 1
a2:
	fV = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if cx == 0 {
		ek = 0
		el = 1190
		em = fV + 59322
		en = D
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = cx
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = l1
	fW = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = D
	cy = 0
	aC = m.Env.PyObject_VectorcallMethod(m, fX, b+272, int32(-2147483643), cy)
	a = m.M
	cz = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cz {
		goto N
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cA
	if cA != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
N:
	if aC != 0 {
		goto a1
	}
	cB = cy
	goto aZ
a0:
	E = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if E == 0 {
		cE = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = cE + 38336
		fY = m.G19
		fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
		f0 = m.Env.PyErr_Format(m, fZ, cE+48262, b+16)
		a = m.M
		e = d
		f = b
		g = 1197
		h = c
		i = C
		goto a
	}
	f1 = m.G5
	if E == f1 {
		goto O
	}
	if d == E {
		goto m
	}
	cF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f2 = m.G27
	if cF != f2 {
		goto a3
	}
	f3 = Fn2455(m, d, E)
	a = m.M
	br = f3
a4:
	if 0 <= br {
		cO = br
		goto P
	}
	ei = 1197
	goto J
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = d1
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = l2
	d6 = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = hm
	hn = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = I
	aN = m.Env.PyObject_VectorcallMethod(m, hn, b+272, int32(-2147483643), int32(0))
	a = m.M
	d7 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < d7 {
		goto Q
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = d8
	if d8 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
Q:
	if aN != 0 {
		goto a6
	}
	e = d
	f = b
	g = 1209
	h = c
	i = p
	goto a
R:
	Z = d
	aa = b
	ab = d3
	ac = c
	ad = d4
	ap = d5
	ae = 0
	goto u
c:
	he = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[311])))
	dY = Fn2449(m, l2, hf)
	a = m.M
	if 0 <= dY {
		goto a7
	}
	e = d
	f = b
	g = 1208
	h = c
	i = p
	goto a
n:
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	p = aL
	goto c
a8:
	aF = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if aF != 0 {
		goto a9
	}
	cY = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cY + 40323
	gh = m.G19
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	gj = m.Env.PyErr_Format(m, gi, cY+48262, b+32)
	a = m.M
	e = d
	f = b
	g = 1199
	h = c
	i = C
	goto a
m:
	F = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if F != 0 {
		goto ba
	}
	cP = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = cP + 40323
	gb = m.G19
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	gd = m.Env.PyErr_Format(m, gc, cP+48262, b+224)
	a = m.M
	ej = C
	goto I
P:
	if cO == 0 {
		goto a8
	}
	goto m
o:
	cO = base.B2i32(aD < 1)
	goto P
y:
	if an == 0 {
		goto m
	}
	if al&2 != 0 {
		goto bb
	}
	cN = an
bc:
	aD = cN
	goto o
bd:
	f9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ga = *(*int32)(unsafe.Add(a, uint32(E)+12))
	an = f9 - ga
	goto y
O:
	f7 = m.Env.PyObject_RichCompare(m, d, E, int32(1))
	a = m.M
	f8 = Fn2338(m, f7)
	a = m.M
	br = f8
	goto a4
a3:
	f4 = m.G26
	if cF != f4 {
		goto O
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if al != bl {
		goto be
	}
	am = int32(uint32(al) >> 3)
bf:
	if am == 0 {
		goto m
	}
	if am == 1 {
		goto bd
	}
	cL = am<<2 + 8
	bn = am
	bo = d + cL
	bp = E + cL
bg:
	f5 = *(*int32)(unsafe.Add(a, uint32(bo)))
	f6 = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = f5 - f6
	if uint32(bn) < 2 {
		an = bq
		goto y
	}
	cM = -4
	if bq == 0 {
		bn = bn + -1
		bo = bo + cM
		bp = bp + cM
		goto bg
	}
	an = bq
	goto y
be:
	cG = 3
	bm = al & cG
	cH = bl & cG
	if !(uint32(bm) <= uint32(cH)) {
		aD = -1
		goto o
	}
	if !(uint32(cH) <= uint32(bm)) {
		aD = 1
		goto o
	}
	cI = 3
	cJ = int32(uint32(al) >> (uint(cI) % 32))
	cK = (cJ - int32(uint32(bl)>>(uint(cI)%32))) * (1 - bm)
	if cK != 0 {
		aD = cK
		goto o
	}
	am = cJ
	goto bf
bb:
	cN = 0 - an
	goto bc
ba:
	cQ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cQ {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = cQ + 1
bh:
	ge = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if cR == 0 {
		ek = d
		el = 1198
		em = ge + 460
		en = F
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = cR
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = d
	cS = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = F
	cT = 0
	aE = m.Env.PyObject_VectorcallMethod(m, gg, b+272, int32(-2147483643), cT)
	a = m.M
	cU = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cU {
		goto S
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cV
	if cV != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
S:
	if aE == 0 {
		ej = cT
		goto I
	}
	cW = *(*int32)(unsafe.Add(a, uint32(aE)))
	if !(cW <= 1073741823) {
		p = 0
		goto c
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = cX
	bs = 0
	if cX == bs {
		aL = bs
		aM = aE
		goto n
	}
	p = bs
	goto c
a9:
	gk = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[313])))
	gl = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(gl)+72))
	if c0 == 0 {
		goto bi
	}
	gm = m.T0[c0].(func(*base.Module, int32, int32) int32)(m, aF, cZ)
	a = m.M
	G = gm
bj:
	if G != 0 {
		goto bk
	}
	e = d
	f = b
	g = 1199
	h = c
	i = C
	goto a
bi:
	gn = m.Env.PyObject_GetAttr(m, aF, cZ)
	a = m.M
	G = gn
	goto bj
bk:
	c1 = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[314])))
	bt = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[315])))
	gq = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, gp, bt, gq)
	a = m.M
	if ao == 0 {
		goto bl
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < c2 {
		L = ao
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = c2 + 1
	L = ao
T:
	c5 = 0
	x = Fn2445(m, G, L, c5)
	a = m.M
	if x != 0 {
		goto bm
	}
	aR = d
	aS = b
	aT = 1199
	aU = c
	aV = c5
	Y = G
	aW = 0
	aX = L
	goto k
bl:
	c3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c3 == 0 {
		goto bn
	}
	gr = m.G15
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	gt = m.Env.PyErr_GivenExceptionMatches(m, c3, gs)
	a = m.M
	if gt == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bn:
	c4 = Fn2218(m, bt)
	a = m.M
	if c4 == 0 {
		goto L
	}
	L = c4
	goto T
bm:
	c6 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < c6 {
		goto U
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = c7
	if c7 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
U:
	c8 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < c8 {
		goto V
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = c9
	if c9 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
V:
	gu = m.G11
	if x == gu {
		goto W
	}
	gv = m.G12
	if x == gv {
		goto W
	}
	gw = m.G5
	if x != gw {
		goto bo
	}
W:
	gx = m.G11
	dc = base.B2i32(x == gx)
bp:
	dd = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dd {
		goto X
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = de
	if de != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
X:
	if dc == 0 {
		goto bq
	}
	df = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if df != 0 {
		goto br
	}
	dg = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dg + 460
	gy = m.G19
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	gA = m.Env.PyErr_Format(m, gz, dg+48262, b+192)
	a = m.M
bs:
	e = d
	f = b
	g = 1200
	h = c
	i = 0
	goto a
bo:
	da = 0
	db = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	if da <= db {
		dc = db
		goto bp
	}
	bG = d
	bH = b
	bI = 1199
	bJ = c
	bK = 0
	bL = x
	bM = da
	goto C
bq:
	aH = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if aH != 0 {
		goto bt
	}
	do = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = do + 40323
	gI = m.G19
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	gK = m.Env.PyErr_Format(m, gJ, do+48262, b+48)
	a = m.M
bu:
	e = d
	f = b
	g = 1202
	h = c
	i = 0
	goto a
bv:
	O = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if O != 0 {
		goto bw
	}
	dh = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = dh + 40323
	gD = m.G19
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	gF = m.Env.PyErr_Format(m, gE, dh+48262, b+208)
	a = m.M
	e = d
	f = b
	g = 1201
	h = c
	i = N
	goto a
br:
	gB = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[316])))
	N = m.Env.PyNumber_Add(m, df, gC)
	a = m.M
	if N != 0 {
		goto bv
	}
	goto bs
bw:
	di = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < di {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = di + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = d
	dj = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = gG
	gH = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = O
	aG = m.Env.PyObject_VectorcallMethod(m, gH, b+272, int32(-2147483643), int32(0))
	a = m.M
	dk = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dk {
		goto Y
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dl
	if dl != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
Y:
	if aG == 0 {
		e = d
		f = b
		g = 1201
		h = c
		i = N
		goto a
	}
	dm = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dm {
		p = N
		goto c
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dn
	if dn == 0 {
		aL = N
		aM = aG
		goto n
	}
	p = N
	goto c
by:
	dr = 1202
	gP = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[317])))
	X = Fn2197(m, gQ)
	a = m.M
	if X != 0 {
		goto bz
	}
	d3 = dr
	d4 = 0
	d5 = H
	goto R
bt:
	gL = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[313])))
	gM = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(gM)+72))
	if dq == 0 {
		goto bA
	}
	gN = m.T0[dq].(func(*base.Module, int32, int32) int32)(m, aH, dp)
	a = m.M
	H = gN
bB:
	if H != 0 {
		goto by
	}
	goto bu
bA:
	gO = m.Env.PyObject_GetAttr(m, aH, dp)
	a = m.M
	H = gO
	goto bB
bz:
	bu = 0
	y = Fn2445(m, H, X, bu)
	a = m.M
	if y == bu {
		Z = d
		aa = b
		ab = dr
		ac = c
		ad = bu
		ap = H
		ae = X
		goto u
	}
	ds = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ds {
		goto Z
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dt
	if dt != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
Z:
	du = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < du {
		goto aa
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dv
	if dv != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aa:
	gR = m.G11
	if y == gR {
		goto ab
	}
	gS = m.G12
	if y == gS {
		goto ab
	}
	gT = m.G5
	if y != gT {
		goto bC
	}
ab:
	gU = m.G11
	dy = base.B2i32(y == gU)
bD:
	dz = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dz {
		goto ac
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dA
	if dA != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ac:
	if dy == 0 {
		goto bE
	}
	dB = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if dB != 0 {
		goto bF
	}
	dC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dC + 460
	gV = m.G19
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	gX = m.Env.PyErr_Format(m, gW, dC+48262, b+160)
	a = m.M
bG:
	e = d
	f = b
	g = 1203
	h = c
	i = 0
	goto a
bC:
	dw = 0
	dx = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	if dw <= dx {
		dy = dx
		goto bD
	}
	ee = 1202
	ef = y
	eg = dw
	goto K
bE:
	aJ = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if aJ != 0 {
		goto bH
	}
	dK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dK + 40323
	g5 = m.G19
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	g7 = m.Env.PyErr_Format(m, g6, dK+48262, b+64)
	a = m.M
	e = d
	f = b
	g = 1206
	h = c
	i = 0
	goto a
bI:
	Q = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if Q != 0 {
		goto bJ
	}
	dD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dD + 40323
	g0 = m.G19
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	g2 = m.Env.PyErr_Format(m, g1, dD+48262, b+176)
	a = m.M
	e = d
	f = b
	g = 1204
	h = c
	i = P
	goto a
bF:
	gY = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[318])))
	P = m.Env.PyNumber_Add(m, dB, gZ)
	a = m.M
	if P != 0 {
		goto bI
	}
	goto bG
bJ:
	dE = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dE {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = dE + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = d
	dF = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = g3
	g4 = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = Q
	aI = m.Env.PyObject_VectorcallMethod(m, g4, b+272, int32(-2147483643), int32(0))
	a = m.M
	dG = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dG {
		goto ad
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dH
	if dH != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ad:
	if aI == 0 {
		e = d
		f = b
		g = 1204
		h = c
		i = P
		goto a
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dI {
		p = P
		goto c
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dJ
	if dJ == 0 {
		aL = P
		aM = aI
		goto n
	}
	p = P
	goto c
bH:
	g8 = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[319])))
	g9 = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(g9)+72))
	if dM == 0 {
		goto bL
	}
	ha = m.T0[dM].(func(*base.Module, int32, int32) int32)(m, aJ, dL)
	a = m.M
	u = ha
bM:
	dN = 1206
	if u == 0 {
		ei = dN
		goto J
	}
	dO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dO {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = dO + 1
bN:
	dP = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = hc
	hd = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = u
	dQ = 0
	aK = m.Env.PyObject_VectorcallMethod(m, hd, b+272, int32(-2147483646), dQ)
	a = m.M
	dR = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dR {
		goto z
	}
	bv = dR + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bv
	if bv != 0 {
		dT = bv
		goto bO
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	dS = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dS {
		goto z
	}
	dT = dS
bO:
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dU
	if dU != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
z:
	if aK == 0 {
		e = d
		f = b
		g = dN
		h = c
		i = dQ
		goto a
	}
	dV = *(*int32)(unsafe.Add(a, uint32(aK)))
	if dV <= 1073741823 {
		goto bP
	}
	p = 0
	goto c
bL:
	hb = m.Env.PyObject_GetAttr(m, aJ, dL)
	a = m.M
	u = hb
	goto bM
bP:
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dW
	dX = 0
	if dW != 0 {
		p = dX
		goto c
	}
	aL = dX
	aM = aK
	goto n
a7:
	if dY == 0 {
		bw = d
		bx = l1
		by = l2
		bz = l3
		bA = b
		bB = j
		bC = c
		bD = p
		goto x
	}
	I = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if I == 0 {
		dZ = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+128)) = dZ + 40323
		hg = m.G19
		hh = *(*int32)(unsafe.Add(a, uint32(hg)))
		hi = m.Env.PyErr_Format(m, hh, dZ+48262, b+128)
		a = m.M
		e = d
		f = b
		g = 1209
		h = c
		i = p
		goto a
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < d0 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = d0 + 1
bQ:
	d1 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if d1 != 0 {
		goto a5
	}
	d2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = d2 + 59322
	hj = m.G19
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	hl = m.Env.PyErr_Format(m, hk, d2+48262, b+144)
	a = m.M
	d3 = 1209
	d4 = p
	d5 = I
	goto R
a6:
	d9 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < d9 {
		bw = d
		bx = l1
		by = l2
		bz = l3
		bA = b
		bB = j
		bC = c
		bD = p
		goto x
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ea
	if ea != 0 {
		l = d
		s = l1
		v = l2
		q = l3
		k = b
		r = j
		n = c
		o = p
		goto b
	}
	eb = d
	ec = aN
	ed = p
	goto M
au:
	ep = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if 0 <= ep {
		eq = ep
		goto av
	}
	e = l
	f = k
	g = 1212
	h = n
	i = o
	goto a
ae:
	aR = l
	aS = k
	aT = eR
	aU = n
	aV = 0
	Y = R
	aW = o
	aX = eS
	goto k
i:
	eN = m.G5
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < eO {
		eQ = eN
		goto bR
	}
	eP = m.G5
	*(*int32)(unsafe.Add(a, uint32(eP))) = eO + 1
	eQ = eP
bR:
	bN = l
	bO = eQ
	bP = k
	a4 = n
	bQ = o
	goto aj
af:
	m.Env.X_Py_Dealloc(m, eM)
	a = m.M
	goto i
aw:
	aP = *(*int32)(unsafe.Add(a, uint32(r)+32))
	if aP != 0 {
		goto bS
	}
	eB = m.G1
	*(*int32)(unsafe.Add(a, uint32(k)+80)) = eB + 40323
	hH = m.G19
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	hJ = m.Env.PyErr_Format(m, hI, eB+48262, k+80)
	a = m.M
	e = l
	f = k
	g = 1215
	h = n
	i = o
	goto a
bT:
	aO = *(*int32)(unsafe.Add(a, uint32(r)+32))
	if aO != 0 {
		goto bU
	}
	et = m.G1
	*(*int32)(unsafe.Add(a, uint32(k)+112)) = et + 40323
	hz = m.G19
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	hB = m.Env.PyErr_Format(m, hA, et+48262, k+112)
	a = m.M
	eR = 1213
	eS = 0
	goto ae
ax:
	R = Fn2414(m, v, er)
	a = m.M
	if R != 0 {
		goto bT
	}
	goto ay
bU:
	hC = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[310])))
	hD = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(hD)+72))
	if ev == 0 {
		goto bV
	}
	hE = m.T0[ev].(func(*base.Module, int32, int32) int32)(m, aO, eu)
	a = m.M
	S = hE
bW:
	ew = 1213
	bE = 0
	if S == bE {
		eR = ew
		eS = bE
		goto ae
	}
	hG = m.Env.PyObject_SetItem(m, S, s, R)
	a = m.M
	if hG < 0 {
		aR = l
		aS = k
		aT = ew
		aU = n
		aV = S
		Y = R
		aW = o
		aX = bE
		goto k
	}
	ex = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ex {
		goto ag
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ey
	if ey != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ag:
	ez = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ez {
		goto i
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eA
	if eA == 0 {
		eM = R
		goto af
	}
	goto i
bV:
	hF = m.Env.PyObject_GetAttr(m, aO, eu)
	a = m.M
	S = hF
	goto bW
bS:
	hK = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[310])))
	hL = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(hL)+72))
	if eD == 0 {
		goto bX
	}
	hM = m.T0[eD].(func(*base.Module, int32, int32) int32)(m, aP, eC)
	a = m.M
	w = hM
bY:
	eE = 1215
	if w != 0 {
		goto bZ
	}
	e = l
	f = k
	g = eE
	h = n
	i = o
	goto a
bX:
	hN = m.Env.PyObject_GetAttr(m, aP, eC)
	a = m.M
	w = hN
	goto bY
bZ:
	eF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eF {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = eF + 1
b0:
	hO = m.G5
	*(*int32)(unsafe.Add(a, uint32(k)+280)) = hO
	*(*int32)(unsafe.Add(a, uint32(k)+276)) = s
	hP = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(k)+272)) = w
	aQ = m.Env.PyObject_VectorcallMethod(m, hQ, k+272, int32(-2147483645), int32(0))
	a = m.M
	eG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eG {
		goto A
	}
	bF = eG + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bF
	if bF != 0 {
		eI = bF
		goto b1
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	eH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eH {
		goto A
	}
	eI = eH
b1:
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eJ
	if eJ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
A:
	if aQ == 0 {
		e = l
		f = k
		g = eE
		h = n
		i = o
		goto a
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eK {
		goto i
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eL
	if eL != 0 {
		goto i
	}
	eM = aQ
	goto af
}
func Fn3684(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bn, eu, b, Z, bo, aJ, aK, bp, aL, bq, aM, br, aN, bs, aO, bt int32
	var aP, bu, aQ, bv, ev, bw, ew, ex, ey, bx, ez, eA, eB, eC, by, eD int32
	var eE, bz, aa, bA, ab, bB, eF, bC, eG, bD, ac, bE, eH, bF, eI, bG int32
	var ad, eJ, aR, eK, aS, bH, aT, bI, aU, bJ, aV, bK, aW, bL, aX, bM int32
	var aY, bN, eL, eM, bO, eN, eO, eP, eQ, bP, eR, eS, bQ, ae, bR, aZ int32
	var bS, eT, bT, eU, bU, a0, bV, eV, bW, eW, bX, K, eX, bY, bZ, eY int32
	var eZ, e0, L, N, O, e1, e2, b0, a1, a2, b1, e3, a3, e4, P, b2 int32
	var b3, e5, e6, e7, b4, a4, s, e8, b5, e9, b6, fa, fb, k, b7, b8 int32
	var fc, fd, af, a5, b9, ca, cb, cc, cd, ce, cf, Q, fe, ff, cg, fg int32
	var ag, ch, ci, cj, ck, cl, ah, cm, cn, co, cp, fh, a6, fi, R, cq int32
	var cr, fj, fk, fl, cs, a7, t, fm, ct, fn, cu, fo, fp, f, l, cv int32
	var cw, fq, fr, ai, a8, cx, cy, cz, cA, E, cB, cC, S, cD, n, cE int32
	var cF, cG, cH, p, fs, cI, cJ, u, ft, cK, cL, cM, c, fu, cN, cO int32
	var v, cP, cQ, cR, aj, fv, w, cS, fw, ak, a9, cT, cU, cV, cW, T int32
	var F, cX, cY, ba, g, cZ, c0, c1, c2, c3, c4, c5, al, fx, bb, x int32
	var fy, c6, bc, c7, bd, c8, fz, y, z, A, q, c9, be, bf, bg, U int32
	var o, da, db, dc, dd, fA, fB, fC, fD, de, df, dg, dh, di, dj, dk int32
	var fE, dl, fF, dm, fG, fH, bh, dn, do, fI, bi, fJ, fK, dp, fL, fM int32
	var fN, fO, G, dq, dr, ds, dt, fP, fQ, du, dv, dw, dx, fR, bj, fS int32
	var V, dy, dz, fT, fU, fV, bk, fW, fX, r, dA, fY, fZ, f0, f1, f2 int32
	var am, an, dB, dC, dD, dE, H, W, dF, dG, f3, B, dH, dI, dJ, dK int32
	var dL, dM, dN, dO, f4, d, e, h, i, j, ao, dP, dQ, I, J, X int32
	var ap, dR, dS, aq, dT, dU, dV, bl, ar, as, at, dW, dX, C, D, dY int32
	var dZ, au, d0, d1, av, d2, d3, aw, d4, d5, ax, d6, d7, ay, d8, d9 int32
	var az, ea, eb, aA, ec, ed, ee, aB, f5, f6, f7, aC, ef, eg, aD, eh int32
	var ei, aE, ej, ek, aF, el, em, aG, en, eo, aH, ep, eq, aI, er, es int32
	var et, Y int32
	var bm, f8, f9, ga, gb int64
	_, _, _, _ = eX, e0, f0, f7
	bn = 0
	eu = m.G0
	b = eu - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bn
	bm = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bm
	Z = m.G1
	f8 = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[323])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[324])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[325])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[326])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gb
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == bn {
		goto I
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aJ < 0 {
		goto h
	}
	if aJ == 0 {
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
		goto O
	case 6:
		goto P
	case 7:
		goto av
	default:
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 52694
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K + 18628
	eX = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto ax
	}
	bY = K + 4318
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bY
	if l2 < 2 {
		goto az
	}
	bZ = 7
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bZ
	eY = m.G13
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = m.Env.PyErr_Format(m, eZ, K+88888, b)
	a = m.M
d:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aD == 0 {
		goto i
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eh {
		goto i
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ei
	if ei != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
i:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aE == 0 {
		goto j
	}
	ej = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ej {
		goto j
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ek
	if ek != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
j:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aF == 0 {
		goto k
	}
	el = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < el {
		goto k
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = em
	if em != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
k:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aG == 0 {
		goto l
	}
	en = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < en {
		goto l
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eo
	if eo != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
l:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aH == 0 {
		goto m
	}
	ep = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ep {
		goto m
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eq
	if eq != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
m:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aI == 0 {
		goto n
	}
	er = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < er {
		goto n
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = es
	if es != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
n:
	et = m.G1
	Fn3477(m, et+52687, 611, et+1979)
	a = m.M
	Y = 0
e:
	m.G0 = b + 160
	return Y
h:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aC == 0 {
		goto d
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ef {
		goto d
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = eg
	if eg != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	goto d
Q:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = ee
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	aB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aB + 52694
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aB + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aB + 18628
	f5 = m.G13
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	f7 = m.Env.PyErr_Format(m, f6, aB+88888, b+48)
	a = m.M
	goto h
c:
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a2
	b1 = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[327])))
	a3 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[328])))
	e4 = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, e3, a3, e4)
	a = m.M
	if P == a2 {
		goto aB
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b2 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = b2 + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = P
	s = P
aD:
	e8 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[329])))
	e9 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(e9)+72))
	if b6 == 0 {
		goto aE
	}
	fa = m.T0[b6].(func(*base.Module, int32, int32) int32)(m, s, b5)
	a = m.M
	k = fa
aF:
	if k == 0 {
		goto R
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b7 {
		goto S
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b8
	if b8 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	fc = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fd = m.G28
	if fc == fd {
		goto aG
	}
	cd = 0
	ce = b + 112 | 4
	cf = -2147483645
	Q = k
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cd
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a1
	fe = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ff
	cg = 0
	fg = Fn3502(m, Q, ce, cf, cg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fg
	ag = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if ag == cg {
		goto o
	}
	ch = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ch {
		goto o
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ci
	if ci != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
o:
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ck {
		goto T
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cl
	if cl != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
T:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if ah != 0 {
		goto aI
	}
	I = cj
	J = 0
	X = 651
f:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if ap == 0 {
		goto p
	}
	dR = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dR {
		goto p
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dS
	if dS != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
p:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aq == 0 {
		goto q
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dT {
		goto q
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dU
	if dU != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
q:
	dV = m.G1
	Fn3477(m, dV+52687, X, dV+1979)
	a = m.M
	bl = 0
	if I == bl {
		C = bl
		D = J
		goto r
	}
	ar = bl
	as = I
	at = J
aJ:
	dW = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dW {
		C = ar
		D = at
		goto r
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dX
	if dX != 0 {
		C = ar
		D = at
		goto r
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	C = ar
	D = at
r:
	if D == 0 {
		goto s
	}
	dY = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dY {
		goto s
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dZ
	if dZ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
s:
	au = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if au == 0 {
		goto t
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < d0 {
		goto t
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = d1
	if d1 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
t:
	av = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if av == 0 {
		goto u
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < d2 {
		goto u
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = d3
	if d3 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
u:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aw == 0 {
		goto v
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < d4 {
		goto v
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = d5
	if d5 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
v:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ax == 0 {
		goto w
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < d6 {
		goto w
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = d7
	if d7 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
w:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ay == 0 {
		goto x
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < d8 {
		goto x
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = d9
	if d9 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
x:
	az = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if az == 0 {
		goto y
	}
	ea = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ea {
		goto y
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = eb
	if eb != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
y:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aA == 0 {
		Y = C
		goto e
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ec {
		Y = C
		goto e
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ed
	if ed != 0 {
		Y = C
		goto e
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	Y = C
	goto e
I:
	switch l2 + -2 {
	case 0:
		goto U
	case 1:
		goto V
	case 2:
		goto W
	case 3:
		goto X
	case 4:
		goto Y
	case 5:
		goto aK
	default:
		goto aw
	}
J:
	ev = m.G1
	bw = 0
	ew = Fn3620(m, l3, l1+l2<<2, b+112, b+80, l2, aJ, ev+52694, bw)
	a = m.M
	if ew < bw {
		goto h
	}
	ex = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ex != 0 {
		goto aL
	}
	ey = m.G12
	bx = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < bx {
		goto aM
	}
	ez = m.G12
	*(*int32)(unsafe.Add(a, uint32(ez))) = bx + 1
aM:
	eA = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eA
aL:
	eB = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if eB != 0 {
		goto aN
	}
	eC = m.G5
	by = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < by {
		goto aO
	}
	eD = m.G5
	*(*int32)(unsafe.Add(a, uint32(eD))) = by + 1
aO:
	eE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eE
aN:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bz != 0 {
		ab = bz
		goto aP
	}
	aa = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bA {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bA + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aa
	ab = aa
aP:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bB != 0 {
		ac = bB
		goto aR
	}
	eF = m.G12
	bC = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < bC {
		goto aS
	}
	eG = m.G12
	*(*int32)(unsafe.Add(a, uint32(eG))) = bC + 1
aS:
	bD = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bD
	ac = bD
aR:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bE != 0 {
		ad = bE
		goto aT
	}
	eH = m.G12
	bF = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < bF {
		goto aU
	}
	eI = m.G12
	*(*int32)(unsafe.Add(a, uint32(eI))) = bF + 1
aU:
	bG = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bG
	ad = bG
aT:
	if 1 < uint32(l2) {
		L = ab
		N = ac
		O = ad
		goto c
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if eJ == 0 {
		ee = l2
		goto Q
	}
	aR = l2 + 1
	if aR == 2 {
		L = ab
		N = ac
		O = ad
		goto c
	}
	eK = *(*int32)(unsafe.Add(a, uint32(b+80+aR<<2)))
	if eK == 0 {
		ee = aR
		goto Q
	}
	L = ab
	N = ac
	O = ad
	goto c
K:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bv = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bv {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bv + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aQ
	goto J
L:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bu {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bu + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aP
	goto K
M:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bt {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bt + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aO
	goto L
N:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bs {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bs + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aN
	goto M
O:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	br = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < br {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = br + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aM
	goto N
P:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bq = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bq {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bq + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aL
	goto O
av:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bp = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bp {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bp + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aK
	goto P
U:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bM {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bM + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(l1)))
	bN = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bN {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bN + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aY
	eL = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if eL != 0 {
		goto a4
	}
	eM = m.G12
	bO = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < bO {
		goto a5
	}
	eN = m.G12
	*(*int32)(unsafe.Add(a, uint32(eN))) = bO + 1
a5:
	eO = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eO
a4:
	eP = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if eP != 0 {
		goto a6
	}
	eQ = m.G5
	bP = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < bP {
		goto a7
	}
	eR = m.G5
	*(*int32)(unsafe.Add(a, uint32(eR))) = bP + 1
a7:
	eS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eS
a6:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bQ != 0 {
		aZ = bQ
		goto a8
	}
	ae = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bR {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bR + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ae
	aZ = ae
a8:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bS != 0 {
		a0 = bS
		goto ba
	}
	eT = m.G12
	bT = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < bT {
		goto bb
	}
	eU = m.G12
	*(*int32)(unsafe.Add(a, uint32(eU))) = bT + 1
bb:
	bU = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bU
	a0 = bU
ba:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bV != 0 {
		L = aZ
		N = a0
		O = bV
		goto c
	}
	eV = m.G12
	bW = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < bW {
		goto bc
	}
	eW = m.G12
	*(*int32)(unsafe.Add(a, uint32(eW))) = bW + 1
bc:
	bX = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bX
	L = aZ
	N = a0
	O = bX
	goto c
V:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bL {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bL + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aW
	goto U
W:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bK {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bK + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aV
	goto V
X:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bJ = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bJ {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bJ + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aU
	goto W
Y:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bI = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bI {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bI + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aT
	goto X
aK:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bH = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bH {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bH + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aS
	goto Y
ax:
	bY = K + 5029
	goto ay
az:
	bZ = 2
	goto aA
b:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if ao == 0 {
		I = h
		J = i
		X = j
		goto f
	}
	dP = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dP {
		I = h
		J = i
		X = j
		goto f
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dQ
	if dQ != 0 {
		I = h
		J = i
		X = j
		goto f
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	I = h
	J = i
	X = j
	goto f
a:
	h = 0
	i = d
	j = e
	goto b
R:
	d = 0
	e = 651
	goto a
aB:
	b3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b3 == 0 {
		goto Z
	}
	e5 = m.G15
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = m.Env.PyErr_GivenExceptionMatches(m, b3, e6)
	a = m.M
	if e7 != 0 {
		goto bi
	}
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b4
	d = b4
	e = 651
	goto a
Z:
	a4 = Fn3501(m, a3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a4
	if a4 == 0 {
		goto R
	}
	s = a4
	goto aD
bi:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Z
aE:
	fb = m.Env.PyObject_GetAttr(m, s, b5)
	a = m.M
	k = fb
	goto aF
aG:
	af = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = af
	a5 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < b9 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = b9 + 1
bj:
	ca = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ca {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = ca + 1
bk:
	cb = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cb {
		goto aa
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cc
	if cc != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aa:
	cd = af
	ce = b + 112
	cf = 4
	Q = a5
	goto aH
aI:
	cm = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cm {
		goto ab
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cn
	if cn != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ab:
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = co
	cp = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[327])))
	a6 = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[331])))
	fi = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, fh, a6, fi)
	a = m.M
	if R == co {
		goto bl
	}
	cq = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cq {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = cq + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = R
	t = R
bn:
	fm = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[332])))
	fn = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(fn)+72))
	if cu == 0 {
		goto bo
	}
	fo = m.T0[cu].(func(*base.Module, int32, int32) int32)(m, t, ct)
	a = m.M
	f = fo
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = f
	l = 652
	if f != 0 {
		goto bq
	}
	d = 0
	e = l
	goto a
bl:
	cr = m.Env.PyErr_Occurred(m)
	a = m.M
	if cr == 0 {
		goto ac
	}
	fj = m.G15
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = m.Env.PyErr_GivenExceptionMatches(m, cr, fk)
	a = m.M
	if fl != 0 {
		goto br
	}
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cs
	d = cs
	e = 652
	goto a
ac:
	a7 = Fn3501(m, a6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a7
	if a7 != 0 {
		t = a7
		goto bn
	}
	d = 0
	e = 652
	goto a
br:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ac
bo:
	fp = m.Env.PyObject_GetAttr(m, t, ct)
	a = m.M
	f = fp
	goto bp
bq:
	cv = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cv {
		goto ad
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cw
	if cw != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	fq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fr = m.G28
	if fq == fr {
		goto bs
	}
	E = 0
	cB = b + 116
	cC = -2147483647
	S = f
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = E
	cD = 0
	n = Fn3502(m, S, cB, cC, cD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = n
	if E == cD {
		goto z
	}
	cE = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cE {
		goto z
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cF
	if cF != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
z:
	cG = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cG {
		goto ae
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cH
	if cH != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ae:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = p
	if n == p {
		d = p
		e = l
		goto a
	}
	fs = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[333])))
	u = m.Env.X_PyType_Lookup(m, cI, cJ)
	a = m.M
	if u == 0 {
		goto bu
	}
	ft = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(ft)+136))
	if cK != 0 {
		goto bv
	}
	cL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cL {
		c = u
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = cL + 1
	c = u
af:
	fu = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[334])))
	v = m.Env.X_PyType_Lookup(m, cN, cO)
	a = m.M
	if v == 0 {
		goto bw
	}
	cP = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+136))
	if cQ != 0 {
		goto bx
	}
	cR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cR {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = cR + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = v
	w = v
	cS = cP
bz:
	fw = m.G28
	if cS == fw {
		goto bA
	}
	T = w
	F = 0
	cX = b + 116
	cY = -2147483648
bB:
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = F
	g = Fn3502(m, T, cX, cY, ba)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = g
	if F == ba {
		goto A
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cZ {
		goto A
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = c0
	if c0 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
A:
	c1 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < c1 {
		goto ag
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = c2
	if c2 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ag:
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c3
	if g == c3 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	c4 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c4 {
		goto ah
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c5
	if c5 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	al = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fx = *(*int32)(unsafe.Add(a, uint32(al)+92))
	bb = fx
bC:
	x = *(*int32)(unsafe.Add(a, uint32(bb)))
	if x == 0 {
		goto bD
	}
	fy = m.G5
	if x != fy {
		goto bE
	}
bD:
	c6 = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	if c6 != 0 {
		bb = c6
		goto bC
	}
	bc = 0
	y = bc
	z = bc
	A = bc
bF:
	q = m.Env.PySequence_List(m, g)
	a = m.M
	if q != 0 {
		goto bG
	}
	c9 = m.G1
	Fn3477(m, c9+52687, 653, c9+1979)
	a = m.M
	Fn3478(m, al, b+152, b+156, b+148)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bg
	U = m.Env.PyTuple_FromArray(m, b+112, int32(3))
	a = m.M
	if U == 0 {
		goto C
	}
	o = Fn3494(m, c, U, 0)
	a = m.M
	da = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < da {
		goto ai
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = db
	if db != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ai:
	dc = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dc {
		goto aj
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dd
	if dd != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aj:
	if o == 0 {
		goto C
	}
	fA = m.G11
	if o == fA {
		goto ak
	}
	fB = m.G12
	if o == fB {
		goto ak
	}
	fC = m.G5
	if o != fC {
		goto bH
	}
ak:
	fD = m.G11
	bh = base.B2i32(o == fD)
bI:
	dn = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dn {
		goto al
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = do
	if do != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
al:
	if bh < 0 {
		goto C
	}
	if bh != 0 {
		goto bJ
	}
	fI = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn3522(m, fI, be, bf, bg)
	a = m.M
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bi
C:
	Fn3479(m, al, z, A, y)
	a = m.M
	h = g
	i = 0
	j = l
	goto b
bs:
	ai = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < cx {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = cx + 1
bK:
	cy = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cy {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = cy + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ai
	cz = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cz {
		goto am
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cA
	if cA != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
am:
	E = a8
	cB = b + 112
	cC = 2
	S = ai
	goto bt
an:
	if q != 0 {
		goto bM
	}
	dA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dA + 17311
	fY = m.G42
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	f0 = m.Env.PyErr_Format(m, fZ, dA+6390, b+32)
	a = m.M
	h = g
	i = 0
	j = 654
	goto b
bu:
	fW = m.G4
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	m.Env.PyErr_SetObject(m, fX, cJ)
	a = m.M
	d = p
	e = l
	goto a
bv:
	cM = m.T0[cK].(func(*base.Module, int32, int32, int32) int32)(m, u, n, cI)
	a = m.M
	if cM == 0 {
		d = p
		e = l
		goto a
	}
	c = cM
	goto af
g:
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dw
	dx = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[327])))
	bj = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[335])))
	fS = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, fR, bj, fS)
	a = m.M
	if V == dw {
		goto bN
	}
	dy = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dy {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = dy + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = V
	r = V
	goto an
bJ:
	Fn3459(m, be)
	a = m.M
	Fn3459(m, bf)
	a = m.M
	Fn3459(m, bg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	Fn3479(m, al, z, A, y)
	a = m.M
	goto g
B:
	du = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < du {
		d = p
		e = l
		goto a
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dv
	if dv != 0 {
		d = p
		e = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = p
	e = l
	goto a
bw:
	fP = m.G4
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	m.Env.PyErr_SetObject(m, fQ, cO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	goto B
bx:
	aj = m.T0[cQ].(func(*base.Module, int32, int32, int32) int32)(m, v, n, cN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aj
	if aj == 0 {
		goto B
	}
	fv = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	w = aj
	cS = fv
	goto bz
bA:
	ak = *(*int32)(unsafe.Add(a, uint32(w)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cT {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = cT + 1
bP:
	cU = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cU {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = cU + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ak
	cV = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cV {
		goto ao
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cW
	if cW != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ao:
	T = ak
	F = a9
	cX = b + 112
	cY = 1
	goto bB
bE:
	c7 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c7 {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = c7 + 1
bR:
	bd = *(*int32)(unsafe.Add(a, uint32(x)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < c8 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = c8 + 1
bS:
	fz = m.Env.PyException_GetTraceback(m, x)
	a = m.M
	y = fz
	z = bd
	A = x
	goto bF
D:
	dq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dq {
		goto ap
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dr
	if dr != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ap:
	if G == 0 {
		h = g
		i = q
		j = l
		goto b
	}
	ds = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ds {
		goto g
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dt
	if dt != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto g
bT:
	fJ = m.G1
	fK = m.Env.Py_EnterRecursiveCall(m, fJ+9520)
	a = m.M
	if fK != 0 {
		goto aq
	}
	dp = m.T0[dm].(func(*base.Module, int32, int32, int32) int32)(m, c, dl, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dp != 0 {
		G = dp
		goto D
	}
	fL = m.Env.PyErr_Occurred(m)
	a = m.M
	if fL != 0 {
		goto aq
	}
	fM = m.G1
	fN = m.G16
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	m.Env.PyErr_SetString(m, fO, fM+36487)
	a = m.M
aq:
	G = 0
	goto D
bH:
	fH = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	bh = fH
	goto bI
bG:
	de = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = de
	if z == de {
		goto E
	}
	df = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < df {
		goto E
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dg
	if dg != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
E:
	if A == 0 {
		goto F
	}
	dh = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dh {
		goto F
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = di
	if di != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
F:
	if y == 0 {
		goto G
	}
	dj = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dj {
		goto G
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dk
	if dk != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
G:
	fE = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[336])))
	fF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(fF)+64))
	if dm != 0 {
		goto bT
	}
	fG = m.Env.PyObject_Call(m, c, dl, int32(0))
	a = m.M
	G = fG
	goto D
bN:
	dz = m.Env.PyErr_Occurred(m)
	a = m.M
	if dz == 0 {
		goto ar
	}
	fT = m.G15
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	fV = m.Env.PyErr_GivenExceptionMatches(m, dz, fU)
	a = m.M
	if fV != 0 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	h = g
	i = q
	j = 654
	goto b
ar:
	bk = Fn3501(m, bj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bk
	if bk != 0 {
		r = bk
		goto an
	}
	h = g
	i = q
	j = 654
	goto b
bU:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ar
bM:
	f1 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	f2 = m.G28
	if f1 == f2 {
		goto bV
	}
	H = 0
	W = r
	dF = -2147483648
	dG = b + 112 | 4
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = e1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = e2
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = H
	f3 = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[337])))
	if B == 0 {
		goto bX
	}
	dH = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dH {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = dH + 1
bY:
	dI = m.Env.PyObject_Vectorcall(m, W, dG, dF, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dI
	if H == 0 {
		goto H
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dJ {
		goto H
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dK
	if dK != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	dL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dL {
		goto as
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dM
	if dM != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
as:
	dN = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dN {
		goto at
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dO
	if dO != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	if dI != 0 {
		goto bZ
	}
bX:
	h = g
	i = q
	j = 654
	goto b
bV:
	am = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = am
	an = *(*int32)(unsafe.Add(a, uint32(r)+8))
	dB = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dB {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = dB + 1
b0:
	dC = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dC {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = dC + 1
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = an
	dD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dD {
		goto au
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dE
	if dE != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
au:
	H = am
	W = an
	dF = 1
	dG = b + 112
	goto bW
bZ:
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	ar = f4
	as = g
	at = q
	goto aJ
}
func Fn4863(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bQ, eG, b, bR, ac, bS, aM, bT, aN, bU, aO, bV, aP, eH, eI, aQ int32
	var bW, aR, bX, aS, bY, ad, eJ, eK, eL, aT, eM, eN, bZ, b0, aU, aV int32
	var eO, aW, aX, D, E, eP, eQ, eR, eS, b1, eT, F, e, j, eU, eV int32
	var eW, b2, b3, b4, b5, eX, eY, eZ, b6, ae, b7, b8, b9, ca, aY, cb int32
	var c, e0, cc, e1, cd, e2, e3, f, aZ, a0, ce, e4, e5, cf, cg, ch int32
	var af, e6, ci, e7, a1, ag, ah, ai, cj, aj, k, I, ck, r, g, h int32
	var e8, e9, cl, fa, a2, cm, a3, cn, a4, co, a5, cp, cq, fb, fc, fd int32
	var cr, cs, ct, cu, cv, cw, cx, G, l, cy, fe, ff, cz, cA, cB, ak int32
	var al, a6, fg, cC, a7, n, am, q, v, fh, fi, cD, fj, a8, cE, a9 int32
	var cF, cG, ba, bb, cH, cI, fk, fl, fm, cJ, cK, cL, cM, w, cN, cO int32
	var fn, cP, fo, cQ, fp, fq, cR, cS, cT, cU, x, fr, cV, fs, cW, ft int32
	var fu, y, cX, fv, cY, cZ, c0, c1, c2, c3, c4, H, c5, c6, c7, s int32
	var c8, c9, fw, bc, fx, bd, da, db, an, dc, J, K, L, dd, d, ao int32
	var de, fy, fz, df, dg, ap, dh, fA, di, be, dj, dk, N, fB, fC, fD int32
	var fE, bf, dl, dm, fF, fG, fH, aq, dn, bg, do, bh, dp, dq, O, P int32
	var dr, ds, o, dt, du, fI, bi, z, Q, dv, fJ, fK, dw, dx, dy, dz int32
	var dA, p, i, dB, dC, dD, dE, bj, dF, t, dG, dH, fL, bk, fM, fN int32
	var dI, dJ, bl, dK, dL, R, dM, dN, dO, dP, bm, dQ, dR, dS, fO, dT int32
	var dU, fP, fQ, fR, dV, dW, dX, ar, dY, as, at, au, av, bn, bo, S int32
	var bp, bq, br, dZ, d0, d1, T, d2, d3, d4, d5, d6, bs, bt, bu, bv int32
	var bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, d7, aw int32
	var d8, d9, ea, eb, ec, ed, ee, ef, U, bK, bL, bM, bN, bO, bP, eg int32
	var eh, ax, ay, az, aA, aB, aC, ei, ej, aD, aE, A, B, C, ek, el int32
	var em, en, eo, ep, V, W, eq, X, Y, u, er, es, aF, et, eu, aG int32
	var ev, ew, aH, ex, ey, Z, aI, fS, fT, fU, aJ, ez, eA, aK, eB, eC int32
	var aL, eD, eE, eF, aa, ab int32
	var fV, fW int64
	_, _, _, _, _ = eL, fE, fH, fR, fU
	bQ = 0
	eG = m.G0
	b = eG - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 0
	bR = m.G1
	fV = *(*int64)(unsafe.Add(a, uint32(bR)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(bR)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fW
	if l3 == bQ {
		goto K
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ac < 0 {
		goto c
	}
	if ac == 0 {
		goto K
	}
	bS = l1 + l2<<2
	switch l2 {
	case 0:
		goto at
	case 1:
		goto L
	case 2:
		goto M
	case 3:
		goto au
	default:
	}
av:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 3
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ad + 4549
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ad + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad + 18628
	eJ = m.G13
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = m.Env.PyErr_Format(m, eK, ad+88888, b+48)
	a = m.M
d:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aK == 0 {
		goto n
	}
	eB = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eB {
		goto n
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eC
	if eC != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
n:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aL == 0 {
		goto o
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eD {
		goto o
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eE
	if eE != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
o:
	eF = m.G1
	Fn4649(m, eF+4514, 379, eF+1526)
	a = m.M
	aa = 0
	ab = b
e:
	m.G0 = ab + 144
	return aa
c:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aJ == 0 {
		goto d
	}
	ez = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ez {
		goto d
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eA
	if eA != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 3
	aI = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aI + 4549
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aI + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aI + 18628
	fS = m.G13
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = m.Env.PyErr_Format(m, fT, aI+88888, b+80)
	a = m.M
	goto c
aw:
	Z = E + 2
	goto a
ax:
	Z = E + 3
	goto a
ay:
	Z = l2 + aV
	goto a
f:
	eT = m.G11
	F = *(*int32)(unsafe.Add(a, uint32(b)+132))
	e = *(*int32)(unsafe.Add(a, uint32(b)+128))
	j = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if eT == j {
		goto N
	}
	eU = m.G12
	if j == eU {
		goto N
	}
	eV = m.G5
	if j != eV {
		goto az
	}
N:
	eW = m.G11
	b4 = base.B2i32(j == eW)
aA:
	if b4 != 0 {
		goto aB
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b5 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = b5 + 1
aC:
	eX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eX
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = F
	eY = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e
	b6 = 0
	ae = m.Env.PyObject_VectorcallMethod(m, eZ, b+112, int32(-2147483645), b6)
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b7 {
		goto O
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b8
	if b8 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
O:
	if ae != 0 {
		goto aD
	}
	V = b6
	W = 381
g:
	eq = m.G1
	Fn4649(m, eq+4514, W, eq+1526)
	a = m.M
	X = V
	Y = 0
	u = b
aE:
	if X == 0 {
		goto p
	}
	er = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < er {
		goto p
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = es
	if es != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
p:
	aF = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if aF == 0 {
		goto q
	}
	et = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < et {
		goto q
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = eu
	if eu != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
q:
	aG = *(*int32)(unsafe.Add(a, uint32(u)+132))
	if aG == 0 {
		goto r
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ev {
		goto r
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ew
	if ew != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
r:
	aH = *(*int32)(unsafe.Add(a, uint32(u)+136))
	if aH == 0 {
		aa = Y
		ab = u
		goto e
	}
	ex = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ex {
		aa = Y
		ab = u
		goto e
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ey
	if ey != 0 {
		aa = Y
		ab = u
		goto e
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	aa = Y
	ab = u
	goto e
P:
	bZ = 3
	b0 = l2 & bZ
	if b0 == bZ {
		aX = l2
		goto aF
	}
	aU = b + 128 + l2<<2
	aV = 0
aG:
	eO = *(*int32)(unsafe.Add(a, uint32(aU)))
	if eO == 0 {
		goto ay
	}
	aW = aV + 1
	if b0^aW != 3 {
		aU = aU + 4
		aV = aW
		goto aG
	}
	aX = l2 + aW
aF:
	if uint32(l2) < 3 {
		goto f
	}
	D = b + 128 + aX<<2
	E = aX
aH:
	eP = *(*int32)(unsafe.Add(a, uint32(D)))
	if eP == 0 {
		Z = E
		goto a
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if eQ != 0 {
		goto aI
	}
	Z = E + 1
	goto a
at:
	aT = 0
	eM = m.G1
	eN = Fn4767(m, l3, bS, b+112, aT, b+128, l2, ac, eM+4549, aT)
	a = m.M
	if eN < aT {
		goto c
	}
	goto P
K:
	if l2 != 3 {
		goto av
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bW = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bW {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bW + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bX {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bX + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bY {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bY + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aS
	goto f
L:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)))
	bV = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bV {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bV + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aO
	aP = 0
	eH = m.G1
	eI = Fn4767(m, l3, bS, b+112, aP, b+128, l2, ac, eH+4549, aP)
	a = m.M
	if eI < aP {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto P
M:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bU {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bU + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aN
	goto L
au:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bT {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bT + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aM
	goto M
aI:
	eR = *(*int32)(unsafe.Add(a, uint32(D+8)))
	if eR == 0 {
		goto aw
	}
	eS = *(*int32)(unsafe.Add(a, uint32(D+12)))
	if eS == 0 {
		goto ax
	}
	b1 = E + 4
	if b1 != 3 {
		D = D + 16
		E = b1
		goto aH
	}
	goto f
az:
	b2 = 0
	b3 = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if b2 <= b3 {
		b4 = b3
		goto aA
	}
	V = b2
	W = 380
	goto g
h:
	if A == 0 {
		goto s
	}
	ek = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ek {
		goto s
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = el
	if el != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
s:
	if B == 0 {
		goto t
	}
	em = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < em {
		goto t
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = en
	if en != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
t:
	if C == 0 {
		goto u
	}
	eo = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eo {
		goto u
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ep
	if ep != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
u:
	V = aE
	W = aD
	goto g
Q:
	ei = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ei {
		aD = ax
		aE = az
		A = aA
		B = aB
		C = aC
		goto h
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = ej
	if ej != 0 {
		aD = ax
		aE = az
		A = aA
		B = aB
		C = aC
		goto h
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	aD = ax
	aE = az
	A = aA
	B = aB
	C = aC
	goto h
R:
	if U == 0 {
		goto v
	}
	eg = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eg {
		goto v
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eh
	if eh != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
v:
	if bL == 0 {
		aD = bK
		aE = bM
		A = bN
		B = bO
		C = bP
		goto h
	}
	ax = bK
	ay = bL
	az = bM
	aA = bN
	aB = bO
	aC = bP
	goto Q
S:
	ee = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ee {
		goto T
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = ef
	if ef != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
T:
	U = d7
	bK = d8
	bL = ea
	bM = d9
	bN = eb
	bO = ec
	bP = ed
	goto R
w:
	bJ = 0
	d7 = bE
	aw = bF
	d8 = bG
	d9 = bH
	ea = bI
	eb = bJ
	ec = bJ
	ed = bJ
	goto S
x:
	bE = bA
	bF = bB
	bG = bC
	bH = bD
	bI = 0
	goto w
U:
	if bt == 0 {
		U = bs
		bK = bu
		bL = bv
		bM = bw
		bN = bx
		bO = by
		bP = bz
		goto R
	}
	d7 = bs
	aw = bt
	d8 = bu
	d9 = bw
	ea = bv
	eb = bx
	ec = by
	ed = bz
	goto S
V:
	if T == 0 {
		goto y
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < d5 {
		goto y
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = d6
	if d6 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
y:
	bs = d1
	bt = c
	bu = 383
	bv = k
	bw = 0
	bx = d2
	by = d3
	bz = d4
	goto U
z:
	dZ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dZ {
		goto W
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = d0
	if d0 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
W:
	d1 = bn
	T = bo
	d2 = bp
	d3 = bq
	d4 = br
	goto V
A:
	if h == 0 {
		d1 = as
		T = g
		d2 = at
		d3 = au
		d4 = av
		goto V
	}
	bn = as
	bo = g
	S = h
	bp = at
	bq = au
	br = av
	goto z
i:
	dY = 0
	as = d
	at = ar
	au = dY
	av = dY
	goto A
X:
	dX = 0
	as = dX
	at = dV
	au = dW
	av = dX
	goto A
Y:
	dR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dR {
		goto Z
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dS
	if dS != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Z:
	fO = Fn4776(m)
	a = m.M
	if fO != 0 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dQ
	dT = m.G1
	if z != 0 {
		goto aQ
	}
	dU = 18628
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dT + dU
	fP = m.G38
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	fR = m.Env.PyErr_Format(m, fQ, dT+37992, b+32)
	a = m.M
aP:
	dV = z
	dW = 0
	goto X
aa:
	bm = 0
	bn = bm
	bo = p
	S = i
	bp = bm
	bq = bm
	br = bj
	goto z
b:
	dM = m.G5
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < dN {
		dP = dM
		goto aS
	}
	dO = m.G5
	*(*int32)(unsafe.Add(a, uint32(dO))) = dN + 1
	dP = dO
aS:
	X = R
	Y = dP
	u = b
	goto aE
ab:
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
	R = dL
	goto b
aB:
	cb = 0
	c = m.Env.PyList_New(m, cb)
	a = m.M
	if c != 0 {
		goto aT
	}
	V = cb
	W = 383
	goto g
aD:
	b9 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < b9 {
		R = 0
		goto b
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ca
	aY = 0
	if ca == aY {
		dK = ae
		dL = aY
		goto ab
	}
	R = aY
	goto b
aT:
	e0 = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[341])))
	e1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(e1)+72))
	if cd == 0 {
		goto aU
	}
	e2 = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, e, cc)
	a = m.M
	f = e2
aV:
	aZ = 383
	a0 = 0
	if f != 0 {
		goto aW
	}
	bA = 0
	bB = c
	bC = aZ
	bD = a0
	goto x
aU:
	e3 = m.Env.PyObject_GetAttr(m, e, cc)
	a = m.M
	f = e3
	goto aV
aW:
	ce = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e4 = m.G20
	if ce == e4 {
		goto aX
	}
	e5 = m.G21
	if ce != e5 {
		goto aY
	}
aX:
	cf = *(*int32)(unsafe.Add(a, uint32(f)))
	if cf <= 1073741823 {
		goto aZ
	}
	aj = 0
	k = f
	I = 0
B:
	ck = 0
	r = aj
	g = ck
	h = ck
C:
	if I != 0 {
		goto a0
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	e9 = m.G20
	cl = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if e8 != e9 {
		goto a1
	}
	if cl <= r {
		goto j
	}
	fa = *(*int32)(unsafe.Add(a, uint32(k)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(fa+r<<2)))
	cm = *(*int32)(unsafe.Add(a, uint32(a2)))
	if cm < 1073741824 {
		a4 = a2
		co = cm
		goto ac
	}
	a5 = a2
ad:
	d = a5
	ao = r + 1
a2:
	de = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fy = m.G21
	if de == fy {
		goto a3
	}
	fz = m.G20
	if de != fz {
		goto a4
	}
	df = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if df != 2 {
		N = df
		goto ae
	}
	dg = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dh {
		di = dg
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = dh + 1
	fA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	di = fA
a5:
	be = *(*int32)(unsafe.Add(a, uint32(di)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(be)))
	if dj <= 1073741823 {
		bh = be
		dp = ap
		dq = dj
		goto af
	}
	O = be
	P = ap
ag:
	dr = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dr {
		p = O
		i = P
		goto k
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ds
	if ds == 0 {
		dy = d
		dz = O
		dA = P
		goto ah
	}
	p = O
	i = P
k:
	if h == 0 {
		goto D
	}
	dB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dB {
		goto D
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dC
	if dC != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	if g == 0 {
		goto E
	}
	dD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dD {
		goto E
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dE
	if dE != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
E:
	bj = 0
	dF = Fn4853(m, i, F)
	a = m.M
	if dF < bj {
		goto aa
	}
	if dF == 0 {
		r = ao
		g = p
		h = i
		goto C
	}
	t = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if t == 0 {
		goto aa
	}
	dG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dG {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = dG + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = i
	dH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dH {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = dH + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = p
	fL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if fL <= bk {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bk + 1
	fM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(fM+bk<<2))) = t
	r = ao
	g = p
	h = i
	goto C
ai:
	if 1073741823 < a1 {
		aj = ag
		k = ah
		I = ai
		goto B
	}
	cj = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cj
	if cj != 0 {
		aj = ag
		k = ah
		I = ai
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	aj = ag
	k = ah
	I = ai
	goto B
aY:
	af = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if af != 0 {
		goto a9
	}
	bA = f
	bB = c
	bC = aZ
	bD = a0
	goto x
aZ:
	cg = cf + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = cg
	ch = 0
	a1 = cg
	ag = ch
	ah = f
	ai = ch
	goto ai
a9:
	e6 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(e6)+112))
	if ci == 0 {
		bE = f
		bF = c
		bG = aZ
		bH = a0
		bI = af
		goto w
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(f)))
	a1 = e7
	ag = -1
	ah = af
	ai = ci
	goto ai
j:
	cs = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cs {
		goto aj
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ct
	if ct != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aj:
	if h == 0 {
		goto F
	}
	cu = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cu {
		goto F
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cv
	if cv != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	if g == 0 {
		goto G
	}
	cw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cw {
		goto G
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cx
	if cx != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
G:
	G = 0
	l = m.Env.PyList_New(m, G)
	a = m.M
	if l == G {
		J = G
		K = G
		L = G
		goto l
	}
	cy = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fe = m.G20
	if cy == fe {
		goto ba
	}
	ff = m.G21
	if cy != ff {
		goto bb
	}
ba:
	cz = 0
	cA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cA {
		a7 = cz
		n = j
		am = cz
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cA + 1
	cB = 0
	a7 = cB
	n = j
	am = cB
ak:
	q = 0
	v = a7
bc:
	if am != 0 {
		goto bd
	}
	fh = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fi = m.G20
	cD = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if fh != fi {
		goto be
	}
	if cD <= v {
		goto m
	}
	fj = *(*int32)(unsafe.Add(a, uint32(n)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(fj+v<<2)))
	cE = *(*int32)(unsafe.Add(a, uint32(a8)))
	if cE < 1073741824 {
		cG = cE
		ba = a8
		goto al
	}
	bb = a8
am:
	H = bb
	c5 = v + 1
bf:
	if q == 0 {
		goto H
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c6 {
		goto H
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c7
	if c7 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
H:
	s = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if s != 0 {
		goto bg
	}
	dc = 0
bh:
	J = dc
	K = H
	L = n
l:
	Fn4624(m, K)
	a = m.M
	dd = 0
	bs = J
	bt = l
	bu = 384
	bv = L
	bw = c
	bx = G
	by = dd
	bz = dd
	goto U
a0:
	cp = m.T0[I].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if cp != 0 {
		d = cp
		ao = r
		goto a2
	}
	cq = m.Env.PyErr_Occurred(m)
	a = m.M
	if cq == 0 {
		goto j
	}
	fb = m.G37
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	fd = Fn4684(m, cq, fc)
	a = m.M
	if fd != 0 {
		goto bi
	}
	cr = 0
	dV = cr
	dW = cr
	goto X
ac:
	*(*int32)(unsafe.Add(a, uint32(a4))) = co + 1
	a5 = a4
	goto ad
a1:
	if cl <= r {
		goto j
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(k+16+r<<2)))
	cn = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < cn {
		a5 = a3
		goto ad
	}
	a4 = a3
	co = cn
	goto ac
bi:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
bb:
	ak = 0
	al = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if al == ak {
		J = ak
		K = ak
		L = ak
		goto l
	}
	a6 = 0
	fg = *(*int32)(unsafe.Add(a, uint32(al)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(fg)+112))
	if cC == a6 {
		J = a6
		K = a6
		L = al
		goto l
	}
	a7 = -1
	n = al
	am = cC
	goto ak
m:
	cJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cJ {
		goto an
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cK
	if cK != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
an:
	if q == 0 {
		goto I
	}
	cL = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cL {
		goto I
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cM
	if cM != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
I:
	w = m.Env.PyNumber_Add(m, c, l)
	a = m.M
	if w != 0 {
		goto bj
	}
	bA = 0
	bB = l
	bC = 384
	bD = c
	goto x
bd:
	cH = m.T0[am].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if cH != 0 {
		H = cH
		c5 = v
		goto bf
	}
	cI = m.Env.PyErr_Occurred(m)
	a = m.M
	if cI == 0 {
		goto m
	}
	fk = m.G37
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	fm = Fn4684(m, cI, fl)
	a = m.M
	if fm != 0 {
		goto bk
	}
	J = 0
	K = q
	L = n
	goto l
al:
	*(*int32)(unsafe.Add(a, uint32(ba))) = cG + 1
	bb = ba
	goto am
be:
	if cD <= v {
		goto m
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(n+16+v<<2)))
	cF = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cF {
		bb = a9
		goto am
	}
	cG = cF
	ba = a9
	goto al
bk:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
bj:
	cN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cN {
		goto ao
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cO
	if cO != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ao:
	fn = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[341])))
	fo = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(fo)+76))
	if cQ == 0 {
		goto bl
	}
	fp = m.T0[cQ].(func(*base.Module, int32, int32, int32) int32)(m, e, cP, w)
	a = m.M
	cR = fp
bm:
	cS = 0
	if cS <= cR {
		goto bn
	}
	c2 = 384
	c3 = w
bo:
	c4 = 0
	ax = c2
	ay = c3
	az = c
	aA = c4
	aB = c4
	aC = cS
	goto Q
bl:
	fq = m.Env.PyObject_SetAttr(m, e, cP, w)
	a = m.M
	cR = fq
	goto bm
bn:
	cT = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cT {
		goto ap
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cU
	if cU != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ap:
	x = Fn4798(m, j, -1, 1)
	a = m.M
	if x == 0 {
		V = c
		W = 385
		goto g
	}
	fr = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[342])))
	fs = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(fs)+72))
	if cW == 0 {
		goto bp
	}
	ft = m.T0[cW].(func(*base.Module, int32, int32) int32)(m, e, cV)
	a = m.M
	y = ft
bq:
	if y != 0 {
		goto br
	}
	c2 = 385
	c3 = x
	goto bo
bp:
	fu = m.Env.PyObject_GetAttr(m, e, cV)
	a = m.M
	y = fu
	goto bq
br:
	cX = 0
	fv = m.Env.PyObject_SetItem(m, y, F, x)
	a = m.M
	if !(cX <= fv) {
		bE = cX
		bF = y
		bG = 385
		bH = c
		bI = x
		goto w
	}
	cY = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cY {
		goto aq
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cZ
	if cZ != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aq:
	c0 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c0 {
		R = c
		goto b
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c1
	if c1 != 0 {
		R = c
		goto b
	}
	dK = x
	dL = c
	goto ab
bg:
	c8 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < c8 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = c8 + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = F
	c9 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < c9 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = c9 + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = H
	fw = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if fw <= bc {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = bc + 1
	fx = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(fx+bc<<2))) = s
	an = 0
J:
	if an == 0 {
		q = H
		v = c5
		goto bc
	}
	dc = s
	goto bh
bu:
	bd = m.Env.PyList_Append(m, l, s)
	a = m.M
	da = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < da {
		an = bd
		goto J
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = db
	if db != 0 {
		an = bd
		goto J
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	an = bd
	goto J
ah:
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
	p = dz
	i = dA
	goto k
a4:
	o = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if o != 0 {
		goto bv
	}
	ar = 0
	goto i
af:
	*(*int32)(unsafe.Add(a, uint32(bh))) = dq + 1
	O = bh
	P = dp
	goto ag
bw:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dn = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dn {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = dn + 1
bx:
	bg = *(*int32)(unsafe.Add(a, uint32(d)+20))
	do = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741824 <= do {
		O = bg
		P = aq
		goto ag
	}
	bh = bg
	dp = aq
	dq = do
	goto af
ae:
	if N < 3 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	fB = m.G1
	fC = m.G38
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = m.Env.PyErr_Format(m, fD, fB+88972, b)
	a = m.M
	ar = 0
	goto i
a3:
	dk = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dk == 2 {
		goto bw
	}
	N = dk
	goto ae
by:
	bf = 0
	if N < bf {
		ar = bf
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = N
	dl = m.G1
	if N == 1 {
		goto bz
	}
	dm = 18628
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dl + dm
	fF = m.G38
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	fH = m.Env.PyErr_Format(m, fG, dl+37992, b+16)
	a = m.M
	ar = bf
	goto i
bz:
	dm = 89434
	goto bA
bv:
	dt = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dt {
		goto ar
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = du
	if du != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ar:
	fI = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(fI)+112))
	z = m.T0[bi].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if z == 0 {
		dQ = 0
		goto Y
	}
	Q = m.T0[bi].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if Q == 0 {
		dQ = 1
		goto Y
	}
	dv = 0
	fJ = m.T0[bi].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	fK = Fn4773(m, fJ, 2)
	a = m.M
	if !(dv <= fK) {
		as = dv
		at = z
		au = Q
		av = o
		goto A
	}
	dw = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dw {
		p = Q
		i = z
		goto k
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dx
	if dx != 0 {
		p = Q
		i = z
		goto k
	}
	dy = o
	dz = Q
	dA = z
	goto ah
a8:
	fN = m.Env.PyList_Append(m, c, t)
	a = m.M
	dI = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dI {
		goto as
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dJ
	if dJ != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
as:
	bl = 0
	if fN == bl {
		r = ao
		g = p
		h = i
		goto C
	}
	bn = t
	bo = p
	S = i
	bp = bl
	bq = bl
	br = bj
	goto z
aQ:
	dU = 89434
	goto aR
}
func Fn5232(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cw, fV, b, fW, bJ, bK, cx, bL, fX, fY, B, a6, fZ, f0, f1, a7 int32
	var cy, j, f2, cz, f3, cA, f4, a8, f5, f6, f7, cB, cC, f8, u, cD int32
	var f9, cE, ga, cF, gb, gc, e, az, cG, cH, cI, c, bM, gd, cJ, ge int32
	var cK, gf, gg, o, a9, cL, gh, gi, cM, cN, ba, cO, gj, cP, cQ, cR int32
	var cS, bN, k, cT, cU, p, gk, gl, cV, ak, gm, bO, cW, bP, cX, cY int32
	var bQ, gn, bR, bS, cZ, c0, gp, gq, gr, c1, c2, c3, c4, c5, d, c6 int32
	var c7, c8, c9, gs, da, gt, db, gu, gv, h, al, gw, dc, gx, gy, gz int32
	var gA, bT, dd, gB, gC, de, gD, df, dg, dh, di, C, dj, gE, gF, bU int32
	var bV, dk, dl, gG, bb, bc, bW, bd, bX, dm, i, dn, do, dp, dq, q int32
	var r, gH, gI, bY, dr, gJ, bZ, b0, ds, gK, dt, gL, b1, gM, b2, du int32
	var gN, b3, gO, gP, b4, dv, b5, dw, dx, b6, dy, dz, gQ, gR, gS, be int32
	var dA, dB, dC, dD, dE, dF, dG, dH, dI, gT, dJ, gU, dK, gV, gW, D int32
	var dL, dM, bf, gX, gY, dN, dO, aA, gZ, g0, g1, n, dP, dQ, E, dR int32
	var g2, am, dS, dT, an, bg, dU, dV, g3, g4, y, dW, dX, b7, g5, dY int32
	var g6, g7, g8, g9, ha, hb, hc, hd, he, hf, hg, bh, v, hh, hi, hj int32
	var s, dZ, d0, hk, hl, d1, hm, hn, b8, d2, d3, d4, d5, bi, d6, d7 int32
	var d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, b9, g, ho, hp, aB, aC int32
	var ei, aD, ej, ek, el, hq, hr, hs, ht, hu, em, en, eo, hv, w, ep int32
	var eq, er, hw, ca, F, aE, es, hx, et, eu, hy, hz, hA, bj, ev, ew int32
	var hB, hC, hD, hE, cb, ex, ey, hF, hG, hH, bk, ez, eA, eB, eC, eD int32
	var f, l, eE, eF, eG, eH, cc, hI, eI, hJ, hK, hL, hM, hN, hO, hP int32
	var hQ, hR, hS, hT, bl, cd, hU, hV, t, hW, eJ, G, hX, hY, hZ, eK int32
	var eL, eM, z, h0, h1, eN, h2, h3, eO, eP, eQ, eR, eS, H, eT, eU int32
	var eV, eW, h4, ce, h5, cf, eX, eY, bm, eZ, cg, ch, ci, I, aF, aG int32
	var aH, J, aI, e0, e1, bn, aJ, bo, bp, e2, e3, e4, e5, e6, e7, ao int32
	var e8, e9, h6, bq, h7, h8, h9, fa, K, ia, cj, ib, ck, fb, fc, br int32
	var ap, aq, fd, cl, fe, ff, ar, fg, fh, fi, fj, fk, fl, fm, fn, L int32
	var N, O, P, Q, R, S, as, at, au, av, aw, ax, ay, fo, fp, aK int32
	var aL, aM, aN, aO, aP, T, fq, fr, fs, ft, cm, U, aQ, aR, aS, aT int32
	var aU, aV, aW, aX, fu, fv, cn, co, cp, cq, cr, cs, ct, cu, bs, bt int32
	var bu, bv, bw, bx, by, bz, fw, fx, bA, bB, bC, bD, bE, bF, bG, V int32
	var W, fy, fz, fA, fB, aY, aZ, a0, a1, a2, bH, a3, fC, cv, fD, fE int32
	var fF, fG, fH, X, Y, Z, aa, ab, ac, ad, fI, fJ, ae, af, ag, ah int32
	var ai, aj, fK, fL, fM, fN, fO, fP, fQ, fR, x, A, bI, fS, fT, fU int32
	var a4, a5 int32
	var ic int64
	_, _, _, _, _, _, _ = f1, f7, gz, hv, hA, hE, hV
	cw = 0
	fV = m.G0
	b = fV - 192
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cw
	fW = m.G1
	ic = *(*int64)(unsafe.Add(a, uint32(fW)+uint32(_consts[343])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ic
	if l3 == cw {
		goto K
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bJ < 0 {
		goto d
	}
	if bJ == 0 {
		goto K
	}
	switch l2 {
	case 0:
		goto L
	case 1:
		goto aw
	default:
	}
ax:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	a8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a8 + 74669
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a8 + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a8 + 89434
	f5 = m.G13
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	f7 = m.Env.PyErr_Format(m, f6, a8+88888, b+80)
	a = m.M
d:
	fU = m.G1
	Fn5179(m, fU+74373, 31, fU+2553)
	a = m.M
	a4 = b
	a5 = 0
g:
	m.G0 = a4 + 192
	return a5
M:
	if u != 0 {
		goto ay
	}
	cD = m.G1
	Fn5179(m, cD+74373, 32, cD+2553)
	a = m.M
	x = b
	A = 0
h:
	bI = *(*int32)(unsafe.Add(a, uint32(x)+140))
	if bI == 0 {
		a4 = x
		a5 = A
		goto g
	}
	fS = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < fS {
		a4 = x
		a5 = A
		goto g
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = fT
	if fT != 0 {
		a4 = x
		a5 = A
		goto g
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
	a4 = x
	a5 = A
	goto g
az:
	f8 = m.Env.PyObject_GetAttr(m, j, cz)
	a = m.M
	u = f8
	goto M
aA:
	if B == 0 {
		goto d
	}
	cB = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cB {
		goto d
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cC
	if cC != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto d
o:
	f2 = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[344])))
	f3 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(f3)+72))
	if cA == 0 {
		goto az
	}
	f4 = m.T0[cA].(func(*base.Module, int32, int32) int32)(m, j, cz)
	a = m.M
	u = f4
	goto M
K:
	if l2 != 1 {
		goto ax
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cy = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < cy {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = cy + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a7
	j = a7
	goto o
L:
	bL = 0
	fX = m.G1
	fY = Fn5226(m, l3, l1+l2<<2, b+144, bL, b+140, l2, bJ, fX+74669, bL)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if fY < bL {
		goto aA
	}
	if l2 != 0 {
		j = B
		goto o
	}
	if B != 0 {
		j = B
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b+128))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 1
	a6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a6 + 74669
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a6 + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a6 + 89434
	fZ = m.G13
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f1 = m.Env.PyErr_Format(m, f0, a6+88888, b+112)
	a = m.M
	goto d
aw:
	bK = *(*int32)(unsafe.Add(a, uint32(l1)))
	cx = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < cx {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = cx + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bK
	goto L
ay:
	f9 = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[345])))
	ga = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(ga)+72))
	if cF == 0 {
		goto aD
	}
	gb = m.T0[cF].(func(*base.Module, int32, int32) int32)(m, u, cE)
	a = m.M
	e = gb
aE:
	if e != 0 {
		goto aF
	}
	az = 0
	as = az
	at = u
	au = 32
	av = az
	aw = az
	ax = az
	ay = az
p:
	fo = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fo {
		aK = as
		aL = au
		aM = av
		aN = aw
		aO = ax
		aP = ay
		goto q
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fp
	if fp != 0 {
		aK = as
		aL = au
		aM = av
		aN = aw
		aO = ax
		aP = ay
		goto q
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	aK = as
	aL = au
	aM = av
	aN = aw
	aO = ax
	aP = ay
q:
	T = 0
	if aK == T {
		cn = T
		co = T
		cp = T
		cq = aL
		cr = aM
		cs = aN
		ct = aO
		cu = aP
		goto aG
	}
	U = aK
	aQ = T
	aR = T
	aS = T
	aT = aL
	aU = aM
	aV = aN
	aW = aO
	aX = aP
i:
	fu = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fu {
		goto N
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fv
	if fv != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
N:
	cn = aR
	co = aQ
	cp = aS
	cq = aT
	cr = aU
	cs = aV
	ct = aW
	cu = aX
aG:
	if ct == 0 {
		bA = cn
		bB = co
		bC = b
		bD = cp
		bE = e
		bF = cq
		bG = cr
		V = cs
		W = cu
		goto r
	}
	bs = cn
	bt = co
	bu = cp
	bv = cq
	bw = cr
	bx = cs
	by = ct
	bz = cu
aH:
	fw = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < fw {
		bA = bs
		bB = bt
		bC = b
		bD = bu
		bE = e
		bF = bv
		bG = bw
		V = bx
		W = bz
		goto r
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = fx
	if fx != 0 {
		bA = bs
		bB = bt
		bC = b
		bD = bu
		bE = e
		bF = bv
		bG = bw
		V = bx
		W = bz
		goto r
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
	bA = bs
	bB = bt
	bC = b
	bD = bu
	bE = e
	bF = bv
	bG = bw
	V = bx
	W = bz
r:
	if W == 0 {
		goto s
	}
	fy = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fy {
		goto s
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fz
	if fz != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
s:
	if V == 0 {
		goto t
	}
	fA = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fA {
		goto t
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fB
	if fB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
t:
	aY = bA
	aZ = bB
	a0 = bC
	a1 = bD
	a2 = bE
	bH = bF
	a3 = bG
u:
	fC = m.G1
	Fn5179(m, fC+74373, bH, fC+2553)
	a = m.M
	cv = 0
	if a2 == cv {
		ae = aY
		af = aZ
		ag = a0
		ah = a1
		ai = cv
		aj = a3
		goto v
	}
	X = aY
	Y = aZ
	Z = a0
	aa = a1
	ab = cv
	ac = a2
	ad = a3
j:
	fI = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fI {
		ae = X
		af = Y
		ag = Z
		ah = aa
		ai = ab
		aj = ad
		goto v
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fJ
	if fJ != 0 {
		ae = X
		af = Y
		ag = Z
		ah = aa
		ai = ab
		aj = ad
		goto v
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	ae = X
	af = Y
	ag = Z
	ah = aa
	ai = ab
	aj = ad
v:
	if aj == 0 {
		goto w
	}
	fK = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fK {
		goto w
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fL
	if fL != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
w:
	if ae == 0 {
		goto x
	}
	fM = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fM {
		goto x
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fN
	if fN != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
x:
	if ah == 0 {
		goto y
	}
	fO = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fO {
		goto y
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fP
	if fP != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
y:
	if af == 0 {
		x = ag
		A = ai
		goto h
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fQ {
		x = ag
		A = ai
		goto h
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fR
	if fR != 0 {
		x = ag
		A = ai
		goto h
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	x = ag
	A = ai
	goto h
aD:
	gc = m.Env.PyObject_GetAttr(m, u, cE)
	a = m.M
	e = gc
	goto aE
O:
	fH = m.G1
	Fn5179(m, fH+74373, fE, fH+2553)
	a = m.M
	X = fD
	Y = fF
	Z = b
	aa = fG
	ab = cI
	ac = e
	ad = c
	goto j
P:
	cm = 0
	U = c
	aQ = fq
	aR = cm
	aS = cm
	aT = 33
	aU = cm
	aV = fr
	aW = fs
	aX = ft
	goto i
aF:
	cG = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cG {
		goto Q
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cH
	if cH != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
Q:
	cI = 0
	c = m.Env.PyList_New(m, cI)
	a = m.M
	if c == 0 {
		bM = 0
		fD = bM
		fE = 33
		fF = bM
		fG = bM
		goto O
	}
	gd = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[346])))
	ge = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(ge)+72))
	if cK == 0 {
		goto aI
	}
	gf = m.T0[cK].(func(*base.Module, int32, int32) int32)(m, j, cJ)
	a = m.M
	o = gf
aJ:
	if o != 0 {
		goto aK
	}
	a9 = 0
	fq = a9
	fr = a9
	fs = a9
	ft = a9
	goto P
aI:
	gg = m.Env.PyObject_GetAttr(m, j, cJ)
	a = m.M
	o = gg
	goto aJ
aK:
	cL = *(*int32)(unsafe.Add(a, uint32(o)+4))
	gh = m.G20
	if cL == gh {
		goto aL
	}
	gi = m.G21
	if cL != gi {
		goto aM
	}
aL:
	cM = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cM {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = cM + 1
aN:
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cN
	bN = cN
	k = o
aO:
	cT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cT {
		goto R
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cU
	if cU != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
R:
	p = 0
aP:
	if bN != 0 {
		goto aQ
	}
	gk = *(*int32)(unsafe.Add(a, uint32(k)+4))
	gl = m.G20
	cV = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if gk != gl {
		goto aR
	}
	if cV <= ak {
		goto k
	}
	gm = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(gm+ak<<2)))
	cW = *(*int32)(unsafe.Add(a, uint32(bO)))
	if cW < 1073741824 {
		cY = cW
		bQ = bO
		goto S
	}
	bR = ak
	bS = bO
T:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bR + 1
	ao = bS
aS:
	if p == 0 {
		goto z
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < e8 {
		goto z
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = e9
	if e9 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
z:
	h6 = m.G1
	bq = m.Env.PyObject_Repr(m, ao)
	a = m.M
	if bq != 0 {
		goto aT
	}
	ap = 0
	aq = ao
A:
	fd = *(*int32)(unsafe.Add(a, uint32(aq)))
	if fd <= 1073741823 {
		goto aU
	}
	cl = 0
	L = c
	N = ap
	O = 33
	P = cl
	Q = cl
	R = k
	S = cl
e:
	if N == 0 {
		aK = L
		aL = O
		aM = P
		aN = Q
		aO = R
		aP = S
		goto q
	}
	as = L
	at = N
	au = O
	av = P
	aw = Q
	ax = R
	ay = S
	goto p
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = -1
	ba = m.Env.PyObject_GetIter(m, o)
	a = m.M
	if ba != 0 {
		goto aV
	}
	cO = 0
	cQ = 33
	cR = cO
	cS = cO
aW:
	as = c
	at = o
	au = cQ
	av = 0
	aw = cR
	ax = cS
	ay = 0
	goto p
aV:
	gj = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(gj)+112))
	if cP != 0 {
		bN = cP
		k = ba
		goto aO
	}
	cQ = 33
	cR = 0
	cS = ba
	goto aW
U:
	m.Env.X_Py_Dealloc(m, fj)
	a = m.M
	L = fh
	N = fg
	O = fk
	P = fi
	Q = fn
	R = fl
	S = fm
	goto e
aX:
	ap = K
	aq = ao
	goto A
aY:
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = c9
	gs = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[347])))
	gt = *(*int32)(unsafe.Add(a, uint32(j)+4))
	db = *(*int32)(unsafe.Add(a, uint32(gt)+72))
	if db == c9 {
		goto aZ
	}
	gu = m.T0[db].(func(*base.Module, int32, int32) int32)(m, j, da)
	a = m.M
	h = gu
a0:
	if h != 0 {
		goto a1
	}
	al = 0
	U = d
	aQ = al
	aR = al
	aS = al
	aT = 34
	aU = c
	aV = al
	aW = al
	aX = al
	goto i
a2:
	c7 = 0
	if p != 0 {
		ap = c7
		aq = p
		goto A
	}
	c8 = 0
	fq = c7
	fr = c8
	fs = k
	ft = c8
	goto P
k:
	c1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c1 {
		goto V
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c2
	if c2 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
V:
	if p == 0 {
		goto B
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c3 {
		goto B
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c4
	if c4 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
B:
	c5 = 0
	d = m.Env.PyList_New(m, c5)
	a = m.M
	if d != 0 {
		goto aY
	}
	c6 = 0
	aY = c5
	aZ = c6
	a0 = b
	a1 = c6
	a2 = e
	bH = 34
	a3 = c
	goto u
aQ:
	cZ = m.T0[bN].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if cZ != 0 {
		ao = cZ
		goto aS
	}
	c0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c0 == 0 {
		goto k
	}
	gp = m.G37
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	gr = Fn5233(m, c0, gq)
	a = m.M
	if gr == 0 {
		goto a2
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
S:
	*(*int32)(unsafe.Add(a, uint32(bQ))) = cY + 1
	gn = *(*int32)(unsafe.Add(a, uint32(b)+184))
	bR = gn
	bS = bQ
	goto T
aR:
	if cV <= ak {
		goto k
	}
	bP = *(*int32)(unsafe.Add(a, uint32(k+16+ak<<2)))
	cX = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < cX {
		bR = ak
		bS = bP
		goto T
	}
	cY = cX
	bQ = bP
	goto S
aZ:
	gv = m.Env.PyObject_GetAttr(m, j, da)
	a = m.M
	h = gv
	goto a0
a1:
	gw = m.G5
	if h == gw {
		dc = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = dc + 13808
		gx = m.G4
		gy = *(*int32)(unsafe.Add(a, uint32(gx)))
		gz = m.Env.PyErr_Format(m, gy, dc+89139, b)
		a = m.M
		gA = m.G5
		bT = 0
		as = d
		at = gA
		au = 34
		av = c
		aw = bT
		ax = bT
		ay = bT
		goto p
	}
	dd = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gB = m.G9
	gC = m.G1
	if dd == gB {
		goto a3
	}
	de = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[348])))
	gD = m.G22
	if dd != gD {
		goto a4
	}
a3:
	df = m.Env.PyDict_Size(m, h)
	a = m.M
	dg = *(*int32)(unsafe.Add(a, uint32(h)))
	if dg <= 1073741823 {
		goto a5
	}
	bW = 1
	bd = h
	bX = df
W:
	if bd != 0 {
		dm = bW
		i = bd
		dn = bX
		goto X
	}
	e5 = 34
	e6 = 0
a6:
	e7 = 0
	L = d
	N = h
	O = e5
	P = c
	Q = e7
	R = e7
	S = e6
	goto e
X:
	do = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < do {
		goto Y
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dp
	if dp != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Y:
	dq = 0
	q = dq
	r = dq
a7:
	if dm == 0 {
		goto a8
	}
	gH = m.Env.PyDict_Size(m, i)
	a = m.M
	if dn != gH {
		goto a9
	}
	gI = m.Env.PyDict_Next(m, i, b+184, b+144, b+188)
	a = m.M
	if gI == 0 {
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(b)+144))
	dr = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < dr {
		bZ = bY
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = dr + 1
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+144))
	bZ = gJ
ba:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	ds = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < ds {
		f = bZ
		l = b0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = ds + 1
	gK = *(*int32)(unsafe.Add(a, uint32(b)+188))
	f = bZ
	l = gK
b:
	if q == 0 {
		goto C
	}
	eE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eE {
		goto C
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eF
	if eF != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
C:
	if r == 0 {
		goto D
	}
	eG = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eG {
		goto D
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eH
	if eH != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
D:
	cc = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hI = m.G10
	if cc != hI {
		goto bb
	}
	eI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eI {
		t = f
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = eI + 1
	t = f
Z:
	hW = m.G1
	eJ = 0
	G = m.Env.PyObject_Repr(m, l)
	a = m.M
	if G == eJ {
		goto aa
	}
	hX = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[349])))
	hY = *(*int32)(unsafe.Add(a, uint32(G)+4))
	hZ = m.G10
	if hY != hZ {
		goto bc
	}
	z = G
bd:
	h0 = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[350])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = h1
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = t
	eN = *(*int32)(unsafe.Add(a, uint32(t)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = z
	h2 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	h3 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	eO = *(*int32)(unsafe.Add(a, uint32(z)+16))
	eP = 25
	eQ = 31
	eR = 2
	eS = 7
	H = Fn5234(m, b+172, 3, h2+h3+1, eO<<(uint(eP)%32)>>(uint(eQ)%32)+int32(uint32(eO)>>(uint(eR)%32))&eS|(eN<<(uint(eP)%32)>>(uint(eQ)%32)+int32(uint32(eN)>>(uint(eR)%32))&eS))
	a = m.M
	if H != 0 {
		goto be
	}
	aF = t
	aG = l
	aH = z
	J = f
	aI = 0
l:
	e0 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < e0 {
		goto ab
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = e1
	if e1 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ab:
	bn = aF
	aJ = aG
	bo = aH
	bp = aI
bf:
	if aJ == 0 {
		goto ac
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < e2 {
		goto ac
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = e3
	e4 = 34
	if e3 == 0 {
		fg = bn
		fh = d
		fi = c
		fj = aJ
		fk = e4
		fl = i
		fm = bo
		fn = bp
		goto U
	}
	L = d
	N = bn
	O = e4
	P = c
	Q = bp
	R = i
	S = bo
	goto e
ad:
	dm = 0
	i = C
	dn = 0
	goto X
a4:
	if de == 0 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = h
	di = 0
	C = m.Env.PyObject_VectorcallMethod(m, de, b+144, int32(-2147483647), di)
	a = m.M
	if C != 0 {
		goto bh
	}
	e5 = 34
	e6 = di
	goto a6
a5:
	dh = 1
	*(*int32)(unsafe.Add(a, uint32(h))) = dg + dh
	bW = dh
	bd = h
	bX = df
	goto W
m:
	bW = 0
	bd = bb
	bX = bc
	goto W
bg:
	gG = m.Env.PyObject_GetIter(m, h)
	a = m.M
	bb = gG
	bc = 0
	goto m
bh:
	dj = *(*int32)(unsafe.Add(a, uint32(C)+4))
	gE = m.G21
	if dj == gE {
		goto ad
	}
	gF = m.G20
	if dj == gF {
		goto ad
	}
	bU = m.Env.PyObject_GetIter(m, C)
	a = m.M
	bV = 0
	dk = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dk {
		bb = bU
		bc = bV
		goto m
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dl
	if dl != 0 {
		bb = bU
		bc = bV
		goto m
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	bb = bU
	bc = bV
	goto m
c:
	I = 0
	if q == I {
		bn = I
		aJ = r
		bo = I
		bp = I
		goto bf
	}
	aF = I
	aG = r
	aH = I
	J = q
	aI = I
	goto l
E:
	Fn5163(m, w)
	a = m.M
	Fn5163(m, ch)
	a = m.M
	Fn5163(m, ci)
	a = m.M
	Fn5163(m, cg)
	a = m.M
	goto c
ae:
	cg = 0
	ch = F
	ci = aE
	goto E
aa:
	aF = t
	aG = l
	aH = eJ
	J = f
	aI = 0
	goto l
bi:
	eZ = 0
	aF = eZ
	aG = l
	aH = eZ
	J = f
	aI = H
	goto l
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 2
	hU = m.G1
	hV = m.Env.PyErr_Format(m, em, hU+88972, b+64)
	a = m.M
	goto c
n:
	ho = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(ho)+87)))
	if hp&4 == 0 {
		goto bk
	}
	aB = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if aB != 2 {
		goto bl
	}
	aC = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ei = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ei {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = ei + 1
bm:
	aD = *(*int32)(unsafe.Add(a, uint32(g)+20))
	ej = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ej {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = ej + 1
bn:
	ek = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ek {
		f = aC
		l = aD
		goto b
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = el
	if el != 0 {
		f = aC
		l = aD
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	f = aC
	l = aD
	goto b
F:
	dP = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dP {
		goto af
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dQ
	if dQ != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
af:
	E = m.Env.PyList_New(m, int32(1))
	a = m.M
	if E != 0 {
		goto bo
	}
	aY = d
	aZ = dL
	a0 = b
	a1 = n
	a2 = e
	bH = 36
	a3 = c
	goto u
a9:
	gZ = m.G1
	g0 = m.G6
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	m.Env.PyErr_SetString(m, g1, gZ+33398)
	a = m.M
	goto c
a:
	dD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dD {
		goto ag
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dE
	if dE != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ag:
	if q == 0 {
		goto G
	}
	dF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dF {
		goto G
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dG
	if dG != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
G:
	if r == 0 {
		goto H
	}
	dH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dH {
		goto H
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dI
	if dI != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
H:
	gT = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[351])))
	gU = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(gU)+72))
	if dK == 0 {
		goto bp
	}
	gV = m.T0[dK].(func(*base.Module, int32, int32) int32)(m, j, dJ)
	a = m.M
	D = gV
bq:
	dL = 0
	if D != 0 {
		goto br
	}
	aY = d
	aZ = dL
	a0 = b
	a1 = 0
	a2 = e
	bH = 35
	a3 = c
	goto u
a8:
	dt = *(*int32)(unsafe.Add(a, uint32(i)+4))
	gL = m.G21
	if dt != gL {
		goto bs
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	gM = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if gM <= b1 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = b1 + 1
	b2 = *(*int32)(unsafe.Add(a, uint32(i+16+b1<<2)))
	du = *(*int32)(unsafe.Add(a, uint32(b2)))
	if du < 1073741824 {
		b5 = b2
		dw = du
		goto ah
	}
	g = b2
	goto n
bt:
	dx = m.Env.PyIter_Next(m, i)
	a = m.M
	if dx != 0 {
		g = dx
		goto n
	}
	b6 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dy = *(*int32)(unsafe.Add(a, uint32(b6)+88))
	if dy == 0 {
		goto a
	}
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+4))
	if dz == 0 {
		goto a
	}
	gQ = m.G37
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	gS = Fn5233(m, dz, gR)
	a = m.M
	if gS == 0 {
		goto c
	}
	be = *(*int32)(unsafe.Add(a, uint32(b6)+88))
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(b6)+88)) = dA
	if be == dA {
		goto a
	}
	dB = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < dB {
		goto a
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = dC
	if dC != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	goto a
ah:
	*(*int32)(unsafe.Add(a, uint32(b5))) = dw + 1
	g = b5
	goto n
bs:
	gN = m.G20
	if dt != gN {
		goto bt
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	gO = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if gO <= b3 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = b3 + 1
	gP = *(*int32)(unsafe.Add(a, uint32(i)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(gP+b3<<2)))
	dv = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741824 <= dv {
		g = b4
		goto n
	}
	b5 = b4
	dw = dv
	goto ah
bp:
	gW = m.Env.PyObject_GetAttr(m, j, dJ)
	a = m.M
	D = gW
	goto bq
br:
	dM = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[352])))
	gX = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[345])))
	gY = m.Env.PyObject_GetOptionalAttr(m, D, gX, b+144)
	a = m.M
	if gY != 0 {
		goto bu
	}
	dN = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < dN {
		n = bf
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = dN + 1
	n = bf
	goto F
bu:
	dO = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if dO != 0 {
		n = dO
		goto F
	}
	aA = 0
	U = D
	aQ = aA
	aR = d
	aS = aA
	aT = 35
	aU = c
	aV = aA
	aW = aA
	aX = aA
	goto i
bo:
	dR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dR {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = dR + 1
bv:
	g2 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*int32)(unsafe.Add(a, uint32(g2))) = n
	am = m.Env.PyNumber_Add(m, E, c)
	a = m.M
	if am == 0 {
		eh = E
		goto ai
	}
	dS = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dS {
		goto aj
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dT
	if dT != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aj:
	an = m.Env.PyNumber_Add(m, am, d)
	a = m.M
	if an != 0 {
		goto bw
	}
	bg = 0
	d7 = am
	d8 = bg
	d9 = 36
	ea = bg
	eb = bg
	ec = bg
bx:
	U = d7
	aQ = d8
	aR = d
	aS = n
	aT = d9
	aU = c
	aV = ea
	aW = eb
	aX = ec
	goto i
ai:
	b9 = 0
	bs = d
	bt = b9
	bu = n
	bv = 36
	bw = c
	bx = b9
	by = eh
	bz = b9
	goto aH
by:
	ed = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ed {
		goto ak
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ee
	if ee != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ak:
	ef = *(*int32)(unsafe.Add(a, uint32(s)))
	if ef <= 1073741823 {
		goto bz
	}
	X = d
	Y = y
	Z = b
	aa = n
	ab = bi
	ac = e
	ad = c
	goto j
bw:
	dU = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dU {
		goto al
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dV
	if dV != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
al:
	g3 = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[353])))
	y = m.Env.PyUnicode_Join(m, g4, an)
	a = m.M
	if y == 0 {
		eh = an
		goto ai
	}
	dW = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dW {
		goto am
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dX
	if dX != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
am:
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g5 = m.G10
	if b7 != g5 {
		goto bA
	}
	dY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dY {
		v = e
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dY + 1
	v = e
an:
	hh = m.G5
	if y != hh {
		s = y
		goto bB
	}
	hi = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[354])))
	s = hj
bB:
	dZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dZ {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = dZ + 1
bC:
	d0 = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = hk
	hl = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[356])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = hl
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = v
	d1 = *(*int32)(unsafe.Add(a, uint32(v)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = s
	hm = *(*int32)(unsafe.Add(a, uint32(v)+8))
	hn = *(*int32)(unsafe.Add(a, uint32(s)+8))
	b8 = 2
	d2 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	d3 = 25
	d4 = 31
	d5 = 7
	bi = Fn5234(m, b+144, 4, hm+hn+b8, d2<<(uint(d3)%32)>>(uint(d4)%32)+int32(uint32(d2)>>(uint(b8)%32))&d5|(d1<<(uint(d3)%32)>>(uint(d4)%32)+int32(uint32(d1)>>(uint(b8)%32))&d5))
	a = m.M
	if bi != 0 {
		goto by
	}
	d6 = 0
	d7 = v
	d8 = y
	d9 = 37
	ea = d6
	eb = s
	ec = d6
	goto bx
bA:
	g6 = m.G26
	if b7 != g6 {
		goto bD
	}
	g7 = m.G26
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)+44))
	g9 = m.T0[g8].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	bh = g9
ao:
	if bh != 0 {
		v = bh
		goto an
	}
	fD = d
	fE = 37
	fF = y
	fG = n
	goto O
bD:
	ha = m.G27
	if b7 == ha {
		hb = m.G27
		hc = *(*int32)(unsafe.Add(a, uint32(hb)+44))
		hd = m.T0[hc].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		bh = hd
		goto ao
	}
	he = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[349])))
	hg = m.Env.PyObject_Format(m, e, hf)
	a = m.M
	bh = hg
	goto ao
bz:
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eg
	if eg != 0 {
		X = d
		Y = y
		Z = b
		aa = n
		ab = bi
		ac = e
		ad = c
		goto j
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	X = d
	Y = y
	Z = b
	aa = n
	ab = bi
	ac = e
	ad = c
	goto j
bk:
	w = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if w != 0 {
		goto bE
	}
	ep = 0
	cg = g
	ch = ep
	ci = ep
	goto E
bl:
	if aB < 0 {
		goto c
	}
	hq = m.G5
	if g == hq {
		hr = m.G1
		hs = m.G13
		ht = *(*int32)(unsafe.Add(a, uint32(hs)))
		m.Env.PyErr_SetString(m, ht, hr+51979)
		a = m.M
		goto c
	}
	hu = m.G38
	em = *(*int32)(unsafe.Add(a, uint32(hu)))
	if 1 < uint32(aB) {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aB
	en = m.G1
	if aB == 1 {
		goto bF
	}
	eo = 18628
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = en + eo
	hv = m.Env.PyErr_Format(m, em, en+37992, b+48)
	a = m.M
	goto c
bF:
	eo = 89434
	goto bG
bE:
	eq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eq {
		goto ap
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = er
	if er != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ap:
	hw = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(hw)+112))
	F = m.T0[ca].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if F != 0 {
		goto bH
	}
	es = 0
bI:
	hx = Fn5235(m)
	a = m.M
	if hx != 0 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = es
	et = m.G1
	if F != 0 {
		goto bK
	}
	eu = 18628
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = et + eu
	hy = m.G38
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	hA = m.Env.PyErr_Format(m, hz, et+37992, b+16)
	a = m.M
bJ:
	cg = 0
	ch = F
	ci = 0
	goto E
bM:
	bj = m.T0[ca].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if bj == 0 {
		goto bN
	}
	ev = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < ev {
		goto aq
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = ew
	if ew != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	hB = m.G1
	hC = m.G38
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	hE = m.Env.PyErr_Format(m, hD, hB+88972, b+32)
	a = m.M
	goto ae
bH:
	aE = m.T0[ca].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if aE != 0 {
		goto bM
	}
	es = 1
	goto bI
bK:
	eu = 89434
	goto bL
bN:
	cb = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ex = *(*int32)(unsafe.Add(a, uint32(cb)+88))
	if ex == 0 {
		goto f
	}
	ey = *(*int32)(unsafe.Add(a, uint32(ex)+4))
	if ey == 0 {
		goto f
	}
	hF = m.G37
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	hH = Fn5233(m, ey, hG)
	a = m.M
	if hH == 0 {
		goto ae
	}
	bk = *(*int32)(unsafe.Add(a, uint32(cb)+88))
	ez = 0
	*(*int32)(unsafe.Add(a, uint32(cb)+88)) = ez
	if bk == ez {
		goto f
	}
	eA = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < eA {
		goto f
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = eB
	if eB != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
f:
	eC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eC {
		f = F
		l = aE
		goto b
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eD
	if eD != 0 {
		f = F
		l = aE
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	f = F
	l = aE
	goto b
bb:
	hJ = m.G26
	if cc != hJ {
		goto bO
	}
	hK = m.G26
	hL = *(*int32)(unsafe.Add(a, uint32(hK)+44))
	hM = m.T0[hL].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	bl = hM
ar:
	if bl != 0 {
		t = bl
		goto Z
	}
	cd = 0
	aF = cd
	aG = l
	aH = cd
	J = f
	aI = cd
	goto l
bO:
	hN = m.G27
	if cc == hN {
		hO = m.G27
		hP = *(*int32)(unsafe.Add(a, uint32(hO)+44))
		hQ = m.T0[hP].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		bl = hQ
		goto ar
	}
	hR = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[349])))
	hT = m.Env.PyObject_Format(m, f, hS)
	a = m.M
	bl = hT
	goto ar
bc:
	eK = m.Env.PyObject_Format(m, G, hX)
	a = m.M
	eL = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eL {
		goto as
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eM
	if eM != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
as:
	if eK == 0 {
		goto aa
	}
	z = eK
	goto bd
be:
	eT = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eT {
		goto at
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eU
	if eU != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
at:
	eV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eV {
		goto au
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eW
	if eW != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
au:
	h4 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ce = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if h4 <= ce {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ce + 1
	h5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(h5+ce<<2))) = H
	bm = 0
I:
	if bm == 0 {
		q = f
		r = l
		goto a7
	}
	goto bi
bP:
	cf = m.Env.PyList_Append(m, d, H)
	a = m.M
	eX = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eX {
		bm = cf
		goto I
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eY
	if eY != 0 {
		bm = cf
		goto I
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	bm = cf
	goto I
ac:
	L = d
	N = bn
	O = 34
	P = c
	Q = bp
	R = i
	S = bo
	goto e
aT:
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[349])))
	h8 = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	h9 = m.G10
	if h8 == h9 {
		K = bq
		goto av
	}
	fa = Fn5236(m, bq, h7)
	a = m.M
	if fa != 0 {
		K = fa
		goto av
	}
	ap = 0
	aq = ao
	goto A
av:
	ia = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ia <= cj {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cj + 1
	ib = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(ib+cj<<2))) = K
	br = 0
J:
	if br == 0 {
		p = ao
		goto aP
	}
	goto aX
bQ:
	ck = m.Env.PyList_Append(m, c, K)
	a = m.M
	fb = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fb {
		br = ck
		goto J
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fc
	if fc != 0 {
		br = ck
		goto J
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	br = ck
	goto J
aU:
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = fe
	ff = 33
	ar = 0
	if fe != 0 {
		L = c
		N = ap
		O = ff
		P = ar
		Q = ar
		R = k
		S = ar
		goto e
	}
	fg = ap
	fh = c
	fi = ar
	fj = aq
	fk = ff
	fl = k
	fm = ar
	fn = ar
	goto U
}
func Fn7453(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e7, b, bZ, e8, bF, bG, b0, bH, b1, e9, fa, b2, fb, b3, fc, b4 int32
	var bI, fd, bb, fe, ff, fg, bc, b5, b6, bd, b7, bJ, bK, b8, fh, b9 int32
	var fi, ca, Y, aB, cb, fj, fk, be, E, aC, fl, cc, cd, ce, fm, fn int32
	var fo, bf, cf, cg, ch, fp, ci, fq, cj, fr, p, bL, fs, ft, e, G int32
	var fu, bM, ck, fv, fw, r, cl, cm, fx, fy, fz, cn, aF, T, fA, fB int32
	var d, co, cp, cq, cr, U, cs, ct, fC, fD, fE, cu, aG, V, fF, fG int32
	var f, cv, cw, cx, cy, Z, cz, cA, fH, fI, cB, g, cC, cD, aH, aI int32
	var cE, cF, k, i, l, cG, cH, W, C, cI, cJ, fJ, fK, c, cK, cL int32
	var cM, cN, fL, fM, fN, fO, cO, cP, cQ, fP, fQ, h, cR, cS, cT, cU int32
	var fR, fS, fT, fU, cV, cW, cX, fV, cY, fW, cZ, fX, fY, H, fZ, c0 int32
	var f0, c1, bN, f1, f2, c2, f3, f4, f5, f6, bO, c3, n, c4, c5, c6 int32
	var f7, f8, c7, c8, bg, c9, f9, da, bP, db, dc, aJ, ga, gb, gc, gd int32
	var dd, de, df, ge, gf, gg, bh, dg, bQ, dh, bR, di, dj, aK, aL, dk int32
	var dl, s, dm, dn, gh, bS, X, aM, gi, gj, do, dp, dq, dr, ds, D int32
	var F, dt, du, dv, dw, dx, gk, gl, j, dy, dz, dA, dB, dC, gm, gn int32
	var gp, gq, dD, dE, gr, gs, o, dF, dG, dH, dI, gt, gu, gv, gw, dJ int32
	var dK, dL, dM, gx, gy, aD, dN, dO, gz, gA, gB, dP, dQ, dR, dS, dT int32
	var dU, dV, gC, gD, bi, dW, dX, dY, dZ, q, aE, gE, bT, aa, gF, d0 int32
	var bU, d1, bV, d2, gG, ab, ac, ad, d3, gH, bW, gI, aN, d4, d5, gJ int32
	var gK, gL, d6, ae, d7, d8, d9, ea, gM, gN, gO, gP, eb, ec, ed, gQ int32
	var bX, bj, ee, bk, ef, eg, eh, ei, ej, ek, bl, bm, gR, gS, gT, bn int32
	var el, em, en, bo, gU, eo, ep, eq, er, es, et, eu, gV, ev, ew, gW int32
	var gX, gY, bY, I, J, K, L, N, O, P, Q, R, S, ex, ey, bp int32
	var bq, br, aO, ez, eA, eB, bs, bt, bu, bv, bw, bx, by, bz, bA, bB int32
	var eC, eD, af, ag, ah, ai, aj, ak, al, am, an, eE, eF, t, u, v int32
	var w, x, y, z, A, B, aP, aQ, aR, aS, aT, aU, aV, aW, aX, ao int32
	var ap, aq, ar, as, at, au, av, aw, ax, ay, az, eG, aY, aZ, bC, aA int32
	var a0, a1, a2, a3, a4, a5, a6, a7, a8, eH, eI, eJ, eK, eL, eM, eN int32
	var eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, bD int32
	var e3, e4, bE, e5, e6, a9, ba int32
	var gZ int64
	_, _, _, _, _, _ = fg, fl, fo, gd, gg, gY
	e7 = m.G0
	b = e7 - 144
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
	bZ = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[357])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = e8
	gZ = *(*int64)(unsafe.Add(a, uint32(bZ)+uint32(_consts[358])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gZ
	if l3 == 0 {
		goto M
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bF < 0 {
		goto l
	}
	if bF == 0 {
		goto M
	}
	switch l2 {
	case 0:
		goto N
	case 1:
		goto O
	case 2:
		goto aD
	default:
	}
aE:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	aC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aC + 39077
	fl = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aF
	}
	cc = aC + 4318
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cc
	if l2 < 1 {
		goto aH
	}
	cd = 2
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cd
	if l2 < 1 {
		goto aJ
	}
	ce = aC + 18628
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ce
	fm = m.G13
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	fo = m.Env.PyErr_Format(m, fn, aC+88888, b)
	a = m.M
d:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bf == 0 {
		goto m
	}
	cf = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < cf {
		goto m
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = cg
	if cg != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
m:
	ch = m.G1
	Fn7350(m, ch+39067, 428, ch+2462)
	a = m.M
	a9 = b
	ba = 0
e:
	m.G0 = a9 + 144
	return ba
P:
	if a0 == 0 {
		goto n
	}
	eH = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < eH {
		goto n
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = eI
	if eI != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
n:
	if a8 == 0 {
		goto o
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < eJ {
		goto o
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = eK
	if eK != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
o:
	if a1 == 0 {
		goto p
	}
	eL = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < eL {
		goto p
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = eM
	if eM != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
p:
	if a7 == 0 {
		goto q
	}
	eN = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < eN {
		goto q
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = eO
	if eO != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
q:
	if a6 == 0 {
		goto r
	}
	eP = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < eP {
		goto r
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = eQ
	if eQ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
r:
	if aY == 0 {
		goto s
	}
	eR = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < eR {
		goto s
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = eS
	if eS != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
s:
	if aZ == 0 {
		goto t
	}
	eT = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < eT {
		goto t
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eU
	if eU != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
t:
	if a5 == 0 {
		goto u
	}
	eV = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < eV {
		goto u
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = eW
	if eW != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
u:
	if a4 == 0 {
		goto v
	}
	eX = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < eX {
		goto v
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = eY
	if eY != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
v:
	if a3 == 0 {
		goto w
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < eZ {
		goto w
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = e0
	if e0 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
w:
	e1 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < e1 {
		goto Q
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = e2
	if e2 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
Q:
	bD = *(*int32)(unsafe.Add(a, uint32(aA)+112))
	if bD == 0 {
		goto x
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < e3 {
		goto x
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = e4
	if e4 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
x:
	bE = *(*int32)(unsafe.Add(a, uint32(aA)+116))
	if bE == 0 {
		a9 = aA
		ba = a2
		goto e
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < e5 {
		a9 = aA
		ba = a2
		goto e
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = e6
	if e6 != 0 {
		a9 = aA
		ba = a2
		goto e
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
	a9 = aA
	ba = a2
	goto e
b:
	eG = m.G1
	Fn7350(m, eG+39067, au, eG+2462)
	a = m.M
	aY = ao
	aZ = ap
	bC = aq
	aA = b
	a0 = ar
	a1 = as
	a2 = 0
	a3 = at
	a4 = av
	a5 = aw
	a6 = ax
	a7 = ay
	a8 = az
	goto P
f:
	bL = 0
	fs = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[359])))
	e = Fn7335(m, ft, bL, bL)
	a = m.M
	if e != 0 {
		goto aL
	}
	G = 0
	ao = G
	ap = G
	aq = p
	ar = G
	as = G
	at = bL
	au = 437
	av = G
	aw = G
	ax = G
	ay = G
	az = G
	goto b
aM:
	fp = m.G5
	ci = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < ci {
		p = be
		goto f
	}
	fq = m.G5
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(fq))) = cj
	if cj != 0 {
		p = be
		goto f
	}
	fr = m.G5
	m.Env.X_Py_Dealloc(m, fr)
	a = m.M
	p = be
	goto f
g:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cb = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cb {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cb + 1
aN:
	fj = m.G5
	if Y != fj {
		p = Y
		goto f
	}
	fk = m.G5
	be = m.Env.PyDict_New(m)
	a = m.M
	if be != 0 {
		goto aM
	}
	E = 0
	ao = E
	ap = E
	aq = fk
	ar = E
	as = E
	at = E
	au = 436
	av = E
	aw = E
	ax = E
	ay = E
	az = E
	goto b
M:
	switch l2 + -1 {
	case 0:
		bJ = 0
		goto R
	case 1:
		goto aO
	default:
		goto aE
	}
l:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bc == 0 {
		goto d
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < b5 {
		goto d
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = b6
	if b6 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	goto d
N:
	e9 = m.G1
	fa = Fn7406(m, l3, l1+l2<<2, b+128, b+112, l2, bF, e9+39077)
	a = m.M
	if fa < 0 {
		goto l
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if b2 != 0 {
		bI = b2
		goto aP
	}
	fb = m.G5
	b3 = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < b3 {
		goto aQ
	}
	fc = m.G5
	*(*int32)(unsafe.Add(a, uint32(fc))) = b3 + 1
aQ:
	b4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b4
	bI = b4
aP:
	if l2 != 0 {
		Y = bI
		goto g
	}
	fd = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if fd != 0 {
		Y = bI
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	bb = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bb + 39077
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bb + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bb + 89434
	fe = m.G13
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = m.Env.PyErr_Format(m, ff, bb+88888, b+80)
	a = m.M
	goto l
O:
	bH = *(*int32)(unsafe.Add(a, uint32(l1)))
	b1 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < b1 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = b1 + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bH
	goto N
aD:
	bG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < b0 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = b0 + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bG
	goto O
R:
	bK = *(*int32)(unsafe.Add(a, uint32(l1)))
	b8 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < b8 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = b8 + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bK
	if bJ != 0 {
		Y = bJ
		goto g
	}
	fh = m.G5
	b9 = *(*int32)(unsafe.Add(a, uint32(fh)))
	if 1073741823 < b9 {
		goto aU
	}
	fi = m.G5
	*(*int32)(unsafe.Add(a, uint32(fi))) = b9 + 1
aU:
	ca = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ca
	Y = ca
	goto g
aO:
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < b7 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = b7 + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bd
	bJ = bd
	goto R
aF:
	cc = aC + 5029
	goto aG
aH:
	cd = 1
	goto aI
aJ:
	ce = aC + 89434
	goto aK
aL:
	fu = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[360])))
	ck = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < ck {
		r = bM
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = ck + 1
	fv = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[360])))
	r = fw
aW:
	cl = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cl {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cl + 1
aX:
	cm = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[362])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fy
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = r
	fz = *(*int32)(unsafe.Add(a, uint32(r)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(r)+16))
	aF = Fn7344(m, b+128, 3, fz+17, cn<<25>>31+int32(uint32(cn)>>2)&7)
	a = m.M
	if aF != 0 {
		goto aY
	}
	T = 0
	I = T
	J = T
	K = T
	L = T
	N = 439
	O = T
	P = T
	Q = T
	R = T
	S = e
c:
	ex = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ex {
		t = I
		u = J
		v = K
		w = L
		x = N
		y = O
		z = P
		A = Q
		B = R
		goto a
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ey
	if ey != 0 {
		t = I
		u = J
		v = K
		w = L
		x = N
		y = O
		z = P
		A = Q
		B = R
		goto a
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	t = I
	u = J
	v = K
	w = L
	x = N
	y = O
	z = P
	A = Q
	B = R
a:
	aP = t
	aQ = u
	aR = v
	aS = w
	aT = x
	aU = y
	aV = z
	aW = A
	aX = B
h:
	ao = aQ
	ap = aP
	aq = p
	ar = e
	as = aR
	at = aS
	au = aT
	av = aU
	aw = aV
	ax = aW
	ay = aX
	az = r
	goto b
S:
	t = h
	u = c
	v = d
	w = i
	x = 449
	y = k
	z = l
	A = g
	B = f
	goto a
i:
	if an == 0 {
		t = af
		u = ag
		v = d
		w = ah
		x = ai
		y = aj
		z = ak
		A = al
		B = am
		goto a
	}
	eE = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < eE {
		t = af
		u = ag
		v = d
		w = ah
		x = ai
		y = aj
		z = ak
		A = al
		B = am
		goto a
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = eF
	if eF != 0 {
		t = af
		u = ag
		v = d
		w = ah
		x = ai
		y = aj
		z = ak
		A = al
		B = am
		goto a
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	t = af
	u = ag
	v = d
	w = ah
	x = ai
	y = aj
	z = ak
	A = al
	B = am
	goto a
T:
	eC = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < eC {
		af = bs
		ag = bu
		ah = bv
		ai = bw
		aj = bx
		ak = by
		al = bz
		am = bA
		an = bB
		goto i
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = eD
	if eD != 0 {
		af = bs
		ag = bu
		ah = bv
		ai = bw
		aj = bx
		ak = by
		al = bz
		am = bA
		an = bB
		goto i
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
	af = bs
	ag = bu
	ah = bv
	ai = bw
	aj = bx
	ak = by
	al = bz
	am = bA
	an = bB
	goto i
y:
	ez = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ez {
		goto U
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eA
	if eA != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
U:
	eB = 449
	if bq == 0 {
		af = h
		ag = c
		ah = i
		ai = eB
		aj = k
		ak = l
		al = g
		am = f
		an = br
		goto i
	}
	bs = h
	bt = bq
	bu = c
	bv = i
	bw = eB
	bx = k
	by = l
	bz = g
	bA = f
	bB = br
	goto T
j:
	bq = 0
	br = bp
	aO = H
	goto y
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aF
	fA = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[363])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e
	d = m.Env.PyObject_VectorcallMethod(m, fB, b+120, int32(-2147483646), int32(0))
	a = m.M
	co = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < co {
		goto V
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cp
	if cp != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
V:
	cq = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cq {
		goto W
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = cr
	if cr != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
W:
	if d == 0 {
		U = 0
		ao = U
		ap = U
		aq = p
		ar = e
		as = U
		at = U
		au = 439
		av = U
		aw = U
		ax = U
		ay = U
		az = r
		goto b
	}
	cs = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cs {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cs + 1
aZ:
	ct = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[364])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = fC
	fD = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[365])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fD
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = r
	fE = *(*int32)(unsafe.Add(a, uint32(r)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(r)+16))
	aG = Fn7344(m, b+128, 3, fE+21, cu<<25>>31+int32(uint32(cu)>>2)&7)
	a = m.M
	if aG == 0 {
		V = 0
		bs = V
		bt = e
		bu = V
		bv = V
		bw = 440
		bx = V
		by = V
		bz = V
		bA = V
		bB = V
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aG
	fF = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[363])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e
	f = m.Env.PyObject_VectorcallMethod(m, fG, b+120, int32(-2147483646), int32(0))
	a = m.M
	cv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cv {
		goto X
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cw
	if cw != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
X:
	cx = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cx {
		goto Y
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = cy
	if cy != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
Y:
	if f == 0 {
		Z = 0
		ao = Z
		ap = Z
		aq = p
		ar = e
		as = d
		at = Z
		au = 440
		av = Z
		aw = Z
		ax = Z
		ay = Z
		az = r
		goto b
	}
	cz = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cz {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cz + 1
a0:
	cA = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[366])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fH
	fI = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[363])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e
	cB = 0
	g = m.Env.PyObject_VectorcallMethod(m, fI, b+120, int32(-2147483646), cB)
	a = m.M
	cC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cC {
		goto Z
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cD
	if cD != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Z:
	if g == 0 {
		aH = 0
		ao = aH
		ap = aH
		aq = p
		ar = e
		as = d
		at = cB
		au = 441
		av = aH
		aw = aH
		ax = aH
		ay = f
		az = r
		goto b
	}
	aI = 0
	cE = aI
	cF = aI
	k = aI
	i = aI
	l = aI
a1:
	cG = cE
	cH = cF
a2:
	W = cH
	C = cG
z:
	cI = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cI {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = cI + 1
a3:
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cJ
	fJ = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[367])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aB
	c = m.Env.PyObject_VectorcallMethod(m, fK, b+120, int32(-2147483647), cJ)
	a = m.M
	cK = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cK {
		goto aa
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = cL
	if cL != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aa:
	if c != 0 {
		goto a4
	}
	ao = W
	ap = C
	aq = p
	ar = e
	as = d
	at = i
	au = 444
	av = k
	aw = l
	ax = g
	ay = f
	az = r
	goto b
ab:
	et = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < et {
		goto ac
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eu
	if eu != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ac:
	gV = Fn7427(m)
	a = m.M
	if gV != 0 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = es
	ev = m.G1
	if X != 0 {
		goto a6
	}
	ew = 18628
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ev + ew
	gW = m.G38
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	gY = m.Env.PyErr_Format(m, gX, ev+37992, b+64)
	a = m.M
a5:
	bY = 0
	if X == bY {
		goto S
	}
	bq = bY
	br = bY
	aO = X
	goto y
ad:
	t = h
	u = c
	v = d
	w = eq
	x = er
	y = D
	z = F
	A = g
	B = f
	goto a
ae:
	t = h
	u = c
	v = d
	w = j
	x = eo
	y = ep
	z = F
	A = g
	B = f
	goto a
a8:
	Fn7416(m, aE, ac, ab, ad)
	a = m.M
	eo = bm
	ep = q
	goto ae
a9:
	dS = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dS {
		goto af
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dT
	if dT != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
af:
	if dR != 0 {
		goto ba
	}
	q = D
A:
	aE = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gE = *(*int32)(unsafe.Add(a, uint32(aE)+92))
	bT = gE
bb:
	aa = *(*int32)(unsafe.Add(a, uint32(bT)))
	if aa == 0 {
		goto bc
	}
	gF = m.G5
	if aa != gF {
		goto bd
	}
bc:
	d0 = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	if d0 != 0 {
		bT = d0
		goto bb
	}
	bU = 0
	ab = bU
	ac = bU
	ad = bU
be:
	d3 = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[368])))
	bW = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[369])))
	gI = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	aN = m.Env.X_PyDict_GetItem_KnownHash(m, gH, bW, gI)
	a = m.M
	if aN == 0 {
		goto bf
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < d4 {
		ae = aN
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = d4 + 1
	ae = aN
ag:
	d7 = m.Env.PySequence_Contains(m, ae, F)
	a = m.M
	if 0 <= d7 {
		goto bg
	}
	bl = ae
	bm = 453
B:
	Fn7327(m, bl)
	a = m.M
	gR = m.G38
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	gT = Fn7413(m, aE, gS)
	a = m.M
	if gT == 0 {
		goto a8
	}
	bn = *(*int32)(unsafe.Add(a, uint32(aE)+88))
	el = 0
	*(*int32)(unsafe.Add(a, uint32(aE)+88)) = el
	if bn == el {
		goto C
	}
	em = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < em {
		goto C
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = en
	if en != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
C:
	Fn7416(m, aE, ac, ab, ad)
	a = m.M
	bo = q
bh:
	gU = m.Env.PyObject_SetItem(m, p, F, bo)
	a = m.M
	if 0 <= gU {
		cE = h
		cF = c
		k = bo
		i = j
		l = F
		goto a1
	}
	eo = 458
	ep = bo
	goto ae
ah:
	goto a9
bi:
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	cG = o
	cH = c
	goto a2
a4:
	if W == 0 {
		goto D
	}
	cM = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cM {
		goto D
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cN
	if cN != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
D:
	fL = m.G11
	if c == fL {
		goto ai
	}
	fM = m.G12
	if c == fM {
		goto ai
	}
	fN = m.G5
	if c != fN {
		goto bj
	}
ai:
	fO = m.G11
	cP = base.B2i32(c == fO)
bk:
	if cP == 0 {
		goto bl
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cQ {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cQ + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c
	fP = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	h = m.Env.PyObject_VectorcallMethod(m, fQ, b+120, int32(-2147483646), int32(0))
	a = m.M
	cR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cR {
		goto aj
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cS
	if cS != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aj:
	if h != 0 {
		goto bn
	}
	aP = C
	aQ = c
	aR = d
	aS = i
	aT = 447
	aU = k
	aV = l
	aW = g
	aX = f
	goto h
bj:
	cO = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= cO {
		cP = cO
		goto bk
	}
	aP = C
	aQ = c
	aR = d
	aS = i
	aT = 445
	aU = k
	aV = l
	aW = g
	aX = f
	goto h
ak:
	if cX == 0 {
		goto bo
	}
	fV = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[371])))
	fW = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(fW)+72))
	if cZ == 0 {
		goto bp
	}
	fX = m.T0[cZ].(func(*base.Module, int32, int32) int32)(m, h, cY)
	a = m.M
	H = fX
bq:
	if H == 0 {
		goto S
	}
	fZ = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[372])))
	f0 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(f0)+64))
	if c1 == 0 {
		goto br
	}
	bN = 0
	f1 = m.G1
	f2 = m.Env.Py_EnterRecursiveCall(m, f1+9520)
	a = m.M
	if f2 != 0 {
		bp = bN
		goto j
	}
	c2 = m.T0[c1].(func(*base.Module, int32, int32, int32) int32)(m, H, c0, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if c2 != 0 {
		n = c2
		goto al
	}
	f3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f3 != 0 {
		bp = bN
		goto j
	}
	f4 = m.G1
	f5 = m.G16
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	m.Env.PyErr_SetString(m, f6, f4+36487)
	a = m.M
	bp = bN
	goto j
bl:
	cW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cW {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = cW + 1
bs:
	aY = c
	aZ = C
	bC = p
	aA = b
	a0 = e
	a1 = d
	a2 = p
	a3 = i
	a4 = k
	a5 = l
	a6 = g
	a7 = f
	a8 = r
	goto P
bn:
	if C == 0 {
		goto E
	}
	cT = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cT {
		goto E
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cU
	if cU != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
E:
	fR = m.G11
	if h == fR {
		goto am
	}
	fS = m.G12
	if h == fS {
		goto am
	}
	fT = m.G5
	if h != fT {
		goto bt
	}
am:
	fU = m.G11
	cX = base.B2i32(h == fU)
	goto ak
bt:
	cV = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= cV {
		cX = cV
		goto ak
	}
	t = h
	u = c
	v = d
	w = i
	x = 448
	y = k
	z = l
	A = g
	B = f
	goto a
bo:
	dE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dE {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = dE + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c
	gr = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f
	o = m.Env.PyObject_VectorcallMethod(m, gs, b+120, int32(-2147483646), int32(0))
	a = m.M
	dF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dF {
		goto an
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dG
	if dG != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
an:
	if o != 0 {
		goto bv
	}
	t = h
	u = c
	v = d
	w = i
	x = 460
	y = k
	z = l
	A = g
	B = f
	goto a
bp:
	fY = m.Env.PyObject_GetAttr(m, h, cY)
	a = m.M
	H = fY
	goto bq
al:
	c4 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < c4 {
		goto ao
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = c5
	if c5 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ao:
	c6 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	f7 = m.G21
	if c6 == f7 {
		goto bw
	}
	f8 = m.G20
	if c6 != f8 {
		goto bx
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if c7 != 2 {
		aJ = c7
		goto ap
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(c8)))
	c9 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < c9 {
		da = c8
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = c9 + 1
	f9 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	da = f9
by:
	bP = *(*int32)(unsafe.Add(a, uint32(da)+4))
	db = *(*int32)(unsafe.Add(a, uint32(bP)))
	if db <= 1073741823 {
		bR = bP
		di = db
		dj = bg
		goto aq
	}
	aK = bP
	aL = bg
ar:
	dk = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dk {
		D = aK
		F = aL
		goto k
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dl
	if dl == 0 {
		dq = aK
		dr = n
		ds = aL
		goto as
	}
	D = aK
	F = aL
k:
	if l == 0 {
		goto F
	}
	dt = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dt {
		goto F
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = du
	if du != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
F:
	if k == 0 {
		goto G
	}
	dv = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dv {
		goto G
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dw
	if dw != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
G:
	dx = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dx {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = dx + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = D
	gk = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[373])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = g
	j = m.Env.PyObject_VectorcallMethod(m, gl, b+120, int32(-2147483646), int32(0))
	a = m.M
	dy = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dy {
		goto at
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dz
	if dz != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
at:
	if j != 0 {
		goto bA
	}
	eq = i
	er = 450
	goto ad
br:
	bO = 0
	c3 = m.Env.PyObject_Call(m, H, c0, bO)
	a = m.M
	if c3 == bO {
		bp = bO
		goto j
	}
	n = c3
	goto al
as:
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
	D = dq
	F = ds
	goto k
bx:
	s = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if s != 0 {
		goto bB
	}
	I = h
	J = c
	K = d
	L = i
	N = 449
	O = k
	P = l
	Q = g
	R = f
	S = n
	goto c
aq:
	*(*int32)(unsafe.Add(a, uint32(bR))) = di + 1
	aK = bR
	aL = dj
	goto ar
bC:
	bh = *(*int32)(unsafe.Add(a, uint32(n)+16))
	dg = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < dg {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = dg + 1
bD:
	bQ = *(*int32)(unsafe.Add(a, uint32(n)+20))
	dh = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741824 <= dh {
		aK = bQ
		aL = bh
		goto ar
	}
	bR = bQ
	di = dh
	dj = bh
	goto aq
ap:
	if aJ < 3 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	ga = m.G1
	gb = m.G38
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	gd = m.Env.PyErr_Format(m, gc, ga+88972, b+32)
	a = m.M
	I = h
	J = c
	K = d
	L = i
	N = 449
	O = k
	P = l
	Q = g
	R = f
	S = n
	goto c
bw:
	dc = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if dc == 2 {
		goto bC
	}
	aJ = dc
	goto ap
bE:
	dd = 449
	if aJ < 0 {
		I = h
		J = c
		K = d
		L = i
		N = dd
		O = k
		P = l
		Q = g
		R = f
		S = n
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aJ
	de = m.G1
	if aJ == 1 {
		goto bF
	}
	df = 18628
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = de + df
	ge = m.G38
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	gg = m.Env.PyErr_Format(m, gf, de+37992, b+48)
	a = m.M
	I = h
	J = c
	K = d
	L = i
	N = dd
	O = k
	P = l
	Q = g
	R = f
	S = n
	goto c
bF:
	df = 89434
	goto bG
bB:
	dm = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dm {
		goto au
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dn
	if dn != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
au:
	gh = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(gh)+112))
	X = m.T0[bS].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if X == 0 {
		es = 0
		goto ab
	}
	aM = m.T0[bS].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if aM == 0 {
		es = 1
		goto ab
	}
	gi = m.T0[bS].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	gj = Fn7430(m, gi, 2)
	a = m.M
	if gj < 0 {
		bq = aM
		br = s
		aO = X
		goto y
	}
	do = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < do {
		D = aM
		F = X
		goto k
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dp
	if dp != 0 {
		D = aM
		F = X
		goto k
	}
	dq = aM
	dr = s
	ds = X
	goto as
bA:
	dA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dA {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = dA + 1
bH:
	if i == 0 {
		goto H
	}
	dB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dB {
		goto H
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dC
	if dC != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
H:
	gm = m.G11
	if j == gm {
		goto av
	}
	gn = m.G12
	if j == gn {
		goto av
	}
	gp = m.G5
	if j != gp {
		goto bI
	}
av:
	gq = m.G11
	dR = base.B2i32(j == gq)
	goto ah
bI:
	dD = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if 0 <= dD {
		dR = dD
		goto ah
	}
	I = h
	J = c
	K = d
	L = j
	N = 450
	O = D
	P = F
	Q = g
	R = f
	S = j
	goto c
bv:
	dH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dH {
		goto aw
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dI
	if dI != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aw:
	gt = m.G11
	if o == gt {
		goto ax
	}
	gu = m.G12
	if o == gu {
		goto ax
	}
	gv = m.G5
	if o != gv {
		goto bJ
	}
ax:
	gw = m.G11
	dK = base.B2i32(o == gw)
bK:
	if dK == 0 {
		W = c
		C = o
		goto z
	}
	dL = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dL {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = dL + 1
bL:
	dM = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gx
	gy = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[371])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = o
	aD = m.Env.PyObject_VectorcallMethod(m, gy, b+120, int32(-2147483646), int32(0))
	a = m.M
	dN = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dN {
		goto ay
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dO
	if dO != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ay:
	if aD != 0 {
		goto bM
	}
	aP = o
	aQ = c
	aR = d
	aS = i
	aT = 462
	aU = k
	aV = l
	aW = g
	aX = f
	goto h
bJ:
	dJ = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if 0 <= dJ {
		dK = dJ
		goto bK
	}
	aP = o
	aQ = c
	aR = d
	aS = i
	aT = 461
	aU = k
	aV = l
	aW = g
	aX = f
	goto h
bM:
	gz = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[375])))
	gB = m.Env.PyObject_SetItem(m, p, aD, gA)
	a = m.M
	if !(0 <= gB) {
		I = o
		J = c
		K = d
		L = i
		N = 462
		O = k
		P = l
		Q = g
		R = f
		S = aD
		goto c
	}
	dP = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dP {
		W = c
		C = o
		goto z
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dQ
	if dQ != 0 {
		W = c
		C = o
		goto z
	}
	goto bi
ba:
	dU = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dU {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = dU + 1
bN:
	dV = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gC
	gD = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[371])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = j
	bi = m.Env.PyObject_VectorcallMethod(m, gD, b+120, int32(-2147483646), int32(0))
	a = m.M
	dW = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dW {
		goto az
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dX
	if dX != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
az:
	if bi == 0 {
		eq = j
		er = 451
		goto ad
	}
	dY = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dY {
		q = bi
		goto A
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dZ
	if dZ != 0 {
		q = bi
		goto A
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	q = bi
	goto A
bd:
	d1 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < d1 {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = d1 + 1
bO:
	bV = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < d2 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = d2 + 1
bP:
	gG = m.Env.PyException_GetTraceback(m, aa)
	a = m.M
	ab = aa
	ac = bV
	ad = gG
	goto be
aA:
	bl = 0
	bm = 453
	goto B
bf:
	d5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d5 == 0 {
		goto bQ
	}
	gJ = m.G15
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	gL = m.Env.PyErr_GivenExceptionMatches(m, d5, gK)
	a = m.M
	if gL == 0 {
		goto aA
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bQ:
	d6 = Fn7352(m, bW)
	a = m.M
	if d6 == 0 {
		goto aA
	}
	ae = d6
	goto ag
bg:
	d8 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < d8 {
		goto aB
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = d9
	if d9 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aB:
	if d7 == 1 {
		ea = 0
		gM = m.G38
		gN = *(*int32)(unsafe.Add(a, uint32(gM)))
		Fn7423(m, gN, ea)
		a = m.M
		bl = ea
		bm = 454
		goto B
	}
	gO = *(*int32)(unsafe.Add(a, uint32(q)+4))
	gP = m.G26
	if gO != gP {
		goto bR
	}
	eb = *(*int32)(unsafe.Add(a, uint32(q)))
	if eb <= 1073741823 {
		goto bS
	}
	bk = q
I:
	if ac == 0 {
		goto J
	}
	ef = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ef {
		goto J
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = eg
	if eg != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
J:
	if ab == 0 {
		goto K
	}
	eh = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eh {
		goto K
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ei
	if ei != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
K:
	if ad == 0 {
		goto L
	}
	ej = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ej {
		goto L
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ek
	if ek != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
L:
	bo = bk
	goto bh
aC:
	if 1073741823 < bX {
		bk = bj
		goto I
	}
	ee = bX + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ee
	if ee != 0 {
		bk = bj
		goto I
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	bk = bj
	goto I
bR:
	ed = m.Env.PyNumber_Long(m, q)
	a = m.M
	if ed != 0 {
		goto bT
	}
	bl = 0
	bm = 455
	goto B
bS:
	ec = eb + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = ec
	bX = ec
	bj = q
	goto aC
bT:
	gQ = *(*int32)(unsafe.Add(a, uint32(q)))
	bX = gQ
	bj = ed
	goto aC
a6:
	ew = 89434
	goto a7
}
func Fn8782(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var gw, b, cO, gx, cP, bS, bT, cQ, bU, gy, gz, cR, be, cS, bV, gA int32
	var bf, gB, gC, gD, bg, cT, cU, bW, cV, bh, cW, o, k, cX, cY, gE int32
	var bX, gF, ac, cZ, bi, gG, gH, gI, bj, c0, c1, c2, c3, gJ, gK, gL int32
	var c4, p, gM, gN, bY, bZ, c5, c6, c7, c8, O, ad, c9, da, f, db int32
	var dc, dd, de, df, gO, gP, dg, dh, bk, di, gQ, dj, b0, dk, dl, ae int32
	var gR, gS, gT, gU, dm, dn, do, gV, gW, gX, bl, dp, b1, dq, b2, dr int32
	var ds, af, ag, dt, du, i, dv, dw, gY, b3, E, ah, dx, gZ, g0, b4 int32
	var dy, dz, dA, dB, dC, c, e, dD, dE, dF, g1, g2, dG, dH, g3, b5 int32
	var g4, ai, dI, dJ, g5, g6, g7, dK, q, g8, g9, b6, b7, dL, dM, dN int32
	var dO, P, aj, dP, dQ, d, dR, dS, dT, dU, dV, ak, dW, ha, hb, dX int32
	var dY, bm, dZ, hc, b8, bn, d0, hd, b9, bo, d1, he, ca, bp, d2, hf int32
	var d3, cb, d4, d5, al, hg, hh, hi, hj, d6, d7, d8, hk, hl, hm, bq int32
	var d9, br, ea, bs, eb, bt, ec, cc, ed, cd, ee, ef, eg, eh, ei, am int32
	var an, ao, ap, aq, ej, ek, g, el, em, hn, ho, Q, F, bu, hp, ce int32
	var t, en, hq, G, hr, R, hs, ar, ht, hu, eo, ep, eq, er, es, et int32
	var eu, ev, H, u, v, w, x, ew, hv, cf, hw, as, ex, ey, hx, hy int32
	var hz, ez, r, hA, hB, cg, ch, eA, eB, eC, eD, eE, at, eF, S, hC int32
	var eG, eH, eI, eJ, eK, hD, eL, hE, eM, hF, hG, eN, ci, y, au, I int32
	var J, K, L, hH, hI, hJ, hK, eO, eP, eQ, eR, hL, hM, cj, eS, hN int32
	var hO, bv, hP, eT, hQ, eU, hR, n, eV, eW, hS, ck, hT, av, eX, eY int32
	var hU, hV, hW, eZ, s, hX, hY, cl, cm, e0, e1, e2, e3, aw, e4, T int32
	var e5, ax, e6, e7, e8, e9, hZ, h0, ay, az, fa, fb, cn, co, fc, fd int32
	var bw, bx, z, N, l, fe, ff, fg, fh, fi, fj, h1, fk, h2, fl, h3 int32
	var h4, fm, fn, aA, aB, U, V, W, fo, fp, h5, h6, h7, h8, h9, aC int32
	var fq, cp, cq, cr, cs, ct, aD, cu, cv, cw, fr, fs, A, B, C, D int32
	var ft, aE, fu, j, fv, X, aF, aG, aH, aI, aJ, aK, aL, cx, cy, cz int32
	var cA, cB, cC, cD, cE, fw, fx, fy, fz, ia, fA, fB, ib, ic, id, by int32
	var bz, bA, bB, bC, Y, bD, Z, aa, fC, fD, fE, fF, fG, fH, h, fI int32
	var bE, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT, aM, aN, aO, aP int32
	var aQ, aR, aS, aT, aU, aV, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3 int32
	var f4, f5, cF, cG, cH, cI, cJ, cK, cL, cM, cN, aW, aX, aY, aZ, a0 int32
	var a1, bF, a2, a3, f6, a4, ab, bG, bH, bI, bJ, bK, bL, bM, bN, bO int32
	var f7, f8, a5, a6, a7, f9, ga, a8, a9, ba, bb, gb, gc, gd, ge, gf int32
	var gg, gh, gi, gj, gk, gl, gm, gn, gp, bP, bc, gq, gr, bQ, gs, gt int32
	var bR, gu, gv, bd int32
	var ie int64
	_, _, _, _, _, _, _, _ = gD, gI, gU, gX, hj, hm, h9, id
	gw = m.G0
	b = gw - 192
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 0
	cO = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gx
	ie = *(*int64)(unsafe.Add(a, uint32(cO)+uint32(_consts[377])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ie
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto L
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bS < 0 {
		goto k
	}
	if bS == 0 {
		goto L
	}
	switch l2 {
	case 0:
		goto M
	case 1:
		goto aE
	default:
	}
aF:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	bi = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bi + 40252
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bi + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bi + 89434
	gG = m.G13
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	gI = m.Env.PyErr_Format(m, gH, bi+88888, b+96)
	a = m.M
d:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bj == 0 {
		goto l
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < c0 {
		goto l
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = c1
	if c1 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
l:
	c2 = m.G1
	Fn8555(m, c2+40239, 769, c2+2168)
	a = m.M
	bd = 0
e:
	m.G0 = b + 192
	return bd
N:
	gq = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < gq {
		goto O
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = gr
	if gr != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
O:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bQ == 0 {
		goto m
	}
	gs = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < gs {
		goto m
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = gt
	if gt != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
m:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bR == 0 {
		bd = bc
		goto e
	}
	gu = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < gu {
		bd = bc
		goto e
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = gv
	if gv != 0 {
		bd = bc
		goto e
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
	bd = bc
	goto e
P:
	if ba == 0 {
		goto n
	}
	gb = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < gb {
		goto n
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = gc
	if gc != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
n:
	if a9 == 0 {
		goto o
	}
	gd = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < gd {
		goto o
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = ge
	if ge != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
o:
	if a8 == 0 {
		goto p
	}
	gf = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < gf {
		goto p
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = gg
	if gg != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
p:
	if bb == 0 {
		goto q
	}
	gh = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < gh {
		goto q
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = gi
	if gi != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
q:
	if a6 == 0 {
		goto r
	}
	gj = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gj {
		goto r
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = gk
	if gk != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
r:
	if a5 == 0 {
		goto s
	}
	gl = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < gl {
		goto s
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = gm
	if gm != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
s:
	if a7 == 0 {
		goto t
	}
	gn = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < gn {
		goto t
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = gp
	if gp != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
t:
	bP = ga
	bc = f9
	goto N
f:
	f7 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < f7 {
		goto Q
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = f8
	if f8 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
Q:
	a5 = bG
	a6 = bH
	a7 = bI
	f9 = bN
	ga = bJ
	a8 = bK
	a9 = bL
	ba = bM
	bb = bO
	goto P
g:
	f6 = m.G1
	Fn8555(m, f6+40239, bF, f6+2168)
	a = m.M
	a4 = 0
	if aW == a4 {
		a5 = aX
		a6 = aY
		a7 = a4
		f9 = a4
		ga = aZ
		a8 = a0
		a9 = a1
		ba = a2
		bb = a3
		goto P
	}
	ab = aW
	bG = aX
	bH = aY
	bI = a4
	bJ = aZ
	bK = a0
	bL = a1
	bM = a2
	bN = a4
	bO = a3
	goto f
u:
	aW = cF
	aX = cN
	aY = cG
	aZ = cH
	a0 = cK
	a1 = cL
	bF = cI
	a2 = cJ
	a3 = cM
	goto g
R:
	m.Env.X_Py_Dealloc(m, fX)
	a = m.M
	cF = fW
	cG = fY
	cH = fZ
	cI = f0
	cJ = f1
	cK = f2
	cL = f3
	cM = f4
	cN = f5
	goto u
S:
	if aN == 0 {
		cF = aM
		cG = aO
		cH = aP
		cI = aQ
		cJ = aR
		cK = aS
		cL = aT
		cM = aU
		cN = aV
		goto u
	}
	fU = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fU {
		cF = aM
		cG = aO
		cH = aP
		cI = aQ
		cJ = aR
		cK = aS
		cL = aT
		cM = aU
		cN = aV
		goto u
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fV
	if fV != 0 {
		aW = aM
		aX = aV
		aY = aO
		aZ = aP
		a0 = aS
		a1 = aT
		bF = aQ
		a2 = aR
		a3 = aU
		goto g
	}
	fW = aM
	fX = aN
	fY = aO
	fZ = aP
	f0 = aQ
	f1 = aR
	f2 = aS
	f3 = aT
	f4 = aU
	f5 = aV
	goto R
T:
	fS = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < fS {
		goto U
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = fT
	if fT != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
U:
	aM = fI
	aN = fK
	aO = fJ
	aP = fL
	aQ = fO
	aR = fR
	aS = fM
	aT = fN
	aU = fP
	aV = fQ
	goto S
v:
	if Z == 0 {
		goto w
	}
	fC = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fC {
		goto w
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fD
	if fD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
w:
	if Y == 0 {
		goto x
	}
	fE = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fE {
		goto x
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fF
	if fF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
x:
	if aa == 0 {
		goto y
	}
	fG = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fG {
		goto y
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fH
	if fH != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
y:
	h = 0
	if bA == h {
		aM = bz
		aN = bB
		aO = h
		aP = bC
		aQ = bD
		aR = h
		aS = h
		aT = h
		aU = h
		aV = h
		goto S
	}
	fI = bz
	bE = bA
	fJ = h
	fK = bB
	fL = bC
	fM = h
	fN = h
	fO = bD
	fP = h
	fQ = h
	fR = h
	goto T
V:
	fy = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fy {
		goto W
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fz
	if fz != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
W:
	ia = Fn8717(m)
	a = m.M
	if ia != 0 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fx
	fA = m.G1
	if E != 0 {
		goto aH
	}
	fB = 18628
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fA + fB
	ib = m.G38
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	id = m.Env.PyErr_Format(m, ic, fA+37992, b+80)
	a = m.M
aG:
	by = 0
	bz = by
	bA = by
	bB = 0
	bC = k
	Y = by
	bD = 776
	Z = E
	aa = by
	goto v
z:
	fw = m.G1
	Fn8555(m, fw+40239, cA, fw+2168)
	a = m.M
	ab = c
	bG = cx
	bH = cy
	bI = cz
	bJ = e
	bK = cB
	bL = cC
	bM = cD
	bN = dF
	bO = cE
	goto f
b:
	cx = aF
	cy = aG
	cz = 0
	cA = aH
	cB = aI
	cC = aJ
	cD = aK
	cE = aL
	goto z
X:
	X = 0
	aF = X
	aG = X
	aH = fv
	aI = X
	aJ = X
	aK = X
	aL = X
	goto b
Y:
	fv = 778
	goto X
a:
	ft = *(*int32)(unsafe.Add(a, uint32(B)))
	if ft <= 1073741823 {
		goto aJ
	}
	aE = 0
	aW = A
	aX = aE
	aY = aE
	aZ = C
	a0 = aE
	a1 = aE
	bF = D
	a2 = 0
	a3 = aE
	goto g
A:
	fr = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < fr {
		goto Z
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = fs
	if fs != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
Z:
	bz = cp
	bA = cq
	bB = cr
	bC = cs
	Y = ct
	bD = cu
	Z = cv
	aa = cw
	goto v
c:
	fo = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fo {
		goto aa
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fp
	if fp != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aa:
	h5 = Fn8717(m)
	a = m.M
	if h5 != 0 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aB
	h6 = m.G1
	h7 = m.G38
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	h9 = m.Env.PyErr_Format(m, h8, h6+37992, b+32)
	a = m.M
aK:
	aC = 0
	fq = 778
	if V == aC {
		bz = c
		bA = aC
		bB = aC
		bC = e
		Y = U
		bD = fq
		Z = F
		aa = W
		goto v
	}
	cp = c
	cq = aC
	cr = aC
	cs = e
	ct = U
	aD = V
	cu = fq
	cv = F
	cw = W
	goto A
ab:
	aF = dV
	aG = H
	aH = 779
	aI = u
	aJ = v
	aK = w
	aL = x
	goto b
ac:
	hL = m.G5
	if au != hL {
		n = au
		goto h
	}
	if eR != 0 {
		n = au
		goto h
	}
	hM = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[380])))
	eS = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < eS {
		bv = cj
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = eS + 1
	hN = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[380])))
	bv = hO
aL:
	hP = m.G5
	eT = *(*int32)(unsafe.Add(a, uint32(hP)))
	if 1073741823 < eT {
		n = bv
		goto h
	}
	hQ = m.G5
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(hQ))) = eU
	if eU != 0 {
		n = bv
		goto h
	}
	hR = m.G5
	m.Env.X_Py_Dealloc(m, hR)
	a = m.M
	n = bv
h:
	eV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eV {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eV + 1
aM:
	eW = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[378])))
	ck = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[381])))
	hT = *(*int32)(unsafe.Add(a, uint32(ck)+12))
	av = m.Env.X_PyDict_GetItem_KnownHash(m, hS, ck, hT)
	a = m.M
	if av == 0 {
		goto aN
	}
	eX = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eX {
		s = av
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = eX + 1
	s = av
ad:
	hX = *(*int32)(unsafe.Add(a, uint32(s)+4))
	hY = m.G28
	if hX == hY {
		goto aO
	}
	aw = s
	e4 = b + 164
	T = 0
	e5 = -2147483646
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = T
	ax = Fn8545(m, aw, e4, e5)
	a = m.M
	if T == 0 {
		goto B
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < e6 {
		goto B
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = e7
	if e7 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
B:
	e8 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < e8 {
		goto ae
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = e9
	if e9 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ae:
	if ax == 0 {
		goto C
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h0 = m.G28
	if hZ == h0 {
		goto aQ
	}
	bw = b + 164
	bx = -2147483647
	z = 0
	N = c
D:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = z
	l = Fn8545(m, N, bw, bx)
	a = m.M
	if z == 0 {
		goto E
	}
	fe = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fe {
		goto E
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ff
	if ff != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
E:
	fg = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fg {
		goto af
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = fh
	if fh != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
af:
	fi = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fi {
		goto ag
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fj
	if fj != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ag:
	if l != 0 {
		goto aR
	}
	aF = y
	aG = n
	aH = 784
	aI = I
	aJ = J
	aK = K
	aL = L
	goto b
F:
	eQ = m.G1
	Fn8555(m, eQ+40239, 776, eQ+2168)
	a = m.M
	bP = k
	bc = 0
	goto N
G:
	gM = *(*int32)(unsafe.Add(a, uint32(p)+4))
	gN = m.G28
	if gM == gN {
		goto aS
	}
	O = 0
	ad = p
	c9 = b + 164
	da = -2147483647
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = O
	f = Fn8545(m, ad, c9, da)
	a = m.M
	if O == 0 {
		goto H
	}
	db = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < db {
		goto H
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dc
	if dc != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
H:
	dd = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dd {
		goto ah
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = de
	if de != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ah:
	if f == 0 {
		goto F
	}
	df = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gO = m.G21
	if df == gO {
		goto aU
	}
	gP = m.G20
	if df != gP {
		goto aV
	}
	dg = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if dg != 2 {
		ae = dg
		goto ai
	}
	dh = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(dh)))
	di = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < di {
		dj = dh
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = di + 1
	gQ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dj = gQ
aW:
	b0 = *(*int32)(unsafe.Add(a, uint32(dj)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(b0)))
	if dk <= 1073741823 {
		b2 = b0
		dr = dk
		ds = bk
		goto aj
	}
	af = b0
	ag = bk
ak:
	dt = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dt {
		c = af
		e = ag
		goto i
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = du
	if du == 0 {
		dA = af
		dB = f
		dC = ag
		goto al
	}
	c = af
	e = ag
i:
	dD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dD {
		goto am
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dE
	if dE != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
am:
	dF = 0
	g1 = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[382])))
	dG = m.Env.PySequence_Contains(m, e, g2)
	a = m.M
	if dF <= dG {
		goto aX
	}
	fv = 777
	goto X
aY:
	c3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c3 == 0 {
		goto aZ
	}
	gJ = m.G15
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	gL = m.Env.PyErr_GivenExceptionMatches(m, c3, gK)
	a = m.M
	if gL == 0 {
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aZ:
	c4 = Fn8562(m, bX)
	a = m.M
	if c4 == 0 {
		goto F
	}
	p = c4
	goto G
I:
	k = *(*int32)(unsafe.Add(a, uint32(b)+152))
	cX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cX {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = cX + 1
a0:
	cY = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[378])))
	bX = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[379])))
	gF = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, gE, bX, gF)
	a = m.M
	if ac == 0 {
		goto aY
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cZ {
		p = ac
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = cZ + 1
	p = ac
	goto G
L:
	if l2 != 1 {
		goto aF
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l1)))
	cV = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < cV {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = cV + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bW
	bh = *(*int32)(unsafe.Add(a, uint32(cP)+8))
	cW = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < cW {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = cW + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bh
	o = bh
	goto I
k:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bg == 0 {
		goto d
	}
	cT = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < cT {
		goto d
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = cU
	if cU != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	goto d
M:
	bU = 0
	gy = m.G1
	gz = Fn8685(m, l3, l1+l2<<2, b+160, bU, b+152, l2, bS, gy+40252, bU)
	a = m.M
	if gz < bU {
		goto k
	}
	cR = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if cR != 0 {
		bV = cR
		goto a3
	}
	be = *(*int32)(unsafe.Add(a, uint32(cP)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < cS {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = cS + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = be
	bV = be
a3:
	if l2 != 0 {
		o = bV
		goto I
	}
	gA = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if gA != 0 {
		o = bV
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b+144))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 1
	bf = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bf + 40252
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bf + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bf + 89434
	gB = m.G13
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	gD = m.Env.PyErr_Format(m, gC, bf+88888, b+128)
	a = m.M
	goto k
aE:
	bT = *(*int32)(unsafe.Add(a, uint32(l1)))
	cQ = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < cQ {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = cQ + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bT
	goto M
aS:
	bY = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(p)+12))
	c5 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < c5 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = c5 + 1
a6:
	c6 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < c6 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = c6 + 1
a7:
	c7 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c7 {
		goto an
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c8
	if c8 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
an:
	O = bZ
	ad = bY
	c9 = b + 160
	da = 2
	goto aT
al:
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
	c = dA
	e = dC
	goto i
a8:
	dv = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dv {
		goto ao
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dw
	if dw != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ao:
	gY = *(*int32)(unsafe.Add(a, uint32(i)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(gY)+112))
	E = m.T0[b3].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if E != 0 {
		goto a9
	}
	fx = 0
	goto V
ap:
	A = 0
	B = f
	C = k
	D = 776
	goto a
aV:
	i = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if i != 0 {
		goto a8
	}
	goto ap
aj:
	*(*int32)(unsafe.Add(a, uint32(b2))) = dr + 1
	af = b2
	ag = ds
	goto ak
ba:
	bl = *(*int32)(unsafe.Add(a, uint32(f)+16))
	dp = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < dp {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = dp + 1
bb:
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	dq = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741824 <= dq {
		af = b1
		ag = bl
		goto ak
	}
	b2 = b1
	dr = dq
	ds = bl
	goto aj
ai:
	if ae < 3 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	gR = m.G1
	gS = m.G38
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	gU = m.Env.PyErr_Format(m, gT, gR+88972, b+48)
	a = m.M
	goto ap
aU:
	dl = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if dl == 2 {
		goto ba
	}
	ae = dl
	goto ai
bc:
	dm = 0
	if ae < dm {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	dn = m.G1
	if ae == 1 {
		goto be
	}
	do = 18628
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dn + do
	gV = m.G38
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	gX = m.Env.PyErr_Format(m, gW, dn+37992, b+64)
	a = m.M
bd:
	A = dm
	B = f
	C = k
	D = 776
	goto a
be:
	do = 89434
	goto bf
a9:
	ah = m.T0[b3].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if ah == 0 {
		fx = 1
		goto V
	}
	dx = 0
	gZ = m.T0[b3].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	g0 = Fn8715(m, gZ, 2)
	a = m.M
	if !(dx <= g0) {
		b4 = 0
		cp = b4
		cq = b4
		cr = dx
		cs = k
		ct = i
		aD = ah
		cu = 776
		cv = E
		cw = b4
		goto A
	}
	dy = *(*int32)(unsafe.Add(a, uint32(i)))
	if !(dy <= 1073741823) {
		c = ah
		e = E
		goto i
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dz
	if dz != 0 {
		c = ah
		e = E
		goto i
	}
	dA = ah
	dB = i
	dC = E
	goto al
aX:
	if dG != 1 {
		goto bg
	}
	dH = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[378])))
	b5 = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[383])))
	g4 = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, g3, b5, g4)
	a = m.M
	if ai == 0 {
		goto bh
	}
	dI = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dI {
		q = ai
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = dI + 1
	q = ai
aq:
	g8 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	g9 = m.G28
	if g8 == g9 {
		goto bi
	}
	P = 0
	aj = q
	dP = b + 164
	dQ = -2147483647
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = P
	d = Fn8545(m, aj, dP, dQ)
	a = m.M
	if P == 0 {
		goto J
	}
	dR = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dR {
		goto J
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dS
	if dS != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
J:
	dT = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dT {
		goto ar
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dU
	if dU != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ar:
	dV = 0
	if d != 0 {
		goto bk
	}
	ak = 0
	aF = dV
	aG = ak
	aH = 778
	aI = ak
	aJ = ak
	aK = ak
	aL = ak
	goto b
as:
	hH = m.G11
	if o == hH {
		goto at
	}
	hI = m.G12
	if o == hI {
		goto at
	}
	hJ = m.G5
	if o != hJ {
		goto bl
	}
at:
	hK = m.G11
	eR = base.B2i32(o == hK)
	goto ac
bg:
	hD = m.G5
	eL = *(*int32)(unsafe.Add(a, uint32(hD)))
	if 1073741823 < eL {
		goto bm
	}
	hE = m.G5
	*(*int32)(unsafe.Add(a, uint32(hE))) = eL + 1
bm:
	eM = *(*int32)(unsafe.Add(a, uint32(e)))
	hF = m.G5
	if 1073741823 < eM {
		eN = hF
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = eM + 1
	hG = m.G5
	eN = hG
bn:
	ci = 0
	y = e
	au = eN
	I = ci
	J = ci
	K = ci
	L = 0
	goto as
bh:
	dJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dJ == 0 {
		goto bo
	}
	g5 = m.G15
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	g7 = m.Env.PyErr_GivenExceptionMatches(m, dJ, g6)
	a = m.M
	if g7 == 0 {
		goto Y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bo:
	dK = Fn8562(m, b5)
	a = m.M
	if dK == 0 {
		goto Y
	}
	q = dK
	goto aq
bi:
	b6 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	dL = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < dL {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = dL + 1
bp:
	dM = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < dM {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = dM + 1
bq:
	dN = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dN {
		goto au
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dO
	if dO != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
au:
	P = b7
	aj = b6
	dP = b + 160
	dQ = 2
	goto bj
bk:
	dW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ha = m.G21
	if dW == ha {
		goto br
	}
	hb = m.G20
	if dW != hb {
		goto bs
	}
	dX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dX != 5 {
		al = dX
		goto av
	}
	dY = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(dY)))
	dZ = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < dZ {
		b8 = dY
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = dZ + 1
	hc = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b8 = hc
bt:
	bn = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < d0 {
		b9 = b8
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = d0 + 1
	hd = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b9 = hd
bu:
	bo = *(*int32)(unsafe.Add(a, uint32(b9)+8))
	d1 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < d1 {
		ca = b9
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = d1 + 1
	he = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ca = he
bv:
	bp = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	d2 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < d2 {
		d3 = ca
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = d2 + 1
	hf = *(*int32)(unsafe.Add(a, uint32(d)+12))
	d3 = hf
bw:
	cb = *(*int32)(unsafe.Add(a, uint32(d3)+16))
	d4 = *(*int32)(unsafe.Add(a, uint32(cb)))
	if d4 <= 1073741823 {
		cd = cb
		ee = bo
		ef = bn
		eg = bm
		eh = bp
		ei = d4
		goto aw
	}
	am = cb
	an = bo
	ao = bn
	ap = bm
	aq = bp
ax:
	ej = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ej {
		H = am
		u = an
		v = ao
		w = ap
		x = aq
		goto j
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ek
	if ek == 0 {
		eq = am
		er = d
		es = an
		et = ao
		eu = ap
		ev = aq
		goto ay
	}
	H = am
	u = an
	v = ao
	w = ap
	x = aq
j:
	ew = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[378])))
	cf = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[384])))
	hw = *(*int32)(unsafe.Add(a, uint32(cf)+12))
	as = m.Env.X_PyDict_GetItem_KnownHash(m, hv, cf, hw)
	a = m.M
	if as == 0 {
		goto bx
	}
	ex = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ex {
		r = as
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = ex + 1
	r = as
az:
	hA = *(*int32)(unsafe.Add(a, uint32(r)+4))
	hB = m.G28
	if hA == hB {
		goto by
	}
	eE = b + 160 | 4
	at = r
	eF = -2147483643
	S = 0
bz:
	hC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = hC
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = S
	eG = Fn8545(m, at, eE, eF)
	a = m.M
	if S == 0 {
		goto K
	}
	eH = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eH {
		goto K
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eI
	if eI != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
K:
	eJ = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < eJ {
		goto aA
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = eK
	if eK != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aA:
	if eG != 0 {
		y = eG
		au = H
		I = u
		J = v
		K = w
		L = x
		goto as
	}
	aF = 0
	aG = H
	aH = 779
	aI = u
	aJ = v
	aK = w
	aL = x
	goto b
ay:
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
	H = eq
	u = es
	v = et
	w = eu
	x = ev
	goto j
bs:
	g = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if g != 0 {
		goto bA
	}
	A = c
	B = d
	C = e
	D = 778
	goto a
aw:
	*(*int32)(unsafe.Add(a, uint32(cd))) = ei + 1
	am = cd
	an = ee
	ao = ef
	ap = eg
	aq = eh
	goto ax
bB:
	bq = *(*int32)(unsafe.Add(a, uint32(d)+16))
	d9 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < d9 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = d9 + 1
bC:
	br = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ea = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ea {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = ea + 1
bD:
	bs = *(*int32)(unsafe.Add(a, uint32(d)+24))
	eb = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < eb {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = eb + 1
bE:
	bt = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ec = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < ec {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = ec + 1
bF:
	cc = *(*int32)(unsafe.Add(a, uint32(d)+32))
	ed = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741824 <= ed {
		am = cc
		an = bs
		ao = br
		ap = bq
		aq = bt
		goto ax
	}
	cd = cc
	ee = bs
	ef = br
	eg = bq
	eh = bt
	ei = ed
	goto aw
av:
	if al < 6 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 5
	hg = m.G1
	hh = m.G38
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	hj = m.Env.PyErr_Format(m, hi, hg+88972, b)
	a = m.M
	A = c
	B = d
	C = e
	D = 778
	goto a
br:
	d5 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if d5 == 5 {
		goto bB
	}
	al = d5
	goto av
bG:
	d6 = 778
	if al < 0 {
		A = c
		B = d
		C = e
		D = d6
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = al
	d7 = m.G1
	if al == 1 {
		goto bH
	}
	d8 = 18628
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d7 + d8
	hk = m.G38
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	hm = m.Env.PyErr_Format(m, hl, d7+37992, b+16)
	a = m.M
	A = c
	B = d
	C = e
	D = d6
	goto a
bH:
	d8 = 89434
	goto bI
bA:
	el = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < el {
		goto aB
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = em
	if em != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aB:
	hn = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(ho)+112))
	F = m.T0[Q].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if F == 0 {
		bu = 0
		aA = bu
		aB = hn + 18628
		U = bu
		V = bu
		W = bu
		goto c
	}
	hp = m.G1
	ce = 0
	t = m.T0[Q].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if t == 0 {
		en = 0
		aA = 1
		aB = hp + 89434
		U = en
		V = en
		W = ce
		goto c
	}
	hq = m.G1
	G = m.T0[Q].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if G == 0 {
		aA = 2
		aB = hq + 18628
		U = 0
		V = t
		W = ce
		goto c
	}
	hr = m.G1
	R = m.T0[Q].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if R == 0 {
		aA = 3
		aB = hr + 18628
		U = G
		V = t
		W = ce
		goto c
	}
	hs = m.G1
	ar = m.T0[Q].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if ar == 0 {
		aA = 4
		aB = hs + 18628
		U = G
		V = t
		W = R
		goto c
	}
	ht = m.T0[Q].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	hu = Fn8715(m, ht, 5)
	a = m.M
	if !(0 <= hu) {
		cp = c
		cq = ar
		cr = g
		cs = e
		ct = G
		aD = t
		cu = 778
		cv = F
		cw = R
		goto A
	}
	eo = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eo {
		H = ar
		u = G
		v = t
		w = F
		x = R
		goto j
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ep
	if ep != 0 {
		H = ar
		u = G
		v = t
		w = F
		x = R
		goto j
	}
	eq = ar
	er = g
	es = G
	et = t
	eu = F
	ev = R
	goto ay
bx:
	ey = m.Env.PyErr_Occurred(m)
	a = m.M
	if ey == 0 {
		goto bJ
	}
	hx = m.G15
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	hz = m.Env.PyErr_GivenExceptionMatches(m, ey, hy)
	a = m.M
	if hz == 0 {
		goto ab
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bJ:
	ez = Fn8562(m, cf)
	a = m.M
	if ez == 0 {
		goto ab
	}
	r = ez
	goto az
by:
	cg = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(r)+12))
	eA = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < eA {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = eA + 1
bK:
	eB = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < eB {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = eB + 1
bL:
	eC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eC {
		goto aC
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eD
	if eD != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aC:
	eE = b + 160
	at = cg
	eF = 6
	S = ch
	goto bz
bl:
	eO = 0
	eP = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if eO <= eP {
		eR = eP
		goto ac
	}
	cx = y
	cy = au
	cz = eO
	cA = 783
	cB = I
	cC = J
	cD = K
	cE = L
	goto z
C:
	fI = c
	bE = c
	fJ = n
	fK = 0
	fL = e
	fM = I
	fN = J
	fO = 784
	fP = L
	fQ = y
	fR = K
	goto T
aN:
	eY = m.Env.PyErr_Occurred(m)
	a = m.M
	if eY == 0 {
		goto bM
	}
	hU = m.G15
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	hW = m.Env.PyErr_GivenExceptionMatches(m, eY, hV)
	a = m.M
	if hW == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bM:
	eZ = Fn8562(m, ck)
	a = m.M
	if eZ == 0 {
		goto C
	}
	s = eZ
	goto ad
aO:
	cl = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(s)+12))
	e0 = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < e0 {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = e0 + 1
bN:
	e1 = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < e1 {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = e1 + 1
bO:
	e2 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < e2 {
		goto aD
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = e3
	if e3 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aD:
	aw = cl
	e4 = b + 160
	T = cm
	e5 = 3
	goto aP
aQ:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+8))
	az = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fa = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fa {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = fa + 1
bP:
	fb = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < fb {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = fb + 1
bQ:
	cn = 2
	co = b + 160
	fc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fc {
		bw = co
		bx = cn
		z = az
		N = ay
		goto D
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fd
	if fd != 0 {
		bw = co
		bx = cn
		z = az
		N = ay
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	bw = co
	bx = cn
	z = az
	N = ay
	goto D
aR:
	h1 = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[385])))
	h2 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(h2)+76))
	if fl == 0 {
		goto bR
	}
	h3 = m.T0[fl].(func(*base.Module, int32, int32, int32) int32)(m, l, fk, o)
	a = m.M
	fm = h3
bS:
	if 0 <= fm {
		goto bT
	}
	cx = y
	cy = n
	cz = l
	cA = 785
	cB = I
	cC = J
	cD = K
	cE = L
	goto z
bR:
	h4 = m.Env.PyObject_SetAttr(m, l, fk, o)
	a = m.M
	fm = h4
	goto bS
bT:
	fn = *(*int32)(unsafe.Add(a, uint32(l)))
	if !(fn <= 1073741823) {
		ab = c
		bG = y
		bH = n
		bI = l
		bJ = e
		bK = I
		bL = J
		bM = K
		bN = l
		bO = L
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = fn + 1
	ab = c
	bG = y
	bH = n
	bI = l
	bJ = e
	bK = I
	bL = J
	bM = K
	bN = l
	bO = L
	goto f
aJ:
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fu
	j = 0
	if fu != 0 {
		aW = A
		aX = j
		aY = j
		aZ = C
		a0 = j
		a1 = j
		bF = D
		a2 = j
		a3 = j
		goto g
	}
	fW = A
	fX = B
	fY = j
	fZ = C
	f0 = D
	f1 = j
	f2 = j
	f3 = j
	f4 = j
	f5 = j
	goto R
aH:
	fB = 89434
	goto aI
}
func Fn9763(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ff, c, bQ, fg, bi, bj, bR, bk, bS, fh, fi, bT, fj, aR, bU, bl int32
	var fk, aS, fl, fm, fn, aT, bV, bW, aU, bX, bm, bn, bY, fo, aV, bZ int32
	var d, b, b0, fp, b1, fq, b2, fr, an, fs, b3, b4, b5, ft, fu, fv int32
	var aW, b6, b7, b8, fw, u, fx, fy, fz, fA, b9, ca, cb, cc, cd, bo int32
	var fB, fC, aX, fD, fE, aG, ao, ce, cf, fF, bp, fG, fH, cg, fI, ch int32
	var fJ, ci, fK, fL, y, fM, cj, fN, ck, fO, fP, O, cl, cm, bq, fQ int32
	var cn, co, aH, fR, aY, cp, cq, cr, cs, ct, cu, cv, cw, cx, fS, cy int32
	var fT, fU, cz, cA, cB, cC, cD, fV, cE, fW, fX, cF, cG, g, fY, cH int32
	var fZ, cI, f0, f1, t, f2, f3, f4, f5, br, cJ, cK, cL, cM, cN, cO int32
	var cP, f6, cQ, f7, cR, f8, f9, ap, bs, ga, gb, aq, cS, cT, cU, cV int32
	var aZ, cW, cX, cY, cZ, c0, c1, c2, c3, gc, c4, gd, c5, ge, gf, ae int32
	var c6, e, c7, c8, gg, c9, gh, da, gi, gj, af, db, dc, dd, de, ar int32
	var bt, df, dg, dh, gk, a0, gl, a1, gm, gn, v, gp, di, gq, dj, gr int32
	var gs, B, dk, bu, gt, dl, gu, aI, gv, ag, dm, dn, do, dp, dq, dr int32
	var gw, ds, gx, dt, gy, gz, du, dv, dw, dx, gA, gB, ah, dy, dz, dA int32
	var as, dB, w, dC, dD, dE, dF, dG, dH, dI, dJ, gC, dK, gD, dL, gE int32
	var gF, z, gG, dM, gH, dN, gI, gJ, P, dO, dP, dQ, bv, gK, dR, dS int32
	var aJ, gL, aK, dT, dU, dV, dW, dX, dY, dZ, d0, d1, gM, d2, gN, gO int32
	var d3, d4, d5, d6, d7, gP, d8, gQ, gR, d9, ea, eb, bw, gS, gT, ec int32
	var f, ed, h, Q, gU, ee, gV, ef, gW, gX, x, gY, gZ, g0, g1, eg int32
	var eh, ei, ej, ek, g2, g3, i, el, em, en, eo, ep, eq, at, er, es int32
	var et, g4, eu, g5, ev, g6, g7, ew, g8, ex, g9, ey, ha, hb, ez, au int32
	var av, eA, eB, eC, eD, eE, aL, eF, eG, eH, aw, a2, eI, eJ, eK, eL int32
	var hc, hd, eM, ax, bx, eN, eO, by, ay, ai, az, aA, eP, eQ, R, S int32
	var T, U, V, eR, bz, bA, bB, bC, bD, bE, bF, he, hf, hg, hh, hi int32
	var bG, bH, bI, eS, W, X, C, Y, Z, aa, eT, eU, aM, D, aB, E int32
	var F, G, H, I, eV, eW, bJ, bK, bL, bM, bN, bO, n, o, p, q int32
	var r, s, eX, eY, J, K, L, N, ab, eZ, e0, e1, bP, e2, hj, aC int32
	var aN, aD, aE, aO, aF, e3, a3, a4, a5, a6, j, k, l, e4, a7, a8 int32
	var a9, ba, bb, bc, bd, be, bf, e5, e6, aj, ak, al, am, e7, e8, ac int32
	var A, ad, e9, fa, bg, fb, fc, bh, fd, fe, aP, aQ int32
	var hk int64
	_, _, _, _ = fn, fs, fv, hi
	ff = m.G0
	c = ff - 112
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = 0
	bQ = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[386])))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = fg
	hk = *(*int64)(unsafe.Add(a, uint32(bQ)+uint32(_consts[387])))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = hk
	if l3 == 0 {
		goto y
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bi < 0 {
		goto n
	}
	if bi == 0 {
		goto y
	}
	switch l2 {
	case 0:
		goto z
	case 1:
		goto A
	case 2:
		goto aw
	default:
	}
ax:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = an + 58093
	fs = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto ay
	}
	b3 = an + 4318
az:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b3
	if l2 < 1 {
		goto aA
	}
	b4 = 2
aB:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b4
	if l2 < 1 {
		goto aC
	}
	b5 = an + 18628
aD:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b5
	ft = m.G13
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = m.Env.PyErr_Format(m, fu, an+88888, c)
	a = m.M
g:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if aW == 0 {
		goto o
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < b6 {
		goto o
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = b7
	if b7 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
o:
	b8 = m.G1
	Fn9467(m, b8+57942, 1089, b8+2593)
	a = m.M
	aP = 0
	aQ = c
h:
	m.G0 = aQ + 112
	return aP
B:
	if u != 0 {
		goto aE
	}
	j = 1093
	k = d
	l = 0
a:
	e4 = m.G1
	Fn9467(m, e4+57942, j, e4+2593)
	a = m.M
	a7 = 0
	a8 = k
	a9 = 0
	ba = l
C:
	if ba == 0 {
		aj = a7
		ak = c
		al = a8
		am = a9
		goto p
	}
	bb = a7
	bc = c
	bd = a8
	be = a9
	bf = ba
aF:
	e5 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < e5 {
		aj = bb
		ak = bc
		al = bd
		am = be
		goto p
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = e6
	if e6 != 0 {
		aj = bb
		ak = bc
		al = bd
		am = be
		goto p
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	aj = bb
	ak = bc
	al = bd
	am = be
p:
	if am == 0 {
		ac = aj
		A = ak
		ad = al
		goto i
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < e7 {
		ac = aj
		A = ak
		ad = al
		goto i
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = e8
	if e8 != 0 {
		ac = aj
		A = ak
		ad = al
		goto i
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	ac = aj
	A = ak
	ad = al
i:
	if ad == 0 {
		goto q
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < e9 {
		goto q
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fa
	if fa != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
q:
	bg = *(*int32)(unsafe.Add(a, uint32(A)+96))
	if bg == 0 {
		goto r
	}
	fb = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fb {
		goto r
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fc
	if fc != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
r:
	bh = *(*int32)(unsafe.Add(a, uint32(A)+100))
	if bh == 0 {
		aP = ac
		aQ = A
		goto h
	}
	fd = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fd {
		aP = ac
		aQ = A
		goto h
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = fe
	if fe != 0 {
		aP = ac
		aQ = A
		goto h
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	aP = ac
	aQ = A
	goto h
aG:
	fw = m.Env.PyObject_GetAttr(m, b, b1)
	a = m.M
	u = fw
	goto B
j:
	b = *(*int32)(unsafe.Add(a, uint32(c)+96))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = d
	b0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b0 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b0 + 1
aH:
	fp = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[388])))
	fq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(fq)+72))
	if b2 == 0 {
		goto aG
	}
	fr = m.T0[b2].(func(*base.Module, int32, int32) int32)(m, b, b1)
	a = m.M
	u = fr
	goto B
y:
	switch l2 + -1 {
	case 0:
		bm = 0
		goto D
	case 1:
		goto aI
	default:
		goto ax
	}
n:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if aT == 0 {
		goto g
	}
	bV = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bV {
		goto g
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = bW
	if bW != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	goto g
z:
	fh = m.G1
	fi = Fn9620(m, l3, l1+l2<<2, c+80, c+96, l2, bi, fh+58093)
	a = m.M
	if fi < 0 {
		goto n
	}
	bT = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if bT != 0 {
		bl = bT
		goto aJ
	}
	fj = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[389])))
	bU = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bU {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bU + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = aR
	bl = aR
aJ:
	if l2 != 0 {
		d = bl
		goto j
	}
	fk = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if fk != 0 {
		d = bl
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 1
	aS = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aS + 58093
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aS + 5029
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aS + 89434
	fl = m.G13
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	fn = m.Env.PyErr_Format(m, fm, aS+88888, c+48)
	a = m.M
	goto n
A:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)))
	bS = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < bS {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = bS + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = bk
	goto z
aw:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < bR {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = bR + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = bj
	goto A
D:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)))
	bY = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < bY {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = bY + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = bn
	if bm != 0 {
		d = bm
		goto j
	}
	fo = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[389])))
	bZ = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bZ {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bZ + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = aV
	d = aV
	goto j
aI:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bX {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bX + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = aU
	bm = aU
	goto D
ay:
	b3 = an + 5029
	goto az
aA:
	b4 = 1
	goto aB
aC:
	b5 = an + 89434
	goto aD
aE:
	fx = m.G11
	if u == fx {
		goto E
	}
	fy = m.G12
	if u == fy {
		goto E
	}
	fz = m.G5
	if u != fz {
		goto aQ
	}
E:
	fA = m.G11
	cb = base.B2i32(u == fA)
aR:
	cc = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cc {
		goto F
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cd
	if cd != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
F:
	if cb == 0 {
		goto aS
	}
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = bo
	fB = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[390])))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = fC
	aX = 1094
	fD = m.G38
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	aG = Fn9476(m, fE, c+84, -2147483647)
	a = m.M
	if aG == bo {
		j = aX
		k = d
		l = bo
		goto a
	}
	ao = 0
	Fn9517(m, aG, ao, ao, ao)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ce {
		j = aX
		k = d
		l = ao
		goto a
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = cf
	if cf != 0 {
		j = aX
		k = d
		l = ao
		goto a
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	j = aX
	k = d
	l = ao
	goto a
aT:
	a7 = 0
	a8 = K
	a9 = L
	ba = N
	goto C
k:
	a7 = a3
	a8 = a5
	a9 = a4
	ba = a6
	goto C
l:
	if 1073741823 < aN {
		a3 = aC
		a4 = aD
		a5 = aE
		a6 = aF
		goto k
	}
	e3 = aN + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = e3
	if e3 != 0 {
		a3 = aC
		a4 = aD
		a5 = aE
		a6 = aF
		goto k
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	a3 = aC
	a4 = aD
	a5 = aE
	a6 = aF
	goto k
G:
	hj = *(*int32)(unsafe.Add(a, uint32(bP)))
	aC = 0
	aN = hj
	aD = e0
	aE = e1
	aO = bP
	aF = e2
	goto l
c:
	eZ = m.G1
	Fn9467(m, eZ+57942, ab, eZ+2593)
	a = m.M
	if J == 0 {
		goto aT
	}
	e0 = L
	e1 = K
	bP = J
	e2 = N
	goto G
b:
	eX = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eX {
		J = n
		K = p
		L = q
		N = r
		ab = s
		goto c
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eY
	if eY != 0 {
		J = n
		K = p
		L = q
		N = r
		ab = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	J = n
	K = p
	L = q
	N = r
	ab = s
	goto c
H:
	if bK == 0 {
		J = bJ
		K = bL
		L = bM
		N = bN
		ab = bO
		goto c
	}
	n = bJ
	o = bK
	p = bL
	q = bM
	r = bN
	s = bO
	goto b
m:
	eV = *(*int32)(unsafe.Add(a, uint32(aB)))
	if eV <= 1073741823 {
		goto aU
	}
	if D != 0 {
		n = F
		o = D
		p = E
		q = G
		r = H
		s = I
		goto b
	}
	J = F
	K = E
	L = G
	N = H
	ab = I
	goto c
e:
	eT = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eT {
		goto I
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eU
	if eU != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
I:
	aM = 0
	if X == aM {
		bJ = aM
		bK = W
		bL = Y
		bM = aM
		bN = Z
		bO = aa
		goto H
	}
	D = W
	aB = X
	E = Y
	F = aM
	G = aM
	H = Z
	I = aa
	goto m
s:
	eS = 0
	W = bG
	X = eS
	C = bH
	Y = d
	Z = eS
	aa = bI
	goto e
aQ:
	b9 = 0
	ca = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if b9 <= ca {
		cb = ca
		goto aR
	}
	bG = b9
	bH = u
	bI = 1093
	goto s
aS:
	fF = m.G5
	if d == fF {
		goto J
	}
	bp = 0
	fG = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[391])))
	cg = Fn9673(m, d, fH)
	a = m.M
	if bp <= cg {
		goto aV
	}
	j = 1095
	k = d
	l = bp
	goto a
t:
	he = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = he
	hf = m.G1
	hg = m.G13
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	hi = m.Env.PyErr_Format(m, hh, hf+52105, c+32)
	a = m.M
	W = bz
	X = bA
	C = bB
	Y = bC
	Z = bE
	aa = bF
	goto e
K:
	bz = cl
	bA = O
	bB = y
	bC = d
	bD = cm
	bE = 0
	bF = 1096
	goto t
L:
	W = cn
	X = O
	C = y
	Y = d
	Z = 0
	aa = 1096
	goto e
d:
	eR = m.G1
	Fn9467(m, eR+57942, V, eR+2593)
	a = m.M
	e0 = R
	e1 = S
	bP = T
	e2 = U
	goto G
M:
	eQ = 0
	R = eQ
	S = d
	T = g
	U = eQ
	V = eP
	goto d
aW:
	gc = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[392])))
	gd = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(gd)+72))
	if c5 == 0 {
		goto aX
	}
	ge = m.T0[c5].(func(*base.Module, int32, int32) int32)(m, b, c4)
	a = m.M
	ae = ge
aY:
	if ae != 0 {
		goto aZ
	}
	j = 1103
	k = d
	l = bp
	goto a
J:
	fI = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[393])))
	fJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(fJ)+72))
	if ci == 0 {
		goto a0
	}
	fK = m.T0[ci].(func(*base.Module, int32, int32) int32)(m, b, ch)
	a = m.M
	y = fK
a1:
	if y != 0 {
		goto a2
	}
	j = 1096
	k = d
	l = 0
	goto a
aV:
	if cg == 0 {
		goto aW
	}
	goto J
a0:
	fL = m.Env.PyObject_GetAttr(m, b, ch)
	a = m.M
	y = fL
	goto a1
a2:
	fM = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[392])))
	fN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(fN)+72))
	if ck == 0 {
		goto a3
	}
	fO = m.T0[ck].(func(*base.Module, int32, int32) int32)(m, b, cj)
	a = m.M
	O = fO
a4:
	if O != 0 {
		goto a5
	}
	bG = 0
	bH = y
	bI = 1096
	goto s
a3:
	fP = m.Env.PyObject_GetAttr(m, b, cj)
	a = m.M
	O = fP
	goto a4
a5:
	cl = 0
	cm = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(cm)+56))
	if bq == cl {
		goto K
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	if fQ == 0 {
		goto K
	}
	cn = 0
	co = m.G5
	aH = m.Env.PySlice_New(m, O, co, co)
	a = m.M
	if aH == cn {
		goto L
	}
	fR = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	aY = m.T0[fR].(func(*base.Module, int32, int32) int32)(m, y, aH)
	a = m.M
	cp = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < cp {
		goto N
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = cq
	if cq != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
N:
	if aY == 0 {
		goto L
	}
	cr = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cr {
		goto O
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cs
	if cs != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
O:
	ct = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ct {
		goto P
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cu
	if cu != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
P:
	cv = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[394])))
	cx = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[393])))
	fS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(fS)+76))
	if cy == 0 {
		goto a6
	}
	fT = m.T0[cy].(func(*base.Module, int32, int32, int32) int32)(m, b, cx, cw)
	a = m.M
	cz = fT
a7:
	cA = 0
	if cA <= cz {
		goto a8
	}
	R = cA
	S = d
	T = aY
	U = 0
	V = 1097
	goto d
a6:
	fU = m.Env.PyObject_SetAttr(m, b, cx, cw)
	a = m.M
	cz = fU
	goto a7
a8:
	cB = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[391])))
	cD = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[392])))
	fV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(fV)+76))
	if cE == 0 {
		goto a9
	}
	fW = m.T0[cE].(func(*base.Module, int32, int32, int32) int32)(m, b, cD, cC)
	a = m.M
	cF = fW
ba:
	cG = 0
	if cG <= cF {
		goto bb
	}
	R = cG
	S = d
	T = aY
	U = 0
	V = 1098
	goto d
a9:
	fX = m.Env.PyObject_SetAttr(m, b, cD, cC)
	a = m.M
	cF = fX
	goto ba
bb:
	g = aY
u:
	fY = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[395])))
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(fZ)+72))
	if cI == 0 {
		goto bc
	}
	f0 = m.T0[cI].(func(*base.Module, int32, int32) int32)(m, b, cH)
	a = m.M
	t = f0
bd:
	if t != 0 {
		goto be
	}
	eP = 1099
	goto M
bf:
	c1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c1 {
		ac = g
		A = c
		ad = d
		goto i
	}
	c2 = c1 + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = c2
	c3 = 0
	aC = g
	aN = c2
	aD = c3
	aE = d
	aO = g
	aF = c3
	goto l
bc:
	f1 = m.Env.PyObject_GetAttr(m, b, cH)
	a = m.M
	t = f1
	goto bd
be:
	f2 = m.G11
	if t == f2 {
		goto Q
	}
	f3 = m.G12
	if t == f3 {
		goto Q
	}
	f4 = m.G5
	if t != f4 {
		goto bg
	}
Q:
	f5 = m.G11
	cM = base.B2i32(t == f5)
bh:
	cN = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cN {
		goto R
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cO
	if cO != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
R:
	if cM != 0 {
		goto bf
	}
	cP = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cP {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = cP + 1
bi:
	f6 = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[396])))
	f7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(f7)+72))
	if cR == 0 {
		goto bj
	}
	f8 = m.T0[cR].(func(*base.Module, int32, int32) int32)(m, b, cQ)
	a = m.M
	ap = f8
bk:
	if ap != 0 {
		goto bl
	}
	bs = 0
	D = bs
	aB = b
	E = d
	F = g
	G = bs
	H = bs
	I = 1100
	goto m
bg:
	br = 0
	cJ = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if br <= cJ {
		cM = cJ
		goto bh
	}
	cK = 1099
	cL = 0
	if t != 0 {
		n = g
		o = t
		p = d
		q = cL
		r = br
		s = cK
		goto b
	}
	J = g
	K = d
	L = cL
	N = br
	ab = cK
	goto c
bj:
	f9 = m.Env.PyObject_GetAttr(m, b, cQ)
	a = m.M
	ap = f9
	goto bk
bl:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = ap
	ga = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[397])))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = b
	aq = m.Env.PyObject_VectorcallMethod(m, gb, c+80, int32(-2147483646), int32(0))
	a = m.M
	cS = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cS {
		goto S
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = cT
	if cT != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
S:
	cU = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cU {
		goto T
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cV
	if cV != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
T:
	if aq == 0 {
		eP = 1100
		goto M
	}
	aZ = Fn9667(m, g, aq, 1)
	a = m.M
	if aZ == 0 {
		cW = 0
		n = g
		o = aq
		p = d
		q = cW
		r = cW
		s = 1100
		goto b
	}
	cX = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cX {
		goto U
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cY
	if cY != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
U:
	cZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cZ {
		g = aZ
		goto u
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c0
	if c0 != 0 {
		g = aZ
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	g = aZ
	goto u
aX:
	gf = m.Env.PyObject_GetAttr(m, b, c4)
	a = m.M
	ae = gf
	goto aY
aZ:
	c6 = 0
	e = Fn9667(m, d, ae, c6)
	a = m.M
	if e == 0 {
		bG = c6
		bH = ae
		bI = 1103
		goto s
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < c7 {
		goto V
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = c8
	if c8 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
V:
	gg = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[393])))
	gh = *(*int32)(unsafe.Add(a, uint32(b)+4))
	da = *(*int32)(unsafe.Add(a, uint32(gh)+72))
	if da == 0 {
		goto bm
	}
	gi = m.T0[da].(func(*base.Module, int32, int32) int32)(m, b, c9)
	a = m.M
	af = gi
bn:
	if af != 0 {
		goto bo
	}
	j = 1104
	k = d
	l = e
	goto a
bm:
	gj = m.Env.PyObject_GetAttr(m, b, c9)
	a = m.M
	af = gj
	goto bn
bo:
	db = m.Env.PyObject_Size(m, af)
	a = m.M
	if db == -1 {
		dc = 0
		n = dc
		o = af
		p = d
		q = dc
		r = e
		s = 1104
		goto b
	}
	dd = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dd {
		goto W
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = de
	if de != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
W:
	ar = m.Env.PyLong_FromSsize_t(m, db)
	a = m.M
	if ar == 0 {
		j = 1104
		k = d
		l = e
		goto a
	}
	bt = 0
	df = Fn9673(m, e, ar)
	a = m.M
	if !(bt <= df) {
		n = bt
		o = ar
		p = d
		q = 0
		r = e
		s = 1104
		goto b
	}
	dg = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dg {
		goto X
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dh
	if dh != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
X:
	gk = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[393])))
	gl = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(gl)+72))
	if df == 0 {
		goto bp
	}
	if a1 == 0 {
		goto bq
	}
	gm = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, b, a0)
	a = m.M
	v = gm
br:
	if v != 0 {
		goto bs
	}
	j = 1105
	k = d
	l = e
	goto a
Y:
	bz = v
	bA = 0
	bB = B
	bC = d
	bD = dk
	bE = e
	bF = 1105
	goto t
bp:
	if a1 == 0 {
		goto bt
	}
	gA = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, b, a0)
	a = m.M
	ah = gA
bu:
	if ah != 0 {
		goto bv
	}
	j = 1109
	k = d
	l = e
	goto a
bq:
	gn = m.Env.PyObject_GetAttr(m, b, a0)
	a = m.M
	v = gn
	goto br
bs:
	gp = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[392])))
	gq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(gq)+72))
	if dj == 0 {
		goto bw
	}
	gr = m.T0[dj].(func(*base.Module, int32, int32) int32)(m, b, di)
	a = m.M
	B = gr
bx:
	if B != 0 {
		goto by
	}
	n = bt
	o = v
	p = d
	q = 0
	r = e
	s = 1105
	goto b
bw:
	gs = m.Env.PyObject_GetAttr(m, b, di)
	a = m.M
	B = gs
	goto bx
by:
	dk = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(dk)+56))
	if bu == 0 {
		goto Y
	}
	gt = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	if gt == 0 {
		goto Y
	}
	dl = 1105
	gu = m.G5
	aI = m.Env.PySlice_New(m, B, e, gu)
	a = m.M
	if aI == 0 {
		W = v
		X = 0
		C = B
		Y = d
		Z = e
		aa = dl
		goto e
	}
	gv = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	ag = m.T0[gv].(func(*base.Module, int32, int32) int32)(m, v, aI)
	a = m.M
	dm = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dm {
		goto Z
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dn
	if dn != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
Z:
	if ag == 0 {
		W = v
		X = 0
		C = B
		Y = d
		Z = e
		aa = dl
		goto e
	}
	do = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < do {
		goto aa
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dp
	if dp != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aa:
	dq = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dq {
		goto ab
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dr
	if dr != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ab:
	gw = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[392])))
	gx = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(gx)+76))
	if dt == 0 {
		goto bz
	}
	gy = m.T0[dt].(func(*base.Module, int32, int32, int32) int32)(m, b, ds, e)
	a = m.M
	du = gy
bA:
	dv = 0
	if dv <= du {
		goto bB
	}
	R = dv
	S = d
	T = ag
	U = e
	V = 1106
	goto d
bz:
	gz = m.Env.PyObject_SetAttr(m, b, ds, e)
	a = m.M
	du = gz
	goto bA
bB:
	dw = *(*int32)(unsafe.Add(a, uint32(ag)))
	if !(dw <= 1073741823) {
		bb = ag
		bc = c
		bd = d
		be = 0
		bf = e
		goto aF
	}
	dx = dw + 1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dx
	aC = ag
	aN = dx
	aD = 0
	aE = d
	aO = ag
	aF = e
	goto l
bt:
	gB = m.Env.PyObject_GetAttr(m, b, a0)
	a = m.M
	ah = gB
	goto bu
bv:
	dy = m.Env.PyObject_Size(m, ah)
	a = m.M
	if dy != -1 {
		goto bC
	}
	dC = 0
	dD = ah
	dE = 1109
bD:
	dF = 0
	D = dC
	aB = dD
	E = d
	F = dF
	G = dF
	H = e
	I = dE
	goto m
bE:
	dG = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dG {
		goto ac
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dH
	if dH != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = w
	dI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dI {
		goto ad
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dJ
	if dJ != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ad:
	gC = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[393])))
	gD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(gD)+72))
	if dL == 0 {
		goto bF
	}
	gE = m.T0[dL].(func(*base.Module, int32, int32) int32)(m, b, dK)
	a = m.M
	z = gE
bG:
	if z != 0 {
		goto bH
	}
	j = 1110
	k = w
	l = e
	goto a
bC:
	dz = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dz {
		goto ae
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dA
	if dA != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ae:
	as = m.Env.PyLong_FromSsize_t(m, dy)
	a = m.M
	if as == 0 {
		j = 1109
		k = d
		l = e
		goto a
	}
	dB = 0
	w = Fn9761(m, e, as, dB)
	a = m.M
	if w != 0 {
		goto bE
	}
	dC = dB
	dD = as
	dE = 1109
	goto bD
bF:
	gF = m.Env.PyObject_GetAttr(m, b, dK)
	a = m.M
	z = gF
	goto bG
bH:
	gG = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[392])))
	gH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(gH)+72))
	if dN == 0 {
		goto bI
	}
	gI = m.T0[dN].(func(*base.Module, int32, int32) int32)(m, b, dM)
	a = m.M
	P = gI
bJ:
	if P != 0 {
		goto bK
	}
	dO = 0
	W = dO
	X = dO
	C = z
	Y = w
	Z = e
	aa = 1110
	goto e
bI:
	gJ = m.Env.PyObject_GetAttr(m, b, dM)
	a = m.M
	P = gJ
	goto bJ
bK:
	dP = 0
	dQ = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(dQ)+56))
	if bv == dP {
		goto af
	}
	gK = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	if gK == 0 {
		goto af
	}
	dR = 0
	dS = m.G5
	aJ = m.Env.PySlice_New(m, P, dS, dS)
	a = m.M
	if aJ == dR {
		goto ag
	}
	gL = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	aK = m.T0[gL].(func(*base.Module, int32, int32) int32)(m, z, aJ)
	a = m.M
	dT = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dT {
		goto ah
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dU
	if dU != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
ah:
	if aK == 0 {
		goto ag
	}
	dV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dV {
		goto ai
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dW
	if dW != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ai:
	dX = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dX {
		goto aj
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dY
	if dY != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aj:
	dZ = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[394])))
	d1 = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[393])))
	gM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(gM)+76))
	if d2 == 0 {
		goto bL
	}
	gN = m.T0[d2].(func(*base.Module, int32, int32, int32) int32)(m, b, d1, d0)
	a = m.M
	d3 = gN
bM:
	d4 = 0
	if d4 <= d3 {
		goto bN
	}
	R = d4
	S = w
	T = aK
	U = e
	V = 1111
	goto d
af:
	bz = dP
	bA = P
	bB = z
	bC = w
	bD = dQ
	bE = e
	bF = 1110
	goto t
ag:
	W = dR
	X = P
	C = z
	Y = w
	Z = e
	aa = 1110
	goto e
bL:
	gO = m.Env.PyObject_SetAttr(m, b, d1, d0)
	a = m.M
	d3 = gO
	goto bM
bN:
	d5 = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[391])))
	d7 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[392])))
	gP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(gP)+76))
	if d8 == 0 {
		goto bO
	}
	gQ = m.T0[d8].(func(*base.Module, int32, int32, int32) int32)(m, b, d7, d6)
	a = m.M
	d9 = gQ
bP:
	ea = 0
	if ea <= d9 {
		goto bQ
	}
	R = ea
	S = w
	T = aK
	U = e
	V = 1112
	goto d
bO:
	gR = m.Env.PyObject_SetAttr(m, b, d7, d6)
	a = m.M
	d9 = gR
	goto bP
bQ:
	eb = 0
	bw = 1113
	gS = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[391])))
	ec = Fn9666(m, w, gT)
	a = m.M
	if eb <= ec {
		goto bR
	}
	ay = eb
	ai = w
	az = aK
	aA = bw
f:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = ai
	R = ay
	S = ai
	T = az
	U = e
	V = aA
	goto d
bR:
	f = w
	ed = ec
	h = aK
	Q = 0
bS:
	if ed == 0 {
		goto ak
	}
	gU = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[395])))
	gV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(gV)+72))
	if ef == 0 {
		goto bT
	}
	gW = m.T0[ef].(func(*base.Module, int32, int32) int32)(m, b, ee)
	a = m.M
	x = gW
bU:
	if x == 0 {
		en = bw
		goto bV
	}
	gY = m.G11
	if x == gY {
		goto al
	}
	gZ = m.G12
	if x == gZ {
		goto al
	}
	g0 = m.G5
	if x != g0 {
		goto bW
	}
al:
	g1 = m.G11
	eh = base.B2i32(x == g1)
bX:
	ei = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ei {
		goto am
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ej
	if ej != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
am:
	if eh != 0 {
		goto ak
	}
	ek = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ek {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ek + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = f
	g2 = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[397])))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = b
	i = m.Env.PyObject_VectorcallMethod(m, g3, c+80, int32(-2147483646), int32(0))
	a = m.M
	el = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < el {
		goto an
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = em
	if em != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
an:
	if i != 0 {
		goto bZ
	}
	en = 1114
bV:
	ay = Q
	ai = f
	az = h
	aA = en
	goto f
ao:
	ay = i
	ai = f
	az = h
	aA = 1115
	goto f
v:
	R = i
	S = f
	T = h
	U = e
	V = by
	goto d
ap:
	eN = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < eN {
		a3 = ax
		a4 = bx
		a5 = f
		a6 = e
		goto k
	}
	eO = eN + 1
	*(*int32)(unsafe.Add(a, uint32(ax))) = eO
	aC = ax
	aN = eO
	aD = bx
	aE = f
	aO = ax
	aF = e
	goto l
w:
	ax = eA
	bx = i
	goto ap
aq:
	ay = i
	ai = f
	az = aL
	aA = 1121
	goto f
b0:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = f
	n = h
	o = at
	p = f
	q = i
	r = e
	s = 1115
	goto b
b1:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = f
	bJ = h
	bK = x
	bL = f
	bM = Q
	bN = e
	bO = 1113
	goto H
b2:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = f
	D = 0
	aB = aw
	E = f
	F = aL
	G = i
	H = e
	I = 1121
	goto m
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = f
	ax = h
	bx = Q
	goto ap
b3:
	ay = i
	ai = a2
	az = aL
	aA = bw
	goto f
bT:
	gX = m.Env.PyObject_GetAttr(m, b, ee)
	a = m.M
	x = gX
	goto bU
bZ:
	if Q == 0 {
		goto x
	}
	eo = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eo {
		goto x
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ep
	if ep != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
x:
	eq = m.Env.PyObject_Size(m, i)
	a = m.M
	if eq == -1 {
		goto ao
	}
	at = m.Env.PyLong_FromSsize_t(m, eq)
	a = m.M
	if at == 0 {
		goto ao
	}
	er = Fn9673(m, f, at)
	a = m.M
	if er < 0 {
		goto b0
	}
	es = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < es {
		goto ar
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = et
	if et != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ar:
	if er == 0 {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = f
	g4 = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[393])))
	g5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(g5)+76))
	if ev == 0 {
		goto b5
	}
	g6 = m.T0[ev].(func(*base.Module, int32, int32, int32) int32)(m, b, eu, i)
	a = m.M
	ew = g6
b6:
	if 0 <= ew {
		goto b7
	}
	by = 1116
	goto v
bW:
	eg = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	if eg < 0 {
		goto b1
	}
	eh = eg
	goto bX
b4:
	aL = Fn9667(m, h, i, 1)
	a = m.M
	if aL != 0 {
		goto b8
	}
	ay = i
	ai = f
	az = h
	aA = 1120
	goto f
b5:
	g7 = m.Env.PyObject_SetAttr(m, b, eu, i)
	a = m.M
	ew = g7
	goto b6
b7:
	g8 = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[392])))
	g9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ey = *(*int32)(unsafe.Add(a, uint32(g9)+76))
	if ey == 0 {
		goto b9
	}
	ha = m.T0[ey].(func(*base.Module, int32, int32, int32) int32)(m, b, ex, f)
	a = m.M
	ez = ha
ca:
	if 0 <= ez {
		goto cb
	}
	by = 1117
	goto v
b9:
	hb = m.Env.PyObject_SetAttr(m, b, ex, f)
	a = m.M
	ez = hb
	goto ca
cb:
	au = 0
	av = Fn9629(m, i, au, au, au, c+108, au, au, au)
	a = m.M
	if av == 0 {
		by = 1118
		goto v
	}
	eA = Fn9667(m, h, av, 1)
	a = m.M
	if eA == 0 {
		n = h
		o = av
		p = f
		q = i
		r = e
		s = 1118
		goto b
	}
	eB = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eB {
		goto as
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = eC
	if eC != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
as:
	eD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eD {
		goto w
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eE
	if eE != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto w
b8:
	eF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eF {
		goto at
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eG
	if eG != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
at:
	eH = m.Env.PyObject_Size(m, i)
	a = m.M
	if eH == -1 {
		goto aq
	}
	aw = m.Env.PyLong_FromSsize_t(m, eH)
	a = m.M
	if aw == 0 {
		goto aq
	}
	a2 = Fn9761(m, f, aw, 1)
	a = m.M
	if a2 == 0 {
		goto b2
	}
	eI = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < eI {
		goto au
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = eJ
	if eJ != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
au:
	eK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eK {
		goto av
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eL
	if eL != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
av:
	hc = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[391])))
	eM = Fn9666(m, a2, hd)
	a = m.M
	if 0 <= eM {
		f = a2
		ed = eM
		h = aL
		Q = i
		goto bS
	}
	goto b3
aU:
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = eW
	if eW == 0 {
		goto cc
	}
	if D != 0 {
		n = F
		o = D
		p = E
		q = G
		r = H
		s = I
		goto b
	}
	J = F
	K = E
	L = G
	N = H
	ab = I
	goto c
cc:
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	if D != 0 {
		n = F
		o = D
		p = E
		q = G
		r = H
		s = I
		goto b
	}
	J = F
	K = E
	L = G
	N = H
	ab = I
	goto c
}
