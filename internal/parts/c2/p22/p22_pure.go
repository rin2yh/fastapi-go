//go:build !arm64 && !amd64

package p22

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p21"
	"unsafe"
)

func Fn892(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ek, b, a9, el, ag, ba, aI, bb, aJ, bc, em, en, aK, bd, aL, be int32
	var ah, eo, ep, eq, er, es, bf, aM, aN, bg, et, bh, bi, aO, J, K int32
	var eu, ev, ew, ex, bj, bk, c, ai, bl, ey, aP, ez, W, bm, bn, eA int32
	var eB, eC, bo, h, eD, bp, eE, bq, eF, eG, o, aQ, aR, eH, br, eI int32
	var bs, eJ, eK, w, bt, eL, bu, eM, bv, eN, eO, aj, eP, eQ, aS, aT int32
	var bw, bx, by, bz, A, L, bA, bB, eR, X, bC, eS, bD, bE, bF, bG int32
	var bH, bI, aU, bJ, bK, aV, bL, bM, bN, bO, e, ak, bP, bQ, bR, bS int32
	var al, eT, eU, N, eV, bT, bU, eW, bV, eX, bW, eY, eZ, l, e0, bX int32
	var bY, B, e1, bZ, b0, e2, e3, b1, d, b2, e4, b3, b4, C, b5, b6 int32
	var b7, am, e5, b8, D, e6, an, ao, b9, ca, cb, cc, O, Y, cd, ce int32
	var cf, ap, cg, ch, ci, cj, ck, cl, cm, cn, co, aq, e7, aW, E, e8 int32
	var cp, aX, cq, aY, cr, e9, F, f, g, cs, fa, aZ, fb, Z, ct, cu int32
	var fc, fd, fe, a0, G, ff, cv, fg, cw, fh, fi, n, ar, cx, cy, fj int32
	var cz, fk, cA, fl, fm, H, fn, fo, as, a1, cB, cC, cD, cE, aa, P int32
	var cF, cG, I, cH, cI, cJ, cK, cL, cM, cN, fp, cO, fq, cP, fr, fs int32
	var cQ, cR, cS, ft, cT, fu, cU, fv, fw, x, fx, cV, fy, cW, fz, fA int32
	var cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, fB, c7, fC, c8, fD, fE int32
	var fF, c9, fG, fH, fI, fJ, Q, da, db, dc, dd, fK, fL, a2, a3, de int32
	var df, p, at, dg, dh, ab, au, di, dj, av, dk, dl, dm, R, S, T int32
	var U, fM, dn, fN, fO, fP, do, fQ, fR, fS, fT, i, dp, dq, dr, ds int32
	var fU, fV, fW, fX, fY, a4, dt, du, fZ, a5, dv, dw, dx, dy, dz, dA int32
	var dB, dC, dD, aw, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, ax int32
	var dP, dQ, dR, dS, ac, ay, dT, dU, j, k, a6, ad, q, r, s, t int32
	var u, v, az, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, V, y, aA int32
	var d5, d6, aB, d7, d8, d9, f0, a7, aC, a8, ea, z, aD, eb, ec, aE int32
	var ed, ee, ae, aF, f1, f2, f3, aG, ef, eg, aH, eh, ei, ej, af int32
	var f4 int64
	_, _ = eq, f3
	ek = m.G0
	b = ek - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	a9 = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = el
	f4 = *(*int64)(unsafe.Add(a, uint32(a9)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f4
	if l3 == 0 {
		goto L
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ag < 0 {
		goto g
	}
	if ag == 0 {
		goto L
	}
	ba = l1 + l2<<2
	switch l2 {
	case 0:
		goto av
	case 1:
		goto M
	case 2:
		goto aw
	default:
	}
ax:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ah + 86470
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ah + 27635
	eo = m.G15
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = m.Env.PyErr_Format(m, ep, ah+124861, b)
	a = m.M
h:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aH == 0 {
		goto m
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eh {
		goto m
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ei
	if ei != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
m:
	ej = m.G1
	Fn764(m, ej+86292, 233, ej+3943)
	a = m.M
	af = 0
i:
	m.G0 = b + 96
	return af
g:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aG == 0 {
		goto h
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ef {
		goto h
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eg
	if eg != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	goto h
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aF = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aF + 86470
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aF + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aF + 27635
	f1 = m.G15
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	f3 = m.Env.PyErr_Format(m, f2, aF+124861, b+32)
	a = m.M
	goto g
ay:
	ae = J + 2
	goto d
az:
	ae = J + 3
	goto d
j:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ai
	bl = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[2])))
	aP = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[3])))
	ez = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, ey, aP, ez)
	a = m.M
	if W == ai {
		goto aA
	}
	bm = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bm {
		h = W
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bm + 1
	h = W
N:
	eD = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[4])))
	eE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(eE)+72))
	if bq == 0 {
		goto aB
	}
	eF = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, c, bp)
	a = m.M
	o = eF
aC:
	aQ = 0
	if o != 0 {
		goto aD
	}
	aR = 0
	q = aR
	r = aQ
	s = h
	t = 235
	u = aR
	v = aR
e:
	az = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if az == 0 {
		goto n
	}
	dV = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dV {
		goto n
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dW
	if dW != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
n:
	if r == 0 {
		goto o
	}
	dX = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dX {
		goto o
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dY
	if dY != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
o:
	if s == 0 {
		goto p
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dZ {
		goto p
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = d0
	if d0 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	if u == 0 {
		goto q
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < d1 {
		goto q
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = d2
	if d2 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
q:
	if q == 0 {
		V = t
		y = v
		goto f
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < d3 {
		V = t
		y = v
		goto f
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = d4
	if d4 != 0 {
		V = t
		y = v
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	V = t
	y = v
f:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aA == 0 {
		goto r
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < d5 {
		goto r
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = d6
	if d6 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
r:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aB == 0 {
		goto s
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < d7 {
		goto s
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = d8
	if d8 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
s:
	d9 = m.G1
	Fn764(m, d9+86292, V, d9+3943)
	a = m.M
	if y != 0 {
		goto aE
	}
	z = 0
k:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aD == 0 {
		goto t
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eb {
		goto t
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ec
	if ec != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
t:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aE == 0 {
		af = z
		goto i
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ed {
		af = z
		goto i
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ee
	if ee != 0 {
		af = z
		goto i
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	af = z
	goto i
O:
	bf = (2 - l2) & 3
	if bf == 0 {
		aO = l2
		goto aF
	}
	aM = l2
	aN = b + 56 + l2<<2
	bg = bf
aG:
	et = *(*int32)(unsafe.Add(a, uint32(aN)))
	if et == 0 {
		ae = aM
		goto d
	}
	bh = aM + 1
	bi = bg + -1
	if bi != 0 {
		aM = bh
		aN = aN + 4
		bg = bi
		goto aG
	}
	aO = bh
aF:
	if uint32(l2+1) < 3 {
		goto j
	}
	J = aO
	K = b + 56 + aO<<2
aH:
	eu = *(*int32)(unsafe.Add(a, uint32(K)))
	if eu == 0 {
		ae = J
		goto d
	}
	ev = *(*int32)(unsafe.Add(a, uint32(K+4)))
	if ev != 0 {
		goto aI
	}
	ae = J + 1
	goto d
av:
	er = m.G1
	es = Fn852(m, l3, ba, b+64, b+56, l2, ag, er+86470)
	a = m.M
	if es < 0 {
		goto g
	}
	goto O
L:
	if l2 != 2 {
		goto ax
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	bd = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bd {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bd + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	be = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < be {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = be + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aL
	goto j
M:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bc = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bc {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bc + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aJ
	em = m.G1
	en = Fn852(m, l3, ba, b+64, b+56, l2, ag, em+86470)
	a = m.M
	if en < 0 {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto O
aw:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bb {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bb + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aI
	goto M
aI:
	ew = *(*int32)(unsafe.Add(a, uint32(K+8)))
	if ew == 0 {
		goto ay
	}
	ex = *(*int32)(unsafe.Add(a, uint32(K+12)))
	if ex == 0 {
		goto az
	}
	bj = J + 4
	if bj != 2 {
		J = bj
		K = K + 16
		goto aH
	}
	goto j
P:
	if 1073741823 < a7 {
		z = aC
		goto k
	}
	ea = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = ea
	if ea != 0 {
		z = aC
		goto k
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
	z = aC
	goto k
Q:
	ad = 0
	q = ad
	r = ad
	s = ad
	t = 234
	u = ad
	v = ad
	goto e
aA:
	bn = m.Env.PyErr_Occurred(m)
	a = m.M
	if bn == 0 {
		goto aN
	}
	eA = m.G22
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = m.Env.PyErr_GivenExceptionMatches(m, bn, eB)
	a = m.M
	if eC == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aN:
	bo = Fn767(m, aP)
	a = m.M
	if bo == 0 {
		goto Q
	}
	h = bo
	goto N
aB:
	eG = m.Env.PyObject_GetAttr(m, c, bp)
	a = m.M
	o = eG
	goto aC
aD:
	eH = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[5])))
	eI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(eI)+72))
	if bs == 0 {
		goto aO
	}
	eJ = m.T0[bs].(func(*base.Module, int32, int32) int32)(m, c, br)
	a = m.M
	w = eJ
aP:
	if w != 0 {
		goto aQ
	}
	bt = 0
	q = bt
	r = aQ
	s = h
	t = 236
	u = o
	v = bt
	goto e
aO:
	eK = m.Env.PyObject_GetAttr(m, c, br)
	a = m.M
	w = eK
	goto aP
aQ:
	eL = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[6])))
	eM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(eM)+72))
	if bv == 0 {
		goto aR
	}
	eN = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, c, bu)
	a = m.M
	aj = eN
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aj
	if aj != 0 {
		goto aT
	}
	q = w
	r = aQ
	s = h
	t = 237
	u = o
	v = 0
	goto e
aR:
	eO = m.Env.PyObject_GetAttr(m, c, bu)
	a = m.M
	aj = eO
	goto aS
aT:
	eP = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eQ = m.G12
	if eP == eQ {
		goto aU
	}
	A = 0
	L = h
	bA = b + 64 | 4
	bB = -2147483648
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = A
	eR = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = X
	if X == 0 {
		bP = w
		bQ = A
		bR = L
		bS = o
		goto aW
	}
	bC = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bC {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bC + 1
aX:
	eS = m.Env.PyObject_Vectorcall(m, L, bA, bB, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eS
	if A == 0 {
		goto u
	}
	bD = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bD {
		goto u
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bE
	if bE != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
u:
	bF = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bF {
		goto R
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bG
	if bG != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
R:
	bH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bH {
		goto S
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bI
	if bI != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
S:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bJ = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bJ {
		goto T
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = bK
	if bK != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	aV = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bL = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bL {
		goto U
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = bM
	if bM != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	bN = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bN {
		goto V
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bO
	if bO != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
V:
	e = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if e != 0 {
		goto aY
	}
	ak = 0
	bP = ak
	bQ = ak
	bR = ak
	bS = ak
aW:
	q = bP
	r = bQ
	s = bR
	t = 234
	u = bS
	v = 0
	goto e
aU:
	aS = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bw {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bw + 1
aZ:
	bx = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bx {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bx + 1
a0:
	by = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < by {
		goto W
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bz
	if bz != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
W:
	A = aT
	L = aS
	bA = b + 64
	bB = 1
	goto aV
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = al
	eT = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[8])))
	N = Fn757(m, eU, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = N
	if N == 0 {
		V = 239
		y = e
		goto f
	}
	eV = m.Env.PyObject_SetItem(m, bk, N, e)
	a = m.M
	if 0 <= eV {
		goto a1
	}
	j = al
	k = 239
a:
	a6 = 0
	q = j
	r = a6
	s = a6
	t = k
	u = a6
	v = e
	goto e
a1:
	bT = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bT {
		goto X
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bU
	if bU != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
X:
	eW = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[9])))
	eX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(eX)+72))
	if bW == 0 {
		goto a2
	}
	eY = m.T0[bW].(func(*base.Module, int32, int32) int32)(m, c, bV)
	a = m.M
	l = eY
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l
	if l != 0 {
		goto a4
	}
	V = 240
	y = e
	goto f
a2:
	eZ = m.Env.PyObject_GetAttr(m, c, bV)
	a = m.M
	l = eZ
	goto a3
a4:
	e0 = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[10])))
	B = m.Env.X_PyType_Lookup(m, bX, bY)
	a = m.M
	if B == 0 {
		goto a5
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(e1)+136))
	if bZ != 0 {
		goto a6
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b0 {
		d = B
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = b0 + 1
	d = B
Y:
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b2
	e4 = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[11])))
	C = m.Env.X_PyType_Lookup(m, b3, b4)
	a = m.M
	if C == b2 {
		goto a7
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+136))
	if b6 != 0 {
		goto a8
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b7 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = b7 + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	b8 = b5
	D = C
ba:
	e6 = m.G12
	if b8 == e6 {
		goto bb
	}
	O = 0
	Y = D
	cd = b + 68
	ce = -2147483648
bc:
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = O
	ap = Fn757(m, Y, cd, ce)
	a = m.M
	if O == cf {
		goto v
	}
	cg = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cg {
		goto v
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ch
	if ch != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	ci = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ci {
		goto Z
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cj
	if cj != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
Z:
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ck
	if ap == ck {
		goto w
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cl {
		goto aa
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cm
	if cm != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aa:
	cn = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cn {
		goto ab
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = co
	if co != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	aq = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	e7 = *(*int32)(unsafe.Add(a, uint32(aq)+92))
	aW = e7
bd:
	E = *(*int32)(unsafe.Add(a, uint32(aW)))
	if E == 0 {
		goto be
	}
	e8 = m.G5
	if E != e8 {
		goto bf
	}
be:
	cp = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	if cp != 0 {
		aW = cp
		goto bd
	}
	aX = 0
	F = aX
	f = aX
	g = aX
bg:
	cs = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[2])))
	aZ = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[12])))
	fb = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, fa, aZ, fb)
	a = m.M
	if Z == 0 {
		goto bh
	}
	ct = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ct {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ct + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Z
	G = Z
bj:
	ff = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[13])))
	fg = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(fg)+72))
	if cw == 0 {
		goto bk
	}
	fh = m.T0[cw].(func(*base.Module, int32, int32) int32)(m, G, cv)
	a = m.M
	n = fh
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = n
	ar = 243
	if n == 0 {
		p = ar
		goto b
	}
	cx = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cx {
		goto ac
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cy
	if cy != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ac:
	fj = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[14])))
	fk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(fk)+72))
	if cA == 0 {
		goto bm
	}
	fl = m.T0[cA].(func(*base.Module, int32, int32) int32)(m, c, cz)
	a = m.M
	H = fl
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	if H == 0 {
		p = ar
		goto b
	}
	fn = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fo = m.G12
	if fn == fo {
		goto bo
	}
	aa = n
	P = 0
	cF = b + 68
	cG = -2147483646
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	I = Fn757(m, aa, cF, cG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = I
	if P == 0 {
		goto x
	}
	cH = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cH {
		goto x
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cI
	if cI != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
x:
	cJ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cJ {
		goto ad
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cK
	if cK != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	cL = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cL {
		goto ae
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cM
	if cM != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ae:
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cN
	if I == cN {
		p = ar
		goto b
	}
	fp = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[14])))
	fq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(fq)+76))
	if cP == 0 {
		goto bq
	}
	fr = m.T0[cP].(func(*base.Module, int32, int32, int32) int32)(m, e, cO, I)
	a = m.M
	cQ = fr
br:
	if cQ < 0 {
		p = ar
		goto b
	}
	cR = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cR {
		goto af
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cS
	if cS != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
af:
	ft = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[15])))
	fu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(fu)+72))
	if cU == 0 {
		goto bs
	}
	fv = m.T0[cU].(func(*base.Module, int32, int32) int32)(m, c, cT)
	a = m.M
	x = fv
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = x
	if x != 0 {
		goto bu
	}
	ab = 244
l:
	au = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if au == 0 {
		goto y
	}
	di = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < di {
		goto y
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dj
	if dj != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
y:
	av = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if av == 0 {
		goto z
	}
	dk = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dk {
		goto z
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dl
	if dl != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
z:
	dm = m.G1
	Fn764(m, dm+86292, ab, dm+3943)
	a = m.M
	Fn871(m, aq, b+92, b+84, b+88)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	S = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S
	T = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = T
	U = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	if U == 0 {
		goto A
	}
	fM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(fM)+64))
	if dn != 0 {
		goto bv
	}
	fN = m.Env.PyObject_Call(m, d, U, int32(0))
	a = m.M
	i = fN
ag:
	dp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dp {
		goto ah
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dq
	if dq != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ah:
	dr = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dr {
		goto ai
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ds
	if ds != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ai:
	if i == 0 {
		goto A
	}
	fU = m.G18
	if i == fU {
		goto aj
	}
	fV = m.G17
	if i == fV {
		goto aj
	}
	fW = m.G5
	if i != fW {
		goto bw
	}
aj:
	fX = m.G18
	a4 = base.B2i32(i == fX)
bx:
	dt = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dt {
		goto ak
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = du
	if du != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ak:
	if a4 < 0 {
		goto A
	}
	if a4 != 0 {
		goto by
	}
	fZ = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn789(m, fZ, R, S, T)
	a = m.M
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a5
A:
	dO = *(*int32)(unsafe.Add(a, uint32(aq)+92))
	ax = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = F
	if ax == 0 {
		goto B
	}
	dP = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dP {
		goto B
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dQ
	if dQ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
B:
	if g == 0 {
		goto C
	}
	dR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dR {
		goto C
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dS
	if dS != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
C:
	ac = 0
	ay = 240
	if f == ac {
		j = ac
		k = ay
		goto a
	}
	dT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dT {
		j = ac
		k = ay
		goto a
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dU
	if dU != 0 {
		j = ac
		k = ay
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = ac
	k = ay
	goto a
a6:
	b1 = m.T0[bZ].(func(*base.Module, int32, int32, int32) int32)(m, B, l, bX)
	a = m.M
	if b1 != 0 {
		d = b1
		goto Y
	}
	j = al
	k = 240
	goto a
a5:
	e2 = m.G4
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	m.Env.PyErr_SetObject(m, e3, bY)
	a = m.M
	j = al
	k = 240
	goto a
c:
	dM = *(*int32)(unsafe.Add(a, uint32(e)))
	if dM <= 1073741823 {
		goto bz
	}
	z = e
	goto k
al:
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
	goto c
b:
	at = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if at == 0 {
		ab = p
		goto l
	}
	dg = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dg {
		ab = p
		goto l
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dh
	if dh != 0 {
		ab = p
		goto l
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	ab = p
	goto l
am:
	p = 243
	goto b
w:
	a2 = 0
	a3 = 240
	de = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < de {
		j = a2
		k = a3
		goto a
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = df
	if df != 0 {
		j = a2
		k = a3
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = a2
	k = a3
	goto a
a7:
	fK = m.G4
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	m.Env.PyErr_SetObject(m, fL, b4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	goto w
a8:
	am = m.T0[b6].(func(*base.Module, int32, int32, int32) int32)(m, C, l, b3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = am
	if am == 0 {
		goto w
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	b8 = e5
	D = am
	goto ba
bb:
	an = *(*int32)(unsafe.Add(a, uint32(D)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(D)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < b9 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = b9 + 1
bA:
	ca = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ca {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = ca + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ao
	cb = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cb {
		goto an
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cc
	if cc != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
an:
	O = an
	Y = ao
	cd = b + 64
	ce = 1
	goto bc
bf:
	cq = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cq {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = cq + 1
bC:
	aY = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cr {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = cr + 1
bD:
	e9 = m.Env.PyException_GetTraceback(m, E)
	a = m.M
	F = E
	f = e9
	g = aY
	goto bg
bh:
	cu = m.Env.PyErr_Occurred(m)
	a = m.M
	if cu == 0 {
		goto ao
	}
	fc = m.G22
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = m.Env.PyErr_GivenExceptionMatches(m, cu, fd)
	a = m.M
	if fe != 0 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	goto am
ao:
	a0 = Fn767(m, aZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a0
	if a0 == 0 {
		goto am
	}
	G = a0
	goto bj
bE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ao
bk:
	fi = m.Env.PyObject_GetAttr(m, G, cv)
	a = m.M
	n = fi
	goto bl
bm:
	fm = m.Env.PyObject_GetAttr(m, c, cz)
	a = m.M
	H = fm
	goto bn
bo:
	as = *(*int32)(unsafe.Add(a, uint32(n)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < cB {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = cB + 1
bF:
	cC = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cC {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = cC + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = as
	cD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cD {
		goto ap
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cE
	if cE != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ap:
	aa = as
	P = a1
	cF = b + 64
	cG = 3
	goto bp
bq:
	fs = m.Env.PyObject_SetAttr(m, e, cO, I)
	a = m.M
	cQ = fs
	goto br
bs:
	fw = m.Env.PyObject_GetAttr(m, c, cT)
	a = m.M
	x = fw
	goto bt
bu:
	fx = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[15])))
	fy = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(fy)+76))
	if cW == 0 {
		goto bH
	}
	fz = m.T0[cW].(func(*base.Module, int32, int32, int32) int32)(m, e, cV, x)
	a = m.M
	cX = fz
bI:
	if 0 <= cX {
		goto bJ
	}
	p = 244
	goto b
bH:
	fA = m.Env.PyObject_SetAttr(m, e, cV, x)
	a = m.M
	cX = fA
	goto bI
bJ:
	cY = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cY {
		goto aq
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cZ
	if cZ != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aq:
	c0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c0
	if g == c0 {
		goto D
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c1 {
		goto D
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c2
	if c2 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
D:
	if F == 0 {
		goto E
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < c3 {
		goto E
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = c4
	if c4 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
E:
	if f == 0 {
		goto F
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c5 {
		goto F
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c6
	if c6 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	fB = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[16])))
	fC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(fC)+64))
	if c8 != 0 {
		goto bK
	}
	fD = m.Env.PyObject_Call(m, d, c7, int32(0))
	a = m.M
	Q = fD
ar:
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
	if Q != 0 {
		goto bL
	}
	j = 0
	k = 240
	goto a
bK:
	fE = m.G1
	fF = m.Env.Py_EnterRecursiveCall(m, fE+12782)
	a = m.M
	if fF != 0 {
		goto at
	}
	c9 = m.T0[c8].(func(*base.Module, int32, int32, int32) int32)(m, d, c7, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if c9 != 0 {
		Q = c9
		goto ar
	}
	fG = m.Env.PyErr_Occurred(m)
	a = m.M
	if fG != 0 {
		goto at
	}
	fH = m.G1
	fI = m.G20
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	m.Env.PyErr_SetString(m, fJ, fH+51519)
	a = m.M
at:
	Q = 0
	goto ar
bL:
	dc = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dc {
		goto c
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dd
	if dd != 0 {
		goto c
	}
	dL = Q
	goto al
bv:
	fO = m.G1
	fP = m.Env.Py_EnterRecursiveCall(m, fO+12782)
	a = m.M
	if fP != 0 {
		goto au
	}
	do = m.T0[dn].(func(*base.Module, int32, int32, int32) int32)(m, d, U, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if do != 0 {
		i = do
		goto ag
	}
	fQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if fQ != 0 {
		goto au
	}
	fR = m.G1
	fS = m.G20
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	m.Env.PyErr_SetString(m, fT, fR+51519)
	a = m.M
au:
	i = 0
	goto ag
bw:
	fY = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	a4 = fY
	goto bx
by:
	if R == 0 {
		goto G
	}
	dv = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dv {
		goto G
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dw
	if dw != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
G:
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dx
	if S == dx {
		goto H
	}
	dy = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dy {
		goto H
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dz
	if dz != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
H:
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dA
	if T == dA {
		goto I
	}
	dB = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dB {
		goto I
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dC
	if dC != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
I:
	dD = *(*int32)(unsafe.Add(a, uint32(aq)+92))
	aw = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = F
	dE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dE
	if aw == dE {
		goto J
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dF {
		goto J
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dG
	if dG != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
J:
	if g == 0 {
		goto K
	}
	dH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dH {
		goto K
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dI
	if dI != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
K:
	if f == 0 {
		goto c
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dJ {
		goto c
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dK
	if dK != 0 {
		goto c
	}
	dL = f
	goto al
bz:
	dN = dM + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = dN
	a7 = dN
	aC = e
	a8 = e
	goto P
aE:
	f0 = *(*int32)(unsafe.Add(a, uint32(y)))
	a7 = f0
	aC = 0
	a8 = y
	goto P
}
func Fn6069(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var X, Hf, b, o4, o5, o6, Hg, jw, Hh, e1, o7, o8, Hi, Hj, Hk, o9 int32
	var jx, f2, Hl, Hm, jy, jz, pa, pb, jA, jB, jC, pc, pd, f3, f4, pe int32
	var Hn, Ho, Hp, f5, pf, pg, jD, ph, pi, pj, aq, jE, E, jF, pk, Hq int32
	var jG, Hr, e2, pl, pm, Hs, Ht, Hu, pn, jH, f6, Hv, po, Hw, pp, Hx int32
	var Hy, jI, pq, jJ, pr, ps, jK, Hz, HA, jL, jM, pt, pu, jN, jO, jP int32
	var pv, pw, f7, f8, HB, HC, HD, f9, px, py, pz, jQ, pA, pB, a3, ga int32
	var gb, H, pC, HE, pD, HF, pE, HG, HH, bB, pF, pG, HI, pH, HJ, HK int32
	var pI, HL, gc, pJ, pK, jR, pL, pM, e3, jS, HM, pN, pO, bC, HN, pP int32
	var pQ, HO, HP, pR, J, pS, HQ, pT, pU, pV, bD, pW, pX, pY, gd, HR int32
	var jT, pZ, HS, jU, jV, p0, p1, jW, jX, jY, p2, p3, ge, gf, p4, HT int32
	var HU, HV, gg, p5, p6, jZ, p7, p8, p9, gh, qa, qb, j0, qc, qd, qe int32
	var a4, bk, qf, e4, HW, j1, bE, HX, qg, j2, qh, j3, qi, HY, e5, aw int32
	var ax, HZ, qj, H0, qk, H1, H2, bF, gi, ql, H3, qm, H4, e6, qn, H5 int32
	var qo, H6, H7, H8, gj, qp, qq, j4, qr, qs, j5, qt, qu, qv, j6, H9 int32
	var qw, qx, bG, Ia, qy, qz, Ib, Ic, qA, Id, Ie, j7, qB, qC, ag, qD int32
	var If, qE, qF, qG, bH, qH, qI, qJ, gk, Ig, j8, qK, Ih, j9, ka, qL int32
	var qM, kb, kc, kd, qN, qO, gl, gm, qP, Ii, Ij, Ik, gn, qQ, qR, ke int32
	var qS, qT, qU, qV, kf, qW, qX, e7, Il, kg, bI, Im, qY, kh, qZ, ki int32
	var q0, In, bl, e8, bm, bf, q1, Io, q2, Ip, Iq, e9, gp, Ir, Is, kj int32
	var kk, q3, q4, kl, km, kn, q5, q6, gq, gr, It, Iu, Iv, Iw, q7, ko int32
	var q8, q9, ar, kp, ra, rb, rc, rd, Y, re, Ix, rf, rg, rh, d, Iy int32
	var Iz, bn, kq, IA, IB, IC, ID, ri, rj, IE, rk, gs, rl, rm, rn, IF int32
	var ro, kr, IG, rp, IH, II, gt, rq, IJ, IK, rr, ks, kt, rs, rt, fa int32
	var ru, IL, IM, fb, gu, IN, IO, ku, kv, rv, rw, kw, kx, ky, rx, ry int32
	var gv, gw, IP, kz, IQ, IR, fc, rz, IS, rA, IT, IU, IV, kA, rB, rC int32
	var kB, rD, rE, rF, rG, kC, kD, rH, rI, rJ, cY, rK, IW, IX, fd, IY int32
	var IZ, kE, kF, rL, rM, kG, kH, kI, rN, rO, gx, gy, I0, I1, I2, I3 int32
	var I4, I5, kJ, rP, rQ, rR, rS, gz, I6, I7, I8, I9, cZ, Ja, Jb, Jc int32
	var Jd, Je, Jf, gA, rT, rU, rV, Jg, rW, Jh, Ji, Jj, Jk, Jl, a5, Jm int32
	var rX, Jn, rY, Jo, Jp, bJ, kK, rZ, Jq, r0, kL, Jr, Js, Jt, Ju, kM int32
	var r1, r2, r3, r4, Jv, Jw, fe, r5, Jx, Jy, Jz, ff, JA, JB, kN, kO int32
	var r6, r7, kP, kQ, kR, r8, r9, gB, gC, sa, JC, JD, JE, JF, kS, sb int32
	var sc, sd, gD, se, sf, kT, sg, sh, si, fg, JG, sj, JH, sk, JI, JJ int32
	var c0, sl, JK, sm, JL, sn, JM, JN, gE, JO, JP, fh, so, JQ, sp, JR int32
	var JS, JT, JU, kU, sq, sr, kV, ss, st, kW, su, sv, F, K, sw, JV int32
	var sx, JW, sy, JX, JY, g, sz, T, G, W, gF, JZ, J0, fi, J1, sA int32
	var J2, sB, J3, J4, kX, kY, sC, sD, kZ, J5, J6, k0, k1, sE, sF, k2 int32
	var k3, k4, sG, sH, gG, gH, J7, J8, J9, fj, sI, Ka, sJ, Kb, Kc, Kd int32
	var k5, sK, sL, k6, sM, sN, c, sO, sP, Ke, sQ, Kf, sR, Kg, Kh, gI int32
	var sS, Ki, k7, Kj, Kk, Kl, Km, k8, sT, sU, sV, gJ, sW, sX, sY, Kn int32
	var sZ, Ko, s0, Kp, Kq, c1, s1, s2, Kr, s3, Ks, s4, Kt, Ku, k9, la int32
	var s5, s6, Kv, c2, Kw, Kx, Ky, s7, s8, Kz, s9, gK, ta, tb, gL, tc int32
	var KA, KB, fk, lb, KC, KD, lc, ld, td, te, le, lf, lg, tf, tg, gM int32
	var gN, KE, KF, KG, fl, th, KH, ti, KI, KJ, KK, lh, tj, tk, li, tl int32
	var tm, tn, gO, gP, to, tp, tq, I, gQ, tr, KL, KM, fm, KN, ts, KO int32
	var tt, KP, KQ, lj, lk, tu, tv, tw, KR, tx, KS, ty, KT, KU, ll, lm int32
	var KV, KW, ln, lo, tz, tA, lp, lq, lr, tB, tC, gR, gS, KX, KY, KZ int32
	var fn, tD, K0, tE, K1, K2, K3, ls, tF, tG, lt, tH, tI, lu, tJ, tK int32
	var U, K4, fo, K5, K6, K7, K8, K9, La, Lb, tL, lv, tM, Lc, c3, tN int32
	var Ld, Le, bo, Lf, tO, Lg, tP, Lh, Li, bg, tQ, tR, Lj, Lk, lw, fp int32
	var tS, tT, lx, ly, tU, tV, gT, gU, bK, Ll, Lm, Ln, tW, tX, tY, tZ int32
	var lz, t0, t1, gV, c4, Lo, Lp, Lq, t2, t3, Lr, Ls, Lt, Lu, Lv, Lw int32
	var c5, t4, Lx, Ly, Lz, ab, c6, LA, LB, LC, L, ak, lA, LD, t5, LE int32
	var LF, LG, LH, LI, LJ, t6, t7, t8, t9, al, LK, ua, bL, Z, ac, ah int32
	var ai, ub, ay, LL, LM, LN, bh, uc, lB, ud, LO, LP, fq, LQ, ue, LR int32
	var uf, LS, LT, bM, lC, ug, uh, LU, LV, fr, ui, LW, uj, LX, LY, LZ int32
	var L0, uk, ul, lD, um, un, uo, h, up, fs, L2, L9, bi, Ma, uq, Mb int32
	var ur, Mc, Md, lE, Me, Mf, lF, ft, us, ut, lG, lH, uu, uv, bN, gW int32
	var gX, Mg, Mh, Mi, Mj, lI, uw, ux, uy, uz, lJ, Mk, uA, Ml, uB, Mm int32
	var Mn, uC, uD, uE, lK, uF, uG, fu, uH, Mo, uI, Mp, uJ, Mq, Mr, bO int32
	var uK, Ms, Mt, uL, uM, uN, lL, uO, Mu, uP, Mv, uQ, Mw, Mx, bP, uR int32
	var My, Mz, uS, uT, uU, MA, MB, gY, uV, uW, lM, c7, uX, MC, uY, MD int32
	var uZ, ME, MF, gZ, lN, c8, MG, MH, u0, lO, u1, u2, MI, MJ, MK, u3 int32
	var ML, u4, MM, MN, bQ, u5, u6, MO, u7, u8, g0, MP, u9, MQ, va, MR int32
	var MS, vb, vc, g1, lP, vd, ve, MT, MU, vf, MV, vg, MW, vh, MX, MY int32
	var lQ, lR, MZ, M0, lS, fv, vi, vj, lT, lU, lV, vk, vl, g2, fw, g3 int32
	var M1, M2, M3, lW, vm, vn, lX, vo, vp, fx, g4, vq, vr, vs, M4, fy int32
	var vt, M5, vu, M6, M7, M8, M9, lY, vv, vw, vx, vy, vz, Na, lZ, vA int32
	var vB, Nb, l3, vC, vD, g5, Nc, l4, vE, vF, l5, vG, vH, vI, Nd, Ne int32
	var Nf, vJ, g6, l6, vK, vL, l7, fz, fA, a6, Ng, Nh, fB, vM, g7, Ni int32
	var Nj, fC, Nk, vN, Nl, vO, Nm, Nn, l8, l9, vP, vQ, vR, ma, vS, vT int32
	var mb, vU, vV, vW, vX, No, c9, Np, Nq, Nr, as, vY, Ns, g8, vZ, v0 int32
	var Nt, Nu, Nv, g9, v1, Nw, v2, Nx, v3, Ny, Nz, ha, v4, mc, NA, fD int32
	var v5, NB, NC, ND, md, bR, me, v6, v7, v8, mf, v9, wa, mg, wb, wc int32
	var wd, we, NE, da, NF, NG, NH, a7, wf, NI, hb, wg, wh, wi, mh, hc int32
	var NJ, wj, NK, NL, NM, NN, NO, NP, wk, wl, hd, he, hf, hg, wm, wn int32
	var wo, wp, wq, wr, ws, mi, wt, wu, wv, ww, wx, wy, mj, NQ, NR, mk int32
	var ml, wz, wA, mm, mn, mo, wB, wC, hh, hi, NS, NT, NU, NV, NW, NX int32
	var NY, mp, wD, wE, mq, wF, wG, wH, hj, wI, wJ, wK, at, au, NZ, mr int32
	var wL, N0, N1, az, N2, wM, N3, wN, N4, N5, fE, N6, N7, N8, ms, mt int32
	var wO, wP, mu, mv, mw, wQ, wR, hk, hl, N9, Oa, Ob, Oc, hm, mx, wS int32
	var wT, wU, aA, Od, wV, Oe, Of, wW, wX, my, wY, Og, mz, mA, wZ, Oh int32
	var w0, mB, w1, w2, fF, Oi, Oj, Ok, Ol, mC, Om, w3, w4, On, Oo, Op int32
	var mD, w5, mE, w6, mF, w7, mG, w8, w9, Oq, ao, mH, xa, xb, xc, Or int32
	var hn, xd, Os, xe, Ot, xf, Ou, xg, Ov, Ow, Ox, xh, xi, xj, aj, fG int32
	var ap, am, Oy, Oz, OA, xk, OB, xl, OC, xm, xn, xo, xp, xq, OD, OE int32
	var xr, xs, xt, OF, OG, OH, xu, OI, mI, xv, OJ, OK, fH, xw, xx, xy int32
	var fI, xz, xA, xB, ho, OL, OM, fJ, ON, xC, OO, xD, OP, xE, OQ, OR int32
	var mJ, OS, mK, xF, xG, mL, OT, OU, mM, mN, xH, xI, mO, mP, mQ, xJ int32
	var xK, hp, hq, OV, OW, OX, OY, mR, xL, xM, mS, bS, OZ, O0, O1, O2 int32
	var O3, xN, xO, O4, hr, O5, xP, hs, xQ, xR, O6, O7, mT, xS, O8, O9 int32
	var fK, xT, xU, xV, mU, Pa, Pb, Pc, mV, bp, Pd, Pe, mW, fL, xW, xX int32
	var mX, mY, xY, xZ, bT, ht, hu, Pf, Pg, Ph, x0, x1, x2, x3, Pi, Pj int32
	var mZ, Pk, Pl, Pm, Pn, m0, x4, x5, x6, Po, hv, Pp, x7, Pq, x8, Pr int32
	var f, V, Ps, Pt, Pu, Pv, x9, ya, yb, m1, Pw, Px, fM, Py, yc, Pz int32
	var yd, PA, PB, aB, m2, ye, yf, yg, PC, yh, PD, yi, PE, PF, hw, m3 int32
	var yj, PG, hx, yk, PH, PI, PJ, yl, m4, ym, yn, yo, m5, yp, PK, PL int32
	var PM, yq, yr, ys, yt, m6, yu, yv, PN, PO, m7, fN, yw, yx, m8, m9 int32
	var yy, yz, hy, bU, hz, PP, PQ, PR, PS, PT, PU, na, yA, yB, yC, yD int32
	var yE, hA, yF, yG, PV, yH, PW, yI, PX, PY, db, nb, PZ, yJ, P0, yK int32
	var P1, P2, e, nc, yL, yM, hB, yN, yO, P3, yP, P4, P5, yQ, hC, yR int32
	var P6, P7, yS, nd, yT, yU, yV, yW, P8, yX, yY, yZ, hD, P9, Qa, y0 int32
	var Qb, Qc, fO, hE, Qd, y1, Qe, y2, Qf, y3, Qg, ne, nf, y4, y5, y6 int32
	var Qh, y7, Qi, y8, Qj, Qk, hF, y9, Ql, hG, za, Qm, Qn, Qo, zb, ng int32
	var zc, zd, ze, nh, zf, Qp, Qq, Qr, zg, zh, zi, zj, ni, zk, zl, zm int32
	var Qs, Qt, zn, nj, Qu, Qv, nk, fP, zo, zp, nl, nm, nn, zq, zr, dc int32
	var hH, hI, Qw, Qx, Qy, bq, zs, Qz, QA, no, zt, zu, np, zv, zw, zx int32
	var zy, zz, nq, zA, zB, zC, hJ, zD, zE, hK, QB, QC, br, fQ, QD, zF int32
	var QE, zG, QF, QG, nr, zH, zI, ns, QH, QI, nt, nu, zJ, zK, nv, nw int32
	var nx, zL, zM, hL, hM, QJ, QK, QL, QM, ny, zN, zO, nz, bV, QN, QO int32
	var QP, QQ, zP, zQ, QR, hN, zR, zS, zT, nA, QS, QT, zU, hO, QU, QV int32
	var fR, hP, QW, zV, QX, zW, QY, QZ, a8, nB, zX, zY, zZ, Q0, z0, Q1 int32
	var z1, Q2, Q3, hQ, nC, Q4, hR, z2, Q5, Q6, Q7, z3, nD, z4, z5, z6 int32
	var nE, z7, Q8, Q9, Ra, z8, z9, Aa, Ab, nF, Ac, Ad, hS, Rb, Rc, Ae int32
	var Rd, Re, nG, dd, Af, Ag, nH, nI, Ah, Ai, bW, hT, hU, Rf, Rg, Rh int32
	var Ri, bX, Aj, Rj, Rk, nJ, Ak, Al, nK, Am, An, Ao, Ap, Aq, Ar, As int32
	var hV, At, Au, Av, Aw, Ax, aa, nL, Ay, Rl, Rm, bs, Rn, Az, Ro, AA int32
	var Rp, Rq, nM, AB, AC, fS, aC, AD, Rr, AE, Rs, AF, Rt, Ru, fT, nN int32
	var Rv, AG, Rw, Rx, Ry, nO, Rz, RA, AH, nP, AI, AJ, AK, RB, RC, RD int32
	var hW, AL, RE, RF, RG, hX, AM, RH, AN, RI, AO, RJ, RK, de, RL, RM int32
	var RN, AP, RO, RP, AQ, AR, AS, RQ, nQ, AT, AU, AV, nR, RR, RS, df int32
	var nS, AW, AX, nT, nU, nV, AY, AZ, fU, hY, hZ, RT, fV, A0, RU, A1 int32
	var RV, RW, A2, A3, nW, A4, A5, A6, nX, A7, A8, bt, A9, Ba, RX, Bb int32
	var RY, Bc, RZ, R0, av, nY, nZ, Bd, n0, R1, R2, Be, Bf, n1, Bg, Bh int32
	var Bi, R3, n2, Bj, R4, n3, R5, R6, R7, R8, n4, Bk, Bl, Bm, dg, n5 int32
	var R9, Sa, Bn, Sb, Bo, Sc, Bp, Sd, Se, bj, Bq, Br, Sf, Sg, dh, Bs int32
	var Bt, n6, Bu, Bv, Bw, n7, Sh, Si, n8, n9, Bx, By, oa, ob, oc, Bz int32
	var BA, h0, h1, Sj, Sk, Sl, Sm, Sn, So, BB, BC, od, BD, BE, BF, di int32
	var BG, BH, BI, Sp, BJ, Sq, BK, Sr, Ss, a9, BL, BM, BN, St, BO, Su int32
	var Sv, BP, Sw, Sx, BQ, BR, oe, of, og, BS, BT, Sy, Sz, SA, fW, SB int32
	var SC, fX, BU, BV, BW, BX, BY, BZ, h2, oh, ba, bb, h3, h4, B0, bY int32
	var bZ, B1, B2, B3, B4, B5, oi, h5, h6, h7, h8, B6, b0, b1, b2, b3 int32
	var b4, b5, oj, ok, ol, om, on, oo, op, oq, or, B7, B8, B9, Ca, bu int32
	var bv, bw, bx, by, bz, Cb, os, ot, Cc, Cd, SD, Ce, SE, SF, SG, SH int32
	var SI, ou, SJ, h9, ia, ov, ow, ox, Cf, Cg, Ch, Ci, Cj, Ck, ib, oy int32
	var oz, oA, oB, Cl, Cm, Cn, Co, Cp, Cq, Cr, Cs, Ct, dj, ic, Cu, Cv int32
	var Cw, Cx, Cy, b6, oC, oD, Cz, CA, fY, fZ, CB, CC, CD, CE, CF, CG int32
	var CH, CI, CJ, CK, CL, CM, CN, CO, CP, CQ, b7, oE, oF, oG, oH, CR int32
	var oI, oJ, CS, CT, CU, CV, CW, CX, CY, CZ, C0, C1, C2, C3, b8, C4 int32
	var C5, C6, C7, C8, C9, Da, Db, Dc, Dd, De, Df, Dg, Dh, Di, Dj, bc int32
	var Dk, Dl, Dm, Dn, Do, Dp, Dq, Dr, Ds, Dt, Du, Dv, Dw, Dx, Dy, Dz int32
	var DA, DB, oK, DC, DD, id, DE, DF, DG, DH, DI, DJ, an, DK, DL, ad int32
	var i, j, k, l, n, o, p, q, r, s, t, u, v, w, x, y int32
	var z, A, B, C, D, O, P, Q, SK, b9, SL, SM, SN, SO, SP, DM int32
	var SQ, oL, SR, oM, ie, bd, DN, DO, oN, DP, DQ, DR, SS, ST, SU, SV int32
	var SW, oO, DS, DT, DU, SX, SY, SZ, oP, S0, S1, S2, S3, oQ, S4, S5 int32
	var S6, S7, S8, S9, ig, DV, DW, Ta, DX, DY, DZ, D0, D1, D2, ae, dk int32
	var dl, D3, D4, D5, D6, D7, D8, D9, Ea, Eb, Ec, Ed, Ee, af, dm, dn int32
	var do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD int32
	var dE, dF, dG, dH, dI, dJ, f0, Tb, bA, Tc, Td, Te, Tf, Tg, Ef, Th int32
	var oR, Ti, oS, be, Eg, Eh, oT, Ei, Ej, Ek, Tj, Tk, Tl, Tm, Tn, oU int32
	var El, Em, En, To, Tp, Tq, oV, Tr, Ts, oW, Tt, ca, cb, cc, cd, ce int32
	var cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu int32
	var cv, cw, cx, Tu, Eo, Tv, Ep, Tw, Tx, Ty, Eq, Tz, TA, TB, TC, dK int32
	var Er, Es, TD, Et, TE, Eu, Ev, R, ih, dL, dM, dN, dO, dP, dQ, dR int32
	var dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7 int32
	var d8, Ew, ii, Ex, Ey, Ez, EA, EB, EC, TF, TG, ij, ED, EE, EF, EG int32
	var TH, EH, TI, EI, TJ, TK, TL, EJ, TM, TN, TO, TP, d9, EK, EL, EM int32
	var EN, f1, oX, oY, S, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN int32
	var aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, ik, EO int32
	var EP, EQ, il, ER, ES, ET, im, EU, EV, EW, in, EX, EY, io, EZ, E0 int32
	var E1, ip, E2, E3, E4, E5, TQ, ea, TR, iq, TS, E6, TT, TU, TV, E7 int32
	var TW, TX, TY, TZ, a2, E8, E9, oZ, Fa, Fb, Fc, T1, T2, T3, T4, T5 int32
	var o0, Fd, Fe, T6, T7, T8, o1, ir, Ff, Fg, Fh, Fi, Fj, Fk, is, Fl int32
	var Fm, Fn, Fo, it, Fp, Fq, Fr, Fs, Ft, Fu, Fv, Fw, Fx, Fy, Fz, FA int32
	var FB, FC, FD, FE, FF, FG, FH, FI, FJ, FK, FL, FM, FN, FO, FP, FQ int32
	var FR, FS, FT, FU, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ int32
	var cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, FV, FW, FX int32
	var iu, iv, iw, ix, iy, iz, iA, iB, iC, iD, iE, iF, iG, iH, iI, iJ int32
	var iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU, iV, iW, FY, iX, FZ int32
	var F0, F1, F2, F3, F4, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el int32
	var em, en, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, cX, N int32
	var iY, iZ, i0, i1, i2, i3, i4, i5, i6, i7, i8, i9, ja, jb, jc, jd int32
	var je, jf, jg, jh, ji, jj, jk, jl, jm, jn, jo, jp, jq, F5, F6, jr int32
	var F7, F8, js, F9, Ga, jt, Gb, Gc, ju, Gd, Ge, jv, Gf, Gg, Gh, o2 int32
	var eA, eB, o3, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO int32
	var eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, Gi, Gj, Gk, Gl int32
	var Gm, Gn, Go, Gp, Gq, Gr, Gs, Gt, Gu, Gv, Gw, Gx, Gy, Gz, GA, GB int32
	var GC, GD, GE, GF, GG, GH, GI, GJ, GK, GL, GM, GN, GO, GP, GQ, GR int32
	var GS, GT, GU, GV, GW, GX, GY, GZ, G2, G3, G6, G7, G8, Ha, Hb, Hc int32
	var Hd, He int32
	_, _, _, _, _ = LG, Ol, Op, Ry, SI
	X = 0
	Hf = m.G0
	b = Hf - 256
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = X
	o4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < o4 {
		goto e0
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = o4 + 1
e0:
	o5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = o5
	o6 = m.G1
	Hg = *(*int32)(unsafe.Add(a, uint32(o6)+uint32(_consts[17])))
	jw = *(*int32)(unsafe.Add(a, uint32(o6)+uint32(_consts[18])))
	Hh = *(*int32)(unsafe.Add(a, uint32(jw)+12))
	e1 = m.Env.X_PyDict_GetItem_KnownHash(m, Hg, jw, Hh)
	a = m.M
	if e1 == o5 {
		goto e1
	}
	o7 = *(*int32)(unsafe.Add(a, uint32(e1)))
	if 1073741823 < o7 {
		goto e2
	}
	*(*int32)(unsafe.Add(a, uint32(e1))) = o7 + 1
e2:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = e1
	f2 = e1
e3:
	Hl = *(*int32)(unsafe.Add(a, uint32(f2)+4))
	Hm = m.G12
	if Hl == Hm {
		goto e4
	}
	f3 = b + 132
	f4 = -2147483648
y:
	pe = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = pe
	Hn = *(*int32)(unsafe.Add(a, uint32(b)+248))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Hn
	Ho = *(*int32)(unsafe.Add(a, uint32(b)+244))
	Hp = Fn5687(m, Ho, f3, f4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = Hp
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if f5 == pe {
		goto z
	}
	pf = *(*int32)(unsafe.Add(a, uint32(f5)))
	if 1073741823 < pf {
		goto z
	}
	pg = pf + -1
	*(*int32)(unsafe.Add(a, uint32(f5))) = pg
	if pg != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f5)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	jD = *(*int32)(unsafe.Add(a, uint32(b)+244))
	ph = *(*int32)(unsafe.Add(a, uint32(jD)))
	if 1073741823 < ph {
		goto bp
	}
	pi = ph + -1
	*(*int32)(unsafe.Add(a, uint32(jD))) = pi
	if pi != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, jD)
	a = m.M
bp:
	pj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = pj
	aq = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if aq != 0 {
		goto e5
	}
	jE = pj
bq:
	E = 0
	iY = l1
	iZ = E
	i0 = jE
	i1 = E
	i2 = E
	i3 = 1500
	i4 = E
	i5 = E
	i6 = E
	i7 = E
	i8 = E
	i9 = E
	ja = E
	jb = E
	jc = E
	jd = E
	je = E
	jf = E
	jg = E
	jh = E
	ji = E
	jj = E
	jk = E
	jl = E
	jm = E
	jn = E
	jo = E
	jp = E
A:
	jq = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if jq == 0 {
		goto B
	}
	F5 = *(*int32)(unsafe.Add(a, uint32(jq)))
	if 1073741823 < F5 {
		goto B
	}
	F6 = F5 + -1
	*(*int32)(unsafe.Add(a, uint32(jq))) = F6
	if F6 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, jq)
	a = m.M
B:
	jr = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if jr == 0 {
		goto C
	}
	F7 = *(*int32)(unsafe.Add(a, uint32(jr)))
	if 1073741823 < F7 {
		goto C
	}
	F8 = F7 + -1
	*(*int32)(unsafe.Add(a, uint32(jr))) = F8
	if F8 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, jr)
	a = m.M
C:
	js = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if js == 0 {
		goto D
	}
	F9 = *(*int32)(unsafe.Add(a, uint32(js)))
	if 1073741823 < F9 {
		goto D
	}
	Ga = F9 + -1
	*(*int32)(unsafe.Add(a, uint32(js))) = Ga
	if Ga != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, js)
	a = m.M
D:
	jt = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if jt == 0 {
		goto E
	}
	Gb = *(*int32)(unsafe.Add(a, uint32(jt)))
	if 1073741823 < Gb {
		goto E
	}
	Gc = Gb + -1
	*(*int32)(unsafe.Add(a, uint32(jt))) = Gc
	if Gc != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, jt)
	a = m.M
E:
	ju = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if ju == 0 {
		goto F
	}
	Gd = *(*int32)(unsafe.Add(a, uint32(ju)))
	if 1073741823 < Gd {
		goto F
	}
	Ge = Gd + -1
	*(*int32)(unsafe.Add(a, uint32(ju))) = Ge
	if Ge != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ju)
	a = m.M
F:
	jv = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if jv == 0 {
		goto G
	}
	Gf = *(*int32)(unsafe.Add(a, uint32(jv)))
	if 1073741823 < Gf {
		goto G
	}
	Gg = Gf + -1
	*(*int32)(unsafe.Add(a, uint32(jv))) = Gg
	if Gg != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, jv)
	a = m.M
G:
	Gh = m.G1
	Fn5700(m, Gh+76530, i3, Gh+3818)
	a = m.M
	o2 = 0
	eA = iY
	eB = iZ
	o3 = b
	eC = i0
	eD = i1
	eE = i2
	eF = i4
	eG = i5
	eH = i6
	eI = i7
	eJ = i8
	eK = i9
	eL = ja
	eM = jb
	eN = jc
	eO = jd
	eP = je
	eQ = jf
	eR = jg
	eS = jh
	eT = ji
	eU = jj
	eV = jk
	eW = jl
	eX = jm
	eY = jn
	eZ = jo
	e0 = jp
br:
	if eE == 0 {
		goto H
	}
	Gi = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < Gi {
		goto H
	}
	Gj = Gi + -1
	*(*int32)(unsafe.Add(a, uint32(eE))) = Gj
	if Gj != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, eE)
	a = m.M
H:
	if eD == 0 {
		goto I
	}
	Gk = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < Gk {
		goto I
	}
	Gl = Gk + -1
	*(*int32)(unsafe.Add(a, uint32(eD))) = Gl
	if Gl != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, eD)
	a = m.M
I:
	if e0 == 0 {
		goto J
	}
	Gm = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < Gm {
		goto J
	}
	Gn = Gm + -1
	*(*int32)(unsafe.Add(a, uint32(e0))) = Gn
	if Gn != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, e0)
	a = m.M
J:
	if eZ == 0 {
		goto K
	}
	Go = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < Go {
		goto K
	}
	Gp = Go + -1
	*(*int32)(unsafe.Add(a, uint32(eZ))) = Gp
	if Gp != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, eZ)
	a = m.M
K:
	if eB == 0 {
		goto L
	}
	Gq = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < Gq {
		goto L
	}
	Gr = Gq + -1
	*(*int32)(unsafe.Add(a, uint32(eB))) = Gr
	if Gr != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, eB)
	a = m.M
L:
	if eY == 0 {
		goto M
	}
	Gs = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741823 < Gs {
		goto M
	}
	Gt = Gs + -1
	*(*int32)(unsafe.Add(a, uint32(eY))) = Gt
	if Gt != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, eY)
	a = m.M
M:
	if eX == 0 {
		goto N
	}
	Gu = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < Gu {
		goto N
	}
	Gv = Gu + -1
	*(*int32)(unsafe.Add(a, uint32(eX))) = Gv
	if Gv != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, eX)
	a = m.M
N:
	if eW == 0 {
		goto O
	}
	Gw = *(*int32)(unsafe.Add(a, uint32(eW)))
	if 1073741823 < Gw {
		goto O
	}
	Gx = Gw + -1
	*(*int32)(unsafe.Add(a, uint32(eW))) = Gx
	if Gx != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, eW)
	a = m.M
O:
	if eV == 0 {
		goto P
	}
	Gy = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < Gy {
		goto P
	}
	Gz = Gy + -1
	*(*int32)(unsafe.Add(a, uint32(eV))) = Gz
	if Gz != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, eV)
	a = m.M
P:
	if eU == 0 {
		goto Q
	}
	GA = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < GA {
		goto Q
	}
	GB = GA + -1
	*(*int32)(unsafe.Add(a, uint32(eU))) = GB
	if GB != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, eU)
	a = m.M
Q:
	if eT == 0 {
		goto R
	}
	GC = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < GC {
		goto R
	}
	GD = GC + -1
	*(*int32)(unsafe.Add(a, uint32(eT))) = GD
	if GD != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, eT)
	a = m.M
R:
	if eS == 0 {
		goto S
	}
	GE = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < GE {
		goto S
	}
	GF = GE + -1
	*(*int32)(unsafe.Add(a, uint32(eS))) = GF
	if GF != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, eS)
	a = m.M
S:
	if eR == 0 {
		goto T
	}
	GG = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < GG {
		goto T
	}
	GH = GG + -1
	*(*int32)(unsafe.Add(a, uint32(eR))) = GH
	if GH != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, eR)
	a = m.M
T:
	if eQ == 0 {
		goto U
	}
	GI = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < GI {
		goto U
	}
	GJ = GI + -1
	*(*int32)(unsafe.Add(a, uint32(eQ))) = GJ
	if GJ != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, eQ)
	a = m.M
U:
	if eP == 0 {
		goto V
	}
	GK = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < GK {
		goto V
	}
	GL = GK + -1
	*(*int32)(unsafe.Add(a, uint32(eP))) = GL
	if GL != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, eP)
	a = m.M
V:
	if eO == 0 {
		goto W
	}
	GM = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < GM {
		goto W
	}
	GN = GM + -1
	*(*int32)(unsafe.Add(a, uint32(eO))) = GN
	if GN != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, eO)
	a = m.M
W:
	if eN == 0 {
		goto X
	}
	GO = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < GO {
		goto X
	}
	GP = GO + -1
	*(*int32)(unsafe.Add(a, uint32(eN))) = GP
	if GP != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, eN)
	a = m.M
X:
	if eM == 0 {
		goto Y
	}
	GQ = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < GQ {
		goto Y
	}
	GR = GQ + -1
	*(*int32)(unsafe.Add(a, uint32(eM))) = GR
	if GR != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, eM)
	a = m.M
Y:
	if eL == 0 {
		goto Z
	}
	GS = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < GS {
		goto Z
	}
	GT = GS + -1
	*(*int32)(unsafe.Add(a, uint32(eL))) = GT
	if GT != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, eL)
	a = m.M
Z:
	if eK == 0 {
		goto aa
	}
	GU = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < GU {
		goto aa
	}
	GV = GU + -1
	*(*int32)(unsafe.Add(a, uint32(eK))) = GV
	if GV != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, eK)
	a = m.M
aa:
	if eJ == 0 {
		goto ab
	}
	GW = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < GW {
		goto ab
	}
	GX = GW + -1
	*(*int32)(unsafe.Add(a, uint32(eJ))) = GX
	if GX != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, eJ)
	a = m.M
ab:
	if eI == 0 {
		goto ac
	}
	GY = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < GY {
		goto ac
	}
	GZ = GY + -1
	*(*int32)(unsafe.Add(a, uint32(eI))) = GZ
	if GZ != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, eI)
	a = m.M
ac:
	if eH == 0 {
		goto ad
	}
	G2 = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < G2 {
		goto ad
	}
	G3 = G2 + -1
	*(*int32)(unsafe.Add(a, uint32(eH))) = G3
	if G3 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, eH)
	a = m.M
ad:
	if eG == 0 {
		goto ae
	}
	G6 = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < G6 {
		goto ae
	}
	G7 = G6 + -1
	*(*int32)(unsafe.Add(a, uint32(eG))) = G7
	if G7 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, eG)
	a = m.M
ae:
	if eF == 0 {
		goto af
	}
	G8 = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < G8 {
		goto af
	}
	Ha = G8 + -1
	*(*int32)(unsafe.Add(a, uint32(eF))) = Ha
	if Ha != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, eF)
	a = m.M
af:
	if eC == 0 {
		goto ag
	}
	Hb = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < Hb {
		goto ag
	}
	Hc = Hb + -1
	*(*int32)(unsafe.Add(a, uint32(eC))) = Hc
	if Hc != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, eC)
	a = m.M
ag:
	if eA == 0 {
		goto ah
	}
	Hd = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < Hd {
		goto ah
	}
	He = Hd + -1
	*(*int32)(unsafe.Add(a, uint32(eA))) = He
	if He != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, eA)
	a = m.M
ah:
	m.G0 = o3 + 256
	return o2
e5:
	jF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = jF
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = jF
	pk = m.G1
	Hq = *(*int32)(unsafe.Add(a, uint32(pk)+uint32(_consts[17])))
	jG = *(*int32)(unsafe.Add(a, uint32(pk)+uint32(_consts[19])))
	Hr = *(*int32)(unsafe.Add(a, uint32(jG)+12))
	e2 = m.Env.X_PyDict_GetItem_KnownHash(m, Hq, jG, Hr)
	a = m.M
	if e2 == jF {
		goto e6
	}
	pl = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < pl {
		goto e7
	}
	*(*int32)(unsafe.Add(a, uint32(e2))) = pl + 1
e7:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = e2
	f6 = e2
e8:
	Hv = m.G1
	po = *(*int32)(unsafe.Add(a, uint32(Hv)+uint32(_consts[20])))
	Hw = *(*int32)(unsafe.Add(a, uint32(f6)+4))
	pp = *(*int32)(unsafe.Add(a, uint32(Hw)+72))
	if pp == 0 {
		goto e9
	}
	Hx = m.T0[pp].(func(*base.Module, int32, int32) int32)(m, f6, po)
	a = m.M
	jI = Hx
fa:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = jI
	pq = 1502
	if jI != 0 {
		goto fb
	}
	ga = 0
	gb = pq
ai:
	H = 0
	iY = l1
	iZ = H
	i0 = ga
	i1 = H
	i2 = aq
	i3 = gb
	i4 = H
	i5 = H
	i6 = H
	i7 = H
	i8 = H
	i9 = H
	ja = H
	jb = H
	jc = H
	jd = H
	je = H
	jf = H
	jg = H
	jh = H
	ji = H
	jj = H
	jk = H
	jl = H
	jm = H
	jn = H
	jo = H
	jp = H
	goto A
e1:
	o8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if o8 == 0 {
		goto bs
	}
	Hi = m.G22
	Hj = *(*int32)(unsafe.Add(a, uint32(Hi)))
	Hk = m.Env.PyErr_GivenExceptionMatches(m, o8, Hj)
	a = m.M
	if Hk != 0 {
		goto fc
	}
	o9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = o9
	jE = o9
	goto bq
bs:
	jx = Fn5703(m, jw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = jx
	if jx != 0 {
		f2 = jx
		goto e3
	}
	jE = 0
	goto bq
fc:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bs
e4:
	jy = *(*int32)(unsafe.Add(a, uint32(f2)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = jy
	jz = *(*int32)(unsafe.Add(a, uint32(f2)+8))
	pa = *(*int32)(unsafe.Add(a, uint32(jy)))
	if 1073741823 < pa {
		goto fd
	}
	*(*int32)(unsafe.Add(a, uint32(jy))) = pa + 1
fd:
	pb = *(*int32)(unsafe.Add(a, uint32(jz)))
	if 1073741823 < pb {
		goto fe
	}
	*(*int32)(unsafe.Add(a, uint32(jz))) = pb + 1
fe:
	jA = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = jz
	jB = 1
	jC = b + 128
	pc = *(*int32)(unsafe.Add(a, uint32(jA)))
	if 1073741823 < pc {
		f3 = jC
		f4 = jB
		goto y
	}
	pd = pc + -1
	*(*int32)(unsafe.Add(a, uint32(jA))) = pd
	if pd != 0 {
		f3 = jC
		f4 = jB
		goto y
	}
	m.Env.X_Py_Dealloc(m, jA)
	a = m.M
	f3 = jC
	f4 = jB
	goto y
ff:
	pC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = pC
	HE = m.G1
	pD = *(*int32)(unsafe.Add(a, uint32(HE)+uint32(_consts[21])))
	HF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	pE = *(*int32)(unsafe.Add(a, uint32(HF)+72))
	if pE == pC {
		goto fg
	}
	HG = m.T0[pE].(func(*base.Module, int32, int32) int32)(m, l0, pD)
	a = m.M
	bB = HG
fh:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bB
	pF = 1504
	if bB != 0 {
		goto fi
	}
	cX = 0
e:
	N = 0
	iY = l1
	iZ = N
	i0 = cX
	i1 = a3
	i2 = aq
	i3 = pF
	i4 = N
	i5 = N
	i6 = N
	i7 = N
	i8 = N
	i9 = N
	ja = N
	jb = N
	jc = N
	jd = N
	je = N
	jf = N
	jg = N
	jh = N
	ji = N
	jj = N
	jk = N
	jl = N
	jm = N
	jn = N
	jo = N
	jp = N
	goto A
e6:
	pm = m.Env.PyErr_Occurred(m)
	a = m.M
	if pm == 0 {
		goto bt
	}
	Hs = m.G22
	Ht = *(*int32)(unsafe.Add(a, uint32(Hs)))
	Hu = m.Env.PyErr_GivenExceptionMatches(m, pm, Ht)
	a = m.M
	if Hu != 0 {
		goto fj
	}
	pn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = pn
	ga = pn
	gb = 1502
	goto ai
bt:
	jH = Fn5703(m, jG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = jH
	if jH != 0 {
		f6 = jH
		goto e8
	}
	ga = 0
	gb = 1502
	goto ai
fj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bt
e9:
	Hy = m.Env.PyObject_GetAttr(m, f6, po)
	a = m.M
	jI = Hy
	goto fa
fb:
	jJ = *(*int32)(unsafe.Add(a, uint32(b)+248))
	pr = *(*int32)(unsafe.Add(a, uint32(jJ)))
	if 1073741823 < pr {
		goto bu
	}
	ps = pr + -1
	*(*int32)(unsafe.Add(a, uint32(jJ))) = ps
	if ps != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, jJ)
	a = m.M
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	jK = *(*int32)(unsafe.Add(a, uint32(b)+240))
	Hz = *(*int32)(unsafe.Add(a, uint32(jK)+4))
	HA = m.G12
	if Hz == HA {
		goto fk
	}
	f7 = b + 132
	f8 = -2147483646
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = l1
	HB = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = HB
	HC = *(*int32)(unsafe.Add(a, uint32(b)+240))
	HD = Fn5687(m, HC, f7, f8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = HD
	f9 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if f9 == 0 {
		goto ak
	}
	px = *(*int32)(unsafe.Add(a, uint32(f9)))
	if 1073741823 < px {
		goto ak
	}
	py = px + -1
	*(*int32)(unsafe.Add(a, uint32(f9))) = py
	if py != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, f9)
	a = m.M
ak:
	pz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = pz
	jQ = *(*int32)(unsafe.Add(a, uint32(b)+240))
	pA = *(*int32)(unsafe.Add(a, uint32(jQ)))
	if 1073741823 < pA {
		goto bv
	}
	pB = pA + -1
	*(*int32)(unsafe.Add(a, uint32(jQ))) = pB
	if pB != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, jQ)
	a = m.M
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if a3 != 0 {
		goto ff
	}
	ga = pz
	gb = pq
	goto ai
fk:
	jL = *(*int32)(unsafe.Add(a, uint32(jK)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = jL
	jM = *(*int32)(unsafe.Add(a, uint32(jK)+8))
	pt = *(*int32)(unsafe.Add(a, uint32(jL)))
	if 1073741823 < pt {
		goto fl
	}
	*(*int32)(unsafe.Add(a, uint32(jL))) = pt + 1
fl:
	pu = *(*int32)(unsafe.Add(a, uint32(jM)))
	if 1073741823 < pu {
		goto fm
	}
	*(*int32)(unsafe.Add(a, uint32(jM))) = pu + 1
fm:
	jN = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = jM
	jO = 3
	jP = b + 128
	pv = *(*int32)(unsafe.Add(a, uint32(jN)))
	if 1073741823 < pv {
		f7 = jP
		f8 = jO
		goto aj
	}
	pw = pv + -1
	*(*int32)(unsafe.Add(a, uint32(jN))) = pw
	if pw != 0 {
		f7 = jP
		f8 = jO
		goto aj
	}
	m.Env.X_Py_Dealloc(m, jN)
	a = m.M
	f7 = jP
	f8 = jO
	goto aj
fg:
	HH = m.Env.PyObject_GetAttr(m, l0, pD)
	a = m.M
	bB = HH
	goto fh
fi:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bB
	pG = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < pG {
		pH = bB
		goto fn
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = pG + 1
	HI = *(*int32)(unsafe.Add(a, uint32(b)+240))
	pH = HI
fn:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = pH
	HJ = m.G1
	HK = *(*int32)(unsafe.Add(a, uint32(HJ)+uint32(_consts[22])))
	pI = 0
	HL = m.Env.PyObject_VectorcallMethod(m, HK, b+128, int32(-2147483646), pI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = HL
	gc = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if gc == pI {
		goto al
	}
	pJ = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < pJ {
		goto al
	}
	pK = pJ + -1
	*(*int32)(unsafe.Add(a, uint32(gc))) = pK
	if pK != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, gc)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	jR = *(*int32)(unsafe.Add(a, uint32(b)+244))
	pL = *(*int32)(unsafe.Add(a, uint32(jR)))
	if 1073741823 < pL {
		goto bw
	}
	pM = pL + -1
	*(*int32)(unsafe.Add(a, uint32(jR))) = pM
	if pM != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, jR)
	a = m.M
bw:
	e3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = e3
	jS = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if jS == e3 {
		cX = e3
		goto e
	}
	HM = m.G1
	pN = *(*int32)(unsafe.Add(a, uint32(jS)+4))
	pO = *(*int32)(unsafe.Add(a, uint32(HM)+uint32(_consts[23])))
	bC = m.Env.X_PyType_Lookup(m, pN, pO)
	a = m.M
	if bC == 0 {
		goto fo
	}
	HN = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	pP = *(*int32)(unsafe.Add(a, uint32(HN)+136))
	if pP != 0 {
		goto fp
	}
	pQ = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < pQ {
		J = bC
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = pQ + 1
	J = bC
bx:
	pS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = pS
	HQ = m.G1
	pT = *(*int32)(unsafe.Add(a, uint32(b)+252))
	pU = *(*int32)(unsafe.Add(a, uint32(pT)+4))
	pV = *(*int32)(unsafe.Add(a, uint32(HQ)+uint32(_consts[24])))
	bD = m.Env.X_PyType_Lookup(m, pU, pV)
	a = m.M
	if bD == pS {
		goto fq
	}
	pW = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	pX = *(*int32)(unsafe.Add(a, uint32(pW)+136))
	if pX != 0 {
		goto fr
	}
	pY = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < pY {
		goto fs
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = pY + 1
fs:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bD
	jT = bD
	pZ = pW
ft:
	HS = m.G12
	if pZ == HS {
		goto fu
	}
	ge = b + 132
	gf = -2147483648
am:
	p4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = p4
	HT = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = HT
	HU = *(*int32)(unsafe.Add(a, uint32(b)+248))
	HV = Fn5687(m, HU, ge, gf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = HV
	gg = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if gg == p4 {
		goto an
	}
	p5 = *(*int32)(unsafe.Add(a, uint32(gg)))
	if 1073741823 < p5 {
		goto an
	}
	p6 = p5 + -1
	*(*int32)(unsafe.Add(a, uint32(gg))) = p6
	if p6 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, gg)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	jZ = *(*int32)(unsafe.Add(a, uint32(b)+248))
	p7 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	if 1073741823 < p7 {
		goto by
	}
	p8 = p7 + -1
	*(*int32)(unsafe.Add(a, uint32(jZ))) = p8
	if p8 != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, jZ)
	a = m.M
by:
	p9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = p9
	gh = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if gh == p9 {
		goto ao
	}
	qa = *(*int32)(unsafe.Add(a, uint32(gh)))
	if 1073741823 < qa {
		goto bz
	}
	qb = qa + -1
	*(*int32)(unsafe.Add(a, uint32(gh))) = qb
	if qb != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, gh)
	a = m.M
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	j0 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	qc = *(*int32)(unsafe.Add(a, uint32(j0)))
	if 1073741823 < qc {
		goto bA
	}
	qd = qc + -1
	*(*int32)(unsafe.Add(a, uint32(j0))) = qd
	if qd != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, j0)
	a = m.M
bA:
	qe = 4
	a4 = b + 132
	bk = b + 84
	qf = b + 80 | qe
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	e4 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	HW = *(*int32)(unsafe.Add(a, uint32(e4)+92))
	j1 = HW
fv:
	bE = *(*int32)(unsafe.Add(a, uint32(j1)))
	if bE == 0 {
		goto fw
	}
	HX = m.G5
	if bE != HX {
		goto fx
	}
fw:
	qg = *(*int32)(unsafe.Add(a, uint32(j1)+4))
	if qg != 0 {
		j1 = qg
		goto fv
	}
	j2 = 0
	e5 = j2
	aw = j2
	ax = j2
fy:
	HZ = m.G1
	qj = *(*int32)(unsafe.Add(a, uint32(HZ)+uint32(_consts[25])))
	H0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	qk = *(*int32)(unsafe.Add(a, uint32(H0)+72))
	if qk == 0 {
		goto fz
	}
	H1 = m.T0[qk].(func(*base.Module, int32, int32) int32)(m, l0, qj)
	a = m.M
	bF = H1
fA:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bF
	gi = 0
	if bF == gi {
		f1 = gi
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bF
	ql = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < ql {
		qm = bF
		goto fB
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = ql + 1
	H3 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	qm = H3
fB:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = qm
	H4 = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(H4)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = e6
	if e6 == 0 {
		f1 = gi
		goto j
	}
	qn = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < qn {
		qo = e6
		goto fC
	}
	*(*int32)(unsafe.Add(a, uint32(e6))) = qn + 1
	H5 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	qo = H5
fC:
	H6 = m.G1
	H7 = *(*int32)(unsafe.Add(a, uint32(H6)+uint32(_consts[27])))
	H8 = m.Env.PyObject_VectorcallMethod(m, H7, b+128, int32(-2147483647), qo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = H8
	gj = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if gj == 0 {
		goto ap
	}
	qp = *(*int32)(unsafe.Add(a, uint32(gj)))
	if 1073741823 < qp {
		goto ap
	}
	qq = qp + -1
	*(*int32)(unsafe.Add(a, uint32(gj))) = qq
	if qq != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, gj)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	j4 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	qr = *(*int32)(unsafe.Add(a, uint32(j4)))
	if 1073741823 < qr {
		goto bB
	}
	qs = qr + -1
	*(*int32)(unsafe.Add(a, uint32(j4))) = qs
	if qs != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, j4)
	a = m.M
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	qt = *(*int32)(unsafe.Add(a, uint32(j5)))
	if 1073741823 < qt {
		goto bC
	}
	qu = qt + -1
	*(*int32)(unsafe.Add(a, uint32(j5))) = qu
	if qu != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, j5)
	a = m.M
bC:
	qv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = qv
	j6 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if j6 == qv {
		f1 = gi
		goto j
	}
	H9 = m.G1
	qw = *(*int32)(unsafe.Add(a, uint32(j6)+4))
	qx = *(*int32)(unsafe.Add(a, uint32(H9)+uint32(_consts[23])))
	bG = m.Env.X_PyType_Lookup(m, qw, qx)
	a = m.M
	if bG == 0 {
		goto fD
	}
	Ia = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	qy = *(*int32)(unsafe.Add(a, uint32(Ia)+136))
	if qy != 0 {
		goto fE
	}
	qz = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < qz {
		ag = bG
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = qz + 1
	ag = bG
bD:
	qD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = qD
	If = m.G1
	qE = *(*int32)(unsafe.Add(a, uint32(b)+252))
	qF = *(*int32)(unsafe.Add(a, uint32(qE)+4))
	qG = *(*int32)(unsafe.Add(a, uint32(If)+uint32(_consts[24])))
	bH = m.Env.X_PyType_Lookup(m, qF, qG)
	a = m.M
	if bH == qD {
		goto fF
	}
	qH = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	qI = *(*int32)(unsafe.Add(a, uint32(qH)+136))
	if qI != 0 {
		goto fG
	}
	qJ = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < qJ {
		goto fH
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = qJ + 1
fH:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bH
	j8 = bH
	qK = qH
fI:
	Ih = m.G12
	if qK == Ih {
		goto fJ
	}
	gl = -2147483648
	gm = a4
aq:
	qP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = qP
	Ii = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Ii
	Ij = *(*int32)(unsafe.Add(a, uint32(b)+244))
	Ik = Fn5687(m, Ij, gm, gl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = Ik
	gn = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if gn == qP {
		goto ar
	}
	qQ = *(*int32)(unsafe.Add(a, uint32(gn)))
	if 1073741823 < qQ {
		goto ar
	}
	qR = qQ + -1
	*(*int32)(unsafe.Add(a, uint32(gn))) = qR
	if qR != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, gn)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	ke = *(*int32)(unsafe.Add(a, uint32(b)+244))
	qS = *(*int32)(unsafe.Add(a, uint32(ke)))
	if 1073741823 < qS {
		goto bE
	}
	qT = qS + -1
	*(*int32)(unsafe.Add(a, uint32(ke))) = qT
	if qT != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, ke)
	a = m.M
bE:
	qU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = qU
	qV = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if qV == qU {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = qV
	kf = *(*int32)(unsafe.Add(a, uint32(b)+252))
	qW = *(*int32)(unsafe.Add(a, uint32(kf)))
	if 1073741823 < qW {
		goto bF
	}
	qX = qW + -1
	*(*int32)(unsafe.Add(a, uint32(kf))) = qX
	if qX != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, kf)
	a = m.M
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	e7 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Il = *(*int32)(unsafe.Add(a, uint32(e7)+92))
	kg = Il
fK:
	bI = *(*int32)(unsafe.Add(a, uint32(kg)))
	if bI == 0 {
		goto fL
	}
	Im = m.G5
	if bI != Im {
		goto fM
	}
fL:
	qY = *(*int32)(unsafe.Add(a, uint32(kg)+4))
	if qY != 0 {
		kg = qY
		goto fK
	}
	kh = 0
	bl = kh
	e8 = kh
	bm = kh
fN:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+244))
	q1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = q1
	Io = m.G5
	if bf == Io {
		goto fO
	}
	q2 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < q2 {
		goto fP
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = q2 + 1
fP:
	R = 0
	ih = bf
	dL = l1
	dM = R
	dN = R
	dO = R
	dP = R
	dQ = R
	dR = R
	dS = R
	dT = R
	dU = R
	dV = R
	dW = R
	dX = R
	dY = R
	dZ = R
	d0 = R
	d1 = R
	d2 = R
	d3 = R
	d4 = R
	d5 = R
	d6 = R
	d7 = R
	d8 = q1
fQ:
	Ew = *(*int32)(unsafe.Add(a, uint32(e7)+92))
	ii = *(*int32)(unsafe.Add(a, uint32(Ew)))
	*(*int32)(unsafe.Add(a, uint32(Ew))) = e8
	if ii == 0 {
		goto at
	}
	Ex = *(*int32)(unsafe.Add(a, uint32(ii)))
	if 1073741823 < Ex {
		goto at
	}
	Ey = Ex + -1
	*(*int32)(unsafe.Add(a, uint32(ii))) = Ey
	if Ey != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ii)
	a = m.M
at:
	if bl == 0 {
		goto au
	}
	Ez = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < Ez {
		goto au
	}
	EA = Ez + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = EA
	if EA != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
au:
	if bm == 0 {
		goto av
	}
	EB = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < EB {
		goto av
	}
	EC = EB + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = EC
	if EC != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
av:
	TF = m.G1
	TG = *(*int32)(unsafe.Add(a, uint32(TF)+uint32(_consts[28])))
	ij = Fn5736(m, ag, TG)
	a = m.M
	ED = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ED {
		goto bG
	}
	EE = ED + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = EE
	if EE != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bG:
	if ij == 0 {
		aD = dL
		aE = dM
		aF = dN
		aG = dO
		aH = dP
		aI = dQ
		aJ = dR
		aK = dS
		aL = dT
		aM = dU
		aN = dV
		aO = dW
		aP = dX
		aQ = dY
		aR = dZ
		aS = d0
		aT = d1
		aU = d2
		aV = d3
		aW = d4
		aX = d5
		aY = d6
		aZ = d7
		a0 = bf
		a1 = d8
		goto o
	}
	EF = *(*int32)(unsafe.Add(a, uint32(ij)))
	if 1073741823 < EF {
		goto bH
	}
	EG = EF + -1
	*(*int32)(unsafe.Add(a, uint32(ij))) = EG
	if EG != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, ij)
	a = m.M
bH:
	Fn6015(m, e4, ax, e5, aw)
	a = m.M
	TH = m.G1
	EH = *(*int32)(unsafe.Add(a, uint32(TH)+uint32(_consts[28])))
	TI = *(*int32)(unsafe.Add(a, uint32(J)+4))
	EI = *(*int32)(unsafe.Add(a, uint32(TI)+64))
	if EI != 0 {
		goto fR
	}
	TJ = m.Env.PyObject_Call(m, J, EH, int32(0))
	a = m.M
	d9 = TJ
bI:
	EK = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < EK {
		goto bJ
	}
	EL = EK + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = EL
	if EL != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bJ:
	if d9 == 0 {
		eb = dL
		ec = dM
		ed = dN
		ee = dO
		ef = dP
		eg = dQ
		eh = dR
		ei = dS
		ej = dT
		ek = dU
		el = dV
		em = dW
		en = dX
		eo = dY
		ep = dZ
		eq = d0
		er = d1
		es = d2
		et = d3
		eu = d4
		ev = d5
		ew = d6
		ex = d7
		ey = bf
		ez = d8
		goto f
	}
	EM = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < EM {
		iu = ih
		iv = dL
		iw = dM
		ix = b
		iy = a3
		iz = aq
		iA = dN
		iB = dO
		iC = dP
		iD = dQ
		iE = dR
		iF = dS
		iG = dT
		iH = dU
		iI = dV
		iJ = dW
		iK = dX
		iL = dY
		iM = dZ
		iN = d0
		iO = d1
		iP = d2
		iQ = d3
		iR = d4
		iS = d5
		iT = d6
		iU = d7
		iV = bf
		iW = d8
		goto p
	}
	EN = EM + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = EN
	if EN != 0 {
		iu = ih
		iv = dL
		iw = dM
		ix = b
		iy = a3
		iz = aq
		iA = dN
		iB = dO
		iC = dP
		iD = dQ
		iE = dR
		iF = dS
		iG = dT
		iH = dU
		iI = dV
		iJ = dW
		iK = dX
		iL = dY
		iM = dZ
		iN = d0
		iO = d1
		iP = d2
		iQ = d3
		iR = d4
		iS = d5
		iT = d6
		iU = d7
		iV = bf
		iW = d8
		goto p
	}
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
	o2 = ih
	eA = dL
	eB = dM
	o3 = b
	eC = d8
	eD = a3
	eE = aq
	eF = dN
	eG = dO
	eH = dP
	eI = dQ
	eJ = dR
	eK = dS
	eL = dT
	eM = dU
	eN = dV
	eO = dW
	eP = dX
	eQ = dY
	eR = dZ
	eS = d0
	eT = d1
	eU = d2
	eV = d3
	eW = d4
	eX = d5
	eY = d6
	eZ = d7
	e0 = bf
	goto br
fp:
	pR = m.T0[pP].(func(*base.Module, int32, int32, int32) int32)(m, bC, jS, pN)
	a = m.M
	if pR == 0 {
		cX = e3
		goto e
	}
	J = pR
	goto bx
fo:
	HO = m.G4
	HP = *(*int32)(unsafe.Add(a, uint32(HO)))
	m.Env.PyErr_SetObject(m, HP, pO)
	a = m.M
	cX = e3
	goto e
f:
	iY = eb
	iZ = ec
	i0 = ez
	i1 = a3
	i2 = aq
	i3 = pF
	i4 = ed
	i5 = ee
	i6 = ef
	i7 = eg
	i8 = eh
	i9 = ei
	ja = ej
	jb = ek
	jc = el
	jd = em
	je = en
	jf = eo
	jg = ep
	jh = eq
	ji = er
	jj = es
	jk = et
	jl = eu
	jm = ev
	jn = ew
	jo = ex
	jp = ey
	goto A
q:
	FY = *(*int32)(unsafe.Add(a, uint32(e4)+92))
	iX = *(*int32)(unsafe.Add(a, uint32(FY)))
	*(*int32)(unsafe.Add(a, uint32(FY))) = e5
	if iX == 0 {
		goto aw
	}
	FZ = *(*int32)(unsafe.Add(a, uint32(iX)))
	if 1073741823 < FZ {
		goto aw
	}
	F0 = FZ + -1
	*(*int32)(unsafe.Add(a, uint32(iX))) = F0
	if F0 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, iX)
	a = m.M
aw:
	if ax == 0 {
		goto ax
	}
	F1 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < F1 {
		goto ax
	}
	F2 = F1 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = F2
	if F2 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
ax:
	if aw == 0 {
		eb = aD
		ec = aE
		ed = aF
		ee = aG
		ef = aH
		eg = aI
		eh = aJ
		ei = aK
		ej = aL
		ek = aM
		el = aN
		em = aO
		en = aP
		eo = aQ
		ep = aR
		eq = aS
		er = aT
		es = aU
		et = aV
		eu = aW
		ev = aX
		ew = aY
		ex = aZ
		ey = a0
		ez = a1
		goto f
	}
	F3 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < F3 {
		eb = aD
		ec = aE
		ed = aF
		ee = aG
		ef = aH
		eg = aI
		eh = aJ
		ei = aK
		ej = aL
		ek = aM
		el = aN
		em = aO
		en = aP
		eo = aQ
		ep = aR
		eq = aS
		er = aT
		es = aU
		et = aV
		eu = aW
		ev = aX
		ew = aY
		ex = aZ
		ey = a0
		ez = a1
		goto f
	}
	F4 = F3 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = F4
	if F4 != 0 {
		eb = aD
		ec = aE
		ed = aF
		ee = aG
		ef = aH
		eg = aI
		eh = aJ
		ei = aK
		ej = aL
		ek = aM
		el = aN
		em = aO
		en = aP
		eo = aQ
		ep = aR
		eq = aS
		er = aT
		es = aU
		et = aV
		eu = aW
		ev = aX
		ew = aY
		ex = aZ
		ey = a0
		ez = a1
		goto f
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	eb = aD
	ec = aE
	ed = aF
	ee = aG
	ef = aH
	eg = aI
	eh = aJ
	ei = aK
	ej = aL
	ek = aM
	el = aN
	em = aO
	en = aP
	eo = aQ
	ep = aR
	eq = aS
	er = aT
	es = aU
	et = aV
	eu = aW
	ev = aX
	ew = aY
	ex = aZ
	ey = a0
	ez = a1
	goto f
p:
	o2 = iu
	eA = iv
	eB = iw
	o3 = ix
	eC = iW
	eD = iy
	eE = iz
	eF = iA
	eG = iB
	eH = iC
	eI = iD
	eJ = iE
	eK = iF
	eL = iG
	eM = iH
	eN = iI
	eO = iJ
	eP = iK
	eQ = iL
	eR = iM
	eS = iN
	eT = iO
	eU = iP
	eV = iQ
	eW = iR
	eX = iS
	eY = iT
	eZ = iU
	e0 = iV
	goto br
g:
	FV = m.G5
	FW = *(*int32)(unsafe.Add(a, uint32(FV)))
	if 1073741823 < FW {
		iu = FV
		iv = cy
		iw = cz
		ix = b
		iy = a3
		iz = aq
		iA = cA
		iB = cB
		iC = cC
		iD = cD
		iE = cE
		iF = cF
		iG = cG
		iH = cH
		iI = cI
		iJ = cJ
		iK = cK
		iL = cL
		iM = cM
		iN = cN
		iO = cO
		iP = cP
		iQ = cQ
		iR = cR
		iS = cS
		iT = cT
		iU = cU
		iV = cV
		iW = cW
		goto p
	}
	FX = m.G5
	*(*int32)(unsafe.Add(a, uint32(FX))) = FW + 1
	iu = FX
	iv = cy
	iw = cz
	ix = b
	iy = a3
	iz = aq
	iA = cA
	iB = cB
	iC = cC
	iD = cD
	iE = cE
	iF = cF
	iG = cG
	iH = cH
	iI = cI
	iJ = cJ
	iK = cK
	iL = cL
	iM = cM
	iN = cN
	iO = cO
	iP = cP
	iQ = cQ
	iR = cR
	iS = cS
	iT = cT
	iU = cU
	iV = cV
	iW = cW
	goto p
bK:
	m.Env.X_Py_Dealloc(m, FT)
	a = m.M
	cy = Fv
	cz = Fw
	cA = Fx
	cB = Fy
	cC = Fz
	cD = FA
	cE = FB
	cF = FC
	cG = FD
	cH = FE
	cI = FF
	cJ = FG
	cK = FH
	cL = FI
	cM = FJ
	cN = FK
	cO = FL
	cP = FM
	cQ = FN
	cR = FO
	cS = FP
	cT = FQ
	cU = FR
	cV = FS
	cW = FU
	goto g
o:
	ik = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if ik == 0 {
		goto ay
	}
	EO = *(*int32)(unsafe.Add(a, uint32(ik)))
	if 1073741823 < EO {
		goto ay
	}
	EP = EO + -1
	*(*int32)(unsafe.Add(a, uint32(ik))) = EP
	if EP != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ik)
	a = m.M
ay:
	EQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = EQ
	il = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if il == EQ {
		goto az
	}
	ER = *(*int32)(unsafe.Add(a, uint32(il)))
	if 1073741823 < ER {
		goto az
	}
	ES = ER + -1
	*(*int32)(unsafe.Add(a, uint32(il))) = ES
	if ES != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, il)
	a = m.M
az:
	ET = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ET
	im = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if im == ET {
		goto aA
	}
	EU = *(*int32)(unsafe.Add(a, uint32(im)))
	if 1073741823 < EU {
		goto aA
	}
	EV = EU + -1
	*(*int32)(unsafe.Add(a, uint32(im))) = EV
	if EV != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, im)
	a = m.M
aA:
	EW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = EW
	in = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if in == EW {
		goto aB
	}
	EX = *(*int32)(unsafe.Add(a, uint32(in)))
	if 1073741823 < EX {
		goto aB
	}
	EY = EX + -1
	*(*int32)(unsafe.Add(a, uint32(in))) = EY
	if EY != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, in)
	a = m.M
aB:
	io = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if io == 0 {
		goto aC
	}
	EZ = *(*int32)(unsafe.Add(a, uint32(io)))
	if 1073741823 < EZ {
		goto aC
	}
	E0 = EZ + -1
	*(*int32)(unsafe.Add(a, uint32(io))) = E0
	if E0 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, io)
	a = m.M
aC:
	E1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = E1
	ip = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if ip == E1 {
		goto aD
	}
	E2 = *(*int32)(unsafe.Add(a, uint32(ip)))
	if 1073741823 < E2 {
		goto aD
	}
	E3 = E2 + -1
	*(*int32)(unsafe.Add(a, uint32(ip))) = E3
	if E3 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ip)
	a = m.M
aD:
	E4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = E4
	E5 = m.G1
	Fn5700(m, E5+76530, 1505, E5+3818)
	a = m.M
	Fn6011(m, e4, b+252, b+204, b+240)
	a = m.M
	TQ = *(*int32)(unsafe.Add(a, uint32(b)+252))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = TQ
	ea = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ea
	TR = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = TR
	iq = m.Env.PyTuple_FromArray(m, b+80, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = iq
	if iq == E4 {
		goto q
	}
	TS = *(*int32)(unsafe.Add(a, uint32(J)+4))
	E6 = *(*int32)(unsafe.Add(a, uint32(TS)+64))
	if E6 != 0 {
		goto fS
	}
	TT = m.Env.PyObject_Call(m, J, iq, int32(0))
	a = m.M
	a2 = TT
bL:
	E8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < E8 {
		goto bM
	}
	E9 = E8 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = E9
	if E9 != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bM:
	oZ = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Fa = *(*int32)(unsafe.Add(a, uint32(oZ)))
	if 1073741823 < Fa {
		goto bN
	}
	Fb = Fa + -1
	*(*int32)(unsafe.Add(a, uint32(oZ))) = Fb
	if Fb != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, oZ)
	a = m.M
bN:
	Fc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = Fc
	if a2 == Fc {
		goto q
	}
	T1 = m.G18
	if a2 == T1 {
		goto bO
	}
	T2 = m.G17
	if a2 == T2 {
		goto bO
	}
	T3 = m.G5
	if a2 != T3 {
		goto fT
	}
bO:
	T4 = m.G18
	o0 = base.B2i32(a2 == T4)
fU:
	Fd = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < Fd {
		goto bP
	}
	Fe = Fd + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = Fe
	if Fe != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
bP:
	if o0 < 0 {
		goto q
	}
	if o0 != 0 {
		goto fV
	}
	T6 = m.Env.PyThreadState_Get(m)
	a = m.M
	T7 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	T8 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	Fn5725(m, T6, T7, ea, T8)
	a = m.M
	o1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = o1
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = o1
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = o1
	goto q
aE:
	S = 0
	aD = l1
	aE = S
	aF = oX
	aG = S
	aH = S
	aI = S
	aJ = S
	aK = S
	aL = S
	aM = S
	aN = S
	aO = S
	aP = S
	aQ = S
	aR = S
	aS = S
	aT = S
	aU = S
	aV = S
	aW = S
	aX = S
	aY = S
	aZ = S
	a0 = S
	a1 = oY
	goto o
j:
	oX = 0
	oY = f1
	goto aE
ao:
	j7 = 0
	qB = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < qB {
		cX = j7
		goto e
	}
	qC = qB + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = qC
	if qC != 0 {
		cX = j7
		goto e
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	cX = j7
	goto e
fq:
	Id = m.G4
	Ie = *(*int32)(unsafe.Add(a, uint32(Id)))
	m.Env.PyErr_SetObject(m, Ie, pV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	goto ao
fr:
	gd = m.T0[pX].(func(*base.Module, int32, int32, int32) int32)(m, bD, pT, pU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = gd
	if gd == 0 {
		goto ao
	}
	HR = *(*int32)(unsafe.Add(a, uint32(gd)+4))
	jT = gd
	pZ = HR
	goto ft
fu:
	jU = *(*int32)(unsafe.Add(a, uint32(jT)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = jU
	jV = *(*int32)(unsafe.Add(a, uint32(jT)+8))
	p0 = *(*int32)(unsafe.Add(a, uint32(jU)))
	if 1073741823 < p0 {
		goto fW
	}
	*(*int32)(unsafe.Add(a, uint32(jU))) = p0 + 1
fW:
	p1 = *(*int32)(unsafe.Add(a, uint32(jV)))
	if 1073741823 < p1 {
		goto fX
	}
	*(*int32)(unsafe.Add(a, uint32(jV))) = p1 + 1
fX:
	jW = *(*int32)(unsafe.Add(a, uint32(b)+248))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = jV
	jX = 1
	jY = b + 128
	p2 = *(*int32)(unsafe.Add(a, uint32(jW)))
	if 1073741823 < p2 {
		ge = jY
		gf = jX
		goto am
	}
	p3 = p2 + -1
	*(*int32)(unsafe.Add(a, uint32(jW))) = p3
	if p3 != 0 {
		ge = jY
		gf = jX
		goto am
	}
	m.Env.X_Py_Dealloc(m, jW)
	a = m.M
	ge = jY
	gf = jX
	goto am
fx:
	qh = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < qh {
		goto fY
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = qh + 1
fY:
	j3 = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	qi = *(*int32)(unsafe.Add(a, uint32(j3)))
	if 1073741823 < qi {
		goto fZ
	}
	*(*int32)(unsafe.Add(a, uint32(j3))) = qi + 1
fZ:
	HY = m.Env.PyException_GetTraceback(m, bE)
	a = m.M
	e5 = bE
	aw = HY
	ax = j3
	goto fy
fz:
	H2 = m.Env.PyObject_GetAttr(m, l0, qj)
	a = m.M
	bF = H2
	goto fA
fE:
	qA = m.T0[qy].(func(*base.Module, int32, int32, int32) int32)(m, bG, j6, qw)
	a = m.M
	if qA != 0 {
		ag = qA
		goto bD
	}
	f1 = 0
	goto j
fD:
	Ib = m.G4
	Ic = *(*int32)(unsafe.Add(a, uint32(Ib)))
	m.Env.PyErr_SetObject(m, Ic, qx)
	a = m.M
	f1 = 0
	goto j
r:
	Fn5650(m, ax)
	a = m.M
	Fn5650(m, e5)
	a = m.M
	Fn5650(m, aw)
	a = m.M
	Tu = m.G1
	Eo = *(*int32)(unsafe.Add(a, uint32(Tu)+uint32(_consts[28])))
	Tv = *(*int32)(unsafe.Add(a, uint32(J)+4))
	Ep = *(*int32)(unsafe.Add(a, uint32(Tv)+64))
	if Ep != 0 {
		goto f0
	}
	Tw = m.Env.PyObject_Call(m, J, Eo, int32(0))
	a = m.M
	dK = Tw
bQ:
	Er = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Er {
		goto bR
	}
	Es = Er + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = Es
	if Es != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bR:
	TD = m.G5
	if dK == 0 {
		eb = ca
		ec = cb
		ed = cc
		ee = cd
		ef = ce
		eg = cf
		eh = cg
		ei = ch
		ej = ci
		ek = cj
		el = ck
		em = cl
		en = cm
		eo = cn
		ep = co
		eq = cp
		er = cq
		es = cr
		et = cs
		eu = ct
		ev = cu
		ew = cv
		ex = cw
		ey = TD
		ez = cx
		goto f
	}
	Et = *(*int32)(unsafe.Add(a, uint32(dK)))
	TE = m.G5
	if 1073741823 < Et {
		cy = ca
		cz = cb
		cA = cc
		cB = cd
		cC = ce
		cD = cf
		cE = cg
		cF = ch
		cG = ci
		cH = cj
		cI = ck
		cJ = cl
		cK = cm
		cL = cn
		cM = co
		cN = cp
		cO = cq
		cP = cr
		cQ = cs
		cR = ct
		cS = cu
		cT = cv
		cU = cw
		cV = TE
		cW = cx
		goto g
	}
	Eu = Et + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = Eu
	Ev = m.G5
	if Eu != 0 {
		cy = ca
		cz = cb
		cA = cc
		cB = cd
		cC = ce
		cD = cf
		cE = cg
		cF = ch
		cG = ci
		cH = cj
		cI = ck
		cJ = cl
		cK = cm
		cL = cn
		cM = co
		cN = cp
		cO = cq
		cP = cr
		cQ = cs
		cR = ct
		cS = cu
		cT = cv
		cU = cw
		cV = Ev
		cW = cx
		goto g
	}
	Fv = ca
	Fw = cb
	Fx = cc
	Fy = cd
	Fz = ce
	FA = cf
	FB = cg
	FC = ch
	FD = ci
	FE = cj
	FF = ck
	FG = cl
	FH = cm
	FI = cn
	FJ = co
	FK = cp
	FL = cq
	FM = cr
	FN = cs
	FO = ct
	FP = cu
	FQ = cv
	FR = cw
	FS = Ev
	FT = dK
	FU = cx
	goto bK
k:
	Tb = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Fn5650(m, Tb)
	a = m.M
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bA
	Tc = *(*int32)(unsafe.Add(a, uint32(b)+248))
	Fn5650(m, Tc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bA
	Td = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Fn5650(m, Td)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = bA
	Te = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn5650(m, Te)
	a = m.M
	Fn5650(m, bA)
	a = m.M
	Tf = *(*int32)(unsafe.Add(a, uint32(b)+244))
	Fn5650(m, Tf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bA
	Fn5650(m, bA)
	a = m.M
	Tg = *(*int32)(unsafe.Add(a, uint32(b)+240))
	Fn5650(m, Tg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bA
	Ef = m.G1
	Fn5700(m, Ef+76530, f0, Ef+3818)
	a = m.M
	Fn6011(m, e7, b+240, b+204, b+252)
	a = m.M
	Th = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Th
	oR = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = oR
	Ti = *(*int32)(unsafe.Add(a, uint32(b)+252))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Ti
	oS = m.Env.PyTuple_FromArray(m, b+80, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = oS
	if oS == bA {
		goto aF
	}
	be = Fn5736(m, ag, oS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = be
	Eg = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < Eg {
		goto bS
	}
	Eh = Eg + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = Eh
	if Eh != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bS:
	oT = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Ei = *(*int32)(unsafe.Add(a, uint32(oT)))
	if 1073741823 < Ei {
		goto bT
	}
	Ej = Ei + -1
	*(*int32)(unsafe.Add(a, uint32(oT))) = Ej
	if Ej != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, oT)
	a = m.M
bT:
	Ek = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = Ek
	if be == Ek {
		goto aF
	}
	Tj = m.G18
	if be == Tj {
		goto bU
	}
	Tk = m.G17
	if be == Tk {
		goto bU
	}
	Tl = m.G5
	if be != Tl {
		goto f1
	}
bU:
	Tm = m.G18
	oU = base.B2i32(be == Tm)
f2:
	El = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < El {
		goto bV
	}
	Em = El + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = Em
	if Em != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
bV:
	En = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = En
	if oU < En {
		goto aF
	}
	if oU != 0 {
		goto f3
	}
	To = m.Env.PyThreadState_Get(m)
	a = m.M
	Tp = *(*int32)(unsafe.Add(a, uint32(b)+240))
	Tq = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Fn5725(m, To, Tp, oR, Tq)
	a = m.M
	oV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = oV
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = oV
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = oV
aF:
	Fn6015(m, e7, bl, e8, bm)
	a = m.M
	Tr = m.G5
	aD = dm
	aE = dn
	aF = do
	aG = dp
	aH = dq
	aI = dr
	aJ = ds
	aK = dt
	aL = du
	aM = dv
	aN = dw
	aO = dx
	aP = dy
	aQ = dz
	aR = dA
	aS = dB
	aT = dC
	aU = dD
	aV = dE
	aW = dF
	aX = dG
	aY = dH
	aZ = dI
	a0 = Tr
	a1 = dJ
	goto o
bW:
	af = 0
	dm = d
	dn = af
	do = Ea
	dp = Eb
	dq = Ec
	dr = af
	ds = af
	dt = af
	du = af
	dv = af
	dw = af
	dx = af
	dy = af
	dz = af
	dA = af
	dB = af
	dC = af
	dD = af
	dE = af
	dF = af
	dG = af
	dH = af
	dI = ar
	dJ = Ed
	f0 = Ee
	goto k
bX:
	Ea = D6
	Eb = D7
	Ec = 0
	Ed = D8
	Ee = D9
	goto bW
bY:
	D5 = 0
	D6 = D5
	D7 = D4
	D8 = D5
	D9 = kq
	goto bX
h:
	D3 = 0
	D6 = D3
	D7 = D3
	D8 = dk
	D9 = dl
	goto bX
bZ:
	ae = 0
	dm = d
	dn = a5
	do = D0
	dp = D1
	dq = ae
	dr = ae
	ds = ae
	dt = ae
	du = ae
	dv = ae
	dw = ae
	dx = ae
	dy = ae
	dz = ae
	dA = ae
	dB = ae
	dC = ae
	dD = ae
	dE = ae
	dF = ae
	dG = ae
	dH = ae
	dI = ar
	dJ = D2
	f0 = kK
	goto k
b0:
	DZ = 0
	D0 = DZ
	D1 = kL
	D2 = DZ
	goto bZ
a:
	SK = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Fn5650(m, SK)
	a = m.M
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = b9
	SL = *(*int32)(unsafe.Add(a, uint32(b)+248))
	Fn5650(m, SL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = b9
	SM = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Fn5650(m, SM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = b9
	SN = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn5650(m, SN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = b9
	Fn5650(m, Q)
	a = m.M
	SO = *(*int32)(unsafe.Add(a, uint32(b)+244))
	Fn5650(m, SO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = b9
	Fn5650(m, P)
	a = m.M
	SP = *(*int32)(unsafe.Add(a, uint32(b)+240))
	Fn5650(m, SP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = b9
	DM = m.G1
	Fn5700(m, DM+76530, O, DM+3818)
	a = m.M
	Fn6011(m, fg, b+252, b+204, b+240)
	a = m.M
	SQ = *(*int32)(unsafe.Add(a, uint32(b)+252))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = SQ
	oL = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = oL
	SR = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = SR
	oM = m.Env.PyTuple_FromArray(m, b+80, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = oM
	if oM == b9 {
		goto aG
	}
	ie = *(*int32)(unsafe.Add(a, uint32(b)+228))
	bd = Fn5736(m, ie, oM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bd
	DN = *(*int32)(unsafe.Add(a, uint32(ie)))
	if 1073741823 < DN {
		goto b1
	}
	DO = DN + -1
	*(*int32)(unsafe.Add(a, uint32(ie))) = DO
	if DO != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, ie)
	a = m.M
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = 0
	oN = *(*int32)(unsafe.Add(a, uint32(b)+220))
	DP = *(*int32)(unsafe.Add(a, uint32(oN)))
	if 1073741823 < DP {
		goto b2
	}
	DQ = DP + -1
	*(*int32)(unsafe.Add(a, uint32(oN))) = DQ
	if DQ != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, oN)
	a = m.M
b2:
	DR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = DR
	if bd == DR {
		goto aG
	}
	SS = m.G18
	if bd == SS {
		goto b3
	}
	ST = m.G17
	if bd == ST {
		goto b3
	}
	SU = m.G5
	if bd != SU {
		goto f4
	}
b3:
	SV = m.G18
	oO = base.B2i32(bd == SV)
f5:
	DS = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < DS {
		goto b4
	}
	DT = DS + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = DT
	if DT != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
b4:
	DU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = DU
	if oO < DU {
		goto aG
	}
	if oO != 0 {
		goto f6
	}
	SX = m.Env.PyThreadState_Get(m)
	a = m.M
	SY = *(*int32)(unsafe.Add(a, uint32(b)+252))
	SZ = *(*int32)(unsafe.Add(a, uint32(b)+240))
	Fn5725(m, SX, SY, oL, SZ)
	a = m.M
	oP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = oP
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = oP
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = oP
aG:
	S0 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	S1 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	S2 = *(*int32)(unsafe.Add(a, uint32(b)+224))
	Fn6015(m, fg, S0, S1, S2)
	a = m.M
	dm = d
	dn = a5
	do = i
	dp = j
	dq = k
	dr = l
	ds = n
	dt = o
	du = p
	dv = q
	dw = r
	dx = s
	dy = t
	dz = u
	dA = v
	dB = w
	dC = x
	dD = y
	dE = z
	dF = A
	dG = B
	dH = C
	dI = ar
	dJ = D
	f0 = kK
	goto k
b5:
	ad = 0
	i = ad
	j = ad
	k = ad
	l = ad
	n = ad
	o = ad
	p = ad
	q = ad
	r = ad
	s = ad
	t = ad
	u = ad
	v = ad
	w = ad
	x = ad
	y = ad
	z = ad
	A = G
	B = g
	C = F
	D = ad
	O = 1534
	P = DK
	Q = DL
	goto a
b6:
	DK = 0
	DL = gF
	goto b5
b7:
	an = 0
	i = DE
	j = DF
	k = an
	l = an
	n = an
	o = an
	p = an
	q = an
	r = an
	s = an
	t = an
	u = an
	v = an
	w = an
	x = an
	y = an
	z = c
	A = G
	B = g
	C = F
	D = DG
	O = DH
	P = DI
	Q = DJ
	goto a
b8:
	id = 0
	DE = id
	DF = DC
	DG = id
	DH = DD
	DI = id
	DJ = id
	goto b7
b9:
	oK = 0
	DE = oK
	DF = oK
	DG = oK
	DH = Dz
	DI = DA
	DJ = DB
	goto b7
ca:
	Dz = s2
	DA = 0
	DB = s1
	goto b9
cb:
	i = Dk
	j = Dl
	k = Dm
	l = Dn
	n = Do
	o = Dp
	p = Dq
	q = Dr
	r = Ds
	s = Dt
	t = Du
	u = lB
	v = bh
	w = L
	x = U
	y = I
	z = c
	A = G
	B = g
	C = F
	D = Dv
	O = Dw
	P = Dx
	Q = Dy
	goto a
cc:
	bc = 0
	Dk = bc
	Dl = bc
	Dm = bc
	Dn = bc
	Do = bc
	Dp = bc
	Dq = bc
	Dr = bc
	Ds = bc
	Dt = Z
	Du = ac
	Dv = bc
	Dw = Di
	Dx = bL
	Dy = Dj
	goto cb
cd:
	Di = 1550
	Dj = 0
	goto cc
ce:
	Dk = C4
	Dl = C5
	Dm = C6
	Dn = C7
	Do = C8
	Dp = C9
	Dq = Da
	Dr = Db
	Ds = Dc
	Dt = Dd
	Du = h
	Dv = De
	Dw = Df
	Dx = Dg
	Dy = Dh
	goto cb
cf:
	b8 = 0
	C4 = CY
	C5 = CZ
	C6 = b8
	C7 = b8
	C8 = b8
	C9 = b8
	Da = b8
	Db = b8
	Dc = b8
	Dd = Z
	De = C0
	Df = C1
	Dg = C2
	Dh = C3
	goto ce
cg:
	CX = 0
	CY = CT
	CZ = CX
	C0 = CX
	C1 = CU
	C2 = CV
	C3 = CW
	goto cf
aH:
	CS = 0
	CT = oI
	CU = oJ
	CV = CS
	CW = CS
	goto cg
ch:
	oI = fs
	oJ = 1551
	goto aH
ci:
	oI = fu
	oJ = 1554
	goto aH
aI:
	CR = 0
	CY = CR
	CZ = oE
	C0 = CR
	C1 = oF
	C2 = oG
	C3 = oH
	goto cf
cj:
	b7 = 0
	C4 = CL
	C5 = CM
	C6 = b7
	C7 = b7
	C8 = b7
	C9 = b7
	Da = b7
	Db = b7
	Dc = b7
	Dd = c7
	De = CN
	Df = CO
	Dg = CP
	Dh = CQ
	goto ce
ck:
	CL = CG
	CM = 0
	CN = CH
	CO = CI
	CP = CJ
	CQ = CK
	goto cj
cl:
	CG = 0
	CH = CC
	CI = CD
	CJ = CE
	CK = CF
	goto ck
l:
	CB = 0
	CC = CB
	CD = fY
	CE = CB
	CF = fZ
	goto cl
cm:
	CA = 0
	CC = u7
	CD = Cz
	CE = CA
	CF = CA
	goto cl
aJ:
	fY = 1565
	fZ = oD
	goto l
aK:
	fY = 1567
	fZ = oC
	goto l
cn:
	b6 = 0
	i = Cu
	j = Cv
	k = b6
	l = b6
	n = b6
	o = b6
	p = b6
	q = b6
	r = b6
	s = Z
	t = ac
	u = ah
	v = ai
	w = L
	x = U
	y = I
	z = c
	A = G
	B = g
	C = F
	D = Cw
	O = 1572
	P = Cx
	Q = Cy
	goto a
co:
	ic = 0
	Cu = ic
	Cv = ic
	Cw = ic
	Cx = ic
	Cy = vE
	goto cn
cp:
	dj = 0
	i = Cp
	j = dj
	k = dj
	l = dj
	n = dj
	o = dj
	p = dj
	q = fB
	r = fz
	s = Z
	t = ac
	u = ah
	v = ai
	w = L
	x = U
	y = I
	z = c
	A = G
	B = g
	C = F
	D = Cq
	O = Cr
	P = Cs
	Q = Ct
	goto a
cq:
	Co = 0
	Cp = Co
	Cq = Co
	Cr = Cl
	Cs = Cm
	Ct = Cn
	goto cp
cr:
	Cl = 1574
	Cm = 0
	Cn = g7
	goto cq
aL:
	Cp = oy
	Cq = 0
	Cr = oz
	Cs = oA
	Ct = oB
	goto cp
cs:
	oy = v4
	oz = mc
	oA = 0
	oB = as
	goto aL
ct:
	ib = 0
	i = Cg
	j = ib
	k = ib
	l = ib
	n = ib
	o = Ch
	p = az
	q = at
	r = au
	s = Z
	t = ac
	u = ah
	v = ai
	w = L
	x = U
	y = I
	z = c
	A = G
	B = g
	C = F
	D = Ci
	O = 1584
	P = Cj
	Q = Ck
	goto a
aM:
	Cf = 0
	Cg = Cf
	Ch = ov
	Ci = Cf
	Cj = ow
	Ck = ox
	goto ct
s:
	ov = h9
	ow = ia
	ox = 0
	goto aM
aN:
	SJ = m.G5
	ov = SJ
	ow = ou
	ox = 0
	goto aM
aO:
	Cc = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < Cc {
		goto cu
	}
	Cd = Cc + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = Cd
	if Cd != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
cu:
	SD = m.G5
	Ce = 0
	SE = Fn5919(m)
	a = m.M
	if SE != 0 {
		h9 = SD
		ia = Ce
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ot
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = os
	SF = m.G1
	SG = m.G9
	SH = *(*int32)(unsafe.Add(a, uint32(SG)))
	SI = m.Env.PyErr_Format(m, SH, SF+53039, b+64)
	a = m.M
	ou = Ce
	goto aN
c:
	Cb = 0
	i = Cb
	j = Cb
	k = am
	l = ap
	n = aj
	o = bu
	p = bv
	q = at
	r = au
	s = Z
	t = ac
	u = ah
	v = ai
	w = L
	x = U
	y = I
	z = c
	A = G
	B = g
	C = F
	D = bw
	O = bx
	P = by
	Q = bz
	goto a
cv:
	bu = B7
	bv = az
	bw = 0
	bx = B8
	by = B9
	bz = Ca
	goto c
cw:
	if xu == 0 {
		goto f7
	}
	OI = m.G1
	mI = *(*int32)(unsafe.Add(a, uint32(OI)+uint32(_consts[29])))
	xv = *(*int32)(unsafe.Add(a, uint32(mI)))
	if 1073741823 < xv {
		fH = mI
		goto f8
	}
	*(*int32)(unsafe.Add(a, uint32(mI))) = xv + 1
	OJ = m.G1
	OK = *(*int32)(unsafe.Add(a, uint32(OJ)+uint32(_consts[29])))
	fH = OK
f8:
	xw = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < xw {
		goto cx
	}
	xx = xw + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = xx
	if xx != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
cx:
	xy = m.G5
	fI = *(*int32)(unsafe.Add(a, uint32(xy)))
	if 1073741823 < fI {
		f = xy
		V = fH
		goto m
	}
	xz = m.G5
	*(*int32)(unsafe.Add(a, uint32(xz))) = fI + 1
	if fI == 1073741823 {
		f = xz
		V = fH
		goto m
	}
	xA = m.G5
	*(*int32)(unsafe.Add(a, uint32(xA))) = fI
	if fI != 0 {
		f = xA
		V = fH
		goto m
	}
	xB = m.G5
	m.Env.X_Py_Dealloc(m, xB)
	a = m.M
	f = xB
	V = fH
m:
	Ps = m.G18
	if am == Ps {
		goto cy
	}
	Pt = m.G17
	if am == Pt {
		goto cy
	}
	Pu = m.G5
	if am != Pu {
		goto f9
	}
cy:
	Pv = m.G18
	yb = base.B2i32(am == Pv)
ga:
	if yb == 0 {
		goto cz
	}
	m1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = m1
	Pw = m.G1
	Px = *(*int32)(unsafe.Add(a, uint32(Pw)+uint32(_consts[30])))
	fM = Fn5681(m, Px)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fM
	if fM == m1 {
		goto cA
	}
	Py = m.G1
	yc = *(*int32)(unsafe.Add(a, uint32(Py)+uint32(_consts[31])))
	Pz = *(*int32)(unsafe.Add(a, uint32(fM)+4))
	yd = *(*int32)(unsafe.Add(a, uint32(Pz)+72))
	if yd == 0 {
		goto gb
	}
	PA = m.T0[yd].(func(*base.Module, int32, int32) int32)(m, fM, yc)
	a = m.M
	aB = PA
gc:
	if aB == 0 {
		goto cA
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	ye = *(*int32)(unsafe.Add(a, uint32(m2)))
	if 1073741823 < ye {
		goto cB
	}
	yf = ye + -1
	*(*int32)(unsafe.Add(a, uint32(m2))) = yf
	if yf != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, m2)
	a = m.M
cB:
	yg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = yg
	PC = m.G1
	yh = *(*int32)(unsafe.Add(a, uint32(PC)+uint32(_consts[32])))
	PD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	yi = *(*int32)(unsafe.Add(a, uint32(PD)+72))
	if yi == yg {
		goto gd
	}
	PE = m.T0[yi].(func(*base.Module, int32, int32) int32)(m, d, yh)
	a = m.M
	hw = PE
ge:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = hw
	m3 = 0
	yj = 1594
	if hw == m3 {
		oi = m3
		goto cC
	}
	PG = m.G1
	hx = m.Env.PyObject_Repr(m, hw)
	a = m.M
	if hx != 0 {
		goto gf
	}
	yk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = yk
	oi = yk
cC:
	b0 = f
	b1 = V
	b2 = 0
	b3 = yj
	b4 = aB
	b5 = oi
i:
	oj = 0
	ok = b0
	ol = b1
	om = b2
	on = b3
	oo = b4
	op = b5
cD:
	i = oj
	j = 0
	k = am
	l = ap
	n = aj
	o = ok
	p = ol
	q = at
	r = au
	s = Z
	t = ac
	u = ah
	v = ai
	w = L
	x = U
	y = I
	z = c
	A = G
	B = g
	C = F
	D = om
	O = on
	P = oo
	Q = op
	goto a
cE:
	oX = xr
	oY = 0
	goto aE
gg:
	OF = *(*int32)(unsafe.Add(a, uint32(b)+236))
	OG = *(*int32)(unsafe.Add(a, uint32(b)+232))
	OH = *(*int32)(unsafe.Add(a, uint32(b)+228))
	Fn6015(m, cY, OF, OG, OH)
	a = m.M
	dk = cZ
	dl = 1523
	goto h
as:
	xr = 0
	xs = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < xs {
		goto cE
	}
	xt = xs + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = xt
	if xt != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	oX = xr
	oY = 0
	goto aE
fF:
	OD = m.G4
	OE = *(*int32)(unsafe.Add(a, uint32(OD)))
	m.Env.PyErr_SetObject(m, OE, qG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	goto as
fG:
	gk = m.T0[qI].(func(*base.Module, int32, int32, int32) int32)(m, bH, qE, qF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = gk
	if gk == 0 {
		goto as
	}
	Ig = *(*int32)(unsafe.Add(a, uint32(gk)+4))
	j8 = gk
	qK = Ig
	goto fI
fJ:
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = j9
	ka = *(*int32)(unsafe.Add(a, uint32(j8)+8))
	qL = *(*int32)(unsafe.Add(a, uint32(j9)))
	if 1073741823 < qL {
		goto gh
	}
	*(*int32)(unsafe.Add(a, uint32(j9))) = qL + 1
gh:
	qM = *(*int32)(unsafe.Add(a, uint32(ka)))
	if 1073741823 < qM {
		goto gi
	}
	*(*int32)(unsafe.Add(a, uint32(ka))) = qM + 1
gi:
	kb = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ka
	kc = 1
	kd = b + 128
	qN = *(*int32)(unsafe.Add(a, uint32(kb)))
	if 1073741823 < qN {
		gl = kc
		gm = kd
		goto aq
	}
	qO = qN + -1
	*(*int32)(unsafe.Add(a, uint32(kb))) = qO
	if qO != 0 {
		gl = kc
		gm = kd
		goto aq
	}
	m.Env.X_Py_Dealloc(m, kb)
	a = m.M
	gl = kc
	gm = kd
	goto aq
fM:
	qZ = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < qZ {
		goto gj
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = qZ + 1
gj:
	ki = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	q0 = *(*int32)(unsafe.Add(a, uint32(ki)))
	if 1073741823 < q0 {
		goto gk
	}
	*(*int32)(unsafe.Add(a, uint32(ki))) = q0 + 1
gk:
	In = m.Env.PyException_GetTraceback(m, bI)
	a = m.M
	bl = ki
	e8 = bI
	bm = In
	goto fN
fO:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	Ip = m.G1
	Iq = *(*int32)(unsafe.Add(a, uint32(Ip)+uint32(_consts[33])))
	e9 = Fn5681(m, Iq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = e9
	if e9 != 0 {
		goto gl
	}
	gp = 0
	ra = gp
	rb = gp
	rc = gp
	rd = gp
gm:
	Y = 0
	dm = l1
	dn = Y
	do = ra
	dp = rb
	dq = rc
	dr = Y
	ds = Y
	dt = Y
	du = Y
	dv = Y
	dw = Y
	dx = Y
	dy = Y
	dz = Y
	dA = Y
	dB = Y
	dC = Y
	dD = Y
	dE = Y
	dF = Y
	dG = Y
	dH = Y
	dI = Y
	dJ = rd
	f0 = 1510
	goto k
gn:
	re = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = re
	Ix = m.G5
	if l2 == Ix {
		d = l1
		goto gp
	}
	rf = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < rf {
		goto gq
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = rf + 1
gq:
	rg = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < rg {
		goto cF
	}
	rh = rg + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = rh
	if rh != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
cF:
	d = l2
gp:
	Iy = m.G1
	Iz = *(*int32)(unsafe.Add(a, uint32(Iy)+uint32(_consts[34])))
	bn = Fn5681(m, Iz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bn
	kq = 1514
	if bn == 0 {
		D4 = re
		goto bY
	}
	IA = m.G18
	if bn == IA {
		goto cG
	}
	IB = m.G17
	if bn == IB {
		goto cG
	}
	IC = m.G5
	if bn != IC {
		goto gr
	}
cG:
	ID = m.G18
	rk = base.B2i32(bn != ID)
	gs = bn
gs:
	rl = *(*int32)(unsafe.Add(a, uint32(gs)))
	if 1073741823 < rl {
		goto cH
	}
	rm = rl + -1
	*(*int32)(unsafe.Add(a, uint32(gs))) = rm
	if rm != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, gs)
	a = m.M
cH:
	rn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = rn
	if rk == rn {
		goto cI
	}
	IF = m.G1
	ro = *(*int32)(unsafe.Add(a, uint32(IF)+uint32(_consts[35])))
	kr = *(*int32)(unsafe.Add(a, uint32(d)+4))
	IG = *(*int32)(unsafe.Add(a, uint32(kr)+4))
	rp = *(*int32)(unsafe.Add(a, uint32(IG)+72))
	if rp == 0 {
		goto gt
	}
	IH = m.T0[rp].(func(*base.Module, int32, int32) int32)(m, kr, ro)
	a = m.M
	gt = IH
gu:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = gt
	if gt != 0 {
		goto gv
	}
	dk = 0
	dl = kq
	goto h
gl:
	Ir = *(*int32)(unsafe.Add(a, uint32(e9)+4))
	Is = m.G12
	if Ir != Is {
		gq = -2147483647
		gr = a4
		goto aP
	}
	kj = *(*int32)(unsafe.Add(a, uint32(e9)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = kj
	kk = *(*int32)(unsafe.Add(a, uint32(e9)+8))
	q3 = *(*int32)(unsafe.Add(a, uint32(kj)))
	if 1073741823 < q3 {
		goto gw
	}
	*(*int32)(unsafe.Add(a, uint32(kj))) = q3 + 1
gw:
	q4 = *(*int32)(unsafe.Add(a, uint32(kk)))
	if 1073741823 < q4 {
		goto gx
	}
	*(*int32)(unsafe.Add(a, uint32(kk))) = q4 + 1
gx:
	kl = *(*int32)(unsafe.Add(a, uint32(b)+248))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = kk
	km = 2
	kn = b + 128
	q5 = *(*int32)(unsafe.Add(a, uint32(kl)))
	if 1073741823 < q5 {
		gq = km
		gr = kn
		goto aP
	}
	q6 = q5 + -1
	*(*int32)(unsafe.Add(a, uint32(kl))) = q6
	if q6 != 0 {
		gq = km
		gr = kn
		goto aP
	}
	m.Env.X_Py_Dealloc(m, kl)
	a = m.M
	gq = km
	gr = kn
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = l1
	It = *(*int32)(unsafe.Add(a, uint32(b)+252))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = It
	Iu = *(*int32)(unsafe.Add(a, uint32(b)+248))
	Iv = Fn5687(m, Iu, gr, gq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = Iv
	Iw = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Fn5650(m, Iw)
	a = m.M
	q7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = q7
	ko = *(*int32)(unsafe.Add(a, uint32(b)+248))
	q8 = *(*int32)(unsafe.Add(a, uint32(ko)))
	if 1073741823 < q8 {
		goto cJ
	}
	q9 = q8 + -1
	*(*int32)(unsafe.Add(a, uint32(ko))) = q9
	if q9 != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, ko)
	a = m.M
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	ar = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if ar != 0 {
		goto gn
	}
	kp = 0
	ra = kp
	rb = kp
	rc = q7
	rd = kp
	goto gm
gr:
	ri = 0
	rj = m.Env.PyObject_IsTrue(m, bn)
	a = m.M
	if rj < ri {
		D4 = ri
		goto bY
	}
	IE = *(*int32)(unsafe.Add(a, uint32(b)+244))
	rk = base.B2i32(rj == 0)
	gs = IE
	goto gs
cI:
	cY = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn6012(m, cY, b+236, b+232, b+228)
	a = m.M
	rK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = rK
	IW = m.G1
	IX = *(*int32)(unsafe.Add(a, uint32(IW)+uint32(_consts[36])))
	fd = Fn5681(m, IX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fd
	if fd == rK {
		goto cK
	}
	IY = *(*int32)(unsafe.Add(a, uint32(fd)+4))
	IZ = m.G12
	if IY != IZ {
		gx = -2147483646
		gy = a4
		goto aQ
	}
	kE = *(*int32)(unsafe.Add(a, uint32(fd)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = kE
	kF = *(*int32)(unsafe.Add(a, uint32(fd)+8))
	rL = *(*int32)(unsafe.Add(a, uint32(kE)))
	if 1073741823 < rL {
		goto gy
	}
	*(*int32)(unsafe.Add(a, uint32(kE))) = rL + 1
gy:
	rM = *(*int32)(unsafe.Add(a, uint32(kF)))
	if 1073741823 < rM {
		goto gz
	}
	*(*int32)(unsafe.Add(a, uint32(kF))) = rM + 1
gz:
	kG = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = kF
	kH = 3
	kI = b + 128
	rN = *(*int32)(unsafe.Add(a, uint32(kG)))
	if 1073741823 < rN {
		gx = kH
		gy = kI
		goto aQ
	}
	rO = rN + -1
	*(*int32)(unsafe.Add(a, uint32(kG))) = rO
	if rO != 0 {
		gx = kH
		gy = kI
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, kG)
	a = m.M
	gx = kH
	gy = kI
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d
	I0 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = I0
	I1 = m.G1
	I2 = *(*int32)(unsafe.Add(a, uint32(I1)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = I2
	I3 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	I4 = Fn5687(m, I3, gy, gx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = I4
	I5 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Fn5650(m, I5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	kJ = *(*int32)(unsafe.Add(a, uint32(b)+240))
	rP = *(*int32)(unsafe.Add(a, uint32(kJ)))
	if 1073741823 < rP {
		goto cL
	}
	rQ = rP + -1
	*(*int32)(unsafe.Add(a, uint32(kJ))) = rQ
	if rQ != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, kJ)
	a = m.M
cL:
	rR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = rR
	rS = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if rS == rR {
		goto cK
	}
	gz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = gz
	I6 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	Fn5650(m, I6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = gz
	I7 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	Fn5650(m, I7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = gz
	I8 = *(*int32)(unsafe.Add(a, uint32(b)+228))
	Fn5650(m, I8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = gz
	a5 = rS
gA:
	Jm = m.G1
	rX = *(*int32)(unsafe.Add(a, uint32(Jm)+uint32(_consts[38])))
	Jn = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	rY = *(*int32)(unsafe.Add(a, uint32(Jn)+72))
	if rY == 0 {
		goto gB
	}
	Jo = m.T0[rY].(func(*base.Module, int32, int32) int32)(m, l0, rX)
	a = m.M
	bJ = Jo
gC:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bJ
	kK = 1527
	if bJ != 0 {
		goto gD
	}
	xp = 0
gE:
	xq = 0
	D0 = xq
	D1 = xq
	D2 = xp
	goto bZ
gt:
	II = m.Env.PyObject_GetAttr(m, kr, ro)
	a = m.M
	gt = II
	goto gu
gv:
	rq = 0
	IJ = m.G1
	IK = *(*int32)(unsafe.Add(a, uint32(IJ)+uint32(_consts[39])))
	rr = Fn5915(m, gt, IK)
	a = m.M
	if !(rq <= rr) {
		ks = 0
		Ea = ks
		Eb = ks
		Ec = rq
		Ed = ks
		Ee = kq
		goto bW
	}
	kt = *(*int32)(unsafe.Add(a, uint32(b)+244))
	rs = *(*int32)(unsafe.Add(a, uint32(kt)))
	if 1073741823 < rs {
		goto cM
	}
	rt = rs + -1
	*(*int32)(unsafe.Add(a, uint32(kt))) = rt
	if rt != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, kt)
	a = m.M
cM:
	fa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = fa
	if rr == fa {
		goto cI
	}
	ru = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ru
	IL = m.G1
	IM = *(*int32)(unsafe.Add(a, uint32(IL)+uint32(_consts[40])))
	fb = Fn5681(m, IM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = fb
	gu = 1515
	if fb == ru {
		dk = fa
		dl = gu
		goto h
	}
	IN = *(*int32)(unsafe.Add(a, uint32(fb)+4))
	IO = m.G12
	if IN != IO {
		gv = -2147483647
		gw = a4
		goto aR
	}
	ku = *(*int32)(unsafe.Add(a, uint32(fb)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ku
	kv = *(*int32)(unsafe.Add(a, uint32(fb)+8))
	rv = *(*int32)(unsafe.Add(a, uint32(ku)))
	if 1073741823 < rv {
		goto gF
	}
	*(*int32)(unsafe.Add(a, uint32(ku))) = rv + 1
gF:
	rw = *(*int32)(unsafe.Add(a, uint32(kv)))
	if 1073741823 < rw {
		goto gG
	}
	*(*int32)(unsafe.Add(a, uint32(kv))) = rw + 1
gG:
	kw = *(*int32)(unsafe.Add(a, uint32(b)+252))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = kv
	kx = 2
	ky = b + 128
	rx = *(*int32)(unsafe.Add(a, uint32(kw)))
	if 1073741823 < rx {
		gv = kx
		gw = ky
		goto aR
	}
	ry = rx + -1
	*(*int32)(unsafe.Add(a, uint32(kw))) = ry
	if ry != 0 {
		gv = kx
		gw = ky
		goto aR
	}
	m.Env.X_Py_Dealloc(m, kw)
	a = m.M
	gv = kx
	gw = ky
aR:
	IP = *(*int32)(unsafe.Add(a, uint32(b)+248))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = IP
	kz = m.G1
	IQ = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = IQ
	IR = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = IR
	fc = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fc
	if fc == 0 {
		dk = fa
		dl = gu
		goto h
	}
	rz = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < rz {
		rA = fc
		goto gH
	}
	*(*int32)(unsafe.Add(a, uint32(fc))) = rz + 1
	IS = *(*int32)(unsafe.Add(a, uint32(b)+240))
	rA = IS
gH:
	IT = *(*int32)(unsafe.Add(a, uint32(b)+252))
	IU = m.Env.PyObject_Vectorcall(m, IT, gw, gv, rA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = IU
	IV = *(*int32)(unsafe.Add(a, uint32(b)+248))
	Fn5650(m, IV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	kA = *(*int32)(unsafe.Add(a, uint32(b)+240))
	rB = *(*int32)(unsafe.Add(a, uint32(kA)))
	if 1073741823 < rB {
		goto cN
	}
	rC = rB + -1
	*(*int32)(unsafe.Add(a, uint32(kA))) = rC
	if rC != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, kA)
	a = m.M
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	kB = *(*int32)(unsafe.Add(a, uint32(b)+252))
	rD = *(*int32)(unsafe.Add(a, uint32(kB)))
	if 1073741823 < rD {
		goto cO
	}
	rE = rD + -1
	*(*int32)(unsafe.Add(a, uint32(kB))) = rE
	if rE != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, kB)
	a = m.M
cO:
	rF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = rF
	rG = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if rG == rF {
		dk = fa
		dl = gu
		goto h
	}
	kC = 0
	Fn5735(m, rG, kC, kC, kC)
	a = m.M
	kD = *(*int32)(unsafe.Add(a, uint32(b)+244))
	rH = *(*int32)(unsafe.Add(a, uint32(kD)))
	if 1073741823 < rH {
		goto cP
	}
	rI = rH + -1
	*(*int32)(unsafe.Add(a, uint32(kD))) = rI
	if rI != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, kD)
	a = m.M
cP:
	rJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = rJ
	dk = rJ
	dl = gu
	goto h
cK:
	I9 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Fn5650(m, I9)
	a = m.M
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cZ
	Ja = *(*int32)(unsafe.Add(a, uint32(b)+248))
	Fn5650(m, Ja)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cZ
	Jb = *(*int32)(unsafe.Add(a, uint32(b)+244))
	Fn5650(m, Jb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cZ
	Jc = *(*int32)(unsafe.Add(a, uint32(b)+240))
	Fn5650(m, Jc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cZ
	Jd = m.G4
	Je = *(*int32)(unsafe.Add(a, uint32(Jd)))
	Jf = Fn6013(m, cY, Je)
	a = m.M
	if Jf == cZ {
		goto gg
	}
	gA = *(*int32)(unsafe.Add(a, uint32(cY)+88))
	rT = 0
	*(*int32)(unsafe.Add(a, uint32(cY)+88)) = rT
	if gA == rT {
		goto aS
	}
	rU = *(*int32)(unsafe.Add(a, uint32(gA)))
	if 1073741823 < rU {
		goto aS
	}
	rV = rU + -1
	*(*int32)(unsafe.Add(a, uint32(gA))) = rV
	if rV != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, gA)
	a = m.M
aS:
	Jg = m.G5
	rW = *(*int32)(unsafe.Add(a, uint32(Jg)))
	if 1073741823 < rW {
		goto gI
	}
	Jh = m.G5
	*(*int32)(unsafe.Add(a, uint32(Jh))) = rW + 1
gI:
	Ji = *(*int32)(unsafe.Add(a, uint32(b)+236))
	Jj = *(*int32)(unsafe.Add(a, uint32(b)+232))
	Jk = *(*int32)(unsafe.Add(a, uint32(b)+228))
	Fn6015(m, cY, Ji, Jj, Jk)
	a = m.M
	Jl = m.G5
	a5 = Jl
	goto gA
gB:
	Jp = m.Env.PyObject_GetAttr(m, l0, rX)
	a = m.M
	bJ = Jp
	goto gC
gD:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bJ
	rZ = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < rZ {
		r0 = bJ
		goto gJ
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = rZ + 1
	Jq = *(*int32)(unsafe.Add(a, uint32(b)+240))
	r0 = Jq
gJ:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = r0
	kL = 0
	Jr = m.G1
	Js = *(*int32)(unsafe.Add(a, uint32(Jr)+uint32(_consts[22])))
	Jt = m.Env.PyObject_VectorcallMethod(m, Js, b+128, int32(-2147483646), kL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = Jt
	Ju = *(*int32)(unsafe.Add(a, uint32(b)+240))
	Fn5650(m, Ju)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = kL
	kM = *(*int32)(unsafe.Add(a, uint32(b)+252))
	r1 = *(*int32)(unsafe.Add(a, uint32(kM)))
	if 1073741823 < r1 {
		goto cQ
	}
	r2 = r1 + -1
	*(*int32)(unsafe.Add(a, uint32(kM))) = r2
	if r2 != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, kM)
	a = m.M
cQ:
	r3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = r3
	r4 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if r4 == r3 {
		goto b0
	}
	Jv = m.G1
	Jw = *(*int32)(unsafe.Add(a, uint32(Jv)+uint32(_consts[23])))
	fe = Fn6021(m, r4, Jw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = fe
	if fe == 0 {
		goto b0
	}
	r5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = r5
	Jx = m.G1
	Jy = *(*int32)(unsafe.Add(a, uint32(b)+244))
	Jz = *(*int32)(unsafe.Add(a, uint32(Jx)+uint32(_consts[24])))
	ff = Fn6021(m, Jy, Jz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ff
	if ff == r5 {
		goto cR
	}
	JA = *(*int32)(unsafe.Add(a, uint32(ff)+4))
	JB = m.G12
	if JA == JB {
		goto gK
	}
	gB = -2147483648
	gC = a4
aT:
	sa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = sa
	JC = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = JC
	JD = *(*int32)(unsafe.Add(a, uint32(b)+248))
	JE = Fn5687(m, JD, gC, gB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = JE
	JF = *(*int32)(unsafe.Add(a, uint32(b)+240))
	Fn5650(m, JF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = sa
	kS = *(*int32)(unsafe.Add(a, uint32(b)+248))
	sb = *(*int32)(unsafe.Add(a, uint32(kS)))
	if 1073741823 < sb {
		goto cS
	}
	sc = sb + -1
	*(*int32)(unsafe.Add(a, uint32(kS))) = sc
	if sc != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, kS)
	a = m.M
cS:
	sd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = sd
	gD = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if gD == sd {
		goto cR
	}
	se = *(*int32)(unsafe.Add(a, uint32(gD)))
	if 1073741823 < se {
		goto cT
	}
	sf = se + -1
	*(*int32)(unsafe.Add(a, uint32(gD))) = sf
	if sf != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, gD)
	a = m.M
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	kT = *(*int32)(unsafe.Add(a, uint32(b)+244))
	sg = *(*int32)(unsafe.Add(a, uint32(kT)))
	if 1073741823 < sg {
		goto cU
	}
	sh = sg + -1
	*(*int32)(unsafe.Add(a, uint32(kT))) = sh
	if sh != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, kT)
	a = m.M
cU:
	si = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = si
	fg = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn6012(m, fg, b+232, b+236, b+224)
	a = m.M
	JG = m.G1
	sj = *(*int32)(unsafe.Add(a, uint32(JG)+uint32(_consts[44])))
	JH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	sk = *(*int32)(unsafe.Add(a, uint32(JH)+72))
	if sk == si {
		goto gL
	}
	JI = m.T0[sk].(func(*base.Module, int32, int32) int32)(m, l0, sj)
	a = m.M
	c0 = JI
gM:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = c0
	if c0 == 0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = c0
	sl = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < sl {
		goto gN
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = sl + 1
gN:
	JK = m.G1
	sm = *(*int32)(unsafe.Add(a, uint32(JK)+uint32(_consts[32])))
	JL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	sn = *(*int32)(unsafe.Add(a, uint32(JL)+72))
	if sn == 0 {
		goto gO
	}
	JM = m.T0[sn].(func(*base.Module, int32, int32) int32)(m, d, sm)
	a = m.M
	gE = JM
gP:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = gE
	if gE == 0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gE
	JO = *(*int32)(unsafe.Add(a, uint32(b)+252))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = JO
	JP = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(JP)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = fh
	if fh == 0 {
		goto aU
	}
	so = *(*int32)(unsafe.Add(a, uint32(fh)))
	if 1073741823 < so {
		sp = fh
		goto gQ
	}
	*(*int32)(unsafe.Add(a, uint32(fh))) = so + 1
	JQ = *(*int32)(unsafe.Add(a, uint32(b)+220))
	sp = JQ
gQ:
	JR = m.G1
	JS = *(*int32)(unsafe.Add(a, uint32(JR)+uint32(_consts[46])))
	JT = m.Env.PyObject_VectorcallMethod(m, JS, b+128, int32(-2147483647), sp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = JT
	JU = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Fn5650(m, JU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	kU = *(*int32)(unsafe.Add(a, uint32(b)+240))
	sq = *(*int32)(unsafe.Add(a, uint32(kU)))
	if 1073741823 < sq {
		goto cV
	}
	sr = sq + -1
	*(*int32)(unsafe.Add(a, uint32(kU))) = sr
	if sr != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, kU)
	a = m.M
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	kV = *(*int32)(unsafe.Add(a, uint32(b)+220))
	ss = *(*int32)(unsafe.Add(a, uint32(kV)))
	if 1073741823 < ss {
		goto cW
	}
	st = ss + -1
	*(*int32)(unsafe.Add(a, uint32(kV))) = st
	if st != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, kV)
	a = m.M
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	kW = *(*int32)(unsafe.Add(a, uint32(b)+248))
	su = *(*int32)(unsafe.Add(a, uint32(kW)))
	if 1073741823 < su {
		goto cX
	}
	sv = su + -1
	*(*int32)(unsafe.Add(a, uint32(kW))) = sv
	if sv != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, kW)
	a = m.M
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	F = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if F != 0 {
		goto gR
	}
aU:
	K = 0
	i = K
	j = K
	k = K
	l = K
	n = K
	o = K
	p = K
	q = K
	r = K
	s = K
	t = K
	u = K
	v = K
	w = K
	x = K
	y = K
	z = K
	A = K
	B = K
	C = K
	D = K
	O = 1528
	P = K
	Q = K
	goto a
cR:
	xm = *(*int32)(unsafe.Add(a, uint32(fe)))
	if 1073741823 < xm {
		goto cY
	}
	xn = xm + -1
	*(*int32)(unsafe.Add(a, uint32(fe))) = xn
	if xn != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, fe)
	a = m.M
cY:
	xo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = xo
	xp = xo
	goto gE
gK:
	kN = *(*int32)(unsafe.Add(a, uint32(ff)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = kN
	kO = *(*int32)(unsafe.Add(a, uint32(ff)+8))
	r6 = *(*int32)(unsafe.Add(a, uint32(kN)))
	if 1073741823 < r6 {
		goto gS
	}
	*(*int32)(unsafe.Add(a, uint32(kN))) = r6 + 1
gS:
	r7 = *(*int32)(unsafe.Add(a, uint32(kO)))
	if 1073741823 < r7 {
		goto gT
	}
	*(*int32)(unsafe.Add(a, uint32(kO))) = r7 + 1
gT:
	kP = *(*int32)(unsafe.Add(a, uint32(b)+248))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = kO
	kQ = 1
	kR = b + 128
	r8 = *(*int32)(unsafe.Add(a, uint32(kP)))
	if 1073741823 < r8 {
		gB = kQ
		gC = kR
		goto aT
	}
	r9 = r8 + -1
	*(*int32)(unsafe.Add(a, uint32(kP))) = r9
	if r9 != 0 {
		gB = kQ
		gC = kR
		goto aT
	}
	m.Env.X_Py_Dealloc(m, kP)
	a = m.M
	gB = kQ
	gC = kR
	goto aT
gL:
	JJ = m.Env.PyObject_GetAttr(m, l0, sj)
	a = m.M
	c0 = JJ
	goto gM
gR:
	sw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = sw
	JV = m.G1
	sx = *(*int32)(unsafe.Add(a, uint32(JV)+uint32(_consts[47])))
	JW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	sy = *(*int32)(unsafe.Add(a, uint32(JW)+72))
	if sy == sw {
		goto gU
	}
	JX = m.T0[sy].(func(*base.Module, int32, int32) int32)(m, d, sx)
	a = m.M
	g = JX
gV:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = g
	sz = 0
	if g != 0 {
		goto gW
	}
	T = 0
	i = T
	j = T
	k = T
	l = T
	n = T
	o = T
	p = T
	q = T
	r = T
	s = T
	t = T
	u = T
	v = T
	w = T
	x = T
	y = T
	z = T
	A = T
	B = T
	C = F
	D = T
	O = 1530
	P = sz
	Q = T
	goto a
gO:
	JN = m.Env.PyObject_GetAttr(m, d, sm)
	a = m.M
	gE = JN
	goto gP
gU:
	JY = m.Env.PyObject_GetAttr(m, d, sx)
	a = m.M
	g = JY
	goto gV
gW:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	G = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = G
	if G == 0 {
		W = 0
		i = W
		j = W
		k = W
		l = W
		n = W
		o = W
		p = W
		q = W
		r = W
		s = W
		t = W
		u = W
		v = W
		w = W
		x = W
		y = W
		z = W
		A = W
		B = g
		C = F
		D = W
		O = 1532
		P = sz
		Q = W
		goto a
	}
	gF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = gF
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = gF
	JZ = m.G1
	J0 = *(*int32)(unsafe.Add(a, uint32(JZ)+uint32(_consts[48])))
	fi = Fn5681(m, J0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = fi
	if fi == gF {
		goto b6
	}
	J1 = m.G1
	sA = *(*int32)(unsafe.Add(a, uint32(J1)+uint32(_consts[49])))
	J2 = *(*int32)(unsafe.Add(a, uint32(fi)+4))
	sB = *(*int32)(unsafe.Add(a, uint32(J2)+72))
	if sB == 0 {
		goto gX
	}
	J3 = m.T0[sB].(func(*base.Module, int32, int32) int32)(m, fi, sA)
	a = m.M
	kX = J3
gY:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = kX
	if kX == 0 {
		goto b6
	}
	kY = *(*int32)(unsafe.Add(a, uint32(b)+220))
	sC = *(*int32)(unsafe.Add(a, uint32(kY)))
	if 1073741823 < sC {
		goto cZ
	}
	sD = sC + -1
	*(*int32)(unsafe.Add(a, uint32(kY))) = sD
	if sD != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, kY)
	a = m.M
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	kZ = *(*int32)(unsafe.Add(a, uint32(b)+240))
	J5 = *(*int32)(unsafe.Add(a, uint32(kZ)+4))
	J6 = m.G12
	if J5 != J6 {
		gG = -2147483647
		gH = a4
		goto aV
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = k0
	k1 = *(*int32)(unsafe.Add(a, uint32(kZ)+8))
	sE = *(*int32)(unsafe.Add(a, uint32(k0)))
	if 1073741823 < sE {
		goto gZ
	}
	*(*int32)(unsafe.Add(a, uint32(k0))) = sE + 1
gZ:
	sF = *(*int32)(unsafe.Add(a, uint32(k1)))
	if 1073741823 < sF {
		goto g0
	}
	*(*int32)(unsafe.Add(a, uint32(k1))) = sF + 1
g0:
	k2 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = k1
	k3 = 2
	k4 = b + 128
	sG = *(*int32)(unsafe.Add(a, uint32(k2)))
	if 1073741823 < sG {
		gG = k3
		gH = k4
		goto aV
	}
	sH = sG + -1
	*(*int32)(unsafe.Add(a, uint32(k2))) = sH
	if sH != 0 {
		gG = k3
		gH = k4
		goto aV
	}
	m.Env.X_Py_Dealloc(m, k2)
	a = m.M
	gG = k3
	gH = k4
aV:
	J7 = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = J7
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d
	J8 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = J8
	J9 = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(J9)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = fj
	if fj == 0 {
		goto g1
	}
	sI = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < sI {
		sJ = fj
		goto g2
	}
	*(*int32)(unsafe.Add(a, uint32(fj))) = sI + 1
	Ka = *(*int32)(unsafe.Add(a, uint32(b)+220))
	sJ = Ka
g2:
	Kb = *(*int32)(unsafe.Add(a, uint32(b)+240))
	Kc = m.Env.PyObject_Vectorcall(m, Kb, gH, gG, sJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = Kc
	Kd = *(*int32)(unsafe.Add(a, uint32(b)+248))
	Fn5650(m, Kd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	k5 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	sK = *(*int32)(unsafe.Add(a, uint32(k5)))
	if 1073741823 < sK {
		goto c0
	}
	sL = sK + -1
	*(*int32)(unsafe.Add(a, uint32(k5))) = sL
	if sL != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, k5)
	a = m.M
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	k6 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	sM = *(*int32)(unsafe.Add(a, uint32(k6)))
	if 1073741823 < sM {
		goto c1
	}
	sN = sM + -1
	*(*int32)(unsafe.Add(a, uint32(k6))) = sN
	if sN != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, k6)
	a = m.M
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	c = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if c != 0 {
		goto g3
	}
g1:
	sO = 0
	DK = sO
	DL = sO
	goto b5
gX:
	J4 = m.Env.PyObject_GetAttr(m, fi, sA)
	a = m.M
	kX = J4
	goto gY
g3:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = c
	sP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < sP {
		goto g4
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = sP + 1
g4:
	Ke = m.G1
	sQ = *(*int32)(unsafe.Add(a, uint32(Ke)+uint32(_consts[44])))
	Kf = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	sR = *(*int32)(unsafe.Add(a, uint32(Kf)+72))
	if sR == 0 {
		goto g5
	}
	Kg = m.T0[sR].(func(*base.Module, int32, int32) int32)(m, l0, sQ)
	a = m.M
	gI = Kg
g6:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = gI
	sS = 1535
	if gI != 0 {
		goto g7
	}
	gO = sS
	gP = 0
aW:
	Dz = gO
	DA = gP
	DB = 0
	goto b9
g5:
	Kh = m.Env.PyObject_GetAttr(m, l0, sQ)
	a = m.M
	gI = Kh
	goto g6
aX:
	gQ = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn6012(m, gQ, b+216, b+212, b+208)
	a = m.M
	tr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = tr
	KL = m.G1
	KM = *(*int32)(unsafe.Add(a, uint32(KL)+uint32(_consts[51])))
	fm = Fn5681(m, KM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = fm
	if fm == tr {
		goto t
	}
	KN = m.G1
	ts = *(*int32)(unsafe.Add(a, uint32(KN)+uint32(_consts[52])))
	KO = *(*int32)(unsafe.Add(a, uint32(fm)+4))
	tt = *(*int32)(unsafe.Add(a, uint32(KO)+72))
	if tt == 0 {
		goto g8
	}
	KP = m.T0[tt].(func(*base.Module, int32, int32) int32)(m, fm, ts)
	a = m.M
	lj = KP
g9:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = lj
	if lj == 0 {
		goto t
	}
	lk = *(*int32)(unsafe.Add(a, uint32(b)+248))
	tu = *(*int32)(unsafe.Add(a, uint32(lk)))
	if 1073741823 < tu {
		goto c2
	}
	tv = tu + -1
	*(*int32)(unsafe.Add(a, uint32(lk))) = tv
	if tv != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, lk)
	a = m.M
c2:
	tw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = tw
	KR = m.G1
	tx = *(*int32)(unsafe.Add(a, uint32(KR)+uint32(_consts[53])))
	KS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ty = *(*int32)(unsafe.Add(a, uint32(KS)+72))
	if ty == tw {
		goto ha
	}
	KT = m.T0[ty].(func(*base.Module, int32, int32) int32)(m, l0, tx)
	a = m.M
	ll = KT
hb:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ll
	if ll == 0 {
		goto t
	}
	lm = *(*int32)(unsafe.Add(a, uint32(b)+244))
	KV = *(*int32)(unsafe.Add(a, uint32(lm)+4))
	KW = m.G12
	if KV != KW {
		gR = -2147483647
		gS = a4
		goto aY
	}
	ln = *(*int32)(unsafe.Add(a, uint32(lm)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ln
	lo = *(*int32)(unsafe.Add(a, uint32(lm)+8))
	tz = *(*int32)(unsafe.Add(a, uint32(ln)))
	if 1073741823 < tz {
		goto hc
	}
	*(*int32)(unsafe.Add(a, uint32(ln))) = tz + 1
hc:
	tA = *(*int32)(unsafe.Add(a, uint32(lo)))
	if 1073741823 < tA {
		goto hd
	}
	*(*int32)(unsafe.Add(a, uint32(lo))) = tA + 1
hd:
	lp = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = lo
	lq = 2
	lr = b + 128
	tB = *(*int32)(unsafe.Add(a, uint32(lp)))
	if 1073741823 < tB {
		gR = lq
		gS = lr
		goto aY
	}
	tC = tB + -1
	*(*int32)(unsafe.Add(a, uint32(lp))) = tC
	if tC != 0 {
		gR = lq
		gS = lr
		goto aY
	}
	m.Env.X_Py_Dealloc(m, lp)
	a = m.M
	gR = lq
	gS = lr
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d
	KX = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = KX
	KY = *(*int32)(unsafe.Add(a, uint32(b)+248))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = KY
	KZ = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(KZ)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = fn
	if fn == 0 {
		goto t
	}
	tD = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < tD {
		tE = fn
		goto he
	}
	*(*int32)(unsafe.Add(a, uint32(fn))) = tD + 1
	K0 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	tE = K0
he:
	K1 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	K2 = m.Env.PyObject_Vectorcall(m, K1, gS, gR, tE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = K2
	K3 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	Fn5650(m, K3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	ls = *(*int32)(unsafe.Add(a, uint32(b)+248))
	tF = *(*int32)(unsafe.Add(a, uint32(ls)))
	if 1073741823 < tF {
		goto c3
	}
	tG = tF + -1
	*(*int32)(unsafe.Add(a, uint32(ls))) = tG
	if tG != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, ls)
	a = m.M
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	lt = *(*int32)(unsafe.Add(a, uint32(b)+252))
	tH = *(*int32)(unsafe.Add(a, uint32(lt)))
	if 1073741823 < tH {
		goto c4
	}
	tI = tH + -1
	*(*int32)(unsafe.Add(a, uint32(lt))) = tI
	if tI != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, lt)
	a = m.M
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	lu = *(*int32)(unsafe.Add(a, uint32(b)+244))
	tJ = *(*int32)(unsafe.Add(a, uint32(lu)))
	if 1073741823 < tJ {
		goto c5
	}
	tK = tJ + -1
	*(*int32)(unsafe.Add(a, uint32(lu))) = tK
	if tK != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, lu)
	a = m.M
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if U != 0 {
		goto hf
	}
t:
	K4 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Fn5650(m, K4)
	a = m.M
	fo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = fo
	K5 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	Fn5650(m, K5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = fo
	K6 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Fn5650(m, K6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = fo
	K7 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	Fn5650(m, K7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = fo
	K8 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	Fn5650(m, K8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fo
	K9 = m.G11
	La = *(*int32)(unsafe.Add(a, uint32(K9)))
	Lb = Fn6013(m, gQ, La)
	a = m.M
	if Lb != 0 {
		goto hg
	}
	t4 = 1543
hh:
	Lx = *(*int32)(unsafe.Add(a, uint32(b)+216))
	Ly = *(*int32)(unsafe.Add(a, uint32(b)+212))
	Lz = *(*int32)(unsafe.Add(a, uint32(b)+208))
	Fn6015(m, gQ, Lx, Ly, Lz)
	a = m.M
	ab = 0
	i = ab
	j = ab
	k = ab
	l = ab
	n = ab
	o = ab
	p = ab
	q = ab
	r = ab
	s = ab
	t = ab
	u = ab
	v = ab
	w = ab
	x = ab
	y = I
	z = c
	A = G
	B = g
	C = F
	D = ab
	O = t4
	P = ab
	Q = ab
	goto a
hi:
	to = m.G5
	tp = *(*int32)(unsafe.Add(a, uint32(to)))
	if 1073741823 < tp {
		I = to
		goto aX
	}
	tq = m.G5
	*(*int32)(unsafe.Add(a, uint32(tq))) = tp + 1
	I = tq
	goto aX
hj:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	I = tn
	goto aX
g7:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gI
	Ki = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Ki
	k7 = 0
	Kj = m.G1
	Kk = *(*int32)(unsafe.Add(a, uint32(Kj)+uint32(_consts[55])))
	Kl = m.Env.PyObject_VectorcallMethod(m, Kk, b+128, int32(-2147483646), k7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = Kl
	Km = *(*int32)(unsafe.Add(a, uint32(b)+240))
	Fn5650(m, Km)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = k7
	k8 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	sT = *(*int32)(unsafe.Add(a, uint32(k8)))
	if 1073741823 < sT {
		goto c6
	}
	sU = sT + -1
	*(*int32)(unsafe.Add(a, uint32(k8))) = sU
	if sU != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, k8)
	a = m.M
c6:
	sV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = sV
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if gJ == sV {
		DC = k7
		DD = sS
		goto b8
	}
	sW = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if 1073741823 < sW {
		goto c7
	}
	sX = sW + -1
	*(*int32)(unsafe.Add(a, uint32(gJ))) = sX
	if sX != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, gJ)
	a = m.M
c7:
	sY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = sY
	Kn = m.G1
	sZ = *(*int32)(unsafe.Add(a, uint32(Kn)+uint32(_consts[44])))
	Ko = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s0 = *(*int32)(unsafe.Add(a, uint32(Ko)+72))
	if s0 == sY {
		goto hk
	}
	Kp = m.T0[s0].(func(*base.Module, int32, int32) int32)(m, l0, sZ)
	a = m.M
	c1 = Kp
hl:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = c1
	s1 = 0
	s2 = 1537
	if c1 == s1 {
		goto ca
	}
	Kr = m.G1
	s3 = *(*int32)(unsafe.Add(a, uint32(Kr)+uint32(_consts[56])))
	Ks = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	s4 = *(*int32)(unsafe.Add(a, uint32(Ks)+72))
	if s4 == 0 {
		goto hm
	}
	Kt = m.T0[s4].(func(*base.Module, int32, int32) int32)(m, c1, s3)
	a = m.M
	k9 = Kt
hn:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = k9
	if k9 == 0 {
		goto ca
	}
	la = *(*int32)(unsafe.Add(a, uint32(b)+244))
	s5 = *(*int32)(unsafe.Add(a, uint32(la)))
	if 1073741823 < s5 {
		goto c8
	}
	s6 = s5 + -1
	*(*int32)(unsafe.Add(a, uint32(la))) = s6
	if s6 != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, la)
	a = m.M
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	Kv = m.G18
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if Kv == c2 {
		goto c9
	}
	Kw = m.G17
	if c2 == Kw {
		goto c9
	}
	Kx = m.G5
	if c2 != Kx {
		goto ho
	}
c9:
	Ky = m.G18
	s9 = base.B2i32(c2 != Ky)
	gK = c2
hp:
	ta = *(*int32)(unsafe.Add(a, uint32(gK)))
	if 1073741823 < ta {
		goto da
	}
	tb = ta + -1
	*(*int32)(unsafe.Add(a, uint32(gK))) = tb
	if tb != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, gK)
	a = m.M
da:
	gL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = gL
	if s9 != 0 {
		goto hi
	}
	tc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = tc
	KA = m.G1
	KB = *(*int32)(unsafe.Add(a, uint32(KA)+uint32(_consts[57])))
	fk = Fn5681(m, KB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fk
	lb = 1538
	if fk == tc {
		gO = lb
		gP = gL
		goto aW
	}
	KC = *(*int32)(unsafe.Add(a, uint32(fk)+4))
	KD = m.G12
	if KC != KD {
		gM = -2147483647
		gN = a4
		goto aZ
	}
	lc = *(*int32)(unsafe.Add(a, uint32(fk)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = lc
	ld = *(*int32)(unsafe.Add(a, uint32(fk)+8))
	td = *(*int32)(unsafe.Add(a, uint32(lc)))
	if 1073741823 < td {
		goto hq
	}
	*(*int32)(unsafe.Add(a, uint32(lc))) = td + 1
hq:
	te = *(*int32)(unsafe.Add(a, uint32(ld)))
	if 1073741823 < te {
		goto hr
	}
	*(*int32)(unsafe.Add(a, uint32(ld))) = te + 1
hr:
	le = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ld
	lf = 2
	lg = b + 128
	tf = *(*int32)(unsafe.Add(a, uint32(le)))
	if 1073741823 < tf {
		gM = lf
		gN = lg
		goto aZ
	}
	tg = tf + -1
	*(*int32)(unsafe.Add(a, uint32(le))) = tg
	if tg != 0 {
		gM = lf
		gN = lg
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, le)
	a = m.M
	gM = lf
	gN = lg
aZ:
	KE = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = KE
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d
	KF = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = KF
	KG = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(KG)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = fl
	if fl == 0 {
		gO = lb
		gP = gL
		goto aW
	}
	th = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < th {
		ti = fl
		goto hs
	}
	*(*int32)(unsafe.Add(a, uint32(fl))) = th + 1
	KH = *(*int32)(unsafe.Add(a, uint32(b)+248))
	ti = KH
hs:
	KI = *(*int32)(unsafe.Add(a, uint32(b)+240))
	KJ = m.Env.PyObject_Vectorcall(m, KI, gN, gM, ti)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = KJ
	KK = *(*int32)(unsafe.Add(a, uint32(b)+244))
	Fn5650(m, KK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	lh = *(*int32)(unsafe.Add(a, uint32(b)+248))
	tj = *(*int32)(unsafe.Add(a, uint32(lh)))
	if 1073741823 < tj {
		goto db
	}
	tk = tj + -1
	*(*int32)(unsafe.Add(a, uint32(lh))) = tk
	if tk != 0 {
		goto db
	}
	m.Env.X_Py_Dealloc(m, lh)
	a = m.M
db:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	li = *(*int32)(unsafe.Add(a, uint32(b)+240))
	tl = *(*int32)(unsafe.Add(a, uint32(li)))
	if 1073741823 < tl {
		goto dc
	}
	tm = tl + -1
	*(*int32)(unsafe.Add(a, uint32(li))) = tm
	if tm != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, li)
	a = m.M
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	tn = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if tn != 0 {
		goto hj
	}
	gO = lb
	gP = gL
	goto aW
hk:
	Kq = m.Env.PyObject_GetAttr(m, l0, sZ)
	a = m.M
	c1 = Kq
	goto hl
hm:
	Ku = m.Env.PyObject_GetAttr(m, c1, s3)
	a = m.M
	k9 = Ku
	goto hn
ho:
	s7 = 0
	s8 = m.Env.PyObject_IsTrue(m, c2)
	a = m.M
	if s8 < s7 {
		DC = s7
		DD = s2
		goto b8
	}
	Kz = *(*int32)(unsafe.Add(a, uint32(b)+220))
	s9 = base.B2i32(s8 == 0)
	gK = Kz
	goto hp
hf:
	c6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = c6
	LA = *(*int32)(unsafe.Add(a, uint32(b)+216))
	Fn5650(m, LA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = c6
	LB = *(*int32)(unsafe.Add(a, uint32(b)+212))
	Fn5650(m, LB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c6
	LC = *(*int32)(unsafe.Add(a, uint32(b)+208))
	Fn5650(m, LC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = c6
	L = m.Env.PyList_New(m, c6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = L
	if L != 0 {
		goto ht
	}
	ak = 0
	i = ak
	j = ak
	k = ak
	l = ak
	n = ak
	o = ak
	p = ak
	q = ak
	r = ak
	s = ak
	t = ak
	u = ak
	v = ak
	w = ak
	x = U
	y = I
	z = c
	A = G
	B = g
	C = F
	D = ak
	O = 1547
	P = c6
	Q = ak
	goto a
g8:
	KQ = m.Env.PyObject_GetAttr(m, fm, ts)
	a = m.M
	lj = KQ
	goto g9
ha:
	KU = m.Env.PyObject_GetAttr(m, l0, tx)
	a = m.M
	ll = KU
	goto hb
hg:
	tL = m.G1
	Fn5700(m, tL+76530, 1543, tL+3818)
	a = m.M
	Fn6011(m, gQ, b+220, b+244, b+252)
	a = m.M
	lv = *(*int32)(unsafe.Add(a, uint32(b)+244))
	tM = *(*int32)(unsafe.Add(a, uint32(lv)))
	if 1073741823 < tM {
		c3 = lv
		goto hu
	}
	*(*int32)(unsafe.Add(a, uint32(lv))) = tM + 1
	Lc = *(*int32)(unsafe.Add(a, uint32(b)+244))
	c3 = Lc
hu:
	tN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = tN
	Ld = m.G1
	Le = *(*int32)(unsafe.Add(a, uint32(Ld)+uint32(_consts[59])))
	bo = Fn5681(m, Le)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bo
	if bo == tN {
		goto a0
	}
	Lf = m.G1
	tO = *(*int32)(unsafe.Add(a, uint32(Lf)+uint32(_consts[60])))
	Lg = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	tP = *(*int32)(unsafe.Add(a, uint32(Lg)+72))
	if tP == 0 {
		goto hv
	}
	Lh = m.T0[tP].(func(*base.Module, int32, int32) int32)(m, bo, tO)
	a = m.M
	bg = Lh
hw:
	if bg == 0 {
		goto a0
	}
	tQ = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < tQ {
		goto dd
	}
	tR = tQ + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = tR
	if tR != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	Lj = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	Lk = m.G12
	if Lj == Lk {
		goto hx
	}
	gT = -2147483647
	gU = a4
	bK = bg
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c3
	Ll = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Ll
	Lm = Fn5687(m, bK, gU, gT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = Lm
	Ln = *(*int32)(unsafe.Add(a, uint32(b)+240))
	Fn5650(m, Ln)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	tW = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < tW {
		goto de
	}
	tX = tW + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = tX
	if tX != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
de:
	tY = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if tY == 0 {
		goto a0
	}
	tZ = 0
	Fn5735(m, tY, tZ, tZ, c3)
	a = m.M
	lz = *(*int32)(unsafe.Add(a, uint32(b)+248))
	t0 = *(*int32)(unsafe.Add(a, uint32(lz)))
	if 1073741823 < t0 {
		goto df
	}
	t1 = t0 + -1
	*(*int32)(unsafe.Add(a, uint32(lz))) = t1
	if t1 != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, lz)
	a = m.M
df:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
a0:
	gV = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = c4
	Lo = *(*int32)(unsafe.Add(a, uint32(b)+248))
	Fn5650(m, Lo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = c4
	Lp = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn5650(m, Lp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = c4
	Fn5650(m, c4)
	a = m.M
	Lq = *(*int32)(unsafe.Add(a, uint32(b)+240))
	Fn5650(m, Lq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = c4
	Fn6014(m, gV, b+184, b+180, b+176)
	a = m.M
	Fn6011(m, gV, b+196, b+192, b+188)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c4
	t2 = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < t2 {
		goto dg
	}
	t3 = t2 + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = t3
	if t3 != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
dg:
	Lr = *(*int32)(unsafe.Add(a, uint32(b)+184))
	Ls = *(*int32)(unsafe.Add(a, uint32(b)+180))
	Lt = *(*int32)(unsafe.Add(a, uint32(b)+176))
	Fn6015(m, gV, Lr, Ls, Lt)
	a = m.M
	Lu = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Lv = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Lw = *(*int32)(unsafe.Add(a, uint32(b)+188))
	Fn5725(m, gV, Lu, Lv, Lw)
	a = m.M
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = c5
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = c5
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = c5
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = c5
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = c5
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = c5
	t4 = 1545
	goto hh
hv:
	Li = m.Env.PyObject_GetAttr(m, bo, tO)
	a = m.M
	bg = Li
	goto hw
hx:
	lw = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = lw
	fp = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	tS = *(*int32)(unsafe.Add(a, uint32(lw)))
	if 1073741823 < tS {
		goto hy
	}
	*(*int32)(unsafe.Add(a, uint32(lw))) = tS + 1
hy:
	tT = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < tT {
		goto hz
	}
	*(*int32)(unsafe.Add(a, uint32(fp))) = tT + 1
hz:
	lx = 2
	ly = b + 128
	tU = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < tU {
		gT = lx
		gU = ly
		bK = fp
		goto a1
	}
	tV = tU + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = tV
	if tV != 0 {
		gT = lx
		gU = ly
		bK = fp
		goto a1
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	gT = lx
	gU = ly
	bK = fp
	goto a1
ht:
	lA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = lA
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = lA
	LD = m.G5
	if U != LD {
		goto hA
	}
	t5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t5 + 20102
	LE = m.G4
	LF = *(*int32)(unsafe.Add(a, uint32(LE)))
	LG = m.Env.PyErr_Format(m, LF, t5+125025, b)
	a = m.M
	LH = m.G5
	t8 = LH
	t9 = 1549
hB:
	al = 0
	i = al
	j = al
	k = al
	l = al
	n = al
	o = al
	p = al
	q = al
	r = al
	s = al
	t = al
	u = al
	v = al
	w = L
	x = t8
	y = I
	z = c
	A = G
	B = g
	C = F
	D = al
	O = t9
	P = lA
	Q = al
	goto a
hC:
	LK = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Fn5650(m, LK)
	a = m.M
	ua = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = ua
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bL
	Z = bL
	ac = bL
	ah = bL
	ai = bL
	ub = ua
hD:
	ay = 0
	LL = *(*int32)(unsafe.Add(a, uint32(b)+168))
	LM = *(*int32)(unsafe.Add(a, uint32(b)+200))
	LN = Fn5918(m, ub, LL, b+172, b+244, b+220, LM)
	a = m.M
	switch LN + 1 {
	case 0:
		i = ay
		j = ay
		k = ay
		l = ay
		n = ay
		o = ay
		p = ay
		q = ay
		r = ay
		s = Z
		t = ac
		u = ah
		v = ai
		w = L
		x = U
		y = I
		z = c
		A = G
		B = g
		C = F
		D = ay
		O = t7
		P = bL
		Q = ay
		goto a
	case 1:
		goto hE
	default:
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+244))
	Fn5650(m, ai)
	a = m.M
	uc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = uc
	lB = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Fn5650(m, ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = uc
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aq
	ud = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ud {
		goto hF
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = ud + 1
hF:
	LO = m.G1
	LP = *(*int32)(unsafe.Add(a, uint32(LO)+uint32(_consts[61])))
	fq = Fn5681(m, LP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = fq
	if fq == 0 {
		goto cd
	}
	LQ = m.G1
	ue = *(*int32)(unsafe.Add(a, uint32(LQ)+uint32(_consts[62])))
	LR = *(*int32)(unsafe.Add(a, uint32(fq)+4))
	uf = *(*int32)(unsafe.Add(a, uint32(LR)+72))
	if uf == 0 {
		goto hG
	}
	LS = m.T0[uf].(func(*base.Module, int32, int32) int32)(m, fq, ue)
	a = m.M
	bM = LS
hH:
	if bM == 0 {
		goto cd
	}
	lC = *(*int32)(unsafe.Add(a, uint32(b)+248))
	ug = *(*int32)(unsafe.Add(a, uint32(lC)))
	if 1073741823 < ug {
		goto dh
	}
	uh = ug + -1
	*(*int32)(unsafe.Add(a, uint32(lC))) = uh
	if uh != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, lC)
	a = m.M
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = lB
	LU = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = LU
	LV = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(LV)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = fr
	if fr == 0 {
		up = bM
		goto hI
	}
	ui = *(*int32)(unsafe.Add(a, uint32(fr)))
	if 1073741823 < ui {
		uj = fr
		goto hJ
	}
	*(*int32)(unsafe.Add(a, uint32(fr))) = ui + 1
	LW = *(*int32)(unsafe.Add(a, uint32(b)+248))
	uj = LW
hJ:
	LX = m.G1
	LY = *(*int32)(unsafe.Add(a, uint32(LX)+uint32(_consts[64])))
	LZ = m.Env.PyObject_VectorcallMethod(m, LY, b+128, int32(-2147483646), uj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = LZ
	L0 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	Fn5650(m, L0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	uk = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < uk {
		goto di
	}
	ul = uk + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = ul
	if ul != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
di:
	lD = *(*int32)(unsafe.Add(a, uint32(b)+248))
	um = *(*int32)(unsafe.Add(a, uint32(lD)))
	if 1073741823 < um {
		goto dj
	}
	un = um + -1
	*(*int32)(unsafe.Add(a, uint32(lD))) = un
	if un != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, lD)
	a = m.M
dj:
	uo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = uo
	h = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if h != 0 {
		goto hK
	}
	up = uo
hI:
	Di = 1550
	Dj = up
	goto cc
hA:
	LI = m.G1
	LJ = *(*int32)(unsafe.Add(a, uint32(LI)+uint32(_consts[65])))
	t6 = Fn5917(m, U, 0, LJ, b+168, b+200)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = t6
	t7 = 1549
	if t6 != 0 {
		goto hC
	}
	t8 = U
	t9 = t7
	goto hB
hE:
	l3 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	vC = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < vC {
		goto dk
	}
	vD = vC + -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = vD
	if vD != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, l3)
	a = m.M
dk:
	g5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = g5
	Nc = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if Nc == g5 {
		at = g5
		au = g5
		goto dl
	}
	l4 = Fn6070(m, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = l4
	vE = 0
	if l4 == vE {
		goto co
	}
	vF = Fn6066(m, l4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = vF
	if vF == 0 {
		goto co
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	vG = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < vG {
		goto dm
	}
	vH = vG + -1
	*(*int32)(unsafe.Add(a, uint32(l5))) = vH
	if vH != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, l5)
	a = m.M
dm:
	vI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = vI
	Nd = m.G1
	Ne = *(*int32)(unsafe.Add(a, uint32(Nd)+uint32(_consts[66])))
	Nf = *(*int32)(unsafe.Add(a, uint32(b)+220))
	vJ = m.Env.PyUnicode_Join(m, Ne, Nf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = vJ
	if vJ != 0 {
		goto hL
	}
	g6 = 0
	Cu = g6
	Cv = vI
	Cw = g6
	Cx = g6
	Cy = g6
	goto cn
hG:
	LT = m.Env.PyObject_GetAttr(m, fq, ue)
	a = m.M
	bM = LT
	goto hH
hK:
	Fn5650(m, ac)
	a = m.M
	fs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = fs
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = fs
	L2 = m.G1
	L9 = *(*int32)(unsafe.Add(a, uint32(L2)+uint32(_consts[67])))
	bi = Fn5681(m, L9)
	a = m.M
	if bi == fs {
		goto ch
	}
	Ma = m.G1
	uq = *(*int32)(unsafe.Add(a, uint32(Ma)+uint32(_consts[68])))
	Mb = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ur = *(*int32)(unsafe.Add(a, uint32(Mb)+72))
	if ur == 0 {
		goto hM
	}
	Mc = m.T0[ur].(func(*base.Module, int32, int32) int32)(m, h, uq)
	a = m.M
	lE = Mc
hN:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = lE
	if lE != 0 {
		goto hO
	}
	CT = fs
	CU = 1551
	CV = 0
	CW = bi
	goto cg
hM:
	Md = m.Env.PyObject_GetAttr(m, h, uq)
	a = m.M
	lE = Md
	goto hN
hO:
	Me = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	Mf = m.G12
	if Me == Mf {
		goto hP
	}
	bN = bi
	gW = a4
	gX = -2147483646
a2:
	Mg = *(*int32)(unsafe.Add(a, uint32(b)+248))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Mg
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ar
	Mh = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Mh
	Mi = Fn5687(m, bN, gW, gX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = Mi
	Mj = *(*int32)(unsafe.Add(a, uint32(b)+248))
	Fn5650(m, Mj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	lI = *(*int32)(unsafe.Add(a, uint32(b)+244))
	uw = *(*int32)(unsafe.Add(a, uint32(lI)))
	if 1073741823 < uw {
		goto dn
	}
	ux = uw + -1
	*(*int32)(unsafe.Add(a, uint32(lI))) = ux
	if ux != 0 {
		goto dn
	}
	m.Env.X_Py_Dealloc(m, lI)
	a = m.M
dn:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	uy = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < uy {
		goto do
	}
	uz = uy + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = uz
	if uz != 0 {
		goto do
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
do:
	lJ = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if lJ == 0 {
		goto ch
	}
	Mk = m.G1
	uA = *(*int32)(unsafe.Add(a, uint32(Mk)+uint32(_consts[68])))
	Ml = *(*int32)(unsafe.Add(a, uint32(h)+4))
	uB = *(*int32)(unsafe.Add(a, uint32(Ml)+76))
	if uB == 0 {
		goto hQ
	}
	Mm = m.T0[uB].(func(*base.Module, int32, int32, int32) int32)(m, h, uA, lJ)
	a = m.M
	uC = Mm
hR:
	uD = 0
	if uD <= uC {
		goto hS
	}
	uE = 0
	oE = uD
	oF = 1551
	oG = uE
	oH = uE
	goto aI
hP:
	lF = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = lF
	ft = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	us = *(*int32)(unsafe.Add(a, uint32(lF)))
	if 1073741823 < us {
		goto hT
	}
	*(*int32)(unsafe.Add(a, uint32(lF))) = us + 1
hT:
	ut = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < ut {
		goto hU
	}
	*(*int32)(unsafe.Add(a, uint32(ft))) = ut + 1
hU:
	lG = 3
	lH = b + 128
	uu = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < uu {
		bN = ft
		gW = lH
		gX = lG
		goto a2
	}
	uv = uu + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = uv
	if uv != 0 {
		bN = ft
		gW = lH
		gX = lG
		goto a2
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
	bN = ft
	gW = lH
	gX = lG
	goto a2
hQ:
	Mn = m.Env.PyObject_SetAttr(m, h, uA, lJ)
	a = m.M
	uC = Mn
	goto hR
hS:
	lK = *(*int32)(unsafe.Add(a, uint32(b)+220))
	uF = *(*int32)(unsafe.Add(a, uint32(lK)))
	if 1073741823 < uF {
		goto dp
	}
	uG = uF + -1
	*(*int32)(unsafe.Add(a, uint32(lK))) = uG
	if uG != 0 {
		goto dp
	}
	m.Env.X_Py_Dealloc(m, lK)
	a = m.M
dp:
	fu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = fu
	uH = m.Env.PySequence_Contains(m, g, bh)
	a = m.M
	if uH < fu {
		goto ci
	}
	if uH == 1 {
		goto dq
	}
	Mo = m.G1
	uI = *(*int32)(unsafe.Add(a, uint32(Mo)+uint32(_consts[69])))
	Mp = *(*int32)(unsafe.Add(a, uint32(h)+4))
	uJ = *(*int32)(unsafe.Add(a, uint32(Mp)+72))
	if uJ == 0 {
		goto hV
	}
	Mq = m.T0[uJ].(func(*base.Module, int32, int32) int32)(m, h, uI)
	a = m.M
	bO = Mq
hW:
	if bO == 0 {
		goto ci
	}
	uK = 0
	Ms = m.G1
	Mt = *(*int32)(unsafe.Add(a, uint32(Ms)+uint32(_consts[70])))
	uL = m.Env.PySequence_Contains(m, bO, Mt)
	a = m.M
	if uK <= uL {
		goto hX
	}
	oE = uK
	oF = 1554
	oG = 0
	oH = bO
	goto aI
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = c7
	Fn5650(m, Z)
	a = m.M
	uX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = uX
	MC = m.G1
	uY = *(*int32)(unsafe.Add(a, uint32(MC)+uint32(_consts[69])))
	MD = *(*int32)(unsafe.Add(a, uint32(h)+4))
	uZ = *(*int32)(unsafe.Add(a, uint32(MD)+72))
	if uZ == uX {
		goto hY
	}
	ME = m.T0[uZ].(func(*base.Module, int32, int32) int32)(m, h, uY)
	a = m.M
	gZ = ME
hZ:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = gZ
	if gZ != 0 {
		goto h0
	}
	lN = 0
	CG = fu
	CH = lN
	CI = 1556
	CJ = lN
	CK = lN
	goto ck
dr:
	*(*int32)(unsafe.Add(a, uint32(lM))) = uW + 1
	c7 = lM
	goto a3
dq:
	Mu = m.G1
	uP = *(*int32)(unsafe.Add(a, uint32(Mu)+uint32(_consts[69])))
	Mv = *(*int32)(unsafe.Add(a, uint32(h)+4))
	uQ = *(*int32)(unsafe.Add(a, uint32(Mv)+72))
	if uQ == 0 {
		goto h1
	}
	Mw = m.T0[uQ].(func(*base.Module, int32, int32) int32)(m, h, uP)
	a = m.M
	bP = Mw
h2:
	if bP != 0 {
		goto h3
	}
	oI = fu
	oJ = 1555
	goto aH
hV:
	Mr = m.Env.PyObject_GetAttr(m, h, uI)
	a = m.M
	bO = Mr
	goto hW
hX:
	uM = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < uM {
		goto ds
	}
	uN = uM + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = uN
	if uN != 0 {
		goto ds
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
ds:
	if uL == 1 {
		goto dq
	}
	lL = m.G17
	uO = *(*int32)(unsafe.Add(a, uint32(lL)))
	if uO < 1073741824 {
		uW = uO
		lM = lL
		goto dr
	}
	c7 = lL
	goto a3
h1:
	Mx = m.Env.PyObject_GetAttr(m, h, uP)
	a = m.M
	bP = Mx
	goto h2
h3:
	uR = 0
	My = m.G1
	Mz = *(*int32)(unsafe.Add(a, uint32(My)+uint32(_consts[71])))
	uS = m.Env.PySequence_Contains(m, bP, Mz)
	a = m.M
	if !(uR <= uS) {
		oE = uR
		oF = 1555
		oG = 0
		oH = bP
		goto aI
	}
	uT = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < uT {
		goto dt
	}
	uU = uT + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = uU
	if uU != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
dt:
	MA = m.G18
	MB = m.G17
	if uS != 0 {
		goto h4
	}
	gY = MA
h5:
	uV = *(*int32)(unsafe.Add(a, uint32(gY)))
	if 1073741823 < uV {
		c7 = gY
		goto a3
	}
	uW = uV
	lM = gY
	goto dr
h4:
	gY = MB
	goto h5
hY:
	MF = m.Env.PyObject_GetAttr(m, h, uY)
	a = m.M
	gZ = MF
	goto hZ
h0:
	c8 = 0
	MG = m.G1
	MH = *(*int32)(unsafe.Add(a, uint32(MG)+uint32(_consts[72])))
	u0 = m.Env.PySequence_Contains(m, gZ, MH)
	a = m.M
	if !(c8 <= u0) {
		fY = 1556
		fZ = c8
		goto l
	}
	lO = *(*int32)(unsafe.Add(a, uint32(b)+220))
	u1 = *(*int32)(unsafe.Add(a, uint32(lO)))
	if 1073741823 < u1 {
		goto du
	}
	u2 = u1 + -1
	*(*int32)(unsafe.Add(a, uint32(lO))) = u2
	if u2 != 0 {
		goto du
	}
	m.Env.X_Py_Dealloc(m, lO)
	a = m.M
du:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	if u0 != 1 {
		goto h6
	}
	MI = Fn6030(m, L, bh)
	a = m.M
	if MI == -1 {
		fY = 1557
		fZ = c8
		goto l
	}
h6:
	MJ = m.G5
	if I == MJ {
		goto u
	}
	MK = m.G1
	u3 = *(*int32)(unsafe.Add(a, uint32(MK)+uint32(_consts[73])))
	ML = *(*int32)(unsafe.Add(a, uint32(h)+4))
	u4 = *(*int32)(unsafe.Add(a, uint32(ML)+72))
	if u4 == 0 {
		goto h7
	}
	MM = m.T0[u4].(func(*base.Module, int32, int32) int32)(m, h, u3)
	a = m.M
	bQ = MM
h8:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = bQ
	if bQ != 0 {
		goto h9
	}
	fY = 1561
	fZ = c8
	goto l
u:
	MT = m.G1
	MU = *(*int32)(unsafe.Add(a, uint32(MT)+uint32(_consts[74])))
	vf = Fn5681(m, MU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = vf
	if vf == 0 {
		oD = c8
		goto aJ
	}
	MV = m.G1
	vg = *(*int32)(unsafe.Add(a, uint32(MV)+uint32(_consts[44])))
	MW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	vh = *(*int32)(unsafe.Add(a, uint32(MW)+72))
	if vh == 0 {
		goto ia
	}
	MX = m.T0[vh].(func(*base.Module, int32, int32) int32)(m, l0, vg)
	a = m.M
	lQ = MX
ib:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = lQ
	if lQ == 0 {
		oD = c8
		goto aJ
	}
	lR = *(*int32)(unsafe.Add(a, uint32(b)+244))
	MZ = *(*int32)(unsafe.Add(a, uint32(lR)+4))
	M0 = m.G12
	if MZ == M0 {
		goto ic
	}
	g2 = b + 128 | qe
	fw = 0
	g3 = -2147483645
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = fw
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bh
	M1 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = M1
	M2 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	M3 = Fn5687(m, M2, g2, g3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = M3
	Fn5650(m, fw)
	a = m.M
	lW = *(*int32)(unsafe.Add(a, uint32(b)+248))
	vm = *(*int32)(unsafe.Add(a, uint32(lW)))
	if 1073741823 < vm {
		goto dv
	}
	vn = vm + -1
	*(*int32)(unsafe.Add(a, uint32(lW))) = vn
	if vn != 0 {
		goto dv
	}
	m.Env.X_Py_Dealloc(m, lW)
	a = m.M
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	lX = *(*int32)(unsafe.Add(a, uint32(b)+244))
	vo = *(*int32)(unsafe.Add(a, uint32(lX)))
	if 1073741823 < vo {
		goto dw
	}
	vp = vo + -1
	*(*int32)(unsafe.Add(a, uint32(lX))) = vp
	if vp != 0 {
		goto dw
	}
	m.Env.X_Py_Dealloc(m, lX)
	a = m.M
dw:
	fx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = fx
	g4 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if g4 == fx {
		oD = fx
		goto aJ
	}
	vq = *(*int32)(unsafe.Add(a, uint32(g4)))
	if 1073741823 < vq {
		goto dx
	}
	vr = vq + -1
	*(*int32)(unsafe.Add(a, uint32(g4))) = vr
	if vr != 0 {
		goto dx
	}
	m.Env.X_Py_Dealloc(m, g4)
	a = m.M
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = l0
	vs = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < vs {
		goto id
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = vs + 1
id:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c7
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = l0
	M4 = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(M4)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = fy
	if fy == 0 {
		oC = fx
		goto aK
	}
	vt = *(*int32)(unsafe.Add(a, uint32(fy)))
	if 1073741823 < vt {
		vu = fy
		goto ie
	}
	*(*int32)(unsafe.Add(a, uint32(fy))) = vt + 1
	M5 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	vu = M5
ie:
	M6 = m.G1
	M7 = *(*int32)(unsafe.Add(a, uint32(M6)+uint32(_consts[76])))
	M8 = m.Env.PyObject_VectorcallMethod(m, M7, b+128, int32(-2147483644), vu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = M8
	M9 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	Fn5650(m, M9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	lY = *(*int32)(unsafe.Add(a, uint32(b)+248))
	vv = *(*int32)(unsafe.Add(a, uint32(lY)))
	if 1073741823 < vv {
		goto dy
	}
	vw = vv + -1
	*(*int32)(unsafe.Add(a, uint32(lY))) = vw
	if vw != 0 {
		goto dy
	}
	m.Env.X_Py_Dealloc(m, lY)
	a = m.M
dy:
	vx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = vx
	vy = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if vy == vx {
		oC = fx
		goto aK
	}
	vz = 0
	Na = m.Env.PyDict_SetItem(m, G, bh, vy)
	a = m.M
	if Na < vz {
		oC = vz
		goto aK
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(b)+220))
	vA = *(*int32)(unsafe.Add(a, uint32(lZ)))
	if 1073741823 < vA {
		goto dz
	}
	vB = vA + -1
	*(*int32)(unsafe.Add(a, uint32(lZ))) = vB
	if vB != 0 {
		goto dz
	}
	m.Env.X_Py_Dealloc(m, lZ)
	a = m.M
dz:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	Nb = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Z = c7
	ac = h
	ah = lB
	ai = bh
	ub = Nb
	goto hD
h7:
	MN = m.Env.PyObject_GetAttr(m, h, u3)
	a = m.M
	bQ = MN
	goto h8
h9:
	u5 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < u5 {
		goto dA
	}
	u6 = u5 + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = u6
	if u6 != 0 {
		goto dA
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
dA:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	MO = m.G5
	if bQ != MO {
		goto u
	}
	u7 = 0
	u8 = m.Env.PySequence_Contains(m, I, bh)
	a = m.M
	if !(u7 <= u8) {
		Cz = 1562
		goto cm
	}
	if u8 != 1 {
		goto u
	}
	g0 = Fn5684(m, I, bh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = g0
	if g0 == 0 {
		Cz = 1564
		goto cm
	}
	MP = m.G1
	u9 = *(*int32)(unsafe.Add(a, uint32(MP)+uint32(_consts[73])))
	MQ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	va = *(*int32)(unsafe.Add(a, uint32(MQ)+76))
	if va == 0 {
		goto ig
	}
	MR = m.T0[va].(func(*base.Module, int32, int32, int32) int32)(m, h, u9, g0)
	a = m.M
	vb = MR
ih:
	vc = 0
	if vc <= vb {
		goto ii
	}
	g1 = 0
	CL = g1
	CM = vc
	CN = g1
	CO = 1564
	CP = g1
	CQ = g1
	goto cj
ig:
	MS = m.Env.PyObject_SetAttr(m, h, u9, g0)
	a = m.M
	vb = MS
	goto ih
ii:
	lP = *(*int32)(unsafe.Add(a, uint32(b)+220))
	vd = *(*int32)(unsafe.Add(a, uint32(lP)))
	if 1073741823 < vd {
		goto dB
	}
	ve = vd + -1
	*(*int32)(unsafe.Add(a, uint32(lP))) = ve
	if ve != 0 {
		goto dB
	}
	m.Env.X_Py_Dealloc(m, lP)
	a = m.M
dB:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	goto u
ia:
	MY = m.Env.PyObject_GetAttr(m, l0, vg)
	a = m.M
	lQ = MY
	goto ib
ic:
	lS = *(*int32)(unsafe.Add(a, uint32(lR)+8))
	fv = *(*int32)(unsafe.Add(a, uint32(lR)+12))
	vi = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < vi {
		goto ij
	}
	*(*int32)(unsafe.Add(a, uint32(fv))) = vi + 1
ij:
	vj = *(*int32)(unsafe.Add(a, uint32(lS)))
	if 1073741823 < vj {
		goto ik
	}
	*(*int32)(unsafe.Add(a, uint32(lS))) = vj + 1
ik:
	lT = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = lS
	lU = 4
	lV = b + 128
	vk = *(*int32)(unsafe.Add(a, uint32(lT)))
	if 1073741823 < vk {
		g2 = lV
		fw = fv
		g3 = lU
		goto a4
	}
	vl = vk + -1
	*(*int32)(unsafe.Add(a, uint32(lT))) = vl
	if vl != 0 {
		g2 = lV
		fw = fv
		g3 = lU
		goto a4
	}
	m.Env.X_Py_Dealloc(m, lT)
	a = m.M
	g2 = lV
	fw = fv
	g3 = lU
	goto a4
dl:
	NZ = m.G1
	mr = *(*int32)(unsafe.Add(a, uint32(NZ)+uint32(_consts[77])))
	wL = *(*int32)(unsafe.Add(a, uint32(mr)))
	if 1073741823 < wL {
		az = mr
		goto il
	}
	*(*int32)(unsafe.Add(a, uint32(mr))) = wL + 1
	N0 = m.G1
	N1 = *(*int32)(unsafe.Add(a, uint32(N0)+uint32(_consts[77])))
	az = N1
il:
	N2 = m.G5
	wM = *(*int32)(unsafe.Add(a, uint32(N2)))
	if 1073741823 < wM {
		goto im
	}
	N3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(N3))) = wM + 1
im:
	wN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = wN
	N4 = m.G1
	N5 = *(*int32)(unsafe.Add(a, uint32(N4)+uint32(_consts[78])))
	fE = Fn5681(m, N5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fE
	N6 = m.G5
	if fE != 0 {
		goto in
	}
	ov = N6
	ow = 0
	ox = wN
	goto aM
hL:
	l6 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	vK = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 1073741823 < vK {
		goto dC
	}
	vL = vK + -1
	*(*int32)(unsafe.Add(a, uint32(l6))) = vL
	if vL != 0 {
		goto dC
	}
	m.Env.X_Py_Dealloc(m, l6)
	a = m.M
dC:
	l7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = l7
	fz = *(*int32)(unsafe.Add(a, uint32(b)+252))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = l7
	fA = *(*int32)(unsafe.Add(a, uint32(L)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fA
	if fA == -1 {
		a6 = 0
		i = a6
		j = a6
		k = a6
		l = a6
		n = a6
		o = a6
		p = a6
		q = a6
		r = fz
		s = Z
		t = ac
		u = ah
		v = ai
		w = L
		x = U
		y = I
		z = c
		A = G
		B = g
		C = F
		D = a6
		O = 1573
		P = l7
		Q = a6
		goto a
	}
	Ng = m.G18
	Nh = m.G17
	if fA < 2 {
		goto io
	}
	fB = Ng
ip:
	vM = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < vM {
		goto iq
	}
	*(*int32)(unsafe.Add(a, uint32(fB))) = vM + 1
iq:
	g7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = g7
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = g7
	Ni = m.G1
	Nj = *(*int32)(unsafe.Add(a, uint32(Ni)+uint32(_consts[30])))
	fC = Fn5681(m, Nj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = fC
	if fC == g7 {
		goto cr
	}
	Nk = m.G1
	vN = *(*int32)(unsafe.Add(a, uint32(Nk)+uint32(_consts[31])))
	Nl = *(*int32)(unsafe.Add(a, uint32(fC)+4))
	vO = *(*int32)(unsafe.Add(a, uint32(Nl)+72))
	if vO == 0 {
		goto ir
	}
	Nm = m.T0[vO].(func(*base.Module, int32, int32) int32)(m, fC, vN)
	a = m.M
	l8 = Nm
is:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = l8
	if l8 == 0 {
		goto cr
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	vP = *(*int32)(unsafe.Add(a, uint32(l9)))
	if 1073741823 < vP {
		goto dD
	}
	vQ = vP + -1
	*(*int32)(unsafe.Add(a, uint32(l9))) = vQ
	if vQ != 0 {
		goto dD
	}
	m.Env.X_Py_Dealloc(m, l9)
	a = m.M
dD:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	if fA < 2 {
		goto it
	}
	vR = m.G1
	ma = *(*int32)(unsafe.Add(a, uint32(vR)+uint32(_consts[79])))
	vS = *(*int32)(unsafe.Add(a, uint32(ma)))
	if 1073741824 <= vS {
		c9 = ma
		goto dE
	}
	vV = vS
	vW = ma
	vX = vR + 1005936
iu:
	*(*int32)(unsafe.Add(a, uint32(vW))) = vV + 1
	No = *(*int32)(unsafe.Add(a, uint32(vX)))
	c9 = No
dE:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = c9
	Np = m.G5
	if c9 != Np {
		as = c9
		goto iv
	}
	Nq = m.G1
	Nr = *(*int32)(unsafe.Add(a, uint32(Nq)+uint32(_consts[80])))
	as = Nr
iv:
	vY = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < vY {
		g8 = c9
		goto iw
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = vY + 1
	Ns = *(*int32)(unsafe.Add(a, uint32(b)+248))
	g8 = Ns
iw:
	vZ = *(*int32)(unsafe.Add(a, uint32(g8)))
	if 1073741823 < vZ {
		goto dF
	}
	v0 = vZ + -1
	*(*int32)(unsafe.Add(a, uint32(g8))) = v0
	if v0 != 0 {
		goto dF
	}
	m.Env.X_Py_Dealloc(m, g8)
	a = m.M
dF:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	Nt = m.G5
	if fz != Nt {
		g9 = fz
		goto ix
	}
	Nu = m.G1
	Nv = *(*int32)(unsafe.Add(a, uint32(Nu)+uint32(_consts[80])))
	g9 = Nv
ix:
	v1 = *(*int32)(unsafe.Add(a, uint32(g9)))
	if 1073741823 < v1 {
		goto iy
	}
	*(*int32)(unsafe.Add(a, uint32(g9))) = v1 + 1
iy:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = g9
	Nw = m.G1
	v2 = *(*int32)(unsafe.Add(a, uint32(Nw)+uint32(_consts[32])))
	Nx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v3 = *(*int32)(unsafe.Add(a, uint32(Nx)+72))
	if v3 == 0 {
		goto iz
	}
	Ny = m.T0[v3].(func(*base.Module, int32, int32) int32)(m, d, v2)
	a = m.M
	ha = Ny
iA:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ha
	v4 = 0
	mc = 1575
	if ha == v4 {
		goto cs
	}
	NA = m.G1
	fD = m.Env.PyObject_Repr(m, ha)
	a = m.M
	if fD != 0 {
		goto iB
	}
	v5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = v5
	Cl = mc
	Cm = v5
	Cn = as
	goto cq
io:
	fB = Nh
	goto ip
ir:
	Nn = m.Env.PyObject_GetAttr(m, fC, vN)
	a = m.M
	l8 = Nn
	goto is
it:
	vT = m.G1
	mb = *(*int32)(unsafe.Add(a, uint32(vT)+uint32(_consts[81])))
	vU = *(*int32)(unsafe.Add(a, uint32(mb)))
	if 1073741823 < vU {
		c9 = mb
		goto dE
	}
	vV = vU
	vW = mb
	vX = vT + 1001608
	goto iu
iz:
	Nz = m.Env.PyObject_GetAttr(m, d, v2)
	a = m.M
	ha = Nz
	goto iA
iB:
	NB = *(*int32)(unsafe.Add(a, uint32(NA)+uint32(_consts[82])))
	NC = *(*int32)(unsafe.Add(a, uint32(fD)+4))
	ND = m.G27
	if NC != ND {
		goto iC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = fD
	bR = fD
iD:
	me = *(*int32)(unsafe.Add(a, uint32(b)+240))
	v6 = *(*int32)(unsafe.Add(a, uint32(me)))
	if 1073741823 < v6 {
		goto dG
	}
	v7 = v6 + -1
	*(*int32)(unsafe.Add(a, uint32(me))) = v7
	if v7 != 0 {
		goto dG
	}
	m.Env.X_Py_Dealloc(m, me)
	a = m.M
dG:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	if fA < 2 {
		goto iE
	}
	v8 = m.G1
	mf = *(*int32)(unsafe.Add(a, uint32(v8)+uint32(_consts[83])))
	v9 = *(*int32)(unsafe.Add(a, uint32(mf)))
	if 1073741824 <= v9 {
		da = mf
		goto dH
	}
	wc = mf
	wd = v9
	we = v8 + 1004188
iF:
	*(*int32)(unsafe.Add(a, uint32(wc))) = wd + 1
	NE = *(*int32)(unsafe.Add(a, uint32(we)))
	da = NE
dH:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = da
	NF = m.G5
	if da != NF {
		a7 = da
		goto iG
	}
	NG = m.G1
	NH = *(*int32)(unsafe.Add(a, uint32(NG)+uint32(_consts[80])))
	a7 = NH
iG:
	wf = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < wf {
		hb = da
		goto iH
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = wf + 1
	NI = *(*int32)(unsafe.Add(a, uint32(b)+240))
	hb = NI
iH:
	wg = *(*int32)(unsafe.Add(a, uint32(hb)))
	if 1073741823 < wg {
		goto dI
	}
	wh = wg + -1
	*(*int32)(unsafe.Add(a, uint32(hb))) = wh
	if wh != 0 {
		goto dI
	}
	m.Env.X_Py_Dealloc(m, hb)
	a = m.M
dI:
	wi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = wi
	mh = *(*int32)(unsafe.Add(a, uint32(b)+248))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = mh
	hc = m.G1
	NJ = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = NJ
	wj = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = wj
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = wj
	NK = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = NK
	NL = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = NL
	NM = *(*int32)(unsafe.Add(a, uint32(mh)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = as
	NN = *(*int32)(unsafe.Add(a, uint32(as)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bR
	NO = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a7
	NP = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	wk = NO + (NN + NM) + NP + 133
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = wk
	wl = *(*int32)(unsafe.Add(a, uint32(a7)+16))
	hd = 25
	he = 31
	hf = 2
	hg = 7
	wm = *(*int32)(unsafe.Add(a, uint32(bR)+16))
	wn = *(*int32)(unsafe.Add(a, uint32(mh)+16))
	wo = *(*int32)(unsafe.Add(a, uint32(as)+16))
	wp = wl<<(uint(hd)%32)>>(uint(he)%32) + int32(uint32(wl)>>(uint(hf)%32))&hg | (wm<<(uint(hd)%32)>>(uint(he)%32) + int32(uint32(wm)>>(uint(hf)%32))&hg | (wn<<(uint(hd)%32)>>(uint(he)%32) + int32(uint32(wn)>>(uint(hf)%32))&hg | (wo<<(uint(hd)%32)>>(uint(he)%32) + int32(uint32(wo)>>(uint(hf)%32))&hg)))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = wp
	wq = Fn5912(m, b+128, 9, wk, wp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = wq
	if wq != 0 {
		goto iI
	}
	oy = wi
	oz = mc
	oA = a7
	oB = as
	goto aL
iC:
	md = Fn6024(m, fD, NB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = md
	if md == 0 {
		goto cs
	}
	bR = md
	goto iD
iE:
	wa = m.G1
	mg = *(*int32)(unsafe.Add(a, uint32(wa)+uint32(_consts[88])))
	wb = *(*int32)(unsafe.Add(a, uint32(mg)))
	if 1073741823 < wb {
		da = mg
		goto dH
	}
	wc = mg
	wd = wb
	we = wa + 1005192
	goto iF
iI:
	wr = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < wr {
		goto dJ
	}
	ws = wr + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = ws
	if ws != 0 {
		goto dJ
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
dJ:
	mi = *(*int32)(unsafe.Add(a, uint32(b)+248))
	wt = *(*int32)(unsafe.Add(a, uint32(mi)))
	if 1073741823 < wt {
		goto dK
	}
	wu = wt + -1
	*(*int32)(unsafe.Add(a, uint32(mi))) = wu
	if wu != 0 {
		goto dK
	}
	m.Env.X_Py_Dealloc(m, mi)
	a = m.M
dK:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	wv = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < wv {
		goto dL
	}
	ww = wv + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = ww
	if ww != 0 {
		goto dL
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
dL:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	wx = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < wx {
		goto dM
	}
	wy = wx + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = wy
	if wy != 0 {
		goto dM
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
dM:
	mj = *(*int32)(unsafe.Add(a, uint32(b)+244))
	NQ = *(*int32)(unsafe.Add(a, uint32(mj)+4))
	NR = m.G12
	if NQ != NR {
		hh = -2147483646
		hi = bk
		goto a5
	}
	mk = *(*int32)(unsafe.Add(a, uint32(mj)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = mk
	ml = *(*int32)(unsafe.Add(a, uint32(mj)+8))
	wz = *(*int32)(unsafe.Add(a, uint32(mk)))
	if 1073741823 < wz {
		goto iJ
	}
	*(*int32)(unsafe.Add(a, uint32(mk))) = wz + 1
iJ:
	wA = *(*int32)(unsafe.Add(a, uint32(ml)))
	if 1073741823 < wA {
		goto iK
	}
	*(*int32)(unsafe.Add(a, uint32(ml))) = wA + 1
iK:
	mm = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ml
	mn = 3
	mo = b + 80
	wB = *(*int32)(unsafe.Add(a, uint32(mm)))
	if 1073741823 < wB {
		hh = mn
		hi = mo
		goto a5
	}
	wC = wB + -1
	*(*int32)(unsafe.Add(a, uint32(mm))) = wC
	if wC != 0 {
		hh = mn
		hi = mo
		goto a5
	}
	m.Env.X_Py_Dealloc(m, mm)
	a = m.M
	hh = mn
	hi = mo
a5:
	NS = *(*int32)(unsafe.Add(a, uint32(b)+220))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = NS
	NT = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = NT
	NU = m.G61
	NV = *(*int32)(unsafe.Add(a, uint32(NU)))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = NV
	NW = *(*int32)(unsafe.Add(a, uint32(b)+244))
	NX = Fn5687(m, NW, hi, hh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = NX
	NY = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Fn5650(m, NY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	mp = *(*int32)(unsafe.Add(a, uint32(b)+240))
	wD = *(*int32)(unsafe.Add(a, uint32(mp)))
	if 1073741823 < wD {
		goto dN
	}
	wE = wD + -1
	*(*int32)(unsafe.Add(a, uint32(mp))) = wE
	if wE != 0 {
		goto dN
	}
	m.Env.X_Py_Dealloc(m, mp)
	a = m.M
dN:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	mq = *(*int32)(unsafe.Add(a, uint32(b)+244))
	wF = *(*int32)(unsafe.Add(a, uint32(mq)))
	if 1073741823 < wF {
		goto dO
	}
	wG = wF + -1
	*(*int32)(unsafe.Add(a, uint32(mq))) = wG
	if wG != 0 {
		goto dO
	}
	m.Env.X_Py_Dealloc(m, mq)
	a = m.M
dO:
	wH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = wH
	hj = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if hj == 0 {
		wI = 0
		oy = wH
		oz = 1574
		oA = wI
		oB = wI
		goto aL
	}
	wJ = *(*int32)(unsafe.Add(a, uint32(hj)))
	if 1073741823 < wJ {
		goto dP
	}
	wK = wJ + -1
	*(*int32)(unsafe.Add(a, uint32(hj))) = wK
	if wK != 0 {
		goto dP
	}
	m.Env.X_Py_Dealloc(m, hj)
	a = m.M
dP:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	at = fB
	au = fz
	goto dl
in:
	N7 = *(*int32)(unsafe.Add(a, uint32(fE)+4))
	N8 = m.G12
	if N7 != N8 {
		hk = -2147483647
		hl = bk
		goto a6
	}
	ms = *(*int32)(unsafe.Add(a, uint32(fE)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ms
	mt = *(*int32)(unsafe.Add(a, uint32(fE)+8))
	wO = *(*int32)(unsafe.Add(a, uint32(ms)))
	if 1073741823 < wO {
		goto iL
	}
	*(*int32)(unsafe.Add(a, uint32(ms))) = wO + 1
iL:
	wP = *(*int32)(unsafe.Add(a, uint32(mt)))
	if 1073741823 < wP {
		goto iM
	}
	*(*int32)(unsafe.Add(a, uint32(mt))) = wP + 1
iM:
	mu = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = mt
	mv = 2
	mw = b + 80
	wQ = *(*int32)(unsafe.Add(a, uint32(mu)))
	if 1073741823 < wQ {
		hk = mv
		hl = mw
		goto a6
	}
	wR = wQ + -1
	*(*int32)(unsafe.Add(a, uint32(mu))) = wR
	if wR != 0 {
		hk = mv
		hl = mw
		goto a6
	}
	m.Env.X_Py_Dealloc(m, mu)
	a = m.M
	hk = mv
	hl = mw
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	N9 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = N9
	Oa = *(*int32)(unsafe.Add(a, uint32(b)+240))
	Ob = Fn5687(m, Oa, hl, hk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = Ob
	Oc = *(*int32)(unsafe.Add(a, uint32(b)+244))
	Fn5650(m, Oc)
	a = m.M
	hm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = hm
	mx = *(*int32)(unsafe.Add(a, uint32(b)+240))
	wS = *(*int32)(unsafe.Add(a, uint32(mx)))
	if 1073741823 < wS {
		goto dQ
	}
	wT = wS + -1
	*(*int32)(unsafe.Add(a, uint32(mx))) = wT
	if wT != 0 {
		goto dQ
	}
	m.Env.X_Py_Dealloc(m, mx)
	a = m.M
dQ:
	wU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = wU
	aA = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Od = m.G5
	if aA == wU {
		h9 = Od
		ia = hm
		goto s
	}
	wV = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	Oe = m.G13
	if wV == Oe {
		goto iN
	}
	Of = m.G14
	if wV != Of {
		goto iO
	}
	wW = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	if wW != 3 {
		fF = wW
		goto dR
	}
	wX = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	my = *(*int32)(unsafe.Add(a, uint32(wX)))
	wY = *(*int32)(unsafe.Add(a, uint32(my)))
	if 1073741823 < wY {
		mz = wX
		goto iP
	}
	*(*int32)(unsafe.Add(a, uint32(my))) = wY + 1
	Og = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	mz = Og
iP:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = my
	mA = *(*int32)(unsafe.Add(a, uint32(mz)+4))
	wZ = *(*int32)(unsafe.Add(a, uint32(mA)))
	if 1073741823 < wZ {
		w0 = mz
		goto iQ
	}
	*(*int32)(unsafe.Add(a, uint32(mA))) = wZ + 1
	Oh = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	w0 = Oh
iQ:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = mA
	mB = *(*int32)(unsafe.Add(a, uint32(w0)+8))
	w1 = *(*int32)(unsafe.Add(a, uint32(mB)))
	if 1073741823 < w1 {
		goto iR
	}
	*(*int32)(unsafe.Add(a, uint32(mB))) = w1 + 1
iR:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = mB
dS:
	mG = *(*int32)(unsafe.Add(a, uint32(b)+252))
	w8 = *(*int32)(unsafe.Add(a, uint32(mG)))
	if 1073741823 < w8 {
		goto dT
	}
	w9 = w8 + -1
	*(*int32)(unsafe.Add(a, uint32(mG))) = w9
	if w9 != 0 {
		goto dT
	}
	m.Env.X_Py_Dealloc(m, mG)
	a = m.M
dT:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
a7:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+240))
	fG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fG
	ap = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = fG
	am = *(*int32)(unsafe.Add(a, uint32(b)+220))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = fG
	Oy = m.G5
	Oz = m.G17
	OA = m.G18
	xk = base.B2i32(aj == OA) | (base.B2i32(aj == Oz) | base.B2i32(aj == Oy))
	if xk != 1 {
		goto iS
	}
	OB = m.G18
	xu = base.B2i32(aj == OB)
	goto cw
iO:
	Oq = m.G5
	ao = m.Env.PyObject_GetIter(m, aA)
	a = m.M
	if ao == 0 {
		h9 = Oq
		ia = hm
		goto s
	}
	mH = *(*int32)(unsafe.Add(a, uint32(b)+252))
	xa = *(*int32)(unsafe.Add(a, uint32(mH)))
	if 1073741823 < xa {
		goto dU
	}
	xb = xa + -1
	*(*int32)(unsafe.Add(a, uint32(mH))) = xb
	if xb != 0 {
		goto dU
	}
	m.Env.X_Py_Dealloc(m, mH)
	a = m.M
dU:
	xc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = xc
	Or = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	hn = *(*int32)(unsafe.Add(a, uint32(Or)+112))
	xd = m.T0[hn].(func(*base.Module, int32) int32)(m, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = xd
	Os = m.G1
	if xd != 0 {
		goto iT
	}
	os = Os + 27635
	ot = xc
	goto aO
iU:
	mD = *(*int32)(unsafe.Add(a, uint32(aA)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = mD
	w5 = *(*int32)(unsafe.Add(a, uint32(mD)))
	if 1073741823 < w5 {
		goto iV
	}
	*(*int32)(unsafe.Add(a, uint32(mD))) = w5 + 1
iV:
	mE = *(*int32)(unsafe.Add(a, uint32(aA)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = mE
	w6 = *(*int32)(unsafe.Add(a, uint32(mE)))
	if 1073741823 < w6 {
		goto iW
	}
	*(*int32)(unsafe.Add(a, uint32(mE))) = w6 + 1
iW:
	mF = *(*int32)(unsafe.Add(a, uint32(aA)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = mF
	w7 = *(*int32)(unsafe.Add(a, uint32(mF)))
	if 1073741823 < w7 {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(mF))) = w7 + 1
	goto dS
dR:
	if fF < 4 {
		goto iX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 3
	Oi = m.G1
	Oj = m.G9
	Ok = *(*int32)(unsafe.Add(a, uint32(Oj)))
	Ol = m.Env.PyErr_Format(m, Ok, Oi+124945, b+32)
	a = m.M
	ou = hm
	goto aN
iN:
	w2 = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	if w2 == 3 {
		goto iU
	}
	fF = w2
	goto dR
iX:
	mC = 0
	Om = m.G5
	if fF < mC {
		h9 = Om
		ia = mC
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fF
	w3 = m.G1
	if fF == 1 {
		goto iY
	}
	w4 = 27635
iZ:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w3 + w4
	On = m.G9
	Oo = *(*int32)(unsafe.Add(a, uint32(On)))
	Op = m.Env.PyErr_Format(m, Oo, w3+53039, b+48)
	a = m.M
	ou = mC
	goto aN
iY:
	w4 = 125320
	goto iZ
iT:
	xe = m.T0[hn].(func(*base.Module, int32) int32)(m, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = xe
	Ot = m.G1
	if xe == 0 {
		os = Ot + 125320
		ot = 1
		goto aO
	}
	xf = m.T0[hn].(func(*base.Module, int32) int32)(m, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = xf
	Ou = m.G1
	if xf == 0 {
		os = Ou + 27635
		ot = 2
		goto aO
	}
	xg = 0
	Ov = m.T0[hn].(func(*base.Module, int32) int32)(m, ao)
	a = m.M
	Ow = Fn5922(m, Ov, 3)
	a = m.M
	Ox = m.G5
	if !(xg <= Ow) {
		xh = 0
		Cg = xg
		Ch = Ox
		Ci = xh
		Cj = ao
		Ck = xh
		goto ct
	}
	xi = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < xi {
		goto a7
	}
	xj = xi + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = xj
	if xj != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	goto a7
iS:
	xl = m.Env.PyObject_IsTrue(m, aj)
	a = m.M
	OC = m.G5
	if 0 <= xl {
		xu = xl
		goto cw
	}
	B7 = OC
	B8 = 1585
	B9 = fG
	Ca = 0
	goto cv
a8:
	B7 = oq
	B8 = xC
	B9 = 0
	Ca = or
	goto cv
v:
	B6 = 0
	b0 = h5
	b1 = h6
	b2 = B6
	b3 = h7
	b4 = B6
	b5 = h8
	goto i
f7:
	ho = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ho
	OL = m.G1
	OM = *(*int32)(unsafe.Add(a, uint32(OL)+uint32(_consts[89])))
	fJ = Fn5681(m, OM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = fJ
	ON = m.G5
	xC = 1588
	if fJ == ho {
		oq = ON
		or = ho
		goto a8
	}
	OO = m.G1
	xD = *(*int32)(unsafe.Add(a, uint32(OO)+uint32(_consts[90])))
	OP = *(*int32)(unsafe.Add(a, uint32(fJ)+4))
	xE = *(*int32)(unsafe.Add(a, uint32(OP)+72))
	if xE == 0 {
		goto i0
	}
	OQ = m.T0[xE].(func(*base.Module, int32, int32) int32)(m, fJ, xD)
	a = m.M
	mJ = OQ
i1:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = mJ
	OS = m.G5
	if mJ == 0 {
		oq = OS
		or = ho
		goto a8
	}
	mK = *(*int32)(unsafe.Add(a, uint32(b)+244))
	xF = *(*int32)(unsafe.Add(a, uint32(mK)))
	if 1073741823 < xF {
		goto dV
	}
	xG = xF + -1
	*(*int32)(unsafe.Add(a, uint32(mK))) = xG
	if xG != 0 {
		goto dV
	}
	m.Env.X_Py_Dealloc(m, mK)
	a = m.M
dV:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	mL = *(*int32)(unsafe.Add(a, uint32(b)+240))
	OT = *(*int32)(unsafe.Add(a, uint32(mL)+4))
	OU = m.G12
	if OT != OU {
		hp = -2147483647
		hq = bk
		goto a9
	}
	mM = *(*int32)(unsafe.Add(a, uint32(mL)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = mM
	mN = *(*int32)(unsafe.Add(a, uint32(mL)+8))
	xH = *(*int32)(unsafe.Add(a, uint32(mM)))
	if 1073741823 < xH {
		goto i2
	}
	*(*int32)(unsafe.Add(a, uint32(mM))) = xH + 1
i2:
	xI = *(*int32)(unsafe.Add(a, uint32(mN)))
	if 1073741823 < xI {
		goto i3
	}
	*(*int32)(unsafe.Add(a, uint32(mN))) = xI + 1
i3:
	mO = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = mN
	mP = 2
	mQ = b + 80
	xJ = *(*int32)(unsafe.Add(a, uint32(mO)))
	if 1073741823 < xJ {
		hp = mP
		hq = mQ
		goto a9
	}
	xK = xJ + -1
	*(*int32)(unsafe.Add(a, uint32(mO))) = xK
	if xK != 0 {
		hp = mP
		hq = mQ
		goto a9
	}
	m.Env.X_Py_Dealloc(m, mO)
	a = m.M
	hp = mP
	hq = mQ
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ap
	OV = *(*int32)(unsafe.Add(a, uint32(b)+220))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = OV
	OW = *(*int32)(unsafe.Add(a, uint32(b)+240))
	OX = Fn5687(m, OW, hq, hp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = OX
	OY = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Fn5650(m, OY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	mR = *(*int32)(unsafe.Add(a, uint32(b)+240))
	xL = *(*int32)(unsafe.Add(a, uint32(mR)))
	if 1073741823 < xL {
		goto dW
	}
	xM = xL + -1
	*(*int32)(unsafe.Add(a, uint32(mR))) = xM
	if xM != 0 {
		goto dW
	}
	m.Env.X_Py_Dealloc(m, mR)
	a = m.M
dW:
	mS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = mS
	bS = *(*int32)(unsafe.Add(a, uint32(b)+252))
	OZ = m.G5
	if bS == mS {
		oq = OZ
		or = mS
		goto a8
	}
	O0 = m.G18
	if bS == O0 {
		goto dX
	}
	O1 = m.G17
	if bS == O1 {
		goto dX
	}
	O2 = m.G5
	if bS != O2 {
		goto i4
	}
dX:
	O3 = m.G18
	xP = base.B2i32(bS != O3)
	hs = bS
i5:
	xQ = *(*int32)(unsafe.Add(a, uint32(hs)))
	if 1073741823 < xQ {
		goto dY
	}
	xR = xQ + -1
	*(*int32)(unsafe.Add(a, uint32(hs))) = xR
	if xR != 0 {
		goto dY
	}
	m.Env.X_Py_Dealloc(m, hs)
	a = m.M
dY:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	O6 = m.G5
	if xP != 0 {
		goto i6
	}
	f = O6
	V = az
	goto m
i0:
	OR = m.Env.PyObject_GetAttr(m, fJ, xD)
	a = m.M
	mJ = OR
	goto i1
i4:
	xN = 0
	xO = m.Env.PyObject_IsTrue(m, bS)
	a = m.M
	O4 = m.G5
	if !(xN <= xO) {
		hr = 0
		i = xN
		j = hr
		k = am
		l = ap
		n = aj
		o = O4
		p = az
		q = at
		r = au
		s = Z
		t = ac
		u = ah
		v = ai
		w = L
		x = U
		y = I
		z = c
		A = G
		B = g
		C = F
		D = hr
		O = xC
		P = hr
		Q = hr
		goto a
	}
	O5 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	xP = base.B2i32(xO == 0)
	hs = O5
	goto i5
i6:
	O7 = m.G1
	mT = *(*int32)(unsafe.Add(a, uint32(O7)+uint32(_consts[91])))
	xS = *(*int32)(unsafe.Add(a, uint32(mT)))
	if 1073741823 < xS {
		fK = mT
		goto i7
	}
	*(*int32)(unsafe.Add(a, uint32(mT))) = xS + 1
	O8 = m.G1
	O9 = *(*int32)(unsafe.Add(a, uint32(O8)+uint32(_consts[91])))
	fK = O9
i7:
	xT = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < xT {
		goto dZ
	}
	xU = xT + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = xU
	if xU != 0 {
		goto dZ
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
dZ:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = l0
	xV = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < xV {
		goto i8
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = xV + 1
i8:
	mU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = mU
	Pa = m.G1
	Pb = *(*int32)(unsafe.Add(a, uint32(Pa)+uint32(_consts[67])))
	Pc = m.G5
	mV = 1590
	bp = Fn5681(m, Pb)
	a = m.M
	if bp == mU {
		h5 = Pc
		h6 = fK
		h7 = mV
		h8 = mU
		goto v
	}
	Pd = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	Pe = m.G12
	if Pd == Pe {
		goto i9
	}
	bT = bp
	ht = -2147483646
	hu = bk
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ap
	Pf = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Pf
	Pg = Fn5687(m, bT, hu, ht)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = Pg
	Ph = *(*int32)(unsafe.Add(a, uint32(b)+244))
	Fn5650(m, Ph)
	a = m.M
	x0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = x0
	x1 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < x1 {
		goto d0
	}
	x2 = x1 + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = x2
	if x2 != 0 {
		goto d0
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
d0:
	x3 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Pi = m.G5
	if x3 == 0 {
		h5 = Pi
		h6 = fK
		h7 = mV
		h8 = x0
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x3
	Pj = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Pj
	mZ = 0
	Pk = m.G1
	Pl = *(*int32)(unsafe.Add(a, uint32(Pk)+uint32(_consts[92])))
	Pm = m.Env.PyObject_VectorcallMethod(m, Pl, b+80, int32(-2147483646), mZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = Pm
	Pn = *(*int32)(unsafe.Add(a, uint32(b)+240))
	Fn5650(m, Pn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = mZ
	m0 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	x4 = *(*int32)(unsafe.Add(a, uint32(m0)))
	if 1073741823 < x4 {
		goto d1
	}
	x5 = x4 + -1
	*(*int32)(unsafe.Add(a, uint32(m0))) = x5
	if x5 != 0 {
		goto d1
	}
	m.Env.X_Py_Dealloc(m, m0)
	a = m.M
d1:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	x6 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Po = m.G5
	if x6 != 0 {
		goto ja
	}
	hv = 0
	i = mZ
	j = hv
	k = am
	l = ap
	n = aj
	o = Po
	p = fK
	q = at
	r = au
	s = Z
	t = ac
	u = ah
	v = ai
	w = L
	x = U
	y = I
	z = c
	A = G
	B = g
	C = F
	D = hv
	O = mV
	P = hv
	Q = hv
	goto a
i9:
	mW = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = mW
	fL = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	xW = *(*int32)(unsafe.Add(a, uint32(mW)))
	if 1073741823 < xW {
		goto jb
	}
	*(*int32)(unsafe.Add(a, uint32(mW))) = xW + 1
jb:
	xX = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < xX {
		goto jc
	}
	*(*int32)(unsafe.Add(a, uint32(fL))) = xX + 1
jc:
	mX = 3
	mY = b + 80
	xY = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < xY {
		bT = fL
		ht = mX
		hu = mY
		goto ba
	}
	xZ = xY + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = xZ
	if xZ != 0 {
		bT = fL
		ht = mX
		hu = mY
		goto ba
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
	bT = fL
	ht = mX
	hu = mY
	goto ba
ja:
	Pp = m.G5
	x7 = *(*int32)(unsafe.Add(a, uint32(Pp)))
	if 1073741823 < x7 {
		goto d2
	}
	Pq = m.G5
	x8 = x7 + -1
	*(*int32)(unsafe.Add(a, uint32(Pq))) = x8
	if x8 != 0 {
		goto d2
	}
	Pr = m.G5
	m.Env.X_Py_Dealloc(m, Pr)
	a = m.M
d2:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	f = x6
	V = fK
	goto m
f9:
	x9 = 0
	ya = m.Env.PyObject_IsTrue(m, am)
	a = m.M
	if x9 <= ya {
		yb = ya
		goto ga
	}
	h5 = f
	h6 = V
	h7 = 1592
	h8 = x9
	goto v
cA:
	h5 = f
	h6 = V
	h7 = 1593
	h8 = m1
	goto v
d3:
	B5 = 0
	oj = B2
	ok = f
	ol = V
	om = B5
	on = B3
	oo = B4
	op = B5
	goto cD
cz:
	PV = m.G1
	yH = *(*int32)(unsafe.Add(a, uint32(PV)+uint32(_consts[44])))
	PW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	yI = *(*int32)(unsafe.Add(a, uint32(PW)+72))
	if yI == 0 {
		goto jd
	}
	PX = m.T0[yI].(func(*base.Module, int32, int32) int32)(m, l0, yH)
	a = m.M
	db = PX
je:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = db
	nb = 1599
	if db == 0 {
		goto d4
	}
	PZ = m.G1
	yJ = *(*int32)(unsafe.Add(a, uint32(PZ)+uint32(_consts[93])))
	P0 = *(*int32)(unsafe.Add(a, uint32(db)+4))
	yK = *(*int32)(unsafe.Add(a, uint32(P0)+72))
	if yK == 0 {
		goto jf
	}
	P1 = m.T0[yK].(func(*base.Module, int32, int32) int32)(m, db, yJ)
	a = m.M
	e = P1
jg:
	if e == 0 {
		goto d4
	}
	nc = *(*int32)(unsafe.Add(a, uint32(b)+252))
	yL = *(*int32)(unsafe.Add(a, uint32(nc)))
	if 1073741823 < yL {
		goto d5
	}
	yM = yL + -1
	*(*int32)(unsafe.Add(a, uint32(nc))) = yM
	if yM != 0 {
		goto d5
	}
	m.Env.X_Py_Dealloc(m, nc)
	a = m.M
d5:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	hB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hB {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = hB + 1
	if hB == 1073741823 {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = hB + 2
d6:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = e
	yN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < yN {
		goto d7
	}
	yO = yN + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = yO
	if yO != 0 {
		goto d7
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
d7:
	P3 = m.G1
	yP = 0
	P4 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	P5 = *(*int32)(unsafe.Add(a, uint32(P3)+uint32(_consts[91])))
	yQ = Fn5915(m, P4, P5)
	a = m.M
	if yQ < yP {
		bY = nb
		bZ = yP
		goto d
	}
	hC = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if yQ != 0 {
		goto jh
	}
	yR = 0
	P6 = m.G1
	P7 = *(*int32)(unsafe.Add(a, uint32(P6)+uint32(_consts[29])))
	yS = Fn5915(m, hC, P7)
	a = m.M
	if yS < yR {
		h3 = yR
		h4 = nb
		goto w
	}
	nd = *(*int32)(unsafe.Add(a, uint32(b)+252))
	yT = *(*int32)(unsafe.Add(a, uint32(nd)))
	if 1073741823 < yT {
		goto d8
	}
	yU = yT + -1
	*(*int32)(unsafe.Add(a, uint32(nd))) = yU
	if yU != 0 {
		goto d8
	}
	m.Env.X_Py_Dealloc(m, nd)
	a = m.M
d8:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	if yS != 0 {
		goto d9
	}
	aa = V
n:
	nL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = nL
	Ay = 1615
	Rl = m.G1
	Rm = *(*int32)(unsafe.Add(a, uint32(Rl)+uint32(_consts[94])))
	bs = Fn5681(m, Rm)
	a = m.M
	if bs != 0 {
		goto ji
	}
	bu = f
	bv = aa
	bw = e
	bx = Ay
	by = 0
	bz = nL
	goto c
gb:
	PB = m.Env.PyObject_GetAttr(m, fM, yc)
	a = m.M
	aB = PB
	goto gc
gd:
	PF = m.Env.PyObject_GetAttr(m, d, yh)
	a = m.M
	hw = PF
	goto ge
gf:
	PH = *(*int32)(unsafe.Add(a, uint32(PG)+uint32(_consts[82])))
	PI = *(*int32)(unsafe.Add(a, uint32(hx)+4))
	PJ = m.G27
	if PI != PJ {
		goto jj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = hx
jk:
	m4 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	ym = *(*int32)(unsafe.Add(a, uint32(m4)))
	if 1073741823 < ym {
		goto ea
	}
	yn = ym + -1
	*(*int32)(unsafe.Add(a, uint32(m4))) = yn
	if yn != 0 {
		goto ea
	}
	m.Env.X_Py_Dealloc(m, m4)
	a = m.M
ea:
	yo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = yo
	m5 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = m5
	yp = m.G1
	PK = *(*int32)(unsafe.Add(a, uint32(yp)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = PK
	PL = *(*int32)(unsafe.Add(a, uint32(yp)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = PL
	PM = *(*int32)(unsafe.Add(a, uint32(m5)+8))
	yq = PM + 142
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = yq
	yr = *(*int32)(unsafe.Add(a, uint32(m5)+16))
	ys = yr<<25>>31 + int32(uint32(yr)>>2)&7
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ys
	yt = Fn5912(m, b+116, 3, yq, ys)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = yt
	if yt != 0 {
		goto jl
	}
	B2 = yo
	B3 = yj
	B4 = aB
	goto d3
jj:
	yl = Fn6024(m, hx, PH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = yl
	if yl == 0 {
		oi = m3
		goto cC
	}
	goto jk
jl:
	m6 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	yu = *(*int32)(unsafe.Add(a, uint32(m6)))
	if 1073741823 < yu {
		goto eb
	}
	yv = yu + -1
	*(*int32)(unsafe.Add(a, uint32(m6))) = yv
	if yv != 0 {
		goto eb
	}
	m.Env.X_Py_Dealloc(m, m6)
	a = m.M
eb:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	PN = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	PO = m.G12
	if PN == PO {
		goto jm
	}
	hy = -2147483646
	bU = aB
	hz = bk
bb:
	PP = *(*int32)(unsafe.Add(a, uint32(b)+220))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = PP
	PQ = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = PQ
	PR = m.G61
	PS = *(*int32)(unsafe.Add(a, uint32(PR)))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = PS
	PT = Fn5687(m, bU, hz, hy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = PT
	PU = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Fn5650(m, PU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	na = *(*int32)(unsafe.Add(a, uint32(b)+240))
	yA = *(*int32)(unsafe.Add(a, uint32(na)))
	if 1073741823 < yA {
		goto ec
	}
	yB = yA + -1
	*(*int32)(unsafe.Add(a, uint32(na))) = yB
	if yB != 0 {
		goto ec
	}
	m.Env.X_Py_Dealloc(m, na)
	a = m.M
ec:
	yC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = yC
	yD = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < yD {
		goto ed
	}
	yE = yD + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = yE
	if yE != 0 {
		goto ed
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
ed:
	hA = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if hA != 0 {
		goto jn
	}
	B2 = yC
	B3 = 1593
	B4 = 0
	goto d3
jm:
	m7 = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = m7
	fN = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	yw = *(*int32)(unsafe.Add(a, uint32(m7)))
	if 1073741823 < yw {
		goto jo
	}
	*(*int32)(unsafe.Add(a, uint32(m7))) = yw + 1
jo:
	yx = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < yx {
		goto jp
	}
	*(*int32)(unsafe.Add(a, uint32(fN))) = yx + 1
jp:
	m8 = 3
	m9 = b + 80
	yy = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < yy {
		hy = m8
		bU = fN
		hz = m9
		goto bb
	}
	yz = yy + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = yz
	if yz != 0 {
		hy = m8
		bU = fN
		hz = m9
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	hy = m8
	bU = fN
	hz = m9
	goto bb
jn:
	yF = *(*int32)(unsafe.Add(a, uint32(hA)))
	if 1073741823 < yF {
		goto ee
	}
	yG = yF + -1
	*(*int32)(unsafe.Add(a, uint32(hA))) = yG
	if yG != 0 {
		goto ee
	}
	m.Env.X_Py_Dealloc(m, hA)
	a = m.M
ee:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	goto cz
jd:
	PY = m.Env.PyObject_GetAttr(m, l0, yH)
	a = m.M
	db = PY
	goto je
d4:
	B1 = 0
	b0 = f
	b1 = V
	b2 = B1
	b3 = nb
	b4 = fG
	b5 = B1
	goto i
jf:
	P2 = m.Env.PyObject_GetAttr(m, db, yJ)
	a = m.M
	e = P2
	goto jg
d:
	b0 = f
	b1 = V
	b2 = e
	b3 = bY
	b4 = 0
	b5 = bZ
	goto i
w:
	B0 = 0
	oj = h3
	ok = f
	ol = V
	om = e
	on = h4
	oo = B0
	op = B0
	goto cD
ef:
	b0 = f
	b1 = V
	b2 = e
	b3 = 1602
	b4 = 0
	b5 = y9
	goto i
b:
	b0 = f
	b1 = V
	b2 = e
	b3 = ba
	b4 = bb
	b5 = 0
	goto i
bc:
	b0 = f
	b1 = V
	b2 = e
	b3 = 1608
	b4 = 0
	b5 = oh
	goto i
d9:
	if xk == 0 {
		goto jq
	}
	P8 = m.G18
	yZ = base.B2i32(aj == P8)
jr:
	if yZ == 0 {
		goto eg
	}
	hD = 0
	P9 = m.G1
	Qa = *(*int32)(unsafe.Add(a, uint32(P9)+uint32(_consts[91])))
	y0 = Fn5915(m, e, Qa)
	a = m.M
	if y0 < hD {
		y3 = hD
		goto eh
	}
	if y0 == 0 {
		goto eg
	}
	Qb = m.G1
	Qc = *(*int32)(unsafe.Add(a, uint32(Qb)+uint32(_consts[30])))
	fO = Fn5681(m, Qc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fO
	hE = 1601
	if fO == 0 {
		ba = hE
		bb = hD
		goto b
	}
	Qd = m.G1
	y1 = *(*int32)(unsafe.Add(a, uint32(Qd)+uint32(_consts[31])))
	Qe = *(*int32)(unsafe.Add(a, uint32(fO)+4))
	y2 = *(*int32)(unsafe.Add(a, uint32(Qe)+72))
	if y2 == 0 {
		goto js
	}
	Qf = m.T0[y2].(func(*base.Module, int32, int32) int32)(m, fO, y1)
	a = m.M
	ne = Qf
jt:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ne
	if ne == 0 {
		ba = hE
		bb = hD
		goto b
	}
	nf = *(*int32)(unsafe.Add(a, uint32(b)+240))
	y4 = *(*int32)(unsafe.Add(a, uint32(nf)))
	if 1073741823 < y4 {
		goto ei
	}
	y5 = y4 + -1
	*(*int32)(unsafe.Add(a, uint32(nf))) = y5
	if y5 != 0 {
		goto ei
	}
	m.Env.X_Py_Dealloc(m, nf)
	a = m.M
ei:
	y6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = y6
	Qh = m.G1
	y7 = *(*int32)(unsafe.Add(a, uint32(Qh)+uint32(_consts[97])))
	Qi = *(*int32)(unsafe.Add(a, uint32(d)+4))
	y8 = *(*int32)(unsafe.Add(a, uint32(Qi)+72))
	if y8 == y6 {
		goto ju
	}
	Qj = m.T0[y8].(func(*base.Module, int32, int32) int32)(m, d, y7)
	a = m.M
	hF = Qj
jv:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = hF
	y9 = 0
	if hF == y9 {
		goto ef
	}
	Ql = m.G1
	hG = m.Env.PyObject_Repr(m, hF)
	a = m.M
	if hG != 0 {
		goto jw
	}
	za = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = za
	ba = 1602
	bb = za
	goto b
jh:
	yV = *(*int32)(unsafe.Add(a, uint32(hC)))
	if 1073741823 < yV {
		goto ej
	}
	yW = yV + -1
	*(*int32)(unsafe.Add(a, uint32(hC))) = yW
	if yW != 0 {
		goto ej
	}
	m.Env.X_Py_Dealloc(m, hC)
	a = m.M
ej:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	goto d9
eg:
	hK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = hK
	QB = m.G1
	QC = *(*int32)(unsafe.Add(a, uint32(QB)+uint32(_consts[89])))
	br = Fn5681(m, QC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = br
	fQ = 1606
	if br == hK {
		bY = fQ
		bZ = hK
		goto d
	}
	QD = m.G1
	zF = *(*int32)(unsafe.Add(a, uint32(QD)+uint32(_consts[90])))
	QE = *(*int32)(unsafe.Add(a, uint32(br)+4))
	zG = *(*int32)(unsafe.Add(a, uint32(QE)+72))
	if zG == 0 {
		goto jx
	}
	QF = m.T0[zG].(func(*base.Module, int32, int32) int32)(m, br, zF)
	a = m.M
	nr = QF
jy:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = nr
	if nr == 0 {
		bY = fQ
		bZ = hK
		goto d
	}
	zH = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < zH {
		goto ek
	}
	zI = zH + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = zI
	if zI != 0 {
		goto ek
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
ek:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	ns = *(*int32)(unsafe.Add(a, uint32(b)+244))
	QH = *(*int32)(unsafe.Add(a, uint32(ns)+4))
	QI = m.G12
	if QH != QI {
		hL = -2147483647
		hM = bk
		goto bd
	}
	nt = *(*int32)(unsafe.Add(a, uint32(ns)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = nt
	nu = *(*int32)(unsafe.Add(a, uint32(ns)+8))
	zJ = *(*int32)(unsafe.Add(a, uint32(nt)))
	if 1073741823 < zJ {
		goto jz
	}
	*(*int32)(unsafe.Add(a, uint32(nt))) = zJ + 1
jz:
	zK = *(*int32)(unsafe.Add(a, uint32(nu)))
	if 1073741823 < zK {
		goto jA
	}
	*(*int32)(unsafe.Add(a, uint32(nu))) = zK + 1
jA:
	nv = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = nu
	nw = 2
	nx = b + 80
	zL = *(*int32)(unsafe.Add(a, uint32(nv)))
	if 1073741823 < zL {
		hL = nw
		hM = nx
		goto bd
	}
	zM = zL + -1
	*(*int32)(unsafe.Add(a, uint32(nv))) = zM
	if zM != 0 {
		hL = nw
		hM = nx
		goto bd
	}
	m.Env.X_Py_Dealloc(m, nv)
	a = m.M
	hL = nw
	hM = nx
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ap
	QJ = *(*int32)(unsafe.Add(a, uint32(b)+220))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = QJ
	QK = *(*int32)(unsafe.Add(a, uint32(b)+244))
	QL = Fn5687(m, QK, hM, hL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = QL
	QM = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Fn5650(m, QM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	ny = *(*int32)(unsafe.Add(a, uint32(b)+244))
	zN = *(*int32)(unsafe.Add(a, uint32(ny)))
	if 1073741823 < zN {
		goto el
	}
	zO = zN + -1
	*(*int32)(unsafe.Add(a, uint32(ny))) = zO
	if zO != 0 {
		goto el
	}
	m.Env.X_Py_Dealloc(m, ny)
	a = m.M
el:
	nz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = nz
	bV = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if bV == nz {
		bY = fQ
		bZ = nz
		goto d
	}
	QN = m.G18
	if bV == QN {
		goto em
	}
	QO = m.G17
	if bV == QO {
		goto em
	}
	QP = m.G5
	if bV != QP {
		goto jB
	}
em:
	QQ = m.G18
	hN = bV
	zR = base.B2i32(bV != QQ)
jC:
	zS = *(*int32)(unsafe.Add(a, uint32(hN)))
	if 1073741823 < zS {
		goto en
	}
	zT = zS + -1
	*(*int32)(unsafe.Add(a, uint32(hN))) = zT
	if zT != 0 {
		goto en
	}
	m.Env.X_Py_Dealloc(m, hN)
	a = m.M
en:
	nA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = nA
	if zR == nA {
		goto eo
	}
	QS = m.G1
	QT = *(*int32)(unsafe.Add(a, uint32(QS)+uint32(_consts[29])))
	zU = Fn5915(m, e, QT)
	a = m.M
	if zU < 0 {
		h3 = nA
		h4 = fQ
		goto w
	}
	if zU == 0 {
		goto eo
	}
	hO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = hO
	QU = m.G1
	QV = *(*int32)(unsafe.Add(a, uint32(QU)+uint32(_consts[30])))
	fR = Fn5681(m, QV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = fR
	hP = 1607
	if fR == hO {
		bY = hP
		bZ = hO
		goto d
	}
	QW = m.G1
	zV = *(*int32)(unsafe.Add(a, uint32(QW)+uint32(_consts[31])))
	QX = *(*int32)(unsafe.Add(a, uint32(fR)+4))
	zW = *(*int32)(unsafe.Add(a, uint32(QX)+72))
	if zW == 0 {
		goto jD
	}
	QY = m.T0[zW].(func(*base.Module, int32, int32) int32)(m, fR, zV)
	a = m.M
	a8 = QY
jE:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = a8
	if a8 == 0 {
		bY = hP
		bZ = hO
		goto d
	}
	nB = *(*int32)(unsafe.Add(a, uint32(b)+220))
	zX = *(*int32)(unsafe.Add(a, uint32(nB)))
	if 1073741823 < zX {
		goto ep
	}
	zY = zX + -1
	*(*int32)(unsafe.Add(a, uint32(nB))) = zY
	if zY != 0 {
		goto ep
	}
	m.Env.X_Py_Dealloc(m, nB)
	a = m.M
ep:
	zZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = zZ
	Q0 = m.G1
	z0 = *(*int32)(unsafe.Add(a, uint32(Q0)+uint32(_consts[97])))
	Q1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	z1 = *(*int32)(unsafe.Add(a, uint32(Q1)+72))
	if z1 == zZ {
		goto jF
	}
	Q2 = m.T0[z1].(func(*base.Module, int32, int32) int32)(m, d, z0)
	a = m.M
	hQ = Q2
jG:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = hQ
	nC = 0
	if hQ == nC {
		oh = nC
		goto bc
	}
	Q4 = m.G1
	hR = m.Env.PyObject_Repr(m, hQ)
	a = m.M
	if hR != 0 {
		goto jH
	}
	z2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = z2
	oh = z2
	goto bc
js:
	Qg = m.Env.PyObject_GetAttr(m, fO, y1)
	a = m.M
	ne = Qg
	goto jt
eh:
	ba = 1600
	bb = y3
	goto b
jq:
	yX = 0
	yY = m.Env.PyObject_IsTrue(m, aj)
	a = m.M
	if yY < yX {
		y3 = yX
		goto eh
	}
	yZ = yY
	goto jr
ju:
	Qk = m.Env.PyObject_GetAttr(m, d, y7)
	a = m.M
	hF = Qk
	goto jv
jw:
	Qm = *(*int32)(unsafe.Add(a, uint32(Ql)+uint32(_consts[82])))
	Qn = *(*int32)(unsafe.Add(a, uint32(hG)+4))
	Qo = m.G27
	if Qn != Qo {
		goto jI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = hG
jJ:
	ng = *(*int32)(unsafe.Add(a, uint32(b)+240))
	zc = *(*int32)(unsafe.Add(a, uint32(ng)))
	if 1073741823 < zc {
		goto eq
	}
	zd = zc + -1
	*(*int32)(unsafe.Add(a, uint32(ng))) = zd
	if zd != 0 {
		goto eq
	}
	m.Env.X_Py_Dealloc(m, ng)
	a = m.M
eq:
	ze = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ze
	nh = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = nh
	zf = m.G1
	Qp = *(*int32)(unsafe.Add(a, uint32(zf)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Qp
	Qq = *(*int32)(unsafe.Add(a, uint32(zf)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = Qq
	Qr = *(*int32)(unsafe.Add(a, uint32(nh)+8))
	zg = Qr + 123
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = zg
	zh = *(*int32)(unsafe.Add(a, uint32(nh)+16))
	zi = zh<<25>>31 + int32(uint32(zh)>>2)&7
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = zi
	zj = Fn5912(m, b+116, 3, zg, zi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = zj
	if zj != 0 {
		goto jK
	}
	h3 = ze
	h4 = 1602
	goto w
jI:
	zb = Fn6024(m, hG, Qm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = zb
	if zb == 0 {
		goto ef
	}
	goto jJ
jK:
	ni = *(*int32)(unsafe.Add(a, uint32(b)+244))
	zk = *(*int32)(unsafe.Add(a, uint32(ni)))
	if 1073741823 < zk {
		goto er
	}
	zl = zk + -1
	*(*int32)(unsafe.Add(a, uint32(ni))) = zl
	if zl != 0 {
		goto er
	}
	m.Env.X_Py_Dealloc(m, ni)
	a = m.M
er:
	zm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = zm
	Qs = m.G1
	Qt = *(*int32)(unsafe.Add(a, uint32(Qs)+uint32(_consts[100])))
	zn = Fn5681(m, Qt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = zn
	if zn == 0 {
		ba = 1604
		bb = zm
		goto b
	}
	nj = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Qu = *(*int32)(unsafe.Add(a, uint32(nj)+4))
	Qv = m.G12
	if Qu == Qv {
		goto jL
	}
	dc = 0
	hH = -2147483647
	hI = bk
be:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dc
	Qw = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Qw
	Qx = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Qx
	Qy = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(Qy)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bq
	if bq != 0 {
		goto jM
	}
	ba = hE
	bb = dc
	goto b
jL:
	nk = *(*int32)(unsafe.Add(a, uint32(nj)+8))
	fP = *(*int32)(unsafe.Add(a, uint32(nj)+12))
	zo = *(*int32)(unsafe.Add(a, uint32(fP)))
	if 1073741823 < zo {
		goto jN
	}
	*(*int32)(unsafe.Add(a, uint32(fP))) = zo + 1
jN:
	zp = *(*int32)(unsafe.Add(a, uint32(nk)))
	if 1073741823 < zp {
		goto jO
	}
	*(*int32)(unsafe.Add(a, uint32(nk))) = zp + 1
jO:
	nl = *(*int32)(unsafe.Add(a, uint32(b)+220))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = nk
	nm = 2
	nn = b + 80
	zq = *(*int32)(unsafe.Add(a, uint32(nl)))
	if 1073741823 < zq {
		dc = fP
		hH = nm
		hI = nn
		goto be
	}
	zr = zq + -1
	*(*int32)(unsafe.Add(a, uint32(nl))) = zr
	if zr != 0 {
		dc = fP
		hH = nm
		hI = nn
		goto be
	}
	m.Env.X_Py_Dealloc(m, nl)
	a = m.M
	dc = fP
	hH = nm
	hI = nn
	goto be
jM:
	zs = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < zs {
		goto jP
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = zs + 1
jP:
	Qz = *(*int32)(unsafe.Add(a, uint32(b)+220))
	QA = m.Env.PyObject_Vectorcall(m, Qz, hI, hH, bq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = QA
	Fn5650(m, dc)
	a = m.M
	no = *(*int32)(unsafe.Add(a, uint32(b)+240))
	zt = *(*int32)(unsafe.Add(a, uint32(no)))
	if 1073741823 < zt {
		goto es
	}
	zu = zt + -1
	*(*int32)(unsafe.Add(a, uint32(no))) = zu
	if zu != 0 {
		goto es
	}
	m.Env.X_Py_Dealloc(m, no)
	a = m.M
es:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	np = *(*int32)(unsafe.Add(a, uint32(b)+244))
	zv = *(*int32)(unsafe.Add(a, uint32(np)))
	if 1073741823 < zv {
		goto et
	}
	zw = zv + -1
	*(*int32)(unsafe.Add(a, uint32(np))) = zw
	if zw != 0 {
		goto et
	}
	m.Env.X_Py_Dealloc(m, np)
	a = m.M
et:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	zx = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < zx {
		goto eu
	}
	zy = zx + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = zy
	if zy != 0 {
		goto eu
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
eu:
	zz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = zz
	nq = *(*int32)(unsafe.Add(a, uint32(b)+220))
	zA = *(*int32)(unsafe.Add(a, uint32(nq)))
	if 1073741823 < zA {
		goto ev
	}
	zB = zA + -1
	*(*int32)(unsafe.Add(a, uint32(nq))) = zB
	if zB != 0 {
		goto ev
	}
	m.Env.X_Py_Dealloc(m, nq)
	a = m.M
ev:
	zC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = zC
	hJ = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if hJ == zC {
		ba = hE
		bb = zz
		goto b
	}
	zD = *(*int32)(unsafe.Add(a, uint32(hJ)))
	if 1073741823 < zD {
		goto ew
	}
	zE = zD + -1
	*(*int32)(unsafe.Add(a, uint32(hJ))) = zE
	if zE != 0 {
		goto ew
	}
	m.Env.X_Py_Dealloc(m, hJ)
	a = m.M
ew:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	aa = V
	goto n
jx:
	QG = m.Env.PyObject_GetAttr(m, br, zF)
	a = m.M
	nr = QG
	goto jy
jB:
	zP = 0
	zQ = m.Env.PyObject_IsTrue(m, bV)
	a = m.M
	if zQ < zP {
		bY = fQ
		bZ = zP
		goto d
	}
	QR = *(*int32)(unsafe.Add(a, uint32(b)+252))
	hN = QR
	zR = base.B2i32(zQ == 0)
	goto jC
eo:
	Av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Av {
		goto jQ
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = Av + 1
jQ:
	Aw = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < Aw {
		aa = e
		goto n
	}
	Ax = Aw + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = Ax
	if Ax != 0 {
		aa = e
		goto n
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	aa = e
	goto n
jD:
	QZ = m.Env.PyObject_GetAttr(m, fR, zV)
	a = m.M
	a8 = QZ
	goto jE
jF:
	Q3 = m.Env.PyObject_GetAttr(m, d, z0)
	a = m.M
	hQ = Q3
	goto jG
jH:
	Q5 = *(*int32)(unsafe.Add(a, uint32(Q4)+uint32(_consts[82])))
	Q6 = *(*int32)(unsafe.Add(a, uint32(hR)+4))
	Q7 = m.G27
	if Q6 != Q7 {
		goto jR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = hR
jS:
	nD = *(*int32)(unsafe.Add(a, uint32(b)+220))
	z4 = *(*int32)(unsafe.Add(a, uint32(nD)))
	if 1073741823 < z4 {
		goto ex
	}
	z5 = z4 + -1
	*(*int32)(unsafe.Add(a, uint32(nD))) = z5
	if z5 != 0 {
		goto ex
	}
	m.Env.X_Py_Dealloc(m, nD)
	a = m.M
ex:
	z6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = z6
	nE = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = nE
	z7 = m.G1
	Q8 = *(*int32)(unsafe.Add(a, uint32(z7)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Q8
	Q9 = *(*int32)(unsafe.Add(a, uint32(z7)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = Q9
	Ra = *(*int32)(unsafe.Add(a, uint32(nE)+8))
	z8 = Ra + 133
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = z8
	z9 = *(*int32)(unsafe.Add(a, uint32(nE)+16))
	Aa = z9<<25>>31 + int32(uint32(z9)>>2)&7
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = Aa
	Ab = Fn5912(m, b+116, 3, z8, Aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = Ab
	if Ab != 0 {
		goto jT
	}
	h3 = z6
	h4 = 1608
	goto w
jR:
	z3 = Fn6024(m, hR, Q5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = z3
	if z3 == 0 {
		oh = nC
		goto bc
	}
	goto jS
jT:
	nF = *(*int32)(unsafe.Add(a, uint32(b)+240))
	Ac = *(*int32)(unsafe.Add(a, uint32(nF)))
	if 1073741823 < Ac {
		goto ey
	}
	Ad = Ac + -1
	*(*int32)(unsafe.Add(a, uint32(nF))) = Ad
	if Ad != 0 {
		goto ey
	}
	m.Env.X_Py_Dealloc(m, nF)
	a = m.M
ey:
	hS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = hS
	Rb = m.G1
	Rc = *(*int32)(unsafe.Add(a, uint32(Rb)+uint32(_consts[100])))
	Ae = Fn5681(m, Rc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = Ae
	if Ae == 0 {
		ba = 1610
		bb = hS
		goto b
	}
	Rd = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	Re = m.G12
	if Rd == Re {
		goto jU
	}
	bW = a8
	hT = -2147483647
	hU = bk
bf:
	Rf = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Rf
	Rg = *(*int32)(unsafe.Add(a, uint32(b)+220))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Rg
	Rh = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Rh
	Ri = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(Ri)+uint32(_consts[101])))
	if bX == 0 {
		ba = hP
		bb = hS
		goto b
	}
	Aj = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < Aj {
		goto jV
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = Aj + 1
jV:
	Rj = m.Env.PyObject_Vectorcall(m, bW, hU, hT, bX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = Rj
	Rk = *(*int32)(unsafe.Add(a, uint32(b)+244))
	Fn5650(m, Rk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	nJ = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Ak = *(*int32)(unsafe.Add(a, uint32(nJ)))
	if 1073741823 < Ak {
		goto ez
	}
	Al = Ak + -1
	*(*int32)(unsafe.Add(a, uint32(nJ))) = Al
	if Al != 0 {
		goto ez
	}
	m.Env.X_Py_Dealloc(m, nJ)
	a = m.M
ez:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	nK = *(*int32)(unsafe.Add(a, uint32(b)+240))
	Am = *(*int32)(unsafe.Add(a, uint32(nK)))
	if 1073741823 < Am {
		goto eA
	}
	An = Am + -1
	*(*int32)(unsafe.Add(a, uint32(nK))) = An
	if An != 0 {
		goto eA
	}
	m.Env.X_Py_Dealloc(m, nK)
	a = m.M
eA:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	Ao = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < Ao {
		goto eB
	}
	Ap = Ao + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = Ap
	if Ap != 0 {
		goto eB
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
eB:
	Aq = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < Aq {
		goto eC
	}
	Ar = Aq + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = Ar
	if Ar != 0 {
		goto eC
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
eC:
	As = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = As
	hV = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if hV == As {
		ba = hP
		bb = hS
		goto b
	}
	At = *(*int32)(unsafe.Add(a, uint32(hV)))
	if 1073741823 < At {
		goto eD
	}
	Au = At + -1
	*(*int32)(unsafe.Add(a, uint32(hV))) = Au
	if Au != 0 {
		goto eD
	}
	m.Env.X_Py_Dealloc(m, hV)
	a = m.M
eD:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	aa = V
	goto n
jU:
	nG = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = nG
	dd = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	Af = *(*int32)(unsafe.Add(a, uint32(nG)))
	if 1073741823 < Af {
		goto jW
	}
	*(*int32)(unsafe.Add(a, uint32(nG))) = Af + 1
jW:
	Ag = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < Ag {
		goto jX
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = Ag + 1
jX:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = dd
	nH = 2
	nI = b + 80
	Ah = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < Ah {
		bW = dd
		hT = nH
		hU = nI
		goto bf
	}
	Ai = Ah + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = Ai
	if Ai != 0 {
		bW = dd
		hT = nH
		hU = nI
		goto bf
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
	bW = dd
	hT = nH
	hU = nI
	goto bf
ji:
	Rn = m.G1
	Az = *(*int32)(unsafe.Add(a, uint32(Rn)+uint32(_consts[103])))
	Ro = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	AA = *(*int32)(unsafe.Add(a, uint32(Ro)+72))
	if AA == 0 {
		goto jY
	}
	Rp = m.T0[AA].(func(*base.Module, int32, int32) int32)(m, bs, Az)
	a = m.M
	nM = Rp
jZ:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = nM
	if nM != 0 {
		goto j0
	}
	bu = f
	bv = aa
	bw = e
	bx = Ay
	by = bs
	bz = nL
	goto c
jY:
	Rq = m.Env.PyObject_GetAttr(m, bs, Az)
	a = m.M
	nM = Rq
	goto jZ
j0:
	AB = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < AB {
		goto eE
	}
	AC = AB + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = AC
	if AC != 0 {
		goto eE
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
eE:
	fS = 0
	aC = m.Env.PyList_New(m, fS)
	a = m.M
	if aC == 0 {
		Fn5650(m, 0)
		a = m.M
		bu = f
		bv = aa
		bw = e
		bx = 1618
		by = aC
		bz = fS
		goto c
	}
	AD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = AD
	Rr = m.G1
	AE = *(*int32)(unsafe.Add(a, uint32(Rr)+uint32(_consts[104])))
	Rs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	AF = *(*int32)(unsafe.Add(a, uint32(Rs)+72))
	if AF == AD {
		goto j1
	}
	Rt = m.T0[AF].(func(*base.Module, int32, int32) int32)(m, c, AE)
	a = m.M
	fT = Rt
j2:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = fT
	nN = 0
	if fT == nN {
		h2 = nN
		goto bg
	}
	Rv = m.G5
	if fT != Rv {
		goto j3
	}
	AG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = AG + 23007
	Rw = m.G4
	Rx = *(*int32)(unsafe.Add(a, uint32(Rw)))
	Ry = m.Env.PyErr_Format(m, Rx, AG+125025, b+16)
	a = m.M
	h2 = nN
bg:
	Fn5650(m, h2)
	a = m.M
	bu = f
	bv = aa
	bw = e
	bx = 1620
	by = aC
	bz = fS
	goto c
j1:
	Ru = m.Env.PyObject_GetAttr(m, c, AE)
	a = m.M
	fT = Ru
	goto j2
j3:
	nO = 0
	Rz = m.G1
	RA = *(*int32)(unsafe.Add(a, uint32(Rz)+uint32(_consts[105])))
	AH = Fn5917(m, fT, nO, RA, b+172, b+200)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = AH
	if AH == nO {
		h2 = nO
		goto bg
	}
	nP = *(*int32)(unsafe.Add(a, uint32(b)+244))
	AI = *(*int32)(unsafe.Add(a, uint32(nP)))
	if 1073741823 < AI {
		goto eF
	}
	AJ = AI + -1
	*(*int32)(unsafe.Add(a, uint32(nP))) = AJ
	if AJ != 0 {
		goto eF
	}
	m.Env.X_Py_Dealloc(m, nP)
	a = m.M
eF:
	AK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = AK
	RB = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Fn5650(m, RB)
	a = m.M
	RC = *(*int32)(unsafe.Add(a, uint32(b)+248))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = RC
	RD = *(*int32)(unsafe.Add(a, uint32(b)+200))
	hW = AK
j4:
	AL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = AL
	RE = *(*int32)(unsafe.Add(a, uint32(b)+220))
	RF = *(*int32)(unsafe.Add(a, uint32(b)+172))
	RG = Fn5918(m, RE, RF, b+168, AL, b+248, RD)
	a = m.M
	switch RG + 1 {
	case 0:
		h2 = hW
		goto bg
	case 1:
		goto j5
	default:
	}
	hX = *(*int32)(unsafe.Add(a, uint32(b)+248))
	Fn5650(m, hW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = l0
	AM = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < AM {
		goto j6
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = AM + 1
j6:
	RH = m.G1
	AN = *(*int32)(unsafe.Add(a, uint32(RH)+uint32(_consts[106])))
	RI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	AO = *(*int32)(unsafe.Add(a, uint32(RI)+72))
	if AO == 0 {
		goto j7
	}
	RJ = m.T0[AO].(func(*base.Module, int32, int32) int32)(m, c, AN)
	a = m.M
	de = RJ
j8:
	if de == 0 {
		goto eG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hX
	RL = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = RL
	RM = m.G1
	RN = *(*int32)(unsafe.Add(a, uint32(RM)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = de
	AP = 0
	RO = m.Env.PyObject_VectorcallMethod(m, RN, b+80, int32(-2147483645), AP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = RO
	RP = *(*int32)(unsafe.Add(a, uint32(b)+244))
	Fn5650(m, RP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = AP
	AQ = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < AQ {
		goto eH
	}
	AR = AQ + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = AR
	if AR != 0 {
		goto eH
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
eH:
	AS = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if AS == 0 {
		goto eG
	}
	RQ = Fn6035(m, aC, AS)
	a = m.M
	if RQ == 0 {
		hW = hX
		goto j4
	}
	Fn5650(m, hX)
	a = m.M
	bu = f
	bv = aa
	bw = e
	bx = 1618
	by = aC
	bz = fS
	goto c
eG:
	Fn5650(m, hX)
	a = m.M
	bu = f
	bv = aa
	bw = e
	bx = 1619
	by = aC
	bz = fS
	goto c
j5:
	nQ = *(*int32)(unsafe.Add(a, uint32(b)+220))
	AT = *(*int32)(unsafe.Add(a, uint32(nQ)))
	if 1073741823 < AT {
		goto eI
	}
	AU = AT + -1
	*(*int32)(unsafe.Add(a, uint32(nQ))) = AU
	if AU != 0 {
		goto eI
	}
	m.Env.X_Py_Dealloc(m, nQ)
	a = m.M
eI:
	AV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = AV
	Fn5650(m, hW)
	a = m.M
	nR = *(*int32)(unsafe.Add(a, uint32(b)+240))
	RR = *(*int32)(unsafe.Add(a, uint32(nR)+4))
	RS = m.G12
	if RR != RS {
		fU = AV
		hY = -2147483647
		hZ = qf
		goto bh
	}
	df = *(*int32)(unsafe.Add(a, uint32(nR)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = df
	nS = *(*int32)(unsafe.Add(a, uint32(nR)+8))
	AW = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < AW {
		goto j9
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = AW + 1
j9:
	AX = *(*int32)(unsafe.Add(a, uint32(nS)))
	if 1073741823 < AX {
		goto ka
	}
	*(*int32)(unsafe.Add(a, uint32(nS))) = AX + 1
ka:
	nT = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = nS
	nU = 2
	nV = b + 80
	AY = *(*int32)(unsafe.Add(a, uint32(nT)))
	if 1073741823 < AY {
		fU = df
		hY = nU
		hZ = nV
		goto bh
	}
	AZ = AY + -1
	*(*int32)(unsafe.Add(a, uint32(nT))) = AZ
	if AZ != 0 {
		fU = df
		hY = nU
		hZ = nV
		goto bh
	}
	m.Env.X_Py_Dealloc(m, nT)
	a = m.M
	fU = df
	hY = nU
	hZ = nV
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fU
	RT = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(RT)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = fV
	if fV == 0 {
		A9 = aC
		goto kb
	}
	A0 = *(*int32)(unsafe.Add(a, uint32(fV)))
	if 1073741823 < A0 {
		A1 = fV
		goto kc
	}
	*(*int32)(unsafe.Add(a, uint32(fV))) = A0 + 1
	RU = *(*int32)(unsafe.Add(a, uint32(b)+220))
	A1 = RU
kc:
	RV = *(*int32)(unsafe.Add(a, uint32(b)+240))
	RW = m.Env.PyObject_Vectorcall(m, RV, hZ, hY, A1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = RW
	Fn5650(m, fU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	A2 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < A2 {
		goto eJ
	}
	A3 = A2 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = A3
	if A3 != 0 {
		goto eJ
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
eJ:
	nW = *(*int32)(unsafe.Add(a, uint32(b)+220))
	A4 = *(*int32)(unsafe.Add(a, uint32(nW)))
	if 1073741823 < A4 {
		goto eK
	}
	A5 = A4 + -1
	*(*int32)(unsafe.Add(a, uint32(nW))) = A5
	if A5 != 0 {
		goto eK
	}
	m.Env.X_Py_Dealloc(m, nW)
	a = m.M
eK:
	A6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = A6
	nX = *(*int32)(unsafe.Add(a, uint32(b)+240))
	A7 = *(*int32)(unsafe.Add(a, uint32(nX)))
	if 1073741823 < A7 {
		goto eL
	}
	A8 = A7 + -1
	*(*int32)(unsafe.Add(a, uint32(nX))) = A8
	if A8 != 0 {
		goto eL
	}
	m.Env.X_Py_Dealloc(m, nX)
	a = m.M
eL:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	bt = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if bt != 0 {
		goto kd
	}
	A9 = A6
kb:
	bu = f
	bv = aa
	bw = e
	bx = 1615
	by = A9
	bz = 0
	goto c
j7:
	RK = m.Env.PyObject_GetAttr(m, c, AN)
	a = m.M
	de = RK
	goto j8
kd:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = l0
	Ba = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < Ba {
		goto ke
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = Ba + 1
ke:
	RX = m.G1
	Bb = *(*int32)(unsafe.Add(a, uint32(RX)+uint32(_consts[109])))
	RY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Bc = *(*int32)(unsafe.Add(a, uint32(RY)+72))
	if Bc == 0 {
		goto kf
	}
	RZ = m.T0[Bc].(func(*base.Module, int32, int32) int32)(m, c, Bb)
	a = m.M
	av = RZ
kg:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = av
	nY = 1628
	if av != 0 {
		goto kh
	}
	nZ = 0
	i = nZ
	j = bt
	k = am
	l = ap
	n = aj
	o = f
	p = aa
	q = at
	r = au
	s = Z
	t = ac
	u = ah
	v = ai
	w = L
	x = U
	y = I
	z = c
	A = G
	B = g
	C = F
	D = e
	O = nY
	P = nZ
	Q = nZ
	goto a
kf:
	R0 = m.Env.PyObject_GetAttr(m, c, Bb)
	a = m.M
	av = R0
	goto kg
kh:
	Bd = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < Bd {
		goto ki
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = Bd + 1
ki:
	n0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = n0
	R1 = m.G1
	R2 = *(*int32)(unsafe.Add(a, uint32(R1)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = av
	Be = m.Env.PyObject_VectorcallMethod(m, R2, b+80, int32(-2147483647), n0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = Be
	Bf = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < Bf {
		n2 = Be
		goto kj
	}
	n1 = Bf + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = n1
	if n1 != 0 {
		Bh = n1
		goto kk
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	Bg = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < Bg {
		goto eM
	}
	Bh = Bg
kk:
	Bi = Bh + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = Bi
	if Bi != 0 {
		goto eM
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
eM:
	R3 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	n2 = R3
kj:
	Bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = Bj
	if n2 == Bj {
		of = n0
		og = nY
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n2
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bt
	R4 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = R4
	n3 = 0
	R5 = m.G1
	R6 = *(*int32)(unsafe.Add(a, uint32(R5)+uint32(_consts[110])))
	R7 = m.Env.PyObject_VectorcallMethod(m, R6, b+80, int32(-2147483645), n3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = R7
	R8 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	Fn5650(m, R8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = n3
	n4 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Bk = *(*int32)(unsafe.Add(a, uint32(n4)))
	if 1073741823 < Bk {
		goto eN
	}
	Bl = Bk + -1
	*(*int32)(unsafe.Add(a, uint32(n4))) = Bl
	if Bl != 0 {
		goto eN
	}
	m.Env.X_Py_Dealloc(m, n4)
	a = m.M
eN:
	Bm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = Bm
	dg = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if dg == Bm {
		of = n3
		og = nY
		goto bi
	}
	n5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = n5
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = n5
	R9 = m.G1
	Sa = *(*int32)(unsafe.Add(a, uint32(R9)+uint32(_consts[111])))
	Bn = Fn5681(m, Sa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = Bn
	if Bn == n5 {
		goto x
	}
	Sb = m.G1
	Bo = *(*int32)(unsafe.Add(a, uint32(Sb)+uint32(_consts[112])))
	Sc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Bp = *(*int32)(unsafe.Add(a, uint32(Sc)+72))
	if Bp == 0 {
		goto kl
	}
	Sd = m.T0[Bp].(func(*base.Module, int32, int32) int32)(m, c, Bo)
	a = m.M
	bj = Sd
km:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bj
	if bj == 0 {
		goto x
	}
	Bq = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < Bq {
		goto kn
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = Bq + 1
kn:
	Br = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Br
	Sf = m.G1
	Sg = *(*int32)(unsafe.Add(a, uint32(Sf)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bj
	dh = m.Env.PyObject_VectorcallMethod(m, Sg, b+80, int32(-2147483647), Br)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = dh
	Bs = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < Bs {
		goto eO
	}
	Bt = Bs + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = Bt
	if Bt != 0 {
		goto eO
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
eO:
	n6 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	Bu = *(*int32)(unsafe.Add(a, uint32(n6)))
	if 1073741823 < Bu {
		goto eP
	}
	Bv = Bu + -1
	*(*int32)(unsafe.Add(a, uint32(n6))) = Bv
	if Bv != 0 {
		goto eP
	}
	m.Env.X_Py_Dealloc(m, n6)
	a = m.M
eP:
	Bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = Bw
	if dh == Bw {
		goto x
	}
	n7 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	Sh = *(*int32)(unsafe.Add(a, uint32(n7)+4))
	Si = m.G12
	if Sh != Si {
		h0 = -2147483645
		h1 = qf
		goto bj
	}
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = n8
	n9 = *(*int32)(unsafe.Add(a, uint32(n7)+8))
	Bx = *(*int32)(unsafe.Add(a, uint32(n8)))
	if 1073741823 < Bx {
		goto ko
	}
	*(*int32)(unsafe.Add(a, uint32(n8))) = Bx + 1
ko:
	By = *(*int32)(unsafe.Add(a, uint32(n9)))
	if 1073741823 < By {
		goto kp
	}
	*(*int32)(unsafe.Add(a, uint32(n9))) = By + 1
kp:
	oa = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = n9
	ob = 4
	oc = b + 80
	Bz = *(*int32)(unsafe.Add(a, uint32(oa)))
	if 1073741823 < Bz {
		h0 = ob
		h1 = oc
		goto bj
	}
	BA = Bz + -1
	*(*int32)(unsafe.Add(a, uint32(oa))) = BA
	if BA != 0 {
		h0 = ob
		h1 = oc
		goto bj
	}
	m.Env.X_Py_Dealloc(m, oa)
	a = m.M
	h0 = ob
	h1 = oc
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dg
	Sj = *(*int32)(unsafe.Add(a, uint32(b)+220))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Sj
	Sk = m.G1
	Sl = *(*int32)(unsafe.Add(a, uint32(Sk)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Sl
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dh
	Sm = *(*int32)(unsafe.Add(a, uint32(b)+240))
	Sn = Fn5687(m, Sm, h1, h0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = Sn
	So = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Fn5650(m, So)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	BB = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < BB {
		goto eQ
	}
	BC = BB + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = BC
	if BC != 0 {
		goto eQ
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
eQ:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	od = *(*int32)(unsafe.Add(a, uint32(b)+240))
	BD = *(*int32)(unsafe.Add(a, uint32(od)))
	if 1073741823 < BD {
		goto eR
	}
	BE = BD + -1
	*(*int32)(unsafe.Add(a, uint32(od))) = BE
	if BE != 0 {
		goto eR
	}
	m.Env.X_Py_Dealloc(m, od)
	a = m.M
eR:
	BF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = BF
	di = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if di == BF {
		goto x
	}
	BG = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < BG {
		goto eS
	}
	BH = BG + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = BH
	if BH != 0 {
		goto eS
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
eS:
	BI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = BI
	Sp = m.G1
	BJ = *(*int32)(unsafe.Add(a, uint32(Sp)+uint32(_consts[25])))
	Sq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	BK = *(*int32)(unsafe.Add(a, uint32(Sq)+72))
	if BK == BI {
		goto kq
	}
	Sr = m.T0[BK].(func(*base.Module, int32, int32) int32)(m, l0, BJ)
	a = m.M
	a9 = Sr
kr:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = a9
	BL = 1630
	if a9 != 0 {
		goto ks
	}
	BM = 0
	i = di
	j = bt
	k = am
	l = ap
	n = aj
	o = f
	p = aa
	q = at
	r = au
	s = Z
	t = ac
	u = ah
	v = ai
	w = L
	x = U
	y = I
	z = c
	A = G
	B = g
	C = F
	D = e
	O = BL
	P = BM
	Q = BM
	goto a
x:
	BZ = 0
	i = dg
	j = bt
	k = am
	l = ap
	n = aj
	o = f
	p = aa
	q = at
	r = au
	s = Z
	t = ac
	u = ah
	v = ai
	w = L
	x = U
	y = I
	z = c
	A = G
	B = g
	C = F
	D = e
	O = 1629
	P = BZ
	Q = BZ
	goto a
kt:
	BT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = BT
	Sy = *(*int32)(unsafe.Add(a, uint32(b)+232))
	Sz = *(*int32)(unsafe.Add(a, uint32(b)+236))
	SA = *(*int32)(unsafe.Add(a, uint32(b)+224))
	Fn6015(m, fg, Sy, Sz, SA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = oe
	fW = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if fW == BT {
		goto ku
	}
	SB = m.G1
	SC = *(*int32)(unsafe.Add(a, uint32(SB)+uint32(_consts[28])))
	fX = Fn5736(m, fW, SC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = fX
	BU = *(*int32)(unsafe.Add(a, uint32(fW)))
	if 1073741823 < BU {
		goto eT
	}
	BV = BU + -1
	*(*int32)(unsafe.Add(a, uint32(fW))) = BV
	if BV != 0 {
		goto eT
	}
	m.Env.X_Py_Dealloc(m, fW)
	a = m.M
eT:
	BW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = BW
	if fX == BW {
		dm = d
		dn = a5
		do = di
		dp = bt
		dq = am
		dr = ap
		ds = aj
		dt = f
		du = aa
		dv = at
		dw = au
		dx = Z
		dy = ac
		dz = ah
		dA = ai
		dB = L
		dC = U
		dD = I
		dE = c
		dF = G
		dG = g
		dH = F
		dI = ar
		dJ = e
		f0 = kK
		goto k
	}
	BX = *(*int32)(unsafe.Add(a, uint32(fX)))
	if 1073741823 < BX {
		goto eU
	}
	BY = BX + -1
	*(*int32)(unsafe.Add(a, uint32(fX))) = BY
	if BY != 0 {
		goto eU
	}
	m.Env.X_Py_Dealloc(m, fX)
	a = m.M
eU:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
ku:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 0
	ih = oe
	dL = d
	dM = a5
	dN = di
	dO = bt
	dP = am
	dQ = ap
	dR = aj
	dS = f
	dT = aa
	dU = at
	dV = au
	dW = Z
	dX = ac
	dY = ah
	dZ = ai
	d0 = L
	d1 = U
	d2 = I
	d3 = c
	d4 = G
	d5 = g
	d6 = F
	d7 = ar
	d8 = e
	goto fQ
bi:
	BS = 0
	i = of
	j = bt
	k = am
	l = ap
	n = aj
	o = f
	p = aa
	q = at
	r = au
	s = Z
	t = ac
	u = ah
	v = ai
	w = L
	x = U
	y = I
	z = c
	A = G
	B = g
	C = F
	D = e
	O = og
	P = BS
	Q = BS
	goto a
kl:
	Se = m.Env.PyObject_GetAttr(m, c, Bo)
	a = m.M
	bj = Se
	goto km
kq:
	Ss = m.Env.PyObject_GetAttr(m, l0, BJ)
	a = m.M
	a9 = Ss
	goto kr
ks:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = a9
	BN = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < BN {
		BO = a9
		goto kv
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = BN + 1
	St = *(*int32)(unsafe.Add(a, uint32(b)+240))
	BO = St
kv:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = di
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = BO
	Su = m.G1
	Sv = *(*int32)(unsafe.Add(a, uint32(Su)+uint32(_consts[114])))
	BP = 0
	Sw = m.Env.PyObject_VectorcallMethod(m, Sv, b+80, int32(-2147483646), BP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = Sw
	Sx = *(*int32)(unsafe.Add(a, uint32(b)+240))
	Fn5650(m, Sx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = BP
	BQ = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < BQ {
		goto eV
	}
	BR = BQ + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = BR
	if BR != 0 {
		goto eV
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
eV:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	oe = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if oe != 0 {
		goto kt
	}
	of = di
	og = BL
	goto bi
f6:
	S3 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Fn5650(m, S3)
	a = m.M
	oQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = oQ
	Fn5650(m, oL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = oQ
	S4 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	Fn5650(m, S4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = oQ
	S5 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	S6 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	S7 = *(*int32)(unsafe.Add(a, uint32(b)+224))
	Fn6015(m, fg, S5, S6, S7)
	a = m.M
	Fn5650(m, bl)
	a = m.M
	Fn5650(m, e8)
	a = m.M
	Fn5650(m, bm)
	a = m.M
	S8 = m.G1
	S9 = *(*int32)(unsafe.Add(a, uint32(S8)+uint32(_consts[28])))
	ig = Fn5736(m, ag, S9)
	a = m.M
	DV = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < DV {
		goto eW
	}
	DW = DV + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = DW
	if DW != 0 {
		goto eW
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
eW:
	Ta = m.G5
	if ig == 0 {
		aD = d
		aE = a5
		aF = i
		aG = j
		aH = k
		aI = l
		aJ = n
		aK = o
		aL = p
		aM = q
		aN = r
		aO = s
		aP = t
		aQ = u
		aR = v
		aS = w
		aT = x
		aU = y
		aV = z
		aW = A
		aX = B
		aY = C
		aZ = ar
		a0 = Ta
		a1 = D
		goto o
	}
	DX = *(*int32)(unsafe.Add(a, uint32(ig)))
	if 1073741823 < DX {
		ca = d
		cb = a5
		cc = i
		cd = j
		ce = k
		cf = l
		cg = n
		ch = o
		ci = p
		cj = q
		ck = r
		cl = s
		cm = t
		cn = u
		co = v
		cp = w
		cq = x
		cr = y
		cs = z
		ct = A
		cu = B
		cv = C
		cw = ar
		cx = D
		goto r
	}
	DY = DX + -1
	*(*int32)(unsafe.Add(a, uint32(ig))) = DY
	if DY != 0 {
		ca = d
		cb = a5
		cc = i
		cd = j
		ce = k
		cf = l
		cg = n
		ch = o
		ci = p
		cj = q
		ck = r
		cl = s
		cm = t
		cn = u
		co = v
		cp = w
		cq = x
		cr = y
		cs = z
		ct = A
		cu = B
		cv = C
		cw = ar
		cx = D
		goto r
	}
	m.Env.X_Py_Dealloc(m, ig)
	a = m.M
	ca = d
	cb = a5
	cc = i
	cd = j
	ce = k
	cf = l
	cg = n
	ch = o
	ci = p
	cj = q
	ck = r
	cl = s
	cm = t
	cn = u
	co = v
	cp = w
	cq = x
	cr = y
	cs = z
	ct = A
	cu = B
	cv = C
	cw = ar
	cx = D
	goto r
f4:
	SW = m.Env.PyObject_IsTrue(m, bd)
	a = m.M
	oO = SW
	goto f5
f3:
	Ts = *(*int32)(unsafe.Add(a, uint32(b)+240))
	Fn5650(m, Ts)
	a = m.M
	oW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = oW
	Fn5650(m, oR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = oW
	Tt = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Fn5650(m, Tt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = oW
	Fn6015(m, e7, bl, e8, bm)
	a = m.M
	ca = dm
	cb = dn
	cc = do
	cd = dp
	ce = dq
	cf = dr
	cg = ds
	ch = dt
	ci = du
	cj = dv
	ck = dw
	cl = dx
	cm = dy
	cn = dz
	co = dA
	cp = dB
	cq = dC
	cr = dD
	cs = dE
	ct = dF
	cu = dG
	cv = dH
	cw = dI
	cx = dJ
	goto r
f1:
	Tn = m.Env.PyObject_IsTrue(m, be)
	a = m.M
	oU = Tn
	goto f2
f0:
	Tx = m.G1
	Ty = m.Env.Py_EnterRecursiveCall(m, Tx+12782)
	a = m.M
	if Ty != 0 {
		goto eX
	}
	Eq = m.T0[Ep].(func(*base.Module, int32, int32, int32) int32)(m, J, Eo, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if Eq != 0 {
		dK = Eq
		goto bQ
	}
	Tz = m.Env.PyErr_Occurred(m)
	a = m.M
	if Tz != 0 {
		goto eX
	}
	TA = m.G1
	TB = m.G20
	TC = *(*int32)(unsafe.Add(a, uint32(TB)))
	m.Env.PyErr_SetString(m, TC, TA+51519)
	a = m.M
eX:
	dK = 0
	goto bQ
fR:
	TK = m.G1
	TL = m.Env.Py_EnterRecursiveCall(m, TK+12782)
	a = m.M
	if TL != 0 {
		goto eY
	}
	EJ = m.T0[EI].(func(*base.Module, int32, int32, int32) int32)(m, J, EH, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if EJ != 0 {
		d9 = EJ
		goto bI
	}
	TM = m.Env.PyErr_Occurred(m)
	a = m.M
	if TM != 0 {
		goto eY
	}
	TN = m.G1
	TO = m.G20
	TP = *(*int32)(unsafe.Add(a, uint32(TO)))
	m.Env.PyErr_SetString(m, TP, TN+51519)
	a = m.M
eY:
	d9 = 0
	goto bI
fS:
	TU = m.G1
	TV = m.Env.Py_EnterRecursiveCall(m, TU+12782)
	a = m.M
	if TV != 0 {
		goto eZ
	}
	E7 = m.T0[E6].(func(*base.Module, int32, int32, int32) int32)(m, J, iq, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if E7 != 0 {
		a2 = E7
		goto bL
	}
	TW = m.Env.PyErr_Occurred(m)
	a = m.M
	if TW != 0 {
		goto eZ
	}
	TX = m.G1
	TY = m.G20
	TZ = *(*int32)(unsafe.Add(a, uint32(TY)))
	m.Env.PyErr_SetString(m, TZ, TX+51519)
	a = m.M
eZ:
	a2 = 0
	goto bL
fT:
	T5 = m.Env.PyObject_IsTrue(m, a2)
	a = m.M
	o0 = T5
	goto fU
fV:
	ir = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if ir == 0 {
		goto bk
	}
	Ff = *(*int32)(unsafe.Add(a, uint32(ir)))
	if 1073741823 < Ff {
		goto bk
	}
	Fg = Ff + -1
	*(*int32)(unsafe.Add(a, uint32(ir))) = Fg
	if Fg != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, ir)
	a = m.M
bk:
	Fh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = Fh
	if ea == Fh {
		goto bl
	}
	Fi = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < Fi {
		goto bl
	}
	Fj = Fi + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = Fj
	if Fj != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
bl:
	Fk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = Fk
	is = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if is == Fk {
		goto bm
	}
	Fl = *(*int32)(unsafe.Add(a, uint32(is)))
	if 1073741823 < Fl {
		goto bm
	}
	Fm = Fl + -1
	*(*int32)(unsafe.Add(a, uint32(is))) = Fm
	if Fm != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, is)
	a = m.M
bm:
	Fn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = Fn
	Fo = *(*int32)(unsafe.Add(a, uint32(e4)+92))
	it = *(*int32)(unsafe.Add(a, uint32(Fo)))
	*(*int32)(unsafe.Add(a, uint32(Fo))) = e5
	if it == Fn {
		goto bn
	}
	Fp = *(*int32)(unsafe.Add(a, uint32(it)))
	if 1073741823 < Fp {
		goto bn
	}
	Fq = Fp + -1
	*(*int32)(unsafe.Add(a, uint32(it))) = Fq
	if Fq != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, it)
	a = m.M
bn:
	if ax == 0 {
		goto bo
	}
	Fr = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < Fr {
		goto bo
	}
	Fs = Fr + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = Fs
	if Fs != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
bo:
	if aw == 0 {
		cy = aD
		cz = aE
		cA = aF
		cB = aG
		cC = aH
		cD = aI
		cE = aJ
		cF = aK
		cG = aL
		cH = aM
		cI = aN
		cJ = aO
		cK = aP
		cL = aQ
		cM = aR
		cN = aS
		cO = aT
		cP = aU
		cQ = aV
		cR = aW
		cS = aX
		cT = aY
		cU = aZ
		cV = a0
		cW = a1
		goto g
	}
	Ft = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < Ft {
		cy = aD
		cz = aE
		cA = aF
		cB = aG
		cC = aH
		cD = aI
		cE = aJ
		cF = aK
		cG = aL
		cH = aM
		cI = aN
		cJ = aO
		cK = aP
		cL = aQ
		cM = aR
		cN = aS
		cO = aT
		cP = aU
		cQ = aV
		cR = aW
		cS = aX
		cT = aY
		cU = aZ
		cV = a0
		cW = a1
		goto g
	}
	Fu = Ft + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = Fu
	if Fu != 0 {
		cy = aD
		cz = aE
		cA = aF
		cB = aG
		cC = aH
		cD = aI
		cE = aJ
		cF = aK
		cG = aL
		cH = aM
		cI = aN
		cJ = aO
		cK = aP
		cL = aQ
		cM = aR
		cN = aS
		cO = aT
		cP = aU
		cQ = aV
		cR = aW
		cS = aX
		cT = aY
		cU = aZ
		cV = a0
		cW = a1
		goto g
	}
	Fv = aD
	Fw = aE
	Fx = aF
	Fy = aG
	Fz = aH
	FA = aI
	FB = aJ
	FC = aK
	FD = aL
	FE = aM
	FF = aN
	FG = aO
	FH = aP
	FI = aQ
	FJ = aR
	FK = aS
	FL = aT
	FM = aU
	FN = aV
	FO = aW
	FP = aX
	FQ = aY
	FR = aZ
	FS = a0
	FT = aw
	FU = a1
	goto bK
}
func Fn6718(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var Q, rp, b, fT, rq, eg, rr, b4, fU, fV, rs, rt, ru, fW, eh, at int32
	var rv, rw, cU, cV, fX, fY, fZ, f0, b5, bF, f1, f2, f3, d, f4, f5 int32
	var ei, f6, f7, ej, R, rx, f8, ry, f9, rz, rA, S, rB, rC, rD, rE int32
	var ga, gb, gc, gd, ge, gf, gg, b6, rF, ek, aR, rG, gh, el, gi, em int32
	var gj, rH, cW, ab, ac, gk, gl, rI, en, rJ, b7, gm, gn, rK, rL, rM int32
	var eo, au, rN, rO, cX, cY, gp, gq, gr, gs, gt, bG, gu, gv, rP, av int32
	var gw, h, gx, gy, gz, gA, ep, gB, gC, gD, gE, rQ, rR, gF, gG, cZ int32
	var gH, rS, gI, eq, gJ, gK, b8, rT, rU, rV, rW, gL, gM, rX, rY, rZ int32
	var b9, gN, er, gO, ca, gP, B, gQ, gR, es, r0, et, bH, gS, gT, gU int32
	var gV, r1, gW, gX, r2, r3, r4, r5, r6, gY, gZ, g0, g1, g2, g3, g4 int32
	var g5, bI, cb, g6, r7, g7, r8, g8, r9, sa, g9, eu, ha, hb, hc, sb int32
	var hd, cc, sc, he, sd, se, hf, hg, hh, hi, c0, hj, hk, hl, c1, hm int32
	var hn, ho, c2, hp, hq, hr, c3, hs, ht, hu, hv, sf, aS, aw, sg, hw int32
	var sh, si, sj, sk, sl, ev, hx, ew, hy, sm, hz, ex, hA, sn, so, c4 int32
	var hB, ad, hC, hD, sp, ey, sq, cd, hE, hF, sr, ss, st, hG, aj, su int32
	var hH, sv, hI, sw, sx, ak, hJ, hK, hL, hM, sy, sz, ce, cf, hN, hO int32
	var ez, eA, hP, hQ, ax, aT, c5, c6, hR, sA, hS, hT, hU, hV, j, hW int32
	var hX, sB, eB, sC, cg, hY, hZ, sD, sE, sF, h0, T, sG, h1, sH, h2 int32
	var sI, sJ, bJ, eC, eD, h3, h4, sK, sL, h5, sM, h6, sN, sO, t, eE int32
	var sP, h7, h8, sQ, sR, sS, sT, sU, sV, sW, sX, sY, sZ, s0, c7, s1 int32
	var c8, eF, h9, ae, s2, ia, s3, ib, ic, id, ie, c9, ig, ih, ii, ij int32
	var ik, ay, s4, s5, ch, ci, il, im, eG, eH, in, io, az, aU, da, db int32
	var ip, s6, iq, ir, is, it, iu, iv, dc, iw, ix, s7, s8, s9, ta, iy int32
	var iz, iA, eI, iB, iC, dd, iD, iE, iF, de, iG, iH, iI, df, iJ, iK int32
	var iL, dg, iM, iN, iO, iP, iQ, iR, iS, iT, dh, di, eJ, iU, iV, iW int32
	var iX, iY, iZ, i0, i1, aV, aW, dj, cj, aX, aY, ck, aZ, i2, i3, i4 int32
	var i5, i6, i7, i8, i9, dk, ja, jb, jc, al, tb, eK, tc, jd, je, eL int32
	var jf, cl, jg, eM, jh, eN, bK, bL, ji, jj, jk, dl, jl, jm, jn, jo int32
	var jp, jq, bM, dm, dn, td, te, do, jr, js, jt, ju, jv, jw, bN, C int32
	var tf, tg, th, ti, jx, jy, jz, tj, jA, tk, jB, tl, tm, U, jC, tn int32
	var to, tp, tq, jD, jE, jF, jG, jH, jI, jJ, jK, jL, jM, jN, tr, ts int32
	var tt, jO, tu, jP, tv, tw, V, eO, tx, ty, tz, tA, jQ, jR, jS, jT int32
	var jU, jV, tB, tC, eP, e, jW, jX, tD, eQ, tE, cm, jY, jZ, tF, tG int32
	var tH, j0, eR, aA, tI, tJ, dp, dq, j1, j2, j3, j4, cn, bO, j5, j6 int32
	var j7, c, j8, j9, ka, kb, kc, dr, eS, aB, tK, eT, a0, tL, kd, eU int32
	var ke, eV, kf, tM, x, y, a1, kg, tN, tO, aC, kh, ki, kj, kk, kl int32
	var km, kn, ko, kp, kq, tP, kr, tQ, ks, tR, ds, kt, ku, aD, eW, kv int32
	var bP, kw, bQ, kx, f, am, ky, tS, eX, tT, co, kz, kA, tU, tV, tW int32
	var eY, tX, a2, kB, tY, aE, kC, tZ, t0, z, kD, kE, kF, kG, kH, kI int32
	var a3, a4, t1, eZ, a5, t2, kJ, e0, kK, e1, kL, t3, a6, a7, a8, kM int32
	var t4, t5, D, kN, kO, kP, kQ, kR, kS, kT, kU, kV, kW, kX, aF, e2 int32
	var a9, cp, kY, bR, kZ, bS, k0, cq, dt, t6, t7, bT, k1, k2, k3, du int32
	var e3, k4, t8, aG, t9, ua, cr, cs, k5, k6, e4, e5, k7, k8, dv, ba int32
	var ct, dw, cu, k9, la, lb, lc, ub, ld, uc, e6, le, lf, e7, lg, lh int32
	var e8, li, lj, ud, lk, ue, ll, uf, lm, ug, uh, an, ln, ui, lo, uj int32
	var lp, uk, ul, aH, lq, lr, ls, e9, um, lt, un, uo, up, fa, uq, ur int32
	var bb, lu, lv, cv, us, ut, bc, bd, uu, fb, lw, lx, ly, cw, lz, lA int32
	var uv, lB, uw, lC, ux, uy, be, uz, lD, lE, lF, lG, lH, uA, lI, uB int32
	var lJ, uC, uD, lK, lL, lM, lN, dx, uE, uF, ao, lO, uG, uH, bU, cx int32
	var lP, lQ, fc, fd, lR, lS, cy, bf, dy, dz, lT, cz, lU, lV, fe, lW int32
	var lX, lY, uI, lZ, uJ, l7, uK, uL, l8, l9, cA, uM, uN, ap, ff, uO int32
	var uP, uQ, ma, uR, mb, mc, md, me, uS, mf, uT, mg, uU, uV, E, cB int32
	var aI, uW, mh, uX, mi, uY, uZ, af, u0, mj, mk, fg, ml, mm, mn, mo int32
	var mp, mq, mr, ms, mt, mu, mv, mw, fh, u1, mx, bg, u2, my, u3, u4 int32
	var aJ, dA, u5, u6, u7, mz, u8, mA, mB, mC, u9, va, aK, mD, vb, vc int32
	var dB, dC, mE, mF, mG, mH, fi, cC, mI, mJ, vd, bh, mK, mL, mM, mN int32
	var mO, mP, mQ, mR, mS, mT, mU, mV, mW, mX, mY, mZ, cD, m0, m1, m2 int32
	var m3, fj, ve, m4, cE, vf, m5, vg, vh, m6, m7, m8, m9, dD, dE, vi int32
	var vj, aq, vk, na, nb, nc, vl, vm, aL, nd, vn, vo, dF, fk, ne, nf int32
	var ng, nh, ni, fl, bV, nj, vp, bi, nk, bj, nl, nm, nn, no, np, nq int32
	var nr, ns, nt, nu, vq, nv, vr, nw, vs, vt, nx, ny, nz, nA, fm, vu int32
	var vv, i, bk, fn, vw, vx, A, cF, vy, vz, ag, dG, vA, nB, vB, nC int32
	var vC, vD, bl, vE, nD, vF, nE, vG, vH, bm, vI, nF, vJ, nG, vK, vL int32
	var aM, vM, nH, vN, nI, vO, vP, bn, vQ, vR, dH, fo, nJ, nK, nL, nM int32
	var fp, bW, nN, nO, vS, bo, nP, cG, nQ, nR, nS, nT, nU, nV, nW, nX int32
	var nY, nZ, n0, n1, n2, n3, dI, bp, bq, br, bs, bt, bu, n4, vT, vU int32
	var cH, cI, n5, n6, fq, fr, n7, n8, cJ, bv, dJ, dK, vV, vW, bw, n9 int32
	var oa, ob, oc, vX, od, vY, oe, vZ, v0, of, og, oh, oi, oj, v1, ok int32
	var v2, ol, v3, v4, v5, v6, om, on, v7, v8, v9, wa, oo, op, oq, or int32
	var fs, wb, wc, cK, os, ot, wd, ou, we, wf, ov, dL, bx, by, bz, u int32
	var v, dM, dN, dO, ow, ox, oy, oz, oA, oB, oC, oD, oE, oF, oG, oH int32
	var oI, oJ, oK, oL, g, wg, wh, wi, wj, oM, wk, oN, ft, oO, fu, fv int32
	var oP, oQ, fw, oR, wl, cL, oS, fx, fy, oT, wm, oU, fz, bX, wn, wo int32
	var wp, dP, fA, oV, fB, oW, wq, oX, fC, oY, wr, oZ, cM, fD, ws, dQ int32
	var o0, o1, o2, wt, wu, dR, o3, o4, o5, o6, o7, o8, fE, o9, k, pa int32
	var wv, ww, wx, wy, pb, pc, pd, wz, wA, wB, dS, pe, wC, fF, wD, cN int32
	var pf, pg, wE, wF, wG, ph, F, wH, pi, wI, pj, wJ, wK, bY, fG, dT int32
	var pk, pl, wL, wM, pm, wN, pn, wO, wP, w, fH, wQ, po, pp, wR, wS int32
	var wT, wU, wV, wW, wX, wY, wZ, w0, w1, dU, w2, dV, fI, pq, ah, w3 int32
	var pr, w4, ps, pt, pu, dW, pv, pw, px, py, pz, aN, w5, w6, cO, cP int32
	var pA, pB, fJ, fK, pC, pD, bA, dX, aO, dY, pE, w7, pF, pG, pH, pI int32
	var pJ, pK, dZ, pL, pM, w8, pN, w9, fL, pO, pP, fM, pQ, pR, fN, pS int32
	var pT, pU, pV, pW, d0, pX, pY, pZ, p0, p1, d1, xa, p2, xb, p3, xc int32
	var xd, d2, d3, p4, bB, bC, d4, bD, cQ, bE, p5, p6, p7, p8, p9, qa int32
	var d5, qb, qc, qd, ar, xe, fO, xf, qe, qf, fP, qg, cR, qh, fQ, qi int32
	var fR, bZ, b0, qj, qk, ql, d6, qm, qn, qo, qp, qq, qr, b1, d7, d8 int32
	var xg, xh, d9, qs, qt, qu, qv, qw, qx, cS, qy, qz, fS, qA, ea, qB int32
	var qC, qD, qE, qF, qG, qH, aP, qI, qJ, b2, b3, qK, eb, qL, qM, qN int32
	var qO, cT, qP, qQ, G, H, I, as, qR, ai, l, n, o, J, p, K int32
	var L, N, O, P, q, r, s, ec, qS, qT, ed, qU, qV, ee, qW, qX int32
	var ef, qY, qZ, q0, q1, q2, q3, q4, q5, q6, q7, q8, q9, ra, rb, rc int32
	var rd, re, W, aQ, X, Y, Z, aa, rf, rg, rh, ri, rj, rk, rl, rm int32
	var rn, ro int32
	_, _, _, _, _, _, _ = rW, rZ, r4, te, up, wu, xh
	Q = 0
	rp = m.G0
	b = rp - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = Q
	fT = m.G1
	rq = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[115])))
	eg = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[116])))
	rr = *(*int32)(unsafe.Add(a, uint32(eg)+12))
	b4 = m.Env.X_PyDict_GetItem_KnownHash(m, rq, eg, rr)
	a = m.M
	if b4 == Q {
		goto da
	}
	fU = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < fU {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = fU + 1
db:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b4
	at = b4
dc:
	rv = *(*int32)(unsafe.Add(a, uint32(at)+4))
	rw = m.G12
	if rv == rw {
		goto dd
	}
	b5 = at
	bF = 0
	f1 = b + 68
	f2 = -2147483647
de:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bF
	f3 = 0
	d = Fn6537(m, b5, f1, f2, f3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d
	if bF == f3 {
		goto r
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < f4 {
		goto r
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = f5
	if f5 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
r:
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ei
	f6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < f6 {
		goto a9
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = f7
	if f7 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	if d != 0 {
		goto df
	}
	ej = ei
ba:
	R = 0
	l = R
	n = R
	o = R
	J = R
	p = ej
	K = R
	L = R
	N = R
	O = R
	P = 593
	q = R
	r = R
	s = R
d:
	ec = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if ec == 0 {
		goto s
	}
	qS = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < qS {
		goto s
	}
	qT = qS + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = qT
	if qT != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
s:
	ed = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if ed == 0 {
		goto t
	}
	qU = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < qU {
		goto t
	}
	qV = qU + -1
	*(*int32)(unsafe.Add(a, uint32(ed))) = qV
	if qV != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ed)
	a = m.M
t:
	ee = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if ee == 0 {
		goto u
	}
	qW = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < qW {
		goto u
	}
	qX = qW + -1
	*(*int32)(unsafe.Add(a, uint32(ee))) = qX
	if qX != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
u:
	ef = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if ef == 0 {
		goto v
	}
	qY = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < qY {
		goto v
	}
	qZ = qY + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = qZ
	if qZ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
v:
	if o == 0 {
		goto w
	}
	q0 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < q0 {
		goto w
	}
	q1 = q0 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = q1
	if q1 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
w:
	if s == 0 {
		goto x
	}
	q2 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < q2 {
		goto x
	}
	q3 = q2 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = q3
	if q3 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
x:
	if l == 0 {
		goto y
	}
	q4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < q4 {
		goto y
	}
	q5 = q4 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = q5
	if q5 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
y:
	if n == 0 {
		goto z
	}
	q6 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < q6 {
		goto z
	}
	q7 = q6 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = q7
	if q7 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
z:
	if r == 0 {
		goto A
	}
	q8 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < q8 {
		goto A
	}
	q9 = q8 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = q9
	if q9 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
A:
	if q == 0 {
		goto B
	}
	ra = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ra {
		goto B
	}
	rb = ra + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = rb
	if rb != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
B:
	if p == 0 {
		goto C
	}
	rc = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < rc {
		goto C
	}
	rd = rc + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = rd
	if rd != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
C:
	re = m.G1
	Fn6546(m, re+16740, P, re+2985)
	a = m.M
	W = J
	aQ = 0
	X = K
	Y = L
	Z = N
	aa = O
e:
	if Y == 0 {
		goto D
	}
	rf = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < rf {
		goto D
	}
	rg = rf + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = rg
	if rg != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
D:
	if Z == 0 {
		goto E
	}
	rh = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < rh {
		goto E
	}
	ri = rh + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ri
	if ri != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
E:
	if X == 0 {
		goto F
	}
	rj = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < rj {
		goto F
	}
	rk = rj + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = rk
	if rk != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
F:
	if W == 0 {
		goto G
	}
	rl = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < rl {
		goto G
	}
	rm = rl + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = rm
	if rm != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
G:
	if aa == 0 {
		goto H
	}
	rn = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < rn {
		goto H
	}
	ro = rn + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ro
	if ro != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
H:
	m.G0 = b + 176
	return aQ
df:
	rx = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(rx)+uint32(_consts[117])))
	ry = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f9 = *(*int32)(unsafe.Add(a, uint32(ry)+72))
	if f9 == 0 {
		goto dg
	}
	rz = m.T0[f9].(func(*base.Module, int32, int32) int32)(m, l0, f8)
	a = m.M
	S = rz
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = S
	if S == 0 {
		qR = ei
		goto bb
	}
	rB = m.G18
	if S == rB {
		goto bc
	}
	rC = m.G17
	if S == rC {
		goto bc
	}
	rD = m.G5
	if S != rD {
		goto di
	}
bc:
	rE = m.G18
	gc = base.B2i32(S == rE)
dj:
	gd = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gd {
		goto bd
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ge
	if ge != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
bd:
	gf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = gf
	if gc != 0 {
		e = gf
		goto I
	}
	gg = b + 68
	b6 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	rF = *(*int32)(unsafe.Add(a, uint32(b6)+92))
	ek = rF
dk:
	aR = *(*int32)(unsafe.Add(a, uint32(ek)))
	if aR == 0 {
		goto dl
	}
	rG = m.G5
	if aR != rG {
		goto dm
	}
dl:
	gh = *(*int32)(unsafe.Add(a, uint32(ek)+4))
	if gh != 0 {
		ek = gh
		goto dk
	}
	el = 0
	cW = el
	ab = el
	ac = el
dn:
	gk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gk
	gl = m.G1
	rI = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[115])))
	en = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[118])))
	rJ = *(*int32)(unsafe.Add(a, uint32(en)+12))
	b7 = m.Env.X_PyDict_GetItem_KnownHash(m, rI, en, rJ)
	a = m.M
	if b7 == gk {
		goto do
	}
	gm = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < gm {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = gm + 1
dp:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = b7
	au = b7
dq:
	rN = *(*int32)(unsafe.Add(a, uint32(au)+4))
	rO = m.G12
	if rN == rO {
		goto dr
	}
	gt = au
	bG = 0
	gu = b + 64 | 4
	gv = -2147483647
ds:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bG
	rP = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(rP)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = av
	if av == 0 {
		goto a
	}
	gw = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < gw {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = gw + 1
dt:
	h = m.Env.PyObject_Vectorcall(m, gt, gu, gv, av)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = h
	if bG == 0 {
		goto J
	}
	gx = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < gx {
		goto J
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = gy
	if gy != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	gz = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < gz {
		goto be
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = gA
	if gA != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
be:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	ep = *(*int32)(unsafe.Add(a, uint32(b)+168))
	gB = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < gB {
		goto bf
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(ep))) = gC
	if gC != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
bf:
	gD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gD
	if h == gD {
		goto a
	}
	gE = *(*int32)(unsafe.Add(a, uint32(h)+4))
	rQ = m.G13
	if gE == rQ {
		goto du
	}
	rR = m.G14
	if gE != rR {
		goto dv
	}
	gF = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if gF != 2 {
		b8 = gF
		goto bg
	}
	gG = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cZ = *(*int32)(unsafe.Add(a, uint32(gG)))
	gH = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < gH {
		gI = gG
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = gH + 1
	rS = *(*int32)(unsafe.Add(a, uint32(h)+12))
	gI = rS
dw:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cZ
	eq = *(*int32)(unsafe.Add(a, uint32(gI)+4))
	gJ = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < gJ {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(eq))) = gJ + 1
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eq
	ca = cZ
bh:
	gP = *(*int32)(unsafe.Add(a, uint32(h)))
	if gP <= 1073741823 {
		goto dy
	}
	bI = ca
	cb = b + 172
k:
	g6 = 0
	*(*int32)(unsafe.Add(a, uint32(cb))) = g6
	r7 = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(r7)+uint32(_consts[120])))
	r8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g8 = *(*int32)(unsafe.Add(a, uint32(r8)+76))
	if g8 == g6 {
		goto dz
	}
	r9 = m.T0[g8].(func(*base.Module, int32, int32, int32) int32)(m, l0, g7, bI)
	a = m.M
	g9 = r9
dA:
	if g9 < 0 {
		goto a
	}
	eu = *(*int32)(unsafe.Add(a, uint32(b)+168))
	ha = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < ha {
		goto bi
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(eu))) = hb
	if hb != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, eu)
	a = m.M
bi:
	hc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = hc
	sb = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(sb)+uint32(_consts[121])))
	cc = *(*int32)(unsafe.Add(a, uint32(b)+160))
	sc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	he = *(*int32)(unsafe.Add(a, uint32(sc)+76))
	if he == hc {
		goto dB
	}
	sd = m.T0[he].(func(*base.Module, int32, int32, int32) int32)(m, l0, hd, cc)
	a = m.M
	hf = sd
dC:
	if hf < 0 {
		goto a
	}
	hg = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < hg {
		goto bj
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = hh
	if hh != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
bj:
	hi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = hi
	Fn6522(m, ab)
	a = m.M
	Fn6522(m, cW)
	a = m.M
	Fn6522(m, ac)
	a = m.M
	C = hi
l:
	tf = m.G18
	if l3 == tf {
		goto bk
	}
	tg = m.G17
	if l3 == tg {
		goto bk
	}
	th = m.G5
	if l3 != th {
		goto dD
	}
bk:
	ti = m.G18
	jz = base.B2i32(l3 == ti)
dE:
	if jz != 0 {
		goto bl
	}
	tj = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(tj)+uint32(_consts[117])))
	tk = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jB = *(*int32)(unsafe.Add(a, uint32(tk)+72))
	if jB == 0 {
		goto dF
	}
	tl = m.T0[jB].(func(*base.Module, int32, int32) int32)(m, l0, jA)
	a = m.M
	U = tl
dG:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = U
	jC = 615
	if U == 0 {
		qI = jC
		goto bm
	}
	tn = m.G18
	if U == tn {
		goto bn
	}
	to = m.G17
	if U == to {
		goto bn
	}
	tp = m.G5
	if U != tp {
		goto dH
	}
bn:
	tq = m.G18
	jF = base.B2i32(U == tq)
dI:
	jG = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < jG {
		goto bo
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = jH
	if jH != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bo:
	jI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = jI
	if jF != 0 {
		goto bl
	}
	jJ = m.G17
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	if 1073741823 < jK {
		jM = jJ
		goto dJ
	}
	jL = m.G17
	*(*int32)(unsafe.Add(a, uint32(jL))) = jK + 1
	jM = jL
dJ:
	jN = 0
	W = jN
	aQ = jM
	X = jN
	Y = d
	Z = C
	aa = jI
	goto e
da:
	fV = m.Env.PyErr_Occurred(m)
	a = m.M
	if fV == 0 {
		goto bp
	}
	rs = m.G22
	rt = *(*int32)(unsafe.Add(a, uint32(rs)))
	ru = m.Env.PyErr_GivenExceptionMatches(m, fV, rt)
	a = m.M
	if ru != 0 {
		goto dK
	}
	fW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fW
	ej = fW
	goto ba
bp:
	eh = Fn6549(m, eg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eh
	if eh != 0 {
		at = eh
		goto dc
	}
	ej = 0
	goto ba
dK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bp
dd:
	cU = *(*int32)(unsafe.Add(a, uint32(at)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(at)+8))
	fX = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < fX {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = fX + 1
dL:
	fY = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < fY {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = fY + 1
dM:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cV
	fZ = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fZ {
		goto bq
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = f0
	if f0 != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
bq:
	b5 = cV
	bF = cU
	f1 = b + 64
	f2 = 2
	goto de
dg:
	rA = m.Env.PyObject_GetAttr(m, l0, f8)
	a = m.M
	S = rA
	goto dh
bb:
	ai = 0
	l = ai
	n = ai
	o = ai
	J = ai
	p = qR
	K = ai
	L = d
	N = ai
	O = ai
	P = 595
	q = ai
	r = ai
	s = ai
	goto d
di:
	ga = 0
	gb = m.Env.PyObject_IsTrue(m, S)
	a = m.M
	if gb < ga {
		qR = ga
		goto bb
	}
	gc = gb
	goto dj
c:
	as = 0
	l = as
	n = as
	o = as
	J = as
	p = G
	K = as
	L = d
	N = H
	O = as
	P = I
	q = as
	r = as
	s = as
	goto d
K:
	qK = *(*int32)(unsafe.Add(a, uint32(b6)+92))
	eb = *(*int32)(unsafe.Add(a, uint32(qK)))
	*(*int32)(unsafe.Add(a, uint32(qK))) = cW
	if eb == 0 {
		goto L
	}
	qL = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < qL {
		goto L
	}
	qM = qL + -1
	*(*int32)(unsafe.Add(a, uint32(eb))) = qM
	if qM != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, eb)
	a = m.M
L:
	if ab == 0 {
		goto M
	}
	qN = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < qN {
		goto M
	}
	qO = qN + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = qO
	if qO != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
M:
	cT = 0
	if ac == cT {
		G = cT
		H = b2
		I = b3
		goto c
	}
	qP = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < qP {
		G = cT
		H = b2
		I = b3
		goto c
	}
	qQ = qP + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = qQ
	if qQ != 0 {
		G = cT
		H = b2
		I = b3
		goto c
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	G = cT
	H = b2
	I = b3
	goto c
N:
	qJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = qJ
	b2 = qJ
	b3 = 603
	goto K
bm:
	G = 0
	H = C
	I = qI
	goto c
I:
	jW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = jW
	jX = m.G1
	tD = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[115])))
	eQ = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[122])))
	tE = *(*int32)(unsafe.Add(a, uint32(eQ)+12))
	cm = m.Env.X_PyDict_GetItem_KnownHash(m, tD, eQ, tE)
	a = m.M
	if cm == jW {
		goto dN
	}
	jY = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < jY {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = jY + 1
dO:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cm
	aA = cm
dP:
	tI = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	tJ = m.G12
	if tI == tJ {
		goto dQ
	}
	cn = aA
	bO = 0
	j5 = b + 64 | 4
	j6 = -2147483645
dR:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bO
	j7 = 0
	c = Fn6537(m, cn, j5, j6, j7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c
	if bO == j7 {
		goto O
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < j8 {
		goto O
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = j9
	if j9 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
O:
	ka = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ka
	kb = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < kb {
		goto br
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = kc
	if kc != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
br:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	if c != 0 {
		goto dS
	}
	G = ka
	H = e
	I = 621
	goto c
dm:
	gi = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < gi {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = gi + 1
dT:
	em = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	gj = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < gj {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(em))) = gj + 1
dU:
	rH = m.Env.PyException_GetTraceback(m, aR)
	a = m.M
	cW = aR
	ab = em
	ac = rH
	goto dn
a:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if c0 == 0 {
		goto P
	}
	hj = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < hj {
		goto P
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = hk
	if hk != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
P:
	hl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = hl
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if c1 == hl {
		goto Q
	}
	hm = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < hm {
		goto Q
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = hn
	if hn != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
Q:
	ho = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ho
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if c2 == ho {
		goto R
	}
	hp = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < hp {
		goto R
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = hq
	if hq != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
R:
	hr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = hr
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if c3 == hr {
		goto S
	}
	hs = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < hs {
		goto S
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = ht
	if ht != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
S:
	hu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = hu
	hv = *(*int32)(unsafe.Add(a, uint32(b6)+88))
	sf = m.G11
	if hv == hu {
		goto N
	}
	aS = *(*int32)(unsafe.Add(a, uint32(hv)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(sf)))
	if aS == aw {
		goto T
	}
	sg = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	hw = *(*int32)(unsafe.Add(a, uint32(sg)+84))
	if hw&67108864 == 0 {
		goto dV
	}
	sh = Fn6714(m, aS, aw)
	a = m.M
	c4 = sh
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c4
	if c4 != 0 {
		goto bt
	}
	b2 = 0
	b3 = 603
	goto K
do:
	gn = m.Env.PyErr_Occurred(m)
	a = m.M
	if gn == 0 {
		goto bu
	}
	rK = m.G22
	rL = *(*int32)(unsafe.Add(a, uint32(rK)))
	rM = m.Env.PyErr_GivenExceptionMatches(m, gn, rL)
	a = m.M
	if rM != 0 {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	goto a
bu:
	eo = Fn6549(m, en)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eo
	if eo == 0 {
		goto a
	}
	au = eo
	goto dq
dW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bu
dr:
	cX = *(*int32)(unsafe.Add(a, uint32(au)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(au)+8))
	gp = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < gp {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = gp + 1
dX:
	gq = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < gq {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = gq + 1
dY:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cY
	gr = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < gr {
		goto bv
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = gs
	if gs != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
bv:
	gt = cY
	bG = cX
	gu = b + 64
	gv = 2
	goto ds
bw:
	m.Env.X_Py_Dealloc(m, g3)
	a = m.M
	bI = g4
	cb = g5
	goto k
dy:
	g1 = gP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = g1
	g2 = b + 172
	if g1 != 0 {
		bI = ca
		cb = g2
		goto k
	}
	g3 = h
	g4 = ca
	g5 = g2
	goto bw
dv:
	B = m.Env.PyObject_GetIter(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = B
	if B == 0 {
		goto a
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gQ {
		goto bx
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gR
	if gR != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
bx:
	es = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = es
	r0 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	et = *(*int32)(unsafe.Add(a, uint32(r0)+112))
	bH = m.T0[et].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bH
	if bH == es {
		gT = es
		goto dZ
	}
	gS = m.T0[et].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = gS
	if gS != 0 {
		goto d0
	}
	gT = 1
dZ:
	gU = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gU {
		goto by
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gV
	if gV != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
by:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	r1 = Fn6668(m)
	a = m.M
	if r1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gT
	gW = m.G1
	if bH != 0 {
		goto d1
	}
	gX = 27635
d2:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gW + gX
	r2 = m.G9
	r3 = *(*int32)(unsafe.Add(a, uint32(r2)))
	r4 = m.Env.PyErr_Format(m, r3, gW+53039, b+48)
	a = m.M
	goto a
d3:
	b9 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = b9
	gN = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < gN {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = gN + 1
d4:
	er = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = er
	gO = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < gO {
		ca = b9
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(er))) = gO + 1
	ca = b9
	goto bh
bg:
	if b8 < 3 {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	rT = m.G1
	rU = m.G9
	rV = *(*int32)(unsafe.Add(a, uint32(rU)))
	rW = m.Env.PyErr_Format(m, rV, rT+124945, b+16)
	a = m.M
	goto a
du:
	gK = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if gK == 2 {
		goto d3
	}
	b8 = gK
	goto bg
d5:
	if b8 < 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b8
	gL = m.G1
	if b8 == 1 {
		goto d6
	}
	gM = 27635
d7:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gL + gM
	rX = m.G9
	rY = *(*int32)(unsafe.Add(a, uint32(rX)))
	rZ = m.Env.PyErr_Format(m, rY, gL+53039, b+32)
	a = m.M
	goto a
d6:
	gM = 125320
	goto d7
d0:
	r5 = m.T0[et].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	r6 = Fn6658(m, r5, 2)
	a = m.M
	if r6 < 0 {
		goto a
	}
	gY = *(*int32)(unsafe.Add(a, uint32(B)))
	if gY <= 1073741823 {
		goto d8
	}
	bI = bH
	cb = b + 164
	goto k
d1:
	gX = 125320
	goto d2
d8:
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gZ
	g0 = b + 164
	if gZ == 0 {
		g3 = B
		g4 = bH
		g5 = g0
		goto bw
	}
	bI = bH
	cb = g0
	goto k
dz:
	sa = m.Env.PyObject_SetAttr(m, l0, g7, bI)
	a = m.M
	g9 = sa
	goto dA
dB:
	se = m.Env.PyObject_SetAttr(m, l0, hd, cc)
	a = m.M
	hf = se
	goto dC
bt:
	hB = m.G1
	Fn6546(m, hB+16740, 603, hB+2985)
	a = m.M
	Fn6679(m, b6, b+172, b+160, b+168)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(b)+160))
	hC = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < hC {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = hC + 1
d9:
	hD = m.G1
	sp = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[115])))
	ey = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[123])))
	sq = *(*int32)(unsafe.Add(a, uint32(ey)+12))
	cd = m.Env.X_PyDict_GetItem_KnownHash(m, sp, ey, sq)
	a = m.M
	if cd == 0 {
		goto ea
	}
	hE = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < hE {
		aj = cd
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = hE + 1
	aj = cd
bz:
	su = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(su)+uint32(_consts[124])))
	sv = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	hI = *(*int32)(unsafe.Add(a, uint32(sv)+72))
	if hI == 0 {
		goto eb
	}
	sw = m.T0[hI].(func(*base.Module, int32, int32) int32)(m, aj, hH)
	a = m.M
	ak = sw
ec:
	hJ = 610
	if ak != 0 {
		goto ed
	}
	hK = 0
	iX = aj
	iY = hJ
	iZ = hK
	i0 = hK
ee:
	i1 = 0
	aV = iX
	aW = i1
	dj = i1
	cj = iY
	aX = iZ
	aY = i0
U:
	ck = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aZ
	if aW == aZ {
		goto V
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < i2 {
		goto V
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = i3
	if i3 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
V:
	if aV == 0 {
		goto W
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < i4 {
		goto W
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = i5
	if i5 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
W:
	if aY == 0 {
		goto X
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < i6 {
		goto X
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = i7
	if i7 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
X:
	if aX == 0 {
		goto Y
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < i8 {
		goto Y
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = i9
	if i9 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
Y:
	dk = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if dk == 0 {
		goto Z
	}
	ja = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < ja {
		goto Z
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = jb
	if jb != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
Z:
	jc = *(*int32)(unsafe.Add(a, uint32(ck)+92))
	al = *(*int32)(unsafe.Add(a, uint32(jc)))
	tb = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(jc))) = tb
	eK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eK
	if al == eK {
		goto ef
	}
	tc = m.G5
	if al != tc {
		goto eg
	}
ef:
	if al == 0 {
		goto aa
	}
	jd = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < jd {
		goto aa
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = je
	if je != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aa:
	jh = 0
	eN = eK
	bK = jh
	bL = jh
eh:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eN
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bL
	Fn6679(m, ck, b+136, b+132, b+128)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cj
	ji = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ji {
		goto bA
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = jj
	if jj != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
bA:
	jk = *(*int32)(unsafe.Add(a, uint32(ck)+92))
	dl = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(jk))) = eN
	if dl == 0 {
		goto ab
	}
	jl = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < jl {
		goto ab
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = jm
	if jm != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
ab:
	if bK == 0 {
		goto ac
	}
	jn = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < jn {
		goto ac
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = jo
	if jo != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
ac:
	if bL == 0 {
		goto ad
	}
	jp = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < jp {
		goto ad
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = jq
	if jq != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
ad:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+128))
	dm = *(*int32)(unsafe.Add(a, uint32(b)+136))
	dn = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if dn == 0 {
		goto bB
	}
	td = *(*int32)(unsafe.Add(a, uint32(dn)+20))
	if td == bM {
		goto bB
	}
	te = m.Env.PyException_SetTraceback(m, dn, bM)
	a = m.M
bB:
	do = *(*int32)(unsafe.Add(a, uint32(ck)+88))
	*(*int32)(unsafe.Add(a, uint32(ck)+88)) = dn
	if do == 0 {
		goto ae
	}
	jr = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < jr {
		goto ae
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = js
	if js != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
ae:
	if dm == 0 {
		goto af
	}
	jt = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < jt {
		goto af
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = ju
	if ju != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
af:
	if bM == 0 {
		goto ag
	}
	jv = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < jv {
		goto ag
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = jw
	if jw != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
ag:
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bN
	b2 = dj
	b3 = cj
	goto K
T:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 1
	goto bt
dV:
	si = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	sj = *(*int32)(unsafe.Add(a, uint32(si)+84))
	if -1 < sj {
		goto m
	}
	if -1 < hw {
		goto m
	}
	sk = *(*int32)(unsafe.Add(a, uint32(aS)+84))
	if sk&1073741824 == 0 {
		goto m
	}
	sl = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+87)))
	if sl&64 == 0 {
		goto m
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aS)+172))
	if ev == 0 {
		goto ei
	}
	hx = *(*int32)(unsafe.Add(a, uint32(ev)+8))
	if hx < 1 {
		goto N
	}
	ew = ev + 16
	hy = hx
ej:
	sm = *(*int32)(unsafe.Add(a, uint32(ew)))
	if sm == aw {
		goto T
	}
	hz = hy + -1
	if hz == 0 {
		goto N
	}
	ew = ew + 4
	hy = hz
	goto ej
ek:
	so = m.G24
	c4 = base.B2i32(aw == so)
	goto bs
m:
	sn = m.Env.PyErr_GivenExceptionMatches(m, aS, aw)
	a = m.M
	c4 = sn
	goto bs
ei:
	ex = aS
el:
	if ex == 0 {
		goto ek
	}
	hA = *(*int32)(unsafe.Add(a, uint32(ex)+128))
	if hA == aw {
		goto T
	}
	ex = hA
	goto el
bC:
	iW = 0
	iX = iW
	iY = iU
	iZ = iV
	i0 = iW
	goto ee
bD:
	iU = 610
	iV = 0
	goto bC
ea:
	hF = m.Env.PyErr_Occurred(m)
	a = m.M
	if hF == 0 {
		goto em
	}
	sr = m.G22
	ss = *(*int32)(unsafe.Add(a, uint32(sr)))
	st = m.Env.PyErr_GivenExceptionMatches(m, hF, ss)
	a = m.M
	if st == 0 {
		goto bD
	}
	m.Env.PyErr_Clear(m)
	a = m.M
em:
	hG = Fn6549(m, ey)
	a = m.M
	if hG == 0 {
		goto bD
	}
	aj = hG
	goto bz
eb:
	sx = m.Env.PyObject_GetAttr(m, aj, hH)
	a = m.M
	ak = sx
	goto ec
ed:
	hL = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hL {
		goto bE
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = hM
	if hM != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bE:
	sy = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	sz = m.G12
	if sy == sz {
		goto en
	}
	ax = 0
	aT = ak
	c5 = -2147483647
	c6 = gg
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ax
	hR = 0
	sA = Fn6537(m, aT, c6, c5, hR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = sA
	if ax == hR {
		goto ai
	}
	hS = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hS {
		goto ai
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = hT
	if hT != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
ai:
	hU = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < hU {
		goto bF
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = hV
	if hV != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
bF:
	j = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if j != 0 {
		goto eo
	}
	iU = hJ
	iV = 0
	goto bC
en:
	ce = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	hN = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < hN {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = hN + 1
ep:
	hO = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < hO {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = hO + 1
eq:
	ez = 2
	eA = b + 64
	hP = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hP {
		ax = cf
		aT = ce
		c5 = ez
		c6 = eA
		goto ah
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hQ
	if hQ != 0 {
		ax = cf
		aT = ce
		c5 = ez
		c6 = eA
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	ax = cf
	aT = ce
	c5 = ez
	c6 = eA
	goto ah
eo:
	hW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = hW
	hX = m.G1
	sB = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[115])))
	eB = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[125])))
	sC = *(*int32)(unsafe.Add(a, uint32(eB)+12))
	cg = m.Env.X_PyDict_GetItem_KnownHash(m, sB, eB, sC)
	a = m.M
	if cg == hW {
		goto er
	}
	hY = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < hY {
		T = cg
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = hY + 1
	T = cg
bG:
	sG = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(sG)+uint32(_consts[126])))
	sH = *(*int32)(unsafe.Add(a, uint32(j)+4))
	h2 = *(*int32)(unsafe.Add(a, uint32(sH)+72))
	if h2 == 0 {
		goto es
	}
	sI = m.T0[h2].(func(*base.Module, int32, int32) int32)(m, j, h1)
	a = m.M
	bJ = sI
et:
	eC = 0
	eD = 611
	if bJ == eC {
		goto bH
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < h3 {
		goto bI
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = h4
	if h4 != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
bI:
	sK = m.G5
	if bJ == sK {
		goto eu
	}
	sL = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(sL)+uint32(_consts[126])))
	sM = *(*int32)(unsafe.Add(a, uint32(j)+4))
	h6 = *(*int32)(unsafe.Add(a, uint32(sM)+72))
	if h6 == 0 {
		goto ev
	}
	sN = m.T0[h6].(func(*base.Module, int32, int32) int32)(m, j, h5)
	a = m.M
	t = sN
ew:
	if t == 0 {
		goto bH
	}
	eE = *(*int32)(unsafe.Add(a, uint32(t)+4))
	sP = m.G27
	if eE != sP {
		goto ex
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(t)))
	if h7 <= 1073741823 {
		goto ey
	}
	ae = t
aj:
	s2 = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(s2)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ia
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ia
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ae
	s3 = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	ib = 2
	ic = s3 + ib
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ic
	id = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	ie = id<<25>>31 + int32(uint32(id)>>(uint(ib)%32))&7
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ie
	c9 = Fn6649(m, b+144, 3, ic, ie)
	a = m.M
	if c9 == 0 {
		iT = ae
		goto bJ
	}
	ig = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ig {
		ay = c9
		goto n
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ih
	if ih != 0 {
		ay = c9
		goto n
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	ay = c9
n:
	s4 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	s5 = m.G12
	if s4 == s5 {
		goto ez
	}
	az = 0
	aU = T
	da = gg
	db = -2147483646
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = az
	ip = 0
	s6 = Fn6537(m, aU, da, db, ip)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = s6
	if az == ip {
		goto al
	}
	iq = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < iq {
		goto al
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = ir
	if ir != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
al:
	is = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < is {
		goto bK
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = it
	if it != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
bK:
	iu = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < iu {
		goto bL
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = iv
	if iv != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
bL:
	dc = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if dc != 0 {
		goto eA
	}
	dh = eD
	di = 0
am:
	eJ = 0
	aV = eJ
	aW = eJ
	dj = j
	cj = dh
	aX = di
	aY = eJ
	goto U
bM:
	dh = 611
	di = 0
	goto am
er:
	hZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if hZ == 0 {
		goto eB
	}
	sD = m.G22
	sE = *(*int32)(unsafe.Add(a, uint32(sD)))
	sF = m.Env.PyErr_GivenExceptionMatches(m, hZ, sE)
	a = m.M
	if sF == 0 {
		goto bM
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eB:
	h0 = Fn6549(m, eB)
	a = m.M
	if h0 == 0 {
		goto bM
	}
	T = h0
	goto bG
es:
	sJ = m.Env.PyObject_GetAttr(m, j, h1)
	a = m.M
	bJ = sJ
	goto et
bJ:
	aV = eC
	aW = T
	dj = j
	cj = eD
	aX = iT
	aY = 0
	goto U
bH:
	iT = 0
	goto bJ
eu:
	ii = m.G5
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	if 1073741823 < ij {
		ay = ii
		goto n
	}
	ik = m.G5
	*(*int32)(unsafe.Add(a, uint32(ik))) = ij + 1
	ay = ik
	goto n
ev:
	sO = m.Env.PyObject_GetAttr(m, j, h5)
	a = m.M
	t = sO
	goto ew
bN:
	if 1073741823 < eF {
		ae = c8
		goto aj
	}
	h9 = eF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = h9
	if h9 != 0 {
		ae = c8
		goto aj
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	ae = c8
	goto aj
ex:
	sQ = m.G26
	if eE != sQ {
		goto eC
	}
	sR = m.G26
	sS = *(*int32)(unsafe.Add(a, uint32(sR)+44))
	sT = m.T0[sS].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	c7 = sT
bO:
	if c7 != 0 {
		goto eD
	}
	aV = eC
	aW = T
	dj = j
	cj = eD
	aX = 0
	aY = t
	goto U
ey:
	h8 = h7 + 1
	*(*int32)(unsafe.Add(a, uint32(t))) = h8
	c8 = t
	eF = h8
	goto bN
eC:
	sU = m.G10
	if eE == sU {
		sV = m.G10
		sW = *(*int32)(unsafe.Add(a, uint32(sV)+44))
		sX = m.T0[sW].(func(*base.Module, int32) int32)(m, t)
		a = m.M
		c7 = sX
		goto bO
	}
	sY = m.G1
	sZ = *(*int32)(unsafe.Add(a, uint32(sY)+uint32(_consts[128])))
	s0 = m.Env.PyObject_Format(m, t, sZ)
	a = m.M
	c7 = s0
	goto bO
eD:
	s1 = *(*int32)(unsafe.Add(a, uint32(t)))
	c8 = c7
	eF = s1
	goto bN
ez:
	ch = *(*int32)(unsafe.Add(a, uint32(T)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(T)+12))
	il = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < il {
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = il + 1
eE:
	im = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < im {
		goto eF
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = im + 1
eF:
	eG = 3
	eH = b + 64
	in = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < in {
		az = ci
		aU = ch
		da = eH
		db = eG
		goto ak
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = io
	if io != 0 {
		az = ci
		aU = ch
		da = eH
		db = eG
		goto ak
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	az = ci
	aU = ch
	da = eH
	db = eG
	goto ak
eA:
	iw = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < iw {
		goto bP
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = ix
	if ix != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	s7 = m.G18
	if l3 == s7 {
		goto bQ
	}
	s8 = m.G17
	if l3 == s8 {
		goto bQ
	}
	s9 = m.G5
	if l3 != s9 {
		goto eG
	}
bQ:
	ta = m.G18
	iA = base.B2i32(l3 == ta)
eH:
	if iA == 0 {
		goto eI
	}
	eI = 0
	Fn6579(m, j, eI, eI, ad)
	a = m.M
	dh = 613
	di = eI
	goto am
eG:
	iy = 0
	iz = m.Env.PyObject_IsTrue(m, l3)
	a = m.M
	if iy <= iz {
		iA = iz
		goto eH
	}
	dh = 612
	di = iy
	goto am
eI:
	iB = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < iB {
		goto bR
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = iC
	if iC != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
bR:
	dd = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if dd == 0 {
		goto an
	}
	iD = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < iD {
		goto an
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = iE
	if iE != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
an:
	iF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = iF
	de = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if de == iF {
		goto ao
	}
	iG = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < iG {
		goto ao
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = iH
	if iH != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
ao:
	iI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = iI
	df = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if df == iI {
		goto ap
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < iJ {
		goto ap
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = iK
	if iK != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
ap:
	iL = *(*int32)(unsafe.Add(a, uint32(b6)+92))
	dg = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = cW
	iM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = iM
	if dg == iM {
		goto aq
	}
	iN = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < iN {
		goto aq
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = iO
	if iO != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
aq:
	if ab == 0 {
		goto ar
	}
	iP = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < iP {
		goto ar
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = iQ
	if iQ != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ar:
	if ac == 0 {
		C = j
		goto l
	}
	iR = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < iR {
		C = j
		goto l
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = iS
	if iS != 0 {
		C = j
		goto l
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	C = j
	goto l
eg:
	eL = *(*int32)(unsafe.Add(a, uint32(al)+4))
	jf = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < jf {
		goto eJ
	}
	*(*int32)(unsafe.Add(a, uint32(eL))) = jf + 1
eJ:
	cl = *(*int32)(unsafe.Add(a, uint32(al)+20))
	if cl != 0 {
		goto eK
	}
	eM = 0
bS:
	eN = al
	bK = eL
	bL = eM
	goto eh
eK:
	jg = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < jg {
		eM = cl
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = jg + 1
	eM = cl
	goto bS
dD:
	jx = 0
	jy = m.Env.PyObject_IsTrue(m, l3)
	a = m.M
	if jx <= jy {
		jz = jy
		goto dE
	}
	G = jx
	H = C
	I = 615
	goto c
bl:
	tr = m.G1
	ts = *(*int32)(unsafe.Add(a, uint32(tr)+uint32(_consts[129])))
	if ts == 0 {
		e = C
		goto I
	}
	tt = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(tt)+uint32(_consts[117])))
	tu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jP = *(*int32)(unsafe.Add(a, uint32(tu)+72))
	if jP == 0 {
		goto eL
	}
	tv = m.T0[jP].(func(*base.Module, int32, int32) int32)(m, l0, jO)
	a = m.M
	V = tv
eM:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = V
	eO = 619
	if V == 0 {
		qI = eO
		goto bm
	}
	tx = m.G18
	if V == tx {
		goto bT
	}
	ty = m.G17
	if V == ty {
		goto bT
	}
	tz = m.G5
	if V != tz {
		goto eN
	}
bT:
	tA = m.G18
	jS = base.B2i32(V == tA)
eO:
	jT = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < jT {
		goto bU
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = jU
	if jU != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bU:
	jV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = jV
	if jS != 0 {
		e = C
		goto I
	}
	tB = m.G57
	tC = *(*int32)(unsafe.Add(a, uint32(tB)))
	eP = 0
	Fn6579(m, tC, eP, eP, eP)
	a = m.M
	G = jV
	H = C
	I = eO
	goto c
dF:
	tm = m.Env.PyObject_GetAttr(m, l0, jA)
	a = m.M
	U = tm
	goto dG
dH:
	jD = 0
	jE = m.Env.PyObject_IsTrue(m, U)
	a = m.M
	if jE < jD {
		G = jD
		H = C
		I = jC
		goto c
	}
	jF = jE
	goto dI
eL:
	tw = m.Env.PyObject_GetAttr(m, l0, jO)
	a = m.M
	V = tw
	goto eM
eN:
	jQ = 0
	jR = m.Env.PyObject_IsTrue(m, V)
	a = m.M
	if jR < jQ {
		G = jQ
		H = C
		I = eO
		goto c
	}
	jS = jR
	goto eO
dN:
	jZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if jZ == 0 {
		goto bV
	}
	tF = m.G22
	tG = *(*int32)(unsafe.Add(a, uint32(tF)))
	tH = m.Env.PyErr_GivenExceptionMatches(m, jZ, tG)
	a = m.M
	if tH != 0 {
		goto eP
	}
	j0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = j0
	G = j0
	H = e
	I = 621
	goto c
bV:
	eR = Fn6549(m, eQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eR
	if eR != 0 {
		aA = eR
		goto dP
	}
	G = 0
	H = e
	I = 621
	goto c
eP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bV
dQ:
	dp = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	j1 = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < j1 {
		goto eQ
	}
	*(*int32)(unsafe.Add(a, uint32(dp))) = j1 + 1
eQ:
	j2 = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < j2 {
		goto eR
	}
	*(*int32)(unsafe.Add(a, uint32(dq))) = j2 + 1
eR:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dq
	j3 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < j3 {
		goto bW
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = j4
	if j4 != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bW:
	cn = dq
	bO = dp
	j5 = b + 64
	j6 = 4
	goto dR
dS:
	dr = b + 68
	eS = b + 64 | 4
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	aB = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	tK = *(*int32)(unsafe.Add(a, uint32(aB)+92))
	eT = tK
eS:
	a0 = *(*int32)(unsafe.Add(a, uint32(eT)))
	if a0 == 0 {
		goto eT
	}
	tL = m.G5
	if a0 != tL {
		goto eU
	}
eT:
	kd = *(*int32)(unsafe.Add(a, uint32(eT)+4))
	if kd != 0 {
		eT = kd
		goto eS
	}
	eU = 0
	x = eU
	y = eU
	a1 = eU
eV:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c
	kg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < kg {
		goto eW
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = kg + 1
eW:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l0
	tN = m.G1
	tO = *(*int32)(unsafe.Add(a, uint32(tN)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aC = m.Env.PyObject_VectorcallMethod(m, tO, b+64, int32(-2147483646), int32(0))
	a = m.M
	kh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < kh {
		goto bX
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ki
	if ki != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bX:
	if aC == 0 {
		goto eX
	}
	kj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = kj
	if y == kj {
		goto as
	}
	kk = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < kk {
		goto as
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = kl
	if kl != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
as:
	if a1 == 0 {
		goto at
	}
	km = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < km {
		goto at
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = kn
	if kn != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
at:
	if x == 0 {
		goto au
	}
	ko = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ko {
		goto au
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = kp
	if kp != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = l1
	kq = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < kq {
		goto eY
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = kq + 1
eY:
	tP = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(tP)+uint32(_consts[131])))
	tQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ks = *(*int32)(unsafe.Add(a, uint32(tQ)+72))
	if ks == 0 {
		goto eZ
	}
	tR = m.T0[ks].(func(*base.Module, int32, int32) int32)(m, l0, kr)
	a = m.M
	a2 = tR
e0:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a2
	kB = 0
	if a2 == kB {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l1
	tY = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(tY)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aE
	if aE == 0 {
		goto bY
	}
	kC = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < kC {
		goto e1
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = kC + 1
e1:
	tZ = m.G1
	t0 = *(*int32)(unsafe.Add(a, uint32(tZ)+uint32(_consts[133])))
	z = m.Env.PyObject_VectorcallMethod(m, t0, b+64, int32(-2147483647), aE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = z
	kD = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < kD {
		goto bZ
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = kE
	if kE != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	kF = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < kF {
		goto b0
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = kG
	if kG != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	kH = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < kH {
		goto b1
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = kI
	if kI != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	if z != 0 {
		goto e2
	}
bY:
	a3 = 0
	l = a3
	n = a3
	o = a3
	J = aC
	p = kB
	K = c
	L = d
	N = e
	O = a3
	P = 635
	q = a3
	r = a3
	s = a3
	goto d
eU:
	ke = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ke {
		goto e3
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = ke + 1
e3:
	eV = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	kf = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < kf {
		goto e4
	}
	*(*int32)(unsafe.Add(a, uint32(eV))) = kf + 1
e4:
	tM = m.Env.PyException_GetTraceback(m, a0)
	a = m.M
	x = tM
	y = eV
	a1 = a0
	goto eV
av:
	qA = *(*int32)(unsafe.Add(a, uint32(aB)+92))
	ea = *(*int32)(unsafe.Add(a, uint32(qA)))
	*(*int32)(unsafe.Add(a, uint32(qA))) = a1
	if ea == 0 {
		goto aw
	}
	qB = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < qB {
		goto aw
	}
	qC = qB + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = qC
	if qC != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
aw:
	if y == 0 {
		goto ax
	}
	qD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < qD {
		goto ax
	}
	qE = qD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = qE
	if qE != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ax:
	qF = 0
	if x == qF {
		goto ay
	}
	qG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < qG {
		goto ay
	}
	qH = qG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = qH
	if qH != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ay:
	aP = 0
	l = aP
	n = aP
	o = aP
	J = aP
	p = qF
	K = c
	L = d
	N = e
	O = aP
	P = fS
	q = aP
	r = aP
	s = aP
	goto d
b2:
	*(*int32)(unsafe.Add(a, uint32(qy))) = 0
	fS = qz
	goto av
az:
	if f == g {
		dQ = 1
		goto aA
	}
	wg = *(*int32)(unsafe.Add(a, uint32(f)+4))
	wh = *(*int32)(unsafe.Add(a, uint32(wg)+84))
	if -1 < wh {
		goto aB
	}
	wi = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if wi&64 == 0 {
		goto aB
	}
	wj = *(*int32)(unsafe.Add(a, uint32(g)+4))
	oM = *(*int32)(unsafe.Add(a, uint32(wj)+84))
	if -1 < oM {
		goto b3
	}
	wk = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if wk&64 == 0 {
		goto b3
	}
	oN = 1
	if f == g {
		cL = oN
		goto h
	}
	ft = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if ft == 0 {
		goto e5
	}
	oO = *(*int32)(unsafe.Add(a, uint32(ft)+8))
	if 1 <= oO {
		goto e6
	}
	oS = 0
e7:
	dQ = oS
aA:
	o0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < o0 {
		goto b4
	}
	o1 = o0 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = o1
	if o1 != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
b4:
	o2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = o2
	if aD == o2 {
		goto b5
	}
	wt = *(*int32)(unsafe.Add(a, uint32(aD)+20))
	if wt == am {
		goto b5
	}
	wu = m.Env.PyException_SetTraceback(m, aD, am)
	a = m.M
b5:
	dR = *(*int32)(unsafe.Add(a, uint32(aB)+88))
	*(*int32)(unsafe.Add(a, uint32(aB)+88)) = aD
	if dR == 0 {
		goto aC
	}
	o3 = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < o3 {
		goto aC
	}
	o4 = o3 + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = o4
	if o4 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
aC:
	if f == 0 {
		goto aD
	}
	o5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < o5 {
		goto aD
	}
	o6 = o5 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = o6
	if o6 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aD:
	if am == 0 {
		goto aE
	}
	o7 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < o7 {
		goto aE
	}
	o8 = o7 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = o8
	if o8 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aE:
	fE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fE
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fE
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fE
	if dQ != 0 {
		goto e8
	}
	fS = 628
	goto av
eZ:
	tX = m.Env.PyObject_GetAttr(m, l0, kr)
	a = m.M
	a2 = tX
	goto e0
eX:
	ds = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if ds == 0 {
		goto aF
	}
	kt = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < kt {
		goto aF
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = ku
	if ku != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
aF:
	aD = *(*int32)(unsafe.Add(a, uint32(aB)+88))
	eW = 0
	*(*int32)(unsafe.Add(a, uint32(aB)+88)) = eW
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eW
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eW
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aD
	if aD != 0 {
		goto e9
	}
	kv = 0
	f = kv
	am = kv
aG:
	ky = m.G1
	tS = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[115])))
	eX = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[123])))
	tT = *(*int32)(unsafe.Add(a, uint32(eX)+12))
	co = m.Env.X_PyDict_GetItem_KnownHash(m, tS, eX, tT)
	a = m.M
	if co == 0 {
		goto fa
	}
	kz = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < kz {
		g = co
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = kz + 1
	g = co
	goto az
e9:
	bP = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bP
	kw = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < kw {
		goto fb
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = kw + 1
fb:
	bQ = *(*int32)(unsafe.Add(a, uint32(aD)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bQ
	if bQ == 0 {
		f = bP
		am = 0
		goto aG
	}
	kx = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < kx {
		f = bP
		am = bQ
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = kx + 1
	f = bP
	am = bQ
	goto aG
fa:
	kA = m.Env.PyErr_Occurred(m)
	a = m.M
	if kA == 0 {
		goto b6
	}
	tU = m.G22
	tV = *(*int32)(unsafe.Add(a, uint32(tU)))
	tW = m.Env.PyErr_GivenExceptionMatches(m, kA, tV)
	a = m.M
	if tW != 0 {
		goto fc
	}
	qy = b + 164
	qz = 629
	goto b2
b6:
	eY = Fn6549(m, eX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eY
	if eY != 0 {
		g = eY
		goto az
	}
	fS = 629
	goto av
fc:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b6
e2:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	a4 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	t1 = *(*int32)(unsafe.Add(a, uint32(a4)+92))
	eZ = t1
fd:
	a5 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if a5 == 0 {
		goto fe
	}
	t2 = m.G5
	if a5 != t2 {
		goto ff
	}
fe:
	kJ = *(*int32)(unsafe.Add(a, uint32(eZ)+4))
	if kJ != 0 {
		eZ = kJ
		goto fd
	}
	e0 = 0
	a6 = e0
	a7 = e0
	a8 = e0
fg:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = c
	kM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < kM {
		goto fh
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = kM + 1
fh:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aC
	t4 = m.G1
	t5 = *(*int32)(unsafe.Add(a, uint32(t4)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	D = m.Env.PyObject_VectorcallMethod(m, t5, b+64, int32(-2147483646), int32(0))
	a = m.M
	kN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < kN {
		goto b7
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = kO
	if kO != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b7:
	kP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = kP
	if D == kP {
		goto fi
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < kQ {
		goto b8
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = kR
	if kR != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
b8:
	if a6 == 0 {
		goto aH
	}
	kS = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < kS {
		goto aH
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = kT
	if kT != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
aH:
	if a7 == 0 {
		goto aI
	}
	kU = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < kU {
		goto aI
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = kV
	if kV != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
aI:
	if a8 == 0 {
		goto aJ
	}
	kW = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < kW {
		goto aJ
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = kX
	if kX != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
aJ:
	aF = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aF
	e2 = 0
	if aF != 0 {
		goto fj
	}
	by = e2
	bz = e2
g:
	Fn6522(m, by)
	a = m.M
	Fn6522(m, bz)
	a = m.M
	u = e2
	v = 645
b:
	dM = u
	dN = v
	dO = 0
aK:
	ow = dM
	ox = dN
	oy = dO
	oz = 0
fk:
	oA = 0
	oB = ow
	oC = ox
	oD = oy
	oE = oz
fl:
	oF = 0
	oG = oA
	oH = oB
	oI = oC
	oJ = oD
	oK = oE
fm:
	oL = 0
	l = oF
	n = oG
	o = oL
	J = D
	p = oH
	K = c
	L = d
	N = e
	O = z
	P = oI
	q = oJ
	r = oK
	s = oL
	goto d
ff:
	kK = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < kK {
		goto fn
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = kK + 1
fn:
	e1 = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	kL = *(*int32)(unsafe.Add(a, uint32(e1)))
	if 1073741823 < kL {
		goto fo
	}
	*(*int32)(unsafe.Add(a, uint32(e1))) = kL + 1
fo:
	t3 = m.Env.PyException_GetTraceback(m, a5)
	a = m.M
	a6 = e1
	a7 = a5
	a8 = t3
	goto fg
o:
	Fn6715(m, a4, a6, a7, a8)
	a = m.M
	bx = 0
	l = bx
	n = bx
	o = bx
	J = aC
	p = bx
	K = c
	L = d
	N = e
	O = z
	P = dL
	q = bx
	r = bx
	s = bx
	goto d
fj:
	lk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = lk
	ue = m.G1
	ll = *(*int32)(unsafe.Add(a, uint32(ue)+uint32(_consts[135])))
	uf = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lm = *(*int32)(unsafe.Add(a, uint32(uf)+72))
	if lm == lk {
		goto fp
	}
	ug = m.T0[lm].(func(*base.Module, int32, int32) int32)(m, l0, ll)
	a = m.M
	an = ug
fq:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = an
	ln = 0
	if an != 0 {
		goto fr
	}
	by = 0
	bz = ln
	goto g
fi:
	a9 = 0
	Fn6522(m, a9)
	a = m.M
	Fn6522(m, a9)
	a = m.M
	Fn6522(m, a9)
	a = m.M
	Fn6522(m, a9)
	a = m.M
	cp = *(*int32)(unsafe.Add(a, uint32(a4)+88))
	*(*int32)(unsafe.Add(a, uint32(a4)+88)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cp
	if cp != 0 {
		goto fs
	}
	kY = 0
	cq = kY
	dt = kY
aL:
	t6 = m.G1
	t7 = *(*int32)(unsafe.Add(a, uint32(t6)+uint32(_consts[136])))
	bT = Fn6536(m, t7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bT
	if bT != 0 {
		goto ft
	}
	dL = 639
	goto o
fs:
	bR = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bR
	kZ = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < kZ {
		goto fu
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = kZ + 1
fu:
	bS = *(*int32)(unsafe.Add(a, uint32(cp)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bS
	if bS == 0 {
		cq = bR
		dt = 0
		goto aL
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < k0 {
		cq = bR
		dt = bS
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = k0 + 1
	cq = bR
	dt = bS
	goto aL
ft:
	k1 = Fn6568(m, cq, bT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = k1
	k2 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < k2 {
		goto b9
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = k3
	if k3 != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
b9:
	du = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = du
	Fn6569(m, a4, cq, cp, dt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = du
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = du
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = du
	if k1 == 0 {
		dL = 638
		goto o
	}
	e3 = m.G1
	Fn6546(m, e3+16740, 638, e3+2985)
	a = m.M
	Fn6679(m, a4, b+160, b+164, b+168)
	a = m.M
	k4 = 640
	t8 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[125])))
	aG = Fn6536(m, t8)
	a = m.M
	if aG == 0 {
		dL = k4
		goto o
	}
	t9 = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	ua = m.G12
	if t9 == ua {
		goto fv
	}
	dv = -2147483647
	ba = aG
	ct = 0
	dw = dr
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ct
	cu = Fn6537(m, ba, dw, dv, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cu
	Fn6522(m, ct)
	a = m.M
	k9 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < k9 {
		goto ca
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = la
	if la != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
ca:
	if cu == 0 {
		dL = k4
		goto o
	}
	lb = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < lb {
		goto cb
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = lc
	if lc != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	ub = m.G17
	ld = *(*int32)(unsafe.Add(a, uint32(ub)))
	if 1073741823 < ld {
		goto fw
	}
	uc = m.G17
	*(*int32)(unsafe.Add(a, uint32(uc))) = ld + 1
fw:
	Fn6522(m, 0)
	a = m.M
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	le = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < le {
		goto cc
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(e6))) = lf
	if lf != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, e6)
	a = m.M
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	lg = *(*int32)(unsafe.Add(a, uint32(e7)))
	if 1073741823 < lg {
		goto cd
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(e7))) = lh
	if lh != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, e7)
	a = m.M
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	li = *(*int32)(unsafe.Add(a, uint32(e8)))
	if 1073741823 < li {
		goto ce
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(e8))) = lj
	if lj != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, e8)
	a = m.M
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	Fn6715(m, a4, a6, a7, a8)
	a = m.M
	ud = m.G17
	W = aC
	aQ = ud
	X = c
	Y = d
	Z = e
	aa = z
	goto e
fv:
	cr = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	k5 = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < k5 {
		goto fx
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = k5 + 1
fx:
	k6 = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < k6 {
		goto fy
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = k6 + 1
fy:
	e4 = 2
	e5 = b + 64
	k7 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < k7 {
		dv = e4
		ba = cr
		ct = cs
		dw = e5
		goto aM
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = k8
	if k8 != 0 {
		dv = e4
		ba = cr
		ct = cs
		dw = e5
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	dv = e4
	ba = cr
	ct = cs
	dw = e5
	goto aM
fp:
	uh = m.Env.PyObject_GetAttr(m, l0, ll)
	a = m.M
	an = uh
	goto fq
fr:
	ui = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(ui)+uint32(_consts[137])))
	uj = *(*int32)(unsafe.Add(a, uint32(an)+4))
	lp = *(*int32)(unsafe.Add(a, uint32(uj)+72))
	if lp == 0 {
		goto fz
	}
	uk = m.T0[lp].(func(*base.Module, int32, int32) int32)(m, an, lo)
	a = m.M
	aH = uk
fA:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aH
	lq = 0
	if aH == lq {
		by = lq
		bz = ln
		goto g
	}
	lr = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < lr {
		goto cf
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ls
	if ls != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
cf:
	e9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = e9
	um = m.G5
	if aH != um {
		goto fB
	}
	lt = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = lt + 20102
	un = m.G4
	uo = *(*int32)(unsafe.Add(a, uint32(un)))
	up = m.Env.PyErr_Format(m, uo, lt+125025, b)
	a = m.M
	by = 0
	bz = e9
	goto g
fz:
	ul = m.Env.PyObject_GetAttr(m, an, lo)
	a = m.M
	aH = ul
	goto fA
fB:
	fa = 0
	uq = m.G1
	ur = *(*int32)(unsafe.Add(a, uint32(uq)+uint32(_consts[138])))
	bb = Fn6664(m, aH, fa, ur, b+112, b+156)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bb
	if bb == fa {
		by = fa
		bz = e9
		goto g
	}
	lu = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < lu {
		goto cg
	}
	lv = lu + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = lv
	if lv != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
cg:
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cv
	Fn6522(m, cv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bb
	us = *(*int32)(unsafe.Add(a, uint32(b)+156))
	ut = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bc = cv
	bd = cv
fC:
	uu = Fn6665(m, bb, ut, b+140, b+160, b+172, us)
	a = m.M
	switch uu + 1 {
	case 0:
		by = bc
		bz = bd
		goto g
	case 1:
		goto fD
	default:
	}
	fb = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bc == 0 {
		goto aN
	}
	lw = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < lw {
		goto aN
	}
	lx = lw + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = lx
	if lx != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
aN:
	ly = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ly
	cw = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bd == ly {
		goto aO
	}
	lz = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < lz {
		goto aO
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = lA
	if lA != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aO:
	uv = m.G1
	lB = *(*int32)(unsafe.Add(a, uint32(uv)+uint32(_consts[139])))
	uw = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	lC = *(*int32)(unsafe.Add(a, uint32(uw)+72))
	if lC == 0 {
		goto fE
	}
	ux = m.T0[lC].(func(*base.Module, int32, int32) int32)(m, cw, lB)
	a = m.M
	be = ux
fF:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = be
	if be == 0 {
		goto ch
	}
	uz = m.Env.PyDict_SetItem(m, aF, fb, be)
	a = m.M
	if uz != 0 {
		goto ch
	}
	lD = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < lD {
		goto ci
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = lE
	if lE != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	bc = fb
	bd = cw
	goto fC
ch:
	by = fb
	bz = cw
	goto g
fD:
	lF = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < lF {
		goto cj
	}
	lG = lF + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = lG
	if lG != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
cj:
	lH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = lH
	Fn6522(m, bc)
	a = m.M
	Fn6522(m, bd)
	a = m.M
	uA = m.G1
	lI = *(*int32)(unsafe.Add(a, uint32(uA)+uint32(_consts[140])))
	uB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lJ = *(*int32)(unsafe.Add(a, uint32(uB)+76))
	if lJ == lH {
		goto fG
	}
	uC = m.T0[lJ].(func(*base.Module, int32, int32, int32) int32)(m, l0, lI, aF)
	a = m.M
	lK = uC
fH:
	lL = 0
	if lL <= lK {
		goto fI
	}
	u = lL
	v = 645
	goto b
fE:
	uy = m.Env.PyObject_GetAttr(m, cw, lB)
	a = m.M
	be = uy
	goto fF
fG:
	uD = m.Env.PyObject_SetAttr(m, l0, lI, aF)
	a = m.M
	lK = uD
	goto fH
fI:
	lM = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < lM {
		goto ck
	}
	lN = lM + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = lN
	if lN != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
ck:
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dx
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dx
	uE = m.G1
	uF = *(*int32)(unsafe.Add(a, uint32(uE)+uint32(_consts[141])))
	ao = Fn6536(m, uF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ao
	lO = 647
	if ao == dx {
		u = dx
		v = lO
		goto b
	}
	uG = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	uH = m.G12
	if uG == uH {
		goto fJ
	}
	cy = 0
	bf = ao
	dy = -2147483647
	dz = dr
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cy
	lT = 0
	cz = Fn6537(m, bf, dz, dy, lT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cz
	Fn6522(m, cy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = lT
	lU = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < lU {
		goto cl
	}
	lV = lU + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = lV
	if lV != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
cl:
	fe = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fe
	if cz == fe {
		u = fe
		v = lO
		goto b
	}
	lW = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < lW {
		goto cm
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = lX
	if lX != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
cm:
	lY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = lY
	uI = m.G1
	lZ = *(*int32)(unsafe.Add(a, uint32(uI)+uint32(_consts[142])))
	uJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l7 = *(*int32)(unsafe.Add(a, uint32(uJ)+76))
	if l7 == lY {
		goto fK
	}
	uK = m.T0[l7].(func(*base.Module, int32, int32, int32) int32)(m, l0, lZ, D)
	a = m.M
	l8 = uK
fL:
	l9 = 0
	if l9 <= l8 {
		goto fM
	}
	u = l9
	v = 649
	goto b
fJ:
	bU = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	lP = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < lP {
		goto fN
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = lP + 1
fN:
	lQ = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < lQ {
		goto fO
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = lQ + 1
fO:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bU
	fc = 2
	fd = b + 64
	lR = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < lR {
		cy = cx
		bf = bU
		dy = fc
		dz = fd
		goto aP
	}
	lS = lR + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = lS
	if lS != 0 {
		cy = cx
		bf = bU
		dy = fc
		dz = fd
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	cy = cx
	bf = bU
	dy = fc
	dz = fd
	goto aP
fK:
	uL = m.Env.PyObject_SetAttr(m, l0, lZ, D)
	a = m.M
	l8 = uL
	goto fL
fM:
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cA
	uM = m.G1
	uN = *(*int32)(unsafe.Add(a, uint32(uM)+uint32(_consts[143])))
	ap = Fn6536(m, uN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ap
	ff = 651
	if ap == 0 {
		dM = 0
		dN = ff
		dO = cA
		goto aK
	}
	uO = m.G5
	uP = m.G17
	uQ = m.G18
	ma = base.B2i32(l5 == uQ) | (base.B2i32(l5 == uP) | base.B2i32(l5 == uO))
	if ma != 1 {
		goto fP
	}
	uR = m.G18
	md = base.B2i32(l5 == uR)
fQ:
	if md == 0 {
		goto fR
	}
	me = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < me {
		goto fS
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = me + 1
fS:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = l5
	aI = l5
p:
	uW = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(uW)+uint32(_consts[144])))
	uX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	mi = *(*int32)(unsafe.Add(a, uint32(uX)+72))
	if mi == 0 {
		goto fT
	}
	uY = m.T0[mi].(func(*base.Module, int32, int32) int32)(m, l0, mh)
	a = m.M
	af = uY
fU:
	if af != 0 {
		goto fV
	}
	dM = 0
	dN = 655
	dO = cA
	goto aK
fP:
	mb = 0
	mc = m.Env.PyObject_IsTrue(m, l5)
	a = m.M
	if mb <= mc {
		md = mc
		goto fQ
	}
	u = mb
	v = 654
	goto b
fR:
	uS = m.G1
	mf = *(*int32)(unsafe.Add(a, uint32(uS)+uint32(_consts[145])))
	uT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	mg = *(*int32)(unsafe.Add(a, uint32(uT)+72))
	if mg == 0 {
		goto fW
	}
	uU = m.T0[mg].(func(*base.Module, int32, int32) int32)(m, l0, mf)
	a = m.M
	E = uU
fX:
	if E != 0 {
		goto fY
	}
	dM = 0
	dN = 654
	dO = cA
	goto aK
fW:
	uV = m.Env.PyObject_GetAttr(m, l0, mf)
	a = m.M
	E = uV
	goto fX
fY:
	cB = *(*int32)(unsafe.Add(a, uint32(E)))
	if !(cB < 1073741824) {
		*(*int32)(unsafe.Add(a, uint32(b)+160)) = E
		aI = E
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = cB + 1
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = E
	if cB == 1073741823 {
		aI = E
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = cB
	if cB != 0 {
		aI = E
		goto p
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	aI = E
	goto p
fT:
	uZ = m.Env.PyObject_GetAttr(m, l0, mh)
	a = m.M
	af = uZ
	goto fU
fV:
	if ma == 0 {
		goto fZ
	}
	u0 = m.G18
	ml = base.B2i32(l5 == u0)
f0:
	if ml == 0 {
		goto f1
	}
	mm = m.G1
	mn = mm + 1012544
	mo = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[146])))
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	if mp < 1073741824 {
		mu = mo
		mv = mp
		mw = mn
		goto cn
	}
	fh = mn
co:
	u1 = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(u1)+uint32(_consts[147])))
	bg = *(*int32)(unsafe.Add(a, uint32(fh)))
	u2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	my = *(*int32)(unsafe.Add(a, uint32(u2)+72))
	if my == 0 {
		goto f2
	}
	u3 = m.T0[my].(func(*base.Module, int32, int32) int32)(m, l1, mx)
	a = m.M
	aJ = u3
f3:
	if aJ != 0 {
		goto f4
	}
	dA = 0
	l = af
	n = dA
	o = dA
	J = D
	p = dA
	K = c
	L = d
	N = e
	O = z
	P = 658
	q = cA
	r = dA
	s = bg
	goto d
fZ:
	mj = 0
	mk = m.Env.PyObject_IsTrue(m, l5)
	a = m.M
	if mj <= mk {
		ml = mk
		goto f0
	}
	fg = 0
	oF = af
	oG = fg
	oH = mj
	oI = 656
	oJ = fg
	oK = fg
	goto fm
cn:
	*(*int32)(unsafe.Add(a, uint32(mu))) = mv + 1
	fh = mw
	goto co
f1:
	mq = m.G1
	mr = mq + 1011816
	ms = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[148])))
	mt = *(*int32)(unsafe.Add(a, uint32(ms)))
	if 1073741823 < mt {
		fh = mr
		goto co
	}
	mu = ms
	mv = mt
	mw = mr
	goto cn
f2:
	u4 = m.Env.PyObject_GetAttr(m, l1, mx)
	a = m.M
	aJ = u4
	goto f3
f4:
	u5 = m.G5
	u6 = m.G17
	u7 = m.G18
	mz = base.B2i32(l6 == u7) | (base.B2i32(l6 == u6) | base.B2i32(l6 == u5))
	if mz != 1 {
		goto f5
	}
	u8 = m.G18
	mC = base.B2i32(l6 == u8)
f6:
	u9 = m.G18
	va = m.G17
	if mC != 0 {
		goto f7
	}
	aK = u9
f8:
	mD = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < mD {
		goto f9
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = mD + 1
f9:
	vb = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	vc = m.G12
	if vb == vc {
		goto ga
	}
	fi = 0
	cC = ap
	mI = -2147483641
	mJ = eS
gb:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fi
	vd = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(vd)+uint32(_consts[149])))
	if bh == 0 {
		m0 = af
		m1 = aK
		m2 = aJ
		m3 = bg
		goto gc
	}
	mK = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < mK {
		goto gd
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = mK + 1
gd:
	mL = m.Env.PyObject_Vectorcall(m, cC, mJ, mI, bh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = mL
	Fn6522(m, fi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	mM = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < mM {
		goto cp
	}
	mN = mM + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = mN
	if mN != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	mO = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < mO {
		goto cq
	}
	mP = mO + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = mP
	if mP != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
cq:
	mQ = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < mQ {
		goto cr
	}
	mR = mQ + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = mR
	if mR != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
cr:
	mS = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < mS {
		goto cs
	}
	mT = mS + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = mT
	if mT != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
cs:
	mU = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < mU {
		goto ct
	}
	mV = mU + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = mV
	if mV != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
ct:
	mW = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < mW {
		goto cu
	}
	mX = mW + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = mX
	if mX != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
cu:
	mY = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < mY {
		goto cv
	}
	mZ = mY + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = mZ
	if mZ != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
cv:
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cD
	if mL != 0 {
		goto ge
	}
	m0 = cD
	m1 = cD
	m2 = cD
	m3 = cD
gc:
	fj = 0
	l = m0
	n = m1
	o = m2
	J = D
	p = fj
	K = c
	L = d
	N = e
	O = z
	P = ff
	q = fj
	r = fj
	s = m3
	goto d
cw:
	u = ov
	v = 666
	goto b
gf:
	vT = *(*int32)(unsafe.Add(a, uint32(i)+4))
	vU = m.G12
	if vT == vU {
		goto gg
	}
	cJ = 0
	bv = i
	dJ = -2147483646
	dK = dr
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cJ
	vV = m.G1
	vW = *(*int32)(unsafe.Add(a, uint32(vV)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = vW
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cG
	bw = Fn6537(m, bv, dK, dJ, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bw
	Fn6522(m, cJ)
	a = m.M
	n9 = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < n9 {
		goto cx
	}
	oa = n9 + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = oa
	if oa != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
cx:
	ob = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ob {
		goto cy
	}
	oc = ob + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = oc
	if oc != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
cy:
	if bw != 0 {
		goto gh
	}
	u = 0
	v = 666
	goto b
f:
	n4 = 0
	l = bp
	n = n4
	o = bq
	J = D
	p = br
	K = c
	L = d
	N = e
	O = z
	P = bs
	q = bt
	r = n4
	s = bu
	goto d
f5:
	mA = 0
	mB = m.Env.PyObject_IsTrue(m, l6)
	a = m.M
	if mA <= mB {
		mC = mB
		goto f6
	}
	bp = af
	bq = aJ
	br = mA
	bs = 659
	bt = 0
	bu = bg
	goto f
f7:
	aK = va
	goto f8
ga:
	dB = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	mE = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < mE {
		goto gi
	}
	*(*int32)(unsafe.Add(a, uint32(dB))) = mE + 1
gi:
	mF = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < mF {
		goto gj
	}
	*(*int32)(unsafe.Add(a, uint32(dC))) = mF + 1
gj:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dC
	mG = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < mG {
		goto cz
	}
	mH = mG + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = mH
	if mH != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
cz:
	fi = dB
	cC = dC
	mI = 8
	mJ = b + 64
	goto gb
ge:
	ve = m.G1
	m4 = *(*int32)(unsafe.Add(a, uint32(ve)+uint32(_consts[151])))
	cE = *(*int32)(unsafe.Add(a, uint32(b)+168))
	vf = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m5 = *(*int32)(unsafe.Add(a, uint32(vf)+76))
	if m5 == 0 {
		goto gk
	}
	vg = m.T0[m5].(func(*base.Module, int32, int32, int32) int32)(m, l0, m4, cE)
	a = m.M
	m6 = vg
gl:
	m7 = 0
	if m6 < m7 {
		u = m7
		v = ff
		goto b
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < m8 {
		goto cA
	}
	m9 = m8 + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = m9
	if m9 != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
cA:
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dD
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dD
	dE = 661
	vi = m.G1
	vj = *(*int32)(unsafe.Add(a, uint32(vi)+uint32(_consts[152])))
	aq = Fn6536(m, vj)
	a = m.M
	if aq == dD {
		u = dD
		v = dE
		goto b
	}
	if mz == 0 {
		goto gm
	}
	vk = m.G18
	nc = base.B2i32(l6 == vk)
gn:
	vl = m.G18
	vm = m.G17
	if nc != 0 {
		goto gp
	}
	aL = vl
gq:
	nd = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < nd {
		goto gr
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = nd + 1
gr:
	vn = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	vo = m.G12
	if vn == vo {
		goto gs
	}
	ni = -2147483646
	fl = 0
	bV = aq
	nj = eS
gt:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fl
	vp = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(vp)+uint32(_consts[149])))
	if bi == 0 {
		ns = aL
		nt = bV
		goto gu
	}
	nk = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < nk {
		goto gv
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = nk + 1
gv:
	bj = m.Env.PyObject_Vectorcall(m, bV, nj, ni, bi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bj
	Fn6522(m, fl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	nl = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < nl {
		goto cB
	}
	nm = nl + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = nm
	if nm != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
cB:
	nn = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < nn {
		goto cC
	}
	no = nn + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = no
	if no != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
cC:
	np = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < np {
		goto cD
	}
	nq = np + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = nq
	if nq != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
cD:
	if bj != 0 {
		goto gw
	}
	nr = 0
	ns = nr
	nt = nr
gu:
	nu = 0
	oA = ns
	oB = nu
	oC = dE
	oD = nu
	oE = nt
	goto fl
gk:
	vh = m.Env.PyObject_SetAttr(m, l0, m4, cE)
	a = m.M
	m6 = vh
	goto gl
gm:
	na = 0
	nb = m.Env.PyObject_IsTrue(m, l6)
	a = m.M
	if na <= nb {
		nc = nb
		goto gn
	}
	ow = na
	ox = dE
	oy = 0
	oz = aq
	goto fk
gp:
	aL = vm
	goto gq
gs:
	dF = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dF
	fk = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	ne = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < ne {
		goto gx
	}
	*(*int32)(unsafe.Add(a, uint32(dF))) = ne + 1
gx:
	nf = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < nf {
		goto gy
	}
	*(*int32)(unsafe.Add(a, uint32(fk))) = nf + 1
gy:
	ng = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ng {
		goto cE
	}
	nh = ng + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = nh
	if nh != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
cE:
	ni = 3
	fl = dF
	bV = fk
	nj = b + 64
	goto gt
gw:
	vq = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(vq)+uint32(_consts[153])))
	vr = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	nw = *(*int32)(unsafe.Add(a, uint32(vr)+76))
	if nw == 0 {
		goto gz
	}
	vs = m.T0[nw].(func(*base.Module, int32, int32, int32) int32)(m, l0, nv, bj)
	a = m.M
	nx = vs
gA:
	ny = 0
	if nx < ny {
		u = ny
		v = dE
		goto b
	}
	nz = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < nz {
		goto cF
	}
	nA = nz + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = nA
	if nA != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
cF:
	fm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fm
	vu = m.G1
	vv = *(*int32)(unsafe.Add(a, uint32(vu)+uint32(_consts[154])))
	i = Fn6536(m, vv)
	a = m.M
	if i == fm {
		ov = fm
		goto cw
	}
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bk
	fn = 668
	vw = m.G1
	vx = *(*int32)(unsafe.Add(a, uint32(vw)+uint32(_consts[155])))
	A = Fn6536(m, vx)
	a = m.M
	if A != 0 {
		goto gB
	}
	cF = 0
	l = cF
	n = cF
	o = i
	J = D
	p = bk
	K = c
	L = d
	N = e
	O = z
	P = fn
	q = cF
	r = cF
	s = cF
	goto d
gz:
	vt = m.Env.PyObject_SetAttr(m, l0, nv, bj)
	a = m.M
	nx = vt
	goto gA
gB:
	vy = m.G1
	vz = *(*int32)(unsafe.Add(a, uint32(vy)+uint32(_consts[156])))
	ag = Fn6536(m, vz)
	a = m.M
	if ag == 0 {
		dG = 0
		l = dG
		n = dG
		o = i
		J = D
		p = bk
		K = c
		L = d
		N = e
		O = z
		P = 669
		q = dG
		r = dG
		s = A
		goto d
	}
	vA = m.G1
	nB = *(*int32)(unsafe.Add(a, uint32(vA)+uint32(_consts[157])))
	vB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	nC = *(*int32)(unsafe.Add(a, uint32(vB)+72))
	if nC == 0 {
		goto gC
	}
	vC = m.T0[nC].(func(*base.Module, int32, int32) int32)(m, l0, nB)
	a = m.M
	bl = vC
gD:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bl
	if bl != 0 {
		goto gE
	}
	bp = ag
	bq = i
	br = bk
	bs = 670
	bt = 0
	bu = A
	goto f
gC:
	vD = m.Env.PyObject_GetAttr(m, l0, nB)
	a = m.M
	bl = vD
	goto gD
gE:
	vE = m.G1
	nD = *(*int32)(unsafe.Add(a, uint32(vE)+uint32(_consts[120])))
	vF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	nE = *(*int32)(unsafe.Add(a, uint32(vF)+72))
	if nE == 0 {
		goto gF
	}
	vG = m.T0[nE].(func(*base.Module, int32, int32) int32)(m, l0, nD)
	a = m.M
	bm = vG
gG:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bm
	if bm != 0 {
		goto gH
	}
	bp = ag
	bq = i
	br = bk
	bs = 671
	bt = 0
	bu = A
	goto f
gF:
	vH = m.Env.PyObject_GetAttr(m, l0, nD)
	a = m.M
	bm = vH
	goto gG
gH:
	vI = m.G1
	nF = *(*int32)(unsafe.Add(a, uint32(vI)+uint32(_consts[158])))
	vJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	nG = *(*int32)(unsafe.Add(a, uint32(vJ)+72))
	if nG == 0 {
		goto gI
	}
	vK = m.T0[nG].(func(*base.Module, int32, int32) int32)(m, l1, nF)
	a = m.M
	aM = vK
gJ:
	if aM != 0 {
		goto gK
	}
	bp = ag
	bq = i
	br = bk
	bs = 672
	bt = 0
	bu = A
	goto f
gI:
	vL = m.Env.PyObject_GetAttr(m, l1, nF)
	a = m.M
	aM = vL
	goto gJ
gK:
	vM = m.G1
	nH = *(*int32)(unsafe.Add(a, uint32(vM)+uint32(_consts[159])))
	vN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	nI = *(*int32)(unsafe.Add(a, uint32(vN)+72))
	if nI == 0 {
		goto gL
	}
	vO = m.T0[nI].(func(*base.Module, int32, int32) int32)(m, l1, nH)
	a = m.M
	bn = vO
gM:
	if bn != 0 {
		goto gN
	}
	bp = ag
	bq = i
	br = bk
	bs = 673
	bt = aM
	bu = A
	goto f
gL:
	vP = m.Env.PyObject_GetAttr(m, l1, nH)
	a = m.M
	bn = vP
	goto gM
gN:
	vQ = *(*int32)(unsafe.Add(a, uint32(A)+4))
	vR = m.G12
	if vQ == vR {
		goto gO
	}
	fp = 0
	bW = A
	nN = -2147483647
	nO = eS
gP:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fp
	vS = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(vS)+uint32(_consts[160])))
	if bo != 0 {
		goto gQ
	}
	bp = ag
	bq = i
	br = bn
	bs = fn
	bt = aM
	bu = bW
	goto f
gO:
	dH = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dH
	fo = *(*int32)(unsafe.Add(a, uint32(A)+8))
	nJ = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < nJ {
		goto gR
	}
	*(*int32)(unsafe.Add(a, uint32(dH))) = nJ + 1
gR:
	nK = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < nK {
		goto gS
	}
	*(*int32)(unsafe.Add(a, uint32(fo))) = nK + 1
gS:
	nL = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < nL {
		goto cG
	}
	nM = nL + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = nM
	if nM != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
cG:
	fp = dH
	bW = fo
	nN = 2
	nO = b + 64
	goto gP
gQ:
	nP = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < nP {
		goto gT
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = nP + 1
gT:
	cG = m.Env.PyObject_Vectorcall(m, bW, nO, nN, bo)
	a = m.M
	Fn6522(m, fp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	nQ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < nQ {
		goto cH
	}
	nR = nQ + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = nR
	if nR != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
cH:
	nS = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < nS {
		goto cI
	}
	nT = nS + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = nT
	if nT != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	nU = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < nU {
		goto cJ
	}
	nV = nU + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = nV
	if nV != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	nW = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < nW {
		goto cK
	}
	nX = nW + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = nX
	if nX != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
cK:
	nY = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < nY {
		goto cL
	}
	nZ = nY + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = nZ
	if nZ != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
cL:
	n0 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < n0 {
		goto cM
	}
	n1 = n0 + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = n1
	if n1 != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
cM:
	n2 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < n2 {
		goto cN
	}
	n3 = n2 + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = n3
	if n3 != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
cN:
	if cG != 0 {
		goto gf
	}
	dI = 0
	bp = dI
	bq = i
	br = dI
	bs = fn
	bt = dI
	bu = dI
	goto f
gg:
	cH = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(i)+12))
	n5 = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < n5 {
		goto gU
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = n5 + 1
gU:
	n6 = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < n6 {
		goto gV
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = n6 + 1
gV:
	fq = 3
	fr = b + 64
	n7 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < n7 {
		cJ = cI
		bv = cH
		dJ = fq
		dK = fr
		goto aQ
	}
	n8 = n7 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = n8
	if n8 != 0 {
		cJ = cI
		bv = cH
		dJ = fq
		dK = fr
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	cJ = cI
	bv = cH
	dJ = fq
	dK = fr
	goto aQ
gh:
	vX = m.G1
	od = *(*int32)(unsafe.Add(a, uint32(vX)+uint32(_consts[150])))
	vY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	oe = *(*int32)(unsafe.Add(a, uint32(vY)+76))
	if oe == 0 {
		goto gW
	}
	vZ = m.T0[oe].(func(*base.Module, int32, int32, int32) int32)(m, l0, od, bw)
	a = m.M
	of = vZ
gX:
	og = 0
	if of < og {
		ov = og
		goto cw
	}
	oh = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < oh {
		goto cO
	}
	oi = oh + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = oi
	if oi != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
cO:
	oj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = oj
	v1 = m.G1
	ok = *(*int32)(unsafe.Add(a, uint32(v1)+uint32(_consts[161])))
	v2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ol = *(*int32)(unsafe.Add(a, uint32(v2)+76))
	if ol == oj {
		goto gY
	}
	v3 = m.G18
	v4 = m.T0[ol].(func(*base.Module, int32, int32, int32) int32)(m, l0, ok, v3)
	a = m.M
	om = v4
gZ:
	on = 0
	if on <= om {
		goto g0
	}
	u = on
	v = 677
	goto b
gW:
	v0 = m.Env.PyObject_SetAttr(m, l0, od, bw)
	a = m.M
	of = v0
	goto gX
gY:
	v5 = m.G18
	v6 = m.Env.PyObject_SetAttr(m, l0, ok, v5)
	a = m.M
	om = v6
	goto gZ
g0:
	v7 = m.G18
	if l4 == v7 {
		goto cP
	}
	v8 = m.G17
	if l4 == v8 {
		goto cP
	}
	v9 = m.G5
	if l4 != v9 {
		goto g1
	}
cP:
	wa = m.G18
	oq = base.B2i32(l4 == wa)
g2:
	if oq == 0 {
		goto cQ
	}
	or = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < or {
		goto g3
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = or + 1
g3:
	fs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fs
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l0
	wb = m.G1
	wc = *(*int32)(unsafe.Add(a, uint32(wb)+uint32(_consts[162])))
	cK = m.Env.PyObject_VectorcallMethod(m, wc, b+64, int32(-2147483647), fs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cK
	Fn6522(m, l0)
	a = m.M
	if cK != 0 {
		goto g4
	}
	u = fs
	v = 680
	goto b
g1:
	oo = 0
	op = m.Env.PyObject_IsTrue(m, l4)
	a = m.M
	if oo <= op {
		oq = op
		goto g2
	}
	u = oo
	v = 679
	goto b
cQ:
	wd = m.G18
	ou = *(*int32)(unsafe.Add(a, uint32(wd)))
	if 1073741823 < ou {
		goto g5
	}
	we = m.G18
	*(*int32)(unsafe.Add(a, uint32(we))) = ou + 1
g5:
	Fn6522(m, 0)
	a = m.M
	wf = m.G18
	W = D
	aQ = wf
	X = c
	Y = d
	Z = e
	aa = z
	goto e
g4:
	os = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < os {
		goto cR
	}
	ot = os + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = ot
	if ot != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	goto cQ
aB:
	ws = m.Env.PyErr_GivenExceptionMatches(m, f, g)
	a = m.M
	dQ = ws
	goto aA
b3:
	if oM&67108864 == 0 {
		goto aB
	}
	fx = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 1 <= fx {
		goto g6
	}
	fD = 0
cS:
	dQ = fD
	goto aA
h:
	oS = cL
	goto e7
e5:
	fw = f
g7:
	if fw == 0 {
		goto g8
	}
	oR = *(*int32)(unsafe.Add(a, uint32(fw)+128))
	if oR != g {
		fw = oR
		goto g7
	}
	cL = oN
	goto h
e6:
	fu = ft + 16
	fv = oO + -1
g9:
	oP = *(*int32)(unsafe.Add(a, uint32(fu)))
	oQ = base.B2i32(oP == g)
	if oP == g {
		cL = oQ
		goto h
	}
	if fv != 0 {
		fu = fu + 4
		fv = fv + -1
		goto g9
	}
	cL = oQ
	goto h
g8:
	wl = m.G24
	cL = base.B2i32(g == wl)
	goto h
g6:
	fy = g + 16
	oT = fx
ha:
	wm = *(*int32)(unsafe.Add(a, uint32(fy)))
	if f == wm {
		goto hb
	}
	oU = oT + -1
	if oU != 0 {
		fy = fy + 4
		oT = oU
		goto ha
	}
	fz = 0
hc:
	bX = *(*int32)(unsafe.Add(a, uint32(g+16+fz<<2)))
	wn = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	wo = *(*int32)(unsafe.Add(a, uint32(wn)+84))
	if -1 < wo {
		goto i
	}
	wp = int32(*(*uint8)(unsafe.Add(a, uint32(bX)+87)))
	if wp&64 == 0 {
		goto i
	}
	dP = 1
	if f == bX {
		cM = dP
		goto j
	}
	fA = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if fA == 0 {
		goto hd
	}
	oV = *(*int32)(unsafe.Add(a, uint32(fA)+8))
	if oV < 1 {
		goto i
	}
	fB = fA + 16
	oW = oV
he:
	wq = *(*int32)(unsafe.Add(a, uint32(fB)))
	if wq == bX {
		cM = dP
		goto j
	}
	oX = oW + -1
	if oX == 0 {
		goto i
	}
	fB = fB + 4
	oW = oX
	goto he
hb:
	fD = 1
	goto cS
j:
	fD = cM
	goto cS
hf:
	cM = 0
	goto j
i:
	oZ = fz + 1
	if oZ != fx {
		fz = oZ
		goto hc
	}
	goto hf
hd:
	fC = f
hg:
	if fC == 0 {
		goto hh
	}
	oY = *(*int32)(unsafe.Add(a, uint32(fC)+128))
	if oY != bX {
		fC = oY
		goto hg
	}
	cM = dP
	goto j
hh:
	wr = m.G24
	if bX == wr {
		cM = dP
		goto j
	}
	goto i
e8:
	o9 = m.G1
	Fn6546(m, o9+16740, 628, o9+2985)
	a = m.M
	Fn6679(m, aB, b+160, b+172, b+168)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+172))
	pa = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < pa {
		goto hi
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = pa + 1
hi:
	wv = m.G18
	if l3 == wv {
		goto cT
	}
	ww = m.G17
	if l3 == ww {
		goto cT
	}
	wx = m.G5
	if l3 != wx {
		goto hj
	}
cT:
	wy = m.G18
	pd = base.B2i32(l3 == wy)
hk:
	if pd == 0 {
		goto hl
	}
	wz = m.Env.PyThreadState_Get(m)
	a = m.M
	wA = *(*int32)(unsafe.Add(a, uint32(b)+160))
	wB = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn6569(m, wz, wA, k, wB)
	a = m.M
	dS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dS
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dS
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dS
	d2 = 631
	d3 = dS
aR:
	p4 = 0
	bB = p4
	bC = p4
	d4 = d2
	bD = d3
aS:
	cQ = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bE
	if bC == bE {
		goto aT
	}
	p5 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < p5 {
		goto aT
	}
	p6 = p5 + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = p6
	if p6 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
aT:
	if bB == 0 {
		goto aU
	}
	p7 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < p7 {
		goto aU
	}
	p8 = p7 + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = p8
	if p8 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
aU:
	if bD == 0 {
		goto aV
	}
	p9 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < p9 {
		goto aV
	}
	qa = p9 + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = qa
	if qa != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
aV:
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if d5 == 0 {
		goto aW
	}
	qb = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < qb {
		goto aW
	}
	qc = qb + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = qc
	if qc != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
aW:
	qd = *(*int32)(unsafe.Add(a, uint32(cQ)+92))
	ar = *(*int32)(unsafe.Add(a, uint32(qd)))
	xe = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(qd))) = xe
	fO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fO
	if ar == fO {
		goto hm
	}
	xf = m.G5
	if ar != xf {
		goto hn
	}
hm:
	if ar == 0 {
		goto aX
	}
	qe = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < qe {
		goto aX
	}
	qf = qe + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = qf
	if qf != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aX:
	qi = 0
	fR = fO
	bZ = qi
	b0 = qi
ho:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fR
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b0
	Fn6679(m, cQ, b+116, b+120, b+124)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	qj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < qj {
		goto cU
	}
	qk = qj + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = qk
	if qk != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
cU:
	ql = *(*int32)(unsafe.Add(a, uint32(cQ)+92))
	d6 = *(*int32)(unsafe.Add(a, uint32(ql)))
	*(*int32)(unsafe.Add(a, uint32(ql))) = fR
	if d6 == 0 {
		goto aY
	}
	qm = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < qm {
		goto aY
	}
	qn = qm + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = qn
	if qn != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
aY:
	if bZ == 0 {
		goto aZ
	}
	qo = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < qo {
		goto aZ
	}
	qp = qo + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = qp
	if qp != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
aZ:
	if b0 == 0 {
		goto a0
	}
	qq = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < qq {
		goto a0
	}
	qr = qq + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = qr
	if qr != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
a0:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if d8 == 0 {
		goto cV
	}
	xg = *(*int32)(unsafe.Add(a, uint32(d8)+20))
	if xg == b1 {
		goto cV
	}
	xh = m.Env.PyException_SetTraceback(m, d8, b1)
	a = m.M
cV:
	d9 = *(*int32)(unsafe.Add(a, uint32(cQ)+88))
	*(*int32)(unsafe.Add(a, uint32(cQ)+88)) = d8
	if d9 == 0 {
		goto a1
	}
	qs = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < qs {
		goto a1
	}
	qt = qs + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = qt
	if qt != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
a1:
	if d7 == 0 {
		goto a2
	}
	qu = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < qu {
		goto a2
	}
	qv = qu + -1
	*(*int32)(unsafe.Add(a, uint32(d7))) = qv
	if qv != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, d7)
	a = m.M
a2:
	if b1 == 0 {
		goto a3
	}
	qw = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < qw {
		goto a3
	}
	qx = qw + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = qx
	if qx != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
a3:
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cS
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cS
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cS
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cS
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cS
	qy = b + 136
	qz = d4
	goto b2
hj:
	pb = 0
	pc = m.Env.PyObject_IsTrue(m, l3)
	a = m.M
	if pb <= pc {
		pd = pc
		goto hk
	}
	d2 = 630
	d3 = pb
	goto aR
hl:
	pe = m.G1
	wC = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[115])))
	fF = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[125])))
	wD = *(*int32)(unsafe.Add(a, uint32(fF)+12))
	cN = m.Env.X_PyDict_GetItem_KnownHash(m, wC, fF, wD)
	a = m.M
	if cN == 0 {
		goto hp
	}
	pf = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < pf {
		F = cN
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = pf + 1
	F = cN
cW:
	wH = m.G1
	pi = *(*int32)(unsafe.Add(a, uint32(wH)+uint32(_consts[126])))
	wI = *(*int32)(unsafe.Add(a, uint32(k)+4))
	pj = *(*int32)(unsafe.Add(a, uint32(wI)+72))
	if pj == 0 {
		goto hq
	}
	wJ = m.T0[pj].(func(*base.Module, int32, int32) int32)(m, k, pi)
	a = m.M
	bY = wJ
hr:
	fG = 0
	dT = 632
	if bY == fG {
		goto cX
	}
	pk = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < pk {
		goto cY
	}
	pl = pk + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = pl
	if pl != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
cY:
	wL = m.G5
	if bY == wL {
		goto hs
	}
	wM = m.G1
	pm = *(*int32)(unsafe.Add(a, uint32(wM)+uint32(_consts[126])))
	wN = *(*int32)(unsafe.Add(a, uint32(k)+4))
	pn = *(*int32)(unsafe.Add(a, uint32(wN)+72))
	if pn == 0 {
		goto ht
	}
	wO = m.T0[pn].(func(*base.Module, int32, int32) int32)(m, k, pm)
	a = m.M
	w = wO
hu:
	if w == 0 {
		goto cX
	}
	fH = *(*int32)(unsafe.Add(a, uint32(w)+4))
	wQ = m.G27
	if fH != wQ {
		goto hv
	}
	po = *(*int32)(unsafe.Add(a, uint32(w)))
	if po <= 1073741823 {
		goto hw
	}
	ah = w
a4:
	w3 = m.G1
	pr = *(*int32)(unsafe.Add(a, uint32(w3)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = pr
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = pr
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ah
	w4 = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	ps = 2
	pt = w4 + ps
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = pt
	pu = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	dW = Fn6649(m, b+144, 3, pt, pu<<25>>31+int32(uint32(pu)>>(uint(ps)%32))&7)
	a = m.M
	if dW == 0 {
		bB = fG
		bC = F
		d4 = dT
		bD = ah
		goto aS
	}
	pv = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < pv {
		aN = dW
		goto q
	}
	pw = pv + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = pw
	if pw != 0 {
		aN = dW
		goto q
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	aN = dW
q:
	w5 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	w6 = m.G12
	if w5 == w6 {
		goto hx
	}
	bA = F
	dX = dr
	aO = 0
	dY = -2147483646
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aO
	pE = 0
	w7 = Fn6537(m, bA, dX, dY, pE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = w7
	if aO == pE {
		goto a6
	}
	pF = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < pF {
		goto a6
	}
	pG = pF + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = pG
	if pG != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
a6:
	pH = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < pH {
		goto cZ
	}
	pI = pH + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = pI
	if pI != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
cZ:
	pJ = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < pJ {
		goto c0
	}
	pK = pJ + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = pK
	if pK != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
c0:
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if dZ != 0 {
		goto hy
	}
	d2 = dT
	d3 = 0
	goto aR
c1:
	d2 = 632
	d3 = 0
	goto aR
hp:
	pg = m.Env.PyErr_Occurred(m)
	a = m.M
	if pg == 0 {
		goto hz
	}
	wE = m.G22
	wF = *(*int32)(unsafe.Add(a, uint32(wE)))
	wG = m.Env.PyErr_GivenExceptionMatches(m, pg, wF)
	a = m.M
	if wG == 0 {
		goto c1
	}
	m.Env.PyErr_Clear(m)
	a = m.M
hz:
	ph = Fn6549(m, fF)
	a = m.M
	if ph == 0 {
		goto c1
	}
	F = ph
	goto cW
hq:
	wK = m.Env.PyObject_GetAttr(m, k, pi)
	a = m.M
	bY = wK
	goto hr
cX:
	bB = fG
	bC = F
	d4 = dT
	bD = 0
	goto aS
hs:
	px = m.G5
	py = *(*int32)(unsafe.Add(a, uint32(px)))
	if 1073741823 < py {
		aN = px
		goto q
	}
	pz = m.G5
	*(*int32)(unsafe.Add(a, uint32(pz))) = py + 1
	aN = pz
	goto q
ht:
	wP = m.Env.PyObject_GetAttr(m, k, pm)
	a = m.M
	w = wP
	goto hu
c2:
	if 1073741823 < fI {
		ah = dV
		goto a4
	}
	pq = fI + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = pq
	if pq != 0 {
		ah = dV
		goto a4
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	ah = dV
	goto a4
hv:
	wR = m.G26
	if fH != wR {
		goto hA
	}
	wS = m.G26
	wT = *(*int32)(unsafe.Add(a, uint32(wS)+44))
	wU = m.T0[wT].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	dU = wU
c3:
	if dU != 0 {
		goto hB
	}
	bB = w
	bC = F
	d4 = dT
	bD = 0
	goto aS
hw:
	pp = po + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = pp
	dV = w
	fI = pp
	goto c2
hA:
	wV = m.G10
	if fH == wV {
		wW = m.G10
		wX = *(*int32)(unsafe.Add(a, uint32(wW)+44))
		wY = m.T0[wX].(func(*base.Module, int32) int32)(m, w)
		a = m.M
		dU = wY
		goto c3
	}
	wZ = m.G1
	w0 = *(*int32)(unsafe.Add(a, uint32(wZ)+uint32(_consts[128])))
	w1 = m.Env.PyObject_Format(m, w, w0)
	a = m.M
	dU = w1
	goto c3
hB:
	w2 = *(*int32)(unsafe.Add(a, uint32(w)))
	dV = dU
	fI = w2
	goto c2
hx:
	cO = *(*int32)(unsafe.Add(a, uint32(F)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(F)+12))
	pA = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < pA {
		goto hC
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = pA + 1
hC:
	pB = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < pB {
		goto hD
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = pB + 1
hD:
	fJ = 3
	fK = b + 64
	pC = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < pC {
		bA = cO
		dX = fK
		aO = cP
		dY = fJ
		goto a5
	}
	pD = pC + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = pD
	if pD != 0 {
		bA = cO
		dX = fK
		aO = cP
		dY = fJ
		goto a5
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	bA = cO
	dX = fK
	aO = cP
	dY = fJ
	goto a5
hy:
	pL = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < pL {
		goto c4
	}
	pM = pL + -1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = pM
	if pM != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	w8 = m.G17
	pN = *(*int32)(unsafe.Add(a, uint32(w8)))
	if 1073741823 < pN {
		goto hE
	}
	w9 = m.G17
	*(*int32)(unsafe.Add(a, uint32(w9))) = pN + 1
hE:
	fL = *(*int32)(unsafe.Add(a, uint32(b)+172))
	pO = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < pO {
		goto c5
	}
	pP = pO + -1
	*(*int32)(unsafe.Add(a, uint32(fL))) = pP
	if pP != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, fL)
	a = m.M
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	fM = *(*int32)(unsafe.Add(a, uint32(b)+168))
	pQ = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < pQ {
		goto c6
	}
	pR = pQ + -1
	*(*int32)(unsafe.Add(a, uint32(fM))) = pR
	if pR != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, fM)
	a = m.M
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	fN = *(*int32)(unsafe.Add(a, uint32(b)+160))
	pS = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < pS {
		goto c7
	}
	pT = pS + -1
	*(*int32)(unsafe.Add(a, uint32(fN))) = pT
	if pT != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, fN)
	a = m.M
c7:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	pU = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < pU {
		goto c8
	}
	pV = pU + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = pV
	if pV != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
c8:
	pW = *(*int32)(unsafe.Add(a, uint32(aB)+92))
	d0 = *(*int32)(unsafe.Add(a, uint32(pW)))
	*(*int32)(unsafe.Add(a, uint32(pW))) = a1
	pX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = pX
	if d0 == pX {
		goto a7
	}
	pY = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < pY {
		goto a7
	}
	pZ = pY + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = pZ
	if pZ != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
a7:
	if y == 0 {
		goto a8
	}
	p0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < p0 {
		goto a8
	}
	p1 = p0 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = p1
	if p1 != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
a8:
	d1 = 0
	xa = m.G17
	if x == 0 {
		W = 0
		aQ = xa
		X = c
		Y = d
		Z = e
		aa = d1
		goto e
	}
	p2 = *(*int32)(unsafe.Add(a, uint32(x)))
	xb = m.G17
	if !(p2 <= 1073741823) {
		W = 0
		aQ = xb
		X = c
		Y = d
		Z = e
		aa = d1
		goto e
	}
	p3 = p2 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = p3
	xc = m.G17
	if p3 != 0 {
		W = 0
		aQ = xc
		X = c
		Y = d
		Z = e
		aa = d1
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	xd = m.G17
	W = 0
	aQ = xd
	X = c
	Y = d
	Z = e
	aa = d1
	goto e
hn:
	fP = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	qg = *(*int32)(unsafe.Add(a, uint32(fP)))
	if 1073741823 < qg {
		goto hF
	}
	*(*int32)(unsafe.Add(a, uint32(fP))) = qg + 1
hF:
	cR = *(*int32)(unsafe.Add(a, uint32(ar)+20))
	if cR != 0 {
		goto hG
	}
	fQ = 0
c9:
	fR = ar
	bZ = fP
	b0 = fQ
	goto ho
hG:
	qh = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < qh {
		fQ = cR
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = qh + 1
	fQ = cR
	goto c9
}
