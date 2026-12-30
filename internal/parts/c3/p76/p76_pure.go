//go:build !arm64 && !amd64

package p76

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p75"
	"unsafe"
)

func Fn1290(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = am + 62772
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = am + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = am + 20997
	d0 = m.G15
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = m.Env.PyErr_Format(m, d1, am+99579, b)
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
	Fn942(m, dV+62736, 1044, dV+1742)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aG + 62772
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aG + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aG + 20997
	ga = m.G15
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	gc = m.Env.PyErr_Format(m, gb, aG+99579, b+32)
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
	Fn894(m, u)
	a = m.M
	Fn894(m, w)
	a = m.M
	Fn894(m, v)
	a = m.M
	Fn894(m, x)
	a = m.M
	dI = m.G1
	Fn942(m, dI+62736, y, dI+1742)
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
	d4 = Fn1153(m, l3, bt, b+64, b+56, l2, al, d3+62772)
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
	dZ = Fn1153(m, l3, bt, b+64, b+56, l2, al, dY+62772)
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
	ej = m.G18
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
	bJ = Fn945(m, aR)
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
	s = Fn929(m, fY)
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
	cB = Fn1173(m, o, D)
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
	cg = Fn1173(m, l, C)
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
	eE = m.G12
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
	eI = m.G34
	if bY != eI {
		goto J
	}
	eJ = Fn1256(m, g, d)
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
	eR = m.G18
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
	ca = Fn945(m, a0)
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
	fi = m.G18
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
	cu = Fn945(m, a2)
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
	fD = m.G12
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
	fH = m.G34
	if cK != fH {
		goto N
	}
	fI = Fn1256(m, h, e)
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
	f8 = m.G23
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
	Fn894(m, aw)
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
	Fn983(m, ac, dz, dz)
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
func Fn2558(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bC, b, i, bD, ak, r, A, B, al, C, bE, bF, am, s, an, D int32
	var ao, bG, ap, bH, aq, E, ar, bI, as, bJ, at, F, au, bK, av, bL int32
	var aw, G, ax, bM, ay, bN, az, H, aA, bO, aB, bP, aC, I, aD, bQ int32
	var aE, bR, aF, J, aG, bS, aH, bT, aI, K, aJ, bU, aK, bV, aL, L int32
	var bW, t, bX, bY, bZ, N, aM, u, aN, b0, j, b1, aO, aP, b2, aQ int32
	var b3, b4, aR, O, b5, b6, aS, v, b7, b8, b9, w, P, x, aT, aU int32
	var aV, aW, ca, cb, Q, cc, cd, aX, ce, cf, R, cg, ch, aY, ci, cj int32
	var S, ck, cl, aZ, cm, cn, T, co, cp, d, k, U, V, W, X, Y int32
	var Z, aa, ab, a0, cq, cr, ac, cs, n, a1, a2, ct, cu, cv, a3, e int32
	var cw, cx, ad, ae, a4, a5, a6, a7, c, g, a8, a9, ba, cy, h, bb int32
	var f, bc, bd, be, bf, bg, bh, bi, cz, af, cA, o, bj, bk, bl, cB int32
	var cC, cD, ag, cE, ah, p, bm, cF, cG, cH, bn, bo, bp, bq, br, bs int32
	var bt, bu, cI, bv, bw, y, ai, bx, l, aj, z, by, bz, bA, bB int32
	var q, cJ, cK, cL, cM, cN int64
	_, _ = bZ, b9
	bC = m.G0
	b = bC - 160
	m.G0 = b
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	i = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bD
	cJ = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cN
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto k
	}
	r = 0
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < r {
		w = r
		goto c
	}
	if A == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 66721
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 100125
	b7 = m.G15
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_Format(m, b8, v+99579, b)
	a = m.M
	w = 0
c:
	P = w
A:
	x = *(*int32)(unsafe.Add(a, uint32(b+64+P)))
	if x == 0 {
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aT {
		goto d
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aU
	if aU != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
d:
	aV = P + 4
	if aV != 40 {
		P = aV
		goto A
	}
	aW = m.G1
	Fn2362(m, aW+66695, 3050, aW+2486)
	a = m.M
	bB = 0
B:
	m.G0 = b + 160
	return bB
e:
	a0 = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cr = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[20])))
	ac = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[21])))
	cs = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, cr, ac, cs)
	a = m.M
	if n == 0 {
		goto C
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a1 {
		e = n
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = a1 + 1
	e = n
m:
	cw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cx = m.G23
	if cw == cx {
		goto D
	}
	c = 0
	g = e
	a8 = b + 112 | 4
	a9 = -2147483648
E:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cq
	ba = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cy
	h = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[23])))
	if h == 0 {
		goto F
	}
	bb = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bb {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bb + 1
G:
	f = m.Env.PyObject_Vectorcall(m, g, a8, a9, h)
	a = m.M
	if c == 0 {
		goto f
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bc {
		goto f
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bd
	if bd != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
f:
	be = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < be {
		goto n
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bf
	if bf != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	bg = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bg {
		goto o
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bh
	if bh != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	if f == 0 {
		goto b
	}
	bi = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[20])))
	af = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[24])))
	cA = *(*int32)(unsafe.Add(a, uint32(af)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, cz, af, cA)
	a = m.M
	if o == 0 {
		goto H
	}
	bj = *(*int32)(unsafe.Add(a, uint32(o)))
	if bj < 1073741824 {
		goto I
	}
	if k != o {
		goto g
	}
h:
	bv = *(*int32)(unsafe.Add(a, uint32(f)))
	if bv <= 1073741823 {
		goto J
	}
	l = f
a:
	aj = 0
K:
	z = *(*int32)(unsafe.Add(a, uint32(b+64+aj)))
	if z == 0 {
		goto i
	}
	by = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < by {
		goto i
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bz
	if bz != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
i:
	bA = aj + 4
	if bA != 40 {
		aj = bA
		goto K
	}
	bB = l
	goto B
p:
	cc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cc
	if 1073741823 < Q {
		goto L
	}
	cd = m.G5
	aX = Q + 1
	*(*int32)(unsafe.Add(a, uint32(cd))) = aX
	R = aX
M:
	cg = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cg
	if 1073741823 < R {
		goto N
	}
	ch = m.G5
	aY = R + 1
	*(*int32)(unsafe.Add(a, uint32(ch))) = aY
	S = aY
O:
	ck = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ck
	if 1073741823 < S {
		goto P
	}
	cl = m.G5
	aZ = S + 1
	*(*int32)(unsafe.Add(a, uint32(cl))) = aZ
	T = aZ
Q:
	co = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = co
	if 1073741823 < T {
		goto R
	}
	cp = m.G5
	*(*int32)(unsafe.Add(a, uint32(cp))) = T + 1
R:
	d = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	k = u
	U = d
	V = d
	W = d
	X = d
	Y = d
	Z = d
	aa = d
	ab = d
	goto e
q:
	ca = m.G5
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	Q = cb
	goto p
k:
	if l2 != 1 {
		goto z
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	aM = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aM {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aM + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	u = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aN {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aN + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	b0 = m.G5
	j = *(*int32)(unsafe.Add(a, uint32(b0)))
	if j < 1073741824 {
		goto U
	}
	b1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b1
V:
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aP
	b2 = *(*int32)(unsafe.Add(a, uint32(aP)))
	O = b2
W:
	b5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b5
	if 1073741823 < O {
		goto q
	}
	b6 = m.G5
	aS = O + 1
	*(*int32)(unsafe.Add(a, uint32(b6))) = aS
	Q = aS
	goto p
l:
	C = 0
	bE = m.G1
	bF = Fn2467(m, l3, l1+l2<<2, b+112, C, b+64, l2, A, bE+66721, C)
	a = m.M
	if bF < C {
		w = r
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if am != 0 {
		D = am
		goto X
	}
	s = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < an {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = an + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	D = s
X:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ao != 0 {
		E = ao
		goto Z
	}
	bG = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < ap {
		goto aa
	}
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(bH))) = ap + 1
aa:
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aq
	E = aq
Z:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ar != 0 {
		F = ar
		goto ab
	}
	bI = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < as {
		goto ac
	}
	bJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bJ))) = as + 1
ac:
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = at
	F = at
ab:
	au = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if au != 0 {
		G = au
		goto ad
	}
	bK = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < av {
		goto ae
	}
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(bL))) = av + 1
ae:
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aw
	G = aw
ad:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ax != 0 {
		H = ax
		goto af
	}
	bM = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < ay {
		goto ag
	}
	bN = m.G5
	*(*int32)(unsafe.Add(a, uint32(bN))) = ay + 1
ag:
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = az
	H = az
af:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aA != 0 {
		I = aA
		goto ah
	}
	bO = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < aB {
		goto ai
	}
	bP = m.G5
	*(*int32)(unsafe.Add(a, uint32(bP))) = aB + 1
ai:
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aC
	I = aC
ah:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aD != 0 {
		J = aD
		goto aj
	}
	bQ = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < aE {
		goto ak
	}
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(bR))) = aE + 1
ak:
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aF
	J = aF
aj:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aG != 0 {
		K = aG
		goto al
	}
	bS = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < aH {
		goto am
	}
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(bT))) = aH + 1
am:
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aI
	K = aI
al:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aJ != 0 {
		L = aJ
		goto an
	}
	bU = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < aK {
		goto ao
	}
	bV = m.G5
	*(*int32)(unsafe.Add(a, uint32(bV))) = aK + 1
ao:
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aL
	L = aL
an:
	if l2 != 0 {
		k = D
		U = L
		V = E
		W = F
		X = G
		Y = H
		Z = I
		aa = J
		ab = K
		goto e
	}
	bW = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bW != 0 {
		k = D
		U = L
		V = E
		W = F
		X = G
		Y = H
		Z = I
		aa = J
		ab = K
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 66721
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 100125
	bX = m.G15
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, t+99579, b+32)
	a = m.M
	w = r
	goto c
y:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < al {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = al + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	goto l
aq:
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aQ))) = j + 2
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aQ
	if j < 1073741822 {
		goto ar
	}
	b3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b3
	goto q
U:
	aO = m.G5
	*(*int32)(unsafe.Add(a, uint32(aO))) = j + 1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aO
	if j != 1073741823 {
		goto aq
	}
	goto V
ar:
	b4 = m.G5
	aR = j + 3
	*(*int32)(unsafe.Add(a, uint32(b4))) = aR
	O = aR
	goto W
L:
	ce = m.G5
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	R = cf
	goto M
N:
	ci = m.G5
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	S = cj
	goto O
P:
	cm = m.G5
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	T = cn
	goto Q
r:
	if 1073741823 < ai {
		l = y
		goto a
	}
	bx = ai + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bx
	if bx != 0 {
		l = y
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	l = y
	goto a
s:
	bu = m.G1
	Fn2362(m, bu+66695, bt, bu+2486)
	a = m.M
	cI = *(*int32)(unsafe.Add(a, uint32(f)))
	y = 0
	ai = cI
	goto r
t:
	bt = 3101
	goto s
u:
	bs = m.G1
	Fn2362(m, bs+66695, 3089, bs+2486)
	a = m.M
	l = 0
	goto a
C:
	a2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a2 == 0 {
		goto as
	}
	ct = m.G18
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = m.Env.PyErr_GivenExceptionMatches(m, a2, cu)
	a = m.M
	if cv == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
as:
	a3 = Fn2378(m, ac)
	a = m.M
	if a3 == 0 {
		goto u
	}
	e = a3
	goto m
D:
	ad = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < a4 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = a4 + 1
at:
	a5 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < a5 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = a5 + 1
au:
	a6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a6 {
		goto v
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a7
	if a7 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	c = ae
	g = ad
	a8 = b + 112
	a9 = 1
	goto E
b:
	br = m.G1
	Fn2362(m, br+66695, 3089, br+2486)
	a = m.M
	l = 0
	goto a
F:
	if c == 0 {
		goto j
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bn {
		goto j
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bo
	if bo != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	bp = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bp {
		goto b
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bq
	if bq != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
g:
	cF = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[22])))
	cH = m.Env.PyObject_SetItem(m, f, cG, k)
	a = m.M
	if 0 <= cH {
		goto h
	}
	bt = 3102
	goto s
w:
	if 1073741823 < ah {
		goto x
	}
	bm = ah + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bm
	if bm != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	if k == p {
		goto h
	}
	goto g
H:
	bl = m.Env.PyErr_Occurred(m)
	a = m.M
	if bl == 0 {
		goto av
	}
	cB = m.G18
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_GivenExceptionMatches(m, bl, cC)
	a = m.M
	if cD == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
av:
	ag = Fn2378(m, af)
	a = m.M
	if ag == 0 {
		goto t
	}
	cE = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = cE
	p = ag
	goto w
I:
	bk = bj + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = bk
	ah = bk
	p = o
	goto w
x:
	if k == p {
		goto h
	}
	goto g
J:
	bw = bv + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bw
	y = f
	ai = bw
	goto r
}
func Fn3684(m *base.Module, l0 int32) int32 {
	a := m.M
	var cY, d, cZ, aH, c0, c1, c2, aI, aJ, P, ae, aK, aL, aM, aN, aO int32
	var aP, af, c3, c4, c5, c6, ag, aQ, ah, aR, c7, aS, ai, c8, aT, c9 int32
	var aU, aV, aW, aX, aY, aZ, a0, aj, h, E, a1, a2, ak, da, db, w int32
	var Q, q, dc, dd, a3, a4, de, a5, a6, al, F, df, dg, am, R, an int32
	var ao, S, T, ap, U, aq, ar, dh, di, a7, a8, V, dj, W, a9, ba int32
	var dk, bb, bc, X, dl, G, bd, dm, be, dn, bf, do, bg, dp, bh, bi int32
	var bj, as, at, dq, dr, ds, bk, Y, dt, bl, du, bm, dv, bn, H, bo int32
	var bp, bq, br, dw, dx, bs, dy, dz, dA, dB, au, dC, dD, dE, dF, av int32
	var dG, dH, bt, dI, dJ, j, aw, dK, bu, bv, dL, dM, x, dN, dO, dP int32
	var dQ, y, z, bw, bx, dR, dS, dT, by, bz, Z, dU, dV, A, bA, dW int32
	var dX, dY, bB, bC, bD, dZ, d0, r, bE, d1, bF, B, d2, d3, d4, bG int32
	var bH, bI, bJ, bK, d5, d6, s, bL, d7, bM, C, d8, d9, ea, bN, bO int32
	var bP, bQ, bR, eb, ec, I, D, bS, bT, ax, bU, ed, ee, ef, bV, bW int32
	var eg, eh, k, ei, bX, ej, bY, ek, el, t, bZ, b0, b1, em, en, eo int32
	var b2, b3, ep, eq, l, er, b4, es, b5, et, eu, u, b6, b7, b8, b9 int32
	var ev, ew, ex, ca, cb, J, ey, ez, eA, eB, v, eC, cc, cd, eD, eE int32
	var eF, ce, cf, ay, eG, eH, eI, eJ, K, eK, eL, eM, eN, n, eO, eP int32
	var az, cg, ch, ci, eQ, eR, eS, cj, ck, L, eT, eU, eV, eW, o, eX int32
	var eY, aA, cl, cm, cn, eZ, e0, e1, co, cp, N, e2, e3, e4, e5, p int32
	var e6, e7, aB, cq, cr, cs, e8, e9, fa, ct, cu, i, cv, aa, cw, fb int32
	var fc, fd, cx, cy, fe, ff, fg, cz, cA, fh, fi, fj, cB, cC, fk, fl int32
	var fm, cD, cE, ab, ac, cF, cG, O, e, g, f, cH, cI, cJ, cK, cL int32
	var aC, cM, cN, fn, fo, fp, aD, aE, cO, cP, cQ, cR, cS, b, c, fq int32
	var cT, fr, fs, aF, cU, ad, ft, cV, cW, fu, fv, fw, fx, fy, fz, cX int32
	var aG int32
	var fA, fB int64
	_, _, _, _, _ = c7, eC, eO, eX, e6
	cY = m.G0
	d = cY - 256
	m.G0 = d
	cZ = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[25])))
	if aH == 0 {
		goto E
	}
	if aH != l0 {
		goto F
	}
	aG = 0
g:
	m.G0 = d + 256
	return aG
E:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aI {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aI + 1
G:
	aJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[25]))) = l0
	P = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[26]))) = P
	ae = 0
	if P != 0 {
		goto H
	}
	b = ae
	c = 1
a:
	fq = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[25])))
	if cT == 0 {
		goto I
	}
	fr = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[26])))
	if b^1|base.B2i32(fs == 0) != 0 {
		ad = cT
		goto J
	}
	aF = m.G1
	Fn3694(m, aF+13390, c, aF+993)
	a = m.M
	cU = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[25])))
	if cU == 0 {
		goto c
	}
	ad = cU
J:
	ft = m.G1
	*(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[25]))) = 0
	cV = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cV {
		goto c
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cW
	if cW != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
c:
	fy = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[25])))
	if fz != 0 {
		goto K
	}
	cX = -1
L:
	aG = cX
	goto g
F:
	c0 = m.G1
	c1 = m.G6
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	m.Env.PyErr_SetString(m, c2, c0+94878)
	a = m.M
	aG = -1
	goto g
H:
	aK = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aK {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aK + 1
M:
	aL = m.G1
	aM = m.Env.PyImport_AddModuleRef(m, aL+15224)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[27]))) = aM
	if aM == 0 {
		b = ae
		c = 1
		goto a
	}
	aN = m.G1
	aO = m.Env.PyImport_AddModuleRef(m, aN+54893)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[28]))) = aO
	if aO == 0 {
		b = ae
		c = 1
		goto a
	}
	aP = 0
	af = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[25])))
	c4 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[27])))
	c5 = m.Env.PyObject_SetAttrString(m, c3, af+80526, c4)
	a = m.M
	if !(aP <= c5) {
		b = aP
		c = 1
		goto a
	}
	c6 = m.G7
	ag = *(*int32)(unsafe.Add(a, uint32(c6)))
	if ag&-65536 == 51314688 {
		goto N
	}
	aQ = 16
	*(*int32)(unsafe.Add(a, uint32(d+32))) = int32(uint32(ag) >> 24)
	*(*int32)(unsafe.Add(a, uint32(d+36))) = int32(uint32(ag)>>(uint(aQ)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 64424509443
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ah + 13395
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ah + 43845
	aR = d + 48
	c7 = m.Env.PyOS_snprintf(m, aR, int32(200), ah+65154, d+aQ)
	a = m.M
	aS = 1
	ai = 0
	c8 = m.Env.PyErr_WarnEx(m, ai, aR, aS)
	a = m.M
	if c8 < ai {
		b = ai
		c = aS
		goto a
	}
N:
	aT = 0
	c9 = m.G1
	aU = m.Env.PyTuple_New(m, aT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[29]))) = aU
	if aU == 0 {
		b = aT
		c = 1
		goto a
	}
	aV = 0
	aW = m.G1
	aX = m.Env.PyBytes_FromStringAndSize(m, aW+100125, aV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[30]))) = aX
	if aX == 0 {
		b = aV
		c = 1
		goto a
	}
	aY = 0
	aZ = m.G1
	a0 = m.Env.PyUnicode_FromStringAndSize(m, aZ+100125, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[31]))) = a0
	if a0 == 0 {
		b = aY
		c = 1
		goto a
	}
	aj = 0
	h = m.Env.PyBytes_FromStringAndSize(m, aj, int32(1402))
	a = m.M
	if h == aj {
		b = aj
		c = 1
		goto a
	}
	E = h + 16
	a1 = 0
	a2 = a1
	ak = a1
O:
	da = m.G1
	db = int32(*(*uint8)(unsafe.Add(a, uint32(da+334272+ak))))
	w = a2
	Q = db | 65280
	q = ak + 1
P:
	if Q&1 == 0 {
		goto Q
	}
	dc = m.G1
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(dc+334272+q))))
	*(*uint8)(unsafe.Add(a, uint32(E+w))) = uint8(dd)
	a3 = 1
	S = w + a3
	T = q + a3
R:
	if 1402 <= uint32(S) {
		goto S
	}
	if Q&512 == 0 {
		a2 = S
		ak = T
		goto O
	}
	w = S
	Q = int32(uint32(Q) >> 1)
	q = T
	goto P
S:
	if T != 938 {
		goto T
	}
	ap = 0
	U = ap
	aq = ap
	ar = ap
U:
	dh = m.G1
	di = int32(*(*uint16)(unsafe.Add(a, uint32(dh+334064+U))))
	a7 = di & 511
	a8 = 0
	V = m.Env.PyUnicode_DecodeUTF8(m, E+aq, a7, a8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = V
	if V == a8 {
		W = V
		goto h
	}
	if uint32(ar) < 10 {
		W = V
		goto h
	}
	m.Env.PyUnicode_InternInPlace(m, d+48)
	a = m.M
	dj = *(*int32)(unsafe.Add(a, uint32(d)+48))
	W = dj
h:
	if W != 0 {
		goto V
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a9 {
		goto i
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ba
	if ba != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	cS = 1
W:
	b = 0
	c = cS
	goto a
Q:
	a4 = q + 2
	de = m.G1
	a5 = de + 334272 + q
	a6 = int32(*(*int8)(unsafe.Add(a, uint32(a5))))
	al = a6 & 255
	F = int32(*(*uint8)(unsafe.Add(a, uint32(a5+1))))
	if a6 <= -1 {
		goto X
	}
	am = a4
	R = F
	an = al
j:
	ao = R + 3
	if ao == 0 {
		goto Y
	}
	base.MemoryCopy(m, E+w, E+(w-(an+R))+-3, ao)
Y:
	S = ao + w
	T = am
	goto R
X:
	if !(base.I32_extend8_s(F) < 0) {
		am = a4
		R = F & 31
		an = F<<2&384 + al
		goto j
	}
	df = m.G1
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(df+334272+q+2))))
	am = q + 3
	R = dg
	an = F<<7&16256 + al
	goto j
k:
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	b = cQ
	c = cR
	goto a
T:
	fn = m.G1
	fo = m.G6
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	m.Env.PyErr_SetString(m, fp, fn+64376)
	a = m.M
	aD = 1
	aE = 0
	cO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cO {
		b = aE
		c = aD
		goto a
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cP
	if cP != 0 {
		b = aE
		c = aD
		goto a
	}
	cQ = aE
	cR = aD
	goto k
Z:
	X = 1
	dl = m.G1
	G = E + bb
	bd = m.Env.PyBytes_FromStringAndSize(m, G, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[32]))) = bd
	if bd == 0 {
		goto e
	}
	dm = m.G1
	be = m.Env.PyBytes_FromStringAndSize(m, G+1, int32(32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[33]))) = be
	if be == 0 {
		goto e
	}
	dn = m.G1
	bf = m.Env.PyBytes_FromStringAndSize(m, G+33, int32(19))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[34]))) = bf
	if bf == 0 {
		goto e
	}
	do = m.G1
	bg = m.Env.PyBytes_FromStringAndSize(m, G+52, int32(32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[35]))) = bg
	if bg == 0 {
		goto e
	}
	dp = m.G1
	bh = m.Env.PyBytes_FromStringAndSize(m, G+84, int32(40))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[36]))) = bh
	if bh == 0 {
		goto e
	}
	bi = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bi {
		goto l
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bj
	if bj != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	as = 104
aa:
	at = 1
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq+868996+as)))
	ds = m.Env.PyObject_Hash(m, dr)
	a = m.M
	if ds == -1 {
		cS = at
		goto W
	}
	bk = as + 4
	if bk != 328 {
		as = bk
		goto aa
	}
	Y = 0
	dt = m.G1
	bl = m.Env.PyLong_FromLong(m, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[37]))) = bl
	if bl == Y {
		b = Y
		c = at
		goto a
	}
	du = m.G1
	bm = m.Env.PyLong_FromLong(m, int32(32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[38]))) = bm
	if bm == 0 {
		b = Y
		c = at
		goto a
	}
	dv = m.G8
	*(*int32)(unsafe.Add(a, uint32(d))) = dv
	bn = 1
	H = m.Env.PyTuple_Pack(m, bn, d)
	a = m.M
	if H == 0 {
		goto ab
	}
	bo = m.G1
	bp = Fn3685(m, 0, bo+705664, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[39]))) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bq {
		bs = bp
		goto ac
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = br
	if br != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ad:
	dw = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[39])))
	bs = dx
ac:
	if bs != 0 {
		goto m
	}
ab:
	dy = m.Env.PyErr_Occurred(m)
	a = m.M
	if dy == 0 {
		goto m
	}
	b = bn
	c = 1
	goto a
V:
	dk = m.G1
	*(*int32)(unsafe.Add(a, uint32(dk+868996+U+104))) = W
	bb = aq + a7
	bc = ar + 1
	if bc != 51 {
		U = U + 4
		aq = bb
		ar = bc
		goto U
	}
	goto Z
e:
	aC = 0
	cM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cM {
		b = aC
		c = X
		goto a
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cN
	if cN == 0 {
		cQ = aC
		cR = X
		goto k
	}
	b = aC
	c = X
	goto a
m:
	dz = m.Env.PyErr_Occurred(m)
	a = m.M
	if dz != 0 {
		goto d
	}
	dA = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[40])))
	if dB == 0 {
		goto ae
	}
	au = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[25])))
	dD = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[41])))
	dE = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[42])))
	dF = m.Env.PyObject_SetAttr(m, dC, dD, dE)
	a = m.M
	if dF < 0 {
		goto d
	}
ae:
	av = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if av == 0 {
		goto d
	}
	dG = m.G1
	dH = m.Env.PyDict_GetItemString(m, av, dG+13395)
	a = m.M
	if dH != 0 {
		goto af
	}
	bt = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[25])))
	dJ = m.Env.PyDict_SetItemString(m, av, bt+13395, dI)
	a = m.M
	if dJ < 0 {
		goto d
	}
af:
	j = m.G1
	aw = m.G11
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[43]))) = aw
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[44]))) = aw
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[45]))) = aw
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[46]))) = j + 869300
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[47]))) = j + 869248
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[48]))) = j + 869240
	dK = m.G5
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = dK
	bu = 1
	bv = m.Env.PyTuple_FromArray(m, d+48, bu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[49]))) = bv
	if bv != 0 {
		goto ag
	}
	b = bu
	c = 1
	goto a
d:
	cL = 1
	b = cL
	c = cL
	goto a
ag:
	dL = Fn3686(m)
	a = m.M
	if dL < 0 {
		goto d
	}
	dM = Fn3687(m)
	a = m.M
	if dM < 0 {
		goto d
	}
	x = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = dN
	fA = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(d)+52)) = fA
	dO = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = dP
	fB = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(d)+68)) = fB
	dQ = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = dQ
	y = 1
	z = Fn3688(m, d+48, 8)
	a = m.M
	if z == 0 {
		b = y
		c = 9
		goto a
	}
	bw = 0
	bx = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[26])))
	dS = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[56])))
	dT = m.Env.PyDict_SetItem(m, dR, dS, z)
	a = m.M
	if bw <= dT {
		goto ah
	}
	e = 9
	g = z
	f = bw
b:
	cH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cH {
		goto n
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cI
	if cI != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if f == 0 {
		b = y
		c = e
		goto a
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cJ {
		b = y
		c = e
		goto a
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cK
	if cK != 0 {
		b = y
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	b = y
	c = e
	goto a
ah:
	by = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < by {
		goto o
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bz
	if bz != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
o:
	Z = 0
	dU = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[57])))
	A = Fn3689(m, dV, Z, Z)
	a = m.M
	if A == 0 {
		b = y
		c = 15
		goto a
	}
	bA = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[26])))
	dX = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[57])))
	dY = m.Env.PyDict_SetItem(m, dW, dX, A)
	a = m.M
	if !(0 <= dY) {
		e = 15
		g = A
		f = Z
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bB {
		goto p
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bC
	if bC != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
p:
	bD = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[58])))
	r = Fn3689(m, d0, d+48, 1)
	a = m.M
	if r == 0 {
		b = 1
		c = 17
		goto a
	}
	bE = 17
	d1 = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[55])))
	B = Fn3690(m, r, bF)
	a = m.M
	if B == 0 {
		e = bE
		g = r
		f = Z
		goto b
	}
	d2 = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[26])))
	d4 = m.Env.PyDict_SetItem(m, d3, bF, B)
	a = m.M
	if !(0 <= d4) {
		e = bE
		g = r
		f = B
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bG {
		goto q
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bH
	if bH != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
q:
	bI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bI {
		goto r
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bJ
	if bJ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
r:
	bK = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[59])))
	s = Fn3689(m, d6, d+48, 1)
	a = m.M
	if s == 0 {
		b = 1
		c = 18
		goto a
	}
	bL = 18
	d7 = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[52])))
	C = Fn3690(m, s, bM)
	a = m.M
	if C == 0 {
		e = bL
		g = s
		f = 0
		goto b
	}
	d8 = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[26])))
	ea = m.Env.PyDict_SetItem(m, d9, bM, C)
	a = m.M
	if ea < 0 {
		e = bL
		g = s
		f = C
		goto b
	}
	bN = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bN {
		goto s
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bO
	if bO != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
s:
	bP = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bP {
		goto t
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bQ
	if bQ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
t:
	bR = 20
	eb = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[52])))
	I = Fn3691(m, ec)
	a = m.M
	if I == 0 {
		O = bR
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = 0
	D = Fn3692(m, I, d+52, -2147483648)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bS {
		goto u
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bT
	if bT != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
u:
	if D == 0 {
		O = bR
		goto f
	}
	ax = 0
	bU = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[26])))
	ee = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[60])))
	ef = m.Env.PyDict_SetItem(m, ed, ee, D)
	a = m.M
	if ax <= ef {
		goto ai
	}
	e = 20
	g = D
	f = ax
	goto b
f:
	b = 1
	c = O
	goto a
ai:
	bV = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bV {
		goto v
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bW
	if bW != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
v:
	eg = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[60])))
	k = Fn3691(m, eh)
	a = m.M
	if k == 0 {
		b = 1
		c = 22
		goto a
	}
	ei = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[61])))
	ej = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(ej)+72))
	if bY == 0 {
		goto aj
	}
	ek = m.T0[bY].(func(*base.Module, int32, int32) int32)(m, k, bX)
	a = m.M
	t = ek
ak:
	if t != 0 {
		goto al
	}
	e = 22
	g = k
	f = ax
	goto b
aj:
	el = m.Env.PyObject_GetAttr(m, k, bX)
	a = m.M
	t = el
	goto ak
al:
	bZ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bZ {
		goto w
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b0
	if b0 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
w:
	b1 = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[26])))
	en = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[62])))
	eo = m.Env.PyDict_SetItem(m, em, en, t)
	a = m.M
	if 0 <= eo {
		goto am
	}
	ab = 22
	ac = t
an:
	cF = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cF {
		O = ab
		goto f
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cG
	if cG != 0 {
		O = ab
		goto f
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	O = ab
	goto f
am:
	b2 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b2 {
		goto x
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b3
	if b3 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
x:
	ep = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[60])))
	l = Fn3691(m, eq)
	a = m.M
	if l == 0 {
		b = 1
		c = 23
		goto a
	}
	er = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[50])))
	es = *(*int32)(unsafe.Add(a, uint32(l)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(es)+72))
	if b5 == 0 {
		goto ao
	}
	et = m.T0[b5].(func(*base.Module, int32, int32) int32)(m, l, b4)
	a = m.M
	u = et
ap:
	if u != 0 {
		goto aq
	}
	ab = 23
	ac = l
	goto an
ao:
	eu = m.Env.PyObject_GetAttr(m, l, b4)
	a = m.M
	u = eu
	goto ap
aq:
	b6 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b6 {
		goto y
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b7
	if b7 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
y:
	b8 = 0
	b9 = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[26])))
	ew = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[50])))
	ex = m.Env.PyDict_SetItem(m, ev, ew, u)
	a = m.M
	if !(b8 <= ex) {
		e = 23
		g = u
		f = b8
		goto b
	}
	ca = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ca {
		goto z
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cb
	if cb != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
z:
	J = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[51])))
	ez = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[63])))
	eA = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[26])))
	eB = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[64])))
	v = Fn3693(m, J+705600, ey, ez, eA, eB)
	a = m.M
	if v == 0 {
		b = 1
		c = 25
		goto a
	}
	eC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, v)
	a = m.M
	cc = 0
	cd = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[26])))
	eE = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[51])))
	eF = m.Env.PyDict_SetItem(m, eD, eE, v)
	a = m.M
	if !(cc <= eF) {
		e = 25
		g = v
		f = cc
		goto b
	}
	ce = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ce {
		goto A
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cf
	if cf != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
A:
	ay = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[26])))
	eH = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[65])))
	eI = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[38])))
	eJ = m.Env.PyDict_SetItem(m, eG, eH, eI)
	a = m.M
	if !(0 <= eJ) {
		b = 1
		c = 31
		goto a
	}
	K = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[53])))
	eL = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[63])))
	eM = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[26])))
	eN = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[66])))
	n = Fn3693(m, K+705616, eK, eL, eM, eN)
	a = m.M
	if n == 0 {
		b = 1
		c = 33
		goto a
	}
	eO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, n)
	a = m.M
	eP = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(n)+64)) = az
	cg = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cg {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = cg + 1
ar:
	ch = 0
	ci = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[26])))
	eR = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[53])))
	eS = m.Env.PyDict_SetItem(m, eQ, eR, n)
	a = m.M
	if !(ch <= eS) {
		e = 33
		g = n
		f = ch
		goto b
	}
	cj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cj {
		goto B
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ck
	if ck != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
B:
	L = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[54])))
	eU = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[63])))
	eV = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[26])))
	eW = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[67])))
	o = Fn3693(m, L+705632, eT, eU, eV, eW)
	a = m.M
	if o == 0 {
		b = 1
		c = 47
		goto a
	}
	eX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, o)
	a = m.M
	eY = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(o)+64)) = aA
	cl = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cl {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = cl + 1
as:
	cm = 0
	cn = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[26])))
	e0 = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[54])))
	e1 = m.Env.PyDict_SetItem(m, eZ, e0, o)
	a = m.M
	if !(cm <= e1) {
		e = 47
		g = o
		f = cm
		goto b
	}
	co = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < co {
		goto C
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cp
	if cp != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
C:
	N = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[68])))
	e3 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[63])))
	e4 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[26])))
	e5 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[69])))
	p = Fn3693(m, N+705648, e2, e3, e4, e5)
	a = m.M
	if p == 0 {
		b = 1
		c = 60
		goto a
	}
	e6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, p)
	a = m.M
	e7 = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(p)+64)) = aB
	cq = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cq {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = cq + 1
at:
	cr = 0
	cs = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[26])))
	e9 = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[68])))
	fa = m.Env.PyDict_SetItem(m, e8, e9, p)
	a = m.M
	if !(cr <= fa) {
		e = 60
		g = p
		f = cr
		goto b
	}
	ct = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ct {
		goto D
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cu
	if cu != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
D:
	i = m.Env.PyDict_New(m)
	a = m.M
	if i == 0 {
		goto d
	}
	cv = 0
	aa = 1
	cw = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[70])))
	fc = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[71])))
	fd = m.Env.PyDict_SetItem(m, i, fb, fc)
	a = m.M
	if fd < cv {
		e = aa
		g = i
		f = cv
		goto b
	}
	cx = 0
	cy = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[72])))
	ff = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[73])))
	fg = m.Env.PyDict_SetItem(m, i, fe, ff)
	a = m.M
	if fg < cx {
		e = aa
		g = i
		f = cx
		goto b
	}
	cz = 0
	cA = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[74])))
	fi = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[75])))
	fj = m.Env.PyDict_SetItem(m, i, fh, fi)
	a = m.M
	if fj < cz {
		e = aa
		g = i
		f = cz
		goto b
	}
	cB = 0
	cC = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[26])))
	fl = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[76])))
	fm = m.Env.PyDict_SetItem(m, fk, fl, i)
	a = m.M
	if fm < cB {
		e = aa
		g = i
		f = cB
		goto b
	}
	cD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cD {
		goto c
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cE
	if cE != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto c
I:
	fu = m.Env.PyErr_Occurred(m)
	a = m.M
	if fu != 0 {
		goto c
	}
	fv = m.G1
	fw = m.G3
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	m.Env.PyErr_SetString(m, fx, fv+13390)
	a = m.M
	goto c
K:
	cX = 0
	goto L
}
func Fn4312(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	fM = *(*int64)(unsafe.Add(a, uint32(bP)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(bP)+uint32(_consts[78])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aA + 14828
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aA + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aA + 20997
	eH = m.G15
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = m.Env.PyErr_Format(m, eI, aA+99579, b+16)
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
	Fn4056(m, eD+14821, 1273, eD+2134)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aY + 14828
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aY + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aY + 20997
	fJ = m.G15
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fL = m.Env.PyErr_Format(m, fK, aY+99579, b+48)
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
	Fn4056(m, ee+14821, d2, ee+2134)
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
	eL = Fn4199(m, l3, bQ, b+80, b+104, l2, az, eK+14828, bY)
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
	eG = Fn4199(m, l3, bQ, b+80, b+104, l2, az, eF+14828, bU)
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
	eS = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[79])))
	bd = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[80])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = b7 + 15672
	eY = m.G4
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = m.Env.PyErr_Format(m, eZ, b7+99830, b)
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
	eU = m.G18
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
	be = Fn4080(m, bd)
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
	b9 = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[81])))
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
	e7 = Fn4301(m, q, ci, b+124, b+116, b+120, cj)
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
	j = Fn4259(m, B, aD, aD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = j
	if j == aD {
		aQ = c
		goto i
	}
	cr = *(*int32)(unsafe.Add(a, uint32(j)+4))
	e8 = m.G31
	if cr == e8 {
		goto aN
	}
	e9 = m.G32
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
	fd = m.G31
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
	e4 = m.G32
	if cf == e4 {
		goto U
	}
	e5 = m.G31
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
	fj = m.G31
	if bq == fj {
		goto aW
	}
	fk = m.G32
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
	fl = m.G31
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
	fG = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fG
	fH = m.G15
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	ae = Fn4081(m, fI, b+84, -2147483647, ad)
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
	Fn4110(m, ae, E, E, E)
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
	ff = m.G27
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	fh = Fn4100(m, cC, fg)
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
	fA = m.G27
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = Fn4100(m, dz, fB)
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
	bE = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[83])))
	dg = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < dg {
		p = bE
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = dg + 1
	ft = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[83])))
	p = fu
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	aJ = 1284
	fv = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[84])))
	i = Fn4060(m, fw)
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
	fq = m.G31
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
	bF = Fn4313(m, l, g)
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
	fy = m.G23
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
	D = Fn4081(m, ac, dr, dq, ds)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = D
	Fn4038(m, bH)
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
	Fn4110(m, D, bI, bI, bI)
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
func Fn5637(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	fV = *(*int64)(unsafe.Add(a, uint32(bR)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(bR)+uint32(_consts[86])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ad + 5063
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ad + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad + 20997
	eJ = m.G15
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = m.Env.PyErr_Format(m, eK, ad+99579, b+48)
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
	Fn5423(m, eF+5028, 379, eF+1681)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aI + 5063
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aI + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aI + 20997
	fS = m.G15
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = m.Env.PyErr_Format(m, fT, aI+99579, b+80)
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
	eT = m.G9
	F = *(*int32)(unsafe.Add(a, uint32(b)+132))
	e = *(*int32)(unsafe.Add(a, uint32(b)+128))
	j = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if eT == j {
		goto N
	}
	eU = m.G10
	if j == eU {
		goto N
	}
	eV = m.G5
	if j != eV {
		goto az
	}
N:
	eW = m.G9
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
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[87])))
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
	Fn5423(m, eq+5028, W, eq+1681)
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
	eN = Fn5541(m, l3, bS, b+112, aT, b+128, l2, ac, eM+5063, aT)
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
	eI = Fn5541(m, l3, bS, b+112, aP, b+128, l2, ac, eH+5063, aP)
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
	fO = Fn5550(m)
	a = m.M
	if fO != 0 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dQ
	dT = m.G1
	if z != 0 {
		goto aQ
	}
	dU = 20997
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dT + dU
	fP = m.G26
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	fR = m.Env.PyErr_Format(m, fQ, dT+42843, b+32)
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
	cc = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[88])))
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
	e4 = m.G31
	if ce == e4 {
		goto aX
	}
	e5 = m.G32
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
	e9 = m.G31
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
	fy = m.G32
	if de == fy {
		goto a3
	}
	fz = m.G31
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
	dF = Fn5627(m, i, F)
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
	fe = m.G31
	if cy == fe {
		goto ba
	}
	ff = m.G32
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
	fi = m.G31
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
	Fn5398(m, K)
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
	fb = m.G27
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	fd = Fn5458(m, cq, fc)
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
	fk = m.G27
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	fm = Fn5458(m, cI, fl)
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
	cP = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[88])))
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
	x = Fn5572(m, j, -1, 1)
	a = m.M
	if x == 0 {
		V = c
		W = 385
		goto g
	}
	fr = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[89])))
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
	fC = m.G26
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = m.Env.PyErr_Format(m, fD, fB+99663, b)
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
	dm = 20997
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dl + dm
	fF = m.G26
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	fH = m.Env.PyErr_Format(m, fG, dl+42843, b+16)
	a = m.M
	ar = bf
	goto i
bz:
	dm = 100125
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
	fK = Fn5547(m, fJ, 2)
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
	dU = 100125
	goto aR
}
func Fn6787(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn6660(m, l0)
	a = m.M
	goto o
a:
	f7 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if f7 == 0 {
		goto b
	}
	ep = m.G1
	Fn6791(m)
	a = m.M
	Fn6649(m, ep+89794, d, ep+1841)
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
	Fn6670(m, l0+16)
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
	eZ = m.G23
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
	D = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[91])))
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
	eT = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[92])))
	bo = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[93])))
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
	ev = m.G15
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	m.Env.PyErr_SetString(m, ew, eu+54604)
	a = m.M
	d = bO
	goto a
aw:
	bk = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bP = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	ex = m.G11
	ey = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[90])))
	if bP == ex {
		goto ax
	}
	ez = m.G33
	if bP != ez {
		goto ay
	}
ax:
	eA = Fn6789(m, bk, bQ)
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
	W = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[94])))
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
	eS = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[95])))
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
	b1 = Fn6790(m, l0, Y, b+28)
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
	eF = m.G34
	if bl == eF {
		goto m
	}
	eG = m.G12
	if bl != eG {
		goto aH
	}
	if f != W {
		goto m
	}
	X = 0
	goto n
aH:
	eH = m.G14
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
	eV = m.G18
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	eX = m.Env.PyErr_GivenExceptionMatches(m, ca, eW)
	a = m.M
	if eX != 0 {
		goto aI
	}
	d = 66
	goto a
J:
	cb = Fn6652(m, bo)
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
	cs = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[96])))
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
	cu = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[97])))
	e7 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(e7)+64))
	if cv == 0 {
		goto aO
	}
	br = 68
	e8 = m.G1
	e9 = m.Env.Py_EnterRecursiveCall(m, e8+10430)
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
	m.Env.PyErr_SetString(m, fd, fb+41256)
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
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[98])))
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
	fg = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[92])))
	bt = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[99])))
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
	dc = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[95])))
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
	f1 = m.G23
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
	ah = Fn6647(m, ag, dQ, dR)
	a = m.M
	Fn6621(m, bJ)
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
	dV = Fn6790(m, l0, ah, b+28)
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
	fm = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[100])))
	i = Fn6638(m, fm)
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
	fi = m.G18
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	fk = m.Env.PyErr_GivenExceptionMatches(m, cH, fj)
	a = m.M
	if fk != 0 {
		goto aZ
	}
	d = 69
	goto a
S:
	cI = Fn6652(m, bt)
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
	cJ = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[95])))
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
	cL = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[101])))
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
	cN = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[102])))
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
	fA = m.G23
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
	F = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[103])))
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
	Fn6621(m, aM)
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
	de = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[101])))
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
	dg = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[104])))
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
	di = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[105])))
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
	dl = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[102])))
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
	fX = m.G23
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
	H = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[106])))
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
func Fn8015(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	d3 = Fn7943(m, l3, l1+l2<<2, b+80, d, b+72, be, aD, d2+29401, 1)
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
	D = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[107])))
	if D != 0 {
		goto as
	}
z:
	ej = m.G0
	Q = ej - 16
	m.G0 = Q
	ek = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[109])))
	if bp != 0 {
		br = bp
		goto at
	}
	bq = 0
	el = m.G1
	em = Fn8001(m, el+901388)
	a = m.M
	if em < bq {
		bt = bq
		goto au
	}
	en = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[109])))
	br = eo
at:
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = d
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = bs
	ep = Fn7744(m, br, Q+12, -2147483647, bs)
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
	bv = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[110])))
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
	Fn7746(m, dM+29244, s, dM+2212)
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
	Fn7746(m, bo+29244, 365, bo+2212)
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
	aH = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[108])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ak + 29401
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ak + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ak + 20997
	d6 = m.G15
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = m.Env.PyErr_Format(m, d7, ak+99579, b+48)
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
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[111])))
	ei = m.T0[D].(func(*base.Module, int32, int32) int32)(m, d, eh)
	a = m.M
	f = ei
	goto c
aF:
	ed = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[111])))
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
	Fn7746(m, dI+29244, az, dI+2212)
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
	fu = Fn7977(m)
	a = m.M
	if fu != 0 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dp
	ds = m.G1
	if x != 0 {
		goto aL
	}
	dt = 20997
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ds + dt
	fv = m.G26
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	fx = m.Env.PyErr_Format(m, fw, ds+42843, b+32)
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
	fm = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[112])))
	aZ = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[113])))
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
	fs = m.G23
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
	ft = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ft
	z = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[115])))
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
	fk = m.G37
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	c1 = 0
	Fn7781(m, fl, c1, c1)
	a = m.M
	goto Q
av:
	cZ = m.G1
	Fn7746(m, cZ+29244, 366, cZ+2212)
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
	Fn7746(m, cY+29244, 366, cY+2212)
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
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[116])))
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
	cg = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[110])))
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
	bF = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[117])))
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
	bI = Fn7996(m, aG, v)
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
	eF = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[112])))
	aO = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[118])))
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
	eL = m.G23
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
	U = Fn7744(m, T, bW, bX, bY)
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
	Fn7781(m, U, V, V)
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
	eM = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[112])))
	aR = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[119])))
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
	b9 = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[120])))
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
	eH = m.G18
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = m.Env.PyErr_GivenExceptionMatches(m, bQ, eI)
	a = m.M
	if eJ == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
be:
	bR = Fn7753(m, aO)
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
	eO = m.G18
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
	b8 = Fn7753(m, aR)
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
	e0 = m.G23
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
	c = Fn7744(m, X, cn, co, cp)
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
	e1 = m.G32
	if cy == e1 {
		goto bn
	}
	e2 = m.G31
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
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[121])))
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
	e5 = m.G26
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = m.Env.PyErr_Format(m, e6, e4+99663, b)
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
	cH = 20997
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cG + cH
	e8 = m.G26
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	fa = m.Env.PyErr_Format(m, e9, cG+42843, b+16)
	a = m.M
	B = c
	C = cF
	goto e
bv:
	cH = 100125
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
	fd = Fn7976(m, fc, 2)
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
	fo = m.G18
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	fq = m.Env.PyErr_GivenExceptionMatches(m, c4, fp)
	a = m.M
	if fq == 0 {
		goto al
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bx:
	c5 = Fn7753(m, aZ)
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
	dt = 100125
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
func Fn8889(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dW = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dW
	fg = *(*int64)(unsafe.Add(a, uint32(bD)+uint32(_consts[123])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aD + 14527
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aD + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aD + 20997
	dZ = m.G15
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = m.Env.PyErr_Format(m, d0, aD+99579, b+80)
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
	Fn8768(m, dU+14517, 762, dU+2674)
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
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aV + 14527
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aV + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aV + 20997
	fd = m.G15
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = m.Env.PyErr_Format(m, fe, aV+99579, b+112)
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
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[124])))
	l = Fn8753(m, ea, a5, a5)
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
	Fn8768(m, dv+14517, x, dv+2674)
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
	d3 = Fn8824(m, l3, bE, b+144, b+136, l2, aC, d2+14527)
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
	dY = Fn8824(m, l3, bE, b+144, b+136, l2, aC, dX+14527)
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
	a8 = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[125])))
	b0 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < b0 {
		j = a8
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = b0 + 1
	ek = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[125])))
	j = el
aH:
	em = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[126])))
	b1 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < b1 {
		k = a9
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = b1 + 1
	en = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[126])))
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
	eq = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[127])))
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
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[127])))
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
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[128])))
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
	eb = m.G48
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ec
	a6 = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ee
	N = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[131])))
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
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[132])))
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
	ei = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[133])))
	e = Fn8753(m, ei, a7, a7)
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
	e9 = Fn8845(m)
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
	e6 = m.G15
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	e8 = m.Env.PyErr_Format(m, e7, e5+58385, b+16)
	a = m.M
	bj = 794
	goto z
Y:
	eZ = *(*int32)(unsafe.Add(a, uint32(cM)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = eZ
	e0 = m.G1
	e1 = m.G15
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	e3 = m.Env.PyErr_Format(m, e2, e0+58385, b)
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
	eD = m.G32
	if ck == eD {
		goto aY
	}
	eE = m.G31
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
	eT = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[135])))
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
	eH = m.G26
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = m.Env.PyErr_Format(m, eI, eG+99663, b+32)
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
	ct = 20997
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cs + ct
	eK = m.G26
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = m.Env.PyErr_Format(m, eL, cs+42843, b+48)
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
	ct = 100125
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
	eP = Fn8848(m, eO, 2)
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
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[136])))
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
	Q = Fn8888(m, T, U)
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
	aH = Fn8888(m, Q, V)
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
	do = 20997
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dn + do
	fa = m.G26
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = m.Env.PyErr_Format(m, fb, dn+42843, b+64)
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
	do = 100125
	goto bd
}
func Fn9086(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	fs = *(*int64)(unsafe.Add(a, uint32(be)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(be)+uint32(_consts[138])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = Q + 33649
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q + 20997
	ei = base.B2i32(l2 < 0)
	if l2 < 0 {
		goto az
	}
	bx = Q + 4790
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bx
	if l2 < 0 {
		goto aB
	}
	by = 3
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = by
	ej = m.G15
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = m.Env.PyErr_Format(m, ek, Q+99579, b)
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
	Fn8917(m, bF+33640, 455, bF+2374)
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
	en = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[139])))
	aP = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[140])))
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
	ev = m.G23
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
	bT = Fn8911(m, S, bR, bQ)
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
	eA = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[139])))
	aS = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[141])))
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
	eG = m.G23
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
	f = Fn8911(m, U, b9, b8)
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
	eH = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[139])))
	aV = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[142])))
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
	eM = m.G49
	L = Fn8911(m, eM, b+52, -2147483647)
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
	eO = m.G27
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = Fn8951(m, cq, eP)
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
	Fn8917(m, dS+33640, p, dS+2374)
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
	eb = Fn9042(m, l3, l1+l2<<2, b+48, b+64, l2, aG, ea+33649)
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
	ai = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[143])))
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
	ao = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[143])))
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
	bx = Q + 5543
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
	ep = m.G18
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
	bL = Fn8930(m, aP)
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
	eC = m.G18
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = m.Env.PyErr_GivenExceptionMatches(m, b2, eD)
	a = m.M
	if eE == 0 {
		goto W
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a8:
	b3 = Fn8930(m, aS)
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
	eJ = m.G18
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
	ci = Fn8930(m, aV)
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
	fp = m.G15
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = m.Env.PyErr_Format(m, fq, fo+25645, b+32)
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
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[144])))
	y = Fn8909(m, fe)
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
	c9 = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[145])))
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
	fk = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fk
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = O
	fl = m.G78
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	aa = Fn8911(m, fm, b+52, -2147483646)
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
	Fn8961(m, aa, de, de)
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
		Fn9062(m)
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
	eR = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[139])))
	aX = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[147])))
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
	cC = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[148])))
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
	eT = m.G18
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = m.Env.PyErr_GivenExceptionMatches(m, cA, eU)
	a = m.M
	if eV == 0 {
		goto ae
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bm:
	cB = Fn8930(m, aX)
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
	z = Fn9066(m, aO, v)
	a = m.M
	if z == 0 {
		goto aj
	}
	X = Fn9066(m, z, aN)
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
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[149])))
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
	e2 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[139])))
	aZ = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[150])))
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
	e8 = m.G23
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
	r = Fn8911(m, Z, c1, c0)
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
	e4 = m.G18
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = m.Env.PyErr_GivenExceptionMatches(m, cU, e5)
	a = m.M
	if e6 == 0 {
		goto af
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bs:
	cV = Fn8930(m, aZ)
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
func Fn9146(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dJ = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dJ
	fc = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[154])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = F + 76841
	ec = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto ae
	}
	bJ = F + 4790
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
	bL = F + 20997
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bL
	ed = m.G15
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = m.Env.PyErr_Format(m, ee, F+99579, b)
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
	Fn8917(m, bW+71356, 959, bW+2374)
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
	Fn8917(m, dv+71356, e, dv+2374)
	a = m.M
	K = 0
	goto k
q:
	ej = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ek = m.G23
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
	p = Fn8911(m, N, b3, b4)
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
	eg = m.G18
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
	ea = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[139])))
	aO = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[155])))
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
	dL = Fn9042(m, l3, l1+l2<<2, b+112, b+80, l2, av, dK+76841)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = S + 76841
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = S + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S + 100125
	dX = m.G15
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = m.Env.PyErr_Format(m, dY, S+99579, b+48)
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
	bJ = F + 5543
	goto af
ag:
	bK = 1
	goto ah
ai:
	bL = F + 100125
	goto aj
G:
	bY = Fn8930(m, aO)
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
	b9 = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[156])))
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
	ce = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[157])))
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
	ch = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[158])))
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
	ex = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[139])))
	aR = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[159])))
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
	co = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[160])))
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
	ez = m.G18
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = m.Env.PyErr_GivenExceptionMatches(m, cm, eA)
	a = m.M
	if eB != 0 {
		goto bb
	}
	e = 964
	goto a
P:
	cn = Fn8930(m, aR)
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
	ct = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[161])))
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
	cv = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[156])))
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
	I = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[162])))
	cx = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cx {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = cx + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	eP = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[163])))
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
	eR = m.G14
	if cA == eR {
		goto S
	}
	eS = m.G5
	if i == eS {
		goto S
	}
	cB = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(cA)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cB + 21140
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = eT
	eU = m.G15
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = m.Env.PyErr_Format(m, eV, cB+20768, b+32)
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
	cG = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[158])))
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
	cC = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[157])))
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
	e6 = m.G23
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
	s = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[164])))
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
	c5 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[165])))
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
func Fn9917(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dO = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dO
	fE = *(*int64)(unsafe.Add(a, uint32(br)+uint32(_consts[167])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aq + 37196
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aq + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aq + 20997
	dR = m.G15
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = m.Env.PyErr_Format(m, dS, aq+99579, b)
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
	Fn9875(m, dM+37163, 61, dM+1042)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aH + 37196
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aH + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aH + 20997
	fB = m.G15
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	fD = m.Env.PyErr_Format(m, fC, aH+99579, b+32)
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
	d1 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[168])))
	aR = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[169])))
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
	Fn9875(m, dr+37163, aE, dr+1042)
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
	dV = Fn9918(m, l3, bs, b+80, b+64, l2, ap, dU+37196)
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
	dQ = Fn9918(m, l3, bs, b+80, b+64, l2, ap, dP+37196)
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
	Fn9875(m, dm+37163, aA, dm+1042)
	a = m.M
	y = 0
	goto h
ay:
	bE = m.Env.PyErr_Occurred(m)
	a = m.M
	if bE == 0 {
		goto aJ
	}
	d3 = m.G18
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = m.Env.PyErr_GivenExceptionMatches(m, bE, d4)
	a = m.M
	if d5 == 0 {
		goto aK
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aJ:
	bF = Fn9877(m, aR)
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
	d6 = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[168])))
	aT = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[170])))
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
	d8 = m.G18
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = m.Env.PyErr_GivenExceptionMatches(m, bK, d9)
	a = m.M
	if ea != 0 {
		goto aN
	}
	aA = 81
	goto i
H:
	bL = Fn9877(m, aT)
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
	eb = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[168])))
	aU = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[171])))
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
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[171])))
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
	ed = m.G18
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = m.Env.PyErr_GivenExceptionMatches(m, bQ, ee)
	a = m.M
	if ef == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aQ:
	bR = Fn9877(m, aU)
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
	ej = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[168])))
	aV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[169])))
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
	Fn9875(m, dl+37163, v, dl+1042)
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
	fd = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[168])))
	bd = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[172])))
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
	fi = m.G14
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
	fu = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fu
	fv = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[175])))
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
	V = Fn9919(m, b+80, 5, fx+fy+52, cN<<(uint(cO)%32)>>(uint(cP)%32)+int32(uint32(cN)>>(uint(cQ)%32))&cR|(cS<<(uint(cO)%32)>>(uint(cP)%32)+int32(uint32(cS)>>(uint(cQ)%32))&cR))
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
	eM = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[168])))
	aZ = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[169])))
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
	el = m.G18
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = m.Env.PyErr_GivenExceptionMatches(m, bW, em)
	a = m.M
	if en == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a2:
	bX = Fn9877(m, aV)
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
	et = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[168])))
	aW = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[170])))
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
	ev = m.G18
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = m.Env.PyErr_GivenExceptionMatches(m, b3, ew)
	a = m.M
	if ex == 0 {
		goto R
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a6:
	b4 = Fn9877(m, aW)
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
	eE = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[176])))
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
	eH = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[177])))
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
	aX = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[178])))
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
	bc = b9 + 921920
	goto v
a9:
	cc = 0
	eJ = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[179])))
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
	aY = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[180])))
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
	bc = cd + 921924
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
	eZ = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[168])))
	a1 = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[170])))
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
	eO = m.G18
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = m.Env.PyErr_GivenExceptionMatches(m, ch, eP)
	a = m.M
	if eQ == 0 {
		goto S
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bd:
	ci = Fn9877(m, aZ)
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
	eX = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[176])))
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
	a0 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[178])))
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
	a7 = cq + 921920
	goto w
ae:
	cF = 0
	cG = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[181])))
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
	e1 = m.G18
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	e3 = m.Env.PyErr_GivenExceptionMatches(m, cu, e2)
	a = m.M
	if e3 == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bf:
	cv = Fn9877(m, a1)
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
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[176])))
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
	a2 = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[178])))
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
	a7 = cD + 921920
	goto w
be:
	a4 = a3
	a5 = cH
	a6 = cF
	a7 = cG + 922024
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
	ff = m.G18
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	fh = m.Env.PyErr_GivenExceptionMatches(m, cK, fg)
	a = m.M
	if fh == 0 {
		goto al
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bg:
	cL = Fn9877(m, bd)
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
	fA = m.G23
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
	Z = Fn9871(m, Y, c1, c2)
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
	fj = m.G12
	if be != fj {
		goto bm
	}
	fk = m.G12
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
	fn = m.G34
	if be == fn {
		fo = m.G34
		fp = *(*int32)(unsafe.Add(a, uint32(fo)+44))
		fq = m.T0[fp].(func(*base.Module, int32) int32)(m, l)
		a = m.M
		at = fq
		goto aq
	}
	fr = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[182])))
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
	av = Fn9920(m, Z, c, aa)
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
	dc = Fn9921(m, aa, l)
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
func Fn10475(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	fu = *(*int64)(unsafe.Add(a, uint32(du)+uint32(_consts[183])))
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
	*(*int32)(unsafe.Add(a, uint32(c))) = ak + 65633
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ak + 2893
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ak + 100125
	dC = m.G15
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = m.Env.PyErr_Format(m, dD, ak+99579, c)
	a = m.M
d:
	dq = m.G1
	Fn10278(m, dq+65628, 509, dq+2424)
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
	Fn10278(m, ft+65628, g, f)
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
	f = fr + 2424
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
	f = fp + 2424
	g = ag
	goto a
ae:
	c9 = cs + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = c9
	fo = m.G1
	da = fo + 2424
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
	eW = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = eW
	cC = c + 68
	eX = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[185])))
	eY = m.G12
	aK = *(*int32)(unsafe.Add(a, uint32(eY)+4))
	if eX != aK {
		goto al
	}
	cD = 24
am:
	e1 = m.G12
	cE = *(*int32)(unsafe.Add(a, uint32(e1+cD)))
	if cE == 0 {
		goto C
	}
	e2 = m.G12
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
	ao = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[186])))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[187])))
	if ch < 1 {
		goto D
	}
	eI = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	if eI != 28 {
		goto D
	}
	ci = m.G1
	cj = ch + -1
	*(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[187]))) = cj
	B = *(*int32)(unsafe.Add(a, uint32(ci+925972+cj<<2)+2628))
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
	eM = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[188])))
	eN = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[189])))
	eO = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[190])))
	eP = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[191])))
	eQ = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[192])))
	O = Fn10477(m, eM, eL+5731, eN, C, eO, eP, eQ)
	a = m.M
	if O != 0 {
		goto at
	}
	ab = C
E:
	cp = 526
	cq = m.G1
	cr = cq + 2424
	Fn10278(m, cq+24921, cp, cr)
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
	al = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[193])))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[194])))
	if bl < 1 {
		goto H
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(al)+16))
	if d0 != 16 {
		goto H
	}
	bm = m.G1
	bn = bl + -1
	*(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[194]))) = bn
	U = *(*int32)(unsafe.Add(a, uint32(bm+925972+bn<<2)+2592))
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
	er = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[188])))
	es = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[195])))
	et = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[190])))
	eu = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[191])))
	ev = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[192])))
	t = Fn10477(m, er, eq+5730, es, A, et, eu, ev)
	a = m.M
	if t != 0 {
		goto az
	}
	Z = A
I:
	bW = 524
	bX = m.G1
	bY = bX + 2424
	Fn10278(m, bX+24921, bW, bY)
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
	b1 = ew + 2424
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
	f = dU + 2424
	g = 516
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = N
	dI = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[196])))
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
	f = dK + 2424
	g = 516
	goto a
aC:
	aZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aZ == 0 {
		goto aD
	}
	dF = m.G18
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = m.Env.PyErr_GivenExceptionMatches(m, aZ, dG)
	a = m.M
	if dH == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aD:
	a0 = Fn10284(m, aC)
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
	dA = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[197])))
	aC = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[198])))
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
	dw = Fn10378(m, l3, l1+l2<<2, c+64, c+60, l2, aA, dv+65633)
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
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ai + 65633
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ai + 2893
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ai + 100125
	dx = m.G15
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = m.Env.PyErr_Format(m, dy, ai+99579, c+32)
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
		f = dM + 2424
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
	dN = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[197])))
	aD = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[199])))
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
	dQ = m.G18
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = m.Env.PyErr_GivenExceptionMatches(m, a9, dR)
	a = m.M
	if dS != 0 {
		goto aK
	}
	d = b
	e = u
	f = dP + 2424
	g = 519
	goto a
M:
	dT = m.G1
	ba = Fn10284(m, aD)
	a = m.M
	if ba != 0 {
		l = ba
		goto q
	}
	d = b
	e = u
	f = dT + 2424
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
	be = dV + 2424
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
	eA = m.G26
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	m.Env.PyErr_SetString(m, eB, ez+44080)
	a = m.M
	goto B
aw:
	bs = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[200])))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[201])))
	if bt < 1 {
		goto O
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(am)+16))
	if d3 != 16 {
		goto O
	}
	bu = m.G1
	bv = bt + -1
	*(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[201]))) = bv
	V = *(*int32)(unsafe.Add(a, uint32(bu+925972+bv<<2)+2664))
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
	d7 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[188])))
	d8 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[202])))
	d9 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[190])))
	ea = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[191])))
	eb = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[192])))
	n = Fn10477(m, d7, d6+5729, d8, z, d9, ea, eb)
	a = m.M
	if n != 0 {
		goto aO
	}
	X = z
P:
	bB = 528
	bC = m.G1
	bD = bC + 2424
	Fn10278(m, bC+24921, bB, bD)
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
	bG = ec + 2424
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
	eg = m.G26
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	m.Env.PyErr_SetString(m, eh, ef+44080)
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
	ej = Fn10299(m, n, ei, c+64)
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
	ep = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[203])))
	bU = m.Env.PyBytes_Join(m, ep, b)
	a = m.M
	if bU != 0 {
		h = bU
		goto h
	}
	d = b
	e = 0
	f = bT + 2424
	g = 530
	goto a
aL:
	eC = m.G5
	eD = Fn10299(m, t, eC, c+64)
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
	eS = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[203])))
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
	e4 = m.G12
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
	e7 = m.G26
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
	ae = e6 + 2424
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
	e9 = Fn10289(m, E, x)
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
	ff = m.G21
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
	de = fq + 2424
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
	di = fs + 2424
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
func Fn11274(m *base.Module) int32 {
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
	a4 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[207])))
	a8 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[208])))
	a9 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[209])))
	ad = Fn11291(m, b+188, b+192, a7, a8, a9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[210]))) = ad
	if ad == 0 {
		goto a
	}
	F = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[207])))
	bd = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[213])))
	be = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[214])))
	ae = Fn11291(m, b+184, b+192, bc, bd, be, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[215]))) = ae
	if ae == 0 {
		goto a
	}
	G = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[207])))
	bi = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[217])))
	bj = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[218])))
	af = Fn11291(m, b+180, b+192, bh, bi, bj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[219]))) = af
	if af == 0 {
		goto a
	}
	s = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[207])))
	bo = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[223])))
	bp = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[224])))
	ag = Fn11291(m, b+176, b+192, bn, bo, bp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[225]))) = ag
	if ag == 0 {
		goto a
	}
	k = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[207])))
	bv = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[230])))
	bw = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[231])))
	ah = Fn11291(m, b+172, b+192, bu, bv, bw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[232]))) = ah
	if ah == 0 {
		goto a
	}
	H = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[207])))
	bA = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[234])))
	bB = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[235])))
	ai = Fn11291(m, b+168, b+192, bz, bA, bB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[236]))) = ai
	if ai == 0 {
		goto a
	}
	h = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[207])))
	bI = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[239])))
	bJ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[240])))
	aj = Fn11291(m, b+164, b+192, bH, bI, bJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[241]))) = aj
	if aj == 0 {
		goto a
	}
	i = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bM
	ak = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ak
	bN = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[207])))
	bP = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[246])))
	bQ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[247])))
	al = Fn11291(m, b+160, b+192, bO, bP, bQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[248]))) = al
	if al == 0 {
		goto a
	}
	t = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[207])))
	bV = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[250])))
	bW = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[251])))
	am = Fn11291(m, b+156, b+192, bU, bV, bW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[252]))) = am
	if am == 0 {
		goto a
	}
	I = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[207])))
	b0 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[254])))
	b1 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[255])))
	an = Fn11291(m, b+152, b+192, bZ, b0, b1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[256]))) = an
	if an == 0 {
		goto a
	}
	j = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b5
	fD = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+204)) = base.I64_rotl(fD, int64(32))
	b6 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[207])))
	b7 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[260])))
	b8 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[261])))
	ao = Fn11291(m, b+148, b+192, b6, b7, b8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[262]))) = ao
	if ao == 0 {
		goto a
	}
	u = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[207])))
	cd = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[264])))
	ce = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[265])))
	ap = Fn11291(m, b+144, b+192, cc, cd, ce, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[266]))) = ap
	if ap == 0 {
		goto a
	}
	v = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[207])))
	cj = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[270])))
	ck = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[271])))
	aq = Fn11291(m, b+140, b+192, ci, cj, ck, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[272]))) = aq
	if aq == 0 {
		goto a
	}
	l = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[207])))
	cq = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[275])))
	cr = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[276])))
	ar = Fn11291(m, b+136, b+192, cp, cq, cr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[277]))) = ar
	if ar == 0 {
		goto a
	}
	J = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[207])))
	cv = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[250])))
	cw = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[279])))
	as = Fn11291(m, b+132, b+192, cu, cv, cw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[280]))) = as
	if as == 0 {
		goto a
	}
	K = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[207])))
	cA = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[282])))
	cB = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[283])))
	at = Fn11291(m, b+128, b+192, cz, cA, cB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[284]))) = at
	if at == 0 {
		goto a
	}
	L = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[207])))
	cF = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[254])))
	cG = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[279])))
	au = Fn11291(m, b+124, b+192, cE, cF, cG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[286]))) = au
	if au == 0 {
		goto a
	}
	N = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[207])))
	cK = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[288])))
	cL = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[289])))
	av = Fn11291(m, b+120, b+192, cJ, cK, cL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[290]))) = av
	if av == 0 {
		goto a
	}
	e = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[207])))
	cU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[296])))
	cV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[297])))
	aw = Fn11291(m, b+116, b+192, cT, cU, cV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[298]))) = aw
	if aw == 0 {
		goto a
	}
	n = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[207])))
	c1 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[230])))
	c2 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[302])))
	ax = Fn11291(m, b+112, b+192, c0, c1, c2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[303]))) = ax
	if ax == 0 {
		goto a
	}
	w = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[207])))
	c7 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[306])))
	c8 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[307])))
	ay = Fn11291(m, b+108, b+192, c6, c7, c8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[308]))) = ay
	if ay == 0 {
		goto a
	}
	O = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = da
	db = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[207])))
	dc = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[310])))
	dd = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[311])))
	az = Fn11291(m, b+104, b+192, db, dc, dd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[312]))) = az
	if az == 0 {
		goto a
	}
	d = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = de
	df = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[207])))
	dn = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[317])))
	do = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[318])))
	dp = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dp
	aA = Fn11291(m, b+100, b+192, dm, dn, do, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[320]))) = aA
	if aA == 0 {
		goto a
	}
	P = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[207])))
	dt = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[322])))
	du = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[323])))
	aB = Fn11291(m, b+96, b+192, ds, dt, du, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[324]))) = aB
	if aB == 0 {
		goto a
	}
	Q = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[207])))
	dy = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[257])))
	dz = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[326])))
	aC = Fn11291(m, b+92, b+192, dx, dy, dz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[327]))) = aC
	if aC == 0 {
		goto a
	}
	R = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[207])))
	dD = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[329])))
	dE = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[326])))
	aD = Fn11291(m, b+88, b+192, dC, dD, dE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[330]))) = aD
	if aD == 0 {
		goto a
	}
	S = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[207])))
	dI = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[332])))
	dJ = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[326])))
	aE = Fn11291(m, b+84, b+192, dH, dI, dJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[333]))) = aE
	if aE == 0 {
		goto a
	}
	T = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[207])))
	dN = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[335])))
	dO = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[326])))
	aF = Fn11291(m, b+80, b+192, dM, dN, dO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[336]))) = aF
	if aF == 0 {
		goto a
	}
	U = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[207])))
	dS = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[338])))
	dT = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[339])))
	aG = Fn11291(m, b+76, b+192, dR, dS, dT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[340]))) = aG
	if aG == 0 {
		goto a
	}
	f = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[341])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[207])))
	d1 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[343])))
	d2 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[344])))
	aH = Fn11291(m, b+72, b+192, d0, d1, d2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[345]))) = aH
	if aH == 0 {
		goto a
	}
	x = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[341])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[207])))
	d7 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[347])))
	d8 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[348])))
	aI = Fn11291(m, b+68, b+192, d6, d7, d8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[349]))) = aI
	if aI == 0 {
		goto a
	}
	y = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[350])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[207])))
	ed = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[351])))
	ee = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[352])))
	aJ = Fn11291(m, b+64, b+192, ec, ed, ee, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[353]))) = aJ
	if aJ == 0 {
		goto a
	}
	z = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[207])))
	ej = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[355])))
	ek = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[356])))
	aK = Fn11291(m, b+60, b+192, ei, ej, ek, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[357]))) = aK
	if aK == 0 {
		goto a
	}
	V = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = el
	em = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[358])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = em
	en = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[207])))
	eo = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[359])))
	ep = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[360])))
	aL = Fn11291(m, b+56, b+192, en, eo, ep, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[361]))) = aL
	if aL == 0 {
		goto a
	}
	W = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[362])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = er
	es = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[207])))
	et = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[363])))
	eu = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[364])))
	aM = Fn11291(m, b+52, b+192, es, et, eu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[365]))) = aM
	if aM == 0 {
		goto a
	}
	X = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[366])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[207])))
	ey = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[367])))
	ez = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[368])))
	aN = Fn11291(m, b+48, b+192, ex, ey, ez, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[369]))) = aN
	if aN == 0 {
		goto a
	}
	A = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[371])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[207])))
	eE = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[372])))
	eF = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[373])))
	aO = Fn11291(m, b+44, b+192, eD, eE, eF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[374]))) = aO
	if aO == 0 {
		goto a
	}
	B = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[375])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[207])))
	eK = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[377])))
	eL = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[378])))
	aP = Fn11291(m, b+40, b+192, eJ, eK, eL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[379]))) = aP
	if aP == 0 {
		goto a
	}
	o = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[380])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[381])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[207])))
	eR = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[382])))
	eS = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[383])))
	aQ = Fn11291(m, b+36, b+192, eQ, eR, eS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[384]))) = aQ
	if aQ == 0 {
		goto a
	}
	g = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[385])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[386])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[387])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[388])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[389])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[207])))
	e0 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[390])))
	e1 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[391])))
	aR = Fn11291(m, b+32, b+192, eZ, e0, e1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[392]))) = aR
	if aR == 0 {
		goto a
	}
	C = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[385])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[393])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[207])))
	e6 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[394])))
	e7 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[395])))
	aS = Fn11291(m, b+28, b+192, e5, e6, e7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[396]))) = aS
	if aS == 0 {
		goto a
	}
	p = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[397])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[398])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[207])))
	fd = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[399])))
	fe = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[400])))
	aT = Fn11291(m, b+24, b+192, fc, fd, fe, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[401]))) = aT
	if aT == 0 {
		goto a
	}
	D = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[402])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[207])))
	fj = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[403])))
	fk = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[404])))
	aU = Fn11291(m, b+20, b+192, fi, fj, fk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[405]))) = aU
	if aU == 0 {
		goto a
	}
	Y = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[406])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[207])))
	fo = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[407])))
	fp = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[408])))
	aV = Fn11291(m, b+16, b+192, fn, fo, fp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[409]))) = aV
	if aV == 0 {
		goto a
	}
	q = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fq
	fr = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[410])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[411])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[207])))
	fv = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[412])))
	fw = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[413])))
	aW = Fn11291(m, b+12, b+192, fu, fv, fw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[414]))) = aW
	if aW == 0 {
		goto a
	}
	E = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[415])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[416])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fz
	fA = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[207])))
	fB = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[417])))
	fC = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[418])))
	aX = Fn11291(m, b+8, b+192, fA, fB, fC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[419]))) = aX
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
