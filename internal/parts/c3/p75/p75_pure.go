//go:build !arm64 && !amd64

package p75

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p74"
	"unsafe"
)

func Fn473(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e0, b, bO, e1, au, bP, aY, bQ, aZ, bR, a0, e2, e3, a1, bS, a2 int32
	var bT, av, e4, e5, e6, a3, e7, e8, bU, a4, a5, bV, e9, bW, bX, a6 int32
	var J, K, fa, fb, fc, fd, bY, d, B, aw, bZ, b0, fe, ff, b1, g int32
	var b2, b3, b4, b5, b6, fg, fh, b7, ax, fi, a7, C, fj, b8, a8, b9 int32
	var a9, ca, fk, L, p, q, V, fl, W, cb, cc, cd, ce, cf, cg, ch int32
	var ci, cj, h, fm, fn, fo, fp, fq, ba, ck, fr, c, fs, D, ft, k int32
	var fu, fv, fw, X, bb, bc, cl, cm, bd, be, cn, bf, fx, bg, co, fy int32
	var cp, bh, cq, bi, bj, cr, cs, bk, ct, fz, i, ay, fA, fB, cu, cv int32
	var N, cw, fC, cx, fD, cy, fE, fF, e, bl, fG, cz, cA, fH, fI, fJ int32
	var fK, fL, fM, fN, fO, fP, fQ, fR, az, aA, fS, bm, aB, cB, l, fT int32
	var cC, fU, cD, fV, fW, r, fX, cE, fY, cF, fZ, f0, f, cG, cH, bn int32
	var f1, cI, cJ, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, aC, cK int32
	var cL, gd, aD, bo, cM, n, ge, gf, cN, gg, gh, cO, cP, cQ, cR, cS int32
	var Y, cT, cU, cV, cW, Z, gi, gj, O, cX, cY, cZ, bp, c0, gk, bq int32
	var gl, aa, c1, c2, gm, gn, gp, c3, j, c4, gq, br, gr, ab, c5, c6 int32
	var gs, gt, gu, c7, o, c8, gv, bs, gw, ac, c9, da, gx, gy, gz, db int32
	var E, gA, gB, bt, bu, dc, dd, de, df, dg, F, dh, P, gC, G, di int32
	var bv, dj, dk, dl, dm, dn, do, dp, dq, bw, dr, ds, dt, du, ad, Q int32
	var aE, gD, gE, gF, ae, af, dv, dw, bx, by, dx, dy, t, H, aF, aG int32
	var dz, ag, dA, dB, dC, dD, dE, dF, ah, dG, dH, dI, gG, gH, bz, aH int32
	var gI, bA, R, gJ, dJ, gK, dK, gL, gM, dL, gN, gO, gP, gQ, dM, bB int32
	var dN, dO, dP, dQ, aI, aJ, dR, dS, bC, ai, aj, ak, dT, dU, dV, dW int32
	var dX, bD, bE, bF, bG, bH, bI, dY, u, al, v, w, am, x, y, z int32
	var an, aK, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, s int32
	var bJ, gR, ec, ed, bK, ee, ao, ef, bL, eg, ap, aq, eh, ei, ej, ek int32
	var aL, el, em, en, eo, ep, eq, S, aM, aN, gS, gT, aO, er, es, et int32
	var eu, ev, ew, bM, ex, ey, ez, aP, eA, eB, eC, eD, eE, eF, T, U int32
	var bN, aQ, eG, eH, aR, eI, eJ, aS, eK, eL, eM, ar, eN, eO, A, I int32
	var eP, eQ, aT, eR, eS, aU, eT, eU, as, aV, gU, gV, gW, aW, eV, eW int32
	var aX, eX, eY, eZ, at int32
	var gX int64
	_, _, _ = e6, gT, gW
	e0 = m.G0
	b = e0 - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	bO = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e1
	gX = *(*int64)(unsafe.Add(a, uint32(bO)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gX
	if l3 == 0 {
		goto Q
	}
	au = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if au < 0 {
		goto e
	}
	if au == 0 {
		goto Q
	}
	bP = l1 + l2<<2
	switch l2 {
	case 0:
		goto aE
	case 1:
		goto R
	case 2:
		goto aF
	default:
	}
aG:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	av = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = av + 45601
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = av + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = av + 21920
	e4 = m.G12
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = m.Env.PyErr_Format(m, e5, av+104287, b)
	a = m.M
f:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aX == 0 {
		goto m
	}
	eX = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eX {
		goto m
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = eY
	if eY != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
m:
	eZ = m.G1
	Fn269(m, eZ+45574, 540, eZ+2151)
	a = m.M
	at = 0
g:
	m.G0 = b + 112
	return at
e:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aW == 0 {
		goto f
	}
	eV = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eV {
		goto f
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = eW
	if eW != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aV = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aV + 45601
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aV + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aV + 21920
	gU = m.G12
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	gW = m.Env.PyErr_Format(m, gV, aV+104287, b+32)
	a = m.M
	goto e
aH:
	as = J + 2
	goto b
aI:
	as = J + 3
	goto b
h:
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aw
	bZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bZ {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bZ + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	b0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b0 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b0 + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = B
	fe = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	b1 = 0
	g = m.Env.PyObject_VectorcallMethod(m, ff, b+88, int32(-2147483646), b1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = g
	b2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b2 {
		goto S
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b3
	if b3 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if g != 0 {
		goto aL
	}
	T = B
	U = b1
	bN = 542
T:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aQ == 0 {
		goto n
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eG {
		goto n
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eH
	if eH != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
n:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aR == 0 {
		goto o
	}
	eI = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eI {
		goto o
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eJ
	if eJ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
o:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aS == 0 {
		goto p
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eK {
		goto p
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eL
	if eL != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
p:
	eM = m.G1
	Fn269(m, eM+45574, bN, eM+2151)
	a = m.M
	ar = 0
	if U == ar {
		A = ar
		I = T
		goto i
	}
	eN = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eN {
		A = ar
		I = T
		goto i
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eO
	if eO != 0 {
		A = ar
		I = T
		goto i
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	A = ar
	I = T
i:
	eP = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eP {
		goto U
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eQ
	if eQ != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
U:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aT == 0 {
		goto q
	}
	eR = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eR {
		goto q
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eS
	if eS != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
q:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aU == 0 {
		at = A
		goto g
	}
	eT = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eT {
		at = A
		goto g
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eU
	if eU != 0 {
		at = A
		goto g
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	at = A
	goto g
V:
	bU = (2 - l2) & 3
	if bU == 0 {
		a6 = l2
		goto aM
	}
	a4 = l2
	a5 = b + 56 + l2<<2
	bV = bU
aN:
	e9 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if e9 == 0 {
		as = a4
		goto b
	}
	bW = a4 + 1
	bX = bV + -1
	if bX != 0 {
		a4 = bW
		a5 = a5 + 4
		bV = bX
		goto aN
	}
	a6 = bW
aM:
	if uint32(l2+1) < 3 {
		goto h
	}
	J = a6
	K = b + 56 + a6<<2
aO:
	fa = *(*int32)(unsafe.Add(a, uint32(K)))
	if fa == 0 {
		as = J
		goto b
	}
	fb = *(*int32)(unsafe.Add(a, uint32(K+4)))
	if fb != 0 {
		goto aP
	}
	as = J + 1
	goto b
aE:
	a3 = 0
	e7 = m.G1
	e8 = Fn401(m, l3, bP, b+88, a3, b+56, l2, au, e7+45601, a3)
	a = m.M
	if e8 < a3 {
		goto e
	}
	goto V
Q:
	if l2 != 2 {
		goto aG
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bS = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bS {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bS + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bT {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bT + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a2
	goto h
R:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bR = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bR {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bR + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aZ
	a0 = 0
	e2 = m.G1
	e3 = Fn401(m, l3, bP, b+88, a0, b+56, l2, au, e2+45601, a0)
	a = m.M
	if e3 < a0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto V
aF:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bQ {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bQ + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aY
	goto R
aP:
	fc = *(*int32)(unsafe.Add(a, uint32(K+8)))
	if fc == 0 {
		goto aH
	}
	fd = *(*int32)(unsafe.Add(a, uint32(K+12)))
	if fd == 0 {
		goto aI
	}
	bY = J + 4
	if bY != 2 {
		J = bY
		K = K + 16
		goto aO
	}
	goto h
aL:
	b4 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b4 {
		goto W
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = b5
	if b5 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
W:
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b6
	fg = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(fg)+87)))
	if fh&32 == b6 {
		goto aU
	}
	h = g
j:
	fm = m.G5
	if h != fm {
		goto aV
	}
	fn = m.G1
	fo = m.G12
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	m.Env.PyErr_SetString(m, fp, fn+56954)
	a = m.M
	fq = m.G5
	aI = fq
	aJ = 0
r:
	T = aI
	U = aJ
	bN = 549
	goto T
X:
	ez = *(*int32)(unsafe.Add(a, uint32(ax)+92))
	aP = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = L
	if aP == 0 {
		goto s
	}
	eA = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eA {
		goto s
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eB
	if eB != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
s:
	if p == 0 {
		goto t
	}
	eC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eC {
		goto t
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eD
	if eD != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
t:
	if q == 0 {
		goto u
	}
	eE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eE {
		goto u
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eF
	if eF != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
u:
	T = g
	U = ex
	bN = ey
	goto T
c:
	an = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aK
	if z == aK {
		goto v
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dZ {
		goto v
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = d0
	if d0 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
v:
	if u == 0 {
		goto w
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < d1 {
		goto w
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = d2
	if d2 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
w:
	if v == 0 {
		goto x
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < d3 {
		goto x
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = d4
	if d4 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
x:
	if w == 0 {
		goto y
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < d5 {
		goto y
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = d6
	if d6 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
y:
	if x == 0 {
		goto z
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < d7 {
		goto z
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = d8
	if d8 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
z:
	if y == 0 {
		goto A
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < d9 {
		goto A
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ea
	if ea != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
A:
	eb = *(*int32)(unsafe.Add(a, uint32(an)+92))
	s = *(*int32)(unsafe.Add(a, uint32(eb)))
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(eb))) = bJ
	if s == bJ {
		goto aW
	}
	gR = m.G5
	if s != gR {
		goto aX
	}
aW:
	if s == 0 {
		goto B
	}
	ec = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ec {
		goto B
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ed
	if ed != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
B:
	eg = 0
	ap = eg
	aq = eg
	eh = bJ
aY:
	Fn442(m, an, b+84, b+80, b+76)
	a = m.M
	ei = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ei {
		goto Y
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ej
	if ej != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
Y:
	ek = *(*int32)(unsafe.Add(a, uint32(an)+92))
	aL = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = eh
	if aL == 0 {
		goto C
	}
	el = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < el {
		goto C
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = em
	if em != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
C:
	if aq == 0 {
		goto D
	}
	en = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < en {
		goto D
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = eo
	if eo != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
D:
	if ap == 0 {
		goto E
	}
	ep = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ep {
		goto E
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = eq
	if eq != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
E:
	S = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aN = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aN == 0 {
		goto Z
	}
	gS = *(*int32)(unsafe.Add(a, uint32(aN)+20))
	if gS == S {
		goto Z
	}
	gT = m.Env.PyException_SetTraceback(m, aN, S)
	a = m.M
Z:
	aO = *(*int32)(unsafe.Add(a, uint32(an)+88))
	*(*int32)(unsafe.Add(a, uint32(an)+88)) = aN
	if aO == 0 {
		goto F
	}
	er = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < er {
		goto F
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = es
	if es != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
F:
	if aM == 0 {
		goto G
	}
	et = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < et {
		goto G
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eu
	if eu != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
G:
	if S == 0 {
		goto H
	}
	ev = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ev {
		goto H
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ew
	if ew != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
H:
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bM
	ex = al
	ey = am
	goto X
I:
	dY = 0
	u = bE
	al = dY
	v = bF
	w = bG
	am = 547
	x = bH
	y = bI
	z = dY
	goto c
aa:
	bD = 0
	bE = dX
	bF = l
	bG = bD
	bH = bD
	bI = bD
	goto I
ab:
	bE = 0
	bF = dT
	bG = dU
	bH = dV
	bI = dW
	goto I
d:
	ak = 0
	u = ak
	al = O
	v = ak
	w = ai
	am = aj
	x = ak
	y = ak
	z = ak
	goto c
ac:
	ai = Z
	aj = 548
	goto d
ad:
	bC = 0
	u = bC
	al = O
	v = bC
	w = Z
	am = dR
	x = dS
	y = bC
	z = j
	goto c
ae:
	dR = 548
	dS = 0
	goto ad
af:
	dR = 548
	dS = o
	goto ad
aV:
	gG = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gH = m.G11
	if gG != gH {
		goto aZ
	}
	bz = m.Env.PyDict_Copy(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bz
	if bz != 0 {
		R = bz
		goto ag
	}
a0:
	aI = h
	aJ = 0
	goto r
a1:
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ba
	ck = *(*int32)(unsafe.Add(a, uint32(ax)+88))
	if ck == ba {
		c = V
		goto a2
	}
	fr = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	c = fr
a2:
	fs = m.G12
	D = *(*int32)(unsafe.Add(a, uint32(fs)))
	ft = m.G22
	if c == D {
		goto k
	}
	k = *(*int32)(unsafe.Add(a, uint32(ft)))
	if c == k {
		goto k
	}
	fu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+84))
	if -1 < fv {
		goto ah
	}
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if fw&64 == 0 {
		goto ah
	}
	if D == 0 {
		goto a3
	}
	X = 1
	if c == D {
		i = X
		goto a
	}
	if c == k {
		i = X
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if bb != 0 {
		goto a4
	}
	bc = c
a5:
	if bc == 0 {
		goto a6
	}
	cl = *(*int32)(unsafe.Add(a, uint32(bc)+128))
	if cl != D {
		bc = cl
		goto a5
	}
	i = X
a:
	ay = i
J:
	cu = ay
a7:
	if cu != 0 {
		goto k
	}
	ex = 0
	ey = 545
	goto X
aU:
	b7 = b + 68
	ax = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fi = *(*int32)(unsafe.Add(a, uint32(ax)+92))
	a7 = fi
a8:
	C = *(*int32)(unsafe.Add(a, uint32(a7)))
	if C == 0 {
		goto a9
	}
	fj = m.G5
	if C != fj {
		goto ba
	}
a9:
	b8 = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	if b8 != 0 {
		a7 = b8
		goto a8
	}
	a8 = 0
	L = a8
	p = a8
	q = a8
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = V
	fl = m.G11
	W = Fn255(m, fl, b+92, -2147483647, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = V
	if W == V {
		goto a1
	}
	cb = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cb {
		goto ai
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cc
	if cc != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ai:
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cd
	if p == cd {
		goto K
	}
	ce = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ce {
		goto K
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cf
	if cf != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
K:
	if L == 0 {
		goto L
	}
	cg = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cg {
		goto L
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ch
	if ch != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
L:
	if q == 0 {
		h = W
		goto j
	}
	ci = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ci {
		h = W
		goto j
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cj
	if cj != 0 {
		h = W
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	h = W
	goto j
ba:
	b9 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b9 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = b9 + 1
bc:
	a9 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ca {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = ca + 1
bd:
	fk = m.Env.PyException_GetTraceback(m, C)
	a = m.M
	L = C
	p = a9
	q = fk
	goto bb
k:
	cv = m.G1
	Fn269(m, cv+45574, 545, cv+2151)
	a = m.M
	Fn442(m, ax, b+108, b+104, b+100)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cw = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cw {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = cw + 1
be:
	fC = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[3])))
	fD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(fD)+72))
	if cy == 0 {
		goto bf
	}
	fE = m.T0[cy].(func(*base.Module, int32, int32) int32)(m, d, cx)
	a = m.M
	e = fE
bg:
	if e != 0 {
		goto bh
	}
	cZ = 0
bi:
	bp = 0
	dT = bp
	dU = cZ
	dV = bp
	dW = bp
	goto ab
ah:
	fA = m.Env.PyErr_GivenExceptionMatches(m, c, D)
	a = m.M
	if fA != 0 {
		goto k
	}
	fB = m.Env.PyErr_GivenExceptionMatches(m, c, k)
	a = m.M
	cu = fB
	goto a7
a3:
	cp = 1
	if c == k {
		i = cp
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if bh == 0 {
		goto bj
	}
	cq = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	if 1 <= cq {
		goto bk
	}
	ay = 0
	goto J
a6:
	fx = m.G18
	if D == fx {
		i = X
		goto a
	}
	bg = c
bl:
	if bg == 0 {
		goto bm
	}
	co = *(*int32)(unsafe.Add(a, uint32(bg)+128))
	if co != k {
		bg = co
		goto bl
	}
	i = X
	goto a
a4:
	cm = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	if !(1 <= cm) {
		ay = 0
		goto J
	}
	bd = bb + 16
	be = cm + -1
bn:
	cn = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = base.B2i32(cn == D) | base.B2i32(cn == k)
	if bf != 0 {
		i = bf
		goto a
	}
	if be != 0 {
		bd = bd + 4
		be = be + -1
		goto bn
	}
	i = bf
	goto a
bm:
	fy = m.G18
	ay = base.B2i32(k == fy)
	goto J
bj:
	bk = c
bo:
	if bk == 0 {
		goto bp
	}
	ct = *(*int32)(unsafe.Add(a, uint32(bk)+128))
	if ct != k {
		bk = ct
		goto bo
	}
	i = cp
	goto a
bk:
	bi = bh + 16
	bj = cq + -1
bq:
	cr = *(*int32)(unsafe.Add(a, uint32(bi)))
	cs = base.B2i32(cr == k)
	if cr == k {
		i = cs
		goto a
	}
	if bj != 0 {
		bi = bi + 4
		bj = bj + -1
		goto bq
	}
	i = cs
	goto a
bp:
	fz = m.G18
	i = base.B2i32(k == fz)
	goto a
bf:
	fF = m.Env.PyObject_GetAttr(m, d, cx)
	a = m.M
	e = fF
	goto bg
br:
	c0 = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[4])))
	bq = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[5])))
	gl = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, gk, bq, gl)
	a = m.M
	if aa == 0 {
		goto bs
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < c1 {
		j = aa
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = c1 + 1
	j = aa
aj:
	c4 = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[4])))
	br = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[6])))
	gr = *(*int32)(unsafe.Add(a, uint32(br)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, gq, br, gr)
	a = m.M
	if ab == 0 {
		goto bt
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < c5 {
		o = ab
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = c5 + 1
	o = ab
ak:
	c8 = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[4])))
	bs = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[7])))
	gw = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, gv, bs, gw)
	a = m.M
	if ac == 0 {
		goto bu
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < c9 {
		E = ac
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = c9 + 1
	E = ac
al:
	gA = *(*int32)(unsafe.Add(a, uint32(o)+4))
	gB = m.G21
	if gA == gB {
		goto bv
	}
	dg = -2147483647
	F = 0
	dh = b7
	P = o
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	gC = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[8])))
	if G == 0 {
		dr = F
		ds = P
		dt = E
		goto bx
	}
	di = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < di {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = di + 1
by:
	bv = m.Env.PyObject_Vectorcall(m, P, dh, dg, G)
	a = m.M
	if F == 0 {
		goto M
	}
	dj = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dj {
		goto M
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dk
	if dk != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
M:
	dl = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dl {
		goto am
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dm
	if dm != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
am:
	dn = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dn {
		goto an
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = do
	if do != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
an:
	dp = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dp {
		goto ao
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dq
	if dq != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ao:
	if bv != 0 {
		goto bz
	}
	bw = 0
	dr = bw
	ds = bw
	dt = bw
bx:
	du = 0
	u = du
	al = O
	v = dr
	w = du
	am = 548
	x = ds
	y = dt
	z = j
	goto c
bh:
	bl = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fG = m.G27
	if bl != fG {
		goto bA
	}
	cz = *(*int32)(unsafe.Add(a, uint32(e)))
	if cz <= 1073741823 {
		goto bB
	}
	l = e
N:
	fT = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[9])))
	fU = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(fU)+72))
	if cD == 0 {
		goto bC
	}
	fV = m.T0[cD].(func(*base.Module, int32, int32) int32)(m, g, cC)
	a = m.M
	r = fV
bD:
	if r != 0 {
		goto bE
	}
	cK = 0
bF:
	cL = 0
	dT = l
	dU = cK
	dV = cL
	dW = cL
	goto ab
ap:
	if 1073741823 < bm {
		l = aB
		goto N
	}
	cB = bm + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cB
	if cB != 0 {
		l = aB
		goto N
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	l = aB
	goto N
bA:
	fH = m.G28
	if bl != fH {
		goto bG
	}
	fI = m.G28
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)+44))
	fK = m.T0[fJ].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	az = fK
aq:
	if az != 0 {
		goto bH
	}
	aA = 0
	bE = e
	bF = aA
	bG = aA
	bH = aA
	bI = aA
	goto I
bB:
	cA = cz + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = cA
	bm = cA
	aB = e
	goto ap
bG:
	fL = m.G29
	if bl == fL {
		fM = m.G29
		fN = *(*int32)(unsafe.Add(a, uint32(fM)+44))
		fO = m.T0[fN].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		az = fO
		goto aq
	}
	fP = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[10])))
	fR = m.Env.PyObject_Format(m, e, fQ)
	a = m.M
	az = fR
	goto aq
bH:
	fS = *(*int32)(unsafe.Add(a, uint32(e)))
	bm = fS
	aB = az
	goto ap
bC:
	fW = m.Env.PyObject_GetAttr(m, g, cC)
	a = m.M
	r = fW
	goto bD
l:
	ge = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = gf
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l
	cN = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = n
	gg = *(*int32)(unsafe.Add(a, uint32(l)+8))
	gh = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(n)+16))
	cP = 25
	cQ = 31
	cR = 2
	cS = 7
	Y = Fn423(m, b+88, 3, gg+gh+19, cO<<(uint(cP)%32)>>(uint(cQ)%32)+int32(uint32(cO)>>(uint(cR)%32))&cS|(cN<<(uint(cP)%32)>>(uint(cQ)%32)+int32(uint32(cN)>>(uint(cR)%32))&cS))
	a = m.M
	if Y == 0 {
		dX = n
		goto aa
	}
	cT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cT {
		goto ar
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cU
	if cU != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ar:
	cV = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cV {
		goto as
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cW
	if cW != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
as:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Y
	gi = m.G12
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	O = Fn255(m, gj, b+68, -2147483647, Z)
	a = m.M
	cX = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cX {
		goto at
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cY
	if cY != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
at:
	if O != 0 {
		goto br
	}
	cZ = Z
	goto bi
au:
	if 1073741823 < bo {
		n = aD
		goto l
	}
	cM = bo + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cM
	if cM != 0 {
		n = aD
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	n = aD
	goto l
bI:
	gd = *(*int32)(unsafe.Add(a, uint32(f)))
	aD = aC
	bo = gd
	goto au
bE:
	fX = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[3])))
	fY = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(fY)+72))
	if cF == 0 {
		goto bJ
	}
	fZ = m.T0[cF].(func(*base.Module, int32, int32) int32)(m, r, cE)
	a = m.M
	f = fZ
bK:
	if f == 0 {
		dX = r
		goto aa
	}
	cG = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cG {
		goto av
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cH
	if cH != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
av:
	bn = *(*int32)(unsafe.Add(a, uint32(f)+4))
	f1 = m.G27
	if bn != f1 {
		goto bL
	}
	cI = *(*int32)(unsafe.Add(a, uint32(f)))
	if cI <= 1073741823 {
		goto bM
	}
	n = f
	goto l
bJ:
	f0 = m.Env.PyObject_GetAttr(m, r, cE)
	a = m.M
	f = f0
	goto bK
bL:
	f2 = m.G28
	if bn != f2 {
		goto bN
	}
	f3 = m.G28
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+44))
	f5 = m.T0[f4].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	aC = f5
aw:
	if aC != 0 {
		goto bI
	}
	cK = f
	goto bF
bM:
	cJ = cI + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = cJ
	aD = f
	bo = cJ
	goto au
bN:
	f6 = m.G29
	if bn == f6 {
		f7 = m.G29
		f8 = *(*int32)(unsafe.Add(a, uint32(f7)+44))
		f9 = m.T0[f8].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		aC = f9
		goto aw
	}
	ga = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[10])))
	gc = m.Env.PyObject_Format(m, f, gb)
	a = m.M
	aC = gc
	goto aw
bs:
	c2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c2 == 0 {
		goto bO
	}
	gm = m.G16
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	gp = m.Env.PyErr_GivenExceptionMatches(m, c2, gn)
	a = m.M
	if gp == 0 {
		goto ac
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bO:
	c3 = Fn272(m, bq)
	a = m.M
	if c3 == 0 {
		goto ac
	}
	j = c3
	goto aj
bt:
	c6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c6 == 0 {
		goto bP
	}
	gs = m.G16
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	gu = m.Env.PyErr_GivenExceptionMatches(m, c6, gt)
	a = m.M
	if gu == 0 {
		goto ae
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bP:
	c7 = Fn272(m, br)
	a = m.M
	if c7 == 0 {
		goto ae
	}
	o = c7
	goto ak
bu:
	da = m.Env.PyErr_Occurred(m)
	a = m.M
	if da == 0 {
		goto bQ
	}
	gx = m.G16
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	gz = m.Env.PyErr_GivenExceptionMatches(m, da, gy)
	a = m.M
	if gz == 0 {
		goto af
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bQ:
	db = Fn272(m, bs)
	a = m.M
	if db == 0 {
		goto af
	}
	E = db
	goto al
bv:
	bt = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(o)+12))
	dc = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < dc {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = dc + 1
bR:
	dd = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < dd {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = dd + 1
bS:
	de = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < de {
		goto ax
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = df
	if df != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ax:
	dg = 2
	F = bu
	dh = b + 64
	P = bt
	goto bw
bz:
	ad = 548
	Q = m.Env.PyList_New(m, int32(1))
	a = m.M
	if Q == 0 {
		aE = 0
		u = bv
		al = O
		v = aE
		w = aE
		am = ad
		x = aE
		y = aE
		z = j
		goto c
	}
	gD = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	*(*int32)(unsafe.Add(a, uint32(gD))) = bv
	gE = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gF = m.G21
	if gE == gF {
		goto bT
	}
	t = 0
	H = j
	aF = b7
	aG = -2147483646
O:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	dz = 0
	ag = Fn255(m, H, aF, aG, dz)
	a = m.M
	if t == dz {
		goto P
	}
	dA = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dA {
		goto P
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dB
	if dB != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
P:
	dC = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dC {
		goto ay
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dD
	if dD != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ay:
	dE = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dE {
		goto az
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dF
	if dF != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
az:
	ah = 0
	if ag == ah {
		ai = ah
		aj = ad
		goto d
	}
	dG = 0
	Fn304(m, ag, dG, dG, N)
	a = m.M
	dH = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dH {
		ai = ah
		aj = ad
		goto d
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dI
	if dI != 0 {
		ai = ah
		aj = ad
		goto d
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	ai = ah
	aj = ad
	goto d
bT:
	ae = *(*int32)(unsafe.Add(a, uint32(j)+8))
	af = *(*int32)(unsafe.Add(a, uint32(j)+12))
	dv = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dv {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = dv + 1
bU:
	dw = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dw {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = dw + 1
bV:
	bx = 3
	by = b + 64
	dx = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dx {
		t = af
		H = ae
		aF = by
		aG = bx
		goto O
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dy
	if dy != 0 {
		t = af
		H = ae
		aF = by
		aG = bx
		goto O
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	t = af
	H = ae
	aF = by
	aG = bx
	goto O
ag:
	gJ = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[12])))
	gK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(gK)+64))
	if dK == 0 {
		goto bW
	}
	gL = m.G1
	gM = m.Env.Py_EnterRecursiveCall(m, gL+11065)
	a = m.M
	if gM != 0 {
		goto aA
	}
	dL = m.T0[dK].(func(*base.Module, int32, int32, int32) int32)(m, d, dJ, R)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dL != 0 {
		dN = dL
		goto aB
	}
	gN = m.Env.PyErr_Occurred(m)
	a = m.M
	if gN != 0 {
		goto aA
	}
	gO = m.G1
	gP = m.G19
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	m.Env.PyErr_SetString(m, gQ, gO+43629)
	a = m.M
aA:
	dM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dM
	aI = h
	aJ = dM
	goto r
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = h
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aH
	gI = m.G11
	bA = Fn255(m, gI, b+92, -2147483647, aH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bA
	if bA == aH {
		aI = h
		aJ = aH
		goto r
	}
	R = bA
	goto ag
aB:
	dO = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dO {
		goto aC
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dP
	if dP != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aC:
	dQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dQ
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dQ
	A = dN
	I = h
	goto i
bW:
	bB = m.Env.PyObject_Call(m, d, dJ, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bB
	if bB == 0 {
		goto a0
	}
	dN = bB
	goto aB
aX:
	bK = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < ee {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = ee + 1
bX:
	ao = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if ao != 0 {
		goto bY
	}
	bL = 0
aD:
	ap = bL
	aq = bK
	eh = s
	goto aY
bY:
	ef = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ef {
		bL = ao
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = ef + 1
	bL = ao
	goto aD
}
func Fn841(m *base.Module) int32 {
	a := m.M
	var aT, b, W, c, D, aU, aV, aW, aX, X, E, aY, aZ, a0, a1, Y int32
	var F, a2, a3, a4, a5, Z, G, a6, a7, a8, a9, aa, H, ba, bb, bc int32
	var bd, ab, I, be, bf, bg, bh, ac, J, bi, bj, bk, bl, ad, K, bm int32
	var bn, bo, bp, ae, L, bq, br, bs, bt, af, N, bu, bv, bw, bx, ag int32
	var O, by, bz, bA, bB, ah, j, bC, bD, bE, bF, bG, T, bH, bI, P int32
	var bJ, bK, bL, ai, q, bM, bN, bO, bP, bQ, bR, bS, bT, bU, aj, h int32
	var bV, bW, bX, bY, bZ, b0, b1, b2, b3, ak, b4, b5, b6, b7, b8, al int32
	var l, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, am, y, ck, cl int32
	var cm, cn, co, cp, an, k, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz int32
	var cA, ao, o, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, ap, n, cL int32
	var cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, aq, z, cW, cX, cY, cZ int32
	var c0, ar, u, c1, c2, c3, c4, c5, c6, c7, c8, as, v, c9, da, db int32
	var dc, dd, de, df, at, A, dg, dh, di, dj, dk, dl, au, Q, dm, dn int32
	var do, dp, av, e, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB int32
	var dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, aw, i, dP int32
	var dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, ax int32
	var g, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej int32
	var ek, el, em, ay, r, en, eo, ep, eq, er, es, et, eu, ev, az, f int32
	var ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL int32
	var eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, aA, w, eW, eX, eY, eZ int32
	var e0, e1, e2, aB, B, e3, e4, e5, e6, aC, d, e7, e8, e9, fa, fb int32
	var fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr int32
	var fs, ft, aD, fu, fv, fw, fx, aE, s, fy, fz, fA, fB, fC, aF, fD int32
	var fE, fF, aG, p, fG, fH, fI, fJ, fK, fL, aH, fM, fN, fO, aI, t int32
	var fP, fQ, fR, fS, fT, fU, fV, fW, aJ, x, fX, fY, fZ, aK, f0, f1 int32
	var f2, aL, R, f3, f4, f5, f6, aM, C, f7, f8, f9, ga, gb, aN, aO int32
	var aP, U, aQ, V, aR, aS, S int32
	var gc, gd, ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs int64
	var gt, gu, gv, gw, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI int64
	var gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY int64
	var gZ, g0, g1, g2, g3 int64
	aT = m.G0
	b = aT - 416
	m.G0 = b
	W = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		S = W
		goto b
	}
	D = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = aU
	gc = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = gc
	aV = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[15])))
	aW = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[16])))
	aX = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[17])))
	X = Fn869(m, b+296, b+304, aV, aW, aX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[18]))) = X
	if X == 0 {
		goto a
	}
	E = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = aY
	gd = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gd
	aZ = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[15])))
	a0 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[16])))
	a1 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[21])))
	Y = Fn869(m, b+288, b+304, aZ, a0, a1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[22]))) = Y
	if Y == 0 {
		goto a
	}
	F = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = a2
	ge = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ge
	a3 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[15])))
	a4 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[16])))
	a5 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[25])))
	Z = Fn869(m, b+280, b+304, a3, a4, a5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[26]))) = Z
	if Z == 0 {
		goto a
	}
	G = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = a6
	gf = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = gf
	a7 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[15])))
	a8 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[16])))
	a9 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[29])))
	aa = Fn869(m, b+272, b+304, a7, a8, a9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[30]))) = aa
	if aa == 0 {
		goto a
	}
	H = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = ba
	gg = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = gg
	bb = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[15])))
	bc = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[16])))
	bd = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[32])))
	ab = Fn869(m, b+264, b+304, bb, bc, bd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[33]))) = ab
	if ab == 0 {
		goto a
	}
	I = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = be
	gh = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = gh
	bf = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[15])))
	bg = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[16])))
	bh = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[32])))
	ac = Fn869(m, b+256, b+304, bf, bg, bh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[35]))) = ac
	if ac == 0 {
		goto a
	}
	J = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bi
	gi = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = gi
	bj = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[15])))
	bk = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[16])))
	bl = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[38])))
	ad = Fn869(m, b+248, b+304, bj, bk, bl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[39]))) = ad
	if ad == 0 {
		goto a
	}
	K = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bm
	gj = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = gj
	bn = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[15])))
	bo = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[16])))
	bp = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[42])))
	ae = Fn869(m, b+240, b+304, bn, bo, bp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[43]))) = ae
	if ae == 0 {
		goto a
	}
	L = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bq
	gk = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = gk
	br = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[15])))
	bs = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[46])))
	bt = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[47])))
	af = Fn869(m, b+232, b+304, br, bs, bt, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[48]))) = af
	if af == 0 {
		goto a
	}
	N = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bu
	gl = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = gl
	bv = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[15])))
	bw = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[46])))
	bx = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[50])))
	ag = Fn869(m, b+224, b+304, bv, bw, bx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[51]))) = ag
	if ag == 0 {
		goto a
	}
	O = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = by
	gm = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = gm
	bz = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[15])))
	bA = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[46])))
	bB = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[50])))
	ah = Fn869(m, b+216, b+304, bz, bA, bB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[53]))) = ah
	if ah == 0 {
		goto a
	}
	j = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = bG
	T = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = T
	bH = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = bI
	P = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = P
	gn = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = base.I64_rotl(gp, int64(32))
	bJ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[15])))
	bK = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[62])))
	bL = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[63])))
	ai = Fn869(m, b+208, b+304, bJ, bK, bL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[64]))) = ai
	if ai == 0 {
		goto a
	}
	q = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = bR
	gq = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = gq
	bS = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[15])))
	bT = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[71])))
	bU = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[72])))
	aj = Fn869(m, b+200, b+304, bS, bT, bU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[73]))) = aj
	if aj == 0 {
		goto a
	}
	h = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = bY
	gr = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gr
	bZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = b3
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = ak
	b4 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = b4
	gs = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+356)) = gs
	b5 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = ak
	gt = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = gt
	b6 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[15])))
	b7 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[89])))
	b8 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[90])))
	al = Fn869(m, b+192, b+304, b6, b7, b8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[91]))) = al
	if al == 0 {
		goto a
	}
	l = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = ca
	gu = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = gu
	cb = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = cg
	gv = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gv
	ch = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[15])))
	ci = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[94])))
	cj = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[95])))
	am = Fn869(m, b+184, b+304, ch, ci, cj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[96]))) = am
	if am == 0 {
		goto a
	}
	y = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = cm
	gw = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gw
	cn = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[15])))
	co = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[100])))
	cp = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[101])))
	an = Fn869(m, b+176, b+304, cn, co, cp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[102]))) = an
	if an == 0 {
		goto a
	}
	k = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = cs
	gx = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+316)) = gx
	ct = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = cx
	gy = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gz
	cy = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[15])))
	cz = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[67])))
	cA = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[109])))
	ao = Fn869(m, b+168, b+304, cy, cz, cA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[110]))) = ao
	if ao == 0 {
		goto a
	}
	o = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[15])))
	cJ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[112])))
	cK = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[113])))
	gA = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gA
	ap = Fn869(m, b+160, b+304, cI, cJ, cK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[115]))) = ap
	if ap == 0 {
		goto a
	}
	n = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[15])))
	cU = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[121])))
	cV = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[122])))
	gB = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gB
	aq = Fn869(m, b+152, b+304, cT, cU, cV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[124]))) = aq
	if aq == 0 {
		goto a
	}
	z = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = cX
	gC = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = base.I64_rotl(gD, int64(32))
	cY = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[15])))
	cZ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[127])))
	c0 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[128])))
	ar = Fn869(m, b+144, b+304, cY, cZ, c0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[129]))) = ar
	if ar == 0 {
		goto a
	}
	u = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = c5
	gE = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gE
	c6 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[15])))
	c7 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[133])))
	c8 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[134])))
	as = Fn869(m, b+136, b+304, c6, c7, c8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[135]))) = as
	if as == 0 {
		goto a
	}
	v = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = da
	db = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = dc
	gF = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gF
	dd = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[15])))
	de = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[137])))
	df = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[138])))
	at = Fn869(m, b+128, b+304, dd, de, df, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[139]))) = at
	if at == 0 {
		goto a
	}
	A = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = di
	gG = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gG
	dj = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[15])))
	dk = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[141])))
	dl = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[142])))
	au = Fn869(m, b+120, b+304, dj, dk, dl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[143]))) = au
	if au == 0 {
		goto a
	}
	Q = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = dm
	gH = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gH
	dn = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[15])))
	do = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[145])))
	dp = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[146])))
	av = Fn869(m, b+112, b+304, dn, do, dp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[147]))) = av
	if av == 0 {
		goto a
	}
	e = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = dB
	gI = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gI
	dC = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = dH
	gJ = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = gJ
	dI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[159])))
	dN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[160])))
	dO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[15])))
	gK = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gK
	aw = Fn869(m, b+104, b+304, dO, dN, dM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[162]))) = aw
	if aw == 0 {
		goto a
	}
	i = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = dR
	gL = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+316)) = gL
	dS = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = d1
	gM = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gM
	d2 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[15])))
	d3 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[167])))
	d4 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[168])))
	ax = Fn869(m, b+96, b+304, d2, d3, d4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[169]))) = ax
	if ax == 0 {
		goto a
	}
	g = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = eh
	gN = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+356)) = gN
	ei = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = ej
	gO = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gO
	ek = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[15])))
	el = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[176])))
	em = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[177])))
	ay = Fn869(m, b+88, b+304, ek, el, em, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[178]))) = ay
	if ay == 0 {
		goto a
	}
	r = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = er
	es = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = es
	gP = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gP
	et = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[15])))
	eu = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[183])))
	ev = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[184])))
	az = Fn869(m, b+80, b+304, et, eu, ev, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[185]))) = az
	if az == 0 {
		goto a
	}
	f = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = eF
	eG = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = eH
	gQ = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[187])))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gQ
	eI = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[197])))
	eU = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[198])))
	eV = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[15])))
	gR = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[199])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gR
	aA = Fn869(m, b+72, b+304, eV, eU, eT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[200]))) = aA
	if aA == 0 {
		goto a
	}
	w = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = eZ
	gS = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[202])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gS
	e0 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[15])))
	e1 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[203])))
	e2 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[204])))
	aB = Fn869(m, b+64, b+304, e0, e1, e2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[205]))) = aB
	if aB == 0 {
		goto a
	}
	B = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = e3
	gT = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+308)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+316)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[207])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gV
	e4 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[15])))
	e5 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[208])))
	e6 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[209])))
	aC = Fn869(m, b+56, b+304, e4, e5, e6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[210]))) = aC
	if aC == 0 {
		goto a
	}
	d = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = fc
	fd = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = fi
	fj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = fn
	fo = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = fo
	fp = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = fq
	fr = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = ft
	aD = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = aD
	fu = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = fu
	fv = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[216])))
	fw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[217])))
	fx = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[15])))
	gW = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[218])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gW
	aE = Fn869(m, b+48, b+304, fx, fw, fv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[219]))) = aE
	if aE == 0 {
		goto a
	}
	s = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = fz
	fA = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = fB
	fC = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = fC
	aF = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = aF
	gX = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[222])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gX
	fD = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[15])))
	fE = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[223])))
	fF = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[224])))
	aG = Fn869(m, b+40, b+304, fD, fE, fF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[225]))) = aG
	if aG == 0 {
		goto a
	}
	p = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = fG
	fH = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = fH
	fI = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = fI
	fJ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = fJ
	fK = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = fK
	fL = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = fL
	aH = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = aH
	fM = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[15])))
	fN = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[228])))
	fO = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[229])))
	gY = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[230])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gY
	aI = Fn869(m, b+32, b+304, fM, fN, fO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[231]))) = aI
	if aI == 0 {
		goto a
	}
	t = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = fP
	gZ = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[233])))
	*(*int64)(unsafe.Add(a, uint32(b)+308)) = gZ
	fQ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = fR
	fS = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = fT
	g0 = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[238])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g0
	fU = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[15])))
	fV = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[239])))
	fW = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[240])))
	aJ = Fn869(m, b+24, b+304, fU, fV, fW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[241]))) = aJ
	if aJ == 0 {
		goto a
	}
	x = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = fZ
	aK = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = aK
	g1 = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[242])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g1
	f0 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[15])))
	f1 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[243])))
	f2 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[244])))
	aL = Fn869(m, b+16, b+304, f0, f1, f2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[245]))) = aL
	if aL == 0 {
		goto a
	}
	R = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = f3
	g2 = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[246])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g2
	f4 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[15])))
	f5 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[247])))
	f6 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[248])))
	aM = Fn869(m, b+8, b+304, f4, f5, f6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[249]))) = aM
	if aM == 0 {
		goto a
	}
	C = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = f7
	f8 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = f8
	g3 = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[252])))
	*(*int64)(unsafe.Add(a, uint32(b))) = g3
	f9 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[15])))
	ga = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[253])))
	gb = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[254])))
	aN = Fn869(m, b, b+304, f9, ga, gb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[255]))) = aN
	if aN == 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aO {
		S = 0
		goto b
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aP
	U = 0
	if aP == U {
		aS = U
		goto c
	}
	S = U
b:
	m.G0 = b + 416
	return S
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	S = aS
	goto b
a:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aQ {
		S = W
		goto b
	}
	V = -1
	aR = aQ + V
	*(*int32)(unsafe.Add(a, uint32(c))) = aR
	if aR != 0 {
		S = V
		goto b
	}
	aS = V
	goto c
}
func Fn1970(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d0, b, aZ, d1, az, aA, a0, aB, d2, d3, a1, d4, Y, a2, aC, d5 int32
	var Z, d6, d7, d8, aa, a3, a4, aD, a5, d9, ab, a6, d, c, a7, a8 int32
	var a9, ba, ea, aE, eb, P, bb, ac, ec, ed, ee, ad, bc, bd, be, bf int32
	var ef, eg, eh, ei, ej, bg, bh, s, ek, bi, el, bj, em, en, r, eo int32
	var bk, bl, ep, eq, ae, af, bm, bn, bo, bp, Q, E, bq, br, er, es int32
	var et, eu, bs, F, bt, bu, bv, bw, bx, ev, by, bz, bA, ew, ex, ey int32
	var bB, G, ez, bC, eA, eB, bD, aF, eC, bE, bF, eD, eE, eF, eG, eH int32
	var eI, eJ, eK, bG, bH, eL, l, eM, eN, bI, bJ, bK, bL, bM, bN, bO int32
	var eO, eP, bP, aG, eQ, bQ, bR, eR, eS, eT, eU, eV, eW, eX, eY, bS int32
	var R, eZ, aH, y, e0, bT, aI, bU, aJ, bV, e1, z, j, k, bW, bX int32
	var e2, e3, A, bY, bZ, e4, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9 int32
	var ca, aK, e5, cb, e6, ag, ah, B, x, e7, cc, e8, e9, fa, fb, fc int32
	var aL, fd, cd, aM, ce, fe, cf, aN, cg, ff, fg, aO, ch, ci, fh, cj int32
	var ck, fi, cl, fj, fk, n, fl, cm, cn, fm, fn, S, co, aP, cp, cq int32
	var cr, fo, cs, ct, ai, cu, cv, cw, aj, cx, cy, cz, ak, cA, cB, cC int32
	var al, cD, cE, cF, cG, cH, cI, cJ, cK, i, fp, cL, C, fq, fr, cM int32
	var cN, cO, cP, cQ, fs, ft, cR, aQ, fu, cS, cT, fv, fw, fx, fy, fz int32
	var fA, fB, fC, cU, cV, fD, o, fE, cW, aR, fF, cX, T, fG, H, cY int32
	var cZ, fH, fI, fJ, fK, fL, fM, c0, fN, c1, c2, c3, c4, c5, fO, aS int32
	var c6, c7, c8, c9, I, da, db, dc, dd, de, t, u, df, am, dg, dh int32
	var di, dj, U, dk, dl, p, fP, an, J, dm, aT, fQ, fR, dn, V, fS int32
	var K, do, dp, fT, dq, dr, ds, fU, q, dt, du, dv, dw, fV, fW, aU int32
	var dx, aV, dy, dz, dA, dB, fX, fY, dC, fZ, f0, f1, dD, e, f, g int32
	var h, dE, ao, ap, aq, ar, as, dF, dG, L, v, N, O, at, dH, dI int32
	var dJ, dK, au, dL, dM, f2, aW, dN, dO, f3, aX, av, aY, aw, dP, D int32
	var w, ax, dQ, dR, ay, dS, dT, W, X int32
	var f4, f5, f6, dU, dV, f7, f8, dW, dX, f9, ga, dY, dZ int64
	var gb, gc, gd float64
	_, _, _, _ = d8, ee, fM, f1
	d0 = m.G0
	b = d0 - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	aZ = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d1
	f4 = *(*int64)(unsafe.Add(a, uint32(aZ)+uint32(_consts[257])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f4
	if l3 == 0 {
		goto G
	}
	az = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if az < 0 {
		goto m
	}
	if az == 0 {
		goto G
	}
	switch l2 {
	case 0:
		goto H
	case 1:
		goto ak
	default:
	}
al:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ac + 53048
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ac + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ac + 104833
	ec = m.G12
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = m.Env.PyErr_Format(m, ed, ac+104287, b+32)
	a = m.M
h:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ad == 0 {
		goto n
	}
	bc = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bc {
		goto n
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bd
	if bd != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
n:
	be = m.G1
	Fn1817(m, be+52991, 141, be+1609)
	a = m.M
	W = 0
	X = b
i:
	m.G0 = X + 128
	return W
j:
	ax = *(*int32)(unsafe.Add(a, uint32(w)+96))
	if ax == 0 {
		goto o
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dQ {
		goto o
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dR
	if dR != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
o:
	ay = *(*int32)(unsafe.Add(a, uint32(w)+100))
	if ay == 0 {
		W = D
		X = w
		goto i
	}
	dS = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dS {
		W = D
		X = w
		goto i
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dT
	if dT != 0 {
		W = D
		X = w
		goto i
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	W = D
	X = w
	goto i
I:
	if 1073741823 < aY {
		D = av
		w = aw
		goto j
	}
	dP = aY + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = dP
	if dP != 0 {
		D = av
		w = aw
		goto j
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	D = av
	w = aw
	goto j
J:
	f3 = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = aW
	av = dN
	aY = f3
	aw = dO
	goto I
c:
	at = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if at == 0 {
		goto p
	}
	dH = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dH {
		goto p
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dI
	if dI != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
p:
	if v == 0 {
		goto q
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dJ {
		goto q
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dK
	if dK != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
q:
	au = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if au == 0 {
		goto r
	}
	dL = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dL {
		goto r
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dM
	if dM != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
r:
	f2 = m.G1
	Fn1817(m, f2+52991, N, O)
	a = m.M
	aW = L
	dN = 0
	dO = b
	goto J
K:
	dF = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dF {
		L = ao
		v = aq
		N = ar
		O = as
		goto c
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dG
	if dG != 0 {
		L = ao
		v = aq
		N = ar
		O = as
		goto c
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	L = ao
	v = aq
	N = ar
	O = as
	goto c
a:
	dE = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if dE == 0 {
		L = e
		v = f
		N = g
		O = h
		goto c
	}
	ao = e
	ap = dE
	aq = f
	ar = g
	as = h
	goto K
s:
	ek = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[258])))
	el = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(el)+72))
	if bj == 0 {
		goto am
	}
	em = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, s, bi)
	a = m.M
	r = em
an:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = r
	eo = m.G1
	if r != 0 {
		goto ao
	}
	e = c
	f = s
	g = 145
	h = eo + 1609
	goto a
ap:
	bf = m.Env.PyErr_Occurred(m)
	a = m.M
	if bf == 0 {
		goto L
	}
	ef = m.G1
	eg = m.G16
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = m.Env.PyErr_GivenExceptionMatches(m, bf, eh)
	a = m.M
	if ei != 0 {
		goto aq
	}
	bh = ef + 1609
ar:
	e = c
	f = 0
	g = 145
	h = bh
	goto a
t:
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a8 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a8 + 1
as:
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a9
	ba = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[259])))
	aE = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[260])))
	eb = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, ea, aE, eb)
	a = m.M
	if P == a9 {
		goto ap
	}
	bb = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bb {
		s = P
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bb + 1
	s = P
	goto s
G:
	if l2 != 1 {
		goto al
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	a5 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < a5 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = a5 + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aD
	d9 = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[261])))
	a6 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < a6 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = a6 + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ab
	d = ab
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aa == 0 {
		goto h
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < a3 {
		goto h
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = a4
	if a4 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	goto h
H:
	aB = 0
	d2 = m.G1
	d3 = Fn1956(m, l3, l1+l2<<2, b+104, aB, b+96, l2, az, d2+53048, aB)
	a = m.M
	if d3 < aB {
		goto m
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if a1 != 0 {
		aC = a1
		goto av
	}
	d4 = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[261])))
	a2 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < a2 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = a2 + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Y
	aC = Y
av:
	if l2 != 0 {
		d = aC
		goto t
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if d5 != 0 {
		d = aC
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z + 53048
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Z + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Z + 104833
	d6 = m.G12
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = m.Env.PyErr_Format(m, d7, Z+104287, b+64)
	a = m.M
	goto m
ak:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < a0 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = a0 + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aA
	goto H
L:
	ej = m.G1
	bg = Fn1820(m, aE)
	a = m.M
	if bg != 0 {
		s = bg
		goto s
	}
	bh = ej + 1609
	goto ar
aq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto L
am:
	en = m.Env.PyObject_GetAttr(m, s, bi)
	a = m.M
	r = en
	goto an
ao:
	bk = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bk {
		goto M
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bl
	if bl != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
M:
	ep = *(*int32)(unsafe.Add(a, uint32(r)+4))
	eq = m.G21
	if ep == eq {
		goto ay
	}
	Q = r
	E = 0
	bq = b + 108
	br = -2147483646
az:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = E
	er = m.G42
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = es
	et = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eu
	bs = 0
	F = Fn1810(m, Q, bq, br, bs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = F
	if E == bs {
		goto u
	}
	bt = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bt {
		goto u
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bu
	if bu != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
u:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bw {
		goto N
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bx
	if bx != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	ev = m.G1
	if F != 0 {
		goto aA
	}
	e = c
	f = bv
	g = 145
	h = ev + 1609
	goto a
ay:
	ae = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bm {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bm + 1
aB:
	bn = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bn {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bn + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = af
	bo = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bo {
		goto O
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bp
	if bp != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
O:
	Q = af
	E = ae
	bq = b + 104
	br = 3
	goto az
aA:
	by = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < by {
		goto P
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bz
	if bz != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
P:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bA
	ew = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(ew)+87)))
	if ex&16 == bA {
		goto Q
	}
	ey = m.G1
	bB = m.Env.PyObject_Size(m, c)
	a = m.M
	if bB != -1 {
		goto aD
	}
	dD = ey + 1609
aE:
	e = c
	f = 0
	g = 146
	h = dD
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = p
	fP = m.G1
	an = 0
	J = 148
	if p != 0 {
		goto aF
	}
	e = c
	f = an
	g = J
	h = fP + 1609
	goto a
e:
	df = *(*int32)(unsafe.Add(a, uint32(R)+92))
	am = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(df))) = z
	if am == 0 {
		goto v
	}
	dg = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dg {
		goto v
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dh
	if dh != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
v:
	if j == 0 {
		goto w
	}
	di = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < di {
		goto w
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dj
	if dj != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	U = 0
	if k == U {
		e = c
		f = U
		g = t
		h = u
		goto a
	}
	dk = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dk {
		e = c
		f = U
		g = t
		h = u
		goto a
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dl
	if dl != 0 {
		e = c
		f = U
		g = t
		h = u
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	e = c
	f = U
	g = t
	h = u
	goto a
b:
	fp = m.G1
	cL = m.Env.PyObject_Size(m, i)
	a = m.M
	if cL != -1 {
		goto aG
	}
	e = i
	f = 0
	g = 153
	h = fp + 1609
	goto a
R:
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	i = cK
	goto b
k:
	cj = m.G1
	Fn1817(m, cj+52991, ag, ah)
	a = m.M
	Fn1959(m, R, b+116, b+120, b+124)
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[263])))
	fi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(fi)+72))
	if cl == 0 {
		goto aH
	}
	fj = m.T0[cl].(func(*base.Module, int32, int32) int32)(m, c, ck)
	a = m.M
	n = fj
aI:
	fl = m.G1
	cm = 152
	if n != 0 {
		goto aJ
	}
	t = cm
	u = fl + 1609
	goto e
aK:
	ch = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bQ != 0 {
		goto aL
	}
	ci = ch
aM:
	fh = m.Env.PyLong_FromLong(m, ci+-3)
	a = m.M
	p = fh
	goto d
Q:
	if F != 0 {
		goto aN
	}
	bS = 145
aO:
	R = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eZ = *(*int32)(unsafe.Add(a, uint32(R)+92))
	aH = eZ
aP:
	y = *(*int32)(unsafe.Add(a, uint32(aH)))
	if y == 0 {
		goto aQ
	}
	e0 = m.G5
	if y != e0 {
		goto aR
	}
aQ:
	bT = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	if bT != 0 {
		aH = bT
		goto aP
	}
	aI = 0
	z = aI
	j = aI
	k = aI
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bW {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bW + 1
aT:
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bX
	e2 = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	A = m.Env.PyObject_VectorcallMethod(m, e3, b+104, int32(-2147483647), bX)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bY {
		goto S
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bZ
	if bZ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
S:
	e4 = m.G1
	b0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b0
	if A == b0 {
		goto aU
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b1 {
		goto T
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b2
	if b2 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
T:
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b3
	if j == b3 {
		goto x
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b4 {
		goto x
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b5
	if b5 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
x:
	if z == 0 {
		goto y
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b6 {
		goto y
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b7
	if b7 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
y:
	if k == 0 {
		i = A
		goto b
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b8 {
		i = A
		goto b
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b9
	if b9 == 0 {
		cK = A
		goto R
	}
	i = A
	goto b
aD:
	G = m.Env.PyLong_FromSsize_t(m, bB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = G
	ez = m.G1
	if G == 0 {
		L = c
		v = 0
		N = 146
		O = ez + 1609
		goto c
	}
	bC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eA = m.G28
	eB = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[265])))
	if bC != eA {
		goto aV
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aF&1 == 0 {
		goto aW
	}
	eC = m.Env.PyLong_FromLong(m, int32(-2))
	a = m.M
	l = eC
f:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l
	eM = m.G1
	if l != 0 {
		goto aX
	}
	e = c
	f = 0
	g = 146
	h = eM + 1609
	goto a
aY:
	bG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bE != 0 {
		goto aZ
	}
	bH = bG
a0:
	eL = m.Env.PyLong_FromLong(m, bH+-2)
	a = m.M
	l = eL
	goto f
aV:
	eI = m.G29
	if bC != eI {
		goto a1
	}
	gb = *(*float64)(unsafe.Add(a, uint32(d)+8))
	eJ = m.Env.PyFloat_FromDouble(m, base.F64_add(gb, float64(-2)))
	a = m.M
	l = eJ
	goto f
aW:
	bE = aF & 2
	bF = int32(uint32(aF) >> 3)
	if bF == 1 {
		goto aY
	}
	if bF != 2 {
		goto a2
	}
	f5 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	f6 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	dU = f5<<30 | f6
	if bE != 0 {
		goto a3
	}
	dV = dU
a4:
	eD = m.Env.PyLong_FromLongLong(m, dV+-2)
	a = m.M
	l = eD
	goto f
a2:
	eE = m.G28
	eF = *(*int32)(unsafe.Add(a, uint32(eE)+48))
	eG = *(*int32)(unsafe.Add(a, uint32(eF)+4))
	eH = m.T0[eG].(func(*base.Module, int32, int32) int32)(m, d, bD)
	a = m.M
	l = eH
	goto f
a3:
	dV = 0 - dU
	goto a4
a1:
	eK = m.Env.PyNumber_Subtract(m, d, bD)
	a = m.M
	l = eK
	goto f
aZ:
	bH = 0 - bG
	goto a0
aX:
	eN = m.G1
	bI = Fn1971(m, G, l)
	a = m.M
	if !(0 <= bI) {
		dD = eN + 1609
		goto aE
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bJ {
		goto U
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bK
	if bK != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	bL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bL {
		goto V
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bM
	if bM != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
V:
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bN
	if bI == bN {
		goto Q
	}
	bO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eO = m.G28
	eP = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[266])))
	if bO != eO {
		goto a5
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aG&1 == 0 {
		goto a6
	}
	eQ = m.Env.PyLong_FromLong(m, int32(-3))
	a = m.M
	p = eQ
	goto d
a5:
	eW = m.G29
	if bO != eW {
		goto a7
	}
	gc = *(*float64)(unsafe.Add(a, uint32(d)+8))
	eX = m.Env.PyFloat_FromDouble(m, base.F64_add(gc, float64(-3)))
	a = m.M
	p = eX
	goto d
a6:
	bQ = aG & 2
	bR = int32(uint32(aG) >> 3)
	if bR == 1 {
		goto aK
	}
	if bR != 2 {
		goto a8
	}
	f7 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	f8 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	dW = f7<<30 | f8
	if bQ != 0 {
		goto a9
	}
	dX = dW
ba:
	eR = m.Env.PyLong_FromLongLong(m, dX+-3)
	a = m.M
	p = eR
	goto d
a8:
	eS = m.G28
	eT = *(*int32)(unsafe.Add(a, uint32(eS)+48))
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+4))
	eV = m.T0[eU].(func(*base.Module, int32, int32) int32)(m, d, bP)
	a = m.M
	p = eV
	goto d
a9:
	dX = 0 - dW
	goto ba
a7:
	eY = m.Env.PyNumber_Subtract(m, d, bP)
	a = m.M
	p = eY
	goto d
aN:
	bS = 0
	goto aO
aR:
	bU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bU {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bU + 1
bb:
	aJ = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bV {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bV + 1
bc:
	e1 = m.Env.PyException_GetTraceback(m, y)
	a = m.M
	z = y
	j = aJ
	k = e1
	goto aS
aU:
	ca = 150
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aK
	e5 = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(R)+88))
	e6 = m.G12
	if cb == 0 {
		t = ca
		u = e5 + 1609
		goto e
	}
	if A != 0 {
		goto bd
	}
	ag = 150
be:
	if A != 0 {
		goto bf
	}
	ah = e4 + 1609
bg:
	B = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	x = *(*int32)(unsafe.Add(a, uint32(e6)))
	if B == x {
		goto k
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(e7)+84))
	if cc&67108864 == 0 {
		goto bh
	}
	e8 = Fn1964(m, B, x)
	a = m.M
	aO = e8
W:
	if aO != 0 {
		goto k
	}
	t = ag
	u = ah
	goto e
bd:
	ag = bS
	goto be
bf:
	ah = 0
	goto bg
bh:
	e9 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+84))
	if -1 < fa {
		goto l
	}
	if -1 < cc {
		goto l
	}
	fb = *(*int32)(unsafe.Add(a, uint32(B)+84))
	if fb&1073741824 == 0 {
		goto l
	}
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if fc&64 == 0 {
		goto l
	}
	aL = *(*int32)(unsafe.Add(a, uint32(B)+172))
	if aL == 0 {
		goto bi
	}
	fd = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	if 1 <= cd {
		goto bj
	}
	t = ca
	u = fd + 1609
	goto e
l:
	fg = m.Env.PyErr_GivenExceptionMatches(m, B, x)
	a = m.M
	aO = fg
	goto W
bi:
	aN = B
bk:
	if aN == 0 {
		goto bl
	}
	cg = *(*int32)(unsafe.Add(a, uint32(aN)+128))
	if cg == x {
		goto k
	}
	aN = cg
	goto bk
bj:
	aM = aL + 16
	ce = cd
bm:
	fe = *(*int32)(unsafe.Add(a, uint32(aM)))
	if fe == x {
		goto k
	}
	cf = ce + -1
	if cf != 0 {
		aM = aM + 4
		ce = cf
		goto bm
	}
	t = ag
	u = ah
	goto e
bl:
	ff = m.G18
	aO = base.B2i32(x == ff)
	goto W
aL:
	ci = 0 - ch
	goto aM
aH:
	fk = m.Env.PyObject_GetAttr(m, c, ck)
	a = m.M
	n = fk
	goto aI
aJ:
	cn = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cn {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = cn + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	fm = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = n
	S = m.Env.PyObject_VectorcallMethod(m, fn, b+104, int32(-2147483646), int32(0))
	a = m.M
	co = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < co {
		goto z
	}
	aP = co + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aP
	if aP != 0 {
		cq = aP
		goto bo
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	cp = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cp {
		goto z
	}
	cq = cp
bo:
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cr
	if cr != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
z:
	fo = m.G1
	if S == 0 {
		t = cm
		u = fo + 1609
		goto e
	}
	cs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cs {
		goto X
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ct
	if ct != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
X:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ai == 0 {
		goto A
	}
	cu = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cu {
		goto A
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cv
	if cv != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
A:
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cw
	aj = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aj == cw {
		goto B
	}
	cx = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cx {
		goto B
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cy
	if cy != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
B:
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cz
	ak = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ak == cz {
		goto C
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cA {
		goto C
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cB
	if cB != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
C:
	cC = *(*int32)(unsafe.Add(a, uint32(R)+92))
	al = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = z
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cD
	if al == cD {
		goto D
	}
	cE = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cE {
		goto D
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cF
	if cF != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
D:
	if j == 0 {
		goto E
	}
	cG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cG {
		goto E
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cH
	if cH != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
E:
	if k == 0 {
		i = S
		goto b
	}
	cI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cI {
		i = S
		goto b
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cJ
	if cJ != 0 {
		i = S
		goto b
	}
	cK = S
	goto R
aG:
	C = m.Env.PyLong_FromSsize_t(m, cL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = C
	fq = m.G1
	if C != 0 {
		goto bp
	}
	dd = 153
	de = fq + 1609
bq:
	L = i
	v = 0
	N = dd
	O = de
	goto c
bp:
	fr = m.G1
	cM = 0
	cN = Fn1971(m, C, d)
	a = m.M
	if !(cM <= cN) {
		ao = i
		ap = C
		aq = cM
		ar = 153
		as = fr + 1609
		goto K
	}
	cO = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cO {
		goto Y
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cP
	if cP != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	if cN != 0 {
		goto br
	}
	I = i
bs:
	da = *(*int32)(unsafe.Add(a, uint32(I)))
	if da <= 1073741823 {
		goto bt
	}
	D = I
	w = b
	goto j
Z:
	dd = 154
	de = dc
	goto bq
br:
	cQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fs = m.G28
	ft = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[267])))
	if cQ != fs {
		goto bu
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aQ&1 == 0 {
		goto bv
	}
	fu = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	o = fu
g:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = o
	fE = m.G1
	if o != 0 {
		goto bw
	}
	dc = fE + 1609
	goto Z
bx:
	cU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if cS != 0 {
		goto by
	}
	cV = cU
bz:
	fD = m.Env.PyLong_FromLong(m, cV+-1)
	a = m.M
	o = fD
	goto g
bu:
	fA = m.G29
	if cQ != fA {
		goto bA
	}
	gd = *(*float64)(unsafe.Add(a, uint32(d)+8))
	fB = m.Env.PyFloat_FromDouble(m, base.F64_add(gd, float64(-1)))
	a = m.M
	o = fB
	goto g
bv:
	cS = aQ & 2
	cT = int32(uint32(aQ) >> 3)
	if cT == 1 {
		goto bx
	}
	if cT != 2 {
		goto bB
	}
	f9 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	ga = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	dY = f9<<30 | ga
	if cS != 0 {
		goto bC
	}
	dZ = dY
bD:
	fv = m.Env.PyLong_FromLongLong(m, dZ+-1)
	a = m.M
	o = fv
	goto g
bB:
	fw = m.G28
	fx = *(*int32)(unsafe.Add(a, uint32(fw)+48))
	fy = *(*int32)(unsafe.Add(a, uint32(fx)+4))
	fz = m.T0[fy].(func(*base.Module, int32, int32) int32)(m, d, cR)
	a = m.M
	o = fz
	goto g
bC:
	dZ = 0 - dY
	goto bD
bA:
	fC = m.Env.PyNumber_Subtract(m, d, cR)
	a = m.M
	o = fC
	goto g
by:
	cV = 0 - cU
	goto bz
bw:
	cW = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(cW)+56))
	if aR == 0 {
		goto aa
	}
	fF = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	if fF == 0 {
		goto aa
	}
	cX = m.G5
	T = m.Env.PySlice_New(m, cX, o, cX)
	a = m.M
	if T == 0 {
		goto ab
	}
	fG = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	H = m.T0[fG].(func(*base.Module, int32, int32) int32)(m, i, T)
	a = m.M
	cY = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cY {
		goto ac
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cZ
	if cZ != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = H
	fH = m.G1
	if H != 0 {
		goto bE
	}
	c1 = 0
	c2 = fH + 1609
bF:
	e = i
	f = c1
	g = 154
	h = c2
	goto a
bE:
	c3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c3 {
		goto ad
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c4
	if c4 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ad:
	c5 = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[268])))
	aS = m.Env.PyNumber_Add(m, H, fO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aS
	if aS != 0 {
		goto bG
	}
	dc = c5 + 1609
	goto Z
ab:
	c0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c0
	fN = m.G1
	c1 = c0
	c2 = fN + 1609
	goto bF
aa:
	fI = *(*int32)(unsafe.Add(a, uint32(cW)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = fI
	fJ = m.G1
	fK = m.G12
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = m.Env.PyErr_Format(m, fL, fJ+61493, b)
	a = m.M
	goto ab
bG:
	c6 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < c6 {
		goto ae
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = c7
	if c7 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	c8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c8 {
		goto af
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c9
	if c9 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	I = aS
	goto bs
bt:
	db = da + 1
	*(*int32)(unsafe.Add(a, uint32(I))) = db
	aX = I
	av = I
	aY = db
	aw = b
	goto I
aF:
	dm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(dm)+56))
	if aT == 0 {
		goto ag
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	if fQ == 0 {
		goto ag
	}
	fR = m.G1
	dn = m.G5
	V = m.Env.PySlice_New(m, dn, p, dn)
	a = m.M
	if V != 0 {
		goto bH
	}
	e = c
	f = an
	g = J
	h = fR + 1609
	goto a
ag:
	fY = *(*int32)(unsafe.Add(a, uint32(dm)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fY
	dC = m.G1
	fZ = m.G12
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f1 = m.Env.PyErr_Format(m, f0, dC+61493, b+16)
	a = m.M
	e = c
	f = an
	g = J
	h = dC + 1609
	goto a
bH:
	fS = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	K = m.T0[fS].(func(*base.Module, int32, int32) int32)(m, c, V)
	a = m.M
	do = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < do {
		goto ah
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dp
	if dp != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ah:
	fT = m.G1
	if K == 0 {
		e = c
		f = an
		g = J
		h = fT + 1609
		goto a
	}
	dq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dq {
		goto ai
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dr
	if dr != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ai:
	ds = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[268])))
	q = m.Env.PyNumber_Add(m, K, fU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = q
	if q == 0 {
		e = c
		f = K
		g = J
		h = ds + 1609
		goto a
	}
	dt = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dt {
		goto aj
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = du
	if du != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aj:
	dv = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dv {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = dv + 1
bI:
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dw
	fV = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = q
	aU = m.Env.PyObject_VectorcallMethod(m, fW, b+104, int32(-2147483647), dw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aU
	dx = *(*int32)(unsafe.Add(a, uint32(q)))
	if dx < 1073741824 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
F:
	dB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dB
	fX = m.G1
	if aU != 0 {
		goto bK
	}
	e = c
	f = dB
	g = J
	h = fX + 1609
	goto a
bJ:
	aV = dx + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aV
	if aV == 0 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	dz = aV
bM:
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dA
	if dA != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto F
bL:
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	dy = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dy {
		goto F
	}
	dz = dy
	goto bM
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	aW = c
	dN = aU
	dO = b
	goto J
}
func Fn3357(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aI, eo, b, aJ, aK, aL, bj, aM, bk, aN, bl, aO, bm, aP, bn, ep int32
	var eq, bo, er, ai, bp, H, es, aQ, et, aR, eu, aS, ev, aj, bq, aT int32
	var aU, br, aV, bs, aW, bt, aX, bu, ew, ak, bv, V, ex, bw, bx, ey int32
	var ez, eA, f, eB, eC, eD, I, z, by, eE, bz, eF, x, al, eG, eH int32
	var eI, bA, A, eJ, eK, W, am, bB, bC, eL, eM, X, bD, bE, bF, bG int32
	var bH, bI, eN, aY, eO, Y, bJ, bK, eP, eQ, eR, bL, bM, q, eS, eT int32
	var aZ, a0, bN, bO, bP, bQ, Z, J, bR, bS, bT, i, bU, bV, bW, bX int32
	var bY, bZ, eU, eV, a1, l, b0, b1, a2, eW, eX, eY, b2, eZ, K, b3 int32
	var b4, b5, e0, e1, b6, an, e2, e3, ao, e4, e5, aa, ab, b7, b8, e6 int32
	var e7, e8, e9, fa, b9, fb, ca, fc, cb, fd, h, fe, a3, cc, ff, fg int32
	var cd, ce, r, o, c, cf, cg, ch, p, ci, cj, fh, ck, cl, ap, a4 int32
	var cm, k, cn, co, fi, fj, cp, cq, cr, a5, a6, aq, cs, e, ct, cu int32
	var cv, fk, fl, j, cw, cx, cy, cz, cA, fm, fn, ar, cB, cC, cD, cE int32
	var cF, cG, g, fo, fp, cH, fq, cI, cJ, cK, fr, cL, cM, fs, ft, cN int32
	var fu, cO, cP, fv, fw, cQ, cR, fx, cS, fy, cT, fz, cU, fA, fB, fC int32
	var fD, fE, fF, fG, fH, fI, fJ, fK, d, cV, cW, cX, cY, a7, cZ, s int32
	var fL, fM, c0, fN, as, a8, c1, c2, c3, c4, c5, ac, c6, c7, a9, ba int32
	var bb, fO, fP, c8, c9, da, db, dc, fQ, fR, B, dd, de, fS, fT, df int32
	var fU, at, bc, dg, dh, di, dj, dk, ad, dl, bd, be, bf, fV, fW, bg int32
	var dm, fX, fY, fZ, f0, bh, f1, f2, bi, au, dn, do, f3, f4, av, dp int32
	var dq, dr, ds, dt, du, dv, ae, L, N, O, P, dw, dx, dy, dz, dA int32
	var dB, dC, dD, t, u, v, w, dE, dF, af, ag, dG, dH, dI, dJ, C int32
	var D, E, F, G, dK, dL, dM, dN, dO, Q, R, S, T, U, dP, dQ int32
	var dR, dS, dT, dU, dV, dW, dX, dY, dZ, n, d0, y, aw, d1, d2, ax int32
	var d3, d4, ay, d5, d6, az, d7, d8, aA, d9, ea, aB, aC, f5, f6, f7 int32
	var aD, eb, ec, aE, ed, ee, aF, ef, eg, aG, eh, ei, aH, ej, ek, el int32
	var ah int32
	var em, f8, f9, ga int64
	var en float64
	_, _, _, _ = ex, eA, fI, f7
	aI = 0
	eo = m.G0
	b = eo - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aI
	em = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = em
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = em
	aJ = m.G1
	f8 = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[269])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[270])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[271])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ga
	if l3 == aI {
		goto H
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aK < 0 {
		goto o
	}
	if aK == 0 {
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
		goto L
	case 4:
		goto M
	case 5:
		goto ar
	default:
	}
as:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = V + 41756
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = V + 21920
	ex = base.B2i32(l2 < 4)
	if l2 < 4 {
		goto at
	}
	bw = V + 5130
au:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bw
	if l2 < 4 {
		goto av
	}
	bx = 5
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bx
	ey = m.G12
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = m.Env.PyErr_Format(m, ez, V+104287, b)
	a = m.M
i:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aE == 0 {
		goto p
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ed {
		goto p
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ee
	if ee != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
p:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aF == 0 {
		goto q
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ef {
		goto q
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = eg
	if eg != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
q:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aG == 0 {
		goto r
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eh {
		goto r
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ei
	if ei != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
r:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aH == 0 {
		goto s
	}
	ej = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ej {
		goto s
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ek
	if ek != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
s:
	el = m.G1
	Fn3081(m, el+41729, 2184, el+843)
	a = m.M
	ah = 0
j:
	m.G0 = b + 144
	return ah
o:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aD == 0 {
		goto i
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eb {
		goto i
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ec
	if ec != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	goto i
k:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 4
	aC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aC + 41756
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aC + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aC + 21920
	f5 = m.G12
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	f7 = m.Env.PyErr_Format(m, f6, aC+104287, b+48)
	a = m.M
	goto o
d:
	eB = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(b)+124))
	eD = *(*int32)(unsafe.Add(a, uint32(b)+120))
	I = *(*int32)(unsafe.Add(a, uint32(b)+116))
	z = *(*int32)(unsafe.Add(a, uint32(b)+112))
	by = 0
	eE = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[272])))
	bz = Fn3276(m, f, eE)
	a = m.M
	if by <= bz {
		goto ax
	}
	n = 2204
a:
	d0 = m.G1
	Fn3081(m, d0+41729, n, d0+843)
	a = m.M
	y = by
l:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aw == 0 {
		goto t
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < d1 {
		goto t
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = d2
	if d2 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
t:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ax == 0 {
		goto u
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < d3 {
		goto u
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = d4
	if d4 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
u:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ay == 0 {
		goto v
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < d5 {
		goto v
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = d6
	if d6 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
v:
	az = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if az == 0 {
		goto w
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < d7 {
		goto w
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = d8
	if d8 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
w:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aA == 0 {
		ah = y
		goto j
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < d9 {
		ah = y
		goto j
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ea
	if ea != 0 {
		ah = y
		goto j
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	ah = y
	goto j
H:
	switch l2 + -4 {
	case 0:
		aT = aI
		goto N
	case 1:
		goto ay
	default:
		goto as
	}
I:
	ep = m.G1
	eq = Fn3189(m, l3, l1+l2<<2, b+80, b+112, l2, aK, ep+41756)
	a = m.M
	if eq < 0 {
		goto o
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bo != 0 {
		H = bo
		goto az
	}
	er = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[273])))
	bp = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bp {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bp + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ai
	H = ai
az:
	if 3 < uint32(l2) {
		f = H
		goto d
	}
	es = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if es != 0 {
		goto aB
	}
	aB = l2
	goto k
J:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	bn = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bn {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bn + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aP
	goto I
K:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bm {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bm + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aO
	goto J
L:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bl {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bl + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aN
	goto K
M:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bk {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bk + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aM
	goto L
ar:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bj = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bj {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bj + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aL
	goto M
aB:
	aQ = l2 + 1
	if aQ == 4 {
		f = H
		goto d
	}
	et = *(*int32)(unsafe.Add(a, uint32(b+112+aQ<<2)))
	if et == 0 {
		aB = aQ
		goto k
	}
	aR = l2 + 2
	if aR == 4 {
		f = H
		goto d
	}
	eu = *(*int32)(unsafe.Add(a, uint32(b+112+aR<<2)))
	if eu == 0 {
		aB = aR
		goto k
	}
	aS = l2 + 3
	if aS == 4 {
		f = H
		goto d
	}
	ev = *(*int32)(unsafe.Add(a, uint32(b+112+aS<<2)))
	if ev == 0 {
		aB = aS
		goto k
	}
	f = H
	goto d
N:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	br = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < br {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = br + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bs {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bs + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bt {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bt + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	bu = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bu {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bu + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aX
	if aT != 0 {
		f = aT
		goto d
	}
	ew = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[273])))
	bv = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bv {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bv + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ak
	f = ak
	goto d
ay:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bq {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bq + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aj
	aT = aj
	goto N
at:
	bw = V + 5883
	goto au
av:
	bx = 4
	goto aw
ax:
	if bz == 0 {
		goto aN
	}
	eF = m.G1
	x = 2205
	al = m.Env.PyObject_Repr(m, f)
	a = m.M
	if al == 0 {
		n = x
		goto a
	}
	eG = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[274])))
	eH = *(*int32)(unsafe.Add(a, uint32(al)+4))
	eI = m.G27
	if eH == eI {
		A = al
		goto aO
	}
	bA = Fn3229(m, al, eG)
	a = m.M
	if bA == 0 {
		n = x
		goto a
	}
	A = bA
aO:
	eJ = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[275])))
	W = m.Env.PyUnicode_Concat(m, eK, A)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(A)))
	if W == 0 {
		goto aP
	}
	if 1073741823 < am {
		goto O
	}
	bB = am + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bB
	if bB != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
O:
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = W
	eL = m.G22
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	X = Fn3071(m, eM, b+84, -2147483647, bC)
	a = m.M
	bD = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bD {
		goto P
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bE
	if bE != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
P:
	if X == 0 {
		n = x
		goto a
	}
	bF = 0
	Fn3118(m, X, bF, bF)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bG {
		n = x
		goto a
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bH
	if bH != 0 {
		n = x
		goto a
	}
	dZ = X
aQ:
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
	n = x
	goto a
x:
	eS = *(*int32)(unsafe.Add(a, uint32(q)+4))
	eT = m.G21
	if eS == eT {
		goto aR
	}
	Z = q
	J = 0
	bR = b + 80 | 4
	bS = -2147483645
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eC
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eD
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	bT = 0
	i = Fn3071(m, Z, bR, bS, bT)
	a = m.M
	if J == bT {
		goto y
	}
	bU = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bU {
		goto y
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bV
	if bV != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
y:
	bW = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bW {
		goto Q
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bX
	if bX != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
Q:
	if i != 0 {
		goto aT
	}
	n = 2208
	goto a
aP:
	if 1073741823 < am {
		n = x
		goto a
	}
	bM = am + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bM
	if bM == 0 {
		dZ = A
		goto aQ
	}
	n = x
	goto a
aN:
	bI = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[276])))
	aY = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[277])))
	eO = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, eN, aY, eO)
	a = m.M
	if Y == 0 {
		goto aU
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bJ {
		q = Y
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bJ + 1
	q = Y
	goto x
aU:
	bK = m.Env.PyErr_Occurred(m)
	a = m.M
	if bK == 0 {
		goto R
	}
	eP = m.G16
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	eR = m.Env.PyErr_GivenExceptionMatches(m, bK, eQ)
	a = m.M
	if eR != 0 {
		goto aV
	}
	n = 2208
	goto a
R:
	bL = Fn3084(m, aY)
	a = m.M
	if bL != 0 {
		q = bL
		goto x
	}
	n = 2208
	goto a
aV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto R
aR:
	aZ = *(*int32)(unsafe.Add(a, uint32(q)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < bN {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = bN + 1
aW:
	bO = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bO {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bO + 1
aX:
	bP = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bP {
		goto S
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bQ
	if bQ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
S:
	Z = aZ
	J = a0
	bR = b + 80
	bS = 4
	goto aS
aT:
	bY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bY {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bY + 1
aY:
	bZ = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	a1 = 0
	l = m.Env.PyObject_VectorcallMethod(m, eV, b+80, int32(-2147483646), a1)
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b0 {
		goto T
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b1
	if b1 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
T:
	if l != 0 {
		goto aZ
	}
	a2 = 0
	C = a2
	D = 2212
	E = a2
	F = a1
	G = a2
f:
	dK = m.G1
	Fn3081(m, dK+41729, D, dK+843)
	a = m.M
	dL = C
	dM = E
	dN = F
	dO = G
a0:
	Q = dL
	R = 0
	S = dM
	T = dN
	U = dO
U:
	dP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dP {
		goto V
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dQ
	if dQ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
V:
	if U == 0 {
		goto z
	}
	dR = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dR {
		goto z
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dS
	if dS != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
z:
	if Q == 0 {
		goto A
	}
	dT = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dT {
		goto A
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dU
	if dU != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
A:
	if S == 0 {
		goto B
	}
	dV = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dV {
		goto B
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dW
	if dW != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
B:
	if T == 0 {
		y = R
		goto l
	}
	dX = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dX {
		y = R
		goto l
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dY
	if dY != 0 {
		y = R
		goto l
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	y = R
	goto l
aZ:
	eW = m.G5
	if l == eW {
		goto a1
	}
	eX = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eY = m.G28
	if eX != eY {
		goto a2
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b2 {
		K = l
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = b2 + 1
	K = l
W:
	if K != 0 {
		goto a3
	}
	dH = 2214
	dI = l
a4:
	dJ = 0
	C = dJ
	D = dH
	E = dJ
	F = a1
	G = dI
	goto f
g:
	dG = 0
	C = dG
	D = af
	E = dG
	F = ag
	G = K
	goto f
X:
	dH = 2218
	dI = dF
	goto a4
Y:
	fe = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[280])))
	cc = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < cc {
		cd = a3
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = cc + 1
	ff = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[280])))
	cd = fg
a5:
	ce = 0
	r = ce
	o = ce
	c = cd
a6:
	cf = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cf {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cf + 1
a7:
	cg = 0
	ch = 2223
	p = Fn3314(m, h, c)
	a = m.M
	if p != 0 {
		goto a8
	}
	ae = f
	L = r
	N = o
	O = cg
	P = ch
Z:
	dw = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dw {
		goto aa
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dx
	if dx != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aa:
	if O == 0 {
		t = c
		u = L
		v = N
		w = P
		goto c
	}
	dy = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dy {
		t = c
		u = L
		v = N
		w = P
		goto c
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dz
	if dz != 0 {
		t = c
		u = L
		v = N
		w = P
		goto c
	}
	dA = L
	dB = N
	dC = O
	dD = P
a9:
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
	t = c
	u = dA
	v = dB
	w = dD
c:
	dE = m.G1
	Fn3081(m, dE+41729, w, dE+843)
	a = m.M
	dL = t
	dM = u
	dN = v
	dO = h
	goto a0
a1:
	e6 = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[281])))
	en = Fn3074(m, e7)
	a = m.M
	if base.F64_ne(en, float64(-1)) != 0 {
		goto ba
	}
	e8 = m.G5
	e9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e9 != 0 {
		dF = e8
		goto X
	}
ba:
	fa = m.G5
	b9 = m.Env.PyFloat_FromDouble(m, en)
	a = m.M
	if b9 == 0 {
		dF = fa
		goto X
	}
	fb = m.G5
	ca = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < ca {
		goto ab
	}
	fc = m.G5
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(fc))) = cb
	if cb != 0 {
		goto ab
	}
	fd = m.G5
	m.Env.X_Py_Dealloc(m, fd)
	a = m.M
ab:
	h = b9
	goto Y
a2:
	eZ = m.Env.PyNumber_Long(m, l)
	a = m.M
	K = eZ
	goto W
a3:
	b3 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b3 {
		goto ac
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b4
	if b4 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ac:
	b5 = 0
	e0 = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[280])))
	b6 = Fn3276(m, K, e1)
	a = m.M
	if !(b5 <= b6) {
		af = 2215
		ag = b5
		goto g
	}
	if b6 == 0 {
		h = K
		goto Y
	}
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = an
	e2 = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e3
	ao = 2216
	e4 = m.G22
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	aa = Fn3071(m, e5, b+84, -2147483647, an)
	a = m.M
	if aa == an {
		af = ao
		ag = an
		goto g
	}
	ab = 0
	Fn3118(m, aa, ab, ab)
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b7 {
		af = ao
		ag = ab
		goto g
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = b8
	if b8 != 0 {
		af = ao
		ag = ab
		goto g
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	af = ao
	ag = ab
	goto g
ad:
	ae = g
	L = e
	N = j
	O = cg
	P = 2228
	goto Z
bb:
	dn = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dn {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = dn + 1
bc:
	do = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = do
	f3 = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	av = m.Env.PyObject_VectorcallMethod(m, f4, b+80, int32(-2147483647), do)
	a = m.M
	dp = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dp {
		goto ae
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dq
	if dq != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ae:
	if av != 0 {
		goto bd
	}
	C = d
	D = 2236
	E = e
	F = j
	G = h
	goto f
a8:
	ci = Fn3288(m, f, p)
	a = m.M
	if !(0 <= ci) {
		ae = f
		L = r
		N = o
		O = p
		P = ch
		goto Z
	}
	if ci == 0 {
		goto be
	}
	cj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cj {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cj + 1
bf:
	fh = *(*int32)(unsafe.Add(a, uint32(p)))
	ap = f
	a4 = fh
bg:
	if 1073741823 < a4 {
		k = ap
		goto C
	}
	cm = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cm
	if cm != 0 {
		k = ap
		goto C
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	k = ap
C:
	cn = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cn {
		goto af
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = co
	if co != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
af:
	fi = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fj = m.G28
	if fi != fj {
		goto bh
	}
	cp = *(*int32)(unsafe.Add(a, uint32(k)))
	if cp <= 1073741823 {
		goto bi
	}
	e = k
D:
	if r == 0 {
		goto E
	}
	ct = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ct {
		goto E
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cu
	if cu != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
E:
	cv = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cv {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = cv + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	fk = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	j = m.Env.PyObject_VectorcallMethod(m, fl, b+80, int32(-2147483646), int32(0))
	a = m.M
	cw = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cw {
		goto ag
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cx
	if cx != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ag:
	if j != 0 {
		goto bk
	}
	t = c
	u = e
	v = o
	w = 2224
	goto c
be:
	ck = *(*int32)(unsafe.Add(a, uint32(p)))
	if !(ck <= 1073741823) {
		k = p
		goto C
	}
	cl = ck + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = cl
	ap = p
	a4 = cl
	goto bg
e:
	dd = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dd {
		goto ah
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = de
	if de != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ah:
	if B == 0 {
		goto h
	}
	fS = m.G5
	if d != fS {
		goto bl
	}
	fT = m.G5
	if h == fT {
		goto h
	}
bm:
	f1 = m.Env.PyObject_RichCompare(m, d, h, int32(2))
	a = m.M
	f2 = Fn3205(m, f1)
	a = m.M
	bi = f2
bn:
	if 0 <= bi {
		au = bi
		goto m
	}
	t = d
	u = e
	v = j
	w = a7
	goto c
bo:
	fQ = *(*int32)(unsafe.Add(a, uint32(s)+12))
	fR = *(*int32)(unsafe.Add(a, uint32(e)+12))
	B = base.B2i32(fQ-fR == 0)
	goto e
bp:
	if a5 <= 1073741823 {
		goto bq
	}
	dc = 2223
br:
	t = c
	u = r
	v = o
	w = dc
	goto c
ai:
	if 1073741823 < a6 {
		e = aq
		goto D
	}
	cs = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cs
	if cs != 0 {
		e = aq
		goto D
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	e = aq
	goto D
bh:
	cr = m.Env.PyNumber_Long(m, k)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if cr == 0 {
		goto bp
	}
	a6 = a5
	aq = cr
	goto ai
bi:
	cq = cp + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = cq
	a6 = cq
	aq = k
	goto ai
bk:
	if o == 0 {
		goto F
	}
	cy = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cy {
		goto F
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cz
	if cz != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
F:
	cA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cA {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cA + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
	fm = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	ar = m.Env.PyObject_VectorcallMethod(m, fn, b+80, int32(-2147483646), int32(0))
	a = m.M
	cB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cB {
		goto aj
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cC
	if cC != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aj:
	if ar == 0 {
		C = c
		D = 2227
		E = e
		F = j
		G = h
		goto f
	}
	cD = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cD {
		goto ak
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cE
	if cE != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ak:
	cF = 2228
	cG = m.Env.PyObject_Size(m, j)
	a = m.M
	if cG == -1 {
		C = c
		D = cF
		E = e
		F = j
		G = h
		goto f
	}
	g = m.Env.PyLong_FromSsize_t(m, cG)
	a = m.M
	if g == 0 {
		C = c
		D = cF
		E = e
		F = j
		G = h
		goto f
	}
	fo = m.G5
	if c == fo {
		goto bt
	}
	fp = m.G5
	if g == fp {
		goto G
	}
	cH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(cH) {
		goto bu
	}
	fq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cI = fq * (1 - cH&3)
	if cI != 0 {
		goto bv
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cJ {
		d = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cJ + 1
	d = g
b:
	if d == 0 {
		goto ad
	}
	cV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cV {
		goto al
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cW
	if cW != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
al:
	cX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cX {
		goto am
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cY
	if cY != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
am:
	a7 = 2232
	cZ = m.Env.PyObject_Size(m, j)
	a = m.M
	if cZ != -1 {
		goto bw
	}
	t = d
	u = e
	v = j
	w = a7
	goto c
bt:
	fJ = m.G5
	fK = m.Env.PyNumber_InPlaceAdd(m, fJ, g)
	a = m.M
	d = fK
	goto b
G:
	fw = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(fw)+48))
	if cQ == 0 {
		goto n
	}
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if cR == 0 {
		goto n
	}
	fx = m.G37
	cS = m.T0[cR].(func(*base.Module, int32, int32) int32)(m, c, g)
	a = m.M
	if fx != cS {
		d = cS
		goto b
	}
	fy = m.G37
	cT = *(*int32)(unsafe.Add(a, uint32(fy)))
	if 1073741823 < cT {
		goto n
	}
	fz = m.G37
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(fz))) = cU
	if cU != 0 {
		goto n
	}
	fA = m.G37
	m.Env.X_Py_Dealloc(m, fA)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 15659
	fB = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fC = *(*int32)(unsafe.Add(a, uint32(fB)+12))
	fD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fE = *(*int32)(unsafe.Add(a, uint32(fD)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fE
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fC
	fF = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 80
	fG = m.G12
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	fI = m.Env.PyErr_Format(m, fH, fF+104678, b+32)
	a = m.M
	goto ad
an:
	fu = m.G28
	cO = *(*int32)(unsafe.Add(a, uint32(fu)+48))
	if cO == 0 {
		goto G
	}
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	if cP == 0 {
		goto G
	}
	fv = m.T0[cP].(func(*base.Module, int32, int32) int32)(m, c, g)
	a = m.M
	d = fv
	goto b
bu:
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ft&1 == 0 {
		goto an
	}
	cN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cN {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cN + 1
	d = c
	goto b
bv:
	cK = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 15 < uint32(cK) {
		goto an
	}
	fr = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cL = fr * (1 - cK&3)
	if cL != 0 {
		goto bx
	}
	cM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cM {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cM + 1
	d = c
	goto b
bx:
	fs = m.Env.PyLong_FromSsize_t(m, cL+cI)
	a = m.M
	d = fs
	goto b
bw:
	s = m.Env.PyLong_FromSsize_t(m, cZ)
	a = m.M
	if s == 0 {
		t = d
		u = e
		v = j
		w = a7
		goto c
	}
	fL = m.G5
	if s != fL {
		goto by
	}
	fM = m.G5
	if e != fM {
		B = 0
		goto e
	}
ao:
	B = 1
	goto e
by:
	c0 = 0
	fN = m.G5
	if e == fN {
		B = c0
		goto e
	}
	if s == e {
		goto ao
	}
	as = *(*int32)(unsafe.Add(a, uint32(s)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if as != a8 {
		goto bz
	}
	ac = int32(uint32(as) >> 3)
bA:
	if ac == 0 {
		goto ao
	}
	if ac == 1 {
		goto bo
	}
	c6 = ac << 2
	c7 = 8
	a9 = ac
	ba = s + c6 + c7
	bb = e + c6 + c7
bB:
	fO = *(*int32)(unsafe.Add(a, uint32(ba)))
	fP = *(*int32)(unsafe.Add(a, uint32(bb)))
	c8 = fO - fP
	if uint32(a9) < 2 {
		goto bC
	}
	c9 = -4
	if c8 == 0 {
		a9 = a9 + -1
		ba = ba + c9
		bb = bb + c9
		goto bB
	}
bC:
	B = base.B2i32(c8 == 0)
	goto e
bz:
	c1 = 3
	c2 = as & c1
	if c2 != a8&c1 {
		B = c0
		goto e
	}
	c3 = 0
	c4 = 3
	c5 = int32(uint32(as) >> (uint(c4) % 32))
	if base.B2i32(c5-int32(uint32(a8)>>(uint(c4)%32)) != c3)&base.B2i32(c2 != 1) != 0 {
		B = c3
		goto e
	}
	ac = c5
	goto bA
bq:
	da = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = da
	db = 2223
	if da == 0 {
		dA = r
		dB = o
		dC = k
		dD = db
		goto a9
	}
	dc = db
	goto br
h:
	goto bb
m:
	if au == 0 {
		r = e
		o = j
		c = d
		goto a6
	}
	goto h
bl:
	if d == h {
		goto h
	}
	df = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fU = m.G28
	if df != fU {
		goto bD
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if at != bc {
		goto bE
	}
	ad = int32(uint32(at) >> 3)
bF:
	if ad == 0 {
		goto h
	}
	if ad == 1 {
		goto bG
	}
	dl = ad << 2
	bd = ad
	be = h + 8 + dl
	bf = d + dl + 8
bH:
	fV = *(*int32)(unsafe.Add(a, uint32(bf)))
	fW = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = fV - fW
	if uint32(bd) < 2 {
		bh = bg
		goto ap
	}
	dm = -4
	if bg == 0 {
		bd = bd + -1
		be = be + dm
		bf = bf + dm
		goto bH
	}
	bh = bg
ap:
	au = base.B2i32(bh == 0)
	goto m
bG:
	fZ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	f0 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bh = fZ - f0
	goto ap
bD:
	fX = m.G29
	if df != fX {
		goto bm
	}
	fY = Fn3266(m, d, h)
	a = m.M
	bi = fY
	goto bn
bE:
	dg = 3
	dh = at & dg
	if dh != bc&dg {
		au = 0
		goto m
	}
	di = 0
	dj = 3
	dk = int32(uint32(at) >> (uint(dj) % 32))
	if base.B2i32(dk-int32(uint32(bc)>>(uint(dj)%32)) != di)&base.B2i32(dh != 1) != 0 {
		au = di
		goto m
	}
	ad = dk
	goto bF
bd:
	dr = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dr {
		goto aq
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = ds
	if ds != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aq:
	dt = m.G5
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	if !(du <= 1073741823) {
		Q = d
		R = dt
		S = e
		T = j
		U = h
		goto U
	}
	dv = m.G5
	*(*int32)(unsafe.Add(a, uint32(dv))) = du + 1
	Q = d
	R = dv
	S = e
	T = j
	U = h
	goto U
}
func Fn3456(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dN, b, aD, dO, al, am, aE, an, aF, dP, dQ, aG, dR, aH, dS, aI int32
	var ao, dT, U, dU, dV, dW, V, aJ, aK, W, aL, ap, aq, aM, dX, aN int32
	var dY, aO, s, c, ar, dZ, aP, d0, aQ, d1, D, d2, aR, aS, aT, d3 int32
	var d4, d5, X, aU, aV, aW, d6, o, d7, aX, aY, u, d8, aZ, a0, a1 int32
	var d, d9, a2, a3, v, a4, a5, a6, Y, ea, w, a7, eb, Z, as, a8 int32
	var a9, ba, bb, N, E, bc, bd, be, O, bf, bg, bh, bi, bj, bk, bl int32
	var bm, bn, aa, ec, at, x, ed, bo, au, bp, av, bq, ee, y, f, g int32
	var ef, br, eg, bs, eh, ei, ej, ek, bt, el, em, en, eo, ep, bu, eq int32
	var er, es, aw, bv, bw, et, eu, bx, by, bz, ev, ew, p, bA, bB, bC int32
	var ex, ey, ez, eA, bD, bE, bF, bG, bH, bI, eB, eC, ab, bJ, bK, bL int32
	var bM, eD, bN, eE, bO, eF, eG, z, eH, eI, bP, bQ, bR, eJ, bS, eK int32
	var bT, eL, eM, e, bU, eN, eO, bV, ax, eP, bW, bX, eQ, eR, eS, eT int32
	var eU, eV, eW, eX, bY, eY, bZ, eZ, b0, e0, e1, h, b1, b2, b3, e2 int32
	var e3, P, b4, ay, b5, b6, b7, b8, b9, ca, cb, cc, e4, i, cd, ce int32
	var e5, cf, e6, cg, e7, e8, ch, ci, cj, e9, ck, fa, cl, fb, fc, k int32
	var cm, cn, co, fd, fe, Q, cp, az, cq, cr, cs, ct, cu, cv, ff, cw int32
	var fg, cx, fh, fi, j, cy, cz, cA, fj, fk, R, cB, aA, cC, cD, cE int32
	var cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, fl, cP, fm, cQ, fn, fo int32
	var fp, cR, fq, fr, fs, ft, F, cS, cT, cU, cV, G, S, cW, cX, q int32
	var fu, ac, aB, A, B, cY, cZ, c0, H, ad, c1, c2, c3, I, r, J int32
	var K, fv, c4, fw, fx, fy, c5, fz, fA, fB, fC, l, c6, c7, c8, c9 int32
	var fD, fE, fF, fG, fH, aC, da, db, fI, ae, C, dc, af, dd, de, df int32
	var dg, dh, di, dj, dk, dl, dm, dn, do, dp, ag, dq, dr, ds, dt, du int32
	var dv, dw, n, ah, dx, dy, t, ai, dz, dA, dB, dC, dD, dE, dF, dG int32
	var L, aj, dH, dI, ak, dJ, dK, T int32
	var fJ, fK, fL, dL, dM int64
	var fM float64
	_, _, _ = dW, d2, d5
	dN = m.G0
	b = dN - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	aD = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dO
	fJ = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[287])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fJ
	if l3 == 0 {
		goto K
	}
	al = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if al < 0 {
		goto k
	}
	if al == 0 {
		goto K
	}
	switch l2 {
	case 0:
		goto L
	case 1:
		goto M
	case 2:
		goto as
	default:
	}
at:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 36754
	d2 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto au
	}
	aR = D + 5130
av:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aR
	if l2 < 1 {
		goto aw
	}
	aS = 2
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aS
	if l2 < 1 {
		goto ay
	}
	aT = D + 21920
az:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aT
	d3 = m.G12
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = m.Env.PyErr_Format(m, d4, D+104287, b)
	a = m.M
f:
	X = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if X == 0 {
		goto l
	}
	aU = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aU {
		goto l
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = aV
	if aV != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
l:
	aW = m.G1
	Fn3370(m, aW+36742, 233, aW+2398)
	a = m.M
	T = 0
g:
	m.G0 = b + 96
	return T
N:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = o
	if o != 0 {
		goto aA
	}
	t = 0
h:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ai == 0 {
		goto m
	}
	dz = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dz {
		goto m
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dA
	if dA != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
m:
	if t == 0 {
		goto n
	}
	dB = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dB {
		goto n
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dC
	if dC != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	dD = m.G1
	Fn3370(m, dD+36742, 245, dD+2398)
	a = m.M
	L = 0
O:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aj == 0 {
		goto o
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dH {
		goto o
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dI
	if dI != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
o:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ak == 0 {
		T = L
		goto g
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dJ {
		T = L
		goto g
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dK
	if dK != 0 {
		T = L
		goto g
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	T = L
	goto g
aB:
	d6 = m.Env.PyObject_GetAttr(m, c, aP)
	a = m.M
	o = d6
	goto N
i:
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ar
	dZ = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[288])))
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(d0)+72))
	if aQ == ar {
		goto aB
	}
	d1 = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, c, aP)
	a = m.M
	o = d1
	goto N
K:
	switch l2 + -1 {
	case 0:
		ap = 0
		goto P
	case 1:
		goto aC
	default:
		goto at
	}
k:
	V = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if V == 0 {
		goto f
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aJ {
		goto f
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = aK
	if aK != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto f
L:
	dP = m.G1
	dQ = Fn3425(m, l3, l1+l2<<2, b+72, b+64, l2, al, dP+36754)
	a = m.M
	if dQ < 0 {
		goto k
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aG != 0 {
		ao = aG
		goto aD
	}
	dR = m.G10
	aH = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < aH {
		goto aE
	}
	dS = m.G10
	*(*int32)(unsafe.Add(a, uint32(dS))) = aH + 1
aE:
	aI = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aI
	ao = aI
aD:
	if l2 != 0 {
		s = ao
		goto i
	}
	dT = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if dT != 0 {
		s = ao
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U + 36754
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U + 104833
	dU = m.G12
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = m.Env.PyErr_Format(m, dV, U+104287, b+32)
	a = m.M
	goto k
M:
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aF {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aF + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = an
	goto L
as:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aE {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aE + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = am
	goto M
P:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	aM = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aM {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aM + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aq
	if ap != 0 {
		s = ap
		goto i
	}
	dX = m.G10
	aN = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < aN {
		goto aI
	}
	dY = m.G10
	*(*int32)(unsafe.Add(a, uint32(dY))) = aN + 1
aI:
	aO = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aO
	s = aO
	goto i
aC:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aL {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aL + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	ap = W
	goto P
au:
	aR = D + 5883
	goto av
aw:
	aS = 1
	goto ax
ay:
	aT = D + 104833
	goto az
c:
	dE = m.G5
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < dF {
		L = dE
		goto O
	}
	dG = m.G5
	*(*int32)(unsafe.Add(a, uint32(dG))) = dF + 1
	L = dG
	goto O
aA:
	d7 = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[289])))
	u = m.Env.X_PyType_Lookup(m, aX, aY)
	a = m.M
	if u == 0 {
		goto aK
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(d8)+136))
	if aZ != 0 {
		goto aL
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a0 {
		d = u
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = a0 + 1
	d = u
Q:
	d9 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[290])))
	v = m.Env.X_PyType_Lookup(m, a2, a3)
	a = m.M
	if v == 0 {
		goto aM
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+136))
	if a5 != 0 {
		goto aN
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a6 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = a6 + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	w = v
	a7 = a4
aP:
	eb = m.G21
	if a7 == eb {
		goto aQ
	}
	N = w
	E = 0
	bc = b + 76
	bd = -2147483648
aR:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	O = Fn3384(m, N, bc, bd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	if E == be {
		goto p
	}
	bf = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bf {
		goto p
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bg
	if bg != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
p:
	bh = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bh {
		goto R
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bi
	if bi != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
R:
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bj
	if O == bj {
		goto q
	}
	bk = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bk {
		goto S
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bl
	if bl != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	bm = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bm {
		goto T
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bn
	if bn != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	aa = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ec = *(*int32)(unsafe.Add(a, uint32(aa)+92))
	at = ec
aS:
	x = *(*int32)(unsafe.Add(a, uint32(at)))
	if x == 0 {
		goto aT
	}
	ed = m.G5
	if x != ed {
		goto aU
	}
aT:
	bo = *(*int32)(unsafe.Add(a, uint32(at)+4))
	if bo != 0 {
		at = bo
		goto aS
	}
	au = 0
	y = au
	f = au
	g = au
aV:
	ef = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[291])))
	eg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(eg)+76))
	if bs == 0 {
		goto aW
	}
	eh = m.G9
	ei = m.T0[bs].(func(*base.Module, int32, int32, int32) int32)(m, c, br, eh)
	a = m.M
	bt = ei
aX:
	if 0 <= bt {
		goto aY
	}
	el = *(*int32)(unsafe.Add(a, uint32(b)+88))
	A = el
	B = 246
r:
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cY
	if A == cY {
		H = B
		goto e
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cZ {
		H = B
		goto e
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = c0
	if c0 != 0 {
		H = B
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	H = B
e:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ad == 0 {
		goto s
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < c1 {
		goto s
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = c2
	if c2 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
s:
	c3 = m.G1
	Fn3370(m, c3+36742, H, c3+2398)
	a = m.M
	Fn3371(m, aa, b+88, b+84, b+92)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	r = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	J = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	K = m.Env.PyTuple_FromArray(m, b+72, int32(3))
	a = m.M
	if K == 0 {
		C = r
		goto t
	}
	fv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(fv)+64))
	if c4 != 0 {
		goto aZ
	}
	fw = m.Env.PyObject_Call(m, d, K, int32(0))
	a = m.M
	l = fw
U:
	c6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c6 {
		goto V
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c7
	if c7 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
V:
	c8 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < c8 {
		goto W
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = c9
	if c9 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
W:
	if l == 0 {
		C = r
		goto t
	}
	fD = m.G9
	if l == fD {
		goto X
	}
	fE = m.G10
	if l == fE {
		goto X
	}
	fF = m.G5
	if l != fF {
		goto a0
	}
X:
	fG = m.G9
	aC = base.B2i32(l == fG)
a1:
	da = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < da {
		goto Y
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = db
	if db != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Y:
	if aC < 0 {
		C = r
		goto t
	}
	if aC != 0 {
		goto a2
	}
	fI = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn3423(m, fI, I, r, J)
	a = m.M
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ae
	C = ae
t:
	dc = *(*int32)(unsafe.Add(a, uint32(aa)+92))
	af = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = y
	if af == 0 {
		goto u
	}
	dd = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dd {
		goto u
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = de
	if de != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
u:
	if g == 0 {
		goto v
	}
	df = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < df {
		goto v
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dg
	if dg != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	if f == 0 {
		n = C
		goto b
	}
	dh = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dh {
		n = C
		goto b
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = di
	if di != 0 {
		n = C
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	n = C
b:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ah == 0 {
		t = n
		goto h
	}
	dx = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dx {
		t = n
		goto h
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dy
	if dy != 0 {
		t = n
		goto h
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	t = n
	goto h
Z:
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
	goto c
w:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ac
	A = ac
	B = aB
	goto r
a:
	fu = *(*int32)(unsafe.Add(a, uint32(b)+88))
	A = fu
	B = q
	goto r
x:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = G
	cW = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cW {
		q = S
		goto a
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cX
	if cX != 0 {
		q = S
		goto a
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	q = S
	goto a
y:
	n = 0
	goto b
aa:
	if bx == 0 {
		goto ab
	}
j:
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < by {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = by + 1
a3:
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bz
	ev = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	p = m.Env.PyObject_VectorcallMethod(m, ew, b+72, int32(-2147483647), bz)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bA {
		goto ac
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bB
	if bB != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ac:
	bC = 0
	if p != 0 {
		goto a4
	}
	ac = bC
	aB = 248
	goto w
aK:
	et = m.G4
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	m.Env.PyErr_SetObject(m, eu, aY)
	a = m.M
	goto y
aL:
	a1 = m.T0[aZ].(func(*base.Module, int32, int32, int32) int32)(m, u, o, aX)
	a = m.M
	if a1 == 0 {
		goto y
	}
	d = a1
	goto Q
q:
	aw = 0
	bv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bv {
		n = aw
		goto b
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bw
	if bw != 0 {
		n = aw
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	n = aw
	goto b
aM:
	er = m.G4
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	m.Env.PyErr_SetObject(m, es, a3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	goto q
aN:
	Y = m.T0[a5].(func(*base.Module, int32, int32, int32) int32)(m, v, o, a2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Y
	if Y == 0 {
		goto q
	}
	ea = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	w = Y
	a7 = ea
	goto aP
aQ:
	Z = *(*int32)(unsafe.Add(a, uint32(w)+8))
	as = *(*int32)(unsafe.Add(a, uint32(w)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < a8 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = a8 + 1
a5:
	a9 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < a9 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = a9 + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Z
	ba = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ba {
		goto ad
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bb
	if bb != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ad:
	N = Z
	E = as
	bc = b + 72
	bd = 1
	goto aR
aU:
	bp = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bp {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bp + 1
a7:
	av = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bq {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bq + 1
a8:
	ee = m.Env.PyException_GetTraceback(m, x)
	a = m.M
	y = x
	f = ee
	g = av
	goto aV
aW:
	ej = m.G9
	ek = m.Env.PyObject_SetAttr(m, c, br, ej)
	a = m.M
	bt = ek
	goto aX
aY:
	em = m.G9
	if s == em {
		goto ae
	}
	en = m.G10
	if s == en {
		goto ae
	}
	eo = m.G5
	if s != eo {
		goto a9
	}
ae:
	ep = m.G9
	bx = base.B2i32(s == ep)
	goto aa
a9:
	bu = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if 0 <= bu {
		bx = bu
		goto aa
	}
	eq = *(*int32)(unsafe.Add(a, uint32(b)+88))
	A = eq
	B = 247
	goto r
ab:
	e9 = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[293])))
	fa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(fa)+72))
	if cl == 0 {
		goto ba
	}
	fb = m.T0[cl].(func(*base.Module, int32, int32) int32)(m, c, ck)
	a = m.M
	k = fb
bb:
	cm = 255
	if k == 0 {
		q = cm
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cn {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = cn + 1
bc:
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = co
	fd = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	Q = m.Env.PyObject_VectorcallMethod(m, fe, b+72, int32(-2147483647), co)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Q
	cp = *(*int32)(unsafe.Add(a, uint32(k)))
	if cp < 1073741824 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
z:
	if Q == 0 {
		q = cm
		goto a
	}
	ct = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ct {
		goto af
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cu
	if cu != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
af:
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cv
	ff = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[295])))
	fg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(fg)+72))
	if cx == cv {
		goto be
	}
	fh = m.T0[cx].(func(*base.Module, int32, int32) int32)(m, c, cw)
	a = m.M
	j = fh
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
	cy = 256
	if j == 0 {
		q = cy
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cz {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cz + 1
bg:
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cA
	fj = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	R = m.Env.PyObject_VectorcallMethod(m, fk, b+72, int32(-2147483647), cA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = R
	cB = *(*int32)(unsafe.Add(a, uint32(j)))
	if cB < 1073741824 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
A:
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cF
	if R == cF {
		q = cy
		goto a
	}
	cG = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cG {
		goto ag
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cH
	if cH != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ag:
	cI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cI
	if g == cI {
		goto B
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cJ {
		goto B
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cK
	if cK != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	if y == 0 {
		goto C
	}
	cL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cL {
		goto C
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cM
	if cM != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
C:
	if f == 0 {
		goto D
	}
	cN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cN {
		goto D
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cO
	if cO != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	fl = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[296])))
	fm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(fm)+64))
	if cQ != 0 {
		goto bi
	}
	fn = m.Env.PyObject_Call(m, d, cP, int32(0))
	a = m.M
	F = fn
ah:
	cS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cS {
		goto ai
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cT
	if cT != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ai:
	if F == 0 {
		goto y
	}
	cU = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cU {
		goto c
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cV
	if cV != 0 {
		goto c
	}
	dw = F
	goto Z
a4:
	ex = m.G9
	if p == ex {
		goto aj
	}
	ey = m.G10
	if p == ey {
		goto aj
	}
	ez = m.G5
	if p != ez {
		goto bj
	}
aj:
	eA = m.G9
	bE = base.B2i32(p == eA)
bk:
	bF = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bF {
		goto ak
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bG
	if bG != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ak:
	if bE == 0 {
		goto bl
	}
	bH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bH {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bH + 1
bm:
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bI
	eB = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	ab = m.Env.PyObject_VectorcallMethod(m, eC, b+72, int32(-2147483647), bI)
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bJ {
		goto al
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bK
	if bK != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
al:
	if ab != 0 {
		goto bn
	}
	ac = bC
	aB = 249
	goto w
bj:
	bD = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if 0 <= bD {
		bE = bD
		goto bk
	}
	G = p
	S = 248
	goto x
d:
	if i != 0 {
		goto bo
	}
	G = e
	S = 251
	goto x
bp:
	cb = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bW != 0 {
		goto bq
	}
	cc = cb
br:
	e4 = m.Env.PyLong_FromLong(m, cc+-1)
	a = m.M
	i = e4
	goto d
bl:
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bY
	eY = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[298])))
	eZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(eZ)+72))
	if b0 == bY {
		goto bs
	}
	e0 = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, c, bZ)
	a = m.M
	h = e0
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	b1 = 253
	if h == 0 {
		q = b1
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b2 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = b2 + 1
bu:
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b3
	e2 = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	P = m.Env.PyObject_VectorcallMethod(m, e3, b+72, int32(-2147483647), b3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	b4 = *(*int32)(unsafe.Add(a, uint32(h)))
	if b4 < 1073741824 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
E:
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b8
	if P == b8 {
		q = b1
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b9 {
		goto am
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ca
	if ca != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	goto ab
bn:
	bL = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bL {
		goto an
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bM
	if bM != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
an:
	eD = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[299])))
	eE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(eE)+72))
	if bO == 0 {
		goto bw
	}
	eF = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, c, bN)
	a = m.M
	z = eF
bx:
	if z != 0 {
		goto by
	}
	H = 250
	goto e
bw:
	eG = m.Env.PyObject_GetAttr(m, c, bN)
	a = m.M
	z = eG
	goto bx
by:
	eH = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[300])))
	bP = Fn3444(m, z, eI)
	a = m.M
	if !(0 <= bP) {
		G = z
		S = 250
		goto x
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bQ {
		goto ao
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bR
	if bR != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ao:
	if bP == 0 {
		goto j
	}
	eJ = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[299])))
	eK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(eK)+72))
	if bT == 0 {
		goto bz
	}
	eL = m.T0[bT].(func(*base.Module, int32, int32) int32)(m, c, bS)
	a = m.M
	e = eL
bA:
	if e != 0 {
		goto bB
	}
	H = 251
	goto e
bz:
	eM = m.Env.PyObject_GetAttr(m, c, bS)
	a = m.M
	e = eM
	goto bA
bB:
	bU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eN = m.G28
	eO = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[301])))
	if bU != eN {
		goto bC
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ax&1 == 0 {
		goto bD
	}
	eP = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	i = eP
	goto d
bC:
	eV = m.G29
	if bU != eV {
		goto bE
	}
	fM = *(*float64)(unsafe.Add(a, uint32(e)+8))
	eW = m.Env.PyFloat_FromDouble(m, base.F64_add(fM, float64(-1)))
	a = m.M
	i = eW
	goto d
bD:
	bW = ax & 2
	bX = int32(uint32(ax) >> 3)
	if bX == 1 {
		goto bp
	}
	if bX != 2 {
		goto bF
	}
	fK = int64(*(*uint32)(unsafe.Add(a, uint32(e)+16)))
	fL = int64(*(*uint32)(unsafe.Add(a, uint32(e)+12)))
	dL = fK<<30 | fL
	if bW != 0 {
		goto bG
	}
	dM = dL
bH:
	eQ = m.Env.PyLong_FromLongLong(m, dM+-1)
	a = m.M
	i = eQ
	goto d
bF:
	eR = m.G28
	eS = *(*int32)(unsafe.Add(a, uint32(eR)+48))
	eT = *(*int32)(unsafe.Add(a, uint32(eS)+4))
	eU = m.T0[eT].(func(*base.Module, int32, int32) int32)(m, e, bV)
	a = m.M
	i = eU
	goto d
bG:
	dM = 0 - dL
	goto bH
bE:
	eX = m.Env.PyNumber_InPlaceSubtract(m, e, bV)
	a = m.M
	i = eX
	goto d
bs:
	e1 = m.Env.PyObject_GetAttr(m, c, bZ)
	a = m.M
	h = e1
	goto bt
bv:
	ay = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ay
	if ay == 0 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	b6 = ay
bJ:
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b7
	if b7 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto E
bI:
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	b5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b5 {
		goto E
	}
	b6 = b5
	goto bJ
bq:
	cc = 0 - cb
	goto br
bo:
	cd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cd {
		goto ap
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ce
	if ce != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ap:
	e5 = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[299])))
	e6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(e6)+76))
	if cg == 0 {
		goto bK
	}
	e7 = m.T0[cg].(func(*base.Module, int32, int32, int32) int32)(m, c, cf, i)
	a = m.M
	ch = e7
bL:
	if 0 <= ch {
		goto bM
	}
	ac = i
	aB = 251
	goto w
bK:
	e8 = m.Env.PyObject_SetAttr(m, c, cf, i)
	a = m.M
	ch = e8
	goto bL
bM:
	ci = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ci {
		goto j
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cj
	if cj != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto j
ba:
	fc = m.Env.PyObject_GetAttr(m, c, ck)
	a = m.M
	k = fc
	goto bb
bd:
	az = cp + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = az
	if az == 0 {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	cr = az
bO:
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cs
	if cs != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto z
bN:
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	cq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cq {
		goto z
	}
	cr = cq
	goto bO
be:
	fi = m.Env.PyObject_GetAttr(m, c, cw)
	a = m.M
	j = fi
	goto bf
bh:
	aA = cB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aA
	if aA == 0 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	cD = aA
bQ:
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cE
	if cE != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto A
bP:
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	cC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cC {
		goto A
	}
	cD = cC
	goto bQ
bi:
	fo = m.G1
	fp = m.Env.Py_EnterRecursiveCall(m, fo+11065)
	a = m.M
	if fp != 0 {
		goto aq
	}
	cR = m.T0[cQ].(func(*base.Module, int32, int32, int32) int32)(m, d, cP, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cR != 0 {
		F = cR
		goto ah
	}
	fq = m.Env.PyErr_Occurred(m)
	a = m.M
	if fq != 0 {
		goto aq
	}
	fr = m.G1
	fs = m.G19
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	m.Env.PyErr_SetString(m, ft, fr+43629)
	a = m.M
aq:
	F = 0
	goto ah
a2:
	if I == 0 {
		goto F
	}
	dj = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dj {
		goto F
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dk
	if dk != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
F:
	if r == 0 {
		goto G
	}
	dl = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dl {
		goto G
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dm
	if dm != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
G:
	if J == 0 {
		goto H
	}
	dn = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dn {
		goto H
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = do
	if do != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
H:
	dp = *(*int32)(unsafe.Add(a, uint32(aa)+92))
	ag = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = y
	if ag == 0 {
		goto I
	}
	dq = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dq {
		goto I
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dr
	if dr != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
I:
	if g == 0 {
		goto J
	}
	ds = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ds {
		goto J
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dt
	if dt != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
J:
	if f == 0 {
		goto c
	}
	du = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < du {
		goto c
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dv
	if dv != 0 {
		goto c
	}
	dw = f
	goto Z
aZ:
	fx = m.G1
	fy = m.Env.Py_EnterRecursiveCall(m, fx+11065)
	a = m.M
	if fy != 0 {
		goto ar
	}
	c5 = m.T0[c4].(func(*base.Module, int32, int32, int32) int32)(m, d, K, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if c5 != 0 {
		l = c5
		goto U
	}
	fz = m.Env.PyErr_Occurred(m)
	a = m.M
	if fz != 0 {
		goto ar
	}
	fA = m.G1
	fB = m.G19
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	m.Env.PyErr_SetString(m, fC, fA+43629)
	a = m.M
ar:
	l = 0
	goto U
a0:
	fH = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	aC = fH
	goto a1
}
func Fn3951(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a9, eO, b, az, ba, bb, b5, bc, b6, bd, b7, be, b8, bf, b9, bg int32
	var ca, bh, cb, eP, eQ, cc, eR, aA, cd, x, eS, bi, eT, bj, eU, bk int32
	var eV, bl, eW, bm, eX, aB, ce, bn, bo, cf, bp, cg, bq, ch, br, ci int32
	var bs, cj, bt, ck, eY, aC, cl, Q, eZ, cm, cn, e0, e1, e2, i, co int32
	var f, cp, cq, e3, r, g, aD, cr, aE, e4, e5, cs, e6, ct, e7, cu int32
	var e8, e9, bu, bv, cv, cw, fa, fb, cx, bw, fc, cy, cz, fd, fe, ff int32
	var fg, fh, fi, fj, fk, cA, cB, fl, e, fm, cC, fn, cD, fo, fp, c int32
	var R, S, T, cE, d, cF, fq, bx, fr, U, cG, cH, fs, ft, fu, cI int32
	var u, fv, fw, by, bz, cJ, cK, cL, cM, K, V, cN, cO, j, cP, cQ int32
	var cR, cS, bA, aF, cT, fx, fy, cU, cV, cW, aG, fz, cX, fA, bB, aH int32
	var aI, aJ, cY, h, aK, W, E, n, fB, fC, cZ, fD, bC, c0, bD, c1 int32
	var c2, bE, bF, c3, c4, fE, fF, fG, c5, c6, c7, c8, L, c9, bG, da int32
	var db, dc, fH, dd, fI, de, fJ, fK, s, df, aL, dg, fL, fM, dh, di int32
	var dj, fN, fO, v, dk, dl, fP, fQ, fR, fS, dm, dn, fT, do, fU, dp int32
	var fV, fW, N, dq, dr, fX, aM, ds, dt, bH, du, X, dv, dw, dx, fY int32
	var fZ, Y, Z, dy, dz, bI, bJ, dA, dB, y, F, aN, aO, G, dC, dD int32
	var dE, dF, f0, bK, f1, bL, dG, dH, aP, aa, ab, bM, dI, dJ, o, k int32
	var p, l, q, f2, aQ, f3, f4, f5, dK, t, f6, bN, bO, aR, f7, f8 int32
	var f9, dL, w, ga, aS, gb, gc, gd, dM, z, dN, dO, ge, gf, gg, bP int32
	var bQ, bR, bS, dP, dQ, dR, dS, dT, dU, dV, dW, bT, bU, bV, bW, bX int32
	var bY, dX, ac, ad, ae, dY, dZ, d0, af, ag, ah, ai, aj, ak, al, am int32
	var an, O, ao, H, ap, aq, ar, I, aT, d1, d2, d3, d4, d5, d6, d7 int32
	var bZ, as, at, au, av, aw, ax, d8, d9, b0, b1, b2, b3, ea, A, J int32
	var B, C, D, eb, ec, ed, ee, ef, eg, eh, ei, aU, ej, ek, aV, el int32
	var em, aW, en, eo, aX, ep, eq, aY, er, es, aZ, et, eu, a0, ev, ew int32
	var P, a1, gh, gi, gj, a2, ex, ey, a3, ez, eA, a4, eB, eC, a5, eD int32
	var eE, a6, eF, eG, a7, eH, eI, a8, eJ, eK, eL, ay int32
	var b4, gk, gl, gm, gn, gp, gq, eM, eN int64
	var gr float64
	_, _, _ = eZ, e2, gj
	a9 = 0
	b4 = 0
	eO = m.G0
	b = eO - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b4
	az = m.G1
	gk = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[302])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[303])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[304])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[305])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gn
	if l3 == a9 {
		goto P
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ba < 0 {
		goto n
	}
	if ba == 0 {
		goto P
	}
	switch l2 {
	case 0:
		goto Q
	case 1:
		goto R
	case 2:
		goto S
	case 3:
		goto T
	case 4:
		goto U
	case 5:
		goto V
	case 6:
		goto W
	case 7:
		goto az
	default:
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q + 61317
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q + 21920
	eZ = base.B2i32(l2 < 6)
	if l2 < 6 {
		goto aB
	}
	cm = Q + 5130
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cm
	if l2 < 6 {
		goto aD
	}
	cn = 7
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cn
	e0 = m.G12
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = m.Env.PyErr_Format(m, e1, Q+104287, b)
	a = m.M
g:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if a3 == 0 {
		goto o
	}
	ez = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ez {
		goto o
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = eA
	if eA != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
o:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if a4 == 0 {
		goto p
	}
	eB = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < eB {
		goto p
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = eC
	if eC != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
p:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if a5 == 0 {
		goto q
	}
	eD = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < eD {
		goto q
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = eE
	if eE != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
q:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if a6 == 0 {
		goto r
	}
	eF = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < eF {
		goto r
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = eG
	if eG != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
r:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if a7 == 0 {
		goto s
	}
	eH = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < eH {
		goto s
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = eI
	if eI != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
s:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if a8 == 0 {
		goto t
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < eJ {
		goto t
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = eK
	if eK != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
t:
	eL = m.G1
	Fn3858(m, eL+61304, 113, eL+2595)
	a = m.M
	ay = 0
h:
	m.G0 = b + 128
	return ay
n:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if a2 == 0 {
		goto g
	}
	ex = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < ex {
		goto g
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = ey
	if ey != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 6
	a1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a1 + 61317
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a1 + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a1 + 21920
	gh = m.G12
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	gj = m.Env.PyErr_Format(m, gi, a1+104287, b+32)
	a = m.M
	goto n
a:
	co = *(*int32)(unsafe.Add(a, uint32(b)+100))
	f = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cp = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cp {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cp + 1
aF:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+116))
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	r = *(*int32)(unsafe.Add(a, uint32(b)+104))
	g = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aD = m.Env.PyObject_Size(m, co)
	a = m.M
	if aD != -1 {
		goto aG
	}
	cr = 0
	R = cr
	S = 114
	T = cr
i:
	b0 = R
	b1 = S
	b2 = T
	b3 = 0
X:
	ea = m.G1
	Fn3858(m, ea+61304, b1, ea+2595)
	a = m.M
	A = b0
	J = f
	B = 0
	C = b2
	D = b3
j:
	if C == 0 {
		goto u
	}
	eb = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eb {
		goto u
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ec
	if ec != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
u:
	if A == 0 {
		goto v
	}
	ed = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ed {
		goto v
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ee
	if ee != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
v:
	if D == 0 {
		goto w
	}
	ef = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ef {
		goto w
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eg
	if eg != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
w:
	eh = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eh {
		goto Y
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ei
	if ei != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
Y:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aU == 0 {
		goto x
	}
	ej = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ej {
		goto x
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = ek
	if ek != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
x:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aV == 0 {
		goto y
	}
	el = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < el {
		goto y
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = em
	if em != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
y:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aW == 0 {
		goto z
	}
	en = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < en {
		goto z
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = eo
	if eo != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
z:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aX == 0 {
		goto A
	}
	ep = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ep {
		goto A
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = eq
	if eq != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
A:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aY == 0 {
		goto B
	}
	er = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < er {
		goto B
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = es
	if es != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
B:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aZ == 0 {
		goto C
	}
	et = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < et {
		goto C
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eu
	if eu != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
C:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if a0 == 0 {
		ay = B
		goto h
	}
	ev = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ev {
		ay = B
		goto h
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = ew
	if ew != 0 {
		ay = B
		goto h
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	ay = B
	goto h
P:
	switch l2 + -6 {
	case 0:
		bn = a9
		goto Z
	case 1:
		goto aH
	default:
		goto aA
	}
Q:
	eP = m.G1
	eQ = Fn3913(m, l3, l1+l2<<2, b+64, b+96, l2, ba, eP+61317)
	a = m.M
	if eQ < 0 {
		goto n
	}
	cc = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if cc != 0 {
		x = cc
		goto aI
	}
	eR = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[306])))
	cd = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cd {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = cd + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aA
	x = aA
aI:
	if 5 < uint32(l2) {
		i = x
		goto a
	}
	eS = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if eS != 0 {
		goto aK
	}
	P = l2
	goto c
R:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)))
	cb = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < cb {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = cb + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bh
	goto Q
S:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < ca {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = ca + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bg
	goto R
T:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < b9 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = b9 + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bf
	goto S
U:
	be = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < b8 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = b8 + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = be
	goto T
V:
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	b7 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < b7 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = b7 + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bd
	goto U
W:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	b6 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < b6 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = b6 + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bc
	goto V
az:
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	b5 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < b5 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = b5 + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bb
	goto W
aK:
	bi = l2 + 1
	if bi == 6 {
		i = x
		goto a
	}
	eT = *(*int32)(unsafe.Add(a, uint32(b+96+bi<<2)))
	if eT == 0 {
		P = bi
		goto c
	}
	bj = l2 + 2
	if bj == 6 {
		i = x
		goto a
	}
	eU = *(*int32)(unsafe.Add(a, uint32(b+96+bj<<2)))
	if eU == 0 {
		P = bj
		goto c
	}
	bk = l2 + 3
	if bk == 6 {
		i = x
		goto a
	}
	eV = *(*int32)(unsafe.Add(a, uint32(b+96+bk<<2)))
	if eV == 0 {
		P = bk
		goto c
	}
	bl = l2 + 4
	if bl == 6 {
		i = x
		goto a
	}
	eW = *(*int32)(unsafe.Add(a, uint32(b+96+bl<<2)))
	if eW == 0 {
		P = bl
		goto c
	}
	bm = l2 + 5
	if bm == 6 {
		i = x
		goto a
	}
	eX = *(*int32)(unsafe.Add(a, uint32(b+96+bm<<2)))
	if eX == 0 {
		P = bm
		goto c
	}
	i = x
	goto a
Z:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	cf = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < cf {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = cf + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cg = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < cg {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = cg + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < ch {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = ch + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ci {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = ci + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < cj {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = cj + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(l1)))
	ck = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < ck {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = ck + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bt
	if bn != 0 {
		i = bn
		goto a
	}
	eY = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[306])))
	cl = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cl {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = cl + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aC
	i = aC
	goto a
aH:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ce = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ce {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = ce + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aB
	bn = aB
	goto Z
aB:
	cm = Q + 5883
	goto aC
aD:
	cn = 6
	goto aE
D:
	d8 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < d8 {
		A = as
		J = au
		B = av
		C = aw
		D = ax
		goto j
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = d9
	if d9 != 0 {
		A = as
		J = au
		B = av
		C = aw
		D = ax
		goto j
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	A = as
	J = au
	B = av
	C = aw
	D = ax
	goto j
k:
	d1 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < d1 {
		goto aa
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = d2
	if d2 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aa:
	if I == 0 {
		goto E
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < d3 {
		goto E
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = d4
	if d4 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
E:
	if H == 0 {
		goto F
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < d5 {
		goto F
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = d6
	if d6 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
F:
	d7 = m.G1
	Fn3858(m, d7+61304, aT, d7+2595)
	a = m.M
	bZ = 0
	if ao == bZ {
		A = an
		J = ap
		B = bZ
		C = aq
		D = ar
		goto j
	}
	as = an
	at = ao
	au = ap
	av = bZ
	aw = aq
	ax = ar
	goto D
d:
	an = af
	O = ag
	ao = ah
	H = 0
	ap = ai
	aq = aj
	ar = ak
	I = al
	aT = am
	goto k
ab:
	d0 = 0
	af = c
	ag = d
	ah = dY
	ai = f
	aj = e
	ak = d0
	al = d0
	am = dZ
	goto d
ac:
	dY = 0
	dZ = 120
	goto ab
e:
	an = c
	O = d
	ao = ac
	H = ad
	ap = f
	aq = e
	ar = 0
	I = ae
	aT = bA
	goto k
G:
	dX = m.G1
	Fn3858(m, dX+61304, bY, dX+2595)
	a = m.M
	as = bT
	at = bV
	au = bW
	av = 0
	aw = bX
	ax = bU
	goto D
b:
	f2 = m.G1
	aQ = m.Env.PyObject_Str(m, e3)
	a = m.M
	if aQ == 0 {
		goto ad
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[307])))
	f4 = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	f5 = m.G27
	if f4 == f5 {
		t = aQ
		goto a0
	}
	dK = Fn3940(m, aQ, f3)
	a = m.M
	if dK == 0 {
		goto ad
	}
	t = dK
a0:
	f6 = m.G1
	bN = 0
	bO = 126
	aR = m.Env.PyObject_Str(m, l)
	a = m.M
	if aR == bN {
		goto ae
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[307])))
	f8 = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	f9 = m.G27
	if f8 == f9 {
		w = aR
		goto a1
	}
	dL = Fn3940(m, aR, f7)
	a = m.M
	if dL == 0 {
		goto ae
	}
	w = dL
a1:
	ga = m.G1
	aS = m.Env.PyObject_Str(m, k)
	a = m.M
	if aS == 0 {
		goto af
	}
	gb = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[307])))
	gc = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	gd = m.G27
	if gc == gd {
		z = aS
		goto a2
	}
	dM = Fn3940(m, aS, gb)
	a = m.M
	if dM == 0 {
		goto af
	}
	z = dM
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	dN = *(*int32)(unsafe.Add(a, uint32(t)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	dO = *(*int32)(unsafe.Add(a, uint32(w)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	ge = *(*int32)(unsafe.Add(a, uint32(w)+8))
	gf = *(*int32)(unsafe.Add(a, uint32(t)+8))
	gg = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bP = 25
	bQ = 31
	bR = 2
	bS = 7
	dP = *(*int32)(unsafe.Add(a, uint32(z)+16))
	dQ = Fn3941(m, b+64, 3, ge+gf+gg, dO<<(uint(bP)%32)>>(uint(bQ)%32)+int32(uint32(dO)>>(uint(bR)%32))&bS|(dN<<(uint(bP)%32)>>(uint(bQ)%32)+int32(uint32(dN)>>(uint(bR)%32))&bS)|(dP<<(uint(bP)%32)>>(uint(bQ)%32)+int32(uint32(dP)>>(uint(bR)%32))&bS))
	a = m.M
	if dQ != 0 {
		goto a3
	}
	an = o
	O = t
	ao = l
	H = w
	ap = k
	aq = q
	ar = p
	I = z
	aT = bO
	goto k
a4:
	cE = 0
	d = m.Env.PyList_New(m, cE)
	a = m.M
	if d != 0 {
		goto a5
	}
	b0 = c
	b1 = 120
	b2 = e
	b3 = cE
	goto X
aG:
	aE = 0
	e4 = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[308])))
	cs = Fn3952(m, r, e5)
	a = m.M
	if !(aE <= cs) {
		R = aE
		S = 115
		T = 0
		goto i
	}
	if aD == 0 {
		goto ag
	}
	if cs == 0 {
		goto ag
	}
	e6 = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[309])))
	e7 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(e7)+72))
	if cu == 0 {
		goto a6
	}
	e8 = m.T0[cu].(func(*base.Module, int32, int32) int32)(m, g, ct)
	a = m.M
	bu = e8
a7:
	bv = 0
	if bu == bv {
		goto a8
	}
	cv = 0
	o = cv
	k = f
	p = cv
	l = bu
	q = bv
	goto b
ag:
	cw = *(*int32)(unsafe.Add(a, uint32(r)+4))
	fa = m.G28
	fb = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[310])))
	if cw != fa {
		goto a9
	}
	bw = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if bw&1 == 0 {
		goto ba
	}
	fc = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	e = fc
f:
	if e != 0 {
		goto bb
	}
	R = aE
	S = 118
	T = 0
	goto i
a6:
	e9 = m.Env.PyObject_GetAttr(m, g, ct)
	a = m.M
	bu = e9
	goto a7
a8:
	R = 0
	S = 116
	T = bv
	goto i
bc:
	cA = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if cy != 0 {
		goto bd
	}
	cB = cA
be:
	fl = m.Env.PyLong_FromLong(m, cB+-1)
	a = m.M
	e = fl
	goto f
a9:
	fi = m.G29
	if cw != fi {
		goto bf
	}
	gr = *(*float64)(unsafe.Add(a, uint32(r)+8))
	fj = m.Env.PyFloat_FromDouble(m, base.F64_add(gr, float64(-1)))
	a = m.M
	e = fj
	goto f
ba:
	cy = bw & 2
	cz = int32(uint32(bw) >> 3)
	if cz == 1 {
		goto bc
	}
	if cz != 2 {
		goto bg
	}
	gp = int64(*(*uint32)(unsafe.Add(a, uint32(r)+16)))
	gq = int64(*(*uint32)(unsafe.Add(a, uint32(r)+12)))
	eM = gp<<30 | gq
	if cy != 0 {
		goto bh
	}
	eN = eM
bi:
	fd = m.Env.PyLong_FromLongLong(m, eN+-1)
	a = m.M
	e = fd
	goto f
bg:
	fe = m.G28
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+48))
	fg = *(*int32)(unsafe.Add(a, uint32(ff)+4))
	fh = m.T0[fg].(func(*base.Module, int32, int32) int32)(m, r, cx)
	a = m.M
	e = fh
	goto f
bh:
	eN = 0 - eM
	goto bi
bf:
	fk = m.Env.PyNumber_Subtract(m, r, cx)
	a = m.M
	e = fk
	goto f
bd:
	cB = 0 - cA
	goto be
bb:
	fm = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[311])))
	fn = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(fn)+72))
	if cD == 0 {
		goto bj
	}
	fo = m.T0[cD].(func(*base.Module, int32, int32) int32)(m, g, cC)
	a = m.M
	c = fo
bk:
	if c != 0 {
		goto a4
	}
	R = aE
	S = 119
	T = e
	goto i
bj:
	fp = m.Env.PyObject_GetAttr(m, g, cC)
	a = m.M
	c = fp
	goto bk
a5:
	cF = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[312])))
	bx = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[313])))
	fr = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, fq, bx, fr)
	a = m.M
	if U == 0 {
		goto bl
	}
	cG = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cG {
		u = U
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = cG + 1
	u = U
ah:
	fv = *(*int32)(unsafe.Add(a, uint32(u)+4))
	fw = m.G21
	if fv == fw {
		goto bm
	}
	K = 0
	V = u
	cN = b + 68
	cO = -2147483646
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cq
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = co
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = K
	j = Fn3857(m, V, cN, cO)
	a = m.M
	if K == 0 {
		goto H
	}
	cP = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cP {
		goto H
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cQ
	if cQ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
H:
	cR = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cR {
		goto ai
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cS
	if cS != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ai:
	bA = 120
	aF = 0
	if j == aF {
		dY = aF
		dZ = bA
		goto ab
	}
	cT = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fx = m.G32
	if cT == fx {
		goto bo
	}
	fy = m.G31
	if cT != fy {
		goto bp
	}
bo:
	cU = *(*int32)(unsafe.Add(a, uint32(j)))
	if cU <= 1073741823 {
		goto bq
	}
	h = j
	aK = 0
	W = 0
I:
	E = aK
	n = 0
br:
	if W != 0 {
		goto bs
	}
	fB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fC = m.G32
	cZ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if fB != fC {
		goto bt
	}
	if cZ <= E {
		goto l
	}
	fD = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(fD+E<<2)))
	c0 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if c0 < 1073741824 {
		c2 = c0
		bE = bC
		goto aj
	}
	bF = bC
ak:
	du = E + 1
	X = bF
bu:
	if n == 0 {
		goto J
	}
	dv = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dv {
		goto J
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dw
	if dw != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
J:
	dx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dx {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dx + 1
bv:
	fY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fZ = m.G21
	if fY == fZ {
		goto bw
	}
	y = 0
	F = c
	aN = b + 68
	aO = -2147483646
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	G = Fn3857(m, F, aN, aO)
	a = m.M
	if y == 0 {
		goto L
	}
	dC = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dC {
		goto L
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dD
	if dD != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
L:
	dE = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dE {
		goto al
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dF
	if dF != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
al:
	if G != 0 {
		goto bx
	}
	aa = 0
	ab = X
am:
	bM = 0
	dI = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dI {
		ac = bM
		ad = h
		ae = aa
		goto e
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dJ
	if dJ != 0 {
		ac = bM
		ad = h
		ae = aa
		goto e
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	ac = bM
	ad = h
	ae = aa
	goto e
bl:
	cH = m.Env.PyErr_Occurred(m)
	a = m.M
	if cH == 0 {
		goto by
	}
	fs = m.G16
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	fu = m.Env.PyErr_GivenExceptionMatches(m, cH, ft)
	a = m.M
	if fu == 0 {
		goto ac
	}
	m.Env.PyErr_Clear(m)
	a = m.M
by:
	cI = Fn3865(m, bx)
	a = m.M
	if cI == 0 {
		goto ac
	}
	u = cI
	goto ah
bm:
	by = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cJ = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < cJ {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = cJ + 1
bz:
	cK = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < cK {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = cK + 1
bA:
	cL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cL {
		goto an
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cM
	if cM != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
an:
	K = bz
	V = by
	cN = b + 64
	cO = 3
	goto bn
ao:
	if 1073741823 < bB {
		h = aH
		aK = aI
		W = aJ
		goto I
	}
	cY = bB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cY
	if cY != 0 {
		h = aH
		aK = aI
		W = aJ
		goto I
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	h = aH
	aK = aI
	W = aJ
	goto I
bp:
	aG = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if aG != 0 {
		goto bB
	}
	af = c
	ag = d
	ah = aF
	ai = f
	aj = e
	ak = 0
	al = j
	am = bA
	goto d
bq:
	cV = cU + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = cV
	cW = 0
	bB = cV
	aH = j
	aI = cW
	aJ = cW
	goto ao
bB:
	fz = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(fz)+112))
	if cX == 0 {
		ac = aF
		ad = aG
		ae = j
		goto e
	}
	fA = *(*int32)(unsafe.Add(a, uint32(j)))
	bB = fA
	aH = aG
	aI = -1
	aJ = cX
	goto ao
bC:
	aa = G
	ab = X
	goto am
M:
	b0 = c
	b1 = bH
	b2 = e
	b3 = d
	goto X
bD:
	bG = 0
	da = Fn3953(m, L, cq)
	a = m.M
	if bG <= da {
		goto bE
	}
	af = c
	ag = L
	ah = bG
	ai = f
	aj = e
	ak = d
	al = 0
	am = 121
	goto d
bF:
	c9 = 0
	if n != 0 {
		aa = c9
		ab = n
		goto am
	}
	ac = 0
	ad = h
	ae = c9
	goto e
l:
	c5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < c5 {
		goto ap
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = c6
	if c6 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ap:
	if n == 0 {
		goto N
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c7 {
		goto N
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c8
	if c8 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
N:
	L = m.Env.PyLong_FromSsize_t(m, aD)
	a = m.M
	if L != 0 {
		goto bD
	}
	bH = 121
	goto M
bs:
	c3 = m.T0[W].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if c3 != 0 {
		du = E
		X = c3
		goto bu
	}
	c4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c4 == 0 {
		goto l
	}
	fE = m.G23
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = Fn3950(m, c4, fF)
	a = m.M
	if fG == 0 {
		goto bF
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
aj:
	*(*int32)(unsafe.Add(a, uint32(bE))) = c2 + 1
	bF = bE
	goto ak
bt:
	if cZ <= E {
		goto l
	}
	bD = *(*int32)(unsafe.Add(a, uint32(h+16+E<<2)))
	c1 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < c1 {
		bF = bD
		goto ak
	}
	c2 = c1
	bE = bD
	goto aj
bE:
	db = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < db {
		goto aq
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dc
	if dc != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aq:
	if da == 0 {
		goto m
	}
	fH = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[309])))
	fI = *(*int32)(unsafe.Add(a, uint32(g)+4))
	de = *(*int32)(unsafe.Add(a, uint32(fI)+72))
	if de == 0 {
		goto bG
	}
	fJ = m.T0[de].(func(*base.Module, int32, int32) int32)(m, g, dd)
	a = m.M
	s = fJ
bH:
	if s != 0 {
		goto bI
	}
	bH = 122
	goto M
m:
	dj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dj {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = dj + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	fN = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	v = m.Env.PyObject_VectorcallMethod(m, fO, b+64, int32(-2147483645), int32(0))
	a = m.M
	dk = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dk {
		goto ar
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dl
	if dl != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ar:
	if v != 0 {
		goto bK
	}
	bH = 123
	goto M
bG:
	fK = m.Env.PyObject_GetAttr(m, g, dd)
	a = m.M
	s = fK
	goto bH
bI:
	df = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if df <= aL {
		goto as
	}
	if aL <= df>>1 {
		goto as
	}
	dg = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dg {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = dg + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aL + 1
	fL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(fL+aL<<2))) = s
bM:
	dh = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dh {
		goto m
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = di
	if di != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto m
as:
	fM = m.Env.PyList_Append(m, d, s)
	a = m.M
	if fM != -1 {
		goto bM
	}
	af = c
	ag = s
	ah = bG
	ai = f
	aj = e
	ak = d
	al = 0
	am = 122
	goto d
bK:
	if aD != 1 {
		o = c
		k = f
		p = d
		l = v
		q = e
		goto b
	}
	fP = m.G9
	if i == fP {
		goto at
	}
	fQ = m.G10
	if i == fQ {
		goto at
	}
	fR = m.G5
	if i != fR {
		goto bN
	}
at:
	fS = m.G9
	dn = base.B2i32(i == fS)
bO:
	if dn != 0 {
		goto bP
	}
	o = c
	k = f
	p = d
	l = v
	q = e
	goto b
au:
	bT = c
	bU = d
	bV = v
	bW = f
	bX = e
	bY = 124
	goto G
bN:
	dm = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if dm < 0 {
		goto au
	}
	dn = dm
	goto bO
bP:
	fT = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[315])))
	fU = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(fU)+72))
	if dp == 0 {
		goto bQ
	}
	fV = m.T0[dp].(func(*base.Module, int32, int32) int32)(m, g, do)
	a = m.M
	N = fV
bR:
	if N == 0 {
		goto au
	}
	dq = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dq {
		goto av
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dr
	if dr != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
av:
	fX = m.G5
	if N == fX {
		goto bS
	}
	o = c
	k = f
	p = d
	l = v
	q = e
	goto b
bQ:
	fW = m.Env.PyObject_GetAttr(m, g, do)
	a = m.M
	N = fW
	goto bR
bS:
	aM = Fn3954(m, i, f)
	a = m.M
	if aM == 0 {
		bT = c
		bU = d
		bV = v
		bW = f
		bX = e
		bY = 125
		goto G
	}
	ds = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ds {
		o = c
		k = aM
		p = d
		l = v
		q = e
		goto b
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dt
	if dt != 0 {
		o = c
		k = aM
		p = d
		l = v
		q = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	o = c
	k = aM
	p = d
	l = v
	q = e
	goto b
bw:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dy = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dy {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = dy + 1
bT:
	dz = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dz {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = dz + 1
bU:
	bI = 3
	bJ = b + 64
	dA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dA {
		y = Z
		F = Y
		aN = bJ
		aO = bI
		goto K
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dB
	if dB != 0 {
		y = Z
		F = Y
		aN = bJ
		aO = bI
		goto K
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	y = Z
	F = Y
	aN = bJ
	aO = bI
	goto K
bx:
	f0 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f0 <= bK {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bK + 1
	f1 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(f1+bK<<2))) = G
	aP = 0
O:
	if aP == 0 {
		E = du
		n = X
		goto br
	}
	goto bC
bV:
	bL = m.Env.PyList_Append(m, d, G)
	a = m.M
	dG = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dG {
		aP = bL
		goto O
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dH
	if dH != 0 {
		aP = bL
		goto O
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	aP = bL
	goto O
ad:
	bT = o
	bU = p
	bV = l
	bW = k
	bX = q
	bY = 126
	goto G
ae:
	af = o
	ag = t
	ah = l
	ai = k
	aj = q
	ak = p
	al = bN
	am = bO
	goto d
af:
	an = o
	O = t
	ao = l
	H = w
	ap = k
	aq = q
	ar = p
	I = bN
	aT = bO
	goto k
a3:
	dR = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dR {
		goto aw
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dS
	if dS != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aw:
	dT = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dT {
		goto ax
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dU
	if dU != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ax:
	dV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dV {
		goto ay
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dW
	if dW != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ay:
	as = o
	at = l
	au = k
	av = dQ
	aw = q
	ax = p
	goto D
}
func Fn4933(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b3, fE, b, fF, bj, bk, b4, fG, fH, J, fI, bl, b5, fJ, bm, b6 int32
	var K, fK, b7, b8, fL, fM, fN, b9, ca, bn, cb, bo, at, U, l, au int32
	var V, fO, fP, c, cc, cd, ce, cf, cg, fQ, fR, fS, fT, ch, ci, cj int32
	var ck, bp, cl, av, fU, W, fV, fW, bq, fX, fY, fZ, f0, cm, r, f1 int32
	var f2, f3, f4, f5, br, cn, co, cp, cq, f6, f7, X, f8, f9, bs, ga int32
	var gb, gc, cr, s, gd, ge, gf, gg, gh, bt, cs, ct, cu, gi, Y, cv int32
	var cw, cx, bu, bv, aw, Z, cy, cz, gj, bw, gk, aa, cA, cB, gl, gm int32
	var gn, cC, t, gp, gq, bx, by, cD, cE, cF, cG, L, ab, cH, cI, cJ int32
	var ax, cK, cL, cM, cN, cO, cP, n, u, gr, bz, B, gs, cQ, bA, cR int32
	var bB, cS, gt, C, k, o, cT, gu, bC, gv, ac, cU, cV, gw, gx, gy int32
	var cW, v, gz, gA, bD, bE, cX, cY, cZ, c0, c1, ad, N, c2, e, c3 int32
	var c4, c5, c6, c7, gB, gC, c8, c9, ay, da, gD, bF, az, db, gE, dc int32
	var bG, dd, de, ae, gF, gG, gH, gI, df, dg, gJ, gK, gL, aA, dh, aB int32
	var di, bH, dj, dk, dl, bI, dm, af, ag, ah, dn, do, i, dp, dq, gM int32
	var gN, aC, x, dr, gO, O, gP, D, gQ, gR, ds, dt, du, dv, dw, dx int32
	var d, p, h, dy, dz, gS, gT, dA, aD, dB, dC, dD, dE, dF, gU, gV int32
	var dG, dH, dI, dJ, aE, gW, dK, dL, dM, dN, dO, bJ, j, aF, E, y int32
	var gX, gY, dP, gZ, bK, dQ, bL, dR, bM, dS, bN, dT, dU, g0, g1, g2 int32
	var dV, dW, dX, dY, dZ, d0, F, d1, d2, d3, g3, g4, d4, d5, d6, d7 int32
	var d8, z, d9, ea, eb, ec, ed, ee, aG, aH, aI, aJ, bO, bP, ef, eg int32
	var g5, g6, g7, g8, g9, aK, eh, ei, G, ej, ek, el, em, en, A, eo int32
	var ai, ep, aj, eq, f, q, er, ha, bQ, hb, ak, es, et, hc, hd, he int32
	var eu, g, hf, hg, hh, hi, ev, hj, ew, bR, ex, bS, bT, ey, ez, bU int32
	var eA, hk, al, eB, bV, bW, eC, hl, eD, bX, P, hm, hn, ho, aL, bY int32
	var eE, bZ, eF, hp, eG, b0, eH, hq, eI, am, b1, hr, aM, eJ, eK, hs int32
	var ht, aN, eL, eM, eN, eO, eP, eQ, aO, aP, eR, eS, eT, eU, aQ, eV int32
	var eW, eX, eY, eZ, e0, e1, Q, e2, e3, e4, e5, e6, w, R, S, T int32
	var e7, e8, e9, fa, fb, fc, fd, aR, aS, aT, aU, aV, aW, aX, aY, fe int32
	var aZ, ff, fg, fh, fi, fj, fk, a0, a1, a2, a3, a4, a5, a6, a7, fl int32
	var fm, a8, a9, ba, bb, bc, H, I, fn, fo, fp, fq, b2, fr, bd, be int32
	var bf, bg, bh, fs, an, ao, ap, aq, ar, ft, fu, fv, fw, fx, fy, fz int32
	var fA, bi, fB, fC, fD, as int32
	var hu int64
	_, _, _, _, _ = fN, gI, gL, g9, ht
	b3 = 0
	fE = m.G0
	b = fE - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b3
	fF = m.G1
	hu = *(*int64)(unsafe.Add(a, uint32(fF)+uint32(_consts[316])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hu
	if l3 == b3 {
		goto W
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bj <= -1 {
		goto c
	}
	if bj == 0 {
		goto W
	}
	switch l2 {
	case 0:
		goto X
	case 1:
		goto aT
	default:
	}
aU:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 41486
	fK = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fK
	if -1 < l2 {
		goto aV
	}
	b7 = K + 5883
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b7
	if -1 < l2 {
		goto aX
	}
	b8 = K + 21920
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b8
	fL = m.G12
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	fN = m.Env.PyErr_Format(m, fM, K+104287, b)
	a = m.M
c:
	fD = m.G1
	Fn4766(m, fD+41479, 812, fD+922)
	a = m.M
	as = 0
h:
	m.G0 = b + 96
	return as
Y:
	au = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < au {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = au + 1
	if au == 1073741823 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = au + 2
Z:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = V
	fO = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l
	c = m.Env.PyObject_VectorcallMethod(m, fP, b+80, int32(-2147483647), V)
	a = m.M
	cc = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cc {
		goto aa
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cd
	if cd != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aa:
	if c != 0 {
		goto aZ
	}
	ce = 0
	bd = l
	be = ce
	bf = V
	bg = 822
	bh = ce
t:
	fs = m.G1
	Fn4766(m, fs+41479, bg, fs+922)
	a = m.M
	an = 0
	ao = bd
	ap = be
	aq = bf
	ar = bh
a0:
	if ar == 0 {
		goto u
	}
	ft = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ft {
		goto u
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = fu
	if fu != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
u:
	if ap == 0 {
		goto v
	}
	fv = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fv {
		goto v
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fw
	if fw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
v:
	if aq == 0 {
		goto w
	}
	fx = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < fx {
		goto w
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = fy
	if fy != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
w:
	if ao == 0 {
		goto x
	}
	fz = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fz {
		goto x
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fA
	if fA != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
x:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bi == 0 {
		as = an
		goto h
	}
	fB = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fB {
		as = an
		goto h
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = fC
	if fC != 0 {
		as = an
		goto h
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
	as = an
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = U
	l = U
	goto Y
y:
	*(*int32)(unsafe.Add(a, uint32(at))) = bo + 1
	U = at
	goto i
a1:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)))
	cb = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741824 <= cb {
		U = bn
		goto i
	}
	bo = cb
	at = bn
	goto y
a2:
	if J == 0 {
		goto c
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b9 {
		goto c
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ca
	if ca != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto c
W:
	switch l2 {
	case 0:
		goto a3
	case 1:
		goto a1
	default:
		goto aU
	}
X:
	fG = m.G1
	fH = Fn4845(m, l3, l1+l2<<2, b+80, b+76, l2, bj, fG+41486)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if fH < 0 {
		goto a2
	}
	if J != 0 {
		l = J
		goto Y
	}
	fI = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[318])))
	b5 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if b5 < 1073741824 {
		bo = b5
		at = bl
		goto y
	}
	U = bl
	goto i
aT:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)))
	b4 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < b4 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = b4 + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bk
	goto X
a3:
	fJ = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[318])))
	b6 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if b6 < 1073741824 {
		bo = b6
		at = bm
		goto y
	}
	U = bm
	goto i
aV:
	b7 = K + 5130
	goto aW
aX:
	b8 = K + 104833
	goto aY
aZ:
	cf = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cf {
		goto ab
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cg
	if cg != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ab:
	fQ = m.G9
	if c == fQ {
		goto ac
	}
	fR = m.G10
	if c == fR {
		goto ac
	}
	fS = m.G5
	if c != fS {
		goto a5
	}
ac:
	fT = m.G9
	ck = base.B2i32(c == fT)
a6:
	if ck == 0 {
		goto j
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bp {
		av = bp
		goto a7
	}
	cl = bp + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = cl
	av = cl
a7:
	fU = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[319])))
	fV = m.G5
	if W != fV {
		goto a8
	}
	fW = m.G5
	if c != fW {
		goto k
	}
	Z = av
z:
	if 1073741823 < Z {
		goto j
	}
	cy = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cy
	if cy != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	cz = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[320])))
	bw = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[321])))
	gk = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, gj, bw, gk)
	a = m.M
	if aa == 0 {
		goto a9
	}
	cA = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cA {
		t = aa
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = cA + 1
	t = aa
ad:
	gp = *(*int32)(unsafe.Add(a, uint32(t)+4))
	gq = m.G21
	if gp == gq {
		goto ba
	}
	L = 0
	ab = t
	cH = b + 84
	cI = -2147483648
bb:
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cJ
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	ax = Fn4772(m, ab, cH, cI)
	a = m.M
	if L == cJ {
		goto A
	}
	cK = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cK {
		goto A
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cL
	if cL != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
A:
	cM = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cM {
		goto ae
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cN
	if cN != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ae:
	if ax != 0 {
		goto bc
	}
	b2 = 0
af:
	fr = 0
	bd = c
	be = fr
	bf = b2
	bg = 824
	bh = fr
	goto t
a5:
	ch = 0
	ci = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if ch <= ci {
		ck = ci
		goto a6
	}
	cj = 0
	bd = c
	be = ch
	bf = cj
	bg = 823
	bh = cj
	goto t
l:
	if I == 0 {
		goto B
	}
	fn = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fn {
		goto B
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fo
	if fo != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
B:
	if H == 0 {
		goto C
	}
	fp = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fp {
		goto C
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fq
	if fq != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
C:
	bd = a8
	be = a9
	bf = ba
	bg = bb
	bh = bc
	goto t
ag:
	fl = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fl {
		a8 = a0
		a9 = a2
		ba = a3
		bb = a4
		bc = a5
		H = a6
		I = a7
		goto l
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fm
	if fm != 0 {
		a8 = a0
		a9 = a2
		ba = a3
		bb = a4
		bc = a5
		H = a6
		I = a7
		goto l
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	a8 = a0
	a9 = a2
	ba = a3
	bb = a4
	bc = a5
	H = a6
	I = a7
	goto l
m:
	u = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gr = *(*int32)(unsafe.Add(a, uint32(u)+92))
	bz = gr
bd:
	B = *(*int32)(unsafe.Add(a, uint32(bz)))
	if B == 0 {
		goto be
	}
	gs = m.G5
	if B != gs {
		goto bf
	}
be:
	cQ = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	if cQ != 0 {
		bz = cQ
		goto bd
	}
	bA = 0
	C = bA
	k = bA
	o = bA
bg:
	cT = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[320])))
	bC = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[322])))
	gv = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, gu, bC, gv)
	a = m.M
	if ac == 0 {
		goto bh
	}
	cU = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cU {
		v = ac
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = cU + 1
	v = ac
ah:
	gz = *(*int32)(unsafe.Add(a, uint32(v)+4))
	gA = m.G21
	if gz == gA {
		goto bi
	}
	c1 = -2147483647
	ad = v
	N = 0
	c2 = b + 84
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = N
	e = Fn4772(m, ad, c2, c1)
	a = m.M
	if N == 0 {
		goto D
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < c3 {
		goto D
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = c4
	if c4 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
D:
	c5 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < c5 {
		goto ai
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = c6
	if c6 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ai:
	if e == 0 {
		goto a
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gB = m.G31
	if c7 == gB {
		goto bk
	}
	gC = m.G32
	if c7 != gC {
		goto bl
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if c8 != 3 {
		ae = c8
		goto aj
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(c9)))
	da = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < da {
		bF = c9
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = da + 1
	gD = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bF = gD
bm:
	az = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	db = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < db {
		dc = bF
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = db + 1
	gE = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dc = gE
bn:
	bG = *(*int32)(unsafe.Add(a, uint32(dc)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(bG)))
	if dd <= 1073741823 {
		dk = dd
		dl = az
		bI = bG
		dm = ay
		goto ak
	}
	af = az
	ag = bG
	ah = ay
al:
	dn = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dn {
		d = af
		p = ag
		h = ah
		goto n
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = do
	if do == 0 {
		du = e
		dv = af
		dw = ag
		dx = ah
		goto am
	}
	d = af
	p = ag
	h = ah
n:
	dy = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dy {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dy + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	dz = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gS
	gT = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	dA = 0
	aD = m.Env.PyObject_VectorcallMethod(m, gT, b+80, int32(-2147483645), dA)
	a = m.M
	dB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dB {
		goto an
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dC
	if dC != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
an:
	if aD != 0 {
		goto bp
	}
	aG = 0
	aH = n
	aI = 830
E:
	aR = aH
	aS = aG
	aT = d
	aU = p
	aV = aI
	aW = h
	aX = 0
	aY = dA
ao:
	fe = *(*int32)(unsafe.Add(a, uint32(u)+92))
	aZ = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = C
	if aZ == 0 {
		goto F
	}
	ff = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < ff {
		goto F
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fg
	if fg != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
F:
	if k == 0 {
		goto G
	}
	fh = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fh {
		goto G
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fi
	if fi != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
G:
	if o == 0 {
		goto H
	}
	fj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fj {
		goto H
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fk
	if fk != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
H:
	if aS == 0 {
		a8 = aR
		a9 = aT
		ba = aU
		bb = aV
		bc = aW
		H = aX
		I = aY
		goto l
	}
	a0 = aR
	a1 = aS
	a2 = aT
	a3 = aU
	a4 = aV
	a5 = aW
	a6 = aX
	a7 = aY
	goto ag
I:
	aw = 0
	a0 = c
	a1 = c
	a2 = aw
	a3 = aw
	a4 = bu
	a5 = bv
	a6 = aw
	a7 = aw
	goto ag
ap:
	bu = cx
	bv = 0
	goto I
aq:
	if cq == 0 {
		goto bq
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(c)))
	Z = f6
	goto z
k:
	cm = 823
	r = m.Env.PyObject_RichCompare(m, c, W, int32(2))
	a = m.M
	if r == 0 {
		cx = cm
		goto ap
	}
	f1 = m.G9
	if r == f1 {
		goto ar
	}
	f2 = m.G10
	if r == f2 {
		goto ar
	}
	f3 = m.G5
	if r != f3 {
		goto br
	}
ar:
	f4 = m.G9
	br = base.B2i32(r == f4)
bs:
	cn = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cn {
		goto as
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = co
	if co != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
as:
	cp = 0
	if br < cp {
		bu = cm
		bv = cp
		goto I
	}
	cq = br
	goto aq
a8:
	bq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fX = m.G29
	if bq == fX {
		goto k
	}
	fY = m.G28
	if bq != fY {
		goto bt
	}
	if c == W {
		Z = av
		goto z
	}
	goto k
bt:
	fZ = m.G27
	if bq != fZ {
		goto k
	}
	if c == W {
		Z = av
		goto z
	}
	f0 = m.Env.PyUnicode_Equal(m, c, W)
	a = m.M
	cq = base.B2i32(f0 != 0)
	goto aq
br:
	f5 = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	br = f5
	goto bs
bq:
	f7 = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[325])))
	f8 = m.G5
	if X != f8 {
		goto bu
	}
	f9 = m.G5
	if c != f9 {
		goto o
	}
	Y = 1
p:
	cv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cv {
		goto at
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cw
	if cw != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
at:
	if Y != 0 {
		goto j
	}
	n = c
	goto m
bv:
	gi = m.Env.PyUnicode_Equal(m, c, X)
	a = m.M
	Y = base.B2i32(gi != 0)
	goto p
o:
	cr = 823
	s = m.Env.PyObject_RichCompare(m, c, X, int32(2))
	a = m.M
	if s == 0 {
		cx = cr
		goto ap
	}
	gd = m.G9
	if s == gd {
		goto au
	}
	ge = m.G10
	if s == ge {
		goto au
	}
	gf = m.G5
	if s != gf {
		goto bw
	}
au:
	gg = m.G9
	bt = base.B2i32(s == gg)
bx:
	cs = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cs {
		goto av
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ct
	if ct != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
av:
	cu = 0
	if bt < cu {
		bu = cr
		bv = cu
		goto I
	}
	Y = bt
	goto p
bu:
	bs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ga = m.G29
	if bs == ga {
		goto o
	}
	gb = m.G28
	if bs != gb {
		goto by
	}
	if c != X {
		goto o
	}
	Y = 1
	goto p
by:
	gc = m.G27
	if bs != gc {
		goto o
	}
	if c != X {
		goto bv
	}
	Y = 1
	goto p
bw:
	gh = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	bt = gh
	goto bx
a9:
	cB = m.Env.PyErr_Occurred(m)
	a = m.M
	if cB == 0 {
		goto bz
	}
	gl = m.G16
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	gn = m.Env.PyErr_GivenExceptionMatches(m, cB, gm)
	a = m.M
	if gn == 0 {
		b2 = V
		goto af
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bz:
	cC = Fn4790(m, bw)
	a = m.M
	if cC == 0 {
		b2 = V
		goto af
	}
	t = cC
	goto ad
ba:
	bx = *(*int32)(unsafe.Add(a, uint32(t)+8))
	by = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cD = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < cD {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = cD + 1
bA:
	cE = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < cE {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = cE + 1
bB:
	cF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cF {
		goto aw
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cG
	if cG != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aw:
	L = by
	ab = bx
	cH = b + 80
	cI = 1
	goto bb
bc:
	cO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cO {
		n = ax
		goto m
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cP
	if cP != 0 {
		n = ax
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	n = ax
	goto m
bf:
	cR = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cR {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = cR + 1
bC:
	bB = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < cS {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = cS + 1
bD:
	gt = m.Env.PyException_GetTraceback(m, B)
	a = m.M
	C = B
	k = bB
	o = gt
	goto bg
ax:
	fd = 0
	aR = n
	aS = e8
	aT = fd
	aU = e9
	aV = fa
	aW = fd
	aX = fb
	aY = fc
	goto ao
ay:
	e8 = f
	e9 = 0
	fa = 827
	fb = A
	fc = q
	goto ax
b:
	e7 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < e7 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = e7 + 1
bE:
	an = w
	ao = w
	ap = R
	aq = S
	ar = T
	goto a0
az:
	e6 = 0
	w = n
	R = e6
	S = eZ
	T = e6
	goto b
aA:
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	w = e2
	R = e3
	S = e4
	T = e5
	goto b
a:
	A = *(*int32)(unsafe.Add(a, uint32(u)+88))
	*(*int32)(unsafe.Add(a, uint32(u)+88)) = 0
	if A != 0 {
		goto bF
	}
	eo = 0
	f = eo
	q = eo
J:
	er = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[320])))
	bQ = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[326])))
	hb = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	ak = m.Env.X_PyDict_GetItem_KnownHash(m, ha, bQ, hb)
	a = m.M
	if ak == 0 {
		goto bG
	}
	es = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < es {
		g = ak
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = es + 1
	g = ak
aB:
	if f == g {
		aM = 1
		goto K
	}
	hf = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hg = *(*int32)(unsafe.Add(a, uint32(hf)+84))
	if -1 < hg {
		goto L
	}
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if hh&64 == 0 {
		goto L
	}
	hi = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(hi)+84))
	if -1 < ev {
		goto aC
	}
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if hj&64 == 0 {
		goto aC
	}
	ew = 1
	if f == g {
		al = ew
		goto d
	}
	bR = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if bR == 0 {
		goto bH
	}
	ex = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	if 1 <= ex {
		goto bI
	}
	eB = 0
bJ:
	aM = eB
K:
	eJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eJ {
		goto aD
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eK
	if eK != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aD:
	if A == 0 {
		goto aE
	}
	hs = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if hs == q {
		goto aE
	}
	ht = m.Env.PyException_SetTraceback(m, A, q)
	a = m.M
aE:
	aN = *(*int32)(unsafe.Add(a, uint32(u)+88))
	*(*int32)(unsafe.Add(a, uint32(u)+88)) = A
	if aN == 0 {
		goto M
	}
	eL = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eL {
		goto M
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eM
	if eM != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
M:
	if f == 0 {
		goto N
	}
	eN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eN {
		goto N
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eO
	if eO != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
N:
	if q == 0 {
		goto O
	}
	eP = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eP {
		goto O
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eQ
	if eQ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
O:
	if aM != 0 {
		goto bK
	}
	aO = 0
	e8 = aO
	e9 = aO
	fa = 826
	fb = aO
	fc = aO
	goto ax
bh:
	cV = m.Env.PyErr_Occurred(m)
	a = m.M
	if cV == 0 {
		goto bL
	}
	gw = m.G16
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	gy = m.Env.PyErr_GivenExceptionMatches(m, cV, gx)
	a = m.M
	if gy == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bL:
	cW = Fn4790(m, bC)
	a = m.M
	if cW == 0 {
		goto a
	}
	v = cW
	goto ah
bi:
	bD = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cX = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < cX {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = cX + 1
bM:
	cY = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < cY {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = cY + 1
bN:
	cZ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cZ {
		goto aF
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c0
	if c0 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aF:
	c1 = 2
	ad = bD
	N = bE
	c2 = b + 80
	goto bj
aG:
	m.Env.X_Py_Dealloc(m, en)
	a = m.M
	goto a
q:
	el = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < el {
		goto a
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = em
	if em != 0 {
		goto a
	}
	en = e
	goto aG
r:
	if G == 0 {
		goto a
	}
	ej = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ej {
		goto a
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ek
	if ek != 0 {
		goto a
	}
	en = G
	goto aG
aH:
	eh = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eh {
		G = aK
		goto r
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ei
	if ei != 0 {
		G = aK
		goto r
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	G = aK
	goto r
P:
	ef = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ef {
		goto aI
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eg
	if eg != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aI:
	g5 = Fn4869(m)
	a = m.M
	if g5 != 0 {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bO
	g6 = m.G1
	g7 = m.G22
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	g9 = m.Env.PyErr_Format(m, g8, g6+45284, b+64)
	a = m.M
bO:
	if x == 0 {
		G = aJ
		goto r
	}
	aK = aJ
	goto aH
Q:
	E = bJ
	y = n
bP:
	if aF != 0 {
		goto bQ
	}
	gX = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gY = m.G32
	dP = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if gX != gY {
		goto bR
	}
	if dP <= E {
		goto s
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(gZ+E<<2)))
	dQ = *(*int32)(unsafe.Add(a, uint32(bK)))
	if dQ < 1073741824 {
		bM = bK
		dS = dQ
		goto aJ
	}
	bN = bK
aK:
	d0 = E + 1
	F = bN
bS:
	d1 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < d1 {
		goto aL
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = d2
	if d2 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aL:
	d3 = 0
	g3 = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[327])))
	d4 = m.Env.PySequence_Contains(m, F, g4)
	a = m.M
	if d4 < d3 {
		goto bT
	}
	if d4 == 1 {
		goto bU
	}
	E = d0
	y = F
	goto bP
bV:
	dL = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dL {
		goto aM
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dM
	if dM != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aM:
	dN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dN {
		goto aN
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dO
	if dO != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aN:
	aK = O
	goto aH
am:
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
	d = dv
	p = dw
	h = dx
	goto n
bl:
	i = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if i == 0 {
		goto q
	}
	dp = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dp {
		goto aO
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dq
	if dq != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aO:
	gM = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(gN)+112))
	x = m.T0[aC].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if x != 0 {
		goto bW
	}
	dr = 0
	aJ = dr
	bO = gM + 21920
	bP = dr
	goto P
ak:
	*(*int32)(unsafe.Add(a, uint32(bI))) = dk + 1
	af = dl
	ag = bI
	ah = dm
	goto al
bX:
	aA = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dh = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dh {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = dh + 1
bY:
	aB = *(*int32)(unsafe.Add(a, uint32(e)+20))
	di = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < di {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = di + 1
bZ:
	bH = *(*int32)(unsafe.Add(a, uint32(e)+24))
	dj = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741824 <= dj {
		af = aB
		ag = bH
		ah = aA
		goto al
	}
	dk = dj
	dl = aB
	bI = bH
	dm = aA
	goto ak
aj:
	if ae < 4 {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 3
	gF = m.G1
	gG = m.G22
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	gI = m.Env.PyErr_Format(m, gH, gF+104371, b+32)
	a = m.M
	goto q
bk:
	de = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if de == 3 {
		goto bX
	}
	ae = de
	goto aj
b0:
	if ae < 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ae
	df = m.G1
	if ae == 1 {
		goto b1
	}
	dg = 21920
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = df + dg
	gJ = m.G22
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	gL = m.Env.PyErr_Format(m, gK, df+45284, b+48)
	a = m.M
	goto q
b1:
	dg = 104833
	goto b2
bW:
	gO = m.G1
	O = m.T0[aC].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if O == 0 {
		aJ = 0
		bO = gO + 104833
		bP = 1
		goto P
	}
	gP = m.G1
	D = m.T0[aC].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if D == 0 {
		aJ = O
		bO = gP + 21920
		bP = 2
		goto P
	}
	gQ = m.T0[aC].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	gR = Fn4868(m, gQ, 3)
	a = m.M
	if gR < 0 {
		goto bV
	}
	ds = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ds {
		d = O
		p = D
		h = x
		goto n
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dt
	if dt != 0 {
		d = O
		p = D
		h = x
		goto n
	}
	du = i
	dv = O
	dw = D
	dx = x
	goto am
bp:
	dD = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dD {
		goto aP
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dE
	if dE != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aP:
	dF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gU = m.G32
	if dF == gU {
		goto b3
	}
	gV = m.G31
	if dF != gV {
		goto b4
	}
b3:
	dG = 0
	dH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dH {
		bJ = dG
		j = d
		aF = dG
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dH + 1
	dI = 0
	bJ = dI
	j = d
	aF = dI
	goto Q
b4:
	dJ = 831
	aE = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if aE == 0 {
		aG = 0
		aH = n
		aI = dJ
		goto E
	}
	gW = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(gW)+112))
	if dK != 0 {
		bJ = -1
		j = aE
		aF = dK
		goto Q
	}
	aG = aE
	aH = n
	aI = dJ
	goto E
e:
	if k == 0 {
		goto R
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < d9 {
		goto R
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ea
	if ea != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
R:
	if C == 0 {
		goto S
	}
	eb = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eb {
		goto S
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ec
	if ec != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
S:
	if o == 0 {
		w = z
		R = d
		S = p
		T = h
		goto b
	}
	ed = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ed {
		w = z
		R = d
		S = p
		T = h
		goto b
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ee
	if ee == 0 {
		e2 = z
		e3 = d
		e4 = p
		e5 = h
		goto aA
	}
	w = z
	R = d
	S = p
	T = h
	goto b
aQ:
	m.Env.X_Py_Dealloc(m, d8)
	a = m.M
	z = d7
	goto e
bU:
	d5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < d5 {
		z = F
		goto e
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = d6
	if d6 != 0 {
		z = F
		goto e
	}
	d7 = F
	d8 = j
	goto aQ
bT:
	aR = F
	aS = j
	aT = d
	aU = p
	aV = 832
	aW = h
	aX = d3
	aY = 0
	goto ao
s:
	dV = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dV {
		goto aR
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dW
	if dW != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aR:
	dX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dX {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = dX + 1
b5:
	dY = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dY {
		z = h
		goto e
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dZ
	if dZ == 0 {
		d7 = h
		d8 = y
		goto aQ
	}
	z = h
	goto e
bQ:
	dT = m.T0[aF].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if dT != 0 {
		d0 = E
		F = dT
		goto bS
	}
	dU = m.Env.PyErr_Occurred(m)
	a = m.M
	if dU == 0 {
		goto s
	}
	g0 = m.G23
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	g2 = Fn4842(m, dU, g1)
	a = m.M
	if g2 != 0 {
		goto b6
	}
	aG = j
	aH = y
	aI = 831
	goto E
aJ:
	*(*int32)(unsafe.Add(a, uint32(bM))) = dS + 1
	bN = bM
	goto aK
bR:
	if dP <= E {
		goto s
	}
	bL = *(*int32)(unsafe.Add(a, uint32(j+16+E<<2)))
	dR = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < dR {
		bN = bL
		goto aK
	}
	bM = bL
	dS = dR
	goto aJ
b6:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
bF:
	ai = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ep = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ep {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = ep + 1
b7:
	aj = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if aj == 0 {
		f = ai
		q = 0
		goto J
	}
	eq = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < eq {
		f = ai
		q = aj
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = eq + 1
	f = ai
	q = aj
	goto J
bG:
	et = m.Env.PyErr_Occurred(m)
	a = m.M
	if et == 0 {
		goto b8
	}
	hc = m.G16
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	he = m.Env.PyErr_GivenExceptionMatches(m, et, hd)
	a = m.M
	if he == 0 {
		goto ay
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b8:
	eu = Fn4790(m, bQ)
	a = m.M
	if eu == 0 {
		goto ay
	}
	g = eu
	goto aB
L:
	hr = m.Env.PyErr_GivenExceptionMatches(m, f, g)
	a = m.M
	aM = hr
	goto K
aC:
	if ev&67108864 == 0 {
		goto L
	}
	bV = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 1 <= bV {
		goto b9
	}
	b1 = 0
aS:
	aM = b1
	goto K
d:
	eB = al
	goto bJ
bH:
	bU = f
ca:
	if bU == 0 {
		goto cb
	}
	eA = *(*int32)(unsafe.Add(a, uint32(bU)+128))
	if eA != g {
		bU = eA
		goto ca
	}
	al = ew
	goto d
bI:
	bS = bR + 16
	bT = ex + -1
cc:
	ey = *(*int32)(unsafe.Add(a, uint32(bS)))
	ez = base.B2i32(ey == g)
	if ey == g {
		al = ez
		goto d
	}
	if bT != 0 {
		bS = bS + 4
		bT = bT + -1
		goto cc
	}
	al = ez
	goto d
cb:
	hk = m.G18
	al = base.B2i32(g == hk)
	goto d
b9:
	bW = g + 16
	eC = bV
cd:
	hl = *(*int32)(unsafe.Add(a, uint32(bW)))
	if f == hl {
		goto ce
	}
	eD = eC + -1
	if eD != 0 {
		bW = bW + 4
		eC = eD
		goto cd
	}
	bX = 0
cf:
	P = *(*int32)(unsafe.Add(a, uint32(g+16+bX<<2)))
	hm = *(*int32)(unsafe.Add(a, uint32(P)+4))
	hn = *(*int32)(unsafe.Add(a, uint32(hm)+84))
	if -1 < hn {
		goto f
	}
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(P)+87)))
	if ho&64 == 0 {
		goto f
	}
	aL = 1
	if f == P {
		am = aL
		goto g
	}
	bY = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if bY == 0 {
		goto cg
	}
	eE = *(*int32)(unsafe.Add(a, uint32(bY)+8))
	if eE < 1 {
		goto f
	}
	bZ = bY + 16
	eF = eE
ch:
	hp = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if hp == P {
		am = aL
		goto g
	}
	eG = eF + -1
	if eG == 0 {
		goto f
	}
	bZ = bZ + 4
	eF = eG
	goto ch
ce:
	b1 = 1
	goto aS
g:
	b1 = am
	goto aS
ci:
	am = 0
	goto g
f:
	eI = bX + 1
	if eI != bV {
		bX = eI
		goto cf
	}
	goto ci
cg:
	b0 = f
cj:
	if b0 == 0 {
		goto ck
	}
	eH = *(*int32)(unsafe.Add(a, uint32(b0)+128))
	if eH != P {
		b0 = eH
		goto cj
	}
	am = aL
	goto g
ck:
	hq = m.G18
	if P == hq {
		am = aL
		goto g
	}
	goto f
bK:
	aP = *(*int32)(unsafe.Add(a, uint32(u)+88))
	eR = 0
	*(*int32)(unsafe.Add(a, uint32(u)+88)) = eR
	if aP == eR {
		goto T
	}
	eS = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eS {
		goto T
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eT
	if eT != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
T:
	eU = *(*int32)(unsafe.Add(a, uint32(u)+92))
	aQ = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = C
	if aQ == 0 {
		goto U
	}
	eV = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eV {
		goto U
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eW
	if eW != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
U:
	if k == 0 {
		goto V
	}
	eX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eX {
		goto V
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eY
	if eY != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
V:
	eZ = 0
	if o == eZ {
		goto az
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < e0 {
		goto az
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = e1
	Q = 0
	if e1 != 0 {
		w = n
		R = Q
		S = Q
		T = Q
		goto b
	}
	e2 = n
	e3 = Q
	e4 = Q
	e5 = Q
	goto aA
}
func Fn10232(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dO, b, a3, dP, aG, aH, a4, aI, a5, aJ, dQ, dR, a6, dS, a7, dT int32
	var a8, aK, dU, R, dV, dW, dX, S, a9, ba, T, bb, aL, aM, bc, dY int32
	var bd, dZ, be, z, d, A, bf, bg, d0, d1, j, bh, bi, B, d2, bj int32
	var bk, bl, d3, d4, d5, U, bm, bn, bo, d6, d7, d8, d9, bp, bq, br int32
	var bs, bt, bu, ea, eb, V, ec, ed, H, bv, W, bw, bx, by, ee, aN int32
	var ef, I, bz, bA, eg, eh, ei, bB, p, ej, ek, aO, aP, bC, bD, bE int32
	var bF, bG, J, C, bH, bI, c, bJ, bK, bL, bM, bN, X, el, em, Y int32
	var bO, bP, bQ, bR, en, bS, eo, bT, ep, eq, f, er, es, bU, Z, bV int32
	var et, eu, ev, ew, aa, bW, bX, bY, bZ, b0, aQ, ex, ey, g, b1, b2 int32
	var ez, b3, eA, eB, b4, b5, eC, eD, ab, b6, b7, b8, b9, eE, ca, eF int32
	var eG, cb, eH, eI, cc, cd, eJ, eK, ce, ac, eL, eM, eN, ad, cf, cg int32
	var eO, ch, eP, ci, eQ, eR, eS, ae, cj, ck, eT, cl, eU, cm, aR, eV int32
	var e, cn, co, eW, eX, af, cp, cq, cr, cs, eY, eZ, e0, e1, ct, cu int32
	var D, e2, aS, v, e3, cv, aT, cw, aU, cx, e4, ag, K, ah, e5, cy int32
	var e6, cz, e7, e8, h, cA, e9, fa, ai, cB, aV, cC, cD, cE, cF, cG int32
	var fb, fc, fd, aj, cH, cI, cJ, ak, E, cK, q, aW, fe, cL, cM, aX int32
	var cN, L, cO, aY, cP, r, s, aZ, cQ, ff, fg, al, cR, cS, cT, cU int32
	var F, fh, cV, fi, cW, fj, fk, i, cX, fl, fm, am, cY, a0, cZ, c0 int32
	var c1, c2, c3, fn, a1, fo, fp, fq, fr, fs, an, c4, c5, c6, ft, fu int32
	var fv, c7, ao, c8, c9, da, db, dc, dd, G, ap, aq, fw, fx, ar, de int32
	var df, dg, dh, di, dj, a2, fy, fz, fA, fB, dk, dl, as, dm, dn, do int32
	var dp, dq, dr, at, ds, dt, du, au, dv, dw, dx, av, dy, dz, fC, N int32
	var O, P, dA, dB, t, u, dC, k, l, n, o, dD, aw, ax, ay, az int32
	var aA, aB, aC, aD, dE, dF, w, x, y, dG, dH, dI, dJ, aE, dK, dL int32
	var aF, dM, dN, Q int32
	var fD int64
	_, _, _, _ = dX, d2, d5, fx
	dO = m.G0
	b = dO - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	a3 = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dP
	fD = *(*int64)(unsafe.Add(a, uint32(a3)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fD
	if l3 == 0 {
		goto K
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aG < 0 {
		goto i
	}
	if aG == 0 {
		goto K
	}
	switch l2 {
	case 0:
		goto L
	case 1:
		goto M
	case 2:
		goto ap
	default:
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 9445
	d2 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto ar
	}
	bj = B + 5130
as:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bj
	if l2 < 1 {
		goto at
	}
	bk = 2
au:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bk
	if l2 < 1 {
		goto av
	}
	bl = B + 21920
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bl
	d3 = m.G12
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = m.Env.PyErr_Format(m, d4, B+104287, b)
	a = m.M
d:
	U = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if U == 0 {
		goto j
	}
	bm = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bm {
		goto j
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bn
	if bn != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
j:
	bo = m.G1
	Fn10080(m, bo+9425, 331, bo+2360)
	a = m.M
	Q = 0
e:
	m.G0 = b + 112
	return Q
f:
	if x == 0 {
		goto k
	}
	dG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dG {
		goto k
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dH
	if dH != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
k:
	if w == 0 {
		goto l
	}
	dI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dI {
		goto l
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dJ
	if dJ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
l:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aE == 0 {
		goto m
	}
	dK = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dK {
		goto m
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dL
	if dL != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
m:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aF == 0 {
		Q = y
		goto e
	}
	dM = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dM {
		Q = y
		goto e
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dN
	if dN != 0 {
		Q = y
		goto e
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	Q = y
	goto e
N:
	dE = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dE {
		w = aB
		x = aC
		y = aD
		goto f
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dF
	if dF != 0 {
		w = aB
		x = aC
		y = aD
		goto f
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	w = aB
	x = aC
	y = aD
	goto f
n:
	if aw == 0 {
		w = ax
		x = ay
		y = az
		goto f
	}
	aA = aw
	aB = ax
	aC = ay
	aD = az
	goto N
a:
	dD = m.G1
	Fn10080(m, dD+9425, o, dD+2360)
	a = m.M
	aw = k
	ax = l
	ay = n
	az = 0
	goto n
b:
	dC = 0
	k = t
	l = dC
	n = dC
	o = u
	goto a
ax:
	d6 = m.G9
	if j == d6 {
		goto O
	}
	d7 = m.G10
	if j == d7 {
		goto O
	}
	d8 = m.G5
	if j != d8 {
		goto ay
	}
O:
	d9 = m.G9
	br = base.B2i32(j == d9)
az:
	bs = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bs {
		goto P
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bt
	if bt != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
P:
	if br != 0 {
		goto aA
	}
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bu
	ea = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eb
	V = 355
	ec = m.G6
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	H = Fn10092(m, ed, b+76, -2147483647)
	a = m.M
	if H != 0 {
		goto aB
	}
	bv = 0
	k = bv
	l = bu
	n = bv
	o = V
	goto a
g:
	d = *(*int32)(unsafe.Add(a, uint32(b)+64))
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	bf = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bf {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bf + 1
aC:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bg
	d0 = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	j = m.Env.PyObject_VectorcallMethod(m, d1, b+72, int32(-2147483647), bg)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bh {
		goto Q
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bi
	if bi != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Q:
	if j != 0 {
		goto ax
	}
	t = 0
	u = 354
	goto b
K:
	switch l2 + -1 {
	case 0:
		aL = 0
		goto R
	case 1:
		goto aD
	default:
		goto aq
	}
i:
	S = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if S == 0 {
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < a9 {
		goto d
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ba
	if ba != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto d
L:
	aJ = 0
	dQ = m.G1
	dR = Fn10172(m, l3, l1+l2<<2, b+72, aJ, b+64, l2, aG, dQ+9445, aJ)
	a = m.M
	if dR < aJ {
		goto i
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if a6 != 0 {
		aK = a6
		goto aE
	}
	dS = m.G5
	a7 = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < a7 {
		goto aF
	}
	dT = m.G5
	*(*int32)(unsafe.Add(a, uint32(dT))) = a7 + 1
aF:
	a8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a8
	aK = a8
aE:
	if l2 != 0 {
		z = aK
		goto g
	}
	dU = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if dU != 0 {
		z = aK
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R + 9445
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R + 104833
	dV = m.G12
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = m.Env.PyErr_Format(m, dW, R+104287, b+32)
	a = m.M
	goto i
M:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)))
	a5 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < a5 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = a5 + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aI
	goto L
ap:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < a4 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = a4 + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aH
	goto M
R:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)))
	bc = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bc {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bc + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aM
	if aL != 0 {
		z = aL
		goto g
	}
	dY = m.G5
	bd = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < bd {
		goto aJ
	}
	dZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(dZ))) = bd + 1
aJ:
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = be
	z = be
	goto g
aD:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bb {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bb + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = T
	aL = T
	goto R
ar:
	bj = B + 5883
	goto as
at:
	bk = 1
	goto au
av:
	bl = B + 104833
	goto aw
o:
	dA = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dA {
		t = N
		u = P
		goto b
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dB
	if dB != 0 {
		t = N
		u = P
		goto b
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	t = N
	u = P
	goto b
ay:
	bp = 0
	bq = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if bp <= bq {
		br = bq
		goto az
	}
	N = bp
	O = j
	P = 354
	goto o
aA:
	by = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[332])))
	aN = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[333])))
	ef = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, ee, aN, ef)
	a = m.M
	if I == 0 {
		goto aL
	}
	bz = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bz {
		p = I
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bz + 1
	p = I
S:
	ej = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ek = m.G21
	if ej == ek {
		goto aM
	}
	bG = b + 76
	J = p
	C = 0
	bH = -2147483648
aN:
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	c = Fn10092(m, J, bG, bH)
	a = m.M
	if C == bI {
		goto p
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bJ {
		goto p
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bK
	if bK != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
p:
	bL = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bL {
		goto T
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bM
	if bM != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
T:
	if c == 0 {
		goto q
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bN {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bN + 1
aO:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = X
	el = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	Y = m.Env.PyObject_VectorcallMethod(m, em, b+72, int32(-2147483647), X)
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bO {
		goto U
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bP
	if bP != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
U:
	if Y != 0 {
		goto aP
	}
	k = c
	l = 0
	n = X
	o = 357
	goto a
aB:
	W = 0
	Fn10206(m, H, W)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bw {
		t = W
		u = V
		goto b
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bx
	if bx != 0 {
		t = W
		u = V
		goto b
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	t = W
	u = V
	goto b
q:
	t = 0
	u = 356
	goto b
aL:
	bA = m.Env.PyErr_Occurred(m)
	a = m.M
	if bA == 0 {
		goto aQ
	}
	eg = m.G16
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = m.Env.PyErr_GivenExceptionMatches(m, bA, eh)
	a = m.M
	if ei == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aQ:
	bB = Fn10099(m, aN)
	a = m.M
	if bB == 0 {
		goto q
	}
	p = bB
	goto S
aM:
	aO = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bC {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bC + 1
aR:
	bD = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bD {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bD + 1
aS:
	bE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bE {
		goto V
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bF
	if bF != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
V:
	bG = b + 72
	J = aO
	C = aP
	bH = 1
	goto aN
aP:
	bQ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bQ {
		goto W
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bR
	if bR != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
W:
	en = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[335])))
	eo = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(eo)+72))
	if bT == 0 {
		goto aT
	}
	ep = m.T0[bT].(func(*base.Module, int32, int32) int32)(m, d, bS)
	a = m.M
	f = ep
aU:
	if f != 0 {
		goto aV
	}
	k = c
	l = 0
	n = X
	o = 358
	goto a
aT:
	eq = m.Env.PyObject_GetAttr(m, d, bS)
	a = m.M
	f = eq
	goto aU
aV:
	er = *(*int32)(unsafe.Add(a, uint32(f)+4))
	es = m.G32
	if er != es {
		goto aW
	}
	bU = *(*int32)(unsafe.Add(a, uint32(f)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bU <= Z {
		goto X
	}
	if Z <= bU>>1 {
		goto X
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bV {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bV + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = Z + 1
	et = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(et+Z<<2))) = c
h:
	bY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bY {
		goto Y
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bZ
	if bZ != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Y:
	b0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b0 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b0 + 1
aY:
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aQ
	ex = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[336])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	g = m.Env.PyObject_VectorcallMethod(m, ey, b+72, int32(-2147483647), aQ)
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b1 {
		goto Z
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b2
	if b2 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Z:
	if g != 0 {
		goto aZ
	}
	k = c
	l = aQ
	n = 0
	o = 359
	goto a
aW:
	ev = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	aa = m.Env.PyObject_VectorcallMethod(m, ew, b+72, int32(-2147483646), int32(0))
	a = m.M
	if aa != 0 {
		goto a0
	}
	N = c
	O = f
	P = 358
	goto o
X:
	eu = m.Env.PyList_Append(m, f, c)
	a = m.M
	if 0 <= eu {
		goto h
	}
	N = c
	O = f
	P = 358
	goto o
a0:
	bW = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bW {
		goto h
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bX
	if bX != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	goto h
aZ:
	ez = m.G10
	b3 = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < b3 {
		goto a1
	}
	eA = m.G10
	*(*int32)(unsafe.Add(a, uint32(eA))) = b3 + 1
a1:
	eB = m.G5
	if z != eB {
		goto a2
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b4 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b4 + 1
a3:
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b5
	eC = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	ab = m.Env.PyObject_VectorcallMethod(m, eD, b+72, int32(-2147483647), b5)
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b6 {
		goto aa
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b7
	if b7 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aa:
	if ab != 0 {
		goto a4
	}
	ak = 363
r:
	E = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cK = *(*int32)(unsafe.Add(a, uint32(E)+92))
	q = *(*int32)(unsafe.Add(a, uint32(cK)))
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(cK))) = aW
	if q == aW {
		goto a5
	}
	fe = m.G5
	if q != fe {
		goto a6
	}
a5:
	if q == 0 {
		goto s
	}
	cL = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cL {
		goto s
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cM
	if cM != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
s:
	cP = 0
	r = cP
	s = cP
	aZ = aW
a7:
	Fn10081(m, E, b+108, b+104, b+100)
	a = m.M
	cQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cQ {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cQ + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	ff = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	al = m.Env.PyObject_VectorcallMethod(m, fg, b+72, int32(-2147483646), int32(0))
	a = m.M
	cR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cR {
		goto ab
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cS
	if cS != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ab:
	if al != 0 {
		goto a9
	}
	dk = 373
ba:
	dl = *(*int32)(unsafe.Add(a, uint32(E)+92))
	as = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = aZ
	if as == 0 {
		goto t
	}
	dm = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dm {
		goto t
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dn
	if dn != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
t:
	if s == 0 {
		goto u
	}
	do = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < do {
		goto u
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dp
	if dp != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
u:
	if r == 0 {
		goto v
	}
	dq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dq {
		goto v
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dr
	if dr != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
v:
	at = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if at == 0 {
		goto w
	}
	ds = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ds {
		goto w
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dt
	if dt != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
w:
	du = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = du
	au = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if au == du {
		goto x
	}
	dv = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dv {
		goto x
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dw
	if dw != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
x:
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dx
	av = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if av == dx {
		goto y
	}
	dy = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dy {
		goto y
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dz
	if dz != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	fC = m.G10
	k = c
	l = fC
	n = g
	o = dk
	goto a
c:
	cn = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cn {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cn + 1
bb:
	co = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < co {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = co + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	eW = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	af = m.Env.PyObject_VectorcallMethod(m, eX, b+72, int32(-2147483646), int32(0))
	a = m.M
	cp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cp {
		goto ac
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cq
	if cq != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ac:
	if af != 0 {
		goto bd
	}
	k = c
	l = e
	n = g
	o = 373
	goto a
z:
	eV = m.G10
	m.Env.X_Py_Dealloc(m, eV)
	a = m.M
	e = aR
	goto c
a2:
	eJ = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[339])))
	ce = Fn10233(m, z, eK)
	a = m.M
	if 0 <= ce {
		goto be
	}
	ak = 366
	goto r
a4:
	b8 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b8 {
		goto ad
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = b9
	if b9 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ad:
	eE = m.G9
	ca = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < ca {
		goto bf
	}
	eF = m.G9
	*(*int32)(unsafe.Add(a, uint32(eF))) = ca + 1
bf:
	eG = m.G10
	cb = *(*int32)(unsafe.Add(a, uint32(eG)))
	eH = m.G9
	if 1073741823 < cb {
		e = eH
		goto c
	}
	eI = m.G10
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(eI))) = cc
	cd = m.G9
	if cc == 0 {
		aR = cd
		goto z
	}
	e = cd
	goto c
be:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if ce == 0 {
		goto bg
	}
	if 1073741823 < ac {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ac + 1
bh:
	eL = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eL
	eM = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	ad = m.Env.PyObject_VectorcallMethod(m, eN, b+72, int32(-2147483646), int32(0))
	a = m.M
	cf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cf {
		goto ae
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cg
	if cg != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ae:
	if ad != 0 {
		goto bi
	}
	ak = 367
	goto r
bg:
	if 1073741823 < ac {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ac + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	eQ = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eQ
	eR = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	ae = m.Env.PyObject_VectorcallMethod(m, eS, b+72, int32(-2147483645), int32(0))
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cj {
		goto af
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ck
	if ck != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
af:
	if ae != 0 {
		goto bk
	}
	ak = 370
	goto r
bi:
	eO = m.G10
	ch = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < ch {
		e = ad
		goto c
	}
	eP = m.G10
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(eP))) = ci
	if ci == 0 {
		aR = ad
		goto z
	}
	e = ad
	goto c
bk:
	eT = m.G10
	cl = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < cl {
		e = ae
		goto c
	}
	eU = m.G10
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(eU))) = cm
	if cm != 0 {
		e = ae
		goto c
	}
	aR = ae
	goto z
bd:
	cr = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cr {
		goto ag
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cs
	if cs != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ag:
	eY = m.G9
	if e == eY {
		goto ah
	}
	eZ = m.G10
	if e == eZ {
		goto ah
	}
	e0 = m.G5
	if e != e0 {
		goto bl
	}
ah:
	e1 = m.G9
	cu = base.B2i32(e == e1)
bm:
	if cu == 0 {
		goto bn
	}
	aA = c
	aB = e
	aC = g
	aD = e
	goto N
bl:
	ct = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= ct {
		cu = ct
		goto bm
	}
	k = c
	l = e
	n = g
	o = 374
	goto a
bn:
	D = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	e2 = *(*int32)(unsafe.Add(a, uint32(D)+92))
	aS = e2
bo:
	v = *(*int32)(unsafe.Add(a, uint32(aS)))
	if v == 0 {
		goto bp
	}
	e3 = m.G5
	if v != e3 {
		goto bq
	}
bp:
	cv = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	if cv != 0 {
		aS = cv
		goto bo
	}
	aT = 0
	ag = aT
	K = aT
	ah = aT
br:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = K
	e5 = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[335])))
	e6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(e6)+72))
	if cz == 0 {
		goto bs
	}
	e7 = m.T0[cz].(func(*base.Module, int32, int32) int32)(m, d, cy)
	a = m.M
	h = e7
bt:
	if h == 0 {
		goto ai
	}
	cA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cA {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = cA + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	e9 = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	ai = m.Env.PyObject_VectorcallMethod(m, fa, b+72, int32(-2147483646), int32(0))
	a = m.M
	cB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cB {
		goto A
	}
	aV = cB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aV
	if aV != 0 {
		cD = aV
		goto bv
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	cC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cC {
		goto A
	}
	cD = cC
bv:
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cE
	if cE != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	if ai == 0 {
		goto ai
	}
	cF = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cF {
		goto aj
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cG
	if cG != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aj:
	Fn10064(m, ah)
	a = m.M
	Fn10064(m, ag)
	a = m.M
	Fn10064(m, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	aw = c
	ax = e
	ay = g
	az = e
	goto n
bq:
	cw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cw {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = cw + 1
bw:
	aU = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < cx {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = cx + 1
bx:
	e4 = m.Env.PyException_GetTraceback(m, v)
	a = m.M
	ag = v
	K = e4
	ah = aU
	goto br
bs:
	e8 = m.Env.PyObject_GetAttr(m, d, cy)
	a = m.M
	h = e8
	goto bt
ai:
	fb = m.G22
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	fd = Fn10079(m, D, fc)
	a = m.M
	if fd == 0 {
		goto by
	}
	aj = *(*int32)(unsafe.Add(a, uint32(D)+88))
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(D)+88)) = cH
	if aj == cH {
		goto B
	}
	cI = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cI {
		goto B
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cJ
	if cJ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
B:
	Fn10082(m, D, ah, ag, K)
	a = m.M
	aw = c
	ax = e
	ay = g
	az = e
	goto n
by:
	Fn10082(m, D, ah, ag, K)
	a = m.M
	k = c
	l = e
	n = g
	o = 376
	goto a
a6:
	aX = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cN {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = cN + 1
bz:
	L = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if L != 0 {
		goto bA
	}
	aY = 0
ak:
	r = aY
	s = aX
	aZ = q
	goto a7
bA:
	cO = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cO {
		aY = L
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = cO + 1
	aY = L
	goto ak
a9:
	cT = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cT {
		goto al
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cU
	if cU != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
al:
	F = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn10078(m, F, b+96, b+92, b+88)
	a = m.M
	fh = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[335])))
	fi = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(fi)+72))
	if cW == 0 {
		goto bB
	}
	fj = m.T0[cW].(func(*base.Module, int32, int32) int32)(m, d, cV)
	a = m.M
	i = fj
bC:
	if i == 0 {
		goto am
	}
	cX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cX {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cX + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	fl = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	am = m.Env.PyObject_VectorcallMethod(m, fm, b+72, int32(-2147483646), int32(0))
	a = m.M
	cY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cY {
		goto C
	}
	a0 = cY + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a0
	if a0 != 0 {
		c0 = a0
		goto bE
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	cZ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cZ {
		goto C
	}
	c0 = cZ
bE:
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c1
	if c1 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	if am == 0 {
		goto am
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < c2 {
		goto an
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = c3
	if c3 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
an:
	fn = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Fn10064(m, fn)
	a = m.M
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a1
	fo = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn10064(m, fo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a1
	fp = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn10064(m, fp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a1
bF:
	c7 = *(*int32)(unsafe.Add(a, uint32(E)+92))
	ao = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = aZ
	if ao == 0 {
		goto D
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < c8 {
		goto D
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = c9
	if c9 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
D:
	if s == 0 {
		goto E
	}
	da = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < da {
		goto E
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = db
	if db != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
E:
	if r == 0 {
		goto F
	}
	dc = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dc {
		goto F
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dd
	if dd != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
F:
	G = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aq == 0 {
		goto ao
	}
	fw = *(*int32)(unsafe.Add(a, uint32(aq)+20))
	if fw == G {
		goto ao
	}
	fx = m.Env.PyException_SetTraceback(m, aq, G)
	a = m.M
ao:
	ar = *(*int32)(unsafe.Add(a, uint32(E)+88))
	*(*int32)(unsafe.Add(a, uint32(E)+88)) = aq
	if ar == 0 {
		goto G
	}
	de = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < de {
		goto G
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = df
	if df != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
G:
	if ap == 0 {
		goto H
	}
	dg = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dg {
		goto H
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dh
	if dh != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
H:
	if G == 0 {
		goto I
	}
	di = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < di {
		goto I
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dj
	if dj != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
I:
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a2
	fy = m.G10
	k = c
	l = fy
	n = g
	o = ak
	goto a
bB:
	fk = m.Env.PyObject_GetAttr(m, d, cV)
	a = m.M
	i = fk
	goto bC
bG:
	fz = *(*int32)(unsafe.Add(a, uint32(b)+96))
	fA = *(*int32)(unsafe.Add(a, uint32(b)+92))
	fB = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn10082(m, F, fz, fA, fB)
	a = m.M
	dk = 376
	goto ba
am:
	fq = m.G22
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	fs = Fn10079(m, F, fr)
	a = m.M
	if fs == 0 {
		goto bG
	}
	an = *(*int32)(unsafe.Add(a, uint32(F)+88))
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(F)+88)) = c4
	if an == c4 {
		goto J
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c5 {
		goto J
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c6
	if c6 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
J:
	ft = *(*int32)(unsafe.Add(a, uint32(b)+96))
	fu = *(*int32)(unsafe.Add(a, uint32(b)+92))
	fv = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn10082(m, F, ft, fu, fv)
	a = m.M
	goto bF
}
func Fn10911(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b0, fE, b, fF, a6, a7, b1, a8, fG, fH, w, aG, fI, fJ, fK, aH int32
	var b2, s, b3, b4, fL, fM, C, b5, b6, b7, aI, fN, fO, fP, b8, b9 int32
	var ca, j, R, cb, cc, cd, ce, fQ, fR, cf, g, cg, ch, a9, ci, fS int32
	var fT, cj, ck, aJ, cl, fU, ba, aK, cm, fV, cn, bb, co, cp, S, fW int32
	var fX, fY, fZ, bc, cq, cr, cs, f0, f1, f2, aL, ct, aM, cu, bd, cv int32
	var cw, cx, be, cy, T, U, V, cz, cA, k, cB, cC, f3, f4, aN, D int32
	var cD, f5, E, f6, W, cE, f7, f8, cF, cG, cH, cI, cJ, cK, cL, h int32
	var f, i, f9, ga, gb, gc, cM, cN, cO, gd, ge, gf, gg, cP, cQ, cR int32
	var cS, gh, gi, cT, d, cU, cV, cW, gj, gk, cX, cY, aO, cZ, gl, bf int32
	var aP, c0, gm, c1, bg, c2, c3, X, gn, gp, gq, gr, bh, c4, c5, c6 int32
	var gs, gt, gu, aQ, c7, aR, c8, bi, c9, da, db, dc, bj, Y, Z, aa int32
	var dd, de, l, df, dg, gv, gw, aS, F, dh, gx, G, gy, ab, gz, gA int32
	var di, dj, dk, dl, dm, dn, bk, bl, bm, do, dp, gB, gC, gD, gE, gF int32
	var dq, bn, gG, gH, dr, gI, gJ, ac, aT, ds, dt, du, aU, dv, dw, gK int32
	var gL, dx, e, dy, dz, dA, gM, gN, dB, dC, aV, dD, gO, bo, aW, dE int32
	var gP, dF, bp, dG, dH, ad, gQ, gR, gS, gT, bq, dI, dJ, dK, gU, gV int32
	var gW, aX, dL, aY, dM, br, dN, bs, dO, dP, dQ, ae, af, ag, dR, dS int32
	var n, dT, dU, gX, gY, aZ, H, dV, gZ, I, g0, ah, g1, g2, dW, dX int32
	var dY, dZ, d0, d1, c, o, p, g3, g4, g5, g6, d2, d3, d4, d5, g7 int32
	var g8, q, d6, d7, g9, ha, hb, hc, d8, d9, ea, eb, ec, hd, he, ed int32
	var hf, hg, ai, bt, ee, ef, eg, t, x, y, eh, hh, bu, hi, aj, ei int32
	var ej, hj, hk, hl, ek, r, hm, hn, bv, bw, el, em, en, eo, ak, J int32
	var ep, eq, a0, er, es, et, eu, ev, ew, ex, ey, ez, eA, bx, by, bz int32
	var eB, eC, ho, hp, hq, hr, hs, K, L, N, eD, eE, eF, eG, eH, eI int32
	var z, A, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, al, am, an int32
	var ao, bA, bB, bC, bD, bE, bF, bG, eU, bH, bI, bJ, eV, eW, ht, hu int32
	var hv, hw, hx, eX, bK, bL, bM, bN, bO, bP, ap, B, aq, ar, as, at int32
	var au, av, aw, eY, eZ, bQ, a1, O, a2, a3, P, Q, e0, e1, e2, e3 int32
	var e4, e5, e6, u, bR, bS, ax, e7, a4, e8, e9, fa, fb, fc, fd, fe int32
	var ff, fg, fh, fi, fj, fk, fl, fm, bT, bU, bV, bW, bX, bY, bZ, fn int32
	var fo, ay, az, aA, aB, aC, aD, aE, fp, fq, fr, fs, ft, fu, fv, fw int32
	var fx, fy, fz, fA, v, a5, fB, fC, fD, aF int32
	var hy int64
	_, _, _, _, _, _, _, _, _, _, _ = fK, fP, fZ, f2, gr, gu, gF, gT, gW, hs, hx
	b0 = 0
	fE = m.G0
	b = fE - 208
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = b0
	fF = m.G1
	hy = *(*int64)(unsafe.Add(a, uint32(fF)+uint32(_consts[341])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = hy
	if l3 == b0 {
		goto A
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a6 < 0 {
		goto b
	}
	if a6 == 0 {
		goto A
	}
	switch l2 {
	case 0:
		goto B
	case 1:
		goto ay
	default:
	}
az:
	*(*int32)(unsafe.Add(a, uint32(b+160))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 1
	aI = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aI + 68629
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aI + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aI + 104833
	fN = m.G12
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	fP = m.Env.PyErr_Format(m, fO, aI+104287, b+144)
	a = m.M
b:
	fD = m.G1
	Fn10711(m, fD+68616, 527, fD+2414)
	a = m.M
	aF = 0
g:
	m.G0 = b + 208
	return aF
e:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if a5 == 0 {
		aF = v
		goto g
	}
	fB = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fB {
		aF = v
		goto g
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fC
	if fC != 0 {
		aF = v
		goto g
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
	aF = v
	goto g
aA:
	ca = 0
	j = Fn10866(m, C, 2, ca)
	a = m.M
	if j != 0 {
		goto aB
	}
	R = 0
	B = C
	aq = 530
	ar = ca
	as = R
	at = R
	au = R
	av = R
	aw = R
h:
	eY = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eY {
		goto C
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eZ
	if eZ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
C:
	bQ = aq
	a1 = ar
	O = av
	a2 = as
	a3 = at
	P = au
	Q = aw
D:
	if Q == 0 {
		goto k
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < e0 {
		goto k
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = e1
	if e1 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
k:
	if O == 0 {
		goto l
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < e2 {
		goto l
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = e3
	if e3 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
l:
	if P == 0 {
		goto m
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < e4 {
		goto m
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = e5
	if e5 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
m:
	e6 = m.G1
	Fn10711(m, e6+68616, bQ, e6+2414)
	a = m.M
	u = 0
	if j != 0 {
		bT = u
		bU = a1
		bV = u
		bW = a2
		bX = a3
		bY = u
		bZ = u
		goto n
	}
	ay = u
	az = a1
	aA = u
	aB = u
	aC = a2
	aD = a3
	aE = u
aC:
	if az == 0 {
		goto o
	}
	fp = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fp {
		goto o
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = fq
	if fq != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
o:
	if aC == 0 {
		goto p
	}
	fr = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fr {
		goto p
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fs
	if fs != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
p:
	if aD == 0 {
		goto q
	}
	ft = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ft {
		goto q
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = fu
	if fu != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
q:
	if aA == 0 {
		goto r
	}
	fv = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fv {
		goto r
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = fw
	if fw != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
r:
	if aB == 0 {
		goto s
	}
	fx = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fx {
		goto s
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = fy
	if fy != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
s:
	if aE == 0 {
		v = ay
		goto e
	}
	fz = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fz {
		v = ay
		goto e
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = fA
	if fA != 0 {
		v = ay
		goto e
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	v = ay
	goto e
aD:
	if w == 0 {
		goto b
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b8 {
		goto b
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = b9
	if b9 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto b
t:
	b3 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b3 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = b3 + 1
aE:
	b4 = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = s
	C = m.Env.PyObject_VectorcallMethod(m, fM, b+200, int32(-2147483646), int32(0))
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b5 {
		goto E
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b6
	if b6 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
E:
	if C != 0 {
		goto aA
	}
	b7 = m.G1
	Fn10711(m, b7+68616, 530, b7+2414)
	a = m.M
	v = 0
	goto e
A:
	if l2 != 1 {
		goto az
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < b2 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = b2 + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aH
	s = aH
	goto t
B:
	a8 = 0
	fG = m.G1
	fH = Fn10842(m, l3, l1+l2<<2, b+200, a8, b+196, l2, a6, fG+68629, a8)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if fH < a8 {
		goto aD
	}
	if l2 != 0 {
		s = w
		goto t
	}
	if w != 0 {
		s = w
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b+192))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 1
	aG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aG + 68629
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aG + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aG + 104833
	fI = m.G12
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	fK = m.Env.PyErr_Format(m, fJ, aG+104287, b+176)
	a = m.M
	goto b
ay:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	b1 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < b1 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = b1 + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = a7
	goto B
n:
	fn = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fn {
		goto F
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fo
	if fo != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	ay = bY
	az = bU
	aA = bV
	aB = bZ
	aC = bW
	aD = bX
	aE = bT
	goto aC
G:
	bT = fh
	bU = fi
	bV = fj
	bW = fk
	bX = fl
	bY = 0
	bZ = fm
	goto n
H:
	fe = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fe {
		goto I
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = ff
	if ff != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
I:
	fg = m.G1
	Fn10711(m, fg+68616, fc, fg+2414)
	a = m.M
	fh = e7
	fi = e8
	fj = e9
	fk = fa
	fl = fb
	fm = fd
	goto G
u:
	ax = 0
	e7 = bR
	a4 = g
	e8 = ax
	e9 = ax
	fa = ax
	fb = ax
	fc = bS
	fd = ax
	goto H
aB:
	cb = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cb {
		goto J
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cc
	if cc != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
J:
	cd = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cd {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cd + 1
aH:
	ce = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[344])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = j
	cf = 0
	g = m.Env.PyObject_VectorcallMethod(m, fR, b+200, int32(-2147483646), cf)
	a = m.M
	cg = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cg {
		goto K
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ch
	if ch != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
K:
	if g != 0 {
		goto aI
	}
	a9 = 0
	eJ = 531
	eK = cf
	eL = a9
	eM = a9
	eN = a9
aJ:
	eO = 0
	bA = eO
	bB = eJ
	bC = eK
	bD = eL
	bE = eM
	bF = eN
	bG = eO
L:
	eU = m.G1
	Fn10711(m, eU+68616, bB, eU+2414)
	a = m.M
	fh = bA
	fi = bC
	fj = bD
	fk = bE
	fl = bF
	fm = bG
	goto G
M:
	ap = 0
	if bK == ap {
		bQ = bL
		a1 = bM
		O = ap
		a2 = bN
		a3 = bO
		P = ap
		Q = bP
		goto D
	}
	B = bK
	aq = bL
	ar = bM
	as = bN
	at = bO
	au = ap
	av = ap
	aw = bP
	goto h
v:
	eV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eV {
		goto N
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eW
	if eW != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
N:
	ht = Fn10874(m)
	a = m.M
	if ht != 0 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bH
	hu = m.G1
	hv = m.G22
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	hx = m.Env.PyErr_Format(m, hw, hu+45284, b+128)
	a = m.M
aK:
	eX = 0
	bK = D
	bL = 531
	bM = eX
	bN = eX
	bO = 0
	bP = bJ
	goto M
f:
	bA = al
	bB = am
	bC = i
	bD = an
	bE = h
	bF = f
	bG = ao
	goto L
O:
	m.Env.X_Py_Dealloc(m, eR)
	a = m.M
	al = eP
	am = eQ
	an = eS
	ao = eT
	goto f
aI:
	ci = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fS = m.G31
	if ci == fS {
		goto aL
	}
	fT = m.G32
	if ci != fT {
		goto aM
	}
	cj = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if cj != 3 {
		S = cj
		goto P
	}
	ck = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < cl {
		ba = ck
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cl + 1
	fU = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ba = fU
aN:
	aK = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < cm {
		cn = ba
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = cm + 1
	fV = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cn = fV
aO:
	bb = *(*int32)(unsafe.Add(a, uint32(cn)+8))
	co = *(*int32)(unsafe.Add(a, uint32(bb)))
	if co <= 1073741823 {
		cw = co
		cx = aK
		be = bb
		cy = aJ
		goto Q
	}
	T = aK
	U = bb
	V = aJ
R:
	cz = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cz {
		h = T
		f = U
		i = V
		goto i
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cA
	if cA == 0 {
		cI = g
		cJ = T
		cK = U
		cL = V
		goto S
	}
	h = T
	f = U
	i = V
i:
	f9 = m.G9
	if h == f9 {
		goto T
	}
	ga = m.G10
	if h == ga {
		goto T
	}
	gb = m.G5
	if h != gb {
		goto aP
	}
T:
	gc = m.G9
	cO = base.B2i32(h == gc)
aQ:
	if cO == 0 {
		goto aR
	}
	gd = m.G9
	if i == gd {
		goto U
	}
	ge = m.G10
	if i == ge {
		goto U
	}
	gf = m.G5
	if i != gf {
		goto aS
	}
U:
	gg = m.G9
	dq = base.B2i32(i == gg)
aT:
	if dq == 0 {
		goto aU
	}
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bn
	gG = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = gH
	dr = 535
	gI = m.G22
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	ac = Fn10701(m, gJ, b+204, -2147483647)
	a = m.M
	if ac == bn {
		z = dr
		A = bn
		goto a
	}
	aT = 0
	Fn10744(m, ac, aT, aT, aT)
	a = m.M
	ds = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ds {
		z = dr
		A = aT
		goto a
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dt
	du = 535
	aU = 0
	if dt != 0 {
		z = du
		A = aU
		goto a
	}
	eP = aU
	eQ = du
	eR = ac
	eS = aU
	eT = aU
	goto O
S:
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
	h = cJ
	f = cK
	i = cL
	goto i
aV:
	cB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cB {
		goto V
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cC
	if cC != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
V:
	f3 = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(f4)+112))
	D = m.T0[aN].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if D != 0 {
		goto aW
	}
	cD = 0
	bH = f3 + 21920
	bI = cD
	bJ = cD
	goto v
W:
	bR = 0
	bS = 531
	goto u
aM:
	k = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if k != 0 {
		goto aV
	}
	goto W
Q:
	*(*int32)(unsafe.Add(a, uint32(be))) = cw + 1
	T = cx
	U = be
	V = cy
	goto R
aX:
	aL = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ct = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ct {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = ct + 1
aY:
	aM = *(*int32)(unsafe.Add(a, uint32(g)+20))
	cu = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < cu {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = cu + 1
aZ:
	bd = *(*int32)(unsafe.Add(a, uint32(g)+24))
	cv = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741824 <= cv {
		T = aM
		U = bd
		V = aL
		goto R
	}
	cw = cv
	cx = aM
	be = bd
	cy = aL
	goto Q
P:
	if S < 4 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 3
	fW = m.G1
	fX = m.G22
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	fZ = m.Env.PyErr_Format(m, fY, fW+104371, b+96)
	a = m.M
	goto W
aL:
	cp = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if cp == 3 {
		goto aX
	}
	S = cp
	goto P
a0:
	bc = 0
	cq = 531
	if S < bc {
		bR = bc
		bS = cq
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = S
	cr = m.G1
	if S == 1 {
		goto a1
	}
	cs = 21920
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cr + cs
	f0 = m.G22
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	f2 = m.Env.PyErr_Format(m, f1, cr+45284, b+112)
	a = m.M
	bR = bc
	bS = cq
	goto u
a1:
	cs = 104833
	goto a2
aW:
	f5 = m.G1
	E = m.T0[aN].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if E == 0 {
		bH = f5 + 104833
		bI = 1
		bJ = 0
		goto v
	}
	f6 = m.G1
	W = m.T0[aN].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if W == 0 {
		bH = f6 + 21920
		bI = 2
		bJ = E
		goto v
	}
	cE = 0
	f7 = m.T0[aN].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	f8 = Fn10872(m, f7, 3)
	a = m.M
	if !(cE <= f8) {
		cF = 0
		B = D
		aq = 531
		ar = cE
		as = cF
		at = cF
		au = k
		av = W
		aw = E
		goto h
	}
	cG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cG {
		h = E
		f = W
		i = D
		goto i
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cH
	if cH != 0 {
		h = E
		f = W
		i = D
		goto i
	}
	cI = k
	cJ = E
	cK = W
	cL = D
	goto S
a:
	eJ = z
	eK = i
	eL = A
	eM = h
	eN = f
	goto aJ
aP:
	cM = 0
	cN = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if cM <= cN {
		cO = cN
		goto aQ
	}
	z = 532
	A = cM
	goto a
X:
	e7 = eE
	a4 = eF
	e8 = i
	e9 = eG
	fa = h
	fb = f
	fc = eH
	fd = eI
	goto H
c:
	eD = 0
	eE = K
	eF = L
	eG = eD
	eH = N
	eI = eD
	goto X
w:
	eB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eB {
		goto Y
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eC
	if eC != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Y:
	ho = Fn10874(m)
	a = m.M
	if ho != 0 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bx
	hp = m.G1
	hq = m.G22
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	hs = m.Env.PyErr_Format(m, hr, hp+45284, b+80)
	a = m.M
a3:
	bQ = 536
	a1 = i
	O = H
	a2 = h
	a3 = f
	P = 0
	Q = bz
	goto D
d:
	eh = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[347])))
	bu = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[348])))
	hi = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, hh, bu, hi)
	a = m.M
	if aj == 0 {
		goto a4
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ei {
		r = aj
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = ei + 1
	r = aj
Z:
	hm = *(*int32)(unsafe.Add(a, uint32(r)+4))
	hn = m.G21
	if hm == hn {
		goto a5
	}
	ak = r
	J = 0
	ep = b + 204
	eq = -2147483647
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = J
	a0 = Fn10701(m, ak, ep, eq)
	a = m.M
	if J == 0 {
		goto x
	}
	er = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < er {
		goto x
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = es
	if es != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
x:
	et = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < et {
		goto aa
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = eu
	if eu != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aa:
	if a0 == 0 {
		goto y
	}
	ev = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ev {
		goto ab
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = ew
	if ew != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
ab:
	ex = m.G5
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < ey {
		eA = ex
		goto a7
	}
	ez = m.G5
	*(*int32)(unsafe.Add(a, uint32(ez))) = ey + 1
	eA = ez
a7:
	bT = y
	bU = i
	bV = t
	bW = h
	bX = f
	bY = eA
	bZ = x
	goto n
aR:
	cR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cR {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cR + 1
a8:
	cS = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = gh
	gi = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = j
	cT = 0
	d = m.Env.PyObject_VectorcallMethod(m, gi, b+200, int32(-2147483646), cT)
	a = m.M
	cU = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cU {
		goto ac
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cV
	if cV != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ac:
	if d != 0 {
		goto a9
	}
	z = 541
	A = cT
	goto a
aS:
	cP = 0
	cQ = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if cP <= cQ {
		dq = cQ
		goto aT
	}
	z = 534
	A = cP
	goto a
a9:
	cW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gj = m.G31
	if cW == gj {
		goto ba
	}
	gk = m.G32
	if cW != gk {
		goto bb
	}
	cX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cX != 3 {
		X = cX
		goto ad
	}
	cY = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(cY)))
	cZ = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cZ {
		bf = cY
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = cZ + 1
	gl = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bf = gl
bc:
	aP = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < c0 {
		c1 = bf
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = c0 + 1
	gm = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c1 = gm
bd:
	bg = *(*int32)(unsafe.Add(a, uint32(c1)+8))
	c2 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if c2 <= 1073741823 {
		da = aO
		db = c2
		dc = aP
		bj = bg
		goto ae
	}
	Y = aO
	Z = aP
	aa = bg
af:
	dd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dd {
		t = Y
		x = Z
		y = aa
		goto d
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = de
	if de == 0 {
		dk = Y
		dl = d
		dm = Z
		dn = aa
		goto ag
	}
	t = Y
	x = Z
	y = aa
	goto d
z:
	do = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < do {
		goto ah
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dp
	if dp != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ah:
	gB = Fn10874(m)
	a = m.M
	if gB != 0 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bk
	gC = m.G1
	gD = m.G22
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	gF = m.Env.PyErr_Format(m, gE, gC+45284, b+32)
	a = m.M
be:
	bK = F
	bL = 541
	bM = i
	bN = h
	bO = f
	bP = bm
	goto M
ag:
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
	t = dk
	x = dm
	y = dn
	goto d
bf:
	df = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < df {
		goto ai
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dg
	if dg != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ai:
	gv = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(gw)+112))
	F = m.T0[aS].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if F != 0 {
		goto bg
	}
	dh = 0
	bk = gv + 21920
	bl = dh
	bm = dh
	goto z
aj:
	K = 0
	L = d
	N = 541
	goto c
bb:
	l = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if l != 0 {
		goto bf
	}
	goto aj
ae:
	*(*int32)(unsafe.Add(a, uint32(bj))) = db + 1
	Y = da
	Z = dc
	aa = bj
	goto af
bh:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	c7 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < c7 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = c7 + 1
bi:
	aR = *(*int32)(unsafe.Add(a, uint32(d)+20))
	c8 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < c8 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = c8 + 1
bj:
	bi = *(*int32)(unsafe.Add(a, uint32(d)+24))
	c9 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741824 <= c9 {
		Y = aQ
		Z = aR
		aa = bi
		goto af
	}
	da = aQ
	db = c9
	dc = aR
	bj = bi
	goto ae
ad:
	if X < 4 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	gn = m.G1
	gp = m.G22
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	gr = m.Env.PyErr_Format(m, gq, gn+104371, b)
	a = m.M
	goto aj
ba:
	c3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if c3 == 3 {
		goto bh
	}
	X = c3
	goto ad
bk:
	bh = 0
	c4 = 541
	if X < bh {
		K = bh
		L = d
		N = c4
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = X
	c5 = m.G1
	if X == 1 {
		goto bl
	}
	c6 = 21920
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c5 + c6
	gs = m.G22
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	gu = m.Env.PyErr_Format(m, gt, c5+45284, b+16)
	a = m.M
	K = bh
	L = d
	N = c4
	goto c
bl:
	c6 = 104833
	goto bm
bg:
	gx = m.G1
	G = m.T0[aS].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if G == 0 {
		bk = gx + 104833
		bl = 1
		bm = 0
		goto z
	}
	gy = m.G1
	ab = m.T0[aS].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if ab == 0 {
		bk = gy + 21920
		bl = 2
		bm = G
		goto z
	}
	gz = m.T0[aS].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	gA = Fn10872(m, gz, 3)
	a = m.M
	if !(0 <= gA) {
		B = F
		aq = 541
		ar = i
		as = h
		at = f
		au = l
		av = ab
		aw = G
		goto h
	}
	di = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < di {
		t = F
		x = G
		y = ab
		goto d
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dj
	if dj != 0 {
		t = F
		x = G
		y = ab
		goto d
	}
	dk = F
	dl = l
	dm = G
	dn = ab
	goto ag
aU:
	dv = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dv {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = dv + 1
bn:
	dw = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[350])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = gK
	gL = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = f
	dx = 0
	e = m.Env.PyObject_VectorcallMethod(m, gL, b+200, int32(-2147483646), dx)
	a = m.M
	dy = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dy {
		goto ak
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dz
	if dz != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ak:
	if e == 0 {
		z = 536
		A = dx
		goto a
	}
	dA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gM = m.G31
	if dA == gM {
		goto bo
	}
	gN = m.G32
	if dA != gN {
		goto bp
	}
	dB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dB != 3 {
		ad = dB
		goto al
	}
	dC = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(dC)))
	dD = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < dD {
		bo = dC
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = dD + 1
	gO = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bo = gO
bq:
	aW = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < dE {
		dF = bo
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = dE + 1
	gP = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dF = gP
br:
	bp = *(*int32)(unsafe.Add(a, uint32(dF)+8))
	dG = *(*int32)(unsafe.Add(a, uint32(bp)))
	if dG <= 1073741823 {
		bs = bp
		dO = dG
		dP = aV
		dQ = aW
		goto am
	}
	ae = bp
	af = aV
	ag = aW
an:
	dR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dR {
		c = ae
		o = af
		p = ag
		goto j
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dS
	if dS == 0 {
		dY = ae
		dZ = e
		d0 = af
		d1 = ag
		goto ao
	}
	c = ae
	o = af
	p = ag
j:
	g3 = m.G9
	if c == g3 {
		goto ap
	}
	g4 = m.G10
	if c == g4 {
		goto ap
	}
	g5 = m.G5
	if c != g5 {
		goto bs
	}
ap:
	g6 = m.G9
	d3 = base.B2i32(c == g6)
bt:
	if d3 == 0 {
		goto aq
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d4 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d4 + 1
bu:
	d5 = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = g7
	g8 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	q = m.Env.PyObject_VectorcallMethod(m, g8, b+200, int32(-2147483646), int32(0))
	a = m.M
	d6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d6 {
		goto ar
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = d7
	if d7 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ar:
	if q == 0 {
		goto as
	}
	g9 = m.G9
	if q == g9 {
		goto at
	}
	ha = m.G10
	if q == ha {
		goto at
	}
	hb = m.G5
	if q != hb {
		goto bv
	}
at:
	hc = m.G9
	d9 = base.B2i32(q == hc)
bw:
	ea = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ea {
		goto au
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eb
	if eb != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
au:
	if d9 != 0 {
		goto aq
	}
	ec = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ec
	hd = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = he
	ed = 539
	hf = m.G22
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	ai = Fn10701(m, hg, b+204, -2147483647)
	a = m.M
	if ai == ec {
		al = c
		am = ed
		an = o
		ao = p
		goto f
	}
	bt = 0
	Fn10744(m, ai, bt, bt, bt)
	a = m.M
	ee = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ee {
		al = c
		am = ed
		an = o
		ao = p
		goto f
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ef
	eg = 539
	if ef == 0 {
		eP = c
		eQ = eg
		eR = ai
		eS = o
		eT = p
		goto O
	}
	al = c
	am = eg
	an = o
	ao = p
	goto f
ao:
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
	c = dY
	o = d0
	p = d1
	goto j
bx:
	dT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dT {
		goto av
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dU
	if dU != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
av:
	gX = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(gY)+112))
	H = m.T0[aZ].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if H != 0 {
		goto by
	}
	dV = 0
	bx = gX + 21920
	by = dV
	bz = dV
	goto w
aw:
	K = 0
	L = e
	N = 536
	goto c
bp:
	n = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if n != 0 {
		goto bx
	}
	goto aw
am:
	*(*int32)(unsafe.Add(a, uint32(bs))) = dO + 1
	ae = bs
	af = dP
	ag = dQ
	goto an
bz:
	aX = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dL = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < dL {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = dL + 1
bA:
	aY = *(*int32)(unsafe.Add(a, uint32(e)+20))
	dM = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < dM {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = dM + 1
bB:
	br = *(*int32)(unsafe.Add(a, uint32(e)+24))
	dN = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741824 <= dN {
		ae = br
		af = aX
		ag = aY
		goto an
	}
	bs = br
	dO = dN
	dP = aX
	dQ = aY
	goto am
al:
	if ad < 4 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 3
	gQ = m.G1
	gR = m.G22
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	gT = m.Env.PyErr_Format(m, gS, gQ+104371, b+48)
	a = m.M
	goto aw
bo:
	dH = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dH == 3 {
		goto bz
	}
	ad = dH
	goto al
bC:
	bq = 0
	dI = 536
	if ad < bq {
		K = bq
		L = e
		N = dI
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	dJ = m.G1
	if ad == 1 {
		goto bD
	}
	dK = 21920
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dJ + dK
	gU = m.G22
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	gW = m.Env.PyErr_Format(m, gV, dJ+45284, b+64)
	a = m.M
	K = bq
	L = e
	N = dI
	goto c
bD:
	dK = 104833
	goto bE
by:
	gZ = m.G1
	I = m.T0[aZ].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if I == 0 {
		bx = gZ + 104833
		by = 1
		bz = 0
		goto w
	}
	g0 = m.G1
	ah = m.T0[aZ].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if ah == 0 {
		bx = g0 + 21920
		by = 2
		bz = I
		goto w
	}
	g1 = m.T0[aZ].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	g2 = Fn10872(m, g1, 3)
	a = m.M
	if !(0 <= g2) {
		B = ah
		aq = 536
		ar = i
		as = h
		at = f
		au = n
		av = H
		aw = I
		goto h
	}
	dW = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dW {
		c = ah
		o = H
		p = I
		goto j
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dX
	if dX != 0 {
		c = ah
		o = H
		p = I
		goto j
	}
	dY = ah
	dZ = n
	d0 = H
	d1 = I
	goto ao
aq:
	t = o
	x = p
	y = c
	goto d
as:
	al = c
	am = 538
	an = o
	ao = p
	goto f
bs:
	d2 = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if d2 < 0 {
		goto as
	}
	d3 = d2
	goto bt
bv:
	d8 = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if 0 <= d8 {
		d9 = d8
		goto bw
	}
	eE = c
	eF = q
	eG = o
	eH = 538
	eI = p
	goto X
y:
	bA = y
	bB = 542
	bC = i
	bD = t
	bE = h
	bF = f
	bG = x
	goto L
a4:
	ej = m.Env.PyErr_Occurred(m)
	a = m.M
	if ej == 0 {
		goto bF
	}
	hj = m.G16
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	hl = m.Env.PyErr_GivenExceptionMatches(m, ej, hk)
	a = m.M
	if hl == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bF:
	ek = Fn10718(m, bu)
	a = m.M
	if ek == 0 {
		goto y
	}
	r = ek
	goto Z
a5:
	bv = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(r)+12))
	el = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < el {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = el + 1
bG:
	em = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < em {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = em + 1
bH:
	en = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < en {
		goto ax
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eo
	if eo != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ax:
	ak = bv
	J = bw
	ep = b + 200
	eq = 2
	goto a6
}
func Fn11549(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, bx, b, by, Q, R, ae, S, bz, bA, j, G, bB, bC, bD, H int32
	var af, u, T, k, l, ag, n, bE, ah, bF, ai, bG, bH, f, aj, ak int32
	var bI, bJ, c, al, U, am, an, ao, ap, bK, bL, aq, ar, I, as, bM int32
	var at, V, au, av, v, bN, bO, bP, bQ, aw, ax, bR, bS, bT, J, ay int32
	var W, az, X, aA, aB, w, x, aC, aD, e, aE, aF, bU, Y, h, o int32
	var bV, bW, aG, aH, aI, aJ, aK, d, g, aL, aM, aN, aO, aP, bX, bY int32
	var y, z, aQ, aR, Z, aa, aS, aT, p, i, K, L, ab, q, aU, aV int32
	var aW, aX, aY, aZ, a0, N, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba int32
	var bZ, bb, bc, b0, b1, b2, bd, A, be, bf, bg, bh, bi, bj, bk, bl int32
	var ac, B, C, D, E, bm, bn, r, s, t, bo, bp, bq, br, O, bs int32
	var bt, bu, bv, P, b3, b4, b5, bw, F int32
	var b6 int64
	_, _, _, _, _ = bD, bQ, bT, b2, b5
	ad = 0
	bx = m.G0
	b = bx - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ad
	by = m.G1
	b6 = *(*int64)(unsafe.Add(a, uint32(by)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b6
	if l3 == ad {
		goto p
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Q < 0 {
		goto b
	}
	if Q == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = P + 42016
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P + 104833
	b3 = m.G12
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, P+104287, b+48)
	a = m.M
b:
	bw = m.G1
	Fn11364(m, bw+41945, 204, bw+2380)
	a = m.M
	F = 0
c:
	m.G0 = b + 112
	return F
G:
	if j == 0 {
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bu {
		goto b
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bv
	if bv != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
f:
	T = 0
	k = T
	l = T
	ag = 1
	n = T
H:
	bE = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[353])))
	bF = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bF)+72))
	if ai == 0 {
		goto I
	}
	bG = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, u, ah)
	a = m.M
	f = bG
J:
	if f == 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aj {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aj + 1
K:
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ak
	bI = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f
	c = m.Env.PyObject_VectorcallMethod(m, bJ, b+104, int32(-2147483647), ak)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto g
	}
	U = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if U != 0 {
		an = U
		goto L
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < am {
		goto g
	}
	an = am
L:
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ao
	if ao != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
g:
	if c == 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bK = m.G31
	if ap == bK {
		goto M
	}
	bL = m.G32
	if ap != bL {
		goto N
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aq != 2 {
		v = aq
		goto r
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+12))
	I = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < as {
		at = ar
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = as + 1
	bM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	at = bM
O:
	V = *(*int32)(unsafe.Add(a, uint32(at)+4))
	au = *(*int32)(unsafe.Add(a, uint32(V)))
	if au <= 1073741823 {
		X = V
		aA = au
		aB = I
		goto s
	}
	w = V
	x = I
t:
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		d = w
		g = x
		goto d
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD == 0 {
		aI = w
		aJ = c
		aK = x
		goto u
	}
	d = w
	g = x
d:
	if l == 0 {
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aL {
		goto h
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aM
	if aM != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
	if k == 0 {
		goto i
	}
	aN = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aN {
		goto i
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aO
	if aO != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aP {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aP + 1
P:
	bX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bY = m.G21
	if bX == bY {
		goto Q
	}
	p = d
	i = 0
	K = -2147483648
	L = b + 108
j:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = i
	q = Fn11362(m, p, L, K, ab)
	a = m.M
	if i == ab {
		goto k
	}
	aU = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aU {
		goto k
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aV
	if aV != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	aW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aW {
		goto v
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aX
	if aX != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
v:
	if q != 0 {
		goto R
	}
	a5 = 207
	a6 = n
S:
	a7 = m.G1
	Fn11364(m, a7+41945, a5, a7+2380)
	a = m.M
	B = d
	C = 0
	D = g
	E = a6
w:
	bm = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bm {
		r = B
		s = C
		t = E
		goto l
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bn
	if bn != 0 {
		r = B
		s = C
		t = E
		goto l
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	r = B
	s = C
	t = E
l:
	if r == 0 {
		goto m
	}
	bo = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bo {
		goto m
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bp
	if bp != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	if t == 0 {
		goto n
	}
	bq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bq {
		goto n
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = br
	if br != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	O = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if O == 0 {
		F = s
		goto c
	}
	bs = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bs {
		F = s
		goto c
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bt
	if bt != 0 {
		F = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	F = s
	goto c
p:
	if l2 != 1 {
		goto F
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < af {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = af + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = H
	u = H
	goto f
q:
	S = 0
	bz = m.G1
	bA = Fn11492(m, l3, l1+l2<<2, b+104, S, b+100, l2, Q, bz+42016, S)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bA < S {
		goto G
	}
	if l2 != 0 {
		u = j
		goto f
	}
	if j != 0 {
		u = j
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G + 42016
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = G + 104833
	bB = m.G12
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, G+104287, b+80)
	a = m.M
	goto b
E:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ae {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ae + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = R
	goto q
a:
	bl = m.G1
	Fn11364(m, bl+41945, 206, bl+2380)
	a = m.M
	ac = 0
	if l == ac {
		r = k
		s = ac
		t = n
		goto l
	}
	B = k
	C = ac
	D = l
	E = n
	goto w
x:
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
	goto a
e:
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bi {
		goto a
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bj
	if bj != 0 {
		goto a
	}
	bk = c
	goto x
y:
	be = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < be {
		goto z
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bf
	if bf != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	if A == 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bg {
		goto a
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bh
	if bh != 0 {
		goto a
	}
	bk = A
	goto x
A:
	a9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a9 {
		goto B
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ba
	if ba != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	bZ = Fn11532(m)
	a = m.M
	if bZ != 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a8
	bb = m.G1
	if h != 0 {
		goto W
	}
	bc = 21920
X:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bb + bc
	b0 = m.G22
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, bb+45284, b+32)
	a = m.M
V:
	bd = 0
	if h == bd {
		goto a
	}
	A = bd
	goto y
Y:
	a3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a3 {
		goto C
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a4
	if a4 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
C:
	A = e
	goto y
Z:
	N = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if N != 0 {
		goto aa
	}
	a5 = 209
	a6 = q
	goto S
I:
	bH = m.Env.PyObject_GetAttr(m, u, ah)
	a = m.M
	f = bH
	goto J
u:
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	d = aI
	g = aK
	goto d
N:
	e = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if e == 0 {
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto D
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	if aF != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	bU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(bU)+112))
	h = m.T0[Y].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if h != 0 {
		goto ab
	}
	a8 = 0
	goto A
s:
	*(*int32)(unsafe.Add(a, uint32(X))) = aA + 1
	w = X
	x = aB
	goto t
ac:
	J = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ay {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ay + 1
ad:
	W = *(*int32)(unsafe.Add(a, uint32(c)+20))
	az = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741824 <= az {
		w = W
		x = J
		goto t
	}
	X = W
	aA = az
	aB = J
	goto s
r:
	if v < 3 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	bN = m.G1
	bO = m.G22
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, bN+104371, b)
	a = m.M
	goto e
M:
	av = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if av == 2 {
		goto ac
	}
	v = av
	goto r
ae:
	if v < 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v
	aw = m.G1
	if v == 1 {
		goto af
	}
	ax = 21920
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aw + ax
	bR = m.G22
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_Format(m, bS, aw+45284, b+16)
	a = m.M
	goto e
af:
	ax = 104833
	goto ag
ab:
	o = m.T0[Y].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if o == 0 {
		a8 = 1
		goto A
	}
	bV = m.T0[Y].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	bW = Fn11535(m, bV)
	a = m.M
	if bW < 0 {
		goto Y
	}
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aG {
		d = o
		g = h
		goto d
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aH
	if aH != 0 {
		d = o
		g = h
		goto d
	}
	aI = o
	aJ = e
	aK = h
	goto u
Q:
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aQ {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aQ + 1
ah:
	aR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aR {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aR + 1
ai:
	Z = 1
	aa = b + 104
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aS {
		p = y
		i = z
		K = Z
		L = aa
		goto j
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aT
	if aT != 0 {
		p = y
		i = z
		K = Z
		L = aa
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	p = y
	i = z
	K = Z
	L = aa
	goto j
R:
	if ag&1 != 0 {
		goto o
	}
	aY = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aY {
		goto o
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aZ
	if aZ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	a0 = m.G5
	if q == a0 {
		k = d
		l = g
		ag = 0
		n = a0
		goto H
	}
	goto Z
aa:
	a1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a1 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = a1 + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = g
	a2 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a2 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = a2 + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = q
	B = d
	C = N
	D = g
	E = q
	goto w
W:
	bc = 104833
	goto X
}
func Fn11908(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aB, ee, b, aZ, aC, aD, a0, aE, a1, aF, a2, ef, eg, a3, eh, W int32
	var a4, X, ei, aG, ej, Y, a5, aH, aI, a6, aJ, a7, ek, Z, a8, L int32
	var el, a9, ba, em, en, eo, C, bb, c, aa, ep, bc, eq, bd, er, es int32
	var j, aK, et, be, bf, u, eu, bg, bh, bi, f, ev, bj, bk, v, bl int32
	var bm, bn, ab, ew, bo, w, ex, ac, aL, bp, bq, br, bs, D, N, bt int32
	var bu, bv, O, bw, bx, by, bz, bA, bB, bC, bD, bE, P, ey, aM, x int32
	var ez, bF, aN, bG, aO, bH, eA, ad, h, i, bI, Q, eB, eC, p, bJ int32
	var bK, eD, eE, eF, eG, bL, eH, eI, bM, bN, eJ, eK, bO, bP, bQ, bR int32
	var bS, bT, ae, eL, eM, eN, eO, R, bU, af, bV, bW, bX, bY, bZ, eP int32
	var aP, eQ, S, b0, b1, eR, eS, eT, b2, q, eU, b3, eV, b4, eW, eX int32
	var y, b5, b6, b7, b8, b9, ca, cb, eY, ag, eZ, ah, e0, e1, g, cc int32
	var e2, cd, e3, ce, e4, e5, z, cf, cg, E, ch, ci, e6, e7, T, cj int32
	var ck, cl, cm, cn, co, cp, cq, cr, e8, e9, l, cs, ct, fa, fb, U int32
	var cu, aQ, cv, cw, cx, aR, cy, cz, cA, cB, fc, cC, fd, cD, fe, ff int32
	var k, aS, cE, cF, fg, fh, A, cG, aT, cH, cI, cJ, aU, fi, cK, fj int32
	var cL, fk, fl, cM, aV, cN, cO, fm, cP, fn, cQ, fo, fp, F, cR, ai int32
	var cS, cT, cU, cV, cW, cX, cY, fq, cZ, fr, c0, fs, ft, fu, c1, fv int32
	var fw, fx, fy, G, c2, c3, c4, c5, aW, aX, aj, ak, al, c6, c7, c8 int32
	var c9, da, d, e, am, db, dc, H, r, dd, an, de, df, dg, dh, di int32
	var ao, dj, dk, dl, I, s, J, K, fz, dm, fA, fB, fC, dn, fD, fE int32
	var fF, fG, n, do, dp, dq, dr, fH, fI, fJ, fK, fL, aY, ds, dt, fM int32
	var ap, B, du, aq, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG int32
	var dH, ar, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, o, as, dT int32
	var dU, dV, dW, at, dX, dY, dZ, t, au, d0, d1, av, d2, d3, aw, d4 int32
	var d5, d6, ax, fN, fO, fP, ay, d7, d8, az, d9, ea, aA, eb, ec, ed int32
	var V int32
	var fQ, fR int64
	_, _, _ = el, eo, fP
	aB = 0
	ee = m.G0
	b = ee - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	aZ = m.G1
	fQ = *(*int64)(unsafe.Add(a, uint32(aZ)+uint32(_consts[355])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(aZ)+uint32(_consts[356])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fR
	if l3 == aB {
		goto L
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aC < 0 {
		goto j
	}
	if aC == 0 {
		goto L
	}
	switch l2 {
	case 0:
		goto M
	case 1:
		goto N
	case 2:
		goto O
	case 3:
		goto aw
	default:
	}
ax:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = L + 44935
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L + 21920
	el = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto ay
	}
	a9 = L + 5130
az:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a9
	if l2 < 2 {
		goto aA
	}
	ba = 3
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ba
	em = m.G12
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = m.Env.PyErr_Format(m, en, L+104287, b)
	a = m.M
h:
	az = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if az == 0 {
		goto k
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < d9 {
		goto k
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = ea
	if ea != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
k:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aA == 0 {
		goto l
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eb {
		goto l
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ec
	if ec != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
l:
	ed = m.G1
	Fn11626(m, ed+44874, 913, ed+2932)
	a = m.M
	V = 0
i:
	m.G0 = b + 112
	return V
j:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ay == 0 {
		goto h
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < d7 {
		goto h
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = d8
	if d8 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	goto h
P:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = d6
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ax = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ax + 44935
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ax + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ax + 21920
	fN = m.G12
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	fP = m.Env.PyErr_Format(m, fO, ax+104287, b+32)
	a = m.M
	goto j
c:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+92))
	c = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aa
	ep = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[357])))
	eq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(eq)+72))
	if bd == aa {
		goto aC
	}
	er = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, c, bc)
	a = m.M
	j = er
aD:
	aK = 0
	if j == aK {
		o = aK
		goto b
	}
	et = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[358])))
	u = m.Env.X_PyType_Lookup(m, be, bf)
	a = m.M
	if u == 0 {
		goto aE
	}
	eu = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(eu)+136))
	if bg != 0 {
		goto aF
	}
	bh = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bh {
		f = u
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bh + 1
	f = u
Q:
	ev = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[359])))
	v = m.Env.X_PyType_Lookup(m, bj, bk)
	a = m.M
	if v == 0 {
		goto aG
	}
	bl = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+136))
	if bm != 0 {
		goto aH
	}
	bn = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bn {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bn + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = v
	bo = bl
	w = v
aJ:
	ex = m.G21
	if bo == ex {
		goto aK
	}
	D = 0
	N = w
	bt = b + 68
	bu = -2147483648
aL:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	O = Fn11635(m, N, bt, bu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
	if D == bv {
		goto m
	}
	bw = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bw {
		goto m
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bx
	if bx != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
m:
	by = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < by {
		goto R
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bz
	if bz != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
R:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bA
	if O == bA {
		goto n
	}
	bB = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bB {
		goto S
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bC
	if bC != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
S:
	bD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bD {
		goto T
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bE
	if bE != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
T:
	P = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ey = *(*int32)(unsafe.Add(a, uint32(P)+92))
	aM = ey
aM:
	x = *(*int32)(unsafe.Add(a, uint32(aM)))
	if x == 0 {
		goto aN
	}
	ez = m.G5
	if x != ez {
		goto aO
	}
aN:
	bF = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	if bF != 0 {
		aM = bF
		goto aM
	}
	aN = 0
	ad = aN
	h = aN
	i = aN
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	bI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bI {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bI + 1
aQ:
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	eB = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	p = m.Env.PyObject_VectorcallMethod(m, eC, b+64, int32(-2147483647), Q)
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bJ {
		goto U
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bK
	if bK != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	if p != 0 {
		goto aR
	}
	d = 915
	e = Q
a:
	am = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if am == 0 {
		H = d
		r = e
		goto d
	}
	db = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < db {
		H = d
		r = e
		goto d
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dc
	if dc != 0 {
		H = d
		r = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	H = d
	r = e
d:
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dd
	an = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if an == dd {
		goto o
	}
	de = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < de {
		goto o
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = df
	if df != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
o:
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dg
	if r == dg {
		goto p
	}
	dh = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dh {
		goto p
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = di
	if di != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
p:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ao == 0 {
		goto q
	}
	dj = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dj {
		goto q
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dk
	if dk != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
q:
	dl = m.G1
	Fn11626(m, dl+44874, H, dl+2932)
	a = m.M
	Fn11627(m, P, b+108, b+104, b+100)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	J = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	K = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	if K == 0 {
		B = s
		goto r
	}
	fz = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(fz)+64))
	if dm != 0 {
		goto aS
	}
	fA = m.Env.PyObject_Call(m, f, K, int32(0))
	a = m.M
	n = fA
V:
	do = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < do {
		goto W
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dp
	if dp != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
W:
	dq = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dq {
		goto X
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dr
	if dr != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
X:
	if n == 0 {
		B = s
		goto r
	}
	fH = m.G9
	if n == fH {
		goto Y
	}
	fI = m.G10
	if n == fI {
		goto Y
	}
	fJ = m.G5
	if n != fJ {
		goto aT
	}
Y:
	fK = m.G9
	aY = base.B2i32(n == fK)
aU:
	ds = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ds {
		goto Z
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dt
	if dt != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Z:
	if aY < 0 {
		B = s
		goto r
	}
	if aY != 0 {
		goto aV
	}
	fM = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn11667(m, fM, I, s, J)
	a = m.M
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ap
	B = ap
r:
	du = *(*int32)(unsafe.Add(a, uint32(P)+92))
	aq = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(du))) = ad
	if aq == 0 {
		goto s
	}
	dv = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dv {
		goto s
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dw
	if dw != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
s:
	if i == 0 {
		goto t
	}
	dx = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dx {
		goto t
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dy
	if dy != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	if h == 0 {
		o = B
		goto b
	}
	dz = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dz {
		o = B
		goto b
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dA
	if dA == 0 {
		dR = h
		dS = B
		goto aa
	}
	o = B
b:
	as = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if as == 0 {
		goto u
	}
	dT = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dT {
		goto u
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dU
	if dU != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
u:
	if o == 0 {
		goto v
	}
	dV = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dV {
		goto v
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dW
	if dW != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
v:
	at = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if at == 0 {
		goto w
	}
	dX = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dX {
		goto w
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dY
	if dY != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
w:
	dZ = m.G1
	Fn11626(m, dZ+44874, 914, dZ+2932)
	a = m.M
	t = 0
e:
	au = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if au == 0 {
		goto x
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < d0 {
		goto x
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = d1
	if d1 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
x:
	av = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if av == 0 {
		goto y
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < d2 {
		goto y
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = d3
	if d3 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
y:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aw == 0 {
		V = t
		goto i
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < d4 {
		V = t
		goto i
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = d5
	if d5 != 0 {
		V = t
		goto i
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	V = t
	goto i
L:
	switch l2 + -2 {
	case 0:
		aH = aB
		goto ab
	case 1:
		goto aW
	default:
		goto ax
	}
M:
	ef = m.G1
	eg = Fn11780(m, l3, l1+l2<<2, b+64, b+88, l2, aC, ef+44935)
	a = m.M
	if eg < 0 {
		goto j
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if a3 != 0 {
		X = a3
		goto aX
	}
	eh = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[361])))
	a4 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < a4 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = a4 + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = W
	X = W
aX:
	if 1 < uint32(l2) {
		C = X
		goto c
	}
	ei = *(*int32)(unsafe.Add(a, uint32(b+88+l2<<2)))
	if ei == 0 {
		d6 = l2
		goto P
	}
	aG = l2 + 1
	if aG == 2 {
		C = X
		goto c
	}
	ej = *(*int32)(unsafe.Add(a, uint32(b+88+aG<<2)))
	if ej == 0 {
		d6 = aG
		goto P
	}
	C = X
	goto c
N:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < a2 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = a2 + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aF
	goto M
O:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < a1 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = a1 + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aE
	goto N
aw:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < a0 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = a0 + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aD
	goto O
ab:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < a6 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = a6 + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	a7 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < a7 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = a7 + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aJ
	if aH != 0 {
		C = aH
		goto c
	}
	ek = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[361])))
	a8 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < a8 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = a8 + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Z
	C = Z
	goto c
aW:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < a5 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = a5 + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Y
	aH = Y
	goto ab
ay:
	a9 = L + 5883
	goto az
aA:
	ba = 2
	goto aB
aC:
	es = m.Env.PyObject_GetAttr(m, c, bc)
	a = m.M
	j = es
	goto aD
aa:
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
	o = dS
	goto b
ac:
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
	d = c9
	e = da
	goto a
ad:
	c6 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < c6 {
		d = ak
		e = al
		goto a
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = c7
	if c7 != 0 {
		d = ak
		e = al
		goto a
	}
	c8 = aj
	c9 = ak
	da = al
	goto ac
z:
	aj = aW
	ak = aX
	al = 0
	goto ad
ae:
	bS = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bS {
		goto af
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bT
	if bT != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
af:
	if bR == 0 {
		goto a6
	}
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	eL = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[362])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eM
	eN = m.G22
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	R = Fn11635(m, eO, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ae
	bU = 916
	if R == ae {
		d = bU
		e = ae
		goto a
	}
	af = 0
	Fn11676(m, R, af, af, af)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bV {
		d = bU
		e = af
		goto a
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bW
	bX = 916
	bY = 0
	if bW != 0 {
		d = bX
		e = bY
		goto a
	}
	c8 = R
	c9 = bX
	da = bY
	goto ac
f:
	bO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bO {
		o = aK
		goto b
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bP
	bQ = 0
	if bP != 0 {
		o = bQ
		goto b
	}
	dR = j
	dS = bQ
	goto aa
aE:
	eJ = m.G4
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	m.Env.PyErr_SetObject(m, eK, bf)
	a = m.M
	goto f
aF:
	bi = m.T0[bg].(func(*base.Module, int32, int32, int32) int32)(m, u, j, be)
	a = m.M
	if bi == 0 {
		goto f
	}
	f = bi
	goto Q
n:
	bM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bM {
		goto f
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bN
	if bN != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto f
aG:
	eH = m.G4
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	m.Env.PyErr_SetObject(m, eI, bk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	goto n
aH:
	ab = m.T0[bm].(func(*base.Module, int32, int32, int32) int32)(m, v, j, bj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ab
	if ab == 0 {
		goto n
	}
	ew = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	bo = ew
	w = ab
	goto aJ
aK:
	ac = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bp {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bp + 1
a7:
	bq = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bq {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bq + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ac
	br = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < br {
		goto ag
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bs
	if bs != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ag:
	D = aL
	N = ac
	bt = b + 64
	bu = 1
	goto aL
aO:
	bG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bG {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bG + 1
a9:
	aO = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bH {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bH + 1
ba:
	eA = m.Env.PyException_GetTraceback(m, x)
	a = m.M
	ad = x
	h = eA
	i = aO
	goto aP
aR:
	eD = m.G9
	if p == eD {
		goto ah
	}
	eE = m.G10
	if p == eE {
		goto ah
	}
	eF = m.G5
	if p != eF {
		goto bb
	}
ah:
	eG = m.G9
	bR = base.B2i32(p == eG)
	goto ae
bb:
	bL = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if 0 <= bL {
		bR = bL
		goto ae
	}
	aW = p
	aX = 915
	goto z
a6:
	bZ = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[363])))
	aP = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[364])))
	eQ = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, eP, aP, eQ)
	a = m.M
	if S == 0 {
		goto bc
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b0 {
		q = S
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = b0 + 1
	q = S
ai:
	eU = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[365])))
	eV = *(*int32)(unsafe.Add(a, uint32(q)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(eV)+72))
	if b4 == 0 {
		goto bd
	}
	eW = m.T0[b4].(func(*base.Module, int32, int32) int32)(m, q, b3)
	a = m.M
	y = eW
be:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = y
	if y != 0 {
		goto bf
	}
	aW = q
	aX = 919
	goto z
bc:
	b1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b1 == 0 {
		goto aj
	}
	eR = m.G16
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	eT = m.Env.PyErr_GivenExceptionMatches(m, b1, eS)
	a = m.M
	if eT != 0 {
		goto bg
	}
	d = 919
	e = Q
	goto a
aj:
	b2 = Fn11645(m, aP)
	a = m.M
	if b2 != 0 {
		q = b2
		goto ai
	}
	d = 919
	e = Q
	goto a
bg:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aj
bd:
	eX = m.Env.PyObject_GetAttr(m, q, b3)
	a = m.M
	y = eX
	goto be
bf:
	b5 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b5 {
		goto ak
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b6
	if b6 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ak:
	b7 = 0
	b8 = Fn11801(m, C, y)
	a = m.M
	if !(b7 <= b8) {
		d = 919
		e = b7
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b9 {
		goto al
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ca
	if ca != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
al:
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cb
	eY = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[366])))
	eZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(eZ)+72))
	if b8 == cb {
		goto bh
	}
	if ah == 0 {
		goto bi
	}
	e0 = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, c, ag)
	a = m.M
	g = e0
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	if g != 0 {
		goto bk
	}
	d = 920
	e = 0
	goto a
g:
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cB
	fc = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[366])))
	fd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(fd)+72))
	if cD == cB {
		goto bl
	}
	fe = m.T0[cD].(func(*base.Module, int32, int32) int32)(m, c, cC)
	a = m.M
	k = fe
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = k
	aS = 923
	if k != 0 {
		goto bn
	}
	d = aS
	e = 0
	goto a
am:
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
	goto g
bh:
	if ah == 0 {
		goto bo
	}
	e8 = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, c, ag)
	a = m.M
	l = e8
bp:
	cs = 922
	if l != 0 {
		goto bq
	}
	H = cs
	r = 0
	goto d
bi:
	e1 = m.Env.PyObject_GetAttr(m, c, ag)
	a = m.M
	g = e1
	goto bj
bk:
	cc = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cc {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cc + 1
br:
	e2 = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[367])))
	e3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(e3)+72))
	if ce == 0 {
		goto bs
	}
	e4 = m.T0[ce].(func(*base.Module, int32, int32) int32)(m, c, cd)
	a = m.M
	z = e4
bt:
	cf = 920
	if z == 0 {
		aW = g
		aX = cf
		goto z
	}
	cg = 0
	E = Fn11827(m, z, bb, cg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = E
	if E == cg {
		aj = g
		ak = cf
		al = z
		goto ad
	}
	ch = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ch {
		goto an
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ci
	if ci != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	e6 = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[368])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	T = m.Env.PyObject_VectorcallMethod(m, e7, b+64, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = T
	cj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cj {
		goto ao
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ck
	if ck != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ao:
	cl = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cl {
		goto ap
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cm
	if cm != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ap:
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < co {
		goto aq
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cp
	if cp != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if T != 0 {
		goto bu
	}
	d = 920
	e = cn
	goto a
bs:
	e5 = m.Env.PyObject_GetAttr(m, c, cd)
	a = m.M
	z = e5
	goto bt
bu:
	cq = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cq {
		goto g
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cr
	if cr == 0 {
		cA = T
		goto am
	}
	goto g
bo:
	e9 = m.Env.PyObject_GetAttr(m, c, ag)
	a = m.M
	l = e9
	goto bp
bq:
	ct = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ct {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ct + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bb
	fa = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[368])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	U = m.Env.PyObject_VectorcallMethod(m, fb, b+64, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = U
	cu = *(*int32)(unsafe.Add(a, uint32(l)))
	if cu < 1073741824 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
A:
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aR
	if U == aR {
		H = cs
		r = aR
		goto d
	}
	cy = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cy {
		goto g
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cz
	if cz != 0 {
		goto g
	}
	cA = U
	goto am
bw:
	aQ = cu + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aQ
	if aQ == 0 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	cw = aQ
by:
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cx
	if cx != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto A
bx:
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	cv = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cv {
		goto A
	}
	cw = cv
	goto by
bl:
	ff = m.Env.PyObject_GetAttr(m, c, cC)
	a = m.M
	k = ff
	goto bm
bn:
	cE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cE {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = cE + 1
bz:
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cF
	fg = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[369])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	A = m.Env.PyObject_VectorcallMethod(m, fh, b+64, int32(-2147483647), cF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	cG = *(*int32)(unsafe.Add(a, uint32(k)))
	if cG < 1073741824 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
B:
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aU
	if A == aU {
		d = aS
		e = aU
		goto a
	}
	fi = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[367])))
	fj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(fj)+76))
	if cL == 0 {
		goto bB
	}
	fk = m.T0[cL].(func(*base.Module, int32, int32, int32) int32)(m, c, cK, A)
	a = m.M
	cM = fk
bC:
	aV = 0
	if cM < aV {
		d = aS
		e = aV
		goto a
	}
	cN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cN {
		goto ar
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cO
	if cO != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ar:
	fm = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[367])))
	fn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(fn)+72))
	if cQ == 0 {
		goto bD
	}
	fo = m.T0[cQ].(func(*base.Module, int32, int32) int32)(m, c, cP)
	a = m.M
	F = fo
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = F
	if F != 0 {
		goto bF
	}
	d = 924
	e = aV
	goto a
bA:
	aT = cG + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aT
	if aT == 0 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	cI = aT
bH:
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cJ
	if cJ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto B
bG:
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	cH = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cH {
		goto B
	}
	cI = cH
	goto bH
bB:
	fl = m.Env.PyObject_SetAttr(m, c, cK, A)
	a = m.M
	cM = fl
	goto bC
bD:
	fp = m.Env.PyObject_GetAttr(m, c, cP)
	a = m.M
	F = fp
	goto bE
bF:
	cR = *(*int32)(unsafe.Add(a, uint32(P)+92))
	ai = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = ad
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cS
	if ai == cS {
		goto C
	}
	cT = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cT {
		goto C
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cU
	if cU != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
C:
	if i == 0 {
		goto D
	}
	cV = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cV {
		goto D
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cW
	if cW != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	if h == 0 {
		goto E
	}
	cX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cX {
		goto E
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cY
	if cY != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	fq = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[370])))
	fr = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(fr)+64))
	if c0 != 0 {
		goto bI
	}
	fs = m.Env.PyObject_Call(m, f, cZ, int32(0))
	a = m.M
	G = fs
as:
	c2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c2 {
		goto at
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c3
	if c3 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
at:
	if G != 0 {
		goto bJ
	}
	o = 0
	goto b
bI:
	ft = m.G1
	fu = m.Env.Py_EnterRecursiveCall(m, ft+11065)
	a = m.M
	if fu != 0 {
		goto au
	}
	c1 = m.T0[c0].(func(*base.Module, int32, int32, int32) int32)(m, f, cZ, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if c1 != 0 {
		G = c1
		goto as
	}
	fv = m.Env.PyErr_Occurred(m)
	a = m.M
	if fv != 0 {
		goto au
	}
	fw = m.G1
	fx = m.G19
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	m.Env.PyErr_SetString(m, fy, fw+43629)
	a = m.M
au:
	G = 0
	goto as
bJ:
	c4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < c4 {
		t = F
		goto e
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = c5
	if c5 != 0 {
		t = F
		goto e
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	t = F
	goto e
aV:
	if I == 0 {
		goto F
	}
	dB = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dB {
		goto F
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dC
	if dC != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
F:
	if s == 0 {
		goto G
	}
	dD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dD {
		goto G
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dE
	if dE != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
G:
	if J == 0 {
		goto H
	}
	dF = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dF {
		goto H
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dG
	if dG != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
H:
	dH = *(*int32)(unsafe.Add(a, uint32(P)+92))
	ar = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = ad
	if ar == 0 {
		goto I
	}
	dI = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dI {
		goto I
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dJ
	if dJ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
I:
	if i == 0 {
		goto J
	}
	dK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dK {
		goto J
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dL
	if dL != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
J:
	if h == 0 {
		goto K
	}
	dM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dM {
		goto K
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dN
	if dN != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
K:
	dO = m.G5
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < dP {
		t = dO
		goto e
	}
	dQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dP + 1
	t = dQ
	goto e
aS:
	fB = m.G1
	fC = m.Env.Py_EnterRecursiveCall(m, fB+11065)
	a = m.M
	if fC != 0 {
		goto av
	}
	dn = m.T0[dm].(func(*base.Module, int32, int32, int32) int32)(m, f, K, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dn != 0 {
		n = dn
		goto V
	}
	fD = m.Env.PyErr_Occurred(m)
	a = m.M
	if fD != 0 {
		goto av
	}
	fE = m.G1
	fF = m.G19
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	m.Env.PyErr_SetString(m, fG, fE+43629)
	a = m.M
av:
	n = 0
	goto V
aT:
	fL = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	aY = fL
	goto aU
}
