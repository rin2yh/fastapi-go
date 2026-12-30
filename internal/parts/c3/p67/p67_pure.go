//go:build !arm64 && !amd64

package p67

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p66"
	"unsafe"
)

func Fn711(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dW, b, bs, dX, al, bt, aJ, bu, aK, bv, dY, dZ, aL, bw, aM, bx int32
	var am, d0, d1, d2, d3, d4, by, aN, aO, bz, d5, bA, bB, aP, J, K int32
	var d6, d7, d8, d9, bC, ea, c, bD, eb, ec, bE, ed, bF, ee, ef, j int32
	var eg, an, aQ, bG, eh, aR, ei, V, bH, bI, ej, ek, el, em, en, bJ int32
	var k, eo, bK, ep, bL, eq, er, B, es, bM, bN, bO, bP, et, bQ, bR int32
	var bS, bT, eu, aS, bU, ev, ew, d, ex, bV, ey, bW, ez, aT, aU, bX int32
	var g, eA, eB, eC, eD, bY, eE, ao, aV, bZ, b0, b1, b2, W, eF, b3 int32
	var aW, aX, aY, eG, eH, aZ, b4, eI, eJ, eK, b5, eL, b6, eM, eN, l int32
	var eO, ap, aq, b7, eP, a0, eQ, X, b8, b9, eR, eS, eT, eU, eV, ca int32
	var n, eW, cb, eX, cc, eY, eZ, C, e0, cd, ce, cf, cg, e1, ch, ci int32
	var cj, ck, e2, a1, cl, e3, e4, ar, e5, cm, e6, cn, e7, e8, e9, Y int32
	var fa, Z, co, fb, cp, fc, cq, fd, fe, o, ff, as, at, cr, fg, a2 int32
	var fh, aa, cs, ct, fi, fj, fk, fl, fm, cu, p, fn, cv, fo, cw, fp int32
	var fq, D, fr, a3, a4, a5, a6, a7, cx, cy, cz, cA, cB, fs, cC, cD int32
	var cE, cF, ft, a8, cG, fu, fv, e, fw, cH, fx, cI, fy, a9, ba, cJ int32
	var h, fz, fA, fB, fC, cK, fD, au, bb, cL, cM, cN, cO, ab, fE, cP int32
	var bc, bd, be, fF, fG, bf, cQ, fH, fI, cR, cS, fJ, cT, cU, fK, fL int32
	var fM, fN, fO, bg, fP, fQ, L, cV, fR, bh, E, cW, cX, cY, cZ, N int32
	var O, P, c0, bi, fS, fT, Q, c1, fU, bj, F, c2, c3, q, f, c4 int32
	var bk, fV, fW, c5, c6, av, c7, c8, c9, da, r, bl, G, bm, bn, fX int32
	var fY, s, fZ, db, f0, dc, f1, f2, i, dd, de, df, f3, dg, f4, dh int32
	var f5, f6, H, f7, f8, bo, bp, di, dj, dk, dl, aw, dm, dn, R, f9 int32
	var I, do, ac, dp, dq, dr, ds, dt, du, bq, dv, dw, dx, dy, dz, dA int32
	var dB, dC, br, ax, ay, dD, ad, ae, af, ag, ah, dE, dF, dG, az, aA int32
	var aB, aC, aD, dH, t, u, v, w, x, y, z, dI, S, A, T, U int32
	var dJ, dK, dL, dM, aE, dN, dO, aF, dP, dQ, ai, aG, ga, gb, gc, aH int32
	var dR, dS, aI, dT, dU, dV, aj, ak int32
	var gd int64
	_, _ = d2, gc
	dW = m.G0
	b = dW - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	bs = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dX
	gd = *(*int64)(unsafe.Add(a, uint32(bs)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gd
	if l3 == 0 {
		goto z
	}
	al = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if al < 0 {
		goto g
	}
	if al == 0 {
		goto z
	}
	bt = l1 + l2<<2
	switch l2 {
	case 0:
		goto ah
	case 1:
		goto A
	case 2:
		goto ai
	default:
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = am + 56001
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = am + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = am + 18628
	d0 = m.G13
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = m.Env.PyErr_Format(m, d1, am+88888, b)
	a = m.M
h:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aI == 0 {
		goto n
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dT {
		goto n
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dU
	if dU != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
n:
	dV = m.G1
	Fn363(m, dV+55965, 1044, dV+1587)
	a = m.M
	aj = b
	ak = 0
i:
	m.G0 = aj + 80
	return ak
g:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aH == 0 {
		goto h
	}
	dR = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dR {
		goto h
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dS
	if dS != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	goto h
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aG + 56001
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aG + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aG + 18628
	ga = m.G13
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	gc = m.Env.PyErr_Format(m, gb, aG+88888, b+32)
	a = m.M
	goto g
ak:
	ai = J + 2
	goto d
al:
	ai = J + 3
	goto d
j:
	ea = m.G5
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bD = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < bD {
		goto am
	}
	eb = m.G5
	*(*int32)(unsafe.Add(a, uint32(eb))) = bD + 1
am:
	ec = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[2])))
	ed = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(ed)+72))
	if bF == 0 {
		goto an
	}
	ee = m.T0[bF].(func(*base.Module, int32, int32) int32)(m, c, bE)
	a = m.M
	j = ee
ao:
	eg = m.G5
	an = 1051
	if j != 0 {
		goto ap
	}
	aQ = 0
	ad = eg
	ae = aQ
	af = aQ
	ag = aQ
	ah = an
k:
	dE = 0
	t = ad
	u = dE
	v = ae
	w = af
	x = ag
	y = ah
	z = dE
b:
	Fn315(m, u)
	a = m.M
	Fn315(m, w)
	a = m.M
	Fn315(m, v)
	a = m.M
	Fn315(m, x)
	a = m.M
	dI = m.G1
	Fn363(m, dI+55965, y, dI+1587)
	a = m.M
	S = t
	A = b
	T = 0
	U = z
B:
	if S == 0 {
		goto o
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dJ {
		goto o
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dK
	if dK != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
o:
	if U == 0 {
		goto p
	}
	dL = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dL {
		goto p
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dM
	if dM != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
p:
	aE = *(*int32)(unsafe.Add(a, uint32(A)+56))
	if aE == 0 {
		goto q
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dN {
		goto q
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dO
	if dO != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
q:
	aF = *(*int32)(unsafe.Add(a, uint32(A)+60))
	if aF == 0 {
		aj = A
		ak = T
		goto i
	}
	dP = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dP {
		aj = A
		ak = T
		goto i
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dQ
	if dQ != 0 {
		aj = A
		ak = T
		goto i
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	aj = A
	ak = T
	goto i
C:
	by = (2 - l2) & 3
	if by == 0 {
		aP = l2
		goto aq
	}
	aN = l2
	aO = b + 56 + l2<<2
	bz = by
ar:
	d5 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if d5 == 0 {
		ai = aN
		goto d
	}
	bA = aN + 1
	bB = bz + -1
	if bB != 0 {
		aN = bA
		aO = aO + 4
		bz = bB
		goto ar
	}
	aP = bA
aq:
	if uint32(l2+1) < 3 {
		goto j
	}
	J = aP
	K = b + 56 + aP<<2
as:
	d6 = *(*int32)(unsafe.Add(a, uint32(K)))
	if d6 == 0 {
		ai = J
		goto d
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(K+4)))
	if d7 != 0 {
		goto at
	}
	ai = J + 1
	goto d
ah:
	d3 = m.G1
	d4 = Fn574(m, l3, bt, b+64, b+56, l2, al, d3+56001)
	a = m.M
	if d4 < 0 {
		goto g
	}
	goto C
z:
	if l2 != 2 {
		goto aj
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	bw = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bw {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bw + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bx {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bx + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aM
	goto j
A:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	bv = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bv {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bv + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aK
	dY = m.G1
	dZ = Fn574(m, l3, bt, b+64, b+56, l2, al, dY+56001)
	a = m.M
	if dZ < 0 {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto C
ai:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bu {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bu + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aJ
	goto A
at:
	d8 = *(*int32)(unsafe.Add(a, uint32(K+8)))
	if d8 == 0 {
		goto ak
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(K+12)))
	if d9 == 0 {
		goto al
	}
	bC = J + 4
	if bC != 2 {
		J = bC
		K = K + 16
		goto as
	}
	goto j
an:
	ef = m.Env.PyObject_GetAttr(m, c, bE)
	a = m.M
	j = ef
	goto ao
l:
	dH = 0
	t = az
	u = aA
	v = aB
	w = dH
	x = aC
	y = aD
	z = dH
	goto b
D:
	dG = 0
	az = dF
	aA = j
	aB = dG
	aC = dG
	aD = an
	goto l
ap:
	bG = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[3])))
	aR = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[4])))
	ei = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, eh, aR, ei)
	a = m.M
	if V == 0 {
		goto ay
	}
	bH = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bH {
		k = V
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bH + 1
	k = V
E:
	eo = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[5])))
	ep = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(ep)+72))
	if bL == 0 {
		goto az
	}
	eq = m.T0[bL].(func(*base.Module, int32, int32) int32)(m, k, bK)
	a = m.M
	B = eq
aA:
	es = m.G5
	if B != 0 {
		goto aB
	}
	a3 = es
	a4 = j
	a5 = k
	a6 = 0
	a7 = an
F:
	cx = 0
	t = a3
	u = a4
	v = cx
	w = a5
	x = a6
	y = a7
	z = cx
	goto b
ay:
	bI = m.Env.PyErr_Occurred(m)
	a = m.M
	if bI == 0 {
		goto aC
	}
	ej = m.G15
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = m.G5
	em = m.Env.PyErr_GivenExceptionMatches(m, bI, ek)
	a = m.M
	if em == 0 {
		dF = el
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aC:
	en = m.G5
	bJ = Fn366(m, aR)
	a = m.M
	if bJ == 0 {
		dF = en
		goto D
	}
	k = bJ
	goto E
az:
	er = m.Env.PyObject_GetAttr(m, k, bK)
	a = m.M
	B = er
	goto aA
m:
	dD = 0
	t = r
	u = dD
	v = ax
	w = dD
	x = ay
	y = bm
	z = G
	goto b
G:
	ax = 0
	ay = bq
	goto m
aD:
	br = 0
	t = q
	u = br
	v = br
	w = br
	x = c5
	y = 1062
	z = f
	goto b
r:
	if bl != 0 {
		goto aE
	}
	bm = 1063
	bn = 0
	fX = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[6])))
	s = Fn350(m, fY)
	a = m.M
	if s != 0 {
		goto aF
	}
	ax = bn
	ay = 0
	goto m
H:
	ad = c7
	ae = c8
	af = 0
	ag = c9
	ah = da
	goto k
a:
	c4 = m.G11
	bk = base.B2i32(f == c4)
	if f == c4 {
		av = bk
		goto s
	}
	fV = m.G12
	if f == fV {
		av = bk
		goto s
	}
	fW = m.G5
	if f == fW {
		av = bk
		goto s
	}
	c5 = 0
	c6 = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if c6 < c5 {
		goto aD
	}
	av = c6
s:
	r = q
	bl = av
	G = f
	goto r
e:
	c2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c2 {
		q = d
		f = F
		goto a
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c3
	if c3 != 0 {
		q = d
		f = F
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	q = d
	f = F
	goto a
I:
	if bj == 0 {
		c7 = d
		c8 = g
		c9 = aU
		da = aT
		goto H
	}
	F = bj
	goto e
J:
	fU = m.Env.PyObject_RichCompare(m, g, d, int32(2))
	a = m.M
	bj = fU
	goto I
t:
	c1 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < c1 {
		F = Q
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = c1 + 1
	F = Q
	goto e
u:
	fT = m.G12
	Q = fT
	goto t
v:
	fS = m.G11
	if bi == 0 {
		Q = fS
		goto t
	}
	goto u
c:
	c0 = 0
	ad = N
	ae = c0
	af = c0
	ag = O
	ah = P
	goto k
K:
	az = cZ
	aA = l
	aB = 0
	aC = aq
	aD = ap
	goto l
L:
	ad = cY
	ae = 0
	af = o
	ag = at
	ah = as
	goto k
f:
	cW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cW {
		q = e
		f = E
		goto a
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cX
	if cX != 0 {
		q = e
		f = E
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	q = e
	f = E
	goto a
M:
	if bh == 0 {
		c7 = e
		c8 = h
		c9 = ba
		da = a9
		goto H
	}
	E = bh
	goto f
N:
	fR = m.Env.PyObject_RichCompare(m, h, e, int32(2))
	a = m.M
	bh = fR
	goto M
w:
	cV = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cV {
		E = L
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = cV + 1
	E = L
	goto f
x:
	fQ = m.G12
	L = fQ
	goto w
y:
	fP = m.G11
	if bg == 0 {
		L = fP
		goto w
	}
	goto x
aG:
	fN = *(*int32)(unsafe.Add(a, uint32(h)+12))
	fO = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bg = fN - fO
	goto y
aH:
	fL = *(*int32)(unsafe.Add(a, uint32(g)+12))
	fM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bi = fL - fM
	goto v
aI:
	cy = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cy {
		goto O
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cz
	if cz != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
O:
	cA = 0
	cB = Fn594(m, o, D)
	a = m.M
	fs = m.G5
	if cB < cA {
		ad = fs
		ae = D
		af = o
		ag = cA
		ah = as
		goto k
	}
	cC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cC {
		goto P
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cD
	if cD != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
P:
	cE = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cE {
		goto Q
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cF
	if cF != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
Q:
	if cB == 0 {
		goto aJ
	}
	ft = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[7])))
	cG = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < cG {
		e = a8
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = cG + 1
	fu = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[7])))
	e = fv
aK:
	fw = m.G5
	cH = *(*int32)(unsafe.Add(a, uint32(fw)))
	if 1073741823 < cH {
		goto R
	}
	fx = m.G5
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(fx))) = cI
	if cI != 0 {
		goto R
	}
	fy = m.G5
	m.Env.X_Py_Dealloc(m, fy)
	a = m.M
R:
	a9 = 1059
	ba = 0
	cJ = m.Env.PyObject_Size(m, c)
	a = m.M
	if cJ == -1 {
		N = e
		O = ba
		P = a9
		goto c
	}
	h = m.Env.PyLong_FromSsize_t(m, cJ)
	a = m.M
	if h == 0 {
		N = e
		O = ba
		P = a9
		goto c
	}
	fz = m.G5
	if h != fz {
		goto aL
	}
	fA = m.G5
	fB = m.G11
	if e == fA {
		E = fB
		goto f
	}
	goto N
aB:
	bM = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bM {
		goto S
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bN
	if bN != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
S:
	bO = 0
	bP = m.Env.PySequence_Contains(m, B, j)
	a = m.M
	et = m.G5
	if bP < bO {
		az = et
		aA = j
		aB = B
		aC = bO
		aD = an
		goto l
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bQ {
		goto T
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bR
	if bR != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
T:
	bS = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bS {
		goto U
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bT
	if bT != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
U:
	if bP != 1 {
		goto aM
	}
	eu = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[8])))
	bU = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bU {
		d = aS
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bU + 1
	ev = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[8])))
	d = ew
aN:
	ex = m.G5
	bV = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < bV {
		goto V
	}
	ey = m.G5
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(ey))) = bW
	if bW != 0 {
		goto V
	}
	ez = m.G5
	m.Env.X_Py_Dealloc(m, ez)
	a = m.M
V:
	aT = 1053
	aU = 0
	bX = m.Env.PyObject_Size(m, c)
	a = m.M
	if bX == -1 {
		N = d
		O = aU
		P = aT
		goto c
	}
	g = m.Env.PyLong_FromSsize_t(m, bX)
	a = m.M
	if g == 0 {
		N = d
		O = aU
		P = aT
		goto c
	}
	eA = m.G5
	if g != eA {
		goto aO
	}
	eB = m.G5
	eC = m.G11
	if d == eB {
		F = eC
		goto e
	}
	goto J
aM:
	eK = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[2])))
	eL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(eL)+72))
	if b6 == 0 {
		goto aP
	}
	eM = m.T0[b6].(func(*base.Module, int32, int32) int32)(m, c, b5)
	a = m.M
	l = eM
aQ:
	eO = m.G5
	ap = 1054
	aq = 0
	if l == aq {
		N = eO
		O = aq
		P = ap
		goto c
	}
	b7 = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[3])))
	a0 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[4])))
	eQ = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, eP, a0, eQ)
	a = m.M
	if X == 0 {
		goto aR
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b8 {
		n = X
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = b8 + 1
	n = X
W:
	eW = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[9])))
	eX = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(eX)+72))
	if cc == 0 {
		goto aS
	}
	eY = m.T0[cc].(func(*base.Module, int32, int32) int32)(m, n, cb)
	a = m.M
	C = eY
aT:
	e0 = m.G5
	if C == 0 {
		az = e0
		aA = l
		aB = n
		aC = aq
		aD = ap
		goto l
	}
	cd = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cd {
		goto X
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ce
	if ce != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
X:
	cf = 0
	cg = Fn594(m, l, C)
	a = m.M
	e1 = m.G5
	if cg < cf {
		a3 = e1
		a4 = l
		a5 = C
		a6 = cf
		a7 = ap
		goto F
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ch {
		goto Y
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ci
	if ci != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Y:
	cj = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cj {
		goto Z
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ck
	if ck != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
Z:
	if cg == 0 {
		goto aU
	}
	e2 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[10])))
	cl = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < cl {
		ar = a1
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = cl + 1
	e3 = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[10])))
	ar = e4
aV:
	e5 = m.G5
	cm = *(*int32)(unsafe.Add(a, uint32(e5)))
	if 1073741823 < cm {
		goto aa
	}
	e6 = m.G5
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(e6))) = cn
	if cn != 0 {
		goto aa
	}
	e7 = m.G5
	m.Env.X_Py_Dealloc(m, e7)
	a = m.M
aa:
	e8 = m.Env.PyObject_Size(m, c)
	a = m.M
	e9 = m.G11
	Y = 0
	switch e8 + 1 {
	case 0:
		t = ar
		u = Y
		v = Y
		w = Y
		x = Y
		y = 1056
		z = Y
		goto b
	default:
	case 14, 17, 20:
		Z = e9
		goto aW
	}
	fa = m.G12
	Z = fa
aW:
	co = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < co {
		q = ar
		f = Z
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = co + 1
	q = ar
	f = Z
	goto a
aO:
	eD = m.G11
	if g == d {
		F = eD
		goto e
	}
	bY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eE = m.G26
	if bY != eE {
		goto aX
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ao != aV {
		goto aY
	}
	W = int32(uint32(ao) >> 3)
aZ:
	eF = m.G11
	if W == 0 {
		Q = eF
		goto t
	}
	if W == 1 {
		goto aH
	}
	b3 = W<<2 + 8
	aW = g + b3
	aX = W
	aY = d + b3
a0:
	eG = *(*int32)(unsafe.Add(a, uint32(aW)))
	eH = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = eG - eH
	if uint32(aX) < 2 {
		bi = aZ
		goto v
	}
	b4 = -4
	if aZ == 0 {
		aW = aW + b4
		aX = aX + -1
		aY = aY + b4
		goto a0
	}
	bi = aZ
	goto v
aX:
	eI = m.G27
	if bY != eI {
		goto J
	}
	eJ = Fn677(m, g, d)
	a = m.M
	bj = eJ
	goto I
aY:
	bZ = 3
	b0 = ao & bZ
	if b0 != aV&bZ {
		goto u
	}
	b1 = 3
	b2 = int32(uint32(ao) >> (uint(b1) % 32))
	if base.B2i32(b2-int32(uint32(aV)>>(uint(b1)%32)) != 0)&base.B2i32(b0 != 1) != 0 {
		goto u
	}
	W = b2
	goto aZ
aP:
	eN = m.Env.PyObject_GetAttr(m, c, b5)
	a = m.M
	l = eN
	goto aQ
aR:
	b9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b9 == 0 {
		goto a1
	}
	eR = m.G15
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	eT = m.G5
	eU = m.Env.PyErr_GivenExceptionMatches(m, b9, eS)
	a = m.M
	if eU == 0 {
		cZ = eT
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a1:
	eV = m.G5
	ca = Fn366(m, a0)
	a = m.M
	if ca == 0 {
		cZ = eV
		goto K
	}
	n = ca
	goto W
aS:
	eZ = m.Env.PyObject_GetAttr(m, n, cb)
	a = m.M
	C = eZ
	goto aT
aU:
	fb = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[2])))
	fc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(fc)+72))
	if cq == 0 {
		goto a2
	}
	fd = m.T0[cq].(func(*base.Module, int32, int32) int32)(m, c, cp)
	a = m.M
	o = fd
a3:
	ff = m.G5
	as = 1057
	at = 0
	if o == at {
		N = ff
		O = at
		P = as
		goto c
	}
	cr = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[3])))
	a2 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[4])))
	fh = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, fg, a2, fh)
	a = m.M
	if aa == 0 {
		goto a4
	}
	cs = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cs {
		p = aa
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = cs + 1
	p = aa
ab:
	fn = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[11])))
	fo = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(fo)+72))
	if cw == 0 {
		goto a5
	}
	fp = m.T0[cw].(func(*base.Module, int32, int32) int32)(m, p, cv)
	a = m.M
	D = fp
a6:
	fr = m.G5
	if D != 0 {
		goto aI
	}
	a3 = fr
	a4 = p
	a5 = o
	a6 = at
	a7 = as
	goto F
a2:
	fe = m.Env.PyObject_GetAttr(m, c, cp)
	a = m.M
	o = fe
	goto a3
a4:
	ct = m.Env.PyErr_Occurred(m)
	a = m.M
	if ct == 0 {
		goto a7
	}
	fi = m.G15
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	fk = m.G5
	fl = m.Env.PyErr_GivenExceptionMatches(m, ct, fj)
	a = m.M
	if fl == 0 {
		cY = fk
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a7:
	fm = m.G5
	cu = Fn366(m, a2)
	a = m.M
	if cu == 0 {
		cY = fm
		goto L
	}
	p = cu
	goto ab
a5:
	fq = m.Env.PyObject_GetAttr(m, p, cv)
	a = m.M
	D = fq
	goto a6
aJ:
	cR = m.G11
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	fJ = m.G5
	if 1073741823 < cS {
		r = fJ
		bl = 1
		G = cR
		goto r
	}
	cT = 1
	cU = m.G11
	*(*int32)(unsafe.Add(a, uint32(cU))) = cS + cT
	fK = m.G5
	r = fK
	bl = cT
	G = cU
	goto r
aL:
	fC = m.G11
	if h == e {
		E = fC
		goto f
	}
	cK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fD = m.G26
	if cK != fD {
		goto a8
	}
	au = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if au != bb {
		goto a9
	}
	ab = int32(uint32(au) >> 3)
ba:
	fE = m.G11
	if ab == 0 {
		L = fE
		goto w
	}
	if ab == 1 {
		goto aG
	}
	cP = ab<<2 + 8
	bc = h + cP
	bd = ab
	be = e + cP
bb:
	fF = *(*int32)(unsafe.Add(a, uint32(bc)))
	fG = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = fF - fG
	if uint32(bd) < 2 {
		bg = bf
		goto y
	}
	cQ = -4
	if bf == 0 {
		bc = bc + cQ
		bd = bd + -1
		be = be + cQ
		goto bb
	}
	bg = bf
	goto y
a8:
	fH = m.G27
	if cK != fH {
		goto N
	}
	fI = Fn677(m, h, e)
	a = m.M
	bh = fI
	goto M
a9:
	cL = 3
	cM = au & cL
	if cM != bb&cL {
		goto x
	}
	cN = 3
	cO = int32(uint32(au) >> (uint(cN) % 32))
	if base.B2i32(cO-int32(uint32(bb)>>(uint(cN)%32)) != 0)&base.B2i32(cM != 1) != 0 {
		goto x
	}
	ab = cO
	goto ba
aE:
	dC = *(*int32)(unsafe.Add(a, uint32(c)))
	if dC <= 1073741823 {
		goto bc
	}
	S = r
	A = b
	T = c
	U = G
	goto B
aF:
	fZ = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[12])))
	f0 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(f0)+72))
	if dc == 0 {
		goto bd
	}
	f1 = m.T0[dc].(func(*base.Module, int32, int32) int32)(m, s, db)
	a = m.M
	i = f1
be:
	if i != 0 {
		goto bf
	}
	dd = 0
	t = r
	u = s
	v = bn
	w = dd
	x = dd
	y = bm
	z = G
	goto b
bd:
	f2 = m.Env.PyObject_GetAttr(m, s, db)
	a = m.M
	i = f2
	goto be
bf:
	de = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < de {
		goto ac
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = df
	if df != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ac:
	f3 = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[2])))
	f4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(f4)+72))
	if dh == 0 {
		goto bg
	}
	f5 = m.T0[dh].(func(*base.Module, int32, int32) int32)(m, c, dg)
	a = m.M
	H = f5
bh:
	if H == 0 {
		ax = bn
		ay = i
		goto m
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	f8 = m.G28
	if f7 == f8 {
		goto bi
	}
	aw = 0
	dm = b + 68
	dn = -2147483648
	R = i
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aw
	f9 = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[13])))
	if I == 0 {
		dw = H
		dx = aw
		dy = R
		goto bk
	}
	do = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < do {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = do + 1
bl:
	ac = m.Env.PyObject_Vectorcall(m, R, dm, dn, I)
	a = m.M
	Fn315(m, aw)
	a = m.M
	dp = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dp {
		goto ad
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dq
	if dq != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ad:
	dr = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dr {
		goto ae
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ds
	if ds != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ae:
	dt = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dt {
		goto af
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = du
	if du != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
af:
	bq = 0
	if ac != 0 {
		goto bm
	}
	dv = 0
	dw = dv
	dx = dv
	dy = bq
bk:
	t = r
	u = dw
	v = dx
	w = 0
	x = dy
	y = bm
	z = G
	goto b
bg:
	f6 = m.Env.PyObject_GetAttr(m, c, dg)
	a = m.M
	H = f6
	goto bh
bi:
	bo = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(i)+12))
	di = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < di {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = di + 1
bn:
	dj = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < dj {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = dj + 1
bo:
	dk = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dk {
		goto ag
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dl
	if dl != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ag:
	aw = bp
	dm = b + 64
	dn = 1
	R = bo
	goto bj
bm:
	dz = 0
	Fn404(m, ac, dz, dz)
	a = m.M
	dA = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dA {
		goto G
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dB
	if dB != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	ax = 0
	ay = bq
	goto m
bc:
	*(*int32)(unsafe.Add(a, uint32(c))) = dC + 1
	S = r
	A = b
	T = c
	U = G
	goto B
}
func Fn2418(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	el = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = el
	fz = *(*int64)(unsafe.Add(a, uint32(bD)+uint32(_consts[15])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = an + 43508
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = an + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = an + 18628
	eo = m.G13
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = m.Env.PyErr_Format(m, ep, an+88888, b)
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
	Fn2215(m, ej+43045, 845, ej+741)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aW + 43508
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aW + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aW + 18628
	fw = m.G13
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	fy = m.Env.PyErr_Format(m, fx, aW+88888, b+32)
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
	Fn2215(m, d4+43045, bC, d4+741)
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
	es = Fn2322(m, l3, bE, b+64, b+56, l2, am, er+43508)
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
	en = Fn2322(m, l3, bE, b+64, b+56, l2, am, em+43508)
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
	ez = m.G26
	if ey == ez {
		d = ao
		goto aB
	}
	bR = 0
	eA = Fn2412(m, b+108)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if eA < bR {
		goto aC
	}
	d = bS
aB:
	eB = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[16])))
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
	Fn2378(m, D, b+104, b+100, b+96)
	a = m.M
	fm = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[16])))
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
	r = Fn2413(m, n, d, bW)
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
	ba = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[17])))
	cS = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < cS {
		C = ba
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = cS + 1
	e9 = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[17])))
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
	fc = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[18])))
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
	cZ = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[16])))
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
	eS = m.G26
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
	cu = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[19])))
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
	g = Fn2414(m, h, s)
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
	bZ = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[20])))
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
	b2 = Fn2384(m, r, o)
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
	b7 = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[20])))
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
	ca = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[16])))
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
	cy = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[16])))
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
	cC = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[20])))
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
	e6 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[22])))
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
	p = Fn2336(m, v, i, 1)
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
	c4 = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[16])))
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
	w = Fn2336(m, q, C, 1)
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
	dn = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[16])))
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
func Fn2440(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	el = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = el
	fz = *(*int64)(unsafe.Add(a, uint32(bD)+uint32(_consts[15])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = an + 43508
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = an + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = an + 18628
	eo = m.G13
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = m.Env.PyErr_Format(m, ep, an+88888, b)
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
	Fn2215(m, ej+42901, 1115, ej+741)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aW + 43508
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aW + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aW + 18628
	fw = m.G13
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	fy = m.Env.PyErr_Format(m, fx, aW+88888, b+32)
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
	Fn2215(m, d4+42901, bC, d4+741)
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
	es = Fn2322(m, l3, bE, b+64, b+56, l2, am, er+43508)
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
	en = Fn2322(m, l3, bE, b+64, b+56, l2, am, em+43508)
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
	ez = m.G26
	if ey == ez {
		d = ao
		goto aB
	}
	bR = 0
	eA = Fn2412(m, b+108)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if eA < bR {
		goto aC
	}
	d = bS
aB:
	eB = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[16])))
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
	Fn2378(m, D, b+104, b+100, b+96)
	a = m.M
	fm = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[16])))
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
	r = Fn2413(m, n, d, bW)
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
	ba = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[17])))
	cS = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < cS {
		C = ba
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = cS + 1
	e9 = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[17])))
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
	fc = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[18])))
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
	cZ = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[16])))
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
	eS = m.G26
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
	cu = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[19])))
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
	g = Fn2414(m, h, s)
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
	bZ = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[20])))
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
	b2 = Fn2384(m, r, o)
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
	b7 = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[20])))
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
	ca = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[16])))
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
	cy = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[16])))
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
	cC = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[20])))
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
	e6 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[22])))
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
	p = Fn2336(m, v, i, 1)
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
	c4 = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[16])))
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
	w = Fn2336(m, q, C, 1)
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
	dn = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[16])))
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
func Fn2719(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	fG = *(*int64)(unsafe.Add(a, uint32(de)+uint32(_consts[23])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = af + 3231
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = af + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = af + 89434
	dp = m.G13
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = m.Env.PyErr_Format(m, dq, af+88888, b+64)
	a = m.M
e:
	ba = m.G1
	Fn2629(m, ba+3224, 170, ba+2013)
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
	Fn2629(m, c2+3224, aw, c2+2013)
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
	du = m.G20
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
	dz = m.G32
	c = Fn2635(m, dz, b+132, -2147483647)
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
	A = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[24])))
	dB = m.G5
	if A == dB {
		goto S
	}
	if A == c {
		goto l
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dC = m.G32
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
	B = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[25])))
	dP = m.G5
	if B == dP {
		goto T
	}
	if B == c {
		goto m
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dQ = m.G32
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
	C = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[26])))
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
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[27])))
	bZ = Fn2694(m, c, ed)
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
	ef = m.G26
	if ee == ef {
		b2 = as
		goto aE
	}
	b1 = 0
	eg = Fn2715(m, b+140)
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
	er = m.G26
	es = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[28])))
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
	eE = m.G38
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = m.Env.PyErr_Format(m, eF, eD+54077, b+48)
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
	aB = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[29])))
	a3 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < a3 {
		ae = aB
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = a3 + 1
	dl = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[29])))
	ae = dm
aM:
	a4 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dn = m.G20
	if a4 == dn {
		goto aN
	}
	do = m.G21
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
	dg = Fn2685(m, l3, l1+l2<<2, b+128, b+124, l2, az, df+3231)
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
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ac + 3231
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ac + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ac + 89434
	dh = m.G13
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_Format(m, di, ac+88888, b+96)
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
	dw = m.G37
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = Fn2683(m, bh, dx)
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
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[30])))
	bB = Fn2694(m, c, dK)
	a = m.M
	if bB < bA {
		bF = bA
		goto Y
	}
	if bB == 0 {
		goto z
	}
	dL = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[31])))
	bC = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bC {
		V = aL
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bC + 1
	dM = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[31])))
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
	by = Fn2693(m, dI)
	a = m.M
	if by < bx {
		bF = bx
		goto Y
	}
	bz = by
	goto Z
av:
	dG = m.G41
	if bu != dG {
		goto S
	}
	dH = Fn2692(m, A, c)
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
	aS = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[32])))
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
	ep = m.G50
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	Fn2686(m, eq, I)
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
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[33])))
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
	bX = Fn2693(m, eb)
	a = m.M
	if bX < bW {
		b5 = bW
		goto V
	}
	bY = bX
	goto ac
aD:
	bT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d5 = m.G32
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
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[34])))
	bM = Fn2694(m, c, dY)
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
	d0 = m.G26
	if dZ == d0 {
		bP = ao
		goto a5
	}
	bO = 0
	d1 = Fn2715(m, b+140)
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
	bK = Fn2693(m, dW)
	a = m.M
	if bK < bJ {
		bS = bJ
		goto ad
	}
	bL = bK
	goto ae
az:
	dU = m.G41
	if bG != dU {
		goto T
	}
	dV = Fn2692(m, B, c)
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
	d9 = m.G41
	if bT != d9 {
		goto U
	}
	ea = Fn2692(m, C, c)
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
	ey = m.G27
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
	eu = m.G26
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
	*(*int32)(unsafe.Add(a, uint32(b))) = ck + 38334
	eR = m.G42
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	eT = m.Env.PyErr_Format(m, eS, ck+6390, b)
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
	eO = Fn2700(m, c)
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
	e3 = m.G43
	cv = m.T0[cu].(func(*base.Module, int32, int32) int32)(m, j, f)
	a = m.M
	if e3 != cv {
		g = cv
		goto d
	}
	e4 = m.G43
	cw = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < cw {
		goto q
	}
	e5 = m.G43
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(e5))) = cx
	if cx != 0 {
		goto q
	}
	e6 = m.G43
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
	fc = m.G13
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = m.Env.PyErr_Format(m, fd, fb+89279, b+32)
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
	e0 = m.G26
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
	fq = m.G43
	cL = m.T0[cK].(func(*base.Module, int32, int32) int32)(m, e, g)
	a = m.M
	if fq != cL {
		s = cL
		goto b
	}
	fr = m.G43
	cM = *(*int32)(unsafe.Add(a, uint32(fr)))
	if 1073741823 < cM {
		goto r
	}
	fs = m.G43
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(fs))) = cN
	if cN != 0 {
		goto r
	}
	ft = m.G43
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
	fz = m.G13
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	fB = m.Env.PyErr_Format(m, fA, fy+89279, b+16)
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
	fn = m.G26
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
func Fn3279(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	fs = *(*int64)(unsafe.Add(a, uint32(aM)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(aM)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(aM)+uint32(_consts[37])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 9185
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J + 18628
	d3 = base.B2i32(l2 < 4)
	if l2 < 4 {
		goto ak
	}
	bz = J + 4318
al:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bz
	if l2 < 4 {
		goto am
	}
	bA = 5
an:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bA
	d4 = m.G13
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = m.Env.PyErr_Format(m, d5, J+88888, b)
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
	Fn3185(m, dO+9160, 304, dO+1049)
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
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aF + 9185
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aF + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aF + 18628
	fp = m.G13
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = m.Env.PyErr_Format(m, fq, aF+88888, b+112)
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
	d7 = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[38])))
	a1 = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[39])))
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
	bH = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[39])))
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
	Fn3185(m, dn+9160, aa, dn+1049)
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
	dU = Fn3225(m, l3, l1+l2<<2, b+144, b+176, l2, aN, dT+9185)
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
	bz = J + 5029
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
	fk = Fn3260(m)
	a = m.M
	if fk != 0 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bd
	fl = m.G1
	fm = m.G38
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	fo = m.Env.PyErr_Format(m, fn, fl+37992, b+96)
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
	Fn3185(m, cX+9160, 306, cX+1049)
	a = m.M
	ab = 0
	ac = i
	ad = c
	ae = d
	goto P
C:
	cW = m.G1
	Fn3185(m, cW+9160, 305, cW+1049)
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
	d9 = m.G15
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = m.Env.PyErr_GivenExceptionMatches(m, bF, ea)
	a = m.M
	if eb == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aO:
	bG = Fn3191(m, a1)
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
	e = Fn3178(m, L, bP, bQ, bR)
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
	ei = m.G21
	if bW == ei {
		goto aR
	}
	ej = m.G20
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
	ez = m.G27
	if cs != ez {
		goto aV
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eA = m.G27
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
	bd = et + 18628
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
	en = m.G38
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = m.Env.PyErr_Format(m, eo, em+88972, b+64)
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
	b6 = 18628
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b5 + b6
	eq = m.G38
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = m.Env.PyErr_Format(m, er, b5+37992, b+80)
	a = m.M
	bf = b4
	bg = a7
	goto A
a6:
	b6 = 89434
	goto a7
a1:
	ev = m.G1
	x = m.T0[al].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if x == 0 {
		bd = ev + 89434
		be = 1
		an = 0
		goto B
	}
	ew = m.G1
	R = m.T0[al].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if R == 0 {
		bd = ew + 18628
		be = 2
		an = x
		goto B
	}
	ex = m.T0[al].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	ey = Fn3262(m, ex, 3)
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
	e7 = m.G43
	cR = m.T0[cQ].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	if e7 != cR {
		j = cR
		goto a
	}
	e8 = m.G43
	cS = *(*int32)(unsafe.Add(a, uint32(e8)))
	if 1073741823 < cS {
		goto m
	}
	e9 = m.G43
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(e9))) = cT
	if cT != 0 {
		goto m
	}
	fa = m.G43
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
	fg = m.G13
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	fi = m.Env.PyErr_Format(m, fh, ff+89279, b+48)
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
	eV = m.G26
	if cs != eV {
		goto a8
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eW = m.G26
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
	eC = m.G26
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
	eH = m.G27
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
	eJ = m.G43
	cA = m.T0[cz].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	if eJ != cA {
		j = cA
		goto a
	}
	eK = m.G43
	cB = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < cB {
		goto n
	}
	eL = m.G43
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(eL))) = cC
	if cC != 0 {
		goto n
	}
	eM = m.G43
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
	eS = m.G13
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	eU = m.Env.PyErr_Format(m, eT, eR+89279, b+32)
	a = m.M
	goto e
bb:
	e3 = m.G27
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
	e1 = m.G26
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
func Fn4023(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cu, b, X, cv, Y, Z, aF, aa, aG, ab, aH, ac, aI, cw, cx, aJ int32
	var cy, A, aK, B, aL, cz, aM, cA, aN, C, cB, ad, cC, ae, D, aO int32
	var aP, E, aQ, af, ag, ah, aR, ai, aS, cD, F, aT, aj, cE, aU, cF int32
	var aV, t, cG, aW, aX, cH, cI, cJ, i, o, p, e, aY, j, cK, ak int32
	var n, cL, aZ, al, a0, am, a1, cM, G, f, g, a2, cN, cO, u, a3 int32
	var a4, a5, H, a6, a7, a8, a9, ba, bb, l, an, bc, q, bd, r, be int32
	var k, c, bf, cP, ao, cQ, v, bg, bh, cR, cS, cT, bi, d, cU, cV int32
	var cW, cX, bj, cY, bk, ap, bl, aq, ar, bm, bn, as, bo, cZ, w, bp int32
	var at, au, bq, c0, br, av, s, c1, c2, c3, I, aw, bs, ax, bt, c4 int32
	var bu, ay, bv, c5, bw, x, az, c6, J, bx, by, c7, c8, K, bz, bA int32
	var bB, bC, bD, bE, aA, bF, bG, c9, da, y, bH, bI, aB, bJ, bK, aC int32
	var bL, bM, aD, bN, bO, bP, L, bQ, bR, bS, bT, bU, bV, bW, aE, bX int32
	var N, bY, bZ, b0, b1, b2, b3, O, b4, b5, P, b6, b7, Q, b8, b9 int32
	var ca, h, cb, cc, cd, ce, cf, cg, R, ch, ci, cj, S, db, dc, dd int32
	var T, ck, cl, U, cm, cn, V, co, cp, W, cq, cr, cs, z int32
	var ct, de, df int64
	_, _, _, _ = cG, cJ, c8, dd
	cu = m.G0
	b = cu - 128
	m.G0 = b
	ct = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ct
	X = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cv
	de = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = de
	df = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = df
	if l3 == 0 {
		goto D
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Y < 0 {
		goto h
	}
	if Y == 0 {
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
		goto H
	case 4:
		goto Y
	default:
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 50961
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 18628
	cG = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aa
	}
	aW = t + 4318
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aW
	if l2 < 2 {
		goto ac
	}
	aX = 4
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aX
	cH = m.G13
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = m.Env.PyErr_Format(m, cI, t+88888, b)
	a = m.M
f:
	U = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if U == 0 {
		goto i
	}
	cm = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cm {
		goto i
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cn
	if cn != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
i:
	V = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if V == 0 {
		goto j
	}
	co = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < co {
		goto j
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cp
	if cp != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
j:
	W = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if W == 0 {
		goto k
	}
	cq = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cq {
		goto k
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cr
	if cr != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
k:
	cs = m.G1
	Fn3895(m, cs+50947, 483, cs+820)
	a = m.M
	z = 0
g:
	m.G0 = b + 128
	return z
h:
	T = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if T == 0 {
		goto f
	}
	ck = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ck {
		goto f
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cl
	if cl != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	goto f
I:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = S + 50961
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = S + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = S + 18628
	db = m.G13
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = m.Env.PyErr_Format(m, dc, S+88888, b+32)
	a = m.M
	goto h
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+100))
	e = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aY
	j = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cK = *(*int32)(unsafe.Add(a, uint32(j)+92))
	ak = cK
ae:
	n = *(*int32)(unsafe.Add(a, uint32(ak)))
	if n == 0 {
		goto af
	}
	cL = m.G5
	if n != cL {
		goto ag
	}
af:
	aZ = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	if aZ != 0 {
		ak = aZ
		goto ae
	}
	al = 0
	G = al
	f = al
	g = al
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a2 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = a2 + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	cN = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	u = m.Env.PyObject_VectorcallMethod(m, cO, b+64, int32(-2147483644), int32(0))
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a3 {
		goto J
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a4
	if a4 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
J:
	if u == 0 {
		goto aj
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(j)+92))
	H = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = G
	if H == 0 {
		goto l
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a6 {
		goto l
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a7
	if a7 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
l:
	if f == 0 {
		goto m
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a8 {
		goto m
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a9
	if a9 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	if g == 0 {
		h = u
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ba {
		h = u
		goto a
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bb
	if bb == 0 {
		bW = u
		goto K
	}
	h = u
a:
	cb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cb {
		goto L
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cc
	if cc != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
L:
	if p == 0 {
		goto n
	}
	cd = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cd {
		goto n
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ce
	if ce != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
n:
	cf = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cf {
		goto M
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cg
	if cg != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
M:
	R = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if R == 0 {
		z = h
		goto g
	}
	ch = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ch {
		z = h
		goto g
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ci
	if ci != 0 {
		z = h
		goto g
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	z = h
	goto g
D:
	ae = 0
	switch l2 + -2 {
	case 0:
		af = ae
		ag = ae
		goto N
	case 1:
		aP = ae
		goto O
	case 2:
		goto ak
	default:
		goto Z
	}
E:
	cw = m.G1
	cx = Fn3974(m, l3, l1+l2<<2, b+64, b+96, l2, Y, cw+50961)
	a = m.M
	if cx < 0 {
		goto h
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aJ != 0 {
		B = aJ
		goto al
	}
	cy = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[44])))
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aK {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aK + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = A
	B = A
al:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aL != 0 {
		C = aL
		goto an
	}
	cz = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < aM {
		goto ao
	}
	cA = m.G5
	*(*int32)(unsafe.Add(a, uint32(cA))) = aM + 1
ao:
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aN
	C = aN
an:
	if 1 < uint32(l2) {
		i = B
		o = C
		goto b
	}
	cB = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if cB == 0 {
		cj = l2
		goto I
	}
	ad = l2 + 1
	if ad == 2 {
		i = B
		o = C
		goto b
	}
	cC = *(*int32)(unsafe.Add(a, uint32(b+96+ad<<2)))
	if cC == 0 {
		cj = ad
		goto I
	}
	i = B
	o = C
	goto b
F:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aI {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aI + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ac
	goto E
G:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aH {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aH + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ab
	goto F
H:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aG {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aG + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aa
	goto G
Y:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aF {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aF + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Z
	goto H
N:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aR {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aR + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aS {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aS + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ai
	if af != 0 {
		aj = af
		goto av
	}
	cD = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[44])))
	aT = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aT {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aT + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = F
	aj = F
av:
	if ag != 0 {
		i = aj
		o = ag
		goto b
	}
	cE = m.G5
	aU = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < aU {
		goto ax
	}
	cF = m.G5
	*(*int32)(unsafe.Add(a, uint32(cF))) = aU + 1
ax:
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aV
	i = aj
	o = aV
	goto b
O:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aQ {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aQ + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = E
	af = E
	ag = aP
	goto N
ak:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aO {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aO + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = D
	aP = D
	goto O
aa:
	aW = t + 5029
	goto ab
ac:
	aX = 2
	goto ad
ag:
	a0 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = a0 + 1
aA:
	am = *(*int32)(unsafe.Add(a, uint32(n)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < a1 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = a1 + 1
aB:
	cM = m.Env.PyException_GetTraceback(m, n)
	a = m.M
	G = n
	f = am
	g = cM
	goto ah
o:
	bX = *(*int32)(unsafe.Add(a, uint32(j)+92))
	N = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = G
	if N == 0 {
		goto p
	}
	bY = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bY {
		goto p
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bZ
	if bZ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
p:
	if f == 0 {
		goto q
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b0 {
		goto q
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b1
	if b1 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	if g == 0 {
		goto r
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b2 {
		goto r
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b3
	if b3 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	O = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if O == 0 {
		goto s
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b4 {
		goto s
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b5
	if b5 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
s:
	P = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if P == 0 {
		goto t
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b6 {
		goto t
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = b7
	if b7 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
t:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if Q == 0 {
		goto u
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b8 {
		goto u
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = b9
	if b9 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
u:
	ca = m.G1
	Fn3895(m, ca+50947, aE, ca+820)
	a = m.M
	h = 0
	goto a
K:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = bW
	goto a
aj:
	l = *(*int32)(unsafe.Add(a, uint32(j)+88))
	an = 0
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l
	if l != 0 {
		goto aC
	}
	bc = 0
	k = bc
	c = bc
v:
	bf = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[45])))
	ao = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[46])))
	cQ = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, cP, ao, cQ)
	a = m.M
	if v == 0 {
		goto aD
	}
	bg = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bg {
		d = v
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bg + 1
	d = v
P:
	if c == d {
		J = 1
		goto w
	}
	cU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+84))
	if -1 < cV {
		goto x
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if cW&64 == 0 {
		goto x
	}
	cX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(cX)+84))
	if -1 < bj {
		goto Q
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if cY&64 == 0 {
		goto Q
	}
	bk = 1
	if c == d {
		w = bk
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if ap == 0 {
		goto aE
	}
	bl = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if 1 <= bl {
		goto aF
	}
	bp = 0
aG:
	J = bp
w:
	bx = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bx {
		goto R
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = by
	if by != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
R:
	if l == 0 {
		goto S
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if c7 == k {
		goto S
	}
	c8 = m.Env.PyException_SetTraceback(m, l, k)
	a = m.M
S:
	K = *(*int32)(unsafe.Add(a, uint32(j)+88))
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = l
	if K == 0 {
		goto y
	}
	bz = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bz {
		goto y
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bA
	if bA != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
y:
	if c == 0 {
		goto z
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bB {
		goto z
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bC
	if bC != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	if k == 0 {
		goto A
	}
	bD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bD {
		goto A
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bE
	if bE != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aA
	if J != 0 {
		goto aH
	}
	aE = 502
	goto o
aC:
	q = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = q
	bd = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bd {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bd + 1
aI:
	r = *(*int32)(unsafe.Add(a, uint32(l)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = r
	if r == 0 {
		k = 0
		c = q
		goto v
	}
	be = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < be {
		k = r
		c = q
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = be + 1
	k = r
	c = q
	goto v
aD:
	bh = m.Env.PyErr_Occurred(m)
	a = m.M
	if bh == 0 {
		goto aJ
	}
	cR = m.G15
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = m.Env.PyErr_GivenExceptionMatches(m, bh, cS)
	a = m.M
	if cT == 0 {
		goto aK
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aJ:
	bi = Fn3919(m, ao)
	a = m.M
	if bi != 0 {
		d = bi
		goto P
	}
aK:
	aE = 503
	goto o
x:
	c6 = m.Env.PyErr_GivenExceptionMatches(m, c, d)
	a = m.M
	J = c6
	goto w
Q:
	if bj&67108864 == 0 {
		goto x
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= at {
		goto aL
	}
	az = 0
T:
	J = az
	goto w
c:
	bp = w
	goto aG
aE:
	as = c
aM:
	if as == 0 {
		goto aN
	}
	bo = *(*int32)(unsafe.Add(a, uint32(as)+128))
	if bo != d {
		as = bo
		goto aM
	}
	w = bk
	goto c
aF:
	aq = ap + 16
	ar = bl + -1
aO:
	bm = *(*int32)(unsafe.Add(a, uint32(aq)))
	bn = base.B2i32(bm == d)
	if bm == d {
		w = bn
		goto c
	}
	if ar != 0 {
		aq = aq + 4
		ar = ar + -1
		goto aO
	}
	w = bn
	goto c
aN:
	cZ = m.G18
	w = base.B2i32(d == cZ)
	goto c
aL:
	au = d + 16
	bq = at
aP:
	c0 = *(*int32)(unsafe.Add(a, uint32(au)))
	if c == c0 {
		goto aQ
	}
	br = bq + -1
	if br != 0 {
		au = au + 4
		bq = br
		goto aP
	}
	av = 0
aR:
	s = *(*int32)(unsafe.Add(a, uint32(d+16+av<<2)))
	c1 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+84))
	if -1 < c2 {
		goto d
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+87)))
	if c3&64 == 0 {
		goto d
	}
	I = 1
	if c == s {
		x = I
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if aw == 0 {
		goto aS
	}
	bs = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	if bs < 1 {
		goto d
	}
	ax = aw + 16
	bt = bs
aT:
	c4 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if c4 == s {
		x = I
		goto e
	}
	bu = bt + -1
	if bu == 0 {
		goto d
	}
	ax = ax + 4
	bt = bu
	goto aT
aQ:
	az = 1
	goto T
e:
	az = x
	goto T
aU:
	x = 0
	goto e
d:
	bw = av + 1
	if bw != at {
		av = bw
		goto aR
	}
	goto aU
aS:
	ay = c
aV:
	if ay == 0 {
		goto aW
	}
	bv = *(*int32)(unsafe.Add(a, uint32(ay)+128))
	if bv != s {
		ay = bv
		goto aV
	}
	x = I
	goto e
aW:
	c5 = m.G18
	if s == c5 {
		x = I
		goto e
	}
	goto d
aH:
	bF = m.G1
	Fn3895(m, bF+50947, 502, bF+820)
	a = m.M
	Fn3896(m, j, b+116, b+120, b+124)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bG {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bG + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	c9 = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	y = m.Env.PyObject_VectorcallMethod(m, da, b+64, int32(-2147483644), int32(0))
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bH {
		goto U
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bI
	if bI != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
U:
	if y == 0 {
		aE = 504
		goto o
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bJ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bJ {
		goto V
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = bK
	if bK != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
V:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+120))
	bL = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bL {
		goto W
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = bM
	if bM != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
W:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bN = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bN {
		goto X
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = bO
	if bO != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
X:
	bP = *(*int32)(unsafe.Add(a, uint32(j)+92))
	L = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = G
	if L == 0 {
		goto B
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bQ {
		goto B
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bR
	if bR != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, L)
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
	if g == 0 {
		h = y
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bU {
		h = y
		goto a
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bV
	if bV != 0 {
		h = y
		goto a
	}
	bW = y
	goto K
}
func Fn4052(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	eW = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[49])))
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
	*(*int32)(unsafe.Add(a, uint32(c))) = O + 68419
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = O + 2681
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = O + 18628
	cF = m.G13
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = m.Env.PyErr_Format(m, cG, O+88888, c)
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
	Fn3895(m, cB+67971, 713, cB+820)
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
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = W + 68419
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = W + 2681
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = W + 18628
	eT = m.G13
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = m.Env.PyErr_Format(m, eU, W+88888, c+32)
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
	aP = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[50])))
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
	ea = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[45])))
	ay = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[51])))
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
	bA = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[52])))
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
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[53])))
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
	Fn3895(m, ci+67971, f, ci+820)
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
	cJ = Fn3974(m, l3, aE, c+64, c+80, l2, N, cI+68419)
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
	cE = Fn3974(m, l3, aE, c+64, c+80, l2, N, cD+68419)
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
	Fn3895(m, cl+67971, aB, cl+820)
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
	cS = m.G10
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
	dn = m.G11
	if l == dn {
		goto M
	}
	do = m.G12
	if l == do {
		goto M
	}
	dp = m.G5
	if l != dp {
		goto aN
	}
M:
	dq = m.G11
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
	dj = m.G27
	if an == dj {
		goto P
	}
	dk = m.G26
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
	c7 = m.G10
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
	c4 = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[54])))
	al = m.G5
	if c4 == al {
		d = al
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[55])))
	c5 = m.G5
	if aY != c5 {
		v = aY
		goto O
	}
	d = al
	goto a
u:
	c3 = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[54])))
	if b != aW {
		goto aQ
	}
	d = b
	goto a
aG:
	c2 = m.Env.PyObject_RichCompare(m, b, aP, int32(3))
	a = m.M
	aV = Fn3984(m, c2)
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
	a5 = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[55])))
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
	a4 = Fn3984(m, dh)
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
	dl = m.G10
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
	C = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[56])))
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
	dy = m.G11
	if n == dy {
		goto R
	}
	dz = m.G12
	if n == dz {
		goto R
	}
	dA = m.G5
	if n != dA {
		goto be
	}
R:
	dB = m.G11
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
	dv = m.G27
	if aq == dv {
		goto k
	}
	dw = m.G26
	if aq != dw {
		goto bg
	}
	if b != C {
		goto k
	}
	d = b
	goto a
bg:
	dx = m.G10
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
	D = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[57])))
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
	dK = m.G11
	if o == dK {
		goto U
	}
	dL = m.G12
	if o == dL {
		goto U
	}
	dM = m.G5
	if o != dM {
		goto bk
	}
U:
	dN = m.G11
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
	dH = m.G27
	if as == dH {
		goto l
	}
	dI = m.G26
	if as != dI {
		goto bm
	}
	if b != D {
		goto l
	}
	d = b
	goto a
bm:
	dJ = m.G10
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
	E = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[58])))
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
	aw = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[59])))
	d3 = m.G5
	if aw == d3 {
		goto bo
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d4 = *(*int32)(unsafe.Add(a, uint32(bo)+84))
	d5 = m.G10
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
	d8 = m.G38
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	G = Fn3901(m, d9, c+68, -2147483647)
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
	Fn3994(m, G, 0)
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
	dW = m.G11
	if p == dW {
		goto Z
	}
	dX = m.G12
	if p == dX {
		goto Z
	}
	dY = m.G5
	if p != dY {
		goto br
	}
Z:
	dZ = m.G11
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
	dT = m.G27
	if au == dT {
		goto m
	}
	dU = m.G26
	if au != dU {
		goto bt
	}
	if b != E {
		goto m
	}
	F = 0
	goto n
bt:
	dV = m.G10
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
	ec = m.G15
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
	bz = Fn3919(m, ay)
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
	bK = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[60])))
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
	eq = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[61])))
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
	bQ = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[62])))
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
	es = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[61])))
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
	ey = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[50])))
	bT = m.Env.PySequence_Contains(m, i, ey)
	a = m.M
	if !(0 <= bT) {
		e = i
		f = 721
		goto b
	}
	ez = m.G12
	eA = m.G11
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
	bV = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[63])))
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
	eG = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[54])))
	b0 = m.Env.PySequence_Contains(m, i, eG)
	a = m.M
	if !(0 <= b0) {
		e = i
		f = 722
		goto b
	}
	eH = m.G12
	eI = m.G11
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
	b2 = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[64])))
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
	b7 = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[65])))
	eO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(eO)+76))
	if b8 == 0 {
		goto bP
	}
	eP = m.G12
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
	eR = m.G12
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
func Fn6576(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	d3 = Fn6525(m, l3, l1+l2<<2, b+80, d, b+72, be, aD, d2+25980, 1)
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
	D = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[66])))
	if D != 0 {
		goto as
	}
z:
	ej = m.G0
	Q = ej - 16
	m.G0 = Q
	ek = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[68])))
	if bp != 0 {
		br = bp
		goto at
	}
	bq = 0
	el = m.G1
	em = Fn6583(m, el+806412)
	a = m.M
	if em < bq {
		bt = bq
		goto au
	}
	en = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[68])))
	br = eo
at:
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = d
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = bs
	ep = Fn6326(m, br, Q+12, -2147483647, bs)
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
	bv = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[69])))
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
	Fn6328(m, dM+25910, s, dM+2057)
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
	Fn6328(m, bo+25910, 283, bo+2057)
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
	aH = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[67])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ak + 25980
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ak + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ak + 18628
	d6 = m.G13
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = m.Env.PyErr_Format(m, d7, ak+88888, b+48)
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
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[70])))
	ei = m.T0[D].(func(*base.Module, int32, int32) int32)(m, d, eh)
	a = m.M
	f = ei
	goto c
aF:
	ed = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[70])))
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
	Fn6328(m, dI+25910, az, dI+2057)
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
	fu = Fn6559(m)
	a = m.M
	if fu != 0 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dp
	ds = m.G1
	if x != 0 {
		goto aL
	}
	dt = 18628
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ds + dt
	fv = m.G38
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	fx = m.Env.PyErr_Format(m, fw, ds+37992, b+32)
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
	fm = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[71])))
	aZ = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[72])))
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
	ft = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ft
	z = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[74])))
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
	fk = m.G50
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	c1 = 0
	Fn6363(m, fl, c1, c1)
	a = m.M
	goto Q
av:
	cZ = m.G1
	Fn6328(m, cZ+25910, 284, cZ+2057)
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
	Fn6328(m, cY+25910, 284, cY+2057)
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
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[75])))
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
	cg = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[69])))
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
	bF = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[76])))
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
	bI = Fn6578(m, aG, v)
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
	eA = m.G11
	if l == eA {
		goto V
	}
	eB = m.G12
	if l == eB {
		goto V
	}
	eC = m.G5
	if l != eC {
		goto a5
	}
V:
	eD = m.G11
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
	eF = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[71])))
	aO = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[77])))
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
	U = Fn6326(m, T, bW, bX, bY)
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
	Fn6363(m, U, V, V)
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
	eM = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[71])))
	aR = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[78])))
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
	b9 = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[79])))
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
	eH = m.G15
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = m.Env.PyErr_GivenExceptionMatches(m, bQ, eI)
	a = m.M
	if eJ == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
be:
	bR = Fn6335(m, aO)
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
	eO = m.G15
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
	b8 = Fn6335(m, aR)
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
	c = Fn6326(m, X, cn, co, cp)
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
	e1 = m.G21
	if cy == e1 {
		goto bn
	}
	e2 = m.G20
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
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[80])))
	if ff == 0 {
		goto M
	}
	fg = m.G11
	if h == fg {
		goto aj
	}
	fh = m.G12
	if h == fh {
		goto aj
	}
	fi = m.G5
	if h != fi {
		goto bq
	}
aj:
	fj = m.G11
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
	e5 = m.G38
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = m.Env.PyErr_Format(m, e6, e4+88972, b)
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
	cH = 18628
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cG + cH
	e8 = m.G38
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	fa = m.Env.PyErr_Format(m, e9, cG+37992, b+16)
	a = m.M
	B = c
	C = cF
	goto e
bv:
	cH = 89434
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
	fd = Fn6558(m, fc, 2)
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
	fo = m.G15
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	fq = m.Env.PyErr_GivenExceptionMatches(m, c4, fp)
	a = m.M
	if fq == 0 {
		goto al
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bx:
	c5 = Fn6335(m, aZ)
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
	dt = 89434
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
func Fn6597(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	d3 = Fn6525(m, l3, l1+l2<<2, b+80, d, b+72, be, aD, d2+25980, 1)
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
	D = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[66])))
	if D != 0 {
		goto as
	}
z:
	ej = m.G0
	Q = ej - 16
	m.G0 = Q
	ek = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[68])))
	if bp != 0 {
		br = bp
		goto at
	}
	bq = 0
	el = m.G1
	em = Fn6583(m, el+806412)
	a = m.M
	if em < bq {
		bt = bq
		goto au
	}
	en = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[68])))
	br = eo
at:
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = d
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = bs
	ep = Fn6326(m, br, Q+12, -2147483647, bs)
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
	bv = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[69])))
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
	Fn6328(m, dM+25823, s, dM+2057)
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
	Fn6328(m, bo+25823, 365, bo+2057)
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
	aH = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[67])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ak + 25980
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ak + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ak + 18628
	d6 = m.G13
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = m.Env.PyErr_Format(m, d7, ak+88888, b+48)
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
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[70])))
	ei = m.T0[D].(func(*base.Module, int32, int32) int32)(m, d, eh)
	a = m.M
	f = ei
	goto c
aF:
	ed = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[70])))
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
	Fn6328(m, dI+25823, az, dI+2057)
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
	fu = Fn6559(m)
	a = m.M
	if fu != 0 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dp
	ds = m.G1
	if x != 0 {
		goto aL
	}
	dt = 18628
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ds + dt
	fv = m.G38
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	fx = m.Env.PyErr_Format(m, fw, ds+37992, b+32)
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
	fm = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[71])))
	aZ = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[72])))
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
	ft = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ft
	z = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[74])))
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
	fk = m.G50
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	c1 = 0
	Fn6363(m, fl, c1, c1)
	a = m.M
	goto Q
av:
	cZ = m.G1
	Fn6328(m, cZ+25823, 366, cZ+2057)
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
	Fn6328(m, cY+25823, 366, cY+2057)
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
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[75])))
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
	cg = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[69])))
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
	bF = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[76])))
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
	bI = Fn6578(m, aG, v)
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
	eA = m.G11
	if l == eA {
		goto V
	}
	eB = m.G12
	if l == eB {
		goto V
	}
	eC = m.G5
	if l != eC {
		goto a5
	}
V:
	eD = m.G11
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
	eF = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[71])))
	aO = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[77])))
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
	U = Fn6326(m, T, bW, bX, bY)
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
	Fn6363(m, U, V, V)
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
	eM = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[71])))
	aR = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[78])))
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
	b9 = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[79])))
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
	eH = m.G15
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = m.Env.PyErr_GivenExceptionMatches(m, bQ, eI)
	a = m.M
	if eJ == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
be:
	bR = Fn6335(m, aO)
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
	eO = m.G15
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
	b8 = Fn6335(m, aR)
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
	c = Fn6326(m, X, cn, co, cp)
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
	e1 = m.G21
	if cy == e1 {
		goto bn
	}
	e2 = m.G20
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
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[80])))
	if ff == 0 {
		goto M
	}
	fg = m.G11
	if h == fg {
		goto aj
	}
	fh = m.G12
	if h == fh {
		goto aj
	}
	fi = m.G5
	if h != fi {
		goto bq
	}
aj:
	fj = m.G11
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
	e5 = m.G38
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = m.Env.PyErr_Format(m, e6, e4+88972, b)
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
	cH = 18628
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cG + cH
	e8 = m.G38
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	fa = m.Env.PyErr_Format(m, e9, cG+37992, b+16)
	a = m.M
	B = c
	C = cF
	goto e
bv:
	cH = 89434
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
	fd = Fn6558(m, fc, 2)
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
	fo = m.G15
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	fq = m.Env.PyErr_GivenExceptionMatches(m, c4, fp)
	a = m.M
	if fq == 0 {
		goto al
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bx:
	c5 = Fn6335(m, aZ)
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
	dt = 89434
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
func Fn8499(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dN, b, br, dO, ap, bs, aK, bt, aL, bu, dP, dQ, aM, bv, aN, bw int32
	var aq, dR, dS, dT, dU, dV, bx, aO, aP, by, dW, bz, bA, aQ, E, F int32
	var dX, dY, dZ, d0, bB, bC, l, e, d1, aR, d2, N, bD, bE, d3, d4 int32
	var d5, bF, z, aS, ar, bG, bH, bI, d6, aT, d7, O, bJ, bK, d8, d9 int32
	var ea, bL, A, as, bM, bN, c, bO, eb, aU, ec, P, bP, bQ, ed, ee int32
	var ef, bR, B, eg, eh, ei, bS, bT, bU, ej, aV, ek, Q, bV, bW, el int32
	var em, en, bX, n, eo, ep, eq, bY, er, es, f, bZ, b0, b1, et, aW int32
	var eu, R, b2, b3, ev, ew, ex, b4, o, ey, ez, eA, b5, eB, eC, j int32
	var b6, b7, b8, eD, eE, eF, b9, aX, ca, cb, eG, eH, eI, cc, eJ, eK int32
	var eL, cd, aY, ce, cf, eM, aZ, eN, S, cg, ch, eO, eP, eQ, ci, p int32
	var eR, eS, eT, cj, eU, eV, C, ck, cl, cm, eW, eX, eY, cn, co, cp int32
	var cq, a0, cr, cs, eZ, a1, e0, T, ct, cu, e1, e2, e3, cv, q, e4 int32
	var e5, e6, cw, e7, e8, D, cx, cy, cz, e9, fa, fb, cA, cB, cC, cD int32
	var a2, cE, cF, cG, a3, cH, a4, a5, a6, a7, a8, a9, ba, bb, bc, fc int32
	var g, d, h, cI, fd, bd, fe, U, cJ, cK, ff, fg, fh, cL, i, be int32
	var fi, cM, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, at, r, bf int32
	var fu, fv, fw, cN, fx, fy, cO, cP, cQ, cR, cS, V, W, X, cT, cU int32
	var au, cV, cW, fz, fA, bg, bh, cX, cY, cZ, c0, Y, G, c1, c2, Z int32
	var c3, c4, c5, c6, c7, c8, c9, aa, av, da, db, dc, dd, de, df, dg int32
	var bi, bj, dh, di, dj, aw, ax, ay, az, dk, s, t, u, v, w, x int32
	var dl, aA, dm, aB, aC, aD, ab, H, ac, ad, dn, do, bk, I, J, K int32
	var L, dp, dq, ae, af, aE, dr, k, ag, bl, bm, bn, bo, bp, bq, ds int32
	var dt, ah, ai, aj, ak, al, am, du, dv, dw, dx, dy, dz, dA, dB, dC int32
	var dD, y, aF, dE, dF, aG, dG, dH, an, aH, fB, fC, fD, aI, dI, dJ int32
	var aJ, dK, dL, dM, ao int32
	var fE int64
	_, _ = dT, fD
	dN = m.G0
	b = dN - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	br = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dO
	fE = *(*int64)(unsafe.Add(a, uint32(br)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fE
	if l3 == 0 {
		goto y
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ap < 0 {
		goto d
	}
	if ap == 0 {
		goto y
	}
	bs = l1 + l2<<2
	switch l2 {
	case 0:
		goto at
	case 1:
		goto z
	case 2:
		goto au
	default:
	}
av:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aq + 32972
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aq + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aq + 18628
	dR = m.G13
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = m.Env.PyErr_Format(m, dS, aq+88888, b)
	a = m.M
e:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aJ == 0 {
		goto k
	}
	dK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dK {
		goto k
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dL
	if dL != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
k:
	dM = m.G1
	Fn8457(m, dM+32939, 61, dM+975)
	a = m.M
	ao = 0
f:
	m.G0 = b + 112
	return ao
d:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aI == 0 {
		goto e
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dI {
		goto e
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dJ
	if dJ != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aH = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aH + 32972
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aH + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aH + 18628
	fB = m.G13
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	fD = m.Env.PyErr_Format(m, fC, aH+88888, b+32)
	a = m.M
	goto d
aw:
	an = E + 2
	goto c
ax:
	an = E + 3
	goto c
g:
	bC = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(b)+68))
	e = *(*int32)(unsafe.Add(a, uint32(b)+64))
	d1 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[84])))
	aR = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[85])))
	d2 = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, d1, aR, d2)
	a = m.M
	if N == 0 {
		goto ay
	}
	bD = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bD {
		z = N
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bD + 1
	z = N
A:
	aS = 0
	ar = m.Env.PyObject_HasAttrWithError(m, z, e)
	a = m.M
	if ar != -1 {
		goto az
	}
	aB = z
	aC = aS
	aD = 80
l:
	ab = 0
	H = aB
	ac = aC
	ad = aD
m:
	dn = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dn {
		goto B
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = do
	if do != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
B:
	bk = 0
	if ac == bk {
		ae = ab
		af = bk
		aE = ad
		goto n
	}
	I = ab
	J = bk
	K = ac
	L = ad
o:
	dp = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dp {
		ae = I
		af = J
		aE = L
		goto n
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dq
	if dq != 0 {
		ae = I
		af = J
		aE = L
		goto n
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	ae = I
	af = J
	aE = L
n:
	dr = m.G1
	Fn8457(m, dr+32939, aE, dr+975)
	a = m.M
	k = 0
	if ae == k {
		ah = af
		ai = k
		aj = k
		ak = k
		al = k
		am = k
		goto aA
	}
	ag = ae
	bl = af
	bm = k
	bn = k
	bo = k
	bp = k
	bq = k
C:
	ds = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ds {
		goto D
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dt
	if dt != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
D:
	ah = bl
	ai = bm
	aj = bn
	ak = bo
	al = bp
	am = bq
aA:
	if ah == 0 {
		goto p
	}
	du = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < du {
		goto p
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dv
	if dv != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
p:
	if aj == 0 {
		goto q
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dw {
		goto q
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dx
	if dx != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
q:
	if ai == 0 {
		goto r
	}
	dy = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dy {
		goto r
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dz
	if dz != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
r:
	if ak == 0 {
		goto s
	}
	dA = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dA {
		goto s
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dB
	if dB != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
s:
	if al == 0 {
		y = am
		goto h
	}
	dC = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dC {
		y = am
		goto h
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dD
	if dD != 0 {
		y = am
		goto h
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	y = am
h:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aF == 0 {
		goto t
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dE {
		goto t
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dF
	if dF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
t:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aG == 0 {
		ao = y
		goto f
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dG {
		ao = y
		goto f
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dH
	if dH != 0 {
		ao = y
		goto f
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	ao = y
	goto f
E:
	bx = (2 - l2) & 3
	if bx == 0 {
		aQ = l2
		goto aB
	}
	aO = l2
	aP = b + 64 + l2<<2
	by = bx
aC:
	dW = *(*int32)(unsafe.Add(a, uint32(aP)))
	if dW == 0 {
		an = aO
		goto c
	}
	bz = aO + 1
	bA = by + -1
	if bA != 0 {
		aO = bz
		aP = aP + 4
		by = bA
		goto aC
	}
	aQ = bz
aB:
	if uint32(l2+1) < 3 {
		goto g
	}
	E = aQ
	F = b + 64 + aQ<<2
aD:
	dX = *(*int32)(unsafe.Add(a, uint32(F)))
	if dX == 0 {
		an = E
		goto c
	}
	dY = *(*int32)(unsafe.Add(a, uint32(F+4)))
	if dY != 0 {
		goto aE
	}
	an = E + 1
	goto c
at:
	dU = m.G1
	dV = Fn8500(m, l3, bs, b+80, b+64, l2, ap, dU+32972)
	a = m.M
	if dV < 0 {
		goto d
	}
	goto E
y:
	if l2 != 2 {
		goto av
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1)))
	bv = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bv {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bv + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bw {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bw + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aN
	goto g
z:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	bu = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bu {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bu + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aL
	dP = m.G1
	dQ = Fn8500(m, l3, bs, b+80, b+64, l2, ap, dP+32972)
	a = m.M
	if dQ < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto E
au:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bt {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bt + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aK
	goto z
aE:
	dZ = *(*int32)(unsafe.Add(a, uint32(F+8)))
	if dZ == 0 {
		goto aw
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(F+12)))
	if d0 == 0 {
		goto ax
	}
	bB = E + 4
	if bB != 2 {
		E = bB
		F = F + 16
		goto aD
	}
	goto g
i:
	dm = m.G1
	Fn8457(m, dm+32939, aA, dm+975)
	a = m.M
	y = 0
	goto h
ay:
	bE = m.Env.PyErr_Occurred(m)
	a = m.M
	if bE == 0 {
		goto aJ
	}
	d3 = m.G15
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = m.Env.PyErr_GivenExceptionMatches(m, bE, d4)
	a = m.M
	if d5 == 0 {
		goto aK
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aJ:
	bF = Fn8459(m, aR)
	a = m.M
	if bF != 0 {
		z = bF
		goto A
	}
aK:
	aA = 80
	goto i
az:
	bG = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bG {
		goto F
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bH
	if bH != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
F:
	bI = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[84])))
	aT = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[86])))
	d7 = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, d6, aT, d7)
	a = m.M
	if O == 0 {
		goto aL
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bJ {
		A = O
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bJ + 1
	A = O
G:
	as = m.Env.PyObject_HasAttrWithError(m, A, e)
	a = m.M
	if as != -1 {
		goto aM
	}
	aB = A
	aC = aS
	aD = 81
	goto l
aL:
	bK = m.Env.PyErr_Occurred(m)
	a = m.M
	if bK == 0 {
		goto H
	}
	d8 = m.G15
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = m.Env.PyErr_GivenExceptionMatches(m, bK, d9)
	a = m.M
	if ea != 0 {
		goto aN
	}
	aA = 81
	goto i
H:
	bL = Fn8459(m, aT)
	a = m.M
	if bL != 0 {
		A = bL
		goto G
	}
	aA = 81
	goto i
aN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto H
aM:
	bM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bM {
		goto I
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bN
	if bN != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
I:
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		aA = 83
		goto i
	}
	bO = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[84])))
	aU = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[87])))
	ec = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, eb, aU, ec)
	a = m.M
	if P == 0 {
		goto aO
	}
	bP = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bP {
		B = P
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bP + 1
	B = P
J:
	eg = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[87])))
	ei = m.Env.PyDict_SetItem(m, c, eh, B)
	a = m.M
	if 0 <= ei {
		goto aP
	}
	aB = c
	aC = B
	aD = 83
	goto l
K:
	aB = c
	aC = aS
	aD = 83
	goto l
aO:
	bQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bQ == 0 {
		goto aQ
	}
	ed = m.G15
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = m.Env.PyErr_GivenExceptionMatches(m, bQ, ee)
	a = m.M
	if ef == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aQ:
	bR = Fn8459(m, aU)
	a = m.M
	if bR == 0 {
		goto K
	}
	B = bR
	goto J
aP:
	bS = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bS {
		goto L
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bT
	if bT != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
L:
	if ar == 0 {
		goto M
	}
	if as == 0 {
		goto M
	}
	bU = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[84])))
	aV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[85])))
	ek = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, ej, aV, ek)
	a = m.M
	if Q == 0 {
		goto aR
	}
	bV = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bV {
		n = Q
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bV + 1
	n = Q
N:
	eo = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(eo)+87)))
	if ep&16 == 0 {
		goto O
	}
	eq = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(eq)+72))
	if bY == 0 {
		goto O
	}
	er = m.T0[bY].(func(*base.Module, int32, int32) int32)(m, n, e)
	a = m.M
	f = er
aS:
	if f != 0 {
		goto aT
	}
	ab = c
	H = n
	ac = 0
	ad = 88
	goto m
a:
	dl = m.G1
	Fn8457(m, dl+32939, v, dl+975)
	a = m.M
	ag = c
	bl = s
	bm = t
	bn = u
	bo = w
	bp = x
	bq = 0
	goto C
j:
	dk = 0
	s = aw
	t = ax
	u = ay
	v = az
	w = dk
	x = dk
	goto a
P:
	aw = dh
	ax = 0
	ay = di
	az = dj
	goto j
u:
	dh = bi
	di = 0
	dj = bj
	goto P
Q:
	bi = 0
	bj = 88
	goto u
R:
	dh = f
	di = 0
	dj = 89
	goto P
S:
	bi = 0
	bj = 98
	goto u
T:
	bi = 0
	bj = 101
	goto u
b:
	cI = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[84])))
	bd = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[88])))
	fe = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, fd, bd, fe)
	a = m.M
	if U == 0 {
		goto aU
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cJ {
		i = U
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = cJ + 1
	i = U
U:
	be = *(*int32)(unsafe.Add(a, uint32(l)+4))
	fi = m.G10
	if be != fi {
		goto aV
	}
	cM = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cM {
		r = l
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = cM + 1
	r = l
V:
	bf = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fu
	fv = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fw
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	cN = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	fx = *(*int32)(unsafe.Add(a, uint32(r)+8))
	fy = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cO = 25
	cP = 31
	cQ = 2
	cR = 7
	cS = *(*int32)(unsafe.Add(a, uint32(r)+16))
	V = Fn8501(m, b+80, 5, fx+fy+52, cN<<(uint(cO)%32)>>(uint(cP)%32)+int32(uint32(cN)>>(uint(cQ)%32))&cR|(cS<<(uint(cO)%32)>>(uint(cP)%32)+int32(uint32(cS)>>(uint(cQ)%32))&cR))
	a = m.M
	if V != 0 {
		goto aW
	}
	W = 106
	X = r
aX:
	cT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cT {
		goto W
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cU
	if cU != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
W:
	au = 0
	if X != 0 {
		goto aY
	}
	s = g
	t = d
	u = h
	v = W
	w = au
	x = 0
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(a9))) = ba + 1
	fc = *(*int32)(unsafe.Add(a, uint32(bc)))
	g = a8
	d = fc
	h = bb
	goto b
M:
	if ar == 0 {
		goto X
	}
	if as != 0 {
		goto X
	}
	cf = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[84])))
	aZ = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[85])))
	eN = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, eM, aZ, eN)
	a = m.M
	if S == 0 {
		goto aZ
	}
	cg = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cg {
		p = S
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = cg + 1
	p = S
Y:
	eR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(eR)+87)))
	if eS&16 == 0 {
		goto Z
	}
	eT = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(eT)+72))
	if cj == 0 {
		goto Z
	}
	eU = m.T0[cj].(func(*base.Module, int32, int32) int32)(m, p, e)
	a = m.M
	C = eU
a0:
	if C != 0 {
		goto a1
	}
	ab = c
	H = p
	ac = 0
	ad = 98
	goto m
aR:
	bW = m.Env.PyErr_Occurred(m)
	a = m.M
	if bW == 0 {
		goto a2
	}
	el = m.G15
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = m.Env.PyErr_GivenExceptionMatches(m, bW, em)
	a = m.M
	if en == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a2:
	bX = Fn8459(m, aV)
	a = m.M
	if bX == 0 {
		goto Q
	}
	n = bX
	goto N
O:
	es = m.Env.PyObject_GetAttr(m, n, e)
	a = m.M
	f = es
	goto aS
aT:
	bZ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bZ {
		goto aa
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b0
	if b0 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aa:
	b1 = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[84])))
	aW = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[86])))
	eu = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, et, aW, eu)
	a = m.M
	if R == 0 {
		goto a3
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b2 {
		o = R
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = b2 + 1
	o = R
ab:
	ey = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(ey)+87)))
	if ez&16 == 0 {
		goto ac
	}
	eA = *(*int32)(unsafe.Add(a, uint32(o)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(eA)+72))
	if b5 == 0 {
		goto ac
	}
	eB = m.T0[b5].(func(*base.Module, int32, int32) int32)(m, o, e)
	a = m.M
	j = eB
a4:
	if j != 0 {
		goto a5
	}
	I = c
	J = f
	K = o
	L = 89
	goto o
a3:
	b3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b3 == 0 {
		goto a6
	}
	ev = m.G15
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = m.Env.PyErr_GivenExceptionMatches(m, b3, ew)
	a = m.M
	if ex == 0 {
		goto R
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a6:
	b4 = Fn8459(m, aW)
	a = m.M
	if b4 == 0 {
		goto R
	}
	o = b4
	goto ab
ac:
	eC = m.Env.PyObject_GetAttr(m, o, e)
	a = m.M
	j = eC
	goto a4
a5:
	b6 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b6 {
		goto ad
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b7
	if b7 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ad:
	if f != j {
		goto a7
	}
	b8 = 0
	eD = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[92])))
	eF = m.Env.PyDict_SetItem(m, c, eE, f)
	a = m.M
	if b8 <= eF {
		goto a8
	}
	aw = f
	ax = b8
	ay = j
	az = 91
	goto j
a7:
	cb = 0
	eG = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[93])))
	eI = m.Env.PyDict_SetItem(m, c, eH, f)
	a = m.M
	if cb <= eI {
		goto a9
	}
	aw = f
	ax = cb
	ay = j
	az = 94
	goto j
a8:
	b9 = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[94])))
	ca = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741824 <= ca {
		g = f
		d = aX
		h = j
		goto b
	}
	a8 = f
	a9 = aX
	ba = ca
	bb = j
	bc = b9 + 826944
	goto v
a9:
	cc = 0
	eJ = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[95])))
	eL = m.Env.PyDict_SetItem(m, c, eK, j)
	a = m.M
	if !(cc <= eL) {
		aw = f
		ax = cc
		ay = j
		az = 95
		goto j
	}
	cd = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[96])))
	ce = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741824 <= ce {
		g = f
		d = aY
		h = j
		goto b
	}
	a8 = f
	a9 = aY
	ba = ce
	bb = j
	bc = cd + 826948
	goto v
w:
	a8 = 0
	a9 = a4
	ba = a5
	bb = a6
	bc = a7
	goto v
X:
	if as == 0 {
		goto ae
	}
	if ar != 0 {
		goto ae
	}
	cs = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[84])))
	a1 = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[86])))
	e0 = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, eZ, a1, e0)
	a = m.M
	if T == 0 {
		goto ba
	}
	ct = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ct {
		q = T
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ct + 1
	q = T
af:
	e4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(e4)+87)))
	if e5&16 == 0 {
		goto ag
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(e6)+72))
	if cw == 0 {
		goto ag
	}
	e7 = m.T0[cw].(func(*base.Module, int32, int32) int32)(m, q, e)
	a = m.M
	D = e7
bb:
	if D != 0 {
		goto bc
	}
	I = c
	J = 0
	K = q
	L = 101
	goto o
aZ:
	ch = m.Env.PyErr_Occurred(m)
	a = m.M
	if ch == 0 {
		goto bd
	}
	eO = m.G15
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = m.Env.PyErr_GivenExceptionMatches(m, ch, eP)
	a = m.M
	if eQ == 0 {
		goto S
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bd:
	ci = Fn8459(m, aZ)
	a = m.M
	if ci == 0 {
		goto S
	}
	p = ci
	goto Y
Z:
	eV = m.Env.PyObject_GetAttr(m, p, e)
	a = m.M
	C = eV
	goto a0
a1:
	ck = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ck {
		goto ah
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cl
	if cl != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ah:
	cm = 0
	eW = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[92])))
	eY = m.Env.PyDict_SetItem(m, c, eX, C)
	a = m.M
	if !(cm <= eY) {
		I = c
		J = cm
		K = C
		L = 98
		goto o
	}
	cn = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cn {
		goto ai
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = co
	if co != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ai:
	cp = 0
	cq = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[94])))
	cr = *(*int32)(unsafe.Add(a, uint32(a0)))
	if !(cr < 1073741824) {
		g = 0
		d = a0
		h = cp
		goto b
	}
	a4 = a0
	a5 = cr
	a6 = cp
	a7 = cq + 826944
	goto w
ae:
	cF = 0
	cG = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[97])))
	cH = *(*int32)(unsafe.Add(a, uint32(a3)))
	if cH <= 1073741823 {
		goto be
	}
	g = 0
	d = a3
	h = cF
	goto b
ba:
	cu = m.Env.PyErr_Occurred(m)
	a = m.M
	if cu == 0 {
		goto bf
	}
	e1 = m.G15
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	e3 = m.Env.PyErr_GivenExceptionMatches(m, cu, e2)
	a = m.M
	if e3 == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bf:
	cv = Fn8459(m, a1)
	a = m.M
	if cv == 0 {
		goto T
	}
	q = cv
	goto af
ag:
	e8 = m.Env.PyObject_GetAttr(m, q, e)
	a = m.M
	D = e8
	goto bb
bc:
	cx = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cx {
		goto aj
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cy
	if cy != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aj:
	cz = 0
	e9 = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[92])))
	fb = m.Env.PyDict_SetItem(m, c, fa, D)
	a = m.M
	if !(cz <= fb) {
		ab = c
		H = D
		ac = cz
		ad = 101
		goto m
	}
	cA = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cA {
		goto ak
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cB
	if cB != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ak:
	cC = 0
	cD = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[94])))
	cE = *(*int32)(unsafe.Add(a, uint32(a2)))
	if !(cE < 1073741824) {
		g = 0
		d = a2
		h = cC
		goto b
	}
	a4 = a2
	a5 = cE
	a6 = cC
	a7 = cD + 826944
	goto w
be:
	a4 = a3
	a5 = cH
	a6 = cF
	a7 = cG + 827048
	goto w
al:
	dg = 0
	s = g
	t = d
	u = h
	v = 106
	w = dg
	x = dg
	goto a
aU:
	cK = m.Env.PyErr_Occurred(m)
	a = m.M
	if cK == 0 {
		goto bg
	}
	ff = m.G15
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	fh = m.Env.PyErr_GivenExceptionMatches(m, cK, fg)
	a = m.M
	if fh == 0 {
		goto al
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bg:
	cL = Fn8459(m, bd)
	a = m.M
	if cL == 0 {
		goto al
	}
	i = cL
	goto U
am:
	s = g
	t = d
	u = h
	v = df
	w = Z
	x = aa
	goto a
bh:
	df = 113
	goto am
aY:
	dd = *(*int32)(unsafe.Add(a, uint32(X)))
	if dd <= 1073741823 {
		goto bi
	}
	s = g
	t = d
	u = h
	v = W
	w = au
	x = 0
	goto a
aW:
	cV = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cV {
		goto an
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cW
	if cW != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
an:
	fz = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fA = m.G28
	if fz == fA {
		goto bj
	}
	Y = i
	G = 0
	c1 = b + 76
	c2 = -2147483647
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	Z = Fn8453(m, Y, c1, c2)
	a = m.M
	if G == 0 {
		goto x
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < c3 {
		goto x
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = c4
	if c4 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
x:
	c5 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < c5 {
		goto ao
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = c6
	if c6 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ao:
	c7 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < c7 {
		goto ap
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = c8
	if c8 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ap:
	c9 = 0
	if Z != 0 {
		goto bl
	}
	s = g
	t = d
	u = h
	v = 106
	w = 0
	x = c9
	goto a
aV:
	fj = m.G26
	if be != fj {
		goto bm
	}
	fk = m.G26
	fl = *(*int32)(unsafe.Add(a, uint32(fk)+44))
	fm = m.T0[fl].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	at = fm
aq:
	if at != 0 {
		r = at
		goto V
	}
	W = 107
	X = 0
	goto aX
bm:
	fn = m.G27
	if be == fn {
		fo = m.G27
		fp = *(*int32)(unsafe.Add(a, uint32(fo)+44))
		fq = m.T0[fp].(func(*base.Module, int32) int32)(m, l)
		a = m.M
		at = fq
		goto aq
	}
	fr = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[98])))
	ft = m.Env.PyObject_Format(m, l, fs)
	a = m.M
	at = ft
	goto aq
bj:
	bg = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cX = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < cX {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = cX + 1
bn:
	cY = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < cY {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = cY + 1
bo:
	cZ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cZ {
		goto ar
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c0
	if c0 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ar:
	Y = bg
	G = bh
	c1 = b + 72
	c2 = 2
	goto bk
bl:
	aa = m.Env.PyDict_New(m)
	a = m.M
	if aa == 0 {
		s = g
		t = d
		u = h
		v = 111
		w = Z
		x = c9
		goto a
	}
	av = Fn8502(m, Z, c, aa)
	a = m.M
	if av == 0 {
		df = 112
		goto am
	}
	da = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < da {
		goto as
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = db
	if db != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
as:
	dc = Fn8503(m, aa, l)
	a = m.M
	if dc == 0 {
		goto bh
	}
	ag = c
	bl = g
	bm = d
	bn = h
	bo = Z
	bp = aa
	bq = dc
	goto C
bi:
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = de
	if de != 0 {
		s = g
		t = d
		u = h
		v = W
		w = au
		x = 0
		goto a
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	s = g
	t = d
	u = h
	v = W
	w = au
	x = 0
	goto a
}
func Fn9332(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	fd = *(*int64)(unsafe.Add(a, uint32(bf)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(bf)+uint32(_consts[100])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 62800
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R + 18628
	dT = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto X
	}
	br = R + 4318
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = br
	if l2 < 2 {
		goto Z
	}
	bs = 3
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bs
	dU = m.G13
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = m.Env.PyErr_Format(m, dV, R+88888, b)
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
	Fn9206(m, dI+62710, 46, dI+2134)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aH + 62800
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aH + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aH + 18628
	fa = m.G13
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = m.Env.PyErr_Format(m, fb, aH+88888, b+48)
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
	af = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[101])))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[102])))
	if bu < 1 {
		goto H
	}
	dY = *(*int32)(unsafe.Add(a, uint32(af)+16))
	if dY != 16 {
		goto H
	}
	bv = m.G1
	bw = bu + -1
	*(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[102]))) = bw
	S = *(*int32)(unsafe.Add(a, uint32(bv+834260+bw<<2)+1608))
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
	bH = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[103])))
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
	eX = Fn9334(m, ah, eW)
	a = m.M
	if eX != 0 {
		goto al
	}
	C = 0
	D = bc
b:
	Fn9336(m, ah, J, I, K)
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
	Fn9206(m, dk+62710, o, dk+2134)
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
	dM = Fn9333(m, l3, l1+l2<<2, b+96, aQ, b+80, l2, aM, dL+62800, aQ)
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
	br = R + 5029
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
	bJ = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[104])))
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
	ec = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[105])))
	ed = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[106])))
	ee = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[107])))
	ef = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[108])))
	h = Fn9200(m, T+736256, bS, ec, d, ed, ee, ef)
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
	eg = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[107])))
	a0 = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[109])))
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
	bY = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[110])))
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
	ei = m.G15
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
	a1 = Fn9209(m, a0)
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
	er = Fn9204(m, y, aj, ak, b7)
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
	es = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[107])))
	a4 = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[109])))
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
	A = Fn9204(m, z, an, am, cm)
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
	cs = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[111])))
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
	cz = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[112])))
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
	eu = m.G15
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
	a5 = Fn9209(m, a4)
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
	cE = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[113])))
	eI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(eI)+76))
	if cF == 0 {
		goto aZ
	}
	eJ = m.G11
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
	eL = m.G11
	eM = m.Env.PyObject_SetAttr(m, c, cE, eL)
	a = m.M
	cG = eM
	goto a0
a1:
	cI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cI
	cJ = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[107])))
	a9 = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[109])))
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
	eU = Fn9204(m, B, ao, aq, cR)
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
	eP = m.G15
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	eR = m.Env.PyErr_GivenExceptionMatches(m, cL, eQ)
	a = m.M
	if eR == 0 {
		goto S
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a5:
	cM = Fn9209(m, a9)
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
	Fn9206(m, bd+62710, bc, bd+2134)
	a = m.M
	Fn9335(m, ah, b+124, b+120, b+116)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[114])))
	c0 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < c0 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = c0 + 1
a9:
	eY = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eY
	eZ = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[115])))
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
	e1 = m.G10
	if c4 == e1 {
		goto ba
	}
	e2 = m.G5
	if u != e2 {
		c5 = m.G1
		e3 = *(*int32)(unsafe.Add(a, uint32(c4)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = c5 + 18771
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = e3
		e4 = m.G13
		e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
		e6 = m.Env.PyErr_Format(m, e5, c5+18399, b+32)
		a = m.M
		C = u
		D = c3
		goto b
	}
ba:
	c6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c6
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = u
	e7 = m.G13
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	aa = Fn9204(m, e8, b+100, -2147483647, c6)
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
	Fn9240(m, aa, ab, ab, e9)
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
func Fn9736(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	fF = *(*int64)(unsafe.Add(a, uint32(eb)+uint32(_consts[116])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aD + 7402
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aD + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aD + 89434
	ej = m.G13
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = m.Env.PyErr_Format(m, ek, aD+88888, b)
	a = m.M
a:
	d9 = m.G1
	Fn9467(m, d9+7313, 764, d9+2593)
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
	Fn9467(m, d4+7313, aU, d4+2593)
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
	Fn9467(m, dQ+7313, aM, dQ+2593)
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
	Fn9467(m, dB+7313, aH, dB+2593)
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
	df = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[122])))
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
	Fn9467(m, de+7313, 765, de+2593)
	a = m.M
	t = 0
	goto c
u:
	ep = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[119])))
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
	em = m.G15
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = m.Env.PyErr_GivenExceptionMatches(m, bz, en)
	a = m.M
	if eo == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ay:
	bA = Fn9486(m, aY)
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
	eh = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[117])))
	aY = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[118])))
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
	ed = Fn9620(m, l3, l1+l2<<2, b+64, b+60, l2, aW, ec+7402)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aB + 7402
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aB + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aB + 89434
	ee = m.G13
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = m.Env.PyErr_Format(m, ef, aB+88888, b+32)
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
	et = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[117])))
	aZ = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[118])))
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
	bJ = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[120])))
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
	ev = m.G15
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = m.Env.PyErr_GivenExceptionMatches(m, bH, ew)
	a = m.M
	if ex == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aG:
	bI = Fn9486(m, aZ)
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
	eD = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[121])))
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
	c = Fn9476(m, P, bV, bW)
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
	eH = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[117])))
	a3 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[118])))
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
	b7 = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[123])))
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
	eJ = m.G15
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = m.Env.PyErr_GivenExceptionMatches(m, b5, eK)
	a = m.M
	if eL == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aP:
	b6 = Fn9486(m, a3)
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
	eQ = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[117])))
	a4 = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[118])))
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
	cf = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[124])))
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
	eZ = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[117])))
	a6 = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[118])))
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
	cn = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[125])))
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
	eS = m.G15
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	eU = m.Env.PyErr_GivenExceptionMatches(m, cd, eT)
	a = m.M
	if eU == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aX:
	ce = Fn9486(m, a4)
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
	e1 = m.G15
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	e3 = m.Env.PyErr_GivenExceptionMatches(m, cl, e2)
	a = m.M
	if e3 == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aY:
	cm = Fn9486(m, a6)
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
	e8 = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[117])))
	a7 = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[118])))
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
	cx = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[120])))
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
	fa = m.G15
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = m.Env.PyErr_GivenExceptionMatches(m, cv, fb)
	a = m.M
	if fc == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a3:
	cw = Fn9486(m, a7)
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
	ba = Fn9476(m, U, cF, cG)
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
	y = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[126])))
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
	c5 = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[127])))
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
	fr = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[117])))
	bd = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[128])))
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
	ft = m.G15
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = m.Env.PyErr_GivenExceptionMatches(m, dc, fu)
	a = m.M
	if fv != 0 {
		goto bk
	}
	aM = 769
	goto h
ak:
	dd = Fn9486(m, bd)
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
	fC = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fC
	fD = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fD
	fE = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fE
	I = Fn9476(m, X, dp, dq)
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
	aE = Fn9667(m, I, c, 0)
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
func Fn9856(m *base.Module) int32 {
	a := m.M
	var a3, b, ac, c, r, a4, a5, a6, a7, a8, a9, ad, F, ba, bb, bc int32
	var bd, be, ae, G, bf, bg, bh, bi, bj, af, s, bk, bl, bm, bn, bo int32
	var bp, ag, k, bq, br, bs, bt, bu, bv, bw, ah, H, bx, by, bz, bA int32
	var bB, ai, h, bC, bD, bE, bF, bG, bH, bI, bJ, aj, i, bK, bL, bM int32
	var ak, bN, bO, bP, bQ, al, t, bR, bS, bT, bU, bV, bW, am, I, bX int32
	var bY, bZ, b0, b1, an, j, b2, b3, b4, b5, b6, b7, b8, ao, u, b9 int32
	var ca, cb, cc, cd, ce, ap, v, cf, cg, ch, ci, cj, ck, aq, l, cl int32
	var cm, cn, co, cp, cq, cr, ar, J, cs, ct, cu, cv, cw, as, K, cx int32
	var cy, cz, cA, cB, at, L, cC, cD, cE, cF, cG, au, N, cH, cI, cJ int32
	var cK, cL, av, e, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, aw, n int32
	var cW, cX, cY, cZ, c0, c1, c2, ax, w, c3, c4, c5, c6, c7, c8, ay int32
	var O, c9, da, db, dc, dd, az, d, de, df, dg, dh, di, dj, dk, dl int32
	var dm, dn, do, dp, aA, P, dq, dr, ds, dt, du, aB, Q, dv, dw, dx int32
	var dy, dz, aC, R, dA, dB, dC, dD, dE, aD, S, dF, dG, dH, dI, dJ int32
	var aE, T, dK, dL, dM, dN, dO, aF, U, dP, dQ, dR, dS, dT, aG, f int32
	var dU, dV, dW, dX, dY, dZ, d0, d1, d2, aH, x, d3, d4, d5, d6, d7 int32
	var d8, aI, y, d9, ea, eb, ec, ed, ee, aJ, z, ef, eg, eh, ei, ej int32
	var ek, aK, V, el, em, en, eo, ep, aL, W, eq, er, es, et, eu, aM int32
	var X, ev, ew, ex, ey, ez, aN, A, eA, eB, eC, eD, eE, eF, aO, B int32
	var eG, eH, eI, eJ, eK, eL, aP, o, eM, eN, eO, eP, eQ, eR, eS, aQ int32
	var g, eT, eU, eV, eW, eX, eY, eZ, e0, e1, aR, C, e2, e3, e4, e5 int32
	var e6, e7, aS, p, e8, e9, fa, fb, fc, fd, fe, aT, D, ff, fg, fh int32
	var fi, fj, fk, aU, Y, fl, fm, fn, fo, fp, aV, q, fq, fr, fs, ft int32
	var fu, fv, fw, aW, E, fx, fy, fz, fA, fB, fC, aX, aY, aZ, aa, a0 int32
	var ab, a1, a2, Z int32
	var fD int64
	a3 = m.G0
	b = a3 - 224
	m.G0 = b
	ac = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		Z = ac
		goto b
	}
	r = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[135])))
	a8 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[136])))
	a9 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[137])))
	ad = Fn9873(m, b+188, b+192, a7, a8, a9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[138]))) = ad
	if ad == 0 {
		goto a
	}
	F = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[135])))
	bd = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[141])))
	be = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[142])))
	ae = Fn9873(m, b+184, b+192, bc, bd, be, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[143]))) = ae
	if ae == 0 {
		goto a
	}
	G = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[135])))
	bi = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[145])))
	bj = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[146])))
	af = Fn9873(m, b+180, b+192, bh, bi, bj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[147]))) = af
	if af == 0 {
		goto a
	}
	s = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[135])))
	bo = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[151])))
	bp = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[152])))
	ag = Fn9873(m, b+176, b+192, bn, bo, bp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[153]))) = ag
	if ag == 0 {
		goto a
	}
	k = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[135])))
	bv = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[158])))
	bw = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[159])))
	ah = Fn9873(m, b+172, b+192, bu, bv, bw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[160]))) = ah
	if ah == 0 {
		goto a
	}
	H = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[135])))
	bA = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[162])))
	bB = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[163])))
	ai = Fn9873(m, b+168, b+192, bz, bA, bB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[164]))) = ai
	if ai == 0 {
		goto a
	}
	h = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[135])))
	bI = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[167])))
	bJ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[168])))
	aj = Fn9873(m, b+164, b+192, bH, bI, bJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[169]))) = aj
	if aj == 0 {
		goto a
	}
	i = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bM
	ak = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ak
	bN = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[135])))
	bP = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[174])))
	bQ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[175])))
	al = Fn9873(m, b+160, b+192, bO, bP, bQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[176]))) = al
	if al == 0 {
		goto a
	}
	t = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[135])))
	bV = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[178])))
	bW = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[179])))
	am = Fn9873(m, b+156, b+192, bU, bV, bW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[180]))) = am
	if am == 0 {
		goto a
	}
	I = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[135])))
	b0 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[182])))
	b1 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[183])))
	an = Fn9873(m, b+152, b+192, bZ, b0, b1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[184]))) = an
	if an == 0 {
		goto a
	}
	j = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b5
	fD = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[187])))
	*(*int64)(unsafe.Add(a, uint32(b)+204)) = base.I64_rotl(fD, int64(32))
	b6 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[135])))
	b7 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[188])))
	b8 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[189])))
	ao = Fn9873(m, b+148, b+192, b6, b7, b8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[190]))) = ao
	if ao == 0 {
		goto a
	}
	u = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[135])))
	cd = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[192])))
	ce = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[193])))
	ap = Fn9873(m, b+144, b+192, cc, cd, ce, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[194]))) = ap
	if ap == 0 {
		goto a
	}
	v = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[135])))
	cj = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[198])))
	ck = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[199])))
	aq = Fn9873(m, b+140, b+192, ci, cj, ck, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[200]))) = aq
	if aq == 0 {
		goto a
	}
	l = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[135])))
	cq = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[203])))
	cr = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[204])))
	ar = Fn9873(m, b+136, b+192, cp, cq, cr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[205]))) = ar
	if ar == 0 {
		goto a
	}
	J = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[135])))
	cv = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[178])))
	cw = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[207])))
	as = Fn9873(m, b+132, b+192, cu, cv, cw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[208]))) = as
	if as == 0 {
		goto a
	}
	K = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[135])))
	cA = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[210])))
	cB = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[211])))
	at = Fn9873(m, b+128, b+192, cz, cA, cB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[212]))) = at
	if at == 0 {
		goto a
	}
	L = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[135])))
	cF = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[182])))
	cG = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[207])))
	au = Fn9873(m, b+124, b+192, cE, cF, cG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[214]))) = au
	if au == 0 {
		goto a
	}
	N = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[135])))
	cK = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[216])))
	cL = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[217])))
	av = Fn9873(m, b+120, b+192, cJ, cK, cL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[218]))) = av
	if av == 0 {
		goto a
	}
	e = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[135])))
	cU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[224])))
	cV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[225])))
	aw = Fn9873(m, b+116, b+192, cT, cU, cV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[226]))) = aw
	if aw == 0 {
		goto a
	}
	n = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[135])))
	c1 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[158])))
	c2 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[230])))
	ax = Fn9873(m, b+112, b+192, c0, c1, c2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[231]))) = ax
	if ax == 0 {
		goto a
	}
	w = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[135])))
	c7 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[234])))
	c8 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[235])))
	ay = Fn9873(m, b+108, b+192, c6, c7, c8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[236]))) = ay
	if ay == 0 {
		goto a
	}
	O = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = da
	db = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[135])))
	dc = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[238])))
	dd = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[239])))
	az = Fn9873(m, b+104, b+192, db, dc, dd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[240]))) = az
	if az == 0 {
		goto a
	}
	d = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = de
	df = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[135])))
	dn = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[245])))
	do = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[246])))
	dp = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dp
	aA = Fn9873(m, b+100, b+192, dm, dn, do, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[248]))) = aA
	if aA == 0 {
		goto a
	}
	P = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[135])))
	dt = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[250])))
	du = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[251])))
	aB = Fn9873(m, b+96, b+192, ds, dt, du, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[252]))) = aB
	if aB == 0 {
		goto a
	}
	Q = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[135])))
	dy = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[185])))
	dz = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[254])))
	aC = Fn9873(m, b+92, b+192, dx, dy, dz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[255]))) = aC
	if aC == 0 {
		goto a
	}
	R = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[135])))
	dD = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[257])))
	dE = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[254])))
	aD = Fn9873(m, b+88, b+192, dC, dD, dE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[258]))) = aD
	if aD == 0 {
		goto a
	}
	S = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[135])))
	dI = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[260])))
	dJ = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[254])))
	aE = Fn9873(m, b+84, b+192, dH, dI, dJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[261]))) = aE
	if aE == 0 {
		goto a
	}
	T = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[135])))
	dN = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[263])))
	dO = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[254])))
	aF = Fn9873(m, b+80, b+192, dM, dN, dO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[264]))) = aF
	if aF == 0 {
		goto a
	}
	U = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[135])))
	dS = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[266])))
	dT = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[267])))
	aG = Fn9873(m, b+76, b+192, dR, dS, dT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[268]))) = aG
	if aG == 0 {
		goto a
	}
	f = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[135])))
	d1 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[271])))
	d2 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[272])))
	aH = Fn9873(m, b+72, b+192, d0, d1, d2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[273]))) = aH
	if aH == 0 {
		goto a
	}
	x = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[135])))
	d7 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[275])))
	d8 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[276])))
	aI = Fn9873(m, b+68, b+192, d6, d7, d8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[277]))) = aI
	if aI == 0 {
		goto a
	}
	y = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[135])))
	ed = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[279])))
	ee = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[280])))
	aJ = Fn9873(m, b+64, b+192, ec, ed, ee, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[281]))) = aJ
	if aJ == 0 {
		goto a
	}
	z = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[135])))
	ej = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[283])))
	ek = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[284])))
	aK = Fn9873(m, b+60, b+192, ei, ej, ek, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[285]))) = aK
	if aK == 0 {
		goto a
	}
	V = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = el
	em = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = em
	en = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[135])))
	eo = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[287])))
	ep = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[288])))
	aL = Fn9873(m, b+56, b+192, en, eo, ep, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[289]))) = aL
	if aL == 0 {
		goto a
	}
	W = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = er
	es = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[135])))
	et = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[291])))
	eu = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[292])))
	aM = Fn9873(m, b+52, b+192, es, et, eu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[293]))) = aM
	if aM == 0 {
		goto a
	}
	X = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[135])))
	ey = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[295])))
	ez = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[296])))
	aN = Fn9873(m, b+48, b+192, ex, ey, ez, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[297]))) = aN
	if aN == 0 {
		goto a
	}
	A = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[135])))
	eE = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[300])))
	eF = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[301])))
	aO = Fn9873(m, b+44, b+192, eD, eE, eF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[302]))) = aO
	if aO == 0 {
		goto a
	}
	B = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[135])))
	eK = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[305])))
	eL = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[306])))
	aP = Fn9873(m, b+40, b+192, eJ, eK, eL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[307]))) = aP
	if aP == 0 {
		goto a
	}
	o = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[135])))
	eR = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[310])))
	eS = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[311])))
	aQ = Fn9873(m, b+36, b+192, eQ, eR, eS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[312]))) = aQ
	if aQ == 0 {
		goto a
	}
	g = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[135])))
	e0 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[318])))
	e1 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[319])))
	aR = Fn9873(m, b+32, b+192, eZ, e0, e1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[320]))) = aR
	if aR == 0 {
		goto a
	}
	C = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[135])))
	e6 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[322])))
	e7 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[323])))
	aS = Fn9873(m, b+28, b+192, e5, e6, e7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[324]))) = aS
	if aS == 0 {
		goto a
	}
	p = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[135])))
	fd = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[327])))
	fe = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[328])))
	aT = Fn9873(m, b+24, b+192, fc, fd, fe, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[329]))) = aT
	if aT == 0 {
		goto a
	}
	D = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[135])))
	fj = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[331])))
	fk = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[332])))
	aU = Fn9873(m, b+20, b+192, fi, fj, fk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[333]))) = aU
	if aU == 0 {
		goto a
	}
	Y = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[135])))
	fo = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[335])))
	fp = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[336])))
	aV = Fn9873(m, b+16, b+192, fn, fo, fp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[337]))) = aV
	if aV == 0 {
		goto a
	}
	q = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fq
	fr = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[135])))
	fv = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[340])))
	fw = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[341])))
	aW = Fn9873(m, b+12, b+192, fu, fv, fw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[342]))) = aW
	if aW == 0 {
		goto a
	}
	E = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[344])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fz
	fA = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[135])))
	fB = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[345])))
	fC = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[346])))
	aX = Fn9873(m, b+8, b+192, fA, fB, fC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[347]))) = aX
	if aX == 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aY {
		Z = 0
		goto b
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ
	aa = 0
	if aZ == aa {
		a2 = aa
		goto c
	}
	Z = aa
b:
	m.G0 = b + 224
	return Z
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	Z = a2
	goto b
a:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a0 {
		Z = ac
		goto b
	}
	ab = -1
	a1 = a0 + ab
	*(*int32)(unsafe.Add(a, uint32(c))) = a1
	if a1 != 0 {
		Z = ab
		goto b
	}
	a2 = ab
	goto c
}
