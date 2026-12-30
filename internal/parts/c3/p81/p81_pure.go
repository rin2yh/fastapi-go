//go:build !arm64 && !amd64

package p81

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p80"
	"unsafe"
)

func Fn1571(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = am + 65908
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = am + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = am + 21920
	d0 = m.G12
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = m.Env.PyErr_Format(m, d1, am+104287, b)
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
	Fn1222(m, dV+65872, 1044, dV+1806)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aG + 65908
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aG + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aG + 21920
	ga = m.G12
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	gc = m.Env.PyErr_Format(m, gb, aG+104287, b+32)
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
	Fn1174(m, u)
	a = m.M
	Fn1174(m, w)
	a = m.M
	Fn1174(m, v)
	a = m.M
	Fn1174(m, x)
	a = m.M
	dI = m.G1
	Fn1222(m, dI+65872, y, dI+1806)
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
	d4 = Fn1434(m, l3, bt, b+64, b+56, l2, al, d3+65908)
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
	dZ = Fn1434(m, l3, bt, b+64, b+56, l2, al, dY+65908)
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
	ej = m.G16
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
	bJ = Fn1225(m, aR)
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
	s = Fn1209(m, fY)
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
	c4 = m.G9
	bk = base.B2i32(f == c4)
	if f == c4 {
		av = bk
		goto s
	}
	fV = m.G10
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
	fT = m.G10
	Q = fT
	goto t
v:
	fS = m.G9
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
	fQ = m.G10
	L = fQ
	goto w
y:
	fP = m.G9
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
	cB = Fn1454(m, o, D)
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
	fB = m.G9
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
	eC = m.G9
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
	cg = Fn1454(m, l, C)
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
	e9 = m.G9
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
	fa = m.G10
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
	eD = m.G9
	if g == d {
		F = eD
		goto e
	}
	bY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eE = m.G28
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
	eF = m.G9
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
	eI = m.G29
	if bY != eI {
		goto J
	}
	eJ = Fn1537(m, g, d)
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
	eR = m.G16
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
	ca = Fn1225(m, a0)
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
	fi = m.G16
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
	cu = Fn1225(m, a2)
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
	cR = m.G9
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	fJ = m.G5
	if 1073741823 < cS {
		r = fJ
		bl = 1
		G = cR
		goto r
	}
	cT = 1
	cU = m.G9
	*(*int32)(unsafe.Add(a, uint32(cU))) = cS + cT
	fK = m.G5
	r = fK
	bl = cT
	G = cU
	goto r
aL:
	fC = m.G9
	if h == e {
		E = fC
		goto f
	}
	cK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fD = m.G28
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
	fE = m.G9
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
	fH = m.G29
	if cK != fH {
		goto N
	}
	fI = Fn1537(m, h, e)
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
	f8 = m.G21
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
	Fn1174(m, aw)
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
	Fn1263(m, ac, dz, dz)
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
func Fn3339(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ae, bq, b, af, y, ag, N, ah, O, ai, P, aj, br, bs, Q, ak int32
	var R, al, S, am, z, bt, bu, bv, bw, bx, an, ao, T, U, by, V int32
	var W, l, n, bz, bA, bB, bC, ap, f, bD, aq, bE, bF, bG, X, A int32
	var ar, as, j, bH, at, B, au, C, av, aw, ax, ay, bI, bJ, bK, bL int32
	var az, g, bM, bN, d, h, aA, bO, bP, bQ, Y, bR, aB, bS, bT, bU int32
	var bV, bW, bX, bY, bZ, b0, b1, b2, b3, o, i, aC, b4, b5, b6, aD int32
	var p, aE, aF, b7, b8, Z, aa, aG, aH, aI, aJ, aK, q, aL, ab, r int32
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, b9, ca, cb, cc, aV, cd, ce int32
	var cf, aW, ac, cg, s, ch, t, ci, e, aX, aY, u, aZ, D, a0, cj int32
	var ck, a1, a2, cl, a3, cm, cn, a4, a5, a6, co, cp, cq, cr, cs, v int32
	var a7, a8, a9, ba, c, bb, ad, bc, E, F, bd, be, k, G, bf, bg int32
	var H, bh, bi, w, I, ct, cu, cv, J, bj, bk, K, bl, bm, L, bn int32
	var bo, bp, x int32
	var cw, cx int64
	_, _, _, _, _, _, _, _ = bv, bG, bK, bQ, cb, cf, cs, cv
	ae = 0
	bq = m.G0
	b = bq - 208
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 0
	af = m.G1
	cw = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cx
	if l3 == ae {
		goto n
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto c
	}
	if y == 0 {
		goto n
	}
	ag = l1 + l2<<2
	switch l2 {
	case 0:
		goto E
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 3
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = z + 58889
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = z + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = z + 21920
	bt = m.G12
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_Format(m, bu, z+104287, b+96)
	a = m.M
d:
	K = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if K == 0 {
		goto g
	}
	bl = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bl {
		goto g
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bm
	if bm != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
g:
	L = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if L == 0 {
		goto h
	}
	bn = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bn {
		goto h
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bo
	if bo != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
h:
	bp = m.G1
	Fn3081(m, bp+58842, 1931, bp+843)
	a = m.M
	x = 0
e:
	m.G0 = b + 208
	return x
c:
	J = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if J == 0 {
		goto d
	}
	bj = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bj {
		goto d
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bk
	if bk != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+144))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 3
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = I + 58889
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = I + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = I + 21920
	ct = m.G12
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = m.Env.PyErr_Format(m, cu, I+104287, b+128)
	a = m.M
	goto c
H:
	w = n + 2
	goto b
I:
	w = n + 3
	goto b
J:
	w = l2 + U
	goto b
f:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bD = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if bD != 0 {
		goto K
	}
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aq + 48253
	bE = m.G13
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_Format(m, bF, aq+57119, b)
	a = m.M
	c = 1933
a:
	bb = m.G1
	Fn3081(m, bb+58842, c, bb+843)
	a = m.M
	ad = 0
	bc = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bc == ad {
		k = ad
		goto i
	}
	E = ad
	F = bc
L:
	bd = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bd {
		k = E
		goto i
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = be
	if be != 0 {
		k = E
		goto i
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	k = E
i:
	G = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if G == 0 {
		goto j
	}
	bf = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bf {
		goto j
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bg
	if bg != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
j:
	H = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if H == 0 {
		x = k
		goto e
	}
	bh = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bh {
		x = k
		goto e
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bi
	if bi != 0 {
		x = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	x = k
	goto e
q:
	an = 3
	ao = l2 & an
	if ao == an {
		W = l2
		goto M
	}
	T = b + 184 + l2<<2
	U = 0
N:
	by = *(*int32)(unsafe.Add(a, uint32(T)))
	if by == 0 {
		goto J
	}
	V = U + 1
	if ao^V != 3 {
		T = T + 4
		U = V
		goto N
	}
	W = l2 + V
M:
	if uint32(l2) < 3 {
		goto f
	}
	l = b + 184 + W<<2
	n = W
O:
	bz = *(*int32)(unsafe.Add(a, uint32(l)))
	if bz == 0 {
		w = n
		goto b
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if bA != 0 {
		goto P
	}
	w = n + 1
	goto b
E:
	bw = m.G1
	bx = Fn3189(m, l3, ag, b+160, b+184, l2, y, bw+58889)
	a = m.M
	if bx < 0 {
		goto c
	}
	goto q
n:
	if l2 != 3 {
		goto G
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ak {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ak + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < al {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = al + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	am = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < am {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = am + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = S
	goto f
o:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aj {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aj + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = P
	br = m.G1
	bs = Fn3189(m, l3, ag, b+160, b+184, l2, y, br+58889)
	a = m.M
	if bs < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto q
p:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ai {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ai + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = O
	goto o
F:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ah {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ah + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = N
	goto p
P:
	bB = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if bB == 0 {
		goto H
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if bC == 0 {
		goto I
	}
	ap = n + 4
	if ap != 3 {
		l = l + 16
		n = ap
		goto O
	}
	goto f
K:
	X = *(*int32)(unsafe.Add(a, uint32(b)+184))
	A = 1933
	ar = *(*int32)(unsafe.Add(a, uint32(b)+192))
	as = *(*int32)(unsafe.Add(a, uint32(b)+188))
	j = Fn3281(m, ar, as)
	a = m.M
	if j == 0 {
		c = A
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(f)+20))
	at = Fn3203(m, bH, j, 1)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	if at == 0 {
		goto W
	}
	if 1073741823 < B {
		goto r
	}
	au = B + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = au
	if au != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
r:
	C = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = at
	if C == 0 {
		goto k
	}
	av = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < av {
		goto k
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aw
	if aw != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
k:
	ax = *(*int32)(unsafe.Add(a, uint32(f)+48))
	if ax != 0 {
		goto X
	}
	ay = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ay + 48249
	bI = m.G13
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, ay+57119, b+16)
	a = m.M
	c = 1934
	goto a
s:
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a7 {
		goto t
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a8
	if a8 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	if v == 0 {
		c = g
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a9 {
		c = g
		goto a
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ba
	if ba != 0 {
		c = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	c = g
	goto a
u:
	v = 0
	goto s
l:
	c = 1936
	goto a
v:
	co = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = co
	cp = m.G1
	cq = m.G12
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = m.Env.PyErr_Format(m, cr, cp+61493, b+64)
	a = m.M
	goto l
Y:
	a5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a5 {
		c = s
		goto a
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a6
	if a6 != 0 {
		c = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = s
	goto a
W:
	if 1073741823 < B {
		c = A
		goto a
	}
	a4 = B + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a4
	if a4 != 0 {
		c = A
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	c = A
	goto a
X:
	bL = *(*int32)(unsafe.Add(a, uint32(f)+20))
	az = Fn3251(m, bL, ax)
	a = m.M
	if !(0 <= az) {
		c = 1934
		goto a
	}
	if az == 0 {
		goto Z
	}
	g = 1935
	bM = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[16])))
	d = Fn3063(m, bN)
	a = m.M
	if d == 0 {
		c = g
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+48))
	if h != 0 {
		goto aa
	}
	aA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aA + 48249
	bO = m.G13
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, aA+57119, b+80)
	a = m.M
	goto u
Z:
	aT = *(*int32)(unsafe.Add(a, uint32(f)+56))
	if aT != 0 {
		goto ab
	}
	aU = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aU + 33051
	b9 = m.G13
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_Format(m, ca, aU+57119, b+32)
	a = m.M
	goto l
aa:
	Y = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bR = m.G27
	if Y != bR {
		goto ac
	}
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aB {
		i = h
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aB + 1
	bS = *(*int32)(unsafe.Add(a, uint32(f)+48))
	o = bS
m:
	if o == 0 {
		goto u
	}
	i = o
ad:
	aC = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = i
	b6 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(i)+16))
	p = Fn3230(m, b+160, 3, b6+38, aD<<25>>31+int32(uint32(aD)>>2)&7)
	a = m.M
	if p == 0 {
		v = i
		goto s
	}
	aE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aE {
		goto w
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aF
	if aF != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b8 = m.G21
	if b7 == b8 {
		goto ae
	}
	aK = -2147483647
	q = d
	aL = b + 204
	ab = 0
af:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = p
	r = Fn3071(m, q, aL, aK, 0)
	a = m.M
	Fn3049(m, ab)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aM {
		goto x
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aN
	if aN != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
x:
	aO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aO {
		goto y
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aP
	if aP != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
y:
	if r == 0 {
		c = g
		goto a
	}
	aQ = 0
	Fn3118(m, r, aQ, aQ)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aR {
		c = g
		goto a
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aS
	if aS != 0 {
		c = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	c = g
	goto a
ac:
	bT = m.G28
	if Y == bT {
		bU = m.G28
		bV = *(*int32)(unsafe.Add(a, uint32(bU)+44))
		bW = m.T0[bV].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		o = bW
		goto m
	}
	bX = m.G29
	if Y == bX {
		bY = m.G29
		bZ = *(*int32)(unsafe.Add(a, uint32(bY)+44))
		b0 = m.T0[bZ].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		o = b0
		goto m
	}
	b1 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[19])))
	b3 = m.Env.PyObject_Format(m, h, b2)
	a = m.M
	o = b3
	goto m
ae:
	Z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aG {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aG + 1
ag:
	aH = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aH {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aH + 1
ah:
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aI {
		goto z
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	if aJ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	aK = 2
	q = Z
	aL = b + 200
	ab = aa
	goto af
ab:
	cc = m.G5
	if aT == cc {
		aV = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = aV + 65311
		cd = m.G4
		ce = *(*int32)(unsafe.Add(a, uint32(cd)))
		cf = m.Env.PyErr_Format(m, ce, aV+104538, b+48)
		a = m.M
		goto l
	}
	aW = *(*int32)(unsafe.Add(a, uint32(X)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(aW)+56))
	if ac == 0 {
		goto v
	}
	cg = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if cg == 0 {
		goto v
	}
	s = 1936
	ch = m.G5
	t = m.Env.PySlice_New(m, as, ar, ch)
	a = m.M
	if t == 0 {
		c = s
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	e = m.T0[ci].(func(*base.Module, int32, int32) int32)(m, X, t)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aX {
		goto A
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aY
	if aY != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
A:
	if e == 0 {
		c = s
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)+56))
	aZ = *(*int32)(unsafe.Add(a, uint32(u)+16))
	D = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if aZ <= D {
		goto B
	}
	if D <= aZ>>1 {
		goto B
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = a0 + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = D + 1
	cj = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(cj+D<<2))) = e
C:
	a1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a1 {
		goto D
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a2
	if a2 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
D:
	cl = m.G5
	a3 = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < a3 {
		goto aj
	}
	cm = m.G5
	*(*int32)(unsafe.Add(a, uint32(cm))) = a3 + 1
aj:
	cn = m.G5
	E = cn
	F = X
	goto L
B:
	ck = m.Env.PyList_Append(m, u, e)
	a = m.M
	if ck == -1 {
		goto Y
	}
	goto C
	goto C
}
func Fn4603(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bO, eE, b, bP, az, bQ, a2, bR, a3, bS, a4, bT, eF, bU, eG, a5 int32
	var bV, a6, bW, a7, bX, aA, eH, eI, eJ, eK, bY, eL, bZ, b0, a8, a9 int32
	var eM, ba, bb, y, z, eN, eO, eP, eQ, b1, eR, h, bc, l, b2, b3 int32
	var eS, bd, eT, U, b4, b5, eU, eV, eW, b6, be, f, eX, b7, eY, eZ int32
	var e0, b8, e1, e2, b9, e3, ca, cb, cc, cd, t, ce, cf, e4, e5, bf int32
	var bg, cg, ch, e6, aB, aC, bh, bi, V, ci, cj, q, ck, cl, W, c int32
	var d, e, X, e7, A, cm, cn, co, B, cp, cq, aD, j, cr, e8, e9 int32
	var cs, ct, cu, cv, bj, fa, cw, fb, aE, bk, aF, cx, aG, Y, n, u int32
	var r, fc, fd, cy, fe, bl, cz, bm, cA, bn, cB, aH, bo, cC, ff, fg int32
	var fh, cD, cE, aI, cF, cG, cH, bp, fi, cI, cJ, cK, bq, fj, fk, cL int32
	var cM, cN, fl, cO, fm, cP, k, fn, br, bs, bt, cQ, bu, cR, cS, fo int32
	var bv, cT, cU, bw, cV, bx, by, cW, Z, cX, cY, o, cZ, c0, c1, c2 int32
	var c3, c4, c5, v, C, fp, fq, c6, fr, bz, c7, bA, c8, bB, c9, bC int32
	var da, db, aa, dc, dd, de, df, g, bD, fs, bE, dg, ft, fu, p, aJ int32
	var fv, fw, i, bF, dh, di, s, dj, ab, dk, dl, fx, fy, fz, aK, bG int32
	var dm, dn, do, dp, dq, bH, dr, ac, ds, D, dt, du, dv, dw, bI, bJ int32
	var dx, dy, aL, aM, aN, bK, bL, bM, dz, fA, fB, fC, dA, dB, dC, dD int32
	var dE, dF, w, aO, dG, dH, fD, fE, ad, fF, fG, fH, fI, ae, aP, E int32
	var dI, dJ, dK, dL, dM, dN, aQ, dO, F, G, H, I, J, K, L, N int32
	var dP, af, ag, ah, ai, aj, ak, x, al, am, an, dQ, dR, aR, aS, dS int32
	var dT, dU, dV, dW, dX, ao, ap, aq, ar, as, at, bN, au, dY, dZ, d0 int32
	var av, d1, d2, d3, aw, aT, d4, d5, aU, d6, d7, d8, d9, ea, eb, ec int32
	var ed, ee, O, P, Q, R, S, T, ef, eg, eh, ei, ej, ek, el, em int32
	var en, eo, ep, eq, aV, er, es, aW, et, eu, aX, ev, ew, ax, aY, fJ int32
	var fK, fL, aZ, ex, ey, a0, ez, eA, a1, eB, eC, eD, ay int32
	var fM, fN int64
	_, _, _ = eJ, e0, fL
	bO = 0
	eE = m.G0
	b = eE - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	bP = m.G1
	fM = *(*int64)(unsafe.Add(a, uint32(bP)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(bP)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fN
	if l3 == bO {
		goto I
	}
	az = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if az < 0 {
		goto c
	}
	if az == 0 {
		goto I
	}
	bQ = l1 + l2<<2
	switch l2 {
	case 0:
		goto ak
	case 1:
		goto J
	case 2:
		goto K
	case 3:
		goto al
	default:
	}
am:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3
	aA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aA + 15582
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aA + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aA + 21920
	eH = m.G12
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = m.Env.PyErr_Format(m, eI, aA+104287, b+16)
	a = m.M
d:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if a0 == 0 {
		goto m
	}
	ez = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ez {
		goto m
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = eA
	if eA != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
m:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if a1 == 0 {
		goto n
	}
	eB = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < eB {
		goto n
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = eC
	if eC != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
n:
	eD = m.G1
	Fn4346(m, eD+15575, 1273, eD+2225)
	a = m.M
	ay = 0
e:
	m.G0 = b + 128
	return ay
c:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aZ == 0 {
		goto d
	}
	ex = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < ex {
		goto d
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ey
	if ey != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 3
	aY = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aY + 15582
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aY + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aY + 21920
	fJ = m.G12
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fL = m.Env.PyErr_Format(m, fK, aY+104287, b+48)
	a = m.M
	goto c
an:
	ax = z + 2
	goto a
ao:
	ax = z + 3
	goto a
ap:
	ax = l2 + a9
	goto a
f:
	eR = *(*int32)(unsafe.Add(a, uint32(b)+108))
	h = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bc
	l = m.Env.PyDict_New(m)
	a = m.M
	if l != 0 {
		goto aq
	}
	aR = bc
	aS = 1276
o:
	dS = 0
	dT = dS
	dU = aR
	dV = aS
	dW = dS
ar:
	dX = 0
	ao = dX
	ap = dT
	aq = dX
	ar = dU
	as = dV
	at = dW
g:
	bN = 0
	au = bN
	dY = ao
	dZ = ap
	d0 = aq
	av = bN
	d1 = ar
	d2 = as
	d3 = at
	aw = bN
as:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aT == 0 {
		goto p
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < d4 {
		goto p
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = d5
	if d5 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
p:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aU == 0 {
		goto q
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < d6 {
		goto q
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = d7
	if d7 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
q:
	if aw == 0 {
		goto r
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < d8 {
		goto r
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = d9
	if d9 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
r:
	if au == 0 {
		goto s
	}
	ea = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ea {
		goto s
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = eb
	if eb != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
s:
	if av == 0 {
		goto t
	}
	ec = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ec {
		goto t
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = ed
	if ed != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
t:
	ee = m.G1
	Fn4346(m, ee+15575, d2, ee+2225)
	a = m.M
	O = 0
	P = dY
	Q = dZ
	R = d0
	S = d1
	T = d3
L:
	if l == 0 {
		goto u
	}
	ef = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ef {
		goto u
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eg
	if eg != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
u:
	if S == 0 {
		goto v
	}
	eh = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eh {
		goto v
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ei
	if ei != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
v:
	if T == 0 {
		goto w
	}
	ej = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ej {
		goto w
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ek
	if ek != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
w:
	if Q == 0 {
		goto x
	}
	el = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < el {
		goto x
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = em
	if em != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
x:
	if R == 0 {
		goto y
	}
	en = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < en {
		goto y
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eo
	if eo != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
y:
	if P == 0 {
		goto z
	}
	ep = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ep {
		goto z
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eq
	if eq != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
z:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aV == 0 {
		goto A
	}
	er = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < er {
		goto A
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = es
	if es != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
A:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aW == 0 {
		goto B
	}
	et = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < et {
		goto B
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = eu
	if eu != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
B:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aX == 0 {
		ay = O
		goto e
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ev {
		ay = O
		goto e
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = ew
	if ew != 0 {
		ay = O
		goto e
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	ay = O
	goto e
M:
	bZ = 3
	b0 = l2 & bZ
	if b0 == bZ {
		bb = l2
		goto at
	}
	a8 = b + 104 + l2<<2
	a9 = 0
au:
	eM = *(*int32)(unsafe.Add(a, uint32(a8)))
	if eM == 0 {
		goto ap
	}
	ba = a9 + 1
	if b0^ba != 3 {
		a8 = a8 + 4
		a9 = ba
		goto au
	}
	bb = l2 + ba
at:
	if uint32(l2) < 3 {
		goto f
	}
	y = b + 104 + bb<<2
	z = bb
av:
	eN = *(*int32)(unsafe.Add(a, uint32(y)))
	if eN == 0 {
		ax = z
		goto a
	}
	eO = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if eO != 0 {
		goto aw
	}
	ax = z + 1
	goto a
ak:
	eK = m.G1
	bY = 0
	eL = Fn4490(m, l3, bQ, b+80, b+104, l2, az, eK+15582, bY)
	a = m.M
	if eL < bY {
		goto c
	}
	goto M
I:
	if l2 != 3 {
		goto am
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bV = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bV {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bV + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < bW {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = bW + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < bX {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = bX + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a7
	goto f
J:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bT = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < bT {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = bT + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a4
	eF = m.G1
	bU = 0
	eG = Fn4490(m, l3, bQ, b+80, b+104, l2, az, eF+15582, bU)
	a = m.M
	if eG < bU {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto M
K:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < bS {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = bS + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a3
	goto J
al:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bR {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bR + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a2
	goto K
aw:
	eP = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if eP == 0 {
		goto an
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(y+12)))
	if eQ == 0 {
		goto ao
	}
	b1 = z + 4
	if b1 != 3 {
		y = y + 16
		z = b1
		goto av
	}
	goto f
aq:
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b2
	b3 = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[22])))
	bd = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[23])))
	eT = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, eS, bd, eT)
	a = m.M
	if U == b2 {
		goto aD
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b4 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = b4 + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = U
	f = U
aF:
	eX = m.G5
	if f != eX {
		goto aG
	}
	b7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b7 + 16426
	eY = m.G4
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = m.Env.PyErr_Format(m, eZ, b7+104538, b)
	a = m.M
N:
	aR = 0
	aS = 1277
	goto o
aD:
	b5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b5 == 0 {
		goto O
	}
	eU = m.G16
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = m.Env.PyErr_GivenExceptionMatches(m, b5, eV)
	a = m.M
	if eW != 0 {
		goto aH
	}
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b6
	aR = b6
	aS = 1277
	goto o
O:
	be = Fn4370(m, bd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = be
	if be == 0 {
		goto N
	}
	f = be
	goto aF
aH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto O
aG:
	b8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e1 = m.G11
	e2 = m.G1
	if b8 == e1 {
		goto aI
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[24])))
	e3 = m.G33
	if b8 != e3 {
		goto aJ
	}
aI:
	ca = m.Env.PyDict_Size(m, f)
	a = m.M
	cb = *(*int32)(unsafe.Add(a, uint32(f)))
	if cb <= 1073741823 {
		goto aK
	}
	bh = ca
	bi = 1
	V = f
P:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = V
	if V == 0 {
		goto N
	}
	ci = bh
	cj = bi
	q = V
aL:
	ck = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ck {
		goto Q
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cl
	if cl != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Q:
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = W
	c = W
	d = W
	e = W
C:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = X
	e7 = Fn4592(m, q, ci, b+124, b+116, b+120, cj)
	a = m.M
	switch e7 + 1 {
	case 0:
		af = X
		ag = X
		ah = c
		ai = X
		aj = d
		ak = 1277
		x = q
		al = W
		am = e
		an = X
		goto h
	case 1:
		goto aM
	default:
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if d == 0 {
		goto D
	}
	cm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cm {
		goto D
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cn
	if cn != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
D:
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = co
	B = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if e == co {
		goto E
	}
	cp = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cp {
		goto E
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cq
	if cq != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
	aD = 0
	j = Fn4550(m, B, aD, aD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = j
	if j == aD {
		aQ = c
		goto i
	}
	cr = *(*int32)(unsafe.Add(a, uint32(j)+4))
	e8 = m.G32
	if cr == e8 {
		goto aN
	}
	e9 = m.G31
	if cr != e9 {
		goto aO
	}
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = j
	cs = 0
	ct = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ct {
		aG = cs
		Y = cs
		goto F
	}
	cu = ct + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = cu
	cv = 0
	aE = cv
	bk = cu
	aF = cv
aP:
	if 1073741823 < bk {
		aG = aE
		Y = aF
		goto F
	}
	cx = bk + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cx
	if cx != 0 {
		aG = aE
		Y = aF
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	aG = aE
	Y = aF
F:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	n = c
	u = aG
aQ:
	r = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if Y != 0 {
		goto aR
	}
	fc = *(*int32)(unsafe.Add(a, uint32(r)+4))
	fd = m.G32
	cy = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if fc != fd {
		goto aS
	}
	if cy <= u {
		goto j
	}
	fe = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(fe+u<<2)))
	cz = *(*int32)(unsafe.Add(a, uint32(bl)))
	if cz < 1073741824 {
		bn = bl
		cB = cz
		goto R
	}
	aH = bl
S:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aH
	aI = aH
	cF = u + 1
aT:
	if n == 0 {
		goto G
	}
	cG = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cG {
		goto G
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cH
	if cH != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
G:
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bp
	fi = m.Env.PyDict_SetItem(m, l, aI, A)
	a = m.M
	if bp <= fi {
		n = aI
		u = cF
		goto aQ
	}
	cI = 0
	F = bp
	G = aI
	H = A
	I = 1279
	J = q
	K = cI
	L = B
	N = cI
b:
	dP = 0
	af = dP
	ag = F
	ah = G
	ai = dP
	aj = H
	ak = I
	x = J
	al = K
	am = L
	an = N
h:
	dQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dQ {
		goto T
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dR
	if dR != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
T:
	au = af
	dY = ag
	dZ = ah
	d0 = al
	av = ai
	d1 = aj
	d2 = ak
	d3 = am
	aw = an
	goto as
U:
	ci = 0
	cj = cd
	q = t
	goto aL
aJ:
	if b9 == 0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	cd = 0
	t = m.Env.PyObject_VectorcallMethod(m, b9, b+80, int32(-2147483647), cd)
	a = m.M
	if t != 0 {
		goto aV
	}
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ce
	aR = ce
	aS = 1277
	goto o
aK:
	cc = 1
	*(*int32)(unsafe.Add(a, uint32(f))) = cb + cc
	bh = ca
	bi = cc
	V = f
	goto P
k:
	bh = aB
	bi = 0
	V = aC
	goto P
aU:
	e6 = m.Env.PyObject_GetIter(m, f)
	a = m.M
	aB = 0
	aC = e6
	goto k
aV:
	cf = *(*int32)(unsafe.Add(a, uint32(t)+4))
	e4 = m.G31
	if cf == e4 {
		goto U
	}
	e5 = m.G32
	if cf == e5 {
		goto U
	}
	bf = m.Env.PyObject_GetIter(m, t)
	a = m.M
	bg = 0
	cg = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cg {
		aB = bg
		aC = bf
		goto k
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ch
	if ch != 0 {
		aB = bg
		aC = bf
		goto k
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	aB = bg
	aC = bf
	goto k
i:
	dO = 0
	F = dO
	G = aQ
	H = A
	I = 1278
	J = q
	K = dO
	L = B
	N = aD
	goto b
aM:
	cJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cJ {
		goto V
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cK
	if cK != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
V:
	bq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fj = m.G32
	if bq == fj {
		goto aW
	}
	fk = m.G31
	if bq != fk {
		goto aX
	}
aW:
	cL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cL {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = cL + 1
aY:
	cM = h + 12
	cN = h + 16
	fl = m.G32
	cO = *(*int32)(unsafe.Add(a, uint32(h)+8))
	fm = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bq == fl {
		goto aZ
	}
	cP = 1
	if cP <= cO {
		goto a0
	}
a1:
	dD = fm
	dE = 0
	dF = h
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dD
	w = dE
	aO = dF
a3:
	dG = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dG {
		goto W
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dH
	if dH != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
W:
	fD = *(*int32)(unsafe.Add(a, uint32(eR)+4))
	fE = *(*int32)(unsafe.Add(a, uint32(fD)+64))
	if fE != 0 {
		goto a4
	}
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ad
	fF = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fG
	fH = m.G12
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	ae = Fn4371(m, fI, b+84, -2147483647, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ad
	aP = 1288
	if ae == ad {
		ao = ad
		ap = c
		aq = w
		ar = d
		as = aP
		at = e
		goto g
	}
	E = 0
	Fn4400(m, ae, E, E, E)
	a = m.M
	dI = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dI {
		ao = E
		ap = c
		aq = w
		ar = d
		as = aP
		at = e
		goto g
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dJ
	if dJ != 0 {
		ao = E
		ap = c
		aq = w
		ar = d
		as = aP
		at = e
		goto g
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	ao = E
	ap = c
	aq = w
	ar = d
	as = aP
	at = e
	goto g
aO:
	bj = m.Env.PyObject_GetIter(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bj
	if bj == 0 {
		aQ = c
		goto i
	}
	fa = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(fa)+112))
	if cw == 0 {
		aQ = c
		goto i
	}
	fb = *(*int32)(unsafe.Add(a, uint32(j)))
	aE = -1
	bk = fb
	aF = cw
	goto aP
j:
	cD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cD {
		c = n
		d = A
		e = B
		goto C
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cE
	if cE != 0 {
		c = n
		d = A
		e = B
		goto C
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	c = n
	d = A
	e = B
	goto C
aR:
	bo = m.T0[Y].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bo
	if bo != 0 {
		aI = bo
		cF = u
		goto aT
	}
	cC = m.Env.PyErr_Occurred(m)
	a = m.M
	if cC == 0 {
		goto j
	}
	ff = m.G23
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	fh = Fn4390(m, cC, fg)
	a = m.M
	if fh == 0 {
		aQ = n
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
R:
	*(*int32)(unsafe.Add(a, uint32(bn))) = cB + 1
	aH = bn
	goto S
aS:
	if cy <= u {
		goto j
	}
	bm = *(*int32)(unsafe.Add(a, uint32(r+u<<2+16)))
	cA = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < cA {
		aH = bm
		goto S
	}
	bn = bm
	cB = cA
	goto R
X:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	F = dA
	G = c
	H = d
	I = dB
	J = o
	K = dC
	L = e
	N = c3
	goto b
Y:
	dD = 0
	dE = C
	dF = o
	goto a2
Z:
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bM
	dz = m.Env.PyErr_Occurred(m)
	a = m.M
	if dz == bM {
		goto aa
	}
	fA = m.G23
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = Fn4390(m, dz, fB)
	a = m.M
	if fC != 0 {
		goto a5
	}
	F = bM
	G = c
	H = d
	I = 1281
	J = bK
	K = bL
	L = e
	N = 0
	goto b
ab:
	c3 = 0
	c4 = 1282
	c5 = m.Env.PyDict_Contains(m, l, Z)
	a = m.M
	if c3 <= c5 {
		goto a6
	}
	dA = 0
	dB = c4
	dC = Z
	goto X
H:
	cW = 1
	Z = bx
	cX = 0
	cY = cN
	o = h
	cZ = by
	c0 = cM
	c1 = h + 8
	c2 = h + 4
	goto ab
ac:
	cV = 1
	*(*int32)(unsafe.Add(a, uint32(bw))) = cU + cV
	bx = bw
	by = cV
	goto H
aZ:
	cS = 1
	if cO < cS {
		goto a1
	}
	fo = *(*int32)(unsafe.Add(a, uint32(cM)))
	bv = *(*int32)(unsafe.Add(a, uint32(fo)))
	cT = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < cT {
		bx = bv
		by = cS
		goto H
	}
	cU = cT
	bw = bv
	goto ac
a0:
	bu = *(*int32)(unsafe.Add(a, uint32(cN)))
	cR = *(*int32)(unsafe.Add(a, uint32(bu)))
	if cR < 1073741824 {
		cU = cR
		bw = bu
		goto ac
	}
	bx = bu
	by = cP
	goto H
aX:
	k = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if k == 0 {
		dT = c
		dU = d
		dV = 1281
		dW = e
		goto ar
	}
	fn = *(*int32)(unsafe.Add(a, uint32(k)+4))
	br = *(*int32)(unsafe.Add(a, uint32(fn)+112))
	if br == 0 {
		bs = 0
		F = bs
		G = c
		H = d
		I = 1281
		J = k
		K = bs
		L = e
		N = bs
		goto b
	}
	bt = 0
	cQ = m.T0[br].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if cQ == bt {
		bK = k
		bL = bt
		goto Z
	}
	cW = -1
	Z = cQ
	cX = br
	cY = k + 16
	o = k
	cZ = bt
	c0 = k + 12
	c1 = k + 8
	c2 = k + 4
	goto ab
a6:
	if c5 != 1 {
		goto a7
	}
	g = Z
a8:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bD
	fs = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[26])))
	dg = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < dg {
		p = bE
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = dg + 1
	ft = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[26])))
	p = fu
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	aJ = 1284
	fv = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[27])))
	i = Fn4350(m, fw)
	a = m.M
	if i != 0 {
		goto ba
	}
	dh = aJ
	di = 0
bb:
	af = 0
	ag = p
	ah = c
	ai = bD
	aj = d
	ak = dh
	x = o
	al = g
	am = e
	an = di
	goto h
l:
	dA = aM
	dB = aN
	dC = aL
	goto X
a7:
	v = cW
	C = Z
bc:
	if cZ == 0 {
		goto bd
	}
	fp = *(*int32)(unsafe.Add(a, uint32(c2)))
	fq = m.G32
	c6 = *(*int32)(unsafe.Add(a, uint32(c1)))
	if fp != fq {
		goto be
	}
	if c6 <= v {
		goto Y
	}
	fr = *(*int32)(unsafe.Add(a, uint32(c0)))
	bz = *(*int32)(unsafe.Add(a, uint32(fr+v<<2)))
	c7 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if c7 < 1073741824 {
		bB = bz
		c9 = c7
		goto ad
	}
	bC = bz
ae:
	db = v + 1
	aa = bC
bf:
	dc = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dc {
		goto af
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dd
	if dd != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
af:
	de = 0
	df = m.Env.PyDict_Contains(m, l, aa)
	a = m.M
	if df < de {
		aL = aa
		aM = de
		aN = c4
		goto l
	}
	if df != 1 {
		v = db
		C = aa
		goto bc
	}
	g = aa
	goto a8
bd:
	da = m.T0[cX].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if da != 0 {
		db = v
		aa = da
		goto bf
	}
	bK = o
	bL = C
	goto Z
ad:
	*(*int32)(unsafe.Add(a, uint32(bB))) = c9 + 1
	bC = bB
	goto ae
be:
	if c6 <= v {
		goto Y
	}
	bA = *(*int32)(unsafe.Add(a, uint32(cY+v<<2)))
	c8 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < c8 {
		bC = bA
		goto ae
	}
	bB = bA
	c9 = c8
	goto ad
bg:
	s = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if s != 0 {
		goto bh
	}
	af = bF
	ag = p
	ah = c
	ai = bD
	aj = d
	ak = aJ
	x = o
	al = g
	am = e
	an = i
	goto h
ba:
	bF = Fn4604(m, l, g)
	a = m.M
	if bF != 0 {
		goto bg
	}
	dh = 1285
	di = i
	goto bb
bh:
	dj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dj {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = dj + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = bF
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = g
	ab = m.Env.PyUnicode_Format(m, p, s)
	a = m.M
	if ab == 0 {
		af = 0
		ag = p
		ah = c
		ai = s
		aj = d
		ak = aJ
		x = o
		al = g
		am = e
		an = i
		goto h
	}
	dk = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dk {
		goto ag
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dl
	if dl != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ag:
	fx = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fy = m.G21
	if fx == fy {
		goto bj
	}
	fz = *(*int32)(unsafe.Add(a, uint32(b)+120))
	dq = -2147483647
	bH = fz
	dr = b + 84
	ac = i
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ab
	ds = 0
	D = Fn4371(m, ac, dr, dq, ds)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = D
	Fn4328(m, bH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dt {
		goto ah
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = du
	if du != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ah:
	dv = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dv {
		goto ai
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dw
	if dw != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ai:
	if D != 0 {
		goto bl
	}
	F = p
	G = c
	H = d
	I = aJ
	J = o
	K = g
	L = e
	N = 0
	goto b
bj:
	aK = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aK
	bG = *(*int32)(unsafe.Add(a, uint32(i)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dm {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = dm + 1
bm:
	dn = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < dn {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = dn + 1
bn:
	do = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < do {
		goto aj
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dp
	if dp != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aj:
	dq = 2
	bH = aK
	dr = b + 80
	ac = bG
	goto bk
bl:
	bI = 0
	Fn4400(m, D, bI, bI, bI)
	a = m.M
	bJ = 1284
	dx = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dx {
		aL = g
		aM = p
		aN = bJ
		goto l
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dy
	if dy != 0 {
		aL = g
		aM = p
		aN = bJ
		goto l
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	aL = g
	aM = p
	aN = bJ
	goto l
aa:
	w = bL
	aO = bK
	goto a3
a5:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aa
a4:
	dK = 0
	dL = m.G5
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < dM {
		O = dL
		P = dK
		Q = c
		R = w
		S = d
		T = e
		goto L
	}
	dN = m.G5
	*(*int32)(unsafe.Add(a, uint32(dN))) = dM + 1
	O = dN
	P = dK
	Q = c
	R = w
	S = d
	T = e
	goto L
}
func Fn7515(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bN, er, b, c, es, et, bO, eu, ev, ew, bk, bP, ex, ey, bQ, ez int32
	var eA, eB, f, eC, W, eD, eE, bl, eF, eG, eH, bR, l, eI, eJ, eK int32
	var eL, eM, bm, bS, bT, bU, eN, X, bV, bW, K, bX, eO, eP, eQ, eR int32
	var eS, Y, bY, bZ, b0, b1, b2, b3, bn, b4, b5, aK, b6, b7, b8, eT int32
	var bo, eU, Z, b9, ca, eV, eW, eX, cb, n, eY, eZ, bp, bq, cc, cd int32
	var ce, cf, L, cg, C, ch, e0, e1, D, ci, aa, cj, ck, cl, cm, cn int32
	var co, cp, cq, cr, ab, e2, cs, e3, ct, e4, e5, g, e6, cu, e7, cv int32
	var br, e8, e9, bs, cw, fa, fb, fc, fd, cx, cy, N, cz, cA, cB, fe int32
	var ff, cC, aL, cD, cE, cF, fg, bt, fh, ac, cG, cH, fi, fj, fk, cI int32
	var fl, fm, i, fn, cJ, bu, fo, cK, fp, fq, o, fr, cL, bv, fs, cM int32
	var ft, fu, q, fv, cN, bw, fw, cO, fx, fy, E, fz, fA, bx, by, cP int32
	var cQ, cR, cS, cT, cU, O, aM, fB, F, cV, cW, cX, cY, cZ, c0, c1 int32
	var c2, c3, c4, c5, c6, ad, c7, c8, c9, da, db, e, fC, dc, bz, fD int32
	var dd, fE, fF, h, ae, fG, de, bA, fH, df, fI, fJ, j, aN, aO, fK int32
	var dg, bB, fL, dh, fM, fN, k, bC, fO, di, bD, fP, dj, fQ, fR, p int32
	var dk, fS, dl, bE, fT, dm, fU, fV, r, fW, fX, bF, bG, dn, do, dp int32
	var dq, dr, s, G, ds, fY, H, dt, du, dv, dw, dx, dy, dz, dA, dB int32
	var dC, dD, dE, dF, dG, dH, dI, dJ, dK, af, dL, fZ, t, f0, f1, bH int32
	var bI, dM, dN, dO, dP, ag, bJ, dQ, dR, f2, f3, f4, ah, dS, dT, dU int32
	var dV, dW, dX, bK, dY, dZ, d0, d1, f5, d2, d3, d4, f6, d5, d6, ai int32
	var aj, ak, al, aP, aQ, aR, aS, aT, aU, aV, aW, bL, d7, d8, am, an int32
	var ao, ap, aq, ar, as, at, u, v, w, x, y, z, A, B, d9, ea int32
	var au, av, aw, ax, ay, az, aA, aX, aY, aZ, a0, a1, a2, a3, bM, eb int32
	var ec, P, Q, R, S, T, U, V, a4, a5, a6, a7, a8, a9, ba, ed int32
	var ee, aB, aC, aD, I, J, aE, ef, eg, eh, ei, bb, bc, bd, be, ej int32
	var ek, aF, aG, aH, bf, bg, bh, el, em, aI, aJ, bi, bj, en, eo, d int32
	var f7, ep, f8, eq int32
	bN = 0
	er = m.G0
	b = er - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bN
	es = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch es {
	case 0:
		goto ai
	case 1:
		goto aj
	case 2:
		goto ak
	default:
		eq = bN
	}
al:
	m.G0 = b + 32
	return eq
o:
	f8 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	eq = f8
	goto al
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7387(m, l0)
	a = m.M
	goto o
a:
	f7 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if f7 == 0 {
		goto b
	}
	ep = m.G1
	Fn7519(m)
	a = m.M
	Fn7376(m, ep+93909, d, ep+1905)
	a = m.M
	goto b
v:
	en = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < en {
		d = bi
		goto a
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = eo
	if eo != 0 {
		d = bi
		goto a
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
	d = bi
	goto a
f:
	if aJ == 0 {
		d = aI
		goto a
	}
	bi = aI
	bj = aJ
	goto v
w:
	el = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < el {
		aI = bf
		aJ = bg
		goto f
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = em
	if em != 0 {
		aI = bf
		aJ = bg
		goto f
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	aI = bf
	aJ = bg
	goto f
g:
	if aH == 0 {
		aI = aF
		aJ = aG
		goto f
	}
	bf = aF
	bg = aG
	bh = aH
	goto w
x:
	ej = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ej {
		aF = bb
		aG = bc
		aH = be
		goto g
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = ek
	if ek != 0 {
		aF = bb
		aG = bc
		aH = be
		goto g
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	aF = bb
	aG = bc
	aH = be
	goto g
h:
	if I == 0 {
		goto p
	}
	ef = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ef {
		goto p
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eg
	if eg != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
p:
	if J == 0 {
		goto q
	}
	eh = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eh {
		goto q
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ei
	if ei != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
q:
	if aD == 0 {
		aF = aB
		aG = aC
		aH = aE
		goto g
	}
	bb = aB
	bc = aC
	bd = aD
	be = aE
	goto x
y:
	ed = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ed {
		aB = a4
		aC = a5
		aD = a7
		I = a8
		J = a9
		aE = ba
		goto h
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = ee
	if ee != 0 {
		aB = a4
		aC = a5
		aD = a7
		I = a8
		J = a9
		aE = ba
		goto h
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	aB = a4
	aC = a5
	aD = a7
	I = a8
	J = a9
	aE = ba
	goto h
d:
	if R == 0 {
		aB = P
		aC = Q
		aD = S
		I = T
		J = U
		aE = V
		goto h
	}
	a4 = P
	a5 = Q
	a6 = R
	a7 = S
	a8 = T
	a9 = U
	ba = V
	goto y
z:
	bM = 0
	eb = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eb {
		P = aY
		Q = bM
		R = aZ
		S = a0
		T = a1
		U = a2
		V = a3
		goto d
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = ec
	if ec != 0 {
		P = aY
		Q = bM
		R = aZ
		S = a0
		T = a1
		U = a2
		V = a3
		goto d
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	P = aY
	Q = bM
	R = aZ
	S = a0
	T = a1
	U = a2
	V = a3
	goto d
i:
	if au != 0 {
		aX = au
		aY = av
		aZ = aw
		a0 = ax
		a1 = ay
		a2 = az
		a3 = aA
		goto z
	}
	P = av
	Q = 0
	R = aw
	S = ax
	T = ay
	U = az
	V = aA
	goto d
c:
	d9 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < d9 {
		au = u
		av = v
		aw = x
		ax = y
		ay = z
		az = A
		aA = B
		goto i
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ea
	if ea != 0 {
		au = u
		av = v
		aw = x
		ax = y
		ay = z
		az = A
		aA = B
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	au = u
	av = v
	aw = x
	ax = y
	ay = z
	az = A
	aA = B
	goto i
j:
	if ao == 0 {
		au = am
		av = an
		aw = ap
		ax = aq
		ay = ar
		az = as
		aA = at
		goto i
	}
	u = am
	v = an
	w = ao
	x = ap
	y = aq
	z = ar
	A = as
	B = at
	goto c
A:
	bL = 0
	d7 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < d7 {
		am = bL
		an = aQ
		ao = aR
		ap = aS
		aq = aT
		ar = aU
		as = aV
		at = aW
		goto j
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = d8
	if d8 != 0 {
		am = bL
		an = aQ
		ao = aR
		ap = aS
		aq = aT
		ar = aU
		as = aV
		at = aW
		goto j
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	am = bL
	an = aQ
	ao = aR
	ap = aS
	aq = aT
	ar = aU
	as = aV
	at = aW
	goto j
e:
	al = 0
	aP = ai
	aQ = aj
	aR = ak
	aS = al
	aT = al
	aU = al
	aV = al
	aW = al
	goto A
B:
	ai = d5
	aj = d6
	ak = 0
	goto e
k:
	d3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < d4 {
		goto b
	}
	f6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(f6))) = d4 + 1
	goto b
am:
	d2 = 69
	if s == 0 {
		goto an
	}
	aP = s
	aQ = d2
	aR = h
	aS = G
	aT = p
	aU = j
	aV = k
	aW = r
	goto A
ao:
	Fn7397(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto o
l:
	d0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < d1 {
		goto b
	}
	f5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(f5))) = d1 + 1
	goto b
r:
	eY = *(*int32)(unsafe.Add(a, uint32(n)+4))
	eZ = m.G21
	if eY == eZ {
		goto ap
	}
	L = n
	cg = -2147483648
	C = 0
	ch = b + 4
aq:
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	e0 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e0
	e1 = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[29])))
	if D == 0 {
		cq = L
		cr = C
		goto ar
	}
	ci = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ci {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ci + 1
as:
	aa = m.Env.PyObject_Vectorcall(m, L, ch, cg, D)
	a = m.M
	if C == 0 {
		goto s
	}
	cj = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cj {
		goto s
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ck
	if ck != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
s:
	cl = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cl {
		goto C
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cm
	if cm != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
C:
	cn = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cn {
		goto D
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = co
	if co != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
D:
	if aa != 0 {
		goto at
	}
	cp = 0
	cq = cp
	cr = cp
ar:
	ab = 0
	am = cq
	an = 66
	ao = cr
	ap = ab
	aq = ab
	ar = ab
	as = ab
	at = ab
	goto j
ak:
	if l2 != 0 {
		goto l
	}
	d = 79
	goto a
au:
	b8 = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[30])))
	bo = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[31])))
	eU = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, eT, bo, eU)
	a = m.M
	if Z == 0 {
		goto av
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b9 {
		n = Z
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = b9 + 1
	n = Z
	goto r
aj:
	if l2 != 0 {
		goto k
	}
	d = 63
	goto a
ai:
	et = m.G5
	if l2 == et {
		goto aw
	}
	bO = 61
	if l2 == 0 {
		d = bO
		goto a
	}
	eu = m.G1
	ev = m.G12
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	m.Env.PyErr_SetString(m, ew, eu+57674)
	a = m.M
	d = bO
	goto a
aw:
	bk = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bP = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	ex = m.G11
	ey = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[28])))
	if bP == ex {
		goto ax
	}
	ez = m.G33
	if bP != ez {
		goto ay
	}
ax:
	eA = Fn7517(m, bk, bQ)
	a = m.M
	f = eA
az:
	if f != 0 {
		goto aA
	}
	d = 62
	goto a
ay:
	eB = m.Env.PyObject_GetItem(m, bk, bQ)
	a = m.M
	f = eB
	goto az
aA:
	eC = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[32])))
	eD = m.G5
	if W != eD {
		goto aB
	}
	eE = m.G5
	if f != eE {
		goto m
	}
	X = 0
n:
	bV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bV {
		goto E
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bW
	if bW != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	if X == 0 {
		goto au
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bX = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bX {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bX + 1
aC:
	eO = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eQ
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eP
	eR = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	Y = m.Env.PyObject_VectorcallMethod(m, eS, b, int32(-2147483644), int32(0))
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bY {
		goto F
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bZ
	if bZ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
F:
	b0 = 63
	if Y == 0 {
		d = b0
		goto a
	}
	b1 = Fn7518(m, l0, Y, b+28)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b2 {
		goto G
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = b3
	if b3 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
G:
	if b1 == 1 {
		goto aD
	}
	if b1 != 0 {
		d = b0
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b)+28))
	b4 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < b4 {
		goto k
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = b5
	if b5 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
	goto k
aE:
	eN = m.Env.PyUnicode_Equal(m, f, W)
	a = m.M
	X = base.B2i32(eN == 0)
	goto n
m:
	bR = 62
	l = m.Env.PyObject_RichCompare(m, f, W, int32(3))
	a = m.M
	if l == 0 {
		d5 = f
		d6 = bR
		goto B
	}
	eI = m.G9
	if l == eI {
		goto H
	}
	eJ = m.G10
	if l == eJ {
		goto H
	}
	eK = m.G5
	if l != eK {
		goto aF
	}
H:
	eL = m.G9
	bm = base.B2i32(l == eL)
aG:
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
	bU = 0
	if bU <= bm {
		X = bm
		goto n
	}
	ai = f
	aj = bR
	ak = bU
	goto e
aB:
	bl = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eF = m.G29
	if bl == eF {
		goto m
	}
	eG = m.G28
	if bl != eG {
		goto aH
	}
	if f != W {
		goto m
	}
	X = 0
	goto n
aH:
	eH = m.G27
	if bl != eH {
		goto m
	}
	if f != W {
		goto aE
	}
	X = 0
	goto n
aF:
	eM = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	bm = eM
	goto aG
aD:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aK == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	b6 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < b6 {
		goto t
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = b7
	if b7 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto o
av:
	ca = m.Env.PyErr_Occurred(m)
	a = m.M
	if ca == 0 {
		goto J
	}
	eV = m.G16
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	eX = m.Env.PyErr_GivenExceptionMatches(m, ca, eW)
	a = m.M
	if eX != 0 {
		goto aI
	}
	d = 66
	goto a
J:
	cb = Fn7379(m, bo)
	a = m.M
	if cb != 0 {
		n = cb
		goto r
	}
	d = 66
	goto a
aI:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto J
ap:
	bp = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < cc {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = cc + 1
aJ:
	cd = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < cd {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = cd + 1
aK:
	ce = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ce {
		goto K
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cf
	if cf != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
K:
	L = bp
	cg = 1
	C = bq
	ch = b
	goto aq
at:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aa
	e2 = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[34])))
	e3 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(e3)+72))
	if ct == 0 {
		goto aL
	}
	e4 = m.T0[ct].(func(*base.Module, int32, int32) int32)(m, aa, cs)
	a = m.M
	g = e4
aM:
	if g != 0 {
		goto aN
	}
	d = 68
	goto a
aL:
	e5 = m.Env.PyObject_GetAttr(m, aa, cs)
	a = m.M
	g = e5
	goto aM
aN:
	e6 = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[35])))
	e7 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(e7)+64))
	if cv == 0 {
		goto aO
	}
	br = 68
	e8 = m.G1
	e9 = m.Env.Py_EnterRecursiveCall(m, e8+11065)
	a = m.M
	if e9 != 0 {
		d5 = g
		d6 = br
		goto B
	}
	bs = 0
	cw = m.T0[cv].(func(*base.Module, int32, int32, int32) int32)(m, g, cu, bs)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cw != 0 {
		N = cw
		goto L
	}
	fa = m.Env.PyErr_Occurred(m)
	a = m.M
	if fa != 0 {
		ai = g
		aj = br
		ak = bs
		goto e
	}
	fb = m.G1
	fc = m.G19
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	m.Env.PyErr_SetString(m, fd, fb+43629)
	a = m.M
	ai = g
	aj = br
	ak = bs
	goto e
L:
	cz = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cz {
		goto M
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cA
	if cA != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
M:
	cB = 0
	fe = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[36])))
	cC = m.Env.PySequence_Contains(m, N, ff)
	a = m.M
	if cB <= cC {
		goto aP
	}
	aL = 0
	aX = N
	aY = 68
	aZ = cB
	a0 = aL
	a1 = aL
	a2 = aL
	a3 = aL
	goto z
aO:
	cx = 0
	cy = m.Env.PyObject_Call(m, g, cu, cx)
	a = m.M
	if cy != 0 {
		N = cy
		goto L
	}
	ai = g
	aj = 68
	ak = cx
	goto e
aP:
	cD = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cD {
		goto N
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cE
	if cE != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
N:
	if cC != 1 {
		goto aQ
	}
	cF = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[30])))
	bt = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[37])))
	fh = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, fg, bt, fh)
	a = m.M
	if ac == 0 {
		goto aR
	}
	cG = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cG {
		e = ac
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = cG + 1
	e = ac
O:
	fC = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[33])))
	bz = *(*int32)(unsafe.Add(a, uint32(c)+24))
	fD = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(fD)+72))
	if dd == 0 {
		goto aS
	}
	fE = m.T0[dd].(func(*base.Module, int32, int32) int32)(m, bz, dc)
	a = m.M
	h = fE
aT:
	if h != 0 {
		goto aU
	}
	ae = 0
	a4 = 70
	a5 = ae
	a6 = e
	a7 = ae
	a8 = ae
	a9 = ae
	ba = ae
	goto y
P:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = af
	dL = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dL {
		t = af
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = dL + 1
	fZ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	t = fZ
aV:
	f0 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	f1 = m.G21
	if f0 == f1 {
		goto aW
	}
	ag = t
	bJ = 0
	dQ = b | 4
	dR = -2147483645
aX:
	*(*int32)(unsafe.Add(a, uint32(b))) = bJ
	f2 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f2
	f3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f4 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f3
	ah = Fn7374(m, ag, dQ, dR)
	a = m.M
	Fn7348(m, bJ)
	a = m.M
	dS = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dS {
		goto Q
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dT
	if dT != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
Q:
	dU = 79
	if ah == 0 {
		d = dU
		goto a
	}
	dV = Fn7518(m, l0, ah, b+28)
	a = m.M
	dW = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dW {
		goto R
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dX
	if dX != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
R:
	if dV == 1 {
		goto ao
	}
	if dV != 0 {
		d = dU
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b)+28))
	dY = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < dY {
		goto l
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = dZ
	if dZ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
	goto l
aQ:
	fl = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[38])))
	i = Fn7365(m, fm)
	a = m.M
	if i != 0 {
		goto aY
	}
	d = 77
	goto a
aR:
	cH = m.Env.PyErr_Occurred(m)
	a = m.M
	if cH == 0 {
		goto S
	}
	fi = m.G16
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	fk = m.Env.PyErr_GivenExceptionMatches(m, cH, fj)
	a = m.M
	if fk != 0 {
		goto aZ
	}
	d = 69
	goto a
S:
	cI = Fn7379(m, bt)
	a = m.M
	if cI != 0 {
		e = cI
		goto O
	}
	d = 69
	goto a
aZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto S
aY:
	fn = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[33])))
	bu = *(*int32)(unsafe.Add(a, uint32(c)+24))
	fo = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(fo)+72))
	if cK == 0 {
		goto a0
	}
	fp = m.T0[cK].(func(*base.Module, int32, int32) int32)(m, bu, cJ)
	a = m.M
	o = fp
a1:
	if o != 0 {
		goto a2
	}
	bi = 77
	bj = i
	goto v
a0:
	fq = m.Env.PyObject_GetAttr(m, bu, cJ)
	a = m.M
	o = fq
	goto a1
a2:
	fr = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[39])))
	bv = *(*int32)(unsafe.Add(a, uint32(c)+24))
	fs = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(fs)+72))
	if cM == 0 {
		goto a3
	}
	ft = m.T0[cM].(func(*base.Module, int32, int32) int32)(m, bv, cL)
	a = m.M
	q = ft
a4:
	if q != 0 {
		goto a5
	}
	bf = 77
	bg = i
	bh = o
	goto w
a3:
	fu = m.Env.PyObject_GetAttr(m, bv, cL)
	a = m.M
	q = fu
	goto a4
a5:
	fv = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[40])))
	bw = *(*int32)(unsafe.Add(a, uint32(c)+24))
	fw = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(fw)+72))
	if cO == 0 {
		goto a6
	}
	fx = m.T0[cO].(func(*base.Module, int32, int32) int32)(m, bw, cN)
	a = m.M
	E = fx
a7:
	if E != 0 {
		goto a8
	}
	bb = 77
	bc = i
	bd = q
	be = o
	goto x
a6:
	fy = m.Env.PyObject_GetAttr(m, bw, cN)
	a = m.M
	E = fy
	goto a7
a8:
	fz = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fA = m.G21
	if fz == fA {
		goto a9
	}
	cT = b | 4
	cU = -2147483646
	O = i
	aM = 0
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(b))) = aM
	fB = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[41])))
	if F == 0 {
		c7 = O
		c8 = aM
		c9 = q
		da = E
		db = o
		goto bb
	}
	cV = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cV {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = cV + 1
bc:
	cW = m.Env.PyObject_Vectorcall(m, O, cT, cU, F)
	a = m.M
	Fn7348(m, aM)
	a = m.M
	cX = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cX {
		goto T
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cY
	if cY != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
T:
	cZ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cZ {
		goto U
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c0
	if c0 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
U:
	c1 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < c1 {
		goto V
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = c2
	if c2 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
V:
	c3 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < c3 {
		goto W
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = c4
	if c4 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
W:
	c5 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < c5 {
		goto X
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = c6
	if c6 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
X:
	if cW != 0 {
		af = cW
		goto P
	}
	ad = 0
	c7 = ad
	c8 = ad
	c9 = ad
	da = ad
	db = ad
bb:
	P = 77
	Q = c7
	R = c8
	S = c9
	T = 0
	U = da
	V = db
	goto d
a9:
	bx = *(*int32)(unsafe.Add(a, uint32(i)+8))
	by = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cP = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < cP {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = cP + 1
bd:
	cQ = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < cQ {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = cQ + 1
be:
	cR = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cR {
		goto Y
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cS
	if cS != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Y:
	cT = b
	cU = 3
	O = bx
	aM = by
	goto ba
aS:
	fF = m.Env.PyObject_GetAttr(m, bz, dc)
	a = m.M
	h = fF
	goto aT
aU:
	fG = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[39])))
	bA = *(*int32)(unsafe.Add(a, uint32(c)+24))
	fH = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	df = *(*int32)(unsafe.Add(a, uint32(fH)+72))
	if df == 0 {
		goto bf
	}
	fI = m.T0[df].(func(*base.Module, int32, int32) int32)(m, bA, de)
	a = m.M
	j = fI
bg:
	aN = 0
	if j != 0 {
		goto bh
	}
	aO = 0
	u = aO
	v = 71
	w = h
	x = e
	y = aO
	z = aO
	A = aO
	B = aN
	goto c
bf:
	fJ = m.Env.PyObject_GetAttr(m, bA, de)
	a = m.M
	j = fJ
	goto bg
bh:
	fK = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[42])))
	bB = *(*int32)(unsafe.Add(a, uint32(c)+24))
	fL = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(fL)+72))
	if dh == 0 {
		goto bi
	}
	fM = m.T0[dh].(func(*base.Module, int32, int32) int32)(m, bB, dg)
	a = m.M
	k = fM
bj:
	if k != 0 {
		goto bk
	}
	bC = 0
	u = bC
	v = 72
	w = h
	x = e
	y = bC
	z = j
	A = bC
	B = aN
	goto c
bi:
	fN = m.Env.PyObject_GetAttr(m, bB, dg)
	a = m.M
	k = fN
	goto bj
bk:
	fO = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[43])))
	bD = *(*int32)(unsafe.Add(a, uint32(c)+24))
	fP = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(fP)+72))
	if dj == 0 {
		goto bl
	}
	fQ = m.T0[dj].(func(*base.Module, int32, int32) int32)(m, bD, di)
	a = m.M
	p = fQ
bm:
	if p != 0 {
		goto bn
	}
	dk = 0
	u = dk
	v = 73
	w = h
	x = e
	y = dk
	z = j
	A = k
	B = aN
	goto c
bl:
	fR = m.Env.PyObject_GetAttr(m, bD, di)
	a = m.M
	p = fR
	goto bm
bn:
	fS = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[40])))
	bE = *(*int32)(unsafe.Add(a, uint32(c)+24))
	fT = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(fT)+72))
	if dm == 0 {
		goto bo
	}
	fU = m.T0[dm].(func(*base.Module, int32, int32) int32)(m, bE, dl)
	a = m.M
	r = fU
bp:
	if r != 0 {
		goto bq
	}
	u = 0
	v = 74
	w = h
	x = e
	y = p
	z = j
	A = k
	B = aN
	goto c
bo:
	fV = m.Env.PyObject_GetAttr(m, bE, dl)
	a = m.M
	r = fV
	goto bp
bq:
	fW = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fX = m.G21
	if fW == fX {
		goto br
	}
	dr = b | 4
	s = 0
	G = e
	ds = -2147483646
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	fY = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[44])))
	if H == 0 {
		goto am
	}
	dt = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dt {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = dt + 1
bt:
	du = m.Env.PyObject_Vectorcall(m, G, dr, ds, H)
	a = m.M
	if s == 0 {
		goto u
	}
	dv = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dv {
		goto u
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dw
	if dw != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
u:
	dx = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dx {
		goto Z
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dy
	if dy != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Z:
	dz = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dz {
		goto aa
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dA
	if dA != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aa:
	dB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dB {
		goto ab
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dC
	if dC != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ab:
	dD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dD {
		goto ac
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dE
	if dE != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ac:
	dF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dF {
		goto ad
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dG
	if dG != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ad:
	dH = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dH {
		goto ae
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dI
	if dI != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ae:
	dJ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dJ {
		goto af
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dK
	if dK != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
af:
	if du != 0 {
		af = du
		goto P
	}
	d = 69
	goto a
br:
	bF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dn = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < dn {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = dn + 1
bu:
	do = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < do {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = do + 1
bv:
	dp = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dp {
		goto ag
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dq
	if dq != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ag:
	dr = b
	s = bG
	G = bF
	ds = 3
	goto bs
aW:
	bH = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(t)+12))
	dM = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < dM {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = dM + 1
bw:
	dN = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < dN {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = dN + 1
bx:
	dO = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dO {
		goto ah
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dP
	if dP != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ah:
	ag = bH
	bJ = bI
	dQ = b
	dR = 4
	goto aX
an:
	u = 0
	v = d2
	w = h
	x = G
	y = p
	z = j
	A = k
	B = r
	goto c
}
func Fn8727(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	d3 = Fn8676(m, l3, l1+l2<<2, b+80, d, b+72, be, aD, d2+30743, 1)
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
	D = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[45])))
	if D != 0 {
		goto as
	}
z:
	ej = m.G0
	Q = ej - 16
	m.G0 = Q
	ek = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[47])))
	if bp != 0 {
		br = bp
		goto at
	}
	bq = 0
	el = m.G1
	em = Fn8734(m, el+945884)
	a = m.M
	if em < bq {
		bt = bq
		goto au
	}
	en = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[47])))
	br = eo
at:
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = d
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = bs
	ep = Fn8476(m, br, Q+12, -2147483647, bs)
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
	bv = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[48])))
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
	Fn8478(m, dM+30673, s, dM+2303)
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
	Fn8478(m, bo+30673, 283, bo+2303)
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
	aH = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[46])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ak + 30743
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ak + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ak + 21920
	d6 = m.G12
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = m.Env.PyErr_Format(m, d7, ak+104287, b+48)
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
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[49])))
	ei = m.T0[D].(func(*base.Module, int32, int32) int32)(m, d, eh)
	a = m.M
	f = ei
	goto c
aF:
	ed = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[49])))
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
	Fn8478(m, dI+30673, az, dI+2303)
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
	fu = Fn8710(m)
	a = m.M
	if fu != 0 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dp
	ds = m.G1
	if x != 0 {
		goto aL
	}
	dt = 21920
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ds + dt
	fv = m.G22
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	fx = m.Env.PyErr_Format(m, fw, ds+45284, b+32)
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
	fm = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[50])))
	aZ = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[51])))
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
	fs = m.G21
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
	ft = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ft
	z = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[53])))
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
	fk = m.G40
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	c1 = 0
	Fn8513(m, fl, c1, c1)
	a = m.M
	goto Q
av:
	cZ = m.G1
	Fn8478(m, cZ+30673, 284, cZ+2303)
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
	Fn8478(m, cY+30673, 284, cY+2303)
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
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[54])))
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
	cg = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[48])))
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
	bF = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[55])))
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
	bI = Fn8729(m, aG, v)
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
	eA = m.G9
	if l == eA {
		goto V
	}
	eB = m.G10
	if l == eB {
		goto V
	}
	eC = m.G5
	if l != eC {
		goto a5
	}
V:
	eD = m.G9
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
	eF = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[50])))
	aO = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[56])))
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
	eL = m.G21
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
	U = Fn8476(m, T, bW, bX, bY)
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
	Fn8513(m, U, V, V)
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
	eM = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[50])))
	aR = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[57])))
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
	b9 = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[58])))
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
	eH = m.G16
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = m.Env.PyErr_GivenExceptionMatches(m, bQ, eI)
	a = m.M
	if eJ == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
be:
	bR = Fn8485(m, aO)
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
	eO = m.G16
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
	b8 = Fn8485(m, aR)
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
	e0 = m.G21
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
	c = Fn8476(m, X, cn, co, cp)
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
	e1 = m.G31
	if cy == e1 {
		goto bn
	}
	e2 = m.G32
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
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[59])))
	if ff == 0 {
		goto M
	}
	fg = m.G9
	if h == fg {
		goto aj
	}
	fh = m.G10
	if h == fh {
		goto aj
	}
	fi = m.G5
	if h != fi {
		goto bq
	}
aj:
	fj = m.G9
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
	e5 = m.G22
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = m.Env.PyErr_Format(m, e6, e4+104371, b)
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
	cH = 21920
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cG + cH
	e8 = m.G22
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	fa = m.Env.PyErr_Format(m, e9, cG+45284, b+16)
	a = m.M
	B = c
	C = cF
	goto e
bv:
	cH = 104833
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
	fd = Fn8709(m, fc, 2)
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
	fo = m.G16
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	fq = m.Env.PyErr_GivenExceptionMatches(m, c4, fp)
	a = m.M
	if fq == 0 {
		goto al
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bx:
	c5 = Fn8485(m, aZ)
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
	dt = 104833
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
func Fn8748(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	d3 = Fn8676(m, l3, l1+l2<<2, b+80, d, b+72, be, aD, d2+30743, 1)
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
	D = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[45])))
	if D != 0 {
		goto as
	}
z:
	ej = m.G0
	Q = ej - 16
	m.G0 = Q
	ek = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[47])))
	if bp != 0 {
		br = bp
		goto at
	}
	bq = 0
	el = m.G1
	em = Fn8734(m, el+945884)
	a = m.M
	if em < bq {
		bt = bq
		goto au
	}
	en = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[47])))
	br = eo
at:
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = d
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = bs
	ep = Fn8476(m, br, Q+12, -2147483647, bs)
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
	bv = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[48])))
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
	Fn8478(m, dM+30586, s, dM+2303)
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
	Fn8478(m, bo+30586, 365, bo+2303)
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
	aH = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[46])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ak + 30743
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ak + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ak + 21920
	d6 = m.G12
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = m.Env.PyErr_Format(m, d7, ak+104287, b+48)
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
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[49])))
	ei = m.T0[D].(func(*base.Module, int32, int32) int32)(m, d, eh)
	a = m.M
	f = ei
	goto c
aF:
	ed = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[49])))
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
	Fn8478(m, dI+30586, az, dI+2303)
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
	fu = Fn8710(m)
	a = m.M
	if fu != 0 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dp
	ds = m.G1
	if x != 0 {
		goto aL
	}
	dt = 21920
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ds + dt
	fv = m.G22
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	fx = m.Env.PyErr_Format(m, fw, ds+45284, b+32)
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
	fm = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[50])))
	aZ = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[51])))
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
	fs = m.G21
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
	ft = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ft
	z = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[53])))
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
	fk = m.G40
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	c1 = 0
	Fn8513(m, fl, c1, c1)
	a = m.M
	goto Q
av:
	cZ = m.G1
	Fn8478(m, cZ+30586, 366, cZ+2303)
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
	Fn8478(m, cY+30586, 366, cY+2303)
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
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[54])))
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
	cg = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[48])))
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
	bF = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[55])))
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
	bI = Fn8729(m, aG, v)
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
	eA = m.G9
	if l == eA {
		goto V
	}
	eB = m.G10
	if l == eB {
		goto V
	}
	eC = m.G5
	if l != eC {
		goto a5
	}
V:
	eD = m.G9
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
	eF = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[50])))
	aO = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[56])))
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
	eL = m.G21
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
	U = Fn8476(m, T, bW, bX, bY)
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
	Fn8513(m, U, V, V)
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
	eM = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[50])))
	aR = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[57])))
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
	b9 = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[58])))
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
	eH = m.G16
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = m.Env.PyErr_GivenExceptionMatches(m, bQ, eI)
	a = m.M
	if eJ == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
be:
	bR = Fn8485(m, aO)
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
	eO = m.G16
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
	b8 = Fn8485(m, aR)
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
	e0 = m.G21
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
	c = Fn8476(m, X, cn, co, cp)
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
	e1 = m.G31
	if cy == e1 {
		goto bn
	}
	e2 = m.G32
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
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[59])))
	if ff == 0 {
		goto M
	}
	fg = m.G9
	if h == fg {
		goto aj
	}
	fh = m.G10
	if h == fh {
		goto aj
	}
	fi = m.G5
	if h != fi {
		goto bq
	}
aj:
	fj = m.G9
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
	e5 = m.G22
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = m.Env.PyErr_Format(m, e6, e4+104371, b)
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
	cH = 21920
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cG + cH
	e8 = m.G22
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	fa = m.Env.PyErr_Format(m, e9, cG+45284, b+16)
	a = m.M
	B = c
	C = cF
	goto e
bv:
	cH = 104833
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
	fd = Fn8709(m, fc, 2)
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
	fo = m.G16
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	fq = m.Env.PyErr_GivenExceptionMatches(m, c4, fp)
	a = m.M
	if fq == 0 {
		goto al
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bx:
	c5 = Fn8485(m, aZ)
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
	dt = 104833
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
func Fn9624(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dV, b, bD, dW, aC, bE, aY, bF, aZ, bG, dX, dY, a0, bH, a1, bI int32
	var aD, dZ, d0, d1, d2, d3, bJ, a2, a3, bK, d4, bL, bM, a4, R, S int32
	var d5, d6, d7, d8, bN, W, bO, L, a5, d9, ea, l, bP, eb, ec, a6 int32
	var ed, ee, N, bQ, ef, eg, aE, bR, bS, bT, bU, bV, O, bW, bX, a7 int32
	var eh, ei, e, bY, bZ, X, ej, a8, b0, ek, el, j, em, a9, b1, en int32
	var eo, k, ba, r, f, g, d, b2, ep, eq, i, b3, b4, er, es, et int32
	var eu, b5, b6, b7, P, b8, b9, ev, ew, A, ca, cb, Y, bb, c, cc int32
	var cd, ex, ey, ez, eA, ce, cf, cg, ch, eB, eC, h, ci, cj, ck, eD int32
	var eE, cl, cm, aF, cn, eF, co, bc, cp, cq, Z, eG, eH, eI, eJ, cr int32
	var cs, ct, eK, eL, eM, aG, cu, bd, cv, be, cw, cx, aa, ab, cy, cz int32
	var n, cA, cB, cC, eN, bf, B, ac, eO, eP, cD, cE, cF, cG, cH, o int32
	var p, cI, cJ, cK, cL, cM, bg, eQ, bh, cN, ad, eR, ae, cO, cP, eS int32
	var T, cQ, cR, cS, cT, cU, eT, eU, af, cV, cW, eV, eW, U, cX, cY int32
	var cZ, c0, Q, c1, c2, c3, c4, c5, bi, eX, c6, c7, ag, eY, V, c8 int32
	var c9, aH, da, db, dc, dd, de, df, dg, eZ, e0, e1, e2, e3, e4, e5 int32
	var e6, e7, e8, bj, bk, bl, ah, bm, bn, bo, bp, bq, dh, di, aI, dj int32
	var dk, dl, dm, br, e9, dn, do, fa, fb, fc, bs, bt, bu, bv, bw, bx int32
	var by, bz, bA, bB, bC, ai, aj, ak, al, am, an, ao, ap, aq, ar, as int32
	var dp, dq, C, D, E, F, G, H, I, J, q, K, dr, ds, aJ, aK int32
	var aL, aM, aN, aO, aP, aQ, aR, dt, du, s, t, u, v, w, x, y int32
	var z, dv, at, au, av, aw, aS, ax, ay, az, dw, dx, dy, dz, dA, dB int32
	var dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, aT, dM, dN, aU, dO, dP int32
	var aA, aV, fd, fe, ff, aW, dQ, dR, aX, dS, dT, dU, aB int32
	var fg int64
	_, _, _, _, _, _, _ = d1, eJ, eM, e3, e8, fc, ff
	dV = m.G0
	b = dV - 160
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = 0
	bD = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dW
	fg = *(*int64)(unsafe.Add(a, uint32(bD)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fg
	if l3 == 0 {
		goto C
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aC < 0 {
		goto e
	}
	if aC == 0 {
		goto C
	}
	bE = l1 + l2<<2
	switch l2 {
	case 0:
		goto ap
	case 1:
		goto D
	case 2:
		goto aq
	default:
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	aD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aD + 15281
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aD + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aD + 21920
	dZ = m.G12
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = m.Env.PyErr_Format(m, d0, aD+104287, b+80)
	a = m.M
f:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aX == 0 {
		goto k
	}
	dS = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < dS {
		goto k
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = dT
	if dT != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
k:
	dU = m.G1
	Fn9503(m, dU+15271, 762, dU+2801)
	a = m.M
	aB = 0
g:
	m.G0 = b + 160
	return aB
e:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aW == 0 {
		goto f
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < dQ {
		goto f
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = dR
	if dR != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(b+128))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 2
	aV = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aV + 15281
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aV + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aV + 21920
	fd = m.G12
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = m.Env.PyErr_Format(m, fe, aV+104287, b+112)
	a = m.M
	goto e
as:
	aA = R + 2
	goto d
at:
	aA = R + 3
	goto d
h:
	W = *(*int32)(unsafe.Add(a, uint32(b)+136))
	bO = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bO {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bO + 1
au:
	L = *(*int32)(unsafe.Add(a, uint32(b)+140))
	a5 = 0
	d9 = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[63])))
	l = Fn9488(m, ea, a5, a5)
	a = m.M
	if l != 0 {
		goto av
	}
	bY = 0
	bZ = 771
aw:
	X = 0
	s = X
	t = X
	u = bY
	v = X
	w = W
	x = bZ
	y = X
	z = X
a:
	dv = m.G1
	Fn9503(m, dv+15271, x, dv+2801)
	a = m.M
	at = s
	au = t
	av = u
	aw = v
	aS = w
	ax = a5
	ay = y
	az = z
ax:
	if l == 0 {
		goto l
	}
	dw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dw {
		goto l
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dx
	if dx != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	if at == 0 {
		goto m
	}
	dy = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dy {
		goto m
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dz
	if dz != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
m:
	if ay == 0 {
		goto n
	}
	dA = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dA {
		goto n
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dB
	if dB != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
n:
	if az == 0 {
		goto o
	}
	dC = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dC {
		goto o
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dD
	if dD != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
o:
	if au == 0 {
		goto p
	}
	dE = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dE {
		goto p
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dF
	if dF != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
p:
	if av == 0 {
		goto q
	}
	dG = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dG {
		goto q
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dH
	if dH != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
q:
	if aw == 0 {
		goto r
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dI {
		goto r
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dJ
	if dJ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
r:
	dK = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dK {
		goto E
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = dL
	if dL != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
E:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aT == 0 {
		goto s
	}
	dM = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dM {
		goto s
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = dN
	if dN != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
s:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aU == 0 {
		aB = ax
		goto g
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < dO {
		aB = ax
		goto g
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = dP
	if dP != 0 {
		aB = ax
		goto g
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	aB = ax
	goto g
F:
	bJ = (2 - l2) & 3
	if bJ == 0 {
		a4 = l2
		goto ay
	}
	a2 = l2
	a3 = b + 136 + l2<<2
	bK = bJ
az:
	d4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if d4 == 0 {
		aA = a2
		goto d
	}
	bL = a2 + 1
	bM = bK + -1
	if bM != 0 {
		a2 = bL
		a3 = a3 + 4
		bK = bM
		goto az
	}
	a4 = bL
ay:
	if uint32(l2+1) < 3 {
		goto h
	}
	R = a4
	S = b + 136 + a4<<2
aA:
	d5 = *(*int32)(unsafe.Add(a, uint32(S)))
	if d5 == 0 {
		aA = R
		goto d
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(S+4)))
	if d6 != 0 {
		goto aB
	}
	aA = R + 1
	goto d
ap:
	d2 = m.G1
	d3 = Fn9559(m, l3, bE, b+144, b+136, l2, aC, d2+15281)
	a = m.M
	if d3 < 0 {
		goto e
	}
	goto F
C:
	if l2 != 2 {
		goto ar
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bH = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < bH {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = bH + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bI {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bI + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a1
	goto h
D:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bG = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bG {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bG + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aZ
	dX = m.G1
	dY = Fn9559(m, l3, bE, b+144, b+136, l2, aC, dX+15281)
	a = m.M
	if dY < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto F
aq:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bF {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bF + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aY
	goto D
aB:
	d7 = *(*int32)(unsafe.Add(a, uint32(S+8)))
	if d7 == 0 {
		goto as
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(S+12)))
	if d8 == 0 {
		goto at
	}
	bN = R + 4
	if bN != 2 {
		R = bN
		S = S + 16
		goto aA
	}
	goto h
G:
	dt = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dt {
		s = aJ
		t = aK
		u = aL
		v = aM
		w = aN
		x = aO
		y = aP
		z = aQ
		goto a
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = du
	if du != 0 {
		s = aJ
		t = aK
		u = aL
		v = aM
		w = aN
		x = aO
		y = aP
		z = aQ
		goto a
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	s = aJ
	t = aK
	u = aL
	v = aM
	w = aN
	x = aO
	y = aP
	z = aQ
	goto a
b:
	if q == 0 {
		goto t
	}
	dr = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dr {
		goto t
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ds
	if ds != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
t:
	if K == 0 {
		s = C
		t = D
		u = E
		v = F
		w = G
		x = H
		y = I
		z = J
		goto a
	}
	aJ = C
	aK = D
	aL = E
	aM = F
	aN = G
	aO = H
	aP = I
	aQ = J
	aR = K
	goto G
u:
	dp = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dp {
		C = ai
		D = aj
		E = ak
		F = am
		G = an
		H = ao
		I = ap
		J = aq
		q = ar
		K = as
		goto b
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dq
	if dq != 0 {
		C = ai
		D = aj
		E = ak
		F = am
		G = an
		H = ao
		I = ap
		J = aq
		q = ar
		K = as
		goto b
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	C = ai
	D = aj
	E = ak
	F = am
	G = an
	H = ao
	I = ap
	J = aq
	q = ar
	K = as
	goto b
H:
	bC = 0
	if bv == bC {
		C = bs
		D = bt
		E = bu
		F = bw
		G = bx
		H = by
		I = bz
		J = bA
		q = bB
		K = bC
		goto b
	}
	ai = bs
	aj = bt
	ak = bu
	al = bv
	am = bw
	an = bx
	ao = by
	ap = bz
	aq = bA
	ar = bB
	as = bC
	goto u
aG:
	ej = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[64])))
	b0 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < b0 {
		j = a8
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = b0 + 1
	ek = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[64])))
	j = el
aH:
	em = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[65])))
	b1 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < b1 {
		k = a9
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = b1 + 1
	en = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[65])))
	k = eo
aI:
	ba = 0
	r = ba
	f = ba
	g = ba
	d = W
v:
	b2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b2 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = b2 + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = j
	ep = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = e
	i = m.Env.PyObject_VectorcallMethod(m, eq, b+144, int32(-2147483645), int32(0))
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b3 {
		goto I
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b4
	if b4 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
I:
	if i == 0 {
		goto J
	}
	er = m.G9
	if i == er {
		goto K
	}
	es = m.G10
	if i == es {
		goto K
	}
	et = m.G5
	if i != et {
		goto aK
	}
K:
	eu = m.G9
	b7 = base.B2i32(i == eu)
aL:
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if b7 != 0 {
		goto aM
	}
	if 1073741823 < P {
		goto L
	}
	b8 = P + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b8
	if b8 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
L:
	b9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b9 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = b9 + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = k
	ev = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = e
	A = m.Env.PyObject_VectorcallMethod(m, ew, b+144, int32(-2147483645), int32(0))
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ca {
		goto M
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cb
	if cb != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
M:
	if A == 0 {
		goto J
	}
	Y = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Y {
		c = A
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Y + 1
	if Y == 1073741823 {
		c = A
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Y
	if Y == 0 {
		bb = A
		goto N
	}
	c = A
c:
	if r == 0 {
		goto w
	}
	cc = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cc {
		goto w
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cd
	if cd != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
w:
	ex = m.G9
	if c == ex {
		goto O
	}
	ey = m.G10
	if c == ey {
		goto O
	}
	ez = m.G5
	if c != ez {
		goto aO
	}
O:
	eA = m.G9
	cf = base.B2i32(c == eA)
aP:
	if cf == 0 {
		goto aQ
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cg {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cg + 1
aR:
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ch
	eB = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	h = m.Env.PyObject_VectorcallMethod(m, eC, b+144, int32(-2147483647), ch)
	a = m.M
	ci = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ci {
		goto P
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cj
	if cj != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
P:
	if h != 0 {
		goto aS
	}
	s = e
	t = c
	u = f
	v = g
	w = d
	x = 793
	y = j
	z = k
	goto a
av:
	bP = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bP {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bP + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = l
	eb = m.G42
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ec
	a6 = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ee
	N = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[70])))
	if N == 0 {
		bV = l
		goto aU
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bQ {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bQ + 1
aV:
	ef = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[71])))
	aE = m.Env.PyObject_VectorcallMethod(m, eg, b+144, int32(-2147483645), N)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bR {
		goto Q
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bS
	if bS != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Q:
	bT = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bT {
		goto R
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bU
	if bU != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
R:
	if aE != 0 {
		goto aW
	}
	bV = 0
aU:
	O = 0
	bs = O
	bt = O
	bu = O
	bv = bV
	bw = O
	bx = W
	by = 772
	bz = O
	bA = O
	bB = O
	goto H
aW:
	bW = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bW {
		goto S
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = bX
	if bX != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
S:
	a7 = 0
	eh = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[72])))
	e = Fn9488(m, ei, a7, a7)
	a = m.M
	if e != 0 {
		goto aG
	}
	bY = a7
	bZ = 779
	goto aw
J:
	s = e
	t = r
	u = f
	v = g
	w = d
	x = 791
	y = j
	z = k
	goto a
T:
	dk = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dk {
		goto U
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dl
	if dl != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
U:
	dm = 793
	br = 0
	e9 = Fn9580(m)
	a = m.M
	if e9 == br {
		goto aX
	}
	C = e
	D = c
	E = f
	F = g
	G = d
	H = dm
	I = j
	J = k
	q = B
	K = br
	goto b
i:
	s = e
	t = c
	u = p
	v = o
	w = d
	x = aI
	y = j
	z = k
	goto a
x:
	dh = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dh {
		goto V
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = di
	if di != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
V:
	bs = e
	bt = c
	bu = bm
	bv = bq
	bw = bn
	bx = d
	by = bp
	bz = j
	bA = k
	bB = bo
	goto H
y:
	ah = T
	bm = p
	bn = o
	bo = bk
	bp = 794
	bq = bl
	goto x
z:
	aJ = e
	aK = c
	aL = p
	aM = o
	aN = d
	aO = bj
	aP = j
	aQ = k
	aR = Q
	goto G
W:
	at = e
	au = c
	av = f
	aw = g
	aS = d
	ax = d
	ay = j
	az = k
	goto ax
X:
	e4 = *(*int32)(unsafe.Add(a, uint32(c5)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e4
	e5 = m.G1
	e6 = m.G12
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	e8 = m.Env.PyErr_Format(m, e7, e5+61493, b+16)
	a = m.M
	bj = 794
	goto z
Y:
	eZ = *(*int32)(unsafe.Add(a, uint32(cM)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = eZ
	e0 = m.G1
	e1 = m.G12
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	e3 = m.Env.PyErr_Format(m, e2, e0+61493, b)
	a = m.M
	aI = 794
	goto i
aQ:
	dg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dg {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dg + 1
	goto W
aK:
	b5 = 0
	b6 = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if b5 <= b6 {
		b7 = b6
		goto aL
	}
	C = e
	D = r
	E = f
	F = g
	G = d
	H = 791
	I = j
	J = k
	q = i
	K = b5
	goto b
N:
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
	c = bb
	goto c
aM:
	if 1073741823 < P {
		c = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = P + 1
	if P == 1073741823 {
		c = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	if P != 0 {
		c = i
		goto c
	}
	bb = i
	goto N
aO:
	ce = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= ce {
		cf = ce
		goto aP
	}
	s = e
	t = c
	u = f
	v = g
	w = d
	x = 792
	y = j
	z = k
	goto a
aS:
	ck = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eD = m.G31
	if ck == eD {
		goto aY
	}
	eE = m.G32
	if ck != eE {
		goto aZ
	}
	cl = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if cl != 2 {
		Z = cl
		goto Z
	}
	cm = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(cm)))
	cn = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cn {
		co = cm
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = cn + 1
	eF = *(*int32)(unsafe.Add(a, uint32(h)+12))
	co = eF
a0:
	bc = *(*int32)(unsafe.Add(a, uint32(co)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(bc)))
	if cp <= 1073741823 {
		be = bc
		cw = cp
		cx = aF
		goto aa
	}
	aa = bc
	ab = aF
ab:
	cy = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cy {
		o = aa
		p = ab
		goto j
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cz
	if cz == 0 {
		cF = h
		cG = aa
		cH = ab
		goto ac
	}
	o = aa
	p = ab
j:
	if f == 0 {
		goto A
	}
	cI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cI {
		goto A
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cJ
	if cJ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	if g == 0 {
		goto B
	}
	cK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cK {
		goto B
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cL
	if cL != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	cM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(cM)+56))
	if bg == 0 {
		goto Y
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	if eQ == 0 {
		goto Y
	}
	bh = 794
	cN = 0
	ad = m.Env.PyLong_FromSsize_t(m, cN)
	a = m.M
	if ad == cN {
		aI = bh
		goto i
	}
	eR = m.G5
	ae = m.Env.PySlice_New(m, ad, p, eR)
	a = m.M
	cO = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cO {
		goto ad
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cP
	if cP != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ad:
	if ae == 0 {
		aI = bh
		goto i
	}
	eS = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	T = m.T0[eS].(func(*base.Module, int32, int32) int32)(m, d, ae)
	a = m.M
	cQ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cQ {
		goto ae
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cR
	if cR != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ae:
	if T == 0 {
		aI = bh
		goto i
	}
	cS = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cS {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = cS + 1
a1:
	cT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cT {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cT + 1
a2:
	cU = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	af = m.Env.PyObject_VectorcallMethod(m, eU, b+144, int32(-2147483646), int32(0))
	a = m.M
	cV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cV {
		goto af
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cW
	if cW != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
af:
	if af != 0 {
		goto a3
	}
	bk = L
	bl = 0
	goto y
ac:
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
	o = cG
	p = cH
	goto j
a4:
	cB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cB {
		goto ag
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cC
	if cC != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ag:
	eN = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(eN)+112))
	B = m.T0[bf].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if B != 0 {
		goto a5
	}
	dj = 0
	goto T
ah:
	cA = 0
	ah = h
	bm = f
	bn = g
	bo = cA
	bp = 793
	bq = cA
	goto x
aZ:
	n = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if n != 0 {
		goto a4
	}
	goto ah
aa:
	*(*int32)(unsafe.Add(a, uint32(be))) = cw + 1
	aa = be
	ab = cx
	goto ab
a6:
	aG = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cu = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cu {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = cu + 1
a7:
	bd = *(*int32)(unsafe.Add(a, uint32(h)+20))
	cv = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741824 <= cv {
		aa = bd
		ab = aG
		goto ab
	}
	be = bd
	cw = cv
	cx = aG
	goto aa
Z:
	if Z < 3 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	eG = m.G1
	eH = m.G22
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = m.Env.PyErr_Format(m, eI, eG+104371, b+32)
	a = m.M
	goto ah
aY:
	cq = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if cq == 2 {
		goto a6
	}
	Z = cq
	goto Z
a8:
	cr = 0
	if Z < cr {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Z
	cs = m.G1
	if Z == 1 {
		goto ba
	}
	ct = 21920
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cs + ct
	eK = m.G22
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = m.Env.PyErr_Format(m, eL, cs+45284, b+48)
	a = m.M
a9:
	ah = h
	bm = f
	bn = g
	bo = cr
	bp = 793
	bq = 0
	goto x
ba:
	ct = 104833
	goto bb
a5:
	ac = m.T0[bf].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if ac == 0 {
		dj = 1
		goto T
	}
	eO = m.T0[bf].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	eP = Fn9583(m, eO, 2)
	a = m.M
	if !(0 <= eP) {
		ai = e
		aj = c
		ak = f
		al = ac
		am = g
		an = d
		ao = 793
		ap = j
		aq = k
		ar = B
		as = n
		goto u
	}
	cD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cD {
		o = ac
		p = B
		goto j
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cE
	if cE != 0 {
		o = ac
		p = B
		goto j
	}
	cF = n
	cG = ac
	cH = B
	goto ac
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = af
	eV = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = L
	U = m.Env.PyObject_VectorcallMethod(m, eW, b+144, int32(-2147483646), int32(0))
	a = m.M
	cX = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cX {
		goto ai
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cY
	if cY != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ai:
	cZ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cZ {
		goto aj
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = c0
	if c0 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aj:
	if U == 0 {
		bk = 0
		bl = 0
		goto y
	}
	Q = Fn9623(m, T, U)
	a = m.M
	if Q == 0 {
		bk = 0
		bl = U
		goto y
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < c1 {
		goto ak
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = c2
	if c2 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ak:
	c3 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < c3 {
		goto al
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = c4
	if c4 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
al:
	c5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(c5)+56))
	if bi == 0 {
		goto X
	}
	eX = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	if eX == 0 {
		goto X
	}
	c6 = 794
	c7 = m.G5
	ag = m.Env.PySlice_New(m, o, c7, c7)
	a = m.M
	if ag == 0 {
		bj = c6
		goto z
	}
	eY = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	V = m.T0[eY].(func(*base.Module, int32, int32) int32)(m, d, ag)
	a = m.M
	c8 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < c8 {
		goto am
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = c9
	if c9 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
am:
	if V == 0 {
		bj = c6
		goto z
	}
	aH = Fn9623(m, Q, V)
	a = m.M
	if aH == 0 {
		ai = e
		aj = c
		ak = p
		al = V
		am = o
		an = d
		ao = 794
		ap = j
		aq = k
		ar = 0
		as = Q
		goto u
	}
	da = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < da {
		goto an
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = db
	if db != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
an:
	dc = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dc {
		goto ao
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dd
	if dd != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ao:
	de = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < de {
		r = c
		f = p
		g = o
		d = aH
		goto v
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = df
	if df != 0 {
		r = c
		f = p
		g = o
		d = aH
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	r = c
	f = p
	g = o
	d = aH
	goto v
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dj
	dn = m.G1
	if B != 0 {
		goto bc
	}
	do = 21920
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dn + do
	fa = m.G22
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = m.Env.PyErr_Format(m, fb, dn+45284, b+64)
	a = m.M
	C = e
	D = c
	E = f
	F = g
	G = d
	H = dm
	I = j
	J = k
	q = B
	K = br
	goto b
bc:
	do = 104833
	goto bd
}
func Fn9822(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, d9, b, be, bf, aG, aH, bg, aI, bh, aJ, bi, ea, eb, G, ec int32
	var ai, bj, aj, bk, ak, bl, al, bm, ed, bn, ee, am, bo, bp, an, bq int32
	var aK, aL, P, br, ef, ao, bs, bt, bu, ap, bv, aM, aq, ar, eg, bw int32
	var eh, Q, ei, bx, by, ej, ek, el, bz, bA, as, bB, bC, at, bD, bE int32
	var bF, au, av, bG, H, aN, aO, bH, em, bI, en, aP, eo, R, bJ, bK int32
	var ep, eq, er, es, et, bL, s, eu, ev, aQ, aR, bM, bN, bO, bP, bQ int32
	var bR, S, I, bS, bT, bU, bV, bW, bX, ew, ex, bY, ey, bZ, ez, e int32
	var b0, eA, aS, eB, T, b1, b2, eC, eD, eE, b3, t, eF, eG, aT, aU int32
	var b4, b5, b6, b7, b8, b9, U, J, ca, f, cb, cc, cd, ce, aw, cf int32
	var eH, aV, eI, V, cg, ch, eJ, eK, eL, ci, K, cj, eM, L, ck, cl int32
	var cm, i, eN, cn, co, cp, aW, c, h, g, u, cq, eO, eP, eQ, cr int32
	var cs, ct, cu, cv, v, cw, cx, cy, eR, aX, eS, W, cz, cA, eT, eU int32
	var eV, cB, w, eW, cC, eX, cD, eY, eZ, d, cE, cF, cG, cH, z, X int32
	var cI, cJ, e0, e1, q, cK, cL, cM, cN, cO, cP, aY, cQ, cR, cS, e2 int32
	var aZ, e3, Y, cT, cU, e4, e5, e6, cV, x, e7, e8, a0, a1, cW, cX int32
	var cY, cZ, N, c0, Z, c1, r, c2, c3, c4, c5, e9, fa, fb, fc, c6 int32
	var c7, c8, ax, fd, fe, y, ff, c9, fg, da, fh, fi, O, ay, db, fj int32
	var fk, fl, fm, aa, dc, dd, de, df, dg, dh, di, dj, dk, dl, fn, fo int32
	var fp, fq, fr, az, aA, dm, dn, do, dp, dq, dr, ds, dt, du, dv, a2 int32
	var aB, a3, a4, a5, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, A int32
	var B, C, D, E, F, dH, dI, dJ, dK, dL, dM, a6, a7, a8, a9, ba int32
	var bb, dN, dO, bc, dP, dQ, dR, bd, j, k, l, n, o, p, dS, ab int32
	var ac, aC, ad, ae, af, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, aD int32
	var d3, d4, aE, d5, d6, aF, d7, d8, ag int32
	var fs, ft int64
	_, _, _ = ei, el, fr
	ah = 0
	d9 = m.G0
	b = d9 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	be = m.G1
	fs = *(*int64)(unsafe.Add(a, uint32(be)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(be)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ft
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == ah {
		goto y
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aG <= -1 {
		goto b
	}
	if aG == 0 {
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
		goto ax
	default:
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q + 35068
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q + 21920
	ei = base.B2i32(l2 < 0)
	if l2 < 0 {
		goto az
	}
	bx = Q + 5130
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bx
	if l2 < 0 {
		goto aB
	}
	by = 3
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = by
	ej = m.G12
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = m.Env.PyErr_Format(m, ek, Q+104287, b)
	a = m.M
b:
	as = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if as == 0 {
		goto g
	}
	bB = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bB {
		goto g
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = bC
	if bC != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
g:
	at = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if at == 0 {
		goto h
	}
	bD = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bD {
		goto h
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = bE
	if bE != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
h:
	bF = m.G1
	Fn9652(m, bF+35059, 455, bF+2501)
	a = m.M
	ag = 0
c:
	m.G0 = b + 80
	return ag
i:
	bH = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bH {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bH + 1
aD:
	em = m.G5
	if H != em {
		e = H
		goto aE
	}
	bI = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[78])))
	aP = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[79])))
	eo = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, en, aP, eo)
	a = m.M
	if R == 0 {
		goto aF
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bJ {
		s = R
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bJ + 1
	s = R
C:
	eu = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ev = m.G21
	if eu == ev {
		goto aG
	}
	bQ = -2147483648
	bR = b + 52
	S = s
	I = 0
aH:
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = I
	bT = Fn9646(m, S, bR, bQ)
	a = m.M
	if I == bS {
		goto j
	}
	bU = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bU {
		goto j
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bV
	if bV != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
j:
	bW = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bW {
		goto D
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bX
	if bX != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
D:
	ew = m.G5
	if bT == 0 {
		bc = ew
		goto k
	}
	ex = m.G5
	bY = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < bY {
		goto E
	}
	ey = m.G5
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(ey))) = bZ
	if bZ != 0 {
		goto E
	}
	ez = m.G5
	m.Env.X_Py_Dealloc(m, ez)
	a = m.M
E:
	e = bT
aE:
	b0 = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[78])))
	aS = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[80])))
	eB = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, eA, aS, eB)
	a = m.M
	if T == 0 {
		goto aI
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b1 {
		t = T
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = b1 + 1
	t = T
F:
	eF = *(*int32)(unsafe.Add(a, uint32(t)+4))
	eG = m.G21
	if eF == eG {
		goto aJ
	}
	b8 = -2147483648
	b9 = b + 52
	U = t
	J = 0
aK:
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = J
	f = Fn9646(m, U, b9, b8)
	a = m.M
	if J == ca {
		goto l
	}
	cb = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cb {
		goto l
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cc
	if cc != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
l:
	cd = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cd {
		goto G
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ce
	if ce != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
G:
	aw = 0
	if f == aw {
		dO = aw
		goto H
	}
	cf = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[78])))
	aV = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[81])))
	eI = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, eH, aV, eI)
	a = m.M
	if V == 0 {
		goto aL
	}
	cg = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cg {
		K = V
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = cg + 1
	K = V
I:
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K
	eM = m.G50
	L = Fn9646(m, eM, b+52, -2147483647)
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ck {
		goto J
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cl
	if cl != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
J:
	if L == 0 {
		bb = cj
		goto m
	}
	cm = 0
	i = m.Env.PyObject_GetIter(m, L)
	a = m.M
	if i == cm {
		goto K
	}
	eN = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(eN)+112))
	if cn == 0 {
		goto K
	}
	co = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < co {
		goto L
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cp
	if cp != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
L:
	aW = 0
	c = aW
	h = aW
	g = aW
aM:
	u = m.T0[cn].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if u != 0 {
		goto aN
	}
	cq = m.Env.PyErr_Occurred(m)
	a = m.M
	if cq == 0 {
		goto M
	}
	eO = m.G23
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = Fn9686(m, cq, eP)
	a = m.M
	if eQ != 0 {
		goto aO
	}
	cr = 0
	A = c
	B = cr
	C = cr
	D = h
	E = g
	F = 477
d:
	dH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dH {
		goto N
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dI
	if dI != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
N:
	if B == 0 {
		goto n
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dJ {
		goto n
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dK
	if dK != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
n:
	if C == 0 {
		j = A
		k = e
		l = D
		n = E
		o = f
		p = F
		goto a
	}
	dL = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dL {
		j = A
		k = e
		l = D
		n = E
		o = f
		p = F
		goto a
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dM
	if dM != 0 {
		j = A
		k = e
		l = D
		n = E
		o = f
		p = F
		goto a
	}
	a6 = A
	a7 = C
	a8 = D
	a9 = E
	ba = F
O:
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	j = a6
	k = e
	l = a8
	n = a9
	o = f
	p = ba
a:
	dS = m.G1
	Fn9652(m, dS+35059, p, dS+2501)
	a = m.M
	ab = j
	ac = 0
	aC = k
	ad = l
	ae = n
	af = o
aP:
	if af == 0 {
		goto o
	}
	dT = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dT {
		goto o
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dU
	if dU != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
o:
	if ad == 0 {
		goto p
	}
	dV = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dV {
		goto p
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dW
	if dW != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
p:
	if ae == 0 {
		goto q
	}
	dX = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dX {
		goto q
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dY
	if dY != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
q:
	if ab == 0 {
		goto r
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dZ {
		goto r
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = d0
	if d0 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
r:
	d1 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < d1 {
		goto P
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = d2
	if d2 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
P:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aD == 0 {
		goto s
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < d3 {
		goto s
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = d4
	if d4 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
s:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aE == 0 {
		goto t
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < d5 {
		goto t
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = d6
	if d6 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
t:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aF == 0 {
		ag = ac
		goto c
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < d7 {
		ag = ac
		goto c
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = d8
	if d8 != 0 {
		ag = ac
		goto c
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	ag = ac
	goto c
e:
	bG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bG
	H = bG
	aN = au
	aO = av
	goto i
aQ:
	if G == 0 {
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bz {
		goto b
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bA
	if bA != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto b
y:
	switch l2 {
	case 0:
		goto aR
	case 1:
		aK = ah
		aL = 0
		goto Q
	case 2:
		bp = ah
		goto R
	case 3:
		goto aS
	default:
		goto ay
	}
z:
	ea = m.G1
	eb = Fn9778(m, l3, l1+l2<<2, b+48, b+64, l2, aG, ea+35068)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if eb < 0 {
		goto aQ
	}
	if G != 0 {
		aj = G
		goto aT
	}
	ec = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[82])))
	bj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bj {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bj + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	aj = ai
aT:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bk != 0 {
		al = bk
		goto aV
	}
	ak = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bl {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bl + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ak
	al = ak
aV:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bm != 0 {
		H = bm
		aN = aj
		aO = al
		goto i
	}
	ed = m.G5
	bn = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < bn {
		au = aj
		av = al
		goto e
	}
	ee = m.G5
	*(*int32)(unsafe.Add(a, uint32(ee))) = bn + 1
	au = aj
	av = al
	goto e
A:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bi = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bi {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bi + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aJ
	goto z
B:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bh {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bh + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aI
	goto A
ax:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bg {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bg + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aH
	goto B
S:
	if aM != 0 {
		H = aM
		aN = aq
		aO = ar
		goto i
	}
	eg = m.G5
	bw = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < bw {
		au = aq
		av = ar
		goto e
	}
	eh = m.G5
	*(*int32)(unsafe.Add(a, uint32(eh))) = bw + 1
	au = aq
	av = ar
	goto e
T:
	ap = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bv {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bv + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ap
	aM = bt
	aq = bu
	ar = ap
	goto S
aR:
	ef = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[82])))
	bs = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bs {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bs + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ao
	bt = 0
	bu = ao
	goto T
Q:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	br = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < br {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = br + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	if aL == 0 {
		bt = aK
		bu = P
		goto T
	}
	aM = aK
	aq = P
	ar = aL
	goto S
R:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bq {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bq + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = an
	aK = bp
	aL = an
	goto Q
aS:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bo {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bo + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = am
	bp = am
	goto R
az:
	bx = Q + 5883
	goto aA
aB:
	by = 0
	goto aC
U:
	bd = 0
	j = dP
	k = dQ
	l = bd
	n = bd
	o = bd
	p = dR
	goto a
k:
	dP = 0
	dQ = bc
	dR = 474
	goto U
aF:
	bK = m.Env.PyErr_Occurred(m)
	a = m.M
	if bK == 0 {
		goto a5
	}
	ep = m.G16
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = m.G5
	es = m.Env.PyErr_GivenExceptionMatches(m, bK, eq)
	a = m.M
	if es == 0 {
		bc = er
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a5:
	et = m.G5
	bL = Fn9665(m, aP)
	a = m.M
	if bL == 0 {
		bc = et
		goto k
	}
	s = bL
	goto C
aG:
	aQ = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bM {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bM + 1
a6:
	bN = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bN {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bN + 1
a7:
	bO = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bO {
		goto V
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bP
	if bP != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
V:
	bQ = 1
	bR = b + 48
	S = aQ
	I = aR
	goto aH
H:
	dP = dO
	dQ = e
	dR = 476
	goto U
W:
	dO = 0
	goto H
aI:
	b2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b2 == 0 {
		goto a8
	}
	eC = m.G16
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = m.Env.PyErr_GivenExceptionMatches(m, b2, eD)
	a = m.M
	if eE == 0 {
		goto W
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a8:
	b3 = Fn9665(m, aS)
	a = m.M
	if b3 == 0 {
		goto W
	}
	t = b3
	goto F
aJ:
	aT = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(t)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < b4 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = b4 + 1
a9:
	b5 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < b5 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = b5 + 1
ba:
	b6 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b6 {
		goto X
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b7
	if b7 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
X:
	b8 = 1
	b9 = b + 48
	U = aT
	J = aU
	goto aK
m:
	dN = 0
	j = bb
	k = e
	l = dN
	n = dN
	o = f
	p = 477
	goto a
aL:
	ch = m.Env.PyErr_Occurred(m)
	a = m.M
	if ch == 0 {
		goto bb
	}
	eJ = m.G16
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = m.Env.PyErr_GivenExceptionMatches(m, ch, eK)
	a = m.M
	if eL == 0 {
		bb = aw
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bb:
	ci = Fn9665(m, aV)
	a = m.M
	if ci == 0 {
		bb = aw
		goto m
	}
	K = ci
	goto I
Y:
	A = dC
	B = dD
	C = 0
	D = dF
	E = dG
	F = dE
	goto d
Z:
	dC = dy
	dD = 0
	dE = dz
	dF = dA
	dG = dB
	goto Y
aa:
	dw = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dw {
		goto ab
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dx
	if dx != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ab:
	if i != 0 {
		dy = a2
		dz = a3
		dA = a4
		dB = a5
		goto Z
	}
	j = a2
	k = e
	l = a4
	n = a5
	o = f
	p = a3
	goto a
K:
	dv = 0
	a2 = dv
	aB = L
	a3 = 477
	a4 = cm
	a5 = dv
	goto aa
ac:
	du = 0
	A = c
	B = du
	C = du
	D = u
	E = g
	F = 478
	goto d
ad:
	A = c
	B = ds
	C = 0
	D = u
	E = v
	F = dt
	goto d
ae:
	ds = 0
	dt = 479
	goto ad
af:
	dC = q
	dD = aY
	dE = 480
	dF = u
	dG = v
	goto Y
bc:
	dp = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dp {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = dp + 1
bd:
	dq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dq {
		goto ag
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dr
	if dr != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ag:
	ab = q
	ac = q
	aC = e
	ad = u
	ae = v
	af = f
	goto aP
ah:
	dn = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dn {
		goto ai
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = do
	if do != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ai:
	if dm != 0 {
		c = q
		h = u
		g = v
		goto aM
	}
	goto bc
f:
	A = c
	B = az
	C = aA
	D = u
	E = v
	F = cE
	goto d
be:
	fn = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fn
	fo = m.G1
	fp = m.G12
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = m.Env.PyErr_Format(m, fq, fo+26848, b+32)
	a = m.M
	goto ac
bf:
	if 1073741823 < ay {
		j = c
		k = e
		l = h
		n = g
		o = f
		p = ax
		goto a
	}
	dk = ay + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dk
	dl = 483
	if dk != 0 {
		j = c
		k = e
		l = h
		n = g
		o = f
		p = dl
		goto a
	}
	a6 = c
	a7 = y
	a8 = h
	a9 = g
	ba = dl
	goto O
aj:
	di = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < di {
		az = z
		aA = d
		goto f
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dj
	if dj != 0 {
		az = z
		aA = d
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	az = z
	aA = d
	goto f
M:
	c7 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c7 {
		goto ak
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c8
	if c8 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ak:
	ax = 483
	fd = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[83])))
	y = Fn9644(m, fe)
	a = m.M
	if y == 0 {
		j = c
		k = e
		l = h
		n = g
		o = f
		p = ax
		goto a
	}
	ff = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[84])))
	fg = *(*int32)(unsafe.Add(a, uint32(y)+4))
	da = *(*int32)(unsafe.Add(a, uint32(fg)+72))
	if da == 0 {
		goto bg
	}
	fh = m.T0[da].(func(*base.Module, int32, int32) int32)(m, y, c9)
	a = m.M
	O = fh
bh:
	ay = *(*int32)(unsafe.Add(a, uint32(y)))
	if O == 0 {
		goto bf
	}
	if 1073741823 < ay {
		goto al
	}
	db = ay + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = db
	if db != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	fj = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fk
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = O
	fl = m.G78
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	aa = Fn9646(m, fm, b+52, -2147483646)
	a = m.M
	dc = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dc {
		goto am
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dd
	if dd != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
am:
	if aa == 0 {
		j = c
		k = e
		l = h
		n = g
		o = f
		p = ax
		goto a
	}
	de = 0
	Fn9696(m, aa, de, de)
	a = m.M
	df = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < df {
		j = c
		k = e
		l = h
		n = g
		o = f
		p = ax
		goto a
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dg
	dh = 483
	if dg == 0 {
		a6 = c
		a7 = aa
		a8 = h
		a9 = g
		ba = dh
		goto O
	}
	j = c
	k = e
	l = h
	n = g
	o = f
	p = dh
	goto a
aO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto M
aN:
	if h == 0 {
		goto u
	}
	cs = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cs {
		goto u
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ct
	if ct != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	cu = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+112))
	if cv == 0 {
		goto be
	}
	v = m.T0[cv].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if v == 0 {
		Fn9798(m)
		a = m.M
		goto ac
	}
	if g == 0 {
		goto v
	}
	cw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cw {
		goto v
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cx
	if cx != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	cy = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[78])))
	aX = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[86])))
	eS = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, eR, aX, eS)
	a = m.M
	if W == 0 {
		goto bi
	}
	cz = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cz {
		w = W
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = cz + 1
	w = W
an:
	eW = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[87])))
	eX = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(eX)+72))
	if cD == 0 {
		goto bj
	}
	eY = m.T0[cD].(func(*base.Module, int32, int32) int32)(m, w, cC)
	a = m.M
	d = eY
bk:
	cE = 479
	if d != 0 {
		goto bl
	}
	az = w
	aA = 0
	goto f
bi:
	cA = m.Env.PyErr_Occurred(m)
	a = m.M
	if cA == 0 {
		goto bm
	}
	eT = m.G16
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = m.Env.PyErr_GivenExceptionMatches(m, cA, eU)
	a = m.M
	if eV == 0 {
		goto ae
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bm:
	cB = Fn9665(m, aX)
	a = m.M
	if cB == 0 {
		goto ae
	}
	w = cB
	goto an
bj:
	eZ = m.Env.PyObject_GetAttr(m, w, cC)
	a = m.M
	d = eZ
	goto bk
bl:
	cF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cF {
		goto ao
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cG
	if cG != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ao:
	cH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cH {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cH + 1
bn:
	z = Fn9802(m, aO, v)
	a = m.M
	if z == 0 {
		goto aj
	}
	X = Fn9802(m, z, aN)
	a = m.M
	if X == 0 {
		goto aj
	}
	cI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cI {
		goto ap
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cJ
	if cJ != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e
	e0 = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
	q = m.Env.PyObject_VectorcallMethod(m, e1, b+48, int32(-2147483645), int32(0))
	a = m.M
	cK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cK {
		goto aq
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cL
	if cL != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aq:
	cM = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cM {
		goto ar
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cN
	if cN != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ar:
	cO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cO {
		goto as
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cP
	if cP != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
as:
	aY = 0
	if q == aY {
		ds = aY
		dt = cE
		goto ad
	}
	if c == 0 {
		goto w
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cQ {
		goto w
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cR
	if cR != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	cS = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[78])))
	aZ = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[89])))
	e3 = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, e2, aZ, e3)
	a = m.M
	if Y == 0 {
		goto bo
	}
	cT = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cT {
		x = Y
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cT + 1
	x = Y
at:
	e7 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	e8 = m.G21
	if e7 == e8 {
		goto bp
	}
	N = 0
	c0 = -2147483647
	Z = x
	c1 = b + 52
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = N
	r = Fn9646(m, Z, c1, c0)
	a = m.M
	if N == 0 {
		goto x
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < c2 {
		goto x
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = c3
	if c3 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
x:
	c4 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < c4 {
		goto au
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = c5
	if c5 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
au:
	if r != 0 {
		goto br
	}
	dy = q
	dz = 480
	dA = u
	dB = v
	goto Z
bo:
	cU = m.Env.PyErr_Occurred(m)
	a = m.M
	if cU == 0 {
		goto bs
	}
	e4 = m.G16
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = m.Env.PyErr_GivenExceptionMatches(m, cU, e5)
	a = m.M
	if e6 == 0 {
		goto af
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bs:
	cV = Fn9665(m, aZ)
	a = m.M
	if cV == 0 {
		goto af
	}
	x = cV
	goto at
bp:
	a0 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cW = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < cW {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = cW + 1
bt:
	cX = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < cX {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = cX + 1
bu:
	cY = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cY {
		goto av
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cZ
	if cZ != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
av:
	N = a1
	c0 = 2
	Z = a0
	c1 = b + 48
	goto bq
br:
	e9 = m.G9
	if r == e9 {
		goto aw
	}
	fa = m.G10
	if r == fa {
		goto aw
	}
	fb = m.G5
	if r != fb {
		goto bv
	}
aw:
	fc = m.G9
	dm = base.B2i32(r == fc)
	goto ah
bv:
	c6 = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if 0 <= c6 {
		dm = c6
		goto ah
	}
	a2 = q
	aB = r
	a3 = 480
	a4 = u
	a5 = v
	goto aa
bg:
	fi = m.Env.PyObject_GetAttr(m, y, c9)
	a = m.M
	O = fi
	goto bh
}
func Fn9882(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dI, b, R, dJ, av, aw, aW, ax, aX, ay, aY, az, aZ, aA, a0, dK int32
	var dL, a1, dM, a2, dN, a3, aB, a4, dO, a5, dP, a6, aC, a7, dQ, a8 int32
	var dR, a9, aD, ba, dS, bb, dT, bc, aE, bd, dU, be, dV, bf, aF, dW int32
	var S, dX, dY, dZ, T, bg, bh, g, U, bi, bj, V, bk, bl, bm, W int32
	var bn, bo, bp, bq, X, br, aG, aH, aI, aJ, aK, bs, d0, bt, d1, bu int32
	var bv, d2, bw, d3, bx, by, d4, bz, d5, bA, bB, d6, bC, d7, bD, bE int32
	var d8, bF, d9, bG, aL, aM, aN, Y, Z, bH, c, ea, aO, eb, L, bI int32
	var F, ec, bJ, bK, bL, ed, ee, ef, aa, bM, bN, ab, bO, bP, ac, bQ int32
	var bR, ad, bS, bT, ae, bU, bV, bW, bX, eg, eh, ei, bY, j, ej, ek int32
	var aP, aQ, bZ, b0, b1, b2, G, N, b3, b4, p, b5, b6, b7, b8, el int32
	var b9, em, ca, en, eo, cb, cc, cd, ep, ce, eq, cf, er, es, cg, et int32
	var ch, eu, ci, ev, ew, cj, ck, ex, aR, ey, O, cl, cm, ez, eA, eB int32
	var cn, k, eC, co, eD, cp, eE, eF, d, cq, H, cr, cs, eG, ct, eH int32
	var cu, eI, eJ, f, af, eK, cv, eL, cw, eM, eN, h, P, eO, I, cx int32
	var eP, eQ, ag, i, cy, cz, aS, cA, eR, eS, cB, eT, eU, eV, eW, eX int32
	var cC, eY, cD, eZ, e0, n, cE, cF, e1, cG, e2, cH, e3, e4, q, e5 int32
	var e6, aT, aU, cI, cJ, cK, cL, cM, J, r, cN, e7, s, cO, t, cP int32
	var cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, e8 int32
	var c5, e9, c6, fa, fb, c7, c8, c9, da, db, dc, o, u, v, w, x int32
	var y, l, z, dd, de, df, dg, ah, ai, aj, ak, al, am, dh, di, A int32
	var B, C, D, E, dj, dk, dl, dm, dn, do, dp, dq, an, ao, dr, ds int32
	var dt, du, e, dv, K, ap, dw, dx, aq, dy, dz, ar, dA, dB, as, dC int32
	var dD, at, dE, dF, au, dG, dH, Q int32
	var aV, fc, fd, fe int64
	_, _, _, _ = dZ, ec, ef, eW
	dI = m.G0
	b = dI - 144
	m.G0 = b
	aV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aV
	R = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dJ
	fc = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fe
	if l3 == 0 {
		goto z
	}
	av = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if av < 0 {
		goto e
	}
	if av == 0 {
		goto z
	}
	switch l2 {
	case 0:
		goto A
	case 1:
		goto B
	case 2:
		goto C
	case 3:
		goto D
	case 4:
		goto E
	case 5:
		goto ac
	default:
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = F + 80351
	ec = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto ae
	}
	bJ = F + 5130
af:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bJ
	if l2 < 1 {
		goto ag
	}
	bK = 5
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bK
	if l2 < 1 {
		goto ai
	}
	bL = F + 21920
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bL
	ed = m.G12
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = m.Env.PyErr_Format(m, ee, F+104287, b)
	a = m.M
c:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aa == 0 {
		goto f
	}
	bM = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bM {
		goto f
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bN
	if bN != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
f:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ab == 0 {
		goto g
	}
	bO = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bO {
		goto g
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bP
	if bP != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
g:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ac == 0 {
		goto h
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bQ {
		goto h
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bR
	if bR != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
h:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ad == 0 {
		goto i
	}
	bS = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bS {
		goto i
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bT
	if bT != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
i:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ae == 0 {
		goto j
	}
	bU = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bU {
		goto j
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bV
	if bV != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
j:
	bW = m.G1
	Fn9652(m, bW+74672, 959, bW+2501)
	a = m.M
	Q = 0
d:
	m.G0 = b + 144
	return Q
k:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ap == 0 {
		goto l
	}
	dw = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dw {
		goto l
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dx
	if dx != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
l:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aq == 0 {
		goto m
	}
	dy = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dy {
		goto m
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dz
	if dz != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
m:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ar == 0 {
		goto n
	}
	dA = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dA {
		goto n
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dB
	if dB != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
n:
	as = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if as == 0 {
		goto o
	}
	dC = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dC {
		goto o
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dD
	if dD != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
o:
	at = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if at == 0 {
		goto p
	}
	dE = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dE {
		goto p
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dF
	if dF != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
p:
	au = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if au == 0 {
		Q = K
		goto d
	}
	dG = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dG {
		Q = K
		goto d
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dH
	if dH != 0 {
		Q = K
		goto d
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	Q = K
	goto d
a:
	dv = m.G1
	Fn9652(m, dv+74672, e, dv+2501)
	a = m.M
	K = 0
	goto k
q:
	ej = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ek = m.G21
	if ej == ek {
		goto ak
	}
	G = 0
	N = j
	b3 = b + 112 | 4
	b4 = -2147483645
al:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = G
	p = Fn9646(m, N, b3, b4)
	a = m.M
	if G == 0 {
		goto r
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b5 {
		goto r
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = b6
	if b6 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
r:
	b7 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b7 {
		goto F
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b8
	if b8 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
F:
	if p != 0 {
		goto am
	}
	e = 961
	goto a
an:
	bX = m.Env.PyErr_Occurred(m)
	a = m.M
	if bX == 0 {
		goto G
	}
	eg = m.G16
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = m.Env.PyErr_GivenExceptionMatches(m, bX, eh)
	a = m.M
	if ei != 0 {
		goto ao
	}
	e = 961
	goto a
s:
	bH = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ea = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[78])))
	aO = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[94])))
	eb = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, ea, aO, eb)
	a = m.M
	if L == 0 {
		goto an
	}
	bI = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bI {
		j = L
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bI + 1
	j = L
	goto q
z:
	g = 0
	switch l2 + -1 {
	case 0:
		aG = g
		aH = g
		aI = g
		aJ = g
		goto H
	case 1:
		bo = g
		bp = g
		bq = g
		goto I
	case 2:
		bl = g
		bm = g
		goto J
	case 3:
		bj = g
		goto K
	case 4:
		goto ap
	default:
		goto ad
	}
e:
	T = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if T == 0 {
		goto c
	}
	bg = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bg {
		goto c
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bh
	if bh != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	goto c
A:
	dK = m.G1
	dL = Fn9778(m, l3, l1+l2<<2, b+112, b+80, l2, av, dK+80351)
	a = m.M
	if dL < 0 {
		goto e
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if a1 != 0 {
		aB = a1
		goto aq
	}
	dM = m.G5
	a2 = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < a2 {
		goto ar
	}
	dN = m.G5
	*(*int32)(unsafe.Add(a, uint32(dN))) = a2 + 1
ar:
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a3
	aB = a3
aq:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if a4 != 0 {
		aC = a4
		goto as
	}
	dO = m.G5
	a5 = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < a5 {
		goto at
	}
	dP = m.G5
	*(*int32)(unsafe.Add(a, uint32(dP))) = a5 + 1
at:
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a6
	aC = a6
as:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if a7 != 0 {
		aD = a7
		goto au
	}
	dQ = m.G5
	a8 = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < a8 {
		goto av
	}
	dR = m.G5
	*(*int32)(unsafe.Add(a, uint32(dR))) = a8 + 1
av:
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a9
	aD = a9
au:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ba != 0 {
		aE = ba
		goto aw
	}
	dS = m.G10
	bb = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < bb {
		goto ax
	}
	dT = m.G10
	*(*int32)(unsafe.Add(a, uint32(dT))) = bb + 1
ax:
	bc = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bc
	aE = bc
aw:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bd != 0 {
		aF = bd
		goto ay
	}
	dU = m.G9
	be = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < be {
		goto az
	}
	dV = m.G9
	*(*int32)(unsafe.Add(a, uint32(dV))) = be + 1
az:
	bf = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bf
	aF = bf
ay:
	if l2 != 0 {
		aL = aB
		aM = aC
		aN = aD
		Y = aE
		Z = aF
		goto s
	}
	dW = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if dW != 0 {
		aL = aB
		aM = aC
		aN = aD
		Y = aE
		Z = aF
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = S + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = S + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S + 104833
	dX = m.G12
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = m.Env.PyErr_Format(m, dY, S+104287, b+48)
	a = m.M
	goto e
B:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < a0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = a0 + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aA
	goto A
C:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < aZ {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = aZ + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = az
	goto B
D:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < aY {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = aY + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ay
	goto C
E:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < aX {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = aX + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ax
	goto D
ac:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < aW {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = aW + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aw
	goto E
H:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	bs = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bs {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bs + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aK
	if aG != 0 {
		bv = aG
		goto aG
	}
	d0 = m.G5
	bt = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < bt {
		goto aH
	}
	d1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d1))) = bt + 1
aH:
	bu = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bu
	bv = bu
aG:
	if aH != 0 {
		by = aH
		goto aI
	}
	d2 = m.G5
	bw = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < bw {
		goto aJ
	}
	d3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d3))) = bw + 1
aJ:
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bx
	by = bx
aI:
	if aI != 0 {
		bB = aI
		goto aK
	}
	d4 = m.G5
	bz = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < bz {
		goto aL
	}
	d5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d5))) = bz + 1
aL:
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bA
	bB = bA
aK:
	if aJ != 0 {
		bE = aJ
		goto aM
	}
	d6 = m.G10
	bC = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < bC {
		goto aN
	}
	d7 = m.G10
	*(*int32)(unsafe.Add(a, uint32(d7))) = bC + 1
aN:
	bD = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bD
	bE = bD
aM:
	d8 = m.G9
	bF = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < bF {
		goto aO
	}
	d9 = m.G9
	*(*int32)(unsafe.Add(a, uint32(d9))) = bF + 1
aO:
	bG = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bG
	aL = bv
	aM = by
	aN = bB
	Y = bE
	Z = bG
	goto s
I:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	br = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < br {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = br + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = X
	aG = X
	aH = bo
	aI = bq
	aJ = bp
	goto H
J:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bn {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bn + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = W
	bo = W
	bp = bl
	bq = bm
	goto I
K:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bk {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bk + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = V
	bl = bj
	bm = V
	goto J
ap:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bi {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bi + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = U
	bj = U
	goto K
ae:
	bJ = F + 5883
	goto af
ag:
	bK = 1
	goto ah
ai:
	bL = F + 104833
	goto aj
G:
	bY = Fn9665(m, aO)
	a = m.M
	if bY != 0 {
		j = bY
		goto q
	}
	e = 961
	goto a
ao:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto G
ak:
	aP = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bZ {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bZ + 1
aT:
	b0 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < b0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = b0 + 1
aU:
	b1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b1 {
		goto L
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b2
	if b2 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
L:
	G = aQ
	N = aP
	b3 = b + 112
	b4 = 4
	goto al
am:
	el = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[95])))
	em = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(em)+76))
	if ca == 0 {
		goto aV
	}
	en = m.T0[ca].(func(*base.Module, int32, int32, int32) int32)(m, c, b9, p)
	a = m.M
	cb = en
aW:
	if 0 <= cb {
		goto aX
	}
	an = p
	ao = 961
aY:
	dr = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dr {
		e = ao
		goto a
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ds
	if ds != 0 {
		e = ao
		goto a
	}
	dt = an
	du = ao
aZ:
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
	e = du
	goto a
aV:
	eo = m.Env.PyObject_SetAttr(m, c, b9, p)
	a = m.M
	cb = eo
	goto aW
aX:
	cc = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cc {
		goto M
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cd
	if cd != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
M:
	ep = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[96])))
	eq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(eq)+76))
	if cf == 0 {
		goto a0
	}
	er = m.T0[cf].(func(*base.Module, int32, int32, int32) int32)(m, c, ce, Y)
	a = m.M
	cg = er
a1:
	if 0 <= cg {
		goto a2
	}
	e = 962
	goto a
a0:
	es = m.Env.PyObject_SetAttr(m, c, ce, Y)
	a = m.M
	cg = es
	goto a1
a2:
	et = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[97])))
	eu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(eu)+76))
	if ci == 0 {
		goto a3
	}
	ev = m.T0[ci].(func(*base.Module, int32, int32, int32) int32)(m, c, ch, Z)
	a = m.M
	cj = ev
a4:
	if 0 <= cj {
		goto a5
	}
	e = 963
	goto a
a3:
	ew = m.Env.PyObject_SetAttr(m, c, ch, Z)
	a = m.M
	cj = ew
	goto a4
a5:
	ck = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[78])))
	aR = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[98])))
	ey = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, ex, aR, ey)
	a = m.M
	if O == 0 {
		goto a6
	}
	cl = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cl {
		k = O
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = cl + 1
	k = O
N:
	eC = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[99])))
	eD = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(eD)+72))
	if cp == 0 {
		goto a7
	}
	eE = m.T0[cp].(func(*base.Module, int32, int32) int32)(m, k, co)
	a = m.M
	d = eE
a8:
	cq = 964
	if d != 0 {
		goto a9
	}
	H = 0
	o = k
	u = H
	v = cq
	w = H
	x = H
	y = H
	l = H
	z = H
b:
	dd = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dd {
		goto O
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = de
	if de != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
O:
	if l == 0 {
		goto t
	}
	df = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < df {
		goto t
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dg
	if dg != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
t:
	if x == 0 {
		A = u
		B = v
		C = w
		D = y
		E = z
		goto u
	}
	ah = u
	ai = v
	aj = w
	ak = x
	al = y
	am = z
ba:
	dh = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dh {
		A = ah
		B = ai
		C = aj
		D = al
		E = am
		goto u
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = di
	if di != 0 {
		A = ah
		B = ai
		C = aj
		D = al
		E = am
		goto u
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	A = ah
	B = ai
	C = aj
	D = al
	E = am
u:
	if D == 0 {
		goto v
	}
	dj = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dj {
		goto v
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dk
	if dk != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
v:
	if C == 0 {
		goto w
	}
	dl = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dl {
		goto w
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dm
	if dm != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
w:
	if E == 0 {
		goto x
	}
	dn = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dn {
		goto x
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = do
	if do != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
x:
	if A == 0 {
		e = B
		goto a
	}
	dp = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dp {
		e = B
		goto a
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dq
	if dq != 0 {
		e = B
		goto a
	}
	dt = A
	du = B
	goto aZ
a6:
	cm = m.Env.PyErr_Occurred(m)
	a = m.M
	if cm == 0 {
		goto P
	}
	ez = m.G16
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = m.Env.PyErr_GivenExceptionMatches(m, cm, eA)
	a = m.M
	if eB != 0 {
		goto bb
	}
	e = 964
	goto a
P:
	cn = Fn9665(m, aR)
	a = m.M
	if cn != 0 {
		k = cn
		goto N
	}
	e = 964
	goto a
bb:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto P
a7:
	eF = m.Env.PyObject_GetAttr(m, k, co)
	a = m.M
	d = eF
	goto a8
a9:
	cr = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cr {
		goto Q
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cs
	if cs != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Q:
	eG = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[100])))
	eH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(eH)+72))
	if cu == 0 {
		goto bc
	}
	eI = m.T0[cu].(func(*base.Module, int32, int32) int32)(m, c, ct)
	a = m.M
	f = eI
bd:
	if f != 0 {
		goto be
	}
	af = 0
	ah = af
	ai = 965
	aj = af
	ak = d
	al = af
	am = af
	goto ba
bc:
	eJ = m.Env.PyObject_GetAttr(m, c, ct)
	a = m.M
	f = eJ
	goto bd
be:
	eK = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[95])))
	eL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(eL)+72))
	if cw == 0 {
		goto bf
	}
	eM = m.T0[cw].(func(*base.Module, int32, int32) int32)(m, c, cv)
	a = m.M
	h = eM
bg:
	if h != 0 {
		goto bh
	}
	P = 0
	o = f
	u = P
	v = 965
	w = P
	x = d
	y = P
	l = P
	z = P
	goto b
bf:
	eN = m.Env.PyObject_GetAttr(m, c, cv)
	a = m.M
	h = eN
	goto bg
bh:
	eO = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[101])))
	cx = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cx {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = cx + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	eP = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = I
	ag = 0
	i = m.Env.PyObject_VectorcallMethod(m, eQ, b+112, int32(-2147483646), ag)
	a = m.M
	cy = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cy {
		goto R
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cz
	if cz != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
R:
	if i == 0 {
		aS = 0
		o = f
		u = aS
		v = 966
		w = aS
		x = d
		y = h
		l = ag
		z = aS
		goto b
	}
	cA = *(*int32)(unsafe.Add(a, uint32(i)+4))
	eR = m.G27
	if cA == eR {
		goto S
	}
	eS = m.G5
	if i == eS {
		goto S
	}
	cB = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(cA)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cB + 22063
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = eT
	eU = m.G12
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = m.Env.PyErr_Format(m, eV, cB+21685, b+32)
	a = m.M
	cE = 966
bj:
	cF = 0
	o = f
	u = cF
	v = cE
	w = i
	x = d
	y = h
	l = ag
	z = cF
	goto b
bk:
	e1 = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[97])))
	e2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(e2)+72))
	if cH == 0 {
		goto bl
	}
	e3 = m.T0[cH].(func(*base.Module, int32, int32) int32)(m, c, cG)
	a = m.M
	q = e3
bm:
	if q != 0 {
		goto bn
	}
	o = f
	u = 0
	v = 967
	w = i
	x = d
	y = h
	l = ag
	z = n
	goto b
S:
	eX = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[96])))
	eY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(eY)+72))
	if cD == 0 {
		goto bo
	}
	eZ = m.T0[cD].(func(*base.Module, int32, int32) int32)(m, c, cC)
	a = m.M
	n = eZ
bp:
	if n != 0 {
		goto bk
	}
	cE = 967
	goto bj
bo:
	e0 = m.Env.PyObject_GetAttr(m, c, cC)
	a = m.M
	n = e0
	goto bp
bl:
	e4 = m.Env.PyObject_GetAttr(m, c, cG)
	a = m.M
	q = e4
	goto bm
bn:
	e5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e6 = m.G21
	if e5 == e6 {
		goto bq
	}
	cM = b + 112 | 4
	J = d
	r = 0
	cN = -2147483645
br:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = r
	e7 = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[103])))
	if s == 0 {
		goto bs
	}
	cO = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cO {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = cO + 1
bt:
	t = m.Env.PyObject_Vectorcall(m, J, cM, cN, s)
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
	cR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cR {
		goto T
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cS
	if cS != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
T:
	cT = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cT {
		goto U
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cU
	if cU != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
U:
	cV = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cV {
		goto V
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cW
	if cW != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
V:
	cX = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cX {
		goto W
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cY
	if cY != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
W:
	cZ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cZ {
		goto X
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c0
	if c0 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
X:
	c1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c1 {
		goto Y
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = c2
	if c2 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Y:
	c3 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < c3 {
		goto Z
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = c4
	if c4 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
Z:
	if t != 0 {
		goto bu
	}
	e = 964
	goto a
bq:
	aT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < cI {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = cI + 1
bv:
	cJ = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < cJ {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = cJ + 1
bw:
	cK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cK {
		goto aa
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cL
	if cL != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aa:
	cM = b + 112
	J = aT
	r = aU
	cN = 4
	goto br
bs:
	o = f
	u = q
	v = cq
	w = i
	x = J
	y = h
	l = r
	z = n
	goto b
bu:
	e8 = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[104])))
	e9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(e9)+76))
	if c6 == 0 {
		goto bx
	}
	fa = m.T0[c6].(func(*base.Module, int32, int32, int32) int32)(m, c, c5, t)
	a = m.M
	c7 = fa
by:
	if 0 <= c7 {
		goto bz
	}
	an = t
	ao = 964
	goto aY
bx:
	fb = m.Env.PyObject_SetAttr(m, c, c5, t)
	a = m.M
	c7 = fb
	goto by
bz:
	c8 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c8 {
		goto ab
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c9
	if c9 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ab:
	da = m.G5
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < db {
		K = da
		goto k
	}
	dc = m.G5
	*(*int32)(unsafe.Add(a, uint32(dc))) = db + 1
	K = dc
	goto k
}
func Fn10655(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dO = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dO
	fE = *(*int64)(unsafe.Add(a, uint32(br)+uint32(_consts[106])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aq + 39048
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aq + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aq + 21920
	dR = m.G12
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = m.Env.PyErr_Format(m, dS, aq+104287, b)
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
	Fn10613(m, dM+39015, 61, dM+1106)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aH + 39048
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aH + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aH + 21920
	fB = m.G12
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	fD = m.Env.PyErr_Format(m, fC, aH+104287, b+32)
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
	d1 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[107])))
	aR = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[108])))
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
	Fn10613(m, dr+39015, aE, dr+1106)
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
	dV = Fn10656(m, l3, bs, b+80, b+64, l2, ap, dU+39048)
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
	dQ = Fn10656(m, l3, bs, b+80, b+64, l2, ap, dP+39048)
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
	Fn10613(m, dm+39015, aA, dm+1106)
	a = m.M
	y = 0
	goto h
ay:
	bE = m.Env.PyErr_Occurred(m)
	a = m.M
	if bE == 0 {
		goto aJ
	}
	d3 = m.G16
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = m.Env.PyErr_GivenExceptionMatches(m, bE, d4)
	a = m.M
	if d5 == 0 {
		goto aK
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aJ:
	bF = Fn10615(m, aR)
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
	d6 = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[107])))
	aT = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[109])))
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
	d8 = m.G16
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = m.Env.PyErr_GivenExceptionMatches(m, bK, d9)
	a = m.M
	if ea != 0 {
		goto aN
	}
	aA = 81
	goto i
H:
	bL = Fn10615(m, aT)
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
	eb = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[107])))
	aU = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[110])))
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
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[110])))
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
	ed = m.G16
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = m.Env.PyErr_GivenExceptionMatches(m, bQ, ee)
	a = m.M
	if ef == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aQ:
	bR = Fn10615(m, aU)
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
	ej = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[107])))
	aV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[108])))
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
	Fn10613(m, dl+39015, v, dl+1106)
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
	fd = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[107])))
	bd = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[111])))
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
	fi = m.G27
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
	fu = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fu
	fv = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[114])))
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
	V = Fn10657(m, b+80, 5, fx+fy+52, cN<<(uint(cO)%32)>>(uint(cP)%32)+int32(uint32(cN)>>(uint(cQ)%32))&cR|(cS<<(uint(cO)%32)>>(uint(cP)%32)+int32(uint32(cS)>>(uint(cQ)%32))&cR))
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
	eM = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[107])))
	aZ = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[108])))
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
	el = m.G16
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = m.Env.PyErr_GivenExceptionMatches(m, bW, em)
	a = m.M
	if en == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a2:
	bX = Fn10615(m, aV)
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
	et = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[107])))
	aW = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[109])))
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
	ev = m.G16
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = m.Env.PyErr_GivenExceptionMatches(m, b3, ew)
	a = m.M
	if ex == 0 {
		goto R
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a6:
	b4 = Fn10615(m, aW)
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
	eE = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[115])))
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
	eH = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[116])))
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
	aX = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[117])))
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
	bc = b9 + 966416
	goto v
a9:
	cc = 0
	eJ = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[118])))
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
	aY = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[119])))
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
	bc = cd + 966420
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
	eZ = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[107])))
	a1 = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[109])))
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
	eO = m.G16
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = m.Env.PyErr_GivenExceptionMatches(m, ch, eP)
	a = m.M
	if eQ == 0 {
		goto S
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bd:
	ci = Fn10615(m, aZ)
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
	eX = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[115])))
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
	a0 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[117])))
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
	a7 = cq + 966416
	goto w
ae:
	cF = 0
	cG = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[120])))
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
	e1 = m.G16
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	e3 = m.Env.PyErr_GivenExceptionMatches(m, cu, e2)
	a = m.M
	if e3 == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bf:
	cv = Fn10615(m, a1)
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
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[115])))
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
	a2 = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[117])))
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
	a7 = cD + 966416
	goto w
be:
	a4 = a3
	a5 = cH
	a6 = cF
	a7 = cG + 966520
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
	ff = m.G16
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	fh = m.Env.PyErr_GivenExceptionMatches(m, cK, fg)
	a = m.M
	if fh == 0 {
		goto al
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bg:
	cL = Fn10615(m, bd)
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
	fA = m.G21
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
	Z = Fn10609(m, Y, c1, c2)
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
	fj = m.G28
	if be != fj {
		goto bm
	}
	fk = m.G28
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
	fn = m.G29
	if be == fn {
		fo = m.G29
		fp = *(*int32)(unsafe.Add(a, uint32(fo)+44))
		fq = m.T0[fp].(func(*base.Module, int32) int32)(m, l)
		a = m.M
		at = fq
		goto aq
	}
	fr = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[121])))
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
	av = Fn10658(m, Z, c, aa)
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
	dc = Fn10659(m, aa, l)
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
func Fn11215(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aR, dt, c, du, aA, aB, aS, dv, dw, y, ai, dx, dy, dz, aj, aT int32
	var k, aU, aV, dA, aC, dB, R, aW, ak, dC, dD, dE, aX, aY, aZ, dF int32
	var dG, dH, a0, N, dI, dJ, b, a1, a2, a3, a4, u, dK, dL, dM, a5 int32
	var a6, a7, dN, aD, dO, S, a8, a9, dP, dQ, dR, dS, dT, ba, dU, bb int32
	var bc, bd, dV, be, bf, T, l, dW, dX, dY, dZ, bg, bh, bi, bj, bk int32
	var al, bl, d0, bm, bn, U, d1, d2, bo, bp, bq, br, bs, am, bt, d3 int32
	var bu, bv, V, d4, d5, bw, bx, by, bz, z, bA, d6, W, d7, d8, d9 int32
	var ea, eb, n, X, bB, bC, bD, bE, bF, ec, bG, bH, aE, bI, bJ, ed int32
	var ee, bK, ef, eg, eh, ei, ej, ek, o, bL, bM, el, em, en, eo, bN int32
	var bO, bP, bQ, bR, bS, bT, ep, bU, A, bV, eq, Y, er, es, et, eu int32
	var ev, t, Z, bW, bX, bY, bZ, b0, ew, b1, b2, aF, b3, b4, ex, ey int32
	var b5, ez, eA, eB, eC, eD, b6, p, b7, b8, eE, eF, eG, eH, b9, ca int32
	var cb, cc, cd, ce, aG, cf, an, cg, ao, ch, eI, ci, cj, B, eJ, eK int32
	var ck, cl, cm, cn, C, co, eL, aa, eM, eN, eO, eP, eQ, O, ab, cp int32
	var cq, cr, cs, ct, cu, eR, eS, ap, cv, cw, h, cx, v, eT, aH, D int32
	var eU, cy, aI, cz, aJ, cA, eV, aq, i, j, cB, eW, cC, eX, eY, aK int32
	var eZ, e0, cD, e1, cE, e2, e3, e4, e5, w, e6, cF, ar, cG, cH, cI int32
	var cJ, cK, cL, ac, e7, E, x, e8, cM, e9, fa, fb, fc, fd, aL, cN int32
	var aM, cO, fe, cP, aN, cQ, ff, fg, aO, fh, as, cR, at, cS, cT, fi int32
	var cU, fj, cV, au, cW, cX, cY, cZ, fk, c0, fl, c1, fm, fn, c2, av int32
	var c3, c4, c5, c6, ad, ae, c7, c8, c9, fo, da, db, aP, af, ag, fp int32
	var dc, dd, fq, de, df, P, Q, fr, dg, dh, fs, di, dj, F, G, H int32
	var I, J, d, e, f, g, ft, q, r, s, aw, ax, ay, dk, dl, K int32
	var L, dm, dn, az, do, dp, dq, ah int32
	var fu, dr, ds, aQ int64
	_, _, _, _, _, _, _ = dz, dE, d1, d4, ej, eD, eJ
	aR = 0
	dt = m.G0
	c = dt - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aR
	du = m.G1
	fu = *(*int64)(unsafe.Add(a, uint32(du)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = fu
	if l3 == aR {
		goto y
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aA < 0 {
		goto d
	}
	if aA == 0 {
		goto y
	}
	switch l2 {
	case 0:
		goto z
	case 1:
		goto aa
	default:
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak + 68830
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ak + 3020
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ak + 104833
	dC = m.G12
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = m.Env.PyErr_Format(m, dD, ak+104287, c)
	a = m.M
d:
	dq = m.G1
	Fn11017(m, dq+68825, 509, dq+2551)
	a = m.M
	ah = 0
e:
	m.G0 = c + 80
	return ah
f:
	if K == 0 {
		goto l
	}
	dm = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dm {
		goto l
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dn
	if dn != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
l:
	az = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if az == 0 {
		ah = L
		goto e
	}
	do = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < do {
		ah = L
		goto e
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dp
	if dp != 0 {
		ah = L
		goto e
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	ah = L
	goto e
A:
	dk = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dk {
		K = ax
		L = ay
		goto f
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dl
	if dl != 0 {
		K = ax
		L = ay
		goto f
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	K = ax
	L = ay
	goto f
b:
	if q == 0 {
		K = r
		L = s
		goto f
	}
	aw = q
	ax = r
	ay = s
	goto A
a:
	ft = m.G1
	Fn11017(m, ft+68825, g, f)
	a = m.M
	q = d
	r = e
	s = 0
	goto b
c:
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	d = F
	e = G
	f = I
	g = J
	goto a
g:
	fr = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(P)))
	if dg <= 1073741823 {
		goto ac
	}
	d = b
	e = u
	f = fr + 2551
	g = Q
	goto a
B:
	P = t
	Q = 524
	goto g
m:
	fp = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(af)))
	if dc <= 1073741823 {
		goto ad
	}
	d = b
	e = u
	f = fp + 2551
	g = ag
	goto a
ae:
	c9 = cs + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = c9
	fo = m.G1
	da = fo + 2551
	db = 526
	aP = 0
	if c9 == aP {
		F = b
		G = aP
		H = ab
		I = da
		J = db
		goto c
	}
	d = b
	e = aP
	f = da
	g = db
	goto a
h:
	if b != 0 {
		goto af
	}
	cx = 516
ag:
	v = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eT = *(*int32)(unsafe.Add(a, uint32(v)+92))
	aH = eT
ah:
	D = *(*int32)(unsafe.Add(a, uint32(aH)))
	if D == 0 {
		goto ai
	}
	eU = m.G5
	if D != eU {
		goto aj
	}
ai:
	cy = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	if cy != 0 {
		aH = cy
		goto ah
	}
	aI = 0
	aq = aI
	i = aI
	j = aI
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	cB = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = eW
	cC = c + 68
	eX = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[124])))
	eY = m.G28
	aK = *(*int32)(unsafe.Add(a, uint32(eY)+4))
	if eX != aK {
		goto al
	}
	cD = 24
am:
	e1 = m.G28
	cE = *(*int32)(unsafe.Add(a, uint32(e1+cD)))
	if cE == 0 {
		goto C
	}
	e2 = m.G28
	e3 = m.T0[cE].(func(*base.Module, int32, int32, int32, int32) int32)(m, e2, cC, -2147483646, 0)
	a = m.M
	w = e3
an:
	e6 = m.G1
	if w == 0 {
		goto ao
	}
	cF = *(*int32)(unsafe.Add(a, uint32(v)+92))
	ar = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = aq
	if ar == 0 {
		goto n
	}
	cG = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cG {
		goto n
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cH
	if cH != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
n:
	if j == 0 {
		goto o
	}
	cI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cI {
		goto o
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cJ
	if cJ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	if i != 0 {
		goto ap
	}
	q = b
	r = h
	s = w
	goto b
aq:
	cg = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[125])))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[126])))
	if ch < 1 {
		goto D
	}
	eI = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	if eI != 28 {
		goto D
	}
	ci = m.G1
	cj = ch + -1
	*(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[126]))) = cj
	B = *(*int32)(unsafe.Add(a, uint32(ci+970468+cj<<2)+2628))
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = 0
	aQ = 0
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = aQ
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = aQ
	*(*int64)(unsafe.Add(a, uint32(B))) = aQ
	eJ = m.Env.PyObject_Init(m, B, ao)
	a = m.M
	m.Env.PyObject_GC_Track(m, B)
	a = m.M
	C = B
ar:
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = b
	co = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < co {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = co + 1
as:
	eL = m.G2
	aa = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[127])))
	eN = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[128])))
	eO = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[129])))
	eP = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[130])))
	eQ = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[131])))
	O = Fn11217(m, eM, eL+6184, eN, C, eO, eP, eQ)
	a = m.M
	if O != 0 {
		goto at
	}
	ab = C
E:
	cp = 526
	cq = m.G1
	cr = cq + 2551
	Fn11017(m, cq+26028, cp, cr)
	a = m.M
	cs = *(*int32)(unsafe.Add(a, uint32(ab)))
	if cs <= 1073741823 {
		goto ae
	}
	d = b
	e = 0
	f = cr
	g = cp
	goto a
i:
	aw = b
	ax = 0
	ay = an
	goto A
p:
	cf = m.G5
	*(*int32)(unsafe.Add(a, uint32(cf))) = aG + 1
	an = cf
	goto i
q:
	dW = m.G9
	if l == dW {
		goto F
	}
	dX = m.G10
	if l == dX {
		goto F
	}
	dY = m.G5
	if l != dY {
		goto au
	}
F:
	dZ = m.G9
	bh = base.B2i32(l == dZ)
av:
	bi = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bi {
		goto G
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bj
	if bj != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
G:
	if bh == 0 {
		goto aw
	}
	bk = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[132])))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[133])))
	if bl < 1 {
		goto H
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(al)+16))
	if d0 != 16 {
		goto H
	}
	bm = m.G1
	bn = bl + -1
	*(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[133]))) = bn
	U = *(*int32)(unsafe.Add(a, uint32(bm+970468+bn<<2)+2592))
	dr = 0
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = dr
	*(*int64)(unsafe.Add(a, uint32(U))) = dr
	d1 = m.Env.PyObject_Init(m, U, al)
	a = m.M
	m.Env.PyObject_GC_Track(m, U)
	a = m.M
	A = U
ax:
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = b
	bV = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bV {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bV + 1
ay:
	eq = m.G2
	Y = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[127])))
	es = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[134])))
	et = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[129])))
	eu = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[130])))
	ev = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[131])))
	t = Fn11217(m, er, eq+6183, es, A, et, eu, ev)
	a = m.M
	if t != 0 {
		goto az
	}
	Z = A
I:
	bW = 524
	bX = m.G1
	bY = bX + 2551
	Fn11017(m, bX+26028, bW, bY)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bZ {
		d = b
		e = u
		f = bY
		g = bW
		goto a
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = b0
	ew = m.G1
	b1 = ew + 2551
	b2 = 524
	aF = 0
	if b0 == aF {
		F = b
		G = aF
		H = Z
		I = b1
		J = b2
		goto c
	}
	d = b
	e = aF
	f = b1
	g = b2
	goto a
J:
	dU = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(k)))
	if bb <= 1073741823 {
		goto aA
	}
	bc = 0
	d = bc
	e = bc
	f = dU + 2551
	g = 516
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = N
	dI = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = k
	b = m.Env.PyObject_VectorcallMethod(m, dJ, c+64, int32(-2147483646), int32(0))
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a1 {
		goto K
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a2
	if a2 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
K:
	a3 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a3 {
		goto L
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = a4
	if a4 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
L:
	u = 0
	dK = m.G1
	if b != 0 {
		goto aB
	}
	d = 0
	e = u
	f = dK + 2551
	g = 516
	goto a
aC:
	aZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aZ == 0 {
		goto aD
	}
	dF = m.G16
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = m.Env.PyErr_GivenExceptionMatches(m, aZ, dG)
	a = m.M
	if dH == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aD:
	a0 = Fn11023(m, aC)
	a = m.M
	if a0 == 0 {
		goto J
	}
	N = a0
	goto r
aE:
	if y == 0 {
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aX {
		goto d
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aY
	if aY != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto d
s:
	aU = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aU {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aU + 1
aF:
	aV = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[136])))
	aC = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[137])))
	dB = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, dA, aC, dB)
	a = m.M
	if R == 0 {
		goto aC
	}
	aW = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aW {
		N = R
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aW + 1
	N = R
	goto r
y:
	if l2 != 1 {
		goto ab
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aT {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aT + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aj
	k = aj
	goto s
z:
	dv = m.G1
	dw = Fn11118(m, l3, l1+l2<<2, c+64, c+60, l2, aA, dv+68830)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if dw < 0 {
		goto aE
	}
	if l2 != 0 {
		k = y
		goto s
	}
	if y != 0 {
		k = y
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	ai = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ai + 68830
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ai + 3020
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ai + 104833
	dx = m.G12
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = m.Env.PyErr_Format(m, dy, ai+104287, c+32)
	a = m.M
	goto d
aa:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < aS {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = aS + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aB
	goto z
aB:
	dL = m.Env.PyObject_Size(m, b)
	a = m.M
	dM = m.G1
	switch dL + 1 {
	case 0:
		d = b
		e = u
		f = dM + 2551
		g = 517
		goto a
	default:
	case 7:
		goto aI
	}
	a5 = m.G5
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if a6 < 1073741824 {
		aG = a6
		goto p
	}
	an = a5
	goto i
aI:
	a7 = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[136])))
	aD = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[138])))
	dO = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, dN, aD, dO)
	a = m.M
	if S == 0 {
		goto aJ
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < a8 {
		l = S
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = a8 + 1
	l = S
	goto q
aJ:
	a9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a9 == 0 {
		goto M
	}
	dP = m.G1
	dQ = m.G16
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = m.Env.PyErr_GivenExceptionMatches(m, a9, dR)
	a = m.M
	if dS != 0 {
		goto aK
	}
	d = b
	e = u
	f = dP + 2551
	g = 519
	goto a
M:
	dT = m.G1
	ba = Fn11023(m, aD)
	a = m.M
	if ba != 0 {
		l = ba
		goto q
	}
	d = b
	e = u
	f = dT + 2551
	g = 519
	goto a
aK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto M
aA:
	bd = bb + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bd
	dV = m.G1
	be = dV + 2551
	bf = 516
	T = 0
	if bd == T {
		F = T
		G = T
		H = k
		I = be
		J = bf
		goto c
	}
	d = T
	e = T
	f = be
	g = bf
	goto a
au:
	bg = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= bg {
		bh = bg
		goto av
	}
	P = l
	Q = 519
	goto g
az:
	b3 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b3 {
		goto N
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b4
	if b4 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
N:
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(t)+60)))
	ey = 1
	*(*uint8)(unsafe.Add(a, uint32(t)+60)) = uint8(ey)
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = b5
	if ex == b5 {
		goto aL
	}
	ez = m.G1
	eA = m.G22
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	m.Env.PyErr_SetString(m, eB, ez+46668)
	a = m.M
	goto B
aw:
	bs = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[139])))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[140])))
	if bt < 1 {
		goto O
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(am)+16))
	if d3 != 16 {
		goto O
	}
	bu = m.G1
	bv = bt + -1
	*(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[140]))) = bv
	V = *(*int32)(unsafe.Add(a, uint32(bu+970468+bv<<2)+2664))
	ds = 0
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = ds
	*(*int64)(unsafe.Add(a, uint32(V))) = ds
	d4 = m.Env.PyObject_Init(m, V, am)
	a = m.M
	m.Env.PyObject_GC_Track(m, V)
	a = m.M
	z = V
aM:
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = b
	bA = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bA {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bA + 1
aN:
	d6 = m.G2
	W = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[127])))
	d8 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[141])))
	d9 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[129])))
	ea = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[130])))
	eb = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[131])))
	n = Fn11217(m, d7, d6+6182, d8, z, d9, ea, eb)
	a = m.M
	if n != 0 {
		goto aO
	}
	X = z
P:
	bB = 528
	bC = m.G1
	bD = bC + 2551
	Fn11017(m, bC+26028, bB, bD)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bE {
		d = b
		e = u
		f = bD
		g = bB
		goto a
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bF
	ec = m.G1
	bG = ec + 2551
	bH = 528
	aE = 0
	if bF == aE {
		F = b
		G = aE
		H = X
		I = bG
		J = bH
		goto c
	}
	d = b
	e = aE
	f = bG
	g = bH
	goto a
H:
	d2 = *(*int32)(unsafe.Add(a, uint32(al)+152))
	bo = m.T0[d2].(func(*base.Module, int32, int32) int32)(m, al, 0)
	a = m.M
	if bo != 0 {
		A = bo
		goto ax
	}
	bp = m.G5
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < bq {
		Z = bp
		goto I
	}
	br = m.G5
	*(*int32)(unsafe.Add(a, uint32(br))) = bq + 1
	Z = br
	goto I
aO:
	bI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bI {
		goto Q
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bJ
	if bJ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
Q:
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(n)+60)))
	ee = 1
	*(*uint8)(unsafe.Add(a, uint32(n)+60)) = uint8(ee)
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = bK
	if ed == bK {
		goto aP
	}
	ef = m.G1
	eg = m.G22
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	m.Env.PyErr_SetString(m, eh, ef+46668)
	a = m.M
	P = n
	Q = 528
	goto g
O:
	d5 = *(*int32)(unsafe.Add(a, uint32(am)+152))
	bw = m.T0[d5].(func(*base.Module, int32, int32) int32)(m, am, 0)
	a = m.M
	if bw != 0 {
		z = bw
		goto aM
	}
	bx = m.G5
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < by {
		X = bx
		goto P
	}
	bz = m.G5
	*(*int32)(unsafe.Add(a, uint32(bz))) = by + 1
	X = bz
	goto P
aP:
	ei = m.G5
	ej = Fn11038(m, n, ei, c+64)
	a = m.M
	ek = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+60)) = uint8(ek)
	o = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if o == 0 {
		P = n
		Q = 528
		goto g
	}
	bL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bL {
		goto R
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bM
	if bM != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
R:
	el = m.G9
	if o == el {
		goto S
	}
	em = m.G10
	if o == em {
		goto S
	}
	en = m.G5
	if o != en {
		goto aQ
	}
S:
	eo = m.G9
	bO = base.B2i32(o == eo)
aR:
	bP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bP {
		goto T
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bQ
	if bQ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
T:
	if bO != 0 {
		goto aS
	}
	bR = m.G5
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	if bS < 1073741824 {
		aG = bS
		goto p
	}
	an = bR
	goto i
aQ:
	bN = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if 0 <= bN {
		bO = bN
		goto aR
	}
	af = o
	ag = 528
	goto m
aS:
	bT = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[142])))
	bU = m.Env.PyBytes_Join(m, ep, b)
	a = m.M
	if bU != 0 {
		h = bU
		goto h
	}
	d = b
	e = 0
	f = bT + 2551
	g = 530
	goto a
aL:
	eC = m.G5
	eD = Fn11038(m, t, eC, c+64)
	a = m.M
	b6 = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+60)) = uint8(b6)
	p = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if p == b6 {
		goto B
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b7 {
		goto U
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b8
	if b8 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
U:
	eE = m.G9
	if p == eE {
		goto V
	}
	eF = m.G10
	if p == eF {
		goto V
	}
	eG = m.G5
	if p != eG {
		goto aT
	}
V:
	eH = m.G9
	ca = base.B2i32(p == eH)
aU:
	cb = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cb {
		goto W
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cc
	if cc != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
W:
	if ca != 0 {
		goto aq
	}
	cd = m.G5
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741824 <= ce {
		an = cd
		goto i
	}
	aG = ce
	goto p
aT:
	b9 = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if 0 <= b9 {
		ca = b9
		goto aU
	}
	af = p
	ag = 524
	goto m
at:
	ct = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ct {
		goto X
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cu
	if cu != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
X:
	eR = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[142])))
	ap = m.Env.PyBytes_Join(m, eS, O)
	a = m.M
	if ap != 0 {
		goto aV
	}
	af = O
	ag = 526
	goto m
D:
	eK = *(*int32)(unsafe.Add(a, uint32(ao)+152))
	ck = m.T0[eK].(func(*base.Module, int32, int32) int32)(m, ao, 0)
	a = m.M
	if ck != 0 {
		C = ck
		goto ar
	}
	cl = m.G5
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < cm {
		ab = cl
		goto E
	}
	cn = m.G5
	*(*int32)(unsafe.Add(a, uint32(cn))) = cm + 1
	ab = cn
	goto E
aV:
	cv = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cv {
		h = ap
		goto h
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cw
	if cw != 0 {
		h = ap
		goto h
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	h = ap
	goto h
af:
	cx = 0
	goto ag
aj:
	cz = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cz {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = cz + 1
aW:
	aJ = *(*int32)(unsafe.Add(a, uint32(D)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < cA {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cA + 1
aX:
	eV = m.Env.PyException_GetTraceback(m, D)
	a = m.M
	aq = D
	i = eV
	j = aJ
	goto ak
C:
	e4 = m.G28
	e5 = m.Env.PyObject_VectorcallDict(m, e4, cC, int32(-2147483646), int32(0))
	a = m.M
	w = e5
	goto an
al:
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+85)))
	if eZ&8 == 0 {
		goto C
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(aK)+28))
	cD = e0
	goto am
ao:
	ac = *(*int32)(unsafe.Add(a, uint32(v)+88))
	e7 = m.G22
	if ac == 0 {
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	x = *(*int32)(unsafe.Add(a, uint32(e7)))
	if E != x {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(v)+88)) = 0
	at = ac
aZ:
	cS = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cS {
		goto t
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = cT
	if cT != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
t:
	fi = m.G5
	cU = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < cU {
		goto a0
	}
	fj = m.G5
	*(*int32)(unsafe.Add(a, uint32(fj))) = cU + 1
a0:
	cV = *(*int32)(unsafe.Add(a, uint32(v)+92))
	au = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = aq
	if au == 0 {
		goto u
	}
	cW = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cW {
		goto u
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = cX
	if cX != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
u:
	if j == 0 {
		goto v
	}
	cY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cY {
		goto v
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cZ
	if cZ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	fk = m.G5
	if i != 0 {
		goto a1
	}
	q = b
	r = h
	s = fk
	goto b
ap:
	cK = *(*int32)(unsafe.Add(a, uint32(i)))
	if !(cK <= 1073741823) {
		q = b
		r = h
		s = w
		goto b
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cL
	if cL != 0 {
		q = b
		r = h
		s = w
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	q = b
	r = h
	s = w
	goto b
j:
	c2 = *(*int32)(unsafe.Add(a, uint32(v)+92))
	av = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = aq
	if av == 0 {
		goto w
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < c3 {
		goto w
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = c4
	if c4 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
w:
	if j == 0 {
		goto x
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c5 {
		goto x
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c6
	if c6 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
x:
	if w != 0 {
		goto a2
	}
	ad = 532
a3:
	if w != 0 {
		goto a4
	}
	ae = e6 + 2551
a5:
	if i != 0 {
		goto a6
	}
	d = b
	e = h
	f = ae
	g = ad
	goto a
aY:
	e8 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(e8)+84))
	if cM&67108864 == 0 {
		goto a7
	}
	e9 = Fn11028(m, E, x)
	a = m.M
	aO = e9
Y:
	if aO == 0 {
		goto j
	}
	fh = *(*int32)(unsafe.Add(a, uint32(v)+88))
	as = fh
Z:
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(v)+88)) = cR
	if as == cR {
		goto t
	}
	at = as
	goto aZ
a7:
	fa = *(*int32)(unsafe.Add(a, uint32(E)+4))
	fb = *(*int32)(unsafe.Add(a, uint32(fa)+84))
	if -1 < fb {
		goto k
	}
	if -1 < cM {
		goto k
	}
	fc = *(*int32)(unsafe.Add(a, uint32(E)+84))
	if fc&1073741824 == 0 {
		goto k
	}
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if fd&64 == 0 {
		goto k
	}
	aL = *(*int32)(unsafe.Add(a, uint32(E)+172))
	if aL == 0 {
		goto a8
	}
	cN = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	if cN < 1 {
		goto j
	}
	aM = aL + 16
	cO = cN
a9:
	fe = *(*int32)(unsafe.Add(a, uint32(aM)))
	if fe == x {
		as = ac
		goto Z
	}
	cP = cO + -1
	if cP == 0 {
		goto j
	}
	aM = aM + 4
	cO = cP
	goto a9
k:
	fg = m.Env.PyErr_GivenExceptionMatches(m, E, x)
	a = m.M
	aO = fg
	goto Y
a8:
	aN = E
ba:
	if aN == 0 {
		goto bb
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(aN)+128))
	if cQ != x {
		aN = cQ
		goto ba
	}
	as = ac
	goto Z
bb:
	ff = m.G18
	aO = base.B2i32(x == ff)
	goto Y
a1:
	c0 = *(*int32)(unsafe.Add(a, uint32(i)))
	fl = m.G5
	if !(c0 <= 1073741823) {
		q = b
		r = h
		s = fl
		goto b
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c1
	fm = m.G5
	if c1 != 0 {
		q = b
		r = h
		s = fm
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	fn = m.G5
	q = b
	r = h
	s = fn
	goto b
a2:
	ad = cx
	goto a3
a4:
	ae = 0
	goto a5
a6:
	c7 = *(*int32)(unsafe.Add(a, uint32(i)))
	if !(c7 <= 1073741823) {
		d = b
		e = h
		f = ae
		g = ad
		goto a
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c8
	if c8 == 0 {
		F = b
		G = h
		H = i
		I = ae
		J = ad
		goto c
	}
	d = b
	e = h
	f = ae
	g = ad
	goto a
ad:
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dd
	fq = m.G1
	de = fq + 2551
	df = 0
	if dd != 0 {
		d = b
		e = df
		f = de
		g = ag
		goto a
	}
	F = b
	G = df
	H = af
	I = de
	J = ag
	goto c
ac:
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dh
	fs = m.G1
	di = fs + 2551
	dj = 0
	if dh != 0 {
		d = b
		e = dj
		f = di
		g = Q
		goto a
	}
	F = b
	G = dj
	H = P
	I = di
	J = Q
	goto c
}
func Fn11896(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	fF = *(*int64)(unsafe.Add(a, uint32(eb)+uint32(_consts[143])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aD + 8592
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aD + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aD + 104833
	ej = m.G12
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = m.Env.PyErr_Format(m, ek, aD+104287, b)
	a = m.M
a:
	d9 = m.G1
	Fn11626(m, d9+8503, 764, d9+2932)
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
	Fn11626(m, d4+8503, aU, d4+2932)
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
	Fn11626(m, dQ+8503, aM, dQ+2932)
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
	Fn11626(m, dB+8503, aH, dB+2932)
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
	df = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[149])))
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
	Fn11626(m, de+8503, 765, de+2932)
	a = m.M
	t = 0
	goto c
u:
	ep = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[146])))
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
	em = m.G16
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = m.Env.PyErr_GivenExceptionMatches(m, bz, en)
	a = m.M
	if eo == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ay:
	bA = Fn11645(m, aY)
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
	eh = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[144])))
	aY = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[145])))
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
	ed = Fn11780(m, l3, l1+l2<<2, b+64, b+60, l2, aW, ec+8592)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aB + 8592
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aB + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aB + 104833
	ee = m.G12
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = m.Env.PyErr_Format(m, ef, aB+104287, b+32)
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
	et = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[144])))
	aZ = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[145])))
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
	bJ = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[147])))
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
	ev = m.G16
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = m.Env.PyErr_GivenExceptionMatches(m, bH, ew)
	a = m.M
	if ex == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aG:
	bI = Fn11645(m, aZ)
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
	eD = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[148])))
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
	eG = m.G21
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
	c = Fn11635(m, P, bV, bW)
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
	eH = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[144])))
	a3 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[145])))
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
	b7 = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[150])))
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
	eJ = m.G16
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = m.Env.PyErr_GivenExceptionMatches(m, b5, eK)
	a = m.M
	if eL == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aP:
	b6 = Fn11645(m, a3)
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
	eQ = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[144])))
	a4 = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[145])))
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
	cf = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[151])))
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
	eZ = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[144])))
	a6 = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[145])))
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
	cn = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[152])))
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
	eS = m.G16
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	eU = m.Env.PyErr_GivenExceptionMatches(m, cd, eT)
	a = m.M
	if eU == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aX:
	ce = Fn11645(m, a4)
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
	e1 = m.G16
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	e3 = m.Env.PyErr_GivenExceptionMatches(m, cl, e2)
	a = m.M
	if e3 == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aY:
	cm = Fn11645(m, a6)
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
	e8 = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[144])))
	a7 = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[145])))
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
	cx = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[147])))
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
	fa = m.G16
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = m.Env.PyErr_GivenExceptionMatches(m, cv, fb)
	a = m.M
	if fc == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a3:
	cw = Fn11645(m, a7)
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
	fi = m.G21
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
	ba = Fn11635(m, U, cF, cG)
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
	fl = m.G21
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
	y = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[153])))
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
	c5 = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[154])))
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
	fr = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[144])))
	bd = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[155])))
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
	ft = m.G16
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = m.Env.PyErr_GivenExceptionMatches(m, dc, fu)
	a = m.M
	if fv != 0 {
		goto bk
	}
	aM = 769
	goto h
ak:
	dd = Fn11645(m, bd)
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
	fB = m.G21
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
	fC = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fC
	fD = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fD
	fE = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fE
	I = Fn11635(m, X, dp, dq)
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
	aE = Fn11827(m, I, c, 0)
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
func Fn12016(m *base.Module) int32 {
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
	a4 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[162])))
	a8 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[163])))
	a9 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[164])))
	ad = Fn12033(m, b+188, b+192, a7, a8, a9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[165]))) = ad
	if ad == 0 {
		goto a
	}
	F = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[162])))
	bd = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[168])))
	be = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[169])))
	ae = Fn12033(m, b+184, b+192, bc, bd, be, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[170]))) = ae
	if ae == 0 {
		goto a
	}
	G = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[162])))
	bi = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[172])))
	bj = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[173])))
	af = Fn12033(m, b+180, b+192, bh, bi, bj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[174]))) = af
	if af == 0 {
		goto a
	}
	s = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[162])))
	bo = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[178])))
	bp = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[179])))
	ag = Fn12033(m, b+176, b+192, bn, bo, bp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[180]))) = ag
	if ag == 0 {
		goto a
	}
	k = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[162])))
	bv = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[185])))
	bw = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[186])))
	ah = Fn12033(m, b+172, b+192, bu, bv, bw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[187]))) = ah
	if ah == 0 {
		goto a
	}
	H = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[162])))
	bA = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[189])))
	bB = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[190])))
	ai = Fn12033(m, b+168, b+192, bz, bA, bB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[191]))) = ai
	if ai == 0 {
		goto a
	}
	h = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[162])))
	bI = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[194])))
	bJ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[195])))
	aj = Fn12033(m, b+164, b+192, bH, bI, bJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[196]))) = aj
	if aj == 0 {
		goto a
	}
	i = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bM
	ak = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ak
	bN = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[162])))
	bP = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[201])))
	bQ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[202])))
	al = Fn12033(m, b+160, b+192, bO, bP, bQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[203]))) = al
	if al == 0 {
		goto a
	}
	t = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[162])))
	bV = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[205])))
	bW = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[206])))
	am = Fn12033(m, b+156, b+192, bU, bV, bW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[207]))) = am
	if am == 0 {
		goto a
	}
	I = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[162])))
	b0 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[209])))
	b1 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[210])))
	an = Fn12033(m, b+152, b+192, bZ, b0, b1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[211]))) = an
	if an == 0 {
		goto a
	}
	j = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b5
	fD = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[214])))
	*(*int64)(unsafe.Add(a, uint32(b)+204)) = base.I64_rotl(fD, int64(32))
	b6 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[162])))
	b7 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[215])))
	b8 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[216])))
	ao = Fn12033(m, b+148, b+192, b6, b7, b8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[217]))) = ao
	if ao == 0 {
		goto a
	}
	u = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[162])))
	cd = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[219])))
	ce = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[220])))
	ap = Fn12033(m, b+144, b+192, cc, cd, ce, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[221]))) = ap
	if ap == 0 {
		goto a
	}
	v = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[162])))
	cj = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[225])))
	ck = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[226])))
	aq = Fn12033(m, b+140, b+192, ci, cj, ck, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[227]))) = aq
	if aq == 0 {
		goto a
	}
	l = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[162])))
	cq = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[230])))
	cr = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[231])))
	ar = Fn12033(m, b+136, b+192, cp, cq, cr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[232]))) = ar
	if ar == 0 {
		goto a
	}
	J = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[162])))
	cv = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[205])))
	cw = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[234])))
	as = Fn12033(m, b+132, b+192, cu, cv, cw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[235]))) = as
	if as == 0 {
		goto a
	}
	K = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[162])))
	cA = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[237])))
	cB = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[238])))
	at = Fn12033(m, b+128, b+192, cz, cA, cB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[239]))) = at
	if at == 0 {
		goto a
	}
	L = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[162])))
	cF = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[209])))
	cG = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[234])))
	au = Fn12033(m, b+124, b+192, cE, cF, cG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[241]))) = au
	if au == 0 {
		goto a
	}
	N = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[162])))
	cK = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[243])))
	cL = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[244])))
	av = Fn12033(m, b+120, b+192, cJ, cK, cL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[245]))) = av
	if av == 0 {
		goto a
	}
	e = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[162])))
	cU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[251])))
	cV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[252])))
	aw = Fn12033(m, b+116, b+192, cT, cU, cV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[253]))) = aw
	if aw == 0 {
		goto a
	}
	n = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[162])))
	c1 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[185])))
	c2 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[257])))
	ax = Fn12033(m, b+112, b+192, c0, c1, c2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[258]))) = ax
	if ax == 0 {
		goto a
	}
	w = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[162])))
	c7 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[261])))
	c8 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[262])))
	ay = Fn12033(m, b+108, b+192, c6, c7, c8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[263]))) = ay
	if ay == 0 {
		goto a
	}
	O = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = da
	db = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[162])))
	dc = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[265])))
	dd = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[266])))
	az = Fn12033(m, b+104, b+192, db, dc, dd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[267]))) = az
	if az == 0 {
		goto a
	}
	d = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = de
	df = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[162])))
	dn = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[272])))
	do = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[273])))
	dp = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dp
	aA = Fn12033(m, b+100, b+192, dm, dn, do, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[275]))) = aA
	if aA == 0 {
		goto a
	}
	P = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[162])))
	dt = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[277])))
	du = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[278])))
	aB = Fn12033(m, b+96, b+192, ds, dt, du, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[279]))) = aB
	if aB == 0 {
		goto a
	}
	Q = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[162])))
	dy = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[212])))
	dz = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[281])))
	aC = Fn12033(m, b+92, b+192, dx, dy, dz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[282]))) = aC
	if aC == 0 {
		goto a
	}
	R = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[162])))
	dD = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[284])))
	dE = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[281])))
	aD = Fn12033(m, b+88, b+192, dC, dD, dE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[285]))) = aD
	if aD == 0 {
		goto a
	}
	S = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[162])))
	dI = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[287])))
	dJ = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[281])))
	aE = Fn12033(m, b+84, b+192, dH, dI, dJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[288]))) = aE
	if aE == 0 {
		goto a
	}
	T = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[162])))
	dN = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[290])))
	dO = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[281])))
	aF = Fn12033(m, b+80, b+192, dM, dN, dO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[291]))) = aF
	if aF == 0 {
		goto a
	}
	U = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[162])))
	dS = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[293])))
	dT = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[294])))
	aG = Fn12033(m, b+76, b+192, dR, dS, dT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[295]))) = aG
	if aG == 0 {
		goto a
	}
	f = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[162])))
	d1 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[298])))
	d2 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[299])))
	aH = Fn12033(m, b+72, b+192, d0, d1, d2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[300]))) = aH
	if aH == 0 {
		goto a
	}
	x = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[162])))
	d7 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[302])))
	d8 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[303])))
	aI = Fn12033(m, b+68, b+192, d6, d7, d8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[304]))) = aI
	if aI == 0 {
		goto a
	}
	y = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[162])))
	ed = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[306])))
	ee = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[307])))
	aJ = Fn12033(m, b+64, b+192, ec, ed, ee, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[308]))) = aJ
	if aJ == 0 {
		goto a
	}
	z = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[162])))
	ej = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[310])))
	ek = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[311])))
	aK = Fn12033(m, b+60, b+192, ei, ej, ek, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[312]))) = aK
	if aK == 0 {
		goto a
	}
	V = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = el
	em = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = em
	en = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[162])))
	eo = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[314])))
	ep = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[315])))
	aL = Fn12033(m, b+56, b+192, en, eo, ep, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[316]))) = aL
	if aL == 0 {
		goto a
	}
	W = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = er
	es = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[162])))
	et = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[318])))
	eu = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[319])))
	aM = Fn12033(m, b+52, b+192, es, et, eu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[320]))) = aM
	if aM == 0 {
		goto a
	}
	X = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[162])))
	ey = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[322])))
	ez = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[323])))
	aN = Fn12033(m, b+48, b+192, ex, ey, ez, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[324]))) = aN
	if aN == 0 {
		goto a
	}
	A = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[162])))
	eE = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[327])))
	eF = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[328])))
	aO = Fn12033(m, b+44, b+192, eD, eE, eF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[329]))) = aO
	if aO == 0 {
		goto a
	}
	B = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[162])))
	eK = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[332])))
	eL = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[333])))
	aP = Fn12033(m, b+40, b+192, eJ, eK, eL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[334]))) = aP
	if aP == 0 {
		goto a
	}
	o = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[336])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[162])))
	eR = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[337])))
	eS = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[338])))
	aQ = Fn12033(m, b+36, b+192, eQ, eR, eS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[339]))) = aQ
	if aQ == 0 {
		goto a
	}
	g = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[341])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[344])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[162])))
	e0 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[345])))
	e1 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[346])))
	aR = Fn12033(m, b+32, b+192, eZ, e0, e1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[347]))) = aR
	if aR == 0 {
		goto a
	}
	C = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[162])))
	e6 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[349])))
	e7 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[350])))
	aS = Fn12033(m, b+28, b+192, e5, e6, e7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[351]))) = aS
	if aS == 0 {
		goto a
	}
	p = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[352])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[353])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[162])))
	fd = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[354])))
	fe = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[355])))
	aT = Fn12033(m, b+24, b+192, fc, fd, fe, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[356]))) = aT
	if aT == 0 {
		goto a
	}
	D = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[357])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[162])))
	fj = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[358])))
	fk = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[359])))
	aU = Fn12033(m, b+20, b+192, fi, fj, fk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[360]))) = aU
	if aU == 0 {
		goto a
	}
	Y = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[162])))
	fo = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[362])))
	fp = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[363])))
	aV = Fn12033(m, b+16, b+192, fn, fo, fp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[364]))) = aV
	if aV == 0 {
		goto a
	}
	q = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fq
	fr = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[365])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[366])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[162])))
	fv = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[367])))
	fw = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[368])))
	aW = Fn12033(m, b+12, b+192, fu, fv, fw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[369]))) = aW
	if aW == 0 {
		goto a
	}
	E = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[371])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fz
	fA = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[162])))
	fB = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[372])))
	fC = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[373])))
	aX = Fn12033(m, b+8, b+192, fA, fB, fC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[374]))) = aX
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
