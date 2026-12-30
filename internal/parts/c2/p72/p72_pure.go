//go:build !arm64 && !amd64

package p72

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p71"
	"unsafe"
)

func Fn305(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn300(m, a+11, l0, l1, l2)
	return b
}
func Fn3350(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, eK, b, aO, aP, aQ, bn, aR, bo, aS, bp, aT, bq, aU, br, aV int32
	var eL, eM, bs, eN, bt, eO, bu, ag, bv, eP, bw, eQ, bx, ah, by, eR int32
	var bz, eS, bA, ai, eT, aW, eU, aX, aj, bB, bC, ak, bD, bE, bF, al int32
	var bG, aY, aZ, a0, a1, bH, a2, bI, eV, bJ, eW, bK, a3, eX, bL, eY int32
	var bM, a4, eZ, bN, e0, bO, U, e1, bP, bQ, e2, e3, e4, V, l, W int32
	var am, e5, bR, bS, bT, e6, a5, e7, X, bU, bV, e8, e9, fa, bW, a6 int32
	var q, fb, fc, an, ao, bX, bY, bZ, b0, Y, F, b1, b2, b3, d, b4 int32
	var b5, b6, b7, b8, a7, b9, ca, cb, fd, cc, fe, cd, ce, ff, fg, o int32
	var a8, cf, fh, cg, fi, ch, fj, fk, p, ci, cj, fl, a9, fm, ck, fn int32
	var fo, fp, fq, w, cl, cm, cn, ap, fr, fs, G, co, cp, cq, ba, cr int32
	var cs, ct, cu, cv, ft, bb, fu, Z, cw, cx, fv, fw, fx, cy, bc, r int32
	var fy, fz, aq, ar, cz, cA, cB, cC, H, aa, cD, cE, cF, fA, x, cG int32
	var cH, cI, cJ, cK, cL, cM, cN, cO, fB, y, cP, cQ, z, fC, cR, cS int32
	var fD, fE, cT, e, fF, cU, cV, A, cW, cX, cY, as, fG, cZ, B, fH int32
	var at, bd, c0, c1, c2, c3, I, ab, c4, c5, be, c, c6, c7, c8, c9 int32
	var da, db, dc, ac, fI, bf, C, fJ, dd, bg, de, bh, df, fK, au, f int32
	var g, dg, fL, fM, av, dh, di, dj, dk, aw, dl, dm, dn, do, dp, dq int32
	var dr, fN, ds, fO, dt, fP, du, J, K, L, N, fQ, dv, fR, fS, fT int32
	var dw, fU, fV, fW, fX, n, dx, dy, dz, dA, fY, fZ, f0, f1, f2, bi int32
	var dB, dC, f3, bj, dD, ax, dE, dF, dG, dH, ad, ay, dI, dJ, dK, dL int32
	var dM, dN, dO, dP, dQ, dR, dS, az, dT, dU, dV, dW, dX, dY, dZ, d0 int32
	var d1, d2, f4, f5, d3, f6, f7, f8, f9, O, d4, d5, d6, d7, ga, gb int32
	var bk, bl, d8, d9, P, Q, h, i, j, k, aA, ea, eb, ae, R, S int32
	var s, aB, ec, ed, aC, ee, ef, eg, eh, ei, bm, t, u, v, ej, ek int32
	var D, E, el, em, aD, en, eo, aE, ep, eq, aF, er, es, aG, et, eu int32
	var aH, ev, ew, ex, aI, gc, gd, ge, aJ, ey, ez, aK, eA, eB, aL, eC int32
	var eD, aM, eE, eF, aN, eG, eH, eI, af int32
	var eJ, gf, gg, gh int64
	_, _, _ = e1, e4, ge
	T = 0
	eK = m.G0
	b = eK - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = T
	eJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eJ
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eJ
	aO = m.G1
	gf = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gh
	if l3 == T {
		goto M
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aP < 0 {
		goto i
	}
	if aP == 0 {
		goto M
	}
	switch l2 {
	case 0:
		goto N
	case 1:
		goto O
	case 2:
		goto P
	case 3:
		goto Q
	case 4:
		goto R
	case 5:
		goto ay
	default:
	}
az:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = U + 6204
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = U + 27185
	e1 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aA
	}
	bP = U + 6388
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bP
	if l2 < 2 {
		goto aC
	}
	bQ = 5
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bQ
	e2 = m.G10
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = m.Env.PyErr_Format(m, e3, U+122245, b)
	a = m.M
f:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aK == 0 {
		goto j
	}
	eA = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eA {
		goto j
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eB
	if eB != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
j:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aL == 0 {
		goto k
	}
	eC = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eC {
		goto k
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eD
	if eD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
k:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aM == 0 {
		goto l
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eE {
		goto l
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eF
	if eF != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
l:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aN == 0 {
		goto m
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eG {
		goto m
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eH
	if eH != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
m:
	eI = m.G1
	Fn3186(m, eI+6152, 440, eI+2222)
	a = m.M
	af = 0
g:
	m.G0 = b + 144
	return af
i:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aJ == 0 {
		goto f
	}
	ey = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ey {
		goto f
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ez
	if ez != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	goto f
S:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ex
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aI = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aI + 6204
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aI + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aI + 27185
	gc = m.G10
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	ge = m.Env.PyErr_Format(m, gd, aI+122245, b+32)
	a = m.M
	goto i
c:
	am = *(*int32)(unsafe.Add(a, uint32(b)+68))
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	bR = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bR {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bR + 1
aE:
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bS
	bT = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[3])))
	a5 = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[4])))
	e7 = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, e6, a5, e7)
	a = m.M
	if X == bS {
		goto aF
	}
	bU = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bU {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bU + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = X
	q = X
aH:
	fb = *(*int32)(unsafe.Add(a, uint32(q)+4))
	fc = m.G27
	if fb == fc {
		goto aI
	}
	Y = q
	F = 0
	b1 = b + 100
	b2 = -2147483647
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	b3 = 0
	d = Fn3185(m, Y, b1, b2, b3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d
	if F == b3 {
		goto n
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b4 {
		goto n
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = b5
	if b5 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
n:
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b7 {
		goto T
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = b8
	if b8 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	if d != 0 {
		goto aK
	}
	a7 = b6
U:
	h = 446
	i = 0
	j = l
	k = a7
a:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aA == 0 {
		ae = h
		R = i
		S = j
		s = k
		goto h
	}
	ea = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ea {
		ae = h
		R = i
		S = j
		s = k
		goto h
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = eb
	if eb != 0 {
		ae = h
		R = i
		S = j
		s = k
		goto h
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	ae = h
	R = i
	S = j
	s = k
h:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aB == 0 {
		goto o
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ec {
		goto o
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = ed
	if ed != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
o:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aC == 0 {
		goto p
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ee {
		goto p
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = ef
	if ef != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
p:
	if s == 0 {
		goto q
	}
	eg = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eg {
		goto q
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eh
	if eh != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
q:
	ei = m.G1
	Fn3186(m, ei+6152, ae, ei+2222)
	a = m.M
	bm = 0
	if R == bm {
		D = S
		E = bm
		goto r
	}
	t = R
	u = S
	v = bm
d:
	ej = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ej {
		D = u
		E = v
		goto r
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ek
	if ek != 0 {
		D = u
		E = v
		goto r
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	D = u
	E = v
r:
	if D == 0 {
		goto s
	}
	el = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < el {
		goto s
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = em
	if em != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
s:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aD == 0 {
		goto t
	}
	en = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < en {
		goto t
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = eo
	if eo != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
t:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aE == 0 {
		goto u
	}
	ep = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ep {
		goto u
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = eq
	if eq != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
u:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aF == 0 {
		goto v
	}
	er = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < er {
		goto v
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = es
	if es != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
v:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aG == 0 {
		goto w
	}
	et = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < et {
		goto w
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eu
	if eu != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
w:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aH == 0 {
		af = E
		goto g
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ev {
		af = E
		goto g
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ew
	if ew != 0 {
		af = E
		goto g
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	af = E
	goto g
M:
	aX = 0
	switch l2 + -2 {
	case 0:
		aY = T
		aZ = aX
		a0 = aX
		goto V
	case 1:
		bE = aX
		bF = T
		goto W
	case 2:
		bC = T
		goto X
	case 3:
		goto aL
	default:
		goto az
	}
N:
	aV = 0
	eL = m.G1
	eM = Fn3269(m, l3, l1+l2<<2, b+96, aV, b+64, l2, aP, eL+6204, aV)
	a = m.M
	if eM < aV {
		goto i
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bs != 0 {
		ag = bs
		goto aM
	}
	eN = m.G5
	bt = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < bt {
		goto aN
	}
	eO = m.G5
	*(*int32)(unsafe.Add(a, uint32(eO))) = bt + 1
aN:
	bu = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bu
	ag = bu
aM:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bv != 0 {
		ah = bv
		goto aO
	}
	eP = m.G5
	bw = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < bw {
		goto aP
	}
	eQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(eQ))) = bw + 1
aP:
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bx
	ah = bx
aO:
	by = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if by != 0 {
		ai = by
		goto aQ
	}
	eR = m.G5
	bz = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < bz {
		goto aR
	}
	eS = m.G5
	*(*int32)(unsafe.Add(a, uint32(eS))) = bz + 1
aR:
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bA
	ai = bA
aQ:
	if 1 < uint32(l2) {
		V = ai
		l = ag
		W = ah
		goto c
	}
	eT = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if eT == 0 {
		ex = l2
		goto S
	}
	aW = l2 + 1
	if aW == 2 {
		V = ai
		l = ag
		W = ah
		goto c
	}
	eU = *(*int32)(unsafe.Add(a, uint32(b+64+aW<<2)))
	if eU == 0 {
		ex = aW
		goto S
	}
	V = ai
	l = ag
	W = ah
	goto c
O:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	br = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < br {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = br + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aU
	goto N
P:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bq {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bq + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aT
	goto O
Q:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bp {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bp + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aS
	goto P
R:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bo {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bo + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aR
	goto Q
ay:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bn = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bn {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bn + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aQ
	goto R
V:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bH {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bH + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bI = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bI {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bI + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a2
	if aZ != 0 {
		a3 = aZ
		goto aZ
	}
	eV = m.G5
	bJ = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < bJ {
		goto a0
	}
	eW = m.G5
	*(*int32)(unsafe.Add(a, uint32(eW))) = bJ + 1
a0:
	bK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bK
	a3 = bK
aZ:
	if a0 != 0 {
		a4 = a0
		goto a1
	}
	eX = m.G5
	bL = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < bL {
		goto a2
	}
	eY = m.G5
	*(*int32)(unsafe.Add(a, uint32(eY))) = bL + 1
a2:
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bM
	a4 = bM
a1:
	if aY != 0 {
		V = aY
		l = a3
		W = a4
		goto c
	}
	eZ = m.G5
	bN = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < bN {
		goto a3
	}
	e0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e0))) = bN + 1
a3:
	bO = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bO
	V = bO
	l = a3
	W = a4
	goto c
W:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bG {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bG + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = al
	aY = bF
	aZ = al
	a0 = bE
	goto V
X:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bD {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bD + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ak
	bE = ak
	bF = bC
	goto W
aL:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bB = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bB {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bB + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aj
	bC = aj
	goto X
aA:
	bP = U + 6849
	goto aB
aC:
	bQ = 2
	goto aD
aK:
	b9 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b9 {
		goto Y
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ca
	if ca != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	cb = *(*int32)(unsafe.Add(a, uint32(am)+4))
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(cb)+87)))
	if fd&16 != 0 {
		goto a7
	}
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cc
	fe = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[5])))
	ce = *(*int32)(unsafe.Add(a, uint32(cb)+72))
	if ce == cc {
		goto a8
	}
	ff = m.T0[ce].(func(*base.Module, int32, int32) int32)(m, am, cd)
	a = m.M
	o = ff
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = o
	a8 = 0
	cf = 449
	if o != 0 {
		goto ba
	}
	h = cf
	i = a8
	j = d
	k = 0
	goto a
aF:
	bV = m.Env.PyErr_Occurred(m)
	a = m.M
	if bV == 0 {
		goto Z
	}
	e8 = m.G13
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	fa = m.Env.PyErr_GivenExceptionMatches(m, bV, e9)
	a = m.M
	if fa != 0 {
		goto bb
	}
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bW
	a7 = bW
	goto U
Z:
	a6 = Fn3193(m, a5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a6
	if a6 != 0 {
		q = a6
		goto aH
	}
	a7 = 0
	goto U
bb:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Z
aI:
	an = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bX {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bX + 1
bc:
	bY = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bY {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bY + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ao
	bZ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bZ {
		goto aa
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b0
	if b0 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aa:
	Y = ao
	F = an
	b1 = b + 96
	b2 = 2
	goto aJ
b:
	h = P
	i = 0
	j = d
	k = Q
	goto a
a7:
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cu
	cv = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[3])))
	bb = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[6])))
	fu = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, ft, bb, fu)
	a = m.M
	if Z == cu {
		goto be
	}
	cw = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cw {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = cw + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Z
	r = Z
bg:
	fy = *(*int32)(unsafe.Add(a, uint32(r)+4))
	fz = m.G27
	if fy == fz {
		goto bh
	}
	H = 0
	aa = r
	cD = b + 96 | 4
	cE = -2147483647
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d
	cF = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fA
	x = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[8])))
	if x == 0 {
		goto e
	}
	cG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cG {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = cG + 1
bj:
	cH = m.Env.PyObject_Vectorcall(m, aa, cD, cE, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cH
	if H == 0 {
		goto x
	}
	cI = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cI {
		goto x
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cJ
	if cJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	cK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cK {
		goto ab
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cL
	if cL != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ab:
	cM = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cM {
		goto ac
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cN
	if cN != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ac:
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cO
	if cH == cO {
		goto e
	}
	fB = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(b)+140))
	cP = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[9])))
	z = m.Env.X_PyType_Lookup(m, cP, cQ)
	a = m.M
	if z == 0 {
		goto bk
	}
	fC = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(fC)+136))
	if cR != 0 {
		goto bl
	}
	cS = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cS {
		e = z
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = cS + 1
	e = z
ad:
	fF = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[10])))
	A = m.Env.X_PyType_Lookup(m, cU, cV)
	a = m.M
	if A == 0 {
		goto bm
	}
	cW = *(*int32)(unsafe.Add(a, uint32(A)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+136))
	if cX != 0 {
		goto bn
	}
	cY = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cY {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = cY + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = A
	cZ = cW
	B = A
bp:
	fH = m.G27
	if cZ == fH {
		goto bq
	}
	I = 0
	ab = B
	c4 = -2147483648
	c5 = b + 100
br:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = I
	c = Fn3185(m, ab, c5, c4, be)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c
	if I == be {
		goto y
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < c6 {
		goto y
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = c7
	if c7 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
y:
	c8 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < c8 {
		goto ae
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = c9
	if c9 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ae:
	da = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = da
	if c == da {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	db = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < db {
		goto af
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dc
	if dc != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
af:
	ac = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fI = *(*int32)(unsafe.Add(a, uint32(ac)+92))
	bf = fI
bs:
	C = *(*int32)(unsafe.Add(a, uint32(bf)))
	if C == 0 {
		goto bt
	}
	fJ = m.G5
	if C != fJ {
		goto bu
	}
bt:
	dd = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	if dd != 0 {
		bf = dd
		goto bs
	}
	bg = 0
	au = bg
	f = bg
	g = bg
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c
	dg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dg {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dg + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = am
	fL = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	av = m.Env.PyObject_VectorcallMethod(m, fM, b+96, int32(-2147483646), int32(0))
	a = m.M
	dh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dh {
		goto ag
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = di
	if di != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ag:
	dj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dj
	if av == dj {
		goto bx
	}
	dk = *(*int32)(unsafe.Add(a, uint32(ac)+92))
	aw = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = au
	dl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dl
	if aw == dl {
		goto A
	}
	dm = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dm {
		goto A
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dn
	if dn != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
A:
	if f == 0 {
		goto B
	}
	do = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < do {
		goto B
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dp
	if dp != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	if g == 0 {
		goto C
	}
	dq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dq {
		goto C
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dr
	if dr != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
C:
	fN = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[12])))
	fO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(fO)+64))
	if dt != 0 {
		goto by
	}
	fP = m.Env.PyObject_Call(m, e, ds, int32(0))
	a = m.M
	O = fP
ah:
	d4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < d4 {
		goto ai
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = d5
	if d5 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ai:
	if O != 0 {
		goto bz
	}
	h = 450
	i = c
	j = d
	k = 0
	goto a
a8:
	fg = m.Env.PyObject_GetAttr(m, am, cd)
	a = m.M
	o = fg
	goto a9
ba:
	fh = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[13])))
	fi = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(fi)+72))
	if ch == 0 {
		goto bA
	}
	fj = m.T0[ch].(func(*base.Module, int32, int32) int32)(m, o, cg)
	a = m.M
	p = fj
bB:
	if p != 0 {
		goto bC
	}
	h = cf
	i = a8
	j = d
	k = 0
	goto a
bA:
	fk = m.Env.PyObject_GetAttr(m, o, cg)
	a = m.M
	p = fk
	goto bB
bC:
	ci = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ci {
		goto aj
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cj
	if cj != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aj:
	fl = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[14])))
	fm = m.G5
	if a9 == fm {
		goto bD
	}
	ck = *(*int32)(unsafe.Add(a, uint32(p)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(ck)+84))
	fo = m.G26
	if ck == fo {
		goto ak
	}
	if fn&268435456 == 0 {
		goto ak
	}
bD:
	fp = m.Env.PyNumber_Remainder(m, a9, p)
	a = m.M
	w = fp
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = w
	cl = 448
	if w == 0 {
		h = cl
		i = a8
		j = d
		k = p
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cm {
		goto al
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cn
	if cn != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
al:
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = w
	fr = m.G10
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	G = Fn3185(m, fs, b+100, -2147483647, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = G
	co = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < co {
		goto am
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cp
	if cp != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
am:
	cq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cq
	if G == cq {
		P = cl
		Q = ap
		goto b
	}
	ba = 0
	Fn3219(m, G, ba, ba)
	a = m.M
	cr = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cr {
		goto an
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cs
	if cs != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
an:
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ct
	ae = 448
	R = ba
	S = d
	s = ct
	goto h
ak:
	fq = m.Env.PyUnicode_Format(m, a9, p)
	a = m.M
	w = fq
	goto bE
e:
	P = 450
	Q = 0
	goto b
be:
	cx = m.Env.PyErr_Occurred(m)
	a = m.M
	if cx == 0 {
		goto ao
	}
	fv = m.G13
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	fx = m.Env.PyErr_GivenExceptionMatches(m, cx, fw)
	a = m.M
	if fx != 0 {
		goto bF
	}
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cy
	P = 450
	Q = cy
	goto b
ao:
	bc = Fn3193(m, bb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bc
	if bc == 0 {
		goto e
	}
	r = bc
	goto bg
bF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ao
bh:
	aq = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(r)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cz {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = cz + 1
bG:
	cA = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cA {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = cA + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ar
	cB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cB {
		goto ap
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cC
	if cC != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ap:
	H = aq
	aa = ar
	cD = b + 96
	cE = 2
	goto bi
bl:
	cT = m.T0[cR].(func(*base.Module, int32, int32, int32) int32)(m, z, y, cP)
	a = m.M
	if cT == 0 {
		goto e
	}
	e = cT
	goto ad
bk:
	fD = m.G4
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	m.Env.PyErr_SetObject(m, fE, cQ)
	a = m.M
	goto e
z:
	bk = 0
	bl = 450
	d8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < d8 {
		P = bl
		Q = bk
		goto b
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = d9
	if d9 != 0 {
		P = bl
		Q = bk
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	P = bl
	Q = bk
	goto b
bm:
	ga = m.G4
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	m.Env.PyErr_SetObject(m, gb, cV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	goto z
bn:
	as = m.T0[cX].(func(*base.Module, int32, int32, int32) int32)(m, A, y, cU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = as
	if as == 0 {
		goto z
	}
	fG = *(*int32)(unsafe.Add(a, uint32(as)+4))
	cZ = fG
	B = as
	goto bp
bq:
	at = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(B)+12))
	c0 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < c0 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = c0 + 1
bI:
	c1 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < c1 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = c1 + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = at
	c2 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < c2 {
		goto aq
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = c3
	if c3 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aq:
	I = bd
	ab = at
	c4 = 1
	c5 = b + 96
	goto br
bu:
	de = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < de {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = de + 1
bK:
	bh = *(*int32)(unsafe.Add(a, uint32(C)+4))
	df = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < df {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = df + 1
bL:
	fK = m.Env.PyException_GetTraceback(m, C)
	a = m.M
	au = C
	f = bh
	g = fK
	goto bv
by:
	f4 = m.G1
	f5 = m.Env.Py_EnterRecursiveCall(m, f4+12537)
	a = m.M
	if f5 != 0 {
		goto ar
	}
	d3 = m.T0[dt].(func(*base.Module, int32, int32, int32) int32)(m, e, ds, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if d3 != 0 {
		O = d3
		goto ah
	}
	f6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f6 != 0 {
		goto ar
	}
	f7 = m.G1
	f8 = m.G16
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	m.Env.PyErr_SetString(m, f9, f7+50997)
	a = m.M
ar:
	O = 0
	goto ah
bx:
	du = m.G1
	Fn3186(m, du+6152, 451, du+2222)
	a = m.M
	Fn3294(m, ac, b+136, b+140, b+132)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = J
	K = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = K
	L = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = L
	N = m.Env.PyTuple_FromArray(m, b+96, int32(3))
	a = m.M
	if N == 0 {
		goto D
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(fQ)+64))
	if dv != 0 {
		goto bM
	}
	fR = m.Env.PyObject_Call(m, e, N, int32(0))
	a = m.M
	n = fR
as:
	dx = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dx {
		goto at
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dy
	if dy != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
at:
	dz = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dz {
		goto au
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dA
	if dA != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
au:
	if n == 0 {
		goto D
	}
	fY = m.G22
	if n == fY {
		goto av
	}
	fZ = m.G21
	if n == fZ {
		goto av
	}
	f0 = m.G5
	if n != f0 {
		goto bN
	}
av:
	f1 = m.G22
	bi = base.B2i32(n == f1)
bO:
	dB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dB {
		goto aw
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dC
	if dC != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aw:
	if bi < 0 {
		goto D
	}
	if bi != 0 {
		goto bP
	}
	f3 = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn3209(m, f3, J, K, L)
	a = m.M
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bj
D:
	dD = *(*int32)(unsafe.Add(a, uint32(ac)+92))
	ax = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = au
	if ax == 0 {
		goto E
	}
	dE = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dE {
		goto E
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dF
	if dF != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
E:
	if f == 0 {
		goto F
	}
	dG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dG {
		goto F
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dH
	if dH != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	ad = 0
	ay = 450
	if g == ad {
		h = ay
		i = c
		j = d
		k = ad
		goto a
	}
	dI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dI {
		h = ay
		i = c
		j = d
		k = ad
		goto a
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dJ
	if dJ != 0 {
		h = ay
		i = c
		j = d
		k = ad
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = ay
	i = c
	j = d
	k = ad
	goto a
bP:
	if J == 0 {
		goto G
	}
	dK = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dK {
		goto G
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dL
	if dL != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
G:
	dM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dM
	if K == dM {
		goto H
	}
	dN = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dN {
		goto H
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dO
	if dO != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
H:
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dP
	if L == dP {
		goto I
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dQ {
		goto I
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dR
	if dR != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
I:
	dS = *(*int32)(unsafe.Add(a, uint32(ac)+92))
	az = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = au
	dT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dT
	if az == dT {
		goto J
	}
	dU = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dU {
		goto J
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dV
	if dV != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
J:
	if f == 0 {
		goto K
	}
	dW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dW {
		goto K
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dX
	if dX != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
K:
	if g == 0 {
		goto L
	}
	dY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dY {
		goto L
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dZ
	if dZ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
L:
	d0 = m.G5
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < d1 {
		t = c
		u = d
		v = d0
		goto d
	}
	d2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d2))) = d1 + 1
	t = c
	u = d
	v = d2
	goto d
bM:
	fS = m.G1
	fT = m.Env.Py_EnterRecursiveCall(m, fS+12537)
	a = m.M
	if fT != 0 {
		goto ax
	}
	dw = m.T0[dv].(func(*base.Module, int32, int32, int32) int32)(m, e, N, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dw != 0 {
		n = dw
		goto as
	}
	fU = m.Env.PyErr_Occurred(m)
	a = m.M
	if fU != 0 {
		goto ax
	}
	fV = m.G1
	fW = m.G16
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	m.Env.PyErr_SetString(m, fX, fV+50997)
	a = m.M
ax:
	n = 0
	goto as
bN:
	f2 = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	bi = f2
	goto bO
bz:
	d6 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < d6 {
		t = c
		u = d
		v = av
		goto d
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = d7
	if d7 != 0 {
		t = c
		u = d
		v = av
		goto d
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	t = c
	u = d
	v = av
	goto d
}
func Fn5613(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bO, e1, b, e2, bj, bk, bP, e3, e4, S, aI, e5, e6, e7, aJ, bQ int32
	var u, bR, bS, e8, bl, e9, at, bT, aK, fa, fb, fc, bU, bV, bW, fd int32
	var fe, ff, bX, bm, bY, A, fg, fh, aL, bn, bZ, b0, b1, b2, aj, au int32
	var b3, b4, b5, o, b6, b7, b8, b9, bo, bp, ak, ca, cb, e, al, bq int32
	var l, av, cc, fi, fj, cd, ce, aM, aN, fk, cf, aw, j, br, cg, aO int32
	var f, g, h, i, fl, fm, ch, am, fn, bs, ci, bt, cj, ck, bu, fo int32
	var bv, aP, bw, cl, fp, fq, fr, cm, cn, B, co, cp, cq, fs, cr, v int32
	var w, ft, bx, cs, fu, ax, by, ct, fv, bz, cu, cv, fw, an, cw, cx int32
	var fx, fy, fz, cy, cz, fA, fB, fC, ay, az, cA, cB, cC, cD, cE, cF int32
	var cG, cH, cI, cJ, cK, cL, cM, aQ, cN, cO, c, cP, cQ, cR, fD, bA int32
	var fE, aA, cS, cT, fF, fG, fH, cU, bB, aB, bC, cV, cW, cX, cY, fI int32
	var cZ, fJ, c0, fK, fL, T, fM, aR, c1, c2, c3, c4, bD, c5, fN, k int32
	var c6, c7, c8, c9, fO, bE, fP, aC, da, db, fQ, fR, fS, dc, x, fT int32
	var fU, aS, bF, dd, de, df, dg, dh, aD, di, dj, bG, d, aT, dk, dl int32
	var dm, dn, do, dp, dq, dr, bH, fV, ds, dt, du, dv, dw, dx, dy, fW int32
	var fX, fY, fZ, p, dz, dA, dB, f0, f1, f2, dC, f3, f4, U, dD, dE int32
	var f5, dF, dG, f6, f7, dH, f8, bI, f9, aE, dI, dJ, ga, gb, gc, dK int32
	var V, dL, dM, dN, W, q, C, gd, ge, n, gf, dO, gg, gh, gi, dP int32
	var gj, gk, dQ, gl, dR, dS, dT, X, dU, dV, gm, gn, bJ, bK, dW, dX int32
	var gp, aU, aV, aF, bL, bM, dY, aW, dZ, gq, gr, ao, d0, d1, d2, d3 int32
	var aX, y, z, gs, r, d4, d5, ap, d6, d7, d8, d9, gt, gu, s, ea int32
	var eb, ec, gv, gw, gx, gy, ed, ee, ef, eg, gz, eh, ei, gA, aY, aq int32
	var aZ, ej, ek, aG, el, em, en, eo, ep, eq, Y, Z, aa, er, es, et int32
	var eu, a0, a1, ev, ew, ex, ey, ez, D, E, F, G, H, I, J, ab int32
	var a2, a3, a4, a5, a6, a7, ar, eA, eB, eC, eD, t, ac, K, L, N int32
	var O, P, Q, R, a8, eE, eF, eG, eH, a9, eI, eJ, eK, bN, ba, bb int32
	var bc, bd, be, bf, bg, bh, eL, eM, ad, as, ae, af, ag, ah, ai, eN int32
	var eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, bi, eZ, e0, aH int32
	var gB int64
	_, _, _ = e7, fc, gi
	bO = 0
	e1 = m.G0
	b = e1 - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bO
	e2 = m.G1
	gB = *(*int64)(unsafe.Add(a, uint32(e2)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gB
	if l3 == bO {
		goto L
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bj < 0 {
		goto e
	}
	if bj == 0 {
		goto L
	}
	switch l2 {
	case 0:
		goto M
	case 1:
		goto aH
	default:
	}
aI:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	aK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aK + 73115
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aK + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aK + 122704
	fa = m.G10
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = m.Env.PyErr_Format(m, fb, aK+122245, b+16)
	a = m.M
e:
	bY = m.G1
	Fn5488(m, bY+73070, 351, bY+3493)
	a = m.M
	aH = 0
f:
	m.G0 = b + 112
	return aH
g:
	if ai == 0 {
		goto l
	}
	eN = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < eN {
		goto l
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = eO
	if eO != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
l:
	if ah == 0 {
		goto m
	}
	eP = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eP {
		goto m
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = eQ
	if eQ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
m:
	if ag == 0 {
		goto n
	}
	eR = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < eR {
		goto n
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = eS
	if eS != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
n:
	if af == 0 {
		goto o
	}
	eT = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eT {
		goto o
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = eU
	if eU != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
o:
	if ae == 0 {
		goto p
	}
	eV = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < eV {
		goto p
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = eW
	if eW != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
p:
	eX = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < eX {
		goto N
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = eY
	if eY != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
N:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bi == 0 {
		aH = ad
		goto f
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < eZ {
		aH = ad
		goto f
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = e0
	if e0 != 0 {
		aH = ad
		goto f
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
	aH = ad
	goto f
O:
	eL = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < eL {
		ad = ba
		as = bb
		ae = bc
		af = bd
		ag = be
		ah = bf
		ai = bg
		goto g
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = eM
	if eM != 0 {
		ad = ba
		as = bb
		ae = bc
		af = bd
		ag = be
		ah = bf
		ai = bg
		goto g
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	ad = ba
	as = bb
	ae = bc
	af = bd
	ag = be
	ah = bf
	ai = bg
	goto g
b:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if a8 == 0 {
		goto q
	}
	eE = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < eE {
		goto q
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = eF
	if eF != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
q:
	if t == 0 {
		goto r
	}
	eG = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eG {
		goto r
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eH
	if eH != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
r:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if a9 == 0 {
		goto s
	}
	eI = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < eI {
		goto s
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = eJ
	if eJ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
s:
	eK = m.G1
	Fn5488(m, eK+73070, ac, eK+3493)
	a = m.M
	bN = 0
	if R == bN {
		ad = bN
		as = K
		ae = L
		af = N
		ag = O
		ah = P
		ai = Q
		goto g
	}
	ba = bN
	bb = K
	bc = L
	bd = N
	be = O
	bf = P
	bg = Q
	bh = R
	goto O
aJ:
	ca = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ca {
		goto P
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cb
	if cb != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
P:
	e = m.Env.PyDict_New(m)
	a = m.M
	if e != 0 {
		goto aK
	}
	al = 0
	t = bo
	ac = 372
	K = o
	L = al
	N = al
	O = al
	P = al
	Q = al
	R = al
	goto b
t:
	ak = 0
	t = bp
	ac = 370
	K = u
	L = ak
	N = ak
	O = ak
	P = ak
	Q = ak
	R = ak
	goto b
Q:
	fg = *(*int32)(unsafe.Add(a, uint32(A)+4))
	fh = m.G27
	if fg == fh {
		goto aL
	}
	aj = 0
	au = A
	b3 = b + 84
	b4 = -2147483647
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aj
	b5 = 0
	o = Fn5481(m, au, b3, b4, b5)
	a = m.M
	if aj == b5 {
		goto u
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < b6 {
		goto u
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = b7
	if b7 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
u:
	b8 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < b8 {
		goto R
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = b9
	if b9 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
R:
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bo
	if o != 0 {
		goto aJ
	}
	bp = bo
	goto t
aN:
	bW = m.Env.PyErr_Occurred(m)
	a = m.M
	if bW == 0 {
		goto S
	}
	fd = m.G13
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = m.Env.PyErr_GivenExceptionMatches(m, bW, fe)
	a = m.M
	if ff != 0 {
		goto aO
	}
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bX
	bp = bX
	goto t
aP:
	if S == 0 {
		goto e
	}
	bU = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bU {
		goto e
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bV
	if bV != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto e
v:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	bR = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bR {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bR + 1
aQ:
	bS = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[16])))
	bl = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[17])))
	e9 = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	at = m.Env.X_PyDict_GetItem_KnownHash(m, e8, bl, e9)
	a = m.M
	if at == 0 {
		goto aN
	}
	bT = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bT {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bT + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = at
	A = at
	goto Q
L:
	if l2 != 1 {
		goto aI
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bQ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bQ {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bQ + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aJ
	u = aJ
	goto v
M:
	e3 = m.G1
	e4 = Fn5583(m, l3, l1+l2<<2, b+80, b+76, l2, bj, e3+73115)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if e4 < 0 {
		goto aP
	}
	if l2 != 0 {
		u = S
		goto v
	}
	if S != 0 {
		u = S
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	aI = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aI + 73115
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aI + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aI + 122704
	e5 = m.G10
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = m.Env.PyErr_Format(m, e6, aI+122245, b+48)
	a = m.M
	goto e
aH:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)))
	bP = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < bP {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = bP + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bk
	goto M
S:
	bm = Fn5491(m, bl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bm
	if bm != 0 {
		A = bm
		goto Q
	}
	bp = 0
	goto t
aO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto S
aL:
	aL = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(A)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < bZ {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = bZ + 1
aU:
	b0 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < b0 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = b0 + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aL
	b1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b1 {
		goto T
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b2
	if b2 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
T:
	aj = bn
	au = aL
	b3 = b + 80
	b4 = 2
	goto aM
aK:
	bq = 0
	l = m.Env.PyList_New(m, bq)
	a = m.M
	if l == 0 {
		av = 0
		t = bq
		ac = 373
		K = o
		L = av
		N = av
		O = av
		P = av
		Q = av
		R = e
		goto b
	}
	cc = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fi = m.G28
	if cc == fi {
		goto aW
	}
	fj = m.G29
	if cc != fj {
		goto aX
	}
aW:
	cd = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cd {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = cd + 1
aY:
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ce
	j = o
	br = ce
aZ:
	cg = b + 84
	aO = 0
	f = aO
	g = aO
	h = aO
	i = aO
a:
	if br != 0 {
		goto a0
	}
	fl = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fm = m.G28
	ch = *(*int32)(unsafe.Add(a, uint32(j)+8))
	am = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if fl != fm {
		goto a1
	}
	if ch <= am {
		goto h
	}
	fn = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(fn+am<<2)))
	ci = *(*int32)(unsafe.Add(a, uint32(bs)))
	if ci < 1073741824 {
		ck = ci
		bu = bs
		goto U
	}
	bv = am
	aP = bs
V:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bv + 1
	c = aP
a2:
	if i == 0 {
		goto w
	}
	cP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cP {
		goto w
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cQ
	if cQ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	cR = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[16])))
	bA = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[18])))
	fE = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, fD, bA, fE)
	a = m.M
	if aA == 0 {
		goto a3
	}
	cS = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cS {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = cS + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aA
	aB = aA
a5:
	bC = 0
	cV = m.Env.PyObject_IsInstance(m, c, aB)
	a = m.M
	if cV != -1 {
		goto a6
	}
	D = bC
	E = 377
	F = f
	G = g
	H = h
	I = c
	J = j
c:
	ab = D
	a2 = 0
	a3 = E
	a4 = F
	a5 = G
	a6 = H
	a7 = I
	ar = J
x:
	eA = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eA {
		goto W
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = eB
	if eB != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
W:
	if ab == 0 {
		goto y
	}
	eC = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eC {
		goto y
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eD
	if eD != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
y:
	t = a2
	ac = a3
	K = o
	L = a4
	N = a5
	O = a6
	P = a7
	Q = l
	R = e
	goto b
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = -1
	aM = m.Env.PyObject_GetIter(m, o)
	a = m.M
	if aM == 0 {
		aN = 0
		t = bq
		ac = 375
		K = o
		L = aN
		N = aN
		O = aN
		P = aN
		Q = l
		R = e
		goto b
	}
	fk = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(fk)+112))
	if cf != 0 {
		j = aM
		br = cf
		goto aZ
	}
	aw = 0
	D = aw
	E = 375
	F = aw
	G = aw
	H = aw
	I = aw
	J = aM
	goto c
X:
	D = bC
	E = 378
	F = f
	G = g
	H = h
	I = c
	J = j
	goto c
Y:
	D = ey
	E = ez
	F = f
	G = k
	H = h
	I = c
	J = j
	goto c
Z:
	ey = bC
	ez = 380
	goto Y
aa:
	D = ev
	E = ew
	F = d
	G = k
	H = ex
	I = c
	J = j
	goto c
i:
	ev = a0
	ew = a1
	ex = h
	goto aa
ab:
	a0 = 0
	a1 = 383
	goto i
ac:
	ab = er
	a2 = es
	a3 = et
	a4 = d
	a5 = k
	a6 = eu
	a7 = c
	ar = j
	goto x
d:
	er = Y
	es = Z
	et = aa
	eu = h
	goto ac
a7:
	ab = q
	a2 = ao
	a3 = W
	a4 = d
	a5 = k
	a6 = h
	a7 = c
	ar = j
	goto x
h:
	cm = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cm {
		goto ad
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cn
	if cn != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ad:
	B = m.Env.PyDict_New(m)
	a = m.M
	if B != 0 {
		goto a8
	}
	t = 0
	ac = 392
	K = o
	L = f
	N = g
	O = h
	P = i
	Q = l
	R = e
	goto b
a0:
	bw = m.T0[br].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bw
	if bw != 0 {
		c = bw
		goto a2
	}
	cl = m.Env.PyErr_Occurred(m)
	a = m.M
	if cl == 0 {
		goto h
	}
	fp = m.G18
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = Fn5483(m, cl, fq)
	a = m.M
	if fr != 0 {
		goto a9
	}
	D = 0
	E = 375
	F = f
	G = g
	H = h
	I = i
	J = j
	goto c
U:
	*(*int32)(unsafe.Add(a, uint32(bu))) = ck + 1
	fo = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bv = fo
	aP = bu
	goto V
a1:
	if ch <= am {
		goto h
	}
	bt = *(*int32)(unsafe.Add(a, uint32(j+16+am<<2)))
	cj = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < cj {
		bv = am
		aP = bt
		goto V
	}
	ck = cj
	bu = bt
	goto U
a9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
a8:
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = co
	cp = m.Env.PyDict_Size(m, e)
	a = m.M
	cq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cq {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cq + 1
ba:
	fs = m.Env.PyDict_Size(m, e)
	a = m.M
	if cp != fs {
		cy = 0
		cz = co
		goto bb
	}
	cr = 0
	v = cr
	w = cr
bc:
	ft = m.Env.PyDict_Next(m, e, b+100, b+80, b+108)
	a = m.M
	if ft == 0 {
		goto bd
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b)+80))
	cs = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < cs {
		ax = bx
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = cs + 1
	fu = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ax = fu
be:
	by = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ct = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ct {
		bz = by
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = ct + 1
	fv = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bz = fv
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bz
	if v == 0 {
		an = bz
		goto bg
	}
	cu = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cu {
		goto ae
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cv
	if cv != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ae:
	fw = *(*int32)(unsafe.Add(a, uint32(b)+104))
	an = fw
bg:
	if w == 0 {
		goto z
	}
	cw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cw {
		goto z
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cx
	if cx != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	fx = m.G5
	if an == fx {
		goto bh
	}
	fy = m.Env.PyDict_SetItem(m, B, ax, an)
	a = m.M
	if fy != 0 {
		ay = ax
		az = an
		goto bi
	}
bh:
	fz = m.Env.PyDict_Size(m, e)
	a = m.M
	if cp == fz {
		v = ax
		w = an
		goto bc
	}
	cy = ax
	cz = an
bb:
	fA = m.G1
	fB = m.G6
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	m.Env.PyErr_SetString(m, fC, fA+48271)
	a = m.M
	ay = cy
	az = cz
bi:
	if ay == 0 {
		goto A
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cA {
		goto A
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = cB
	if cB != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
A:
	cC = 0
	if az == cC {
		goto B
	}
	cD = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cD {
		goto B
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = cE
	if cE != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
B:
	ab = cC
	a2 = e
	a3 = 392
	a4 = f
	a5 = g
	a6 = h
	a7 = i
	ar = B
	goto x
bd:
	cF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cF {
		goto af
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cG
	if cG != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
af:
	if v == 0 {
		goto C
	}
	cH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cH {
		goto C
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cI
	if cI != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
C:
	if w == 0 {
		goto D
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cJ {
		goto D
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cK
	if cK != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
D:
	cL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cL {
		goto ag
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cM
	if cM != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ag:
	aQ = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aQ == 0 {
		t = 0
		ac = 393
		K = o
		L = f
		N = g
		O = h
		P = i
		Q = l
		R = B
		goto b
	}
	cN = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cN {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = cN + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(aQ)+16)) = B
	cO = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cO {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = cO + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(aQ)+20)) = l
	ba = aQ
	bb = o
	bc = f
	bd = g
	be = h
	bf = i
	bg = l
	bh = B
	goto O
a3:
	cT = m.Env.PyErr_Occurred(m)
	a = m.M
	if cT == 0 {
		goto ah
	}
	fF = m.G13
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	fH = m.Env.PyErr_GivenExceptionMatches(m, cT, fG)
	a = m.M
	if fH != 0 {
		goto bl
	}
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cU
	D = cU
	E = 377
	F = f
	G = g
	H = h
	I = c
	J = j
	goto c
ah:
	bB = Fn5491(m, bA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bB
	if bB != 0 {
		aB = bB
		goto a5
	}
	D = 0
	E = 377
	F = f
	G = g
	H = h
	I = c
	J = j
	goto c
bl:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ah
a6:
	cW = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cW {
		goto ai
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = cX
	if cX != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ai:
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cY
	if cV == cY {
		goto bm
	}
	fI = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[19])))
	fJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(fJ)+72))
	if c0 == 0 {
		goto bn
	}
	fK = m.T0[c0].(func(*base.Module, int32, int32) int32)(m, c, cZ)
	a = m.M
	T = fK
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = T
	if T == 0 {
		goto X
	}
	fM = m.G1
	aR = Fn5492(m, fM+948748, e, T)
	a = m.M
	if aR == 0 {
		goto X
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < c1 {
		goto aj
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = c2
	if c2 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	c3 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < c3 {
		i = c
		goto a
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = c4
	if c4 != 0 {
		i = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	i = c
	goto a
bm:
	bD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < c5 {
		k = bD
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = c5 + 1
	fN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k = fN
bp:
	if g == 0 {
		goto E
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c6 {
		goto E
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c7
	if c7 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
E:
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c8
	c9 = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[16])))
	bE = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[20])))
	fP = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, fO, bE, fP)
	a = m.M
	if aC == c8 {
		goto bq
	}
	da = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < da {
		x = aC
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = da + 1
	x = aC
ak:
	fT = *(*int32)(unsafe.Add(a, uint32(x)+4))
	fU = m.G27
	if fT == fU {
		goto br
	}
	dh = 0
	aD = x
	di = -2147483648
	dj = cg
bs:
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dh
	d = Fn5481(m, aD, dj, di, bG)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aT == bG {
		goto F
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dk {
		goto F
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = dl
	if dl != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	dm = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dm {
		goto al
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dn
	if dn != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
al:
	do = 380
	if d != 0 {
		goto bt
	}
	ey = 0
	ez = do
	goto Y
bn:
	fL = m.Env.PyObject_GetAttr(m, c, cZ)
	a = m.M
	T = fL
	goto bo
bq:
	db = m.Env.PyErr_Occurred(m)
	a = m.M
	if db == 0 {
		goto bu
	}
	fQ = m.G13
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fS = m.Env.PyErr_GivenExceptionMatches(m, db, fR)
	a = m.M
	if fS == 0 {
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bu:
	dc = Fn5491(m, bE)
	a = m.M
	if dc == 0 {
		goto Z
	}
	x = dc
	goto ak
br:
	aS = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aS
	bF = *(*int32)(unsafe.Add(a, uint32(x)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dd {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = dd + 1
bv:
	de = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < de {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = de + 1
bw:
	df = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < df {
		goto am
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dg
	if dg != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
am:
	dh = aS
	aD = bF
	di = 1
	dj = b + 80
	goto bs
bt:
	dp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dp {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dp + 1
bx:
	if f == 0 {
		goto G
	}
	dq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dq {
		goto G
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dr
	if dr != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
G:
	bH = 0
	fV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ds = m.Env.PySequence_Contains(m, d, fV)
	a = m.M
	if !(bH <= ds) {
		Y = d
		Z = bH
		aa = do
		goto d
	}
	dt = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dt {
		goto an
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = du
	if du != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
an:
	if ds != 1 {
		goto by
	}
	dv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+52))
	dx = *(*int32)(unsafe.Add(a, uint32(dv)+56))
	if dx == 0 {
		goto ao
	}
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+4))
	if dy == 0 {
		goto ao
	}
	fW = m.T0[dy].(func(*base.Module, int32, int32) int32)(m, d, k)
	a = m.M
	p = fW
ap:
	dz = 0
	if p != 0 {
		goto bz
	}
	a0 = dz
	a1 = 381
	goto i
by:
	f6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)+84))
	if -1 < f7 {
		goto aq
	}
	dH = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[16])))
	bI = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[18])))
	f9 = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	aE = m.Env.X_PyDict_GetItem_KnownHash(m, f8, bI, f9)
	a = m.M
	if aE == 0 {
		goto bA
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dI {
		V = aE
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = dI + 1
	V = aE
ar:
	dL = m.Env.PyObject_IsSubclass(m, c, V)
	a = m.M
	if dL != -1 {
		goto bB
	}
	Y = V
	Z = bH
	aa = 383
	goto d
ao:
	if dw == 0 {
		goto bC
	}
	fX = *(*int32)(unsafe.Add(a, uint32(dw)+12))
	if fX != 0 {
		fY = Fn5495(m, d, k)
		a = m.M
		p = fY
		goto ap
	}
bC:
	fZ = Fn5496(m, d, k)
	a = m.M
	p = fZ
	goto ap
bz:
	if h == 0 {
		goto H
	}
	dA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dA {
		goto H
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dB
	if dB != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
H:
	f0 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(f0)+87)))
	if f1&16 == 0 {
		goto as
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(f2)+72))
	if dC == 0 {
		goto as
	}
	f3 = m.T0[dC].(func(*base.Module, int32, int32) int32)(m, c, p)
	a = m.M
	U = f3
bD:
	dD = 382
	if U != 0 {
		goto bE
	}
	ev = dz
	ew = dD
	ex = p
	goto aa
as:
	f4 = m.Env.PyObject_GetAttr(m, c, p)
	a = m.M
	U = f4
	goto bD
bE:
	dE = 0
	f5 = m.Env.PyDict_SetItem(m, e, p, U)
	a = m.M
	if !(dE <= f5) {
		er = U
		es = dE
		et = dD
		eu = p
		goto ac
	}
	dF = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dF {
		f = d
		g = k
		h = p
		i = c
		goto a
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dG
	if dG != 0 {
		f = d
		g = k
		h = p
		i = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	f = d
	g = k
	h = p
	i = c
	goto a
j:
	goto a7
at:
	f = d
	g = k
	i = c
	goto a
au:
	d2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < d2 {
		goto av
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = d3
	if d3 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
av:
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aX
	y = aX
	z = aX
aw:
	gs = Fn5599(m, ao, d0, b+96, b+92, b+104, d1)
	a = m.M
	switch gs + 1 {
	case 0:
		goto bF
	case 1:
		goto bG
	default:
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if y == 0 {
		goto I
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < d4 {
		goto I
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = d5
	if d5 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
I:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if z == 0 {
		goto J
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < d6 {
		goto J
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = d7
	if d7 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
J:
	d8 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < d8 {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = d8 + 1
bH:
	d9 = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gt
	gu = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = r
	s = m.Env.PyObject_VectorcallMethod(m, gu, b+80, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = s
	ea = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ea {
		goto ax
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eb
	if eb != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ax:
	ec = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ec
	if s == ec {
		aq = r
		aZ = ap
		goto K
	}
	gv = m.G22
	if s == gv {
		goto ay
	}
	gw = m.G21
	if s == gw {
		goto ay
	}
	gx = m.G5
	if s != gx {
		goto bI
	}
ay:
	gy = m.G22
	ee = base.B2i32(s == gy)
bJ:
	ef = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ef {
		goto az
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eg
	if eg != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if ee != 0 {
		y = r
		z = ap
		goto aw
	}
	gz = m.Env.PyDict_SetItem(m, q, r, ap)
	a = m.M
	if gz == 0 {
		y = r
		z = ap
		goto aw
	}
	aq = r
	aZ = ap
K:
	ej = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ej {
		goto aA
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ek
	if ek != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aA:
	aG = aZ
bK:
	if aG == 0 {
		goto j
	}
	el = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < el {
		goto j
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = em
	if em != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	goto j
aB:
	ao = X
	d0 = 0
	d1 = 0
	goto au
aq:
	dY = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if dY <= aW {
		goto aC
	}
	if aW <= dY>>1 {
		goto aC
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dZ {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dZ + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aW + 1
	gq = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(gq+aW<<2))) = c
	goto at
bA:
	dJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dJ == 0 {
		goto bM
	}
	ga = m.G13
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	gc = m.Env.PyErr_GivenExceptionMatches(m, dJ, gb)
	a = m.M
	if gc == 0 {
		goto ab
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bM:
	dK = Fn5491(m, bI)
	a = m.M
	if dK == 0 {
		goto ab
	}
	V = dK
	goto ar
bB:
	dM = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dM {
		goto aD
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dN
	if dN != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aD:
	if dL == 0 {
		goto aq
	}
	W = 386
	q = m.Env.PyDict_New(m)
	a = m.M
	if q == 0 {
		a0 = 0
		a1 = W
		goto i
	}
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	gd = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[23])))
	n = Fn5481(m, ge, cg, -2147483647, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = n
	if n == C {
		Y = q
		Z = C
		aa = W
		goto d
	}
	gf = m.G5
	if n == gf {
		dO = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = dO + 19817
		gg = m.G4
		gh = *(*int32)(unsafe.Add(a, uint32(gg)))
		gi = m.Env.PyErr_Format(m, gh, dO+122409, b)
		a = m.M
		Y = q
		Z = C
		aa = W
		goto d
	}
	dP = *(*int32)(unsafe.Add(a, uint32(n)+4))
	gj = m.G9
	gk = m.G1
	if dP == gj {
		goto bN
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[24])))
	gl = m.G33
	if dP != gl {
		goto bO
	}
bN:
	dR = m.Env.PyDict_Size(m, n)
	a = m.M
	dS = *(*int32)(unsafe.Add(a, uint32(n)))
	if dS <= 1073741823 {
		goto bP
	}
	aF = n
	bL = dR
	bM = 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aF
	if aF == 0 {
		Y = q
		Z = C
		aa = W
		goto d
	}
	ao = aF
	d0 = bL
	d1 = bM
	goto au
bO:
	if dQ == 0 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = n
	X = m.Env.PyObject_VectorcallMethod(m, dQ, b+80, int32(-2147483647), int32(0))
	a = m.M
	if X != 0 {
		goto bR
	}
	dU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dU
	Y = q
	Z = dU
	aa = W
	goto d
bP:
	dT = 1
	*(*int32)(unsafe.Add(a, uint32(n))) = dS + dT
	aF = n
	bL = dR
	bM = dT
	goto aE
k:
	aF = aU
	bL = aV
	bM = 0
	goto aE
bQ:
	gp = m.Env.PyObject_GetIter(m, n)
	a = m.M
	aU = gp
	aV = 0
	goto k
bR:
	dV = *(*int32)(unsafe.Add(a, uint32(X)+4))
	gm = m.G29
	if dV == gm {
		goto aB
	}
	gn = m.G28
	if dV == gn {
		goto aB
	}
	bJ = m.Env.PyObject_GetIter(m, X)
	a = m.M
	bK = 0
	dW = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dW {
		aU = bJ
		aV = bK
		goto k
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dX
	if dX != 0 {
		aU = bJ
		aV = bK
		goto k
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	aU = bJ
	aV = bK
	goto k
aC:
	gr = m.Env.PyList_Append(m, l, c)
	a = m.M
	if gr != -1 {
		f = d
		g = k
		i = c
		goto a
	}
	a0 = 0
	a1 = 388
	goto i
bS:
	en = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < en {
		goto aF
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eo
	if eo != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aF:
	ep = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ep {
		f = d
		g = k
		i = c
		goto a
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = eq
	if eq != 0 {
		f = d
		g = k
		i = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	goto at
bF:
	if y == 0 {
		aG = z
		goto bK
	}
	aq = y
	aZ = z
	goto K
bG:
	eh = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < eh {
		goto aG
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ei
	if ei != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aG:
	Fn5468(m, y)
	a = m.M
	Fn5468(m, z)
	a = m.M
	gA = m.G1
	aY = Fn5492(m, gA+948748, e, q)
	a = m.M
	if aY != 0 {
		goto bS
	}
	Y = q
	Z = 0
	aa = W
	goto d
bI:
	ed = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if ed < 0 {
		aq = r
		aZ = ap
		goto K
	}
	ee = ed
	goto bJ
}
func Fn5957(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fM, b, bh, fN, bi, bj, b4, bk, b5, bl, b6, bm, b7, bn, fO, fP int32
	var b8, fQ, b9, fR, ca, av, fS, bo, fT, bp, fU, aO, cb, bq, br, cc int32
	var bs, cd, bt, ce, fV, cf, fW, cg, aw, fX, ch, ci, fY, fZ, f0, V int32
	var cj, f1, f2, g, f3, bu, f4, ax, ck, cl, f5, f6, f7, cm, D, f8 int32
	var f9, bv, bw, cn, co, cp, cq, ay, W, cr, cs, ct, i, cu, cv, cw int32
	var cx, bx, cy, ga, by, gb, az, cz, cA, gc, gd, ge, cB, E, gf, gg int32
	var bz, bA, cC, cD, cE, cF, cG, Q, X, cH, gh, R, cI, d, cJ, cK int32
	var cL, cM, cN, cO, cP, cQ, cR, cS, gi, gj, cT, cU, aP, cV, gk, bB int32
	var aQ, cW, gl, bC, aR, cX, gm, cY, bD, cZ, c0, aA, gn, gp, gq, gr int32
	var bE, c1, c2, c3, gs, gt, gu, aS, c4, aT, c5, aU, c6, bF, c7, c8 int32
	var c9, da, db, bG, aB, aC, aD, aE, dc, dd, j, de, df, gv, gw, aF int32
	var Y, bH, gx, dg, S, gy, Z, gz, aG, gA, gB, dh, di, dj, dk, dl int32
	var dm, dn, e, f, c, h, gC, do, gD, dp, gE, gF, dq, dr, gG, ds int32
	var gH, dt, gI, gJ, du, bI, gK, dv, gL, dw, gM, gN, y, dx, dy, gO int32
	var gP, bJ, aV, dz, bK, dA, dB, dC, dD, dE, gQ, dF, gR, dG, gS, gT int32
	var z, dH, dI, gU, gV, bL, aW, dJ, bM, dK, dL, dM, dN, dO, dP, gW int32
	var gX, dQ, dR, dS, aX, gY, dT, dU, l, bN, aY, dV, n, w, A, gZ int32
	var g0, dW, g1, bO, dX, bP, dY, dZ, bQ, bR, d0, d1, g2, g3, g4, d2 int32
	var d3, d4, d5, d6, d7, C, aa, d8, d9, g5, ea, g6, eb, g7, g8, B int32
	var aZ, ec, g9, ha, hb, k, ed, bS, ee, ef, eg, eh, ei, hc, hd, ej int32
	var he, ek, hf, hg, T, el, em, hh, bT, hi, aH, en, eo, hj, hk, hl int32
	var ep, ab, eq, er, es, et, hm, eu, hn, ev, ho, hp, U, ew, hq, ex int32
	var ey, ez, bU, bV, bW, a0, a1, a2, a3, eA, eB, hr, hs, ht, hu, hv int32
	var bX, bY, aI, eC, eD, eE, eF, eG, eH, eI, eJ, eK, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, al, eL, eM, bZ, b0, b1, b2, aJ, eN, eO, a4 int32
	var eP, eQ, eR, eS, aK, a5, a6, a7, eT, eU, eV, eW, x, eX, eY, eZ int32
	var e0, e1, e2, e3, e4, e5, e6, e7, aL, F, G, H, I, J, K, L int32
	var N, O, P, e8, e9, fa, fb, fc, fd, aM, fe, am, o, p, q, r int32
	var s, t, u, v, ff, an, ao, ap, aq, ar, as, at, au, fg, fh, fi int32
	var fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, a8, fu, fv, a9, fw int32
	var fx, ba, fy, fz, bb, fA, fB, b3, bc, hw, hx, hy, bd, fC, fD, be int32
	var fE, fF, bf, fG, fH, bg, fI, fJ, fK, aN int32
	var fL, hz, hA int64
	_, _, _, _, _, _ = fX, f0, gr, gu, hv, hy
	fM = m.G0
	b = fM - 160
	m.G0 = b
	fL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fL
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fL
	bh = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = fN
	hz = *(*int64)(unsafe.Add(a, uint32(bh)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(bh)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = hA
	if l3 == 0 {
		goto K
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bi < 0 {
		goto k
	}
	if bi == 0 {
		goto K
	}
	switch l2 {
	case 0:
		goto L
	case 1:
		goto M
	case 2:
		goto N
	case 3:
		goto O
	case 4:
		goto ax
	default:
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	aw = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aw + 25765
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aw + 27185
	fX = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto az
	}
	ch = aw + 6388
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ch
	if l2 < 3 {
		goto aB
	}
	ci = 4
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ci
	fY = m.G10
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	f0 = m.Env.PyErr_Format(m, fZ, aw+122245, b)
	a = m.M
d:
	be = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if be == 0 {
		goto l
	}
	fE = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fE {
		goto l
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = fF
	if fF != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
l:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bf == 0 {
		goto m
	}
	fG = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fG {
		goto m
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = fH
	if fH != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
m:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bg == 0 {
		goto n
	}
	fI = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fI {
		goto n
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fJ
	if fJ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
n:
	fK = m.G1
	Fn5788(m, fK+25726, 528, fK+2753)
	a = m.M
	aN = 0
e:
	m.G0 = b + 160
	return aN
k:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bd == 0 {
		goto d
	}
	fC = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fC {
		goto d
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fD
	if fD != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	goto d
o:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 3
	bc = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bc + 25765
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bc + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bc + 27185
	hw = m.G10
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	hy = m.Env.PyErr_Format(m, hx, bc+122245, b+80)
	a = m.M
	goto k
b:
	cj = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	g = *(*int32)(unsafe.Add(a, uint32(b)+112))
	f3 = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[28])))
	bu = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[29])))
	f4 = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, f3, bu, f4)
	a = m.M
	if ax == 0 {
		goto aD
	}
	ck = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ck {
		D = ax
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = ck + 1
	D = ax
P:
	f8 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	f9 = m.G27
	if f8 == f9 {
		goto aE
	}
	ay = D
	W = 0
	cr = b + 132
	cs = -2147483647
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = W
	ct = 0
	i = Fn5779(m, ay, cr, cs, ct)
	a = m.M
	if W == ct {
		goto p
	}
	cu = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cu {
		goto p
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cv
	if cv != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
p:
	cw = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cw {
		goto Q
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = cx
	if cx != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
Q:
	bx = 0
	if i == bx {
		fe = bx
		goto R
	}
	cy = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[28])))
	by = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[30])))
	gb = *(*int32)(unsafe.Add(a, uint32(by)+12))
	az = m.Env.X_PyDict_GetItem_KnownHash(m, ga, by, gb)
	a = m.M
	if az == 0 {
		goto aG
	}
	cz = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cz {
		E = az
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = cz + 1
	E = az
S:
	gf = *(*int32)(unsafe.Add(a, uint32(E)+4))
	gg = m.G27
	if gf == gg {
		goto aH
	}
	cG = b + 128 | 4
	Q = 0
	X = E
	cH = -2147483645
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = f1
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = f2
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Q
	gh = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[31])))
	if R != 0 {
		goto aJ
	}
	cQ = Q
	cR = X
aK:
	b0 = cQ
	b1 = cR
	b2 = 0
aL:
	aJ = 0
	if b1 == aJ {
		aK = b0
		a5 = aJ
		a6 = b2
		a7 = aJ
		goto aM
	}
	eN = b0
	eO = aJ
	a4 = b1
	eP = b2
	eQ = aJ
aN:
	eR = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < eR {
		goto T
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = eS
	if eS != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
T:
	aK = eN
	a5 = eO
	a6 = eP
	a7 = eQ
aM:
	eT = 0
	if aK == eT {
		goto U
	}
	eU = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eU {
		goto U
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eV
	eW = 543
	x = 0
	if eV != 0 {
		F = x
		G = x
		H = a5
		I = x
		J = eW
		K = a6
		L = x
		N = x
		O = x
		P = a7
		goto f
	}
	eX = aK
	eY = x
	eZ = x
	e0 = a5
	e1 = x
	e2 = eW
	e3 = a6
	e4 = x
	e5 = x
	e6 = x
	e7 = a7
aO:
	m.Env.X_Py_Dealloc(m, eX)
	a = m.M
	F = eY
	G = eZ
	H = e0
	I = e1
	J = e2
	K = e3
	L = e4
	N = e5
	O = e6
	P = e7
f:
	if K == 0 {
		goto q
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < e8 {
		goto q
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = e9
	if e9 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
q:
	if P == 0 {
		goto r
	}
	fa = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fa {
		goto r
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fb
	if fb != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
r:
	if H == 0 {
		o = F
		p = G
		q = I
		r = i
		s = J
		t = L
		u = N
		v = O
		goto a
	}
	fc = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fc {
		o = F
		p = G
		q = I
		r = i
		s = J
		t = L
		u = N
		v = O
		goto a
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fd
	if fd != 0 {
		o = F
		p = G
		q = I
		r = i
		s = J
		t = L
		u = N
		v = O
		goto a
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	o = F
	p = G
	q = I
	r = i
	s = J
	t = L
	u = N
	v = O
a:
	ff = m.G1
	Fn5788(m, ff+25726, s, ff+2753)
	a = m.M
	an = 0
	ao = o
	ap = p
	aq = q
	ar = r
	as = t
	at = u
	au = v
V:
	if ar == 0 {
		goto s
	}
	fg = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fg {
		goto s
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = fh
	if fh != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
s:
	if aq == 0 {
		goto t
	}
	fi = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < fi {
		goto t
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = fj
	if fj != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
t:
	if as == 0 {
		goto u
	}
	fk = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fk {
		goto u
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fl
	if fl != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
u:
	if at == 0 {
		goto v
	}
	fm = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fm {
		goto v
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fn
	if fn != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
v:
	if au == 0 {
		goto w
	}
	fo = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fo {
		goto w
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fp
	if fp != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
w:
	if ap == 0 {
		goto x
	}
	fq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fq {
		goto x
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fr
	if fr != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
x:
	if ao == 0 {
		goto y
	}
	fs = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fs {
		goto y
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ft
	if ft != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
y:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if a8 == 0 {
		goto z
	}
	fu = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fu {
		goto z
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = fv
	if fv != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
z:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if a9 == 0 {
		goto A
	}
	fw = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fw {
		goto A
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = fx
	if fx != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
A:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ba == 0 {
		goto B
	}
	fy = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fy {
		goto B
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = fz
	if fz != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
B:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bb == 0 {
		aN = an
		goto e
	}
	fA = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fA {
		aN = an
		goto e
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fB
	if fB != 0 {
		aN = an
		goto e
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
	aN = an
	goto e
K:
	switch l2 + -3 {
	case 0:
		bq = 0
		goto W
	case 1:
		goto aP
	default:
		goto ay
	}
L:
	bn = 0
	fO = m.G1
	fP = Fn5889(m, l3, l1+l2<<2, b+128, bn, b+112, l2, bi, fO+25765, bn)
	a = m.M
	if fP < bn {
		goto k
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if b8 != 0 {
		av = b8
		goto aQ
	}
	fQ = m.G5
	b9 = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if 1073741823 < b9 {
		goto aR
	}
	fR = m.G5
	*(*int32)(unsafe.Add(a, uint32(fR))) = b9 + 1
aR:
	ca = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ca
	av = ca
aQ:
	if 2 < uint32(l2) {
		V = av
		goto b
	}
	fS = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if fS != 0 {
		goto aS
	}
	b3 = l2
	goto o
M:
	bm = *(*int32)(unsafe.Add(a, uint32(l1)))
	b7 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < b7 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = b7 + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bm
	goto L
N:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < b6 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = b6 + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bl
	goto M
O:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < b5 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = b5 + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bk
	goto N
ax:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < b4 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = b4 + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bj
	goto O
aS:
	bo = l2 + 1
	if bo == 3 {
		V = av
		goto b
	}
	fT = *(*int32)(unsafe.Add(a, uint32(b+112+bo<<2)))
	if fT == 0 {
		b3 = bo
		goto o
	}
	bp = l2 + 2
	if bp == 3 {
		V = av
		goto b
	}
	fU = *(*int32)(unsafe.Add(a, uint32(b+112+bp<<2)))
	if fU == 0 {
		b3 = bp
		goto o
	}
	V = av
	goto b
W:
	br = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < cc {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = cc + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < cd {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = cd + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(l1)))
	ce = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < ce {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = ce + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bt
	if bq != 0 {
		V = bq
		goto b
	}
	fV = m.G5
	cf = *(*int32)(unsafe.Add(a, uint32(fV)))
	if 1073741823 < cf {
		goto a0
	}
	fW = m.G5
	*(*int32)(unsafe.Add(a, uint32(fW))) = cf + 1
a0:
	cg = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cg
	V = cg
	goto b
aP:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cb {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = cb + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aO
	bq = aO
	goto W
az:
	ch = aw + 6849
	goto aA
aB:
	ci = 3
	goto aC
R:
	am = 0
	o = fe
	p = am
	q = am
	r = am
	s = 542
	t = am
	u = am
	v = am
	goto a
X:
	fe = 0
	goto R
aD:
	cl = m.Env.PyErr_Occurred(m)
	a = m.M
	if cl == 0 {
		goto a2
	}
	f5 = m.G13
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	f7 = m.Env.PyErr_GivenExceptionMatches(m, cl, f6)
	a = m.M
	if f7 == 0 {
		goto X
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a2:
	cm = Fn5791(m, bu)
	a = m.M
	if cm == 0 {
		goto X
	}
	D = cm
	goto P
aE:
	bv = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(D)+12))
	cn = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < cn {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = cn + 1
a3:
	co = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < co {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = co + 1
a4:
	cp = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cp {
		goto Y
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cq
	if cq != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
Y:
	ay = bv
	W = bw
	cr = b + 128
	cs = 2
	goto aF
Z:
	aM = 0
	o = bx
	p = aM
	q = aM
	r = i
	s = 543
	t = aM
	u = aM
	v = aM
	goto a
aG:
	cA = m.Env.PyErr_Occurred(m)
	a = m.M
	if cA == 0 {
		goto a5
	}
	gc = m.G13
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	ge = m.Env.PyErr_GivenExceptionMatches(m, cA, gd)
	a = m.M
	if ge == 0 {
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a5:
	cB = Fn5791(m, by)
	a = m.M
	if cB == 0 {
		goto Z
	}
	E = cB
	goto S
aH:
	bz = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(E)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < cC {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = cC + 1
a6:
	cD = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < cD {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = cD + 1
a7:
	cE = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cE {
		goto aa
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cF
	if cF != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aa:
	cG = b + 128
	Q = bA
	X = bz
	cH = 4
	goto aI
U:
	aL = 0
	F = aL
	G = aL
	H = a5
	I = eT
	J = 543
	K = a6
	L = aL
	N = aL
	O = aL
	P = a7
	goto f
a8:
	cS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gi = m.G29
	if cS == gi {
		goto a9
	}
	gj = m.G28
	if cS != gj {
		goto ba
	}
	cT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cT != 4 {
		aA = cT
		goto ab
	}
	cU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < cV {
		bB = cU
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = cV + 1
	gk = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bB = gk
bb:
	aQ = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < cW {
		bC = bB
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cW + 1
	gl = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bC = gl
bc:
	aR = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < cX {
		cY = bC
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = cX + 1
	gm = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cY = gm
bd:
	bD = *(*int32)(unsafe.Add(a, uint32(cY)+12))
	cZ = *(*int32)(unsafe.Add(a, uint32(bD)))
	if cZ <= 1073741823 {
		c8 = cZ
		c9 = aP
		da = aQ
		db = aR
		bG = bD
		goto ac
	}
	aB = aP
	aC = aQ
	aD = aR
	aE = bD
ad:
	dc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dc {
		e = aB
		f = aC
		c = aD
		h = aE
		goto g
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dd
	if dd == 0 {
		dj = d
		dk = aB
		dl = aC
		dm = aD
		dn = aE
		goto ae
	}
	e = aB
	f = aC
	c = aD
	h = aE
g:
	gC = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[32])))
	gD = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(gD)+76))
	if dp == 0 {
		goto be
	}
	gE = m.T0[dp].(func(*base.Module, int32, int32, int32) int32)(m, g, do, e)
	a = m.M
	dq = gE
bf:
	dr = 0
	if dr <= dq {
		goto bg
	}
	o = dr
	p = 0
	q = e
	r = i
	s = 547
	t = f
	u = c
	v = h
	goto a
aJ:
	cI = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cI {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = cI + 1
bh:
	d = m.Env.PyObject_Vectorcall(m, X, cG, cH, R)
	a = m.M
	if Q == 0 {
		goto C
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cJ {
		goto C
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cK
	if cK != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
C:
	cL = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cL {
		goto af
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cM
	if cM != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
af:
	cN = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cN {
		goto ag
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cO
	if cO != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ag:
	if d != 0 {
		goto a8
	}
	cP = 0
	cQ = cP
	cR = cP
	goto aK
h:
	eL = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < eL {
		F = ad
		G = ae
		H = 0
		I = af
		J = ag
		K = ah
		L = ai
		N = aj
		O = ak
		P = al
		goto f
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = eM
	bZ = 0
	if eM == bZ {
		eX = ac
		eY = ad
		eZ = ae
		e0 = bZ
		e1 = af
		e2 = ag
		e3 = ah
		e4 = ai
		e5 = aj
		e6 = ak
		e7 = al
		goto aO
	}
	F = ad
	G = ae
	H = bZ
	I = af
	J = ag
	K = ah
	L = ai
	N = aj
	O = ak
	P = al
	goto f
ah:
	eK = 0
	ac = eC
	ad = eK
	ae = eK
	af = eD
	ag = eE
	ah = eF
	ai = eG
	aj = eH
	ak = eI
	al = eJ
	goto h
D:
	aI = 0
	eC = d
	eD = aI
	eE = bX
	eF = bY
	eG = aI
	eH = aI
	eI = aI
	eJ = aI
	goto ah
i:
	eA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eA {
		goto ai
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eB
	if eB != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ai:
	hr = Fn5909(m)
	a = m.M
	if hr != 0 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a1
	hs = m.G1
	ht = m.G17
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	hv = m.Env.PyErr_Format(m, hu, hs+52540, b+64)
	a = m.M
bi:
	b0 = a0
	b1 = Y
	b2 = a3
	goto aL
ae:
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
	e = dk
	f = dl
	c = dm
	h = dn
	goto g
bj:
	de = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < de {
		goto aj
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = df
	if df != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aj:
	gv = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(gw)+112))
	Y = m.T0[aF].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if Y != 0 {
		goto bk
	}
	bH = 0
	a0 = bH
	a1 = gv + 27185
	a2 = bH
	a3 = bH
	goto i
ak:
	bX = 543
	bY = 0
	goto D
ba:
	j = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if j != 0 {
		goto bj
	}
	goto ak
ac:
	*(*int32)(unsafe.Add(a, uint32(bG))) = c8 + 1
	aB = c9
	aC = da
	aD = db
	aE = bG
	goto ad
bl:
	aS = *(*int32)(unsafe.Add(a, uint32(d)+16))
	c4 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < c4 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = c4 + 1
bm:
	aT = *(*int32)(unsafe.Add(a, uint32(d)+20))
	c5 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < c5 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = c5 + 1
bn:
	aU = *(*int32)(unsafe.Add(a, uint32(d)+24))
	c6 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < c6 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = c6 + 1
bo:
	bF = *(*int32)(unsafe.Add(a, uint32(d)+28))
	c7 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741824 <= c7 {
		aB = aS
		aC = aT
		aD = aU
		aE = bF
		goto ad
	}
	c8 = c7
	c9 = aS
	da = aT
	db = aU
	bG = bF
	goto ac
ab:
	if aA < 5 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 4
	gn = m.G1
	gp = m.G17
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	gr = m.Env.PyErr_Format(m, gq, gn+122329, b+32)
	a = m.M
	goto ak
a9:
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if c0 == 4 {
		goto bl
	}
	aA = c0
	goto ab
bp:
	bE = 0
	c1 = 543
	if aA < bE {
		bX = c1
		bY = bE
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aA
	c2 = m.G1
	if aA == 1 {
		goto bq
	}
	c3 = 27185
br:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c2 + c3
	gs = m.G17
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	gu = m.Env.PyErr_Format(m, gt, c2+52540, b+48)
	a = m.M
	bX = c1
	bY = bE
	goto D
bq:
	c3 = 122704
	goto br
bk:
	gx = m.G1
	dg = 0
	S = m.T0[aF].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if S == 0 {
		a0 = dg
		a1 = gx + 122704
		a2 = 1
		a3 = 0
		goto i
	}
	gy = m.G1
	Z = m.T0[aF].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if Z == 0 {
		a0 = dg
		a1 = gy + 27185
		a2 = 2
		a3 = S
		goto i
	}
	gz = m.G1
	aG = m.T0[aF].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if aG == 0 {
		a0 = Z
		a1 = gz + 27185
		a2 = 3
		a3 = S
		goto i
	}
	gA = m.T0[aF].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	gB = Fn5899(m, gA, 4)
	a = m.M
	if !(0 <= gB) {
		eN = Z
		eO = j
		a4 = Y
		eP = S
		eQ = aG
		goto aN
	}
	dh = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dh {
		e = Y
		f = S
		c = Z
		h = aG
		goto g
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = di
	if di != 0 {
		e = Y
		f = S
		c = Z
		h = aG
		goto g
	}
	dj = j
	dk = Y
	dl = S
	dm = Z
	dn = aG
	goto ae
be:
	gF = m.Env.PyObject_SetAttr(m, g, do, e)
	a = m.M
	dq = gF
	goto bf
bg:
	gG = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[33])))
	gH = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(gH)+76))
	if dt == 0 {
		goto bs
	}
	gI = m.T0[dt].(func(*base.Module, int32, int32, int32) int32)(m, g, ds, f)
	a = m.M
	du = gI
bt:
	bI = 0
	if bI <= du {
		goto bu
	}
	o = bI
	p = 0
	q = e
	r = i
	s = 548
	t = f
	u = c
	v = h
	goto a
bs:
	gJ = m.Env.PyObject_SetAttr(m, g, ds, f)
	a = m.M
	du = gJ
	goto bt
bu:
	gK = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[34])))
	gL = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(gL)+72))
	if dw == 0 {
		goto bv
	}
	gM = m.T0[dw].(func(*base.Module, int32, int32) int32)(m, g, dv)
	a = m.M
	y = gM
bw:
	dx = 549
	if y != 0 {
		goto bx
	}
	o = bI
	p = 0
	q = e
	r = i
	s = dx
	t = f
	u = c
	v = h
	goto a
bv:
	gN = m.Env.PyObject_GetAttr(m, g, dv)
	a = m.M
	y = gN
	goto bw
bx:
	dy = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dy {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = dy + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c
	gO = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = y
	bJ = 0
	aV = m.Env.PyObject_VectorcallMethod(m, gP, b+128, int32(-2147483646), bJ)
	a = m.M
	dz = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dz {
		goto E
	}
	bK = dz + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bK
	if bK != 0 {
		dB = bK
		goto bz
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	dA = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dA {
		goto E
	}
	dB = dA
bz:
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dC
	if dC != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
E:
	if aV == 0 {
		o = bJ
		p = 0
		q = e
		r = i
		s = dx
		t = f
		u = c
		v = h
		goto a
	}
	dD = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < dD {
		goto al
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = dE
	if dE != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
al:
	gQ = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[36])))
	gR = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(gR)+72))
	if dG == 0 {
		goto bA
	}
	gS = m.T0[dG].(func(*base.Module, int32, int32) int32)(m, g, dF)
	a = m.M
	z = gS
bB:
	dH = 550
	if z != 0 {
		goto bC
	}
	o = bJ
	p = 0
	q = e
	r = i
	s = dH
	t = f
	u = c
	v = h
	goto a
bA:
	gT = m.Env.PyObject_GetAttr(m, g, dF)
	a = m.M
	z = gT
	goto bB
bC:
	dI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dI {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = dI + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = h
	gU = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = z
	bL = 0
	aW = m.Env.PyObject_VectorcallMethod(m, gV, b+128, int32(-2147483646), bL)
	a = m.M
	dJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dJ {
		goto F
	}
	bM = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bM
	if bM != 0 {
		dL = bM
		goto bE
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	dK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dK {
		goto F
	}
	dL = dK
bE:
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dM
	if dM != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
F:
	if aW == 0 {
		o = bL
		p = 0
		q = e
		r = i
		s = dH
		t = f
		u = c
		v = h
		goto a
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < dN {
		goto am
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = dO
	if dO != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
am:
	dP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gW = m.G28
	if dP == gW {
		goto bF
	}
	gX = m.G29
	if dP != gX {
		goto bG
	}
bF:
	dQ = 0
	dR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dR {
		l = c
		bN = dQ
		aY = dQ
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dR + 1
	dS = 0
	l = c
	bN = dS
	aY = dS
an:
	dV = 0
	n = dV
	w = dV
	A = bN
c:
	if aY != 0 {
		goto bH
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	g0 = m.G28
	dW = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if gZ != g0 {
		goto bI
	}
	if dW <= A {
		goto j
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(g1+A<<2)))
	dX = *(*int32)(unsafe.Add(a, uint32(bO)))
	if dX < 1073741824 {
		dZ = dX
		bQ = bO
		goto ao
	}
	bR = bO
ap:
	C = bR
	aa = A + 1
bJ:
	if w == 0 {
		goto G
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < d8 {
		goto G
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = d9
	if d9 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
G:
	g5 = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[36])))
	g6 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(g6)+72))
	if eb == 0 {
		goto bK
	}
	g7 = m.T0[eb].(func(*base.Module, int32, int32) int32)(m, g, ea)
	a = m.M
	B = g7
bL:
	aZ = 0
	if B == aZ {
		goto aq
	}
	ec = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ec {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ec + 1
bM:
	g9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = g9
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = C
	ha = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = B
	k = m.Env.PyObject_VectorcallMethod(m, hb, b+128, int32(-2147483645), int32(0))
	a = m.M
	ed = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ed {
		goto H
	}
	bS = ed + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bS
	if bS != 0 {
		ef = bS
		goto bN
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	ee = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ee {
		goto H
	}
	ef = ee
bN:
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eg
	if eg != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
H:
	if k == 0 {
		goto aq
	}
	if n == 0 {
		goto I
	}
	eh = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eh {
		goto I
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ei
	if ei != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
I:
	hc = m.G5
	if k == hc {
		n = k
		w = C
		A = aa
		goto c
	}
	hd = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[38])))
	he = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(he)+72))
	if ek == 0 {
		goto bO
	}
	hf = m.T0[ek].(func(*base.Module, int32, int32) int32)(m, k, ej)
	a = m.M
	T = hf
bP:
	el = 557
	if T == 0 {
		ez = el
		goto ar
	}
	em = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[28])))
	bT = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[39])))
	hi = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	aH = m.Env.X_PyDict_GetItem_KnownHash(m, hh, bT, hi)
	a = m.M
	if aH == 0 {
		goto bQ
	}
	en = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < en {
		ab = aH
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = en + 1
	ab = aH
as:
	eq = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eq {
		goto at
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = er
	if er != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
at:
	es = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < es {
		goto au
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = et
	if et != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
au:
	if T == ab {
		n = k
		w = C
		A = aa
		goto c
	}
	hm = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[38])))
	hn = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(hn)+72))
	if ev == 0 {
		goto bR
	}
	ho = m.T0[ev].(func(*base.Module, int32, int32) int32)(m, k, eu)
	a = m.M
	U = ho
bS:
	ew = 558
	if U == 0 {
		ez = ew
		goto ar
	}
	hq = m.Env.PyObject_SetAttr(m, g, C, U)
	a = m.M
	if hq == -1 {
		bU = ew
		bV = U
		bW = aZ
		goto J
	}
	ex = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ex {
		n = k
		w = C
		A = aa
		goto c
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ey
	if ey != 0 {
		n = k
		w = C
		A = aa
		goto c
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	n = k
	w = C
	A = aa
	goto c
bG:
	aX = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if aX == 0 {
		o = bL
		p = 0
		q = e
		r = i
		s = 552
		t = f
		u = c
		v = h
		goto a
	}
	gY = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(gY)+112))
	if dT != 0 {
		l = aX
		bN = -1
		aY = dT
		goto an
	}
	dU = 0
	eC = aX
	eD = e
	eE = 552
	eF = dU
	eG = f
	eH = c
	eI = h
	eJ = dU
	goto ah
aq:
	ac = l
	ad = n
	ae = C
	af = e
	ag = 556
	ah = 0
	ai = f
	aj = c
	ak = h
	al = aZ
	goto h
J:
	ac = l
	ad = k
	ae = C
	af = e
	ag = bU
	ah = bV
	ai = f
	aj = c
	ak = h
	al = bW
	goto h
ar:
	bU = ez
	bV = 0
	bW = aZ
	goto J
bT:
	bU = el
	bV = 0
	bW = T
	goto J
j:
	d3 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < d3 {
		goto av
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = d4
	if d4 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
av:
	d5 = m.G5
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < d6 {
		an = d5
		ao = n
		ap = w
		aq = e
		ar = i
		as = f
		at = c
		au = h
		goto V
	}
	d7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d7))) = d6 + 1
	an = d7
	ao = n
	ap = w
	aq = e
	ar = i
	as = f
	at = c
	au = h
	goto V
bH:
	d0 = m.T0[aY].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if d0 != 0 {
		C = d0
		aa = A
		goto bJ
	}
	d1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d1 == 0 {
		goto j
	}
	g2 = m.G18
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	g4 = Fn5810(m, d1, g3)
	a = m.M
	if g4 != 0 {
		goto bU
	}
	d2 = 0
	ac = l
	ad = n
	ae = w
	af = e
	ag = 552
	ah = d2
	ai = f
	aj = c
	ak = h
	al = d2
	goto h
ao:
	*(*int32)(unsafe.Add(a, uint32(bQ))) = dZ + 1
	bR = bQ
	goto ap
bI:
	if dW <= A {
		goto j
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l+16+A<<2)))
	dY = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < dY {
		bR = bP
		goto ap
	}
	dZ = dY
	bQ = bP
	goto ao
bU:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
bK:
	g8 = m.Env.PyObject_GetAttr(m, g, ea)
	a = m.M
	B = g8
	goto bL
bO:
	hg = m.Env.PyObject_GetAttr(m, k, ej)
	a = m.M
	T = hg
	goto bP
aw:
	goto bT
bQ:
	eo = m.Env.PyErr_Occurred(m)
	a = m.M
	if eo == 0 {
		goto bV
	}
	hj = m.G13
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	hl = m.Env.PyErr_GivenExceptionMatches(m, eo, hk)
	a = m.M
	if hl == 0 {
		goto aw
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bV:
	ep = Fn5791(m, bT)
	a = m.M
	if ep == 0 {
		goto aw
	}
	ab = ep
	goto as
bR:
	hp = m.Env.PyObject_GetAttr(m, k, eu)
	a = m.M
	U = hp
	goto bS
}
func Fn6880(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e1, b, bL, e2, aA, bM, aV, bN, aW, bO, e3, e4, aX, bP, aY, bQ int32
	var aB, e5, e6, e7, e8, e9, bR, aZ, a0, bS, fa, bT, bU, a1, S, T int32
	var fb, fc, fd, fe, bV, a2, i, bW, bX, ad, ff, a3, F, fg, bY, a4 int32
	var bZ, a5, b0, fh, a6, z, A, b1, fi, a7, fj, ae, b2, b3, fk, fl int32
	var fm, a8, a9, b4, C, fn, fo, aC, ba, b5, b6, b7, b8, b9, af, U int32
	var ca, h, cb, cc, cd, ce, ag, d, cf, fp, fq, cg, ch, ah, ci, fr int32
	var cj, bb, ck, cl, ai, fs, ft, fu, fv, bc, cm, cn, fw, fx, fy, aj int32
	var co, bd, cp, be, cq, cr, ak, al, cs, q, ct, cu, bf, fz, bg, V int32
	var am, cv, cw, cx, bh, fA, cy, cz, fB, fC, fD, cA, fE, fF, cB, cC int32
	var cD, cE, cF, cG, cH, cI, cJ, c, f, an, cK, fG, fH, cL, cM, bi int32
	var cN, fI, cO, bj, cP, cQ, ao, fJ, fK, fL, fM, bk, cR, cS, fN, fO int32
	var fP, bl, cT, bm, cU, cV, bn, bo, cW, cX, fQ, r, ap, cY, cZ, bp int32
	var fR, bq, aD, br, c0, c1, c2, c3, fS, c4, c5, fT, fU, fV, c6, fW int32
	var fX, c7, c8, w, e, c9, fY, fZ, da, db, bs, dc, f0, dd, bt, de int32
	var df, aq, f1, f2, f3, f4, bu, dg, dh, f5, f6, f7, aE, di, bv, dj int32
	var ar, dk, dl, s, dm, dn, f8, bw, D, do, dp, f9, ga, dq, dr, ds int32
	var dt, o, du, dv, x, bx, dw, dx, aF, dy, gb, gc, B, dz, G, dA int32
	var gd, ge, gf, gg, gh, aG, by, dB, dC, dD, dE, bz, as, dF, dG, gi int32
	var gj, W, dH, dI, dJ, dK, dL, bA, dM, dN, dO, dP, aH, dQ, dR, dS int32
	var dT, dU, dV, dW, dX, dY, dZ, gk, d0, d1, gl, gm, gn, bB, X, Y int32
	var Z, at, aa, d2, d3, au, d4, d5, t, u, v, d6, j, g, k, l int32
	var n, aI, d7, d8, d9, ea, eb, bC, bD, ab, bE, aJ, ec, ed, H, aK int32
	var ee, ef, eg, eh, gp, I, E, gq, ei, gr, gs, gt, gu, gv, bF, ej int32
	var ek, bG, gw, el, bH, em, gx, gy, bI, en, bJ, gz, eo, gA, gB, gC int32
	var gD, gE, gF, gG, gH, gI, gJ, gK, aL, J, av, gL, gM, aw, ep, eq int32
	var er, gN, gO, ax, es, et, ac, eu, ev, p, y, ew, aM, ex, ey, ez int32
	var eA, eB, eC, aN, eD, eE, aO, eF, eG, aP, eH, eI, eJ, eK, eL, bK int32
	var K, L, N, O, eM, eN, P, Q, R, eO, eP, eQ, eR, aQ, eS, eT int32
	var aR, eU, eV, ay, aS, gP, gQ, gR, aT, eW, eX, aU, eY, eZ, e0, az int32
	var gS int64
	_, _, _, _, _, _, _, _, _, _, _ = e7, fv, fy, fD, fM, fP, fV, f4, f7, gn, gR
	e1 = m.G0
	b = e1 - 240
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = 0
	bL = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = e2
	gS = *(*int64)(unsafe.Add(a, uint32(bL)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = gS
	if l3 == 0 {
		goto I
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aA < 0 {
		goto f
	}
	if aA == 0 {
		goto I
	}
	bM = l1 + l2<<2
	switch l2 {
	case 0:
		goto au
	case 1:
		goto J
	case 2:
		goto av
	default:
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(b+160))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 2
	aB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aB + 36708
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aB + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aB + 27185
	e5 = m.G10
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = m.Env.PyErr_Format(m, e6, aB+122245, b+144)
	a = m.M
g:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if aU == 0 {
		goto n
	}
	eY = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eY {
		goto n
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eZ
	if eZ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
n:
	e0 = m.G1
	Fn6726(m, e0+36677, 388, e0+1482)
	a = m.M
	az = 0
h:
	m.G0 = b + 240
	return az
f:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if aT == 0 {
		goto g
	}
	eW = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eW {
		goto g
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eX
	if eX != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(b+192))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 2
	aS = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aS + 36708
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aS + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aS + 27185
	gP = m.G10
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	gR = m.Env.PyErr_Format(m, gQ, aS+122245, b+176)
	a = m.M
	goto f
ax:
	ay = S + 2
	goto d
ay:
	ay = S + 3
	goto d
i:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	i = *(*int32)(unsafe.Add(a, uint32(b)+208))
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bW
	bX = b + 220
	ad = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ff = *(*int32)(unsafe.Add(a, uint32(ad)+92))
	a3 = ff
az:
	F = *(*int32)(unsafe.Add(a, uint32(a3)))
	if F == 0 {
		goto aA
	}
	fg = m.G5
	if F != fg {
		goto aB
	}
aA:
	bY = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	if bY != 0 {
		a3 = bY
		goto az
	}
	a4 = 0
	a6 = a4
	z = a4
	A = a4
aC:
	b1 = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[42])))
	a7 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[43])))
	fj = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, fi, a7, fj)
	a = m.M
	if ae == 0 {
		goto aD
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < b2 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = b2 + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ae
	C = ae
aF:
	fn = *(*int32)(unsafe.Add(a, uint32(C)+4))
	fo = m.G27
	if fn == fo {
		goto aG
	}
	b9 = -2147483647
	af = C
	U = 0
	ca = bX
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = U
	h = Fn6723(m, af, ca, b9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = h
	if U == 0 {
		goto o
	}
	cb = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cb {
		goto o
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cc
	if cc != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
o:
	cd = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cd {
		goto K
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ce
	if ce != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
K:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ag
	d = 390
	if h == ag {
		ap = ag
		goto e
	}
	cf = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fp = m.G29
	if cf == fp {
		goto aI
	}
	fq = m.G28
	if cf != fq {
		goto aJ
	}
	cg = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if cg != 2 {
		ai = cg
		goto L
	}
	ch = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ci {
		cj = ch
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = ci + 1
	fr = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cj = fr
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ah
	bb = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(bb)))
	if ck <= 1073741823 {
		be = bb
		cq = ah
		cr = ck
		goto M
	}
	ak = bb
	al = ah
N:
	cs = *(*int32)(unsafe.Add(a, uint32(h)))
	if cs <= 1073741823 {
		goto aL
	}
	c = ak
	f = al
	an = b + 236
j:
	*(*int32)(unsafe.Add(a, uint32(an))) = 0
	cK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fG = m.G29
	if cK == fG {
		goto aM
	}
	fH = m.G28
	if cK != fH {
		goto aN
	}
	cL = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cL != 2 {
		ao = cL
		goto O
	}
	cM = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < cN {
		cO = cM
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = cN + 1
	fI = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cO = fI
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(bj)))
	if cP <= 1073741823 {
		cV = cP
		bn = bj
		goto P
	}
	bo = bj
Q:
	cW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cW {
		goto R
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cX
	if cX != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 0
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+228))
	w = fQ
	e = bo
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = 0
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fY = m.G29
	if c9 == fY {
		goto aQ
	}
	fZ = m.G28
	if c9 != fZ {
		goto aR
	}
	da = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if da != 2 {
		aq = da
		goto S
	}
	db = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(db)))
	dc = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < dc {
		dd = db
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = dc + 1
	f0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dd = f0
aS:
	bt = *(*int32)(unsafe.Add(a, uint32(dd)+4))
	de = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < de {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = de + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bt
	ar = bs
T:
	dk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dk {
		o = ar
		goto k
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dl
	if dl == 0 {
		ds = c
		dt = ar
		goto U
	}
	o = ar
k:
	du = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < du {
		goto V
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dv
	if dv != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
V:
	x = *(*int32)(unsafe.Add(a, uint32(b)+228))
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bx
	dw = 391
	dx = Fn6851(m, e, a2)
	a = m.M
	if bx <= dx {
		goto aU
	}
	j = o
	g = bx
	k = e
	l = x
	n = dw
a:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if aI == 0 {
		goto p
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < d7 {
		goto p
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = d8
	if d8 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
p:
	d9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = d9
	if g == d9 {
		goto q
	}
	ea = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ea {
		goto q
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eb
	if eb != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	bC = k
	bD = l
	ab = n
	bE = j
aV:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if aJ == 0 {
		goto r
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ec {
		goto r
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ed
	if ed != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
r:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = H
	aK = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if aK == H {
		goto s
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ee {
		goto s
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ef
	if ef != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
s:
	eg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(ad)+88))
	gp = m.G10
	if eh == eg {
		p = H
		y = ab
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(eh)+4))
	E = *(*int32)(unsafe.Add(a, uint32(gp)))
	if I == E {
		goto t
	}
	gq = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(gq)+84))
	if ei&67108864 == 0 {
		goto aW
	}
	gr = Fn6823(m, I, E)
	a = m.M
	bI = gr
W:
	if bI == 0 {
		p = H
		y = ab
		goto c
	}
t:
	en = m.G1
	Fn6726(m, en+36677, ab, en+1482)
	a = m.M
	Fn6824(m, ad, b+236, b+232, b+228)
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	gz = m.G26
	if bJ != gz {
		goto aX
	}
	eo = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eo {
		J = i
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = eo + 1
	J = i
X:
	av = 398
	gL = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[44])))
	aw = m.Env.PyUnicode_Concat(m, gM, J)
	a = m.M
	if aw != 0 {
		goto aY
	}
	p = J
	y = av
c:
	ew = *(*int32)(unsafe.Add(a, uint32(ad)+92))
	aM = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = a6
	if aM == 0 {
		goto u
	}
	ex = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ex {
		goto u
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ey
	if ey != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
u:
	if z == 0 {
		goto v
	}
	ez = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ez {
		goto v
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eA
	if eA != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
v:
	if A == 0 {
		goto w
	}
	eB = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eB {
		goto w
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eC
	if eC != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
w:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if aN == 0 {
		goto x
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eD {
		goto x
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eE
	if eE != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
x:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if aO == 0 {
		goto y
	}
	eF = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eF {
		goto y
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eG
	if eG != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
y:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if aP == 0 {
		goto z
	}
	eH = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eH {
		goto z
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eI
	if eI != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
z:
	if p == 0 {
		goto A
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eJ {
		goto A
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eK
	if eK != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
A:
	eL = m.G1
	Fn6726(m, eL+36677, y, eL+1482)
	a = m.M
	bK = 0
	if bE == bK {
		P = bK
		Q = bC
		R = bD
		goto B
	}
	K = bK
	L = bC
	N = bD
	O = bE
l:
	eM = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eM {
		P = K
		Q = L
		R = N
		goto B
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eN
	if eN != 0 {
		P = K
		Q = L
		R = N
		goto B
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	P = K
	Q = L
	R = N
B:
	if Q == 0 {
		goto C
	}
	eO = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eO {
		goto C
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eP
	if eP != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
C:
	if R == 0 {
		goto D
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eQ {
		goto D
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eR
	if eR != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
D:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if aQ == 0 {
		goto E
	}
	eS = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eS {
		goto E
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eT
	if eT != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
E:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if aR == 0 {
		az = P
		goto h
	}
	eU = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eU {
		az = P
		goto h
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eV
	if eV != 0 {
		az = P
		goto h
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	az = P
	goto h
Y:
	bR = (2 - l2) & 3
	if bR == 0 {
		a1 = l2
		goto aZ
	}
	aZ = l2
	a0 = b + 208 + l2<<2
	bS = bR
a0:
	fa = *(*int32)(unsafe.Add(a, uint32(a0)))
	if fa == 0 {
		ay = aZ
		goto d
	}
	bT = aZ + 1
	bU = bS + -1
	if bU != 0 {
		aZ = bT
		a0 = a0 + 4
		bS = bU
		goto a0
	}
	a1 = bT
aZ:
	if uint32(l2+1) < 3 {
		goto i
	}
	S = a1
	T = b + 208 + a1<<2
a1:
	fb = *(*int32)(unsafe.Add(a, uint32(T)))
	if fb == 0 {
		ay = S
		goto d
	}
	fc = *(*int32)(unsafe.Add(a, uint32(T+4)))
	if fc != 0 {
		goto a2
	}
	ay = S + 1
	goto d
au:
	e8 = m.G1
	e9 = Fn6817(m, l3, bM, b+216, b+208, l2, aA, e8+36708)
	a = m.M
	if e9 < 0 {
		goto f
	}
	goto Y
I:
	if l2 != 2 {
		goto aw
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	bP = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bP {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bP + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bQ {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bQ + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aY
	goto i
J:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)))
	bO = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bO {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bO + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aW
	e3 = m.G1
	e4 = Fn6817(m, l3, bM, b+216, b+208, l2, aA, e3+36708)
	a = m.M
	if e4 < 0 {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto Y
av:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bN {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bN + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aV
	goto J
a2:
	fd = *(*int32)(unsafe.Add(a, uint32(T+8)))
	if fd == 0 {
		goto ax
	}
	fe = *(*int32)(unsafe.Add(a, uint32(T+12)))
	if fe == 0 {
		goto ay
	}
	bV = S + 4
	if bV != 2 {
		S = bV
		T = T + 16
		goto a1
	}
	goto i
aB:
	bZ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bZ {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bZ + 1
a7:
	a5 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < b0 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = b0 + 1
a8:
	fh = m.Env.PyException_GetTraceback(m, F)
	a = m.M
	a6 = F
	z = a5
	A = fh
	goto aC
b:
	d6 = 0
	j = d6
	g = t
	k = d6
	l = u
	n = v
	goto a
aD:
	b3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b3 == 0 {
		goto Z
	}
	fk = m.G13
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	fm = m.Env.PyErr_GivenExceptionMatches(m, b3, fl)
	a = m.M
	if fm != 0 {
		goto a9
	}
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = a8
	t = a8
	u = a8
	v = 390
	goto b
Z:
	a9 = Fn6733(m, a7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = a9
	if a9 != 0 {
		C = a9
		goto aF
	}
	b4 = 0
	t = b4
	u = b4
	v = 390
	goto b
a9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Z
aG:
	aC = *(*int32)(unsafe.Add(a, uint32(C)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(C)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < b5 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = b5 + 1
ba:
	b6 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < b6 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = b6 + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = aC
	b7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b7 {
		goto aa
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = b8
	if b8 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aa:
	b9 = 2
	af = aC
	U = ba
	ca = b + 216
	goto aH
F:
	d2 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < d2 {
		goto ab
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = d3
	if d3 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ab:
	au = 0
	if aa == au {
		j = X
		g = Y
		k = Z
		l = au
		n = d
		goto a
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < d4 {
		j = X
		g = Y
		k = Z
		l = au
		n = d
		goto a
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = d5
	if d5 != 0 {
		j = X
		g = Y
		k = Z
		l = au
		n = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	j = X
	g = Y
	k = Z
	l = au
	n = d
	goto a
bc:
	cY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cY {
		goto ac
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cZ
	if cZ != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ac:
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bp
	fR = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(fR)+112))
	aD = m.T0[bq].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = aD
	if aD == bp {
		c0 = bp
		goto bd
	}
	br = m.T0[bq].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if br != 0 {
		goto be
	}
	c0 = 1
bd:
	c1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < c1 {
		goto ad
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = c2
	if c2 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ad:
	c3 = 0
	fS = Fn6834(m)
	a = m.M
	if fS != 0 {
		t = c
		u = c3
		v = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c0
	c4 = m.G1
	if aD != 0 {
		goto bf
	}
	c5 = 27185
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c4 + c5
	fT = m.G17
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	fV = m.Env.PyErr_Format(m, fU, c4+52540, b+80)
	a = m.M
	t = c
	u = c3
	v = d
	goto b
e:
	t = ap
	u = 0
	v = d
	goto b
ae:
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
	c = cH
	f = cI
	an = cJ
	goto j
aL:
	cE = cs + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cE
	cF = b + 236
	if cE != 0 {
		c = ak
		f = al
		an = cF
		goto j
	}
	cG = h
	cH = ak
	cI = al
	cJ = cF
	goto ae
aJ:
	q = m.Env.PyObject_GetIter(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = q
	if q == 0 {
		ap = ag
		goto e
	}
	ct = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ct {
		goto af
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cu
	if cu != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
af:
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bf
	fz = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(fz)+112))
	V = m.T0[bg].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = V
	if V == bf {
		cv = bf
		goto bh
	}
	am = m.T0[bg].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if am != 0 {
		goto bi
	}
	cv = 1
bh:
	cw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cw {
		goto ag
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cx
	if cx != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ag:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bh
	fA = Fn6834(m)
	a = m.M
	if fA != 0 {
		ap = bh
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cv
	cy = m.G1
	if V != 0 {
		goto bj
	}
	cz = 27185
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cy + cz
	fB = m.G17
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	fD = m.Env.PyErr_Format(m, fC, cy+52540, b+128)
	a = m.M
	t = bh
	u = 0
	v = d
	goto b
M:
	*(*int32)(unsafe.Add(a, uint32(be))) = cr + 1
	ak = be
	al = cq
	goto N
bl:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = aj
	co = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < co {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = co + 1
bm:
	bd = *(*int32)(unsafe.Add(a, uint32(h)+20))
	cp = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741824 <= cp {
		ak = bd
		al = aj
		goto N
	}
	be = bd
	cq = aj
	cr = cp
	goto M
L:
	if ai < 3 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 2
	fs = m.G1
	ft = m.G17
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = m.Env.PyErr_Format(m, fu, fs+122329, b+96)
	a = m.M
	t = ag
	u = 0
	v = d
	goto b
aI:
	cl = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if cl == 2 {
		goto bl
	}
	ai = cl
	goto L
bn:
	bc = 0
	if ai < bc {
		ap = bc
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ai
	cm = m.G1
	if ai != 0 {
		goto bo
	}
	cn = 27185
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cm + cn
	fw = m.G17
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	fy = m.Env.PyErr_Format(m, fx, cm+52540, b+112)
	a = m.M
	t = bc
	u = 0
	v = d
	goto b
bo:
	cn = 122704
	goto bp
bi:
	cA = 0
	fE = m.T0[bg].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	fF = Fn6832(m, fE)
	a = m.M
	if fF < cA {
		t = am
		u = cA
		v = d
		goto b
	}
	cB = *(*int32)(unsafe.Add(a, uint32(q)))
	if cB <= 1073741823 {
		goto bq
	}
	c = am
	f = V
	an = b + 228
	goto j
bj:
	cz = 122704
	goto bk
bq:
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cC
	cD = b + 228
	if cC == 0 {
		cG = q
		cH = am
		cI = V
		cJ = cD
		goto ae
	}
	c = am
	f = V
	an = cD
	goto j
aN:
	r = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if r != 0 {
		goto bc
	}
	ap = c
	goto e
P:
	*(*int32)(unsafe.Add(a, uint32(bn))) = cV + 1
	bo = bn
	goto Q
br:
	bl = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bl
	cT = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < cT {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = cT + 1
bs:
	bm = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cU = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741824 <= cU {
		bo = bm
		goto Q
	}
	cV = cU
	bn = bm
	goto P
O:
	if ao < 3 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	fJ = m.G1
	fK = m.G17
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = m.Env.PyErr_Format(m, fL, fJ+122329, b+48)
	a = m.M
	t = c
	u = 0
	v = d
	goto b
aM:
	cQ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cQ == 2 {
		goto br
	}
	ao = cQ
	goto O
bt:
	bk = 0
	if ao < bk {
		t = c
		u = bk
		v = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ao
	cR = m.G1
	if ao != 0 {
		goto bu
	}
	cS = 27185
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cR + cS
	fN = m.G17
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	fP = m.Env.PyErr_Format(m, fO, cR+52540, b+64)
	a = m.M
	t = c
	u = bk
	v = d
	goto b
bu:
	cS = 122704
	goto bv
be:
	c6 = 0
	fW = m.T0[bq].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	fX = Fn6832(m, fW)
	a = m.M
	if c6 <= fX {
		goto bw
	}
	X = 0
	Y = c
	Z = c6
	at = br
	aa = r
	goto F
bf:
	c5 = 122704
	goto bg
bw:
	c7 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < c7 {
		goto ah
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = c8
	if c8 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ah:
	w = aD
	e = br
	goto aP
ai:
	dY = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dY {
		goto aj
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dZ
	if dZ != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aj:
	gk = Fn6834(m)
	a = m.M
	if gk != 0 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dX
	d0 = m.G1
	if D != 0 {
		goto by
	}
	d1 = 27185
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d0 + d1
	gl = m.G17
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	gn = m.Env.PyErr_Format(m, gm, d0+52540, b+32)
	a = m.M
bx:
	bB = 0
	if D != 0 {
		X = w
		Y = bB
		Z = e
		at = D
		aa = bB
		goto F
	}
	j = w
	g = bB
	k = e
	l = 0
	n = d
	goto a
U:
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
	o = dt
	goto k
aR:
	s = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if s != 0 {
		goto bA
	}
	j = w
	g = c
	k = e
	l = 0
	n = d
	goto a
bB:
	aE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	di = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < di {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = di + 1
bC:
	bv = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bv
	dj = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < dj {
		ar = aE
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = dj + 1
	ar = aE
	goto T
S:
	if aq < 3 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	f1 = m.G1
	f2 = m.G17
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	f4 = m.Env.PyErr_Format(m, f3, f1+122329, b)
	a = m.M
	j = w
	g = c
	k = e
	l = 0
	n = d
	goto a
aQ:
	df = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if df == 2 {
		goto bB
	}
	aq = df
	goto S
bD:
	bu = 0
	if aq < bu {
		j = w
		g = c
		k = e
		l = bu
		n = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aq
	dg = m.G1
	if aq != 0 {
		goto bE
	}
	dh = 27185
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dg + dh
	f5 = m.G17
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	f7 = m.Env.PyErr_Format(m, f6, dg+52540, b+16)
	a = m.M
	j = w
	g = c
	k = e
	l = bu
	n = d
	goto a
bE:
	dh = 122704
	goto bF
bA:
	dm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dm {
		goto ak
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dn
	if dn != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ak:
	f8 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(f8)+112))
	D = m.T0[bw].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if D == 0 {
		dX = 0
		goto ai
	}
	do = m.T0[bw].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = do
	if do == 0 {
		dX = 1
		goto ai
	}
	dp = 0
	f9 = m.T0[bw].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	ga = Fn6832(m, f9)
	a = m.M
	if ga < dp {
		X = w
		Y = dp
		Z = e
		at = D
		aa = s
		goto F
	}
	dq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dq {
		o = D
		goto k
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dr
	if dr != 0 {
		o = D
		goto k
	}
	ds = s
	dt = D
	goto U
aU:
	if dx == 0 {
		goto al
	}
	aF = 0
	dy = Fn6851(m, x, a2)
	a = m.M
	if aF <= dy {
		goto bG
	}
	j = o
	g = aF
	k = e
	l = x
	n = dw
	goto a
am:
	j = o
	g = dW
	k = e
	l = x
	n = 394
	goto a
al:
	dO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dO {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = dO + 1
bH:
	dP = *(*int32)(unsafe.Add(a, uint32(ad)+92))
	aH = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = a6
	if aH == 0 {
		goto G
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dQ {
		goto G
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dR
	if dR != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
G:
	if z == 0 {
		goto H
	}
	dS = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dS {
		goto H
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dT
	if dT != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
H:
	if A == 0 {
		K = i
		L = e
		N = x
		O = o
		goto l
	}
	dU = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dU {
		K = i
		L = e
		N = x
		O = o
		goto l
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dV
	if dV != 0 {
		K = i
		L = e
		N = x
		O = o
		goto l
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	K = i
	L = e
	N = x
	O = o
	goto l
bG:
	if dy == 0 {
		goto al
	}
	gb = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[45])))
	B = Fn6722(m, gc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = B
	dz = 392
	if B == 0 {
		j = o
		g = aF
		k = e
		l = x
		n = dz
		goto a
	}
	G = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = G
	if G == 0 {
		dW = aF
		goto am
	}
	dA = 0
	gd = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[46])))
	gf = m.Env.PyDict_SetItem(m, G, ge, a2)
	a = m.M
	if gf < dA {
		dW = dA
		goto am
	}
	gg = *(*int32)(unsafe.Add(a, uint32(B)+4))
	gh = m.G27
	if gg == gh {
		goto bI
	}
	bz = 0
	as = B
	dF = -2147483646
	dG = bX
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bz
	gi = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = gj
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = G
	W = Fn6723(m, as, dG, dF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = W
	Fn6709(m, bz)
	a = m.M
	dH = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dH {
		goto an
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dI
	if dI != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
an:
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dK {
		goto ao
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dL
	if dL != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 0
	if W != 0 {
		goto bK
	}
	j = o
	g = dJ
	k = e
	l = x
	n = dz
	goto a
bI:
	aG = *(*int32)(unsafe.Add(a, uint32(B)+8))
	by = *(*int32)(unsafe.Add(a, uint32(B)+12))
	dB = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < dB {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = dB + 1
bL:
	dC = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dC {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = dC + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = aG
	dD = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dD {
		goto ap
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dE
	if dE != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ap:
	bz = by
	as = aG
	dF = 3
	dG = b + 216
	goto bJ
bK:
	bA = 0
	Fn6759(m, W, bA, bA, bA)
	a = m.M
	dM = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dM {
		goto aq
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dN
	if dN != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	bC = e
	bD = x
	ab = 392
	bE = o
	goto aV
by:
	d1 = 122704
	goto bz
aW:
	gs = *(*int32)(unsafe.Add(a, uint32(I)+4))
	gt = *(*int32)(unsafe.Add(a, uint32(gs)+84))
	if -1 < gt {
		goto m
	}
	if -1 < ei {
		goto m
	}
	gu = *(*int32)(unsafe.Add(a, uint32(I)+84))
	if gu&1073741824 == 0 {
		goto m
	}
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(E)+87)))
	if gv&64 == 0 {
		goto m
	}
	bF = *(*int32)(unsafe.Add(a, uint32(I)+172))
	if bF == 0 {
		goto bN
	}
	ej = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	if ej < 1 {
		p = H
		y = ab
		goto c
	}
	ek = ej
	bG = bF + 16
bO:
	gw = *(*int32)(unsafe.Add(a, uint32(bG)))
	if gw == E {
		goto t
	}
	el = ek + -1
	if el == 0 {
		p = H
		y = ab
		goto c
	}
	ek = el
	bG = bG + 4
	goto bO
m:
	gy = m.Env.PyErr_GivenExceptionMatches(m, I, E)
	a = m.M
	bI = gy
	goto W
bN:
	bH = I
bP:
	if bH == 0 {
		goto bQ
	}
	em = *(*int32)(unsafe.Add(a, uint32(bH)+128))
	if em != E {
		bH = em
		goto bP
	}
	goto t
bQ:
	gx = m.G15
	bI = base.B2i32(E == gx)
	goto W
aX:
	gA = m.G24
	if bJ != gA {
		goto bR
	}
	gB = m.G24
	gC = *(*int32)(unsafe.Add(a, uint32(gB)+44))
	gD = m.T0[gC].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	aL = gD
ar:
	if aL == 0 {
		p = H
		y = 398
		goto c
	}
	J = aL
	goto X
bR:
	gE = m.G25
	if bJ == gE {
		gF = m.G25
		gG = *(*int32)(unsafe.Add(a, uint32(gF)+44))
		gH = m.T0[gG].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		aL = gH
		goto ar
	}
	gI = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[48])))
	gK = m.Env.PyObject_Format(m, i, gJ)
	a = m.M
	aL = gK
	goto ar
aY:
	ep = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ep {
		goto as
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eq
	if eq != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
as:
	er = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = er
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = aw
	gN = m.G10
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	ax = Fn6723(m, gO, b+220, -2147483647)
	a = m.M
	es = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < es {
		goto at
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = et
	if et != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
at:
	if ax == 0 {
		p = er
		y = av
		goto c
	}
	ac = 0
	Fn6759(m, ax, ac, ac, ac)
	a = m.M
	eu = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < eu {
		p = ac
		y = av
		goto c
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ev
	if ev != 0 {
		p = ac
		y = av
		goto c
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	p = ac
	y = av
	goto c
}
func Fn7312(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c1, f0, b, f1, cd, ce, c2, f2, f3, D, bl, f4, f5, f6, bm, c3 int32
	var f, f7, c4, f8, c5, f9, bn, ga, gb, gc, c6, c7, gd, w, c8, ge int32
	var c9, gf, da, gg, gh, aa, x, db, dc, dd, de, gi, bo, gj, gk, E int32
	var df, gl, gm, g, dg, dh, di, dj, dk, dl, gn, gp, dm, dn, bp, do int32
	var gq, cf, bq, dp, gr, dq, cg, dr, ds, aD, gs, gt, gu, gv, ch, dt int32
	var du, dv, gw, gx, gy, br, dw, bs, dx, ci, dy, dz, dA, cj, dB, aE int32
	var aF, aG, dC, dD, l, dE, dF, gz, gA, bt, ab, dG, gB, ac, gC, aH int32
	var dH, gD, gE, aI, dI, dJ, dK, dL, dM, dN, s, t, e, dO, gF, gG int32
	var dP, ck, dQ, dR, dS, gH, gI, gJ, gK, gL, gM, gN, gO, aJ, gP, gQ int32
	var F, dT, gR, gS, d, dU, dV, dW, dX, dY, gT, gU, dZ, d0, bu, d1 int32
	var gV, cl, bv, d2, gW, cm, bw, d3, gX, d4, cn, d5, d6, aK, gY, gZ int32
	var g0, g1, co, d7, d8, d9, g2, g3, g4, bx, ea, by, eb, bz, ec, cp int32
	var ed, ee, ef, eg, cq, eh, aL, aM, aN, aO, ei, ej, i, ek, el, g5 int32
	var g6, aP, ad, cr, g7, em, G, g8, ae, g9, aQ, en, ha, hb, bA, eo int32
	var ep, eq, er, es, et, eu, j, k, h, c, ev, hc, hd, ew, cs, ex int32
	var ey, ez, he, hf, hg, hh, hi, hj, hk, hl, aR, H, hm, hn, n, eA int32
	var eB, ho, hp, q, eC, eD, hq, hr, r, y, eE, hs, ct, eF, ht, hu int32
	var eG, hv, cu, hw, eH, cv, hx, hy, cw, eI, hz, hA, hB, hC, eJ, eK int32
	var o, eL, eM, cx, hD, eN, eO, hE, hF, hG, hH, hI, hJ, hK, hL, hM int32
	var hN, hO, bB, hP, bC, cy, eP, u, cz, cA, hQ, hR, eQ, eR, eS, hS int32
	var hT, hU, hV, bD, bE, bF, bG, eT, eU, eV, eW, eX, eY, eZ, e0, e1 int32
	var e2, e3, bH, bI, bJ, bK, bL, bM, e4, e5, hW, hX, hY, hZ, h0, cB int32
	var cC, bN, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj int32
	var I, h1, h2, v, fk, fl, h3, h4, z, cD, h5, h6, B, fm, fn, fo int32
	var bO, cE, h7, fp, h8, fq, fr, bP, h9, ia, ib, cF, cG, cH, fs, ft int32
	var bQ, fu, fv, fw, fx, fy, fz, cI, cJ, cK, fA, fB, ic, id, ie, ig int32
	var ih, cL, cM, J, cN, cO, cP, bR, bS, bT, bU, bV, p, A, K, L int32
	var N, O, P, Q, R, S, T, U, fC, fD, cQ, cR, cS, cT, cU, cV int32
	var cW, cX, cY, cZ, af, ag, ah, ai, aj, ak, al, am, an, ao, fE, fF int32
	var aS, aT, aU, aV, aW, aX, aY, aZ, a0, ap, aq, ar, as, at, au, av int32
	var aw, ax, fG, fH, a1, a2, a3, a4, a5, a6, a7, a8, bW, bX, bY, bZ int32
	var b0, b1, b2, b3, fI, fJ, a9, ba, bb, bc, bd, be, bf, b4, b5, b6 int32
	var b7, b8, b9, ca, fK, fL, bg, cb, bh, bi, bj, V, fM, fN, fO, c0 int32
	var ay, az, aA, aB, aC, fP, fQ, W, X, Y, Z, fR, fS, fT, fU, fV int32
	var fW, C, cc, fX, fY, fZ, bk int32
	var ii int64
	var ij, ik float64
	_, _, _, _, _, _, _, _ = f6, gc, gv, gy, g1, g4, h0, ih
	c1 = 0
	f0 = m.G0
	b = f0 - 208
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c1
	f1 = m.G1
	ii = *(*int64)(unsafe.Add(a, uint32(f1)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ii
	if l3 == c1 {
		goto B
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cd < 0 {
		goto a
	}
	if cd == 0 {
		goto B
	}
	switch l2 {
	case 0:
		goto C
	case 1:
		goto aq
	default:
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	bn = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bn + 50682
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bn + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bn + 122704
	ga = m.G10
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	gc = m.Env.PyErr_Format(m, gb, bn+122245, b+96)
	a = m.M
a:
	fZ = m.G1
	Fn7159(m, fZ+50630, 193, fZ+2508)
	a = m.M
	bk = 0
c:
	m.G0 = b + 208
	return bk
D:
	if w != 0 {
		goto as
	}
	c8 = m.G1
	Fn7159(m, c8+50630, 195, c8+2508)
	a = m.M
	C = 0
d:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if cc == 0 {
		bk = C
		goto c
	}
	fX = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < fX {
		bk = C
		goto c
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = fY
	if fY != 0 {
		bk = C
		goto c
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
	bk = C
	goto c
at:
	gd = m.Env.PyObject_GetAttr(m, f, c4)
	a = m.M
	w = gd
	goto D
au:
	if D == 0 {
		goto a
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < c6 {
		goto a
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = c7
	if c7 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto a
j:
	f7 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[50])))
	f8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(f8)+72))
	if c5 == 0 {
		goto at
	}
	f9 = m.T0[c5].(func(*base.Module, int32, int32) int32)(m, f, c4)
	a = m.M
	w = f9
	goto D
B:
	if l2 != 1 {
		goto ar
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < c3 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = c3 + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bm
	f = bm
	goto j
C:
	f2 = m.G1
	f3 = Fn7287(m, l3, l1+l2<<2, b+160, b+156, l2, cd, f2+50682)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if f3 < 0 {
		goto au
	}
	if l2 != 0 {
		f = D
		goto j
	}
	if D != 0 {
		f = D
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+144))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 1
	bl = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bl + 50682
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bl + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bl + 122704
	f4 = m.G10
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	f6 = m.Env.PyErr_Format(m, f5, bl+122245, b+128)
	a = m.M
	goto a
aq:
	ce = *(*int32)(unsafe.Add(a, uint32(l1)))
	c2 = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < c2 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = c2 + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ce
	goto C
as:
	ge = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[51])))
	gf = *(*int32)(unsafe.Add(a, uint32(w)+4))
	da = *(*int32)(unsafe.Add(a, uint32(gf)+72))
	if da == 0 {
		goto ax
	}
	gg = m.T0[da].(func(*base.Module, int32, int32) int32)(m, w, c9)
	a = m.M
	aa = gg
ay:
	if aa != 0 {
		goto az
	}
	x = 0
	A = w
	K = x
	L = x
	N = x
	O = 195
	P = x
	Q = x
	R = x
	S = x
	T = x
	U = x
b:
	fC = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fC {
		goto E
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fD
	if fD != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
E:
	cQ = K
	cR = L
	cS = N
	cT = R
	cU = U
	cV = O
	cW = P
	cX = S
	cY = Q
	cZ = T
aA:
	if cQ == 0 {
		aS = cR
		aT = cS
		aU = cT
		aV = cU
		aW = cV
		aX = cW
		aY = cX
		aZ = cY
		a0 = cZ
		goto k
	}
	af = cQ
	ag = cR
	ah = cS
	ai = cT
	aj = cU
	ak = cV
	al = cW
	am = cX
	an = cY
	ao = cZ
l:
	fE = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fE {
		aS = ag
		aT = ah
		aU = ai
		aV = aj
		aW = ak
		aX = al
		aY = am
		aZ = an
		a0 = ao
		goto k
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fF
	if fF != 0 {
		aS = ag
		aT = ah
		aU = ai
		aV = aj
		aW = ak
		aX = al
		aY = am
		aZ = an
		a0 = ao
		goto k
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	aS = ag
	aT = ah
	aU = ai
	aV = aj
	aW = ak
	aX = al
	aY = am
	aZ = an
	a0 = ao
k:
	if aS == 0 {
		a1 = aT
		a2 = aU
		a3 = aV
		a4 = aW
		a5 = aX
		a6 = aY
		a7 = aZ
		a8 = a0
		goto m
	}
	ap = aS
	aq = aT
	ar = aU
	as = aV
	at = aW
	au = aX
	av = aY
	aw = aZ
	ax = a0
n:
	fG = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fG {
		a1 = aq
		a2 = ar
		a3 = as
		a4 = at
		a5 = au
		a6 = av
		a7 = aw
		a8 = ax
		goto m
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fH
	if fH != 0 {
		a1 = aq
		a2 = ar
		a3 = as
		a4 = at
		a5 = au
		a6 = av
		a7 = aw
		a8 = ax
		goto m
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	a1 = aq
	a2 = ar
	a3 = as
	a4 = at
	a5 = au
	a6 = av
	a7 = aw
	a8 = ax
m:
	if a1 == 0 {
		a9 = a2
		ba = a3
		bb = a4
		bc = a5
		bd = a6
		be = a7
		bf = a8
		goto o
	}
	bW = a1
	bX = a2
	bY = a3
	bZ = a4
	b0 = a5
	b1 = a6
	b2 = a7
	b3 = a8
aB:
	fI = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < fI {
		a9 = bX
		ba = bY
		bb = bZ
		bc = b0
		bd = b1
		be = b2
		bf = b3
		goto o
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = fJ
	if fJ != 0 {
		a9 = bX
		ba = bY
		bb = bZ
		bc = b0
		bd = b1
		be = b2
		bf = b3
		goto o
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
	a9 = bX
	ba = bY
	bb = bZ
	bc = b0
	bd = b1
	be = b2
	bf = b3
o:
	if ba == 0 {
		bg = a9
		cb = bb
		bh = bc
		bi = bd
		bj = be
		V = bf
		goto p
	}
	b4 = a9
	b5 = ba
	b6 = bb
	b7 = bc
	b8 = bd
	b9 = be
	ca = bf
aC:
	fK = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < fK {
		bg = b4
		cb = b6
		bh = b7
		bi = b8
		bj = b9
		V = ca
		goto p
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = fL
	if fL != 0 {
		bg = b4
		cb = b6
		bh = b7
		bi = b8
		bj = b9
		V = ca
		goto p
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
	bg = b4
	cb = b6
	bh = b7
	bi = b8
	bj = b9
	V = ca
p:
	if V == 0 {
		goto q
	}
	fM = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fM {
		goto q
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fN
	if fN != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
q:
	fO = m.G1
	Fn7159(m, fO+50630, cb, fO+2508)
	a = m.M
	c0 = 0
	if bh == c0 {
		W = bg
		X = c0
		Y = bi
		Z = bj
		goto r
	}
	ay = bg
	az = c0
	aA = bh
	aB = bi
	aC = bj
s:
	fP = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fP {
		W = ay
		X = az
		Y = aB
		Z = aC
		goto r
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = fQ
	if fQ != 0 {
		W = ay
		X = az
		Y = aB
		Z = aC
		goto r
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	W = ay
	X = az
	Y = aB
	Z = aC
r:
	if Z == 0 {
		goto t
	}
	fR = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fR {
		goto t
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fS
	if fS != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
t:
	if W == 0 {
		goto u
	}
	fT = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fT {
		goto u
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fU
	if fU != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
u:
	if Y == 0 {
		C = X
		goto d
	}
	fV = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fV {
		C = X
		goto d
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fW
	if fW != 0 {
		C = X
		goto d
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	C = X
	goto d
ax:
	gh = m.Env.PyObject_GetAttr(m, w, c9)
	a = m.M
	aa = gh
	goto ay
az:
	db = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < db {
		goto F
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dc
	if dc != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
F:
	dd = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dd {
		goto G
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = de
	if de != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
G:
	gi = m.G5
	bo = *(*int32)(unsafe.Add(a, uint32(f)))
	if aa != gi {
		goto aD
	}
	if 1073741823 < bo {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bo + 1
aE:
	gj = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gj
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = f
	gk = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[52])))
	if E != 0 {
		goto aF
	}
	dk = f
aG:
	cN = dk
	cO = 196
H:
	cP = 0
	bR = cN
	bS = cP
	bT = cP
	bU = cP
	bV = cO
I:
	p = 0
	if bR == p {
		cQ = bS
		cR = bT
		cS = bU
		cT = p
		cU = p
		cV = bV
		cW = p
		cX = p
		cY = p
		cZ = p
		goto aA
	}
	A = bR
	K = bS
	L = bT
	N = bU
	O = bV
	P = p
	Q = p
	R = p
	S = p
	T = p
	U = p
	goto b
v:
	J = 0
	af = g
	ag = J
	ah = cL
	ai = J
	aj = J
	ak = cM
	al = J
	am = J
	an = J
	ao = J
	goto l
w:
	fA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fA {
		goto J
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fB
	if fB != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
J:
	ic = Fn7169(m)
	a = m.M
	if ic != 0 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cJ
	id = m.G1
	ie = m.G17
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	ih = m.Env.PyErr_Format(m, ig, id+52540, b+32)
	a = m.M
aH:
	bR = cI
	bS = 0
	bT = ab
	bU = 0
	bV = 196
	goto I
x:
	h1 = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[55])))
	v = m.Env.PyObject_Format(m, I, h2)
	a = m.M
	if v != 0 {
		goto aI
	}
	fm = I
	fn = 0
	fo = 197
aJ:
	bO = 0
	af = fm
	ag = bO
	ah = fn
	ai = t
	aj = bO
	ak = fo
	al = e
	am = bO
	an = s
	ao = bO
	goto l
K:
	fj = m.G1
	Fn7159(m, fj+50630, fe, fj+2508)
	a = m.M
	ay = ff
	az = 0
	aA = fg
	aB = fh
	aC = fi
	goto s
aD:
	if 1073741823 < bo {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bo + 1
aK:
	gP = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gP
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = f
	gQ = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[52])))
	if F != 0 {
		goto aL
	}
	cN = f
	cO = 199
	goto H
aM:
	dl = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gn = m.G29
	if dl == gn {
		goto aN
	}
	gp = m.G28
	if dl != gp {
		goto aO
	}
	dm = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if dm != 3 {
		aD = dm
		goto L
	}
	dn = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(dn)))
	do = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < do {
		cf = dn
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = do + 1
	gq = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cf = gq
aP:
	bq = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < dp {
		dq = cf
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = dp + 1
	gr = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dq = gr
aQ:
	cg = *(*int32)(unsafe.Add(a, uint32(dq)+8))
	dr = *(*int32)(unsafe.Add(a, uint32(cg)))
	if dr <= 1073741823 {
		dz = bq
		dA = dr
		cj = cg
		dB = bp
		goto M
	}
	aE = bq
	aF = cg
	aG = bp
N:
	dC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dC {
		s = aE
		t = aF
		e = aG
		goto e
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dD
	if dD == 0 {
		dK = aE
		dL = g
		dM = aF
		dN = aG
		goto O
	}
	s = aE
	t = aF
	e = aG
e:
	dO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gF = m.G24
	gG = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[54])))
	if dO != gF {
		goto aR
	}
	ck = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ck&1 == 0 {
		goto aS
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dQ {
		I = e
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dQ + 1
	I = e
	goto x
aF:
	df = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < df {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = df + 1
aT:
	gl = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[53])))
	g = m.Env.PyObject_VectorcallMethod(m, gm, b+160, int32(-2147483647), E)
	a = m.M
	dg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dg {
		goto P
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dh
	if dh != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
P:
	di = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < di {
		goto Q
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dj
	if dj != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
Q:
	if g != 0 {
		goto aM
	}
	dk = 0
	goto aG
O:
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
	s = dK
	t = dM
	e = dN
	goto e
aU:
	dE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dE {
		goto R
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dF
	if dF != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
R:
	gz = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(gA)+112))
	ab = m.T0[bt].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if ab != 0 {
		goto aV
	}
	dG = 0
	cI = dG
	cJ = gz + 27185
	cK = dG
	goto w
S:
	cL = 0
	cM = 196
	goto v
aO:
	l = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if l != 0 {
		goto aU
	}
	goto S
M:
	*(*int32)(unsafe.Add(a, uint32(cj))) = dA + 1
	aE = dz
	aF = cj
	aG = dB
	goto N
aW:
	br = *(*int32)(unsafe.Add(a, uint32(g)+16))
	dw = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < dw {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = dw + 1
aX:
	bs = *(*int32)(unsafe.Add(a, uint32(g)+20))
	dx = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < dx {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = dx + 1
aY:
	ci = *(*int32)(unsafe.Add(a, uint32(g)+24))
	dy = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741824 <= dy {
		aE = bs
		aF = ci
		aG = br
		goto N
	}
	dz = bs
	dA = dy
	cj = ci
	dB = br
	goto M
L:
	if aD < 4 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	gs = m.G1
	gt = m.G17
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	gv = m.Env.PyErr_Format(m, gu, gs+122329, b)
	a = m.M
	goto S
aN:
	ds = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ds == 3 {
		goto aW
	}
	aD = ds
	goto L
aZ:
	ch = 0
	dt = 196
	if aD < ch {
		cL = ch
		cM = dt
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aD
	du = m.G1
	if aD == 1 {
		goto a0
	}
	dv = 27185
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = du + dv
	gw = m.G17
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	gy = m.Env.PyErr_Format(m, gx, du+52540, b+16)
	a = m.M
	cL = ch
	cM = dt
	goto v
a0:
	dv = 122704
	goto a1
aV:
	gB = m.G1
	ac = m.T0[bt].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if ac == 0 {
		cI = 0
		cJ = gB + 122704
		cK = 1
		goto w
	}
	gC = m.G1
	aH = m.T0[bt].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if aH == 0 {
		cI = ac
		cJ = gC + 27185
		cK = 2
		goto w
	}
	dH = 0
	gD = m.T0[bt].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	gE = Fn7311(m, gD, 3)
	a = m.M
	if !(dH <= gE) {
		aI = 0
		A = ac
		K = aI
		L = ab
		N = aH
		O = 196
		P = dH
		Q = aI
		R = aI
		S = aI
		T = aI
		U = l
		goto b
	}
	dI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dI {
		s = ac
		t = aH
		e = ab
		goto e
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dJ
	if dJ != 0 {
		s = ac
		t = aH
		e = ab
		goto e
	}
	dK = ac
	dL = l
	dM = aH
	dN = ab
	goto O
f:
	if aJ != 0 {
		I = aJ
		goto x
	}
	fe = 197
	ff = t
	fg = e
	fh = 0
	fi = s
	goto K
aR:
	gM = m.G25
	if dO != gM {
		goto a2
	}
	ij = *(*float64)(unsafe.Add(a, uint32(e)+8))
	gN = m.Env.PyFloat_FromDouble(m, base.F64_mul(ij, float64(360)))
	a = m.M
	aJ = gN
	goto f
aS:
	if ck&-8 != 8 {
		goto a3
	}
	dR = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ck&2 != 0 {
		goto a4
	}
	dS = dR
a5:
	gH = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(dS)*360)
	a = m.M
	aJ = gH
	goto f
a3:
	gI = m.G24
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)+48))
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)+8))
	gL = m.T0[gK].(func(*base.Module, int32, int32) int32)(m, e, dP)
	a = m.M
	aJ = gL
	goto f
a4:
	dS = 0 - dR
	goto a5
a2:
	gO = m.Env.PyNumber_Multiply(m, e, dP)
	a = m.M
	aJ = gO
	goto f
aL:
	dT = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dT {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = dT + 1
a6:
	gR = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[53])))
	d = m.Env.PyObject_VectorcallMethod(m, gS, b+160, int32(-2147483647), F)
	a = m.M
	dU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dU {
		goto T
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dV
	if dV != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
T:
	dW = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dW {
		goto U
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dX
	if dX != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
U:
	if d == 0 {
		cN = 0
		cO = 199
		goto H
	}
	dY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gT = m.G29
	if dY == gT {
		goto a7
	}
	gU = m.G28
	if dY != gU {
		goto a8
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dZ != 4 {
		aK = dZ
		goto V
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(d0)))
	d1 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < d1 {
		cl = d0
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = d1 + 1
	gV = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cl = gV
a9:
	bv = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < d2 {
		cm = cl
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = d2 + 1
	gW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cm = gW
ba:
	bw = *(*int32)(unsafe.Add(a, uint32(cm)+8))
	d3 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < d3 {
		d4 = cm
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = d3 + 1
	gX = *(*int32)(unsafe.Add(a, uint32(d)+12))
	d4 = gX
bb:
	cn = *(*int32)(unsafe.Add(a, uint32(d4)+12))
	d5 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if d5 <= 1073741823 {
		ee = bv
		ef = d5
		eg = bw
		cq = cn
		eh = bu
		goto W
	}
	aL = bv
	aM = bw
	aN = cn
	aO = bu
X:
	ei = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ei {
		j = aL
		k = aM
		h = aN
		c = aO
		goto g
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ej
	if ej == 0 {
		eq = aL
		er = d
		es = aM
		et = aN
		eu = aO
		goto Y
	}
	j = aL
	k = aM
	h = aN
	c = aO
g:
	ev = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hc = m.G24
	hd = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[54])))
	if ev != hc {
		goto bc
	}
	cs = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cs&1 == 0 {
		goto bd
	}
	ex = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ex {
		H = c
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ex + 1
	H = c
Z:
	hm = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[55])))
	n = m.Env.PyObject_Format(m, H, hn)
	a = m.M
	if n != 0 {
		goto be
	}
	e6 = H
	e7 = k
	e8 = 200
	e9 = c
	fa = h
	fb = j
	fc = 0
bf:
	fd = 0
	ap = e6
	aq = fd
	ar = e7
	as = fd
	at = e8
	au = e9
	av = fa
	aw = fb
	ax = fc
	goto n
y:
	bN = 0
	e6 = d
	e7 = bN
	e8 = cB
	e9 = cC
	fa = bN
	fb = bN
	fc = bN
	goto bf
h:
	e4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < e4 {
		goto aa
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = e5
	if e5 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aa:
	hW = Fn7169(m)
	a = m.M
	if hW != 0 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bK
	hX = m.G1
	hY = m.G17
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	h0 = m.Env.PyErr_Format(m, hZ, hX+52540, b+80)
	a = m.M
bg:
	bR = bJ
	bS = ad
	bT = 0
	bU = bL
	bV = 199
	goto I
Y:
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
	j = eq
	k = es
	h = et
	c = eu
	goto g
bh:
	ek = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ek {
		goto ab
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = el
	if el != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ab:
	g5 = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(g6)+112))
	ad = m.T0[aP].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if ad != 0 {
		goto bi
	}
	cr = 0
	bJ = cr
	bK = g5 + 27185
	bL = cr
	bM = cr
	goto h
ac:
	cB = 199
	cC = 0
	goto y
a8:
	i = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if i != 0 {
		goto bh
	}
	goto ac
W:
	*(*int32)(unsafe.Add(a, uint32(cq))) = ef + 1
	aL = ee
	aM = eg
	aN = cq
	aO = eh
	goto X
bj:
	bx = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ea = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < ea {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = ea + 1
bk:
	by = *(*int32)(unsafe.Add(a, uint32(d)+20))
	eb = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < eb {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = eb + 1
bl:
	bz = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ec = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < ec {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = ec + 1
bm:
	cp = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ed = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741824 <= ed {
		aL = by
		aM = bz
		aN = cp
		aO = bx
		goto X
	}
	ee = by
	ef = ed
	eg = bz
	cq = cp
	eh = bx
	goto W
V:
	if aK < 5 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 4
	gY = m.G1
	gZ = m.G17
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = m.Env.PyErr_Format(m, g0, gY+122329, b+48)
	a = m.M
	goto ac
a7:
	d6 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if d6 == 4 {
		goto bj
	}
	aK = d6
	goto V
bn:
	co = 0
	d7 = 199
	if aK < co {
		cB = d7
		cC = co
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aK
	d8 = m.G1
	if aK == 1 {
		goto bo
	}
	d9 = 27185
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d8 + d9
	g2 = m.G17
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	g4 = m.Env.PyErr_Format(m, g3, d8+52540, b+64)
	a = m.M
	cB = d7
	cC = co
	goto y
bo:
	d9 = 122704
	goto bp
bi:
	g7 = m.G1
	em = 0
	G = m.T0[aP].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if G == 0 {
		bJ = 0
		bK = g7 + 122704
		bL = em
		bM = 1
		goto h
	}
	g8 = m.G1
	ae = m.T0[aP].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if ae == 0 {
		bJ = G
		bK = g8 + 27185
		bL = em
		bM = 2
		goto h
	}
	g9 = m.G1
	aQ = m.T0[aP].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if aQ == 0 {
		bJ = G
		bK = g9 + 27185
		bL = ae
		bM = 3
		goto h
	}
	en = 0
	ha = m.T0[aP].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	hb = Fn7311(m, ha, 4)
	a = m.M
	if !(en <= hb) {
		bA = 0
		A = G
		K = ad
		L = bA
		N = ae
		O = 199
		P = en
		Q = bA
		R = bA
		S = bA
		T = i
		U = aQ
		goto b
	}
	eo = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eo {
		j = G
		k = ae
		h = aQ
		c = ad
		goto g
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ep
	if ep != 0 {
		j = G
		k = ae
		h = aQ
		c = ad
		goto g
	}
	eq = G
	er = i
	es = ae
	et = aQ
	eu = ad
	goto Y
i:
	if aR != 0 {
		H = aR
		goto Z
	}
	fe = 200
	ff = k
	fg = c
	fh = h
	fi = j
	goto K
bc:
	hj = m.G25
	if ev != hj {
		goto bq
	}
	ik = *(*float64)(unsafe.Add(a, uint32(c)+8))
	hk = m.Env.PyFloat_FromDouble(m, base.F64_mul(ik, float64(360)))
	a = m.M
	aR = hk
	goto i
bd:
	if cs&-8 != 8 {
		goto br
	}
	ey = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if cs&2 != 0 {
		goto bs
	}
	ez = ey
bt:
	he = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(ez)*360)
	a = m.M
	aR = he
	goto i
br:
	hf = m.G24
	hg = *(*int32)(unsafe.Add(a, uint32(hf)+48))
	hh = *(*int32)(unsafe.Add(a, uint32(hg)+8))
	hi = m.T0[hh].(func(*base.Module, int32, int32) int32)(m, c, ew)
	a = m.M
	aR = hi
	goto i
bs:
	ez = 0 - ey
	goto bt
bq:
	hl = m.Env.PyNumber_Multiply(m, c, ew)
	a = m.M
	aR = hl
	goto i
be:
	eA = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eA {
		goto ad
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eB
	if eB != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ad:
	ho = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[56])))
	q = m.Env.PyObject_Format(m, j, hp)
	a = m.M
	if q == 0 {
		b4 = k
		b5 = n
		b6 = 200
		b7 = c
		b8 = h
		b9 = j
		ca = 0
		goto aC
	}
	eC = 0
	eD = 200
	hq = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[56])))
	r = m.Env.PyObject_Format(m, k, hr)
	a = m.M
	if r == 0 {
		ap = q
		aq = 0
		ar = k
		as = n
		at = eD
		au = c
		av = h
		aw = j
		ax = eC
		goto n
	}
	y = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if y == 0 {
		ap = q
		aq = r
		ar = k
		as = n
		at = eD
		au = c
		av = h
		aw = j
		ax = eC
		goto n
	}
	eE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eE {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = eE + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = h
	hs = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[57])))
	eF = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < eF {
		eG = ct
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = eF + 1
	ht = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[57])))
	eG = hu
bv:
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = eG
	hv = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[58])))
	hw = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(hw)+64))
	if eH == 0 {
		goto bw
	}
	cv = 200
	hx = m.G1
	hy = m.Env.Py_EnterRecursiveCall(m, hx+12537)
	a = m.M
	if hy == 0 {
		goto bx
	}
	bH = cv
	bI = 0
z:
	A = y
	K = 0
	L = q
	N = r
	O = bH
	P = c
	Q = j
	R = k
	S = h
	T = bI
	U = n
	goto b
ae:
	eL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eL {
		goto af
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eM
	if eM != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
af:
	cx = *(*int32)(unsafe.Add(a, uint32(o)+4))
	hD = m.G26
	if cx != hD {
		goto by
	}
	eN = *(*int32)(unsafe.Add(a, uint32(o)))
	if eN <= 1073741823 {
		goto bz
	}
	u = o
A:
	cz = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cA
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cA
	hQ = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = hQ
	hR = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = hR
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cA
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = n
	eQ = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = q
	eR = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = r
	eS = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = u
	hS = *(*int32)(unsafe.Add(a, uint32(n)+8))
	hT = *(*int32)(unsafe.Add(a, uint32(q)+8))
	hU = *(*int32)(unsafe.Add(a, uint32(r)+8))
	hV = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bD = 25
	bE = 31
	bF = 2
	bG = 7
	eT = *(*int32)(unsafe.Add(a, uint32(u)+16))
	eU = Fn7150(m, b+160, 9, hS+hT+hU+hV+11, eR<<(uint(bD)%32)>>(uint(bE)%32)+int32(uint32(eR)>>(uint(bF)%32))&bG|(eQ<<(uint(bD)%32)>>(uint(bE)%32)+int32(uint32(eQ)>>(uint(bF)%32))&bG)|(eS<<(uint(bD)%32)>>(uint(bE)%32)+int32(uint32(eS)>>(uint(bF)%32))&bG)|(eT<<(uint(bD)%32)>>(uint(bE)%32)+int32(uint32(eT)>>(uint(bF)%32))&bG))
	a = m.M
	if eU != 0 {
		goto bA
	}
	eV = 0
	A = u
	K = eV
	L = q
	N = r
	O = 200
	P = c
	Q = j
	R = k
	S = h
	T = eV
	U = n
	goto b
bw:
	eJ = 0
	eK = m.Env.PyObject_Call(m, cu, y, eJ)
	a = m.M
	if eK != 0 {
		o = eK
		goto ae
	}
	bH = 200
	bI = eJ
	goto z
bx:
	cw = 0
	eI = m.T0[eH].(func(*base.Module, int32, int32, int32) int32)(m, cu, y, cw)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if eI != 0 {
		o = eI
		goto ae
	}
	hz = m.Env.PyErr_Occurred(m)
	a = m.M
	if hz != 0 {
		bH = cv
		bI = cw
		goto z
	}
	hA = m.G1
	hB = m.G16
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	m.Env.PyErr_SetString(m, hC, hA+50997)
	a = m.M
	bH = cv
	bI = cw
	goto z
ag:
	if 1073741823 < cy {
		u = bC
		goto A
	}
	eP = cy + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eP
	if eP != 0 {
		u = bC
		goto A
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	u = bC
	goto A
by:
	hE = m.G24
	if cx != hE {
		goto bB
	}
	hF = m.G24
	hG = *(*int32)(unsafe.Add(a, uint32(hF)+44))
	hH = m.T0[hG].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	bB = hH
ah:
	if bB != 0 {
		goto bC
	}
	af = o
	ag = q
	ah = r
	ai = k
	aj = n
	ak = 200
	al = c
	am = h
	an = j
	ao = 0
	goto l
bz:
	eO = eN + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = eO
	bC = o
	cy = eO
	goto ag
bB:
	hI = m.G25
	if cx == hI {
		hJ = m.G25
		hK = *(*int32)(unsafe.Add(a, uint32(hJ)+44))
		hL = m.T0[hK].(func(*base.Module, int32) int32)(m, o)
		a = m.M
		bB = hL
		goto ah
	}
	hM = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[59])))
	hO = m.Env.PyObject_Format(m, o, hN)
	a = m.M
	bB = hO
	goto ah
bC:
	hP = *(*int32)(unsafe.Add(a, uint32(o)))
	bC = bB
	cy = hP
	goto ag
bA:
	eW = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eW {
		goto ai
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eX
	if eX != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ai:
	eY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eY {
		goto aj
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eZ
	if eZ != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aj:
	e0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < e0 {
		goto ak
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = e1
	if e1 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ak:
	e2 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < e2 {
		goto al
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = e3
	if e3 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
al:
	ay = k
	az = eU
	aA = c
	aB = h
	aC = j
	goto s
bD:
	cE = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = h7
	fp = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fp
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fp
	h8 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = h8
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = v
	fq = *(*int32)(unsafe.Add(a, uint32(v)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = z
	fr = *(*int32)(unsafe.Add(a, uint32(z)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = B
	bP = 7
	h9 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	ia = *(*int32)(unsafe.Add(a, uint32(z)+8))
	ib = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cF = 25
	cG = 31
	cH = 2
	fs = *(*int32)(unsafe.Add(a, uint32(B)+16))
	ft = Fn7150(m, b+160, bP, h9+ia+ib+9, fr<<(uint(cF)%32)>>(uint(cG)%32)+int32(uint32(fr)>>(uint(cH)%32))&bP|(fq<<(uint(cF)%32)>>(uint(cG)%32)+int32(uint32(fq)>>(uint(cH)%32))&bP)|(fs<<(uint(cF)%32)>>(uint(cG)%32)+int32(uint32(fs)>>(uint(cH)%32))&bP))
	a = m.M
	if ft != 0 {
		goto bE
	}
	bQ = 0
	A = B
	K = z
	L = bQ
	N = v
	O = 197
	P = e
	Q = s
	R = t
	S = bQ
	T = bQ
	U = bQ
	goto b
aI:
	fk = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fk {
		goto am
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fl
	if fl != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
am:
	h3 = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[56])))
	z = m.Env.PyObject_Format(m, s, h4)
	a = m.M
	if z == 0 {
		cD = 0
		bW = v
		bX = t
		bY = cD
		bZ = 197
		b0 = e
		b1 = cD
		b2 = s
		b3 = cD
		goto aB
	}
	h5 = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[56])))
	B = m.Env.PyObject_Format(m, t, h6)
	a = m.M
	if B != 0 {
		goto bD
	}
	fm = z
	fn = v
	fo = 197
	goto aJ
bE:
	fu = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fu {
		goto an
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fv
	if fv != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
an:
	fw = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fw {
		goto ao
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fx
	if fx != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ao:
	fy = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fy {
		goto ap
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fz
	if fz != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ap:
	ay = t
	az = ft
	aA = e
	aB = 0
	aC = s
	goto s
}
func Fn7964(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bx, eU, b, by, aw, bz, aY, bA, aZ, bB, a0, bC, eV, eW, a1, bD int32
	var a2, bE, a3, bF, ax, eX, eY, eZ, e0, e1, bG, bH, a4, a5, e2, a6 int32
	var a7, J, K, e3, e4, e5, e6, bI, c, e7, L, u, bJ, e8, bK, e9 int32
	var N, O, fa, fb, d, v, ab, bL, bM, bN, bO, fc, bP, fd, bQ, fe int32
	var ff, P, bR, fg, fh, Q, ac, bS, bT, a8, a9, bU, bV, q, ay, w int32
	var az, x, bW, bX, bY, bZ, b0, b1, ba, b2, b3, fi, bb, fj, ad, b4 int32
	var b5, fk, fl, fm, b6, i, fn, b7, fo, b8, fp, fq, g, b9, ca, cb int32
	var fr, cc, fs, cd, ft, fu, y, fv, fw, aA, bc, ce, cf, cg, ch, z int32
	var ae, ci, cj, fx, r, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu int32
	var cv, cw, cx, bd, A, af, fy, be, B, fz, cy, bf, cz, bg, cA, fA int32
	var C, f, e, cB, fB, fC, aB, aC, cC, cD, cE, cF, R, ag, cG, cH int32
	var ah, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, s, aD, cT, D int32
	var fD, cU, fE, fF, fG, fH, fI, bh, cV, bi, cW, fJ, cX, bj, cY, fK int32
	var fL, bk, aE, fM, bl, fN, ai, cZ, c0, fO, fP, fQ, c1, j, fR, c2 int32
	var fS, c3, fT, fU, k, c4, c5, c6, fV, fW, aj, ak, c7, c8, bm, bn int32
	var c9, da, t, aF, E, aG, db, al, dc, dd, de, df, aH, dg, dh, aI int32
	var di, dj, aJ, dk, dl, dm, aK, dn, do, dp, dq, dr, ds, dt, F, G int32
	var du, aL, dv, dw, dx, dy, dz, dA, dB, dC, dD, l, dE, dF, fX, bo int32
	var fY, am, dG, dH, fZ, f0, f1, bp, bq, dI, H, f2, dJ, f3, dK, f4 int32
	var f5, h, br, dL, dM, dN, bs, an, f6, f7, f8, f9, bt, ga, gb, aM int32
	var bu, dO, dP, dQ, dR, S, dS, dT, dU, gc, I, dV, gd, aN, dW, dX int32
	var bv, dY, dZ, d0, d1, d2, d3, ao, d4, d5, ge, gf, gg, d6, d7, d8 int32
	var T, U, V, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el int32
	var bw, n, o, W, X, Y, p, Z, aa, aO, em, en, aP, eo, ep, eq int32
	var er, es, et, aQ, eu, ev, ew, ex, ey, ap, aq, ar, as, at, ez, eA int32
	var eB, eC, eD, eE, eF, eG, aR, eH, eI, aS, eJ, eK, aT, eL, eM, au int32
	var aU, gh, gi, gj, aV, eN, eO, aW, eP, eQ, aX, eR, eS, eT, av int32
	var gk, gl int64
	_, _ = eZ, gj
	bx = 0
	eU = m.G0
	b = eU - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	by = m.G1
	gk = *(*int64)(unsafe.Add(a, uint32(by)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(by)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gl
	if l3 == bx {
		goto R
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aw < 0 {
		goto f
	}
	if aw == 0 {
		goto R
	}
	bz = l1 + l2<<2
	switch l2 {
	case 0:
		goto au
	case 1:
		goto S
	case 2:
		goto T
	case 3:
		goto av
	default:
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	ax = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ax + 107534
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ax + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ax + 27185
	eX = m.G10
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	eZ = m.Env.PyErr_Format(m, eY, ax+122245, b)
	a = m.M
g:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aW == 0 {
		goto k
	}
	eP = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eP {
		goto k
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = eQ
	if eQ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
k:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aX == 0 {
		goto l
	}
	eR = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eR {
		goto l
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = eS
	if eS != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
l:
	eT = m.G1
	Fn7809(m, eT+105692, 899, eT+1441)
	a = m.M
	av = 0
h:
	m.G0 = b + 112
	return av
f:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aV == 0 {
		goto g
	}
	eN = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eN {
		goto g
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = eO
	if eO != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	aU = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aU + 107534
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aU + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aU + 27185
	gh = m.G10
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	gj = m.Env.PyErr_Format(m, gi, aU+122245, b+32)
	a = m.M
	goto f
ax:
	au = K + 2
	goto c
ay:
	au = K + 3
	goto c
az:
	au = l2 + a5
	goto c
i:
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	L = *(*int32)(unsafe.Add(a, uint32(b)+88))
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = u
	bJ = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e8
	bK = 901
	e9 = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[66])))
	N = Fn7794(m, e9, b+64, 1, u, u)
	a = m.M
	if N != 0 {
		goto aA
	}
	O = 0
	n = O
	o = O
	W = O
	X = O
	Y = O
	p = u
	Z = bK
	aa = O
d:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aO == 0 {
		goto m
	}
	em = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < em {
		goto m
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = en
	if en != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
m:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aP == 0 {
		goto n
	}
	eo = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eo {
		goto n
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ep
	if ep != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
n:
	if o == 0 {
		goto o
	}
	eq = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eq {
		goto o
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = er
	if er != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
o:
	if n == 0 {
		goto p
	}
	es = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < es {
		goto p
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = et
	if et != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aQ == 0 {
		goto q
	}
	eu = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eu {
		goto q
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ev
	if ev != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
q:
	if p == 0 {
		goto r
	}
	ew = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ew {
		goto r
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ex
	if ex != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
r:
	ey = m.G1
	Fn7809(m, ey+105692, Z, ey+1441)
	a = m.M
	ap = 0
	aq = W
	ar = X
	as = Y
	at = aa
aB:
	if at == 0 {
		goto s
	}
	ez = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ez {
		goto s
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = eA
	if eA != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
s:
	if aq == 0 {
		goto t
	}
	eB = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eB {
		goto t
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = eC
	if eC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
t:
	if ar == 0 {
		goto u
	}
	eD = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eD {
		goto u
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = eE
	if eE != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
u:
	if as == 0 {
		goto v
	}
	eF = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < eF {
		goto v
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = eG
	if eG != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
v:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aR == 0 {
		goto w
	}
	eH = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eH {
		goto w
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eI
	if eI != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
w:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aS == 0 {
		goto x
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eJ {
		goto x
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eK
	if eK != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
x:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aT == 0 {
		av = ap
		goto h
	}
	eL = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eL {
		av = ap
		goto h
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eM
	if eM != 0 {
		av = ap
		goto h
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	av = ap
	goto h
U:
	bG = 3
	bH = l2 & bG
	if bH == bG {
		a7 = l2
		goto aC
	}
	a4 = b + 88 + l2<<2
	a5 = 0
aD:
	e2 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if e2 == 0 {
		goto az
	}
	a6 = a5 + 1
	if bH^a6 != 3 {
		a4 = a4 + 4
		a5 = a6
		goto aD
	}
	a7 = l2 + a6
aC:
	if uint32(l2) < 3 {
		goto i
	}
	J = b + 88 + a7<<2
	K = a7
aE:
	e3 = *(*int32)(unsafe.Add(a, uint32(J)))
	if e3 == 0 {
		au = K
		goto c
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(J+4)))
	if e4 != 0 {
		goto aF
	}
	au = K + 1
	goto c
au:
	e0 = m.G1
	e1 = Fn7913(m, l3, bz, b+64, b+88, l2, aw, e0+107534)
	a = m.M
	if e1 < 0 {
		goto f
	}
	goto U
R:
	if l2 != 3 {
		goto aw
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bD = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bD {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bD + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bE {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bE + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < bF {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = bF + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a3
	goto i
S:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bC = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < bC {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = bC + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a0
	eV = m.G1
	eW = Fn7913(m, l3, bz, b+64, b+88, l2, aw, eV+107534)
	a = m.M
	if eW < 0 {
		goto f
	}
	if 2 < uint32(l2) {
		goto i
	}
	goto U
T:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bB {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bB + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aZ
	goto S
av:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bA {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bA + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aY
	goto T
aF:
	e5 = *(*int32)(unsafe.Add(a, uint32(J+8)))
	if e5 == 0 {
		goto ax
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(J+12)))
	if e6 == 0 {
		goto ay
	}
	bI = K + 4
	if bI != 3 {
		J = J + 16
		K = bI
		goto aE
	}
	goto i
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = N
	fa = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[65])))
	d = Fn7795(m, N, fb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	v = 0
	if d == v {
		n = v
		o = v
		W = v
		X = v
		Y = v
		p = u
		Z = bK
		aa = v
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ab + 1
	if ab == 1073741823 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	bL = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bL {
		goto V
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bM
	if bM != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
V:
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bO {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bO + 1
aM:
	fc = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[67])))
	fd = *(*int32)(unsafe.Add(a, uint32(L)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(fd)+72))
	if bQ == 0 {
		goto aN
	}
	fe = m.T0[bQ].(func(*base.Module, int32, int32) int32)(m, L, bP)
	a = m.M
	P = fe
aO:
	if P != 0 {
		goto aP
	}
	bR = 0
	ej = bR
	ek = c
	el = bR
aQ:
	bw = 0
	n = ej
	o = ek
	W = bw
	X = bw
	Y = bw
	p = el
	Z = 903
	aa = d
	goto d
aN:
	ff = m.Env.PyObject_GetAttr(m, L, bP)
	a = m.M
	P = ff
	goto aO
aP:
	fg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fh = m.G27
	if fg == fh {
		goto aR
	}
	q = 0
	ay = b + 68
	w = c
	az = -2147483647
z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	x = Fn7802(m, w, ay, az)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
	if q == 0 {
		goto A
	}
	bW = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bW {
		goto A
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bX
	if bX != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	bY = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bY {
		goto W
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bZ
	if bZ != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
W:
	b0 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b0 {
		goto X
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = b1
	if b1 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
X:
	if x != 0 {
		goto aS
	}
	ba = 0
	ej = ba
	ek = ba
	el = ba
	goto aQ
aR:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Q
	ac = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bS {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bS + 1
aT:
	bT = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bT {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bT + 1
aU:
	a8 = 2
	a9 = b + 64
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bU {
		q = Q
		ay = a9
		w = ac
		az = a8
		goto z
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bV
	if bV != 0 {
		q = Q
		ay = a9
		w = ac
		az = a8
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = Q
	ay = a9
	w = ac
	az = a8
	goto z
aS:
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b2
	b3 = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[68])))
	bb = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[69])))
	fj = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, fi, bb, fj)
	a = m.M
	if ad == b2 {
		goto aV
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < b4 {
		i = ad
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = b4 + 1
	i = ad
Y:
	fn = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[70])))
	fo = *(*int32)(unsafe.Add(a, uint32(i)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(fo)+72))
	if b8 == 0 {
		goto aW
	}
	fp = m.T0[b8].(func(*base.Module, int32, int32) int32)(m, i, b7)
	a = m.M
	g = fp
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	b9 = 904
	if g != 0 {
		goto aY
	}
	eb = i
	ec = 0
	ed = b9
aZ:
	ee = eb
	ef = 0
	eg = ec
	eh = ed
a0:
	ei = 0
	n = ee
	o = ef
	W = x
	X = ei
	Y = ei
	p = eg
	Z = eh
	aa = d
	goto d
Z:
	eb = 0
	ec = d9
	ed = ea
	goto aZ
aa:
	d9 = 0
	ea = 904
	goto Z
aV:
	b5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b5 == 0 {
		goto a1
	}
	fk = m.G13
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	fm = m.Env.PyErr_GivenExceptionMatches(m, b5, fl)
	a = m.M
	if fm == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a1:
	b6 = Fn7812(m, bb)
	a = m.M
	if b6 == 0 {
		goto aa
	}
	i = b6
	goto Y
aW:
	fq = m.Env.PyObject_GetAttr(m, i, b7)
	a = m.M
	g = fq
	goto aX
aY:
	ca = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ca {
		goto ab
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cb
	if cb != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ab:
	fr = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[71])))
	fs = *(*int32)(unsafe.Add(a, uint32(L)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(fs)+72))
	if cd == 0 {
		goto a2
	}
	ft = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, L, cc)
	a = m.M
	y = ft
a3:
	if y != 0 {
		goto a4
	}
	d9 = 0
	ea = 905
	goto Z
a2:
	fu = m.Env.PyObject_GetAttr(m, L, cc)
	a = m.M
	y = fu
	goto a3
a4:
	fv = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fw = m.G27
	if fv == fw {
		goto a5
	}
	z = 0
	ae = g
	ci = -2147483647
	cj = b + 68
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	fx = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = r
	if r == 0 {
		cw = y
		cx = z
		goto a7
	}
	ck = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ck {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ck + 1
a8:
	cl = m.Env.PyObject_Vectorcall(m, ae, cj, ci, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cl
	if z == 0 {
		goto B
	}
	cm = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cm {
		goto B
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cn
	if cn != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
B:
	co = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < co {
		goto ac
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cp
	if cp != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ac:
	cq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cq {
		goto ad
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cr
	if cr != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ad:
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ct {
		goto ae
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cu
	if cu != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ae:
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cv
	if cl != 0 {
		goto a9
	}
	cw = cs
	cx = cv
a7:
	ee = cw
	ef = cx
	eg = 0
	eh = b9
	goto a0
a5:
	aA = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ce {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = ce + 1
ba:
	cf = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cf {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = cf + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aA
	cg = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cg {
		goto af
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ch
	if ch != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
af:
	z = bc
	ae = aA
	ci = 2
	cj = b + 64
	goto a6
a9:
	bd = b + 68
	A = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	af = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fy = *(*int32)(unsafe.Add(a, uint32(af)+92))
	be = fy
bc:
	B = *(*int32)(unsafe.Add(a, uint32(be)))
	if B == 0 {
		goto bd
	}
	fz = m.G5
	if B != fz {
		goto be
	}
bd:
	cy = *(*int32)(unsafe.Add(a, uint32(be)+4))
	if cy != 0 {
		be = cy
		goto bc
	}
	bf = 0
	C = bf
	f = bf
	e = bf
bf:
	cB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cB {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cB + 1
bg:
	fB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fC = m.G27
	if fB == fC {
		goto bh
	}
	R = 0
	ag = c
	cG = bd
	cH = -2147483647
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e7
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	ah = Fn7802(m, ag, cG, cH)
	a = m.M
	if R == 0 {
		goto C
	}
	cI = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cI {
		goto C
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cJ
	if cJ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	cK = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cK {
		goto ag
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cL
	if cL != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ag:
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cM
	if ah == cM {
		goto bj
	}
	if e == 0 {
		goto D
	}
	cN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cN {
		goto D
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cO
	if cO != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
D:
	if C == 0 {
		goto E
	}
	cP = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cP {
		goto E
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cQ
	if cQ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
E:
	if f == 0 {
		l = ah
		goto a
	}
	cR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cR {
		l = ah
		goto a
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cS
	if cS != 0 {
		l = ah
		goto a
	}
	dD = ah
bk:
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	l = dD
a:
	dE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dE
	dF = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[68])))
	bo = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[69])))
	fY = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, fX, bo, fY)
	a = m.M
	if am == dE {
		goto bl
	}
	dG = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dG {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = dG + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = am
	H = am
bn:
	f2 = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[73])))
	f3 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(f3)+72))
	if dK == 0 {
		goto bo
	}
	f4 = m.T0[dK].(func(*base.Module, int32, int32) int32)(m, H, dJ)
	a = m.M
	h = f4
bp:
	br = 917
	if h != 0 {
		goto bq
	}
	dL = 0
	T = dL
	U = dL
	V = br
e:
	n = T
	o = 0
	W = x
	X = A
	Y = l
	p = U
	Z = V
	aa = d
	goto d
be:
	cz = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cz {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = cz + 1
br:
	bg = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < cA {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = cA + 1
bs:
	fA = m.Env.PyException_GetTraceback(m, B)
	a = m.M
	C = B
	f = fA
	e = bg
	goto bf
bh:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cC {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = cC + 1
bt:
	cD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cD {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = cD + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aC
	cE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cE {
		goto ah
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cF
	if cF != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ah:
	R = aB
	ag = aC
	cG = b + 64
	cH = 2
	goto bi
bj:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = s
	aD = 909
	cT = *(*int32)(unsafe.Add(a, uint32(af)+88))
	if cT == s {
		F = s
		G = aD
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(cT)+4))
	if D == d {
		goto F
	}
	fD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(fD)+84))
	if cU&67108864 == 0 {
		goto bv
	}
	fE = Fn7922(m, D, d)
	a = m.M
	bk = fE
ai:
	if bk == 0 {
		F = s
		G = aD
		goto b
	}
F:
	aE = m.G1
	Fn7809(m, aE+105692, 909, aE+1441)
	a = m.M
	Fn7942(m, af, b+108, b+100, b+104)
	a = m.M
	fM = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[68])))
	bl = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[69])))
	fN = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, fM, bl, fN)
	a = m.M
	if ai == 0 {
		goto bw
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cZ {
		j = ai
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = cZ + 1
	j = ai
aj:
	fR = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[74])))
	fS = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(fS)+72))
	if c3 == 0 {
		goto bx
	}
	fT = m.T0[c3].(func(*base.Module, int32, int32) int32)(m, j, c2)
	a = m.M
	k = fT
by:
	c4 = 911
	if k != 0 {
		goto bz
	}
	F = j
	G = c4
b:
	du = *(*int32)(unsafe.Add(a, uint32(af)+92))
	aL = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(du))) = C
	if aL == 0 {
		goto G
	}
	dv = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dv {
		goto G
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dw
	if dw != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
G:
	if e == 0 {
		goto H
	}
	dx = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dx {
		goto H
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dy
	if dy != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
H:
	dz = 0
	if f == dz {
		goto I
	}
	dA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dA {
		goto I
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dB
	if dB != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
I:
	dC = 0
	n = dz
	o = dC
	W = x
	X = A
	Y = dC
	p = F
	Z = G
	aa = d
	goto d
bv:
	fF = *(*int32)(unsafe.Add(a, uint32(D)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(fF)+84))
	if -1 < fG {
		goto j
	}
	if -1 < cU {
		goto j
	}
	fH = *(*int32)(unsafe.Add(a, uint32(D)+84))
	if fH&1073741824 == 0 {
		goto j
	}
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if fI&64 == 0 {
		goto j
	}
	bh = *(*int32)(unsafe.Add(a, uint32(D)+172))
	if bh == 0 {
		goto bA
	}
	cV = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	if cV < 1 {
		F = s
		G = aD
		goto b
	}
	bi = bh + 16
	cW = cV
bB:
	fJ = *(*int32)(unsafe.Add(a, uint32(bi)))
	if fJ == d {
		goto F
	}
	cX = cW + -1
	if cX == 0 {
		F = s
		G = aD
		goto b
	}
	bi = bi + 4
	cW = cX
	goto bB
j:
	fL = m.Env.PyErr_GivenExceptionMatches(m, D, d)
	a = m.M
	bk = fL
	goto ai
bA:
	bj = D
bC:
	if bj == 0 {
		goto bD
	}
	cY = *(*int32)(unsafe.Add(a, uint32(bj)+128))
	if cY != d {
		bj = cY
		goto bC
	}
	goto F
bD:
	fK = m.G15
	bk = base.B2i32(d == fK)
	goto ai
ak:
	F = s
	G = 911
	goto b
bw:
	c0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c0 == 0 {
		goto bE
	}
	fO = m.G13
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	fQ = m.Env.PyErr_GivenExceptionMatches(m, c0, fP)
	a = m.M
	if fQ == 0 {
		goto ak
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bE:
	c1 = Fn7812(m, bl)
	a = m.M
	if c1 == 0 {
		goto ak
	}
	j = c1
	goto aj
bx:
	fU = m.Env.PyObject_GetAttr(m, j, c2)
	a = m.M
	k = fU
	goto by
bz:
	c5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c5 {
		goto al
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c6
	if c6 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
al:
	fV = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fW = m.G27
	if fV == fW {
		goto bF
	}
	t = 0
	aF = -2147483648
	E = k
	aG = bd
J:
	db = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = db
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	al = Fn7802(m, E, aG, aF)
	a = m.M
	if t == db {
		goto K
	}
	dc = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dc {
		goto K
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dd
	if dd != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
K:
	de = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < de {
		goto am
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = df
	if df != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
am:
	if al != 0 {
		goto bG
	}
	F = 0
	G = c4
	goto b
bF:
	aj = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(k)+12))
	c7 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < c7 {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = c7 + 1
bH:
	c8 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < c8 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = c8 + 1
bI:
	bm = 1
	bn = b + 64
	c9 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c9 {
		t = ak
		aF = bm
		E = aj
		aG = bn
		goto J
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = da
	if da != 0 {
		t = ak
		aF = bm
		E = aj
		aG = bn
		goto J
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	t = ak
	aF = bm
	E = aj
	aG = bn
	goto J
bG:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aH == 0 {
		goto L
	}
	dg = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dg {
		goto L
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dh
	if dh != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
L:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aI == 0 {
		goto M
	}
	di = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < di {
		goto M
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dj
	if dj != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
M:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aJ == 0 {
		goto N
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dk {
		goto N
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dl
	if dl != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
N:
	dm = *(*int32)(unsafe.Add(a, uint32(af)+92))
	aK = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = C
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dn
	if aK == dn {
		goto O
	}
	do = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < do {
		goto O
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dp
	if dp != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
O:
	if e == 0 {
		goto P
	}
	dq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dq {
		goto P
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dr
	if dr != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
P:
	if f == 0 {
		l = al
		goto a
	}
	ds = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ds {
		l = al
		goto a
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dt
	if dt == 0 {
		dD = al
		goto bk
	}
	l = al
	goto a
bl:
	dH = m.Env.PyErr_Occurred(m)
	a = m.M
	if dH == 0 {
		goto an
	}
	fZ = m.G13
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f1 = m.Env.PyErr_GivenExceptionMatches(m, dH, f0)
	a = m.M
	if f1 != 0 {
		goto bJ
	}
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bp
	T = bp
	U = bp
	V = 917
	goto e
an:
	bq = Fn7812(m, bo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bq
	if bq != 0 {
		H = bq
		goto bn
	}
	dI = 0
	T = dI
	U = dI
	V = 917
	goto e
bJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto an
bo:
	f5 = m.Env.PyObject_GetAttr(m, H, dJ)
	a = m.M
	h = f5
	goto bp
bq:
	dM = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dM {
		goto ao
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dN
	if dN != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ao:
	bs = 0
	an = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[75])))
	f7 = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[76])))
	f8 = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[68])))
	f9 = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[77])))
	bt = Fn7799(m, an+847632, bs, f6, bs, f7, f8, f9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bt
	if bt == 0 {
		T = h
		U = bs
		V = 918
		goto e
	}
	ga = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gb = m.G27
	if ga == gb {
		goto bK
	}
	S = h
	dS = 0
	dT = -2147483648
	dU = bd
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dS
	gc = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[78])))
	if I == 0 {
		d4 = S
		goto bM
	}
	dV = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dV {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = dV + 1
bN:
	gd = m.Env.PyObject_Vectorcall(m, S, dU, dT, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gd
	aN = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aN == 0 {
		goto Q
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dW {
		goto Q
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dX
	if dX != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	bv = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dY = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < dY {
		goto ap
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = dZ
	if dZ != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	d0 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < d0 {
		goto aq
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = d1
	if d1 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aq:
	d2 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < d2 {
		goto ar
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = d3
	if d3 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ar:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ao != 0 {
		goto bO
	}
	d4 = 0
bM:
	T = d4
	U = 0
	V = br
	goto e
bK:
	aM = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aM
	bu = *(*int32)(unsafe.Add(a, uint32(h)+8))
	dO = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dO {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = dO + 1
bP:
	dP = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < dP {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = dP + 1
bQ:
	dQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dQ {
		goto as
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dR
	if dR != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
as:
	S = bu
	dS = aM
	dT = 1
	dU = b + 64
	goto bL
bO:
	d5 = 0
	ge = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[79])))
	gg = m.Env.PyObject_SetItem(m, A, gf, ao)
	a = m.M
	if !(d5 <= gg) {
		T = 0
		U = d5
		V = br
		goto e
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < d6 {
		goto at
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = d7
	if d7 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	d8 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < d8 {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = d8 + 1
bR:
	ap = A
	aq = x
	ar = A
	as = l
	at = d
	goto aB
}
func Fn8246(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dU, b, aY, dV, ac, aZ, at, a0, au, a1, dW, dX, av, a2, aw, a3 int32
	var ad, dY, dZ, d0, d1, d2, a4, ax, ay, a5, d3, a6, a7, az, R, S int32
	var d4, d5, d6, d7, a8, B, e, g, a9, ba, bb, d8, d9, ea, aA, ae int32
	var aB, eb, ec, bc, bd, be, ed, ee, bf, ef, eg, eh, T, ei, ej, w int32
	var bg, bh, bi, bj, bk, U, ek, el, af, bl, aC, bm, bn, bo, em, c int32
	var X, aD, aE, en, eo, bp, ep, bq, eq, br, er, es, q, et, bs, eu int32
	var bt, ev, ew, bu, aF, bv, bw, bx, ex, by, bz, I, bA, bB, ey, bC int32
	var ez, bD, eA, eB, u, eC, bE, eD, bF, eE, eF, aG, bG, bH, eG, bI int32
	var bJ, bK, ag, bL, bM, bN, bO, bP, bQ, bR, f, bS, aH, eH, eI, bT int32
	var bU, bV, eJ, eK, bW, eL, eM, eN, V, eO, eP, x, bX, bY, bZ, b0 int32
	var b1, b2, eQ, eR, b3, b4, aI, b5, b6, b7, b8, d, eS, b9, eT, ca int32
	var eU, eV, r, eW, cb, eX, cc, eY, eZ, cd, ce, e0, cf, cg, ch, ci int32
	var e1, e2, e3, cj, ah, ck, cl, cm, cn, e4, e5, e6, e7, co, cp, cq int32
	var cr, N, cs, ct, cu, aJ, cv, cw, e8, e9, fa, fb, fc, fd, fe, ff int32
	var fg, fh, fi, J, cx, cy, fj, cz, fk, fl, fm, cA, cB, cC, cD, fn int32
	var fo, s, cE, cF, fp, Y, fq, fr, aK, fs, ft, fu, cG, C, fv, fw int32
	var fx, fy, fz, aL, cH, cI, cJ, fA, Z, cK, cL, cM, fB, fC, cN, fD int32
	var cO, fE, cP, fF, fG, v, fH, cQ, fI, cR, fJ, fK, cS, cT, cU, fL int32
	var cV, cW, cX, ai, cY, cZ, c0, c1, fM, fN, fO, c2, fP, c3, fQ, c4 int32
	var fR, fS, D, fT, c5, fU, c6, fV, fW, W, c7, c8, c9, fX, fY, aj int32
	var da, db, dc, dd, de, df, dg, dh, y, z, E, F, G, H, K, A int32
	var di, dj, dk, dl, dm, dn, do, fZ, f0, f1, l, t, n, o, p, dp int32
	var dq, dr, ds, aM, aN, aO, aP, aQ, dt, du, dv, h, i, j, k, dw int32
	var dx, aR, dy, dz, f2, dA, aS, dB, dC, aT, dD, dE, aU, aV, aW, aX int32
	var ak, al, am, an, dF, dG, O, P, Q, dH, dI, dJ, dK, L, ao, dL int32
	var dM, ap, dN, dO, aa, aq, f3, f4, f5, ar, dP, dQ, as, dR, dS, dT int32
	var ab int32
	var f6 int64
	_, _ = d0, f5
	dU = m.G0
	b = dU - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aY = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dV
	f6 = *(*int64)(unsafe.Add(a, uint32(aY)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f6
	if l3 == 0 {
		goto w
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ac < 0 {
		goto i
	}
	if ac == 0 {
		goto w
	}
	aZ = l1 + l2<<2
	switch l2 {
	case 0:
		goto aj
	case 1:
		goto x
	case 2:
		goto ak
	default:
	}
al:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ad + 75033
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ad + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ad + 27185
	dY = m.G10
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = m.Env.PyErr_Format(m, dZ, ad+122245, b)
	a = m.M
j:
	as = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if as == 0 {
		goto p
	}
	dR = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dR {
		goto p
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dS
	if dS != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
p:
	dT = m.G1
	Fn8000(m, dT+74993, 1213, dT+3548)
	a = m.M
	ab = 0
k:
	m.G0 = b + 80
	return ab
i:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ar == 0 {
		goto j
	}
	dP = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dP {
		goto j
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dQ
	if dQ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	goto j
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aq + 75033
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aq + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aq + 27185
	f3 = m.G10
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	f5 = m.Env.PyErr_Format(m, f4, aq+122245, b+32)
	a = m.M
	goto i
am:
	aa = R + 2
	goto e
an:
	aa = R + 3
	goto e
l:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	e = *(*int32)(unsafe.Add(a, uint32(b)+56))
	g = m.Env.PyDict_New(m)
	a = m.M
	if g != 0 {
		goto ao
	}
	a9 = m.G1
	Fn8000(m, a9+74993, 1220, a9+3548)
	a = m.M
	L = 0
m:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ao == 0 {
		goto q
	}
	dL = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dL {
		goto q
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dM
	if dM != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
q:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ap == 0 {
		ab = L
		goto k
	}
	dN = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dN {
		ab = L
		goto k
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dO
	if dO != 0 {
		ab = L
		goto k
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	ab = L
	goto k
y:
	a4 = (2 - l2) & 3
	if a4 == 0 {
		az = l2
		goto ap
	}
	ax = l2
	ay = b + 56 + l2<<2
	a5 = a4
aq:
	d3 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if d3 == 0 {
		aa = ax
		goto e
	}
	a6 = ax + 1
	a7 = a5 + -1
	if a7 != 0 {
		ax = a6
		ay = ay + 4
		a5 = a7
		goto aq
	}
	az = a6
ap:
	if uint32(l2+1) < 3 {
		goto l
	}
	R = az
	S = b + 56 + az<<2
ar:
	d4 = *(*int32)(unsafe.Add(a, uint32(S)))
	if d4 == 0 {
		aa = R
		goto e
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(S+4)))
	if d5 != 0 {
		goto as
	}
	aa = R + 1
	goto e
aj:
	d1 = m.G1
	d2 = Fn8137(m, l3, aZ, b+64, b+56, l2, ac, d1+75033)
	a = m.M
	if d2 < 0 {
		goto i
	}
	goto y
w:
	if l2 != 2 {
		goto al
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < a2 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = a2 + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < a3 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = a3 + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aw
	goto l
x:
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	a1 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < a1 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = a1 + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = au
	dW = m.G1
	dX = Fn8137(m, l3, aZ, b+64, b+56, l2, ac, dW+75033)
	a = m.M
	if dX < 0 {
		goto i
	}
	if 1 < uint32(l2) {
		goto l
	}
	goto y
ak:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < a0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = a0 + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = at
	goto x
as:
	d6 = *(*int32)(unsafe.Add(a, uint32(S+8)))
	if d6 == 0 {
		goto am
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(S+12)))
	if d7 == 0 {
		goto an
	}
	a8 = R + 4
	if a8 != 2 {
		R = a8
		S = S + 16
		goto ar
	}
	goto l
ao:
	ba = 0
	bb = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[82])))
	d9 = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[83])))
	ea = m.Env.PyDict_SetItem(m, g, d8, d9)
	a = m.M
	if ba <= ea {
		goto ax
	}
	aA = 0
	E = aA
	F = aA
	G = aA
	H = ba
	K = 1220
	A = g
d:
	di = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < di {
		goto z
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dj
	if dj != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
z:
	dk = m.G1
	Fn8000(m, dk+74993, K, dk+3548)
	a = m.M
	if F == 0 {
		goto ay
	}
	dx = E
	aR = F
	dy = G
	dz = H
az:
	f2 = *(*int32)(unsafe.Add(a, uint32(aR)))
	dA = dx
	aS = aR
	dB = 0
	dC = dy
	aT = f2
	dD = dz
aA:
	if 1073741823 < aT {
		goto A
	}
	dE = aT + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = dE
	if dE != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
A:
	aU = dA
	aV = dC
	aW = dD
	aX = dB
aB:
	if aV == 0 {
		O = aU
		P = aW
		Q = aX
		goto r
	}
	ak = aU
	al = aV
	am = aW
	an = aX
aC:
	dF = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dF {
		O = ak
		P = am
		Q = an
		goto r
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dG
	if dG != 0 {
		O = ak
		P = am
		Q = an
		goto r
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	O = ak
	P = am
	Q = an
r:
	if P == 0 {
		goto s
	}
	dH = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dH {
		goto s
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dI
	if dI != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
s:
	if O == 0 {
		L = Q
		goto m
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dJ {
		L = Q
		goto m
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dK
	if dK != 0 {
		L = Q
		goto m
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	L = Q
	goto m
a:
	dw = m.G1
	Fn8000(m, dw+74993, j, dw+3548)
	a = m.M
	dx = h
	aR = g
	dy = i
	dz = k
	goto az
B:
	dv = 0
	h = dv
	i = du
	j = aB
	k = dv
	goto a
C:
	h = aE
	i = c
	j = dt
	k = 0
	goto a
t:
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	h = aM
	i = aN
	j = aO
	k = aP
	goto a
b:
	dp = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dp {
		goto D
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dq
	if dq != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
D:
	if p != 0 {
		goto aD
	}
	h = l
	i = c
	j = n
	k = o
	goto a
E:
	fZ = m.G1
	f0 = m.G16
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	m.Env.PyErr_SetString(m, f1, fZ+50997)
	a = m.M
	l = dl
	t = dm
	n = dn
	o = do
	p = 0
	goto b
u:
	h = 0
	i = c
	j = aH
	k = f
	goto a
ax:
	ae = 0
	aB = 1222
	eb = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[84])))
	bc = m.Env.PySequence_Contains(m, B, ec)
	a = m.M
	if bc < ae {
		du = ae
		goto B
	}
	if bc != 1 {
		goto aE
	}
	bd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bd {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bd + 1
aF:
	be = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ed = m.G9
	ee = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[84])))
	if be == ed {
		goto aG
	}
	ef = m.G33
	if be != ef {
		goto aH
	}
aG:
	eg = Fn8158(m, B, bf)
	a = m.M
	T = eg
aI:
	if T == 0 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = T
	ei = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	w = m.Env.PyObject_VectorcallMethod(m, ej, b+64, int32(-2147483646), int32(0))
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bg {
		goto F
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bh
	if bh != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
F:
	bi = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bi {
		goto G
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bj
	if bj != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
G:
	if w != 0 {
		goto aK
	}
	du = 0
	goto B
c:
	h = y
	i = c
	j = z
	k = f
	goto a
H:
	if cw != 0 {
		goto I
	}
	e8 = m.G5
	if f != e8 {
		goto I
	}
	e9 = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[86])))
	fb = m.G22
	fc = m.Env.PyDict_SetItem(m, g, fa, fb)
	a = m.M
	fd = m.G5
	if 0 <= fc {
		goto f
	}
	h = d
	i = c
	j = 1245
	k = fd
	goto a
aL:
	ct = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ct {
		y = bS
		z = aH
		goto c
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cu
	aJ = 0
	cv = 1235
	if cu == aJ {
		aM = aJ
		aN = c
		aO = cv
		aP = f
		aQ = e
		goto t
	}
	h = aJ
	i = c
	j = cv
	k = f
	goto a
aJ:
	cp = 0
	cq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cq {
		h = cp
		i = ae
		j = aB
		k = cp
		goto a
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cr
	N = 0
	cs = 1222
	if cr == N {
		aM = N
		aN = N
		aO = cs
		aP = N
		aQ = e
		goto t
	}
	h = N
	i = N
	j = cs
	k = N
	goto a
g:
	aD = 0
	if c == aD {
		h = aD
		i = X
		j = aB
		k = aD
		goto a
	}
	aE = 0
	en = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[87])))
	bp = m.Env.PySequence_Contains(m, c, eo)
	a = m.M
	if aE <= bp {
		goto aM
	}
	dt = 1223
	goto C
aE:
	em = m.Env.PyDict_New(m)
	a = m.M
	c = em
	X = ae
	goto g
aH:
	eh = m.Env.PyObject_GetItem(m, B, bf)
	a = m.M
	T = eh
	goto aI
aK:
	bk = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bk {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bk + 1
aN:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = U
	ek = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	af = m.Env.PyObject_VectorcallMethod(m, el, b+64, int32(-2147483647), U)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bl {
		c = af
		X = U
		goto g
	}
	aC = bl + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aC
	if aC != 0 {
		bn = aC
		goto aO
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bm {
		c = af
		X = U
		goto g
	}
	bn = bm
aO:
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bo
	if bo != 0 {
		c = af
		X = U
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	c = af
	X = U
	goto g
aM:
	if bp != 0 {
		goto aP
	}
	ep = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[89])))
	eq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	br = *(*int32)(unsafe.Add(a, uint32(eq)+72))
	if br == 0 {
		goto aQ
	}
	er = m.T0[br].(func(*base.Module, int32, int32) int32)(m, c, bq)
	a = m.M
	q = er
aR:
	if q != 0 {
		goto aS
	}
	dt = 1224
	goto C
J:
	ck = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ck {
		goto K
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cl
	if cl != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
K:
	cm = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cm {
		goto L
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cn
	if cn != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
L:
	e4 = m.G22
	if d == e4 {
		goto M
	}
	e5 = m.G21
	if d == e5 {
		goto M
	}
	e6 = m.G5
	if d != e6 {
		goto aT
	}
M:
	e7 = m.G22
	cw = base.B2i32(d == e7)
	goto H
aU:
	cj = m.Env.PyObject_Call(m, r, cb, int32(0))
	a = m.M
	if cj != 0 {
		ah = cj
		goto J
	}
	E = d
	F = g
	G = c
	H = f
	K = 1237
	A = r
	goto d
N:
	e1 = m.G1
	e2 = m.G16
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	m.Env.PyErr_SetString(m, e3, e1+50997)
	a = m.M
	E = cf
	F = g
	G = c
	H = cg
	K = ch
	A = ci
	goto d
h:
	bS = 0
	aH = 1235
	eH = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[90])))
	bT = m.Env.PySequence_Contains(m, B, eI)
	a = m.M
	if bT < bS {
		goto u
	}
	if bT != 1 {
		goto aV
	}
	bU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bU {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bU + 1
aW:
	bV = *(*int32)(unsafe.Add(a, uint32(B)+4))
	eJ = m.G9
	eK = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[90])))
	if bV == eJ {
		goto aX
	}
	eL = m.G33
	if bV != eL {
		goto aY
	}
aX:
	eM = Fn8158(m, B, bW)
	a = m.M
	V = eM
aZ:
	if V == 0 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = V
	eO = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	x = m.Env.PyObject_VectorcallMethod(m, eP, b+64, int32(-2147483646), int32(0))
	a = m.M
	bX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bX {
		goto O
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bY
	if bY != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
O:
	bZ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bZ {
		goto P
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b0
	if b0 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
P:
	if x != 0 {
		goto a0
	}
	y = 0
	z = aH
	goto c
aP:
	bP = m.G5
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < bQ {
		f = bP
		goto h
	}
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(bR))) = bQ + 1
	f = bR
	goto h
aQ:
	es = m.Env.PyObject_GetAttr(m, c, bq)
	a = m.M
	q = es
	goto aR
aS:
	et = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[91])))
	eu = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(eu)+64))
	if bt == 0 {
		goto a1
	}
	ev = m.G1
	ew = m.Env.Py_EnterRecursiveCall(m, ev+12537)
	a = m.M
	if ew == 0 {
		goto a2
	}
	bu = 0
	E = bu
	F = g
	G = c
	H = bu
	K = 1224
	A = q
	goto d
Q:
	bA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bA {
		goto R
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bB
	if bB != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
R:
	ey = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[89])))
	ez = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(ez)+72))
	if bD == 0 {
		goto a3
	}
	eA = m.T0[bD].(func(*base.Module, int32, int32) int32)(m, c, bC)
	a = m.M
	u = eA
a4:
	if u != 0 {
		goto a5
	}
	h = aE
	i = c
	j = 1226
	k = I
	goto a
a1:
	by = 0
	bz = m.Env.PyObject_Call(m, q, bs, by)
	a = m.M
	if bz != 0 {
		I = bz
		goto Q
	}
	E = 0
	F = g
	G = c
	H = by
	K = 1224
	A = q
	goto d
a2:
	aF = 0
	bv = m.T0[bt].(func(*base.Module, int32, int32, int32) int32)(m, q, bs, aF)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bv != 0 {
		I = bv
		goto Q
	}
	bw = 1224
	bx = 0
	ex = m.Env.PyErr_Occurred(m)
	a = m.M
	if ex == bx {
		cf = bx
		cg = aF
		ch = bw
		ci = q
		goto N
	}
	E = 0
	F = g
	G = c
	H = aF
	K = bw
	A = q
	goto d
a3:
	eB = m.Env.PyObject_GetAttr(m, c, bC)
	a = m.M
	u = eB
	goto a4
a5:
	eC = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[92])))
	eD = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(eD)+64))
	if bF == 0 {
		goto a6
	}
	eE = m.G1
	eF = m.Env.Py_EnterRecursiveCall(m, eE+12537)
	a = m.M
	if eF == 0 {
		goto a7
	}
	bK = 0
a8:
	l = 0
	t = u
	n = 1226
	o = I
	p = bK
	goto b
S:
	bL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bL {
		goto T
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bM
	if bM != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
T:
	bN = *(*int32)(unsafe.Add(a, uint32(ag)))
	if bN <= 1073741823 {
		goto a9
	}
	f = I
	goto h
a6:
	bI = 0
	bJ = m.Env.PyObject_Call(m, u, bE, bI)
	a = m.M
	if bJ != 0 {
		ag = bJ
		goto S
	}
	bK = bI
	goto a8
a7:
	aG = 0
	bG = m.T0[bF].(func(*base.Module, int32, int32, int32) int32)(m, u, bE, aG)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bG != 0 {
		ag = bG
		goto S
	}
	bH = 1226
	eG = m.Env.PyErr_Occurred(m)
	a = m.M
	if eG != 0 {
		l = aG
		t = u
		n = bH
		o = I
		p = 0
		goto b
	}
	dl = aG
	dm = u
	dn = bH
	do = I
	goto E
a9:
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = bO
	if bO != 0 {
		f = I
		goto h
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	f = I
	goto h
U:
	eS = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[89])))
	eT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(eT)+72))
	if ca == 0 {
		goto ba
	}
	eU = m.T0[ca].(func(*base.Module, int32, int32) int32)(m, d, b9)
	a = m.M
	r = eU
bb:
	if r != 0 {
		goto bc
	}
	y = d
	z = 1237
	goto c
aV:
	b8 = m.Env.PyDict_New(m)
	a = m.M
	if b8 == 0 {
		goto u
	}
	d = b8
	goto U
aY:
	eN = m.Env.PyObject_GetItem(m, B, bW)
	a = m.M
	V = eN
	goto aZ
a0:
	b1 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b1 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = b1 + 1
bd:
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b2
	eQ = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	b3 = m.Env.PyObject_VectorcallMethod(m, eR, b+64, int32(-2147483647), b2)
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b4 {
		goto v
	}
	aI = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aI
	if aI != 0 {
		b6 = aI
		goto be
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b5 {
		goto v
	}
	b6 = b5
be:
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b7
	if b7 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
v:
	if b3 == 0 {
		goto u
	}
	d = b3
	goto U
ba:
	eV = m.Env.PyObject_GetAttr(m, d, b9)
	a = m.M
	r = eV
	goto bb
bc:
	eW = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[92])))
	eX = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(eX)+64))
	if cc == 0 {
		goto aU
	}
	eY = m.G1
	eZ = m.Env.Py_EnterRecursiveCall(m, eY+12537)
	a = m.M
	if eZ != 0 {
		E = d
		F = g
		G = c
		H = f
		K = 1237
		A = r
		goto d
	}
	cd = m.T0[cc].(func(*base.Module, int32, int32, int32) int32)(m, r, cb, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cd != 0 {
		ah = cd
		goto J
	}
	ce = 1237
	e0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e0 != 0 {
		E = d
		F = g
		G = c
		H = f
		K = ce
		A = r
		goto d
	}
	cf = d
	cg = f
	ch = ce
	ci = r
	goto N
aT:
	co = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= co {
		cw = co
		goto H
	}
	y = d
	z = 1239
	goto c
f:
	cC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cC {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cC + 1
bf:
	cD = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fn
	fo = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	s = m.Env.PyObject_VectorcallMethod(m, fo, b+64, int32(-2147483646), int32(0))
	a = m.M
	cE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cE {
		goto V
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cF
	if cF != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
V:
	if s == 0 {
		goto W
	}
	fp = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[94])))
	fq = m.G5
	if Y != fq {
		goto bg
	}
	fr = m.G5
	if s != fr {
		goto n
	}
	Z = 1
o:
	cK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cK {
		goto X
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cL
	if cL != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
X:
	if Z == 0 {
		goto bh
	}
	cM = m.Env.PyObject_Size(m, c)
	a = m.M
	if cM == -1 {
		goto W
	}
	if 1 < cM {
		goto Y
	}
bh:
	fB = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[87])))
	cN = m.Env.PySequence_Contains(m, c, fC)
	a = m.M
	if 0 <= cN {
		goto bi
	}
	y = d
	z = 1251
	goto c
I:
	fe = m.G5
	if f != fe {
		goto bj
	}
	ff = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[86])))
	fh = m.Env.PyDict_SetItem(m, g, fg, d)
	a = m.M
	fi = m.G5
	if 0 <= fh {
		goto f
	}
	h = d
	i = c
	j = 1241
	k = fi
	goto a
bj:
	J = m.Env.PyDict_New(m)
	a = m.M
	if J == 0 {
		y = d
		z = 1243
		goto c
	}
	cx = 0
	cy = 1243
	fj = m.Env.PyDict_SetItem(m, J, f, d)
	a = m.M
	if !(cx <= fj) {
		l = d
		t = J
		n = cy
		o = f
		p = cx
		goto b
	}
	cz = 0
	fk = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[95])))
	fm = m.Env.PyDict_SetItem(m, g, fl, J)
	a = m.M
	if !(cz <= fm) {
		l = d
		t = J
		n = cy
		o = f
		p = cz
		goto b
	}
	cA = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cA {
		goto f
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cB
	if cB != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto f
W:
	y = d
	z = 1249
	goto c
bk:
	fA = m.Env.PyUnicode_Equal(m, s, Y)
	a = m.M
	Z = base.B2i32(fA != 0)
	goto o
n:
	cG = 1249
	C = m.Env.PyObject_RichCompare(m, s, Y, int32(2))
	a = m.M
	if C != 0 {
		goto bl
	}
	l = d
	t = s
	n = cG
	o = f
	p = 0
	goto b
bg:
	aK = *(*int32)(unsafe.Add(a, uint32(s)+4))
	fs = m.G25
	if aK == fs {
		goto n
	}
	ft = m.G24
	if aK != ft {
		goto bm
	}
	if s != Y {
		goto n
	}
	Z = 1
	goto o
bm:
	fu = m.G26
	if aK != fu {
		goto n
	}
	if s != Y {
		goto bk
	}
	Z = 1
	goto o
bl:
	fv = m.G22
	if C == fv {
		goto Z
	}
	fw = m.G21
	if C == fw {
		goto Z
	}
	fx = m.G5
	if C != fx {
		goto bn
	}
Z:
	fy = m.G22
	aL = base.B2i32(C == fy)
bo:
	cH = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cH {
		goto aa
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cI
	if cI != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aa:
	cJ = 0
	if cJ <= aL {
		Z = aL
		goto o
	}
	l = d
	t = s
	n = cG
	o = f
	p = cJ
	goto b
bn:
	fz = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	aL = fz
	goto bo
ab:
	c2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c2 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = c2 + 1
bp:
	fP = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[96])))
	fQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(fQ)+72))
	if c4 == 0 {
		goto bq
	}
	fR = m.T0[c4].(func(*base.Module, int32, int32) int32)(m, e, c3)
	a = m.M
	D = fR
br:
	if D != 0 {
		goto bs
	}
	c7 = 0
bt:
	l = d
	t = e
	n = 1256
	o = f
	p = c7
	goto b
Y:
	fD = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[89])))
	fE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(fE)+72))
	if cP == 0 {
		goto bu
	}
	fF = m.T0[cP].(func(*base.Module, int32, int32) int32)(m, c, cO)
	a = m.M
	v = fF
bv:
	if v != 0 {
		goto bw
	}
	y = d
	z = 1253
	goto c
bi:
	if cN != 1 {
		goto ab
	}
	goto Y
bu:
	fG = m.Env.PyObject_GetAttr(m, c, cO)
	a = m.M
	v = fG
	goto bv
bw:
	fH = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[97])))
	fI = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(fI)+64))
	if cR == 0 {
		goto bx
	}
	fJ = m.G1
	fK = m.Env.Py_EnterRecursiveCall(m, fJ+12537)
	a = m.M
	if fK == 0 {
		goto by
	}
	cX = 0
bz:
	l = d
	t = v
	n = 1253
	o = f
	p = cX
	goto b
ac:
	cY = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cY {
		goto ad
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cZ
	if cZ != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ad:
	c0 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < c0 {
		goto ae
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = c1
	if c1 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ae:
	fM = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[98])))
	fO = m.Env.PyDict_SetItem(m, g, fN, c)
	a = m.M
	if 0 <= fO {
		goto ab
	}
	y = d
	z = 1254
	goto c
bx:
	cV = 0
	cW = m.Env.PyObject_Call(m, v, cQ, cV)
	a = m.M
	if cW != 0 {
		ai = cW
		goto ac
	}
	cX = cV
	goto bz
by:
	cS = 0
	cT = m.T0[cR].(func(*base.Module, int32, int32, int32) int32)(m, v, cQ, cS)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cT != 0 {
		ai = cT
		goto ac
	}
	cU = 1253
	fL = m.Env.PyErr_Occurred(m)
	a = m.M
	if fL == 0 {
		dl = d
		dm = v
		dn = cU
		do = f
		goto E
	}
	l = d
	t = v
	n = cU
	o = f
	p = cS
	goto b
bq:
	fS = m.Env.PyObject_GetAttr(m, e, c3)
	a = m.M
	D = fS
	goto br
bA:
	c8 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < c8 {
		goto af
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = c9
	if c9 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	fX = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	aj = m.Env.PyObject_VectorcallMethod(m, fY, b+64, int32(-2147483644), int32(0))
	a = m.M
	da = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < da {
		goto ag
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = db
	if db != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ag:
	dc = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dc {
		goto ah
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dd
	if dd != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ah:
	if aj != 0 {
		goto bB
	}
	y = d
	z = 1256
	goto c
bs:
	fT = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[83])))
	fU = *(*int32)(unsafe.Add(a, uint32(D)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(fU)+72))
	if c6 == 0 {
		goto bC
	}
	fV = m.T0[c6].(func(*base.Module, int32, int32) int32)(m, D, c5)
	a = m.M
	W = fV
bD:
	if W != 0 {
		goto bA
	}
	c7 = D
	goto bt
bC:
	fW = m.Env.PyObject_GetAttr(m, D, c5)
	a = m.M
	W = fW
	goto bD
bB:
	de = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < de {
		goto ai
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = df
	if df != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ai:
	dg = *(*int32)(unsafe.Add(a, uint32(g)))
	if !(dg <= 1073741823) {
		ak = d
		al = c
		am = f
		an = g
		goto aC
	}
	dh = dg + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = dh
	dA = d
	aS = g
	dB = g
	dC = c
	aT = dh
	dD = f
	goto aA
ay:
	aU = E
	aV = G
	aW = H
	aX = 0
	goto aB
aD:
	dr = *(*int32)(unsafe.Add(a, uint32(p)))
	if !(dr <= 1073741823) {
		h = l
		i = c
		j = n
		k = o
		goto a
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ds
	if ds != 0 {
		h = l
		i = c
		j = n
		k = o
		goto a
	}
	aM = l
	aN = c
	aO = n
	aP = o
	aQ = p
	goto t
}
func Fn9670(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c1, f0, b, f1, cd, ce, c2, f2, f3, D, bl, f4, f5, f6, bm, c3 int32
	var f, f7, c4, f8, c5, f9, bn, ga, gb, gc, c6, c7, gd, w, c8, ge int32
	var c9, gf, da, gg, gh, aa, x, db, dc, dd, de, gi, bo, gj, gk, E int32
	var df, gl, gm, g, dg, dh, di, dj, dk, dl, gn, gp, dm, dn, bp, do int32
	var gq, cf, bq, dp, gr, dq, cg, dr, ds, aD, gs, gt, gu, gv, ch, dt int32
	var du, dv, gw, gx, gy, br, dw, bs, dx, ci, dy, dz, dA, cj, dB, aE int32
	var aF, aG, dC, dD, l, dE, dF, gz, gA, bt, ab, dG, gB, ac, gC, aH int32
	var dH, gD, gE, aI, dI, dJ, dK, dL, dM, dN, s, t, e, dO, gF, gG int32
	var dP, ck, dQ, dR, dS, gH, gI, gJ, gK, gL, gM, gN, gO, aJ, gP, gQ int32
	var F, dT, gR, gS, d, dU, dV, dW, dX, dY, gT, gU, dZ, d0, bu, d1 int32
	var gV, cl, bv, d2, gW, cm, bw, d3, gX, d4, cn, d5, d6, aK, gY, gZ int32
	var g0, g1, co, d7, d8, d9, g2, g3, g4, bx, ea, by, eb, bz, ec, cp int32
	var ed, ee, ef, eg, cq, eh, aL, aM, aN, aO, ei, ej, i, ek, el, g5 int32
	var g6, aP, ad, cr, g7, em, G, g8, ae, g9, aQ, en, ha, hb, bA, eo int32
	var ep, eq, er, es, et, eu, j, k, h, c, ev, hc, hd, ew, cs, ex int32
	var ey, ez, he, hf, hg, hh, hi, hj, hk, hl, aR, H, hm, hn, n, eA int32
	var eB, ho, hp, q, eC, eD, hq, hr, r, y, eE, hs, ct, eF, ht, hu int32
	var eG, hv, cu, hw, eH, cv, hx, hy, cw, eI, hz, hA, hB, hC, eJ, eK int32
	var o, eL, eM, cx, hD, eN, eO, hE, hF, hG, hH, hI, hJ, hK, hL, hM int32
	var hN, hO, bB, hP, bC, cy, eP, u, cz, cA, hQ, hR, eQ, eR, eS, hS int32
	var hT, hU, hV, bD, bE, bF, bG, eT, eU, eV, eW, eX, eY, eZ, e0, e1 int32
	var e2, e3, bH, bI, bJ, bK, bL, bM, e4, e5, hW, hX, hY, hZ, h0, cB int32
	var cC, bN, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj int32
	var I, h1, h2, v, fk, fl, h3, h4, z, cD, h5, h6, B, fm, fn, fo int32
	var bO, cE, h7, fp, h8, fq, fr, bP, h9, ia, ib, cF, cG, cH, fs, ft int32
	var bQ, fu, fv, fw, fx, fy, fz, cI, cJ, cK, fA, fB, ic, id, ie, ig int32
	var ih, cL, cM, J, cN, cO, cP, bR, bS, bT, bU, bV, p, A, K, L int32
	var N, O, P, Q, R, S, T, U, fC, fD, cQ, cR, cS, cT, cU, cV int32
	var cW, cX, cY, cZ, af, ag, ah, ai, aj, ak, al, am, an, ao, fE, fF int32
	var aS, aT, aU, aV, aW, aX, aY, aZ, a0, ap, aq, ar, as, at, au, av int32
	var aw, ax, fG, fH, a1, a2, a3, a4, a5, a6, a7, a8, bW, bX, bY, bZ int32
	var b0, b1, b2, b3, fI, fJ, a9, ba, bb, bc, bd, be, bf, b4, b5, b6 int32
	var b7, b8, b9, ca, fK, fL, bg, cb, bh, bi, bj, V, fM, fN, fO, c0 int32
	var ay, az, aA, aB, aC, fP, fQ, W, X, Y, Z, fR, fS, fT, fU, fV int32
	var fW, C, cc, fX, fY, fZ, bk int32
	var ii int64
	var ij, ik float64
	_, _, _, _, _, _, _, _ = f6, gc, gv, gy, g1, g4, h0, ih
	c1 = 0
	f0 = m.G0
	b = f0 - 208
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c1
	f1 = m.G1
	ii = *(*int64)(unsafe.Add(a, uint32(f1)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ii
	if l3 == c1 {
		goto B
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cd < 0 {
		goto a
	}
	if cd == 0 {
		goto B
	}
	switch l2 {
	case 0:
		goto C
	case 1:
		goto aq
	default:
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	bn = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bn + 50682
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bn + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bn + 122704
	ga = m.G10
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	gc = m.Env.PyErr_Format(m, gb, bn+122245, b+96)
	a = m.M
a:
	fZ = m.G1
	Fn9512(m, fZ+50658, 153, fZ+2533)
	a = m.M
	bk = 0
c:
	m.G0 = b + 208
	return bk
D:
	if w != 0 {
		goto as
	}
	c8 = m.G1
	Fn9512(m, c8+50658, 157, c8+2533)
	a = m.M
	C = 0
d:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if cc == 0 {
		bk = C
		goto c
	}
	fX = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < fX {
		bk = C
		goto c
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = fY
	if fY != 0 {
		bk = C
		goto c
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
	bk = C
	goto c
at:
	gd = m.Env.PyObject_GetAttr(m, f, c4)
	a = m.M
	w = gd
	goto D
au:
	if D == 0 {
		goto a
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < c6 {
		goto a
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = c7
	if c7 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto a
j:
	f7 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[101])))
	f8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(f8)+72))
	if c5 == 0 {
		goto at
	}
	f9 = m.T0[c5].(func(*base.Module, int32, int32) int32)(m, f, c4)
	a = m.M
	w = f9
	goto D
B:
	if l2 != 1 {
		goto ar
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < c3 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = c3 + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bm
	f = bm
	goto j
C:
	f2 = m.G1
	f3 = Fn9645(m, l3, l1+l2<<2, b+160, b+156, l2, cd, f2+50682)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if f3 < 0 {
		goto au
	}
	if l2 != 0 {
		f = D
		goto j
	}
	if D != 0 {
		f = D
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+144))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 1
	bl = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bl + 50682
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bl + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bl + 122704
	f4 = m.G10
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	f6 = m.Env.PyErr_Format(m, f5, bl+122245, b+128)
	a = m.M
	goto a
aq:
	ce = *(*int32)(unsafe.Add(a, uint32(l1)))
	c2 = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < c2 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = c2 + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ce
	goto C
as:
	ge = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[102])))
	gf = *(*int32)(unsafe.Add(a, uint32(w)+4))
	da = *(*int32)(unsafe.Add(a, uint32(gf)+72))
	if da == 0 {
		goto ax
	}
	gg = m.T0[da].(func(*base.Module, int32, int32) int32)(m, w, c9)
	a = m.M
	aa = gg
ay:
	if aa != 0 {
		goto az
	}
	x = 0
	A = w
	K = x
	L = x
	N = x
	O = 157
	P = x
	Q = x
	R = x
	S = x
	T = x
	U = x
b:
	fC = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fC {
		goto E
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fD
	if fD != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
E:
	cQ = K
	cR = L
	cS = N
	cT = R
	cU = U
	cV = O
	cW = P
	cX = S
	cY = Q
	cZ = T
aA:
	if cQ == 0 {
		aS = cR
		aT = cS
		aU = cT
		aV = cU
		aW = cV
		aX = cW
		aY = cX
		aZ = cY
		a0 = cZ
		goto k
	}
	af = cQ
	ag = cR
	ah = cS
	ai = cT
	aj = cU
	ak = cV
	al = cW
	am = cX
	an = cY
	ao = cZ
l:
	fE = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fE {
		aS = ag
		aT = ah
		aU = ai
		aV = aj
		aW = ak
		aX = al
		aY = am
		aZ = an
		a0 = ao
		goto k
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fF
	if fF != 0 {
		aS = ag
		aT = ah
		aU = ai
		aV = aj
		aW = ak
		aX = al
		aY = am
		aZ = an
		a0 = ao
		goto k
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	aS = ag
	aT = ah
	aU = ai
	aV = aj
	aW = ak
	aX = al
	aY = am
	aZ = an
	a0 = ao
k:
	if aS == 0 {
		a1 = aT
		a2 = aU
		a3 = aV
		a4 = aW
		a5 = aX
		a6 = aY
		a7 = aZ
		a8 = a0
		goto m
	}
	ap = aS
	aq = aT
	ar = aU
	as = aV
	at = aW
	au = aX
	av = aY
	aw = aZ
	ax = a0
n:
	fG = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fG {
		a1 = aq
		a2 = ar
		a3 = as
		a4 = at
		a5 = au
		a6 = av
		a7 = aw
		a8 = ax
		goto m
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fH
	if fH != 0 {
		a1 = aq
		a2 = ar
		a3 = as
		a4 = at
		a5 = au
		a6 = av
		a7 = aw
		a8 = ax
		goto m
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	a1 = aq
	a2 = ar
	a3 = as
	a4 = at
	a5 = au
	a6 = av
	a7 = aw
	a8 = ax
m:
	if a1 == 0 {
		a9 = a2
		ba = a3
		bb = a4
		bc = a5
		bd = a6
		be = a7
		bf = a8
		goto o
	}
	bW = a1
	bX = a2
	bY = a3
	bZ = a4
	b0 = a5
	b1 = a6
	b2 = a7
	b3 = a8
aB:
	fI = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < fI {
		a9 = bX
		ba = bY
		bb = bZ
		bc = b0
		bd = b1
		be = b2
		bf = b3
		goto o
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = fJ
	if fJ != 0 {
		a9 = bX
		ba = bY
		bb = bZ
		bc = b0
		bd = b1
		be = b2
		bf = b3
		goto o
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
	a9 = bX
	ba = bY
	bb = bZ
	bc = b0
	bd = b1
	be = b2
	bf = b3
o:
	if ba == 0 {
		bg = a9
		cb = bb
		bh = bc
		bi = bd
		bj = be
		V = bf
		goto p
	}
	b4 = a9
	b5 = ba
	b6 = bb
	b7 = bc
	b8 = bd
	b9 = be
	ca = bf
aC:
	fK = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < fK {
		bg = b4
		cb = b6
		bh = b7
		bi = b8
		bj = b9
		V = ca
		goto p
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = fL
	if fL != 0 {
		bg = b4
		cb = b6
		bh = b7
		bi = b8
		bj = b9
		V = ca
		goto p
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
	bg = b4
	cb = b6
	bh = b7
	bi = b8
	bj = b9
	V = ca
p:
	if V == 0 {
		goto q
	}
	fM = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fM {
		goto q
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fN
	if fN != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
q:
	fO = m.G1
	Fn9512(m, fO+50658, cb, fO+2533)
	a = m.M
	c0 = 0
	if bh == c0 {
		W = bg
		X = c0
		Y = bi
		Z = bj
		goto r
	}
	ay = bg
	az = c0
	aA = bh
	aB = bi
	aC = bj
s:
	fP = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fP {
		W = ay
		X = az
		Y = aB
		Z = aC
		goto r
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = fQ
	if fQ != 0 {
		W = ay
		X = az
		Y = aB
		Z = aC
		goto r
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	W = ay
	X = az
	Y = aB
	Z = aC
r:
	if Z == 0 {
		goto t
	}
	fR = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fR {
		goto t
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fS
	if fS != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
t:
	if W == 0 {
		goto u
	}
	fT = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fT {
		goto u
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fU
	if fU != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
u:
	if Y == 0 {
		C = X
		goto d
	}
	fV = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fV {
		C = X
		goto d
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fW
	if fW != 0 {
		C = X
		goto d
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	C = X
	goto d
ax:
	gh = m.Env.PyObject_GetAttr(m, w, c9)
	a = m.M
	aa = gh
	goto ay
az:
	db = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < db {
		goto F
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dc
	if dc != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
F:
	dd = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dd {
		goto G
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = de
	if de != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
G:
	gi = m.G5
	bo = *(*int32)(unsafe.Add(a, uint32(f)))
	if aa != gi {
		goto aD
	}
	if 1073741823 < bo {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bo + 1
aE:
	gj = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gj
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = f
	gk = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[103])))
	if E != 0 {
		goto aF
	}
	dk = f
aG:
	cN = dk
	cO = 158
H:
	cP = 0
	bR = cN
	bS = cP
	bT = cP
	bU = cP
	bV = cO
I:
	p = 0
	if bR == p {
		cQ = bS
		cR = bT
		cS = bU
		cT = p
		cU = p
		cV = bV
		cW = p
		cX = p
		cY = p
		cZ = p
		goto aA
	}
	A = bR
	K = bS
	L = bT
	N = bU
	O = bV
	P = p
	Q = p
	R = p
	S = p
	T = p
	U = p
	goto b
v:
	J = 0
	af = g
	ag = J
	ah = cL
	ai = J
	aj = J
	ak = cM
	al = J
	am = J
	an = J
	ao = J
	goto l
w:
	fA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fA {
		goto J
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fB
	if fB != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
J:
	ic = Fn9522(m)
	a = m.M
	if ic != 0 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cJ
	id = m.G1
	ie = m.G17
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	ih = m.Env.PyErr_Format(m, ig, id+52540, b+32)
	a = m.M
aH:
	bR = cI
	bS = 0
	bT = ab
	bU = 0
	bV = 158
	goto I
x:
	h1 = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[106])))
	v = m.Env.PyObject_Format(m, I, h2)
	a = m.M
	if v != 0 {
		goto aI
	}
	fm = I
	fn = 0
	fo = 159
aJ:
	bO = 0
	af = fm
	ag = bO
	ah = fn
	ai = t
	aj = bO
	ak = fo
	al = e
	am = bO
	an = s
	ao = bO
	goto l
K:
	fj = m.G1
	Fn9512(m, fj+50658, fe, fj+2533)
	a = m.M
	ay = ff
	az = 0
	aA = fg
	aB = fh
	aC = fi
	goto s
aD:
	if 1073741823 < bo {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bo + 1
aK:
	gP = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gP
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = f
	gQ = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[103])))
	if F != 0 {
		goto aL
	}
	cN = f
	cO = 161
	goto H
aM:
	dl = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gn = m.G29
	if dl == gn {
		goto aN
	}
	gp = m.G28
	if dl != gp {
		goto aO
	}
	dm = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if dm != 3 {
		aD = dm
		goto L
	}
	dn = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(dn)))
	do = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < do {
		cf = dn
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = do + 1
	gq = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cf = gq
aP:
	bq = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < dp {
		dq = cf
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = dp + 1
	gr = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dq = gr
aQ:
	cg = *(*int32)(unsafe.Add(a, uint32(dq)+8))
	dr = *(*int32)(unsafe.Add(a, uint32(cg)))
	if dr <= 1073741823 {
		dz = bq
		dA = dr
		cj = cg
		dB = bp
		goto M
	}
	aE = bq
	aF = cg
	aG = bp
N:
	dC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dC {
		s = aE
		t = aF
		e = aG
		goto e
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dD
	if dD == 0 {
		dK = aE
		dL = g
		dM = aF
		dN = aG
		goto O
	}
	s = aE
	t = aF
	e = aG
e:
	dO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gF = m.G24
	gG = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[105])))
	if dO != gF {
		goto aR
	}
	ck = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ck&1 == 0 {
		goto aS
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dQ {
		I = e
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dQ + 1
	I = e
	goto x
aF:
	df = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < df {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = df + 1
aT:
	gl = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[104])))
	g = m.Env.PyObject_VectorcallMethod(m, gm, b+160, int32(-2147483647), E)
	a = m.M
	dg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dg {
		goto P
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dh
	if dh != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
P:
	di = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < di {
		goto Q
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dj
	if dj != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
Q:
	if g != 0 {
		goto aM
	}
	dk = 0
	goto aG
O:
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
	s = dK
	t = dM
	e = dN
	goto e
aU:
	dE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dE {
		goto R
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dF
	if dF != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
R:
	gz = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(gA)+112))
	ab = m.T0[bt].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if ab != 0 {
		goto aV
	}
	dG = 0
	cI = dG
	cJ = gz + 27185
	cK = dG
	goto w
S:
	cL = 0
	cM = 158
	goto v
aO:
	l = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if l != 0 {
		goto aU
	}
	goto S
M:
	*(*int32)(unsafe.Add(a, uint32(cj))) = dA + 1
	aE = dz
	aF = cj
	aG = dB
	goto N
aW:
	br = *(*int32)(unsafe.Add(a, uint32(g)+16))
	dw = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < dw {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = dw + 1
aX:
	bs = *(*int32)(unsafe.Add(a, uint32(g)+20))
	dx = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < dx {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = dx + 1
aY:
	ci = *(*int32)(unsafe.Add(a, uint32(g)+24))
	dy = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741824 <= dy {
		aE = bs
		aF = ci
		aG = br
		goto N
	}
	dz = bs
	dA = dy
	cj = ci
	dB = br
	goto M
L:
	if aD < 4 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	gs = m.G1
	gt = m.G17
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	gv = m.Env.PyErr_Format(m, gu, gs+122329, b)
	a = m.M
	goto S
aN:
	ds = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ds == 3 {
		goto aW
	}
	aD = ds
	goto L
aZ:
	ch = 0
	dt = 158
	if aD < ch {
		cL = ch
		cM = dt
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aD
	du = m.G1
	if aD == 1 {
		goto a0
	}
	dv = 27185
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = du + dv
	gw = m.G17
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	gy = m.Env.PyErr_Format(m, gx, du+52540, b+16)
	a = m.M
	cL = ch
	cM = dt
	goto v
a0:
	dv = 122704
	goto a1
aV:
	gB = m.G1
	ac = m.T0[bt].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if ac == 0 {
		cI = 0
		cJ = gB + 122704
		cK = 1
		goto w
	}
	gC = m.G1
	aH = m.T0[bt].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if aH == 0 {
		cI = ac
		cJ = gC + 27185
		cK = 2
		goto w
	}
	dH = 0
	gD = m.T0[bt].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	gE = Fn9669(m, gD, 3)
	a = m.M
	if !(dH <= gE) {
		aI = 0
		A = ac
		K = aI
		L = ab
		N = aH
		O = 158
		P = dH
		Q = aI
		R = aI
		S = aI
		T = aI
		U = l
		goto b
	}
	dI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dI {
		s = ac
		t = aH
		e = ab
		goto e
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dJ
	if dJ != 0 {
		s = ac
		t = aH
		e = ab
		goto e
	}
	dK = ac
	dL = l
	dM = aH
	dN = ab
	goto O
f:
	if aJ != 0 {
		I = aJ
		goto x
	}
	fe = 159
	ff = t
	fg = e
	fh = 0
	fi = s
	goto K
aR:
	gM = m.G25
	if dO != gM {
		goto a2
	}
	ij = *(*float64)(unsafe.Add(a, uint32(e)+8))
	gN = m.Env.PyFloat_FromDouble(m, base.F64_mul(ij, float64(360)))
	a = m.M
	aJ = gN
	goto f
aS:
	if ck&-8 != 8 {
		goto a3
	}
	dR = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ck&2 != 0 {
		goto a4
	}
	dS = dR
a5:
	gH = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(dS)*360)
	a = m.M
	aJ = gH
	goto f
a3:
	gI = m.G24
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)+48))
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)+8))
	gL = m.T0[gK].(func(*base.Module, int32, int32) int32)(m, e, dP)
	a = m.M
	aJ = gL
	goto f
a4:
	dS = 0 - dR
	goto a5
a2:
	gO = m.Env.PyNumber_Multiply(m, e, dP)
	a = m.M
	aJ = gO
	goto f
aL:
	dT = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dT {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = dT + 1
a6:
	gR = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[104])))
	d = m.Env.PyObject_VectorcallMethod(m, gS, b+160, int32(-2147483647), F)
	a = m.M
	dU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dU {
		goto T
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dV
	if dV != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
T:
	dW = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dW {
		goto U
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dX
	if dX != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
U:
	if d == 0 {
		cN = 0
		cO = 161
		goto H
	}
	dY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gT = m.G29
	if dY == gT {
		goto a7
	}
	gU = m.G28
	if dY != gU {
		goto a8
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dZ != 4 {
		aK = dZ
		goto V
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(d0)))
	d1 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < d1 {
		cl = d0
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = d1 + 1
	gV = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cl = gV
a9:
	bv = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < d2 {
		cm = cl
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = d2 + 1
	gW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cm = gW
ba:
	bw = *(*int32)(unsafe.Add(a, uint32(cm)+8))
	d3 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < d3 {
		d4 = cm
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = d3 + 1
	gX = *(*int32)(unsafe.Add(a, uint32(d)+12))
	d4 = gX
bb:
	cn = *(*int32)(unsafe.Add(a, uint32(d4)+12))
	d5 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if d5 <= 1073741823 {
		ee = bv
		ef = d5
		eg = bw
		cq = cn
		eh = bu
		goto W
	}
	aL = bv
	aM = bw
	aN = cn
	aO = bu
X:
	ei = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ei {
		j = aL
		k = aM
		h = aN
		c = aO
		goto g
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ej
	if ej == 0 {
		eq = aL
		er = d
		es = aM
		et = aN
		eu = aO
		goto Y
	}
	j = aL
	k = aM
	h = aN
	c = aO
g:
	ev = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hc = m.G24
	hd = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[105])))
	if ev != hc {
		goto bc
	}
	cs = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cs&1 == 0 {
		goto bd
	}
	ex = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ex {
		H = c
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ex + 1
	H = c
Z:
	hm = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[106])))
	n = m.Env.PyObject_Format(m, H, hn)
	a = m.M
	if n != 0 {
		goto be
	}
	e6 = H
	e7 = k
	e8 = 162
	e9 = c
	fa = h
	fb = j
	fc = 0
bf:
	fd = 0
	ap = e6
	aq = fd
	ar = e7
	as = fd
	at = e8
	au = e9
	av = fa
	aw = fb
	ax = fc
	goto n
y:
	bN = 0
	e6 = d
	e7 = bN
	e8 = cB
	e9 = cC
	fa = bN
	fb = bN
	fc = bN
	goto bf
h:
	e4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < e4 {
		goto aa
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = e5
	if e5 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aa:
	hW = Fn9522(m)
	a = m.M
	if hW != 0 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bK
	hX = m.G1
	hY = m.G17
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	h0 = m.Env.PyErr_Format(m, hZ, hX+52540, b+80)
	a = m.M
bg:
	bR = bJ
	bS = ad
	bT = 0
	bU = bL
	bV = 161
	goto I
Y:
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
	j = eq
	k = es
	h = et
	c = eu
	goto g
bh:
	ek = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ek {
		goto ab
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = el
	if el != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ab:
	g5 = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(g6)+112))
	ad = m.T0[aP].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if ad != 0 {
		goto bi
	}
	cr = 0
	bJ = cr
	bK = g5 + 27185
	bL = cr
	bM = cr
	goto h
ac:
	cB = 161
	cC = 0
	goto y
a8:
	i = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if i != 0 {
		goto bh
	}
	goto ac
W:
	*(*int32)(unsafe.Add(a, uint32(cq))) = ef + 1
	aL = ee
	aM = eg
	aN = cq
	aO = eh
	goto X
bj:
	bx = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ea = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < ea {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = ea + 1
bk:
	by = *(*int32)(unsafe.Add(a, uint32(d)+20))
	eb = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < eb {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = eb + 1
bl:
	bz = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ec = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < ec {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = ec + 1
bm:
	cp = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ed = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741824 <= ed {
		aL = by
		aM = bz
		aN = cp
		aO = bx
		goto X
	}
	ee = by
	ef = ed
	eg = bz
	cq = cp
	eh = bx
	goto W
V:
	if aK < 5 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 4
	gY = m.G1
	gZ = m.G17
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = m.Env.PyErr_Format(m, g0, gY+122329, b+48)
	a = m.M
	goto ac
a7:
	d6 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if d6 == 4 {
		goto bj
	}
	aK = d6
	goto V
bn:
	co = 0
	d7 = 161
	if aK < co {
		cB = d7
		cC = co
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aK
	d8 = m.G1
	if aK == 1 {
		goto bo
	}
	d9 = 27185
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d8 + d9
	g2 = m.G17
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	g4 = m.Env.PyErr_Format(m, g3, d8+52540, b+64)
	a = m.M
	cB = d7
	cC = co
	goto y
bo:
	d9 = 122704
	goto bp
bi:
	g7 = m.G1
	em = 0
	G = m.T0[aP].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if G == 0 {
		bJ = 0
		bK = g7 + 122704
		bL = em
		bM = 1
		goto h
	}
	g8 = m.G1
	ae = m.T0[aP].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if ae == 0 {
		bJ = G
		bK = g8 + 27185
		bL = em
		bM = 2
		goto h
	}
	g9 = m.G1
	aQ = m.T0[aP].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if aQ == 0 {
		bJ = G
		bK = g9 + 27185
		bL = ae
		bM = 3
		goto h
	}
	en = 0
	ha = m.T0[aP].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	hb = Fn9669(m, ha, 4)
	a = m.M
	if !(en <= hb) {
		bA = 0
		A = G
		K = ad
		L = bA
		N = ae
		O = 161
		P = en
		Q = bA
		R = bA
		S = bA
		T = i
		U = aQ
		goto b
	}
	eo = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eo {
		j = G
		k = ae
		h = aQ
		c = ad
		goto g
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ep
	if ep != 0 {
		j = G
		k = ae
		h = aQ
		c = ad
		goto g
	}
	eq = G
	er = i
	es = ae
	et = aQ
	eu = ad
	goto Y
i:
	if aR != 0 {
		H = aR
		goto Z
	}
	fe = 162
	ff = k
	fg = c
	fh = h
	fi = j
	goto K
bc:
	hj = m.G25
	if ev != hj {
		goto bq
	}
	ik = *(*float64)(unsafe.Add(a, uint32(c)+8))
	hk = m.Env.PyFloat_FromDouble(m, base.F64_mul(ik, float64(360)))
	a = m.M
	aR = hk
	goto i
bd:
	if cs&-8 != 8 {
		goto br
	}
	ey = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if cs&2 != 0 {
		goto bs
	}
	ez = ey
bt:
	he = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(ez)*360)
	a = m.M
	aR = he
	goto i
br:
	hf = m.G24
	hg = *(*int32)(unsafe.Add(a, uint32(hf)+48))
	hh = *(*int32)(unsafe.Add(a, uint32(hg)+8))
	hi = m.T0[hh].(func(*base.Module, int32, int32) int32)(m, c, ew)
	a = m.M
	aR = hi
	goto i
bs:
	ez = 0 - ey
	goto bt
bq:
	hl = m.Env.PyNumber_Multiply(m, c, ew)
	a = m.M
	aR = hl
	goto i
be:
	eA = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eA {
		goto ad
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eB
	if eB != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ad:
	ho = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[107])))
	q = m.Env.PyObject_Format(m, j, hp)
	a = m.M
	if q == 0 {
		b4 = k
		b5 = n
		b6 = 162
		b7 = c
		b8 = h
		b9 = j
		ca = 0
		goto aC
	}
	eC = 0
	eD = 162
	hq = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[107])))
	r = m.Env.PyObject_Format(m, k, hr)
	a = m.M
	if r == 0 {
		ap = q
		aq = 0
		ar = k
		as = n
		at = eD
		au = c
		av = h
		aw = j
		ax = eC
		goto n
	}
	y = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if y == 0 {
		ap = q
		aq = r
		ar = k
		as = n
		at = eD
		au = c
		av = h
		aw = j
		ax = eC
		goto n
	}
	eE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eE {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = eE + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = h
	hs = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[108])))
	eF = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < eF {
		eG = ct
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = eF + 1
	ht = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[108])))
	eG = hu
bv:
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = eG
	hv = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[109])))
	hw = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(hw)+64))
	if eH == 0 {
		goto bw
	}
	cv = 162
	hx = m.G1
	hy = m.Env.Py_EnterRecursiveCall(m, hx+12537)
	a = m.M
	if hy == 0 {
		goto bx
	}
	bH = cv
	bI = 0
z:
	A = y
	K = 0
	L = q
	N = r
	O = bH
	P = c
	Q = j
	R = k
	S = h
	T = bI
	U = n
	goto b
ae:
	eL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eL {
		goto af
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eM
	if eM != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
af:
	cx = *(*int32)(unsafe.Add(a, uint32(o)+4))
	hD = m.G26
	if cx != hD {
		goto by
	}
	eN = *(*int32)(unsafe.Add(a, uint32(o)))
	if eN <= 1073741823 {
		goto bz
	}
	u = o
A:
	cz = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cA
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cA
	hQ = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = hQ
	hR = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = hR
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cA
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = n
	eQ = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = q
	eR = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = r
	eS = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = u
	hS = *(*int32)(unsafe.Add(a, uint32(n)+8))
	hT = *(*int32)(unsafe.Add(a, uint32(q)+8))
	hU = *(*int32)(unsafe.Add(a, uint32(r)+8))
	hV = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bD = 25
	bE = 31
	bF = 2
	bG = 7
	eT = *(*int32)(unsafe.Add(a, uint32(u)+16))
	eU = Fn9503(m, b+160, 9, hS+hT+hU+hV+11, eR<<(uint(bD)%32)>>(uint(bE)%32)+int32(uint32(eR)>>(uint(bF)%32))&bG|(eQ<<(uint(bD)%32)>>(uint(bE)%32)+int32(uint32(eQ)>>(uint(bF)%32))&bG)|(eS<<(uint(bD)%32)>>(uint(bE)%32)+int32(uint32(eS)>>(uint(bF)%32))&bG)|(eT<<(uint(bD)%32)>>(uint(bE)%32)+int32(uint32(eT)>>(uint(bF)%32))&bG))
	a = m.M
	if eU != 0 {
		goto bA
	}
	eV = 0
	A = u
	K = eV
	L = q
	N = r
	O = 162
	P = c
	Q = j
	R = k
	S = h
	T = eV
	U = n
	goto b
bw:
	eJ = 0
	eK = m.Env.PyObject_Call(m, cu, y, eJ)
	a = m.M
	if eK != 0 {
		o = eK
		goto ae
	}
	bH = 162
	bI = eJ
	goto z
bx:
	cw = 0
	eI = m.T0[eH].(func(*base.Module, int32, int32, int32) int32)(m, cu, y, cw)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if eI != 0 {
		o = eI
		goto ae
	}
	hz = m.Env.PyErr_Occurred(m)
	a = m.M
	if hz != 0 {
		bH = cv
		bI = cw
		goto z
	}
	hA = m.G1
	hB = m.G16
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	m.Env.PyErr_SetString(m, hC, hA+50997)
	a = m.M
	bH = cv
	bI = cw
	goto z
ag:
	if 1073741823 < cy {
		u = bC
		goto A
	}
	eP = cy + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eP
	if eP != 0 {
		u = bC
		goto A
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	u = bC
	goto A
by:
	hE = m.G24
	if cx != hE {
		goto bB
	}
	hF = m.G24
	hG = *(*int32)(unsafe.Add(a, uint32(hF)+44))
	hH = m.T0[hG].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	bB = hH
ah:
	if bB != 0 {
		goto bC
	}
	af = o
	ag = q
	ah = r
	ai = k
	aj = n
	ak = 162
	al = c
	am = h
	an = j
	ao = 0
	goto l
bz:
	eO = eN + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = eO
	bC = o
	cy = eO
	goto ag
bB:
	hI = m.G25
	if cx == hI {
		hJ = m.G25
		hK = *(*int32)(unsafe.Add(a, uint32(hJ)+44))
		hL = m.T0[hK].(func(*base.Module, int32) int32)(m, o)
		a = m.M
		bB = hL
		goto ah
	}
	hM = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[110])))
	hO = m.Env.PyObject_Format(m, o, hN)
	a = m.M
	bB = hO
	goto ah
bC:
	hP = *(*int32)(unsafe.Add(a, uint32(o)))
	bC = bB
	cy = hP
	goto ag
bA:
	eW = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eW {
		goto ai
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eX
	if eX != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ai:
	eY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eY {
		goto aj
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eZ
	if eZ != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aj:
	e0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < e0 {
		goto ak
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = e1
	if e1 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ak:
	e2 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < e2 {
		goto al
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = e3
	if e3 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
al:
	ay = k
	az = eU
	aA = c
	aB = h
	aC = j
	goto s
bD:
	cE = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = h7
	fp = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fp
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fp
	h8 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = h8
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = v
	fq = *(*int32)(unsafe.Add(a, uint32(v)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = z
	fr = *(*int32)(unsafe.Add(a, uint32(z)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = B
	bP = 7
	h9 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	ia = *(*int32)(unsafe.Add(a, uint32(z)+8))
	ib = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cF = 25
	cG = 31
	cH = 2
	fs = *(*int32)(unsafe.Add(a, uint32(B)+16))
	ft = Fn9503(m, b+160, bP, h9+ia+ib+9, fr<<(uint(cF)%32)>>(uint(cG)%32)+int32(uint32(fr)>>(uint(cH)%32))&bP|(fq<<(uint(cF)%32)>>(uint(cG)%32)+int32(uint32(fq)>>(uint(cH)%32))&bP)|(fs<<(uint(cF)%32)>>(uint(cG)%32)+int32(uint32(fs)>>(uint(cH)%32))&bP))
	a = m.M
	if ft != 0 {
		goto bE
	}
	bQ = 0
	A = B
	K = z
	L = bQ
	N = v
	O = 159
	P = e
	Q = s
	R = t
	S = bQ
	T = bQ
	U = bQ
	goto b
aI:
	fk = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fk {
		goto am
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fl
	if fl != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
am:
	h3 = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[107])))
	z = m.Env.PyObject_Format(m, s, h4)
	a = m.M
	if z == 0 {
		cD = 0
		bW = v
		bX = t
		bY = cD
		bZ = 159
		b0 = e
		b1 = cD
		b2 = s
		b3 = cD
		goto aB
	}
	h5 = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[107])))
	B = m.Env.PyObject_Format(m, t, h6)
	a = m.M
	if B != 0 {
		goto bD
	}
	fm = z
	fn = v
	fo = 159
	goto aJ
bE:
	fu = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fu {
		goto an
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fv
	if fv != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
an:
	fw = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fw {
		goto ao
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fx
	if fx != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ao:
	fy = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fy {
		goto ap
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fz
	if fz != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ap:
	ay = t
	az = ft
	aA = e
	aB = 0
	aC = s
	goto s
}
func Fn10903(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Y, do, c, d, ag, dp, ah, Z, aa, ai, ab, aj, dq, dr, ak, Q int32
	var al, ac, ds, R, dt, du, dv, S, am, an, T, ao, ad, ae, ap, U int32
	var aq, K, dw, ar, b, dx, as, dy, I, dz, at, au, av, dA, dB, dC int32
	var dD, aw, ax, dE, dF, dG, dH, ay, dI, dJ, az, i, dK, aA, dL, aB int32
	var dM, dN, aC, aD, aE, dO, dP, dQ, dR, aF, dS, dT, aG, j, dU, aH int32
	var dV, aI, dW, dX, aJ, aK, aL, dY, aM, dZ, aN, d0, d1, J, aO, aP int32
	var aQ, d2, d3, af, aR, d4, d5, aS, aT, aU, h, d6, aV, d7, aW, aX int32
	var k, aY, aZ, d8, a0, d9, a1, ea, eb, a2, a3, a4, ec, ed, ee, ef int32
	var a5, eg, eh, a6, a7, L, N, a8, a9, ei, ej, l, ek, ba, el, bb int32
	var em, en, bc, bd, be, eo, ep, eq, er, bf, es, et, bg, n, eu, bh int32
	var ev, bi, ew, ex, bj, bk, bl, ey, ez, eA, eB, bm, eC, eD, bn, o int32
	var eE, bo, eF, bp, eG, eH, bq, br, bs, eI, eJ, eK, eL, bt, eM, eN int32
	var bu, p, eO, bv, eP, bw, eQ, eR, bx, by, bz, eS, eT, eU, eV, bA int32
	var eW, eX, bB, q, eY, bC, eZ, bD, e0, e1, bE, bF, bG, e2, e3, e4 int32
	var r, e5, bH, e6, bI, e7, e8, bJ, bK, bL, e9, fa, fb, s, fc, bM int32
	var fd, bN, fe, ff, bO, bP, bQ, fg, fh, fi, t, fj, bR, fk, bS, fl int32
	var fm, bT, bU, bV, fn, fo, fp, u, fq, bW, fr, bX, fs, ft, bY, bZ int32
	var b0, fu, fv, fw, v, fx, b1, fy, b2, fz, fA, b3, b4, b5, fB, fC int32
	var fD, w, fE, b6, fF, b7, fG, fH, b8, b9, ca, fI, fJ, fK, x, fL int32
	var cb, fM, cc, fN, fO, cd, ce, cf, fP, fQ, fR, y, fS, cg, fT, ch int32
	var fU, fV, ci, cj, ck, fW, fX, fY, z, fZ, cl, f0, cm, f1, f2, cn int32
	var co, cp, f3, f4, f5, A, f6, cq, f7, cr, f8, f9, cs, ct, cu, ga int32
	var gb, gc, B, gd, cv, ge, cw, gf, gg, cx, cy, cz, gh, gi, gj, C int32
	var gk, cA, gl, cB, gm, gn, cC, cD, cE, gp, gq, gr, D, gs, cF, gt int32
	var cG, gu, gv, cH, cI, cJ, gw, gx, gy, E, gz, cK, gA, cL, gB, gC int32
	var cM, cN, cO, gD, gE, gF, F, gG, cP, gH, cQ, gI, gJ, cR, cS, cT int32
	var gK, gL, gM, G, gN, cU, gO, cV, gP, gQ, cW, cX, cY, gR, gS, gT int32
	var H, gU, cZ, gV, c0, gW, gX, c1, c2, c3, gY, c4, gZ, c5, g0, g1 int32
	var c6, c7, c8, c9, f, g, da, db, e, dc, O, V, dd, de, W, df int32
	var dg, dh, di, X, dj, dk, dl, dm, dn, P int32
	var g2 int64
	_, _, _ = dv, dz, dC
	Y = 0
	do = m.G0
	c = do - 80
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 0
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == Y {
		P = Y
		goto c
	}
	ag = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = dp
	g2 = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = g2
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto k
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Z < 0 {
		goto f
	}
	if Z == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto U
	default:
	}
V:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = I + 92332
	dz = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto W
	}
	at = I + 6388
X:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = at
	if l2 < 1 {
		goto Y
	}
	au = 2
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = au
	if l2 < 1 {
		goto aa
	}
	av = I + 27185
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = av
	dA = m.G10
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = m.Env.PyErr_Format(m, dB, I+122245, c)
	a = m.M
d:
	X = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if X == 0 {
		goto g
	}
	dj = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dj {
		goto g
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dk
	if dk != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
g:
	dl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= dl {
		goto n
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dm
	if dm != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	dn = m.G1
	Fn10771(m, dn+90182, 151, dn+2309)
	a = m.M
	P = Y
c:
	m.G0 = c + 80
	return P
o:
	ax = 0
	if ax <= aw {
		goto ac
	}
	e = 152
a:
	dc = m.G1
	Fn10771(m, dc+90182, e, dc+2309)
	a = m.M
	O = ax
p:
	V = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if V == 0 {
		goto h
	}
	dd = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dd {
		goto h
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = de
	if de != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
h:
	W = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if W == 0 {
		goto i
	}
	df = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < df {
		goto i
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dg
	if dg != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
i:
	dh = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= dh {
		P = O
		goto c
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = di
	if di != 0 {
		P = O
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	P = O
	goto c
ad:
	dD = m.Env.PyObject_SetAttr(m, b, ar, K)
	a = m.M
	aw = dD
	goto o
e:
	dw = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[116])))
	b = *(*int32)(unsafe.Add(a, uint32(c)+72))
	dx = *(*int32)(unsafe.Add(a, uint32(b)+4))
	as = *(*int32)(unsafe.Add(a, uint32(dx)+76))
	if as == 0 {
		goto ad
	}
	dy = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, b, ar, K)
	a = m.M
	aw = dy
	goto o
k:
	switch l2 + -1 {
	case 0:
		ad = 0
		goto q
	case 1:
		goto ae
	default:
		goto V
	}
f:
	S = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if S == 0 {
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < am {
		goto d
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = an
	if an != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto d
l:
	dq = m.G1
	dr = Fn10889(m, l3, l1+l2<<2, c+56, d, c+72, l2, Z, dq+92332, 1)
	a = m.M
	if dr < 0 {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if ak != 0 {
		ac = ak
		goto af
	}
	Q = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	al = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < al {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = al + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = Q
	ac = Q
af:
	if l2 != 0 {
		K = ac
		goto e
	}
	ds = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if ds != 0 {
		K = ac
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = R + 92332
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = R + 6849
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = R + 122704
	dt = m.G10
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = m.Env.PyErr_Format(m, du, R+122245, c+32)
	a = m.M
	goto f
m:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aj {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aj + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = ab
	goto l
U:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ai {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ai + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = aa
	goto m
q:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ap {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = ap + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = ae
	if ad != 0 {
		K = ad
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aq {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aq + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = U
	K = U
	goto e
ae:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ao {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ao + 1
al:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = T
	ad = T
	goto q
W:
	at = I + 6849
	goto X
Y:
	au = 1
	goto Z
aa:
	av = I + 122704
	goto ab
ac:
	dE = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[117])))
	dG = m.Env.PyDict_Pop(m, d, dF, c+56)
	a = m.M
	if dG != 0 {
		goto am
	}
	dH = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < ay {
		goto an
	}
	dI = m.G5
	*(*int32)(unsafe.Add(a, uint32(dI))) = ay + 1
an:
	dJ = m.G5
	i = dJ
ao:
	dK = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[117])))
	dL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(dL)+76))
	if aB == 0 {
		goto ap
	}
	dM = m.T0[aB].(func(*base.Module, int32, int32, int32) int32)(m, b, aA, i)
	a = m.M
	aC = dM
aq:
	if 0 <= aC {
		goto ar
	}
	L = 153
	N = i
r:
	a8 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a8 {
		e = L
		goto a
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = a9
	if a9 != 0 {
		e = L
		goto a
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	e = L
	goto a
am:
	az = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if az != 0 {
		i = az
		goto ao
	}
	e = 153
	goto a
ap:
	dN = m.Env.PyObject_SetAttr(m, b, aA, i)
	a = m.M
	aC = dN
	goto aq
b:
	da = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < da {
		e = g
		goto a
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = db
	if db != 0 {
		e = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	e = g
	goto a
s:
	ek = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[121])))
	el = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(el)+76))
	if bb == 0 {
		goto as
	}
	em = m.T0[bb].(func(*base.Module, int32, int32, int32) int32)(m, b, ba, l)
	a = m.M
	bc = em
at:
	if 0 <= bc {
		goto au
	}
	f = l
	g = 156
	goto b
av:
	ei = m.G39
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	m.Env.PyErr_SetObject(m, ej, aV)
	a = m.M
	e = aO
	goto a
ar:
	aD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aD {
		goto t
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aE
	if aE != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	dO = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[118])))
	dQ = m.Env.PyDict_Pop(m, d, dP, c+56)
	a = m.M
	if dQ != 0 {
		goto aw
	}
	dR = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < aF {
		goto ax
	}
	dS = m.G5
	*(*int32)(unsafe.Add(a, uint32(dS))) = aF + 1
ax:
	dT = m.G5
	j = dT
ay:
	dU = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[118])))
	dV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(dV)+76))
	if aI == 0 {
		goto az
	}
	dW = m.T0[aI].(func(*base.Module, int32, int32, int32) int32)(m, b, aH, j)
	a = m.M
	aJ = dW
aA:
	if 0 <= aJ {
		goto aB
	}
	L = 154
	N = j
	goto r
aw:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if aG != 0 {
		j = aG
		goto ay
	}
	e = 154
	goto a
az:
	dX = m.Env.PyObject_SetAttr(m, b, aH, j)
	a = m.M
	aJ = dX
	goto aA
aB:
	aK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aK {
		goto u
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aL
	if aL != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	dY = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[118])))
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(dZ)+72))
	if aN == 0 {
		goto aC
	}
	d0 = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, b, aM)
	a = m.M
	J = d0
aD:
	aO = 155
	if J == 0 {
		e = aO
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aP {
		goto v
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aQ
	if aQ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
v:
	d2 = m.G5
	if J == d2 {
		goto aE
	}
	d3 = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[119])))
	aR = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aR {
		h = af
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aR + 1
	d4 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[119])))
	h = d5
j:
	d6 = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[120])))
	d7 = m.Env.PyDict_Pop(m, d, aV, c+56)
	a = m.M
	if d7 != 0 {
		goto aF
	}
	if h == 0 {
		goto av
	}
	aW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aW {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aW + 1
aG:
	k = h
aH:
	aY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aY {
		goto w
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aZ
	if aZ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	d8 = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[120])))
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(d9)+76))
	if a1 == 0 {
		goto aI
	}
	ea = m.T0[a1].(func(*base.Module, int32, int32, int32) int32)(m, b, a0, k)
	a = m.M
	a2 = ea
aJ:
	if 0 <= a2 {
		goto aK
	}
	f = k
	g = 155
	goto b
aC:
	d1 = m.Env.PyObject_GetAttr(m, b, aM)
	a = m.M
	J = d1
	goto aD
aE:
	aS = m.G5
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < aT {
		h = aS
		goto j
	}
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(aU))) = aT + 1
	h = aU
	goto j
aL:
	a7 = 155
	if h == 0 {
		e = a7
		goto a
	}
	L = a7
	N = h
	goto r
aF:
	aX = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if aX == 0 {
		goto aL
	}
	k = aX
	goto aH
aI:
	eb = m.Env.PyObject_SetAttr(m, b, a0, k)
	a = m.M
	a2 = eb
	goto aJ
aK:
	a3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a3 {
		goto x
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a4
	if a4 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
x:
	ec = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[121])))
	ee = m.Env.PyDict_Pop(m, d, ed, c+56)
	a = m.M
	if ee != 0 {
		goto aM
	}
	ef = m.G5
	a5 = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < a5 {
		goto aN
	}
	eg = m.G5
	*(*int32)(unsafe.Add(a, uint32(eg))) = a5 + 1
aN:
	eh = m.G5
	l = eh
	goto s
aM:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if a6 != 0 {
		l = a6
		goto s
	}
	e = 156
	goto a
as:
	en = m.Env.PyObject_SetAttr(m, b, ba, l)
	a = m.M
	bc = en
	goto at
au:
	bd = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bd {
		goto y
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = be
	if be != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
y:
	eo = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[122])))
	eq = m.Env.PyDict_Pop(m, d, ep, c+56)
	a = m.M
	if eq != 0 {
		goto aO
	}
	er = m.G5
	bf = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < bf {
		goto aP
	}
	es = m.G5
	*(*int32)(unsafe.Add(a, uint32(es))) = bf + 1
aP:
	et = m.G5
	n = et
aQ:
	eu = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[122])))
	ev = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(ev)+76))
	if bi == 0 {
		goto aR
	}
	ew = m.T0[bi].(func(*base.Module, int32, int32, int32) int32)(m, b, bh, n)
	a = m.M
	bj = ew
aS:
	if 0 <= bj {
		goto aT
	}
	f = n
	g = 157
	goto b
aO:
	bg = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if bg != 0 {
		n = bg
		goto aQ
	}
	e = 157
	goto a
aR:
	ex = m.Env.PyObject_SetAttr(m, b, bh, n)
	a = m.M
	bj = ex
	goto aS
aT:
	bk = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bk {
		goto z
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bl
	if bl != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
z:
	ey = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[123])))
	eA = m.Env.PyDict_Pop(m, d, ez, c+56)
	a = m.M
	if eA != 0 {
		goto aU
	}
	eB = m.G5
	bm = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < bm {
		goto aV
	}
	eC = m.G5
	*(*int32)(unsafe.Add(a, uint32(eC))) = bm + 1
aV:
	eD = m.G5
	o = eD
aW:
	eE = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[123])))
	eF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(eF)+76))
	if bp == 0 {
		goto aX
	}
	eG = m.T0[bp].(func(*base.Module, int32, int32, int32) int32)(m, b, bo, o)
	a = m.M
	bq = eG
aY:
	if 0 <= bq {
		goto aZ
	}
	f = o
	g = 158
	goto b
aU:
	bn = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if bn != 0 {
		o = bn
		goto aW
	}
	e = 158
	goto a
aX:
	eH = m.Env.PyObject_SetAttr(m, b, bo, o)
	a = m.M
	bq = eH
	goto aY
aZ:
	br = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < br {
		goto A
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bs
	if bs != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
A:
	eI = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[124])))
	eK = m.Env.PyDict_Pop(m, d, eJ, c+56)
	a = m.M
	if eK != 0 {
		goto a0
	}
	eL = m.G5
	bt = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < bt {
		goto a1
	}
	eM = m.G5
	*(*int32)(unsafe.Add(a, uint32(eM))) = bt + 1
a1:
	eN = m.G5
	p = eN
a2:
	eO = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[124])))
	eP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(eP)+76))
	if bw == 0 {
		goto a3
	}
	eQ = m.T0[bw].(func(*base.Module, int32, int32, int32) int32)(m, b, bv, p)
	a = m.M
	bx = eQ
a4:
	if 0 <= bx {
		goto a5
	}
	f = p
	g = 159
	goto b
a0:
	bu = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if bu != 0 {
		p = bu
		goto a2
	}
	e = 159
	goto a
a3:
	eR = m.Env.PyObject_SetAttr(m, b, bv, p)
	a = m.M
	bx = eR
	goto a4
a5:
	by = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < by {
		goto B
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bz
	if bz != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
B:
	eS = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[125])))
	eU = m.Env.PyDict_Pop(m, d, eT, c+56)
	a = m.M
	if eU != 0 {
		goto a6
	}
	eV = m.G5
	bA = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < bA {
		goto a7
	}
	eW = m.G5
	*(*int32)(unsafe.Add(a, uint32(eW))) = bA + 1
a7:
	eX = m.G5
	q = eX
a8:
	eY = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[125])))
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(eZ)+76))
	if bD == 0 {
		goto a9
	}
	e0 = m.T0[bD].(func(*base.Module, int32, int32, int32) int32)(m, b, bC, q)
	a = m.M
	bE = e0
ba:
	if 0 <= bE {
		goto bb
	}
	f = q
	g = 160
	goto b
a6:
	bB = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if bB != 0 {
		q = bB
		goto a8
	}
	e = 160
	goto a
a9:
	e1 = m.Env.PyObject_SetAttr(m, b, bC, q)
	a = m.M
	bE = e1
	goto ba
bb:
	bF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bF {
		goto C
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bG
	if bG != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
C:
	e2 = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[126])))
	e4 = m.G5
	r = Fn10904(m, d, e3, e4)
	a = m.M
	if r == 0 {
		e = 161
		goto a
	}
	e5 = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[126])))
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(e6)+76))
	if bI == 0 {
		goto bc
	}
	e7 = m.T0[bI].(func(*base.Module, int32, int32, int32) int32)(m, b, bH, r)
	a = m.M
	bJ = e7
bd:
	if 0 <= bJ {
		goto be
	}
	f = r
	g = 161
	goto b
bc:
	e8 = m.Env.PyObject_SetAttr(m, b, bH, r)
	a = m.M
	bJ = e8
	goto bd
be:
	bK = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bK {
		goto D
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bL
	if bL != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
D:
	e9 = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[127])))
	fb = m.G5
	s = Fn10904(m, d, fa, fb)
	a = m.M
	if s == 0 {
		e = 162
		goto a
	}
	fc = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[127])))
	fd = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(fd)+76))
	if bN == 0 {
		goto bf
	}
	fe = m.T0[bN].(func(*base.Module, int32, int32, int32) int32)(m, b, bM, s)
	a = m.M
	bO = fe
bg:
	if 0 <= bO {
		goto bh
	}
	f = s
	g = 162
	goto b
bf:
	ff = m.Env.PyObject_SetAttr(m, b, bM, s)
	a = m.M
	bO = ff
	goto bg
bh:
	bP = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bP {
		goto E
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bQ
	if bQ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
E:
	fg = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[128])))
	fi = m.G5
	t = Fn10904(m, d, fh, fi)
	a = m.M
	if t == 0 {
		e = 163
		goto a
	}
	fj = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[128])))
	fk = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(fk)+76))
	if bS == 0 {
		goto bi
	}
	fl = m.T0[bS].(func(*base.Module, int32, int32, int32) int32)(m, b, bR, t)
	a = m.M
	bT = fl
bj:
	if 0 <= bT {
		goto bk
	}
	f = t
	g = 163
	goto b
bi:
	fm = m.Env.PyObject_SetAttr(m, b, bR, t)
	a = m.M
	bT = fm
	goto bj
bk:
	bU = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bU {
		goto F
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bV
	if bV != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
F:
	fn = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[129])))
	fp = m.G5
	u = Fn10904(m, d, fo, fp)
	a = m.M
	if u == 0 {
		e = 164
		goto a
	}
	fq = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[129])))
	fr = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(fr)+76))
	if bX == 0 {
		goto bl
	}
	fs = m.T0[bX].(func(*base.Module, int32, int32, int32) int32)(m, b, bW, u)
	a = m.M
	bY = fs
bm:
	if 0 <= bY {
		goto bn
	}
	f = u
	g = 164
	goto b
bl:
	ft = m.Env.PyObject_SetAttr(m, b, bW, u)
	a = m.M
	bY = ft
	goto bm
bn:
	bZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bZ {
		goto G
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b0
	if b0 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
G:
	fu = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[130])))
	fw = m.G5
	v = Fn10904(m, d, fv, fw)
	a = m.M
	if v == 0 {
		e = 165
		goto a
	}
	fx = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[130])))
	fy = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(fy)+76))
	if b2 == 0 {
		goto bo
	}
	fz = m.T0[b2].(func(*base.Module, int32, int32, int32) int32)(m, b, b1, v)
	a = m.M
	b3 = fz
bp:
	if 0 <= b3 {
		goto bq
	}
	f = v
	g = 165
	goto b
bo:
	fA = m.Env.PyObject_SetAttr(m, b, b1, v)
	a = m.M
	b3 = fA
	goto bp
bq:
	b4 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b4 {
		goto H
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b5
	if b5 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
H:
	fB = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[131])))
	fD = m.G5
	w = Fn10904(m, d, fC, fD)
	a = m.M
	if w == 0 {
		e = 166
		goto a
	}
	fE = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[131])))
	fF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(fF)+76))
	if b7 == 0 {
		goto br
	}
	fG = m.T0[b7].(func(*base.Module, int32, int32, int32) int32)(m, b, b6, w)
	a = m.M
	b8 = fG
bs:
	if 0 <= b8 {
		goto bt
	}
	f = w
	g = 166
	goto b
br:
	fH = m.Env.PyObject_SetAttr(m, b, b6, w)
	a = m.M
	b8 = fH
	goto bs
bt:
	b9 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b9 {
		goto I
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ca
	if ca != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
I:
	fI = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[132])))
	fK = m.G5
	x = Fn10904(m, d, fJ, fK)
	a = m.M
	if x == 0 {
		e = 167
		goto a
	}
	fL = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[132])))
	fM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(fM)+76))
	if cc == 0 {
		goto bu
	}
	fN = m.T0[cc].(func(*base.Module, int32, int32, int32) int32)(m, b, cb, x)
	a = m.M
	cd = fN
bv:
	if 0 <= cd {
		goto bw
	}
	f = x
	g = 167
	goto b
bu:
	fO = m.Env.PyObject_SetAttr(m, b, cb, x)
	a = m.M
	cd = fO
	goto bv
bw:
	ce = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ce {
		goto J
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cf
	if cf != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
J:
	fP = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[133])))
	fR = m.G5
	y = Fn10904(m, d, fQ, fR)
	a = m.M
	if y == 0 {
		e = 168
		goto a
	}
	fS = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[133])))
	fT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(fT)+76))
	if ch == 0 {
		goto bx
	}
	fU = m.T0[ch].(func(*base.Module, int32, int32, int32) int32)(m, b, cg, y)
	a = m.M
	ci = fU
by:
	if 0 <= ci {
		goto bz
	}
	f = y
	g = 168
	goto b
bx:
	fV = m.Env.PyObject_SetAttr(m, b, cg, y)
	a = m.M
	ci = fV
	goto by
bz:
	cj = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cj {
		goto K
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ck
	if ck != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
K:
	fW = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[134])))
	fY = m.G5
	z = Fn10904(m, d, fX, fY)
	a = m.M
	if z == 0 {
		e = 169
		goto a
	}
	fZ = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[134])))
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(f0)+76))
	if cm == 0 {
		goto bA
	}
	f1 = m.T0[cm].(func(*base.Module, int32, int32, int32) int32)(m, b, cl, z)
	a = m.M
	cn = f1
bB:
	if 0 <= cn {
		goto bC
	}
	f = z
	g = 169
	goto b
bA:
	f2 = m.Env.PyObject_SetAttr(m, b, cl, z)
	a = m.M
	cn = f2
	goto bB
bC:
	co = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < co {
		goto L
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cp
	if cp != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
L:
	f3 = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[135])))
	f5 = m.G5
	A = Fn10904(m, d, f4, f5)
	a = m.M
	if A == 0 {
		e = 170
		goto a
	}
	f6 = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[135])))
	f7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(f7)+76))
	if cr == 0 {
		goto bD
	}
	f8 = m.T0[cr].(func(*base.Module, int32, int32, int32) int32)(m, b, cq, A)
	a = m.M
	cs = f8
bE:
	if 0 <= cs {
		goto bF
	}
	f = A
	g = 170
	goto b
bD:
	f9 = m.Env.PyObject_SetAttr(m, b, cq, A)
	a = m.M
	cs = f9
	goto bE
bF:
	ct = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ct {
		goto M
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cu
	if cu != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
M:
	ga = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[136])))
	gc = m.G5
	B = Fn10904(m, d, gb, gc)
	a = m.M
	if B == 0 {
		e = 171
		goto a
	}
	gd = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[136])))
	ge = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(ge)+76))
	if cw == 0 {
		goto bG
	}
	gf = m.T0[cw].(func(*base.Module, int32, int32, int32) int32)(m, b, cv, B)
	a = m.M
	cx = gf
bH:
	if 0 <= cx {
		goto bI
	}
	f = B
	g = 171
	goto b
bG:
	gg = m.Env.PyObject_SetAttr(m, b, cv, B)
	a = m.M
	cx = gg
	goto bH
bI:
	cy = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cy {
		goto N
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cz
	if cz != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
N:
	gh = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[137])))
	gj = m.G5
	C = Fn10904(m, d, gi, gj)
	a = m.M
	if C == 0 {
		e = 172
		goto a
	}
	gk = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[137])))
	gl = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(gl)+76))
	if cB == 0 {
		goto bJ
	}
	gm = m.T0[cB].(func(*base.Module, int32, int32, int32) int32)(m, b, cA, C)
	a = m.M
	cC = gm
bK:
	if 0 <= cC {
		goto bL
	}
	f = C
	g = 172
	goto b
bJ:
	gn = m.Env.PyObject_SetAttr(m, b, cA, C)
	a = m.M
	cC = gn
	goto bK
bL:
	cD = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cD {
		goto O
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cE
	if cE != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
O:
	gp = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[138])))
	gr = m.G5
	D = Fn10904(m, d, gq, gr)
	a = m.M
	if D == 0 {
		e = 173
		goto a
	}
	gs = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[138])))
	gt = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(gt)+76))
	if cG == 0 {
		goto bM
	}
	gu = m.T0[cG].(func(*base.Module, int32, int32, int32) int32)(m, b, cF, D)
	a = m.M
	cH = gu
bN:
	if 0 <= cH {
		goto bO
	}
	f = D
	g = 173
	goto b
bM:
	gv = m.Env.PyObject_SetAttr(m, b, cF, D)
	a = m.M
	cH = gv
	goto bN
bO:
	cI = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cI {
		goto P
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cJ
	if cJ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
P:
	gw = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[139])))
	gy = m.G22
	E = Fn10904(m, d, gx, gy)
	a = m.M
	if E == 0 {
		e = 174
		goto a
	}
	gz = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[139])))
	gA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(gA)+76))
	if cL == 0 {
		goto bP
	}
	gB = m.T0[cL].(func(*base.Module, int32, int32, int32) int32)(m, b, cK, E)
	a = m.M
	cM = gB
bQ:
	if 0 <= cM {
		goto bR
	}
	f = E
	g = 174
	goto b
bP:
	gC = m.Env.PyObject_SetAttr(m, b, cK, E)
	a = m.M
	cM = gC
	goto bQ
bR:
	cN = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cN {
		goto Q
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cO
	if cO != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
Q:
	gD = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[140])))
	gF = m.G5
	F = Fn10904(m, d, gE, gF)
	a = m.M
	if F == 0 {
		e = 175
		goto a
	}
	gG = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[140])))
	gH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(gH)+76))
	if cQ == 0 {
		goto bS
	}
	gI = m.T0[cQ].(func(*base.Module, int32, int32, int32) int32)(m, b, cP, F)
	a = m.M
	cR = gI
bT:
	if 0 <= cR {
		goto bU
	}
	f = F
	g = 175
	goto b
bS:
	gJ = m.Env.PyObject_SetAttr(m, b, cP, F)
	a = m.M
	cR = gJ
	goto bT
bU:
	cS = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cS {
		goto R
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cT
	if cT != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
R:
	gK = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[141])))
	gM = m.G5
	G = Fn10904(m, d, gL, gM)
	a = m.M
	if G == 0 {
		e = 176
		goto a
	}
	gN = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[141])))
	gO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(gO)+76))
	if cV == 0 {
		goto bV
	}
	gP = m.T0[cV].(func(*base.Module, int32, int32, int32) int32)(m, b, cU, G)
	a = m.M
	cW = gP
bW:
	if 0 <= cW {
		goto bX
	}
	f = G
	g = 176
	goto b
bV:
	gQ = m.Env.PyObject_SetAttr(m, b, cU, G)
	a = m.M
	cW = gQ
	goto bW
bX:
	cX = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cX {
		goto S
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cY
	if cY != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
S:
	gR = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[142])))
	gT = m.G22
	H = Fn10904(m, d, gS, gT)
	a = m.M
	if H == 0 {
		e = 177
		goto a
	}
	gU = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[142])))
	gV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(gV)+76))
	if c0 == 0 {
		goto bY
	}
	gW = m.T0[c0].(func(*base.Module, int32, int32, int32) int32)(m, b, cZ, H)
	a = m.M
	c1 = gW
bZ:
	if 0 <= c1 {
		goto b0
	}
	f = H
	g = 177
	goto b
bY:
	gX = m.Env.PyObject_SetAttr(m, b, cZ, H)
	a = m.M
	c1 = gX
	goto bZ
b0:
	c2 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < c2 {
		goto T
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = c3
	if c3 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
T:
	gY = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[143])))
	gZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(gZ)+76))
	if c5 == 0 {
		goto b1
	}
	g0 = m.T0[c5].(func(*base.Module, int32, int32, int32) int32)(m, b, c4, d)
	a = m.M
	c6 = g0
b2:
	if 0 <= c6 {
		goto b3
	}
	e = 178
	goto a
b1:
	g1 = m.Env.PyObject_SetAttr(m, b, c4, d)
	a = m.M
	c6 = g1
	goto b2
b3:
	c7 = m.G5
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < c8 {
		O = c7
		goto p
	}
	c9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c9))) = c8 + 1
	O = c9
	goto p
}
func Fn10985(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eN, b, aj, eO, ak, bM, aU, bN, aV, bO, aW, bP, aX, bQ, aY, bR int32
	var aZ, bS, a0, eP, eQ, a1, bT, a2, bU, a3, bV, a4, bW, a5, bX, a6 int32
	var bY, al, eR, eS, eT, a7, eU, eV, bZ, a8, b0, a9, eW, b1, b2, ba int32
	var H, I, eX, eY, eZ, e0, b3, O, e1, e2, e3, am, P, J, b4, b5 int32
	var e4, e5, b6, b7, an, e6, b8, b9, f, bb, i, c, j, e7, e8, ca int32
	var e9, bc, cb, bd, cc, be, cd, ao, bf, ce, fa, fb, fc, cf, cg, ap int32
	var ch, fd, ci, fe, ff, d, Q, cj, ck, x, fg, bg, y, fh, cl, bh int32
	var cm, bi, cn, fi, z, g, h, co, fj, cp, fk, cq, fl, fm, A, fn int32
	var fo, bj, R, cr, cs, bk, bl, ct, cu, q, aq, ar, as, cv, K, cw int32
	var cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM int32
	var at, cN, cO, cP, cQ, cR, cS, au, fp, L, B, r, fq, cT, fr, fs int32
	var ft, fu, fv, bm, cU, bn, cV, fw, cW, bo, cX, fx, fy, bp, fz, bq int32
	var av, fA, C, s, fB, cY, fC, fD, fE, fF, fG, br, cZ, bs, c0, fH int32
	var c1, bt, c2, fI, fJ, bu, fK, bv, c3, fL, D, t, fM, c4, fN, fO int32
	var fP, fQ, fR, bw, c5, bx, c6, fS, c7, by, c8, fT, fU, bz, c9, k int32
	var da, db, fV, bA, fW, S, dc, dd, fX, fY, fZ, de, l, f0, f1, T int32
	var U, df, dg, bB, bC, dh, di, u, E, aw, ax, dj, V, dk, dl, dm int32
	var dn, F, do, dp, dq, bD, dr, ds, bE, dt, du, bF, dv, dw, dx, dy int32
	var dz, ay, dA, dB, dC, dD, dE, dF, f2, bG, dG, dH, v, dI, n, bH int32
	var f3, dJ, dK, bI, dL, W, dM, bJ, dN, X, Y, dO, dP, dQ, dR, az int32
	var dS, dT, dU, dV, dW, dX, N, aA, aB, f4, f5, aC, dY, dZ, d0, d1 int32
	var d2, d3, bK, G, d4, aD, d5, d6, d7, d8, d9, ea, Z, aa, ab, ac int32
	var eb, ec, ad, ae, af, aE, ed, ee, aF, ef, eg, aG, eh, ei, ej, o int32
	var w, e, p, ek, el, em, en, aH, eo, ep, aI, eq, er, aJ, es, et int32
	var aK, eu, ev, aL, ew, ex, aM, ey, ez, ag, aN, f6, f7, f8, aO, eA int32
	var eB, aP, eC, eD, aQ, eE, eF, aR, eG, eH, aS, eI, eJ, aT, eK, eL int32
	var eM, ah, ai int32
	var bL, f9, ga, gb int64
	_, _, _ = eT, f5, f8
	eN = m.G0
	b = eN - 144
	m.G0 = b
	bL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bL
	aj = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eO
	f9 = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gb
	if l3 == 0 {
		goto aa
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ak < 0 {
		goto f
	}
	if ak == 0 {
		goto aa
	}
	bM = l1 + l2<<2
	switch l2 {
	case 0:
		goto aB
	case 1:
		goto ab
	case 2:
		goto ac
	case 3:
		goto ad
	case 4:
		goto ae
	case 5:
		goto af
	case 6:
		goto aC
	default:
	}
aD:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 6
	al = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = al + 16879
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = al + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = al + 27185
	eR = m.G10
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	eT = m.Env.PyErr_Format(m, eS, al+122245, b)
	a = m.M
g:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aP == 0 {
		goto q
	}
	eC = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eC {
		goto q
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eD
	if eD != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
q:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aQ == 0 {
		goto r
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eE {
		goto r
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eF
	if eF != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
r:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aR == 0 {
		goto s
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eG {
		goto s
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eH
	if eH != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
s:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aS == 0 {
		goto t
	}
	eI = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eI {
		goto t
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eJ
	if eJ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
t:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aT == 0 {
		goto u
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eK {
		goto u
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eL
	if eL != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
u:
	eM = m.G1
	Fn10771(m, eM+16849, 1149, eM+2309)
	a = m.M
	ah = b
	ai = 0
h:
	m.G0 = ah + 144
	return ai
f:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aO == 0 {
		goto g
	}
	eA = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eA {
		goto g
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eB
	if eB != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 6
	aN = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aN + 16879
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aN + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aN + 27185
	f6 = m.G10
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	f8 = m.Env.PyErr_Format(m, f7, aN+122245, b+32)
	a = m.M
	goto f
aE:
	ag = I + 2
	goto d
aF:
	ag = I + 3
	goto d
i:
	O = *(*int32)(unsafe.Add(a, uint32(b)+116))
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	am = *(*int32)(unsafe.Add(a, uint32(b)+96))
	P = *(*int32)(unsafe.Add(a, uint32(b)+100))
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = J
	b4 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b4 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = b4 + 1
aG:
	b5 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	e4 = m.G28
	if b5 == e4 {
		goto aH
	}
	e5 = m.G29
	if b5 != e5 {
		goto aI
	}
aH:
	b6 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b6 {
		b7 = 0
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = b6 + 1
	b7 = 0
aJ:
	b9 = 0
	f = O
	bb = b7
aK:
	i = 0
	c = P
	j = b9
j:
	if bb != 0 {
		goto aL
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e8 = m.G28
	ca = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if e7 != e8 {
		goto aM
	}
	if ca <= j {
		goto k
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(e9+j<<2)))
	cb = *(*int32)(unsafe.Add(a, uint32(bc)))
	if cb < 1073741824 {
		be = bc
		cd = cb
		goto ag
	}
	ao = bc
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ao
	d = ao
	Q = j + 1
aN:
	if i == 0 {
		goto v
	}
	cj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cj {
		goto v
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ck
	if ck != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	x = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fg = *(*int32)(unsafe.Add(a, uint32(x)+92))
	bg = fg
aO:
	y = *(*int32)(unsafe.Add(a, uint32(bg)))
	if y == 0 {
		goto aP
	}
	fh = m.G5
	if y != fh {
		goto aQ
	}
aP:
	cl = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	if cl != 0 {
		bg = cl
		goto aO
	}
	bh = 0
	z = bh
	g = bh
	h = bh
aR:
	co = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < co {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = co + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = d
	fj = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[148])))
	fk = *(*int32)(unsafe.Add(a, uint32(am)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(fk)+72))
	if cq == 0 {
		goto aT
	}
	fl = m.T0[cq].(func(*base.Module, int32, int32) int32)(m, am, cp)
	a = m.M
	A = fl
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = A
	if A == 0 {
		goto aV
	}
	fn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fo = m.G27
	if fn == fo {
		goto aW
	}
	q = 0
	aq = -2147483643
	ar = b + 64 | 4
w:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e3
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	as = *(*int32)(unsafe.Add(a, uint32(b)+136))
	cv = 0
	K = Fn10758(m, as, ar, aq, cv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = K
	if q == cv {
		goto x
	}
	cw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cw {
		goto x
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cx
	if cx != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
x:
	cy = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cy {
		goto ai
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cz
	if cz != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	cA = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cA {
		goto aj
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cB
	if cB != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aj:
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cC
	if K == cC {
		goto aX
	}
	cD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cD {
		goto ak
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cE
	if cE != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ak:
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cF
	if g == cF {
		goto y
	}
	cG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cG {
		goto y
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cH
	if cH != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	if z == 0 {
		goto z
	}
	cI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cI {
		goto z
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cJ
	if cJ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
z:
	if h == 0 {
		i = d
		c = K
		j = Q
		goto j
	}
	cK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cK {
		i = d
		c = K
		j = Q
		goto j
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cL
	if cL != 0 {
		i = d
		c = K
		j = Q
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	i = d
	c = K
	j = Q
	goto j
al:
	bZ = (2 - l2) & 3
	if bZ == 0 {
		ba = l2
		goto aY
	}
	a8 = b + 96 + l2<<2
	b0 = bZ
	a9 = l2
aZ:
	eW = *(*int32)(unsafe.Add(a, uint32(a8)))
	if eW == 0 {
		ag = a9
		goto d
	}
	b1 = a9 + 1
	b2 = b0 + -1
	if b2 != 0 {
		a8 = a8 + 4
		b0 = b2
		a9 = b1
		goto aZ
	}
	ba = b1
aY:
	if uint32(l2+-3) < 3 {
		goto i
	}
	H = b + 96 + ba<<2
	I = ba
a0:
	eX = *(*int32)(unsafe.Add(a, uint32(H)))
	if eX == 0 {
		ag = I
		goto d
	}
	eY = *(*int32)(unsafe.Add(a, uint32(H+4)))
	if eY != 0 {
		goto a1
	}
	ag = I + 1
	goto d
aB:
	a7 = 0
	eU = m.G1
	eV = Fn10889(m, l3, bM, b+64, a7, b+96, l2, ak, eU+16879, a7)
	a = m.M
	if eV < a7 {
		goto f
	}
	goto al
aa:
	if l2 != 6 {
		goto aD
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bT = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bT {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bT + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bU {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bU + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < bV {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = bV + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < bW {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = bW + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bX = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bX {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bX + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bY = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < bY {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = bY + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a6
	goto i
ab:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bS = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bS {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bS + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aZ
	a0 = 0
	eP = m.G1
	eQ = Fn10889(m, l3, bM, b+64, a0, b+96, l2, ak, eP+16879, a0)
	a = m.M
	if eQ < a0 {
		goto f
	}
	if 5 < uint32(l2) {
		goto i
	}
	goto al
ac:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bR {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bR + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aY
	goto ab
ad:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bQ {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bQ + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aX
	goto ac
ae:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bP {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bP + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aW
	goto ad
af:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bO = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bO {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bO + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aV
	goto ae
aC:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bN = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bN {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bN + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aU
	goto af
a1:
	eZ = *(*int32)(unsafe.Add(a, uint32(H+8)))
	if eZ == 0 {
		goto aE
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(H+12)))
	if e0 == 0 {
		goto aF
	}
	b3 = I + 4
	if b3 != 6 {
		H = H + 16
		I = b3
		goto a0
	}
	goto i
c:
	if o == 0 {
		goto A
	}
	ek = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ek {
		goto A
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = el
	if el != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
A:
	em = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < em {
		goto am
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = en
	if en != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
am:
	aH = *(*int32)(unsafe.Add(a, uint32(e)+96))
	if aH == 0 {
		goto B
	}
	eo = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eo {
		goto B
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ep
	if ep != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
B:
	aI = *(*int32)(unsafe.Add(a, uint32(e)+100))
	if aI == 0 {
		goto C
	}
	eq = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eq {
		goto C
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = er
	if er != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
C:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+104))
	if aJ == 0 {
		goto D
	}
	es = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < es {
		goto D
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = et
	if et != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
D:
	aK = *(*int32)(unsafe.Add(a, uint32(e)+108))
	if aK == 0 {
		goto E
	}
	eu = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eu {
		goto E
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ev
	if ev != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
E:
	aL = *(*int32)(unsafe.Add(a, uint32(e)+112))
	if aL == 0 {
		goto F
	}
	ew = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ew {
		goto F
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = ex
	if ex != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
F:
	aM = *(*int32)(unsafe.Add(a, uint32(e)+116))
	if aM == 0 {
		ah = e
		ai = p
		goto h
	}
	ey = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ey {
		ah = e
		ai = p
		goto h
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ez
	if ez != 0 {
		ah = e
		ai = p
		goto h
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	ah = e
	ai = p
	goto h
e:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aE == 0 {
		goto G
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ed {
		goto G
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ee
	if ee != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
G:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aF == 0 {
		goto H
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ef {
		goto H
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = eg
	if eg != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
H:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aG == 0 {
		goto I
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eh {
		goto I
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ei
	if ei != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
I:
	ej = m.G1
	Fn10771(m, ej+16849, af, ej+2309)
	a = m.M
	o = ad
	w = ae
	e = b
	p = 0
	goto c
J:
	eb = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eb {
		ad = Z
		ae = aa
		af = ac
		goto e
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ec
	if ec != 0 {
		ad = Z
		ae = aa
		af = ac
		goto e
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	ad = Z
	ae = aa
	af = ac
	goto e
aI:
	an = m.Env.PyObject_GetIter(m, O)
	a = m.M
	if an == 0 {
		ad = 0
		ae = P
		af = 1152
		goto e
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(an)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(e6)+112))
	if b8 != 0 {
		b9 = -1
		f = an
		bb = b8
		goto aK
	}
	Z = 0
	aa = P
	ab = an
	ac = 1152
	goto J
l:
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cS
	au = *(*int32)(unsafe.Add(a, uint32(x)+88))
	fp = m.G17
	L = 1154
	if au == cS {
		G = L
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(au)+4))
	r = *(*int32)(unsafe.Add(a, uint32(fp)))
	if B == r {
		goto a
	}
	fq = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(fq)+84))
	if cT&67108864 == 0 {
		goto be
	}
	fr = Fn10927(m, B, r)
	a = m.M
	bp = fr
an:
	if bp != 0 {
		goto a
	}
	fz = *(*int32)(unsafe.Add(a, uint32(x)+88))
	bq = fz
bf:
	if bq == 0 {
		G = L
		goto b
	}
	av = bq
bg:
	fA = m.G10
	C = *(*int32)(unsafe.Add(a, uint32(av)+4))
	s = *(*int32)(unsafe.Add(a, uint32(fA)))
	if C == s {
		goto a
	}
	fB = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(fB)+84))
	if cY&67108864 == 0 {
		goto bh
	}
	fC = Fn10927(m, C, s)
	a = m.M
	bu = fC
ao:
	if bu != 0 {
		goto a
	}
	fK = *(*int32)(unsafe.Add(a, uint32(x)+88))
	bv = fK
bi:
	if bv == 0 {
		G = L
		goto b
	}
	c3 = bv
bj:
	fL = m.G55
	D = *(*int32)(unsafe.Add(a, uint32(c3)+4))
	t = *(*int32)(unsafe.Add(a, uint32(fL)))
	if D == t {
		goto a
	}
	fM = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(fM)+84))
	if c4&67108864 == 0 {
		goto bk
	}
	fN = Fn10927(m, D, t)
	a = m.M
	bz = fN
ap:
	if bz == 0 {
		G = L
		goto b
	}
a:
	c9 = m.G1
	Fn10771(m, c9+16849, 1154, c9+2309)
	a = m.M
	Fn10917(m, x, b+140, b+136, b+132)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+136))
	da = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < da {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = da + 1
bl:
	db = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[149])))
	bA = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[150])))
	fW = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, fV, bA, fW)
	a = m.M
	if S == 0 {
		goto bm
	}
	dc = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dc {
		l = S
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = dc + 1
	l = S
aq:
	f0 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	f1 = m.G27
	if f0 == f1 {
		goto bn
	}
	u = 0
	E = l
	aw = -2147483646
	ax = b + 68
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e2
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	dj = 0
	V = Fn10758(m, E, ax, aw, dj)
	a = m.M
	if u == dj {
		goto L
	}
	dk = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dk {
		goto L
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dl
	if dl != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
L:
	dm = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dm {
		goto ar
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dn
	if dn != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ar:
	if V == 0 {
		goto M
	}
	F = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if F == 0 {
		goto bo
	}
	do = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < do {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = do + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = V
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = c
	dp = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dp {
		goto as
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dq
	if dq != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
as:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+140))
	dr = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < dr {
		goto at
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = ds
	if ds != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	bE = *(*int32)(unsafe.Add(a, uint32(b)+136))
	dt = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < dt {
		goto au
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = du
	if du != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	bF = *(*int32)(unsafe.Add(a, uint32(b)+132))
	dv = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < dv {
		goto av
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = dw
	if dw != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	dx = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dx {
		goto aw
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dy
	if dy != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aw:
	dz = *(*int32)(unsafe.Add(a, uint32(x)+92))
	ay = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = z
	if ay == 0 {
		goto N
	}
	dA = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dA {
		goto N
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dB
	if dB != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
N:
	if g == 0 {
		goto O
	}
	dC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dC {
		goto O
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dD
	if dD != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
O:
	if h != 0 {
		goto bq
	}
	o = d
	w = c
	e = b
	p = F
	goto c
aX:
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cR
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cR
	goto l
aV:
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cM
	at = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if at == cM {
		goto P
	}
	cN = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cN {
		goto P
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = cO
	if cO != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	cP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cP {
		goto l
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cQ
	if cQ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto l
k:
	cf = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cf {
		goto ax
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cg
	if cg != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ax:
	ap = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if ap != 0 {
		goto br
	}
	ad = i
	ae = c
	af = 1157
	goto e
aL:
	bf = m.T0[bb].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bf
	if bf != 0 {
		d = bf
		Q = j
		goto aN
	}
	ce = m.Env.PyErr_Occurred(m)
	a = m.M
	if ce == 0 {
		goto k
	}
	fa = m.G18
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = Fn10795(m, ce, fb)
	a = m.M
	if fc != 0 {
		goto bs
	}
	Z = i
	aa = c
	ab = f
	ac = 1152
	goto J
ag:
	*(*int32)(unsafe.Add(a, uint32(be))) = cd + 1
	ao = be
	goto ah
aM:
	if ca <= j {
		goto k
	}
	bd = *(*int32)(unsafe.Add(a, uint32(f+16+j<<2)))
	cc = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < cc {
		ao = bd
		goto ah
	}
	be = bd
	cd = cc
	goto ag
bs:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
br:
	ch = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ch {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ch + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(ap)+16)) = c
	fd = m.G5
	ci = *(*int32)(unsafe.Add(a, uint32(fd)))
	if 1073741823 < ci {
		goto bu
	}
	fe = m.G5
	*(*int32)(unsafe.Add(a, uint32(fe))) = ci + 1
bu:
	ff = m.G5
	*(*int32)(unsafe.Add(a, uint32(ap)+20)) = ff
	o = i
	w = c
	e = b
	p = ap
	goto c
aQ:
	cm = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cm {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = cm + 1
bv:
	bi = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < cn {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = cn + 1
bw:
	fi = m.Env.PyException_GetTraceback(m, y)
	a = m.M
	z = y
	g = bi
	h = fi
	goto aR
aT:
	fm = m.Env.PyObject_GetAttr(m, am, cp)
	a = m.M
	A = fm
	goto aU
aW:
	bj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	R = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cr = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cr {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = cr + 1
bx:
	cs = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < cs {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = cs + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bj
	bk = 6
	bl = b + 64
	ct = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ct {
		q = R
		aq = bk
		ar = bl
		goto w
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cu
	if cu != 0 {
		q = R
		aq = bk
		ar = bl
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	q = R
	aq = bk
	ar = bl
	goto w
b:
	d4 = *(*int32)(unsafe.Add(a, uint32(x)+92))
	aD = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = z
	if aD == 0 {
		goto Q
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < d5 {
		goto Q
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = d6
	if d6 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
Q:
	if g == 0 {
		goto R
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < d7 {
		goto R
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = d8
	if d8 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
R:
	if h == 0 {
		goto S
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < d9 {
		goto S
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ea
	if ea != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
S:
	Z = d
	aa = c
	ab = f
	ac = G
	goto J
be:
	fs = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ft = *(*int32)(unsafe.Add(a, uint32(fs)+84))
	if -1 < ft {
		goto m
	}
	if -1 < cT {
		goto m
	}
	fu = *(*int32)(unsafe.Add(a, uint32(B)+84))
	if fu&1073741824 == 0 {
		goto m
	}
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if fv&64 == 0 {
		goto m
	}
	bm = *(*int32)(unsafe.Add(a, uint32(B)+172))
	if bm == 0 {
		goto bz
	}
	cU = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	if cU < 1 {
		av = au
		goto bg
	}
	bn = bm + 16
	cV = cU
bA:
	fw = *(*int32)(unsafe.Add(a, uint32(bn)))
	if fw == r {
		goto a
	}
	cW = cV + -1
	if cW == 0 {
		bq = au
		goto bf
	}
	bn = bn + 4
	cV = cW
	goto bA
m:
	fy = m.Env.PyErr_GivenExceptionMatches(m, B, r)
	a = m.M
	bp = fy
	goto an
bz:
	bo = B
bB:
	if bo == 0 {
		goto bC
	}
	cX = *(*int32)(unsafe.Add(a, uint32(bo)+128))
	if cX != r {
		bo = cX
		goto bB
	}
	goto a
bC:
	fx = m.G15
	bp = base.B2i32(r == fx)
	goto an
bh:
	fD = *(*int32)(unsafe.Add(a, uint32(C)+4))
	fE = *(*int32)(unsafe.Add(a, uint32(fD)+84))
	if -1 < fE {
		goto n
	}
	if -1 < cY {
		goto n
	}
	fF = *(*int32)(unsafe.Add(a, uint32(C)+84))
	if fF&1073741824 == 0 {
		goto n
	}
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(s)+87)))
	if fG&64 == 0 {
		goto n
	}
	br = *(*int32)(unsafe.Add(a, uint32(C)+172))
	if br == 0 {
		goto bD
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(br)+8))
	if cZ < 1 {
		c3 = av
		goto bj
	}
	bs = br + 16
	c0 = cZ
bE:
	fH = *(*int32)(unsafe.Add(a, uint32(bs)))
	if fH == s {
		goto a
	}
	c1 = c0 + -1
	if c1 == 0 {
		bv = av
		goto bi
	}
	bs = bs + 4
	c0 = c1
	goto bE
n:
	fJ = m.Env.PyErr_GivenExceptionMatches(m, C, s)
	a = m.M
	bu = fJ
	goto ao
bD:
	bt = C
bF:
	if bt == 0 {
		goto bG
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(bt)+128))
	if c2 != s {
		bt = c2
		goto bF
	}
	goto a
bG:
	fI = m.G15
	bu = base.B2i32(s == fI)
	goto ao
bk:
	fO = *(*int32)(unsafe.Add(a, uint32(D)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+84))
	if -1 < fP {
		goto o
	}
	if -1 < c4 {
		goto o
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(D)+84))
	if fQ&1073741824 == 0 {
		goto o
	}
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(t)+87)))
	if fR&64 == 0 {
		goto o
	}
	bw = *(*int32)(unsafe.Add(a, uint32(D)+172))
	if bw == 0 {
		goto bH
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	if c5 < 1 {
		G = L
		goto b
	}
	bx = bw + 16
	c6 = c5
bI:
	fS = *(*int32)(unsafe.Add(a, uint32(bx)))
	if fS == t {
		goto a
	}
	c7 = c6 + -1
	if c7 == 0 {
		G = L
		goto b
	}
	bx = bx + 4
	c6 = c7
	goto bI
o:
	fU = m.Env.PyErr_GivenExceptionMatches(m, D, t)
	a = m.M
	bz = fU
	goto ap
bH:
	by = D
bJ:
	if by == 0 {
		goto bK
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(by)+128))
	if c8 != t {
		by = c8
		goto bJ
	}
	goto a
bK:
	fT = m.G15
	bz = base.B2i32(t == fT)
	goto ap
p:
	dI = *(*int32)(unsafe.Add(a, uint32(v)+92))
	n = *(*int32)(unsafe.Add(a, uint32(dI)))
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(dI))) = bH
	if n == bH {
		goto bL
	}
	f3 = m.G5
	if n != f3 {
		goto bM
	}
bL:
	if n == 0 {
		goto T
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dJ {
		goto T
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dK
	if dK != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
T:
	dN = 0
	X = dN
	Y = dN
	dO = bH
bN:
	Fn10917(m, v, b+128, b+124, b+120)
	a = m.M
	dP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dP {
		goto ay
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dQ
	if dQ != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ay:
	dR = *(*int32)(unsafe.Add(a, uint32(v)+92))
	az = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dO
	if az == 0 {
		goto U
	}
	dS = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dS {
		goto U
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dT
	if dT != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
U:
	if Y == 0 {
		goto V
	}
	dU = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dU {
		goto V
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dV
	if dV != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
V:
	if X == 0 {
		goto W
	}
	dW = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dW {
		goto W
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dX
	if dX != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
W:
	N = *(*int32)(unsafe.Add(a, uint32(b)+120))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+128))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aB == 0 {
		goto az
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(aB)+20))
	if f4 == N {
		goto az
	}
	f5 = m.Env.PyException_SetTraceback(m, aB, N)
	a = m.M
az:
	aC = *(*int32)(unsafe.Add(a, uint32(v)+88))
	*(*int32)(unsafe.Add(a, uint32(v)+88)) = aB
	if aC == 0 {
		goto X
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dY {
		goto X
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dZ
	if dZ != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
X:
	if aA == 0 {
		goto Y
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < d0 {
		goto Y
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = d1
	if d1 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
Y:
	if N == 0 {
		goto Z
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < d2 {
		goto Z
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = d3
	if d3 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
Z:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bK
	G = 1156
	goto b
bo:
	bG = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dG = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dG {
		v = bG
		goto p
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dH
	if dH != 0 {
		v = bG
		goto p
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	v = bG
	goto p
M:
	f2 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	v = f2
	goto p
bm:
	dd = m.Env.PyErr_Occurred(m)
	a = m.M
	if dd == 0 {
		goto bO
	}
	fX = m.G13
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	fZ = m.Env.PyErr_GivenExceptionMatches(m, dd, fY)
	a = m.M
	if fZ == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bO:
	de = Fn10774(m, bA)
	a = m.M
	if de == 0 {
		goto M
	}
	l = de
	goto aq
bn:
	T = *(*int32)(unsafe.Add(a, uint32(l)+8))
	U = *(*int32)(unsafe.Add(a, uint32(l)+12))
	df = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < df {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = df + 1
bP:
	dg = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dg {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = dg + 1
bQ:
	bB = 3
	bC = b + 64
	dh = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dh {
		u = U
		E = T
		aw = bB
		ax = bC
		goto K
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = di
	if di != 0 {
		u = U
		E = T
		aw = bB
		ax = bC
		goto K
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	u = U
	E = T
	aw = bB
	ax = bC
	goto K
bq:
	dE = *(*int32)(unsafe.Add(a, uint32(h)))
	if !(dE <= 1073741823) {
		o = d
		w = c
		e = b
		p = F
		goto c
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dF
	if dF != 0 {
		o = d
		w = c
		e = b
		p = F
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	o = d
	w = c
	e = b
	p = F
	goto c
bM:
	bI = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < dL {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = dL + 1
bR:
	W = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if W != 0 {
		goto bS
	}
	bJ = 0
aA:
	X = bJ
	Y = bI
	dO = n
	goto bN
bS:
	dM = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dM {
		bJ = W
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = dM + 1
	bJ = W
	goto aA
}
